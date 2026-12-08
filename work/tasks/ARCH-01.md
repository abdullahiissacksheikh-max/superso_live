# ARCH-01: General-purpose BaaS architecture, authorization simplification and dual SDK remediation plan
Hierarchy: Product → Platform → Authorization and SDK contract → ARCH-01 → workstreams A0, A-F (proposed)
- Initiative / feature: owner mission "SUPERSO LIVE — GENERAL-PURPOSE BAAS ARCHITECTURE, AUTHORIZATION SIMPLIFICATION & DUAL SDK REMEDIATION" (2026-12-08)
- Status: in-progress (owner approved the plan and implementation on 2026-12-08; children ARCH-02…ARCH-11)
- Priority: critical (database rules not enforced on SDK routes, found 2026-12-08)
- Owner: project owner
- Reviewer: independent AI reviewer subagents (labelled AI); owner review open
- Branch: main (no commits; planning documents only)
- Target environment: local source, disposable PostgreSQL fixtures, published 0.5.2 artifacts; no Production change
- Credential reference/purpose (no values): none
- Backend/API impact: none in this task (plan only)
- JavaScript skill impact: none in this task; plan in audits/superso_general_purpose_architecture/14_SDK_SKILLS_UPDATE_PLAN.md
- Flutter skill impact: none in this task; same plan
- JS SDK impact: none in this task; proposed 0.5.3 / 0.6.0
- Flutter SDK impact: none in this task; proposed 0.5.3 / 0.6.0
- Dependencies: AUDIT-01 (approval)

## Objective
Evidence-based architecture and implementation plan (21 documents + evidence) for an application-independent authorization model, users:admin replacement, payment security, canonical base URL and dual SDK remediation; stop at owner approval.

## Acceptance checklist
- [x] 21 planning documents and evidence delivered
- [x] Audit findings reconciled with current source and Production version
- [x] Independent AI reviews recorded (backend, security, JS, Flutter, payment, dashboard, release)
- [x] Documentation checker clean

## Blockers
Production TRUSTED_PROXIES value and Nginx log format need owner sudo (not requested).

## Next action
Owner reviews 21_FINAL_IMPLEMENTATION_PLAN.md and decides the emergency hotfix (A0) and the architecture.

## Session history
- 2026-12-08 Claude: registered pending → in-progress. Critical finding ARCH-F01 (database rules bypass) reproduced locally.
- 2026-12-08 Claude: 21 documents + evidence delivered; three independent AI reviewers (S reproduced ARCH-F01 independently); all corrections applied; checker clean; moved to approval. No code, commit or Production change.
