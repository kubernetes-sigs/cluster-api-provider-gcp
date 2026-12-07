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

package webhook

import (
	"context"
	"errors"
	"testing"

	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/operation"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

type fakeStage struct {
	changed   bool
	result    Result
	runCalled bool
}

func (f *fakeStage) Changed() bool {
	return f.changed
}

func (f *fakeStage) Run(_ context.Context, _ operation.Operation) Result {
	f.runCalled = true
	return f.result
}

func TestAllErrorsAtOnce(t *testing.T) {
	g := NewWithT(t)

	fakeError1 := field.Error{
		Type:  field.ErrorTypeTooLong,
		Field: "foo",
	}

	fakeError2 := field.Error{
		Type:  field.ErrorTypeInvalid,
		Field: "bar",
	}

	manager := NewManager(operation.Operation{Type: operation.Update}, schema.GroupKind{Group: "infrastructure.cluster.x-k8s.io", Kind: "GCPClusterTemplate"}, "my-cluster-template")
	_, err := manager.Run(
		t.Context(), &fakeStage{
			changed: true,
			result: Result{
				Errors: field.ErrorList{&fakeError1},
			},
		}, &fakeStage{
			changed: true,
			result: Result{
				Errors: field.ErrorList{&fakeError2},
			},
		},
	)
	g.Expect(err).To(HaveOccurred())
	g.Expect(apierrors.IsInvalid(err)).To(BeTrue())
	statusError, ok := errors.AsType[*apierrors.StatusError](err)
	g.Expect(ok).To(BeTrue())
	g.Expect(statusError.Status().Details.Causes).To(ConsistOf(HaveField("Field", "foo"), HaveField("Field", "bar")))
}

func TestWarningsWithAnError(t *testing.T) {
	g := NewWithT(t)

	fakeError1 := field.Error{
		Type:  field.ErrorTypeTooLong,
		Field: "foo",
	}

	manager := NewManager(operation.Operation{Type: operation.Update}, schema.GroupKind{Group: "infrastructure.cluster.x-k8s.io", Kind: "GCPClusterTemplate"}, "my-cluster-template")
	warns, err := manager.Run(
		t.Context(), &fakeStage{
			changed: true,
			result: Result{
				Errors: field.ErrorList{&fakeError1},
			},
		}, &fakeStage{
			changed: true,
			result: Result{
				Warnings: []string{
					"you probably shouldn't do that...",
				},
			},
		},
	)
	g.Expect(err).To(HaveOccurred())
	g.Expect(apierrors.IsInvalid(err)).To(BeTrue())
	statusError, ok := errors.AsType[*apierrors.StatusError](err)
	g.Expect(ok).To(BeTrue())
	g.Expect(statusError.Status().Details.Causes).To(ConsistOf(HaveField("Field", "foo")))
	g.Expect(warns).To(ContainElement("you probably shouldn't do that..."))
}

func TestCleanRunReturnsNil(t *testing.T) {
	g := NewWithT(t)

	manager := NewManager(operation.Operation{Type: operation.Update}, schema.GroupKind{Group: "infrastructure.cluster.x-k8s.io", Kind: "GCPClusterTemplate"}, "my-cluster-template")
	warns, err := manager.Run(
		t.Context(), &fakeStage{
			changed: true,
			result:  Result{},
		}, &fakeStage{
			changed: true,
			result:  Result{},
		},
	)
	g.Expect(err == nil).To(BeTrue()) //nolint:ginkgolinter // we need explicit nil here, not a nil pointer to a StatusError which ginkgo treats as equivalent
	g.Expect(warns).To(BeEmpty())
}

func TestCreateVersusUpdateSemantics(t *testing.T) {
	tests := []struct {
		name          string
		operationType operation.Type
		changed       bool
		runs          bool
	}{
		{
			name:          "create and changed runs",
			operationType: operation.Create,
			changed:       true,
			runs:          true,
		},
		{
			name:          "create and unchanged runs",
			operationType: operation.Create,
			changed:       false,
			runs:          true,
		},
		{
			name:          "update and changed runs",
			operationType: operation.Update,
			changed:       true,
			runs:          true,
		},
		{
			name:          "update and unchanged skips",
			operationType: operation.Update,
			changed:       false,
			runs:          false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewWithT(t)
			manager := NewManager(operation.Operation{Type: test.operationType}, schema.GroupKind{Group: "infrastructure.cluster.x-k8s.io", Kind: "GCPClusterTemplate"}, "my-cluster-template")
			fake := fakeStage{
				changed: test.changed,
			}
			_, _ = manager.Run(t.Context(), &fake)
			g.Expect(fake.runCalled).To(Equal(test.runs))
		})
	}
}
