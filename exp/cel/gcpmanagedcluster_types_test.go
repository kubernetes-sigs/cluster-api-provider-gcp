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

package cel

import (
	"context"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
)

var _ = Describe("LoadBalancerHealthCheck CEL Validation", func() {
	DescribeTable("LoadBalancerHealthCheck Validates Correctly", func(hc infrav1.LoadBalancerHealthCheck, errorField string) {
		Expect(k8sClient).NotTo(BeNil())
		mc := v1beta1.GCPManagedCluster{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "test-", Namespace: metav1.NamespaceDefault},
			Spec: v1beta1.GCPManagedClusterSpec{
				Project: "test-project",
				Region:  "us-central1",
				LoadBalancer: infrav1.LoadBalancerSpec{
					HealthCheck: &hc,
				},
			},
		}
		err := k8sClient.Create(context.Background(), &mc)
		if errorField != "" {
			Expect(apierrors.IsInvalid(err)).To(BeTrue(), "actual error was '%v'", err)
			var causeErr *apierrors.StatusError
			Expect(errors.As(err, &causeErr)).To(BeTrue())
			Expect(causeErr.ErrStatus.Details.Causes).To(ContainElement(HaveField("Field", errorField)))
			return
		}
		Expect(err).NotTo(HaveOccurred())
	},
		Entry("timeoutSec greater than checkIntervalSec is rejected", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   2,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
		}, "spec.loadBalancer.healthCheck"),
		Entry("requestPath with TCP protocol is rejected", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
			Protocol:           ptr.To(infrav1.HealthCheckProtocolTCP),
			RequestPath:        ptr.To("/readyz"),
		}, "spec.loadBalancer.healthCheck"),
		Entry("valid defaults", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
		}, ""),
		Entry("valid timeoutSec lower than checkIntervalSec", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         2,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
		}, ""),
		Entry("valid TCP protocol without requestPath", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
			Protocol:           ptr.To(infrav1.HealthCheckProtocolTCP),
		}, ""),
		Entry("valid HTTPS protocol with custom requestPath", infrav1.LoadBalancerHealthCheck{
			CheckIntervalSec:   5,
			TimeoutSec:         5,
			HealthyThreshold:   1,
			UnhealthyThreshold: 6,
			Protocol:           ptr.To(infrav1.HealthCheckProtocolHTTPS),
			RequestPath:        ptr.To("/livez"),
		}, ""),
	)
})
