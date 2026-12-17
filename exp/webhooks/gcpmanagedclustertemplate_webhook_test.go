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
	"testing"

	. "github.com/onsi/gomega"
	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
	expinfrav1 "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/util/webhook/webhooktest"
)

func TestGCPManagedClusterTemplate_ValidateUpdate(t *testing.T) {
	tests := []struct {
		name        string
		newTemplate *expinfrav1.GCPManagedClusterTemplate
		oldTemplate *expinfrav1.GCPManagedClusterTemplate
		wantErrPath string
	}{
		{
			name: "GCPManagedClusterTemplate with unchanged spec",
			oldTemplate: &expinfrav1.GCPManagedClusterTemplate{
				Spec: expinfrav1.GCPManagedClusterTemplateSpec{
					Template: expinfrav1.GCPManagedClusterTemplateResource{
						Spec: expinfrav1.GCPManagedClusterTemplateResourceSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
							Network: infrav1.NetworkSpec{
								Name: new("my-network"),
								Mtu:  1700,
							},
						},
					},
				},
			},
			newTemplate: &expinfrav1.GCPManagedClusterTemplate{
				Spec: expinfrav1.GCPManagedClusterTemplateSpec{
					Template: expinfrav1.GCPManagedClusterTemplateResource{
						Spec: expinfrav1.GCPManagedClusterTemplateResourceSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
							Network: infrav1.NetworkSpec{
								Name: new("my-network"),
								Mtu:  1700,
							},
						},
					},
				},
			},
			wantErrPath: "",
		},
		{
			name: "GCPManagedClusterTemplate with changed spec is rejected",
			oldTemplate: &expinfrav1.GCPManagedClusterTemplate{
				Spec: expinfrav1.GCPManagedClusterTemplateSpec{
					Template: expinfrav1.GCPManagedClusterTemplateResource{
						Spec: expinfrav1.GCPManagedClusterTemplateResourceSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
							Network: infrav1.NetworkSpec{
								Name: new("my-network"),
								Mtu:  1700,
							},
						},
					},
				},
			},
			newTemplate: &expinfrav1.GCPManagedClusterTemplate{
				Spec: expinfrav1.GCPManagedClusterTemplateSpec{
					Template: expinfrav1.GCPManagedClusterTemplateResource{
						Spec: expinfrav1.GCPManagedClusterTemplateResourceSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
							Network: infrav1.NetworkSpec{
								Name: new("my-other-network"),
								Mtu:  1700,
							},
						},
					},
				},
			},
			wantErrPath: "spec.template.spec",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewWithT(t)
			warn, err := (&GCPManagedClusterTemplate{}).ValidateUpdate(t.Context(), test.oldTemplate, test.newTemplate)
			if test.wantErrPath != "" {
				webhooktest.ExpectInvalid(g, err, test.wantErrPath)
			} else {
				g.Expect(err).NotTo(HaveOccurred())
			}
			g.Expect(warn).To(BeNil())
		})
	}
}
