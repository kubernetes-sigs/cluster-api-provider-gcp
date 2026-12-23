/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package shared

import (
	"context"
	"net"
	"sync"
	"testing"

	"cloud.google.com/go/longrunning/autogen/longrunningpb"
	resourcemanager "cloud.google.com/go/resourcemanager/apiv3"
	rmpb "cloud.google.com/go/resourcemanager/apiv3/resourcemanagerpb"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"

	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
)

// bindingOutcome is what GCP does when asked to bind a tag value. The names describe GCP's behaviour,
// not how TagManager classifies it.
type bindingOutcome int

const (
	outcomeBound bindingOutcome = iota
	// outcomeAlreadyBound: the same value is already bound to the resource (the call fails with AlreadyExists).
	outcomeAlreadyBound
	// outcomeDifferentValueBound: another value of the same key is bound (the call fails with FailedPrecondition).
	outcomeDifferentValueBound
	// outcomePermissionDenied: the call fails with PermissionDenied.
	outcomePermissionDenied
	// outcomeRejectedByOperation: the call is accepted but the long-running operation ends with FailedPrecondition.
	outcomeRejectedByOperation
)

// fakeTag describes one tag in a test: the name used in expectations, and what GCP does when it is bound.
type fakeTag struct {
	name    string
	outcome bindingOutcome
}

func (f fakeTag) tag() infrav1.ResourceManagerTag {
	return infrav1.ResourceManagerTag{ParentID: "my-org", Key: f.name, Value: "value"}
}

// fakeTagServers serves TagValues and TagBindings for a set of fakeTags and records the bindings it is asked for.
type fakeTagServers struct {
	rmpb.UnimplementedTagValuesServer
	rmpb.UnimplementedTagBindingsServer

	mu sync.Mutex
	// valueByRequest maps a lookup request name ("parent/key/value") to the tag value it resolves to.
	valueByRequest map[string]*rmpb.TagValue
	// tagByValue maps a tag value name back to its fakeTag.
	tagByValue map[string]fakeTag
	attempted  []string
	parents    []string
}

func newFakeTagServers(tags []fakeTag) *fakeTagServers {
	f := &fakeTagServers{
		valueByRequest: map[string]*rmpb.TagValue{},
		tagByValue:     map[string]fakeTag{},
	}
	for _, ft := range tags {
		tag := ft.tag()
		// Each tag gets its own key, because TagManager indexes resolved values by their parent key.
		value := &rmpb.TagValue{Name: "tagValues/" + ft.name, Parent: "tagKeys/" + ft.name}
		f.valueByRequest[tag.String()] = value
		f.tagByValue[value.GetName()] = ft
	}
	return f
}

func (f *fakeTagServers) GetNamespacedTagValue(_ context.Context, req *rmpb.GetNamespacedTagValueRequest) (*rmpb.TagValue, error) {
	if value, ok := f.valueByRequest[req.GetName()]; ok {
		return value, nil
	}
	return nil, status.Error(codes.NotFound, "no such tag value")
}

func (f *fakeTagServers) CreateTagBinding(_ context.Context, req *rmpb.CreateTagBindingRequest) (*longrunningpb.Operation, error) {
	binding := req.GetTagBinding()

	f.mu.Lock()
	ft := f.tagByValue[binding.GetTagValue()]
	f.attempted = append(f.attempted, ft.name)
	f.parents = append(f.parents, binding.GetParent())
	f.mu.Unlock()

	switch ft.outcome {
	case outcomeAlreadyBound:
		return nil, status.Error(codes.AlreadyExists, "already bound")
	case outcomeDifferentValueBound:
		return nil, status.Error(codes.FailedPrecondition, "another value of this key is bound")
	case outcomePermissionDenied:
		return nil, status.Error(codes.PermissionDenied, "permission denied")
	case outcomeRejectedByOperation:
		return &longrunningpb.Operation{
			Name:   "operations/rejected",
			Done:   true,
			Result: &longrunningpb.Operation_Error{Error: status.New(codes.FailedPrecondition, "another value of this key is bound").Proto()},
		}, nil
	}
	response, err := anypb.New(&rmpb.TagBinding{})
	if err != nil {
		return nil, err
	}
	return &longrunningpb.Operation{
		Name:   "operations/bound",
		Done:   true,
		Result: &longrunningpb.Operation_Response{Response: response},
	}, nil
}

// recorded returns the names of the tags it was asked to bind, and the parents it was asked to bind them to.
func (f *fakeTagServers) recorded() (attempted, parents []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.attempted...), append([]string(nil), f.parents...)
}

// nameOf returns the name of the fakeTag a tag value was generated for.
func (f *fakeTagServers) nameOf(tagValue string) string {
	return f.tagByValue[tagValue].name
}

// newFakeTagManager starts the fake servers and returns a TagManager that talks to them through the real clients.
func newFakeTagManager(t *testing.T, tags []fakeTag) (*TagManager, *fakeTagServers) {
	t.Helper()

	fake := newFakeTagServers(tags)
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	rmpb.RegisterTagValuesServer(server, fake)
	rmpb.RegisterTagBindingsServer(server, fake)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)

	opts := []option.ClientOption{
		option.WithEndpoint(lis.Addr().String()),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	}
	valuesClient, err := resourcemanager.NewTagValuesClient(t.Context(), opts...)
	if err != nil {
		t.Fatal(err)
	}
	bindingsClient, err := resourcemanager.NewTagBindingsClient(t.Context(), opts...)
	if err != nil {
		t.Fatal(err)
	}
	manager := &TagManager{valueGetter: valuesClient, binder: bindingsClient}
	t.Cleanup(func() { _ = manager.Close() })
	return manager, fake
}
