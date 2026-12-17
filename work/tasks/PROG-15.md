# PROG-15: Policies and security enforcement
Hierarchy: Product → Programmable Platform → Stage B → PROG-15
- Initiative / feature: [PROGRAMMABLE-PLATFORM](../initiatives/PROGRAMMABLE-PLATFORM/STATUS.md)
- Status: in-progress
- Priority: high
- Owner: Authorization specialist (assignment proposed)
- Reviewer: distinct AI reviewer assigned per implementation report; full acceptance remains open
- Branch: main ceae0d3 plus preserved dirty worktree; mission changes uncommitted
- Target environment: Development then Staging; Production only separately authorized
- Credential reference/purpose: none retrieved; exact stage authority required before runtime actions
- Backend/API impact: approved Stage B additive implementation in progress; source/test/review evidence below, no release claim
- JS SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- Flutter SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- JavaScript skill impact: future targeted version sync, no Stage A source change
- Flutter skill impact: future targeted version sync, no Stage A source change
- Dependencies: PROG-12, PROG-13
## Objective
Policies and security enforcement, following [approved design when authorized](../initiatives/PROGRAMMABLE-PLATFORM/architecture.md).
## Scope / out of scope
See [measurable acceptance and dependency graph](../initiatives/PROGRAMMABLE-PLATFORM/verification-roadmap.md). Implementation authorized by explicit owner O1–O9 approval on 2026-12-11. No secret retrieval, startup/migration, provider call, publication, push or production action without its exact scope authorization.
## Acceptance checklist
- [ ] Eleven exact policies/defaults, graph protection, real modes/counters, unauthorized weakening denied, audit/CAS
- [ ] Full corresponding acceptance row and domain/common suites pass with evidence
- [ ] Independent review and applicable owner gates recorded
## Completed / current / remaining
Implementation foundation underway; exact completed/remaining work and tests are in current implementation checkpoint. No whole-task acceptance yet.
## Modified paths
Current implementation paths and ownership are recorded in [the checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md); no unrelated files are owned by this task.
## Decisions
Architecture/API contract snapshot approved by owner O1–O9; implementation must satisfy it. No mandatory criterion deferred to claim done.
## Test evidence
Actual isolated PostgreSQL/race and independent targeted evidence are recorded in [the checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md). Whole-task Development/Staging acceptance remains open.
## Blockers
Stage A O1–O9 approved 2026-12-11; remaining implementation/review/test dependencies and mandatory technical gates outstanding.
## Next action
Continue approved scope after checking current checkpoint, ownership and dependency acceptance; routine owner reconfirmation is not required.
## Verification status
Partial isolated verification; mandatory integrated and stage gates remain open.
## Deployment status
Not started; tracked independently from task state.
## Session history
- 2026-12-11: registered pending as proposed Stage B task; no implementation.

- 2026-12-11: approved Stage B implementation begun in assigned module scope; see implementation evidence. Dependencies remain acceptance gates; no release readiness claim.

## Recoverable current checkpoint (supersedes initial pending notes)
See [implementation checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact source paths, current hashes, independently reviewed slices, author/root test evidence and remaining acceptance. No complete task passed/done claim. Specialists stopped at quota; no active concurrent ownership.

## Current continuation evidence — 11 December 2026

Policy/mode Tx/CAS + external dashboard history and persisted would-deny controlplane evidence implemented; targeted independent review pass. New canonical inventory and complete compatibility/stage tests remain open. See [current checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact tests, reviewer scope, active ownership and next step. Task remains **in-progress**, not passed/done. Source manifest is recovery evidence, not a release candidate.

## Canonical inventory reconciliation — 12 December 2026

Scoped evidence continuation: pending → in-progress → approval (root/distinct reviewer). Ownership is this task record only; no product/SDK changes, shared access or runtime authorization. This inventory supersedes the earlier inventory-documentation gap, not the open compatibility/stage acceptance.

The [approved contract](../initiatives/PROGRAMMABLE-PLATFORM/api-contract.md#schemas) and current Core/JS/Flutter sources agree on all eleven identifiers. Core owns defaults; SDK callers read `effective_default` rather than substitute a generic reset value.

| Policy | Core default without override | Mode service |
| --- | --- | --- |
| `users.read` | `false` | Always enforced |
| `users.create` | `false` | Always enforced |
| `users.update` | `false` | Always enforced |
| `users.disable` | `false` | Always enforced |
| `users.delete` | `false` | Always enforced |
| `payments.merchant` | `false` | Always enforced |
| `database.manage` | `false` | Always enforced |
| `notifications.send` | `false` | `notifications` |
| `storage.manage` | `false` | `storage` |
| `storage.write` | `"auth"` | `storage` |
| `ai.chat` | `"auth"` | `ai` |

Source: [Core constants/defaults/service mapping](../../backend/internal/authz/store.go#L21), [stable policy inventory](../../backend/internal/authz/store.go#L233), [JS types](../../supersosdk/src/management/types.ts#L5), [Flutter wire names and enforcement spec](../../superso_flutter_sdk/lib/src/management/models.dart#L648). Management [inventory](../../backend/internal/managementcore/inventory.go#L72) uses the same Core names; [policy responses](../../backend/internal/managementcore/adapter.go#L94) disclose expression, explicit override, effective default and string revision.

Enforcement keys are exactly `notifications`, `storage`, `ai`; values are exactly `report_only`, `enforced` in both SDK specs and [Core validation](../../backend/internal/authz/store.go#L496). [No mode row means enforced](../../backend/internal/authz/store.go#L468); the authz migration backfills projects existing at that migration to `report_only` for these three services. This is a legacy transition, not a default for newly created projects or for users/database/payments policies. [Management mode reads](../../backend/internal/managementcore/adapter.go#L116) preserve that behavior. [Runtime checking](../../backend/internal/authz/store.go#L560) permits a failed policy only in report-only mode and records best-effort would-deny counts; this does not grant policy-configuration authority. [Management mutations](../../backend/internal/managementcore/adapter.go#L411) require the mode revision vector, `security.weaken` for enforced → report-only, and coverage-evidence IDs for transition to enforced.

Verification in this continuation: an actual read-only Python source comparison passed exact eleven backend defaults, approved-contract/JS/Flutter name-set equality, and three service/two mode identities. This was static comparison, not SDK/API execution. Existing test sources cover [pre-database unknown-name/mode and ownership-expression rejection](../../backend/internal/authz/store_transaction_test.go#L18), AI default reset/CAS, graph locking, legacy/new-project transitions and concurrent CAS; [management inventory pagination](../../backend/internal/managementcore/inventory_test.go#L14) compares inventory cardinality to Core. [JS](../../supersosdk/tests/management.test.ts#L43) and [Flutter](../../superso_flutter_sdk/test/management_test.dart#L270) fixture vectors exercise policy routes and `ai: enforced` wire transport. These source assertions are not newly rerun results, and the cardinality/representative vectors alone do not prove all eleven reset/default semantics and all service-mode transitions end to end.

Documentation validation: read-only `check-docs.py` passed (389 documents, zero errors/warnings); its 18 synthetic unit tests passed. No backend/SDK test, API, database or provider was executed for this continuation. Scoped inventory evidence awaits root/distinct review; whole-task status remains in-progress.

Remaining compatibility evidence: no policy-name or enforcement-key/value discrepancy found in the reviewed current sources. Full old/new runtime behavior, trusted-key bypass and denial compatibility, protected-role/graph mutations, unauthorized weakening, real counter coverage, and same-candidate Development/Staging acceptance remain open under the existing acceptance row. Current source parity is not published-package or release qualification. Backend, JS SDK, Flutter SDK and both SDK skills: no implementation/contract change in this documentation-only continuation; no version or skill revision required here.

## Inventory regression continuation — 12 December 2026

Root independently corroborated the source inventory above and closed that documentation-only scope. Separately authorized regression scope: pending → in-progress; ownership limited to this card and new [policy_inventory_test.go](../../backend/internal/authz/policy_inventory_test.go). No product logic or contract changes. Backend impact is test-only; JS SDK, Flutter SDK and both SDK skills have no change.

The focused table pins all eleven literal wire names independently of production constants, exact typed defaults, service mapping (including always-enforced users/database/payments), exact inventory order and uniqueness across repeated calls. Exact default-map cardinality also rejects extra policies. This closes the sampled static inventory regression gap; database reset, transition, graph, counter and old/new runtime compatibility remain separate acceptance requirements.

Actual verification: `go test -race -count=1 ./internal/authz -run '^TestCanonicalPolicyInventory$' -v` passed (one top-level test plus eleven subtests, package 1.748s), with minimal environment, cached toolchain, `GOPROXY=off`, readonly modules and no database configuration. An initial launch stopped before tests because disabling the checksum database prevented cached-toolchain verification; the corrected established offline launch above passed. No completed backend/SDK suite was rerun, and no DB/network/runtime fixture was invoked. Scoped lifecycle is now approval (distinct source/test reviewer); whole PROG-15 remains in-progress.

Independent review checked the literal inventory against the canonical mappings and reproduced the focused race-enabled test (1.588s). The new eleven-policy regression subtask moved approval → passed → done. Full service and stage acceptance remains open.

## Disposable policy reset and enforcement compatibility

PROG-15.POLICY-RESET-MATRIX pending → in-progress. Scope is a new isolated test overlay for the canonical Core authz store, checker and existing local PostgreSQL fixture. Acceptance covers legacy and new projects, eleven policy defaults after override/reset, revision conflict preservation, tenant separation, all three report-only modes and persisted per-policy counters. Compatibility here concerns the Core authorization path. Shared environments, trusted-key HTTP bypass and public SDK release require their existing independent gates. Responsibility is the compatibility specialist with root/distinct review. Product and SDK sources, package versions and skills have no change.

The actual local PostgreSQL 16 run passed one top-level test and eleven named policy subtests under the race detector. A pre-migration project fixture and a post-migration project fixture exercised signed-in and guest decisions, the eleven documented defaults, explicit override → stale reset rejection → successful reset, durable reset revisions and tenant separation. The checker allowed report-only denials only on the four mode-governed policies. The persisted old-project counts were notifications.send = 2, storage.manage = 2, storage.write = 1 and ai.chat = 1. Switching notifications, storage and AI to enforced stopped further increments. The post-migration project retained zero counters. Evidence is .run/prog15-policy-reset-qualification/case-zx6aqh_r/result.json, SHA256 6d19cda93ce47e69866e168729d81ffe07c76d8777d27671f708c66dcc67eded. Fixture source SHA256 f11e865b987c55e729a836c70bc6dcef565adc55b6c12114a1f0344d75e7bcb7. Raw result SHA256 b5255a35cd06f53bce9f62d7a0d3bd8aa68c859051b41d1eb124cdc42c3aa87e. The designated local fixture database OID 20716 had zero other connections and zero test schemas before and after. Scope progressed to approval for distinct review. Existing 398 sources, shared stages and SDK artifacts were preserved.

Independent lead review checked the eleven typed policy cases, stale-CAS rejection, legacy/new tenant separation, mode transitions and stored counters against the PostgreSQL fixture and original JSON test events. All twelve named test events passed, no failures or skips, before/after database evidence equal, source and log digests matched. PROG-15.POLICY-RESET-MATRIX moved approval → passed → done for this disposable store/runtime-checker scope. Shared HTTP acceptance remains open.

### PROG-15.MANAGEMENT-SECURITY-READS — 12 December 2026

Pending → in-progress. Own managementcore enforcement read and would-deny evidence implementation, focused tests and this subrecord. Acceptance requires a stored per-service UTC mode change time or null for an implicit enforced default, unchanged revision preconditions, and independent HTTP validators for filtered evidence, pages, summary and a changed project revision. The existing cursor continues to bind counter evidence. Dashboard/authz store work is separately owned.

In-progress → approval (independent rules reviewer and lead). Management GET /security/enforcement now adds service_updated_at, keyed by notifications, storage and ai. Stored rows supply updated_at in UTC; the implicit default returns null. The same SQL statement reads modes and revisions, and the existing revision vector remains the enforcement CAS token. Would-deny ETags cover project, endpoint, filter, pagination and the response including the current project revision. The existing evidence digest independently continues to invalidate changed-counter cursors. The HTTP test checks 200/304 behavior across identical requests, pages, filters, summaries, a revision-only change and an actual mode change. The two focused tests plus the five-index declarative pull/no-op regression passed under Go race detection against a private, Unix-socket-only PostgreSQL 16 cluster. Log .run/es-bxDy9O/rerun.log SHA256 8bde6abba4af3d81ab7eb313bd80383bfe65cbd9e688ac08c53f7d1e5d0e681b; cluster stopped. Core impact: additive management response and corrected conditional reads. JS SDK and Flutter SDK: transport remains compatible; typed access to the new field merits additive management model updates for the candidate release. JS and Flutter skills each need the field and ETag semantics in the management contract during candidate synchronization. No deployed-stage, publication or release verification.

Independent rules review passed the two Core read regressions under a separate uncached race-enabled run with HTTP and PostgreSQL; evidence .run/programmable-platform/continuation-005/independent-mode-read-vjgpi06c/result.json, Go log SHA256 b6a313305fa1c198599adc09f1bc708f91a4dec63310a84aeeb4b689bddb396b. Three more compatibility cases passed (rules/policies atomic application, declarative convergence and drift, and resource metadata) in .run/es-bxDy9O/compat.log. The management-read implementation is passed for these scoped criteria.

Follow-up SDK scope pending → in-progress → approval. The TypeScript management read type gains optional service_updated_at and the Dart response gains a nullable serviceUpdatedAt map, preserving explicit null service defaults, omitted older-server maps, and timestamp string precision. The writable specs are unchanged. Both additions are minor contract impact for the candidate management clients. Mock normal-entrypoint tests passed in each complete suite: 236 JS, zero skipped after supplying the two monorepo media parity inputs; 301 Flutter, zero skipped. Frozen JS tarball .run/enforcement-sdk-candidate/artifacts/supersosdk-0.7.0.tgz SHA256 3592f0df1155031fc53141c8cd0f8c5a1f6f69205b2d8ba2bc4a108952663be8 (741 files, only the management declaration and its map changed from the prior package). Frozen Dart package .run/enforcement-sdk-candidate/dart has 61 library files, fingerprint 89110a466d94fdb06b49f3b707ae25750a446351ee2c1e30605ba3c015e49eb0, unchanged pubspec SHA256 48c7f996a04c4915d6b4e056a4db229bc933f69e8a5a8fd69838958e5fb0e391. Independent package consumers compiled with the unpacked official npm candidate and executed with the frozen Dart source. Earlier payment-accessor Dart input b1bad9ef is retained under .run/enforcement-sdk-candidate/previous-dart. Both portable skills need precise candidate inputs and a short trusted-read contract update. Independent SDK review requested. Whole PROG-15 and promotion gates remain open.

The distinct rules reviewer accepted the additive SDK types and reproduced the JS typed consumer, JS transport test and Dart typed consumer. The timestamp-read SDK sub-scope moved approval → passed for these exact local candidates. Both skills independently reproduced from the final paired packages (PROG-22): .run/sdk-skills/portable-management-8n7a8dx2 matched .run/sdk-skills/portable-management-7q6rhhct byte for byte. Network-denied standalone checks compiled both generated examples and imported the two language application/provisioning consumers against these frozen packages. Live acceptance for this specific candidate remains separate.

PROG-15.ENFORCEMENT-EVIDENCE-REFERENCE pending → in-progress. The management adapter author owns adapter.go, a focused disposable PostgreSQL test and this subrecord. Require at least one nonblank opaque reference when transitioning from report-only to enforced. Preserve decisions for unchanged modes, weakening and legacy owner operations. Exercise rejection and unchanged modes, revisions, plans and operations, followed by the approved application of a plan referencing an actual synthetic flow check. Distinct review is assigned to the Dart specialist. The change affects backend validation only; both SDKs and both skills retain their existing contracts.

The evidence-reference validation advanced to approval for distinct review. An ID counts if trimming Unicode whitespace leaves content. A nonblank opaque label remains accepted alongside empty entries. The adapter checks this only when moving a service into enforced mode. The real coordinator regression rejected omitted, empty and whitespace-only references without changing any service's mode or revision or leaving a project head, plan or operation. An actual fixture storage-flow check observed the signed-in allow and report-only guest decision before a separately confirmed plan referenced that check, applied successfully and produced the enforced guest denial. Under Go race instrumentation the focal case and two compatibility tests passed all seven test/subtest events; scoped go vet passed. Result .run/enforcement-reference-s_vs9a7u/result.json (7042a1c6), log 6a3ead01, before/after disposable database OID 34934 and namespace/session state matched. Reference provenance and adequacy remain separate operator review decisions.

The distinct reviewer verified both frozen source hashes and passed eight top-level/subtest results under race instrumentation in a separate private PostgreSQL cluster. Their additional cases covered default and stored no-change transitions, weakening scope without coverage, an opaque UTF-8/punctuation label, and unchanged contents of eight project tables after a later preview rejection with existing plans and an earlier preview mutation. Evidence .run/enforcement-reference-independent-cgLxW8/log (1ad8c9a90fb26edacdf6d83463f46d77b3739422baf8b1cab028a41216e30b9a). The reviewer stopped the private cluster. This validation correction progressed approval → passed → done for its local scope.

PROG-15.STORAGE-OBSERVATION pending → in-progress. Lead owns the disposable would-deny comparison fixture. Exercise a real local private bucket creation in report-only mode, observe its count through the dashboard and paired management SDKs alongside the persisted seed, then verify enforcement and separate control. No shared service or real provider operations. Require independent run.

PROG-15.STORAGE-OBSERVATION in-progress → approval → passed → done within disposable scope. The author (observation-CTSqoY5N) and release engineering reviewer (.run/prog20-package-008/observe-z0oDqTPv/result) independently observed a 201 private bucket create with a public key and would-deny storage.manage header, followed by 403 POLICY_DENIED under restored enforcement. Dashboard and both SDKs agreed on one real storage.manage observation plus seven seeded storage.write counts and an empty separate project. The final qualifier pin rerun .run/programmable-platform/observation-CQeR5URv/result returned the identical 24-check receipt b3cebfc33a811b9403369a179845afd121ad48257a514de43d6f957c734b67bc. Each job copies consumer sources privately. Compare only supported identifiers in the [contract](../initiatives/PROGRAMMABLE-PLATFORM/api-contract.md). No change to Core, SDKs or released skills.
