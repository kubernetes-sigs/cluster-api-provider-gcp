/*
Copyright 2027 The Kubernetes Authors.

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

package loadbalancers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/GoogleCloudPlatform/k8s-cloud-provider/pkg/cloud"
	"github.com/GoogleCloudPlatform/k8s-cloud-provider/pkg/cloud/meta"
	"google.golang.org/api/compute/v1"
	"google.golang.org/api/option"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// fakeGCE returns a cloud whose insert requests, or operation waits, block until
// the request context ends.
func fakeGCE(t *testing.T, stallInsert, stallOperation bool) cloud.Cloud {
	t.Helper()

	transport := roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		isOperation := strings.Contains(r.URL.Path, "/operations/")
		if (isOperation && stallOperation) || (!isOperation && stallInsert) {
			<-r.Context().Done()
			return nil, r.Context().Err()
		}

		scope := "global"
		if strings.Contains(r.URL.Path, "/regions/") {
			scope = "regions/us-central1"
		}
		body := `{"name":"op","status":"DONE","selfLink":"https://www.googleapis.com/compute/v1/projects/proj-id/` + scope + `/operations/op"}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    r,
		}, nil
	})

	svc, err := compute.NewService(t.Context(), option.WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatal(err)
	}

	return cloud.NewGCE(&cloud.Service{
		GA:            svc,
		ProjectRouter: &cloud.SingleProjectRouter{ID: "proj-id"},
		RateLimiter:   &cloud.NopRateLimiter{},
	})
}

func TestInsertBackendService(t *testing.T) {
	tests := []struct {
		name           string
		stallInsert    bool
		stallOperation bool
		callerTimeout  time.Duration
		wantElapsed    time.Duration
		wantErr        string
	}{
		{
			name: "insert completes",
		},
		{
			name:        "insert request stalls",
			stallInsert: true,
			wantElapsed: backendServiceInsertTimeout,
			wantErr:     "insert request to return",
		},
		{
			name:           "insert operation never completes",
			stallOperation: true,
			wantElapsed:    backendServiceInsertTimeout,
			wantErr:        "insert operation to complete",
		},
		{
			name:          "caller context ends first",
			stallInsert:   true,
			callerTimeout: time.Minute,
			wantElapsed:   time.Minute,
			wantErr:       context.DeadlineExceeded.Error(),
		},
	}

	clients := map[string]struct {
		key    *meta.Key
		client func(cloud.Cloud) backendservicesInterface
	}{
		"global": {
			key:    meta.GlobalKey("my-cluster-apiserver"),
			client: func(c cloud.Cloud) backendservicesInterface { return c.BackendServices() },
		},
		"regional": {
			key:    meta.RegionalKey("my-cluster-api-internal", "us-central1"),
			client: func(c cloud.Cloud) backendservicesInterface { return c.RegionBackendServices() },
		},
	}

	for clientName, c := range clients {
		for _, tt := range tests {
			t.Run(clientName+"/"+tt.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					ctx := t.Context()
					if tt.callerTimeout > 0 {
						var cancel context.CancelFunc
						ctx, cancel = context.WithTimeout(ctx, tt.callerTimeout)
						defer cancel()
					}

					start := time.Now()
					err := insertBackendService(ctx, c.client(fakeGCE(t, tt.stallInsert, tt.stallOperation)), c.key, &compute.BackendService{})
					if elapsed := time.Since(start); elapsed != tt.wantElapsed {
						t.Errorf("insertBackendService() took %s, want %s", elapsed, tt.wantElapsed)
					}

					if tt.wantErr == "" {
						if err != nil {
							t.Fatalf("insertBackendService() unexpected error: %v", err)
						}
						return
					}
					if !errors.Is(err, context.DeadlineExceeded) {
						t.Fatalf("insertBackendService() error = %v, want context.DeadlineExceeded", err)
					}
					if !strings.Contains(err.Error(), tt.wantErr) {
						t.Errorf("insertBackendService() error = %q, want it to contain %q", err, tt.wantErr)
					}
					if timedOut := strings.Contains(err.Error(), "timed out after"); timedOut != (tt.callerTimeout == 0) {
						t.Errorf("insertBackendService() error = %q, unexpected timeout attribution", err)
					}
				})
			})
		}
	}
}
