/*
Copyright 2027 The Kubernetes Authors.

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

package loadbalancers

import (
	"context"
	"fmt"
	"time"

	k8scloud "github.com/GoogleCloudPlatform/k8s-cloud-provider/pkg/cloud"
	"github.com/GoogleCloudPlatform/k8s-cloud-provider/pkg/cloud/meta"
	"google.golang.org/api/compute/v1"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// backendServiceInsertTimeout bounds the creation of a backend service, including
// waiting for the GCP operation. Without it a stalled call blocks until the
// reconcile timeout, which defaults to 90 minutes.
const backendServiceInsertTimeout = 5 * time.Minute

// insertObserver records whether the insert request was accepted by the GCP API,
// which separates a stalled request from an operation that never completes.
type insertObserver struct {
	accepted bool
}

var _ k8scloud.CallObserver = &insertObserver{}

// Start implements cloud.CallObserver.
func (o *insertObserver) Start(context.Context, *k8scloud.RateLimitKey) {}

// End implements cloud.CallObserver. It is called once the insert request returns,
// before waiting for the resulting operation.
func (o *insertObserver) End(ctx context.Context, _ *k8scloud.RateLimitKey, err error) {
	if err != nil {
		return
	}
	o.accepted = true
	log.FromContext(ctx).V(2).Info("Backendservice insert accepted, waiting for operation to complete")
}

// insertBackendService creates a backend service, giving up after
// backendServiceInsertTimeout so that the reconciler reports the error and retries.
// Giving up does not cancel the operation in GCP: the retry looks the backend
// service up again before trying to create it.
func insertBackendService(ctx context.Context, client backendservicesInterface, key *meta.Key, spec *compute.BackendService) error {
	log := log.FromContext(ctx).WithValues("name", key.Name)
	observer := &insertObserver{}

	insertCtx, cancel := context.WithTimeout(k8scloud.WithCallObserver(ctx, observer), backendServiceInsertTimeout)
	defer cancel()

	start := time.Now()
	err := client.Insert(insertCtx, key, spec)
	elapsed := time.Since(start).Round(time.Millisecond)
	if err == nil {
		log.V(2).Info("Created backendservice", "elapsed", elapsed.String())
		return nil
	}

	// Only report a stall when our own deadline expired, not when the caller's context ended.
	if insertCtx.Err() != nil && ctx.Err() == nil {
		stage := "insert request to return"
		if observer.accepted {
			stage = "insert operation to complete"
		}
		return fmt.Errorf("timed out after %s waiting for backendservice %q %s: %w", elapsed, key.Name, stage, err)
	}

	return err
}
