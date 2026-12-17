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

package webhooks

import (
	"context"
	"errors"
	"maps"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
	expinfrav1 "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type dryRunTestEntry struct {
	name         string
	constructor  func() client.Object
	mutate       func(obj client.Object)
	errorMatcher types.GomegaMatcher
}

type validationTestEntry struct {
	name        string
	constructor func() client.Object
	invalidate  func(obj client.Object)
}

func createUnstructuredObject(obj client.Object, annotate bool) *unstructured.Unstructured {
	u, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
	Expect(err).To(Not(HaveOccurred()))
	gvk, err := k8sClient.GroupVersionKindFor(obj)
	Expect(err).To(Not(HaveOccurred()))
	u["apiVersion"] = gvk.GroupVersion().String()
	u["kind"] = gvk.Kind
	unstructured.RemoveNestedField(u, "metadata", "managedFields")
	unstructured.RemoveNestedField(u, "metadata", "resourceVersion")
	unstructured.RemoveNestedField(u, "metadata", "uid")
	unstructured.RemoveNestedField(u, "metadata", "creationTimestamp")
	result := unstructured.Unstructured{Object: u}
	if annotate {
		annotations := map[string]string{
			clusterv1.TopologyDryRunAnnotation: "true",
		}
		maps.Copy(annotations, result.GetAnnotations())
		result.SetAnnotations(annotations)
	}
	return &result
}

func applyChange(ctx context.Context, obj client.Object, annotate, dryRun bool) error {
	u := createUnstructuredObject(obj, annotate)

	options := []client.ApplyOption{client.ForceOwnership, client.FieldOwner("cluster-api-gcp")}
	if dryRun {
		options = append(options, client.DryRunAll)
	}

	return k8sClient.Apply(ctx, client.ApplyConfigurationFromUnstructured(u), options...)
}

var _ = Describe("Webhook Dry Run Tests", func() {
	DescribeTableSubtree("All webhooks run dry-runs correctly", func(dryRunEntry dryRunTestEntry) {
		Describe(dryRunEntry.name, func() {
			var obj client.Object

			BeforeEach(func(ctx SpecContext) {
				obj = dryRunEntry.constructor()
				err := k8sClient.Create(ctx, obj)
				Expect(err).To(Not(HaveOccurred()))
			})

			It("rejects a plain update", func(ctx SpecContext) {
				dryRunEntry.mutate(obj)
				err := k8sClient.Update(ctx, obj)
				Expect(err).To(dryRunEntry.errorMatcher)
			})
			It("succeeds when using dry-run SSA and dry-run annotation is used", func(ctx SpecContext) {
				dryRunEntry.mutate(obj)
				err := applyChange(ctx, obj, true, true)
				Expect(err).To(Not(HaveOccurred()))
			})
			It("rejects request when using dry-run SSA but no annotation is used", func(ctx SpecContext) {
				dryRunEntry.mutate(obj)
				err := applyChange(ctx, obj, false, true)
				Expect(err).To(dryRunEntry.errorMatcher)
			})
			It("rejects request when using non-dry-run SSA and annotation is used", func(ctx SpecContext) {
				dryRunEntry.mutate(obj)
				err := applyChange(ctx, obj, true, false)
				Expect(err).To(dryRunEntry.errorMatcher)
			})
		})
	},
		Entry("GCPClusterTemplate", dryRunTestEntry{
			name: "GCPClusterTemplate",
			constructor: func() client.Object {
				return &infrav1.GCPClusterTemplate{
					ObjectMeta: metav1.ObjectMeta{
						GenerateName: "cluster-template-",
						Namespace:    "default",
					},
					Spec: infrav1.GCPClusterTemplateSpec{
						Template: infrav1.GCPClusterTemplateResource{
							Spec: infrav1.GCPClusterSpec{
								Project: "my-proj",
								Region:  "us-central1",
							},
						},
					},
				}
			},
			mutate: func(obj client.Object) {
				obj.(*infrav1.GCPClusterTemplate).Spec.Template.Spec.Project = "my-new-proj"
			},
			errorMatcher: MatchError(apierrors.IsBadRequest, "be a BadRequest (400)"),
		}),
		Entry("GCPManagedClusterTemplate", dryRunTestEntry{
			name: "GCPManagedClusterTemplate",
			constructor: func() client.Object {
				return &expinfrav1.GCPManagedClusterTemplate{
					ObjectMeta: metav1.ObjectMeta{
						GenerateName: "cluster-template-",
						Namespace:    "default",
					},
					Spec: expinfrav1.GCPManagedClusterTemplateSpec{
						Template: expinfrav1.GCPManagedClusterTemplateResource{
							Spec: expinfrav1.GCPManagedClusterTemplateResourceSpec{
								Project: "my-proj",
								Region:  "us-central1",
							},
						},
					},
				}
			},
			mutate: func(obj client.Object) {
				obj.(*expinfrav1.GCPManagedClusterTemplate).Spec.Template.Spec.Project = "my-new-proj"
			},
			errorMatcher: MatchError(apierrors.IsBadRequest, "be a BadRequest (400)"),
		}),
		Entry("GCPMachineTemplate", dryRunTestEntry{
			name: "GCPMachineTemplate",
			constructor: func() client.Object {
				return &infrav1.GCPMachineTemplate{
					ObjectMeta: metav1.ObjectMeta{
						GenerateName: "machine-template-",
						Namespace:    "default",
					},
					Spec: infrav1.GCPMachineTemplateSpec{
						Template: infrav1.GCPMachineTemplateResource{
							Spec: infrav1.GCPMachineSpec{
								InstanceType: "n1-standard-2",
							},
						},
					},
				}
			},
			mutate: func(obj client.Object) {
				obj.(*infrav1.GCPMachineTemplate).Spec.Template.Spec.InstanceType = "n1-standard-16"
			},
			errorMatcher: MatchError(apierrors.IsInvalid, "be Invalid (422)"),
		}),
		Entry("GCPManagedControlPlaneTemplate", dryRunTestEntry{
			name: "GCPManagedControlPlaneTemplate",
			constructor: func() client.Object {
				return &expinfrav1.GCPManagedControlPlaneTemplate{
					ObjectMeta: metav1.ObjectMeta{
						GenerateName: "control-plane-template-",
						Namespace:    "default",
					},
					Spec: expinfrav1.GCPManagedControlPlaneTemplateSpec{
						Template: expinfrav1.GCPManagedControlPlaneTemplateResource{
							Spec: expinfrav1.GCPManagedControlPlaneTemplateResourceSpec{
								GCPManagedControlPlaneClassSpec: expinfrav1.GCPManagedControlPlaneClassSpec{
									Project: "my-proj",
								},
							},
						},
					},
				}
			},
			mutate: func(obj client.Object) {
				obj.(*expinfrav1.GCPManagedControlPlaneTemplate).Spec.Template.Spec.Project = "my-proj-2"
			},
			errorMatcher: MatchError(apierrors.IsInvalid, "be Invalid (422)"),
		}),
		Entry("GCPManagedMachinePoolTemplate", dryRunTestEntry{
			name: "GCPManagedMachinePoolTemplate",
			constructor: func() client.Object {
				return &expinfrav1.GCPManagedMachinePoolTemplate{
					ObjectMeta: metav1.ObjectMeta{
						GenerateName: "managed-machine-pool-",
						Namespace:    "default",
					},
					Spec: expinfrav1.GCPManagedMachinePoolTemplateSpec{
						Template: expinfrav1.GCPManagedMachinePoolTemplateResource{
							Spec: expinfrav1.GCPManagedMachinePoolTemplateResourceSpec{
								GCPManagedMachinePoolClassSpec: expinfrav1.GCPManagedMachinePoolClassSpec{
									NodePoolName: "my-pool",
								},
							},
						},
					},
				}
			},
			mutate: func(obj client.Object) {
				obj.(*expinfrav1.GCPManagedMachinePoolTemplate).Spec.Template.Spec.NodePoolName = "my-pool-2"
			},
			errorMatcher: MatchError(apierrors.IsInvalid, "be Invalid (422)"),
		}),
	)
	DescribeTableSubtree("Validation still runs during a dry-run", func(validationTestEntry validationTestEntry) {
		Describe(validationTestEntry.name, func() {
			var obj client.Object

			BeforeEach(func(ctx SpecContext) {
				obj = validationTestEntry.constructor()
				err := k8sClient.Create(ctx, obj)
				Expect(err).To(Not(HaveOccurred()))
			})

			It("rejects an update for non-immutability reasons", func(ctx SpecContext) {
				validationTestEntry.invalidate(obj)
				err := applyChange(ctx, obj, true, true)
				Expect(err).To(MatchError(apierrors.IsInvalid, "be Invalid (422)"))
			})
		})
	},
		Entry("GCPManagedControlPlaneTemplate - Autopilot Enabled/LoggingService Valid", validationTestEntry{
			name: "GCPManagedControlPlaneTemplate - Autopilot Enabled/LoggingService Valid",
			constructor: func() client.Object {
				return &expinfrav1.GCPManagedControlPlaneTemplate{
					ObjectMeta: metav1.ObjectMeta{
						GenerateName: "control-plane-template-",
						Namespace:    "default",
					},
					Spec: expinfrav1.GCPManagedControlPlaneTemplateSpec{
						Template: expinfrav1.GCPManagedControlPlaneTemplateResource{
							Spec: expinfrav1.GCPManagedControlPlaneTemplateResourceSpec{
								GCPManagedControlPlaneClassSpec: expinfrav1.GCPManagedControlPlaneClassSpec{
									Project:         "my-proj",
									Location:        "us-central1",
									EnableAutopilot: true,
									ReleaseChannel:  new(expinfrav1.Regular),
								},
							},
						},
					},
				}
			},
			invalidate: func(obj client.Object) {
				obj.(*expinfrav1.GCPManagedControlPlaneTemplate).Spec.Template.Spec.LoggingService = new(expinfrav1.LoggingService("logging.googleapis.com/kubernetes"))
			},
		}),
		Entry("GCPManagedControlPlaneTemplate - Invalid LoggingService", validationTestEntry{
			name: "GCPManagedControlPlaneTemplate - Invalid LoggingService",
			constructor: func() client.Object {
				return &expinfrav1.GCPManagedControlPlaneTemplate{
					ObjectMeta: metav1.ObjectMeta{
						GenerateName: "control-plane-template-",
						Namespace:    "default",
					},
					Spec: expinfrav1.GCPManagedControlPlaneTemplateSpec{
						Template: expinfrav1.GCPManagedControlPlaneTemplateResource{
							Spec: expinfrav1.GCPManagedControlPlaneTemplateResourceSpec{
								GCPManagedControlPlaneClassSpec: expinfrav1.GCPManagedControlPlaneClassSpec{
									Project:  "my-proj",
									Location: "us-central1",
								},
							},
						},
					},
				}
			},
			invalidate: func(obj client.Object) {
				obj.(*expinfrav1.GCPManagedControlPlaneTemplate).Spec.Template.Spec.LoggingService = new(expinfrav1.LoggingService("bogus"))
			},
		}),
		Entry("GCPManagedMachinePoolTemplate - Invalid Scaling Policy", validationTestEntry{
			name: "GCPManagedMachinePoolTemplate - Invalid Scaling Policy",
			constructor: func() client.Object {
				return &expinfrav1.GCPManagedMachinePoolTemplate{
					ObjectMeta: metav1.ObjectMeta{
						GenerateName: "managed-machine-pool-",
						Namespace:    "default",
					},
					Spec: expinfrav1.GCPManagedMachinePoolTemplateSpec{
						Template: expinfrav1.GCPManagedMachinePoolTemplateResource{
							Spec: expinfrav1.GCPManagedMachinePoolTemplateResourceSpec{
								GCPManagedMachinePoolClassSpec: expinfrav1.GCPManagedMachinePoolClassSpec{
									NodePoolName: "my-pool",
								},
							},
						},
					},
				}
			},
			invalidate: func(obj client.Object) {
				obj.(*expinfrav1.GCPManagedMachinePoolTemplate).Spec.Template.Spec.Scaling = &expinfrav1.NodePoolAutoScaling{
					MinCount: new(int32(5)),
					MaxCount: new(int32(3)),
				}
			},
		}))
})

var _ = Describe("Webhook CEL Tests", func() {
	DescribeTable("Reservation Affinity is properly dealt with", func(ctx context.Context, ra infrav1.ReservationAffinity, errorField string, messageFragment string) {
		mmp := expinfrav1.GCPManagedMachinePool{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "test-",
				Namespace:    "default",
			},
			Spec: expinfrav1.GCPManagedMachinePoolSpec{
				GCPManagedMachinePoolClassSpec: expinfrav1.GCPManagedMachinePoolClassSpec{
					ReservationAffinity: &ra,
				},
			},
		}
		err := k8sClient.Create(ctx, &mmp)
		if errorField == "" {
			Expect(err).NotTo(HaveOccurred())
			return
		}
		Expect(apierrors.IsInvalid(err)).To(BeTrue())
		var causeErr *apierrors.StatusError
		Expect(errors.As(err, &causeErr)).To(BeTrue())
		Expect(causeErr.ErrStatus.Details.Causes).To(ContainElement(And(
			HaveField("Field", errorField), HaveField("Message", ContainSubstring(messageFragment)))))
	},
		Entry("NO_RESERVATION accepted", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeNoReservation,
		}, nil, ""),
		Entry("ANY_RESERVATION accepted", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeAnyReservation,
		}, nil, ""),
		Entry("ANY_RESERVATION_THEN_FAIL accepted", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeAnyReservationThenFail,
		}, nil, ""),
		Entry("SPECIFIC_RESERVATION accepted with keys and values", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeSpecificReservation,
			Key:                    infrav1.ReservationKeyReservationName,
			Values: []string{
				"my_reservation",
			},
		}, nil, ""),
		Entry("SPECIFIC_RESERVATION with no key is rejected", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeSpecificReservation,
			Values: []string{
				"my_reservation",
			},
		}, "spec.reservationAffinity", "must also be specified"),
		Entry("SPECIFIC_RESERVATION with no values is rejected", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeSpecificReservation,
			Key:                    infrav1.ReservationKeyReservationName,
		}, "spec.reservationAffinity", "must also be specified"),
		Entry("SPECIFIC_RESERVATION with empty values is rejected", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeSpecificReservation,
			Key:                    infrav1.ReservationKeyReservationName,
			Values:                 make([]string, 0),
		}, "spec.reservationAffinity", "must also be specified"),
		Entry("SPECIFIC_RESERVATION with values that only have empty string is rejected", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeSpecificReservation,
			Key:                    infrav1.ReservationKeyReservationName,
			Values:                 []string{""},
		}, "spec.reservationAffinity", "must also be specified"),
		Entry("SPECIFIC_RESERVATION with key that is not the allowed value is rejected", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeSpecificReservation,
			Key:                    "my special key",
			Values:                 []string{"my-reservation"},
		}, "spec.reservationAffinity.key", "Unsupported value"),
		Entry("ANY_RESERVATION with only values is rejected", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeAnyReservation,
			Values:                 []string{"a", "b", "c'"},
		}, "spec.reservationAffinity", "not valid without using"),
		Entry("ANY_RESERVATION with only key is rejected", infrav1.ReservationAffinity{
			ConsumeReservationType: infrav1.ReservationConsumeTypeAnyReservation,
			Key:                    infrav1.ReservationKeyReservationName,
		}, "spec.reservationAffinity", "not valid without using"),
	)

	DescribeTable("Load balancer health checks are properly dealt with", func(ctx context.Context, hc infrav1.LoadBalancerHealthCheck, errorField string, messageFragment string) {
		cluster := infrav1.GCPCluster{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "test-",
				Namespace:    "default",
			},
			Spec: infrav1.GCPClusterSpec{
				Project: "test-project",
				Region:  "us-central1",
				LoadBalancer: infrav1.LoadBalancerSpec{
					HealthCheck: &hc,
				},
			},
		}
		expectedProtocol := ptr.Deref(hc.Protocol, infrav1.HealthCheckProtocolHTTPS)
		err := k8sClient.Create(ctx, &cluster)
		if errorField == "" {
			Expect(err).NotTo(HaveOccurred())
			Expect(cluster.Spec.LoadBalancer.HealthCheck.Protocol).To(Equal(ptr.To(expectedProtocol)))
			return
		}
		Expect(apierrors.IsInvalid(err)).To(BeTrue(), "actual error was '%v'", err)
		var causeErr *apierrors.StatusError
		Expect(errors.As(err, &causeErr)).To(BeTrue())
		Expect(causeErr.ErrStatus.Details.Causes).To(ContainElement(And(
			HaveField("Field", errorField), HaveField("Message", ContainSubstring(messageFragment)))))
	},
		Entry("defaults are accepted", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
		}, "", ""),
		Entry("timeoutSec lower than checkIntervalSec is accepted", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         2,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
		}, "", ""),
		Entry("TCP protocol without requestPath is accepted", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
			Protocol:           ptr.To(infrav1.HealthCheckProtocolTCP),
		}, "", ""),
		Entry("HTTPS protocol with custom requestPath is accepted", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
			Protocol:           ptr.To(infrav1.HealthCheckProtocolHTTPS),
			RequestPath:        ptr.To("/livez"),
		}, "", ""),
		Entry("unset protocol with custom requestPath is accepted, defaulting to HTTPS", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
			RequestPath:        ptr.To("/livez"),
		}, "", ""),
		Entry("timeoutSec greater than checkIntervalSec is rejected", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   2,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
		}, "spec.loadBalancer.healthCheck", "timeoutSec must be less than or equal to checkIntervalSec"),
		Entry("requestPath with TCP protocol is rejected", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
			Protocol:           ptr.To(infrav1.HealthCheckProtocolTCP),
			RequestPath:        ptr.To("/readyz"),
		}, "spec.loadBalancer.healthCheck", "requestPath may only be set when protocol is HTTPS"),
		Entry("unsupported protocol is rejected", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
			Protocol:           ptr.To(infrav1.HealthCheckProtocol("HTTP")),
		}, "spec.loadBalancer.healthCheck.protocol", "Unsupported value"),
	)

	It("rejects an update to the load balancer health check", func(ctx context.Context) {
		cluster := infrav1.GCPCluster{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "test-",
				Namespace:    "default",
			},
			Spec: infrav1.GCPClusterSpec{
				Project: "test-project",
				Region:  "us-central1",
				LoadBalancer: infrav1.LoadBalancerSpec{
					HealthCheck: &infrav1.LoadBalancerHealthCheck{
						CheckIntervalSec:   5,
						TimeoutSec:         5,
						HealthyThreshold:   1,
						UnhealthyThreshold: 6,
					},
				},
			},
		}
		Expect(k8sClient.Create(ctx, &cluster)).To(Succeed())

		cluster.Spec.LoadBalancer.HealthCheck.UnhealthyThreshold = 3
		err := k8sClient.Update(ctx, &cluster)
		Expect(apierrors.IsInvalid(err)).To(BeTrue(), "actual error was '%v'", err)
		Expect(err.Error()).To(ContainSubstring("field is immutable"))
	})
})
