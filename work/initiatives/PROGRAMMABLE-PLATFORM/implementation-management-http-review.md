# Management composite HTTP independent integration review

11 December 2026; reviewer/test author `/root/consumer_review` (AI), independent of management product authors. Existing Stage B composite integration gap registered pending → in-progress → scoped verification passed. **PASS for actual root registration + identity/coordinator/Core in the isolated synthetic PostgreSQL HTTP fixture.** No product blocker found. This is not shared-stage, provider, real browser/device, distributed SDK app or whole-task acceptance.

## Ownership and setup

Owned new [management_integration_test.go](../../../backend/cmd/api/management_integration_test.go) and this report only. No product source correction performed. Parent/root must independently review this test implementation before treating its evidence as fully integrated. Tests invoke real registerManagement, real managementauth with purpose-derived signing/hash keys, real coordinator/cursor/commit fence and native Core services. They mount the same main dashboard JWT/project-owner middleware and CORS dispatcher, with fixture-backed account/ownership SQL. There is no synthetic management authorizer that returns true.

Explicit owner-qualified MGMT_CORE_TEST_DSN is required. Guard refuses non-PostgreSQL/non-designated database, hostname/userinfo credentials, non-postgres user or nonabsolute socket outside the workspace-pattern .run path. The provided `/prog12_core` Unix-socket fixture was reused; UUID-named isolated schemas contain minimal admins/global login policy/projects plus the actual database, authz, managementauth and management migrations. These are synthetic test-schema migrations only. Configuration is constructed from a documented synthetic constant; no .env, credential store, shared data or Production configuration is read. No API listener/network server, provider request or paid call is started.

Global account lookup/browser-origin hooks are configured serially; no t.Parallel. Inspection found no other cmd/api AccountLookup configurator. Cleanup restores fail-closed nil account lookup and canonical dashboard origins before closing/dropping isolated schema. Actual account checks read persisted fixture rows, including session version and developer login policy. All bearer/PKCE/JWT values remain in memory; assertion failures print status/code/state/count/revision, never raw request, token, response data or authorization headers. Existing foreign-project warning prints only synthetic UUID/path metadata.

## Actual composite acceptance

1. HTTP S256 authorization initiation returns202; real owner purpose JWT passes existing dashboard/account/project gates and confirms exact scopes; device token exchange issues opaque management grant. No password/login route or SDK credential fallback is used.
2. Dictionary-built declarative configuration submits a collection plus ref-bound public-read/deny-write rule with explicit deploy. Actual HTTP plan→pending approval lookup→owner confirmation→apply→real coordinator.RunOnce→operation read succeeds. No-SDK raw requests carry the exact management grant and preconditions. Collection read returns canonical metadata, string revision and terminal null cursor, with no-store/ETag/request-ID.
3. A grant without configuration.approve cannot redeem a manufactured receipt (403). Missing apply preconditions return428 and stale expected revision returns409. Exact idempotency replay returns the original operation ID. A no-confirmation plan remains pending before owner confirmation.
4. Native Core Rules.Evaluate verifies initial deployed public read. A separate real HTTP approved draft save records deny draft while original live read remains allowed. A further explicit approved deployment flips native read to deny. Resource read independently reports distinct draft/live expressions. This proves installed native Core evaluation, not the entire public database SDK route/auth matrix.
5. Structurally wrong dictionary collection shape is rejected400 instead of silently ignored/provisioned. Accepted resource/state is persisted only by the coordinator worker, not during plan preview.
6. Raw management requests reject absent credential, ordinary dashboard JWT, correctly project-key-signed application access JWT and runtime bearer strings as401. Public application key header, cookie fallback and access_token query fallback are rejected even beside a valid management grant. The signed application JWT also fails the existing dashboard purpose validator.
7. Wrong project and missing rule-read scope reject403. Persisted grant scope reduction takes effect on the next raw read. Foreign owning-account JWT gets dashboard404. Both untrusted and known dashboard browser Origins are denied on management resources with no Access-Control-Allow-Origin/Credentials; preflight also rejects. Owner mutation with untrusted Origin or cookie-only/no Origin rejects403.
8. Current account disabled, session version changed, password change required, global developer login disabled, project archived and project owner changed invalidate existing management grant on the next raw request. Raw self-revoke returns204 and subsequent request returns401 MANAGEMENT_REVOKED.
9. Two actual accepted-but-not-yet-run operations separately lose authority through raw grant revocation or current-owner disable. Worker rechecks real identity/commit boundary, records recovery_required, persists zero new resources and leaves project revision0. Revoked/disabled caller cannot read the operation over management HTTP. Recovery requires new authority; no silent replay was performed.

## Executed commands and results

All commands use backend cwd and the explicit owner-qualified passwordless synthetic Unix-socket DSN (no secret printed). No API startup/migration runner invoked.

| Check | Actual result |
|---|---|
| `go test -race ./cmd/api -run TestManagementCompositeHTTP -count=1 -v` | PASS:3 top-level tests including2 queued-delegation subcases; actual PostgreSQL, zero skips;2.080s final targeted run |
| `go test -race ./cmd/api -count=1` | PASS entire cmd/api package after final fixture guard/formatting;2.438s |
| Global configuration concurrency inspection | No t.Parallel/other AccountLookup configurator in cmd/api; hooks cleaned after each fixture |
| Scoped formatting/whitespace | gofmt applied; git diff --check passed |

Failure transparency: initial queued-delegation assertion incorrectly expected failed; implementation intentionally returns recovery_required for revoked authority. Both runs already showed zero resources/revision0. Assertion was corrected after inspecting the documented worker state contract; no product repair was necessary. Earlier two-test composite run and earlier full package run passed before queued cases were added; final results above supersede those counts.

## Impact and remaining mandatory gates

Test-only implementation: no backend API/permission change and no JS SDK, Flutter SDK, JS skill or Flutter skill contract/version change from this review. Previously assessed additive management SDK releases and exact skill archive gates remain open. Existing runtime authentication is reused; no new credential created outside the synthetic fixture.

This fixture materially closes the prior composite root registration/opaque identity/approval/worker/Core gap. It does not certify every management method, all scope/expiry/rate/CSRF/audit-failure permutations, live providers, five physical index types, SDK apps, real browser/mobile bundle safety, realtime multi-process behavior, Development then same-candidate Staging, owner release approval, publication/deployment or post-release verification. Whole Stage B tasks remain independently tracked. Main process startup is not exercised; its existing gates are mirrored for these routes. New inventory read additions compiling alongside this run are not newly reviewed by this report.

## Exact tested source hashes

SHA-256 at final full-package qualification. Source manifest also retained at `.run/programmable-sdk-review/composite-http/source-manifest.json`; any subsequent source changes require scoped reconciliation.

| Path | SHA-256 |
|---|---|
| `backend/cmd/api/management_integration_test.go` | `3da766ab5b4285c111f42afb60dde1e5b1083c4a82027fe06433654b260b580f` |
| `backend/cmd/api/management.go` | `d3fb8f2b0bb4df47118ce0fa23da782423bcbd5435c641db0cb33dbfd4204f77` |
| `backend/cmd/api/main.go` | `9b45be97408682525ed87942609f245f395105434950c1ee82c5a8a2644dbecb` |
| `backend/cmd/api/cors.go` | `52b7244f31dee43014019983584b02d648c83413d51036310c01153f3bd6bfac` |
| `backend/internal/managementauth/http.go` | `22c83a75441bf7a65ecaf053195fb514dea6f6d7f8a49eebb2c4445509f82175` |
| `backend/internal/managementauth/store.go` | `a5f0acf38de8eed4aa6ba371a0f3fe2d26e02c9b016db52c5155f380b1cb577b` |
| `backend/internal/managementauth/fence.go` | `8bce916dccdd80db0af81f5e2f634d9857455640c6bd36e6ff983c4656c8fd92` |
| `backend/internal/management/http.go` | `ea1458a66563c1eecba2479cef63bb5983537ee577c36d48454588afe44f6d1d` |
| `backend/internal/management/resources_http.go` | `5f5547deb75725f4f4ea76547fbb2308b0984a3ec24abd47825103c06b41b4a7` |
| `backend/internal/management/execution.go` | `aa8ce56f5735f5e5174be34243e8b1c4881f50ee048f53f0fa267432415c3b81` |
| `backend/internal/management/worker.go` | `4a87132c464c5852ccf466aa11c7cdb2eed8a64a3019f7fd148c13e42eab51f0` |
| `backend/internal/managementcore/adapter.go` | `8306065f8e630e845d7c6546b810aae4b3b9542f38d05a8d4ccccdeb644f0b12` |
| `backend/internal/managementcore/read.go` | `1cf5fffb21310e618d55acb74f5474355b32f072bcae8c6c4c0666f13d41609e` |
| `backend/internal/managementcore/configuration.go` | `8fe0c8c645ce45273a76e420e41f573d54224c3fc5bb5e7095e89a5898fc75a8` |
| `backend/internal/managementcore/configuration_collections.go` | `ce9bec2692a91b200368f49aa7b38df24d1a1f1f01b474fee0c7c160a23310e5` |
| `backend/internal/middleware/auth.go` | `035e9652773d99333e18bab998d2de0b0342b81180d4be073894e57ecb888fe9` |
| `backend/internal/middleware/project_owner.go` | `c8d862eab29ec8b0198a81198ae221126c7c076170216cd77d3e4e69402e169b` |
| `backend/pkg/auth/jwt.go` | `53ffeed3ecc760bf2ef029c257d4f62cf1a489ec80c730c19ee43106bf403d55` |
