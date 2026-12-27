# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.1.0](https://github.com/gmpinder/terraform-provider-pangolin/compare/v2.0.0...v2.1.0) (2026-12-27)


### Features

* **resource:** add write-only auth methods for pin code, passcode, and basic header auth ([b66ce9b](https://github.com/gmpinder/terraform-provider-pangolin/commit/b66ce9b3267ed325bf2063ee5fa6cc743479a695))

## [2.0.0](https://github.com/gmpinder/terraform-provider-pangolin/compare/v1.2.0...v2.0.0) (2026-12-18)


### ⚠ BREAKING CHANGES

* **pangolin_resource:** pangolin_resource no longer accepts `http` or `protocol`; existing configs must be rewritten to set `mode`. Existing state is migrated automatically on the next plan.
* Support v1.18.0 of Pangolin

### Features

* Add pangolin_idp_oidc resource ([#6](https://github.com/gmpinder/terraform-provider-pangolin/issues/6)) ([a0edfe4](https://github.com/gmpinder/terraform-provider-pangolin/commit/a0edfe48e85d1f4b217f2826de03d7818c9ec982))
* Add users and roles properties on pangolin_resource ([c589000](https://github.com/gmpinder/terraform-provider-pangolin/commit/c589000df653dcb83bbfc8aedfe9fe79edd58240))
* **agents:** add makefile-editor primary agent ([b2f9470](https://github.com/gmpinder/terraform-provider-pangolin/commit/b2f94705122031be52e34fbc4ae532436d7a2e12))
* **ai_provider_target:** add resource for AI provider targets ([058231d](https://github.com/gmpinder/terraform-provider-pangolin/commit/058231d1082d74866f77672ba755f81ceda5c97c))
* **ai:** add AI provider, model, budget, and virtual API key constructs ([4e135fa](https://github.com/gmpinder/terraform-provider-pangolin/commit/4e135fa51db45fba6a186345e41804a77086a027))
* **api_key:** add Integration API key resource ([8b1d454](https://github.com/gmpinder/terraform-provider-pangolin/commit/8b1d4545649c9a9b637b5638718eba76f016d0d4))
* **pangolin_rule,pangolin_resource,pangolin_target,pangolin_idp,pangolin_role,pangolin_site,pangolin_site_resource:** tolerate out-of-band deletion in all resources ([59f65e8](https://github.com/gmpinder/terraform-provider-pangolin/commit/59f65e8eb423a179f356b4b61e4cc89f5142d023))
* **resource_ai_provider:** add AI provider attachment resource ([d66af3f](https://github.com/gmpinder/terraform-provider-pangolin/commit/d66af3f56fb4d65c5382983f11742f4654cc0e20))
* **resource-policy-rules,rule:** add inline-policy rule sets and guard rule parent modes ([786d9a2](https://github.com/gmpinder/terraform-provider-pangolin/commit/786d9a2df1c6418f8f39dea7dec9af4e2839d0c0))
* **resource,site_resource:** add ai_providers/ai_models attributes ([6e20f50](https://github.com/gmpinder/terraform-provider-pangolin/commit/6e20f5038ca3c860f4e8ad726da14ef03a365740))
* Support 1.26 ([97f7676](https://github.com/gmpinder/terraform-provider-pangolin/commit/97f76765519b2c7ac4b04ab524872e28b37a53aa))


### Bug Fixes

* **ai_provider:** omit unknown upstream_url on create ([22b3cee](https://github.com/gmpinder/terraform-provider-pangolin/commit/22b3cee29321ee16b11f265273b7c5bf01b1df3e))
* **api_key:** record the composite bearer token in api_key ([a6eb3e3](https://github.com/gmpinder/terraform-provider-pangolin/commit/a6eb3e35654f1c661bfb1ae0a5ebc2bad4ff4ca4))
* Get golangci-lint working again ([5374050](https://github.com/gmpinder/terraform-provider-pangolin/commit/5374050aaf70d7693611f849fcb485c53401db2a))
* **idp:** guard Read against null idp/idpOidcConfig objects ([ff0d11f](https://github.com/gmpinder/terraform-provider-pangolin/commit/ff0d11f1b4ad745b2ee752497785f3fd6915960e))
* **pangolin_resource:** migrate the resource schema from http/protocol to mode ([93b4aa5](https://github.com/gmpinder/terraform-provider-pangolin/commit/93b4aa52d76a8fcf1d328773f48efcd500c77e81))
* **pangolin_rule:** close enum, import, and documentation gaps ([37d56b9](https://github.com/gmpinder/terraform-provider-pangolin/commit/37d56b9ec2c74703cfc496b33e0eee963c389032))
* resolve golangci-lint findings and converge IDP path attributes ([18574b6](https://github.com/gmpinder/terraform-provider-pangolin/commit/18574b63355081502bf9b3ebd64fa51de9028a85))
* **resource:** bound explicit-null updates to previously-set attributes ([956ee61](https://github.com/gmpinder/terraform-provider-pangolin/commit/956ee6144c7bb6b028d788f452ad8c1bd6ebb958))
* **resource:** clear removed optional attributes on update ([6df19a1](https://github.com/gmpinder/terraform-provider-pangolin/commit/6df19a15ab13c45d5bce7b51d6f4e712d2bf939f))
* **resource:** clear server-side residue for headers, roles, users, whitelist ([c5ad87c](https://github.com/gmpinder/terraform-provider-pangolin/commit/c5ad87c3123e7882ce45324df1fc0cab210306ff))
* **resource:** correct roles-fetch error title and resolve floor-verification notes ([af3c027](https://github.com/gmpinder/terraform-provider-pangolin/commit/af3c0275ebd6d1d41b07cab0d5f11f3b5f01007b))
* **role,rule,site:** close delete-replacement, paging, and nil-guard gaps ([2925844](https://github.com/gmpinder/terraform-provider-pangolin/commit/2925844cd88442d7e4f2338cc16658580cd15e72))
* **site:** accept multi-character nice_id values ([5ee9b73](https://github.com/gmpinder/terraform-provider-pangolin/commit/5ee9b73b86cdf54614e4df5b3eaeedcf916933ec))
* **site:** let the server allocate newt subnets so concurrent creates stop 409ing on the racy pick-site-defaults suggestion ([b20d445](https://github.com/gmpinder/terraform-provider-pangolin/commit/b20d445e5973fb6d7c4783014f4ac3f826a2cd7e))
* **target:** preserve health_check.enabled across refresh ([66cc65d](https://github.com/gmpinder/terraform-provider-pangolin/commit/66cc65de5b7e012618d1690a488e45d62cd2d02f))


### Miscellaneous Chores

* Support v1.18.0 of Pangolin ([f34a5b2](https://github.com/gmpinder/terraform-provider-pangolin/commit/f34a5b236c37ef67eb39ccc721ef53d9ac91e31d))

## [1.2.0](https://github.com/gmpinder/terraform-provider-pangolin/compare/v1.1.0...v1.2.0) (2026-03-28)


### Features

* Add email_whitelist property for pangolin_resource ([72f4504](https://github.com/gmpinder/terraform-provider-pangolin/commit/72f45040051759228779ea5f8296395b3c9cffe9))


### Bug Fixes

* Read headers properly ([40f35b4](https://github.com/gmpinder/terraform-provider-pangolin/commit/40f35b4c0a6cf1e8345f48981550c612b4caf750))
* Update docs and fix TCP/UDP based deployments ([5df7e93](https://github.com/gmpinder/terraform-provider-pangolin/commit/5df7e936a5cf3705b3523d54b2a2195b3ca2471d))

## [1.1.0](https://github.com/gmpinder/terraform-provider-pangolin/compare/v1.0.0...v1.1.0) (2026-03-21)


### ⚠ BREAKING CHANGES

* Complete refactor to create sites and fix issues
* Make the resource and target resources more extensible

### Bug Fixes

* add missing os import in target acceptance test ([3f34515](https://github.com/gmpinder/terraform-provider-pangolin/commit/3f345151cf6b814fb7d74c13c96efc47faecf517))
* lint errors and update provider version handling ([35fb230](https://github.com/gmpinder/terraform-provider-pangolin/commit/35fb2300495f89aa81e77af1556750264b5beea3))
* **pipeline:** Fix linting and tests ([92a69de](https://github.com/gmpinder/terraform-provider-pangolin/commit/92a69defc03c40793fef3697e5556d5ac76747cc))


### Miscellaneous Chores

* release 1.1.0 ([40fe14d](https://github.com/gmpinder/terraform-provider-pangolin/commit/40fe14d7a88be263c42a8419e281719907deff78))


### Code Refactoring

* Complete refactor to create sites and fix issues ([ed8a8d5](https://github.com/gmpinder/terraform-provider-pangolin/commit/ed8a8d5e762b213a9e1adbd5a3e3ef4a1d919fd0))
* Make the resource and target resources more extensible ([1dec3e1](https://github.com/gmpinder/terraform-provider-pangolin/commit/1dec3e187db633c2fc5ecc8b147b2ae52845299e))

## 1.0.0 (2026-02-08)


### Bug Fixes

* add missing os import in target acceptance test ([3f34515](https://github.com/groteck/pangolin-tf/commit/3f345151cf6b814fb7d74c13c96efc47faecf517))
* lint errors and update provider version handling ([35fb230](https://github.com/groteck/pangolin-tf/commit/35fb2300495f89aa81e77af1556750264b5beea3))
* **pipeline:** Fix linting and tests ([92a69de](https://github.com/groteck/pangolin-tf/commit/92a69defc03c40793fef3697e5556d5ac76747cc))

## [0.1.0] - 2026-02-08

### Added
- Initial release of the Pangolin Terraform provider.
- Supported Resources:
    - `pangolin_role`: Manage organization roles.
    - `pangolin_site_resource`: Manage Host/CIDR resources.
    - `pangolin_resource`: Manage App resources (HTTP/TCP/UDP).
    - `pangolin_target`: Manage backend targets for resources.
- Supported Data Sources:
    - `pangolin_role`: Fetch role ID by name.
    - `pangolin_site`: Fetch site ID by name.
- Provider authentication via token and environment variables.
- Automated documentation generation via `tfplugindocs`.
- Multi-architecture release automation via GoReleaser.
- Docker-based acceptance testing suite.
