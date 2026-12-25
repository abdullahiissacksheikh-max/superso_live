# FUNC-PROD-06: Production policy-observer configuration grant (OD-14)

- Decision: **OD-14, PENDING owner approval** (decision package rev 5, recommendation: POLICY observer role only, exact columns the hidden-fact queries read, never secret values or ciphertext). Prepared and tested only; it ships only if the owner approves.
- Status: approval (decision: owner OD-14; independent review open). Not deployed; no production access, no role created anywhere.
- Base: 4d949dd. Branch: prep/functions-observer-prd-config. Scope: backend observer role allowlist and its tests.

## Problem
`observer/role.go` `AllowedColumns` granted the configuration/secret-reference columns only for development/staging. The production policy observer's hidden facts (`cmd/functions-observer/hidden.go` `PendingActivations`, `deploymentFor` for invocation and execution assignment) and readiness-admit (`deployments.ObservedConfiguration`) read them, so production could not approve activate, invocation, readiness-admit or execution-assignment: Functions could not run in production.

## Change
`AllowedColumns`: the existing `StagingConfigurationColumns` set is now also granted for stage `production`, POLICY role only (one condition; comment rewritten in place, line count unchanged). The physical role gains nothing in any stage. Columns granted (identical to staging):

| Table | Columns |
|---|---|
| functions_configurations | id, project_id, environment, function_id, content_hash, limits, environment_variables, invocation_policy, retry_policy |
| functions_secret_refs | configuration_id, project_id, environment, secret_id, version_id, name |
| functions_secrets | id, revoked, deleted_at |
| functions_secret_versions | id, revoked, purged_at |
| functions_grants | project_id, environment, configuration_id, service, actions, resources, mode, limits |

This is exactly the union of the columns read by hidden.go (`PendingActivations` :56-63, `deploymentFor` :121-190) and `deployments.configurationSnapshot` (readiness-admit): no extra column, none missing.

## Security rationale
- No secret material: `functions_secret_versions.ciphertext`, `wrapped_key`, `nonce`, `key_id` and `functions_secrets.active_version_id`/`policy_epoch` are not granted; secrets are seen only as identifiers, names, revoked/deleted/purged state.
- Disclosure (not a blocker): `functions_configurations.environment_variables` holds customer plaintext configuration values (secrets are a separate table and may not overlap env names, management/configurations.go). They are required: `deploymentFor` builds `DeploymentAuthority.Configuration` from them and the snapshot hash covers them. The observer only hashes them (`TestConfigurationValuesNeverLeave`). This is the same exposure staging already accepted.
- Read-only proof unchanged: `CheckReadOnlyRole` still refuses any column outside the stage/role allowlist.

## Tests
- New `observer/role_test.go TestPolicyConfigurationGrantsOD14`: the generated `RoleScript` GRANTs for the five tables equal exactly the set above for development, staging and production (policy); none for physical in any stage; production policy columns == staging policy columns; physical identical across stages; no secret-material column in any stage/role.
- `cmd/functions-observer/hidden_facts_test.go`: new subtest `production roles`: production policy role (RoleScript + CheckReadOnlyRole for production) returns the same activation and invocation facts as the staging role; production physical role fails both (permission denied). The old deliberate "production policy has no configuration columns" assertion is removed.
- `cmd/functions-observer/facts_test.go`: the stage gate now expects the policy role accepted for production (identical grants). No column-set digests exist elsewhere.
- macOS: `CGO_ENABLED=0 go test ./internal/modules/functions/observer/... ./cmd/functions-observer/...` 40 passed (PG tests skip).
- Linux VM obs-uid (PG16, Go 1.25.0): observer and cmd/functions-observer PASS, including TestReadOnlyRoleProof, TestFactsAgainstMigratedSchema, TestHiddenFactsMatchAPI/production_roles. `TestRoleScriptPasswordNeverInPlaintext` SKIP (needs a disposable SCRAM server; pre-existing, unrelated).

## Reproducible binaries (linux/amd64, go1.25.0, -trimpath, two clean builds identical)
- functions-observer: 4b2900d551f228f21ff3ec3e80d54592cc779b8400a311c73b04d7baece2a06b (baseline 9a8a6c1f…, changed as expected)
- api: 31635cbdb7d1ecc49e54530990dc7c3e8d268c57400ffe8a1a636ded9c6dd776 (= baseline)
- functions-authority: 29aafcbc91361ac6300a4dbbde02497b7fe8066916ba80b07079aef77ce79079 (= baseline)
- functions-launcher: cf46288268a79cda8e312c7017d3f3637c6560e9ebaa5ff108b8abe2b812f064 (= baseline)
- `observer` package is imported only by cmd/functions-observer.

## Impact
- Backend: observer binary only. JS SDK: no change. Flutter SDK: no change. JS skill: no change. Flutter skill: no change (no API contract change).
- Deployment (only after owner approval, separately authorized): the production policy observer role's grants are regenerated by RoleScript; the physical role is untouched.
