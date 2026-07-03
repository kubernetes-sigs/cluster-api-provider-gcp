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

package loadbalancers

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/GoogleCloudPlatform/k8s-cloud-provider/pkg/cloud/meta"
	"google.golang.org/api/compute/v1"
	"k8s.io/utils/ptr"
	infrav1 "sigs.k8s.io/cluster-api-provider-gcp/api/v1beta1"
	"sigs.k8s.io/cluster-api-provider-gcp/cloud/gcperrors"
	"sigs.k8s.io/cluster-api-provider-gcp/feature"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// loadBalancingMode describes the load balancing mode that the backend performs.
type loadBalancingMode string

const (
	// Utilization determines how the traffic load is spread based on the
	// utilization of instances.
	loadBalancingModeUtilization = loadBalancingMode("UTILIZATION")

	// Connection determines how the traffic load is spread based on the
	// total number of connections that a backend can handle. This is
	// only mode available for passthrough Load Balancers.
	loadBalancingModeConnection = loadBalancingMode("CONNECTION")

	// defaultMaxConnections is the target capacity set on CONNECTION-mode
	// backends of proxy load balancers, for which GCP requires one of
	// maxConnections, maxConnectionsPerInstance or maxConnectionsPerEndpoint.
	// It is not a circuit breaker: once reached, the load balancer only prefers
	// backends in other zones. The value is kept from the original global
	// proxy implementation so existing clusters see no behaviour change.
	// See https://cloud.google.com/load-balancing/docs/backend-service#balancing-mode.
	defaultMaxConnections = 1000

	loadBalanceTrafficInternal        = "INTERNAL"
	loadBalanceTrafficExternal        = "EXTERNAL"
	loadBalanceTrafficExternalManaged = "EXTERNAL_MANAGED"
	addressPurposeGCEEndpoint         = "GCE_ENDPOINT"

	// subnetPurposeRegionalManagedProxy is the GCP subnet purpose value that
	// designates a proxy-only subnet — required in every region that hosts a
	// Regional External / Regional Internal HTTP(S) or TCP Proxy Load Balancer.
	// See https://cloud.google.com/load-balancing/docs/proxy-only-subnets.
	subnetPurposeRegionalManagedProxy = "REGIONAL_MANAGED_PROXY"
)

func isRegionalExternalLoadBalancer(lbType infrav1.LoadBalancerType) bool {
	return lbType == infrav1.RegionalExternal ||
		lbType == infrav1.RegionalInternalExternal
}

// ensureRegionalProxyOnlySubnet checks that the cluster's declared subnets
// include at least one proxy-only subnet (Purpose=REGIONAL_MANAGED_PROXY) in
// the load balancer's region — a hard prerequisite for a Regional External
// Proxy LB. Without it, GCP rejects the forwarding rule with an opaque error;
// failing fast here produces an actionable message pointing at the CAPG spec.
func (s *Service) ensureRegionalProxyOnlySubnet() error {
	region := s.scope.Region()
	for _, subnet := range s.scope.SubnetSpecs() {
		if subnet.Purpose != subnetPurposeRegionalManagedProxy {
			continue
		}
		// SubnetSpec.Region is optional; an empty value defers to scope.Region().
		if subnet.Region == "" || subnet.Region == region {
			return nil
		}
	}
	return fmt.Errorf(
		"regional external load balancer requires a proxy-only subnet with purpose %q in region %q; "+
			"add one to spec.network.subnets (see https://cloud.google.com/load-balancing/docs/proxy-only-subnets)",
		subnetPurposeRegionalManagedProxy, region,
	)
}

func shouldCreateGlobalExternalLoadBalancer(lbType infrav1.LoadBalancerType) bool {
	return lbType == infrav1.External ||
		lbType == infrav1.InternalExternal
}

func shouldCreateInternalLoadBalancer(lbType infrav1.LoadBalancerType) bool {
	return lbType == infrav1.Internal ||
		lbType == infrav1.InternalExternal ||
		lbType == infrav1.RegionalInternalExternal
}

func getInternalLoadBalancerName(lbSpec infrav1.LoadBalancerSpec) string {
	if lbSpec.InternalLoadBalancer != nil {
		return ptr.Deref(lbSpec.InternalLoadBalancer.Name, infrav1.InternalRoleTagValue)
	}
	return infrav1.InternalRoleTagValue
}

func getExternalLoadBalancerName(lbSpec infrav1.LoadBalancerSpec) string {
	if lbSpec.ExternalLoadBalancerConfig != nil {
		return ptr.Deref(lbSpec.ExternalLoadBalancerConfig.Name, infrav1.APIServerRoleTagValue)
	}
	return infrav1.APIServerRoleTagValue
}

// getLoadBalancingMode returns the appropriate balancing mode for the global
// backend service. When an internal passthrough LB is created alongside an
// external one (InternalExternal), they share instance groups: the internal LB
// only supports CONNECTION, and UTILIZATION cannot be mixed with another mode.
// See https://cloud.google.com/load-balancing/docs/backend-service#balancing-mode-lb
func getLoadBalancingMode(lbType infrav1.LoadBalancerType) loadBalancingMode {
	if lbType == infrav1.InternalExternal {
		return loadBalancingModeConnection
	}
	return loadBalancingModeUtilization
}

// createBackends builds Backend specs for the given instance groups.
// maxConnections is applied as-is to each Backend; pass 0 to leave the field
// unset (required for INTERNAL passthrough backend services — GCP rejects
// maxConnections on those).
func createBackends(instancegroups []*compute.InstanceGroup, mode loadBalancingMode, maxConnections int64) []*compute.Backend {
	backends := make([]*compute.Backend, 0, len(instancegroups))
	for _, group := range instancegroups {
		backends = append(backends, &compute.Backend{
			BalancingMode:  string(mode),
			Group:          group.SelfLink,
			MaxConnections: maxConnections,
		})
	}
	return backends
}

// checkRegionalLoadBalancerFeatureGate refuses to reconcile a LoadBalancerSpec
// that uses a field guarded by the RegionalLoadBalancer feature gate while the
// gate is disabled. The webhook enforces the same rule on create; this covers
// clients that bypass it. Delete is intentionally not gated so that a cluster
// created while the gate was enabled can still be torn down.
func checkRegionalLoadBalancerFeatureGate(lbSpec infrav1.LoadBalancerSpec) error {
	if feature.Gates.Enabled(feature.RegionalLoadBalancer) {
		return nil
	}
	if lbType := ptr.Deref(lbSpec.LoadBalancerType, infrav1.External); isRegionalExternalLoadBalancer(lbType) {
		return fmt.Errorf("load balancer type %s requires the RegionalLoadBalancer feature gate", lbType)
	}
	if lbSpec.ExternalLoadBalancerConfig != nil {
		return errors.New("externalLoadBalancerConfig requires the RegionalLoadBalancer feature gate")
	}
	return nil
}

// Reconcile reconcile cluster control-plane loadbalancer components.
func (s *Service) Reconcile(ctx context.Context) error {
	log := log.FromContext(ctx)
	log.Info("Reconciling loadbalancer resources")

	if err := checkRegionalLoadBalancerFeatureGate(s.scope.LoadBalancer()); err != nil {
		return err
	}

	// Creates instance groups used by load balancer(s)
	instancegroups, err := s.createOrGetInstanceGroups(ctx)
	if err != nil {
		return err
	}

	lbSpec := s.scope.LoadBalancer()
	lbType := ptr.Deref(lbSpec.LoadBalancerType, infrav1.External)
	// Create a Global External Proxy Load Balancer by default
	if shouldCreateGlobalExternalLoadBalancer(lbType) {
		if err = s.createExternalLoadBalancer(ctx, lbType, instancegroups); err != nil {
			return err
		}
	}

	// Create a Regional Internal Passthrough Load Balancer if configured
	if shouldCreateInternalLoadBalancer(lbType) {
		if err = s.createInternalLoadBalancer(ctx, getInternalLoadBalancerName(lbSpec), lbType, instancegroups); err != nil {
			return err
		}
	}

	if isRegionalExternalLoadBalancer(lbType) {
		if err = s.createRegionalExternalLoadBalancer(ctx, instancegroups); err != nil {
			return err
		}
	}

	return nil
}

// Delete deletes cluster control-plane loadbalancer components.
func (s *Service) Delete(ctx context.Context) error {
	log := log.FromContext(ctx)
	var allErrs []error
	lbSpec := s.scope.LoadBalancer()
	lbType := ptr.Deref(lbSpec.LoadBalancerType, infrav1.External)
	if shouldCreateGlobalExternalLoadBalancer(lbType) {
		if err := s.deleteExternalLoadBalancer(ctx); err != nil {
			allErrs = append(allErrs, err)
		}
	}

	if shouldCreateInternalLoadBalancer(lbType) {
		if err := s.deleteInternalLoadBalancer(ctx, getInternalLoadBalancerName(lbSpec)); err != nil {
			allErrs = append(allErrs, err)
		}
	}

	if isRegionalExternalLoadBalancer(lbType) {
		if err := s.deleteRegionalExternalLoadBalancer(ctx); err != nil {
			allErrs = append(allErrs, err)
		}
	}

	if err := s.deleteInstanceGroups(ctx); err != nil {
		log.Error(err, "Error deleting instancegroup")
		allErrs = append(allErrs, err)
	}

	return errors.Join(allErrs...)
}

// Component kinds used for logging and error attribution during LB teardown.
// Kept short and stable so an operator scanning logs sees the same tokens
// consistently across load-balancer variants.
const (
	kindForwardingRule = "ForwardingRule"
	kindAddress        = "Address"
	kindTargetTCPProxy = "TargetTCPProxy"
	kindBackendService = "BackendService"
	kindHealthCheck    = "HealthCheck"
)

// deleteStep represents one component delete inside a load balancer teardown.
// It is executed by runDeleteSteps in dependency order; if the delete succeeds,
// clear runs to zero out the scope's cached reference. A failure is recorded
// but does not abort subsequent steps — GCP resources that no longer share a
// dependency with the failing one can still be reclaimed on the same pass.
type deleteStep struct {
	kind   string
	delete func() error
	clear  func()
}

// runDeleteSteps runs steps in order, logging each failure and collecting errors
// so an unrelated transient failure on one component does not permanently block
// cleanup of another. Returns the aggregated error for the reconciler to retry.
func runDeleteSteps(ctx context.Context, name string, steps []deleteStep) error {
	log := log.FromContext(ctx)
	var errs []error
	for _, step := range steps {
		if err := step.delete(); err != nil {
			log.Error(err, "failed to delete load balancer component; continuing with remaining components", "kind", step.kind, "name", name)
			errs = append(errs, fmt.Errorf("deleting %s: %w", step.kind, err))
			continue
		}
		step.clear()
	}
	return errors.Join(errs...)
}

func (s *Service) deleteExternalLoadBalancer(ctx context.Context) error {
	log.FromContext(ctx).Info("Deleting external loadbalancer resources")
	name := getExternalLoadBalancerName(s.scope.LoadBalancer())
	net := s.scope.Network()
	// Dependency order: ForwardingRule → Address → TargetTCPProxy → BackendService → HealthCheck.
	// A ForwardingRule references TargetTCPProxy + Address; TargetTCPProxy references
	// BackendService; BackendService references HealthCheck. Deleting in this order
	// avoids "resource in use" from GCP.
	return runDeleteSteps(ctx, name, []deleteStep{
		{kindForwardingRule, func() error { return s.deleteForwardingRule(ctx, name) }, func() { net.APIServerForwardingRule = nil }},
		{kindAddress, func() error { return s.deleteAddress(ctx, name) }, func() { net.APIServerAddress = nil }},
		{kindTargetTCPProxy, func() error { return s.deleteTargetTCPProxy(ctx) }, func() { net.APIServerTargetProxy = nil }},
		{kindBackendService, func() error { return s.deleteBackendService(ctx, name) }, func() { net.APIServerBackendService = nil }},
		{kindHealthCheck, func() error { return s.deleteHealthCheck(ctx, name) }, func() { net.APIServerHealthCheck = nil }},
	})
}

func (s *Service) deleteRegionalExternalLoadBalancer(ctx context.Context) error {
	log.FromContext(ctx).Info("Deleting external regional loadbalancer resources")
	name := getExternalLoadBalancerName(s.scope.LoadBalancer())
	net := s.scope.Network()
	return runDeleteSteps(ctx, name, []deleteStep{
		{"regional " + kindForwardingRule, func() error { return s.deleteRegionalForwardingRule(ctx, name) }, func() { net.APIServerForwardingRule = nil }},
		{"regional " + kindAddress, func() error { return s.deleteRegionalAddress(ctx, name) }, func() { net.APIServerAddress = nil }},
		{"regional " + kindTargetTCPProxy, func() error { return s.deleteRegionalTargetTCPProxy(ctx) }, func() { net.APIServerTargetProxy = nil }},
		{"regional " + kindBackendService, func() error { return s.deleteRegionalBackendService(ctx, name) }, func() { net.APIServerBackendService = nil }},
		{"regional " + kindHealthCheck, func() error { return s.deleteRegionalHealthCheck(ctx, name) }, func() { net.APIServerHealthCheck = nil }},
	})
}

func (s *Service) deleteInternalLoadBalancer(ctx context.Context, name string) error {
	log.FromContext(ctx).Info("Deleting internal loadbalancer resources")
	net := s.scope.Network()
	// Passthrough (INTERNAL) LB has no TargetTCPProxy; ForwardingRule references
	// BackendService directly.
	return runDeleteSteps(ctx, name, []deleteStep{
		{kindForwardingRule, func() error { return s.deleteRegionalForwardingRule(ctx, name) }, func() { net.APIInternalForwardingRule = nil }},
		{"Internal" + kindAddress, func() error { return s.deleteInternalAddress(ctx, name) }, func() { net.APIInternalAddress = nil }},
		{"Regional" + kindBackendService, func() error { return s.deleteRegionalBackendService(ctx, name) }, func() { net.APIInternalBackendService = nil }},
		{"Regional" + kindHealthCheck, func() error { return s.deleteRegionalHealthCheck(ctx, name) }, func() { net.APIInternalHealthCheck = nil }},
	})
}

// createExternalLoadBalancer creates the components for a Global External Proxy LoadBalancer.
func (s *Service) createExternalLoadBalancer(ctx context.Context, lbType infrav1.LoadBalancerType, instancegroups []*compute.InstanceGroup) error {
	name := getExternalLoadBalancerName(s.scope.LoadBalancer())
	healthcheck, err := s.createOrGetHealthCheck(ctx, name)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerHealthCheck = ptr.To[string](healthcheck.SelfLink)

	backendsvc, err := s.createOrGetBackendService(ctx, name, getLoadBalancingMode(lbType), instancegroups, healthcheck)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerBackendService = ptr.To[string](backendsvc.SelfLink)

	// Create TargetTCPProxy for Proxy Load Balancer
	target, err := s.createOrGetTargetTCPProxy(ctx, backendsvc)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerTargetProxy = ptr.To[string](target.SelfLink)

	addr, err := s.createOrGetAddress(ctx, name)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerAddress = ptr.To[string](addr.SelfLink)
	endpoint := s.scope.ControlPlaneEndpoint()
	endpoint.Host = addr.Address
	s.scope.SetControlPlaneEndpoint(endpoint)

	forwarding, err := s.createOrGetForwardingRule(ctx, name, target, addr)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerForwardingRule = ptr.To[string](forwarding.SelfLink)

	return nil
}

// createRegionalExternalLoadBalancer creates the components for a Regional External Proxy LoadBalancer.
func (s *Service) createRegionalExternalLoadBalancer(ctx context.Context, instancegroups []*compute.InstanceGroup) error {
	if err := s.ensureRegionalProxyOnlySubnet(); err != nil {
		return err
	}
	name := getExternalLoadBalancerName(s.scope.LoadBalancer())
	healthcheck, err := s.createOrGetRegionalHealthCheck(ctx, name)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerHealthCheck = ptr.To[string](healthcheck.SelfLink)

	backendsvc, err := s.createOrGetRegionalBackendService(ctx, name, loadBalanceTrafficExternalManaged, instancegroups, healthcheck)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerBackendService = ptr.To[string](backendsvc.SelfLink)

	// Create TargetTCPProxy for Proxy Load Balancer
	target, err := s.createOrGetRegionalTargetTCPProxy(ctx, backendsvc)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerTargetProxy = ptr.To[string](target.SelfLink)

	addr, err := s.createOrGetRegionalAddress(ctx, name)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerAddress = ptr.To[string](addr.SelfLink)
	endpoint := s.scope.ControlPlaneEndpoint()
	endpoint.Host = addr.Address
	s.scope.SetControlPlaneEndpoint(endpoint)

	forwarding, err := s.createOrGetRegionalExternalForwardingRule(ctx, name, target, addr)
	if err != nil {
		return err
	}
	s.scope.Network().APIServerForwardingRule = ptr.To[string](forwarding.SelfLink)

	return nil
}

// createInternalLoadBalancer creates the components for a Regional Internal Passthrough LoadBalancer.
// Since this is a passthrough LoadBalancer the TargetTCPProxy resource is not created.
func (s *Service) createInternalLoadBalancer(ctx context.Context, name string, lbType infrav1.LoadBalancerType, instancegroups []*compute.InstanceGroup) error {
	healthcheck, err := s.createOrGetRegionalHealthCheck(ctx, name)
	if err != nil {
		return err
	}
	s.scope.Network().APIInternalHealthCheck = ptr.To[string](healthcheck.SelfLink)

	backendsvc, err := s.createOrGetRegionalBackendService(ctx, name, loadBalanceTrafficInternal, instancegroups, healthcheck)
	if err != nil {
		return err
	}
	s.scope.Network().APIInternalBackendService = ptr.To[string](backendsvc.SelfLink)

	// Create an address on internal subnet.
	addr, err := s.createOrGetInternalAddress(ctx, name)
	if err != nil {
		return err
	}
	s.scope.Network().APIInternalAddress = ptr.To[string](addr.SelfLink)
	if lbType == infrav1.Internal {
		// If only creating an internal Load Balancer, set the control plane endpoint
		endpoint := s.scope.ControlPlaneEndpoint()
		endpoint.Host = addr.Address
		s.scope.SetControlPlaneEndpoint(endpoint)
	}

	// Create a regional forwarding rule to the backend service
	forwarding, err := s.createOrGetRegionalForwardingRule(ctx, name, backendsvc, addr)
	if err != nil {
		return err
	}
	s.scope.Network().APIInternalForwardingRule = ptr.To[string](forwarding.SelfLink)

	return nil
}

func (s *Service) createOrGetInstanceGroups(ctx context.Context) ([]*compute.InstanceGroup, error) {
	log := log.FromContext(ctx)
	zones := s.scope.FailureDomains()

	groups := make([]*compute.InstanceGroup, 0, len(zones))
	groupsMap := s.scope.Network().APIServerInstanceGroups
	if groupsMap == nil {
		groupsMap = make(map[string]string)
	}

	for _, zone := range zones {
		instancegroupSpec := s.scope.InstanceGroupSpec(zone)
		log.V(2).Info("Looking for instancegroup in zone", "zone", zone, "name", instancegroupSpec.Name)
		instancegroup, err := s.instancegroups.Get(ctx, meta.ZonalKey(instancegroupSpec.Name, zone))
		if err != nil {
			if !gcperrors.IsNotFound(err) {
				log.Error(err, "Error looking for instancegroup in zone", "zone", zone)
				return groups, err
			}

			log.V(2).Info("Creating instancegroup in zone", "zone", zone, "name", instancegroupSpec.Name)
			if err := s.instancegroups.Insert(ctx, meta.ZonalKey(instancegroupSpec.Name, zone), instancegroupSpec); err != nil {
				log.Error(err, "Error creating instancegroup", "name", instancegroupSpec.Name)
				return groups, err
			}

			instancegroup, err = s.instancegroups.Get(ctx, meta.ZonalKey(instancegroupSpec.Name, zone))
			if err != nil {
				return groups, err
			}
		}

		groups = append(groups, instancegroup)
		groupsMap[zone] = instancegroup.SelfLink
	}

	s.scope.Network().APIServerInstanceGroups = groupsMap
	return groups, nil
}

func (s *Service) createOrGetHealthCheck(ctx context.Context, lbname string) (*compute.HealthCheck, error) {
	log := log.FromContext(ctx)
	healthcheckSpec, err := s.scope.HealthCheckSpec(lbname)
	if err != nil {
		return nil, fmt.Errorf("building health check spec: %w", err)
	}
	log.V(2).Info("Looking for healthcheck", "name", healthcheckSpec.Name)
	key := meta.GlobalKey(healthcheckSpec.Name)
	healthcheck, err := s.healthchecks.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for healthcheck", "name", healthcheckSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating a healthcheck", "name", healthcheckSpec.Name)
		if err := s.healthchecks.Insert(ctx, key, healthcheckSpec); err != nil {
			log.Error(err, "Error creating a healthcheck", "name", healthcheckSpec.Name)
			return nil, err
		}

		healthcheck, err = s.healthchecks.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	return healthcheck, nil
}

func (s *Service) createOrGetRegionalHealthCheck(ctx context.Context, lbname string) (*compute.HealthCheck, error) {
	log := log.FromContext(ctx)
	healthcheckSpec, err := s.scope.HealthCheckSpec(lbname)
	if err != nil {
		return nil, fmt.Errorf("building regional health check spec: %w", err)
	}
	healthcheckSpec.Region = s.scope.Region()
	log.V(2).Info("Looking for regional healthcheck", "name", healthcheckSpec.Name)
	key := meta.RegionalKey(healthcheckSpec.Name, s.scope.Region())
	healthcheck, err := s.regionalhealthchecks.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for regional healthcheck", "name", healthcheckSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating a regional healthcheck", "name", healthcheckSpec.Name)
		if err := s.regionalhealthchecks.Insert(ctx, key, healthcheckSpec); err != nil {
			log.Error(err, "Error creating a regional healthcheck", "name", healthcheckSpec.Name)
			return nil, err
		}

		healthcheck, err = s.regionalhealthchecks.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	return healthcheck, nil
}

func (s *Service) createOrGetBackendService(ctx context.Context, lbname string, mode loadBalancingMode, instancegroups []*compute.InstanceGroup, healthcheck *compute.HealthCheck) (*compute.BackendService, error) {
	log := log.FromContext(ctx)
	backendsvcSpec := s.scope.BackendServiceSpec(lbname)
	// Global proxy backend services accept maxConnections when using CONNECTION mode.
	var maxConns int64
	if mode == loadBalancingModeConnection {
		maxConns = defaultMaxConnections
	}
	backendsvcSpec.Backends = createBackends(instancegroups, mode, maxConns)
	backendsvcSpec.HealthChecks = []string{healthcheck.SelfLink}

	key := meta.GlobalKey(backendsvcSpec.Name)
	backendsvc, err := s.backendservices.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for backendservice", "name", backendsvcSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating a backendservice", "name", backendsvcSpec.Name)
		if err := s.backendservices.Insert(ctx, key, backendsvcSpec); err != nil {
			log.Error(err, "Error creating a backendservice", "name", backendsvcSpec.Name)
			return nil, err
		}

		backendsvc, err = s.backendservices.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	if len(backendsvc.Backends) != len(backendsvcSpec.Backends) {
		log.V(2).Info("Updating a backendservice", "name", backendsvcSpec.Name)
		backendsvc.Backends = backendsvcSpec.Backends
		if err := s.backendservices.Update(ctx, key, backendsvc); err != nil {
			log.Error(err, "Error updating a backendservice", "name", backendsvcSpec.Name)
			return nil, err
		}
	}

	return backendsvc, nil
}

// createOrGetRegionalBackendService reconciles a regional backend service.
// scheme selects the load-balancing scheme:
//   - EXTERNAL_MANAGED for the Regional External Proxy LB backend
//   - INTERNAL for the Regional Internal Passthrough LB backend
//
// Passing scheme explicitly matters when both are created (RegionalInternalExternal):
// the shared LoadBalancerType alone cannot disambiguate the two call sites.
// maxConnections is set only for EXTERNAL_MANAGED; GCP rejects it on INTERNAL
// passthrough backend services.
func (s *Service) createOrGetRegionalBackendService(ctx context.Context, lbname, scheme string, instancegroups []*compute.InstanceGroup, healthcheck *compute.HealthCheck) (*compute.BackendService, error) {
	log := log.FromContext(ctx)
	backendsvcSpec := s.scope.BackendServiceSpec(lbname)
	var maxConns int64
	if scheme == loadBalanceTrafficExternalManaged {
		maxConns = defaultMaxConnections
	}
	// CONNECTION is used even for EXTERNAL_MANAGED, where UTILIZATION is also
	// supported: with RegionalInternalExternal the instance groups are shared
	// with the INTERNAL passthrough backend service (CONNECTION only), and GCP
	// does not allow UTILIZATION alongside another mode on the same instance group.
	backendsvcSpec.Backends = createBackends(instancegroups, loadBalancingModeConnection, maxConns)
	backendsvcSpec.HealthChecks = []string{healthcheck.SelfLink}
	backendsvcSpec.Region = s.scope.Region()
	backendsvcSpec.LoadBalancingScheme = scheme

	if scheme == loadBalanceTrafficExternalManaged {
		backendsvcSpec.PortName = infrav1.APIServerRoleTagValue
	} else {
		if network := s.scope.Network(); network.SelfLink != nil {
			backendsvcSpec.Network = *network.SelfLink
		}
		backendsvcSpec.PortName = ""
	}

	key := meta.RegionalKey(backendsvcSpec.Name, s.scope.Region())
	backendsvc, err := s.regionalbackendservices.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for regional backendservice", "name", backendsvcSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating a regional backendservice", "name", backendsvcSpec.Name)
		if err := s.regionalbackendservices.Insert(ctx, key, backendsvcSpec); err != nil {
			log.Error(err, "Error creating a regional backendservice", "name", backendsvcSpec.Name)
			return nil, err
		}

		backendsvc, err = s.regionalbackendservices.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	if len(backendsvc.Backends) != len(backendsvcSpec.Backends) {
		log.V(2).Info("Updating a regional backendservice", "name", backendsvcSpec.Name)
		backendsvc.Backends = backendsvcSpec.Backends
		if err := s.regionalbackendservices.Update(ctx, key, backendsvc); err != nil {
			log.Error(err, "Error updating a regional backendservice", "name", backendsvcSpec.Name)
			return nil, err
		}
	}

	return backendsvc, nil
}

func (s *Service) createOrGetTargetTCPProxy(ctx context.Context, service *compute.BackendService) (*compute.TargetTcpProxy, error) {
	log := log.FromContext(ctx)
	targetSpec := s.scope.TargetTCPProxySpec()
	targetSpec.Service = service.SelfLink
	key := meta.GlobalKey(targetSpec.Name)
	target, err := s.targettcpproxies.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for targettcpproxy", "name", targetSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating a targettcpproxy", "name", targetSpec.Name)
		if err := s.targettcpproxies.Insert(ctx, key, targetSpec); err != nil {
			log.Error(err, "Error creating a targettcpproxy", "name", targetSpec.Name)
			return nil, err
		}

		target, err = s.targettcpproxies.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	return target, nil
}

func (s *Service) createOrGetRegionalTargetTCPProxy(ctx context.Context, service *compute.BackendService) (*compute.TargetTcpProxy, error) {
	log := log.FromContext(ctx)
	targetSpec := s.scope.TargetTCPProxySpec()
	targetSpec.Service = service.SelfLink
	key := meta.RegionalKey(targetSpec.Name, s.scope.Region())
	target, err := s.regionaltargettcpproxies.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for regional targettcpproxy", "name", targetSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating a regional targettcpproxy", "name", targetSpec.Name)
		if err := s.regionaltargettcpproxies.Insert(ctx, key, targetSpec); err != nil {
			log.Error(err, "Error creating a regional targettcpproxy", "name", targetSpec.Name)
			return nil, err
		}

		target, err = s.regionaltargettcpproxies.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	return target, nil
}

func (s *Service) deleteRegionalTargetTCPProxy(ctx context.Context) error {
	log := log.FromContext(ctx)
	spec := s.scope.TargetTCPProxySpec()
	key := meta.RegionalKey(spec.Name, s.scope.Region())
	log.V(2).Info("Deleting a regional targettcpproxy", "name", spec.Name)
	if err := s.regionaltargettcpproxies.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		log.Error(err, "Error deleting a regional targettcpproxy", "name", spec.Name)
		return err
	}

	return nil
}

// createOrGetAddress is used to obtain a Global address.
func (s *Service) createOrGetAddress(ctx context.Context, lbname string) (*compute.Address, error) {
	log := log.FromContext(ctx)
	addrSpec := s.scope.AddressSpec(lbname)
	if cfg := s.scope.LoadBalancer().ExternalLoadBalancerConfig; cfg != nil && cfg.IPAddress != nil {
		// Use the user-provided static IP instead of allocating a new one.
		addrSpec.Address = *cfg.IPAddress
	}
	log.V(2).Info("Looking for address", "name", addrSpec.Name)
	key := meta.GlobalKey(addrSpec.Name)
	addr, err := s.addresses.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for address", "name", addrSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating an address", "name", addrSpec.Name)
		if err := s.addresses.Insert(ctx, key, addrSpec); err != nil {
			log.Error(err, "Error creating an address", "name", addrSpec.Name)
			return nil, err
		}

		addr, err = s.addresses.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	return addr, nil
}

// createOrGetRegionalAddress is used to obtain a Regional address.
func (s *Service) createOrGetRegionalAddress(ctx context.Context, lbname string) (*compute.Address, error) {
	log := log.FromContext(ctx)
	addrSpec := s.scope.AddressSpec(lbname)
	addrSpec.Region = s.scope.Region()
	addrSpec.AddressType = loadBalanceTrafficExternal
	addrSpec.IpVersion = ""
	if cfg := s.scope.LoadBalancer().ExternalLoadBalancerConfig; cfg != nil && cfg.IPAddress != nil {
		// Use the user-provided static IP instead of allocating a new one.
		addrSpec.Address = *cfg.IPAddress
	}
	log.V(2).Info("Looking for address", "name", addrSpec.Name)
	key := meta.RegionalKey(addrSpec.Name, s.scope.Region())
	addr, err := s.regionaladdresses.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for address", "name", addrSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating an address", "name", addrSpec.Name)
		if err := s.regionaladdresses.Insert(ctx, key, addrSpec); err != nil {
			log.Error(err, "Error creating an address", "name", addrSpec.Name)
			return nil, err
		}

		addr, err = s.regionaladdresses.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	return addr, nil
}

// createOrGetInternalAddress is used to obtain an internal address.
func (s *Service) createOrGetInternalAddress(ctx context.Context, lbname string) (*compute.Address, error) {
	log := log.FromContext(ctx)
	addrSpec := s.scope.AddressSpec(lbname)
	addrSpec.AddressType = string(loadBalanceTrafficInternal)
	addrSpec.Region = s.scope.Region()
	subnet, err := s.getSubnet(ctx)
	if err != nil {
		log.Error(err, "Error getting subnet for Internal Load Balancer")
		return nil, err
	}
	lbSpec := s.scope.LoadBalancer()
	if lbSpec.InternalLoadBalancer != nil && lbSpec.InternalLoadBalancer.IPAddress != nil {
		// If an IP address is configured, use it instead of creating a new one.
		addrSpec.Address = *lbSpec.InternalLoadBalancer.IPAddress
	}
	addrSpec.Subnetwork = subnet.SelfLink
	addrSpec.Purpose = addressPurposeGCEEndpoint
	log.V(2).Info("Looking for internal address", "name", addrSpec.Name)
	key := meta.RegionalKey(addrSpec.Name, s.scope.Region())
	addr, err := s.internaladdresses.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for internal address", "name", addrSpec.Name)
			return nil, err
		}

		log.V(2).Info("Creating an internal address", "name", addrSpec.Name)
		if err := s.internaladdresses.Insert(ctx, key, addrSpec); err != nil {
			log.Error(err, "Error creating an internal address", "name", addrSpec.Name)
			return nil, err
		}

		addr, err = s.internaladdresses.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	return addr, nil
}

// createOrGetForwardingRule is used obtain a Global ForwardingRule.
func (s *Service) createOrGetForwardingRule(ctx context.Context, lbname string, target *compute.TargetTcpProxy, addr *compute.Address) (*compute.ForwardingRule, error) {
	log := log.FromContext(ctx)
	spec := s.scope.ForwardingRuleSpec(lbname)
	spec.Target = target.SelfLink
	spec.IPAddress = addr.SelfLink

	key := meta.GlobalKey(spec.Name)
	log.V(2).Info("Looking for forwardingrule", "name", spec.Name)
	forwarding, err := s.forwardingrules.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for forwardingrule", "name", spec.Name)
			return nil, err
		}

		log.V(2).Info("Creating a forwardingrule", "name", spec.Name)
		if err := s.forwardingrules.Insert(ctx, key, spec); err != nil {
			log.Error(err, "Error creating a forwardingrule", "name", spec.Name)
			return nil, err
		}

		forwarding, err = s.forwardingrules.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	// Labels on ForwardingRules must be added after resource is created
	labels := s.scope.AdditionalLabels()
	if !labels.Equals(forwarding.Labels) {
		setLabelsRequest := &compute.GlobalSetLabelsRequest{
			LabelFingerprint: forwarding.LabelFingerprint,
			Labels:           labels,
		}
		if err = s.forwardingrules.SetLabels(ctx, key, setLabelsRequest); err != nil {
			return nil, err
		}
	}

	return forwarding, nil
}

// createOrGetRegionalForwardingRule is used to obtain a Regional ForwardingRule.
func (s *Service) createOrGetRegionalForwardingRule(ctx context.Context, lbname string, backendSvc *compute.BackendService, addr *compute.Address) (*compute.ForwardingRule, error) {
	log := log.FromContext(ctx)
	spec := s.scope.ForwardingRuleSpec(lbname)
	spec.LoadBalancingScheme = string(loadBalanceTrafficInternal)
	spec.Region = s.scope.Region()
	spec.BackendService = backendSvc.SelfLink
	lbSpec := s.scope.LoadBalancer()
	if lbSpec.InternalLoadBalancer != nil && lbSpec.InternalLoadBalancer.InternalAccess == infrav1.InternalAccessGlobal {
		spec.AllowGlobalAccess = true
	}
	// Ports is used instead or PortRange for passthrough Load Balancer
	// Configure ports for k8s API to match the external API which is the first port of range
	portList := strings.Split(spec.PortRange, "-")
	ports := make([]string, 0, 2)
	ports = append(ports, portList[0])
	ports = append(ports, "22623")
	spec.Ports = ports
	spec.PortRange = ""
	// An INTERNAL forwarding rule has to name a subnet whenever its network is in
	// custom subnet mode, which is what CAPG expects of a shared VPC network, so the
	// subnet is set for shared VPC clusters too. The network is only set for a shared
	// VPC, where it lives in the host project and cannot be inferred from the service
	// project.
	subnet, err := s.getSubnet(ctx)
	if err != nil {
		log.Error(err, "Error getting subnet for regional forwardingrule")
		return nil, err
	}
	spec.Subnetwork = subnet.SelfLink
	if s.scope.IsSharedVpc() {
		if network := s.scope.Network(); network.SelfLink != nil {
			spec.Network = *network.SelfLink
		}
	}
	spec.IPAddress = addr.SelfLink

	key := meta.RegionalKey(spec.Name, s.scope.Region())
	log.V(2).Info("Looking for regional forwardingrule", "name", spec.Name)
	forwarding, err := s.regionalforwardingrules.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for regional forwardingrule", "name", spec.Name)
			return nil, err
		}

		log.V(2).Info("Creating a regional forwardingrule", "name", spec.Name)
		if err := s.regionalforwardingrules.Insert(ctx, key, spec); err != nil {
			log.Error(err, "Error creating a regional forwardingrule", "name", spec.Name)
			return nil, err
		}

		forwarding, err = s.regionalforwardingrules.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	// Labels on ForwardingRules must be added after resource is created
	labels := s.scope.AdditionalLabels()
	if !labels.Equals(forwarding.Labels) {
		setLabelsRequest := &compute.RegionSetLabelsRequest{
			LabelFingerprint: forwarding.LabelFingerprint,
			Labels:           labels,
		}
		if err = s.regionalforwardingrules.SetLabels(ctx, key, setLabelsRequest); err != nil {
			return nil, err
		}
	}

	return forwarding, nil
}

func (s *Service) createOrGetRegionalExternalForwardingRule(ctx context.Context, lbname string, target *compute.TargetTcpProxy, addr *compute.Address) (*compute.ForwardingRule, error) {
	log := log.FromContext(ctx)
	spec := s.scope.ForwardingRuleSpec(lbname)
	spec.LoadBalancingScheme = string(loadBalanceTrafficExternalManaged)
	spec.Region = s.scope.Region()

	spec.Target = target.SelfLink
	spec.IPAddress = addr.SelfLink

	key := meta.RegionalKey(spec.Name, s.scope.Region())
	log.V(2).Info("Looking for forwardingrule", "name", spec.Name)
	forwarding, err := s.regionalforwardingrules.Get(ctx, key)
	if err != nil {
		if !gcperrors.IsNotFound(err) {
			log.Error(err, "Error looking for forwardingrule", "name", spec.Name)
			return nil, err
		}

		// forwarding rule requires a proxy-only subnet.
		// Specifying the network will make the forwarding rule use the proxy-only subnet.
		network := s.scope.Network()
		if network.SelfLink == nil {
			return nil, errors.New("cannot create regional external forwarding rule: network selfLink not yet populated")
		}
		spec.Network = *network.SelfLink

		log.V(2).Info("Creating a forwardingrule", "name", spec.Name)
		if err := s.regionalforwardingrules.Insert(ctx, key, spec); err != nil {
			log.Error(err, "Error creating a forwardingrule", "name", spec.Name)
			return nil, err
		}

		forwarding, err = s.regionalforwardingrules.Get(ctx, key)
		if err != nil {
			return nil, err
		}
	}

	// Labels on ForwardingRules must be added after resource is created
	labels := s.scope.AdditionalLabels()
	if !labels.Equals(forwarding.Labels) {
		setLabelsRequest := &compute.RegionSetLabelsRequest{
			LabelFingerprint: forwarding.LabelFingerprint,
			Labels:           labels,
		}
		if err = s.regionalforwardingrules.SetLabels(ctx, key, setLabelsRequest); err != nil {
			return nil, err
		}
	}

	return forwarding, nil
}

func (s *Service) deleteForwardingRule(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	spec := s.scope.ForwardingRuleSpec(lbname)
	key := meta.GlobalKey(spec.Name)
	log.V(2).Info("Deleting a forwardingrule", "name", spec.Name)
	if err := s.forwardingrules.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		log.Error(err, "Error updating a forwardingrule", "name", spec.Name)
		return err
	}

	return nil
}

func (s *Service) deleteRegionalForwardingRule(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	spec := s.scope.ForwardingRuleSpec(lbname)
	key := meta.RegionalKey(spec.Name, s.scope.Region())
	log.V(2).Info("Deleting a regional forwardingrule", "name", spec.Name)
	if err := s.regionalforwardingrules.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		log.Error(err, "Error updating a regional forwardingrule", "name", spec.Name)
		return err
	}
	return nil
}

func (s *Service) deleteAddress(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	spec := s.scope.AddressSpec(lbname)
	key := meta.GlobalKey(spec.Name)
	log.V(2).Info("Deleting a address", "name", spec.Name)
	if err := s.addresses.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		return err
	}

	return nil
}

func (s *Service) deleteRegionalAddress(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	spec := s.scope.AddressSpec(lbname)
	key := meta.RegionalKey(spec.Name, s.scope.Region())
	log.V(2).Info("Deleting a regional address", "name", spec.Name)
	if err := s.regionaladdresses.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		return err
	}

	return nil
}

func (s *Service) deleteInternalAddress(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	spec := s.scope.AddressSpec(lbname)
	key := meta.RegionalKey(spec.Name, s.scope.Region())
	log.V(2).Info("Deleting an internal address", "name", spec.Name)
	if err := s.internaladdresses.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		return err
	}

	return nil
}

func (s *Service) deleteTargetTCPProxy(ctx context.Context) error {
	log := log.FromContext(ctx)
	spec := s.scope.TargetTCPProxySpec()
	key := meta.GlobalKey(spec.Name)
	log.V(2).Info("Deleting a targettcpproxy", "name", spec.Name)
	if err := s.targettcpproxies.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		log.Error(err, "Error deleting a targettcpproxy", "name", spec.Name)
		return err
	}

	return nil
}

func (s *Service) deleteBackendService(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	spec := s.scope.BackendServiceSpec(lbname)
	key := meta.GlobalKey(spec.Name)
	log.V(2).Info("Deleting a backendservice", "name", spec.Name)
	if err := s.backendservices.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		log.Error(err, "Error deleting a backendservice", "name", spec.Name)
		return err
	}

	return nil
}

func (s *Service) deleteRegionalBackendService(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	spec := s.scope.BackendServiceSpec(lbname)
	key := meta.RegionalKey(spec.Name, s.scope.Region())
	log.V(2).Info("Deleting a regional backendservice", "name", spec.Name)
	if err := s.regionalbackendservices.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		log.Error(err, "Error deleting a regional backendservice", "name", spec.Name)
		return err
	}

	return nil
}

func (s *Service) deleteHealthCheck(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	name := s.scope.HealthCheckName(lbname)
	key := meta.GlobalKey(name)
	log.V(2).Info("Deleting a healthcheck", "name", name)
	if err := s.healthchecks.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		log.Error(err, "Error deleting a healthcheck", "name", name)
		return err
	}

	return nil
}

func (s *Service) deleteRegionalHealthCheck(ctx context.Context, lbname string) error {
	log := log.FromContext(ctx)
	name := s.scope.HealthCheckName(lbname)
	key := meta.RegionalKey(name, s.scope.Region())
	log.V(2).Info("Deleting a regional healthcheck", "name", name)
	if err := s.regionalhealthchecks.Delete(ctx, key); err != nil && !gcperrors.IsNotFound(err) {
		log.Error(err, "Error deleting a regional healthcheck", "name", name)
		return err
	}

	return nil
}

func (s *Service) deleteInstanceGroups(ctx context.Context) error {
	log := log.FromContext(ctx)
	for zone := range s.scope.Network().APIServerInstanceGroups {
		spec := s.scope.InstanceGroupSpec(zone)
		key := meta.ZonalKey(spec.Name, zone)
		log.V(2).Info("Deleting a instancegroup", "name", spec.Name)
		if err := s.instancegroups.Delete(ctx, key); err != nil {
			if !gcperrors.IsNotFound(err) {
				log.Error(err, "Error deleting a instancegroup", "name", spec.Name)
				return err
			}

			delete(s.scope.Network().APIServerInstanceGroups, zone)
		}
	}

	return nil
}

// getSubnet gets the subnet to use for an internal Load Balancer.
func (s *Service) getSubnet(ctx context.Context) (*compute.Subnetwork, error) {
	log := log.FromContext(ctx)
	cfgSubnet := ""
	lbSpec := s.scope.LoadBalancer()
	if lbSpec.InternalLoadBalancer != nil {
		cfgSubnet = ptr.Deref(lbSpec.InternalLoadBalancer.Subnet, "")
	}
	for _, subnetSpec := range s.scope.SubnetSpecs() {
		log.V(2).Info("Looking for subnet for load balancer", "name", subnetSpec.Name)
		region := subnetSpec.Region
		if region == "" {
			region = s.scope.Region()
		}

		subnetKey := meta.RegionalKey(subnetSpec.Name, region)
		subnet, err := s.subnets.Get(ctx, subnetKey)
		if err != nil {
			return nil, err
		}
		// Return subnet that matches configuration, or first one if not configured
		if cfgSubnet == "" || strings.HasSuffix(subnet.Name, cfgSubnet) {
			return subnet, nil
		}
	}

	return nil, errors.New("could not find subnet")
}
