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

package controllers

import (
	"context"
	"testing"

	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clusterv1beta1 "sigs.k8s.io/cluster-api/api/core/v1beta1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	v1beta1conditions "sigs.k8s.io/cluster-api/util/deprecated/v1beta1/conditions"
	v1beta2conditions "sigs.k8s.io/cluster-api/util/deprecated/v1beta1/conditions/v1beta2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	infrav1exp "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
)

// TestReconcileControlPlaneNotReadyPersistsConditions covers the
// control-plane-not-ready branch of GCPManagedMachinePool reconciliation.
// The conditions set there must reach the API server even though no
// ManagedMachinePoolScope (and its deferred Close) exists on that path.
func TestReconcileControlPlaneNotReadyPersistsConditions(t *testing.T) {
	g := NewWithT(t)

	const (
		namespace = "default"
		poolName  = "test-gcpmmp"
	)

	scheme := runtime.NewScheme()
	g.Expect(infrav1exp.AddToScheme(scheme)).To(Succeed())
	g.Expect(clusterv1.AddToScheme(scheme)).To(Succeed())

	key := client.ObjectKey{Namespace: namespace, Name: poolName}
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithStatusSubresource(&infrav1exp.GCPManagedMachinePool{}).
		WithObjects(
			&infrav1exp.GCPManagedMachinePool{
				ObjectMeta: metav1.ObjectMeta{
					Name:      poolName,
					Namespace: namespace,
					OwnerReferences: []metav1.OwnerReference{
						{
							APIVersion: clusterv1.GroupVersion.String(),
							Kind:       "MachinePool",
							Name:       "test-mp",
						},
					},
				},
			},
			&clusterv1.MachinePool{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-mp",
					Namespace: namespace,
					Labels: map[string]string{
						clusterv1.ClusterNameLabel: "test-cluster",
					},
				},
			},
			&clusterv1.Cluster{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-cluster",
					Namespace: namespace,
				},
				Spec: clusterv1.ClusterSpec{
					InfrastructureRef: clusterv1.ContractVersionedObjectReference{Name: "test-gcpmanagedcluster"},
					ControlPlaneRef:   clusterv1.ContractVersionedObjectReference{Name: "test-gcpmanagedcontrolplane"},
				},
			},
			&infrav1exp.GCPManagedCluster{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-gcpmanagedcluster",
					Namespace: namespace,
				},
			},
			&infrav1exp.GCPManagedControlPlane{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-gcpmanagedcontrolplane",
					Namespace: namespace,
				},
				// Status.Ready stays false: the control plane is not ready.
			},
		).Build()

	r := &GCPManagedMachinePoolReconciler{Client: c}
	result, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(result).To(Equal(ctrl.Result{}))

	// Re-fetch the object to prove the conditions were persisted, rather
	// than only set on the in-memory copy used during reconciliation.
	fresh := &infrav1exp.GCPManagedMachinePool{}
	g.Expect(c.Get(context.Background(), key, fresh)).To(Succeed())

	v1beta1Cond := v1beta1conditions.Get(fresh, infrav1exp.GKEMachinePoolReadyCondition)
	g.Expect(v1beta1Cond).NotTo(BeNil(), "expected v1beta1 GKEMachinePoolReady condition to be persisted")
	g.Expect(v1beta1Cond.Status).To(Equal(corev1.ConditionFalse))
	g.Expect(v1beta1Cond.Reason).To(Equal(infrav1exp.WaitingForGKEControlPlaneReason))
	g.Expect(v1beta1Cond.Severity).To(Equal(clusterv1beta1.ConditionSeverityInfo))

	for _, condType := range []string{
		infrav1exp.GCPManagedMachinePoolReadyCondition,
		infrav1exp.GCPManagedMachinePoolGKEMachinePoolReadyCondition,
	} {
		v1beta2Cond := v1beta2conditions.Get(fresh, condType)
		g.Expect(v1beta2Cond).NotTo(BeNil(), "expected v1beta2 condition %q to be persisted", condType)
		g.Expect(v1beta2Cond.Status).To(Equal(metav1.ConditionFalse))
		g.Expect(v1beta2Cond.Reason).To(Equal(infrav1exp.WaitingForGKEControlPlaneReason))
	}
}
