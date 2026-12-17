# Implementation task graph, acceptance and release strategy

Stage B is **not authorized**. Every task below is pending and has a canonical task record linked through [status](STATUS.md). Approval of Stage A does not approve publication, Production access, shared migrations, paid provider tests or a deployment. Existing [SDLC](../../../docs/engineering/sdlc.md), [gates](../../../docs/engineering/quality-gates.md), [release procedures](../../../docs/operations/release.md) and [Master Runbook via operations](../../../docs/operations/README.md) govern execution.

## Dependency graph and safe ownership

```mermaid
flowchart TD
 A[PROG-01 owner architecture approval] --> B[PROG-10 security and shared-store hardening]
 B --> C[PROG-11 management grants and audit]
 C --> D[PROG-12 plans and coordinator]
 D --> E[PROG-13 rules and collections]
 D --> F[PROG-14 physical indexes and TTL]
 D --> G[PROG-15 policies and enforcement]
 A --> H[PROG-16 provider contract qualification]
 H --> I[PROG-17 Direct Purchase reliability and UI]
 E --> J[PROG-18 dashboard convergence]
 F --> J
 G --> J
 D --> K[PROG-19 JS management]
 D --> L[PROG-20 Dart management]
 J --> M[PROG-21 same-candidate staging and security]
 K --> M
 L --> M
 I --> M
 M --> N[PROG-22 skills and fresh-agent acceptance]
 N --> O[PROG-23 owner release approval]
 O --> P[PROG-24 authorized release and post-release]
```

Backend shared interfaces/migrations must be frozen before parallel authors edit them. Lead owns router composition, common DTO schema and project coordinator. Database specialist owns database rule/collection repository/service changes after PROG-10; index specialist owns index compiler/jobs with shared query compiler changes explicitly handed off, never concurrent edits. Security specialist owns grant store/middleware and authz policy adapters. JS and Dart SDK specialists own disjoint package trees; documentation specialist owns canonical skills only after contract stabilization. Payment specialist owns payment service/provider files and relevant UI; dashboard specialist must wait for payment UI ownership release. Release operator owns manifests and authorized deployment only. Independent security/QA authors do not approve their own implementation. Initial Stage A specialists may implement later, but a different reviewer must reproduce acceptance.

## Measurable task acceptance

| Task | Dependencies | Required acceptance (all are mandatory) |
|---|---|---|
| PROG-10 Shared-store security prerequisites | PROG-01 approved | Foreign-known-index UUID enable/disable denied at repository/HTTP; project predicate on every worker transition; audit actor nonempty correct UUID; collection prefix deletion literal and no sibling match; fail-closed default lookup. Duplicate-default inventory/disposition migration rehearsed; no silent history deletion. Regression evidence for existing SDKs. |
| PROG-11 Management identity and audit | 10 | Device S256/approval/one-time token; 15min bounded opaque grant; revoke/expiry/account/session/project state denial; reader/preparer/executor least privilege; CI bootstrap expiry/revoke ceiling; public/user/admin/trusted/dashboard tokens denied raw HTTP; no credential logging; audit commit failure prevents mutation. |
| PROG-12 Coordinator and configuration | 11 | Published JSON schema + golden contracts; discover/pull/validate/plan/receipt/apply/verify; digest/canonicalization/ref ordering; CAS and concurrent dashboard drift rejection; exact approval scope/revision/expiry/idempotency; durable worker leases/fencing/restart/partial residual recovery; no omission deletion or auto-compensation; status/rollback/cancel truthful. |
| PROG-13 Rules and collections | 10,12 | Immutable revisions and live/draft separation migration; save draft preserves prior live; six operations/all expressions/inheritance; atomic deny collection provisioning; managed delete withdraws direct/trusted/realtime access and implicit revival, restore installs deny-live; owner_field/created_by/role protection; delete impact and default guard; history/rollback/current graph validation; users A/B/anonymous + projects A/B across CRUD/query/list/count/exists/batch/realtime; dashboard-visible state. |
| PROG-14 All physical index types | 10,12 | Actual scoped single/composite/unique/text/TTL; four types/directions and malformed/missing values; English text compiler alignment; old text sort unchanged; no new typed-sorting promise; existing compiler compatibility; duplicate unique inserts/restore/batch denied race-safely; TTL recheck/grace/soft-delete/recovery/catch-up approval; actual PG validity/EXPLAIN on representative fixtures; quotas/rebuild/failure/restart and legacy INDEX_REQUIRED behavior. No type silently deferred. |
| PROG-15 Policies and enforcement | 12,13 | Exactly 11 policy names/defaults, ownership expressions rejected on service policies; graph protection; read operation never implies policy-config permission; modes limited to three services and exact wire values; counts correctly aggregate/best-effort; tested-flow evidence before enforced; unauthorized weakening denied; version/audit/reset/rollback tests. |
| PROG-16 Direct-only provider evidence | PROG-01 approved | Obtain nonsecret authoritative provider Direct Purchase enquiry/reconciliation contract or provider-supported operator evidence procedure; correlate transaction/order/status and error codes; owner accepts final evidence. No invented provider endpoint. Real-money/live test requires separate authorization; deterministic fixtures alone do not prove provider behavior. Complete Direct-only recovery remains blocked until qualified. |
| PROG-17 Direct Purchase reliability and UI | 16,10 | Direct-only three required credential fields + optional endpoint works with HPP absent; no HPP/callback-host obstruction in direct UI; HPP regressions preserved. Server-authoritative price/order ownership, idempotent intent before call, duplicate protection, pending/decline/timeout/crash/reconciliation, merchant restrictions, no HTTP-only entitlement success, credentials secret. Mock/sandbox evidence labelled accurately. |
| PROG-18 Dashboard consistency | 12,13,14,15,17 | All relevant rule/index/policy/mode/merchant forms use shared services/coordinator; simultaneous dashboard/management writes conflict safely; both directions visible; old unrelated navigation/flows preserved; no direct adapter bypass or fake index ready; approval UX shows project/digest/effects. |
| PROG-19 JS official client | 12 + contracts stable | Separate management entrypoint and credential transport; all contract methods/errors/types; root/deep import compatibility, Node/ESM/type resolution, redirects rejected, no browser grant loading; golden wire vectors; old 0.7.0 fixtures; npm package contents/build/types/secret scan/fresh RC install. No publication. |
| PROG-20 Dart official client | 12 + contracts stable | Equivalent management library, models/errors/cancellation/status and wire vectors; compatible Flutter package constraint; VM trusted-tool acceptance and web unsupported guard; no mobile secrets; analyze/test/package validation/dry run/fresh RC app. No publication. |
| PROG-21 Independent candidate acceptance | 13–20 | Same exact backend candidate/hash + both RC package digests on Development then isolated Staging; independent security/QA reproduces common/domain suites; old 0.7.0 clients plus RC clients, cross-project/auth failures, job/resource abuse, migration/restore/rollback rehearsals. Required account/DB startup/migration authority separately recorded. No treating local tests as Staging. |
| PROG-22 Skills and external developer proof | 19,20,21 | Targeted canonical skills version sync from exact RC contracts, runtime/provisioning split, mandatory integration policies preserved, no unsupported methods; examples/inventories/security/static/archive hash/extraction checks. Independent fresh agents build A JS, B Flutter, C roles, D Direct-only test application entirely within workspace using only skill/SDK/env + scoped grant; record each manual intervention; config convergence alone insufficient. Final distributions regenerated from published artifacts after authorized release. |
| PROG-23 Owner release approval | 21,22 | Concrete exact candidate, independent findings, API/migration/SDK compatibility, production risk disposition, release order, backup+restore/rollback plan, service interruption/monitoring window and limits presented. Owner explicitly approves version, scope, push/publish/deploy/provider actions individually as needed; missing mandatory blocker prevents release. |
| PROG-24 Release, published artifacts and handover | 23 and separately authorized actions | Existing operator procedure, exact backup/restore safety, backend capabilities live before SDK publication, both coordinated packages installed from registries and checked against candidate digests/provenance, both skills validated/packed/hash verified, authorized non-destructive production denial/positive checks/dashboard/health/old-app smoke, monitoring watch results and final records. No success solely from command exit. |

## Acceptance projects and evidence format

Use existing `acceptance/` and ignored repository-local fixture conventions; proposed fixtures live under a task-scoped directory inside this workspace. Never touch another application repository. A JS/TS and B Flutter/Dart app each exercise signup/login/session, collection provisioning with deny baseline, secure owner writes/reads, a query needing an actual index, a relevant policy, pull/plan/owner approve/apply/verify and negative raw HTTP. C adds ordinary user, app administrator and protected role-source collection, restricted user management, self-role assignment/peer-admin/cross-project rejection. D demonstrates Direct Purchase without HPP against authorized deterministic mock and, only if approved/available, sandbox; records unknown-result recovery and credential absence. Provider qualification and mocked E2E are separate evidence rows.

Fresh independent agent receives only app requirements, distributed skill, exact published/RC package reference, minimal application env and scoped credential provider. Record provisioning approval interactions as expected owner gates; record undocumented interventions as defects. No private backend docs/manual dashboard rule/index creation to complete the test. Agents must report exact missing capabilities, not invent endpoints. Published 0.7.0 skills continue teaching only 0.7.0 until release.

Every evidence row records task, UTC time, observer, commit and dirty-scope digest if applicable, stage/origin, fixture IDs (no customer data), command or case ID, expected/actual result, artifact hash, limitations and independent reviewer. Each row classifies source/static/mock/actual isolated runtime/shared Development/shared Staging/Production/provider. Never relabel historical Production evidence as fresh.

## SDK and skill impact assessment

| Component | Stage A actual change | Prospective approved Stage B | Compatibility rationale |
|---|---|---|---|
| Core/API | No behavior change | Additive management router + necessary integrity/security corrections/migrations | Runtime routing/auth/ownership preserved; draft save correction and truthful index lifecycle are intentional dashboard behavior changes. |
| JS supersosdk | No change required | Minor release required if additive separate management API/structured optional errors retained | Candidate 0.8.0 from actual 0.7.0 baseline; owner confirms after implementation/API compatibility review. Restrictive exports/deep-import break must be avoided or reclassified. |
| Flutter superso_flutter_sdk | No change required | Minor release required independently for additive management library/models | Candidate 0.8.0 independently; current Flutter dependency remains, no unsupported plain-Dart promise. Breaking platform constraints require reassessment. |
| JS skill | No source/archive change | Targeted version sync after exact JS artifact qualification | Increment skill revision independently for skill-only changes; immutable archive policy preserved. |
| Flutter skill | No source/archive change | Targeted version sync independently | Do not force an SDK bump for documentation-only correction. |

Version 0.8.0 is a justified proposal, not assigned or published here. Mandatory index types/credential management are substantive additive API work; a patch is not assumed merely because package major is zero. No SDK method is published before its production backend capability exists. Keep old 0.7.0 exports, paths, runtime keys/sessions/policies/enforcement and HPP methods intact; documented intentional security fixes need old/new positive+denial compatibility evidence. No automatic project enforcement migration or legacy unique/TTL activation. Future legacy `/v1/v1` removal/token deadline/proxy corrections remain their existing tracked work, not folded into this mission silently.

## Migration, release and rollback

Migrations are additive initially: management principal/grant/device/approval/audit/plan/operation/outbox, configuration revision, rule revisions/heads and index generations/jobs. Preflight exact schema/current data, duplicate logical defaults and index names/definitions, deployed/undeployed rows, legacy unique/TTL definitions and required privileges. Stop on ambiguity for explicit disposition. Copy current rule content/flags without guessing deleted history; validate digest-equivalent effective policies before activation. Existing metadata-only indexes stay disclosed legacy definitions until separately approved physical build; never activate hidden constraints/deletion. Preserve existing policies/modes and provider credentials unchanged.

Development implementation/tests → same-candidate Staging regression/security/E2E and restore rehearsal → independent review → concrete owner release approval → separately authorized GitHub sync/push/backend deployment → backend smoke/capabilities → coordinated SDK publication via existing npm OIDC/pub.dev procedure → fresh registry install/compatibility/provenance → targeted skill distribution → post-release health/denial/positive flow/old-client checks + monitoring. Existing single-process realtime/SFU means restart interruption; do not claim zero downtime. Agree an explicit watch window and rollback thresholds in manifest (initial proposal 60 minutes, owner/operator adjustable before release).

Rollback before metadata activation leaves old live configuration; clean orphan physical resources only through reconciled authorized jobs. After activation, prepare a new plan restoring prior config revision under current protections/approval. Stop TTL workers immediately under approved recovery authority, but do not claim removed documents/payments restored. Restore uses verified backup and owner-controlled scope. Once new SDKs exist, reverting to an old backend without management endpoints breaks them: prefer capability-disabled compatible backend or a forward fix; full backend rollback needs consumer impact and published compatibility advisory. Down migrations deleting revision/audit history are forbidden by default. Package releases/immutable archives cannot be overwritten; publish an authorized corrective version if needed.

Production is unchanged during Stage A. Release records must retain known human review/proxy/report-only/token/payment expiry risks and explicitly disposition them with the owner; this architecture does not silently clear them. No real financial transaction, provider call or production fingerprint check is requested.
