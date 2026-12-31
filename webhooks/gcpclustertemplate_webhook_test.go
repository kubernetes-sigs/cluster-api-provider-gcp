/*
Copyright 2021 The Kubernetes Authors.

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
	"sigs.k8s.io/cluster-api-provider-gcp/util/webhook/webhooktest"
	clusterv1beta1 "sigs.k8s.io/cluster-api/api/core/v1beta1"
)

func TestGCPClusterTemplate_ValidateUpdate(t *testing.T) {
	tests := []struct {
		name        string
		newTemplate *infrav1.GCPClusterTemplate
		oldTemplate *infrav1.GCPClusterTemplate
		wantErrPath string
	}{
		{
			name: "GCPClusterTemplate with unchanged spec",
			newTemplate: &infrav1.GCPClusterTemplate{
				Spec: infrav1.GCPClusterTemplateSpec{
					Template: infrav1.GCPClusterTemplateResource{
						Spec: infrav1.GCPClusterSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
						},
					},
				},
			},
			oldTemplate: &infrav1.GCPClusterTemplate{
				Spec: infrav1.GCPClusterTemplateSpec{
					Template: infrav1.GCPClusterTemplateResource{
						Spec: infrav1.GCPClusterSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
						},
					},
				},
			},
			wantErrPath: "",
		},
		{
			name: "GCPClusterTemplate with changed spec",
			newTemplate: &infrav1.GCPClusterTemplate{
				Spec: infrav1.GCPClusterTemplateSpec{
					Template: infrav1.GCPClusterTemplateResource{
						Spec: infrav1.GCPClusterSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
						},
					},
				},
			},
			oldTemplate: &infrav1.GCPClusterTemplate{
				Spec: infrav1.GCPClusterTemplateSpec{
					Template: infrav1.GCPClusterTemplateResource{
						Spec: infrav1.GCPClusterSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-east-1",
						},
					},
				},
			},
			wantErrPath: "spec.template.spec",
		},
		{
			name: "GCPClusterTemplate with metadata only change",
			newTemplate: &infrav1.GCPClusterTemplate{
				Spec: infrav1.GCPClusterTemplateSpec{
					Template: infrav1.GCPClusterTemplateResource{
						ObjectMeta: clusterv1beta1.ObjectMeta{
							Labels: map[string]string{
								"a": "b",
								"c": "d",
							},
						},
						Spec: infrav1.GCPClusterSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
						},
					},
				},
			},
			oldTemplate: &infrav1.GCPClusterTemplate{
				Spec: infrav1.GCPClusterTemplateSpec{
					Template: infrav1.GCPClusterTemplateResource{
						ObjectMeta: clusterv1beta1.ObjectMeta{
							Labels: map[string]string{
								"a": "b",
								"c": "d",
								"e": "f",
							},
						},
						Spec: infrav1.GCPClusterSpec{
							Project: "test-gcp-cluster",
							Region:  "ap-south-1",
						},
					},
				},
			},
			wantErrPath: "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewWithT(t)
			warn, err := (&GCPClusterTemplate{}).ValidateUpdate(t.Context(), test.oldTemplate, test.newTemplate)
			if test.wantErrPath != "" {
				webhooktest.ExpectInvalid(g, err, test.wantErrPath)
			} else {
				g.Expect(err).NotTo(HaveOccurred())
			}
			g.Expect(warn).To(BeNil())
		})
	}
}
