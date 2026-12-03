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
	"context"
	"errors"
	"fmt"
	"net"
	"testing"
	"time"

	compute "cloud.google.com/go/compute/apiv1"
	container "cloud.google.com/go/container/apiv1"
	"cloud.google.com/go/container/apiv1/containerpb"
	. "github.com/onsi/gomega"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/durationpb"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/cloud/scope"
	infrav1exp "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/util/location"
	"sigs.k8s.io/cluster-api-provider-gcp/util/reconciler"
	clusterv1beta1 "sigs.k8s.io/cluster-api/api/core/v1beta1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	v1beta1conditions "sigs.k8s.io/cluster-api/util/deprecated/v1beta1/conditions"
	v1beta2conditions "sigs.k8s.io/cluster-api/util/deprecated/v1beta1/conditions/v1beta2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

const (
	capiClusterName  = "test-cluster"
	capgClusterLabel = "capg-cluster-" + gcpClusterName
	gcpClusterName   = "my-cluster"
	gcpProjectName   = "test-project"
	nodePoolName     = "test-pool"
)

var (
	batchNodeCount          = int32(50)
	batchPercentage         = int32(75)
	batchPercentageFloat    = float32(0.45)
	blueGreenUpdateStrategy = containerpb.NodePoolUpdateStrategy_BLUE_GREEN
	nodePoolFullName        = fmt.Sprintf("projects/%s/locations/us-central1-a/clusters/%s/nodePools/%s", gcpProjectName, gcpClusterName, nodePoolName)
	surgeUpdateStrategy     = containerpb.NodePoolUpdateStrategy_SURGE
)

func init() {
	_ = infrav1exp.AddToScheme(scheme.Scheme)
}

func newTestService(machinePool *infrav1exp.GCPManagedMachinePool, mp *clusterv1.MachinePool, controlPlane *infrav1exp.GCPManagedControlPlane, location location.ResolvedLocation) *Service {
	s := new(scope.ManagedMachinePoolScope)
	s.GCPManagedMachinePool = machinePool
	s.MachinePool = mp
	s.GCPManagedControlPlane = controlPlane
	s.ResolvedLocation = location
	return &Service{scope: s}
}

func newTestNodePoolService(machinePool *infrav1exp.GCPManagedMachinePool, controlPlane *infrav1exp.GCPManagedControlPlane, location location.ResolvedLocation) *Service {
	s := new(scope.ManagedMachinePoolScope)
	s.GCPManagedMachinePool = machinePool
	s.GCPManagedControlPlane = controlPlane
	s.ResolvedLocation = location
	s.MachinePool = &clusterv1.MachinePool{
		Spec: clusterv1.MachinePoolSpec{
			Replicas: ptr.To(int32(1)),
		},
	}
	return &Service{scope: s}
}

func defaultControlPlane() *infrav1exp.GCPManagedControlPlane {
	return &infrav1exp.GCPManagedControlPlane{
		Spec: infrav1exp.GCPManagedControlPlaneSpec{
			GCPManagedControlPlaneClassSpec: infrav1exp.GCPManagedControlPlaneClassSpec{
				Project:     gcpProjectName,
				Location:    "us-central1-a",
				ClusterName: gcpClusterName,
			},
		},
	}
}

var zonalLocation = location.ResolvedLocation{
	Region:   "us-central1",
	Zone:     new("us-central1-a"),
	Regional: false,
}

var regionalLocation = location.ResolvedLocation{
	Region:   "us-central1",
	Zone:     nil,
	Regional: true,
}

func defaultMachinePool() *clusterv1.MachinePool {
	return &clusterv1.MachinePool{
		Spec: clusterv1.MachinePoolSpec{
			Replicas: ptr.To(int32(3)),
		},
	}
}

func defaultGCPManagedMachinePool() *infrav1exp.GCPManagedMachinePool {
	return &infrav1exp.GCPManagedMachinePool{}
}

func createGCPManagedMachinePoolWithProviderList(listLen int) *infrav1exp.GCPManagedMachinePool {
	return &infrav1exp.GCPManagedMachinePool{
		Spec: infrav1exp.GCPManagedMachinePoolSpec{
			ProviderIDList: createProviderIDList(listLen),
		},
	}
}

func createProviderIDList(length int) []string {
	prefixFormat := "gce://my-project/us-central1-%c/node-%d"
	var providerIDList []string
	for i := 1; i < length+1; i++ {
		providerIDList = append(providerIDList, fmt.Sprintf(prefixFormat, 'a'+rune(i-1), i))
	}
	return providerIDList
}

var applyToNodePool = map[protoreflect.Name]func(request *containerpb.UpdateNodePoolRequest, pool *containerpb.NodePool){
	"upgrade_settings": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.UpgradeSettings = r.GetUpgradeSettings()
	},
	"node_version": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Version = r.GetNodeVersion()
	},
	"labels": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Config.Labels = r.GetLabels().GetLabels()
	},
	"taints": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Config.Taints = r.GetTaints().GetTaints()
	},
	"taint_config": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Config.TaintConfig = r.GetTaintConfig()
	},
	"image_type": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Config.ImageType = r.GetImageType()
	},
	"machine_type": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Config.MachineType = r.GetMachineType()
	},
	"locations": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Locations = r.GetLocations()
	},
	"tags": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Config.Tags = r.GetTags().GetTags()
	},
	"linux_node_config": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Config.LinuxNodeConfig = r.GetLinuxNodeConfig()
	},
	"workload_metadata_config": func(r *containerpb.UpdateNodePoolRequest, p *containerpb.NodePool) {
		p.Config.WorkloadMetadataConfig = r.GetWorkloadMetadataConfig()
	},
}

func applyNodeUpdateReqToNodepool(t *testing.T, req *containerpb.UpdateNodePoolRequest, pool *containerpb.NodePool, existingTemplateLabels *map[string]string) {
	req.ProtoReflect().Range(func(fd protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
		if fd.Name() == "name" {
			return true
		}
		if fd.Name() == "resource_labels" {
			*existingTemplateLabels = req.GetResourceLabels().GetLabels()
			return true
		}
		if applier, ok := applyToNodePool[fd.Name()]; ok {
			if pool.GetConfig() == nil {
				pool.Config = &containerpb.NodeConfig{}
			}
			applier(req, pool)
		} else {
			t.Fatalf("no applier for request field %q", fd.Name())
		}
		return true
	})
}

func TestCheckDiffAndPrepareUpdateConfig(t *testing.T) {
	tests := []struct {
		name                   string
		location               location.ResolvedLocation
		machinePool            *infrav1exp.GCPManagedMachinePool
		mp                     *clusterv1.MachinePool
		existingNodePool       *containerpb.NodePool
		existingTemplateLabels map[string]string
		wantNeedUpdate         bool
		validateUpdateFunc     func(t *testing.T, req *containerpb.UpdateNodePoolRequest)
	}{
		{
			name:        "no diff when everything matches",
			location:    zonalLocation,
			machinePool: defaultGCPManagedMachinePool(),
			mp:          defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			wantNeedUpdate: false,
		},
		{
			name:     "no diff when desired resource labels already present in instance template",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						AdditionalLabels: infrav1.Labels{"user-label": "value"},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			// Template already has both the user label and the CAPG ownership label.
			existingTemplateLabels: map[string]string{
				"user-label":     "value",
				capgClusterLabel: "owned",
				"goog-gke-node":  "",
			},
			wantNeedUpdate: false,
		},
		{
			name:     "diff on resource labels triggers update when label missing from template",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						AdditionalLabels: infrav1.Labels{"user-label": "value"},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			// Template is missing the desired user-label.
			existingTemplateLabels: map[string]string{
				capgClusterLabel: "owned",
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				if req.GetResourceLabels().GetLabels()["user-label"] != "value" {
					t.Errorf("expected resource label user-label=value, got %v", req.GetResourceLabels().GetLabels())
				}
			},
		},
		{
			name:     "no resource label update when template labels unavailable",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						AdditionalLabels: infrav1.Labels{"user-label": "value"},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			existingTemplateLabels: nil,
			wantNeedUpdate:         false,
		},
		{
			name:     "diff on Kubernetes labels triggers update",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						KubernetesLabels: infrav1.Labels{"env": "prod"},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					Labels: map[string]string{"env": "staging"},
				},
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				if req.GetLabels().GetLabels()["env"] != "prod" {
					t.Errorf("expected label env=prod, got %v", req.GetLabels().GetLabels())
				}
			},
		},
		{
			name:     "no diff on image type when case differs (case-insensitive match)",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						ImageType: ptr.To("cos_containerd"),
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					ImageType: "COS_CONTAINERD",
				},
			},
			wantNeedUpdate: false,
		},
		{
			name:     "diff on image type triggers update",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						ImageType: ptr.To("ubuntu_containerd"),
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					ImageType: "COS_CONTAINERD",
				},
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				if req.GetImageType() != "ubuntu_containerd" {
					t.Errorf("expected image type ubuntu_containerd, got %v", req.GetImageType())
				}
			},
		},
		{
			name:     "diff on instance type triggers update",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						InstanceType: ptr.To("n1-standard-4"),
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					MachineType: "n1-standard-2",
				},
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				if req.GetMachineType() != "n1-standard-4" {
					t.Errorf("expected machine type n1-standard-4, got %v", req.GetMachineType())
				}
			},
		},
		{
			name:     "no diff on instance type when values match",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						InstanceType: ptr.To("n1-standard-4"),
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					MachineType: "n1-standard-4",
				},
			},
			wantNeedUpdate: false,
		},
		{
			name:        "no update when instance type is unset",
			location:    zonalLocation,
			machinePool: defaultGCPManagedMachinePool(),
			mp:          defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					MachineType: "n1-standard-4",
				},
			},
			wantNeedUpdate: false,
		},
		{
			name:     "diff on upgrade settings triggers update",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						UpgradeSettings: &infrav1exp.NodePoolUpgradeSettings{
							Strategy:       ptr.To("SURGE"),
							MaxSurge:       ptr.To(int32(1)),
							MaxUnavailable: ptr.To(int32(0)),
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				if req.GetUpgradeSettings().GetMaxSurge() != 1 {
					t.Errorf("expected upgrade settings max surge 1, got %v", req.GetUpgradeSettings().GetMaxSurge())
				}
				if req.GetUpgradeSettings().GetStrategy() != containerpb.NodePoolUpdateStrategy_SURGE {
					t.Errorf("expected upgrade settings strategy SURGE, got %v", req.GetUpgradeSettings().GetStrategy())
				}
			},
		},
		{
			name:     "update not needed if defaults align",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						UpgradeSettings: &infrav1exp.NodePoolUpgradeSettings{
							Strategy: ptr.To("SURGE"),
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
					MaxSurge:       1,
					MaxUnavailable: 0,
					Strategy:       &surgeUpdateStrategy,
				},
			},
			wantNeedUpdate: false,
		},
		{
			name:        "no update when upgrade settings unset",
			location:    zonalLocation,
			machinePool: defaultGCPManagedMachinePool(),
			mp:          defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
				UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
					MaxSurge: 1,
				},
			},
			wantNeedUpdate: false,
		},
		{
			name:     "diff on network tags triggers update",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						NodeNetwork: infrav1exp.NodeNetworkConfig{
							Tags: []string{"tag-a", "tag-b"},
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					Tags: []string{"tag-a"},
				},
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				if len(req.GetTags().GetTags()) != 2 {
					t.Errorf("expected 2 tags, got %v", req.GetTags().GetTags())
				}
			},
		},
		{
			name:     "diff on node locations triggers update",
			location: regionalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						NodeLocations: []string{"us-central1-a", "us-central1-b"},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config:    &containerpb.NodeConfig{},
				Locations: []string{"us-central1-a"},
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				if len(req.GetLocations()) != 2 {
					t.Errorf("expected 2 locations, got %v", req.GetLocations())
				}
			},
		},
		{
			// GKE omits TaintConfig entirely for a pool that has never set one, so a spec that
			// leaves the field unset must not register a diff on every reconcile.
			name:        "no diff when architecture taint behavior is unset",
			machinePool: defaultGCPManagedMachinePool(),
			mp:          defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			wantNeedUpdate: false,
		},
		{
			name: "diff on architecture taint behavior triggers update",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						ArchitectureTaintBehavior: ptr.To(infrav1exp.ArchitectureTaintBehaviorNone),
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				if got := req.GetTaintConfig().GetArchitectureTaintBehavior(); got != containerpb.TaintConfig_NONE {
					t.Errorf("expected architecture taint behavior NONE, got %v", got)
				}
			},
		},
		{
			name: "no diff when architecture taint behavior already matches",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						ArchitectureTaintBehavior: ptr.To(infrav1exp.ArchitectureTaintBehaviorNone),
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					TaintConfig: &containerpb.TaintConfig{
						ArchitectureTaintBehavior: containerpb.TaintConfig_NONE.Enum(),
					},
				},
			},
			wantNeedUpdate: false,
		},
		{
			name: "no diff for BLUE_GREEN updatestrategy if identical",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						UpgradeSettings: &infrav1exp.NodePoolUpgradeSettings{
							Strategy: new("BLUE_GREEN"),
							BlueGreenSettings: &infrav1exp.BlueGreenSettings{
								StandardRolloutPolicy: &infrav1exp.StandardRolloutPolicy{
									BatchNodeCount: &batchNodeCount,
								},
							},
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
					Strategy: &blueGreenUpdateStrategy,
					BlueGreenSettings: &containerpb.BlueGreenSettings{
						NodePoolSoakDuration: durationpb.New(1 * time.Hour),
						RolloutPolicy: &containerpb.BlueGreenSettings_StandardRolloutPolicy_{
							StandardRolloutPolicy: &containerpb.BlueGreenSettings_StandardRolloutPolicy{
								UpdateBatchSize:   &containerpb.BlueGreenSettings_StandardRolloutPolicy_BatchNodeCount{BatchNodeCount: 50},
								BatchSoakDuration: durationpb.New(0),
							},
						},
					},
				},
			},
			wantNeedUpdate: false,
		},
		{
			name: "change in BLUE_GREEN percentage gives update",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						UpgradeSettings: &infrav1exp.NodePoolUpgradeSettings{
							Strategy: new("BLUE_GREEN"),
							BlueGreenSettings: &infrav1exp.BlueGreenSettings{
								StandardRolloutPolicy: &infrav1exp.StandardRolloutPolicy{
									BatchPercentage: &batchPercentage,
								},
							},
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
					Strategy: &blueGreenUpdateStrategy,
					BlueGreenSettings: &containerpb.BlueGreenSettings{
						NodePoolSoakDuration: durationpb.New(1 * time.Hour),
						RolloutPolicy: &containerpb.BlueGreenSettings_StandardRolloutPolicy_{
							StandardRolloutPolicy: &containerpb.BlueGreenSettings_StandardRolloutPolicy{
								UpdateBatchSize:   &containerpb.BlueGreenSettings_StandardRolloutPolicy_BatchPercentage{BatchPercentage: batchPercentageFloat},
								BatchSoakDuration: durationpb.New(0),
							},
						},
					},
				},
			},
			wantNeedUpdate: true,
			validateUpdateFunc: func(t *testing.T, req *containerpb.UpdateNodePoolRequest) {
				t.Helper()
				g := NewWithT(t)

				g.Expect(req.GetUpgradeSettings().GetBlueGreenSettings().GetStandardRolloutPolicy().GetBatchPercentage()).To(Equal(float32(0.75)))
			},
		},
		{
			name: "change in strategy to BLUE_GREEN gives update",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						UpgradeSettings: &infrav1exp.NodePoolUpgradeSettings{
							Strategy: new("BLUE_GREEN"),
							BlueGreenSettings: &infrav1exp.BlueGreenSettings{
								StandardRolloutPolicy: &infrav1exp.StandardRolloutPolicy{
									BatchPercentage: &batchPercentage,
								},
							},
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
					Strategy:       &surgeUpdateStrategy,
					MaxUnavailable: 5,
					MaxSurge:       10,
				},
			},
			wantNeedUpdate: true,
		},
		{
			name: "change in strategy from SURGE to BLUE_GREEN",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						UpgradeSettings: &infrav1exp.NodePoolUpgradeSettings{
							Strategy: new("SURGE"),
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
					Strategy: &blueGreenUpdateStrategy,
					BlueGreenSettings: &containerpb.BlueGreenSettings{
						NodePoolSoakDuration: durationpb.New(1 * time.Hour),
						RolloutPolicy: &containerpb.BlueGreenSettings_StandardRolloutPolicy_{
							StandardRolloutPolicy: &containerpb.BlueGreenSettings_StandardRolloutPolicy{
								UpdateBatchSize:   &containerpb.BlueGreenSettings_StandardRolloutPolicy_BatchPercentage{BatchPercentage: batchPercentageFloat},
								BatchSoakDuration: durationpb.New(0),
							},
						},
					},
				},
			},
			wantNeedUpdate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestService(tt.machinePool, tt.mp, defaultControlPlane(), tt.location)
			needUpdate, req := svc.checkDiffAndPrepareUpdateConfig(tt.existingNodePool, tt.existingTemplateLabels)
			if needUpdate != tt.wantNeedUpdate {
				t.Errorf("checkDiffAndPrepareUpdateConfig() needUpdate = %v, want %v", needUpdate, tt.wantNeedUpdate)
			}
			if tt.validateUpdateFunc != nil {
				tt.validateUpdateFunc(t, req)
			}
		})
	}
}

func TestCheckDiffAndPrepareUpdateConfig_Sequence(t *testing.T) {
	tests := []struct {
		name                   string
		machinePool            *infrav1exp.GCPManagedMachinePool
		mp                     *clusterv1.MachinePool
		location               location.ResolvedLocation
		existingNodePool       *containerpb.NodePool
		existingTemplateLabels map[string]string
		wantSequence           []*containerpb.UpdateNodePoolRequest
	}{
		{
			name: "locations is always alone",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						NodeLocations: []string{"us-central1-a", "us-central1-b"},
						KubernetesLabels: infrav1.Labels{
							"foo": "bar",
							"a":   "b",
						},
					},
				},
			},
			mp:       defaultMachinePool(),
			location: regionalLocation,
			existingNodePool: &containerpb.NodePool{
				Locations: []string{"us-central1-c", "us-central1-d"},
				Config: &containerpb.NodeConfig{
					Labels: map[string]string{
						"foo": "bar",
					},
				},
			},
			wantSequence: []*containerpb.UpdateNodePoolRequest{
				{
					Labels: &containerpb.NodeLabels{Labels: map[string]string{
						"a":   "b",
						"foo": "bar",
					}},
				},
				{
					Locations: []string{"us-central1-a", "us-central1-b"},
				},
			},
		},
		{
			name: "upgrade settings comes before machine type",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						UpgradeSettings: &infrav1exp.NodePoolUpgradeSettings{
							Strategy:       new("SURGE"),
							MaxSurge:       new(int32(5)),
							MaxUnavailable: new(int32(1)),
						},
						InstanceType: new("n2-standard-4"),
					},
				},
			},
			mp:       defaultMachinePool(),
			location: regionalLocation,
			existingNodePool: &containerpb.NodePool{
				UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
					MaxSurge:       10,
					MaxUnavailable: 1,
					Strategy:       &surgeUpdateStrategy,
				},
				Config: &containerpb.NodeConfig{
					MachineType: "n2-standard-8",
				},
			},
			wantSequence: []*containerpb.UpdateNodePoolRequest{
				{
					UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
						MaxSurge:       5,
						MaxUnavailable: 1,
						Strategy:       &surgeUpdateStrategy,
					},
				},
				{
					MachineType: "n2-standard-4",
				},
			},
		},
		{
			name: "everything is different",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						UpgradeSettings: &infrav1exp.NodePoolUpgradeSettings{
							MaxSurge:       new(int32(2)),
							MaxUnavailable: new(int32(1)),
						},
						KubernetesLabels: infrav1.Labels{"env": "prod"},
						KubernetesTaints: infrav1exp.Taints{
							{Effect: "NoSchedule", Key: "dedicated", Value: "gpu"},
						},
						ArchitectureTaintBehavior: new(infrav1exp.ArchitectureTaintBehaviorNone),
						ImageType:                 new("UBUNTU_CONTAINERD"),
						InstanceType:              new("n2-standard-4"),
						NodeLocations:             []string{"us-central1-a", "us-central1-b"},
						NodeNetwork:               infrav1exp.NodeNetworkConfig{Tags: []string{"t1", "t2"}},
						LinuxNodeConfig: &infrav1exp.LinuxNodeConfig{
							CgroupMode: new(infrav1exp.ManagedNodePoolCgroupMode(2)),
						},
						NodeSecurity: infrav1exp.NodeSecurityConfig{
							WorkloadMetadataMode: new(infrav1exp.WorkloadMetadataModeGKEMetadata),
						},
					},
				},
			},
			mp: &clusterv1.MachinePool{
				Spec: clusterv1.MachinePoolSpec{
					Replicas: new(int32(3)),
					Template: clusterv1.MachineTemplateSpec{
						Spec: clusterv1.MachineSpec{
							Version: "v1.35.0",
						},
					},
				},
			},
			location: regionalLocation,
			existingNodePool: &containerpb.NodePool{
				Version:   "1.34.0-gke.1",
				Locations: []string{"us-central1-a"},
				Config: &containerpb.NodeConfig{
					Labels:      map[string]string{"env": "dev"},
					ImageType:   "COS_CONTAINERD",
					MachineType: "n2-standard-2",
				},
			},
			wantSequence: []*containerpb.UpdateNodePoolRequest{
				{
					UpgradeSettings: &containerpb.NodePool_UpgradeSettings{
						MaxSurge: 2, MaxUnavailable: 1, Strategy: &surgeUpdateStrategy,
					},
					Labels: &containerpb.NodeLabels{Labels: map[string]string{"env": "prod"}},
					Taints: &containerpb.NodeTaints{Taints: []*containerpb.NodeTaint{
						{Key: "dedicated", Value: "gpu", Effect: containerpb.NodeTaint_NO_SCHEDULE},
					}},
					Tags: &containerpb.NetworkTags{Tags: []string{"t1", "t2"}},
				},
				{NodeVersion: "1.35.0"},
				{TaintConfig: &containerpb.TaintConfig{
					ArchitectureTaintBehavior: containerpb.TaintConfig_NONE.Enum(),
				}},
				{ImageType: "UBUNTU_CONTAINERD"},
				{MachineType: "n2-standard-4"},
				{Locations: []string{"us-central1-a", "us-central1-b"}},
				{LinuxNodeConfig: &containerpb.LinuxNodeConfig{
					CgroupMode: containerpb.LinuxNodeConfig_CGROUP_MODE_V2,
				}},
				{WorkloadMetadataConfig: &containerpb.WorkloadMetadataConfig{
					Mode: containerpb.WorkloadMetadataConfig_GKE_METADATA,
				}},
			},
		},
		{
			name:        "when everything matches there's no update sequence",
			location:    zonalLocation,
			machinePool: defaultGCPManagedMachinePool(),
			mp:          defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
		},
		{
			name:        "clearing works correctly for fields that support it",
			location:    regionalLocation,
			machinePool: defaultGCPManagedMachinePool(),
			mp:          defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					Labels: map[string]string{"env": "prod"},
					Taints: []*containerpb.NodeTaint{
						{
							Key:    "my-taint",
							Value:  "set",
							Effect: containerpb.NodeTaint_NO_SCHEDULE,
						},
					},
					Tags: []string{
						"tag-a",
						"tag-b",
					},
				},
			},
			wantSequence: []*containerpb.UpdateNodePoolRequest{
				{
					Labels: &containerpb.NodeLabels{},
					Taints: &containerpb.NodeTaints{},
					Tags:   &containerpb.NetworkTags{},
				},
			},
		},
		{
			name:     "if fields are empty, they converge against nil",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						KubernetesLabels: infrav1.Labels{},
						KubernetesTaints: infrav1exp.Taints{},
						NodeNetwork:      infrav1exp.NodeNetworkConfig{Tags: []string{}},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
		},
		{
			name:     "resource labels appear at the correct position in the order",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						InstanceType: new("n2-standard-8"),
						AdditionalLabels: map[string]string{
							"foo": "bar",
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					MachineType: "n2-standard-4",
				},
			},
			existingTemplateLabels: map[string]string{
				"bing":           "bong",
				capgClusterLabel: "owned",
			},
			wantSequence: []*containerpb.UpdateNodePoolRequest{
				{
					MachineType: "n2-standard-8",
				},
				{
					ResourceLabels: &containerpb.ResourceLabels{Labels: map[string]string{
						"foo":            "bar",
						capgClusterLabel: "owned",
					}},
				},
			},
		},
		{
			name:     "resource labels are split from locations",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						AdditionalLabels: map[string]string{
							"foo": "bar",
						},
						NodeLocations: []string{
							"us-central1-a",
							"us-central1-b",
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
				Locations: []string{
					"us-central1-c",
					"us-central1-d",
				},
			},
			existingTemplateLabels: map[string]string{
				"bing":           "bong",
				capgClusterLabel: "owned",
			},
			wantSequence: []*containerpb.UpdateNodePoolRequest{
				{
					ResourceLabels: &containerpb.ResourceLabels{Labels: map[string]string{
						"foo":            "bar",
						capgClusterLabel: "owned",
					}},
				},
				{
					Locations: []string{
						"us-central1-a",
						"us-central1-b",
					},
				},
			},
		},
		{
			name:     "when resource labels match the template nothing happens",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						AdditionalLabels: map[string]string{
							"foo": "bar",
						},
					},
				},
			},
			mp: defaultMachinePool(),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			existingTemplateLabels: map[string]string{
				"foo":            "bar",
				capgClusterLabel: "owned",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			svc := newTestService(tt.machinePool, tt.mp, defaultControlPlane(), tt.location)
			templateLabels := tt.existingTemplateLabels
			for _, wantedRequest := range tt.wantSequence {
				needUpdate, req := svc.checkDiffAndPrepareUpdateConfig(tt.existingNodePool, templateLabels)
				g.Expect(needUpdate).To(BeTrue())
				g.Expect(req).To(BeComparableTo(wantedRequest, protocmp.Transform(), protocmp.IgnoreFields(&containerpb.UpdateNodePoolRequest{}, "name")))
				applyNodeUpdateReqToNodepool(t, req, tt.existingNodePool, &templateLabels)
			}
			needUpdate, req := svc.checkDiffAndPrepareUpdateConfig(tt.existingNodePool, templateLabels)
			g.Expect(needUpdate).To(BeFalse())
			g.Expect(req).To(BeNil())
		})
	}
}

func TestCheckDiffAndPrepareUpdateConfig_WorkloadMetadataMode(t *testing.T) {
	controlPlane := &infrav1exp.GCPManagedControlPlane{
		Spec: infrav1exp.GCPManagedControlPlaneSpec{
			GCPManagedControlPlaneClassSpec: infrav1exp.GCPManagedControlPlaneClassSpec{
				Project:     gcpProjectName,
				Location:    "us-central1-a",
				ClusterName: gcpClusterName,
			},
		},
	}

	tests := []struct {
		name                 string
		location             location.ResolvedLocation
		workloadMetadataMode *infrav1exp.WorkloadMetadataMode
		existingNodePool     *containerpb.NodePool
		wantMetadataMode     *containerpb.WorkloadMetadataConfig_Mode
	}{
		{
			name:                 "nil mode does not trigger update even when existing has GKE_METADATA",
			location:             zonalLocation,
			workloadMetadataMode: nil,
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					WorkloadMetadataConfig: &containerpb.WorkloadMetadataConfig{
						Mode: containerpb.WorkloadMetadataConfig_GKE_METADATA,
					},
				},
			},
			wantMetadataMode: nil,
		},
		{
			name:                 "GKE_METADATA mode triggers update when existing is unset",
			location:             zonalLocation,
			workloadMetadataMode: ptr.To(infrav1exp.WorkloadMetadataModeGKEMetadata),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{},
			},
			wantMetadataMode: ptr.To(containerpb.WorkloadMetadataConfig_GKE_METADATA),
		},
		{
			name:                 "GCE_METADATA mode triggers update when existing has GKE_METADATA",
			location:             zonalLocation,
			workloadMetadataMode: ptr.To(infrav1exp.WorkloadMetadataModeGCEMetadata),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					WorkloadMetadataConfig: &containerpb.WorkloadMetadataConfig{
						Mode: containerpb.WorkloadMetadataConfig_GKE_METADATA,
					},
				},
			},
			wantMetadataMode: ptr.To(containerpb.WorkloadMetadataConfig_GCE_METADATA),
		},
		{
			name:                 "no update when desired GKE_METADATA matches existing",
			location:             zonalLocation,
			workloadMetadataMode: ptr.To(infrav1exp.WorkloadMetadataModeGKEMetadata),
			existingNodePool: &containerpb.NodePool{
				Config: &containerpb.NodeConfig{
					WorkloadMetadataConfig: &containerpb.WorkloadMetadataConfig{
						Mode: containerpb.WorkloadMetadataConfig_GKE_METADATA,
					},
				},
			},
			wantMetadataMode: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			machinePool := &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						NodePoolName: nodePoolName,
						NodeSecurity: infrav1exp.NodeSecurityConfig{
							WorkloadMetadataMode: tt.workloadMetadataMode,
						},
					},
				},
			}

			svc := newTestNodePoolService(machinePool, controlPlane, tt.location)
			_, updateReq := svc.checkDiffAndPrepareUpdateConfig(tt.existingNodePool, nil)

			if tt.wantMetadataMode == nil {
				if updateReq.GetWorkloadMetadataConfig() != nil {
					t.Errorf("expected nil WorkloadMetadataConfig, got %v", updateReq.GetWorkloadMetadataConfig())
				}
			} else if mode := updateReq.GetWorkloadMetadataConfig().GetMode(); mode != *tt.wantMetadataMode {
				t.Errorf("expected WorkloadMetadataConfig.Mode %v, got %v", *tt.wantMetadataMode, mode)
			}
		})
	}
}

func TestCheckDiffAndPrepareUpdateSize(t *testing.T) {
	tests := []struct {
		name             string
		location         location.ResolvedLocation
		machinePool      *infrav1exp.GCPManagedMachinePool
		mp               *clusterv1.MachinePool
		controlPlane     *infrav1exp.GCPManagedControlPlane
		existingNodePool *containerpb.NodePool
		wantNeedUpdate   bool
		wantNodeCount    int32
		wantErr          bool
	}{
		{
			name:         "no diff when replica count matches",
			location:     zonalLocation,
			machinePool:  createGCPManagedMachinePoolWithProviderList(3),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(3))}},
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 3,
				Locations:        []string{"us-central1-a"},
			},
			wantNeedUpdate: false,
		},
		{
			name:         "diff detected when replica count increases",
			location:     zonalLocation,
			machinePool:  createGCPManagedMachinePoolWithProviderList(3),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(5))}},
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 3,
				Locations:        []string{"us-central1-a"},
			},
			wantNeedUpdate: true,
			wantNodeCount:  5,
		},
		{
			name:         "diff detected when replica count decreases",
			location:     zonalLocation,
			machinePool:  createGCPManagedMachinePoolWithProviderList(3),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(1))}},
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 3,
				Locations:        []string{"us-central1-a"},
			},
			wantNeedUpdate: true,
			wantNodeCount:  1,
		},
		{
			name:     "autoscaling enabled suppresses size update",
			location: zonalLocation,
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						Scaling: &infrav1exp.NodePoolAutoScaling{
							MinCount: ptr.To(int32(1)),
							MaxCount: ptr.To(int32(10)),
						},
					},
				},
			},
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(4))}},
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 3,
				Locations:        []string{"us-central1-a", "us-central1-b", "us-central1-c"},
			},
			wantNeedUpdate: false,
		},
		{
			name:         "nil Scaling spec does not suppress size update",
			location:     zonalLocation,
			machinePool:  createGCPManagedMachinePoolWithProviderList(3),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(5))}},
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 3,
				Locations:        []string{"us-central1-a"},
			},
			wantNeedUpdate: true,
			wantNodeCount:  5,
		},
		{
			name:        "regional cluster divides replicas by zone count",
			location:    regionalLocation,
			machinePool: createGCPManagedMachinePoolWithProviderList(6),
			mp:          &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(6))}},
			controlPlane: &infrav1exp.GCPManagedControlPlane{
				Spec: infrav1exp.GCPManagedControlPlaneSpec{
					GCPManagedControlPlaneClassSpec: infrav1exp.GCPManagedControlPlaneClassSpec{
						Project:     gcpProjectName,
						ClusterName: gcpClusterName,
					},
				},
			},
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 2,
			},
			wantNeedUpdate: false,
		},
		{
			name:        "zonal cluster divides replicas by zone count (should be 1)",
			location:    zonalLocation,
			machinePool: createGCPManagedMachinePoolWithProviderList(3),
			mp:          &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(3))}},
			controlPlane: &infrav1exp.GCPManagedControlPlane{
				Spec: infrav1exp.GCPManagedControlPlaneSpec{
					GCPManagedControlPlaneClassSpec: infrav1exp.GCPManagedControlPlaneClassSpec{
						Project:     gcpProjectName,
						ClusterName: gcpClusterName,
					},
				},
			},
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 3,
			},
			wantNeedUpdate: false,
		},
		{
			name:        "regional cluster detects diff after division",
			location:    regionalLocation,
			machinePool: createGCPManagedMachinePoolWithProviderList(6),
			mp:          &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(9))}},
			controlPlane: &infrav1exp.GCPManagedControlPlane{
				Spec: infrav1exp.GCPManagedControlPlaneSpec{
					GCPManagedControlPlaneClassSpec: infrav1exp.GCPManagedControlPlaneClassSpec{
						Project:     gcpProjectName,
						Location:    "us-central1",
						ClusterName: gcpClusterName,
					},
				},
			},
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 2,
				Locations:        []string{"us-central1-a", "us-central1-b", "us-central1-c"},
			},
			wantNeedUpdate: true,
			wantNodeCount:  3,
		},
		{
			name:        "regional with no locations but replicas that do not divide into 3",
			location:    regionalLocation,
			machinePool: defaultGCPManagedMachinePool(),
			mp:          &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(4))}},
			controlPlane: &infrav1exp.GCPManagedControlPlane{
				Spec: infrav1exp.GCPManagedControlPlaneSpec{
					GCPManagedControlPlaneClassSpec: infrav1exp.GCPManagedControlPlaneClassSpec{
						Project:     gcpProjectName,
						Location:    "us-central1",
						ClusterName: gcpClusterName,
					},
				},
			},
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 2,
			},
			wantErr: true,
		},
		{
			name:        "regional with locations but replicas that do not divide the number of locations",
			location:    regionalLocation,
			machinePool: defaultGCPManagedMachinePool(),
			mp:          &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(4))}},
			controlPlane: &infrav1exp.GCPManagedControlPlane{
				Spec: infrav1exp.GCPManagedControlPlaneSpec{
					GCPManagedControlPlaneClassSpec: infrav1exp.GCPManagedControlPlaneClassSpec{
						Project:     gcpProjectName,
						Location:    "us-central1",
						ClusterName: gcpClusterName,
					},
				},
			},
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 2,
				Locations:        []string{"us-central1-a", "us-central-1b", "us-central-1c"},
			},
			wantErr: true,
		},
		{
			name:        "regional with 0 replicas",
			location:    regionalLocation,
			machinePool: defaultGCPManagedMachinePool(),
			mp:          &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(0))}},
			controlPlane: &infrav1exp.GCPManagedControlPlane{
				Spec: infrav1exp.GCPManagedControlPlaneSpec{
					GCPManagedControlPlaneClassSpec: infrav1exp.GCPManagedControlPlaneClassSpec{
						Project:     gcpProjectName,
						Location:    "us-central1",
						ClusterName: gcpClusterName,
					},
				},
			},
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 0,
				Locations:        []string{"us-central1-a", "us-central-1b", "us-central-1c"},
			},
			wantNeedUpdate: false,
		},
		{
			name:         "autoscaler shrinks pool, then autoscaler disabled (regional)",
			machinePool:  createGCPManagedMachinePoolWithProviderList(1),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(3))}},
			location:     regionalLocation,
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 1,
				Locations:        []string{"us-central1-a", "us-central1-b", "us-central1-c"},
			},
			wantNeedUpdate: true,
			wantNodeCount:  1,
		},
		{
			name:         "autoscaler shrinks pool, then autoscaler disabled (zonal)",
			machinePool:  createGCPManagedMachinePoolWithProviderList(1),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(3))}},
			location:     regionalLocation,
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 3,
				Locations:        []string{"us-central1-a"},
			},
			wantNeedUpdate: true,
			wantNodeCount:  3,
		},
		{
			name:         "converged after autoscaler",
			machinePool:  createGCPManagedMachinePoolWithProviderList(3),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(3))}},
			location:     regionalLocation,
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 1,
				Locations:        []string{"us-central1-a", "us-central1-b", "us-central1-c"},
			},
			wantNeedUpdate: false,
		},
		{
			name:         "uneven number of replicas vs zones",
			machinePool:  createGCPManagedMachinePoolWithProviderList(3),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(4))}},
			location:     regionalLocation,
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 1,
				Locations:        []string{"us-central1-a", "us-central1-b", "us-central1-c"},
			},
			wantNeedUpdate: false,
			wantErr:        true,
		},
		{
			name:         "observed is above desired",
			machinePool:  createGCPManagedMachinePoolWithProviderList(6),
			mp:           &clusterv1.MachinePool{Spec: clusterv1.MachinePoolSpec{Replicas: ptr.To(int32(3))}},
			location:     regionalLocation,
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				InitialNodeCount: 1,
				Locations:        []string{"us-central1-a", "us-central1-b", "us-central1-c"},
			},
			wantNeedUpdate: true,
			wantNodeCount:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			svc := newTestService(tt.machinePool, tt.mp, tt.controlPlane, tt.location)
			needUpdate, req, err := svc.checkDiffAndPrepareUpdateSize(tt.existingNodePool)

			g.Expect(err != nil).To(Equal(tt.wantErr))
			if needUpdate != tt.wantNeedUpdate {
				t.Errorf("checkDiffAndPrepareUpdateSize() needUpdate = %v, want %v", needUpdate, tt.wantNeedUpdate)
			}
			if tt.wantNeedUpdate && req != nil && req.GetNodeCount() != tt.wantNodeCount {
				t.Errorf("checkDiffAndPrepareUpdateSize() NodeCount = %v, want %v", req.GetNodeCount(), tt.wantNodeCount)
			}
		})
	}
}

func TestCheckDiffAndPrepareUpdateAutoscaling(t *testing.T) {
	tests := []struct {
		name             string
		machinePool      *infrav1exp.GCPManagedMachinePool
		mp               *clusterv1.MachinePool
		controlPlane     *infrav1exp.GCPManagedControlPlane
		existingNodePool *containerpb.NodePool
		wantNeedUpdate   bool
		wantEnabled      bool
	}{
		{
			name: "empty scaling block enables autoscaling",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						Scaling: &infrav1exp.NodePoolAutoScaling{},
					},
				},
			},
			mp:           defaultMachinePool(),
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				Autoscaling: &containerpb.NodePoolAutoscaling{
					Enabled:           false,
					TotalMinNodeCount: 0,
					TotalMaxNodeCount: 1,
					LocationPolicy:    containerpb.NodePoolAutoscaling_BALANCED,
				},
			},
			wantNeedUpdate: true,
			wantEnabled:    true,
		},
		{
			name:         "nil scaling but existing enabled (min 0 / max 1)",
			machinePool:  defaultGCPManagedMachinePool(),
			mp:           defaultMachinePool(),
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				Autoscaling: &containerpb.NodePoolAutoscaling{
					Enabled:      true,
					MinNodeCount: 0,
					MaxNodeCount: 1,
				},
			},
			wantNeedUpdate: false,
		},
		{
			name:         "nil scaling but existing {}",
			machinePool:  defaultGCPManagedMachinePool(),
			mp:           defaultMachinePool(),
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				Autoscaling: &containerpb.NodePoolAutoscaling{},
			},
			wantNeedUpdate: false,
		},
		{
			name: "disabled against existing enabled",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						Scaling: &infrav1exp.NodePoolAutoScaling{
							EnableAutoscaling: new(false),
						},
					},
				},
			},
			mp:           defaultMachinePool(),
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				Autoscaling: &containerpb.NodePoolAutoscaling{
					Enabled: true,
				},
			},
			wantNeedUpdate: true,
		},
		{
			name: "enabled with min/max different from existing",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						Scaling: &infrav1exp.NodePoolAutoScaling{
							EnableAutoscaling: new(true),
							MinCount:          new(int32(0)),
							MaxCount:          new(int32(4)),
						},
					},
				},
			},
			mp:           defaultMachinePool(),
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				Autoscaling: &containerpb.NodePoolAutoscaling{
					Enabled:           true,
					TotalMinNodeCount: int32(7),
					TotalMaxNodeCount: int32(14),
				},
			},
			wantNeedUpdate: true,
			wantEnabled:    true,
		},
		{
			name: "enabled with equal settings",
			machinePool: &infrav1exp.GCPManagedMachinePool{
				Spec: infrav1exp.GCPManagedMachinePoolSpec{
					GCPManagedMachinePoolClassSpec: infrav1exp.GCPManagedMachinePoolClassSpec{
						Scaling: &infrav1exp.NodePoolAutoScaling{
							EnableAutoscaling: new(true),
							MinCount:          new(int32(0)),
							MaxCount:          new(int32(4)),
						},
					},
				},
			},
			mp:           defaultMachinePool(),
			controlPlane: defaultControlPlane(),
			existingNodePool: &containerpb.NodePool{
				Autoscaling: &containerpb.NodePoolAutoscaling{
					Enabled:           true,
					TotalMinNodeCount: int32(0),
					TotalMaxNodeCount: int32(4),
					LocationPolicy:    containerpb.NodePoolAutoscaling_BALANCED,
				},
			},
			wantNeedUpdate: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestService(tt.machinePool, tt.mp, tt.controlPlane, zonalLocation)
			needUpdate, req := svc.checkDiffAndPrepareUpdateAutoscaling(tt.existingNodePool)
			if needUpdate != tt.wantNeedUpdate {
				t.Errorf("checkDiffAndPrepareUpdateAutoscaling() needUpdate = %v, want %v", needUpdate, tt.wantNeedUpdate)
			}
			if tt.wantNeedUpdate && req.GetAutoscaling().GetEnabled() != tt.wantEnabled {
				t.Errorf("wanted enabled to be %v, but was %v", tt.wantEnabled, req.GetAutoscaling().GetEnabled())
			}
		})
	}
}

type fakeClusterManager struct {
	containerpb.UnimplementedClusterManagerServer
	nodePool                 *containerpb.NodePool
	operations               []*containerpb.Operation
	listOperationsError      error
	listOpsCallCounter       int
	setNodePoolSizeRecording *containerpb.SetNodePoolSizeRequest
}

func (f *fakeClusterManager) GetNodePool(_ context.Context, _ *containerpb.GetNodePoolRequest) (*containerpb.NodePool, error) {
	return f.nodePool, nil
}

func (f *fakeClusterManager) ListOperations(_ context.Context, _ *containerpb.ListOperationsRequest) (*containerpb.ListOperationsResponse, error) {
	f.listOpsCallCounter++
	if f.listOperationsError != nil {
		return nil, f.listOperationsError
	}

	return &containerpb.ListOperationsResponse{
		Operations:   f.operations,
		MissingZones: nil,
	}, nil
}

func (f *fakeClusterManager) SetNodePoolSize(_ context.Context, req *containerpb.SetNodePoolSizeRequest) (*containerpb.Operation, error) {
	f.setNodePoolSizeRecording = req
	return &containerpb.Operation{
		Name: "bar",
	}, nil
}

type fakeResolver struct{}

func (f *fakeResolver) Resolve(_ context.Context, _, _ string) (*location.ResolvedLocation, error) {
	return &location.ResolvedLocation{
		Region:   "us-central1",
		Zone:     new("us-central1-a"),
		Regional: false,
	}, nil
}

// newReconcileTestService returns a Service backed by a fake GKE API that always returns nodePool.
// The machine pool starts as ready, so tests can check that a reconcile marks it as not ready.
func newReconcileTestService(t *testing.T, replicas *int32, fakeCM *fakeClusterManager) *Service {
	t.Helper()
	ctx := context.TODO()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	containerpb.RegisterClusterManagerServer(server, fakeCM)
	go func() { _ = server.Serve(lis) }()
	t.Cleanup(server.Stop)

	mcClient, err := container.NewClusterManagerClient(ctx,
		option.WithEndpoint(lis.Addr().String()),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	)
	if err != nil {
		t.Fatal(err)
	}
	// The compute clients are never called because the node pool has no instance groups.
	migClient, err := compute.NewInstanceGroupManagersRESTClient(ctx, option.WithoutAuthentication())
	if err != nil {
		t.Fatal(err)
	}
	templatesClient, err := compute.NewInstanceTemplatesRESTClient(ctx, option.WithoutAuthentication())
	if err != nil {
		t.Fatal(err)
	}

	gcpMachinePool := &infrav1exp.GCPManagedMachinePool{ObjectMeta: metav1.ObjectMeta{Name: nodePoolName}}
	gcpMachinePool.Status.Ready = true
	v1beta1conditions.MarkTrue(gcpMachinePool, clusterv1beta1.ReadyCondition)
	v1beta2conditions.Set(gcpMachinePool, metav1.Condition{
		Type:   infrav1exp.GCPManagedMachinePoolReadyCondition,
		Status: metav1.ConditionTrue,
		Reason: infrav1exp.GKEMachinePoolCreatedReason,
	})

	machinePool := defaultMachinePool()
	machinePool.Spec.Replicas = replicas

	s, err := scope.NewManagedMachinePoolScope(ctx, scope.ManagedMachinePoolScopeParams{
		Client:                      fake.NewClientBuilder().WithScheme(scheme.Scheme).Build(),
		Cluster:                     &clusterv1.Cluster{ObjectMeta: metav1.ObjectMeta{Name: capiClusterName}},
		MachinePool:                 machinePool,
		GCPManagedCluster:           &infrav1exp.GCPManagedCluster{},
		GCPManagedControlPlane:      defaultControlPlane(),
		GCPManagedMachinePool:       gcpMachinePool,
		ManagedClusterClient:        mcClient,
		InstanceGroupManagersClient: migClient,
		InstanceTemplatesClient:     templatesClient,
		Resolver:                    &fakeResolver{},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close(ctx) })

	return New(s)
}

func TestService_Reconcile(t *testing.T) {
	tests := []struct {
		name        string
		nodePool    *containerpb.NodePool
		replicas    *int32
		wantErr     bool
		wantReason  string
		wantMessage string
		wantRequeue bool
	}{
		{
			name: "node pool in error",
			nodePool: &containerpb.NodePool{
				Status:     containerpb.NodePool_ERROR,
				Conditions: []*containerpb.StatusCondition{{Message: "quota exceeded"}},
			},
			replicas:    new(int32(3)),
			wantReason:  infrav1exp.GKEMachinePoolErrorReason,
			wantMessage: "quota exceeded",
			wantRequeue: false,
		},
		{
			name:        "node pool running with error",
			nodePool:    &containerpb.NodePool{Status: containerpb.NodePool_RUNNING_WITH_ERROR},
			replicas:    new(int32(3)),
			wantReason:  infrav1exp.GKEMachinePoolErrorReason,
			wantRequeue: false,
		},
		{
			name:        "node pool provisioning",
			nodePool:    &containerpb.NodePool{Status: containerpb.NodePool_PROVISIONING},
			replicas:    new(int32(3)),
			wantReason:  infrav1exp.GKEMachinePoolCreatingReason,
			wantRequeue: true,
		},
		{
			name:        "node pool stopping",
			nodePool:    &containerpb.NodePool{Status: containerpb.NodePool_STOPPING},
			replicas:    new(int32(3)),
			wantReason:  infrav1exp.GKEMachinePoolDeletingReason,
			wantRequeue: false,
		},
		{
			name: "node pool running with non-multiple replicas",
			nodePool: &containerpb.NodePool{Status: containerpb.NodePool_RUNNING, Locations: []string{
				"us-central1-a", "us-central1-b", "us-central-1c",
			}},
			replicas:    new(int32(4)),
			wantReason:  infrav1exp.GKEMachinePoolReconciliationFailedReason,
			wantMessage: "updating node pool size: invalid replicas: 4 is not a multiple of the zone count (3)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.TODO()
			svc := newReconcileTestService(t, tt.replicas, &fakeClusterManager{nodePool: tt.nodePool})
			res, err := svc.Reconcile(ctx)
			if (res != ctrl.Result{}) != tt.wantRequeue {
				t.Errorf("Reconcile() got = %v, wanted requeue to be %v", res, tt.wantRequeue)
				return
			}
			if (err != nil) != tt.wantErr {
				t.Errorf("Service.Reconcile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			machinePool := svc.scope.GCPManagedMachinePool
			if machinePool.Status.Ready {
				t.Errorf("status.ready = true, want false")
			}

			for _, conditionType := range []clusterv1beta1.ConditionType{clusterv1beta1.ReadyCondition, infrav1exp.GKEMachinePoolReadyCondition} {
				c := v1beta1conditions.Get(machinePool, conditionType)
				if c == nil {
					t.Errorf("v1beta1 condition %s not set", conditionType)
					continue
				}
				if c.Status != corev1.ConditionFalse || c.Reason != tt.wantReason || c.Message != tt.wantMessage {
					t.Errorf("v1beta1 condition %s = %s/%s/%q, want False/%s/%q", conditionType, c.Status, c.Reason, c.Message, tt.wantReason, tt.wantMessage)
				}
			}

			for _, conditionType := range []string{infrav1exp.GCPManagedMachinePoolReadyCondition, infrav1exp.GCPManagedMachinePoolGKEMachinePoolReadyCondition} {
				c := v1beta2conditions.Get(machinePool, conditionType)
				if c == nil {
					t.Errorf("v1beta2 condition %s not set", conditionType)
					continue
				}
				if c.Status != metav1.ConditionFalse || c.Reason != tt.wantReason || c.Message != tt.wantMessage {
					t.Errorf("v1beta2 condition %s = %s/%s/%q, want False/%s/%q", conditionType, c.Status, c.Reason, c.Message, tt.wantReason, tt.wantMessage)
				}
			}
		})
	}
}

func TestService_ReconcileWithAutoscaling(t *testing.T) {
	tests := []struct {
		name                string
		nodePool            *containerpb.NodePool
		machinePoolReplicas int32
		scalingBlock        *infrav1exp.NodePoolAutoScaling
		wantRequeueAfter    time.Duration
	}{
		{
			name:     "nil scaling, no requeue",
			nodePool: &containerpb.NodePool{Status: containerpb.NodePool_RUNNING, Locations: []string{"us-central1-a"}},
		},
		{
			name: "autoscaling enabled, requeue triggered",
			nodePool: &containerpb.NodePool{Status: containerpb.NodePool_RUNNING, Locations: []string{"us-central1-a"}, Autoscaling: &containerpb.NodePoolAutoscaling{
				Enabled:           true,
				TotalMinNodeCount: 1,
				TotalMaxNodeCount: 6,
				LocationPolicy:    containerpb.NodePoolAutoscaling_BALANCED,
			}},
			scalingBlock: &infrav1exp.NodePoolAutoScaling{
				EnableAutoscaling: new(true),
				MinCount:          new(int32(1)),
				MaxCount:          new(int32(6)),
			},
			wantRequeueAfter: reconciler.DefaultRetryTime,
		},
		{
			name: "autoscaling disabled",
			nodePool: &containerpb.NodePool{Status: containerpb.NodePool_RUNNING, Locations: []string{"us-central1-a"}, Autoscaling: &containerpb.NodePoolAutoscaling{
				Enabled: false,
			}},
			scalingBlock: &infrav1exp.NodePoolAutoScaling{
				EnableAutoscaling: new(false),
			},
		},
		{
			name:         "empty scaling block",
			scalingBlock: &infrav1exp.NodePoolAutoScaling{},
			nodePool: &containerpb.NodePool{Status: containerpb.NodePool_RUNNING, Locations: []string{"us-central1-a"}, Autoscaling: &containerpb.NodePoolAutoscaling{
				Enabled:           true,
				TotalMinNodeCount: 0,
				TotalMaxNodeCount: 1,
				LocationPolicy:    containerpb.NodePoolAutoscaling_BALANCED,
			}},
			wantRequeueAfter: reconciler.DefaultRetryTime,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewWithT(t)
			svc := newReconcileTestService(t, nil, &fakeClusterManager{nodePool: test.nodePool})
			svc.scope.MachinePool.Spec.Replicas = new(test.machinePoolReplicas)
			svc.scope.GCPManagedMachinePool.Spec.Scaling = test.scalingBlock
			res, err := svc.Reconcile(t.Context())
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(res.RequeueAfter).To(Equal(test.wantRequeueAfter))
		})
	}
}

type wantedRequest struct {
	name      string
	nodeCount int32
}

func TestService_ReconcileOperationsGuard(t *testing.T) {
	tests := []struct {
		name                string
		operations          []*containerpb.Operation
		listOperationsError error
		wantedRequest       *wantedRequest
		wantedListCallCount int
		wantRequeue         bool
	}{
		{
			name: "busy cluster gives no update call",
			operations: []*containerpb.Operation{
				{
					Status:     containerpb.Operation_RUNNING,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/" + gcpClusterName,
				},
			},
			wantedListCallCount: 1,
			wantRequeue:         true,
		},
		{
			name:                "listing error still sends update",
			wantedListCallCount: 1,
			listOperationsError: errors.New("error listing operations"),
			wantedRequest: &wantedRequest{
				name:      nodePoolFullName,
				nodeCount: 3,
			},
			wantRequeue: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewWithT(t)
			fakeCM := fakeClusterManager{
				nodePool:            &containerpb.NodePool{Status: containerpb.NodePool_RUNNING, InitialNodeCount: 1, Locations: []string{"us-central1-a"}},
				operations:          test.operations,
				listOperationsError: test.listOperationsError,
			}
			svc := newReconcileTestService(t, new(int32(3)), &fakeCM)
			res, err := svc.Reconcile(t.Context())
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(fakeCM.listOpsCallCounter).To(Equal(test.wantedListCallCount))
			if test.wantedRequest != nil {
				g.Expect(fakeCM.setNodePoolSizeRecording.GetName()).To(Equal(test.wantedRequest.name))
				g.Expect(fakeCM.setNodePoolSizeRecording.GetNodeCount()).To(Equal(test.wantedRequest.nodeCount))
			} else {
				g.Expect(fakeCM.setNodePoolSizeRecording).To(BeNil())
			}

			if test.wantRequeue {
				g.Expect(res.RequeueAfter).ToNot(BeZero())
			} else {
				g.Expect(res.RequeueAfter).To(BeZero())
			}
		})
	}
}
