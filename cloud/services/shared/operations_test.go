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

package shared

import (
	"testing"

	"cloud.google.com/go/container/apiv1/containerpb"
)

func Test_filterOperationsList(t *testing.T) {
	tests := []struct {
		name        string
		clusterName string
		operations  []*containerpb.Operation
		want        bool
	}{
		{
			name:        "operation in progress on a different cluster",
			clusterName: "my-cluster",
			operations: []*containerpb.Operation{
				{
					Status:     containerpb.Operation_RUNNING,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/my-other-cluster",
				},
			},
			want: false,
		},
		{
			name:        "function can differentiate when cluster names share a prefix",
			clusterName: "foo",
			operations: []*containerpb.Operation{
				{
					Status:     containerpb.Operation_RUNNING,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/foo-bar",
				},
			},
			want: false,
		},
		{
			name:        "DONE operation targeting the same cluster does not report busy",
			clusterName: "my-cluster",
			operations: []*containerpb.Operation{
				{
					Status:     containerpb.Operation_DONE,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/my-cluster",
				},
			},
			want: false,
		},
		{
			name:        "Pool operation targeting the same cluster does report busy",
			clusterName: "my-cluster",
			operations: []*containerpb.Operation{
				{
					Status:     containerpb.Operation_RUNNING,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/my-cluster/nodePools/mp-0",
				},
			},
			want: true,
		},
		{
			name:        "Cluster operation targeting the same cluster does report busy",
			clusterName: "my-cluster",
			operations: []*containerpb.Operation{
				{
					Status:     containerpb.Operation_RUNNING,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/my-cluster",
				},
			},
			want: true,
		},
		{
			name:        "Filtering ignores other older and running entries together",
			clusterName: "my-cluster",
			operations: []*containerpb.Operation{
				{
					Status:     containerpb.Operation_DONE,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/my-cluster",
				},
				{
					Status:     containerpb.Operation_DONE,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/my-cluster-2",
				},
				{
					Status:     containerpb.Operation_RUNNING,
					TargetLink: "https://container.googleapis.com/v1/projects/503505288176/locations/us-central1/clusters/my-cluster",
				},
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filterOperationsList(tt.clusterName, tt.operations); got != tt.want {
				t.Errorf("filterOperationsList() = %v, want %v", got, tt.want)
			}
		})
	}
}
