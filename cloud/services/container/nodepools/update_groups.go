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

package nodepools

import (
	"strings"

	"cloud.google.com/go/container/apiv1/containerpb"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/protobuf/proto"
	"sigs.k8s.io/cluster-api-provider-gcp/cloud/scope"
	infrav1exp "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
)

type group struct {
	name   string
	checks []check
}

func (g *group) Name() string {
	if g.name != "" {
		return g.name
	}
	return g.checks[0].name
}

type check struct {
	name string
	run  func(req *containerpb.UpdateNodePoolRequest) bool
}

func (s *Service) updateGroups(existing, desired *containerpb.NodePool, templateLabels map[string]string) []group {
	return []group{
		{
			name: "in-place upgrades",
			checks: []check{
				{
					name: "upgradeSettings",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if desiredUpgradeSettings := desired.GetUpgradeSettings(); desiredUpgradeSettings != nil &&
							!proto.Equal(desiredUpgradeSettings, existing.GetUpgradeSettings()) {
							req.UpgradeSettings = desiredUpgradeSettings
							return true
						}
						return false
					},
				},
				{
					name: "labels",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if !cmp.Equal(desired.GetConfig().GetLabels(), existing.GetConfig().GetLabels(), cmpopts.EquateEmpty()) {
							req.Labels = &containerpb.NodeLabels{
								Labels: desired.GetConfig().GetLabels(),
							}
							return true
						}
						return false
					},
				},
				{
					name: "taints",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if !cmp.Equal(desired.GetConfig().GetTaints(), existing.GetConfig().GetTaints(), cmpopts.IgnoreUnexported(containerpb.NodeTaint{}), cmpopts.EquateEmpty()) {
							req.Taints = &containerpb.NodeTaints{
								Taints: desired.GetConfig().GetTaints(),
							}
							return true
						}
						return false
					},
				},
				{
					name: "tags",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						desiredNetworkTags := s.scope.GCPManagedMachinePool.Spec.NodeNetwork.Tags
						if existing.GetConfig() != nil && !cmp.Equal(desiredNetworkTags, existing.GetConfig().GetTags(), cmpopts.EquateEmpty()) {
							req.Tags = &containerpb.NetworkTags{
								Tags: desiredNetworkTags,
							}
							return true
						}
						return false
					},
				},
			},
		},
		{
			checks: []check{
				{
					name: "nodeVersion",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if s.scope.NodePoolVersion() != "" {
							desiredNodePoolVersion := infrav1exp.ConvertFromSdkNodeVersion(s.scope.NodePoolVersion())
							if desiredNodePoolVersion != infrav1exp.ConvertFromSdkNodeVersion(existing.GetVersion()) {
								req.NodeVersion = desiredNodePoolVersion
								return true
							}
						}
						return false
					},
				},
			},
		},
		{
			checks: []check{
				{
					// GKE omits TaintConfig from GetNodePool when it has never been set, so only diff
					// this when the spec asks for a behavior. Comparing unconditionally would make a
					// pool that leaves the field unset report a change on every reconcile.
					name: "taintConfig",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if desiredTaintConfig := desired.GetConfig().GetTaintConfig(); desiredTaintConfig != nil {
							if desiredTaintConfig.GetArchitectureTaintBehavior() != existing.GetConfig().GetTaintConfig().GetArchitectureTaintBehavior() {
								req.TaintConfig = desiredTaintConfig
								return true
							}
						}
						return false
					},
				},
			},
		},
		{
			checks: []check{
				{
					// GCP API returns image type string in all uppercase, so compare case-insensitively.
					name: "imageType",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if desired.GetConfig().GetImageType() != "" && !strings.EqualFold(desired.GetConfig().GetImageType(), existing.GetConfig().GetImageType()) {
							req.ImageType = desired.GetConfig().GetImageType()
							return true
						}
						return false
					},
				},
			},
		},
		{
			checks: []check{
				{
					// Driven by spec.instanceType, the canonical field (spec.machineType is deprecated
					// but resolves to the same underlying GKE field via ConvertToSdkNodePool).
					name: "machineType",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if desired.GetConfig().GetMachineType() != "" && desired.GetConfig().GetMachineType() != existing.GetConfig().GetMachineType() {
							req.MachineType = desired.GetConfig().GetMachineType()
							return true
						}
						return false
					},
				},
			},
		},
		{
			checks: []check{
				{
					// GKE does not echo NodeConfig.ResourceLabels in GetNodePool responses, so we compare
					// against the instance template's properties.labels instead (see
					// fetchInstanceTemplateLabels). Subset check: all desired labels must be present with
					// the correct value; GKE-internal labels on the template are ignored.
					name: "resourceLabels",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if templateLabels == nil {
							return false
						}
						desiredResourceLabels := scope.NodePoolResourceLabels(s.scope.GCPManagedMachinePool.Spec.AdditionalLabels, s.scope.GCPManagedControlPlane.Spec.ClusterName)
						for k, v := range desiredResourceLabels {
							if templateLabels[k] != v {
								req.ResourceLabels = &containerpb.ResourceLabels{
									Labels: desiredResourceLabels,
								}
								return true
							}
						}
						return false
					},
				},
			},
		},
		{
			checks: []check{
				{
					name: "locations",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						desiredLocations := s.scope.GCPManagedMachinePool.Spec.NodeLocations
						if desiredLocations != nil && !cmp.Equal(desiredLocations, existing.GetLocations()) {
							req.Locations = desiredLocations
							return true
						}
						return false
					},
				},
			},
		},
		{
			checks: []check{
				{
					// Only compare when the user has set it. ConvertToSdkLinuxNodeConfig returns a
					// non-nil pointer even for nil input, which always differs from the nil GKE returns
					// for pools with no linux node config, producing a spurious update loop.
					name: "linuxNodeConfig",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						if s.scope.GCPManagedMachinePool.Spec.LinuxNodeConfig != nil {
							desiredLinuxNodeConfig := infrav1exp.ConvertToSdkLinuxNodeConfig(s.scope.GCPManagedMachinePool.Spec.LinuxNodeConfig)
							if !cmp.Equal(desiredLinuxNodeConfig, existing.GetConfig().GetLinuxNodeConfig(), cmpopts.IgnoreUnexported(containerpb.LinuxNodeConfig{})) {
								req.LinuxNodeConfig = desiredLinuxNodeConfig
								return true
							}
						}
						return false
					},
				},
			},
		},
		{
			checks: []check{
				{
					name: "workloadMetadata",
					run: func(req *containerpb.UpdateNodePoolRequest) bool {
						desiredWorkloadMetadataConfig := infrav1exp.ConvertToSdkWorkloadMetadataMode(s.scope.GCPManagedMachinePool.Spec.NodeSecurity.WorkloadMetadataMode)
						if desiredWorkloadMetadataConfig != nil && !cmp.Equal(desiredWorkloadMetadataConfig, existing.GetConfig().GetWorkloadMetadataConfig(), cmpopts.IgnoreUnexported(containerpb.WorkloadMetadataConfig{})) {
							req.WorkloadMetadataConfig = desiredWorkloadMetadataConfig
							return true
						}
						return false
					},
				},
			},
		},
	}
}
