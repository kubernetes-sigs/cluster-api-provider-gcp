# Load Balancer Health Checks

Cluster API Provider GCP (CAPG) puts the control plane machines behind a load balancer and attaches a health check to the backend service. The health check decides which machines receive API server traffic, so an unresponsive machine stays in the pool until the check marks it unhealthy.

The check is configured through the `loadBalancer.healthCheck` field on the `GCPCluster` spec, and applies to the health checks of both the external and the internal load balancer.

> **Note:** This applies to self-managed clusters only. CAPG does not create a load balancer for `GCPManagedCluster` (GKE) — the control plane endpoint comes from GKE itself — so `loadBalancer.healthCheck` has no effect there even though the field exists on the type.

## Defaults

When `loadBalancer.healthCheck` is omitted, CAPG uses the values it has always used:

| Setting | Default |
|---|---|
| `protocol` | `HTTPS` |
| `requestPath` | `/readyz` |
| `checkIntervalSec` | `5` |
| `timeoutSec` | `5` |
| `healthyThreshold` | `1` |
| `unhealthyThreshold` | `6` |

With those defaults a machine that stops responding is removed from the pool only after six consecutive failed probes five seconds apart, so it keeps receiving traffic for roughly 30 seconds.

The health check always probes the load balancer backend port. That port is configured through `network.loadBalancerBackendPort` and defaults to `6443`; it is not set on the health check itself.

## Immutability

`healthCheck` is **immutable**, because the whole `spec.loadBalancer` field it lives under is immutable: the validating webhook rejects any update that changes it. Set the health check when you create the cluster. Changing it afterwards means recreating the cluster.

## Upgrading from CAPG v1.13 and Earlier

`healthCheck` is a new field, so every cluster created before it existed has it unset and keeps exactly the values in the table above — the same ones CAPG hardcoded previously. Upgrading CAPG does not change the health check of an existing cluster and does not cause the load balancer to be reconfigured.

Because the field is immutable, an existing cluster cannot adopt a custom health check after the upgrade. The configuration applies to newly created clusters.

## Tightening Failure Detection

Lower `checkIntervalSec` and `unhealthyThreshold` to take an offline machine out of the pool sooner:

```yaml
apiVersion: infrastructure.cluster.x-k8s.io/v1beta1
kind: GCPCluster
metadata:
  name: my-cluster
spec:
  loadBalancer:
    healthCheck:
      checkIntervalSec: 2
      timeoutSec: 2
      healthyThreshold: 1
      unhealthyThreshold: 3
```

`timeoutSec` must be less than or equal to `checkIntervalSec`; a spec that breaks this is rejected. Probing more aggressively detects a failure faster, but a check that is too tight will evict healthy machines that are briefly slow to answer.

## Choosing the Protocol

`protocol` accepts `HTTPS` and `TCP`.

The default `HTTPS` check sends an unauthenticated request to `requestPath` and needs the API server to serve that path to anonymous clients. Kubeadm allows this for `/readyz`. Distributions that disable anonymous authentication, such as RKE2, answer the probe with `401`, every backend is marked unhealthy and the API server never becomes reachable through the load balancer.

Use a `TCP` check for those clusters. It only establishes a connection to the backend port, so it needs nothing from the API server's authentication configuration:

```yaml
spec:
  loadBalancer:
    healthCheck:
      protocol: TCP
      checkIntervalSec: 5
      timeoutSec: 5
      healthyThreshold: 1
      unhealthyThreshold: 6
```

A TCP check is weaker than an HTTPS one: it confirms that something is listening on the port, not that the API server is ready to serve. Prefer `HTTPS` when the distribution allows it.

`requestPath` only applies to `HTTPS` and is rejected when `protocol` is `TCP`. Set it to probe an endpoint other than `/readyz`:

```yaml
spec:
  loadBalancer:
    healthCheck:
      protocol: HTTPS
      requestPath: /livez
      checkIntervalSec: 5
      timeoutSec: 5
      healthyThreshold: 1
      unhealthyThreshold: 6
```
