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
	"strings"
	"testing"

	. "github.com/onsi/gomega"
	"k8s.io/utils/ptr"
	expinfrav1 "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/util/webhook/webhooktest"
)

type templateSpec = expinfrav1.GCPManagedControlPlaneTemplateResourceSpec

const specPath = "spec.template.spec."

// validTemplate returns a fresh, valid, non-autopilot template. Every call builds new
// values so rows can mutate their copy without affecting each other.
func validTemplate() *expinfrav1.GCPManagedControlPlaneTemplate {
	return &expinfrav1.GCPManagedControlPlaneTemplate{
		Spec: expinfrav1.GCPManagedControlPlaneTemplateSpec{
			Template: expinfrav1.GCPManagedControlPlaneTemplateResource{
				Spec: templateSpec{
					GCPManagedControlPlaneClassSpec: expinfrav1.GCPManagedControlPlaneClassSpec{
						ClusterName:    "my-cluster",
						Project:        "my-project",
						Location:       "us-central1",
						ReleaseChannel: ptr.To(expinfrav1.Regular),
						ClusterNetwork: &expinfrav1.ClusterNetwork{
							UseIPAliases: true,
							Pod:          &expinfrav1.ClusterNetworkPod{SecondaryRangeName: ptr.To("pods")},
							Service:      &expinfrav1.ClusterNetworkService{SecondaryRangeName: ptr.To("services")},
						},
					},
				},
			},
		},
	}
}

// autopilotConflicts lists the fields that must stay unset on an autopilot cluster.
var autopilotConflicts = []struct {
	name string
	path string
	set  func(s *templateSpec)
}{
	{"loggingService", "loggingService", func(s *templateSpec) {
		s.LoggingService = ptr.To(expinfrav1.LoggingService("logging.googleapis.com/kubernetes"))
	}},
	{"monitoringService", "monitoringService", func(s *templateSpec) {
		s.MonitoringService = ptr.To(expinfrav1.MonitoringService("monitoring.googleapis.com/kubernetes"))
	}},
	{"managedPrometheusConfig", "monitoringConfig.managedPrometheusConfig", func(s *templateSpec) {
		s.MonitoringConfig = &expinfrav1.MonitoringConfig{ManagedPrometheusConfig: &expinfrav1.ManagedPrometheusConfig{}}
	}},
	{"gatewayAPIChannel", "clusterNetwork.gatewayAPIChannel", func(s *templateSpec) {
		s.ClusterNetwork.GatewayAPIChannel = ptr.To(expinfrav1.GatewayAPIChannel("standard"))
	}},
	{"datapathProvider", "clusterNetwork.datapathProvider", func(s *templateSpec) {
		s.ClusterNetwork.DatapathProvider = ptr.To(expinfrav1.AdvancedDatapath)
	}},
}

func TestGCPManagedControlPlaneTemplate_ValidateCreate(t *testing.T) {
	type testCase struct {
		name        string
		mutate      func(s *templateSpec)
		wantErrPath string
	}
	conflictTests := make([]testCase, 0, len(autopilotConflicts))
	for _, c := range autopilotConflicts {
		conflictTests = append(conflictTests, testCase{
			name: "autopilot with " + c.name + " set is rejected",
			mutate: func(s *templateSpec) {
				s.EnableAutopilot = true
				c.set(s)
			},
			wantErrPath: specPath + c.path,
		})
	}
	tests := append([]testCase{
		{
			name:   "valid template is accepted",
			mutate: func(_ *templateSpec) {},
		},
		{
			name:   "no clusterNetwork is accepted",
			mutate: func(s *templateSpec) { s.ClusterNetwork = nil },
		},
		{
			name:   "clusterNetwork without pod or service is accepted",
			mutate: func(s *templateSpec) { s.ClusterNetwork = &expinfrav1.ClusterNetwork{} },
		},
		{
			name:        "autopilot without a release channel is rejected",
			mutate:      func(s *templateSpec) { s.EnableAutopilot = true; s.ReleaseChannel = nil },
			wantErrPath: specPath + "releaseChannel",
		},
		{
			name:   "autopilot with a release channel is accepted",
			mutate: func(s *templateSpec) { s.EnableAutopilot = true },
		},
		{
			name:   "no release channel is accepted when not autopilot",
			mutate: func(s *templateSpec) { s.ReleaseChannel = nil },
		},
		{
			name:   "cluster name at the maximum length is accepted",
			mutate: func(s *templateSpec) { s.ClusterName = strings.Repeat("a", maxClusterNameLength) },
		},
		{
			name:        "cluster name over the maximum length is rejected",
			mutate:      func(s *templateSpec) { s.ClusterName = strings.Repeat("a", maxClusterNameLength+1) },
			wantErrPath: specPath + "clusterName",
		},
		{
			name: "logging service is accepted when not autopilot",
			mutate: func(s *templateSpec) {
				s.LoggingService = ptr.To(expinfrav1.LoggingService("logging.googleapis.com/kubernetes"))
			},
		},
		{
			name:        "invalid logging service is rejected",
			mutate:      func(s *templateSpec) { s.LoggingService = ptr.To(expinfrav1.LoggingService("bogus")) },
			wantErrPath: specPath + "loggingService",
		},
		{
			name:        "invalid monitoring service is rejected",
			mutate:      func(s *templateSpec) { s.MonitoringService = ptr.To(expinfrav1.MonitoringService("bogus")) },
			wantErrPath: specPath + "monitoringService",
		},
		{
			name: "pod secondary range name is accepted with ip aliases",
			mutate: func(s *templateSpec) {
				s.ClusterNetwork = &expinfrav1.ClusterNetwork{
					UseIPAliases: true,
					Pod:          &expinfrav1.ClusterNetworkPod{SecondaryRangeName: ptr.To("pods")},
				}
			},
		},
		{
			name: "invalid pod secondary range name is rejected",
			mutate: func(s *templateSpec) {
				s.ClusterNetwork = &expinfrav1.ClusterNetwork{
					UseIPAliases: true,
					Pod:          &expinfrav1.ClusterNetworkPod{SecondaryRangeName: ptr.To("Bad_Name")},
				}
			},
			wantErrPath: specPath + "clusterNetwork.pod.secondaryRangeName",
		},
		{
			name: "pod secondary range name without ip aliases is rejected",
			mutate: func(s *templateSpec) {
				s.ClusterNetwork = &expinfrav1.ClusterNetwork{
					Pod: &expinfrav1.ClusterNetworkPod{SecondaryRangeName: ptr.To("pods")},
				}
			},
			wantErrPath: specPath + "clusterNetwork.pod.secondaryRangeName",
		},
		{
			name: "pod secondary range name with a cidr block is rejected",
			mutate: func(s *templateSpec) {
				s.ClusterNetwork = &expinfrav1.ClusterNetwork{
					UseIPAliases: true,
					Pod: &expinfrav1.ClusterNetworkPod{
						CidrBlock:          "10.0.0.0/16",
						SecondaryRangeName: ptr.To("pods"),
					},
				}
			},
			wantErrPath: specPath + "clusterNetwork.pod.secondaryRangeName",
		},
		{
			name: "invalid service secondary range name is rejected",
			mutate: func(s *templateSpec) {
				s.ClusterNetwork = &expinfrav1.ClusterNetwork{
					UseIPAliases: true,
					Service:      &expinfrav1.ClusterNetworkService{SecondaryRangeName: ptr.To("Bad_Name")},
				}
			},
			wantErrPath: specPath + "clusterNetwork.service.secondaryRangeName",
		},
		{
			name: "service secondary range name without ip aliases is rejected",
			mutate: func(s *templateSpec) {
				s.ClusterNetwork = &expinfrav1.ClusterNetwork{
					Service: &expinfrav1.ClusterNetworkService{SecondaryRangeName: ptr.To("services")},
				}
			},
			wantErrPath: specPath + "clusterNetwork.service.secondaryRangeName",
		},
		{
			name: "service secondary range name with a cidr block is rejected",
			mutate: func(s *templateSpec) {
				s.ClusterNetwork = &expinfrav1.ClusterNetwork{
					UseIPAliases: true,
					Service: &expinfrav1.ClusterNetworkService{
						CidrBlock:          "10.1.0.0/16",
						SecondaryRangeName: ptr.To("services"),
					},
				}
			},
			wantErrPath: specPath + "clusterNetwork.service.secondaryRangeName",
		},
	}, conflictTests...)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			template := validTemplate()
			tt.mutate(&template.Spec.Template.Spec)

			warn, err := (&GCPManagedControlPlaneTemplate{}).ValidateCreate(t.Context(), template)

			if tt.wantErrPath != "" {
				webhooktest.ExpectInvalid(g, err, tt.wantErrPath)
			} else {
				g.Expect(err).NotTo(HaveOccurred())
			}
			g.Expect(warn).To(BeNil())
		})
	}
}

func TestGCPManagedControlPlaneTemplate_ValidateUpdate(t *testing.T) {
	type testCase struct {
		name         string
		mutateOld    func(s *templateSpec)
		mutateNew    func(s *templateSpec)
		wantErrPaths []string
	}
	noop := func(_ *templateSpec) {}
	conflictTests := make([]testCase, 0, len(autopilotConflicts))
	for _, c := range autopilotConflicts {
		conflictTests = append(conflictTests, testCase{
			name:      "setting " + c.name + " on an autopilot template is rejected",
			mutateOld: func(s *templateSpec) { s.EnableAutopilot = true },
			mutateNew: func(s *templateSpec) {
				s.EnableAutopilot = true
				c.set(s)
			},
			wantErrPaths: []string{specPath + c.path},
		})
	}
	tests := append([]testCase{
		{
			name:      "unchanged template is accepted",
			mutateOld: noop,
			mutateNew: noop,
		},
		{
			name:         "changing clusterName is rejected",
			mutateOld:    noop,
			mutateNew:    func(s *templateSpec) { s.ClusterName = "other" },
			wantErrPaths: []string{specPath + "clusterName"},
		},
		{
			name:         "changing project is rejected",
			mutateOld:    noop,
			mutateNew:    func(s *templateSpec) { s.Project = "other" },
			wantErrPaths: []string{specPath + "project"},
		},
		{
			name:         "changing location is rejected",
			mutateOld:    noop,
			mutateNew:    func(s *templateSpec) { s.Location = "other" },
			wantErrPaths: []string{specPath + "location"},
		},
		{
			name:         "changing enableAutopilot is rejected",
			mutateOld:    noop,
			mutateNew:    func(s *templateSpec) { s.EnableAutopilot = true },
			wantErrPaths: []string{specPath + "enableAutopilot"},
		},
		{
			name:      "setting datapathProvider is rejected",
			mutateOld: noop,
			mutateNew: func(s *templateSpec) {
				s.ClusterNetwork.DatapathProvider = ptr.To(expinfrav1.AdvancedDatapath)
			},
			wantErrPaths: []string{specPath + "clusterNetwork.datapathProvider"},
		},
		{
			name:      "changing pod secondaryRangeName is rejected",
			mutateOld: noop,
			mutateNew: func(s *templateSpec) {
				s.ClusterNetwork.Pod.SecondaryRangeName = ptr.To("other-pods")
			},
			wantErrPaths: []string{specPath + "clusterNetwork.pod.secondaryRangeName"},
		},
		{
			name:      "changing service secondaryRangeName is rejected",
			mutateOld: noop,
			mutateNew: func(s *templateSpec) {
				s.ClusterNetwork.Service.SecondaryRangeName = ptr.To("other-services")
			},
			wantErrPaths: []string{specPath + "clusterNetwork.service.secondaryRangeName"},
		},
		{
			name:      "setting a pod secondaryRangeName that was unset is rejected",
			mutateOld: func(s *templateSpec) { s.ClusterNetwork.Pod = nil },
			mutateNew: noop,

			wantErrPaths: []string{specPath + "clusterNetwork.pod.secondaryRangeName"},
		},
		{
			name:         "removing dnsConfig is rejected",
			mutateOld:    func(s *templateSpec) { s.ClusterNetwork.DNSConfig = &expinfrav1.DNSConfig{} },
			mutateNew:    noop,
			wantErrPaths: []string{specPath + "clusterNetwork.dnsConfig"},
		},
		{
			name: "modifying dnsConfig is accepted",
			mutateOld: func(s *templateSpec) {
				s.ClusterNetwork.DNSConfig = &expinfrav1.DNSConfig{ClusterDNSDomain: ptr.To("a.local")}
			},
			mutateNew: func(s *templateSpec) {
				s.ClusterNetwork.DNSConfig = &expinfrav1.DNSConfig{ClusterDNSDomain: ptr.To("b.local")}
			},
		},
		{
			name:         "invalid logging service is rejected",
			mutateOld:    noop,
			mutateNew:    func(s *templateSpec) { s.LoggingService = ptr.To(expinfrav1.LoggingService("bogus")) },
			wantErrPaths: []string{specPath + "loggingService"},
		},
		{
			name:         "invalid monitoring service is rejected",
			mutateOld:    noop,
			mutateNew:    func(s *templateSpec) { s.MonitoringService = ptr.To(expinfrav1.MonitoringService("bogus")) },
			wantErrPaths: []string{specPath + "monitoringService"},
		},
		{
			// The violation is on both sides, so only a ratcheting manager leaves it alone.
			name:      "update that does not touch an existing violation is accepted",
			mutateOld: func(s *templateSpec) { s.LoggingService = ptr.To(expinfrav1.LoggingService("bogus")) },
			mutateNew: func(s *templateSpec) {
				s.LoggingService = ptr.To(expinfrav1.LoggingService("bogus"))
				s.ReleaseChannel = ptr.To(expinfrav1.Stable)
			},
		},
		{
			// Reading the condition from the new object would add a loggingService error here.
			name:      "autopilot condition is read from the old template",
			mutateOld: noop,
			mutateNew: func(s *templateSpec) {
				s.EnableAutopilot = true
				s.LoggingService = ptr.To(expinfrav1.LoggingService("logging.googleapis.com/kubernetes"))
			},
			wantErrPaths: []string{specPath + "enableAutopilot"},
		},
	}, conflictTests...)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			oldTemplate, newTemplate := validTemplate(), validTemplate()
			tt.mutateOld(&oldTemplate.Spec.Template.Spec)
			tt.mutateNew(&newTemplate.Spec.Template.Spec)

			warn, err := (&GCPManagedControlPlaneTemplate{}).ValidateUpdate(t.Context(), oldTemplate, newTemplate)

			if len(tt.wantErrPaths) > 0 {
				webhooktest.ExpectInvalid(g, err, tt.wantErrPaths...)
			} else {
				g.Expect(err).NotTo(HaveOccurred())
			}
			g.Expect(warn).To(BeNil())
		})
	}
}
