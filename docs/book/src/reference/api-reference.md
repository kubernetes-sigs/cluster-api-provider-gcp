# API Reference

## Packages
- [bootstrap.cluster.x-k8s.io/v1beta1](#bootstrapclusterx-k8siov1beta1)
- [infrastructure.cluster.x-k8s.io/v1beta1](#infrastructureclusterx-k8siov1beta1)


## bootstrap.cluster.x-k8s.io/v1beta1

Package v1beta1 contains API Schema definitions for the infrastructure v1beta1 API group

### Resource Types
- [GKEConfig](#gkeconfig)
- [GKEConfigTemplate](#gkeconfigtemplate)



#### GKEConfig



GKEConfig is the schema for the GCP GKE Bootstrap Configuration.
this is a placeholder used for compliance with the CAPI contract.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `bootstrap.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GKEConfig` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GKEConfigSpec](#gkeconfigspec)_ |  |  |  |
| `status` _[GKEConfigStatus](#gkeconfigstatus)_ |  |  |  |


#### GKEConfigInitializationStatus



GKEConfigInitializationStatus provides observations of the GKEConfig initialization process.

_Validation:_
- MinProperties: 1

_Appears in:_
- [GKEConfigStatus](#gkeconfigstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `dataSecretCreated` _boolean_ | dataSecretCreated is true when the bootstrap data secret is considered created.<br />GKE bootstraps its own nodes, so this is set to true once the GCPManagedMachinePool is ready.<br />NOTE: this field is part of the Cluster API contract, and it is used to orchestrate<br />initial MachinePool provisioning. |  | Optional: \{\} <br /> |


#### GKEConfigSpec



GKEConfigSpec defines the desired state of GCP GKE Bootstrap Configuration.



_Appears in:_
- [GKEConfig](#gkeconfig)
- [GKEConfigTemplateResource](#gkeconfigtemplateresource)



#### GKEConfigStatus



GKEConfigStatus defines the observed state of the GCP GKE Bootstrap Configuration.



_Appears in:_
- [GKEConfig](#gkeconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ready` _boolean_ | Ready indicates the BootstrapData secret is ready to be consumed |  |  |
| `dataSecretName` _string_ | DataSecretName is the name of the secret that stores the bootstrap data script.<br />GKE bootstraps its own nodes, so this is set to an empty string once the GKEConfig is ready. |  | Optional: \{\} <br /> |
| `initialization` _[GKEConfigInitializationStatus](#gkeconfiginitializationstatus)_ | initialization provides observations of the GKEConfig initialization process.<br />NOTE: Fields in this struct are part of the Cluster API contract and are used to orchestrate<br />initial MachinePool provisioning. |  | MinProperties: 1 <br />Optional: \{\} <br /> |
| `failureReason` _string_ | FailureReason will be set on non-retryable errors |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage will be set on non-retryable errors |  | Optional: \{\} <br /> |
| `observedGeneration` _integer_ | ObservedGeneration is the latest generation observed by the controller. |  | Optional: \{\} <br /> |
| `conditions` _[Conditions](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#conditions)_ | Conditions defines current service state of the GKEConfig. |  | Optional: \{\} <br /> |
| `v1beta2` _[GKEConfigV1Beta2Status](#gkeconfigv1beta2status)_ | v1beta2 groups all the fields that will be added or modified in GKEConfig's status<br />with the v1beta2 version of the Cluster API contract. |  | Optional: \{\} <br /> |


#### GKEConfigTemplate



GKEConfigTemplate is the GCP GKE Bootstrap Configuration Template API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `bootstrap.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GKEConfigTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GKEConfigTemplateSpec](#gkeconfigtemplatespec)_ |  |  |  |


#### GKEConfigTemplateResource



GKEConfigTemplateResource defines the Template structure.



_Appears in:_
- [GKEConfigTemplateSpec](#gkeconfigtemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `spec` _[GKEConfigSpec](#gkeconfigspec)_ |  |  |  |


#### GKEConfigTemplateSpec



GKEConfigTemplateSpec defines the desired state of templated GKEConfig GCP GKE Bootstrap Configuration resources.



_Appears in:_
- [GKEConfigTemplate](#gkeconfigtemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[GKEConfigTemplateResource](#gkeconfigtemplateresource)_ |  |  |  |


#### GKEConfigV1Beta2Status



GKEConfigV1Beta2Status groups the fields that will be added or modified in GKEConfig's status
with the v1beta2 version of the Cluster API contract.



_Appears in:_
- [GKEConfigStatus](#gkeconfigstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | conditions represents the observations of a GKEConfig's current state.<br />Known condition types are Ready. |  | MaxItems: 32 <br />Optional: \{\} <br /> |



## infrastructure.cluster.x-k8s.io/v1beta1

Package v1beta1 contains API Schema definitions for the infrastructure v1beta1 API group

### Resource Types
- [GCPCluster](#gcpcluster)
- [GCPClusterTemplate](#gcpclustertemplate)
- [GCPMachine](#gcpmachine)
- [GCPMachinePool](#gcpmachinepool)
- [GCPMachineTemplate](#gcpmachinetemplate)
- [GCPManagedCluster](#gcpmanagedcluster)
- [GCPManagedClusterTemplate](#gcpmanagedclustertemplate)
- [GCPManagedControlPlane](#gcpmanagedcontrolplane)
- [GCPManagedControlPlaneTemplate](#gcpmanagedcontrolplanetemplate)
- [GCPManagedMachinePool](#gcpmanagedmachinepool)
- [GCPManagedMachinePoolTemplate](#gcpmanagedmachinepooltemplate)



#### Accelerator



Accelerator is a specification of the type and number of accelerator
cards attached to the instance.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `count` _integer_ | Count is the number of the guest accelerator cards exposed to this<br />instance. |  |  |
| `type` _string_ | Type is the full or partial URL of the accelerator type resource to<br />attach to this instance. For example:<br />projects/my-project/zones/us-central1-c/acceleratorTypes/nvidia-tesla-p100<br />If you are creating an instance template, specify only the accelerator name.<br />See GPUs on Compute Engine for a full list of accelerator types. |  |  |


#### AliasIPRange



AliasIPRange is an alias IP range attached to an instance's network interface.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ipCidrRange` _string_ | IPCidrRange is the IP alias ranges to allocate for this interface. This IP<br />CIDR range must belong to the specified subnetwork and cannot contain IP<br />addresses reserved by system or used by other network interfaces. This range<br />may be a single IP address (such as 10.2.3.4), a netmask (such as /24) or a<br />CIDR-formatted string (such as 10.1.2.0/24). |  | Pattern: `^((([0-9]\|[0-9][0-9]\|1[0-9][0-9]\|2[0-4][0-9]\|25[0-5])\.)\{3\}([0-9]\|[0-9][0-9]\|1[0-9][0-9]\|2[0-4][0-9]\|25[0-5])/([0-9]\|[12][0-9]\|3[0-2])\|(([0-9]\|[0-9][0-9]\|1[0-9][0-9]\|2[0-4][0-9]\|25[0-5])\.)\{3\}([0-9]\|[0-9][0-9]\|1[0-9][0-9]\|2[0-4][0-9]\|25[0-5])\|(/([0-9]\|[12][0-9]\|3[0-2])))$` <br />Required: \{\} <br /> |
| `subnetworkRangeName` _string_ | SubnetworkRangeName is the name of a subnetwork secondary IP range from which<br />to allocate an IP alias range. If not specified, the primary range of the<br />subnetwork is used. |  | Optional: \{\} <br /> |


#### Architecture

_Underlying type:_ _string_

Architecture represents the CPU architecture of the node.



_Appears in:_
- [NodeInfo](#nodeinfo)

| Field | Description |
| --- | --- |
| `amd64` | ArchitectureAmd64 represents the amd64 architecture.<br /> |
| `arm64` | ArchitectureArm64 represents the arm64 architecture.<br /> |


#### ArchitectureTaintBehavior

_Underlying type:_ _string_

ArchitectureTaintBehavior controls whether GKE applies its default architecture taint to the
nodes of a node pool.

_Validation:_
- Enum: [none arm]

_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description |
| --- | --- |
| `none` | ArchitectureTaintBehaviorNone disables the default architecture taint on the node pool.<br /> |
| `arm` | ArchitectureTaintBehaviorARM taints every node in the node pool with the default ARM taint.<br /> |


#### AttachedDiskSpec



AttachedDiskSpec degined GCP machine disk.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `deviceType` _[DiskType](#disktype)_ | DeviceType is a device type of the attached disk.<br />Supported types of non-root attached volumes:<br />1. "pd-standard" - Standard (HDD) persistent disk<br />2. "pd-ssd" - SSD persistent disk<br />3. "local-ssd" - Local SSD disk (https://cloud.google.com/compute/docs/disks/local-ssd).<br />4. "pd-balanced" - Balanced Persistent Disk<br />5. "hyperdisk-balanced" - Hyperdisk Balanced<br />Default is "pd-standard". |  | Optional: \{\} <br /> |
| `size` _integer_ | Size is the size of the disk in GBs.<br />Defaults to 30GB. For "local-ssd" size is always 375GB. |  | Optional: \{\} <br /> |
| `encryptionKey` _[CustomerEncryptionKey](#customerencryptionkey)_ | EncryptionKey defines the KMS key to be used to encrypt the disk. |  | Optional: \{\} <br /> |


#### AuthenticatorGroupConfig



AuthenticatorGroupConfig is RBAC security group for use with Google security groups in Kubernetes RBAC.



_Appears in:_
- [ClusterSecurity](#clustersecurity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `securityGroups` _string_ | SecurityGroups is the name of the security group-of-groups to be used. |  | Required: \{\} <br /> |


#### BinaryAuthorization

_Underlying type:_ _string_

BinaryAuthorization is the Binary Authorization evaluation mode of the GKE cluster

_Validation:_
- Enum: [disabled project_singleton_policy_enforce]

_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description |
| --- | --- |
| `disabled` | EvaluationModeDisabled disables BinaryAuthorization.<br /> |
| `project_singleton_policy_enforce` | EvaluationModeProjectSingletonPolicyEnforce enforces Kubernetes admission requests with BinaryAuthorization using the<br />project's singleton policy. This is equivalent to setting the<br /> |


#### BlueGreenSettings



BlueGreenSettings parameterises a Blue/Green rollout



_Appears in:_
- [NodePoolUpgradeSettings](#nodepoolupgradesettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `standardRolloutPolicy` _[StandardRolloutPolicy](#standardrolloutpolicy)_ | StandardRolloutPolicy is the policy applied during the rollout of new nodes |  | Optional: \{\} <br /> |
| `nodePoolSoakDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | NodePoolSoakDuration is the length of time that node pools should have to 'soak' before<br />the rollout moves on to the next phase. |  | Optional: \{\} <br /> |


#### ClusterDNS

_Underlying type:_ _string_

ClusterDNS represents the in-cluster DNS provider.

_Validation:_
- Enum: [platform cloud-dns kube-dns]

_Appears in:_
- [DNSConfig](#dnsconfig)

| Field | Description |
| --- | --- |
| `platform` | PlatformDefault uses the GKE default DNS provider for DNS resolution.<br /> |
| `cloud-dns` | CloudDNS uses Cloud DNS for DNS resolution.<br /> |
| `kube-dns` | KubeDNS uses kube-dns for DNS resolution.<br /> |


#### ClusterDNSScope

_Underlying type:_ _string_

ClusterDNSScope represents the scope of access to GKE cluster DNS records.

_Validation:_
- Enum: [cluster vpc]

_Appears in:_
- [DNSConfig](#dnsconfig)

| Field | Description |
| --- | --- |
| `cluster` | ClusterScope scopes DNS records to be accessible from within the cluster.<br /> |
| `vpc` | VPCScope scopes DNS records to be accessible from within the VPC.<br /> |


#### ClusterNetwork



ClusterNetwork define the cluster network.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `privateCluster` _[PrivateCluster](#privatecluster)_ | PrivateCluster defines the private cluster spec. |  | Optional: \{\} <br /> |
| `useIPAliases` _boolean_ | UseIPAliases is whether alias IPs will be used for pod IPs in the cluster. If false, routes will be used for<br />pod IPs in the cluster. |  | Optional: \{\} <br /> |
| `pod` _[ClusterNetworkPod](#clusternetworkpod)_ | Pod defines the range of CIDRBlock list from where it gets the IP address. |  | Optional: \{\} <br /> |
| `service` _[ClusterNetworkService](#clusternetworkservice)_ | Service defines the range of CIDRBlock list from where it gets the IP address. |  | Optional: \{\} <br /> |
| `gatewayAPIChannel` _[GatewayAPIChannel](#gatewayapichannel)_ | GatewayAPIChannel controls whether the GKE-managed Gateway API controller<br />is enabled on the cluster, and which release channel it runs on. |  | Enum: [disabled standard] <br />Optional: \{\} <br /> |
| `datapathProvider` _[DatapathProvider](#datapathprovider)_ | DatapathProvider represents the desired datapath provider for the GKE cluster.<br />If unspecified, GKE uses the default IPTables-based kube-proxy implementation.<br />This field is immutable once the cluster has been created, and is always<br />"advanced" (Dataplane V2) for Autopilot clusters. |  | Enum: [legacy advanced] <br />Optional: \{\} <br /> |
| `dnsConfig` _[DNSConfig](#dnsconfig)_ | DNSConfig represents the cluster DNS configuration for the GKE cluster.<br />Once set, it cannot be removed entirely, though its contents may be changed. |  | Optional: \{\} <br /> |


#### ClusterNetworkPod



ClusterNetworkPod the range of CIDRBlock list from where it gets the IP address.



_Appears in:_
- [ClusterNetwork](#clusternetwork)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cidrBlock` _string_ | CidrBlock is where all pods in the cluster are assigned an IP address from this range. Enter a range<br />(in CIDR notation) within a network range, a mask, or leave this field blank to use a default range.<br />This setting is permanent. |  | Optional: \{\} <br /> |
| `secondaryRangeName` _string_ | SecondaryRangeName is the name of the existing secondary range in the cluster's subnetwork to<br />use for pod IP addresses. The range must already exist on the subnet. Only applicable if<br />UseIPAliases is true. Mutually exclusive with CidrBlock. This setting is permanent. |  | Optional: \{\} <br /> |


#### ClusterNetworkService



ClusterNetworkService defines the range of CIDRBlock list from where it gets the IP address.



_Appears in:_
- [ClusterNetwork](#clusternetwork)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cidrBlock` _string_ | CidrBlock is where cluster services will be assigned an IP address from this IP address range. Enter a range<br />(in CIDR notation) within a network range, a mask, or leave this field blank to use a default range.<br />This setting is permanent. |  | Optional: \{\} <br /> |
| `secondaryRangeName` _string_ | SecondaryRangeName is the name of the existing secondary range in the cluster's subnetwork to<br />use for service cluster IPs. The range must already exist on the subnet. Only applicable if<br />UseIPAliases is true. Mutually exclusive with CidrBlock. This setting is permanent. |  | Optional: \{\} <br /> |


#### ClusterSecurity



ClusterSecurity defines the cluster security options.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `workloadIdentityConfig` _[WorkloadIdentityConfig](#workloadidentityconfig)_ | WorkloadIdentityConfig allows workloads in your GKE clusters to impersonate Identity and Access Management (IAM)<br />service accounts to access Google Cloud services |  | Optional: \{\} <br /> |
| `authenticatorGroupConfig` _[AuthenticatorGroupConfig](#authenticatorgroupconfig)_ | AuthenticatorGroupConfig is RBAC security group for use with Google security groups in Kubernetes RBAC. |  | Optional: \{\} <br /> |


#### ConfidentialComputePolicy

_Underlying type:_ _string_

ConfidentialComputePolicy represents the confidential compute configuration for the GCP machine.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description |
| --- | --- |
| `Enabled` | ConfidentialComputePolicyEnabled enables confidential compute for the GCP machine.<br /> |
| `Disabled` | ConfidentialComputePolicyDisabled disables confidential compute for the GCP machine.<br /> |
| `AMDEncryptedVirtualization` | ConfidentialComputePolicySEV sets AMD SEV as the VM instance's confidential computing technology of choice.<br /> |
| `AMDEncryptedVirtualizationNestedPaging` | ConfidentialComputePolicySEVSNP sets AMD SEV-SNP as the VM instance's confidential computing technology of choice.<br /> |
| `IntelTrustedDomainExtensions` | ConfidentialComputePolicyTDX sets Intel TDX as the VM instance's confidential computing technology of choice.<br /> |


#### CustomerEncryptionKey



CustomerEncryptionKey supports both Customer-Managed or Customer-Supplied encryption keys .



_Appears in:_
- [AttachedDiskSpec](#attacheddiskspec)
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `keyType` _[KeyType](#keytype)_ | KeyType is the type of encryption key. Must be either Managed, aka Customer-Managed Encryption Key (CMEK) or<br />Supplied, aka Customer-Supplied EncryptionKey (CSEK). |  | Enum: [Managed Supplied] <br /> |
| `kmsKeyServiceAccount` _string_ | KMSKeyServiceAccount is the service account being used for the encryption request for the given KMS key.<br />If absent, the Compute Engine default service account is used. For example:<br />"kmsKeyServiceAccount": "name@project_id.iam.gserviceaccount.com.<br />The maximum length is based on the Service Account ID (max 30), Project (max 30), and a valid gcloud email<br />suffix ("iam.gserviceaccount.com"). |  | MaxLength: 85 <br />Pattern: `[-_.[A-Za-z0-9]+@[-_.[A-Za-z0-9]+.iam.gserviceaccount.com` <br />Optional: \{\} <br /> |
| `managedKey` _[ManagedKey](#managedkey)_ | ManagedKey references keys managed by the Cloud Key Management Service. This should be set when KeyType is Managed. |  | Optional: \{\} <br /> |
| `suppliedKey` _[SuppliedKey](#suppliedkey)_ | SuppliedKey provides the key used to create or manage a disk. This should be set when KeyType is Managed. |  | MaxProperties: 1 <br />MinProperties: 1 <br />Optional: \{\} <br /> |


#### DNSConfig



DNSConfig represents the cluster DNS configuration for the GKE cluster.



_Appears in:_
- [ClusterNetwork](#clusternetwork)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clusterDNS` _[ClusterDNS](#clusterdns)_ | ClusterDNS represents which in-cluster DNS provider should be used.<br />If not specified, defaults to the GKE default DNS provider (kube-dns). |  | Enum: [platform cloud-dns kube-dns] <br />Optional: \{\} <br /> |
| `clusterDNSScope` _[ClusterDNSScope](#clusterdnsscope)_ | ClusterDNSScope represents the scope of access to the GKE cluster DNS records.<br />If not specified, defaults to cluster scope. |  | Enum: [cluster vpc] <br />Optional: \{\} <br /> |
| `clusterDNSDomain` _string_ | ClusterDNSDomain is the suffix used for all GKE cluster service records. |  | Optional: \{\} <br /> |


#### DailyMaintenanceWindow



DailyMaintenanceWindow represents a time window specified for daily maintenance operations.



_Appears in:_
- [MaintenancePolicy](#maintenancepolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `startTime` _string_ | StartTime represents the wall-clock time within the maintenance window to start the<br />maintenance operations, in "HH:MM" format, where HH : [00-23] and MM : [00-59] GMT.<br />This is a time-of-day value, not a full date-time, so it is not expressed as a<br />richer time type. |  |  |


#### DatapathProvider

_Underlying type:_ _string_

DatapathProvider represents the desired datapath provider for the GKE cluster. The provider
selects the implementation of the Kubernetes networking model for service resolution and
network policy enforcement.

_Validation:_
- Enum: [legacy advanced]

_Appears in:_
- [ClusterNetwork](#clusternetwork)

| Field | Description |
| --- | --- |
| `legacy` | LegacyDatapath uses the IPTables-based implementation based on kube-proxy.<br /> |
| `advanced` | AdvancedDatapath uses the eBPF-based GKE Dataplane V2. See the [GKE Dataplane V2<br />documentation](https://cloud.google.com/kubernetes-engine/docs/how-to/dataplane-v2) for more.<br /> |


#### DiskType

_Underlying type:_ _string_

DiskType is type of the disk attached to node.

_Validation:_
- Enum: [pd-standard pd-ssd pd-balanced hyperdisk-balanced]

_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description |
| --- | --- |
| `pd-standard` | Standard disk type.<br /> |
| `pd-ssd` | SSD disk type.<br /> |
| `pd-balanced` | Balanced disk type.<br /> |
| `hyperdisk-balanced` | HyperdiskBalanced disk type<br /> |


#### DisruptionBudget



DisruptionBudget represents the upgrade disruption budget for the GKE cluster control plane: the minimum
time GKE must wait between automatic control plane version upgrades.



_Appears in:_
- [MaintenancePolicy](#maintenancepolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minorVersionDisruptionInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | MinorVersionDisruptionInterval represents the minimum duration between two minor version<br />upgrades of the control plane. |  | Optional: \{\} <br /> |
| `patchVersionDisruptionInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | PatchVersionDisruptionInterval represents the minimum duration between two patch version<br />upgrades of the control plane. |  | Optional: \{\} <br /> |


#### EndTimeBehavior

_Underlying type:_ _string_

EndTimeBehavior represents an event on which to mark the end time rather than a specific time

_Validation:_
- Enum: [until-end-of-support]

_Appears in:_
- [TimeWindow](#timewindow)

| Field | Description |
| --- | --- |
| `until-end-of-support` | UntilEndOfSupport means track the end of support date for the cluster's minor version<br /> |




#### FirewallDescriptor



FirewallDescriptor describes a GCP firewall rule.



_Appears in:_
- [FirewallRule](#firewallrule)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `IPProtocol` _[FirewallProtocol](#firewallprotocol)_ | IPProtocol is the IP protocol to which this rule applies. The protocol type is<br />required when creating a firewall rule. This value can either be one of the<br />following well known protocol strings (tcp, udp, icmp, esp, ah, ipip, sctp)<br />or the IP protocol number. |  | Enum: [TCP UDP ICMP ESP AH IPIP SCTP] <br />Required: \{\} <br /> |
| `ports` _string array_ | Ports is an optional list of ports to which this rule applies. This field is<br />only applicable for the UDP or TCP protocol. Each entry must be either an<br />integer or a range. If not specified, this rule applies to connections<br />through any port. Example inputs include: ["22"], ["80","443"], and<br />["12345-12349"]. |  | MaxItems: 500 <br />Optional: \{\} <br />items:Pattern: `^[0-9]+(-[0-9]+)?$` <br />Optional: \{\} <br /> |


#### FirewallProtocol

_Underlying type:_ _string_

FirewallProtocol is a string enum type representing the IP Protocol for the firewall rule.

_Validation:_
- Enum: [TCP UDP ICMP ESP AH IPIP SCTP]

_Appears in:_
- [FirewallDescriptor](#firewalldescriptor)

| Field | Description |
| --- | --- |
| `TCP` | FirewallProtocolTCP indicates that the firewall rule applies to TCP.<br /> |
| `UDP` | FirewallProtocolUDP indicates that the firewall rule applies to UDP.<br /> |
| `ICMP` | FirewallProtocolICMP indicates that the firewall rule applies to ICMP.<br /> |
| `ESP` | FirewallProtocolESP indicates that the firewall rule applies to ESP.<br /> |
| `AH` | FirewallProtocolAH indicates that the firewall rule applies to AH.<br /> |
| `IPIP` | FirewallProtocolIPIP indicates that the firewall rule applies to IPIP.<br /> |
| `SCTP` | FirewallProtocolSCTP indicates that the firewall rule applies to SCTP.<br /> |


#### FirewallRule



FirewallRule describes a GCP firewall rule.



_Appears in:_
- [FirewallSpec](#firewallspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `allowed` _[FirewallDescriptor](#firewalldescriptor) array_ | Allowed is the list of ALLOW rules specified by this firewall. Each rule<br />specifies a protocol and port-range tuple that describes a permitted<br />connection. |  | MaxItems: 1024 <br />MinItems: 0 <br /> |
| `denied` _[FirewallDescriptor](#firewalldescriptor) array_ | Denied is the list of DENY rules specified by this firewall. Each rule<br />specifies a protocol and port-range tuple that describes a denied<br />connection. A firewall rule must specify either allowed or denied, not both. |  | MaxItems: 1024 <br />MinItems: 0 <br /> |
| `description` _string_ | Description is an optional description of this resource. Provide this field<br />when you create the resource. |  | MaxLength: 2000 <br />MinLength: 0 <br />Optional: \{\} <br /> |
| `destinationRanges` _string array_ | DestinationRanges is the list of IP addresses where traffic applies. An empty<br />list means all destinations. These ranges must be expressed in CIDR format.<br />Both IPv4 and IPv6 are supported. |  | MaxItems: 1024 <br />MinItems: 0 <br />items:MaxLength: 43 <br />items:MinLength: 1 <br /> |
| `direction` _[FirewallRuleDirection](#firewallruledirection)_ | Direction is the direction of traffic to which this firewall applies, either<br />`Ingress` or `Egress`. The default is `Ingress`. For `Egress` traffic, you<br />cannot specify the sourceTags fields.<br />Possible values:<br />  "Egress" - Indicates that firewall should apply to outgoing traffic.<br />  "Ingress" - Indicates that firewall should apply to incoming traffic. | Ingress | Enum: [Ingress Egress] <br />Optional: \{\} <br /> |
| `name` _string_ | Name is the name of the resource; provided by the client when the resource is<br />created. The name must be 1-63 characters long, and comply with RFC1035.<br />Specifically, the name must be 1-63 characters long and match the regular<br />expression `[a-z]([-a-z0-9]*[a-z0-9])?`. The first character must be a<br />lowercase letter, and all following characters (except for the last<br />character) must be a dash, lowercase letter, or digit. The last character<br />must be a lowercase letter or digit.<br />If the firewall does not begin with the cluster name, then the cluster name<br />will be prepended during the creation of the firewall rule.<br />When the name is not provided, the name is generated from the infrastructure<br />identifier of the cluster followed by a generated set of characters. The<br />generated name is derived from the rule, so it is stable across reconciles, and<br />is truncated so that it never exceeds 63 characters. |  | MaxLength: 63 <br />MinLength: 1 <br />Optional: \{\} <br />Pattern: `^[a-z]([-a-z0-9]*[a-z0-9])?$` <br /> |
| `priority` _integer_ | Priority is the priority for this rule. This is an integer between `1` and<br />`65535`, both inclusive. The default value is `1000`. Relative priorities<br />determine which rule takes effect if multiple rules apply. Lower values<br />indicate higher priority. For example, a rule with priority `1` has higher<br />precedence than a rule with priority `2`. DENY rules take precedence over<br />ALLOW rules if they have equal priority. Note that VPC networks have implied<br />rules with a priority of `65535`. To avoid conflicts with the implied rules,<br />use a priority number less than `65535`. | 1000 | Maximum: 65535 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `sourceRanges` _string array_ | SourceRanges: If source ranges are specified, the firewall rule applies only<br />to traffic that has a source IP address in these ranges. These ranges must<br />be expressed in CIDR format. One or both of sourceRanges and sourceTags may<br />be set. If both fields are set, the rule applies to traffic that has a<br />source IP address within sourceRanges OR a source IP from a resource with a<br />matching tag listed in the sourceTags field. The connection does not need to<br />match both fields for the rule to apply. Both IPv4 and IPv6 are supported. |  | MaxItems: 1024 <br />MinItems: 0 <br />items:MaxLength: 43 <br />items:MinLength: 1 <br /> |
| `sourceTags` _string array_ | SourceTags are the rules applies only to traffic with source IPs that<br />match the primary network interfaces of VM instances that have the tag and<br />are in the same VPC network. Source tags cannot be used to control traffic<br />to an instance's external IP address, it only applies to traffic between<br />instances in the same virtual network. Because tags are associated with<br />instances, not IP addresses. One or both of sourceRanges and sourceTags may be<br />set. If both fields are set, the firewall applies to traffic that has a source<br />IP address within sourceRanges OR a source IP from a resource with a matching<br />tag listed in the sourceTags field. The connection does not need to match both<br />fields for the firewall to apply. |  | MaxItems: 30 <br />MinItems: 0 <br />items:MaxLength: 63 <br />items:MinLength: 1 <br />items:Pattern: `^([a-z0-9]+-)*[a-z0-9]+$` <br /> |
| `targetTags` _string array_ | TargetTags is a list of tags that controls which instances the firewall rule<br />applies to. If targetTags are specified, then the firewall rule applies only<br />to instances in the VPC network that have one of those tags. If no<br />targetTags are specified, the firewall rule applies to all instances on the<br />specified network. |  | MaxItems: 70 <br />MinItems: 0 <br />items:MaxLength: 63 <br />items:MinLength: 1 <br />items:Pattern: `^([a-z0-9]+-)*[a-z0-9]+$` <br /> |


#### FirewallRuleDirection

_Underlying type:_ _string_

FirewallRuleDirection is a string enum type for the direction of a firewall rule.

_Validation:_
- Enum: [Ingress Egress]

_Appears in:_
- [FirewallRule](#firewallrule)

| Field | Description |
| --- | --- |
| `Ingress` | FirewallRuleDirectionIngress indicates that the firewall rule applies to incoming traffic.<br /> |
| `Egress` | FirewallRuleDirectionEgress indicates that the firewall rule applies to outgoing traffic.<br /> |


#### FirewallSpec



FirewallSpec contains configuration for the firewall.



_Appears in:_
- [NetworkSpec](#networkspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `defaultRulesManagement` _[RulesManagementPolicy](#rulesmanagementpolicy)_ | DefaultRulesManagement determines the management policy for the default firewall rules<br />created by the controller. DefaultRulesManagement has no effect on user specified firewall<br />rules. DefaultRulesManagement has no effect when a HostProject is specified, because the<br />controller never creates default firewall rules for a shared VPC network.<br />"Managed": The controller creates and manages the default firewall rules.<br />"Unmanaged": The controller does not create or modify the default firewall rules.<br />Changing DefaultRulesManagement from Managed to Unmanaged after the default rules have<br />been created deletes them: the rules the controller created are recorded in<br />status.network.firewallRules, and every recorded rule the spec no longer asks for is<br />deleted on the next reconcile.<br />Defaults to "Managed". | Managed | Enum: [Managed Unmanaged] <br />Optional: \{\} <br /> |
| `firewallRules` _[FirewallRule](#firewallrule) array_ | FirewallRules is a list of additional firewall rules to create. When a HostProject is<br />specified, the rules are created in the host project, which owns the shared network, so<br />the controller requires permission to manage firewall rules in that project. |  | MaxItems: 50 <br />Optional: \{\} <br /> |


#### GCPCluster



GCPCluster is the Schema for the gcpclusters API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPCluster` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPClusterSpec](#gcpclusterspec)_ |  |  |  |
| `status` _[GCPClusterStatus](#gcpclusterstatus)_ |  |  |  |


#### GCPClusterSpec



GCPClusterSpec defines the desired state of GCPCluster.



_Appears in:_
- [GCPCluster](#gcpcluster)
- [GCPClusterTemplateResource](#gcpclustertemplateresource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `project` _string_ | Project is the name of the project to deploy the cluster to. |  |  |
| `region` _string_ | The GCP Region the cluster lives in. |  |  |
| `controlPlaneEndpoint` _[APIEndpoint](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#apiendpoint-1)_ | ControlPlaneEndpoint represents the endpoint used to communicate with the control plane. |  | Optional: \{\} <br /> |
| `network` _[NetworkSpec](#networkspec)_ | NetworkSpec encapsulates all things related to GCP network. |  | Optional: \{\} <br /> |
| `failureDomains` _string array_ | FailureDomains is an optional field which is used to assign selected availability zones to a cluster<br />FailureDomains if empty, defaults to all the zones in the selected region and if specified would override<br />the default zones. |  | Optional: \{\} <br /> |
| `additionalLabels` _[Labels](#labels)_ | AdditionalLabels is an optional set of tags to add to GCP resources managed by the GCP provider, in addition to the<br />ones added by default. |  | Optional: \{\} <br /> |
| `resourceManagerTags` _[ResourceManagerTags](#resourcemanagertags)_ | ResourceManagerTags is an optional set of tags to apply to GCP resources managed<br />by the GCP provider. GCP supports a maximum of 50 tags per resource. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `credentialsRef` _[ObjectReference](#objectreference)_ | CredentialsRef is a reference to a Secret that contains the credentials to use for provisioning this cluster. If not<br />supplied then the credentials of the controller will be used.<br />When creating a new GCP client, the controller will try to extract the type<br />of credential from the JSON data, and it will request a client for the specific credential type. |  | Optional: \{\} <br /> |
| `loadBalancer` _[LoadBalancerSpec](#loadbalancerspec)_ | LoadBalancer contains configuration for one or more LoadBalancers. |  | Optional: \{\} <br /> |
| `serviceEndpoints` _[ServiceEndpoints](#serviceendpoints)_ | ServiceEndpoints contains the custom GCP Service Endpoint urls for each applicable service.<br />For instance, the user can specify a new endpoint for the compute service. |  | Optional: \{\} <br /> |


#### GCPClusterStatus



GCPClusterStatus defines the observed state of GCPCluster.



_Appears in:_
- [GCPCluster](#gcpcluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `failureDomains` _[FailureDomains](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#failuredomains)_ |  |  |  |
| `network` _[Network](#network)_ |  |  |  |
| `ready` _boolean_ | Ready denotes that the cluster infrastructure is ready. |  |  |
| `conditions` _[Conditions](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#conditions)_ | conditions defines current service state of the GCPCluster. |  | Optional: \{\} <br /> |
| `v1beta2` _[GCPClusterV1Beta2Status](#gcpclusterv1beta2status)_ | v1beta2 groups all the fields that will be added or modified in GCPCluster's status<br />with the v1beta2 version of the Cluster API contract. |  | Optional: \{\} <br /> |


#### GCPClusterTemplate



GCPClusterTemplate is the Schema for the gcpclustertemplates API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPClusterTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPClusterTemplateSpec](#gcpclustertemplatespec)_ |  |  |  |


#### GCPClusterTemplateResource



GCPClusterTemplateResource contains spec for GCPClusterSpec.



_Appears in:_
- [GCPClusterTemplateSpec](#gcpclustertemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadata` _[ObjectMeta](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#objectmeta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[GCPClusterSpec](#gcpclusterspec)_ |  |  |  |


#### GCPClusterTemplateSpec



GCPClusterTemplateSpec defines the desired state of GCPClusterTemplate.



_Appears in:_
- [GCPClusterTemplate](#gcpclustertemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[GCPClusterTemplateResource](#gcpclustertemplateresource)_ |  |  |  |


#### GCPClusterV1Beta2Status



GCPClusterV1Beta2Status groups the fields that will be added or modified in GCPCluster's status
with the v1beta2 version of the Cluster API contract.



_Appears in:_
- [GCPClusterStatus](#gcpclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | conditions represents the observations of a GCPCluster's current state.<br />Known condition types are Ready. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### GCPMachine



GCPMachine is the Schema for the gcpmachines API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPMachine` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPMachineSpec](#gcpmachinespec)_ |  |  |  |
| `status` _[GCPMachineStatus](#gcpmachinestatus)_ |  |  |  |


#### GCPMachinePool



GCPMachinePool is the Schema for the gcpmachinepools API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPMachinePool` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPMachinePoolSpec](#gcpmachinepoolspec)_ |  |  |  |
| `status` _[GCPMachinePoolStatus](#gcpmachinepoolstatus)_ |  |  |  |


#### GCPMachinePoolSpec



GCPMachinePoolSpec defines the desired state of GCPMachinePool.



_Appears in:_
- [GCPMachinePool](#gcpmachinepool)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `providerIDList` _string array_ | ProviderIDList are the identification IDs of machine instances provided by the provider.<br />This field must match the provider IDs as seen on the node objects corresponding to a machine pool's machine instances. |  | Optional: \{\} <br /> |
| `instanceType` _string_ | InstanceType is the type of instance to create. Example: n1.standard-2 |  |  |
| `subnet` _string_ | Subnet is a reference to the subnetwork to use for this instance. If not specified,<br />the first subnetwork retrieved from the Cluster Region and Network is picked. |  | Optional: \{\} <br /> |
| `aliasIPRanges` _[AliasIPRange](#aliasiprange) array_ | AliasIPRanges let you assign ranges of internal IP addresses as aliases to a VM's network interfaces. |  | Optional: \{\} <br /> |
| `imageFamily` _string_ | ImageFamily is the full reference to a valid image family to be used for this machine. |  | Optional: \{\} <br /> |
| `image` _string_ | Image is the full reference to a valid image to be used for this machine.<br />Takes precedence over ImageFamily. |  | Optional: \{\} <br /> |
| `additionalLabels` _[Labels](#labels)_ | AdditionalLabels is an optional set of tags to add to an instance, in addition to the ones added by default by the<br />GCP provider. If both the GCPCluster and the GCPMachinePool specify the same tag name with different values, the<br />GCPMachinePool's value takes precedence. |  | Optional: \{\} <br /> |
| `additionalMetadata` _[MetadataItem](#metadataitem) array_ | AdditionalMetadata is an optional set of metadata to add to an instance, in addition to the ones added by default by the<br />GCP provider. |  | Optional: \{\} <br /> |
| `publicIP` _boolean_ | PublicIP specifies whether the instance should get a public IP.<br />Set this to true if you don't have a NAT instances or Cloud Nat setup. |  | Optional: \{\} <br /> |
| `additionalNetworkTags` _string array_ | AdditionalNetworkTags is a list of network tags that should be applied to the<br />instance. These tags are set in addition to any network tags defined<br />at the cluster level or in the actuator. |  | Optional: \{\} <br /> |
| `resourceManagerTags` _[ResourceManagerTags](#resourcemanagertags)_ | ResourceManagerTags is an optional set of tags to apply to GCP resources managed<br />by the GCP provider. GCP supports a maximum of 50 tags per resource. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `rootDeviceSize` _integer_ | RootDeviceSize is the size of the root volume in GB.<br />Defaults to 30. |  | Optional: \{\} <br /> |
| `rootDeviceType` _[DiskType](#disktype)_ | RootDeviceType is the type of the root volume.<br />Supported types of root volumes:<br />1. "pd-standard" - Standard (HDD) persistent disk<br />2. "pd-ssd" - SSD persistent disk<br />3. "pd-balanced" - Balanced Persistent Disk<br />4. "hyperdisk-balanced" - Hyperdisk Balanced<br />Default is "pd-standard". |  | Optional: \{\} <br /> |
| `additionalDisks` _[AttachedDiskSpec](#attacheddiskspec) array_ | AdditionalDisks are optional non-boot attached disks. |  | Optional: \{\} <br /> |
| `serviceAccounts` _[ServiceAccount](#serviceaccount)_ | ServiceAccount specifies the service account email and which scopes to assign to the machine.<br />Defaults to: email: "default", scope: []\{compute.CloudPlatformScope\} |  | Optional: \{\} <br /> |
| `preemptible` _boolean_ | Preemptible defines if instance is preemptible |  | Optional: \{\} <br /> |
| `provisioningModel` _[ProvisioningModel](#provisioningmodel)_ | ProvisioningModel defines if instance is spot.<br />If set to "Standard" while preemptible is true, then the VM will be of type "Preemptible".<br />If "Spot", VM type is "Spot". When unspecified, defaults to "Standard". |  | Enum: [Standard Spot] <br />Optional: \{\} <br /> |
| `ipForwarding` _[IPForwarding](#ipforwarding)_ | IPForwarding Allows this instance to send and receive packets with non-matching destination or source IPs.<br />This is required if you plan to use this instance to forward routes. Defaults to enabled. | Enabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |
| `shieldedInstanceConfig` _[GCPShieldedInstanceConfig](#gcpshieldedinstanceconfig)_ | ShieldedInstanceConfig is the Shielded VM configuration for this machine |  | Optional: \{\} <br /> |
| `onHostMaintenance` _[HostMaintenancePolicy](#hostmaintenancepolicy)_ | OnHostMaintenance determines the behavior when a maintenance event occurs that might cause the instance to reboot.<br />If omitted, the platform chooses a default, which is subject to change over time, currently that default is "Migrate". |  | Enum: [Migrate Terminate] <br />Optional: \{\} <br /> |
| `confidentialCompute` _[ConfidentialComputePolicy](#confidentialcomputepolicy)_ | ConfidentialCompute Defines whether the instance should have confidential compute enabled or not, and the confidential computing technology of choice.<br />If Disabled, the machine will not be configured to be a confidential computing instance.<br />If Enabled, confidential computing will be configured and AMD Secure Encrypted Virtualization will be configured by default. That is subject to change over time. If using AMD Secure Encrypted Virtualization is vital, use AMDEncryptedVirtualization explicitly instead.<br />If AMDEncryptedVirtualization, it will configure AMD Secure Encrypted Virtualization (AMD SEV) as the confidential computing technology.<br />If AMDEncryptedVirtualizationNestedPaging, it will configure AMD Secure Encrypted Virtualization Secure Nested Paging (AMD SEV-SNP) as the confidential computing technology.<br />If IntelTrustedDomainExtensions, it will configure Intel TDX as the confidential computing technology.<br />If enabled (any value other than Disabled) OnHostMaintenance is required to be set to "Terminate".<br />If omitted, the platform chooses a default, which is subject to change over time, currently that default is false. |  | Enum: [Enabled Disabled AMDEncryptedVirtualization AMDEncryptedVirtualizationNestedPaging IntelTrustedDomainExtensions] <br />Optional: \{\} <br /> |
| `rootDiskEncryptionKey` _[CustomerEncryptionKey](#customerencryptionkey)_ | RootDiskEncryptionKey defines the KMS key to be used to encrypt the root disk. |  | Optional: \{\} <br /> |
| `guestAccelerators` _[Accelerator](#accelerator) array_ | GuestAccelerators is a list of the type and count of accelerator cards<br />attached to the instance. |  | Optional: \{\} <br /> |


#### GCPMachinePoolStatus



GCPMachinePoolStatus defines the observed state of GCPMachinePool.



_Appears in:_
- [GCPMachinePool](#gcpmachinepool)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ready` _boolean_ | Ready is true when the provider resource is ready. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | Replicas is the most recently observed number of replicas |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | Conditions defines current service state of the GCPMachinePool. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### GCPMachineSpec



GCPMachineSpec defines the desired state of GCPMachine.



_Appears in:_
- [GCPMachine](#gcpmachine)
- [GCPMachineTemplateResource](#gcpmachinetemplateresource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `instanceType` _string_ | InstanceType is the type of instance to create. Example: n1.standard-2 |  |  |
| `resourcePolicies` _string array_ | ResourcePolicies are full or partial URLs of existing regional resource policies<br />to attach when creating the instance. For example:<br />projects/my-project/regions/us-central1/resourcePolicies/my-placement-policy.<br />Policies must be in the same region as the instance. CAPG does not create or<br />delete these policies. Changing this field requires replacing the machine. |  | Optional: \{\} <br /> |
| `subnet` _string_ | Subnet is a reference to the subnetwork to use for this instance. If not specified,<br />the first subnetwork retrieved from the Cluster Region and Network is picked. |  | Optional: \{\} <br /> |
| `aliasIPRanges` _[AliasIPRange](#aliasiprange) array_ | AliasIPRanges let you assign ranges of internal IP addresses as aliases to a VM's network interfaces. |  | Optional: \{\} <br /> |
| `providerID` _string_ | ProviderID is the unique identifier as specified by the cloud provider. |  | Optional: \{\} <br /> |
| `imageFamily` _string_ | ImageFamily is the full reference to a valid image family to be used for this machine. |  | Optional: \{\} <br /> |
| `image` _string_ | Image is the full reference to a valid image to be used for this machine.<br />Takes precedence over ImageFamily. |  | Optional: \{\} <br /> |
| `additionalLabels` _[Labels](#labels)_ | AdditionalLabels is an optional set of tags to add to an instance, in addition to the ones added by default by the<br />GCP provider. If both the GCPCluster and the GCPMachine specify the same tag name with different values, the<br />GCPMachine's value takes precedence. |  | Optional: \{\} <br /> |
| `additionalMetadata` _[MetadataItem](#metadataitem) array_ | AdditionalMetadata is an optional set of metadata to add to an instance, in addition to the ones added by default by the<br />GCP provider. |  | Optional: \{\} <br /> |
| `publicIP` _boolean_ | PublicIP specifies whether the instance should get a public IP.<br />Set this to true if you don't have a NAT instances or Cloud Nat setup. |  | Optional: \{\} <br /> |
| `additionalNetworkTags` _string array_ | AdditionalNetworkTags is a list of network tags that should be applied to the<br />instance. These tags are set in addition to any network tags defined<br />at the cluster level or in the actuator. |  | Optional: \{\} <br /> |
| `resourceManagerTags` _[ResourceManagerTags](#resourcemanagertags)_ | ResourceManagerTags is an optional set of tags to apply to GCP resources managed<br />by the GCP provider. GCP supports a maximum of 50 tags per resource. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `rootDeviceSize` _integer_ | RootDeviceSize is the size of the root volume in GB.<br />Defaults to 30. |  | Optional: \{\} <br /> |
| `rootDeviceType` _[DiskType](#disktype)_ | RootDeviceType is the type of the root volume.<br />Supported types of root volumes:<br />1. "pd-standard" - Standard (HDD) persistent disk<br />2. "pd-ssd" - SSD persistent disk<br />3. "pd-balanced" - Balanced Persistent Disk<br />4. "hyperdisk-balanced" - Hyperdisk Balanced<br />Default is "pd-standard". |  | Optional: \{\} <br /> |
| `additionalDisks` _[AttachedDiskSpec](#attacheddiskspec) array_ | AdditionalDisks are optional non-boot attached disks. |  | Optional: \{\} <br /> |
| `serviceAccounts` _[ServiceAccount](#serviceaccount)_ | ServiceAccount specifies the service account email and which scopes to assign to the machine.<br />Defaults to: email: "default", scope: []\{compute.CloudPlatformScope\} |  | Optional: \{\} <br /> |
| `preemptible` _boolean_ | Preemptible defines if instance is preemptible |  | Optional: \{\} <br /> |
| `provisioningModel` _[ProvisioningModel](#provisioningmodel)_ | ProvisioningModel defines if instance is spot.<br />If set to "Standard" while preemptible is true, then the VM will be of type "Preemptible".<br />If "Spot", VM type is "Spot". When unspecified, defaults to "Standard". |  | Enum: [Standard Spot] <br />Optional: \{\} <br /> |
| `ipForwarding` _[IPForwarding](#ipforwarding)_ | IPForwarding Allows this instance to send and receive packets with non-matching destination or source IPs.<br />This is required if you plan to use this instance to forward routes. Defaults to enabled. | Enabled | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |
| `shieldedInstanceConfig` _[GCPShieldedInstanceConfig](#gcpshieldedinstanceconfig)_ | ShieldedInstanceConfig is the Shielded VM configuration for this machine |  | Optional: \{\} <br /> |
| `onHostMaintenance` _[HostMaintenancePolicy](#hostmaintenancepolicy)_ | OnHostMaintenance determines the behavior when a maintenance event occurs that might cause the instance to reboot.<br />If omitted, the platform chooses a default, which is subject to change over time, currently that default is "Migrate". |  | Enum: [Migrate Terminate] <br />Optional: \{\} <br /> |
| `confidentialCompute` _[ConfidentialComputePolicy](#confidentialcomputepolicy)_ | ConfidentialCompute Defines whether the instance should have confidential compute enabled or not, and the confidential computing technology of choice.<br />If Disabled, the machine will not be configured to be a confidential computing instance.<br />If Enabled, confidential computing will be configured and AMD Secure Encrypted Virtualization will be configured by default. That is subject to change over time. If using AMD Secure Encrypted Virtualization is vital, use AMDEncryptedVirtualization explicitly instead.<br />If AMDEncryptedVirtualization, it will configure AMD Secure Encrypted Virtualization (AMD SEV) as the confidential computing technology.<br />If AMDEncryptedVirtualizationNestedPaging, it will configure AMD Secure Encrypted Virtualization Secure Nested Paging (AMD SEV-SNP) as the confidential computing technology.<br />If IntelTrustedDomainExtensions, it will configure Intel TDX as the confidential computing technology.<br />If enabled (any value other than Disabled) OnHostMaintenance is required to be set to "Terminate".<br />If omitted, the platform chooses a default, which is subject to change over time, currently that default is false. |  | Enum: [Enabled Disabled AMDEncryptedVirtualization AMDEncryptedVirtualizationNestedPaging IntelTrustedDomainExtensions] <br />Optional: \{\} <br /> |
| `rootDiskEncryptionKey` _[CustomerEncryptionKey](#customerencryptionkey)_ | RootDiskEncryptionKey defines the KMS key to be used to encrypt the root disk. |  | Optional: \{\} <br /> |
| `guestAccelerators` _[Accelerator](#accelerator) array_ | GuestAccelerators is a list of the type and count of accelerator cards<br />attached to the instance. |  | Optional: \{\} <br /> |


#### GCPMachineStatus



GCPMachineStatus defines the observed state of GCPMachine.



_Appears in:_
- [GCPMachine](#gcpmachine)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ready` _boolean_ | Ready is true when the provider resource is ready. |  | Optional: \{\} <br /> |
| `addresses` _[NodeAddress](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#nodeaddress-v1-core) array_ | Addresses contains the GCP instance associated addresses. |  |  |
| `instanceState` _[InstanceStatus](#instancestatus)_ | InstanceStatus is the status of the GCP instance for this machine. |  | Optional: \{\} <br /> |
| `failureReason` _string_ | FailureReason will be set in the event that there is a terminal problem<br />reconciling the Machine and will contain a succinct value suitable<br />for machine interpretation.<br />This field should not be set for transitive errors that a controller<br />faces that are expected to be fixed automatically over<br />time (like service outages), but instead indicate that something is<br />fundamentally wrong with the Machine's spec or the configuration of<br />the controller, and that manual intervention is required. Examples<br />of terminal errors would be invalid combinations of settings in the<br />spec, values that are unsupported by the controller, or the<br />responsible controller itself being critically misconfigured.<br />Any transient errors that occur during the reconciliation of Machines<br />can be added as events to the Machine object and/or logged in the<br />controller's output. |  | Optional: \{\} <br /> |
| `failureMessage` _string_ | FailureMessage will be set in the event that there is a terminal problem<br />reconciling the Machine and will contain a more verbose string suitable<br />for logging and human consumption.<br />This field should not be set for transitive errors that a controller<br />faces that are expected to be fixed automatically over<br />time (like service outages), but instead indicate that something is<br />fundamentally wrong with the Machine's spec or the configuration of<br />the controller, and that manual intervention is required. Examples<br />of terminal errors would be invalid combinations of settings in the<br />spec, values that are unsupported by the controller, or the<br />responsible controller itself being critically misconfigured.<br />Any transient errors that occur during the reconciliation of Machines<br />can be added as events to the Machine object and/or logged in the<br />controller's output. |  | Optional: \{\} <br /> |
| `conditions` _[Conditions](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#conditions)_ | conditions defines current service state of the GCPMachine. |  | Optional: \{\} <br /> |
| `v1beta2` _[GCPMachineV1Beta2Status](#gcpmachinev1beta2status)_ | v1beta2 groups all the fields that will be added or modified in GCPMachine's status<br />with the v1beta2 version of the Cluster API contract. |  | Optional: \{\} <br /> |


#### GCPMachineTemplate



GCPMachineTemplate is the Schema for the gcpmachinetemplates API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPMachineTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPMachineTemplateSpec](#gcpmachinetemplatespec)_ |  |  |  |
| `status` _[GCPMachineTemplateStatus](#gcpmachinetemplatestatus)_ |  |  |  |


#### GCPMachineTemplateResource



GCPMachineTemplateResource describes the data needed to create am GCPMachine from a template.



_Appears in:_
- [GCPMachineTemplateSpec](#gcpmachinetemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `metadata` _[ObjectMeta](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#objectmeta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[GCPMachineSpec](#gcpmachinespec)_ | Spec is the specification of the desired behavior of the machine. |  |  |


#### GCPMachineTemplateSpec



GCPMachineTemplateSpec defines the desired state of GCPMachineTemplate.



_Appears in:_
- [GCPMachineTemplate](#gcpmachinetemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[GCPMachineTemplateResource](#gcpmachinetemplateresource)_ |  |  |  |


#### GCPMachineTemplateStatus



GCPMachineTemplateStatus defines the observed state of a GCPMachineTemplate.



_Appears in:_
- [GCPMachineTemplate](#gcpmachinetemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodeInfo` _[NodeInfo](#nodeinfo)_ | NodeInfo defines the node architecture and operating system.<br />This value is used for autoscaling-from-zero operations as defined in:<br />https://github.com/kubernetes-sigs/cluster-api/blob/main/docs/proposals/20210310-opt-in-autoscaling-from-zero.md |  | Optional: \{\} <br /> |


#### GCPMachineV1Beta2Status



GCPMachineV1Beta2Status groups the fields that will be added or modified in GCPMachine's status
with the v1beta2 version of the Cluster API contract.



_Appears in:_
- [GCPMachineStatus](#gcpmachinestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | conditions represents the observations of a GCPMachine's current state.<br />Known condition types are Ready. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### GCPManagedCluster



GCPManagedCluster is the Schema for the gcpmanagedclusters API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPManagedCluster` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPManagedClusterSpec](#gcpmanagedclusterspec)_ |  |  |  |
| `status` _[GCPManagedClusterStatus](#gcpmanagedclusterstatus)_ |  |  |  |


#### GCPManagedClusterSpec



GCPManagedClusterSpec defines the desired state of GCPManagedCluster.



_Appears in:_
- [GCPManagedCluster](#gcpmanagedcluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `project` _string_ | Project is the name of the project to deploy the cluster to. |  |  |
| `region` _string_ | The GCP Region the cluster lives in. |  |  |
| `controlPlaneEndpoint` _[APIEndpoint](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#apiendpoint-1)_ | ControlPlaneEndpoint represents the endpoint used to communicate with the control plane. |  | Optional: \{\} <br /> |
| `network` _[NetworkSpec](#networkspec)_ | NetworkSpec encapsulates all things related to the GCP network. |  | Optional: \{\} <br /> |
| `additionalLabels` _[Labels](#labels)_ | AdditionalLabels is an optional set of tags to add to GCP resources managed by the GCP provider, in addition to the<br />ones added by default. |  | Optional: \{\} <br /> |
| `resourceManagerTags` _[ResourceManagerTags](#resourcemanagertags)_ | ResourceManagerTags is an optional set of tags to apply to GCP resources managed<br />by the GCP provider. GCP supports a maximum of 50 tags per resource. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `credentialsRef` _[ObjectReference](#objectreference)_ | CredentialsRef is a reference to a Secret that contains the credentials to use for provisioning this cluster. If not<br />supplied then the credentials of the controller will be used. |  | Optional: \{\} <br /> |
| `loadBalancer` _[LoadBalancerSpec](#loadbalancerspec)_ | LoadBalancerSpec contains configuration for one or more LoadBalancers. |  | Optional: \{\} <br /> |
| `serviceEndpoints` _[ServiceEndpoints](#serviceendpoints)_ | ServiceEndpoints contains the custom GCP Service Endpoint urls for each applicable service.<br />For instance, the user can specify a new endpoint for the compute service. |  | Optional: \{\} <br /> |


#### GCPManagedClusterStatus



GCPManagedClusterStatus defines the observed state of GCPManagedCluster.



_Appears in:_
- [GCPManagedCluster](#gcpmanagedcluster)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `failureDomains` _[FailureDomains](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#failuredomains)_ |  |  | Optional: \{\} <br /> |
| `network` _[Network](#network)_ |  |  |  |
| `ready` _boolean_ |  |  |  |
| `conditions` _[Conditions](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#conditions)_ | conditions specifies the conditions for the managed cluster |  | Optional: \{\} <br /> |
| `v1beta2` _[GCPManagedClusterV1Beta2Status](#gcpmanagedclusterv1beta2status)_ | v1beta2 groups all the fields that will be added or modified in GCPManagedCluster's status with the v1beta2 contract. |  | Optional: \{\} <br /> |


#### GCPManagedClusterTemplate



GCPManagedClusterTemplate is the Schema for the GCPManagedClusterTemplates API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPManagedClusterTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPManagedClusterTemplateSpec](#gcpmanagedclustertemplatespec)_ |  |  |  |


#### GCPManagedClusterTemplateResource



GCPManagedClusterTemplateResource describes the data needed to create an GCPManagedCluster from a template.



_Appears in:_
- [GCPManagedClusterTemplateSpec](#gcpmanagedclustertemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `spec` _[GCPManagedClusterTemplateResourceSpec](#gcpmanagedclustertemplateresourcespec)_ |  |  |  |


#### GCPManagedClusterTemplateResourceSpec



GCPManagedClusterTemplateResourceSpec specifies an GCP managed cluster template resource.



_Appears in:_
- [GCPManagedClusterTemplateResource](#gcpmanagedclustertemplateresource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `project` _string_ | Project is the name of the project to deploy the cluster to. |  |  |
| `region` _string_ | The GCP Region the cluster lives in. |  |  |
| `controlPlaneEndpoint` _[APIEndpoint](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#apiendpoint-1)_ | ControlPlaneEndpoint represents the endpoint used to communicate with the control plane. |  | Optional: \{\} <br /> |
| `network` _[NetworkSpec](#networkspec)_ | NetworkSpec encapsulates all things related to the GCP network. |  | Optional: \{\} <br /> |
| `additionalLabels` _[Labels](#labels)_ | AdditionalLabels is an optional set of tags to add to GCP resources managed by the GCP provider, in addition to the<br />ones added by default. |  | Optional: \{\} <br /> |
| `resourceManagerTags` _[ResourceManagerTags](#resourcemanagertags)_ | ResourceManagerTags is an optional set of tags to apply to GCP resources managed<br />by the GCP provider. GCP supports a maximum of 50 tags per resource. |  | MaxItems: 50 <br />Optional: \{\} <br /> |
| `credentialsRef` _[ObjectReference](#objectreference)_ | CredentialsRef is a reference to a Secret that contains the credentials to use for provisioning this cluster. If not<br />supplied then the credentials of the controller will be used. |  | Optional: \{\} <br /> |
| `loadBalancer` _[LoadBalancerSpec](#loadbalancerspec)_ | LoadBalancerSpec contains configuration for one or more LoadBalancers. |  | Optional: \{\} <br /> |
| `serviceEndpoints` _[ServiceEndpoints](#serviceendpoints)_ | ServiceEndpoints contains the custom GCP Service Endpoint urls for each applicable service.<br />For instance, the user can specify a new endpoint for the compute service. |  | Optional: \{\} <br /> |


#### GCPManagedClusterTemplateSpec



GCPManagedClusterTemplateSpec defines the desired state of GCPManagedClusterTemplate.



_Appears in:_
- [GCPManagedClusterTemplate](#gcpmanagedclustertemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[GCPManagedClusterTemplateResource](#gcpmanagedclustertemplateresource)_ |  |  |  |


#### GCPManagedClusterV1Beta2Status



GCPManagedClusterV1Beta2Status groups the v1beta2 fields of GCPManagedClusterStatus.



_Appears in:_
- [GCPManagedClusterStatus](#gcpmanagedclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | conditions represents the observations of a GCPManagedCluster's current state. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### GCPManagedControlPlane



GCPManagedControlPlane is the Schema for the gcpmanagedcontrolplanes API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPManagedControlPlane` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)_ |  |  |  |
| `status` _[GCPManagedControlPlaneStatus](#gcpmanagedcontrolplanestatus)_ |  |  |  |


#### GCPManagedControlPlaneClassSpec



GCPManagedControlPlaneClassSpec defines the GCPManagedControlPlane properties that may be shared across several gcp managed control planes.



_Appears in:_
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `machineTemplate` _[GCPManagedControlPlaneTemplateMachineTemplate](#gcpmanagedcontrolplanetemplatemachinetemplate)_ | MachineTemplate contains information about how machines<br />should be shaped when creating or updating a control plane.<br />For the GCPManagedControlPlaneTemplate, this field is used<br />only to fulfill the CAPI contract. |  | Optional: \{\} <br /> |
| `clusterName` _string_ | ClusterName allows you to specify the name of the GKE cluster.<br />If you don't specify a name then a default name will be created<br />based on the namespace and name of the managed control plane. |  | Optional: \{\} <br /> |
| `clusterNetwork` _[ClusterNetwork](#clusternetwork)_ | ClusterNetwork define the cluster network. |  | Optional: \{\} <br /> |
| `clusterSecurity` _[ClusterSecurity](#clustersecurity)_ | ClusterSecurity defines the cluster security. |  | Optional: \{\} <br /> |
| `project` _string_ | Project is the name of the project to deploy the cluster to. |  |  |
| `location` _string_ | Location represents the location (region or zone) in which the GKE cluster<br />will be created. |  |  |
| `enableAutopilot` _boolean_ | EnableAutopilot indicates whether to enable autopilot for this GKE cluster. |  | Optional: \{\} <br /> |
| `enableIdentityService` _boolean_ | EnableIdentityService indicates whether to enable Identity Service component for this GKE cluster. |  | Optional: \{\} <br /> |
| `releaseChannel` _[ReleaseChannel](#releasechannel)_ | ReleaseChannel represents the release channel of the GKE cluster. |  | Enum: [rapid regular stable extended] <br />Optional: \{\} <br /> |
| `binaryAuthorization` _[BinaryAuthorization](#binaryauthorization)_ | BinaryAuthorization represents the mode of operation of Binary Authorization for the GKE cluster.<br />This feature is disabled if this field is not specified. |  | Enum: [disabled project_singleton_policy_enforce] <br />Optional: \{\} <br /> |
| `master_authorized_networks_config` _[MasterAuthorizedNetworksConfig](#masterauthorizednetworksconfig)_ | MasterAuthorizedNetworksConfig represents configuration options for master authorized networks feature of the GKE cluster.<br />This feature is disabled if this field is not specified. |  | Optional: \{\} <br /> |
| `loggingService` _[LoggingService](#loggingservice)_ | LoggingService represents configuration of logging service feature of the GKE cluster.<br />Possible values: none, logging.googleapis.com/kubernetes (default).<br />Value is ignored when enableAutopilot = true. |  | Optional: \{\} <br /> |
| `monitoringService` _[MonitoringService](#monitoringservice)_ | MonitoringService represents configuration of monitoring service feature of the GKE cluster.<br />Possible values: none, monitoring.googleapis.com/kubernetes (default).<br />Value is ignored when enableAutopilot = true. |  | Optional: \{\} <br /> |
| `monitoringConfig` _[MonitoringConfig](#monitoringconfig)_ | MonitoringConfig represents configuration of the monitoring feature of the GKE cluster. |  | Optional: \{\} <br /> |
| `secretManagerConfig` _[SecretManagerConfig](#secretmanagerconfig)_ | SecretManagerConfig configures the GKE Secret Manager add-on, which<br />lets workloads mount secrets from Google Secret Manager via a CSI<br />driver. This feature is left alone if this field is not set and disabled<br />only if `enabled: false` is set. |  | Optional: \{\} <br /> |
| `secretSyncConfig` _[SecretSyncConfig](#secretsyncconfig)_ | SecretSyncConfig configures the GKE Secret Manager sync feature, which<br />synchronizes secrets from Google Secret Manager into native<br />Kubernetes Secrets. This feature is left alone if this field is not set and disabled<br />only if `enabled: false` is set. |  | Optional: \{\} <br /> |
| `maintenancePolicy` _[MaintenancePolicy](#maintenancepolicy)_ | MaintenancePolicy represents configuration options for the GKE cluster maintenance policy. |  | Optional: \{\} <br /> |


#### GCPManagedControlPlaneSpec



GCPManagedControlPlaneSpec defines the desired state of GCPManagedControlPlane.



_Appears in:_
- [GCPManagedControlPlane](#gcpmanagedcontrolplane)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `machineTemplate` _[GCPManagedControlPlaneTemplateMachineTemplate](#gcpmanagedcontrolplanetemplatemachinetemplate)_ | MachineTemplate contains information about how machines<br />should be shaped when creating or updating a control plane.<br />For the GCPManagedControlPlaneTemplate, this field is used<br />only to fulfill the CAPI contract. |  | Optional: \{\} <br /> |
| `clusterName` _string_ | ClusterName allows you to specify the name of the GKE cluster.<br />If you don't specify a name then a default name will be created<br />based on the namespace and name of the managed control plane. |  | Optional: \{\} <br /> |
| `clusterNetwork` _[ClusterNetwork](#clusternetwork)_ | ClusterNetwork define the cluster network. |  | Optional: \{\} <br /> |
| `clusterSecurity` _[ClusterSecurity](#clustersecurity)_ | ClusterSecurity defines the cluster security. |  | Optional: \{\} <br /> |
| `project` _string_ | Project is the name of the project to deploy the cluster to. |  |  |
| `location` _string_ | Location represents the location (region or zone) in which the GKE cluster<br />will be created. |  |  |
| `enableAutopilot` _boolean_ | EnableAutopilot indicates whether to enable autopilot for this GKE cluster. |  | Optional: \{\} <br /> |
| `enableIdentityService` _boolean_ | EnableIdentityService indicates whether to enable Identity Service component for this GKE cluster. |  | Optional: \{\} <br /> |
| `releaseChannel` _[ReleaseChannel](#releasechannel)_ | ReleaseChannel represents the release channel of the GKE cluster. |  | Enum: [rapid regular stable extended] <br />Optional: \{\} <br /> |
| `binaryAuthorization` _[BinaryAuthorization](#binaryauthorization)_ | BinaryAuthorization represents the mode of operation of Binary Authorization for the GKE cluster.<br />This feature is disabled if this field is not specified. |  | Enum: [disabled project_singleton_policy_enforce] <br />Optional: \{\} <br /> |
| `master_authorized_networks_config` _[MasterAuthorizedNetworksConfig](#masterauthorizednetworksconfig)_ | MasterAuthorizedNetworksConfig represents configuration options for master authorized networks feature of the GKE cluster.<br />This feature is disabled if this field is not specified. |  | Optional: \{\} <br /> |
| `loggingService` _[LoggingService](#loggingservice)_ | LoggingService represents configuration of logging service feature of the GKE cluster.<br />Possible values: none, logging.googleapis.com/kubernetes (default).<br />Value is ignored when enableAutopilot = true. |  | Optional: \{\} <br /> |
| `monitoringService` _[MonitoringService](#monitoringservice)_ | MonitoringService represents configuration of monitoring service feature of the GKE cluster.<br />Possible values: none, monitoring.googleapis.com/kubernetes (default).<br />Value is ignored when enableAutopilot = true. |  | Optional: \{\} <br /> |
| `monitoringConfig` _[MonitoringConfig](#monitoringconfig)_ | MonitoringConfig represents configuration of the monitoring feature of the GKE cluster. |  | Optional: \{\} <br /> |
| `secretManagerConfig` _[SecretManagerConfig](#secretmanagerconfig)_ | SecretManagerConfig configures the GKE Secret Manager add-on, which<br />lets workloads mount secrets from Google Secret Manager via a CSI<br />driver. This feature is left alone if this field is not set and disabled<br />only if `enabled: false` is set. |  | Optional: \{\} <br /> |
| `secretSyncConfig` _[SecretSyncConfig](#secretsyncconfig)_ | SecretSyncConfig configures the GKE Secret Manager sync feature, which<br />synchronizes secrets from Google Secret Manager into native<br />Kubernetes Secrets. This feature is left alone if this field is not set and disabled<br />only if `enabled: false` is set. |  | Optional: \{\} <br /> |
| `maintenancePolicy` _[MaintenancePolicy](#maintenancepolicy)_ | MaintenancePolicy represents configuration options for the GKE cluster maintenance policy. |  | Optional: \{\} <br /> |
| `description` _string_ | Description describe the cluster. |  | Optional: \{\} <br /> |
| `controlPlaneVersion` _string_ | ControlPlaneVersion represents the control plane version of the GKE cluster.<br />If not specified, the default version currently supported by GKE will be<br />used.<br />Deprecated: This field will soon be removed and you are expected to use Version instead. |  | Optional: \{\} <br /> |
| `version` _string_ | Version represents the control plane version of the GKE cluster.<br />If not specified, the default version currently supported by GKE will be<br />used. |  | Optional: \{\} <br /> |
| `endpoint` _[APIEndpoint](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#apiendpoint-1)_ | Endpoint represents the endpoint used to communicate with the control plane. |  | Optional: \{\} <br /> |


#### GCPManagedControlPlaneStatus



GCPManagedControlPlaneStatus defines the observed state of GCPManagedControlPlane.



_Appears in:_
- [GCPManagedControlPlane](#gcpmanagedcontrolplane)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ready` _boolean_ | Ready denotes that the GCPManagedControlPlane API Server is ready to<br />receive requests. | false |  |
| `initialized` _boolean_ | Initialized is true when the control plane is available for initial contact.<br />This may occur before the control plane is fully ready. |  | Optional: \{\} <br /> |
| `conditions` _[Conditions](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#conditions)_ | Conditions specifies the conditions for the managed control plane |  | Optional: \{\} <br /> |
| `currentVersion` _string_ | CurrentVersion shows the current version of the GKE control plane.<br />Deprecated: This field will soon be removed and you are expected to use Version instead. |  | Optional: \{\} <br /> |
| `version` _string_ | Version represents the version of the GKE control plane. |  | Optional: \{\} <br /> |
| `v1beta2` _[GCPManagedControlPlaneV1Beta2Status](#gcpmanagedcontrolplanev1beta2status)_ | v1beta2 groups all the fields that will be added or modified in GCPManagedControlPlane's status with the v1beta2 contract. |  | Optional: \{\} <br /> |


#### GCPManagedControlPlaneTemplate



GCPManagedControlPlaneTemplate is the Schema for the GCPManagedControlPlaneTemplates API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPManagedControlPlaneTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPManagedControlPlaneTemplateSpec](#gcpmanagedcontrolplanetemplatespec)_ |  |  |  |


#### GCPManagedControlPlaneTemplateMachineTemplate



GCPManagedControlPlaneTemplateMachineTemplate is only used to fulfill the CAPI contract which expects a
MachineTemplate field for any controlplane ref in a topology.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)



#### GCPManagedControlPlaneTemplateResource



GCPManagedControlPlaneTemplateResource describes the data needed to create an GCPManagedCluster from a template.



_Appears in:_
- [GCPManagedControlPlaneTemplateSpec](#gcpmanagedcontrolplanetemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `spec` _[GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)_ |  |  |  |


#### GCPManagedControlPlaneTemplateResourceSpec



GCPManagedControlPlaneTemplateResourceSpec specifies an GCP managed control plane template resource.



_Appears in:_
- [GCPManagedControlPlaneTemplateResource](#gcpmanagedcontrolplanetemplateresource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `machineTemplate` _[GCPManagedControlPlaneTemplateMachineTemplate](#gcpmanagedcontrolplanetemplatemachinetemplate)_ | MachineTemplate contains information about how machines<br />should be shaped when creating or updating a control plane.<br />For the GCPManagedControlPlaneTemplate, this field is used<br />only to fulfill the CAPI contract. |  | Optional: \{\} <br /> |
| `clusterName` _string_ | ClusterName allows you to specify the name of the GKE cluster.<br />If you don't specify a name then a default name will be created<br />based on the namespace and name of the managed control plane. |  | Optional: \{\} <br /> |
| `clusterNetwork` _[ClusterNetwork](#clusternetwork)_ | ClusterNetwork define the cluster network. |  | Optional: \{\} <br /> |
| `clusterSecurity` _[ClusterSecurity](#clustersecurity)_ | ClusterSecurity defines the cluster security. |  | Optional: \{\} <br /> |
| `project` _string_ | Project is the name of the project to deploy the cluster to. |  |  |
| `location` _string_ | Location represents the location (region or zone) in which the GKE cluster<br />will be created. |  |  |
| `enableAutopilot` _boolean_ | EnableAutopilot indicates whether to enable autopilot for this GKE cluster. |  | Optional: \{\} <br /> |
| `enableIdentityService` _boolean_ | EnableIdentityService indicates whether to enable Identity Service component for this GKE cluster. |  | Optional: \{\} <br /> |
| `releaseChannel` _[ReleaseChannel](#releasechannel)_ | ReleaseChannel represents the release channel of the GKE cluster. |  | Enum: [rapid regular stable extended] <br />Optional: \{\} <br /> |
| `binaryAuthorization` _[BinaryAuthorization](#binaryauthorization)_ | BinaryAuthorization represents the mode of operation of Binary Authorization for the GKE cluster.<br />This feature is disabled if this field is not specified. |  | Enum: [disabled project_singleton_policy_enforce] <br />Optional: \{\} <br /> |
| `master_authorized_networks_config` _[MasterAuthorizedNetworksConfig](#masterauthorizednetworksconfig)_ | MasterAuthorizedNetworksConfig represents configuration options for master authorized networks feature of the GKE cluster.<br />This feature is disabled if this field is not specified. |  | Optional: \{\} <br /> |
| `loggingService` _[LoggingService](#loggingservice)_ | LoggingService represents configuration of logging service feature of the GKE cluster.<br />Possible values: none, logging.googleapis.com/kubernetes (default).<br />Value is ignored when enableAutopilot = true. |  | Optional: \{\} <br /> |
| `monitoringService` _[MonitoringService](#monitoringservice)_ | MonitoringService represents configuration of monitoring service feature of the GKE cluster.<br />Possible values: none, monitoring.googleapis.com/kubernetes (default).<br />Value is ignored when enableAutopilot = true. |  | Optional: \{\} <br /> |
| `monitoringConfig` _[MonitoringConfig](#monitoringconfig)_ | MonitoringConfig represents configuration of the monitoring feature of the GKE cluster. |  | Optional: \{\} <br /> |
| `secretManagerConfig` _[SecretManagerConfig](#secretmanagerconfig)_ | SecretManagerConfig configures the GKE Secret Manager add-on, which<br />lets workloads mount secrets from Google Secret Manager via a CSI<br />driver. This feature is left alone if this field is not set and disabled<br />only if `enabled: false` is set. |  | Optional: \{\} <br /> |
| `secretSyncConfig` _[SecretSyncConfig](#secretsyncconfig)_ | SecretSyncConfig configures the GKE Secret Manager sync feature, which<br />synchronizes secrets from Google Secret Manager into native<br />Kubernetes Secrets. This feature is left alone if this field is not set and disabled<br />only if `enabled: false` is set. |  | Optional: \{\} <br /> |
| `maintenancePolicy` _[MaintenancePolicy](#maintenancepolicy)_ | MaintenancePolicy represents configuration options for the GKE cluster maintenance policy. |  | Optional: \{\} <br /> |


#### GCPManagedControlPlaneTemplateSpec



GCPManagedControlPlaneTemplateSpec defines the desired state of GCPManagedControlPlaneTemplate.



_Appears in:_
- [GCPManagedControlPlaneTemplate](#gcpmanagedcontrolplanetemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[GCPManagedControlPlaneTemplateResource](#gcpmanagedcontrolplanetemplateresource)_ |  |  |  |


#### GCPManagedControlPlaneV1Beta2Status



GCPManagedControlPlaneV1Beta2Status groups the v1beta2 fields of GCPManagedControlPlaneStatus.



_Appears in:_
- [GCPManagedControlPlaneStatus](#gcpmanagedcontrolplanestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | conditions represents the observations of a GCPManagedControlPlane's current state. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### GCPManagedMachinePool



GCPManagedMachinePool is the Schema for the gcpmanagedmachinepools API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPManagedMachinePool` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)_ |  |  |  |
| `status` _[GCPManagedMachinePoolStatus](#gcpmanagedmachinepoolstatus)_ |  |  |  |


#### GCPManagedMachinePoolClassSpec



GCPManagedMachinePoolClassSpec defines the GCPManagedMachinePool properties that may be shared across several GCP managed machinepools.



_Appears in:_
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodePoolName` _string_ | NodePoolName specifies the name of the GKE node pool corresponding to this MachinePool. If you don't specify a name<br />then a default name will be created based on the namespace and name of the managed machine pool. |  | Optional: \{\} <br /> |
| `machineType` _string_ | MachineType is the name of a Google Compute Engine [machine<br />type](https://cloud.google.com/compute/docs/machine-types).<br />If unspecified, the default machine type is `e2-medium`.<br />Deprecated: MachineType duplicates InstanceType (both configure the same<br />underlying GKE node pool machine type) and is retained only for backward<br />compatibility with existing resources that already set it. This field<br />remains immutable and will not gain new functionality; use InstanceType<br />for new manifests. If both fields are set, InstanceType takes precedence. |  | Optional: \{\} <br /> |
| `diskSizeGb` _integer_ | DiskSizeGb is the size of the disk attached to each node, specified in GB.<br />The smallest allowed disk size is 10GB. If unspecified, the default disk size is 100GB.<br />If DiskSizeGB is also set, DiskSizeGb takes precedence. |  | Optional: \{\} <br /> |
| `localSsdCount` _integer_ | LocalSsdCount is the number of local SSD disks to be attached to the node. |  | Optional: \{\} <br /> |
| `scaling` _[NodePoolAutoScaling](#nodepoolautoscaling)_ | Scaling specifies scaling for the node pool, nil indicates unmanaged |  | Optional: \{\} <br /> |
| `nodeLocations` _string array_ | NodeLocations is the list of zones in which the NodePool's<br />nodes should be located. |  | Optional: \{\} <br /> |
| `imageType` _string_ | ImageType is image type to use for this nodepool. |  | Optional: \{\} <br /> |
| `instanceType` _string_ | InstanceType is name of Compute Engine machine type.<br />This field is mutable: changing it drives a rolling node replacement via<br />GKE's node pool upgrade strategy (see UpgradeSettings), not an in-place<br />resize. It takes precedence over MachineType if both are set. |  | Optional: \{\} <br /> |
| `diskType` _[DiskType](#disktype)_ | DiskType is type of the disk attached to each node. |  | Enum: [pd-standard pd-ssd pd-balanced hyperdisk-balanced] <br />Optional: \{\} <br /> |
| `diskSizeGB` _integer_ | DiskSizeGB is size of the disk attached to each node,<br />specified in GB.<br />Deprecated: DiskSizeGB duplicates DiskSizeGb (both configure the same<br />underlying GKE node pool disk size) and is retained only for backward<br />compatibility with existing resources that already set it. This field<br />remains immutable and will not gain new functionality; use DiskSizeGb<br />for new manifests. If both fields are set, DiskSizeGb takes precedence. |  | Minimum: 10 <br />Optional: \{\} <br /> |
| `maxPodsPerNode` _integer_ | MaxPodsPerNode is constraint enforced on the max num of<br />pods per node. |  | Maximum: 256 <br />Minimum: 8 <br />Optional: \{\} <br /> |
| `nodeNetwork` _[NodeNetworkConfig](#nodenetworkconfig)_ | NodeNetwork specifies the node network configuration<br />options. |  | Optional: \{\} <br /> |
| `nodeSecurity` _[NodeSecurityConfig](#nodesecurityconfig)_ | NodeSecurity specifies the node security options. |  | Optional: \{\} <br /> |
| `kubernetesLabels` _[Labels](#labels)_ | KubernetesLabels specifies the labels to apply to the nodes of the node pool. |  | Optional: \{\} <br /> |
| `kubernetesTaints` _[Taints](#taints)_ | KubernetesTaints specifies the taints to apply to the nodes of the node pool. |  | Optional: \{\} <br /> |
| `architectureTaintBehavior` _[ArchitectureTaintBehavior](#architecturetaintbehavior)_ | ArchitectureTaintBehavior controls GKE's default architecture taint on the nodes of this<br />node pool. GKE taints ARM64 nodes kubernetes.io/arch=arm64:NoSchedule unless this is set<br />to none. Left unset, GKE keeps its own default, which applies the taint. |  | Enum: [none arm] <br />Optional: \{\} <br /> |
| `additionalLabels` _[Labels](#labels)_ | AdditionalLabels is an optional set of tags to add to GCP resources managed by the GCP provider, in addition to the<br />ones added by default. |  | Optional: \{\} <br /> |
| `management` _[NodePoolManagement](#nodepoolmanagement)_ | Management specifies the node pool management options. |  | Optional: \{\} <br /> |
| `upgradeSettings` _[NodePoolUpgradeSettings](#nodepoolupgradesettings)_ | UpgradeSettings specifies the rollout strategy GKE uses when a change to<br />this node pool requires replacing nodes, such as an InstanceType change. |  | Optional: \{\} <br /> |
| `linuxNodeConfig` _[LinuxNodeConfig](#linuxnodeconfig)_ | LinuxNodeConfig specifies the settings for Linux agent nodes. |  | Optional: \{\} <br /> |
| `preemptible` _boolean_ | Preemptible specifies whether to create nodes using preemptible VM instances.<br />Preemptible VMs have a maximum lifetime of 24 hours and may be reclaimed with 30 seconds<br />notice. This field is immutable. |  | Optional: \{\} <br /> |
| `spot` _boolean_ | Spot specifies whether to create nodes using Spot VM instances. Spot VMs can be reclaimed at<br />any time and are recommended over Preemptible VMs for new workloads. This field is immutable. |  | Optional: \{\} <br /> |
| `reservationAffinity` _[ReservationAffinity](#reservationaffinity)_ | ReservationAffinity specifies whether to utilize reservations for compute. This field is immutable. |  | Optional: \{\} <br /> |


#### GCPManagedMachinePoolSpec



GCPManagedMachinePoolSpec defines the desired state of GCPManagedMachinePool.



_Appears in:_
- [GCPManagedMachinePool](#gcpmanagedmachinepool)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodePoolName` _string_ | NodePoolName specifies the name of the GKE node pool corresponding to this MachinePool. If you don't specify a name<br />then a default name will be created based on the namespace and name of the managed machine pool. |  | Optional: \{\} <br /> |
| `machineType` _string_ | MachineType is the name of a Google Compute Engine [machine<br />type](https://cloud.google.com/compute/docs/machine-types).<br />If unspecified, the default machine type is `e2-medium`.<br />Deprecated: MachineType duplicates InstanceType (both configure the same<br />underlying GKE node pool machine type) and is retained only for backward<br />compatibility with existing resources that already set it. This field<br />remains immutable and will not gain new functionality; use InstanceType<br />for new manifests. If both fields are set, InstanceType takes precedence. |  | Optional: \{\} <br /> |
| `diskSizeGb` _integer_ | DiskSizeGb is the size of the disk attached to each node, specified in GB.<br />The smallest allowed disk size is 10GB. If unspecified, the default disk size is 100GB.<br />If DiskSizeGB is also set, DiskSizeGb takes precedence. |  | Optional: \{\} <br /> |
| `localSsdCount` _integer_ | LocalSsdCount is the number of local SSD disks to be attached to the node. |  | Optional: \{\} <br /> |
| `scaling` _[NodePoolAutoScaling](#nodepoolautoscaling)_ | Scaling specifies scaling for the node pool, nil indicates unmanaged |  | Optional: \{\} <br /> |
| `nodeLocations` _string array_ | NodeLocations is the list of zones in which the NodePool's<br />nodes should be located. |  | Optional: \{\} <br /> |
| `imageType` _string_ | ImageType is image type to use for this nodepool. |  | Optional: \{\} <br /> |
| `instanceType` _string_ | InstanceType is name of Compute Engine machine type.<br />This field is mutable: changing it drives a rolling node replacement via<br />GKE's node pool upgrade strategy (see UpgradeSettings), not an in-place<br />resize. It takes precedence over MachineType if both are set. |  | Optional: \{\} <br /> |
| `diskType` _[DiskType](#disktype)_ | DiskType is type of the disk attached to each node. |  | Enum: [pd-standard pd-ssd pd-balanced hyperdisk-balanced] <br />Optional: \{\} <br /> |
| `diskSizeGB` _integer_ | DiskSizeGB is size of the disk attached to each node,<br />specified in GB.<br />Deprecated: DiskSizeGB duplicates DiskSizeGb (both configure the same<br />underlying GKE node pool disk size) and is retained only for backward<br />compatibility with existing resources that already set it. This field<br />remains immutable and will not gain new functionality; use DiskSizeGb<br />for new manifests. If both fields are set, DiskSizeGb takes precedence. |  | Minimum: 10 <br />Optional: \{\} <br /> |
| `maxPodsPerNode` _integer_ | MaxPodsPerNode is constraint enforced on the max num of<br />pods per node. |  | Maximum: 256 <br />Minimum: 8 <br />Optional: \{\} <br /> |
| `nodeNetwork` _[NodeNetworkConfig](#nodenetworkconfig)_ | NodeNetwork specifies the node network configuration<br />options. |  | Optional: \{\} <br /> |
| `nodeSecurity` _[NodeSecurityConfig](#nodesecurityconfig)_ | NodeSecurity specifies the node security options. |  | Optional: \{\} <br /> |
| `kubernetesLabels` _[Labels](#labels)_ | KubernetesLabels specifies the labels to apply to the nodes of the node pool. |  | Optional: \{\} <br /> |
| `kubernetesTaints` _[Taints](#taints)_ | KubernetesTaints specifies the taints to apply to the nodes of the node pool. |  | Optional: \{\} <br /> |
| `architectureTaintBehavior` _[ArchitectureTaintBehavior](#architecturetaintbehavior)_ | ArchitectureTaintBehavior controls GKE's default architecture taint on the nodes of this<br />node pool. GKE taints ARM64 nodes kubernetes.io/arch=arm64:NoSchedule unless this is set<br />to none. Left unset, GKE keeps its own default, which applies the taint. |  | Enum: [none arm] <br />Optional: \{\} <br /> |
| `additionalLabels` _[Labels](#labels)_ | AdditionalLabels is an optional set of tags to add to GCP resources managed by the GCP provider, in addition to the<br />ones added by default. |  | Optional: \{\} <br /> |
| `management` _[NodePoolManagement](#nodepoolmanagement)_ | Management specifies the node pool management options. |  | Optional: \{\} <br /> |
| `upgradeSettings` _[NodePoolUpgradeSettings](#nodepoolupgradesettings)_ | UpgradeSettings specifies the rollout strategy GKE uses when a change to<br />this node pool requires replacing nodes, such as an InstanceType change. |  | Optional: \{\} <br /> |
| `linuxNodeConfig` _[LinuxNodeConfig](#linuxnodeconfig)_ | LinuxNodeConfig specifies the settings for Linux agent nodes. |  | Optional: \{\} <br /> |
| `preemptible` _boolean_ | Preemptible specifies whether to create nodes using preemptible VM instances.<br />Preemptible VMs have a maximum lifetime of 24 hours and may be reclaimed with 30 seconds<br />notice. This field is immutable. |  | Optional: \{\} <br /> |
| `spot` _boolean_ | Spot specifies whether to create nodes using Spot VM instances. Spot VMs can be reclaimed at<br />any time and are recommended over Preemptible VMs for new workloads. This field is immutable. |  | Optional: \{\} <br /> |
| `reservationAffinity` _[ReservationAffinity](#reservationaffinity)_ | ReservationAffinity specifies whether to utilize reservations for compute. This field is immutable. |  | Optional: \{\} <br /> |
| `providerIDList` _string array_ | ProviderIDList are the provider IDs of instances in the<br />managed instance group corresponding to the nodegroup represented by this<br />machine pool |  | Optional: \{\} <br /> |


#### GCPManagedMachinePoolStatus



GCPManagedMachinePoolStatus defines the observed state of GCPManagedMachinePool.



_Appears in:_
- [GCPManagedMachinePool](#gcpmanagedmachinepool)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ready` _boolean_ | Ready denotes that the GCPManagedMachinePool has joined the cluster | false |  |
| `replicas` _integer_ | Replicas is the most recently observed number of replicas. |  | Optional: \{\} <br /> |
| `conditions` _[Conditions](https://cluster-api.sigs.k8s.io/reference/api/crd-api-reference-v1beta1.html#conditions)_ | Conditions specifies the conditions for the managed machine pool |  | Optional: \{\} <br /> |
| `infrastructureMachineKind` _string_ | InfrastructureMachineKind is the kind of the infrastructure resources behind MachinePool Machines.<br />Deprecated: GKE node pools don't support MachinePool Machines, so this field is no longer set and<br />any existing value is cleared. This field will be removed in a future API version. |  | Optional: \{\} <br /> |
| `v1beta2` _[GCPManagedMachinePoolV1Beta2Status](#gcpmanagedmachinepoolv1beta2status)_ | v1beta2 groups all the fields that will be added or modified in GCPManagedMachinePool's status with the v1beta2 contract. |  | Optional: \{\} <br /> |


#### GCPManagedMachinePoolTemplate



GCPManagedMachinePoolTemplate is the Schema for the GCPManagedMachinePoolTemplates API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `infrastructure.cluster.x-k8s.io/v1beta1` | | |
| `kind` _string_ | `GCPManagedMachinePoolTemplate` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[GCPManagedMachinePoolTemplateSpec](#gcpmanagedmachinepooltemplatespec)_ |  |  |  |


#### GCPManagedMachinePoolTemplateResource



GCPManagedMachinePoolTemplateResource describes the data needed to create an GCPManagedCluster from a template.



_Appears in:_
- [GCPManagedMachinePoolTemplateSpec](#gcpmanagedmachinepooltemplatespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `spec` _[GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)_ |  |  |  |


#### GCPManagedMachinePoolTemplateResourceSpec



GCPManagedMachinePoolTemplateResourceSpec specifies an GCP managed control plane template resource.



_Appears in:_
- [GCPManagedMachinePoolTemplateResource](#gcpmanagedmachinepooltemplateresource)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `nodePoolName` _string_ | NodePoolName specifies the name of the GKE node pool corresponding to this MachinePool. If you don't specify a name<br />then a default name will be created based on the namespace and name of the managed machine pool. |  | Optional: \{\} <br /> |
| `machineType` _string_ | MachineType is the name of a Google Compute Engine [machine<br />type](https://cloud.google.com/compute/docs/machine-types).<br />If unspecified, the default machine type is `e2-medium`.<br />Deprecated: MachineType duplicates InstanceType (both configure the same<br />underlying GKE node pool machine type) and is retained only for backward<br />compatibility with existing resources that already set it. This field<br />remains immutable and will not gain new functionality; use InstanceType<br />for new manifests. If both fields are set, InstanceType takes precedence. |  | Optional: \{\} <br /> |
| `diskSizeGb` _integer_ | DiskSizeGb is the size of the disk attached to each node, specified in GB.<br />The smallest allowed disk size is 10GB. If unspecified, the default disk size is 100GB.<br />If DiskSizeGB is also set, DiskSizeGb takes precedence. |  | Optional: \{\} <br /> |
| `localSsdCount` _integer_ | LocalSsdCount is the number of local SSD disks to be attached to the node. |  | Optional: \{\} <br /> |
| `scaling` _[NodePoolAutoScaling](#nodepoolautoscaling)_ | Scaling specifies scaling for the node pool, nil indicates unmanaged |  | Optional: \{\} <br /> |
| `nodeLocations` _string array_ | NodeLocations is the list of zones in which the NodePool's<br />nodes should be located. |  | Optional: \{\} <br /> |
| `imageType` _string_ | ImageType is image type to use for this nodepool. |  | Optional: \{\} <br /> |
| `instanceType` _string_ | InstanceType is name of Compute Engine machine type.<br />This field is mutable: changing it drives a rolling node replacement via<br />GKE's node pool upgrade strategy (see UpgradeSettings), not an in-place<br />resize. It takes precedence over MachineType if both are set. |  | Optional: \{\} <br /> |
| `diskType` _[DiskType](#disktype)_ | DiskType is type of the disk attached to each node. |  | Enum: [pd-standard pd-ssd pd-balanced hyperdisk-balanced] <br />Optional: \{\} <br /> |
| `diskSizeGB` _integer_ | DiskSizeGB is size of the disk attached to each node,<br />specified in GB.<br />Deprecated: DiskSizeGB duplicates DiskSizeGb (both configure the same<br />underlying GKE node pool disk size) and is retained only for backward<br />compatibility with existing resources that already set it. This field<br />remains immutable and will not gain new functionality; use DiskSizeGb<br />for new manifests. If both fields are set, DiskSizeGb takes precedence. |  | Minimum: 10 <br />Optional: \{\} <br /> |
| `maxPodsPerNode` _integer_ | MaxPodsPerNode is constraint enforced on the max num of<br />pods per node. |  | Maximum: 256 <br />Minimum: 8 <br />Optional: \{\} <br /> |
| `nodeNetwork` _[NodeNetworkConfig](#nodenetworkconfig)_ | NodeNetwork specifies the node network configuration<br />options. |  | Optional: \{\} <br /> |
| `nodeSecurity` _[NodeSecurityConfig](#nodesecurityconfig)_ | NodeSecurity specifies the node security options. |  | Optional: \{\} <br /> |
| `kubernetesLabels` _[Labels](#labels)_ | KubernetesLabels specifies the labels to apply to the nodes of the node pool. |  | Optional: \{\} <br /> |
| `kubernetesTaints` _[Taints](#taints)_ | KubernetesTaints specifies the taints to apply to the nodes of the node pool. |  | Optional: \{\} <br /> |
| `architectureTaintBehavior` _[ArchitectureTaintBehavior](#architecturetaintbehavior)_ | ArchitectureTaintBehavior controls GKE's default architecture taint on the nodes of this<br />node pool. GKE taints ARM64 nodes kubernetes.io/arch=arm64:NoSchedule unless this is set<br />to none. Left unset, GKE keeps its own default, which applies the taint. |  | Enum: [none arm] <br />Optional: \{\} <br /> |
| `additionalLabels` _[Labels](#labels)_ | AdditionalLabels is an optional set of tags to add to GCP resources managed by the GCP provider, in addition to the<br />ones added by default. |  | Optional: \{\} <br /> |
| `management` _[NodePoolManagement](#nodepoolmanagement)_ | Management specifies the node pool management options. |  | Optional: \{\} <br /> |
| `upgradeSettings` _[NodePoolUpgradeSettings](#nodepoolupgradesettings)_ | UpgradeSettings specifies the rollout strategy GKE uses when a change to<br />this node pool requires replacing nodes, such as an InstanceType change. |  | Optional: \{\} <br /> |
| `linuxNodeConfig` _[LinuxNodeConfig](#linuxnodeconfig)_ | LinuxNodeConfig specifies the settings for Linux agent nodes. |  | Optional: \{\} <br /> |
| `preemptible` _boolean_ | Preemptible specifies whether to create nodes using preemptible VM instances.<br />Preemptible VMs have a maximum lifetime of 24 hours and may be reclaimed with 30 seconds<br />notice. This field is immutable. |  | Optional: \{\} <br /> |
| `spot` _boolean_ | Spot specifies whether to create nodes using Spot VM instances. Spot VMs can be reclaimed at<br />any time and are recommended over Preemptible VMs for new workloads. This field is immutable. |  | Optional: \{\} <br /> |
| `reservationAffinity` _[ReservationAffinity](#reservationaffinity)_ | ReservationAffinity specifies whether to utilize reservations for compute. This field is immutable. |  | Optional: \{\} <br /> |


#### GCPManagedMachinePoolTemplateSpec



GCPManagedMachinePoolTemplateSpec defines the desired state of GCPManagedMachinePoolTemplate.



_Appears in:_
- [GCPManagedMachinePoolTemplate](#gcpmanagedmachinepooltemplate)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `template` _[GCPManagedMachinePoolTemplateResource](#gcpmanagedmachinepooltemplateresource)_ |  |  |  |


#### GCPManagedMachinePoolV1Beta2Status



GCPManagedMachinePoolV1Beta2Status groups the v1beta2 fields of GCPManagedMachinePoolStatus.



_Appears in:_
- [GCPManagedMachinePoolStatus](#gcpmanagedmachinepoolstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#condition-v1-meta) array_ | conditions represents the observations of a GCPManagedMachinePool's current state. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### GCPShieldedInstanceConfig



GCPShieldedInstanceConfig describes the shielded VM configuration of the instance on GCP.
Shielded VM configuration allow users to enable and disable Secure Boot, vTPM, and Integrity Monitoring.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `secureBoot` _[SecureBootPolicy](#securebootpolicy)_ | SecureBoot Defines whether the instance should have secure boot enabled.<br />Secure Boot verify the digital signature of all boot components, and halting the boot process if signature verification fails.<br />If omitted, the platform chooses a default, which is subject to change over time, currently that default is Disabled. |  | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |
| `virtualizedTrustedPlatformModule` _[VirtualizedTrustedPlatformModulePolicy](#virtualizedtrustedplatformmodulepolicy)_ | VirtualizedTrustedPlatformModule enable virtualized trusted platform module measurements to create a known good boot integrity policy baseline.<br />The integrity policy baseline is used for comparison with measurements from subsequent VM boots to determine if anything has changed.<br />If omitted, the platform chooses a default, which is subject to change over time, currently that default is Enabled. |  | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |
| `integrityMonitoring` _[IntegrityMonitoringPolicy](#integritymonitoringpolicy)_ | IntegrityMonitoring determines whether the instance should have integrity monitoring that verify the runtime boot integrity.<br />Compares the most recent boot measurements to the integrity policy baseline and return<br />a pair of pass/fail results depending on whether they match or not.<br />If omitted, the platform chooses a default, which is subject to change over time, currently that default is Enabled. |  | Enum: [Enabled Disabled] <br />Optional: \{\} <br /> |


#### GatewayAPIChannel

_Underlying type:_ _string_

GatewayAPIChannel is the release channel of the GKE Gateway API controller.

_Validation:_
- Enum: [disabled standard]

_Appears in:_
- [ClusterNetwork](#clusternetwork)

| Field | Description |
| --- | --- |
| `disabled` | GatewayAPIChannelDisabled disables the GKE-managed Gateway API controller.<br /> |
| `standard` | GatewayAPIChannelStandard enables the GKE-managed Gateway API controller on the standard channel.<br /> |


#### HealthCheckProtocol

_Underlying type:_ _string_

HealthCheckProtocol defines the protocol used to probe the API server
backends.

_Validation:_
- Enum: [HTTPS TCP]

_Appears in:_
- [LoadBalancerHealthCheck](#loadbalancerhealthcheck)



#### HostMaintenancePolicy

_Underlying type:_ _string_

HostMaintenancePolicy represents the desired behavior ase of a host maintenance event.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description |
| --- | --- |
| `Migrate` | HostMaintenancePolicyMigrate causes Compute Engine to live migrate an instance when there is a maintenance event.<br /> |
| `Terminate` | HostMaintenancePolicyTerminate - stops an instance instead of migrating it.<br /> |


#### IPForwarding

_Underlying type:_ _string_

IPForwarding represents the IP forwarding configuration for the GCP machine.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description |
| --- | --- |
| `Enabled` | IPForwardingEnabled enables the IP forwarding configuration for the GCP machine.<br /> |
| `Disabled` | IPForwardingDisabled disables the IP forwarding configuration for the GCP machine.<br /> |


#### InstanceStatus

_Underlying type:_ _string_

InstanceStatus describes the state of an GCP instance.



_Appears in:_
- [GCPMachineStatus](#gcpmachinestatus)



#### IntegrityMonitoringPolicy

_Underlying type:_ _string_

IntegrityMonitoringPolicy represents the integrity monitoring configuration for the GCP machine.



_Appears in:_
- [GCPShieldedInstanceConfig](#gcpshieldedinstanceconfig)

| Field | Description |
| --- | --- |
| `Enabled` | IntegrityMonitoringPolicyEnabled enables integrity monitoring for the GCP machine.<br /> |
| `Disabled` | IntegrityMonitoringPolicyDisabled disables integrity monitoring for the GCP machine.<br /> |


#### InternalAccess

_Underlying type:_ _string_

InternalAccess defines the access for the Internal Passthrough Load Balancer.



_Appears in:_
- [LoadBalancer](#loadbalancer)



#### KeyType

_Underlying type:_ _string_

KeyType is a type for disk encryption.



_Appears in:_
- [CustomerEncryptionKey](#customerencryptionkey)

| Field | Description |
| --- | --- |
| `Managed` | CustomerManagedKey (CMEK) references an encryption key stored in Google Cloud KMS.<br /> |
| `Supplied` | CustomerSuppliedKey (CSEK) specifies an encryption key to use.<br /> |


#### Labels

_Underlying type:_ _object_

Labels defines a map of tags.



_Appears in:_
- [GCPClusterSpec](#gcpclusterspec)
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)
- [GCPManagedClusterSpec](#gcpmanagedclusterspec)
- [GCPManagedClusterTemplateResourceSpec](#gcpmanagedclustertemplateresourcespec)
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)



#### LinuxNodeConfig



LinuxNodeConfig specifies the settings for Linux agent nodes.



_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `sysctls` _[SysctlConfig](#sysctlconfig) array_ | Sysctls specifies the sysctl settings for this node pool. |  | Optional: \{\} <br /> |
| `cgroupMode` _[ManagedNodePoolCgroupMode](#managednodepoolcgroupmode)_ | CgroupMode specifies the cgroup mode for this node pool. |  | Optional: \{\} <br /> |


#### LoadBalancer



LoadBalancer specifies the configuration of a LoadBalancer.



_Appears in:_
- [LoadBalancerSpec](#loadbalancerspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the Load Balancer. If not set a default name<br />will be used. For an Internal Load Balancer service the default<br />name is "api-internal". |  | Optional: \{\} <br />Pattern: `(^[1-9][0-9]\{0,31\}$)\|(^[a-z][a-z0-9-]\{4,28\}[a-z0-9]$)` <br />Optional: \{\} <br /> |
| `subnet` _string_ | Subnet is the name of the subnet to use for a regional Load Balancer. A subnet is<br />required for the Load Balancer, if not defined the first configured subnet will be<br />used. |  |  |
| `internalAccess` _[InternalAccess](#internalaccess)_ | InternalAccess defines the access for the Internal Passthrough Load Balancer.<br />It determines whether the load balancer allows global access,<br />or restricts traffic to clients within the same region as the load balancer.<br />If unspecified, the value defaults to "Regional".<br />Possible values:<br />  "Regional" - Only clients in the same region as the load balancer can access it.<br />  "Global" - Clients from any region can access the load balancer. | Regional | Enum: [Regional Global] <br />Optional: \{\} <br /> |
| `ipAddress` _string_ | IPAddress is the static IP address to use for the Load Balancer.<br />If not set, a new static IP address will be allocated.<br />If set, it must be a valid free IP address from the LoadBalancer Subnet. |  | Optional: \{\} <br /> |


#### LoadBalancerHealthCheck



LoadBalancerHealthCheck defines the configuration for the health check
used by the API server load balancer(s).



_Appears in:_
- [LoadBalancerSpec](#loadbalancerspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `protocol` _[HealthCheckProtocol](#healthcheckprotocol)_ | Protocol is the protocol used to probe the API server backends.<br />Supported values are HTTPS and TCP. Defaults to HTTPS. | HTTPS | Enum: [HTTPS TCP] <br />Optional: \{\} <br /> |
| `requestPath` _string_ | RequestPath is the request path of the HTTPS health check request.<br />May only be set when protocol is HTTPS. Defaults to /readyz. |  | MaxLength: 1024 <br />Pattern: `^/.*$` <br />Optional: \{\} <br /> |
| `checkIntervalSec` _integer_ | CheckIntervalSec is the time interval between health check probes, in seconds. |  | Maximum: 300 <br />Minimum: 1 <br /> |
| `timeoutSec` _integer_ | TimeoutSec is the maximum time to wait for a health check response, in seconds.<br />Must be less than or equal to checkIntervalSec. |  | Maximum: 300 <br />Minimum: 1 <br /> |
| `healthyThreshold` _integer_ | HealthyThreshold is the number of consecutive successful health checks<br />before an unhealthy instance is marked healthy. |  | Maximum: 10 <br />Minimum: 1 <br /> |
| `unhealthyThreshold` _integer_ | UnhealthyThreshold is the number of consecutive failed health checks<br />before a healthy instance is marked unhealthy. |  | Maximum: 10 <br />Minimum: 1 <br /> |


#### LoadBalancerSpec



LoadBalancerSpec contains configuration for one or more LoadBalancers.



_Appears in:_
- [GCPClusterSpec](#gcpclusterspec)
- [GCPManagedClusterSpec](#gcpmanagedclusterspec)
- [GCPManagedClusterTemplateResourceSpec](#gcpmanagedclustertemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiServerInstanceGroupTagOverride` _string_ | APIServerInstanceGroupTagOverride overrides the default setting for the<br />tag used when creating the API Server Instance Group. |  | MaxLength: 16 <br />Optional: \{\} <br />Pattern: `(^[1-9][0-9]\{0,31\}$)\|(^[a-z][a-z0-9-]\{4,28\}[a-z0-9]$)` <br />Optional: \{\} <br /> |
| `loadBalancerType` _[LoadBalancerType](#loadbalancertype)_ | LoadBalancerType defines the type of Load Balancer that should be created.<br />If not set, a Global External Proxy Load Balancer will be created by default. |  | Optional: \{\} <br /> |
| `internalLoadBalancer` _[LoadBalancer](#loadbalancer)_ | InternalLoadBalancer is the configuration for an Internal Passthrough Network Load Balancer. |  | Optional: \{\} <br /> |
| `healthCheck` _[LoadBalancerHealthCheck](#loadbalancerhealthcheck)_ | HealthCheck defines health check configuration for the load balancer.<br />This configuration applies to health checks for both the external and<br />internal load balancers. The health check always probes the load balancer<br />backend port, which is configured via network.loadBalancerBackendPort and<br />defaults to 6443. |  | Optional: \{\} <br /> |


#### LoadBalancerType

_Underlying type:_ _string_

LoadBalancerType defines the Load Balancer that should be created.



_Appears in:_
- [LoadBalancerSpec](#loadbalancerspec)



#### LoggingService

_Underlying type:_ _string_

LoggingService is GKE logging service configuration.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)



#### MaintenanceExclusionOption

_Underlying type:_ _string_

MaintenanceExclusionOption represents the maintenance exclusion options for a TimeWindow.

_Validation:_
- Enum: [no-upgrades no-minor-upgrades no-minor-or-node-upgrades]

_Appears in:_
- [TimeWindow](#timewindow)

| Field | Description |
| --- | --- |
| `no-upgrades` | NoUpgrades excludes all upgrades, including patch upgrades and minor upgrades across<br />control plane and nodes.<br /> |
| `no-minor-upgrades` | NoMinorUpgrades excludes all minor upgrades for the GKE cluster, only patches are allowed.<br /> |
| `no-minor-or-node-upgrades` | NoMinorOrNodeUpgrades excludes all minor upgrades for the cluster, and also excludes<br />all node pool upgrades. Only control plane patches are allowed.<br /> |


#### MaintenancePolicy



MaintenancePolicy represents configuration options for the GKE cluster maintenance policy.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `dailyMaintenanceWindow` _[DailyMaintenanceWindow](#dailymaintenancewindow)_ | DailyMaintenanceWindow represents a daily maintenance time window for use with the GKE cluster.<br />Only one of DailyMaintenanceWindow and RecurringMaintenanceWindow can be set. |  | Optional: \{\} <br /> |
| `recurringMaintenanceWindow` _[RecurringMaintenanceWindow](#recurringmaintenancewindow)_ | RecurringMaintenanceWindow represents a recurring maintenance time window for use with the GKE cluster.<br />Only one of DailyMaintenanceWindow and RecurringMaintenanceWindow can be set. |  | Optional: \{\} <br /> |
| `maintenanceExclusions` _object (keys:string, values:[TimeWindow](#timewindow))_ | MaintenanceExclusions represents a map of maintenance exclusion names to a TimeWindow representing the exclusion period<br />(consists of a start time, end time, and exclusion scope). Non-emergency maintenance should not occur in these windows.<br />A maximum of 3 maintenance exclusions with "no-upgrades" is allowed. This limit is enforced by the<br />validating webhook rather than a CRD-level constraint, since it requires counting entries by their<br />(optional, defaulted) MaintenanceExclusionOption value. |  | MaxProperties: 20 <br />Optional: \{\} <br /> |
| `disruptionBudget` _[DisruptionBudget](#disruptionbudget)_ | DisruptionBudget represents the upgrade disruption budget for the GKE cluster control plane. |  | Optional: \{\} <br /> |


#### ManagedKey



ManagedKey is a reference to a key managed by the Cloud Key Management Service.



_Appears in:_
- [CustomerEncryptionKey](#customerencryptionkey)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kmsKeyName` _string_ | KMSKeyName is the name of the encryption key that is stored in Google Cloud KMS. For example:<br />"kmsKeyName": "projects/kms_project_id/locations/region/keyRings/key_region/cryptoKeys/key |  | MaxLength: 160 <br />Pattern: `projects\/[-_:[A-Za-z0-9]+\/locations\/[-_[A-Za-z0-9]+\/keyRings\/[-_[A-Za-z0-9]+\/cryptoKeys\/[-_[A-Za-z0-9]+` <br />Required: \{\} <br /> |


#### ManagedNodePoolCgroupMode

_Underlying type:_ _integer_

ManagedNodePoolCgroupMode specifies the cgroup mode of the node pool when autoscaling is enabled.



_Appears in:_
- [LinuxNodeConfig](#linuxnodeconfig)



#### ManagedNodePoolLocationPolicy

_Underlying type:_ _string_

ManagedNodePoolLocationPolicy specifies the location policy of the node pool when autoscaling is enabled.



_Appears in:_
- [NodePoolAutoScaling](#nodepoolautoscaling)

| Field | Description |
| --- | --- |
| `balanced` | ManagedNodePoolLocationPolicyBalanced aims to balance the sizes of different zones.<br /> |
| `any` | ManagedNodePoolLocationPolicyAny picks zones that have the highest capacity available.<br /> |


#### ManagedPrometheusConfig



ManagedPrometheusConfig configures Google Cloud Managed Service for Prometheus.



_Appears in:_
- [MonitoringConfig](#monitoringconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled controls whether Google Cloud Managed Service for Prometheus is enabled for the cluster.<br />GKE enables this by default; set to false to disable it. This field cannot be set on Autopilot clusters. |  | Optional: \{\} <br /> |


#### MasterAuthorizedNetworksConfig



MasterAuthorizedNetworksConfig contains configuration options for the master authorized networks feature.
Enabled master authorized networks will disallow all external traffic to access
Kubernetes master through HTTPS except traffic from the given CIDR blocks,
Google Compute Engine Public IPs and Google Prod IPs.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cidr_blocks` _[MasterAuthorizedNetworksConfigCidrBlock](#masterauthorizednetworksconfigcidrblock) array_ | cidr_blocks define up to 50 external networks that could access<br />Kubernetes master through HTTPS. |  | Optional: \{\} <br /> |
| `gcp_public_cidrs_access_enabled` _boolean_ | Whether master is accessible via Google Compute Engine Public IP addresses. |  | Optional: \{\} <br /> |


#### MasterAuthorizedNetworksConfigCidrBlock



MasterAuthorizedNetworksConfigCidrBlock contains an optional name and one CIDR block.



_Appears in:_
- [MasterAuthorizedNetworksConfig](#masterauthorizednetworksconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `display_name` _string_ | display_name is an field for users to identify CIDR blocks. |  |  |
| `cidr_block` _string_ | cidr_block must be specified in CIDR notation. |  | Pattern: `^(?:[0-9]\{1,3\}\.)\{3\}[0-9]\{1,3\}(?:\/([0-9]\|[1-2][0-9]\|3[0-2]))?$\|^([a-fA-F0-9:]+:+)+[a-fA-F0-9]+\/[0-9]\{1,3\}$` <br /> |


#### MetadataItem



MetadataItem defines a single piece of metadata associated with an instance.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `key` _string_ | Key is the identifier for the metadata entry. |  |  |
| `value` _string_ | Value is the value of the metadata entry. |  |  |


#### MonitoringConfig



MonitoringConfig represents the monitoring configuration of the GKE cluster.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `managedPrometheusConfig` _[ManagedPrometheusConfig](#managedprometheusconfig)_ | ManagedPrometheusConfig configures Google Cloud Managed Service for Prometheus for the cluster. |  | Optional: \{\} <br /> |


#### MonitoringService

_Underlying type:_ _string_

MonitoringService is GKE logging service configuration.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)



#### Network



Network encapsulates GCP networking resources.



_Appears in:_
- [GCPClusterStatus](#gcpclusterstatus)
- [GCPManagedClusterStatus](#gcpmanagedclusterstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `selfLink` _string_ | SelfLink is the link to the Network used for this cluster. |  |  |
| `firewallRules` _object (keys:string, values:string)_ | FirewallRules is a map from the name of the rule to its full reference. |  | Optional: \{\} <br /> |
| `router` _string_ | Router is the full reference to the router created within the network<br />it'll contain the cloud nat gateway |  | Optional: \{\} <br /> |
| `apiServerIpAddress` _string_ | APIServerAddress is the IPV4 global address assigned to the load balancer<br />created for the API Server. |  | Optional: \{\} <br /> |
| `apiServerHealthCheck` _string_ | APIServerHealthCheck is the full reference to the health check<br />created for the API Server. |  | Optional: \{\} <br /> |
| `apiServerInstanceGroups` _object (keys:string, values:string)_ | APIServerInstanceGroups is a map from zone to the full reference<br />to the instance groups created for the control plane nodes created in the same zone. |  | Optional: \{\} <br /> |
| `apiServerBackendService` _string_ | APIServerBackendService is the full reference to the backend service<br />created for the API Server. |  | Optional: \{\} <br /> |
| `apiServerTargetProxy` _string_ | APIServerTargetProxy is the full reference to the target proxy<br />created for the API Server. |  | Optional: \{\} <br /> |
| `apiServerForwardingRule` _string_ | APIServerForwardingRule is the full reference to the forwarding rule<br />created for the API Server. |  | Optional: \{\} <br /> |
| `apiInternalIpAddress` _string_ | APIInternalAddress is the IPV4 regional address assigned to the<br />internal Load Balancer. |  | Optional: \{\} <br /> |
| `apiInternalHealthCheck` _string_ | APIInternalHealthCheck is the full reference to the health check<br />created for the internal Load Balancer. |  | Optional: \{\} <br /> |
| `apiInternalBackendService` _string_ | APIInternalBackendService is the full reference to the backend service<br />created for the internal Load Balancer. |  | Optional: \{\} <br /> |
| `apiInternalForwardingRule` _string_ | APIInternalForwardingRule is the full reference to the forwarding rule<br />created for the internal Load Balancer. |  | Optional: \{\} <br /> |


#### NetworkSpec



NetworkSpec encapsulates all things related to a GCP network.



_Appears in:_
- [GCPClusterSpec](#gcpclusterspec)
- [GCPManagedClusterSpec](#gcpmanagedclusterspec)
- [GCPManagedClusterTemplateResourceSpec](#gcpmanagedclustertemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the network to be used. |  | Optional: \{\} <br /> |
| `autoCreateSubnetworks` _boolean_ | AutoCreateSubnetworks: When set to true, the VPC network is created<br />in "auto" mode. When set to false, the VPC network is created in<br />"custom" mode.<br />An auto mode VPC network starts with one subnet per region. Each<br />subnet has a predetermined range as described in Auto mode VPC<br />network IP ranges.<br />Defaults to true. |  | Optional: \{\} <br /> |
| `subnets` _[Subnets](#subnets)_ | Subnets configuration. |  | Optional: \{\} <br /> |
| `loadBalancerBackendPort` _integer_ | Allow for configuration of load balancer backend (useful for changing apiserver port) |  | Optional: \{\} <br /> |
| `hostProject` _string_ | HostProject is the name of the project hosting the shared VPC network resources. |  | Optional: \{\} <br /> |
| `firewall` _[FirewallSpec](#firewallspec)_ | Firewall contains the firewall configuration associated with this network. |  | Optional: \{\} <br /> |
| `mtu` _integer_ | Mtu: Maximum Transmission Unit in bytes. The minimum value for this field is<br />1300 and the maximum value is 8896. The suggested value is 1500, which is<br />the default MTU used on the Internet, or 8896 if you want to use Jumbo<br />frames. If unspecified, the value defaults to 1460.<br />More info: https://pkg.go.dev/google.golang.org/api/compute/v1#Network | 1460 | Maximum: 8896 <br />Minimum: 1300 <br />Optional: \{\} <br /> |
| `minPortsPerVm` _integer_ | MinPortsPerVM: Minimum number of ports allocated to a VM from this NAT<br />config. If not set, a default number of ports is allocated to a VM. This is<br />rounded up to the nearest power of 2. For example, if the value of this<br />field is 50, at least 64 ports are allocated to a VM. | 64 | Maximum: 65536 <br />Minimum: 2 <br />Optional: \{\} <br /> |


#### NodeInfo



NodeInfo defines the node information for this machine.



_Appears in:_
- [GCPMachineTemplateStatus](#gcpmachinetemplatestatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `architecture` _[Architecture](#architecture)_ | Architecture defines the hardware architecture (e.g., amd64, arm64). |  | Enum: [amd64 arm64] <br />Optional: \{\} <br /> |
| `operatingSystem` _[OSName](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#osname-v1-core)_ | OperatingSystem defines the operating system (e.g., linux, windows). |  | Enum: [linux windows] <br />Optional: \{\} <br /> |


#### NodeNetworkConfig



NodeNetworkConfig encapsulates node network configurations.



_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tags` _string array_ | Tags is list of instance tags applied to all nodes. Tags<br />are used to identify valid sources or targets for network<br />firewalls. |  | Optional: \{\} <br /> |
| `createPodRange` _boolean_ | CreatePodRange specifies whether to create a new range for<br />pod IPs in this node pool. |  | Optional: \{\} <br /> |
| `podRangeName` _string_ | PodRangeName is ID of the secondary range for pod IPs. |  | Optional: \{\} <br /> |
| `podRangeCidrBlock` _string_ | PodRangeCidrBlock is the IP address range for pod IPs in<br />this node pool. |  | Optional: \{\} <br /> |


#### NodePoolAutoScaling



NodePoolAutoScaling specifies scaling options.



_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minCount` _integer_ | MinCount specifies the minimum number of nodes in the node pool across all the node pool's zones |  | Optional: \{\} <br /> |
| `maxCount` _integer_ | MaxCount specifies the maximum number of nodes in the node pool across all the node pool's zones |  | Optional: \{\} <br /> |
| `enableAutoscaling` _boolean_ | Is autoscaling enabled for this node pool. If unspecified, the default value is true. |  | Optional: \{\} <br /> |
| `locationPolicy` _[ManagedNodePoolLocationPolicy](#managednodepoollocationpolicy)_ | Location policy used when scaling up a nodepool. |  | Enum: [balanced any] <br />Optional: \{\} <br /> |


#### NodePoolManagement



NodePoolManagement specifies auto-upgrade and auto-repair options.



_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `autoUpgrade` _boolean_ | AutoUpgrade specifies whether node auto-upgrade is enabled for the node<br />pool. If enabled, node auto-upgrade helps keep the nodes in your node pool<br />up to date with the latest release version of Kubernetes. |  |  |
| `autoRepair` _boolean_ | AutoRepair specifies whether the node auto-repair is enabled for the node<br />pool. If enabled, the nodes in this node pool will be monitored and, if<br />they fail health checks too many times, an automatic repair action will be<br />triggered. |  |  |


#### NodePoolUpgradeSettings



NodePoolUpgradeSettings specifies how a node pool rolls out changes that require
replacing nodes, such as an InstanceType change. SURGE is GKE's default strategy
if Strategy is unset; MaxSurge and MaxUnavailable only apply to SURGE.



_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `strategy` _string_ | Strategy is the upgrade strategy to use for the node pool. |  | Enum: [SURGE BLUE_GREEN] <br />Optional: \{\} <br /> |
| `maxSurge` _integer_ | MaxSurge is the number of extra nodes to add to the node pool during an<br />upgrade. Only applies when Strategy is SURGE. Default value is 1. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `maxUnavailable` _integer_ | MaxUnavailable is the number of nodes that can be simultaneously<br />unavailable during an upgrade. Only applies when Strategy is SURGE.<br />Default value is 0. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `blueGreenSettings` _[BlueGreenSettings](#bluegreensettings)_ | BlueGreenSettings are the settings that configure a Blue/Green node<br />rollout. |  | Optional: \{\} <br /> |


#### NodeSecurityConfig



NodeSecurityConfig encapsulates node security configurations.



_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `serviceAccount` _[ServiceAccountConfig](#serviceaccountconfig)_ | ServiceAccount specifies the identity details for node<br />pool. |  | Optional: \{\} <br /> |
| `sandboxType` _string_ | SandboxType is type of the sandbox to use for the node. |  | Optional: \{\} <br /> |
| `enableSecureBoot` _boolean_ | EnableSecureBoot defines whether the instance has Secure<br />Boot enabled. |  | Optional: \{\} <br /> |
| `enableIntegrityMonitoring` _boolean_ | EnableIntegrityMonitoring defines whether the instance has<br />integrity monitoring enabled. |  | Optional: \{\} <br /> |
| `workloadMetadataMode` _[WorkloadMetadataMode](#workloadmetadatamode)_ | WorkloadMetadataMode sets the mode for how to expose metadata to workloads running on the node pool.<br />Valid values are GKE_METADATA and GCE_METADATA. Unset here means unmanaged. See documentation for<br />more details. |  | Enum: [GKE_METADATA GCE_METADATA] <br />Optional: \{\} <br /> |


#### ObjectReference



ObjectReference is a reference to another Kubernetes object instance.



_Appears in:_
- [GCPClusterSpec](#gcpclusterspec)
- [GCPManagedClusterSpec](#gcpmanagedclusterspec)
- [GCPManagedClusterTemplateResourceSpec](#gcpmanagedclustertemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `namespace` _string_ | Namespace of the referent.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/ |  | Required: \{\} <br /> |
| `name` _string_ | Name of the referent.<br />More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names |  | Required: \{\} <br /> |


#### PrivateCluster



PrivateCluster defines a private Cluster.



_Appears in:_
- [ClusterNetwork](#clusternetwork)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enablePrivateEndpoint` _boolean_ | EnablePrivateEndpoint: Whether the master's internal IP<br />address is used as the cluster endpoint. |  | Optional: \{\} <br /> |
| `enablePrivateNodes` _boolean_ | EnablePrivateNodes: Whether nodes have internal IP<br />addresses only. If enabled, all nodes are given only RFC<br />1918 private addresses and communicate with the master via<br />private networking. |  | Optional: \{\} <br /> |
| `controlPlaneCidrBlock` _string_ | ControlPlaneCidrBlock is the IP range in CIDR notation to use for the hosted master network. This range must not<br />overlap with any other ranges in use within the cluster's network. Honored when enabled is true. |  | Optional: \{\} <br /> |
| `controlPlaneGlobalAccess` _boolean_ | ControlPlaneGlobalAccess is whenever master is accessible globally or not. Honored when enabled is true. |  | Optional: \{\} <br /> |
| `disableDefaultSNAT` _boolean_ | DisableDefaultSNAT disables cluster default sNAT rules. Honored when enabled is true. |  | Optional: \{\} <br /> |


#### ProvisioningModel

_Underlying type:_ _string_

ProvisioningModel is a type for Spot VM enablement.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description |
| --- | --- |
| `Standard` | ProvisioningModelStandard specifies the VM type to NOT be Spot.<br /> |
| `Spot` | ProvisioningModelSpot specifies the VM type to be Spot.<br /> |


#### RecurringMaintenanceWindow



RecurringMaintenanceWindow represents an arbitrary window of time that recurs.



_Appears in:_
- [MaintenancePolicy](#maintenancepolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `window` _[TimeWindow](#timewindow)_ | Window represents the time window of first recurrence. |  | Optional: \{\} <br /> |
| `recurrence` _string_ | Recurrence represents a RRULE (https://tools.ietf.org/html/rfc5545#section-3.8.5.3) for how<br />the given window recurs. They go on for the span of time between the start and end time.<br />For more detail see (https://pkg.go.dev/cloud.google.com/go/container/apiv1/containerpb#RecurringTimeWindow) |  |  |


#### ReleaseChannel

_Underlying type:_ _string_

ReleaseChannel is the release channel of the GKE cluster

_Validation:_
- Enum: [rapid regular stable extended]

_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description |
| --- | --- |
| `rapid` | Rapid release channel.<br /> |
| `regular` | Regular release channel.<br /> |
| `stable` | Stable release channel.<br /> |
| `extended` | Extended release channel.<br /> |


#### ReservationAffinity



ReservationAffinity encapsulates all the ways you can configure instances or nodes to take capacity from reservations



_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `consumeReservationType` _[ReservationConsumeType](#reservationconsumetype)_ | ConsumeReservationType decides how reservations should be consumed if they exist |  | Enum: [NO_RESERVATION ANY_RESERVATION SPECIFIC_RESERVATION ANY_RESERVATION_THEN_FAIL] <br /> |
| `key` _[ReservationKey](#reservationkey)_ | Key dictates the key that should be used to match the reservation, required only for SPECIFIC_RESERVATION.<br />Can only take the value "compute.googleapis.com/reservation-name" |  | Enum: [compute.googleapis.com/reservation-name] <br />Optional: \{\} <br /> |
| `values` _string array_ | Values are the names of the reservations to match against, required only for SPECIFIC_RESERVATION |  | Optional: \{\} <br /> |


#### ReservationConsumeType

_Underlying type:_ _string_

ReservationConsumeType is the mode in which reservations should be consumed if they exist

_Validation:_
- Enum: [NO_RESERVATION ANY_RESERVATION SPECIFIC_RESERVATION ANY_RESERVATION_THEN_FAIL]

_Appears in:_
- [ReservationAffinity](#reservationaffinity)

| Field | Description |
| --- | --- |
| `NO_RESERVATION` | ReservationConsumeTypeNoReservation means to explicitly not take capacity from any reservation (i.e. always from the general population of compute)<br /> |
| `ANY_RESERVATION` | ReservationConsumeTypeAnyReservation means take compute from any reservation<br /> |
| `SPECIFIC_RESERVATION` | ReservationConsumeTypeSpecificReservation means take compute from a reservation specified by `key` and `values`<br /> |
| `ANY_RESERVATION_THEN_FAIL` | ReservationConsumeTypeAnyReservationThenFail means take compute from any reservation but then fail if there isn't sufficient capacity in those reservations<br /> |


#### ReservationKey

_Underlying type:_ _string_

ReservationKey is the set of values that can be passed to the `key` field, when using SPECIFIC_RESERVATION

_Validation:_
- Enum: [compute.googleapis.com/reservation-name]

_Appears in:_
- [ReservationAffinity](#reservationaffinity)

| Field | Description |
| --- | --- |
| `compute.googleapis.com/reservation-name` |  |


#### ResourceManagerTag



ResourceManagerTag is a tag to apply to GCP resources managed by the GCP provider.



_Appears in:_
- [ResourceManagerTags](#resourcemanagertags)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `parentID` _string_ | ParentID is the ID of the hierarchical resource where the tags are defined<br />e.g. at the Organization or the Project level. To find the Organization or Project ID ref<br />https://cloud.google.com/resource-manager/docs/creating-managing-organization#retrieving_your_organization_id<br />https://cloud.google.com/resource-manager/docs/creating-managing-projects#identifying_projects<br />An OrganizationID must consist of decimal numbers, and cannot have leading zeroes.<br />A ProjectID must be 6 to 30 characters in length, can only contain lowercase letters,<br />numbers, and hyphens, and must start with a letter, and cannot end with a hyphen. |  | MaxLength: 32 <br />MinLength: 1 <br />Pattern: `(^[1-9][0-9]\{0,31\}$)\|(^[a-z][a-z0-9-]\{4,28\}[a-z0-9]$)` <br />Required: \{\} <br /> |
| `key` _string_ | Key is the key part of the tag. A tag key can have a maximum of 63 characters and cannot<br />be empty. Tag key must begin and end with an alphanumeric character, and must contain<br />only uppercase, lowercase alphanumeric characters, and the following special<br />characters `._-`. |  | MaxLength: 63 <br />MinLength: 1 <br />Pattern: `^[a-zA-Z0-9]([0-9A-Za-z_.-]\{0,61\}[a-zA-Z0-9])?$` <br />Required: \{\} <br /> |
| `value` _string_ | Value is the value part of the tag. A tag value can have a maximum of 63 characters and<br />cannot be empty. Tag value must begin and end with an alphanumeric character, and must<br />contain only uppercase, lowercase alphanumeric characters, and the following special<br />characters `_-.@%=+:,*#&()\{\}[]` and spaces. |  | MaxLength: 63 <br />MinLength: 1 <br />Pattern: `^[a-zA-Z0-9]([0-9A-Za-z_.@%=+:,*#&()\[\]\{\}\-\s]\{0,61\}[a-zA-Z0-9])?$` <br />Required: \{\} <br /> |


#### ResourceManagerTags

_Underlying type:_ _[ResourceManagerTag](#resourcemanagertag)_

ResourceManagerTags is a slice of ResourceManagerTag structs.

_Validation:_
- MaxItems: 50

_Appears in:_
- [GCPClusterSpec](#gcpclusterspec)
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)
- [GCPManagedClusterSpec](#gcpmanagedclusterspec)
- [GCPManagedClusterTemplateResourceSpec](#gcpmanagedclustertemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `parentID` _string_ | ParentID is the ID of the hierarchical resource where the tags are defined<br />e.g. at the Organization or the Project level. To find the Organization or Project ID ref<br />https://cloud.google.com/resource-manager/docs/creating-managing-organization#retrieving_your_organization_id<br />https://cloud.google.com/resource-manager/docs/creating-managing-projects#identifying_projects<br />An OrganizationID must consist of decimal numbers, and cannot have leading zeroes.<br />A ProjectID must be 6 to 30 characters in length, can only contain lowercase letters,<br />numbers, and hyphens, and must start with a letter, and cannot end with a hyphen. |  | MaxLength: 32 <br />MinLength: 1 <br />Pattern: `(^[1-9][0-9]\{0,31\}$)\|(^[a-z][a-z0-9-]\{4,28\}[a-z0-9]$)` <br />Required: \{\} <br /> |
| `key` _string_ | Key is the key part of the tag. A tag key can have a maximum of 63 characters and cannot<br />be empty. Tag key must begin and end with an alphanumeric character, and must contain<br />only uppercase, lowercase alphanumeric characters, and the following special<br />characters `._-`. |  | MaxLength: 63 <br />MinLength: 1 <br />Pattern: `^[a-zA-Z0-9]([0-9A-Za-z_.-]\{0,61\}[a-zA-Z0-9])?$` <br />Required: \{\} <br /> |
| `value` _string_ | Value is the value part of the tag. A tag value can have a maximum of 63 characters and<br />cannot be empty. Tag value must begin and end with an alphanumeric character, and must<br />contain only uppercase, lowercase alphanumeric characters, and the following special<br />characters `_-.@%=+:,*#&()\{\}[]` and spaces. |  | MaxLength: 63 <br />MinLength: 1 <br />Pattern: `^[a-zA-Z0-9]([0-9A-Za-z_.@%=+:,*#&()\[\]\{\}\-\s]\{0,61\}[a-zA-Z0-9])?$` <br />Required: \{\} <br /> |




#### RulesManagementPolicy

_Underlying type:_ _string_

RulesManagementPolicy is a string enum type for managing firewall rules.

_Validation:_
- Enum: [Managed Unmanaged]

_Appears in:_
- [FirewallSpec](#firewallspec)

| Field | Description |
| --- | --- |
| `Managed` | RulesManagementManaged indicates that the controller should create and manage<br />firewall rules. This is the default behavior.<br /> |
| `Unmanaged` | RulesManagementUnmanaged indicates that the controller should not create or manage<br />any firewall rules. If rules already exist, they will be left as-is.<br /> |


#### SecretManagerConfig



SecretManagerConfig configures the GKE Secret Manager add-on, which lets
workloads mount secrets from Google Secret Manager via a CSI driver.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled indicates whether the Secret Manager add-on is enabled for this<br />GKE cluster. |  | Optional: \{\} <br /> |
| `rotationConfig` _[SecretManagerRotationConfig](#secretmanagerrotationconfig)_ | RotationConfig configures automatic rotation of secrets cached by the<br />Secret Manager add-on. |  | Optional: \{\} <br /> |


#### SecretManagerRotationConfig



SecretManagerRotationConfig configures automatic rotation of secrets
cached by the Secret Manager add-on.



_Appears in:_
- [SecretManagerConfig](#secretmanagerconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled indicates whether automatic rotation of cached secrets is<br />enabled. |  | Optional: \{\} <br /> |
| `rotationInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RotationInterval is how often cached secrets are refreshed from Secret<br />Manager. GKE defaults to 2 minutes if unset. |  | Optional: \{\} <br /> |


#### SecretSyncConfig



SecretSyncConfig configures the GKE Secret Manager sync feature, which
synchronizes secrets from Google Secret Manager into native Kubernetes
Secrets.



_Appears in:_
- [GCPManagedControlPlaneClassSpec](#gcpmanagedcontrolplaneclassspec)
- [GCPManagedControlPlaneSpec](#gcpmanagedcontrolplanespec)
- [GCPManagedControlPlaneTemplateResourceSpec](#gcpmanagedcontrolplanetemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled indicates whether Secret Manager sync is enabled for this GKE<br />cluster. |  | Optional: \{\} <br /> |
| `rotationConfig` _[SecretSyncRotationConfig](#secretsyncrotationconfig)_ | RotationConfig configures automatic re-sync of secrets synced by<br />Secret Manager sync. |  | Optional: \{\} <br /> |


#### SecretSyncRotationConfig



SecretSyncRotationConfig configures automatic re-sync of secrets synced
by Secret Manager sync.



_Appears in:_
- [SecretSyncConfig](#secretsyncconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enabled indicates whether automatic re-sync of synced secrets is<br />enabled. |  | Optional: \{\} <br /> |
| `rotationInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | RotationInterval is how often synced secrets are checked for new<br />versions in Secret Manager. GKE defaults to 2 minutes if unset. |  | Optional: \{\} <br /> |


#### SecureBootPolicy

_Underlying type:_ _string_

SecureBootPolicy represents the secure boot configuration for the GCP machine.



_Appears in:_
- [GCPShieldedInstanceConfig](#gcpshieldedinstanceconfig)

| Field | Description |
| --- | --- |
| `Enabled` | SecureBootPolicyEnabled enables the secure boot configuration for the GCP machine.<br /> |
| `Disabled` | SecureBootPolicyDisabled disables the secure boot configuration for the GCP machine.<br /> |


#### ServiceAccount



ServiceAccount describes compute.serviceAccount.



_Appears in:_
- [GCPMachinePoolSpec](#gcpmachinepoolspec)
- [GCPMachineSpec](#gcpmachinespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `email` _string_ | Email: Email address of the service account. |  |  |
| `scopes` _string array_ | Scopes: The list of scopes to be made available for this service<br />account. |  |  |


#### ServiceAccountConfig



ServiceAccountConfig encapsulates service account options.



_Appears in:_
- [NodeSecurityConfig](#nodesecurityconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `email` _string_ | Email is the Google Cloud Platform Service Account to be<br />used by the node VMs. |  | Optional: \{\} <br /> |
| `scopes` _string array_ | Scopes is a set of Google API scopes to be made available<br />on all of the node VMs under the "default" service account. |  | Optional: \{\} <br /> |


#### ServiceEndpoints



ServiceEndpoints contains all the gcp service endpoints that the user may override. Each field corresponds to
a service where the expected value is the url that is used to override the default API endpoint.



_Appears in:_
- [GCPClusterSpec](#gcpclusterspec)
- [GCPManagedClusterSpec](#gcpmanagedclusterspec)
- [GCPManagedClusterTemplateResourceSpec](#gcpmanagedclustertemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `compute` _string_ | ComputeServiceEndpoint is the custom endpoint url for the Compute Service |  | Format: uri <br />Pattern: `^https://` <br />Type: string <br />Optional: \{\} <br /> |
| `container` _string_ | ContainerServiceEndpoint is the custom endpoint url for the Container Service |  | Format: uri <br />Pattern: `^https://` <br />Type: string <br />Optional: \{\} <br /> |
| `iam` _string_ | IAMServiceEndpoint is the custom endpoint url for the IAM Service |  | Format: uri <br />Pattern: `^https://` <br />Type: string <br />Optional: \{\} <br /> |
| `resourceManager` _string_ | ResourceManagerServiceEndpoint is the custom endpoint url for the Resource Manager Service |  | Format: uri <br />Pattern: `^https://` <br />Type: string <br />Optional: \{\} <br /> |


#### StandardRolloutPolicy



StandardRolloutPolicy determines the way in which a node rollout occurs



_Appears in:_
- [BlueGreenSettings](#bluegreensettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `batchPercentage` _integer_ | BatchPercentage is the size (as an integer percentage) of each of the batches where changes are applied |  | Maximum: 100 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `batchNodeCount` _integer_ | BatchNodeCount is the size (as a number of nodes) of each of the batches where changes are applied |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `batchSoakDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#duration-v1-meta)_ | BatchSoakDuration indicates how long each batch should 'soak' after changes are applied before moving on |  | Optional: \{\} <br /> |


#### SubnetSpec



SubnetSpec configures an GCP Subnet.



_Appears in:_
- [Subnets](#subnets)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name defines a unique identifier to reference this resource. |  |  |
| `cidrBlock` _string_ | CidrBlock is the range of internal addresses that are owned by this<br />subnetwork. Provide this property when you create the subnetwork. For<br />example, 10.0.0.0/8 or 192.168.0.0/16. Ranges must be unique and<br />non-overlapping within a network. Only IPv4 is supported. This field<br />can be set only at resource creation time. |  |  |
| `description` _string_ | Description is an optional description associated with the resource. |  | Optional: \{\} <br /> |
| `secondaryCidrBlocks` _object (keys:string, values:string)_ | SecondaryCidrBlocks defines secondary CIDR ranges,<br />from which secondary IP ranges of a VM may be allocated |  | Optional: \{\} <br /> |
| `region` _string_ | Region is the name of the region where the Subnetwork resides. |  |  |
| `privateGoogleAccess` _boolean_ | PrivateGoogleAccess defines whether VMs in this subnet can access<br />Google services without assigning external IP addresses |  | Optional: \{\} <br /> |
| `enableFlowLogs` _boolean_ | EnableFlowLogs: Whether to enable flow logging for this subnetwork.<br />If this field is not explicitly set, it will not appear in get<br />listings. If not set the default behavior is to disable flow logging. |  | Optional: \{\} <br /> |
| `purpose` _string_ | Purpose: The purpose of the resource.<br />If unspecified, the purpose defaults to PRIVATE_RFC_1918.<br />The enableFlowLogs field isn't supported with the purpose field set to INTERNAL_HTTPS_LOAD_BALANCER.<br />Possible values:<br />  "INTERNAL_HTTPS_LOAD_BALANCER" - Subnet reserved for Internal<br />HTTP(S) Load Balancing.<br />  "PRIVATE" - Regular user created or automatically created subnet.<br />  "PRIVATE_RFC_1918" - Regular user created or automatically created<br />subnet.<br />  "PRIVATE_SERVICE_CONNECT" - Subnetworks created for Private Service<br />Connect in the producer network.<br />  "REGIONAL_MANAGED_PROXY" - Subnetwork used for Regional<br />Internal/External HTTP(S) Load Balancing. | PRIVATE_RFC_1918 | Enum: [INTERNAL_HTTPS_LOAD_BALANCER PRIVATE_RFC_1918 PRIVATE PRIVATE_SERVICE_CONNECT REGIONAL_MANAGED_PROXY] <br />Optional: \{\} <br /> |
| `stackType` _string_ | StackType: The stack type for the subnet. If set to IPV4_ONLY, new VMs in<br />the subnet are assigned IPv4 addresses only. If set to IPV4_IPV6, new VMs in<br />the subnet can be assigned both IPv4 and IPv6 addresses. If not specified,<br />IPV4_ONLY is used. This field can be both set at resource creation time and<br />updated using patch.<br />Possible values:<br />  "IPV4_IPV6" - New VMs in this subnet can have both IPv4 and IPv6<br />addresses.<br />  "IPV4_ONLY" - New VMs in this subnet will only be assigned IPv4 addresses.<br />  "IPV6_ONLY" - New VMs in this subnet will only be assigned IPv6 addresses. | IPV4_ONLY | Enum: [IPV4_ONLY IPV4_IPV6 IPV6_ONLY] <br />Optional: \{\} <br /> |


#### Subnets

_Underlying type:_ _[SubnetSpec](#subnetspec)_

Subnets is a slice of Subnet.



_Appears in:_
- [NetworkSpec](#networkspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name defines a unique identifier to reference this resource. |  |  |
| `cidrBlock` _string_ | CidrBlock is the range of internal addresses that are owned by this<br />subnetwork. Provide this property when you create the subnetwork. For<br />example, 10.0.0.0/8 or 192.168.0.0/16. Ranges must be unique and<br />non-overlapping within a network. Only IPv4 is supported. This field<br />can be set only at resource creation time. |  |  |
| `description` _string_ | Description is an optional description associated with the resource. |  | Optional: \{\} <br /> |
| `secondaryCidrBlocks` _object (keys:string, values:string)_ | SecondaryCidrBlocks defines secondary CIDR ranges,<br />from which secondary IP ranges of a VM may be allocated |  | Optional: \{\} <br /> |
| `region` _string_ | Region is the name of the region where the Subnetwork resides. |  |  |
| `privateGoogleAccess` _boolean_ | PrivateGoogleAccess defines whether VMs in this subnet can access<br />Google services without assigning external IP addresses |  | Optional: \{\} <br /> |
| `enableFlowLogs` _boolean_ | EnableFlowLogs: Whether to enable flow logging for this subnetwork.<br />If this field is not explicitly set, it will not appear in get<br />listings. If not set the default behavior is to disable flow logging. |  | Optional: \{\} <br /> |
| `purpose` _string_ | Purpose: The purpose of the resource.<br />If unspecified, the purpose defaults to PRIVATE_RFC_1918.<br />The enableFlowLogs field isn't supported with the purpose field set to INTERNAL_HTTPS_LOAD_BALANCER.<br />Possible values:<br />  "INTERNAL_HTTPS_LOAD_BALANCER" - Subnet reserved for Internal<br />HTTP(S) Load Balancing.<br />  "PRIVATE" - Regular user created or automatically created subnet.<br />  "PRIVATE_RFC_1918" - Regular user created or automatically created<br />subnet.<br />  "PRIVATE_SERVICE_CONNECT" - Subnetworks created for Private Service<br />Connect in the producer network.<br />  "REGIONAL_MANAGED_PROXY" - Subnetwork used for Regional<br />Internal/External HTTP(S) Load Balancing. | PRIVATE_RFC_1918 | Enum: [INTERNAL_HTTPS_LOAD_BALANCER PRIVATE_RFC_1918 PRIVATE PRIVATE_SERVICE_CONNECT REGIONAL_MANAGED_PROXY] <br />Optional: \{\} <br /> |
| `stackType` _string_ | StackType: The stack type for the subnet. If set to IPV4_ONLY, new VMs in<br />the subnet are assigned IPv4 addresses only. If set to IPV4_IPV6, new VMs in<br />the subnet can be assigned both IPv4 and IPv6 addresses. If not specified,<br />IPV4_ONLY is used. This field can be both set at resource creation time and<br />updated using patch.<br />Possible values:<br />  "IPV4_IPV6" - New VMs in this subnet can have both IPv4 and IPv6<br />addresses.<br />  "IPV4_ONLY" - New VMs in this subnet will only be assigned IPv4 addresses.<br />  "IPV6_ONLY" - New VMs in this subnet will only be assigned IPv6 addresses. | IPV4_ONLY | Enum: [IPV4_ONLY IPV4_IPV6 IPV6_ONLY] <br />Optional: \{\} <br /> |


#### SuppliedKey



SuppliedKey contains a key for disk encryption. Either RawKey or RSAEncryptedKey must be provided.

_Validation:_
- MaxProperties: 1
- MinProperties: 1

_Appears in:_
- [CustomerEncryptionKey](#customerencryptionkey)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `rawKey` _integer array_ | RawKey specifies a 256-bit customer-supplied encryption key, encoded in RFC 4648<br />base64 to either encrypt or decrypt this resource. You can provide either the rawKey or the rsaEncryptedKey.<br />For example: "rawKey": "SGVsbG8gZnJvbSBHb29nbGUgQ2xvdWQgUGxhdGZvcm0=" |  | Optional: \{\} <br /> |
| `rsaEncryptedKey` _integer array_ | RSAEncryptedKey specifies an RFC 4648 base64 encoded, RSA-wrapped 2048-bit customer-supplied encryption<br />key to either encrypt or decrypt this resource. You can provide either the rawKey or the<br />rsaEncryptedKey.<br />For example: "rsaEncryptedKey": "ieCx/NcW06PcT7Ep1X6LUTc/hLvUDYyzSZPPVCVPTVEohpeHASqC8uw5TzyO9U+Fka9JFHi<br />z0mBibXUInrC/jEk014kCK/NPjYgEMOyssZ4ZINPKxlUh2zn1bV+MCaTICrdmuSBTWlUUiFoDi<br />D6PYznLwh8ZNdaheCeZ8ewEXgFQ8V+sDroLaN3Xs3MDTXQEMMoNUXMCZEIpg9Vtp9x2oe=="<br />The key must meet the following requirements before you can provide it to Compute Engine:<br />1. The key is wrapped using a RSA public key certificate provided by Google.<br />2. After being wrapped, the key must be encoded in RFC 4648 base64 encoding.<br />Gets the RSA public key certificate provided by Google at: https://cloud-certs.storage.googleapis.com/google-cloud-csek-ingress.pem |  | Optional: \{\} <br /> |


#### SysctlConfig



SysctlConfig specifies the sysctl settings for Linux nodes.



_Appears in:_
- [LinuxNodeConfig](#linuxnodeconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `parameter` _string_ | Parameter specifies sysctl parameter name. |  | Optional: \{\} <br /> |
| `value` _string_ | Value specifies sysctl parameter value. |  | Optional: \{\} <br /> |


#### Taint



Taint represents a Kubernetes taint.



_Appears in:_
- [Taints](#taints)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `effect` _[TaintEffect](#tainteffect)_ | Effect specifies the effect for the taint. |  | Enum: [NoSchedule NoExecute PreferNoSchedule] <br /> |
| `key` _string_ | Key is the key of the taint |  |  |
| `value` _string_ | Value is the value of the taint |  |  |


#### TaintEffect

_Underlying type:_ _string_

TaintEffect is the effect for a Kubernetes taint.



_Appears in:_
- [Taint](#taint)



#### Taints

_Underlying type:_ _[Taint](#taint)_

Taints is an array of Taints.



_Appears in:_
- [GCPManagedMachinePoolClassSpec](#gcpmanagedmachinepoolclassspec)
- [GCPManagedMachinePoolSpec](#gcpmanagedmachinepoolspec)
- [GCPManagedMachinePoolTemplateResourceSpec](#gcpmanagedmachinepooltemplateresourcespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `effect` _[TaintEffect](#tainteffect)_ | Effect specifies the effect for the taint. |  | Enum: [NoSchedule NoExecute PreferNoSchedule] <br /> |
| `key` _string_ | Key is the key of the taint |  |  |
| `value` _string_ | Value is the value of the taint |  |  |


#### TimeWindow



TimeWindow represents an arbitrary window of time.



_Appears in:_
- [MaintenancePolicy](#maintenancepolicy)
- [RecurringMaintenanceWindow](#recurringmaintenancewindow)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `startTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#time-v1-meta)_ | StartTime represents the time that the window first starts. |  |  |
| `endTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.36/#time-v1-meta)_ | EndTime represents the time that the window ends. This is ignored if using tracking as GKE computes it. |  | Optional: \{\} <br /> |
| `maintenanceExclusionOption` _[MaintenanceExclusionOption](#maintenanceexclusionoption)_ | MaintenanceExclusionOption represents the maintenance exclusion scope for which<br />upgrades are blocked by the exclusion. |  | Enum: [no-upgrades no-minor-upgrades no-minor-or-node-upgrades] <br />Optional: \{\} <br /> |
| `endTimeBehavior` _[EndTimeBehavior](#endtimebehavior)_ | EndTimeBehavior represents an event on which to end a time window rather than a specific time |  | Enum: [until-end-of-support] <br />Optional: \{\} <br /> |


#### VirtualizedTrustedPlatformModulePolicy

_Underlying type:_ _string_

VirtualizedTrustedPlatformModulePolicy represents the virtualized trusted platform module configuration for the GCP machine.



_Appears in:_
- [GCPShieldedInstanceConfig](#gcpshieldedinstanceconfig)

| Field | Description |
| --- | --- |
| `Enabled` | VirtualizedTrustedPlatformModulePolicyEnabled enables the virtualized trusted platform module configuration for the GCP machine.<br /> |
| `Disabled` | VirtualizedTrustedPlatformModulePolicyDisabled disables the virtualized trusted platform module configuration for the GCP machine.<br /> |


#### WorkloadIdentityConfig



WorkloadIdentityConfig allows workloads in your GKE clusters to impersonate Identity and Access Management (IAM)
service accounts to access Google Cloud services.



_Appears in:_
- [ClusterSecurity](#clustersecurity)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `workloadPool` _string_ | WorkloadPool is the workload pool to attach all Kubernetes service accounts to Google Cloud services.<br />Only relevant when enabled is true |  | Required: \{\} <br /> |


#### WorkloadMetadataMode

_Underlying type:_ _string_

WorkloadMetadataMode is the mode for how to expose metadata to workloads running on the node pool.

_Validation:_
- Enum: [GKE_METADATA GCE_METADATA]

_Appears in:_
- [NodeSecurityConfig](#nodesecurityconfig)

| Field | Description |
| --- | --- |
| `GKE_METADATA` | WorkloadMetadataModeGKEMetadata enables the GKE Metadata Server on the node.<br /> |
| `GCE_METADATA` | WorkloadMetadataModeGCEMetadata exposes the Compute Engine metadata server to the node.<br /> |


