# PROG-12: Configuration plans and coordinator
Hierarchy: Product → Programmable Platform → Stage B → PROG-12
- Initiative / feature: [PROGRAMMABLE-PLATFORM](../initiatives/PROGRAMMABLE-PLATFORM/STATUS.md)
- Status: in-progress
- Priority: high
- Owner: Core/DX specialist (assignment proposed)
- Reviewer: distinct AI reviewer assigned per implementation report; full acceptance remains open
- Branch: main ceae0d3 plus preserved dirty worktree; mission changes uncommitted
- Target environment: Development then Staging; Production only separately authorized
- Credential reference/purpose: none retrieved; exact stage authority required before runtime actions
- Backend/API impact: approved Stage B additive implementation in progress; source/test/review evidence below, no release claim
- JS SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- Flutter SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- JavaScript skill impact: future targeted version sync, no Stage A source change
- Flutter skill impact: future targeted version sync, no Stage A source change
- Dependencies: PROG-11
## Objective
Configuration plans and coordinator, following [approved design when authorized](../initiatives/PROGRAMMABLE-PLATFORM/architecture.md).
## Scope / out of scope
See [measurable acceptance and dependency graph](../initiatives/PROGRAMMABLE-PLATFORM/verification-roadmap.md). Implementation authorized by explicit owner O1–O9 approval on 2026-12-11. No secret retrieval, startup/migration, provider call, publication, push or production action without its exact scope authorization.
## Acceptance checklist
- [ ] Published schema, snapshot/digest/plan/owner receipt/apply/verify; CAS/idempotency, drift, durable recovery and no omission deletion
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

- 2026-12-11: O1–O9 approved, conditional mission release authorized. In-progress; parallel preparatory work has disjoint ownership; dependency acceptance must pass before integration/promotion.

## Recoverable current checkpoint (supersedes initial pending notes)
See [implementation checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact source paths, current hashes, independently reviewed slices, author/root test evidence and remaining acceptance. No complete task passed/done claim. Specialists stopped at quota; no active concurrent ownership.

## Current continuation evidence — 11 December 2026

Metadata coordinator, Core adapters, external dashboard history and composite HTTP verified within isolated scope. Physical preparation/activation/retirement/recovery orchestration remains unimplemented; see preparation checkpoint in implementation-PROG-12.md. See [current checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact tests, reviewer scope, active ownership and next step. Task remains **in-progress**, not passed/done. Source manifest is recovery evidence, not a release candidate.

## Continuation 002 checkpoint

Index adapter phase ports exist; durable physical operation phase/lease/residual recovery integration remains the next implementation. Final targeted Core/service/repository race suites passed, but public index writes remain unavailable. See [current checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) and its linked independent reports. Status remains **in-progress**; no complete acceptance or release claim.

## PROG-12.PHASE — durable physical coordinator

2026-12-11: pending registered, then in-progress after checkpoint004 reconciliation (all209source hashes match). Root owns management model/worker/migrations/execution and new prepared worker/tests; SDK specialist owns new managementcore/preparation.go/tests and narrow planned-collection resolver changes in indexes.go. Acceptance: durably staged jobs before DDL; lease/phase invariants; atomic activation/snapshot; verified retirement before success; phase-aware failure/residual/recovery; independently tested before public enablement. Parent task remains in-progress; independent reviewer distinct from author required.

### Approved audit filter contract completion — 12 December 2026

Registered pending→in-progress for source investigation/design only. SDK readiness confirms approved audit.list(from,to,actor,resource) arguments exist in both candidate clients, but Core history HTTP accepts only limit/cursor. Do not remove approved capability to conceal mismatch. Phase reviewer becomes narrow author only after root approves design: history_http.go and focused tests, disjoint from SDK model-only author. Acceptance: exact actual-schema filter semantics, bounded validation/time ranges, tenant isolation, parameterized SQL, cursor tied to normalized exact filter set and existing ordering, no diagnostic/data leakage, positive/negative fixture HTTP tests and independent review. No shared data/provider/credential/Functions access or restricted timing test. Existing PROG12 author evidence append reserved for phase after root approves design; whole task remains in-progress. JS/Flutter existing argument contract retained, typed model additions assessed separately in PROG19/20; both skills synchronize only with eventual verified release.

12 December2026: root approved exact-route audit resource semantics, <=30day UTC microsecond window, omission-bound audit-v1 keyset cursor and bounded query validation. Narrow audit filter implementation now **in-progress**, phase_review owns history_http.go/new audit_http_test.go; legacy distinct review required after freeze. Measurable acceptance and limits recorded in existing PROG12 author report. Other coordinator/source ownership remains unchanged; no schema/SDK/new permission or shared-stage action.


### Deterministic prepared-worker restart bookkeeping — 12 December 2026

Root-approved narrow sub-scope registered **pending → in-progress** before test edits. Author legacy_compatibility owns only NEW backend/internal/management/prepared_restart_test.go. Existing PROG12 author/audit report remains phase-owned; root receives test evidence for its append. Reuse canonical coordinator fixture and probe adapter to seed claim-before-stage or committed-staged checkpoints, expire only their synthetic worker leases, then use a newly constructed service to verify recovery bookkeeping, cleared leases, single expiry audit, residual barrier/snapshot preservation and stale lease write rejection. No product source, identity/approval clock changes, authorization race/timing probe, subprocess/native DDL/death proof, shared stage or release claim. Independent root review required; parent PROG12 remains in-progress. Optional sustained65-second and child-process cases deferred pending this slice and separate harness agreement.


### Test-owned prepared-worker process interruption — 12 December 2026

Root-approved sub-scope registered **pending → in-progress** before edits. Author legacy_compatibility owns only NEW backend/internal/management/prepared_process_test.go; deterministic prepared_restart_test.go remains frozen for root review. Parent-owned isolated canonical fixture/schema and approved operation; exact test executable helper receives allowlisted synthetic metadata only and exits86 after committed staging, committed activation, or retirement before finalization. Parent verifies durable phase/snapshot/residual invariants using fresh service instances and explicit fresh approved cleanup-only recovery without command replay or unrelated-resource effects. Bounded timeout may terminate only its own stored child Process handle; no PID scans/groups/server kill, environment files/inherited credentials, identity/approval clock changes, authorization timing/race probe, real/native DDL death or shared-stage claim. Root independently reviews both test files; shared author report remains phase-owned. Sustained65-second case deferred; parent PROG12 remains in-progress.

Audit filter sub-scope author freeze12December2026: history_http.go `d8340e6635a7017137a72f89997708cc587e9dee9472265cce009ba24961c586`, new audit_http_test.go `fa662554fbfd21c03f3e8c30de297bf7cba913d38105d21e06021443e923cca7`. Actual focused62events/0fail/0skip race1.842s plus2Core compatibility regressions race2.160s/vet passed. Resource=exact immutable linked-plan command route, no generated-ID/current-resource inference; bounded30day UTC range, omission/filter/limit-bound audit-v1 keysets, no MVCC/scale claim. Existing PROG12 author report records full evidence/failures/limits. Audit sub-scope moves to **approval (distinct legacy/root review)**; parent task remains in-progress and other source/verification ownership unchanged. No SDK/skill/migration/shared-stage/provider/restricted timing action.

Restart/process-loss sub-scope in-progress→approval(root distinct review)→passed for exact synthetic fixture criteria: seven independent root events,0fail/skip with race; owned child boundary exits and fresh approved recovery verified. No source behavior modified; full combined regression/shared-stage/native-death/sustained-lease criteria not closed. Source/log hashes and explicit limits in canonical author/review records. Whole PROG12 stays in-progress.


### Opt-in sustained coordinator lease — 12 December 2026

Root-approved bounded sub-scope registered **pending → in-progress** before edits. Author legacy_compatibility owns only NEW backend/internal/management/prepared_sustained_lease_test.go; existing restart/process tests remain frozen. Opt-in SUPERSO_SUSTAINED_LEASE_TEST=1 plus exact canonical coordinator fixture DSN required. Synthetic cooperative preparation remains held65seconds with original coordinator lease captured before renewal; after its original60second deadline verify running/staged live extended lease, then release and verify success/retired/exact metadata and snapshots/no residual/clearedlease. No identity/plan/approval/native-lease setting changes, authorization timing/race scenario, native five-minute lease claim or product source edits. Author compile/vet/opt-out checks only; root independently inspects and performs one actual sustained run after freeze. Shared author report remains phase-owned; author sends evidence to root for append. Parent PROG12 remains in-progress; native abrupt-process proposal may follow read-only only.


### Native post-Prepare owned-child interruption — 12 December 2026

Root-approved narrow sub-scope registered **pending → in-progress** before edits. Author legacy_compatibility owns only NEW backend/internal/managementcore/prepared_native_process_test.go; no existing fixture/product helper edit. Parent owns actual Core canonical module fixture/schema and exact approved operation; child reconstructs canonical Core/service/coordinator and installs coordinator.AuthorizePreparation, with synthetic identity callback explicitly limited. Exact owned executable/allowlisted synthetic env/strict socket-schema-UUID guards; exit86 only after native Prepare succeeds, before activation. Verify bound valid pg_index artifact/native jobprepared/nonready metadata/coordinatorstaged/immutable snapshots; expire only coordinatorlease; fresh separately approved cleanup-only recovery removes exact candidate, preserves cancelled reserved definition and unrelated same-project real index. No mid-DDL interruption/server kill/identity or approval clock changes/provider/shared-stage/restricted timing scenario. Root independently reviews/reproduces after freeze; source and shared author reports outside this new test remain untouched.

Actual sustained coordinator lease sub-scope in-progress→approval(root independent review)→passed for unchanged-authority synthetic preparation beyond actual original60second lease. Root single opt-in race test passed65.10seconds, exact source/log references in review; author only compiled/opt-out. Native five-minute lease and native abrupt-process proofs remain separate, no restricted authorization timing probe. Parent task stays in-progress.

PROG-12.CONFIG-SCHEMA pending → in-progress. The lead owns the versioned structural JSON Schema under docs/architecture, its disposable golden-vector checks and its link from the management contract. Scope includes pulled and authored configuration shapes and both runtime languages. Core remains authoritative for permissions, expressions, dependency ordering, CAS and physical operations. Required evidence includes representative valid and invalid documents, a schema meta-check and independent contract review. No deployment or registry publication.

PROG-12.CONFIG-SCHEMA in-progress → approval → passed for candidate authoring. Independent reviewer compared the v1 schema with Core and validated all five Go golden index declarations. Corrections cover TTL type/order, grace and catch-up, field arity, positive rule adoption revisions and opaque evidence identifiers. Two Python test methods exercise 20 document variants plus the golden file shared with the Go coordinator. Reproduction: python3 -B -m unittest discover -s local/engineering-tools/tests -p test_infrastructure_schema.py (Python 3.12 with existing jsonschema). The real PostgreSQL coordinator planned the same three commands from that file, confirmed, applied and converged under race instrumentation. Evidence .run/programmable-platform/schema-core-pKcqUzWe/result. Distribution in published skills and final release remain open.
