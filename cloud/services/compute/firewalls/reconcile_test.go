/*
Copyright 2024 The Kubernetes Authors.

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

package firewalls

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/GoogleCloudPlatform/k8s-cloud-provider/pkg/cloud"
	"github.com/GoogleCloudPlatform/k8s-cloud-provider/pkg/cloud/meta"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	"google.golang.org/api/compute/v1"
	"google.golang.org/api/googleapi"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/cloud/scope"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func init() {
	_ = clusterv1.AddToScheme(scheme.Scheme)
	_ = infrav1.AddToScheme(scheme.Scheme)
}

var fakeCluster = &clusterv1.Cluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: clusterv1.ClusterSpec{},
}

var fakeGCPCluster = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			Name: ptr.To("my-network"),
			Subnets: infrav1.Subnets{
				infrav1.SubnetSpec{
					Name:      "workers",
					CidrBlock: "10.0.0.1/28",
					Region:    "us-central1",
					Purpose:   ptr.To[string]("INTERNAL_HTTPS_LOAD_BALANCER"),
				},
			},
			Firewall: infrav1.FirewallSpec{
				DefaultRulesManagement: infrav1.RulesManagementManaged,
			},
		},
	},
	Status: infrav1.GCPClusterStatus{
		Network: infrav1.Network{
			FirewallRules: map[string]string{
				fmt.Sprintf("allow-%s-healthchecks", "my-cluster"): "test",
			},
		},
	},
}

var fakeGCPClusterSharedVPC = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			HostProject: ptr.To("my-shared-vpc-project"),
			Name:        ptr.To("my-network"),
			Subnets: infrav1.Subnets{
				infrav1.SubnetSpec{
					Name:      "workers",
					CidrBlock: "10.0.0.1/28",
					Region:    "us-central1",
					Purpose:   ptr.To[string]("INTERNAL_HTTPS_LOAD_BALANCER"),
				},
			},
		},
	},
	Status: infrav1.GCPClusterStatus{
		Network: infrav1.Network{
			FirewallRules: map[string]string{
				"my-cluster-apiserver":    "test",
				"my-cluster-apiintserver": "test",
			},
		},
	},
}

// fakeGCPClusterSharedVPCNoRules is the shape of a shared VPC cluster created before
// CAPG reconciled any of its firewall rules: it asks for no rule of its own and has
// none recorded, because the version that created it skipped the firewalls service.
var fakeGCPClusterSharedVPCNoRules = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			HostProject: ptr.To("my-shared-vpc-project"),
			Name:        ptr.To("my-network"),
		},
	},
}

var fakeGCPClusterUnmanagedFirewalls = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			Name: ptr.To("my-network"),
			Subnets: infrav1.Subnets{
				infrav1.SubnetSpec{
					Name:      "workers",
					CidrBlock: "10.0.0.1/28",
					Region:    "us-central1",
					Purpose:   ptr.To[string]("INTERNAL_HTTPS_LOAD_BALANCER"),
				},
			},
			Firewall: infrav1.FirewallSpec{
				DefaultRulesManagement: infrav1.RulesManagementUnmanaged,
			},
		},
	},
	Status: infrav1.GCPClusterStatus{
		Network: infrav1.Network{},
	},
}

var fakeGCPClusterSharedVPCWithFirewallRules = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			HostProject: ptr.To("my-shared-vpc-project"),
			Name:        ptr.To("my-network"),
			Firewall: infrav1.FirewallSpec{
				DefaultRulesManagement: infrav1.RulesManagementManaged,
				FirewallRules: []infrav1.FirewallRule{
					{
						Name:        "custom-fw-rule",
						Description: "Custom Firewall Rule Description",
						Allowed: []infrav1.FirewallDescriptor{
							{
								IPProtocol: "tcp",
								Ports:      []string{"443"},
							},
						},
						Direction: infrav1.FirewallRuleDirectionIngress,
						Priority:  1000,
					},
				},
			},
		},
	},
}

var fakeGCPClusterWithFirewallRules = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			Name: ptr.To("my-network"),
			Subnets: infrav1.Subnets{
				infrav1.SubnetSpec{
					Name:      "workers",
					CidrBlock: "10.0.0.1/28",
					Region:    "us-central1",
					Purpose:   ptr.To[string]("INTERNAL_HTTPS_LOAD_BALANCER"),
				},
			},
			Firewall: infrav1.FirewallSpec{
				FirewallRules: []infrav1.FirewallRule{
					{
						Name:        "custom-fw-rule",
						Description: "Custom Firewall Rule Description",
						Allowed: []infrav1.FirewallDescriptor{
							{
								IPProtocol: "tcp",
								Ports:      []string{"443"},
							},
						},
						Direction: infrav1.FirewallRuleDirectionIngress,
						Priority:  1000,
					},
				},
			},
		},
	},
	Status: infrav1.GCPClusterStatus{
		Network: infrav1.Network{
			FirewallRules: map[string]string{
				"my-cluster-custom-fw-rule": "test",
			},
		},
	},
}

var fakeGCPClusterWithFirewallRulesUnmanaged = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			Name: ptr.To("my-network"),
			Subnets: infrav1.Subnets{
				infrav1.SubnetSpec{
					Name:      "workers",
					CidrBlock: "10.0.0.1/28",
					Region:    "us-central1",
					Purpose:   ptr.To[string]("INTERNAL_HTTPS_LOAD_BALANCER"),
				},
			},
			Firewall: infrav1.FirewallSpec{
				FirewallRules: []infrav1.FirewallRule{
					{
						Name:        "custom-fw-rule",
						Description: "Custom Firewall Rule Description",
						Allowed: []infrav1.FirewallDescriptor{
							{
								IPProtocol: "tcp",
								Ports:      []string{"443"},
							},
						},
						Direction: infrav1.FirewallRuleDirectionIngress,
						Priority:  1000,
					},
				},
				DefaultRulesManagement: infrav1.RulesManagementUnmanaged,
			},
		},
	},
	Status: infrav1.GCPClusterStatus{
		Network: infrav1.Network{
			FirewallRules: map[string]string{
				"custom-fw-rule": "test",
			},
		},
	},
}

// fakeGCPClusterWithStaleFirewallRule records a firewall rule in its status that the
// spec no longer asks for, which is what a renamed or removed rule looks like.
var fakeGCPClusterWithStaleFirewallRule = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			Name: ptr.To("my-network"),
			Firewall: infrav1.FirewallSpec{
				FirewallRules: []infrav1.FirewallRule{
					{
						Name:        "my-cluster-kept-rule",
						Description: "Custom Firewall Rule Description",
						Allowed: []infrav1.FirewallDescriptor{
							{
								IPProtocol: "tcp",
								Ports:      []string{"443"},
							},
						},
						Direction: infrav1.FirewallRuleDirectionIngress,
						Priority:  1000,
					},
				},
				DefaultRulesManagement: infrav1.RulesManagementUnmanaged,
			},
		},
	},
	Status: infrav1.GCPClusterStatus{
		Network: infrav1.Network{
			FirewallRules: map[string]string{
				"my-cluster-kept-rule":  "test",
				"my-cluster-stale-rule": "test",
			},
		},
	},
}

// fakeGCPClusterUpgraded records no firewall rule in its status, which is what a
// cluster last reconciled by a version of CAPG that did not record them looks like.
var fakeGCPClusterUpgraded = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			Name: ptr.To("my-network"),
			Firewall: infrav1.FirewallSpec{
				FirewallRules: []infrav1.FirewallRule{
					{
						Name:        "my-cluster-renamed-rule",
						Description: "Custom Firewall Rule Description",
						Allowed: []infrav1.FirewallDescriptor{
							{
								IPProtocol: "tcp",
								Ports:      []string{"443"},
							},
						},
						Direction: infrav1.FirewallRuleDirectionIngress,
						Priority:  1000,
					},
				},
				DefaultRulesManagement: infrav1.RulesManagementUnmanaged,
			},
		},
	},
}

// fakeGCPClusterUpgradedDelete is the same cluster as fakeGCPClusterUpgraded, kept apart
// so that the status the reconcile test records in it does not reach the delete test.
var fakeGCPClusterUpgradedDelete = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			Name: ptr.To("my-network"),
			Firewall: infrav1.FirewallSpec{
				DefaultRulesManagement: infrav1.RulesManagementUnmanaged,
			},
		},
	},
}

// fakeGCPClusterRecordedRule has already been reconciled by this version, which is what
// a recorded rule means, so the names an earlier version used are not swept again.
var fakeGCPClusterRecordedRule = &infrav1.GCPCluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "my-cluster",
		Namespace: "default",
	},
	Spec: infrav1.GCPClusterSpec{
		Project: "my-proj",
		Region:  "us-central1",
		Network: infrav1.NetworkSpec{
			Name: ptr.To("my-network"),
			Firewall: infrav1.FirewallSpec{
				FirewallRules: []infrav1.FirewallRule{
					{
						Name:        "my-cluster-renamed-rule",
						Description: "Custom Firewall Rule Description",
						Allowed: []infrav1.FirewallDescriptor{
							{
								IPProtocol: "tcp",
								Ports:      []string{"443"},
							},
						},
						Direction: infrav1.FirewallRuleDirectionIngress,
						Priority:  1000,
					},
				},
				DefaultRulesManagement: infrav1.RulesManagementUnmanaged,
			},
		},
	},
	Status: infrav1.GCPClusterStatus{
		Network: infrav1.Network{
			FirewallRules: map[string]string{
				"my-cluster-renamed-rule": "test",
			},
		},
	},
}

type testCase struct {
	name          string
	scope         func() Scope
	mockFirewalls *cloud.MockFirewalls
	wantErr       bool
	assert        func(ctx context.Context, t testCase) error
}

func TestService_Reconcile(t *testing.T) {
	fakec := fake.NewClientBuilder().
		WithScheme(scheme.Scheme).
		Build()

	clusterScope, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPCluster,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeSharedVpc, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterSharedVPC,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeUnmanagedFirewalls, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterUnmanagedFirewalls,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeSharedVpcCustomFirewalls, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterSharedVPCWithFirewallRules,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeSharedVpcNoRules, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterSharedVPCNoRules,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeCustomFirewalls, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterWithFirewallRules,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeCustomFirewallsUnmanaged, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterWithFirewallRulesUnmanaged,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// The unmanaged scope only produces the single custom rule, which keeps the update
	// assertions below unambiguous.
	customRuleSpecs, err := clusterScopeCustomFirewallsUnmanaged.FirewallRulesSpec()
	if err != nil {
		t.Fatal(err)
	}
	customRuleSpec := customRuleSpecs[0]
	customRuleKey := *meta.GlobalKey(customRuleSpec.Name)

	driftedCustomRule := *customRuleSpec
	driftedCustomRule.Description = "changed outside of CAPG"

	var driftedUpdates, matchingUpdates []*compute.Firewall

	clusterScopeStaleRule, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterWithStaleFirewallRule,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeUpgraded, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterUpgraded,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeRecordedRule, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterRecordedRule,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []testCase{
		{
			// An earlier version gave every unnamed rule of a direction the name
			// <cluster>-<direction> and recorded nothing, so the rule it left behind is
			// only reachable by that name. Left in the network, it also blocks the
			// deletion of a network CAPG created.
			name:  "firewall rule left behind by an earlier version is deleted",
			scope: func() Scope { return clusterScopeUpgraded },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					*meta.GlobalKey("my-cluster-ingress"):      {Obj: &compute.Firewall{Name: "my-cluster-ingress"}},
					*meta.GlobalKey("my-cluster-renamed-rule"): {Obj: &compute.Firewall{Name: "my-cluster-renamed-rule"}},
				},
			},
			assert: func(ctx context.Context, t testCase) error {
				if _, err := t.mockFirewalls.Get(ctx, meta.GlobalKey("my-cluster-ingress")); err == nil {
					return errors.New("firewall rule left behind by an earlier version was not deleted")
				}

				if _, err := t.mockFirewalls.Get(ctx, meta.GlobalKey("my-cluster-renamed-rule")); err != nil {
					return errors.New("firewall rule in the spec was deleted")
				}

				return nil
			},
		},
		{
			// The sweep is a migration, not an ownership claim on the name: once the
			// status records a rule the cluster has been reconciled by this version, and
			// a rule under the old name belongs to whoever created it.
			name:  "firewall rule under a legacy name is left alone once a rule is recorded",
			scope: func() Scope { return clusterScopeRecordedRule },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					*meta.GlobalKey("my-cluster-ingress"):      {Obj: &compute.Firewall{Name: "my-cluster-ingress"}},
					*meta.GlobalKey("my-cluster-renamed-rule"): {Obj: &compute.Firewall{Name: "my-cluster-renamed-rule"}},
				},
			},
			assert: func(ctx context.Context, t testCase) error {
				if _, err := t.mockFirewalls.Get(ctx, meta.GlobalKey("my-cluster-ingress")); err != nil {
					return errors.New("firewall rule under a legacy name was deleted")
				}

				return nil
			},
		},
		{
			name:  "firewall rule recorded in the status but absent from the spec is deleted",
			scope: func() Scope { return clusterScopeStaleRule },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					*meta.GlobalKey("my-cluster-kept-rule"):  {Obj: &compute.Firewall{Name: "my-cluster-kept-rule"}},
					*meta.GlobalKey("my-cluster-stale-rule"): {Obj: &compute.Firewall{Name: "my-cluster-stale-rule"}},
				},
			},
			assert: func(ctx context.Context, t testCase) error {
				if _, err := t.mockFirewalls.Get(ctx, meta.GlobalKey("my-cluster-stale-rule")); err == nil {
					return errors.New("stale firewall rule was not deleted")
				}

				recorded := fakeGCPClusterWithStaleFirewallRule.Status.Network.FirewallRules
				if _, ok := recorded["my-cluster-stale-rule"]; ok {
					return errors.New("stale firewall rule is still recorded in the status")
				}

				if _, err := t.mockFirewalls.Get(ctx, meta.GlobalKey("my-cluster-kept-rule")); err != nil {
					return errors.New("firewall rule still in the spec was deleted")
				}

				if _, ok := recorded["my-cluster-kept-rule"]; !ok {
					return errors.New("firewall rule still in the spec is no longer recorded in the status")
				}

				return nil
			},
		},
		{
			name:  "firewall rule does not exist successful create",
			scope: func() Scope { return clusterScope },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects:       map[meta.Key]*cloud.MockFirewallsObj{},
			},
			assert: func(ctx context.Context, t testCase) error {
				key := meta.GlobalKey(fmt.Sprintf("allow-%s-healthchecks", fakeGCPCluster.Name))
				fwRule, err := t.mockFirewalls.Get(ctx, key)
				if err != nil {
					return err
				}

				if _, ok := fakeGCPCluster.Status.Network.FirewallRules[fwRule.Name]; !ok {
					return errors.New("firewall rule was created but with wrong values")
				}
				return nil
			},
		},
		{
			name:  "firewall rule already exist (should return existing firewall rule)",
			scope: func() Scope { return clusterScope },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					*meta.GlobalKey(fmt.Sprintf("allow-%s-healthchecks", fakeGCPCluster.Name)): {},
				},
			},
		},
		{
			name:  "error getting instance with non 404 error code (should return an error)",
			scope: func() Scope { return clusterScope },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects:       map[meta.Key]*cloud.MockFirewallsObj{},
				GetHook: func(_ context.Context, _ *meta.Key, _ *cloud.MockFirewalls, _ ...cloud.Option) (bool, *compute.Firewall, error) {
					return true, &compute.Firewall{}, &googleapi.Error{Code: http.StatusBadRequest}
				},
			},
			wantErr: true,
		},
		{
			name:  "firewall rule creation fails (should return an error)",
			scope: func() Scope { return clusterScope },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects:       map[meta.Key]*cloud.MockFirewallsObj{},
				InsertError: map[meta.Key]error{
					*meta.GlobalKey(fmt.Sprintf("allow-%s-healthchecks", fakeGCPCluster.Name)): &googleapi.Error{Code: http.StatusBadRequest},
				},
			},
			wantErr: true,
		},
		{
			name:  "firewall return no error using shared vpc",
			scope: func() Scope { return clusterScopeSharedVpc },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					*meta.GlobalKey(fmt.Sprintf("allow-%s-healthchecks", fakeGCPCluster.Name)): {},
				},
			},
		},
		{
			// The rules of a shared VPC cluster are created in the host project, where the
			// default rules belong to whoever owns the shared network. The rules the user
			// asked for are still reconciled; the default ones are not.
			name:  "shared vpc reconciles the user specified rules without the default ones",
			scope: func() Scope { return clusterScopeSharedVpcCustomFirewalls },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-shared-vpc-project"},
				Objects:       map[meta.Key]*cloud.MockFirewallsObj{},
			},
			assert: func(ctx context.Context, t testCase) error {
				if _, err := t.mockFirewalls.Get(ctx, meta.GlobalKey("my-cluster-custom-fw-rule")); err != nil {
					return fmt.Errorf("user specified rule of a shared vpc cluster was not created: %w", err)
				}
				defaultRule := fmt.Sprintf("allow-%s-healthchecks", fakeGCPClusterSharedVPCWithFirewallRules.Name)
				if _, err := t.mockFirewalls.Get(ctx, meta.GlobalKey(defaultRule)); err == nil {
					return errors.New("default rule was created for a shared vpc cluster")
				}
				return nil
			},
		},
		{
			// Nothing is looked up in the host project for a shared VPC cluster that asks
			// for no rule of its own, so reconciling it needs no permission there. Every
			// Get is refused to catch a lookup that is made anyway.
			name:  "shared vpc without rules reads nothing from the host project",
			scope: func() Scope { return clusterScopeSharedVpcNoRules },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-shared-vpc-project"},
				Objects:       map[meta.Key]*cloud.MockFirewallsObj{},
				GetHook: func(_ context.Context, _ *meta.Key, _ *cloud.MockFirewalls, _ ...cloud.Option) (bool, *compute.Firewall, error) {
					return true, nil, &googleapi.Error{Code: http.StatusForbidden}
				},
			},
		},
		{
			name:  "firewall return no error using unmanaged firewall settings",
			scope: func() Scope { return clusterScopeUnmanagedFirewalls },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					*meta.GlobalKey(fmt.Sprintf("allow-%s-healthchecks", fakeGCPCluster.Name)): {},
				},
			},
		},
		{
			name:  "firewall rule does not exist successful creating custom user specified rule",
			scope: func() Scope { return clusterScopeCustomFirewalls },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects:       map[meta.Key]*cloud.MockFirewallsObj{},
			},
			assert: func(ctx context.Context, t testCase) error {
				key := meta.GlobalKey("my-cluster-custom-fw-rule")
				fwRule, err := t.mockFirewalls.Get(ctx, key)
				if err != nil {
					return err
				}

				if _, ok := fakeGCPClusterWithFirewallRules.Status.Network.FirewallRules[fwRule.Name]; !ok {
					return errors.New("firewall rule was created but with wrong values")
				}
				return nil
			},
		},
		{
			name:  "firewall return no error using unmanaged firewall settings with custom user specified rules",
			scope: func() Scope { return clusterScopeCustomFirewallsUnmanaged },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					*meta.GlobalKey("custom-fw-rule"): {},
				},
			},
		},
		{
			name:  "firewall rule drifted from spec (should be updated in place)",
			scope: func() Scope { return clusterScopeCustomFirewallsUnmanaged },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					customRuleKey: {Obj: &driftedCustomRule},
				},
				UpdateHook: func(_ context.Context, _ *meta.Key, obj *compute.Firewall, _ *cloud.MockFirewalls, _ ...cloud.Option) error {
					driftedUpdates = append(driftedUpdates, obj)
					return nil
				},
			},
			assert: func(_ context.Context, _ testCase) error {
				if len(driftedUpdates) != 1 {
					return fmt.Errorf("expected 1 firewall rule update, got %d", len(driftedUpdates))
				}
				if diff := cmp.Diff(customRuleSpec, driftedUpdates[0]); diff != "" {
					return fmt.Errorf("firewall rule was updated with an unexpected spec: %s", diff)
				}
				return nil
			},
		},
		{
			name:  "firewall rule matches spec (should not be updated)",
			scope: func() Scope { return clusterScopeCustomFirewallsUnmanaged },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					customRuleKey: {Obj: customRuleSpec},
				},
				UpdateHook: func(_ context.Context, _ *meta.Key, obj *compute.Firewall, _ *cloud.MockFirewalls, _ ...cloud.Option) error {
					matchingUpdates = append(matchingUpdates, obj)
					return nil
				},
			},
			assert: func(_ context.Context, _ testCase) error {
				if len(matchingUpdates) != 0 {
					return fmt.Errorf("expected no firewall rule update, got %d", len(matchingUpdates))
				}
				return nil
			},
		},
		{
			name:  "firewall rule update fails (should return an error)",
			scope: func() Scope { return clusterScopeCustomFirewallsUnmanaged },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					customRuleKey: {Obj: &driftedCustomRule},
				},
				UpdateHook: func(_ context.Context, _ *meta.Key, _ *compute.Firewall, _ *cloud.MockFirewalls, _ ...cloud.Option) error {
					return &googleapi.Error{Code: http.StatusBadRequest}
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.TODO()
			s := New(tt.scope())
			s.firewalls = tt.mockFirewalls
			err := s.Reconcile(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("Service.Reconcile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.assert != nil {
				err = tt.assert(ctx, tt)
				if err != nil {
					t.Errorf("firewall rule was not created as expected: %v", err)
					return
				}
			}
		})
	}
}

func TestService_Delete(t *testing.T) {
	fakec := fake.NewClientBuilder().
		WithScheme(scheme.Scheme).
		Build()

	clusterScope, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPCluster,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeSharedVpc, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterSharedVPC,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeSharedVpcNoRules, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterSharedVPCNoRules,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	clusterScopeUpgradedDelete, err := scope.NewClusterScope(context.TODO(), scope.ClusterScopeParams{
		Client:     fakec,
		Cluster:    fakeCluster,
		GCPCluster: fakeGCPClusterUpgradedDelete,
		GCPServices: scope.GCPServices{
			Compute: &compute.Service{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	tests := []testCase{
		{
			name:  "firewall rule does not exist, should do nothing",
			scope: func() Scope { return clusterScope },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				DeleteError: map[meta.Key]error{
					*meta.GlobalKey(fmt.Sprintf("allow-%s-healthchecks", fakeGCPCluster.Name)): &googleapi.Error{Code: http.StatusNotFound},
				},
			},
		},
		{
			name:  "error deleting firewall rule, should return error",
			scope: func() Scope { return clusterScope },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				DeleteError: map[meta.Key]error{
					*meta.GlobalKey(fmt.Sprintf("allow-%s-healthchecks", fakeGCPCluster.Name)): &googleapi.Error{Code: http.StatusBadRequest},
				},
			},
			wantErr: true,
		},
		{
			name:  "firewall rule deletion with shared vpc",
			scope: func() Scope { return clusterScopeSharedVpc },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				DeleteError: map[meta.Key]error{
					*meta.GlobalKey(fmt.Sprintf("allow-%s-healthchecks", *fakeGCPCluster.Spec.Network.Name)): &googleapi.Error{Code: http.StatusNotFound},
				},
			},
		},
		{
			// The counterpart of the lookup skipped on reconcile: a shared VPC cluster
			// has no rule of an earlier version to clean up, so its deletion must not
			// depend on being allowed to delete one in the host project.
			name:  "shared vpc without rules deletes nothing in the host project",
			scope: func() Scope { return clusterScopeSharedVpcNoRules },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-shared-vpc-project"},
				DeleteError: map[meta.Key]error{
					*meta.GlobalKey("my-cluster-ingress"): &googleapi.Error{Code: http.StatusForbidden},
					*meta.GlobalKey("my-cluster-egress"):  &googleapi.Error{Code: http.StatusForbidden},
				},
			},
		},
		{
			// A cluster deleted before this version ever reconciled it records nothing,
			// so the rule an earlier version left under its own naming scheme is only
			// reachable by that name. Left behind, it blocks the deletion of the network.
			name:  "firewall rule left behind by an earlier version is deleted with the cluster",
			scope: func() Scope { return clusterScopeUpgradedDelete },
			mockFirewalls: &cloud.MockFirewalls{
				ProjectRouter: &cloud.SingleProjectRouter{ID: "my-proj"},
				Objects: map[meta.Key]*cloud.MockFirewallsObj{
					*meta.GlobalKey("my-cluster-ingress"): {Obj: &compute.Firewall{Name: "my-cluster-ingress"}},
				},
			},
			assert: func(ctx context.Context, t testCase) error {
				if _, err := t.mockFirewalls.Get(ctx, meta.GlobalKey("my-cluster-ingress")); err == nil {
					return errors.New("firewall rule left behind by an earlier version was not deleted")
				}

				return nil
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.TODO()
			s := New(tt.scope())
			s.firewalls = tt.mockFirewalls
			err := s.Delete(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("Service.Delete() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.assert != nil {
				err = tt.assert(ctx, tt)
				if err != nil {
					t.Errorf("firewall rule was not deleted as expected: %v", err)
					return
				}
			}
		})
	}
}
