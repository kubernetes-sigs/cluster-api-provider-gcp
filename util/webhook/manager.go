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

	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/operation"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/cluster-api/util/topology"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// Result contains the result of having run a stage including its errors and any warnings generated.
type Result struct {
	Errors   field.ErrorList
	Warnings admission.Warnings
}

func (r *Result) merge(r1 Result) {
	r.Errors = append(r.Errors, r1.Errors...)
	r.Warnings = append(r.Warnings, r1.Warnings...)
}

// Stage is a small interface that explains the functions stages need to implement.
type Stage interface {
	// Changed is a function that tells the stage if the underlying object has changed or not
	Changed() bool
	// Run computes the stages result for a given operation and produces a Result object
	Run(ctx context.Context, op operation.Operation) Result
}

// Check is the specification of what a webhook check looks like
type Check[T any] func(ctx context.Context, op operation.Operation, path *field.Path, newVal, oldVal T) Result

type fieldStage[T any] struct {
	path  *field.Path
	old   T
	new   T
	check Check[T]
}

func (f fieldStage[T]) Changed() bool {
	return !equality.Semantic.DeepEqual(f.old, f.new)
}

func (f fieldStage[T]) Run(ctx context.Context, op operation.Operation) Result {
	return f.check(ctx, op, f.path, f.new, f.old)
}

// Field is the constructor for a field object so it can be checked by the webhooks
func Field[T any](path *field.Path, oldVal, newVal T, check Check[T]) Stage {
	return fieldStage[T]{
		path:  path,
		old:   oldVal,
		new:   newVal,
		check: check,
	}
}

// Manager is responsible for running all the checks against an object and producing an aggregate result
type Manager struct {
	op        operation.Operation
	groupKind schema.GroupKind
	name      string
	dryRun    bool
}

// NewManager is the constructor for Manager
func NewManager(ctx context.Context, op operation.Operation, gk schema.GroupKind, obj client.Object) *Manager {
	dryRunReq := false
	req, err := admission.RequestFromContext(ctx)
	// Only check the request if we succeeded in pulling it out of the context. Otherwise, use the default false value.
	if err == nil {
		dryRunReq = topology.IsDryRunRequest(req, obj)
	}
	dryRun := op.Type == operation.Update && dryRunReq
	return &Manager{op, gk, obj.GetName(), dryRun}
}

// Run runs the set of stages using the data contained in the Manager struct to produce an outcome as to whether the
// webhook is accepted or rejected.
func (m *Manager) Run(ctx context.Context, stages ...Stage) (admission.Warnings, error) {
	res := Result{}
	op := m.op
	if m.dryRun {
		op.Type = operation.Create
	}
	for _, stage := range stages {
		if op.Type == operation.Create || stage.Changed() {
			res.merge(stage.Run(ctx, op))
		}
	}

	if len(res.Errors) == 0 {
		return res.Warnings, nil
	}

	return res.Warnings, apierrors.NewInvalid(m.groupKind, m.name, res.Errors)
}
