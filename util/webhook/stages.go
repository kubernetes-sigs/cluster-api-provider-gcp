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

	"k8s.io/apimachinery/pkg/api/operation"
	"k8s.io/apimachinery/pkg/api/validate"
	"k8s.io/apimachinery/pkg/util/diff"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

// Immutable returns a stage that rejects changes on a specific path
func Immutable[T any](path *field.Path, oldVal, newVal T) Stage {
	return Field(path, oldVal, newVal,
		func(ctx context.Context, op operation.Operation, path *field.Path, newVal, oldVal T) Result {
			return Result{Errors: validate.Immutable(ctx, op, path, newVal, oldVal)}
		})
}

// NoUnsetPointer enforces that you can't clear a pointer that is set
func NoUnsetPointer[T any](path *field.Path, oldVal, newVal *T) Stage {
	return Field(path, oldVal, newVal,
		func(ctx context.Context, op operation.Operation, path *field.Path, newVal, oldVal *T) Result {
			return Result{Errors: validate.UpdatePointer(ctx, op, path, newVal, oldVal, validate.NoUnset)}
		})
}

// WholeSpecImmutable checks whether any part of the schema is being updated and errors if so
func WholeSpecImmutable[T any](path *field.Path, oldVal, newVal T) Stage {
	return Field(path, oldVal, newVal,
		func(_ context.Context, op operation.Operation, path *field.Path, newVal, oldVal T) Result {
			if op.Type == operation.Update {
				computedDiff := diff.Diff(oldVal, newVal)
				return Result{Errors: field.ErrorList{field.Invalid(path, nil, "field is immutable: "+computedDiff).WithOrigin("immutable")}}
			}
			return Result{}
		})
}

// UnsetWhen enforces that the path is unset when condition is true
func UnsetWhen[T any](path *field.Path, oldVal, newVal *T, condition bool, message string) Stage {
	return Field(path, oldVal, newVal,
		func(ctx context.Context, op operation.Operation, path *field.Path, newVal, oldVal *T) Result {
			if !condition {
				return Result{}
			}
			return Result{Errors: validate.ForbiddenPointer(ctx, op, path, newVal, oldVal).PrefixDetail(message)}
		})
}

// Valid calls the types internal validate function on the new value, and skips any
// `nil`s.
func Valid[T any, P interface {
	*T
	Validate() error
}](path *field.Path, oldVal, newVal P) Stage {
	return Field(path, oldVal, newVal,
		func(_ context.Context, _ operation.Operation, path *field.Path, newVal, _ P) Result {
			if newVal == nil {
				return Result{}
			}
			validateRes := newVal.Validate()
			if validateRes == nil {
				return Result{}
			}
			return Result{Errors: field.ErrorList{field.Invalid(path, nil, validateRes.Error())}}
		})
}
