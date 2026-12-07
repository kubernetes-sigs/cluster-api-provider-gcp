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
	"errors"
	"testing"

	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/operation"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func runStageThroughManager(t *testing.T, stage Stage, opType operation.Type) (admission.Warnings, error) {
	t.Helper()
	manager := NewManager(operation.Operation{Type: opType}, schema.GroupKind{Group: "infrastructure.cluster.x-k8s.io", Kind: "GCPClusterTemplate"}, "my-cluster-template")
	return manager.Run(t.Context(), stage)
}

type fakeObject struct {
	Foo string
}

type fakeObjectWithPointer struct {
	Bar *string
}

type fakeObjectWithSlice struct {
	Boom []string
}

type fakeObjectForSpecImmutable struct {
	Name string
	Size int32
}

type fakeWithValidate struct {
	Name string
}

func (v *fakeWithValidate) Validate() error {
	if v.Name == "" {
		return apierrors.NewInvalid(schema.GroupKind{
			Group: "foo",
			Kind:  "bar",
		}, "bash", nil)
	}
	return nil
}

func validateInvalidError(g *WithT, err error, path string) {
	g.Expect(apierrors.IsInvalid(err)).To(BeTrue())
	statusError, ok := errors.AsType[*apierrors.StatusError](err)
	g.Expect(ok).To(BeTrue())
	g.Expect(statusError.Status().Details.Causes).To(ConsistOf(HaveField("Field", path)))
}

func TestImmutable(t *testing.T) {
	type testCase struct {
		name          string
		path          *field.Path
		oldVal        fakeObject
		newVal        fakeObject
		operationType operation.Type
		wantedErrPath string
	}
	tests := []testCase{
		{
			name:          "update changed produces error",
			path:          field.NewPath("Foo"),
			oldVal:        fakeObject{"bar"},
			newVal:        fakeObject{"bang"},
			operationType: operation.Update,
			wantedErrPath: "Foo",
		},
		{
			name:          "update unchanged is fine",
			path:          field.NewPath("Foo"),
			oldVal:        fakeObject{"bar"},
			newVal:        fakeObject{"bar"},
			operationType: operation.Update,
			wantedErrPath: "",
		},
		{
			name:          "create with different values is fine",
			path:          field.NewPath("Foo"),
			oldVal:        fakeObject{"bar"},
			newVal:        fakeObject{"bang"},
			operationType: operation.Create,
			wantedErrPath: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			stage := Immutable(tt.path, tt.oldVal, tt.newVal)
			_, err := runStageThroughManager(t, stage, tt.operationType)
			if tt.wantedErrPath == "" {
				g.Expect(err).To(Not(HaveOccurred()))
			} else {
				validateInvalidError(g, err, tt.wantedErrPath)
			}
		})
	}
}

func TestImmutable_Pointer(t *testing.T) {
	g := NewWithT(t)
	// Changing a pointer fails
	stage := Immutable(field.NewPath("Bar"), fakeObjectWithPointer{Bar: new("a")}, fakeObjectWithPointer{Bar: new("b")})
	_, err := runStageThroughManager(t, stage, operation.Update)
	validateInvalidError(g, err, "Bar")
	// Distinct addresses with equal contents are unchanged
	stage = Immutable(field.NewPath("Bar"), fakeObjectWithPointer{Bar: new("a")}, fakeObjectWithPointer{Bar: new("a")})
	_, err = runStageThroughManager(t, stage, operation.Update)
	g.Expect(err).To(Not(HaveOccurred()))
	// nil -> set fails
	stage = Immutable(field.NewPath("Bar"), fakeObjectWithPointer{Bar: nil}, fakeObjectWithPointer{Bar: new("a")})
	_, err = runStageThroughManager(t, stage, operation.Update)
	validateInvalidError(g, err, "Bar")
}

func TestImmutable_NilVersusEmptySlice(t *testing.T) {
	g := NewWithT(t)
	// nil -> empty slice succeeds as they are semantically the same
	stage := Immutable(field.NewPath("Boom"), fakeObjectWithSlice{Boom: nil}, fakeObjectWithSlice{Boom: []string{}})
	_, err := runStageThroughManager(t, stage, operation.Update)
	g.Expect(err).To(Not(HaveOccurred()))
	// empty slice -> nil succeeds as they are semantically the same
	stage = Immutable(field.NewPath("Boom"), fakeObjectWithSlice{Boom: []string{}}, fakeObjectWithSlice{Boom: nil})
	_, err = runStageThroughManager(t, stage, operation.Update)
	g.Expect(err).To(Not(HaveOccurred()))
	// slice -> a different slice fails
	stage = Immutable(field.NewPath("Boom"), fakeObjectWithSlice{Boom: []string{"a", "b", "c"}}, fakeObjectWithSlice{Boom: []string{"c"}})
	_, err = runStageThroughManager(t, stage, operation.Update)
	validateInvalidError(g, err, "Boom")
}

func TestNoUnsetPointer(t *testing.T) {
	type testCase struct {
		name    string
		oldVal  *string
		newVal  *string
		wantErr bool
	}
	tests := []testCase{
		{
			name:    "update changed produces error",
			oldVal:  new("a"),
			newVal:  nil,
			wantErr: true,
		},
		{
			name:    "nil to set passes",
			oldVal:  nil,
			newVal:  new("a"),
			wantErr: false,
		},
		{
			name:    "modification passes",
			oldVal:  new("a"),
			newVal:  new("b"),
			wantErr: false,
		},
		{
			name:    "nil -> nil does nothing as it's unchanged",
			oldVal:  nil,
			newVal:  nil,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			stage := NoUnsetPointer(field.NewPath("foo"), tt.oldVal, tt.newVal)
			_, err := runStageThroughManager(t, stage, operation.Update)
			if !tt.wantErr {
				g.Expect(err).To(Not(HaveOccurred()))
			} else {
				g.Expect(err).To(HaveOccurred())
			}
		})
	}
}

func TestWholeSpecImmutable(t *testing.T) {
	type testCase struct {
		name    string
		oldVal  fakeObjectForSpecImmutable
		newVal  fakeObjectForSpecImmutable
		opType  operation.Type
		wantErr bool
	}
	tests := []testCase{
		{
			name: "update changed produces error",
			oldVal: fakeObjectForSpecImmutable{
				Name: "foo",
				Size: 2,
			},
			newVal: fakeObjectForSpecImmutable{
				Name: "foo",
				Size: 19,
			},
			wantErr: true,
			opType:  operation.Update,
		},
		{
			name: "equal objects are ok",
			oldVal: fakeObjectForSpecImmutable{
				Name: "foo",
				Size: 2,
			},
			newVal: fakeObjectForSpecImmutable{
				Name: "foo",
				Size: 2,
			},
			wantErr: false,
			opType:  operation.Update,
		},
		{
			name:   "create passes vacuously",
			oldVal: fakeObjectForSpecImmutable{},
			newVal: fakeObjectForSpecImmutable{
				Name: "foo",
				Size: 2,
			},
			wantErr: false,
			opType:  operation.Create,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			stage := WholeSpecImmutable(field.NewPath("spec"), tt.oldVal, tt.newVal)
			_, err := runStageThroughManager(t, stage, tt.opType)
			if !tt.wantErr {
				g.Expect(err).To(Not(HaveOccurred()))
			} else {
				validateInvalidError(g, err, "spec")
			}
		})
	}
}

func TestUnsetWhen(t *testing.T) {
	type testCase struct {
		name      string
		condition bool
		opType    operation.Type
		oldVal    *string
		newVal    *string
		wantErr   bool
	}
	tests := []testCase{
		{
			name:      "true condition while moving from nil -> set errors",
			condition: true,
			opType:    operation.Update,
			oldVal:    nil,
			newVal:    new("a"),
			wantErr:   true,
		},
		{
			name:      "false condition while field is set passes",
			condition: false,
			opType:    operation.Update,
			oldVal:    new("a"),
			newVal:    new("b"),
			wantErr:   false,
		},
		{
			name:      "true condition, set -> nil passes",
			condition: true,
			opType:    operation.Update,
			oldVal:    new("a"),
			newVal:    nil,
			wantErr:   false,
		},
		{
			name:      "unchanged on update skips",
			condition: true,
			opType:    operation.Update,
			oldVal:    new("a"),
			newVal:    new("a"),
			wantErr:   false,
		},
		{
			name:      "create with condition and field set errors",
			condition: true,
			opType:    operation.Create,
			oldVal:    nil,
			newVal:    new("a"),
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			stage := UnsetWhen(field.NewPath("spec"), tt.oldVal, tt.newVal, tt.condition, "this shouldn't work")
			_, err := runStageThroughManager(t, stage, tt.opType)
			if !tt.wantErr {
				g.Expect(err).To(Not(HaveOccurred()))
			} else {
				validateInvalidError(g, err, "spec")
			}
		})
	}
}

func TestValid(t *testing.T) {
	type testCase struct {
		name        string
		opType      operation.Type
		oldVal      *fakeWithValidate
		newVal      *fakeWithValidate
		wantErrPath string
	}
	tests := []testCase{
		{
			name:        "nil gives none",
			opType:      operation.Update,
			oldVal:      &fakeWithValidate{Name: "foo"},
			newVal:      nil,
			wantErrPath: "",
		},
		{
			name:        "valid gives none",
			opType:      operation.Update,
			oldVal:      &fakeWithValidate{Name: "foo"},
			newVal:      &fakeWithValidate{Name: "bar"},
			wantErrPath: "",
		},
		{
			name:        "invalid gives single error message",
			opType:      operation.Update,
			oldVal:      &fakeWithValidate{Name: "foo"},
			newVal:      &fakeWithValidate{Name: ""},
			wantErrPath: "Name",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			stage := Valid(field.NewPath("Name"), tt.oldVal, tt.newVal)
			_, err := runStageThroughManager(t, stage, tt.opType)
			if tt.wantErrPath == "" {
				g.Expect(err).To(Not(HaveOccurred()))
			} else {
				validateInvalidError(g, err, "Name")
			}
		})
	}
}
