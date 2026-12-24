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

package webhooktest

import (
	"errors"

	"github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// ExpectInvalid checks that a returned error is a status error whose causes are exactly one per given path.
// A path is repeated to expect several causes at it.
func ExpectInvalid(g *gomega.WithT, err error, paths ...string) {
	g.THelper()
	g.Expect(apierrors.IsInvalid(err)).To(gomega.BeTrue())
	statusError, ok := errors.AsType[*apierrors.StatusError](err)
	g.Expect(ok).To(gomega.BeTrue())
	matchers := make([]any, 0, len(paths))
	for _, path := range paths {
		matchers = append(matchers, gomega.HaveField("Field", path))
	}
	g.Expect(statusError.Status().Details.Causes).To(gomega.ConsistOf(matchers...))
}
