# Release Notes

> IMPORTANT: Update this file for each tagged release before (or as part of) CI so it accurately reflects changes delivered in that version. The CI workflow will append this file along with other extension assets to the published package.

## Unreleased

## v2.27.1 - 2026-12-31
### Fixed
- `Cluster`, `NodePool`, `IpRestriction` and `LogSubscription` (`kube`): observe
  no longer reports `external resource does not exist` for resources that
  exist. The Terraform ID is now the bare cluster, node pool or subscription id
  expected by the upstream Read; `<service_name>/<kube_id>` was only accepted by
  the importer, which is skipped since resources are reconciled in-process.
  Existing `<service_name>/...` external-names keep working and are rewritten to
  the bare id on the next observe.
- The same fix applies to `ovh_cloud_project_network_private`,
  `ovh_cloud_project_network_private_subnet`,
  `ovh_cloud_project_network_private_subnet_v2`,
  `ovh_cloud_project_database_clickhouse_user`,
  `ovh_cloud_project_database_log_subscription` and
  `ovh_dbaas_logs_output_graylog_stream`. Since v2.19.1, after a provider
  restart these kinds and the `kube` ones could be read as missing and, with
  the Create management policy, created a second time.

## v2.27.0 - 2026-12-31
### Added
Twenty-seven new managed resources, each in both the cluster-scoped
(`*.ovh.edixos.io`) and namespaced (`*.ovh.m.edixos.io`) API groups, wrapping
the resources upstream added between 2.24.0 and 2.27.0:

- `databases`: the Cloud Databases API v2 — `ManagedDatabase`
  (`ovh_cloud_managed_database`, MongoDB, MySQL, PostgreSQL or Valkey) with
  `ManagedDatabaseDatabase`, `ManagedDatabaseUser`,
  `ManagedDatabaseMongodbUser`, `ManagedDatabasePostgresqlUser`,
  `ManagedDatabaseValkeyUser`, `ManagedDatabasePostgresqlConnectionPool`,
  `ManagedDatabaseIntegration`, `ManagedDatabaseLogSubscription`,
  `ManagedDatabasePrometheus` and `ManagedDatabaseMongodbPrometheus`, and
  `ManagedAnalytics` (`ovh_cloud_managed_analytics`, ClickHouse, Grafana,
  Kafka, Kafka Connect, Kafka MirrorMaker or OpenSearch) with
  `ManagedAnalyticsClickhouseDatabase`, `ManagedAnalyticsClickhouseUser`,
  `ManagedAnalyticsOpensearchUser`, `ManagedAnalyticsUser`,
  `ManagedAnalyticsIntegration`, `ManagedAnalyticsLogSubscription` and
  `ManagedAnalyticsPrometheus`. The `*Prometheus` kinds turn on the
  Prometheus endpoint of a service and write its password to the connection
  secret. `serviceId`
  resolves by reference or selector to the parent `ManagedDatabase` or
  `ManagedAnalytics`; on `ManagedDatabasePostgresqlConnectionPool`,
  `databaseId` and `userId` resolve to `ManagedDatabaseDatabase` and
  `ManagedDatabasePostgresqlUser`.
- `storage`: `ObjectBucketLifecycle`, `ObjectBucketReplication` and
  `ObjectBucketReplicationJob` (`ovh_cloud_storage_object_bucket_lifecycle`,
  `_replication`, `_replication_job`), whose `bucketId` resolves to an
  `ObjectBucket`, and `SwiftContainer` (`ovh_cloud_storage_swift_container`).
- `network`: `PrivateEndpoint` (`ovh_cloud_private_endpoint`); `networkId` and
  `subnetId` resolve to a `PrivateVrackNetwork` and a `PrivateVrackSubnet`.
- `dedicated`: `CloudUser` and `CloudUserObjectRight`
  (`ovh_dedicated_cloud_user`, `ovh_dedicated_cloud_user_object_right`), for
  Hosted Private Cloud users.
- `email`: `DomainFilter` (`ovh_email_domain_filter`).

### Fixed
- New `Instance` resources are created instead of failing their first
  observe with `cannot unmarshal array into Go value of type
  ovh.CloudInstanceAPIResponse`. Before the instance exists its id is empty,
  so the upstream Read fetched the whole collection (`.../compute/instance/`)
  instead of one instance. Until the resource is created, the provider now
  reads a placeholder id that OVH answers with a 404, so Create proceeds. The
  same applies to every kind whose upstream Read builds its URL from the id:
  - `databases`: every `ManagedDatabase*` and `ManagedAnalytics*` kind except
    the `*Prometheus` ones.
  - `cloud`: `Instance`, `InstanceGroup`, `InstanceSnapshot`, `FloatingIP`,
    `SecurityGroup`, `Loadbalancer`, `LoadbalancerListener`,
    `LoadbalancerL7Policy`, `LoadbalancerPool`, `LoadbalancerPoolMember`,
    `ProjectInstanceSnapshot`, `ProjectRancher`, `ProjectSSHKey` and
    `ProjectVolumeBackup`; `gateway` `CloudGateway`; `lb`
    `ProjectLoadbalancer`.
  - `network`: `PrivateEndpoint`, `PrivateVrackNetwork`,
    `PrivateVrackSubnet` and `ProjectRegionNetwork`.
  - `storage`: `BlockVolume`, `BlockVolumeBackup`, `BlockVolumeSnapshot`,
    `FileShare`, `FileShareACL`, `FileShareNetwork`, `FileShareSnapshot`,
    `ObjectBucket`, `ObjectBucketReplicationJob`, `SwiftContainer`,
    `EFSShare`, `EFSShareACL`, `EFSShareSnapshot`, `ProjectFileStorageShare`
    and `ProjectFileStorageShareNetwork`.
  - `kms`: `KeyManagerContainer`, `KeyManagerSecret`, `Okms`, `Credential`
    and `ServiceKey`; `okms` `ServiceKeyJwk`.
  - `email` `DomainRedirection`, `vrack` `VrackServicesOrder`, `iam`
    `IAMLogSubscription`, `me` `APILogSubscription` and
    `AuditLogSubscription`.

  Resources that already exist keep their external-name and are not
  affected.
- Leftover debug prints no longer reach stdout on every observe, and the
  standard library logs of the in-process OVH Terraform provider go through
  the provider logger: `[TRACE]` and `[DEBUG]` lines only show with `--debug`
  (#71).
- Known vulnerabilities reachable from the provider are fixed: Go 1.27.5
  fixes GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051
  and GO-2026-7052 in the standard library, `golang.org/x/net` v0.64.0 fixes
  GO-2026-7051 and GO-2026-7052, and `github.com/go-openapi/swag/yamlutils`
  v0.29.3 fixes GO-2026-7138.
- Deleting a managed resource no longer gets stuck when its external resource
  is already gone. From 2.24.0 the OVH Terraform provider treats a 404 as
  "deleted" for about 60 resources, among them `ovh_iam_resource_group` and
  `ovh_cloud_project_user_s3_credential`
  ([ovh/terraform-provider-ovh#1528](https://github.com/ovh/terraform-provider-ovh/pull/1528)).
  On Crossplane 2.4.x, an `IAMResourceGroup` delete could stay stuck after a
  finalizer-removal conflict, because the next reconcile read the deleted
  group and 2.23.0 returned the 404 as an error.
- A healthy managed resource whose observed state does not change no longer
  gets a new `Synced` condition `lastTransitionTime` on every poll, so its
  status update leaves the object unchanged and the API server makes no write
  (no `resourceVersion` bump, no watch event). The provider still sends the
  status update each poll. upjet sets `ReconcileSuccess` with
  `observedGeneration` 0 in both async Observe paths, then the managed
  reconciler sets it with the real generation. `Condition.Equal` in
  `github.com/crossplane/crossplane/apis/v2` (`core/v2/condition.go`, pulled in
  by crossplane-runtime v2.4.4, originally
  [crossplane-runtime#906](https://github.com/crossplane/crossplane-runtime/pull/906))
  now treats `observedGeneration` 0 as matching, so the two compare equal. The
  upjet root cause is still open as
  [upjet#591](https://github.com/crossplane/upjet/issues/591).
- Resources whose `status.atProvider` changes between polls still write on
  every poll. For example a `ProjectStorage` bucket with changing contents
  updates `objects`, `objectsCount` and `objectsSize`; `hideObjects: true`
  drops the `objects` list.

### Changed (breaking)
- crossplane-runtime moves from v2.1.0 to v2.5.1, upjet from v2.2.0 to
  v2.5.1, controller-runtime from v0.22.0 to v0.25.2, controller-tools from
  v0.18.0 to v0.23.0, the Kubernetes libraries from v0.35.0 to v0.37.2 and
  apiextensions-apiserver from v0.34.0 to v0.37.2. The provider now depends on
  `github.com/crossplane/crossplane/apis/v2` v2.5.0.
- Go API: the `SchemeBuilder` of `apis/{cluster,namespaced}/{v1alpha1,v1beta1}`
  is now a `k8s.io/apimachinery` `runtime.SchemeBuilder` instead of the
  controller-runtime `scheme.Builder`, deprecated in controller-runtime
  v0.25; each package also exports `AddToScheme`. In `databases/v1alpha1`,
  the `Targets*` types of `ProjectDatabasePrometheus` are renamed
  `ProjectDatabasePrometheusTargets*`, as the new `*Prometheus` kinds have
  `targets` too. The CRDs are unchanged.
- Go API: the core Crossplane types (`Reference`, `Selector`,
  `SecretKeySelector`, `ManagedResourceSpec`, ...) now come from
  `github.com/crossplane/crossplane/apis/v2/core/v2` instead of
  `github.com/crossplane/crossplane-runtime/v2/apis/common/{v1,v2}`, which no
  longer exists. The embedded fields are renamed too: `Status.ResourceStatus`
  becomes `Status.ManagedResourceStatus` on every managed resource, and
  `Spec.ResourceSpec` becomes `Spec.ClusterManagedResourceSpec` on
  cluster-scoped ones. Only Go code importing `apis/{cluster,namespaced}/...`
  directly needs to change.

### Changed
- Every managed resource CRD, in both API groups, gains the optional
  `status.lastHandledReconcileAt` field, inherited from the Crossplane core
  `ObservedStatus` type. crossplane-runtime records the last handled
  `crossplane.io/reconcile-requested-at` token there only for resources that
  implement `Get/SetLastHandledReconcileAt`, and the generated provider-ovh
  types do not, so the provider leaves it empty. The change is additive:
  existing manifests and stored objects are unaffected.
- Go moves from 1.27.3 to 1.27.5, which fixes GO-2026-6859 in `net/http` and
  the standard library vulnerabilities listed under Fixed.
- Upgrade OVH Terraform provider from 2.23.0 to 2.27.0. See the upstream
  release notes for
  [2.24.0](https://github.com/ovh/terraform-provider-ovh/releases/tag/v2.24.0),
  [2.25.0](https://github.com/ovh/terraform-provider-ovh/releases/tag/v2.25.0),
  [2.26.0](https://github.com/ovh/terraform-provider-ovh/releases/tag/v2.26.0) and
  [2.27.0](https://github.com/ovh/terraform-provider-ovh/releases/tag/v2.27.0).
- `BlockVolume`: `size` is no longer required with `createFrom.backupId` or
  `createFrom.snapshotId`; the volume then gets the size of the source.
- `ManagedDatabase` and `ManagedAnalytics`: a change of `network.networkId` or
  `network.subnetId` now fails instead of recreating the service, which lost
  its data.
- The end-to-end tests install Crossplane 2.5.0.
- New optional fields on existing kinds: `Instance` `volumes` (each volume with
  a `DATA` or `BOOT` role), `PrivateVrackSubnet` `hostRoutes`, `ObjectBucket`
  `objectLock.status` and `objectLock.retentionYears`, `CephUser`
  `discardKey` and `FileShareNetwork` `availabilityZone`; new status fields
  on `ContainerRegistry` (`oidcCallbackUri`), `BlockVolumeBackup` and
  `FileShare`.
- `FileShareNetwork`: `networkId` is no longer required; the network of
  `subnetId` is used when it is omitted.
- `ServerReinstallTask` (`ovh_dedicated_server_reinstall_task`) moves to
  state schema version 1: upstream upgrades states saved before
  `storage.erase` existed with `erase = true`.

### Deprecated
- Upstream deprecates the `ovh_cloud_project_*` Public Cloud resources in
  favor of the `ovh_cloud_*` ones, and
  `ovh_cloud_project_storage_object_bucket_lifecycle_configuration` and
  `ovh_cloud_project_storage_replication_job` in favor of
  `ovh_cloud_storage_object_bucket_lifecycle` and
  `ovh_cloud_storage_object_bucket_replication_job`. The matching kinds here
  keep working unchanged. The
  [Public Cloud resources migration guide](https://registry.terraform.io/providers/ovh/ovh/latest/docs/guides/public_cloud_resources_migration)
  maps each of them to its replacement.

### Upgrade notes
- Requires Crossplane v2.0 or later. Verified with a fresh install on
  Crossplane 2.0.2 and an in-place upgrade from v2.23.1 on Crossplane 2.1.3
  and 2.4.2, where the new package is a drop-in replacement.
- crossplane-runtime now adds the `finalizer.providerconfigusage.crossplane.io`
  finalizer to the ProviderConfigUsage of each managed resource it reconciles,
  so a ProviderConfig stays protected while its managed resources are being
  deleted
  ([crossplane-runtime#1113](https://github.com/crossplane/crossplane-runtime/pull/1113)).
  Earlier provider-ovh releases do not know about this finalizer. After a
  rollback to one of them, usages can stay stuck on it and block ProviderConfig
  and namespace deletion. To clean up, remove the finalizer from
  `providerconfigusages.ovh.edixos.io` and
  `providerconfigusages.ovh.m.edixos.io` (the latter are namespaced).
  Rolling forward again to this release also releases them, as an
  alternative to the manual cleanup.
- controller-runtime v0.23 turns on its priority queue for all controllers by
  default. The provider does not override this.

## v2.23.1 - 2026-10-26
### Fixed
- `ProjectDatabasePostgresqlUser`: refresh no longer fails with
  `[userId] Given data (...) is not valid for type uuid`. The Terraform ID
  is now the bare user id expected by the upstream Read; existing
  `<service_name>/<cluster_id>/<user_id>` external-names keep working and are
  rewritten to the bare id on the next observe. The provider-side orphan
  lookup is removed: since 2.23.0 the upstream create recovers a user left by
  a 409/500 by name (#53).
- `Firewall` and `FirewallRule` (`additionalip`): a 404 from OVH on the
  first observe now means "does not exist", so Create proceeds instead of
  failing forever. The identity is rebuilt from `ip`/`ipOnFirewall`
  (`/sequence` for rules), which fixes `cannot find id in tfstate` when
  adopting an existing firewall (#66).

## v2.23.0 - 2026-10-26
### Added
Sixteen new managed resources, each in both the cluster-scoped
(`*.ovh.edixos.io`) and namespaced (`*.ovh.m.edixos.io`) API groups, wrapping
the resources upstream added between 2.20.0 and 2.23.0:

- `cloud`: `InstanceSnapshot` (`ovh_cloud_instance_snapshot`); `instanceId`
  resolves by reference or selector to an `Instance`.
- `cloud`: the new Octavia load balancer API — `Loadbalancer`,
  `LoadbalancerListener`, `LoadbalancerPool`, `LoadbalancerPoolMember` and
  `LoadbalancerL7Policy` (`ovh_cloud_loadbalancer*`). `loadbalancerId`,
  `listenerId`, `poolId`, `defaultPoolId` and `redirectPoolId` resolve by
  reference or selector to the matching kind. The pre-existing
  `ProjectLoadbalancer` (`lb`) is untouched.
- `storage`: `ObjectBucket` (`ovh_cloud_storage_object_bucket`).
- `clouddiskarray`: `CephPool` and `CephUser` (`ovh_dedicated_ceph_pool`,
  `ovh_dedicated_ceph_user`).
- `dedicatedserver`: `ServerVirtualMac` (`ovh_dedicated_server_virtual_mac`).
- `email`: `DomainDKIM` and `DomainRedirection` (`ovh_email_domain_dkim`,
  `ovh_email_domain_redirection`).
- `iam`: `IAMLogSubscription` (`ovh_iam_log_subscription`).
- `me`: `APILogSubscription` and `AuditLogSubscription`
  (`ovh_me_api_log_subscription`, `ovh_me_logs_audit_log_subscription`).
- `privatesql`: `PrivatedatabaseWebhostingNetwork`
  (`ovh_hosting_privatedatabase_webhosting_network`).

### Changed
- Upgrade OVH Terraform provider from 2.19.0 to 2.23.0. See the upstream
  release notes for
  [2.20.0](https://github.com/ovh/terraform-provider-ovh/releases/tag/v2.20.0),
  [2.21.0](https://github.com/ovh/terraform-provider-ovh/releases/tag/v2.21.0),
  [2.22.0](https://github.com/ovh/terraform-provider-ovh/releases/tag/v2.22.0) and
  [2.23.0](https://github.com/ovh/terraform-provider-ovh/releases/tag/v2.23.0).
- New optional fields on existing kinds, among them `BlockVolume`
  `encryption.kms` (customer-managed key), `FileShare` `encryption` and
  `createFrom.snapshotId`, `Instance` `userData`, `Oauth2Client`
  `discardClientSecret`, `Cluster` (`kube`) `disablePublicNetworking`,
  `FirewallRule` `destinationPortRange`/`sourcePortRange` and
  `ServerReinstallTask` `customizations.appToInstall`/`storage.erase`.
- `FileShare`: `shareType` and `size` are no longer required, since a share
  created from a snapshot inherits them.
- Behaviour fixes inherited from upstream, notably: `Instance` updates send
  every mutable field, so they no longer detach networks, volumes and shares;
  `ProjectDatabase` switches `networkId`/`subnetId` in place; Kafka topic
  settings update in place; `ProjectDatabase` no longer shows a permanent
  `advancedConfiguration` diff.
- Go moves from 1.25.13 to 1.27.3, as required by the upstream provider, and
  golangci-lint from 2.5.0 to 2.15.0.
- upjet renamed a few generated Go types to disambiguate them from the new
  kinds — in the `cloud` API group, `ProjectStorage`'s `RulesParameters`
  becomes `ReplicationRulesParameters`, and `Quota`'s `LoadbalancerParameters`
  becomes `AvailableProfilesLoadbalancerParameters` (`LoadbalancerParameters`
  now belongs to the new `Loadbalancer` kind). JSON field names are unchanged,
  so CRD schemas and existing manifests are unaffected; only Go code importing
  `apis/{cluster,namespaced}/...` directly needs updating.

### Fixed
- `User` (`cloud`) uses the bare user ID as external-name and Terraform ID, so
  imported users observe and created users survive a provider restart. Legacy
  `service_name/user_id` external-names are normalized.

### Removed (breaking)
None. No upstream resource or field was removed between 2.19.0 and 2.23.0, and
no resource bumped its state schema version.

## v2.19.1 - 2026-09-03

> [!WARNING]
> Tracks the same upstream OVHcloud Terraform provider as v2.19.0. Despite the
> patch version, this release contains breaking CRD schema changes. Read the
> section below before upgrading.

### ⚠️ Changed (breaking)
- SDK-backed resources now reconcile in-process instead of shelling out to the
  Terraform CLI, and the CLI and the bundled native provider are no longer
  present in the image. Reconciliation no longer writes a workspace to disk or
  runs `terraform init`, so the provider needs neither a writable working
  directory nor registry network access at runtime.
- Integer-valued fields are now declared as `type: integer` in the CRD schemas
  rather than `type: number`, across 506 properties. `terraform providers
  schema -json` renders Terraform's `TypeInt` as `number`, which is what the
  generated schemas previously carried; none of the affected fields are ever
  fractional, so this is a correction rather than a behaviour change. The real
  break is in the generated Go types, where the corresponding fields move from
  `*float64` to `*int64`. ⚠️ **Action required** only if you import
  `apis/{cluster,namespaced}/...` directly; manifests and stored objects are
  unaffected.
- `x-kubernetes-map-type: granular` is no longer set on the string maps
  `User.openstackRc` (`cloud`, in `forProvider`, `initProvider` and
  `atProvider`) and `PrivateNetwork.regionsOpenstackIds` (`network`), in both
  the cluster-scoped and namespaced API groups — 8 paths in total. Those maps
  are now atomic for server-side apply: a client that applies the map takes
  ownership of it whole, so two appliers can no longer each own individual keys
  and a partial apply replaces the map rather than merging into it.
- `vrack`: `CloudProject` now carries a CEL validation rule making
  `spec.forProvider.projectId` required whenever `managementPolicies` includes
  `Create`, `Update` or `*`. ⚠️ **Action required:** existing objects that do
  not set `projectId` (or `spec.initProvider.projectId`) and have either policy
  will be rejected on their next update until the field is filled in. Find
  affected objects before upgrading:

  ```bash
  # cluster-scoped
  kubectl get cloudprojects.vrack.ovh.edixos.io -o json \
    | jq -r '.items[]
        | select((.spec.forProvider.projectId // .spec.initProvider.projectId) == null)
        | .metadata.name'

  # namespaced
  kubectl get cloudprojects.vrack.ovh.m.edixos.io -A -o json \
    | jq -r '.items[]
        | select((.spec.forProvider.projectId // .spec.initProvider.projectId) == null)
        | "\(.metadata.namespace)/\(.metadata.name)"'
  ```

### Fixed
- SDKv2 resources now receive a configured provider meta. upjet passes
  `terraform.Setup`'s `Meta` straight through to the resource CRUD functions on
  the SDKv2 path and never populates it itself, unlike the Framework path where
  it configures the provider from `Setup.Configuration`. Every OVH SDKv2
  resource begins with `meta.(*Config)`, so without this all SDK-backed
  resources fail their first `Observe`. Configured metas are cached per
  ProviderConfig and effective configuration, because configuring the provider
  runs `Config.loadAndValidate` and calls `GET /auth/details`; caching keeps
  that to one call rather than one per `Connect`. A rotated OAuth access token
  produces a new cache key, so a cached meta is never reused with credentials
  that have since changed.

### Security
- Remediated the vulnerabilities Trivy reported against the v2.19.0 image. Go
  moves from 1.25.6 to 1.25.13, the Alpine runtime from 3.17.1 (end of life) to
  3.24.1, and the affected Go dependencies to patched versions. A Trivy scan of
  the resulting image reports no HIGH or CRITICAL findings, and `govulncheck`
  reports the provider code as affected by none.

  `golang.org/x/crypto/openpgp` is still flagged module-wide as GO-2026-5932.
  There is no fixed version, and the affected package is neither imported nor
  called by this provider.

  The build-time Terraform pin moves from 1.8.1 to 1.15.9. It is used only to
  generate `config/schema.json` and is not shipped; regenerating with 1.15.9
  produces byte-identical output, so no CRD changes follow from it.

### Thanks
Both of the changes in this release came from the community.

- 🎉 **@VeSeWe** made their **first contribution** in
  [#63](https://github.com/edixos/provider-ovh/pull/63), the security
  remediation — Go, Alpine and dependency updates that take the image to zero
  HIGH and CRITICAL Trivy findings. Welcome, and thank you.
- **@ekarlso** contributed [#65](https://github.com/edixos/provider-ovh/pull/65),
  the move to in-process reconciliation and the removal of the Terraform CLI
  from the image, and followed up with the SDKv2 provider meta fix and its
  cache. Thanks as always.

## v2.19.0 - 2026-08-08
### Added
- `cloud`: `Instance` — new managed resource in both the cluster-scoped
  (`cloud.ovh.edixos.io`) and namespaced (`cloud.ovh.m.edixos.io`) API groups,
  wrapping the new upstream `ovh_cloud_instance` resource. It covers `flavorId`
  (resizes in place), `imageId`, `powerState` (`ACTIVE`, `SHUTOFF`, `SHELVED`),
  `networks` (public Ext-Net auto-assign, or a private `networkId` + `subnetId`),
  `securityGroupIds`, `volumeIds` and `shares`. `groupId` resolves by reference
  or selector to an `InstanceGroup`, and `sshKeyName` to an `SSHKey`.

  Note that changing `imageId` rebuilds the instance and **wipes the root disk**,
  and that `availabilityZone`, `groupId` and `sshKeyName` are immutable.
  Omitting `securityGroupIds` applies the project's `default` security group;
  an explicit empty list applies none, so the instance accepts no inbound
  traffic.
- `cloud`: `InstanceGroup` — new managed resource in both API groups, wrapping
  `ovh_cloud_instance_group`. A placement group with an `AFFINITY` or
  `ANTI_AFFINITY` `policy`. The group is immutable: changing `name`, `region` or
  `policy` replaces it. Membership is set only through an `Instance`'s `groupId`,
  never from this resource.

This is the first of the two OVHcloud instance APIs to be exposed here as a
distinct CRD: the pre-existing `ProjectInstance` (`ovh_cloud_project_instance`)
is untouched and keeps its own schema.

### Changed
- Upgrade OVH Terraform provider from 2.18.0 to 2.19.0.
- `KeyManagerSecret`: upstream now normalizes `secretType`, `algorithm` and
  `mode` to upper case to match the API, so lower-case values no longer produce
  a permanent diff. CRD change is documentation-only.
- `ProjectStorage` accepts `DEEP_ARCHIVE`, `GLACIER`, `GLACIER_IR`,
  `INTELLIGENT_TIERING` and `ONEZONE_IA` as a replication rule `storageClass`,
  and `ProjectStorageLifecycleConfiguration` accepts `DEEP_ARCHIVE` and
  `GLACIER_IR` for a noncurrent version transition. Both are validated upstream,
  not in the CRD schema, so no CRD change accompanies this.
- `CloudGateway` reports the failing task reason when a gateway ends in `ERROR`,
  instead of a generic unexpected-state message.
- `BlockVolume` keeps unset `createFrom` attributes null rather than `""`, which
  removes the inconsistent-result errors seen on create.
- Several generated Go types in the `cloud` API group were renamed by upjet to
  disambiguate them from the new `Instance`/`InstanceGroup` types — for example
  `MembersObservation` → `LoadbalancerMembersObservation` and
  `FlavorParameters` → `ProjectInstanceFlavorParameters`. The JSON field names
  are unchanged, so the CRD schemas and existing manifests are unaffected; only
  Go code importing `apis/{cluster,namespaced}/cloud/v1alpha1` directly needs
  updating.

### Removed (breaking)
None. No upstream resource or field was removed in 2.19.0.

## v2.18.0 - 2026-08-01
### Added
- `storage`: `FileShareACL` — new managed resource in both the cluster-scoped
  (`storage.ovh.edixos.io`) and namespaced (`storage.ovh.m.edixos.io`) API groups,
  wrapping the new upstream `ovh_cloud_storage_file_share_acl` resource. It grants
  one IP or CIDR (`accessTo`) either `READ_WRITE` or `READ_ONLY` (`accessLevel`)
  access to a file share. `shareId` resolves by reference or selector to a
  `FileShare`. Every configurable field forces replacement, so an ACL is updated
  by recreating it.
- `BlockVolume` gains an optional `availabilityZone` field, plus
  `status.atProvider.currentState.location.availabilityZone`.

### Changed
- Upgrade OVH Terraform provider from 2.17.0 to 2.18.0.
- `BlockVolume` no longer replaces the volume when `encryption` is left unchanged —
  upstream now keeps the value from state instead of treating it as a diff.

### Removed (breaking)
Upstream removed the inline `access_rules` attribute from
`ovh_cloud_storage_file_share` in 2.18.0 and replaced it with the standalone
`ovh_cloud_storage_file_share_acl` resource. Accordingly, `FileShare` loses the
following fields in both API groups:

- `spec.forProvider.accessRules`
- `spec.initProvider.accessRules`
- `status.atProvider.accessRules`
- `status.atProvider.currentState.accessRules`

**Migration.** Declare one `FileShareACL` per rule that was previously inline.
Note that `accessRules` is not rejected after the CRDs are upgraded — it is
silently pruned by the API server, so a `FileShare` manifest left untouched will
appear to apply cleanly while its rules quietly stop being managed. Rewrite
manifests before upgrading:

```yaml
# before (v2.17.0)
spec:
  forProvider:
    accessRules:
      - accessTo: 10.0.0.0/24
        accessLevel: READ_WRITE

# after (v2.18.0)
apiVersion: storage.ovh.edixos.io/v1alpha1
kind: FileShareACL
metadata:
  name: example-acl
spec:
  forProvider:
    serviceName: <service-name>
    shareIdRef:
      name: example-share
    accessTo: 10.0.0.0/24
    accessLevel: READ_WRITE
```

Existing access rules already provisioned in OVHcloud are not deleted by this
upgrade; import them by setting `crossplane.io/external-name` to
`<serviceName>/<shareId>/<aclId>` on the new `FileShareACL`.

## v2.17.0 - 2026-07-25
### Added
Wired the remaining 31 OVHcloud Terraform resources, bringing managed-resource
coverage to the provider's full 166-resource schema (134 → 165 generated
resources per API scope). New CRDs, in both the cluster-scoped and namespaced
API groups:

- `cloud`: `FloatingIP`, `Quota`, `SecurityGroup`, `SSHKey`
- `gateway`: `CloudGateway`
- `network`: `PrivateVrackNetwork`, `PrivateVrackSubnet`
- `kms`: `KeyManagerContainer`, `KeyManagerContainerConsumer`, `KeyManagerSecret`, `KeyManagerSecretConsumer`
- `storage`: `EFS`, `BlockVolume`, `BlockVolumeBackup`, `BlockVolumeSnapshot`, `FileShare`, `FileShareNetwork`, `FileShareSnapshot`, `ProjectFileStorageShare`, `ProjectFileStorageShareNetwork`, `ProjectStorageLifecycleConfiguration`, `ProjectStorageReplicationJob`
- `databases`: `ProjectDatabaseClickhouseUser`, `ProjectDatabaseLogSubscription`
- `kube`: `LogSubscription`
- `logs`: `LogsEncryptionKey`, `LogsOutputGraylogStream`
- `me`: `IdentityUserToken`
- `email` (new group): `DomainAccount`
- `vrack`: `PublicRoutingPriority`, `VrackServicesOrder`

`IdentityUserToken` writes its `token` to the connection secret rather than
status, as the upstream attribute is marked sensitive.

### Changed
- Upgrade OVH Terraform provider from 2.13.1 to 2.17.0.

### Removed (breaking)
Upstream removed the deprecated `cassandra`, `m3db`, `m3aggregator` and `redis`
database engines in 2.17.0, along with the `ovh_cloud_project_database_ip_restriction`
resource. The following managed resources and their CRDs are therefore gone from both
the cluster-scoped (`databases.ovh.edixos.io`) and namespaced (`databases.m.ovh.edixos.io`)
API groups:
- `ProjectDatabaseIPRestriction` — declare IP restrictions directly on `ProjectDatabase` via `ipRestrictions` instead.
- `ProjectDatabaseM3DbNamespace`
- `ProjectDatabaseM3DbUser`
- `ProjectDatabaseRedisUser` — use `ProjectDatabaseValkeyUser` with a `valkey` engine cluster instead.

`ProjectDatabase` now rejects the `cassandra`, `m3db`, `m3aggregator` and `redis`
engines client-side; supported engines are `clickhouse`, `grafana`, `kafka`,
`kafkaConnect`, `kafkaMirrorMaker`, `mongodb`, `mysql`, `opensearch`, `postgresql`
and `valkey`.

### Infrastructure
- Initial setup of Marketplace extension assets (icon, readme, release notes, SBOM).
- Added CI step to run `up alpha xpkg append`.
- Link to Edixos from the marketplace readme and `meta.crossplane.io/readme`.

## v2.9.1 - 2025-11-16
### Changed
- Make up CLI install step resilient (fallback path handling).
- Ensure publish-artifacts job installs up CLI into PATH.
- Test Marketplace extension alpha append feature.

## v2.9.0 - 2025-11-15
### Changed
- Upgrade OVH Terraform provider to 2.9.0.
- Upgrade to Upjet v2 for Crossplane v2 compatibility.
- Update Terraform documentation scraper options.
- Include tags in release branch filter so v* tags trigger publish.
### Fixed
- Tag fetch failure fix in CI.
- Tag-related CI issue (#34).
- Private network reference fix.

## v1.1.0 - 2024-12-09
### Added
- New OVH resources introduced with provider upgrade.
### Changed
- Upgrade OVH Terraform provider to v1.1.0.

## v0.49.1 - 2024-09-25
### Added
- Support for using OAuth credentials.
- References to DB resources.

## v0.49.0 - 2024-09-24
### Changed
- Dependency updates.

## v0.40.1 - 2024-09-24
### Fixed
- External secret stores panic hotfix.

## v0.40.0 - 2024-03-21
### Changed
- Upgrade Terraform provider to v0.40.0.
- (Carry-over) upgrade actions from prior 0.39.0 work.

## v0.39.0 - 2024-03-16
### Changed
- Upgrade OVH Terraform provider to v0.39.0.
- Bump changed-files GitHub Action.
- Bump protobuf dependency.

## v0.37.0 - 2024-03-04
### Changed
- Upgrade OVH Terraform provider to v0.37.0.

## v0.36.1 - 2024-02-01
### Added
- Configuration example.
### Changed
- Improve README documentation.

## v0.1.4 - 2024-01-18
### Changed
- Upgrade Terraform module to version 0.36.1.
- Update private network kinds and references.

## v0.1.3 - 2024-01-09
### Added
- Rework project and user cloud resources.
### Changed
- Rename default kube resource for better naming convention.

## v0.1.2 - 2024-01-07
### Added
- Adapt container registry dependencies.

## v0.1.1 - 2024-01-06
### Added
- Update externalName for nodepools and ip restrictions.
### Changed
- Update external name for kube resource.

## v0.1.0 - 2024-01-05
### Added
- Initial codeowners configuration.

## Template For Future Releases
```
## vX.Y.Z - YYYY-MM-DD
### Added
- ...
### Changed
- ...
### Fixed
- ...
### Deprecated / Removed
- ...
```
