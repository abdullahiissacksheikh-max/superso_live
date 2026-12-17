# Independent root legacy glue / conflict boundary review

Date: 2026-12-11. Reviewer: SDK/DX specialist, not author of the listed root glue/error files. **Targeted root glue PASS** at the frozen hashes below. No product edits; probes are ignored overlays. This reviewer authored underlying collection/native-service changes, so this report does **not** independently approve those dependencies; the lead's separate review remains required. Full tasks/Staging/release remain open.

## Source assessment

`cmd/api/management.go` installs the existing shared external mutation recorder on rules/policies and the shared legacy collection service. The latter delegates to the repository used by native document operations, closing the facade-only wiring omission. Missing actor and the two explicit system initialization labels map to zero actor plus `system.` events; actual dashboard UUID actors retain `dashboard.` events. There is no project-owner identity fallback. Missing mutation context rejects rather than fabricating attribution.

CollectionHandler.CreateCollection takes typed admin_id from the already authenticated dashboard locals, rejects missing/nil identity and attaches server-assigned action/path to c.UserContext. It does not trust an actor supplied in JSON. Purge attaches the actual developer identity and still delegates owner/name checks to the authoritative repository. Typed coordinator errors preserve HTTP status/code through wrapped errors, with fixed public message rather than the underlying diagnostic. Existing dependency/confirmation domain errors retain their safe legacy shape.

Management classifiedFault maps wrapped PostgreSQL40001/40P01 to409 VERSION_CONFLICT and55P03 to409 PROJECT_BUSY, using fixed messages. Unknown diagnostics become503 MANAGEMENT_UNAVAILABLE. safeError uses the same classification for persisted operation error codes. Current Fault constructors reviewed in management/Core use fixed safe codes/messages; no driver message/detail is copied into the new mappings. This is classification/response behavior, not an automatic transaction retry or reapproval mechanism.

## Independent actual PostgreSQL / in-memory HTTP probe

`.run/legacy-glue-review/probe_test.go` is injected as a virtual cmd/api test through overlay.json. It reuses the existing composite fixture's **actual registerManagement**, JWT verification, project-owner middleware, current-account lookup and isolated PostgreSQL, then adds the actual CollectionHandler routes. The owner JWT is generated from a synthetic fixture identity/key; no owner credentials or real sign-in are used. Fiber app.Test starts no listener and loads no .env.

Verified:

- Unauthenticated create rejects401; a valid other-owner JWT rejects404 PROJECT_NOT_FOUND without mutation. Initial probe incorrectly expected403; assertion corrected to the existing project-enumeration protection, not a product change.
- Owner create with a forged actor_id JSON field succeeds using the real authenticated owner for one dashboard.collections.upsert audit/revision. Repeated identical create does not churn the head.
- Internal unattributed collection initialization records zero actor/system.collections.upsert, not a dashboard owner.
- Active operation rejects owner create and purge with409 PROJECT_BUSY and leaves metadata/head unchanged.
- An injected management audit storage constraint failure returns a generic legacy500 without private constraint/table diagnostics and rolls back metadata/head. This unknown legacy failure behavior is distinct from management API's503 unknown-error contract.
- After removing the fixture-only failure and busy marker, owner purge succeeds and records actual owner, fixed purge action and exact2→3 revision transition.

No denied-rule/already-started-authorization timing scenario was run. Static ownership/attribution and ordinary mutation/error wiring are the scope.

## Executed checks

Independent probe PASS `-race`1.785s. Final combined command:

`go test -overlay <workspace>/legacy-glue-review/overlay.json ./cmd/api ./internal/management ./internal/modules/database/handler -run 'TestManagementComposite|TestReviewRootLegacy|TestDatabaseConflict|TestRulesMutation' -count=1 -race -json`

PASS six top-level+two nested events, zero failures/skips. Package elapsed cmd/api2.268s, management1.857s, handler2.379s. Includes existing composite device/plan/draft, raw credential/current owner, queued delegation checks; the four-case wrapped SQL-state response matrix; and safe wrapped coordinator-code handler tests. SQL-state mapping tests inject driver error objects; they are not a claim that each SQL failure was caused through a real live request. The metadata/actor/rollback probe uses actual fixture SQL and real middleware.

Structured result `.run/legacy-glue-review/final-verification.jsonl`, SHA-256 `55dcb09c2c26cd0124d5d1ebd20c9ebbd0fae78ffeb95b1706307ac81705a101`. Six-file source/fixture manifest `.run/legacy-glue-review/source-manifest.json`, aggregate SHA-256 `bf4396dbff42d86992ecfa9695e4a756a4cd3d9d195201227c2bbee22bbeb198`; all six hashes remained unchanged during the final checks.

| Reviewed root file / supporting fixture | SHA-256 |
|---|---|
| `backend/cmd/api/management.go` | `b4be446ec08f579f5d0ac4cd4ab6ae4a228988c70df05ef199c6cbb62cae23a4` |
| `backend/internal/modules/database/handler/collection_handler.go` | `4a92e842cad5d09cb85850aab04707ed081c8050fd7a59944bf49f065926dd42` |
| `backend/internal/management/model.go` | `b2bcb27fdc1708b248f1299692469b4808c592a625f638f8a902458b9dc0878c` |
| `backend/internal/management/http.go` | `9ca9a046dbbb969bcf9b857f5bee63d6012caf2fbcc1c6fbcbbbe0666136f6a2` |
| `backend/internal/management/conflict_http_test.go` | `c1035b9b582bc2b464448a53e15f47bed18040cae7c01dc811796d87b214e9b1` |
| `backend/cmd/api/management_integration_test.go` | `3da766ab5b4285c111f42afb60dde1e5b1083c4a82027fe06433654b260b580f` |

## Scope limits / handoff

No blocking finding remains in this targeted root glue/error boundary. Native transaction author checks are separate; this report does not replace independent review of their implementation. Earlier SDK initialization/preflight/authorization timing remains open and unverified. Generic index preparation/coordinator phases, full public contracts, actual SDK/agent/browser E2E, cross-stage compatibility, load/recovery, same-candidate Staging and release/post-release verification remain their own mandatory gates. No whole PROG task is marked passed/done here.

No secret retrieval, API startup, shared-stage migration, provider call, publication, deployment or Production access occurred. Only dedicated workspace PostgreSQL schemas and synthetic credentials were used. JS/Flutter public package/skill surfaces are unchanged by this review; no versions or archives changed. Review ownership released.

## Independent addendum — live rule cache generation (2026-12-11)

Targeted root-only source review: **PASS within this slice**. `DeployTx` and `DeleteTx` advance the existing project collection-state fence after their scoped live-state update and before their immutable event, using the caller's same transaction. Failed CAS/missing/default deletion returns before the bump. The fence helper requires exactly one project row; failure propagates, so committed live state cannot silently omit its generation advance. Draft saves and rollback-to-draft retain existing live-rule semantics and do not bump the fence. Redeploy remains an explicit deploy/history operation and advances generation. The existing monotonic project-generation cache/guard wiring was independently reviewed earlier; this change supplies that generation for live rule mutations without waiting for expression expiry.

`prog13_rules_test.go` still tests migration 005 in isolation for its failure/data-preservation case, then applies 006 before testing current repository runtime. No production behavior or historical evidence was edited for this review.

Independent execution on the qualified workspace PostgreSQL cluster, with per-test isolated schemas and no API startup: root's live/draft generation test and both repository rule revision/migration tests passed under `-race -count=1` (Core 1.657s; repository 2.273s). An ignored overlay adds two cases proving deploy/delete advance generation inside the transaction and that an intentional rollback restores the original generation and undeployed live state: PASS 1.744s. Existing realtime `TestOlderCollectionStateCompletionCannotRegressGeneration` also passed under the race detector. These are source/isolated database/cache-unit checks, not live realtime client, staging or full security acceptance.

Stable three-file SHA-256 manifest: `.run/rule-generation-review/source-manifest.json`, file hash `26f0ea593a524da1c258498500cdb680930b518afd26219957344c0fb8854d06` (rechecked unchanged after tests).

| Root-owned reviewed file | SHA-256 |
| --- | --- |
| `backend/internal/modules/database/repository/rules_repository.go` | `01ea17f83803300f69a9f3e887cbe3b3eac10d95cae65e18fdff14026c5ae6a1` |
| `backend/internal/managementcore/rule_generation_test.go` | `e814d375c946cd8a7b95aa8b9d26a26fe93309f66f9faf434113eede72a6af06` |
| `backend/internal/modules/database/repository/prog13_rules_test.go` | `ac14467b03a0789ed07539b7e530107258aa0e1c8d72035a797489e22fca4d4d` |

No blocking finding in this delta. No product edits, credentials, provider/network calls or publication. No SDK or skill contract changes. Earlier authorization/preflight timing remains open and was not exercised by this review; whole-task/release gates remain open. Review ownership released for the stable checkpoint.

## Independent prepared factory and legacy index glue review — continuation 005

2026-12-11. Reviewer: phase_review (AI), distinct from root integration author. **PASS for the three frozen files below and ordinary functional integration measured here; no blocking finding.** Reviewed management/commit_fence.go startup setter, cmd/api/management.go prepared-adapter/authorizer/legacy-index recorder wiring, new physical_management_integration_test.go and reused fixture/fence boundaries. No product source edited.

Factory constructs one identity service, one Core adapter and one coordinator, completes collection/index cursor dependencies, validates/installs PreparedCoreAdapter on that same coordinator and installs its preparation authorizer. It supplies CurrentOwnerTx and a coordinator CommitFence calling identity.FenceGrantTx with the caller's existing transaction. Resource activation identity checks therefore use authoritative account/project/principal/grant SQL in that transaction; no second coordinator or replacement authorization engine is introduced. Legacy indexes receive the existing same-Tx recordExternal closure before identity/management routes are registered. Main starts workers only after this factory returns; startup-only setter is not used after routes/workers are published. The prepared adapter's nonnil requirement is source-inspected; no dynamic hot-swap safety is claimed.

Independent backend command: `env -u DATABASE_URL GOPROXY=off GOFLAGS=-mod=readonly MGMT_CORE_TEST_DSN='<designated workspace prog12_core Unix-socket fixture>' go test -race -count=1 -v ./cmd/api -run '^TestManagementPhysicalCompositeHTTPUsesStoredGrantAndCore$|^TestManagementLegacyIndexFactoryRecorderSharesHeadSnapshotAndAudit$'`. Actual socket `.run/p10/socket`, port55510, synthetic postgres user; fixtures use isolated schemas. **2 tests passed, zero skips/failures, package1.717s.** An initial invocation supplied an unused MGMT_COMPOSITE_TEST_DSN variable, so both tests skipped; that attempt is not acceptance evidence. Corrected explicit MGMT_CORE_TEST_DSN run above executed both tests.

First test obtains an actual stored device grant through in-memory HTTP with synthetic account/dashboard signing data, owner-confirms and applies a declarative collection/index plan, executes the factory coordinator and verifies succeeded/retired/revision1, ready+physical_verified status, one completed job, list/export success and dashboard-JWT/public-key rejection as management grants. No real browser/account/session/provider is involved; export content parity and direct pg_catalog assertions retain their earlier separate Core test evidence rather than being inferred solely from this export200. Second test verifies factory-installed legacy create/rename/status/delete each advances the shared head/snapshot/audit with actual owner attribution; matching rename is a no-op; synthetic audit insertion failure rolls native rename/head back; active project operation blocks new legacy metadata. This is functional/transaction evidence, not the restricted timing assignment.

SHA256 matched before/after:

- backend/internal/management/commit_fence.go: `5e8a4bca27a0c792d50bcac4069717060e2105d8f11c163bad1a9ff161ee88ae`
- backend/cmd/api/management.go: `3d2bf5d86e4c580daa80194be48ac55083f964f7bf48c85095380f777f0d4f32`
- backend/cmd/api/physical_management_integration_test.go: `2c8d379edf327061afea7f2d1d8696ebdfecc48be56bf48c2b26c2c6cbfcb6b6`

Actual server worker start/shutdown, broader physical lease/cancel/crash/security qualification, unavailable authorization/preflight timing verification, live Development/Staging and release gates remain open. No API listener, real secret retrieval, shared-stage/provider/remote/Functions access, publication or deployment occurred. No whole task passed/done claim. Review ownership released for integration.

## Independent parent project lifecycle glue review — continuation 005

11 December2026. Reviewer: legacy compatibility AI agent, distinct from root author of this parent glue/callback/HTTP delta and phase_review author of the native parent baseline. **Targeted root glue PASS; no blocking finding.** Reviewer authored older legacy index recorder code and does not self-approve that baseline here. Reviewed management/project_maintenance.go, cmd/api/project_maintenance.go, management.go callback/shared guard, main.go named lifecycle ordering/first-party guard/media reconciliation grouping, project deletion response and new root HTTP fixture. No product edits.

The maintenance audit callback verifies exact project owner, archived status+flag, receipt actor/ID and cleaning-versus-ready state for two fixed lifecycle events. It appends same-Tx audit with the persisted manifest digest and receipt correlation, leaving management grant/operation NULL; no fabricated grant, external-mutation snapshot or nontransactionalDDL inside coordinator snapshot transaction. Module receipt/callback remains the durable recovery authority. Shared recorder reuses the native maintenance guard before ordinary coordinator recording. First-party middleware follows existing dashboardJWT/ownership middleware, allows reads and exact root DELETE retry, gates other mutations, sanitizes unavailable state, and explicitly rolls its short guard transaction back before c.Next. This early check does not claim to serialize every subsequent external provider request; module/SQL guards remain authoritative. Main uses named internal index cleanup before the externally skippable storage step; force_external cannot skip that internal cleanup. Media startup reconciliation now follows the same optional media worker selection as sweeper/shutdown, preserving all-enabled defaults.

Independent commands from backend with DATABASE_URL unset, GOPROXY=off, GOFLAGS=-mod=readonly and explicit designated workspace Unix-socket MGMT_CORE_TEST_DSN/prog12_core + PROG13_COLLECTIONS_TEST_DSN/prog13_collections:

- `go test -race -count=1 -v -run '^TestIndexParent|^TestProjectIndexLifecycleHTTPReceiptAuditRetryAndParentCascade$' ./internal/modules/database/repository ./cmd/api`: **native parent8top+2subcases PASS2.301s; actual root HTTP1test PASS2.518s**, no skips/failures. This reruns ordinary functional fixtures, not restricted authorization/preflight timing verification. The HTTP fixture uses the real grant→plan→physical preparation path, actual project repository/service/handler/routes and mocked failing external cleanup:409 leaves archived parent+ready receipt after verified artifact removal; restore/ordinary mutation409; exact DELETE retry+force_external200 cascades catalog; two NULLgrant/NULLoperation audit events and stable64char manifest digest survive parent deletion without duplication. Empty unrelated media audit table is a minimal fixture dependency, not media/multiservice live acceptance.
- Ignored `.run/project-glue-review/callback_review_test.go` via `-overlay .run/project-glue-review/overlay.json` (absolute in-workspace path) adds **1top+5subcases PASS2.084s**: wrong owner/receipt/state, unknown event and nil transaction rejected; successful started audit rolled back with caller transaction; ready completion retains actual owner/receipt correlation, NULLgrant/NULLoperation and digest. No source test edited or server listener started.

Nonblocking source comment nit: project handler's earlier comment still says no resources are deleted on cleanup failure; actual root response correctly says completed steps may already have removed resources. Response behavior is truthful and tested. No implementation correction required for this review scope.

Stable reviewed SHA256:

| File | SHA256 |
| --- | --- |
| `backend/internal/management/project_maintenance.go` | `dc6225a44fad9a3efdaeba42fb45aa4f58aede8ee3e5bc290c4443b21982b183` |
| `backend/cmd/api/project_maintenance.go` | `8188875aee3da46b3da09500a8f8ce2db68f48c6ff80644b852032512286995b` |
| `backend/cmd/api/management.go` | `b1440a8ce8d746fa743464e8ec2e53ff26a82195fda5bafd9d003a97374a2e56` |
| `backend/cmd/api/main.go` | `425bc5f9086fd847f8fc59f0d5caa056f6f84b68131907bc37670b1c67c7f8d6` |
| `backend/internal/modules/project/handler/project_handler.go` | `85c6b810d4f6a79fc1fc9278bd8ab895aaacb9fd392e0739fb77a6906c930b4a` |
| `backend/cmd/api/project_index_lifecycle_integration_test.go` | `4f56770945044e27b2340fd19bb17e7aa72ffd6c3ff6de0d1079d91890ae2171` |

Documentation checker389documents/2361references passed, zero errors/warnings. Backend source/isolated fixture review only; JS SDK, Flutter SDK and both skills have no reviewer-authored contract/version change. Full native audit/physical security acceptance retains its separate baseline/reviewer evidence; real startup/shutdown, provider cleanup, account deletion, full multiservice/live Development/Staging and release gates remain open. Restricted authorization/preflight timing probe remains unverified and was not retried. No secret/env read, credential/provider/shared-stage/Production request, other worktree, publication or deployment. No whole task passed/done. Review source/report ownership released; no command running.

Handoff hash check observed root's comment-only correction to the nonblocking project handler nit above. Reviewer inspected the corrected Delete comment: it now matches the already-tested archived-row/partial-cleanup response. Current handler SHA256 `aace32c39f5f70ce89125f1c00649f834bf509f50d658025257d0ee084067f63` supersedes that table's initial reviewed handler hash; other five hashes matched unchanged. No behavior changed and no duplicate test rerun was needed. Targeted PASS remains.
