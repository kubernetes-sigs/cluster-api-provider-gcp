/*
Copyright The Kubernetes Authors.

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

package controllers

import (
	"errors"
	"testing"
	"time"

	"github.com/go-logr/logr"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/cluster-api-provider-gcp/cloud/services/shared"
	infrav1exp "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/util/reconciler"
)

func Test_calculateTagBindingConditionAndRequeue(t *testing.T) {
	tests := []struct {
		name            string
		err             error
		wantedCondition metav1.Condition
		wantedDuration  time.Duration
	}{
		{
			name: "nil error",
			err:  nil,
			wantedCondition: metav1.Condition{
				Type:   infrav1exp.GCPManagedClusterTagBindingsReadyCondition,
				Status: metav1.ConditionTrue,
				Reason: infrav1exp.TagBindingBoundReason,
			},
			wantedDuration: 0,
		},
		{
			name: "only conflicts",
			err: shared.TagClusterError{Conflicts: []shared.ConflictResult{
				{
					TagValue:      "foo",
					ConflictError: errors.New("there was a conflict"),
				},
			}},
			wantedCondition: metav1.Condition{
				Type:   infrav1exp.GCPManagedClusterTagBindingsReadyCondition,
				Status: metav1.ConditionFalse,
				Reason: infrav1exp.TagBindingConflictReason,
			},
			wantedDuration: reconciler.DefaultRetryTime,
		},
		{
			name: "only failures",
			err: shared.TagClusterError{Failures: []error{
				errors.New("there was a failure"),
			}},
			wantedCondition: metav1.Condition{
				Type:   infrav1exp.GCPManagedClusterTagBindingsReadyCondition,
				Status: metav1.ConditionFalse,
				Reason: infrav1exp.TagBindingFailedReason,
			},
			wantedDuration: reconciler.DefaultRetryTime,
		},
		{
			name: "failure beats conflicts",
			err: shared.TagClusterError{Failures: []error{
				errors.New("there was a failure"),
			}, Conflicts: []shared.ConflictResult{
				{
					TagValue:      "foo",
					ConflictError: errors.New("there was a conflict"),
				},
			}},
			wantedCondition: metav1.Condition{
				Type:   infrav1exp.GCPManagedClusterTagBindingsReadyCondition,
				Status: metav1.ConditionFalse,
				Reason: infrav1exp.TagBindingFailedReason,
			},
			wantedDuration: reconciler.DefaultRetryTime,
		},
		{
			name: "plain error",
			err:  errors.New("some other different error"),
			wantedCondition: metav1.Condition{
				Type:   infrav1exp.GCPManagedClusterTagBindingsReadyCondition,
				Status: metav1.ConditionFalse,
				Reason: infrav1exp.TagBindingFailedReason,
			},
			wantedDuration: reconciler.DefaultRetryTime,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			fakeLogger := logr.Discard()
			gotCond, gotRequeue := calculateTagBindingConditionAndRequeue(tt.err, &fakeLogger)
			g.Expect(gotCond).To(MatchFields(IgnoreExtras, Fields{
				"Type":   Equal(tt.wantedCondition.Type),
				"Status": Equal(tt.wantedCondition.Status),
				"Reason": Equal(tt.wantedCondition.Reason),
			}))
			g.Expect(gotRequeue).To(Equal(tt.wantedDuration))
		})
	}
}
