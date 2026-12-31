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
	"time"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/cluster-api-provider-gcp/cloud/services/shared"
	infrav1exp "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/util/reconciler"
)

// calculateTagBindingConditionAndRequeue takes an error and works out the appropriate condition to set and how
// long to requeue for as a result
func calculateTagBindingConditionAndRequeue(err error, log *logr.Logger) (metav1.Condition, time.Duration) {
	if err != nil {
		log.Error(err, "Error tagging GKE cluster")
		requeueAfter := reconciler.DefaultRetryTime
		reason := infrav1exp.TagBindingFailedReason
		if result, ok := errors.AsType[shared.TagClusterError](err); ok && len(result.Failures) == 0 && len(result.Conflicts) > 0 {
			reason = infrav1exp.TagBindingConflictReason
		}
		return metav1.Condition{
			Type:    infrav1exp.GCPManagedClusterTagBindingsReadyCondition,
			Status:  metav1.ConditionFalse,
			Reason:  reason,
			Message: err.Error(),
		}, requeueAfter
	}
	return metav1.Condition{
		Type:   infrav1exp.GCPManagedClusterTagBindingsReadyCondition,
		Status: metav1.ConditionTrue,
		Reason: infrav1exp.TagBindingBoundReason,
	}, time.Duration(0)
}
