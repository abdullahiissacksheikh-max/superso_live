> Current implementation checkpoint (2026-12-11): owner-authorized work is active exclusively in `/Users/abdullahi/Desktop/superso_functions`, branch `feature/superso-functions`. Read [live status](../work/initiatives/SUPERSO-FUNCTIONS/STATUS.md), execution evidence and MISSION_STATUS.json. The research-only statements below describe the historical preparation mission; they do not override the current authorization. No complete platform/runtime/stage/release gate is DONE.

# Implementation handover — start here

**DONE — IMPLEMENTATION-READY ENGINEERING BLUEPRINT**

The documentation and architecture-preparation mission is complete. Functions has not been implemented, security-qualified, runtime-tested, deployed or published. All future authorization, infrastructure, implementation, runtime verification and release tracks remain pending. This entry point and22 describe precisely how a future engineering agent proceeds after an explicit implementation request.

## Product and complete scope
Functions adds project-owned, bounded server-side computation to Superso without distributing admin/provider credentials to applications. It reuses existing identity/ownership/route/envelope/migration/dashboard/shared-SDK conventions, with a native Go control module and separately isolated private builders/runners. PostgreSQL stores durable orchestration, immutable versions/configurations and audit. A fenced execution broker permits only explicitly granted named service actions. Private artifact/vault services protect code and secrets.

Final scope includes JavaScript, TypeScript, Go, Python, Dart; full create/source/build/version/deploy/activate/rollback/invoke lifecycle; sync/async/manual/JSON HTTP; signed HTTP/schedule/database/auth events; retries/deadletters/cancel/recovery; quotas/fairness; secrets/permissions; logs/metrics/usage; cleanup/backup/incidents. A Node+TS first release is a milestone; final completion requires IMP17 after IMP15/16. Not every existing service provider or privileged broker action is automatically supported: these stay explicitly gated/default-denied as14/24 describe.

## Authoritative artifacts and precedence
1. Current explicit owner instructions and recorded authorization gates govern scope/access. Existing Superso source is authoritative for present behavior. Existing approved project ADRs are not silently superseded by this proposed Functions design.
2. For proposed wire contracts, `openapi.functions.proposed.json` is authoritative, with semantic invariants in09/14/25/26 and `WIRE_DATABASE_PROJECTIONS.json`. ENDPOINT_INVENTORY.json is the synchronized identity/audience/release index. Exact operationId+method+path must agree; no arbitrary endpoint-count target.
3. For proposed persistence, schema.proposed.json columns/state/retention plus DATABASE_CONSTRAINT_INVENTORY.json concrete constraints are authoritative.08/illustrative_schema.sql are generated views; SQL is proposed and unapplied, not a qualified migration.31entities includes generic physical job-leases added to support all pool types.
4. IMPLEMENTATION_TASK_INVENTORY, TEST_CASE_INVENTORY, SDK_METHOD_INVENTORY and DASHBOARD_SCREEN_INVENTORY are canonical structured specifications; their generated/manual documents explain integration. REQUIREMENT_INVENTORY/TRACEABILITY_MATRIX connect all requirements, constraints, tasks, security/runtime/UI/operational nodes and all126tests.
5. Manual03–07,10–16,19–20,22–26 describe rationale and semantics;19 decisions are proposed and owner authorization remains separate. Generated08/09/17/18 and reports must be reconciled with canonical data, never edited independently. GENERATED_ARTIFACTS.json records ownership.

If any contradiction appears, stop only the affected dependent coding step. Record a concrete issue with both sources, use current source to establish existing behavior and approved contract/ADR to establish intended behavior, resolve ordinary documentation defects locally, request owner decision only for scope/security/cost/authorization changes. Update every affected inventory/schema/semantic note/test/trace row, regenerate explicit outputs, run read-only checks, and obtain required focused review. Do not pick the most convenient conflicting statement or re-run the entire research audit.

## Reading and start instructions
Read README→01→this file→22→02/03→19/20→24/25/26→the full remaining folder. Preserve baseline and existing dirty tree, verify current workspace/AGENTS, read pending decision gates, and initialize implementation task/evidence records. Execute `python3 SUPERSO_FUNCTIONS_RESEARCH/validate_research.py --check` for a read-only package check; `--report` explicitly writes the check report. Importing documentation helpers never writes reviewed files. `research_tools.py --check` checks generated views; `--write` explicitly updates only listed generated artifacts.

First future task is IMP01: record actual owner architecture decisions, approved nonproduction target, host/custody/retention/operator budget and independent reviewers. Subsequent ordinary local implementation may proceed within that future request; no production, migrations to shared data, paid calls, spending, publication or deployment without its separate authorization. No Functions implementation is authorized by this documentation handover itself.

## Dependency graph and final gates
```mermaid
flowchart LR
 I1[IMP01 decisions] --> I2[IMP02 schema/control]
 I2 --> I3[IMP03 artifact/vault]
 I3 --> I4[IMP04 isolated workers]
 I4 --> I5[IMP05 Node/TS builds]
 I5 --> I6[IMP06 deployment]
 I6 --> I7[IMP07 execution/broker]
 I7 --> I8[IMP08 API/auth integration]
 I8 --> UI[IMP09 dashboard]
 I8 --> JS[IMP10 npm]
 I8 --> FL[IMP11 Flutter]
 I7 --> OP[IMP12 operations]
 UI --> QA[IMP13 independent QA]
 JS --> QA
 FL --> QA
 OP --> QA
 QA --> R1[IMP14 first release]
 I7 --> LANG[IMP15 Go/Python/Dart]
 OP --> LANG
 I8 --> EVT[IMP16 triggers/schedules]
 OP --> EVT
 R1 --> ALL[IMP17 full-platform acceptance]
 LANG --> ALL
 EVT --> ALL
```

The JSON task inventory has the exact dependency edges and per-task scope, modules, DB/API/SDK/UI/security impacts, tests, acceptance, rollback and approvals. Graph here summarizes them without authorizing work.

## Security and infrastructure prerequisites
D02 recommends verified microVM isolation for hostile public code, with dedicated build/run pools separate from API/DB. Plain containers are not public hostile fallback. A trusted private gVisor pilot requires explicit risk acceptance. OP01–OP10 define exact qualification and fallback. No KVM/host capacity, key custody, durable artifact backing, provider delivery or isolation performance was measured in research.

Worker mTLS/pool identity, per-physical-lease identity and encrypted short-lived replay, epoch/fence/deadline checks, bounded controls, project/subject/resource ancestry, signed artifacts, dedicated secret keys, deny-by-default egress and explicit rule checks are mandatory. Broker cannot trust DocumentService to enforce SDK rules; see14/24. No raw SQL, admin JWT, provider credential, container socket or host mount reaches guests. Runtime/key upgrades require new immutable keys/digests and qualification, not in-place retagging.

## Verification strategy and completion criteria
126future tests are pending. Tests span exact79operations,31entities and every normalized constraint, five runtimes, both5-methodSDKs,20screens×7states, SEC01–SEC12, lifecycle races/crashes/timeouts/retries, project deletion/retention, backup/restore, capacity/incident and all existing services. Test procedures/evidence/acceptance/failure handling are in17 and the inventory. Documentation checks cover syntax, supported schemas/examples, semantic rules and traceability; they prove no runtime behavior.

Final implementation acceptance requires every mandatory final-scope case and IMP17 passed with exact candidate evidence, all5languages and triggers operational in qualified isolated targets, no unresolved high/critical defects or missing mandatory criteria, current source/contracts/docs aligned, independent security+QA sign-off, and separately recorded owner release authorization. Existing service regressions must remain green. Unknown prerequisites in20 remain open until real evidence/authorization exists; documentation completion does not close them.

## Known limits and evidence
This package records independent **static documentation review**, not independent implementation/security approval. Existing source fingerprints and pre-existing Git state are checked without reading env/credential values. Host/runtime/provider qualification, approved key/storage custody, measured budget/SLO/RPO/RTO, privacy retention and actual package/release numbers remain future gates. Read21 and DOCUMENTATION_CHECKS.json for fresh final counts, reviewed fixes and explicit validation limits.
