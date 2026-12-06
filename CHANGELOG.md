## 1.28

#### FEATURES
- Add `dependencytrack_extension_config` data source.
	- Thanks to [@BastiaanN](https://github.com/BastiaanN) for contributing.
	- https://github.com/SolarFactories/terraform-provider-dependencytrack/pull/264
- Add `dependencytrack_extension_points` data source.
	- Thanks to [@BastiaanN](https://github.com/BastiaanN) for contributing.
	- https://github.com/SolarFactories/terraform-provider-dependencytrack/pull/264
- Add `dependencytrack_extensions` data source.
	- Thanks to [@BastiaanN](https://github.com/BastiaanN) for contributing.
	- https://github.com/SolarFactories/terraform-provider-dependencytrack/pull/264
- Add `dependencytrack_extension_config` resource for updating the in-use config.
	- Thanks to [@BastiaanN](https://github.com/BastiaanN) for contributing.
	- https://github.com/SolarFactories/terraform-provider-dependencytrack/pull/264
- Add `dependencytrack_secret_metadata` data source.
- Add `dependencytrack_secret` resource.
- Add automated testing and documented support for API `4.14.7`, `4.14.7-alpine`.
- Add automated testing for API `5.2.2`.

#### DEPENDENCIES
- `actions/setup-go` `7.0.0` -> `7.1.0`
- Update override for `github.com/DependencyTrack/client-go` within `github.com/SolarFactories/client-go`

## 1.27

#### FEATURES
- Add automated testing and documented support for API `4.14.6`, `4.14.6-alpine`.
- Add automated testing and documented support for Terraform `1.17`.
- Add automated testing for API `5.2.1`.
- Add `last_bom_import` field to datasource `dependencytrack_project`.
- Add `import` for `dependencytrack_ldap_team_mapping`.

#### FIXES
- Fix incorrect environment variable to default disable telemetry submission in local DT v5 `docker-compose.v5.yml`.
- Update `dependencytrack_config_properties` to report errors returned from API for invalid / unknown properties.
	- Eases use when transitioning API from v4 to v5.
	- Thanks to [@jkvbe](https://github.com/jkvbe) for reporting.
	- https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/226
- Use updated `github.com/SolarFactories/client-go` to incorporate fix for `dependencytrack_project` creating projects with last BOM import of `1 Jan 1970`.
	- Thanks for [@ripa1993](https://github.com/ripa1993) for reporting.
	- https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/258
- Added removal from state for `dependencytrack_config_property` if they cannot be found when reading, or deleting.
- Added removal from state for `dependencytrack_ldap_team_mapping` if it cannot be found when deleting.

#### DEPENDENCIES
- Update override for `github/DependencyTrack/client-go` within `github.com/SolarFactories/client-go`

#### MISC
- Organise order of files within lint ignores in `.golangci.yml`. Addressed couple.
- Simplify use of API Semver comparisons, using introduced `Semver.Gteq`, `Semver.Lt`, and `NewSemver` functions.
- Added Semver conditional expressions to acceptance tests, to attributes that change value / conditionally exist depending on API version.
	- Allowed to re-enable a series of disabled checks.

## 1.26

#### FEATURES
- Address incompatibility in `dependencytrack_notification_publisher` for API 5.x, where the API had replaced `publisher_class` with `extension_name`.
  - Designed to handle suitable use against either v4 or v5, issuing warnings for unused attributes.
  - Enabled enabling Notification acceptance tests for v5.

#### FIXES
- `dependencytrack_notification_rule` planned an in-place update on every run when `publisher_config` was semantically equal to the API value, but formatted differently (e.g. `jsonencode` output vs. the API's pretty-printed JSON).
	- The configured value is now kept in state when the API value is equal JSON, ignoring whitespace and key order.
	- Existing state that holds the API formatting is converged by one further update.
	- Thanks to [@cschindlbeck](https://github.com/cschindlbeck) for reporting and providing a fix.
	- https://github.com/SolarFactories/terraform-provider-dependencytrack/pull/246
- Fix typo in disabling telemetry in Docker Compose container for v5.

#### DEPENDENCIES
- Update override for `github.com/DependencyTrack/client-go` within `github.com/SolarFactories/client-go`
- `goreleaser/goreleaser-action` from `7.2.3` -> `7.3.0`

#### MISC
- Rearrange ordering of tests in pipeline, to run initial preliminary tests before running comprehensive test suite.
- Move disabled API tests from pipeline, in to individual tests, enabling more easily identifying those disabled due to minimum API versions, and those not yet working on v5.
  - Add access to API version within acceptance tests, to be used for conditional tests.
- Add documented support and automated testing for API `4.14.4`, `4.14.4-alpine`, `4.14.5`, `4.14.5-alpine`.
- Add automated testing for API `5.1.1`, `5.1.2`, `5.2.0`.
- Add health check to Docker Compose container for v5.
- Add automated testing and support for Terraform `1.16`.

## 1.25

#### FIXES
- Add handling of resources that have been deleted outside of Terraform.
	- Thanks to [@pkerspe](https://github.com/pkerspe) for reporting.
	- https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/236
	- Removes from state if it does not exist when reading, as well as handling a non-existant response from DependencyTrack when deleting.
- Incorrect log messages within `dependencytrack_config_property` for importing.

#### DEPENDENCIES
- `google.golang.org/grpc` `1.83.1` -> `1.83.2`

## 1.24.1

#### DEPENDENCIES
- `github.com/hashicorp/terraform-plugin-log` `0.10.0` -> `0.11.0`
- `google.golang.org/grpc` `1.82.1` -> `1.83.1`

#### MISC
- Add automated testing and explicit support for API `4.14.3-alpine`.
- Remove automated testing for non-alpine API variants, where an alpine variant exists.
	- These are still supported, due to hitting the matrix limit for automated testing over 256 jobs.
- Add automated testing for API `5.0.5`, `5.1.0`, with the same set of excluded tests as `5.0.2`.
- Hardened running of API v5 container in pipeline, to not hit external providers to download data.
- Update linting from deprecated `exhaustruct` to `exhaustruct_v5`.

## 1.24

#### FEATURES
- Add `dependencytrack_vulnerability_policy` resource, requiring API v5+.

#### DEPENDENCIES
- `google.golang.org/grpc` `1.79.3` -> `1.82.1`
- `actions/setup-go` `6.5.0` -> `7.0.0`
- `actions/checkout` `7.0.0` -> `7.0.1`
- Override `github.com/DependencyTrack/client-go` with `github.com/SolarFactories/client-go@vulnerability-policy`

## 1.23.2

#### DEPENDENCIES
- `golang.org/x/crypto` `0.51.0` -> `0.52.0`
- `golang.org/x/crypto` `0.45.0` -> `0.52.0` in `/tools`

#### MISC
- Add initial automated testing for API v5, in preparation for further resources.

## 1.23.1

#### DEPENDENCIES
- `actions/checkout` `6.0.3` -> `7.0.0`
- `actions/setup-go` `6.4.0` -> `6.5.0`
- `goreleaser/goreleaser-action` `7.2.2` -> `7.2.3`
- `golangci/golangci-lint-action` `9.2.1` -> `9.3.0`
- `golang.org/x/net` `0.52.0` -> `0.55.0`

## 1.23

#### FEATURES
- Add `dependencytrack_notification_publisher` Data source, for fetching information on an existing Notification Publisher.
  - Thanks to [@cschindlbeck](https://github.com/cschindlbeck) for contributing in [#211](https://github.com/SolarFactories/terraform-provider-dependencytrack/pull/211).

#### FIXES
- Fix inconsistent id's in examples, using `test` instead of `example`.
  - Thanks to [@cschindlbeck](https://github.com/cschindlbeck) for reporting and fixing in [#210](https://github.com/SolarFactories/terraform-provider-dependencytrack/pull/210).
- Fix `TestLicenseDataSource` and `TestLicenseGroupDataSource` not being marked as Acceptance Tests.

#### DEPENDENCIES
- `actions/checkout` `6.0.2` -> `6.0.3`

## 1.22.1

#### DEPENDENCIES
- `hashicorp/setup-terraform` `4.0.0` -> `4.0.1`
- `github.com/DependencyTrack/client-go` `v0.18.0` -> `v0.19.0`, removing override from `github.com/SolarFactories/client-go@staging`.
- `goreleaser/goreleaser-action` `7.2.1` -> `7.2.2`
- `golangci/golangci-lint-action` `9.2.0` -> `9.2.1`

## 1.22

#### FEATURES
- Add explicit support and testing for API `4.14.2`, `4.14.2-alpine`.
- Add explicit support and testing for Terraform `1.15.*`.
- Add `dependencytrack_license` Data source to retrieve a license by SPDX ID.
- Add `dependencytrack_license_group` Data source to retrieve a license group by name.
- Add `dependencytrack_permissions` Data source to retrieve the list of all permissions.

#### DEPENDENCIES
- Update override of `github.com/DependencyTrack/client-go` with updated `github.com/SolarFactories/client-go@staging`

#### MISC
- Removed patching of SDK request for deleting Project Properties, since it has been patched upstream.

## 1.21

#### FEATURES
- Add `dependencytrack_oidc_available` Data source.
- Add `dependencytrack_oidc_group_mappings` Data source, to obtain a list of Teams mapped to an OIDC Group.
- Add `dependencytrack_oidc_login` Data source, to obtain a DependencyTrack Bearer Token, given an OIDC ID Token, and portentially optional Access Token.
- Add `dependencytrack_oidc_users` Data source, to obtain list of all existing OIDC users.

#### DEPENDENCIES
- `actions/setup-go` `5.5.0` => `6.4.0` in `.github/actions/test`.
- `hashicorp/setup-terraform` `3.1.2` -> `4.0.0` in `.github/actions/test`.
- `goreleaser/goreleaser-action` `7.0.0` -> `7.2.1`.
- `github.com/hashicorp/terraform-plugin-testing` `1.15.0` -> `1.16.0`.
- Add `github.com/hashicorp/terraform/plugin-framework-validators` `0.19.0`.
- Update override of `github.com/DependencyTrack/client-go` with updated `github.com/SolarFactories/client-go@notifications`
- Remove `github.com/hashicorp/copywrite` in `/tools`.

#### MISC
- Removed partial artefacts from partial implementation of [CDKTF](https://developer.hashicorp.com/terraform/cdktf) support.
- Modified Pipeline workflow to add OIDC Data Source Testing, using GitHub OIDC token.
  - Excluded locally running tests which rely upon OIDC Tokens.
- Updated `docker-compose` file for local development, to only bind on port for `127.0.0.1`, as opposed to implicit `0.0.0.0/0`
- Increase minimum Go Version from `1.25.0` to `1.25.8`.
- Increase minimum Go Version from `1.24.0` to `1.25.0` in `/tools`.

## 1.20

#### FEATURES
- Add explicit support and testing for DependencyTrack `4.14.1`, `4.14.1-alpine`.
- Add `dependencytrack_notification_publisher` resource for managing custom publishers.
- Add `dependencytrack_notification_rule` resource for managing alerting configurations.
- Add `dependencytrack_notification_rule_project` resource for applying notification rules to a project.
- Add `dependencytrack_notification_rule_team` resource for applying email notifications to be sent to a team.
- Add `dependencytrack_tag_notification_rules` resource for restricting notification rules to specific tags.

#### DEPENDENCIES
- `actions/setup-go` `6.3.0` -> `6.4.0`.
- `google.golang.org/grpc` `1.79.2` -> `1.79.3`.
- Override `github.com/DependencyTrack/client-go` with `github.com/SolarFactories/client-go@notifications`

## 1.19.1

#### FIXES
- Allow `dependencytrack_user_team` to be used with `dependencytrack_oidc_user`, and `dependencytrack_ldap_user`, in addition to existing `dependencytrack_user`.
  - Thanks for [@nicolasbriere1](https://github.com/nicolasbriere1) for reporting.
  - https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/177
- Allow `dependencytrack_user_permission` to be used with `dependencytrack_oidc_user`, and `dependencytrack_ldap_user`, in addition to existing `dependencytrack_user`.
  - Thanks for [@nicolasbriere1](https://github.com/nicolasbriere1) for reporting.
  - https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/177

## 1.19

#### FEATURES
- Add `dependencytrack_oidc_user` to manage an OIDC User.
- Add `dependencytrack_ldap_user` to manage an LDAP User.
- Add explicit support and testing for DependencyTrack `4.14.0`, `4.14.0-alpine`.

#### DEPENDENCIES
- `github.com/hashicorp/terraform-plugin-framework` `1.18` -> `1.19`
- `github.com/hashicorp/terraform-plugin-go` `0.30.0` -> `0.31.0`
- `github.com/hashicorp/terraform-plugin-testing` `1.14.0` -> `1.15.0`

#### MISC
- Increase minimum Go Version from `1.24` to `1.25`.

## 1.18.1

#### DEPENDENCIES
- `hashicorp/setup-terraform` `3.1.2` -> `4.0.0`
- `github.com/hashicorp/terraform-plugin-go` `0.29.0` -> `0.30.0`
- `github.com/cloudflare/circl` `1.6.1` -> `1.6.3`
- `actions/setup-go` `6.2.0` -> `6.3.0`
- `github.com/hashicorp/terraform-plugin-framework` `1.17.0` -> `1.18.0`
- `goreleaser/goreleaser-action` `6.4.0` -> `7.0.0`

## 1.18

#### FEATURES
- Add `is_latest` attribute to `dependencytrack_project` resource, and `dependencytrack_project` data source.
- `projects` in `dependencytrack_tag_projects` no longer needs to be sorted.
- `policies` in `dependencytrack_tag_policies` no longer needs to be sorted.

## 1.17.2

#### FIXES
- `tags` in `dependencytrack_project` no longer needs to be sorted.
  - Thanks to [@dstnscn](https://github.com/dstnscn) for reporting.
  - https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/152

#### DEPENDENCIES
- `actions/checkout` `6.0.1` -> `6.0.2`

## 1.17.1

#### FIXES
- `google.osv.enabled` in `dependencytrack_config_property` / `dependencytrack_config_properties` no longer needs to be sorted.
  - Thanks to [@jkvbe](https://github.com/jkvbe) for reporting.
  - https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/149

#### DEPENDENCIES
- `actions/setup-go` `6.1.0` -> `6.2.0`

## 1.17

#### FEATURES
- Add `dependencytrack_user` resource to manage a Managed User.
- Add `dependencytrack_user_team` resource to manage team membership for a managed user.
- Add `dependencytrack_user_permission` resource to manage permissions for a managed user.
- Add `dependencytrack_components` datasource to retrieve the components within a project.

#### DEPENDENCIES
- `github.com/DependencyTrack/client-go` `v0.17.1-0.20250928165948-bd03e361a95f` -> `0.18.0`

## 1.16.3

#### FIXES
- `permissions` in `dependencytrack_team_permissions` no longer needs to be sorted.
  - Thanks to [@jkvbe](https://github.com/jkvbe) for reporting.
  - https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/117

#### MISC
- Update `docker_compose` to use `latest-alpine` tag for `apiserver`, rather than defaulting to `latest`.

#### DEPENDENCIES
- `actions/checkout` `6.0.0` -> `6.0.1`
- `golangci/golanci-lint-ction` `9.1.0` -> `9.2.0`
- `github.com/hashicorp/terraform-plugin-testing` `1.13.3` -> `1.14.0`
- `github.com/hashicorp/terraform-plugin-framework` `1.16.1` -> `1.17.0`

## 1.16.2

#### FEATURES
- Add explicit support and testing for Terraform `1.14.*`.
- Add explicit support and testing for DependencyTrack `4.13.6`, `4.13.6-alpine`.

#### DEPENDENCIES
- `actions/checkout` `5.0.0` -> `6.0.0`
- `actions/setup-go` `6.0.0` -> `6.1.0`
- `golangci/golangci-lint-action` `9.0.0` -> `9.1.0`
- `golang.org/x/crypto` `0.36.0` -> `0.45.0` in `/tools`
- `golang.org/x/crypt` `0.41.0` -> `0.45.0`

## 1.16.1

#### FEATURES
- Add explicit support and testing for DependencyTrack `4.13.5`

#### MISC
- Remove unused `cdktf-bindings.yml` workflow.

#### DEPENDENCIES
- `github.com/hashicorp/terraform-plugin-framework` `1.16.0` -> `1.16.1`
- `golangci/golangci-lint-action` `8.0.0` -> `9.0.0`
- `github.com/hashicorp/terraform-plugin-log` `0.9.0` -> `0.10.0`

## 1.16

#### FEATURES
- Add `collection` attribute to `dependencytrack_project` resource, available with API `v4.13+`, to manage the project collection logic.
- Add explicit testing and support for Terraform `1.13.x`.

#### MISC
- Update minimum go version to `1.24.0`.
- Add troubleshooting documentation to README.md.

#### DEPENDENCIES
- `actions/setup-go` `5.5.0` -> `6.0.0`
- `actions/setup-node` `4.4.0` -> `5.0.0`
- `github.com/hashicorp/terraform-plugin-framework` `1.15.1` -> `1.16.0`
- `github.com/hashicorp/terraform-plugin-go` `0.28.0` -> `0.29.0`
- `github.com/DependencyTrack/client-go`

#### ISSUES
- Importing a `dependencytrack_project` with a `collection.logic` of `"NONE"` results in `null` being stored in the Terraform state.
	- If importing to match a resource with a defined value of `"NONE"`, then a `terraform apply` should update the Terraform state to match the defined value.

## 1.15

#### FEATURES
- Add explicit support and testing for DependencyTrack `4.13.4`.
- Add options for specifying different API authentication methods within `dependencytrack` provider configuration.
	- Now supports: API Key, Bearer, and None - for when using unauthenticated endpoint data sources.

#### MISC
- Increased efficiency of pipeline, from running the same test configuration across differing reverse proxy TLS configurations.
	- Now runs TLS configuration tests, and then tests separately, resulting in reduction of over 50% of number of jobs.

## 1.14.2

#### FEATURES
- Add explicit support and testing for DependencyTrack `4.13.3`.

#### DEPENDENCIES
- `actions/download-artifact` `4.3.0` -> `5.0.0`
- `actions/checkout` `4.2.2` -> `5.0.0`
- `goreleaser/goreleaser-action` `6.3.0` -> `6.4.0`
- `github.com/hashicorp/terraform-plugin-testing` `1.13.2` -> `1.13.3`

## 1.14.1

#### DEPENDENCIES
- `github.com/x/oauth2` `0.8.0` -> `0.27.0` in `/tools`
- `github.com/hashicorp/terraform-plugin-framework` `1.15.0` -> `1.15.1`

## 1.14

#### FEATURES
- Add `dependencytrack_component` resource to manage components within a project.
- Add `dependencytrack_component_property` resource to manage properties within a component.

#### MISC
- Disabled `wsl` linter, due to being deprecated. Disabled replacement `wsl_v5` linter until configured.

#### DEPENDENCIES
- Override `github.com/DependencyTrack/client-go` with `github.com/SolarFactories/client-go@components`

## 1.13

#### FEATURES
- Add `dependencytrack_tag` resource, available with API `v4.13+`, to manage tags without associating with a project.
- Add `dependencytrack_tag_policies` resource, available with API `v4.12+`, to apply policies to specific tagged projects. Requires the tag to exist.
- Add `dependencytrack_tag_projects` resource, available with API `v4.12+`, to apply a tag to multiple projects. Requires the tag to exist.
- Add `tags` field to `dependencytrack_project` resource, to configure the tags on a project.
- Add `tags` field to `dependencytrack_project` datasource, to fetch the existing tags on a project.

#### MISC
- Linting configuration to enable `exhaustruct`, with explicit types to be ignored. Minor alterations to remediate new warnings.
- Add requirement for initial project `Projct_Data_Test` to have tag `project_data_test_tag`. Updating README, and `scripts/` files.
- Added testname based skipping of tests in the pipeline, to account for features introduced in later API versions.

#### DEPENDENCIES
- `github.com/hashicorp/terraform-plugin-testing` `1.13.1` -> `1.13.2`
- `github.com/cloudflare/circl` `1.6.0` -> `1.6.1`
- `github.com/cloudflare/circl` `1.3.7` -> `1.6.1` in `/tools`

## 1.12.4

#### FEATURES
- Add explicit support and testing for Terraform `1.12.x`.

#### MISC
- Replaced pipeline bootstrapping shell scripts with `scripts/bootstrap_pipeline.go` to use `client-go` SDK.
- Move Terraform Acceptance Test GitHub workflow out of `test.yml`, into a composite action.
- Split TF Acceptance tests to bypass limit of 256 jobs per matrix.
- Trimmed down commented out DependencyTrack API versions within workflow.

#### DEPENDENCIES
- `github.com/hashicorp/terraform-plugin-testing` `1.13.0` -> `1.13.1`
- `github.com/hashicorp/terraform-plugin-go` `0.27.0` -> `0.28.0`

## 1.12.3

#### FEATURES
- Add explicit support and testing for DependencyTrack `4.13.2`.

#### DEPENDENCIES
- `actions/setup-go` `5.4.0` -> `5.5.0`
- `github.com/DependencyTrack/client-go` `main` -> `0.17.0`
- `github.com/hashicorp/terraform-plugin-framework` `1.14.1` -> `1.15.0`
- `github.com/hashicorp/terraform-plugin-testing` `1.12.0` -> `1.13.0`

## 1.12.2

#### FEATURES
- Add explicit support for DependencyTrack `4.13.1`, with testing.

#### MISC
- Increase level of standardised logging across all resources and data sources, to use standardised log structure.
- Address disabled linting rules, by actioning, correcting and enabling.

#### DEPENDENCIES
- `golangci/golangci-lint-action` `7.0.0` -> `8.0.0`

## 1.12.1

#### FIXES
- Within Update `comment` on `dependencytrack_team_apikey` was not being written back to state using return value from DependencyTrack.
- Within Create, Update, the permission list was assigned from a `dtrack.Team`, which may have been `nil`.
- Within Import, `dependencytrack_acl_mapping` would still write to state if unable regardless of whether UUIDs parsed successfully.

#### MISC
- Standardised log error reporting when failing to parse a `UUID`.

## 1.12.0

#### FEATURES
- Add `dependencytrack_ldap_team_mapping` resource to manage dynamic membership of Teams, from LDAP Servers.

#### FIXES
- Fix example for `dependencytrack_oidc_group_mapping` incorrectly using `dependencytrack_oidc_group` value for `team`.

## 1.11.0

#### FEATURES
- Add `dependencytrack_acl_mapping` resource to manage Portfolio Access Control for Projects.

#### ISSUES
- [Fixed in `1.12.1`] Import of `dependencytrack_acl_mapping` would import regardless of whether UUIDs parsed successfully.

#### DEPENDENCIES
- `github.com/DependencyTrack/client-go` `0.16.0` -> `main`

## 1.10.2

#### FIXES
- `comment` on `dependencytrack_team_apikey` resource was improperly set upon creation to an empty string.
	- Thanks to [@acidghost](https://github.com/acidghost) for contributing a fix in [#73](https://github.com/SolarFactories/terraform-provider-dependencytrack/pull/73).
	- Added regression test within `team_apikey_resource_test.go`.

#### DEPENDENCIES
- `actions/download-artifact` `4.2.1` -> `4.3.0`

## 1.10.1

#### MISC
- Add support for DependencyTrack `4.13.x`, updating README to reflect.
- Add `public_id`, `masked`, `legacy` fields to `dependencytrack_team_apikey`, with `masked` being available in earlier versions of API.
- Remove issue comment triage workflow, as it is unused, and so causes unnecessary action runs.
- Update `docker_compose.yml` file to use an external `postgres` database, as recommended.
	- GitHub actions are lagging, due to inability to manage dependencies between job services.

#### ISSUES
- [Fixed in `1.10.2`] Comments on API keys are set to an empty string in state upon creation.
  - Thanks to [@acidghost](https://github.com/acidghost) for reporting.
  - https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/72

## 1.10.0

#### FEATURES
- Add `dependencytrack_policy` resource to manage a policy to apply to projects.
- Add `dependencytrack_policy_condition` resource to manage the contents of policies.
- Add `dependencytrack_policy_project` resource to select which projects should have a policy applied to them.
- Add `dependencytrack_policy_tag` resource to select which tags should have a policy applied to them.

#### MISC
- Add missing example for `dependencytrack_team_permissions` resource.
- Removed HTTP Patch for `authenticationRequired` within `Repository` requests, as SDK has been updated to include the missing field.

#### FIXES
- Fix references within examples to resources without identifiers.
- Fix example for `dependencytrack_oidc_group_mapping` incorrectly using `dependencytrack_config_property`.

#### DEPENDENCIES
- `actions/setup-node` `4.3.0` -> `4.4.0`
- `github.com/DependencyTrack/client-go` `0.15.0` -> `0.16.0`
- `golang.org/x/net` `0.37.0` -> `0.38.0`
- `golang.org/x/net` `0.36.0` -> `0.38.0` in `/tools`

## 1.9.0

#### FEATURES
- Add `dependencytrack_team_permissions` resource to canonically manage the permissions assigned to a Team.

#### ISSUES
- [Fixed in `1.12.1`] Permission list is assigned from a potentially `nil` `dtrack.Team`.

#### MISC
- Remove deprecated field from within `golangci` config file for `goconst`.

## 1.8.2

#### MISC
- Add support for DependencyTrack API `4.11.x`, updating README to reflect.
- Add testing of multiple DependencyTrack API versions in a matrix, as opposed to just `latest`
- Updated golang lint config to be strict, adding explicit exceptions.
- Add golangci config validation to `make lint` command.
- Add exclusion to `^TestAcc` when running `make test` as these tests are not run without `TF_ACC="1"`.
- Updated `ProviderData` from `*dtrack.Client`, to a struct containing `*dtrack.Client` and Semver information, for resources an datasources.
- Added request within Provider Configuration, to retrieve API version, to be used for compatibility within Provider.
- Increased verbosity of `Debug` logs within `dependencytrack_project`, to cover non-sensitive attributes.
- Added testing utilities, as well as validation of Semver value returned by API.

#### FIXES
- Set minimum TLS version used by TLS Client to Version 1.3, reducing security exposure from weak ciphers.
- Created separate `dependencytrack_project` within `dependencytrack_project_property` tests, due to intermittent timing issue when deleting multiple project properties in quick succession.
	- This is still an issue caused by DependencyTrack API, but is no longer affecting pipeline.

#### DEPENDENCIES
- `crazy-max/ghaction-import-gpg` `6.2.0` -> `6.3.0`
- `goreleaser/goreleaser-action` `6.2.1` -> `6.3.0`
- `golangci/golangci-lint-action` `6.5.2` -> `7.0.0`

## 1.8.1

#### MISC
- Document in `README.md`, supported versions of Terraform, and DependencyTrack.

#### FIXES
- Using `dependencytrack_config_properties`, `dependencytrack_config_property`, or `dependencytrack_project_property`, with a `type` of `"ENCRYPTEDSTRING"`, would result in the value being replaced by the placeholder value from DependencyTrack.
	- Now the current value is persisted in the statefile, across operations.
- Marked `description` in `dependencytrack_project_property` as `Computed` to account for it changing from `null` to `""`, when it is not provided.

#### ISSUES
- Deleting multiple `dependencytrack_project_property` on the same `dependencytrack_project` in quick succession can cause intermittent errors. This is caused by a delay within deleting within the DependencyTrack API.

## 1.8.0

#### FEATURES
- Added ability to manage several attributes of `dependencytrack_project` Resource - `version`, `parent`, `classifier`, `cpe`, `group`, `purl`, `swid`.
- Added several attributes to `dependencytrack_project` DataSource - `parent`, `classifier`, `cpe`, `group`, `purl`, `swid`

#### MISC
- Increase quality of testing for where two id's are expected to match, rather than just both being set.

#### FIXES
- Fixed an update to `dependencytrack_project` Resource from overriding existing settings of unmanaged properties, i.e. previosuly `parent` when change `name`.
	- Now retrieves the current settings, before updating - as unable to use a partial `PATCH` - due to inability to unset optional fields, e.g. `parent`.

## 1.7.1

#### DEPENDENCIES
- `github.com/hashicorp/teraform-plugin-testing` `1.11.0` -> `1.12.0`
- `actions/setup-go` `5.3.0` -> `5.4.0`
- `actions/download-artifact` `4.1.9` -> `4.2.0`
- `golangci/golangci-lint-action` `6.5.1` -> `6.5.2`
- `actions/setup-node` `4.2.0` -> `4.3.0` for `CDKTF`
- `github.com/golang-jwt/jwt/v4` `4.5.1` -> `4.5.2` in `/tools`

## 1.7.0

#### FEATURES
- Added `root_ca` option to `dependencytrack` Provider, to allow for setting a custom certificate for API TLS verification, defaulting to system certificates.
- Added `mtls` option to `dependencytrack` Provider, to allow for configuring client side TLS, which when `host` is using `https` results in `mTLS`.

#### MISC
- Added `nginx` instance to pipeline tests to test the different combinations of `root_ca` and `mtls` options on Provider.
- Added bash flags to git hooks and scripts, to increase error checking.
- Increased `go` version in `go.mod` from `1.22.7` -> `1.23.0`
- Introduced `toolchain` requirement in `go.mod` of `1.24.1`

#### DEPENDENCIES
- `golangci/golangci-lint-action` `6.5.0` -> `6.5.1`
- `golang.org/x/net` `0.33.0` -> `0.36.0` in `/tools`
- `golang.org/x/net` `0.34.0` -> `0.36.0`

## 1.6.0

#### FEATURES
- `dependencytrack_oidc_group` Resource, to manage an OIDC Group.
- `dependencytrack_oidc_group_mapping` Resource, to manage a mapping from an OIDC Group to a Team.

#### MISC
- Added examples for `dependencytrack_repository` due to being absent within `1.5.0` release.

#### DEPENDENCIES
- `golangci/golangci-lint-action` `6.4.0` -> `6.5.0`

## 1.5.0

#### FEATURES
- `dependencytrack_repository` Resource, to manage an external source repository.
- Added HTTP interception patching for select API requests, for which the SDK does not provide a working function.

#### MISC
- Added automated testing against Terraform `1.11.x`.
- Swapped `golangci-lint` rules from `enable` specific set, to `enable-all`, with specific `disable` to increase range of linters used.
- Reviewed linting rules, actioning, or identifying where not actioning.
- Added named import for `github.com/DependencyTrack/client-go` to resolve typecheck errors due to updated golang version.
- Removed secondary `Get` request when updating `dependencytrack_project`, instead using the return type of `Update` function.
- Added property tests for configuring properties within `dependencytrack_project`.

#### FIXES
- Fixed inability to delete a `dependencytrack_project_property`, as raised in `1.1.0`.
- Marked `type` as requiring replace when updated within `dependencytrack_project_property`.
- Fixed `active` not defaulting to `true` within `dependencytrack_project`.

#### DEPENDENCIES
- `actions/download-artifact` `4.1.8` -> `4.1.9`
- `github.com/hashicorp/terraform-plugin-framework` `v1.13.0` -> `v1.14.1`

## 1.4.0

#### FEATURES
- `dependencytrack_config_property` Resource, to manage a config property.
- `dependencytrack_config_property` DataSource, to retrieve a config property.
- `dependencytrack_config_properties` Resource, to manage multiple config properties more efficiently.

#### ISSUES
- [Fixed in `1.8.1`] Resource `dependencytrack_config_property` does not retain `value` when `type` is `"ENCRYPTEDSTRING"`.
- [Fixed in `1.8.1`] `properties` on `dependencytrack_config_properties` Resource does not retain `value` when `type` is `"ENCRYPTEDSTRING"`.

#### MISC
- Added automated testing against Terraform `1.10.x`.
- Disabled CDKTF binding generation, while it is not fully featured.
- Removed workflow to mark inactive issues as resolved.

#### DEPENDENCIES
- `golangci/golangci-lint-action` `6.3.3` -> `6.4.0`

## 1.3.3

#### DEPENDENCIES
- `github.com/DependencyTrack/client-go` `0.14.0` -> `0.15.0`
- `golang/golangci-lint-action` `6.3.0` -> `6.3.3`
- `goreleaser/goreleaser-action` `6.1.0` -> `6.2.1`

## 1.3.2

#### DEPENDENCIES
- `actions/setup-go` `5.2.0` -> `5.3.0`
- `github.com/hashicorp/terraform-plugin-go` `0.25.0` -> `0.26.0`
- `actions/setup-node` `4.1.0` -> `4.2.0`
- `golangci/golangci-lint-action` `6.2.0` -> `6.3.0`

## 1.3.1

#### DEPENDENCIES
- `golang.org/x/net` `0.28.0` -> `0.33.0`
- `golangci/golangci-lint-action` `6.1.1` -> `6.2.0`

##### /tools
- `golang.org.net` `0.23.0` -> `0.33.0`

## 1.3.0

#### FEATURES
- `dependencytrack_team` Resource, to manage a team.
- `dependencytrack_team` DataSource, to retrieve a team.
- `dependencytrack_team_apikey` Resource, to manage an API Key for a team.
- `dependencytrack_team_permission` Resource, to manage the permissions of a team.

#### DEPENDENCIES
- `DependencyTrack/client-go` `v0.13.0` -> `v0.14.0`
- `hashicorp/terraform-plugin-testing` `v1.10.0` -> `v1.11.0`

## 1.2.0

#### FEATURES
- `dependencytrack` Provider - Added options for setting additional custom headers.

## 1.1.0

#### FEATURES
- `dependencytrack_project_property` Resource, to manage a project property.
- `dependencytrack_project_property` DataSource, to retrieve a singular property.

#### ISSUES
- [Fixed in `1.5.0`] Unable to delete project property within DependencyTrack, when using `dependencytrack_project_property` resource.
- [Fixed in `1.5.0`] Updating `type` on `dependencytrack_project_property` does not recreate the resource, which is required to change the `type`.
- [Fixed in `1.8.1`] Resource `dependencytrack_project_property` does not retain `value` when `type` is `"ENCRYPTEDSTRING"`.

## 1.0.0

#### FEATURES
- Provider authentication via API Key, optionally reading from environment variable.
- `dependencytrack_project` Resource, for Projects, able to set minimal functionality.
- `dependencytrack_project` DataSource, to identify from a Project name and version, able to access properties.

#### ISSUES
- [Fixed in `1.5.0`] `dependencytrack_project.active` does not default to `true`.
- [Fixed in `1.8.0`] `dependencytrack_project` overrides non-managed properties on resources, when updating
