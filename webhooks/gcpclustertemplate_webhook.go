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
	"context"

	"k8s.io/apimachinery/pkg/api/operation"
	"k8s.io/apimachinery/pkg/util/validation/field"
	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
	webhookutils "sigs.k8s.io/cluster-api-provider-gcp/util/webhook"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func (r *GCPClusterTemplate) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &infrav1.GCPClusterTemplate{}).
		WithValidator(r).
		WithDefaulter(r).
		Complete()
}

//+kubebuilder:webhook:verbs=create;update,path=/mutate-infrastructure-cluster-x-k8s-io-v1beta1-gcpclustertemplate,mutating=true,failurePolicy=fail,matchPolicy=Equivalent,groups=infrastructure.cluster.x-k8s.io,resources=gcpclustertemplates,versions=v1beta1,name=default.gcpclustertemplate.infrastructure.cluster.x-k8s.io,sideEffects=None,admissionReviewVersions=v1beta1
//+kubebuilder:webhook:verbs=create;update,path=/validate-infrastructure-cluster-x-k8s-io-v1beta1-gcpclustertemplate,mutating=false,failurePolicy=fail,matchPolicy=Equivalent,groups=infrastructure.cluster.x-k8s.io,resources=gcpclustertemplates,versions=v1beta1,name=validation.gcpclustertemplate.infrastructure.cluster.x-k8s.io,sideEffects=None,admissionReviewVersions=v1beta1

// GCPClusterTemplate implements a validating and defaulting webhook for GCPClusterTemplate.
type GCPClusterTemplate struct{}

var (
	_ admission.Defaulter[*infrav1.GCPClusterTemplate] = &GCPClusterTemplate{}
	_ admission.Validator[*infrav1.GCPClusterTemplate] = &GCPClusterTemplate{}
)

func (*GCPClusterTemplate) Default(_ context.Context, _ *infrav1.GCPClusterTemplate) error {
	return nil
}

func (*GCPClusterTemplate) ValidateCreate(_ context.Context, _ *infrav1.GCPClusterTemplate) (admission.Warnings, error) {
	return nil, nil
}

func (*GCPClusterTemplate) ValidateUpdate(ctx context.Context, old, r *infrav1.GCPClusterTemplate) (admission.Warnings, error) {
	manager := webhookutils.NewManager(ctx, operation.Operation{Type: operation.Update}, infrav1.GroupVersion.WithKind("GCPClusterTemplate").GroupKind(), r)
	stage := webhookutils.WholeSpecImmutable(field.NewPath("spec", "template", "spec"), old.Spec.Template.Spec, r.Spec.Template.Spec)
	return manager.Run(ctx, stage)
}

func (*GCPClusterTemplate) ValidateDelete(_ context.Context, _ *infrav1.GCPClusterTemplate) (admission.Warnings, error) {
	return nil, nil
}
