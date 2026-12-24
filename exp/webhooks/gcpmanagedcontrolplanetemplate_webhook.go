/*
Copyright 2025 The Kubernetes Authors.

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
	"fmt"

	"k8s.io/apimachinery/pkg/api/operation"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"
	expinfrav1 "sigs.k8s.io/cluster-api-provider-gcp/exp/api/v1beta1"
	webhookutils "sigs.k8s.io/cluster-api-provider-gcp/util/webhook"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

const gcpManagedControlPlaneTemplateKind = "GCPManagedControlPlaneTemplate"

// log is for logging in this package.
var gmcptlog = logf.Log.WithName("gcpmanagedcontrolplane-resource")

// SetupGCPManagedControlPlaneTemplateWebhookWithManager sets up and registers the webhook with the manager.
func SetupGCPManagedControlPlaneTemplateWebhookWithManager(mgr ctrl.Manager) error {
	mcptw := &GCPManagedControlPlaneTemplate{Client: mgr.GetClient()}
	return ctrl.NewWebhookManagedBy(mgr, &expinfrav1.GCPManagedControlPlaneTemplate{}).
		WithDefaulter(mcptw).
		WithValidator(mcptw).
		Complete()
}

// GCPManagedControlPlaneTemplate implements a validating and defaulting webhook for GCPManagedControlPlaneTemplate.
type GCPManagedControlPlaneTemplate struct {
	Client client.Client
}

//+kubebuilder:webhook:verbs=create;update,path=/validate-infrastructure-cluster-x-k8s-io-v1beta1-gcpmanagedcontrolplanetemplate,mutating=false,failurePolicy=fail,matchPolicy=Equivalent,groups=infrastructure.cluster.x-k8s.io,resources=gcpmanagedcontrolplanetemplates,versions=v1beta1,name=vgcpmanagedcontrolplanetemplate.kb.io,sideEffects=None,admissionReviewVersions=v1
//+kubebuilder:webhook:verbs=create;update,path=/mutate-infrastructure-cluster-x-k8s-io-v1beta1-gcpmanagedcontrolplanetemplate,mutating=true,failurePolicy=fail,matchPolicy=Equivalent,groups=infrastructure.cluster.x-k8s.io,resources=gcpmanagedcontrolplanetemplates,versions=v1beta1,name=mgcpmanagedcontrolplanetemplate.kb.io,sideEffects=None,admissionReviewVersions=v1

var (
	_ admission.Validator[*expinfrav1.GCPManagedControlPlaneTemplate] = &GCPManagedControlPlaneTemplate{}
	_ admission.Defaulter[*expinfrav1.GCPManagedControlPlaneTemplate] = &GCPManagedControlPlaneTemplate{}
)

func (mcpw *GCPManagedControlPlaneTemplate) Default(_ context.Context, r *expinfrav1.GCPManagedControlPlaneTemplate) error {
	gcpmanagedcontrolplanelog.Info("default", "name", r.Name)

	return nil
}

func (*GCPManagedControlPlaneTemplate) ValidateCreate(ctx context.Context, r *expinfrav1.GCPManagedControlPlaneTemplate) (admission.Warnings, error) {
	gmcptlog.Info("Validate GCPManagedControlPlaneTemplate create", "name", r.Name)

	manager := webhookutils.NewManager(ctx, operation.Operation{Type: operation.Create}, expinfrav1.GroupVersion.WithKind(gcpManagedControlPlaneTemplateKind).GroupKind(), r)
	spec := r.Spec.Template.Spec
	prefix := field.NewPath("spec", "template", "spec")

	clusterNetwork := ptr.Deref(spec.ClusterNetwork, expinfrav1.ClusterNetwork{})
	clusterMonitoringConfig := ptr.Deref(spec.MonitoringConfig, expinfrav1.MonitoringConfig{})

	stages := []webhookutils.Stage{
		webhookutils.UnsetWhen(prefix.Child("loggingService"), nil, spec.LoggingService, spec.EnableAutopilot, "can't be set when autopilot is enabled"),
		webhookutils.UnsetWhen(prefix.Child("monitoringService"), nil, spec.MonitoringService, spec.EnableAutopilot, "can't be set when autopilot is enabled"),
		webhookutils.UnsetWhen(prefix.Child("monitoringConfig", "managedPrometheusConfig"), nil, monitoringConfigManagedPrometheusConfig(&clusterMonitoringConfig), spec.EnableAutopilot, "can't be set when autopilot is enabled"),
		webhookutils.UnsetWhen(prefix.Child("clusterNetwork", "gatewayAPIChannel"), nil, clusterNetworkGatewayAPIChannel(&clusterNetwork), spec.EnableAutopilot, "can't be set when autopilot is enabled"),
		webhookutils.UnsetWhen(prefix.Child("clusterNetwork", "datapathProvider"), nil, clusterNetworkDatapathProvider(&clusterNetwork), spec.EnableAutopilot, "can't be set when autopilot is enabled. Autopilot clusters always use Dataplane V2"),
		webhookutils.Valid(prefix.Child("loggingService"), spec.LoggingService, spec.LoggingService),
		webhookutils.Valid(prefix.Child("monitoringService"), spec.MonitoringService, spec.MonitoringService),
		webhookutils.Field(prefix.Child("releaseChannel"), "", ptr.Deref(spec.ReleaseChannel, ""),
			func(_ context.Context, _ operation.Operation, path *field.Path, newVal, _ expinfrav1.ReleaseChannel) webhookutils.Result {
				if spec.EnableAutopilot && newVal == "" {
					return webhookutils.Result{
						Errors: field.ErrorList{field.Required(path, "Release channel is required for an autopilot enabled cluster")},
					}
				}
				return webhookutils.Result{}
			}),
		webhookutils.Field(prefix.Child("clusterName"), "", spec.ClusterName,
			func(_ context.Context, _ operation.Operation, path *field.Path, newVal, _ string) webhookutils.Result {
				if len(newVal) > maxClusterNameLength {
					return webhookutils.Result{
						Errors: field.ErrorList{field.Invalid(path, newVal, fmt.Sprintf("cluster name %s exceeds max length (%d characters)", newVal, maxClusterNameLength))},
					}
				}
				return webhookutils.Result{}
			}),
		secondaryRangeNameStage(prefix.Child("clusterNetwork", "service", "secondaryRangeName"), clusterNetworkServiceSecondaryRangeName(&clusterNetwork), clusterNetwork.UseIPAliases, clusterNetworkServiceCidrBlock(&clusterNetwork)),
		secondaryRangeNameStage(prefix.Child("clusterNetwork", "pod", "secondaryRangeName"), clusterNetworkPodSecondaryRangeName(&clusterNetwork), clusterNetwork.UseIPAliases, clusterNetworkPodCidrBlock(&clusterNetwork)),
	}

	return manager.Run(ctx, stages...)
}

func (*GCPManagedControlPlaneTemplate) ValidateUpdate(ctx context.Context, old, r *expinfrav1.GCPManagedControlPlaneTemplate) (admission.Warnings, error) {
	gmcptlog.Info("Validating GCPManagedControlPlaneTemplate update", "name", r.Name)

	manager := webhookutils.NewManager(ctx, operation.Operation{Type: operation.Update}, expinfrav1.GroupVersion.WithKind(gcpManagedControlPlaneTemplateKind).GroupKind(), r)
	oldSpec := old.Spec.Template.Spec
	newSpec := r.Spec.Template.Spec
	prefix := field.NewPath("spec", "template", "spec")

	oldClusterNetwork := ptr.Deref(oldSpec.ClusterNetwork, expinfrav1.ClusterNetwork{})
	newClusterNetwork := ptr.Deref(newSpec.ClusterNetwork, expinfrav1.ClusterNetwork{})
	oldClusterMonitoringConfig := ptr.Deref(oldSpec.MonitoringConfig, expinfrav1.MonitoringConfig{})
	newClusterMonitoringConfig := ptr.Deref(newSpec.MonitoringConfig, expinfrav1.MonitoringConfig{})

	stages := []webhookutils.Stage{
		webhookutils.Immutable(prefix.Child("clusterName"), oldSpec.ClusterName, newSpec.ClusterName),
		webhookutils.Immutable(prefix.Child("project"), oldSpec.Project, newSpec.Project),
		webhookutils.Immutable(prefix.Child("location"), oldSpec.Location, newSpec.Location),
		webhookutils.Immutable(prefix.Child("enableAutopilot"), oldSpec.EnableAutopilot, newSpec.EnableAutopilot),
		webhookutils.Immutable(prefix.Child("clusterNetwork", "pod", "secondaryRangeName"), clusterNetworkPodSecondaryRangeName(&oldClusterNetwork), clusterNetworkPodSecondaryRangeName(&newClusterNetwork)),
		webhookutils.Immutable(prefix.Child("clusterNetwork", "service", "secondaryRangeName"), clusterNetworkServiceSecondaryRangeName(&oldClusterNetwork), clusterNetworkServiceSecondaryRangeName(&newClusterNetwork)),
		webhookutils.NoUnsetPointer(prefix.Child("clusterNetwork", "dnsConfig"), oldClusterNetwork.DNSConfig, newClusterNetwork.DNSConfig),
		webhookutils.UnsetWhen(prefix.Child("loggingService"), oldSpec.LoggingService, newSpec.LoggingService, oldSpec.EnableAutopilot, "can't be set when autopilot is enabled"),
		webhookutils.UnsetWhen(prefix.Child("monitoringService"), oldSpec.MonitoringService, newSpec.MonitoringService, oldSpec.EnableAutopilot, "can't be set when autopilot is enabled"),
		webhookutils.UnsetWhen(prefix.Child("monitoringConfig", "managedPrometheusConfig"), monitoringConfigManagedPrometheusConfig(&oldClusterMonitoringConfig), monitoringConfigManagedPrometheusConfig(&newClusterMonitoringConfig), oldSpec.EnableAutopilot, "can't be set when autopilot is enabled"),
		webhookutils.UnsetWhen(prefix.Child("clusterNetwork", "gatewayAPIChannel"), clusterNetworkGatewayAPIChannel(&oldClusterNetwork), clusterNetworkGatewayAPIChannel(&newClusterNetwork), oldSpec.EnableAutopilot, "can't be set when autopilot is enabled"),
		webhookutils.UnsetWhen(prefix.Child("clusterNetwork", "datapathProvider"), clusterNetworkDatapathProvider(&oldClusterNetwork), clusterNetworkDatapathProvider(&newClusterNetwork), oldSpec.EnableAutopilot, "can't be set when autopilot is enabled. Autopilot clusters always use Dataplane V2"),
		webhookutils.Valid(prefix.Child("loggingService"), oldSpec.LoggingService, newSpec.LoggingService),
		webhookutils.Valid(prefix.Child("monitoringService"), oldSpec.MonitoringService, newSpec.MonitoringService),
	}

	// Only append an immutable check for `datapathProvider` if we're not on Autopilot. `datapathProvider` can never
	// be validly set on Autopilot so checking immutability adds nothing. It's still needed for Standard clusters
	// though so we add it if we're not using Autopilot. Additionally, `EnableAutopilot` is read from the oldSpec as its
	// immutable.
	if !oldSpec.EnableAutopilot {
		stages = append(
			stages,
			webhookutils.Immutable(prefix.Child("clusterNetwork", "datapathProvider"), oldClusterNetwork.DatapathProvider, newClusterNetwork.DatapathProvider),
		)
	}

	return manager.Run(ctx, stages...)
}

func (*GCPManagedControlPlaneTemplate) ValidateDelete(_ context.Context, r *expinfrav1.GCPManagedControlPlaneTemplate) (admission.Warnings, error) {
	gmcptlog.Info("Validating GCPManagedControlPlaneTemplate delete", "name", r.Name)

	return nil, nil
}

func monitoringConfigManagedPrometheusConfig(mc *expinfrav1.MonitoringConfig) *expinfrav1.ManagedPrometheusConfig {
	if mc == nil {
		return nil
	}
	return mc.ManagedPrometheusConfig
}

func clusterNetworkGatewayAPIChannel(cn *expinfrav1.ClusterNetwork) *expinfrav1.GatewayAPIChannel {
	if cn == nil {
		return nil
	}
	return cn.GatewayAPIChannel
}

func clusterNetworkDatapathProvider(cn *expinfrav1.ClusterNetwork) *expinfrav1.DatapathProvider {
	if cn == nil {
		return nil
	}
	return cn.DatapathProvider
}

func clusterNetworkServiceCidrBlock(cn *expinfrav1.ClusterNetwork) string {
	if cn == nil || cn.Service == nil {
		return ""
	}
	return cn.Service.CidrBlock
}

func clusterNetworkPodCidrBlock(cn *expinfrav1.ClusterNetwork) string {
	if cn == nil || cn.Pod == nil {
		return ""
	}
	return cn.Pod.CidrBlock
}

func secondaryRangeNameStage(path *field.Path, name *string, useIPAliases bool, cidrBlock string) webhookutils.Stage {
	return webhookutils.Field(path, nil, name,
		func(_ context.Context, _ operation.Operation, path *field.Path, newVal, _ *string) webhookutils.Result {
			return webhookutils.Result{Errors: validateSecondaryRangeName(newVal, useIPAliases, cidrBlock, path)}
		})
}
