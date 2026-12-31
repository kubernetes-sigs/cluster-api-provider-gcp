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

package scope

import (
	"testing"

	. "github.com/onsi/gomega"
	"google.golang.org/api/compute/v1"
	"k8s.io/utils/ptr"

	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
	expinfrav1 "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
)

const (
	testRootKMSKeyName = "projects/test/locations/us-central1/keyRings/ring/cryptoKeys/root-key"
	testDiskKMSKeyName = "projects/test/locations/us-central1/keyRings/ring/cryptoKeys/disk-key"
)

func newTestMachinePoolScope(rootKey *infrav1.CustomerEncryptionKey, disks []infrav1.AttachedDiskSpec) *MachinePoolScope {
	return &MachinePoolScope{
		ClusterGetter: &ClusterScope{
			GCPCluster: &infrav1.GCPCluster{
				Spec: infrav1.GCPClusterSpec{Project: "test-project"},
			},
		},
		MachinePool: &clusterv1.MachinePool{
			Spec: clusterv1.MachinePoolSpec{
				Template: clusterv1.MachineTemplateSpec{
					Spec: clusterv1.MachineSpec{Version: "v1.33.0"},
				},
			},
		},
		GCPMachinePool: &expinfrav1.GCPMachinePool{
			Spec: expinfrav1.GCPMachinePoolSpec{
				Image:                 ptr.To("projects/test-project/global/images/test-image"),
				RootDiskEncryptionKey: rootKey,
				AdditionalDisks:       disks,
			},
		},
	}
}

func managedKey(name, serviceAccount string) *infrav1.CustomerEncryptionKey {
	key := &infrav1.CustomerEncryptionKey{
		KeyType:    infrav1.CustomerManagedKey,
		ManagedKey: &infrav1.ManagedKey{KMSKeyName: name},
	}
	if serviceAccount != "" {
		key.KMSKeyServiceAccount = ptr.To(serviceAccount)
	}
	return key
}

func TestMachinePoolInstanceAdditionalDiskSpecEncryptionKey(t *testing.T) {
	deviceType := infrav1.PdStandardDiskType
	rawKey := []byte("SGVsbG8gZnJvbSBHb29nbGUgQ2xvdWQgUGxhdGZvcm0=")

	tests := []struct {
		name    string
		rootKey *infrav1.CustomerEncryptionKey
		disks   []infrav1.AttachedDiskSpec
		want    []*compute.CustomerEncryptionKey
	}{
		{
			name:    "additional disk uses its own managed key, not the root disk key",
			rootKey: managedKey(testRootKMSKeyName, "root@test.iam.gserviceaccount.com"),
			disks: []infrav1.AttachedDiskSpec{
				{DeviceType: &deviceType, EncryptionKey: managedKey(testDiskKMSKeyName, "disk@test.iam.gserviceaccount.com")},
			},
			want: []*compute.CustomerEncryptionKey{
				{KmsKeyName: testDiskKMSKeyName, KmsKeyServiceAccount: "disk@test.iam.gserviceaccount.com"},
			},
		},
		{
			name:    "additional disk uses its own supplied key when the root disk uses a managed key",
			rootKey: managedKey(testRootKMSKeyName, ""),
			disks: []infrav1.AttachedDiskSpec{
				{
					DeviceType: &deviceType,
					EncryptionKey: &infrav1.CustomerEncryptionKey{
						KeyType:     infrav1.CustomerSuppliedKey,
						SuppliedKey: &infrav1.SuppliedKey{RawKey: rawKey},
					},
				},
			},
			want: []*compute.CustomerEncryptionKey{
				{RawKey: string(rawKey)},
			},
		},
		{
			name: "additional disk key is honoured when no root disk key is set",
			disks: []infrav1.AttachedDiskSpec{
				{DeviceType: &deviceType, EncryptionKey: managedKey(testDiskKMSKeyName, "")},
			},
			want: []*compute.CustomerEncryptionKey{
				{KmsKeyName: testDiskKMSKeyName},
			},
		},
		{
			name:    "additional disk without a key is not encrypted with the root disk key",
			rootKey: managedKey(testRootKMSKeyName, ""),
			disks: []infrav1.AttachedDiskSpec{
				{DeviceType: &deviceType},
			},
			want: []*compute.CustomerEncryptionKey{nil},
		},
		{
			name:    "each additional disk gets its own key",
			rootKey: managedKey(testRootKMSKeyName, ""),
			disks: []infrav1.AttachedDiskSpec{
				{DeviceType: &deviceType, EncryptionKey: managedKey(testDiskKMSKeyName, "")},
				{DeviceType: &deviceType},
			},
			want: []*compute.CustomerEncryptionKey{
				{KmsKeyName: testDiskKMSKeyName},
				nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			s := newTestMachinePoolScope(tt.rootKey, tt.disks)

			disks := s.InstanceAdditionalDiskSpec()

			g.Expect(disks).To(HaveLen(len(tt.want)))
			for i, want := range tt.want {
				g.Expect(disks[i].DiskEncryptionKey).To(Equal(want))
			}
		})
	}
}

func TestMachinePoolInstanceImageSpecEncryptionKey(t *testing.T) {
	deviceType := infrav1.PdStandardDiskType
	diskKey := managedKey(testDiskKMSKeyName, "")

	tests := []struct {
		name    string
		rootKey *infrav1.CustomerEncryptionKey
		want    *compute.CustomerEncryptionKey
	}{
		{
			name:    "boot disk keeps the root disk key when additional disks have their own",
			rootKey: managedKey(testRootKMSKeyName, "root@test.iam.gserviceaccount.com"),
			want:    &compute.CustomerEncryptionKey{KmsKeyName: testRootKMSKeyName, KmsKeyServiceAccount: "root@test.iam.gserviceaccount.com"},
		},
		{
			name: "boot disk is not encrypted with an additional disk key",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			s := newTestMachinePoolScope(tt.rootKey, []infrav1.AttachedDiskSpec{
				{DeviceType: &deviceType, EncryptionKey: diskKey},
			})

			disk := s.InstanceImageSpec()

			g.Expect(disk.Boot).To(BeTrue())
			g.Expect(disk.DiskEncryptionKey).To(Equal(tt.want))
		})
	}
}
