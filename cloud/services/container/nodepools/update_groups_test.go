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
	"testing"

	"cloud.google.com/go/container/apiv1/containerpb"
	. "github.com/onsi/gomega"
)

func generateGroups(t *testing.T) []group {
	t.Helper()
	nodePool := containerpb.NodePool{Status: containerpb.NodePool_RUNNING, InitialNodeCount: 1, Locations: []string{"us-central1-a"}}
	fakeCM := fakeClusterManager{
		nodePool: &nodePool,
	}
	svc := newReconcileTestService(t, new(int32(3)), &fakeCM)

	return svc.updateGroups(&nodePool, &nodePool, nil)
}

func TestAllGroupsAreSetupCorrectly(t *testing.T) {
	g := NewWithT(t)
	groups := generateGroups(t)
	for _, grp := range groups {
		// Assert that if a group is asked for a name it will return one
		g.Expect(grp.Name()).To(Not(BeEmpty()))
		// Further assert that if the groups name is empty it only has a single element
		if grp.name == "" {
			g.Expect(grp.checks).To(HaveLen(1))
		}
		// Finally assert that every check is named
		for _, chk := range grp.checks {
			g.Expect(chk.name).To(Not(BeEmpty()))
		}
	}
}
