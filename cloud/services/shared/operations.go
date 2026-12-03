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
	"context"
	"fmt"
	"regexp"
	"slices"

	container "cloud.google.com/go/container/apiv1"
	"cloud.google.com/go/container/apiv1/containerpb"
)

// CheckClusterBusy checks whether there are operations running against the cluster (or nodepools that are part of the
// cluster) that would prevent a new operation from being accepted.
func CheckClusterBusy(ctx context.Context, cmClient *container.ClusterManagerClient, locationParent string, clusterName string) (bool, error) {
	operationList, err := cmClient.ListOperations(ctx, &containerpb.ListOperationsRequest{
		Parent: locationParent,
	})
	if err != nil {
		return false, err
	}
	return filterOperationsList(clusterName, operationList.GetOperations()), nil
}

func filterOperationsList(clusterName string, operations []*containerpb.Operation) bool {
	r := regexp.MustCompile(fmt.Sprintf("/clusters/%s(?:/|$)", regexp.QuoteMeta(clusterName)))
	return slices.ContainsFunc(operations, func(operation *containerpb.Operation) bool {
		return operation.GetStatus() != containerpb.Operation_DONE && r.MatchString(operation.GetTargetLink())
	})
}
