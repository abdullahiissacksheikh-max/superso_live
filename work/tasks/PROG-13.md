# PROG-13: Rules and atomic collection provisioning
Hierarchy: Product → Programmable Platform → Stage B → PROG-13
- Initiative / feature: [PROGRAMMABLE-PLATFORM](../initiatives/PROGRAMMABLE-PLATFORM/STATUS.md)
- Status: in-progress
- Priority: high
- Owner: Database rules specialist (assignment proposed)
- Reviewer: distinct AI reviewer assigned per implementation report; full acceptance remains open
- Branch: main ceae0d3 plus preserved dirty worktree; mission changes uncommitted
- Target environment: Development then Staging; Production only separately authorized
- Credential reference/purpose: none retrieved; exact stage authority required before runtime actions
- Backend/API impact: approved Stage B additive implementation in progress; source/test/review evidence below, no release claim
- JS SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- Flutter SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- JavaScript skill impact: future targeted version sync, no Stage A source change
- Flutter skill impact: future targeted version sync, no Stage A source change
- Dependencies: PROG-10, PROG-12
## Objective
Rules and atomic collection provisioning, following [approved design when authorized](../initiatives/PROGRAMMABLE-PLATFORM/architecture.md).
## Scope / out of scope
See [measurable acceptance and dependency graph](../initiatives/PROGRAMMABLE-PLATFORM/verification-roadmap.md). Implementation authorized by explicit owner O1–O9 approval on 2026-12-11. No secret retrieval, startup/migration, provider call, publication, push or production action without its exact scope authorization.
## Acceptance checklist
- [ ] Real draft/live revision history, all operations/expressions and users/projects, atomic deny initialization, protected roles and rollback
- [ ] Full corresponding acceptance row and domain/common suites pass with evidence
- [ ] Independent review and applicable owner gates recorded
## Completed / current / remaining
Implementation foundation underway; exact completed/remaining work and tests are in current implementation checkpoint. No whole-task acceptance yet.
## Modified paths
None. Lead assigns disjoint file ownership before work; stop on concurrent ownership conflict.
## Decisions
Architecture/API contract snapshot approved by owner O1–O9; implementation must satisfy it. No mandatory criterion deferred to claim done.
## Test evidence
See current implementation checkpoint and linked implementation/review reports; historical empty evidence is superseded only within their measured scope.
## Blockers
Stage A O1–O9 approved 2026-12-11; remaining implementation/review/test dependencies and mandatory technical gates outstanding.
## Next action
Continue approved scope after checking current checkpoint, ownership and dependency acceptance; routine owner reconfirmation is not required.
## Verification status
Partial isolated source/runtime verification; mandatory complete Development/Staging/compatibility gates remain open.
## Deployment status
Not started; tracked independently from task state.
## Session history
- 2026-12-11: registered pending as proposed Stage B task; no implementation.

- 2026-12-11: approved Stage B implementation begun in assigned module scope; see implementation evidence. Dependencies remain acceptance gates; no release readiness claim.

## Recoverable current checkpoint (supersedes initial pending notes)
See [implementation checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact source paths, current hashes, independently reviewed slices, author/root test evidence and remaining acceptance. No complete task passed/done claim. Specialists stopped at quota; no active concurrent ownership.

## Current continuation evidence — 11 December 2026

True draft/live rules, immutable history and managed collection service/adapter/declarative newrefs implemented; targeted independent PG/HTTP slices pass. Inventory additions and legacyorphan metadata migration remain open; full runtime/stages not done. See [current checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact tests, reviewer scope, active ownership and next step. Task remains **in-progress**, not passed/done. Source manifest is recovery evidence, not a release candidate.

## Continuation 002 checkpoint

Native collection/default-rule/document transactions independently reviewed against actual workspace PostgreSQL: 152 test/subtest passes, no failing or skipped tests. Root glue and live-rule generation separately reviewed. Legacy orphan-rule adoption and authorization/preflight timing qualification remain open; the latter assignment was automatically rejected and has no result. See [current checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) and its linked independent reports. Status remains **in-progress**; no complete acceptance or release claim.

## PROG-13.LEGACY — legacy preservation compatibility

2026-12-11: pending registered, then in-progress after checkpoint004 reconciliation (all209source hashes match). Legacy specialist owns new legacy_rule_adoption_test.go and append existing implementation record only. Acceptance: canonical metadata materialization preserves live/draft/history under existing methods, isolated migration/rollback/isolation invariants; no invented adoption endpoint or weakened provisioning guard. Parent task remains in-progress; independent reviewer distinct from author required.

### Explicit legacy rule metadata adoption implementation assignment

11 December2026: narrow subtask **pending → in-progress** under root-approved controlled compatibility refinement. Own only new service/collection_adoption.go/tests and permitted narrow optional interfaces; root owns controlplane contract/compiler/adoption option and SDK author owns typed option. Acceptance: explicit approved expected rule-head plus missing collection CAS; deterministic managed metadata only, no rule head/live/history/draft/data/ownership writes; native project/tombstone/rollback/audit tests. No actual Development orphan or shared-stage data may be changed. Port refinement recorded with root before coding. Independent review and full acceptance remain open.

Explicit native adoption port is now authored with strict missing-collection/exact rule-head CAS, rule-row snapshot fence, deterministic managed metadata, canonical counts and same-Tx audit. Final synthetic PG race7top+8subcases passed1.974s; scoped vet and ordinary fail-closed create/legacy preservation regressions passed. Source hashes/limits in implementation-PROG-13.md. Root contract/compiler and SDK option integration plus independent review remain open. No actual Development orphan changed; parent remains in-progress.

Root continuation005 Core integration sub-scope: pending→in-progress under existing adoption assignment. Added optional positive canonical revision input, authoritative native dispatch for apply and rolled-back validation, truthful preservation impact; no new route/credential/scopes. Root2top+7nested actual fixture race tests PASS1.824s. Distinct legacy specialist review requested (native author only reviews root glue, native itself reviewed phase reviewer). Whole task remains in-progress, actual Development orphan unchanged.

PROG-13.LEGACY-NONINITIAL-REVISION pending → in-progress. Existing upgrade fixtures seed version 1. Verify real PostgreSQL migration of an orphan rule at a later legacy version and retention of separate rule head/content revisions. Check missing pre-upgrade history, deploy/rollback draft continuity and isolation from another project with the same collection path. Owner: rules specialist. Scope: repository regression test and this record; reviewed product sources remain unchanged. Independent root review required.

PROG-13.LEGACY-NONINITIAL-REVISION in-progress → approval, independent reviewer requested from lead. New repository integration test legacy_rule_revision_upgrade_test.go (e09391abed477b2e6ec6b9233c931974d4e47ad0314e9d42f791fafb3cbc1b39) exercises 005/006 from original database_001 orphan rows at content versions 17 and 16 in separate projects. Missing own revision 16 is rejected with whole-rule/history snapshot identical; save/deploy/rollback/deploy advanced content to 19, head to 5, while active content stayed unchanged until each explicit deployment. Legacy revision 17 and attribution/source history preserved. Focused race run proof-8pwua3il completed exit zero on isolated P10 PostgreSQL 16 OID 27490; before/after zero other connections and zero fixture schemas. Reproduce with python3 -B .run/programmable-platform/continuation-005/rules-noninitial-6wauf11t/verify.py. No product, shared data or package changes. Backend regression coverage only. Both SDKs and skills need no version changes from this subtask. Shared upgrade acceptance remains open.

PROG-13.LEGACY-NONINITIAL-REVISION approval → passed → done for this disposable upgrade regression only. The lead independently reran the test against the same source hash in proof-rovrn_5t (Go log SHA-256 afb3bff7e0923e959e498a445839f803c2b9551c2227fd6a7802fba9533352f6). Exit 0; local PostgreSQL 16 OID 27490, zero other connections and zero fixture schemas before and after. The regression is integrated in the repository package test suite. PROG-13 remains in-progress pending broader acceptance and shared-stage migration readiness.
