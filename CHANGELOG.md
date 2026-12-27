# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).


## [Unreleased]

## [0.15.0] - 2026-12-27

### Changed
- Upgrade `github.com/crossplane/upjet/v2` from `v2.4.0` to `v2.5.1`, `github.com/crossplane/crossplane-runtime/v2` from `v2.2.0` to `v2.4.0`, and `github.com/crossplane/crossplane-tools` to `v0.0.0-20260719174105-143db97a7fb5`, adding direct dependency `github.com/crossplane/crossplane/apis/v2 v2.4.1` while keeping Go `1.26.11` (#200).
- Migrate Crossplane common API imports from `crossplane-runtime/v2/apis/common/{v1,v2}` to `github.com/crossplane/crossplane/apis/v2/core/v2` and regenerate all managed resource Go APIs and CRDs, adding `status.lastHandledReconcileAt` (#200).

## [0.14.0] - 2026-12-27

### Changed
- Switch the container base image from `alpine:3.21.2` to `gcr.io/distroless/static-debian13:nonroot` pinned by multi-arch digest to eliminate open Alpine OS CVEs (#199). The runtime container no longer includes `sh`, `bash`, or `apk`. Custom OpenStack CAs continue to work via `cacert_file` or `SSL_CERT_FILE`, and interactive pod debugging works via `kubectl debug`.
- Track Docker base image digest updates weekly in Dependabot (#199).
- Update `google.golang.org/grpc` from `v1.83.2` to `v1.86.0` (#194) and `golang.org/x/sync` from `v0.24.0` to `v0.25.0` (#193).

### Fixed
- Avoid a race on `xpkg-cleaned-examples` during parallel multi-platform package builds (#198).

## [0.13.0] - 2026-12-25

### Changed
- Update `terraform-provider-openstack` from `v3.4.0` to `v3.6.0` and regenerate provider schema, APIs, and CRDs (including new fields across BlockStorage, Compute, ContainerInfra, DNS, Identity, KeyManager, LoadBalancer, Networking, SharedFileSystem, and VPNaaS resources, as well as optional `externalPort`/`internalPort` in favor of port ranges on `PortForwardingV2`) (#192).
- Update Go to `1.26` (`1.26.11` in `go.mod`, CI, and package publishing workflows) and `golangci-lint` to `v2.16.0` (#192).
- Update `github.com/gophercloud/gophercloud/v2` from `v2.8.0` to `v2.16.0` (#189).
- Update `github.com/hashicorp/terraform-json` from `v0.27.2` to `v0.29.0` (#187).
- Update Kubernetes libraries (`k8s.io/api`, `k8s.io/apimachinery`, `k8s.io/apiextensions-apiserver`, `k8s.io/client-go`) to `v0.35.12` (#195, #196, #197).
- Ignore standalone `k8s.io/*` minor/major updates in Dependabot so Kubernetes library minor upgrades stay aligned with `upjet`/`controller-runtime`.

## [0.12.1] - 2026-12-24

### Fixed
- Accept map-valued `endpoint_overrides` as a JSON object in the provider credentials. Credentials were decoded as `map[string]string`, so a nested object failed with `cannot unmarshal object into Go value of type string` (#178).
- Treat `null` credential values as empty strings again, so existing credentials with null fields keep working (#180).
- Ignore the host-migration related fields on `InstanceV2` and `PortV2` so a host migration no longer shows up as drift (#182).

### Changed
- Update dependencies: Kubernetes libraries to v0.35.3, `crossplane-runtime` to v2.2.0, `upjet` to v2.4.0, `terraform-plugin-sdk` to v2.40.0 and `grpc` to v1.82.1. Generated code is regenerated, and webhooks are now registered from `main` through `SetupWebhookWithManager` when `--certs-dir` is set (#185).
- Merge Dependabot patch updates automatically (#183).

## [0.12.0] - 2026-10-27

### Added
- Add `blockDevice[].imageName`, `imageNameRef`, and `imageNameSelector` support to cluster-scoped and namespaced `InstanceV2` resources for boot-from-volume (#177). Image names are resolved through Glance at creation time, so direct-name manifests do not require image UUIDs or an `ImageV2` managed resource. Local-disk boot (`destinationType: local`) still requires a top-level `imageId` or `imageName`.

### Changed
- Include provider configuration packages in standard unit-test and coverage runs.

## [0.11.1] - 2026-10-23

### Fixed
- Reuse authenticated OpenStack clients across reconciliations with identical provider credentials, reducing Keystone authentication requests. Failed authentication is retried on the next reconciliation, cached clients expire before their tokens and are invalidated on HTTP 401, and shared reauthentication is limited to 30 seconds. Swift authentication remains uncached.

## [0.11.0] - 2026-10-07

### Added
- Add `domainIdRef` and `domainIdSelector` cross-reference support to identity resources (#176)

## [0.10.0] - 2026-07-27

### Added
- Add `floatingIpRef` and `floatingIpSelector` cross-reference support to `FloatingipAssociateV2` (#173)
- Add `portIdRef` and `portIdSelector` cross-reference support to `RouterInterfaceV2` (#172)

### Changed
- Bump `k8s.io/apimachinery` from `0.35.1` to `0.35.2`
- Remove jan-di as project maintainer (#175)

## [0.9.0] - 2026-03-10

### Added
- Add support for the ChangeLogs alpha feature

### Changed
- Remove concurrency limit for golangci-lint in CI pipeline
- Update to golang v1.25.0
- Update to k8s.io v0.35.1
- Update to terraform-json v0.27.2
- Update to terraform-provider-openstack v3.4.0
- Update other dependencies

### Fixed
- Fix Resizeloop when changing flavor of compute instance (#101)

## [0.8.0] - 2026-01-13

### Added

- Support Crossplane 2.x
- Add SafeStart Capability for all managed resources
- Add support for namespaced managed resources (`*.openstack.m.crossplane.io`)
- Reenable mirroring to Upbound Registry (images are now also available at `xpkg.upbound.io/crossplane-contrib/provider-openstack`)

### Changed

- Update terraform-provider-openstack to `v3.3.2`
- Update to golang `v1.24.7`
- Update to upjet `v2.2.0`
- Update crossplane runtime to `v2.1.0`
- Update golang dependencies
- Update golangci-lint to `2.6.1`

### Removed

- Dropped support for external secret stores, as removed upstream by Crossplane

## [0.8.0-rc.1] - 2026-01-05

### Added
- Support Crossplane 2.x
- Add SafeStart Capability for all managed resources
- Add support for namespaced managed resources (`*.openstack.m.crossplane.io`)

### Changed

- Update terraform-provider-openstack to `v3.3.2`
- Update to golang `v1.24.7`
- Update to upjet `v2.2.0`
- Update crossplane runtime to `v2.1.0`
- Update golang dependencies
- Update golangci-lint to `2.6.1`

### Removed

- Dropped support for external secret stores, as removed upstream by Crossplane

## [0.7.2] - 2025-07-02

### Fixed

- Fix reconcile issues related to handling the insecure flag in the OpenStack provider configuration.

## [0.7.1] - 2025-06-18

### Fixed

- Fix wrong reference from Neutron Subnets to Networks (#137)
- Use correct sdk for terraform-provider-openstack `v3.0.0` (Fix in 0.7.0 was not enough)

## [0.7.0] - 2025-05-22

### Changed

- Update golang dependencies
- Update to golang `v1.23.9`

### Fixed

- Use correct sdk for terraform-provider-openstack `v3.0.0`

## [0.6.0] - 2025-04-17

This release upgrades the internally used terraform-provider-openstack from v1 to v3. This includes removals of many fields that were previously deprecated. If you didn't use any deprecated fields, this upgrade should break non of your workloads.

View the [upstream changelogs](https://github.com/terraform-provider-openstack/terraform-provider-openstack/blob/main/CHANGELOG.md#300--25-september-2024-) for detailed changes between `v1.54.1` and `v3.0.0`.

### Changed

- Update terraform-provider-openstack to `v3.0.0`

### Removed

- Removed support for deprecated `openstack_compute_floatingip_associate_v2` resource. Use `openstack_networking_floatingip_associate_v2` instead.
- Removed support for deprecated `openstack_compute_floatingip_v2` resource. Use `openstack_networking_floatingip_v2` instead.
- Removed support for deprecated `openstack_compute_secgroup_v2` resource. Use `openstack_networking_secgroup_v2` instead.

## [0.5.0] - 2025-03-24

### Migration from 0.4.0

- In compliance with the Community Extension Projects Policies, we moved the provider to the new crossplane package registry. The provider will be available at `xpkg.crossplane.io/crossplane-contrib/provider-openstack`. The previously published packages in the Upbound Marketplace will no longer be updated but kept there for backwards compatbility.

### Added

- All remaining config parameters that are supported via [terraform-provider-openstack](https://registry.terraform.io/providers/terraform-provider-openstack)
- Made it easier to configure authentication by not requiring so many fields.
- Migrated to Upjets new No-Fork/Provider v2 SDK Architecture. The provider now does not ship with Terraform CLI anymore.
- Added many cross resource references (autmatically generated from Terraform provider schema)
- Add native metrics for managed resources (see [Upjet 1.3.0](https://github.com/crossplane/upjet/v2/releases/tag/v1.3.0) for more details)

### Changed

- Update terraform-provider-openstack to `v1.54.1`
- Update Terraform CLI to `v1.5.7`
- Update provider to golang v1.23
- Update upjet to v1.4.0
- Update crossplane runtime to 1.16
- Update various other go dependencies
- Modernize CI Pipeline
- Rebase dockerfle to alpine 3.12

### Removed

- Removed Terraform CLI specific metrics, as there is no Terraform CLI involved anymore

## [0.4.0] - 2024-06-11

### Added

- Support setting a custom CA certificate for the OpenStack API
- Add cross references for security groups on InstanceV2 resources (Thanks @etesami)
- Option to specify "insecure" option (Thanks @FCosta999)

## [0.3.0] - 2023-12-04

See Migration Guide

### Added

- Support for Beta Management Policies (Granular Management Policies available since Crossplane 1.14) and initProvider
- Added all reminaing resources provided by terraform-provider-openstack

### Changed

- **Breaking:** Change api group of all managed resources to `openstack.crossplane.io` as this provider has no official affiliations with Upbound.
- Update to upjet `v1.0.0` and its dependencies
- Updated to golang `v1.20`
- Update Terraform CLI to `v1.5.5`

### Removed

- Support for Alpha Management Policies (e.g. `ObservedOnly`)

## [0.2.0] - 2023-10-27

### Added

- Add more supported values for provider configuration, including authentication options.

### Changed

- Update terraform-provider-openstack to v1.53.0
- Update upjet and corresponding dependencies

## [0.1.x]

See [Commitlog](https://github.com/crossplane-contrib/provider-openstack/commits/release-v0.1)

# Migration

## 0.2.x to 0.3.x

- Change all apiversions from `*.openstack.upbound.io` to `*.openstack.crossplane.io`. See https://docs.crossplane.io/knowledge-base/guides/import-existing-resources/.
