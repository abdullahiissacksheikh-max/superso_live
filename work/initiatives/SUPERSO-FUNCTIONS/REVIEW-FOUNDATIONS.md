# Independent foundations review

Reviewer: artifact_runtime specialist, acting independently of control, migration and security authors. The reviewer authored artifact/runtime primitives, which are explicitly excluded from this approval scope.

Status: Scoped local native integration/management/SDK/dashboard source corrections independently verified. No entire implementation task or platform approval; live/infrastructure/release gates remain open.

Checkpoint UTC: 2026-12-11T16:09:19.414117+00:00
Base commit: `ceae0d359e3d7c0721fc16dd54b6307204ed96dd`; branch `feature/superso-functions`; candidate is uncommitted worktree content identified below. No other worktree inspected or modified.

## Findings and corrections

1. M06 initially ignored canonical list parameters. Author corrected query validation, pagination and filtering. Read review and final disposable integration tests confirm limit/cursor/search/sort/environment binding; resolved for this foundation scope.
2. M01 initially mapped unsupported/disabled runtimes to 503. Author corrected `RUNTIME_UNSUPPORTED` to HTTP 422. Focused HTTP 422 and unknown/disabled runtime store assertions pass; resolved.
3. Migration tenant negatives initially failed with missing random parent IDs. Author corrected fixtures to use valid wrong-project objects/functions/deployments and assert SQLSTATE plus exact composite-FK constraint names. Read review and independently rerun tests confirm this correction.
4. Secret primitive initially allowed 64KiB individual values, while canonical individual limit is 16KiB. Author corrected to 16KiB; 16KiB acceptance and 16KiB+1 denial tests pass in final independent rerun; resolved.

5. Subsequent lease review found expiry could pass during runtime-lock wait or callback. Author added post-lock and post-callback DB-clock checks; real `pg_sleep` fixture proves expired callback writes roll back. Attempt worker/generation/state are now explicitly checked with negative tests. Resolved for database mutation primitive.
6. Resource locking initially preceded project locking, creating an activation/lease lock inversion. Author restored project → function → worker → resource/attempt → job/lease → runtime ordering, with deterministic blocking-project fixture and runtime-lock expiry fixture. Final independent run passes (40 test/subtest passes); resolved.

## Independently reproduced checks

Latest prior review timestamp UTC: 2026-12-11T16:18:02.276873+00:00

Final re-review UTC: 2026-12-11T16:13:54.440937+00:00

- Final `go test -race -count=1 ./internal/modules/functions/control ./internal/modules/functions/migrations ./internal/modules/functions/persistence ./internal/modules/functions/security ./internal/modules/functions/broker ./internal/modules/functions/orchestration`: PASS, 49 test/subtest passes in six packages including broker and orchestration; no skipped tests reported.
- Final `go vet` on these six packages: PASS.
- Read review also covers persistence activation/disable/idempotency changes. Activation rejects a missing trusted validation hook. The injected fixed test validator is fixture evidence only; live artifact/policy verification remains pending.

- `go test -race -count=1 ./internal/modules/functions/control ./internal/modules/functions/migrations`: PASS before re-review corrections (20 test/subtest passes in two packages).
- `go test -race -count=1 ./internal/modules/functions/control ./internal/modules/functions/migrations ./internal/modules/functions/security`: PASS during correction round (25 test/subtest passes in three packages); superseded by the final four-package run above.
- Targeted `go vet` on the same reviewed packages: PASS.
- Disposable PostgreSQL fixture created its own private Unix socket cluster; migration tests exercised 31 table / 290 constraint-index inventory parity, selected named denials, upgrade ledger replay and dump/restore. This is a synthetic local fixture, not shared Development or Staging.

## Review limits

Metadata/configuration/write-only-secret routes now have opt-in main assembly behind FUNCTIONS_CONTROL_PLANE_ENABLED; the reviewer never started that API against a shared stage. Default missing vault/grant qualification dependencies deny dependent writes. Project relabel/archive/delete integration, complete admission/worker service integration, real secret custody/wrapping/revocation, guarded service broker integration, and complete endpoint coverage remain unverified. AES-GCM AAD/random nonce and deny-by-default grant primitives do not qualify those service boundaries. No hostile code or real provider was executed. No complete Functions task, Development/Staging gate, security acceptance, release or production readiness is approved. SDK review is limited to candidate source, local mocked contract/regression tests and targeted static analysis. No real backend, external-app platform build, published package or runtime lifecycle is independently approved by this reviewer.

## Independent SDK candidate review

Reviewed the five application methods in both authoritative SDKs and their shared transport changes. Exact four-route mappings, shared authentication, idempotency, accepted/completed distinction, result failure-as-data, cancellation distinction, and absence of management/private APIs are consistent with the blueprint. Documentation labels the additions unreleased and leaves package versions unchanged. Subsequent author self-review identified array custom serialization/accessor input not fully covered by strict JSON validation; correction now rejects custom array prototypes/properties and inspects index descriptors without running hooks. Final independent typecheck plus seven Functions tests pass. Flutter adds an aggressive POST retry policy fixture; all nine focused tests and targeted analyzer pass. No blocking source issue remains for the local SDK candidate scope.

- Independently executed `npm run typecheck && npm test` in `supersosdk`: PASS, 193 tests, zero failures/skips.
- Independently executed `flutter test --no-pub` in `superso_flutter_sdk`: PASS, 298 tests.
- Independently executed `flutter analyze --no-pub lib/src/functions lib/src/client/superso_http_client.dart test/functions_test.dart`: PASS, no issues.
- These suites use synthetic/mocked transports and do not prove server runtime, Development/Staging or publication acceptance. Flutter transport cancellation bounds the client wait; it is separate from explicit server execution cancellation.

## Frontend metadata slice review

Read-reviewed Functions service, overview/details components and feature-gated navigation/routes. Shared authenticated Axios client and canonical M01/M02/M03/M06 routes are reused. GETs use abort/stale guards, text rendering escapes supplied strings, and forms provide labels/status/alerts.

Finding: list search/refresh/project effects shared a generation counter with create; changing search/project mid-create ignored its finalizer and left `saving` true indefinitely. Author separated project/create identity and reset project state, added synchronous duplicate-submit guard, project/body idempotency binding, form busy state and stable submit label. A second review found project ID alone could not reject original A completion after A→B→A navigation. Author now allocates a new object identity for every project visit and compares it on all mutation completions/finalizers; source re-review confirms resolution. Behavioral browser proof remains pending.

Independently executed `npx tsc -p tsconfig.app.json --noEmit` and `npx tsc -p tsconfig.node.json --noEmit`: PASS. No real browser/backend, mobile/light/dark workflow or accessibility acceptance is claimed; full 20 workflows remain pending.

## Native database broker primitive review

New broker adapter read review found service-mode dispatch forwarded a present application subject into Rules.Evaluate. Canonical service mode requires nil subject; caller mode requires the actual bound subject. Matching grant mode must be the same across all authority layers and dispatch. Author added trusted admitted `Authority.Mode`, requires same-mode grants in every layer, forwards subject only for caller mode, and added service+present-subject / mixed-mode denial tests. Source re-review and final independent race/vet checks pass; resolved for the unwired adapter primitive. Missing real OperationGuard denies dispatch, but its injected test guard does not qualify online lease checks, budgets, durable deduplication or uncertain effects.

## Orchestration incremental review

New `orchestration/heartbeat.go` and `outbox.go` source review is limited to persistence primitives. Finding: concurrent heartbeat callbacks may upgrade shared owning build/execution locks after taking job/lease locks, creating a lock-upgrade deadlock. Author corrected owning build/execution/deployment locks to exclusive locks in consistent project-first order, and added eight concurrent same-lease heartbeat calls under a bounded context. Independent final six-package race/vet run passes; resolved for the persistence primitive. Generic callbacks must not upgrade shared authority locks or perform external effects; future callers require separate review. Outbox append uses the producer SQL transaction and dispatcher snapshots/deduplicates pending deliveries with unsupported filters failing closed; actual service producers, event admission, scheduling, signed ingress, retry/fairness/resource qualification remain absent/unverified.

Final incremental review UTC: 2026-12-11T16:20:31.126641+00:00

## Later native integration / management / dashboard re-review

The earlier hash table remains the earlier reviewed foundation snapshot. New root integration and SDK dashboard changes require this incremental review; they are not implicitly approved.

- Independently executed `go test -race -count=1 ./internal/modules/functions/control ./internal/modules/functions/management ./internal/modules/project/... ./internal/modules/apikey/...`: PASS, final 41 test/subtest passes across 22 packages after corrections. Matching targeted vet passed. These are private disposable PostgreSQL/native-JWT fixtures, not shared-stage startup.
- Management store read review finds metadata-only secret projections, distinct injected wrapping/MAC keys, tenant/config ancestry, strict shape/limits and immutable revisions, current key allowlisting, grant-hook fail-closed behavior and revocation fences. HTTP encoded-body limit corrected to320KiB with a real native-JWT/SQL secret fixture whose valid16KiB escaped value encodes above64KiB. RegisterOwner now orders static runtime/secrets routes before dynamic paths; runtime key configurations is covered by a passing route fixture.
- Lifecycle review finds physical deletion checks archive state and default-denies missing real drain/purge callbacks. Archive/restore race corrected by fencing function epochs/disable/cancel in the native archive/status mutation transaction. Passing fixture archives and restores before asynchronous callback and confirms old authority remains revoked. Durable internal-project-deletion fencing blocks restore/update/relabel after erasure starts, remains through cleanup failures/retries, and is removed only in the same final physical-delete transaction.
- Full UI source review requested project-keyed Secrets panels and shared-action scope resets to prevent plaintext/selection retention or stranded busy state across project navigation; opaque log cursor pagination/server ordering rather than deduplicating per-lease sequence; stable busy-button accessible names; asynchronous secret-preparation guard; exact-case source manifest lookup; accurate referenced-secret deletion/anonymous-policy qualification copy. All listed corrections source-reviewed and independently verified with20/20 mocked React/wire tests using the existing UI harness, plus app/node TypeScript checks. Project settings now has a keyed inner component resetting its picker cursor/selection and explicit unsaved-draft/load-current quota/retention controls. No live dashboard/backend/device/accessibility20-workflow acceptance is approved.

## Final incremental build/checkpoint

UTC: 2026-12-11T16:46:20.369795+00:00

`go build -o .run/functions/guest-qualification/compile.U30kPq/api-control-review ./cmd/api`: PASS. Binary was never executed. Native integration tests use real existing JWT middleware and disposable SQL only; they do not qualify shared Development/Staging, real external cleanup, tenant runtime execution or release.

## Candidate SHA-256 at this checkpoint

Hashes identify the reviewed uncommitted snapshot; subsequent changes require impact-based re-review. This reviewer did not approve their own artifact/runtime/supervisor or guest adapter implementation. Separate independent author review is required for those paths.

| File | SHA-256 |
|---|---|
| `backend/cmd/api/main.go` | `c2991c43151e44431605afe7394476956142db21dcabc4aecb61dc2ab4011e44` |
| `backend/internal/modules/apikey/policy/policy.go` | `a691217fba504222ffa71b3b2f446573b74b5bbab03df01e07658b8746310e9a` |
| `backend/internal/modules/apikey/validator/api_key_validator.go` | `32fc554702086b4f2a60186bfe4a47ffdf933ded401f5e1a13ba49d658351da9` |
| `backend/internal/modules/functions/broker/database.go` | `161dba1496d622b433a846b2b619c996f793e3cfdd40c5d8b208b3df54858483` |
| `backend/internal/modules/functions/broker/database_test.go` | `d0ef7df6463efa81cddb579cda528fc4328afbbc4aeb4f4bb8ed776324834d58` |
| `backend/internal/modules/functions/control/catalog_http.go` | `2cf793f58c965396de4e39939c86559a3cb88e130fc5e14c3ec222e784e6431a` |
| `backend/internal/modules/functions/control/control_test.go` | `9d842275496c5f04bc1a78edd71280b1b841311fdd388bbbb763ec805111740a` |
| `backend/internal/modules/functions/control/http.go` | `ba10038c842b9b4cdf2dbad920d5fce4a781980f4b9348a768221a4f961723aa` |
| `backend/internal/modules/functions/control/lifecycle.go` | `de21264a2a9293384a3587eecefcaf094b5882d249a34bfed328648977ba93c7` |
| `backend/internal/modules/functions/control/management_http.go` | `e642dd8e989e30a17e14bea57d72444708b9887b0b109b632d2b6723cfbd87bc` |
| `backend/internal/modules/functions/control/model.go` | `20a470d3b57c607659bfa12349584c137bd5476a2d881442693c0b682d481056` |
| `backend/internal/modules/functions/control/native_review_test.go` | `7f9e5b96aa71b48bae9059bcaf3c8a180841730a55ae05ed124f01ff4e53d19a` |
| `backend/internal/modules/functions/control/runtime.go` | `28a55078392e643fd00de541e228365023a1e81aa08232c4d6c500b15acb0f37` |
| `backend/internal/modules/functions/control/store.go` | `ca78a925b9081cec13a630b0f765a0ad4e33753ecf6642a12ec251086ab863b0` |
| `backend/internal/modules/functions/control/store_test.go` | `9996a0409c5feff5318e25bdadaca88c7504d7ddf7d0bd90b0cdef111f7db95f` |
| `backend/internal/modules/functions/management/configurations.go` | `f13ff541175bfeee9671d52c00b844a30a068e1a03fb8f973d44f3099f853f22` |
| `backend/internal/modules/functions/management/custody.go` | `dde42f8c089d1d0b283b7706723f91c571fb4d4cf971f4d559e7c7787be57d4f` |
| `backend/internal/modules/functions/management/lists.go` | `254d334a4951fa6bd61dba9187e5107364fd447d294f88c2354d52caabf2913b` |
| `backend/internal/modules/functions/management/management_test.go` | `37eb6fbb36135db6f4d7a2b3bca9b886c183c2bccb3dfc356d78ee2ea27d4fc8` |
| `backend/internal/modules/functions/management/models.go` | `fb2d1644acfe69bfd9ab5cd0ed4ac74f619349e748f9495848340202c198e250` |
| `backend/internal/modules/functions/management/secrets.go` | `296d3730f280136128e900b8c47579d2ddb4f47b784ce2f315fb9397bdb04b7d` |
| `backend/internal/modules/functions/management/store.go` | `6ae242ccfa3826ec6b186fafab4d7f63565848261dbaea11505d515379ae911c` |
| `backend/internal/modules/functions/migrations/001_native_schema.sql` | `d132573c66d175b4128b620e5de82092bf1084814e897e190633a3d821e9adb1` |
| `backend/internal/modules/functions/migrations/migrations.go` | `7ddc6f84c2a4c872b7a9277ac640f8e82148efbdbf575660a4b9651f1d0a0fab` |
| `backend/internal/modules/functions/migrations/migrations_test.go` | `b8ad79345d5e78cebeed0d31c1c50f5204fb0f84a139d933d8478b2814f9ebaf` |
| `backend/internal/modules/functions/migrations/testutil/cluster.go` | `f6f127f5184e39166b323068149847c354bdf7db8476138ffd124555c54a4019` |
| `backend/internal/modules/functions/orchestration/heartbeat.go` | `32aa86e7c3927e9a4c21c9e93c6195756d8850c9981dbbf89220d2a865766367` |
| `backend/internal/modules/functions/orchestration/orchestration_test.go` | `54501065246226da163c70f153a38f1e65b0dc254df865b567d99aedd797d18d` |
| `backend/internal/modules/functions/orchestration/outbox.go` | `8effbb600ae6bac78327e1aed80d38f8da5f3dc8b68ae85c385ddd88f1df9a3b` |
| `backend/internal/modules/functions/persistence/leases.go` | `440f1ea99e924910a1ff7cfe510bc0ba314789ca084f7062b49b374788ecf3c3` |
| `backend/internal/modules/functions/persistence/models.go` | `ccad1361056a82b054f3af8369f828e168270e253cb0f2b1babd62aaa520055d` |
| `backend/internal/modules/functions/persistence/mutations.go` | `436ae6b2c6f476454e1bb15f9df893b874fdc58d03570e301cd4e7a7a1d2ccb0` |
| `backend/internal/modules/functions/persistence/transactions.go` | `d887735cfb6e3f359b0aed47b0f96e8670387a1405fa45de4346c7c7d6de72d2` |
| `backend/internal/modules/functions/persistence/transactions_test.go` | `c44509903cdfce42454990df2c7f04570b346bc5dcc8c30d632b6b123c6fff52` |
| `backend/internal/modules/functions/security/grants.go` | `96649a093e30ef03d49ee60a4cb87f6cfb378321d67d12a16a682d2edc5b6671` |
| `backend/internal/modules/functions/security/security_test.go` | `9f7b0166fbd8a067f2c688634c5126f6f1b79526f26b7a8d9a2416f7c284eb6d` |
| `backend/internal/modules/functions/security/vault.go` | `00a41b7f9a944f631662062debcbec013f5310db5072a3f723dc028b77f82dc0` |
| `backend/internal/modules/project/errors/project_errors.go` | `c5fa24cd603f779b858a1201478c86fb8dea43dfeadcf879eff39c4b39f0a923` |
| `backend/internal/modules/project/handler/project_handler.go` | `d139edc67f676515ef821db49f07c4438f7f8e54a20172a61ad0d2cfb5042cca` |
| `backend/internal/modules/project/repository/project_repository.go` | `8f50bc93535df210223cebfb343bf21b4815eedb3522b6bb768491a0079087d7` |
| `frontend/src/components/functions/shared.tsx` | `f1e75ff57434accea7fb80e0ed79bb2a305d186c5596834c7d6c7f6cd917aa98` |
| `frontend/src/pages/projects/ProjectLayout.tsx` | `b40061ca849bb8fb778efc6c307c2ae64ca0c157ed4e858204273d3113aac5a1` |
| `frontend/src/pages/projects/ProjectOverview.tsx` | `0bf3ef7eb740eff1a73c94b94c3f76efaf457405eb7cb16c85b7d47e8b70aef0` |
| `frontend/src/pages/projects/functions/FunctionDetails.tsx` | `01e3b763f89c190c73fb2661f82e9597ea6b146a9832b96692eb381f65698f5f` |
| `frontend/src/pages/projects/functions/FunctionsOverview.tsx` | `165be8b5a467a1ee1233253233018f48570974c1e44046b36a0b62e6e942f1f8` |
| `frontend/src/pages/projects/functions/FunctionsProjectSettings.tsx` | `2c62ffa92f116d8ea31dc8cee1cdf6582e728d5bc8f45e020d02a8a347c02ae4` |
| `frontend/src/pages/projects/functions/FunctionsWorkspace.tsx` | `67462e7d04415ba957f9e3eeadd1b3c77d672a0016e3d989be411f4579228324` |
| `frontend/src/pages/projects/functions/panels/ConfigurationPanels.tsx` | `ed2c1ed00b3a5b8799532e2969bd1db29fcb2970cdef8d478e9ecbb4e71f9818` |
| `frontend/src/pages/projects/functions/panels/ExecutionPanels.tsx` | `0319672c53784ca8e93ae98881edabe58be4b324fa6c32096c54245215b36c18` |
| `frontend/src/pages/projects/functions/panels/LifecyclePanels.tsx` | `b0b3b53693a0bf1d85c3e0ec37629e829e0189ba10f09e12eac8ba828e4776b3` |
| `frontend/src/pages/projects/functions/panels/OperationsPanels.tsx` | `8a7cb72c3e0b270f5eff9d27efe4a926f05ff79ccf7fd74072007aee3602d446` |
| `frontend/src/pages/projects/functions/sourceArchive.ts` | `6f80c024cc0a17c5a61c609eca3d9d66ca016f7e6e076e8ba5c4c5dc292774ee` |
| `frontend/src/routes/AppRoutes.tsx` | `c9a3678616f7e3d595dd2bb7d9a5e51d9a6d6aefb2d9f7568e4bb889b1ac42d0` |
| `frontend/src/services/functions.service.ts` | `92d567d2747428026b59c73cd0d0aab1f3000b48509b1506dc9673fd5460541d` |
| `frontend/tests/functions/IMPLEMENTATION_EVIDENCE.json` | `4557e1af5232a7289ed55b95a7603433e7408742d7d5410c04bf9f044f87e4eb` |
| `frontend/tests/functions/README.md` | `e8fd3e65f14f6fb343c0236ba415f690f85b3bee26f88eb0ff77306471a2df5b` |
| `frontend/tests/functions/ui.test.tsx` | `04760101b0261bf071fde5a9dffb64f19f3cbe42b2bfec745af50e6897aeff1c` |
| `superso_flutter_sdk/CHANGELOG.md` | `cca80a9153ca211d821bfb3cdfab9cbed1b45cda3ab5b4ef14b0c0ed39f6436d` |
| `superso_flutter_sdk/README.md` | `0207e04a8e59fc708ddae3e60af4079100391a0d3ce1245ae6ace2fe6196f463` |
| `superso_flutter_sdk/lib/src/client/superso_http_client.dart` | `6a4a0719c2c665cdd94d21a481cc0ae84efde93d82281b0ff3d23eb804776c38` |
| `superso_flutter_sdk/lib/src/functions/functions.dart` | `686f06aafcdd41b3117a72fe954d7b93f65ef01f51d53c1d52795fce6071aaa8` |
| `superso_flutter_sdk/lib/src/functions/functions_module.dart` | `54283c8771089b9b9dfc810d0e58ea377b12ce933e64381dd60a8cafb55643f6` |
| `superso_flutter_sdk/lib/src/functions/functions_types.dart` | `04cb420b082897538d5a1f616f395af0dfdb864403052b63a5bae52ef51353ef` |
| `superso_flutter_sdk/lib/superso_flutter_sdk.dart` | `fdb2cab7b7f98551adc2aa810155430e05bc28f3b3731690f5dffdc83a782b25` |
| `superso_flutter_sdk/test/functions_test.dart` | `6aea163b3492162f4787ede8bb72a527ad527fb08f435b4b091fc7aeffb9d125` |
| `supersosdk/CHANGELOG.md` | `8a069d0e9536dc2dbc67295ce592febbf15e4ec52ad1999702fceefe5b8e87d1` |
| `supersosdk/README.md` | `fbcce608b3b1d19762f63dc00a1eba0e386475658277fe4c598486192bec0a2b` |
| `supersosdk/index.ts` | `2edc89b20e204fdbd46f8e5434d793c84dc245c2557119119c3190557a6ef989` |
| `supersosdk/src/client/HttpClient.ts` | `b2a7b445f55c4a922c6683747365600e6ef8cab5d6264cb285d8bd9280be5daa` |
| `supersosdk/src/errors/SupersoError.ts` | `44220d41d2eeb4959b61f141973e4b0c86e660059bc391b8a36b6df7c38f1f34` |
| `supersosdk/src/functions/functions.ts` | `164b755363a7073f430b656ae32e1e61855a8e1065f7f236d63e741101cac6bc` |
| `supersosdk/src/functions/index.ts` | `ea84d20c8a9f703ce7c88b2b3f23827d79008edb0c9b1eb493fc4b7f87d39d53` |
| `supersosdk/src/functions/types.ts` | `4c72adfacb09681e0e3174cf391dc22237094f009b126d6b1b7bccc06569507a` |
| `supersosdk/tests/functions-contract.test.ts` | `63843cc33ac1d0b7dcb8291afffa400b369518c63da2a3a27a5f0fa6be2135e2` |

Isolated compile artifact SHA-256: `94d332dbc2a897674186e86a8cd27543f58158ab62b39590b6791a17f2cbf979` (not executed/release-approved).
