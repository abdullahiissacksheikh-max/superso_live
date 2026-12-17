# AUDIT-01: Master core architecture, security and dual SDK audit (investigation only)
Hierarchy: Product → Platform → SDK contract and authorization → AUDIT-01 → sub-tasks AUDIT-01-01…19 (tracked in the audit's TASK_TRACKER)
- Initiative / feature: owner mission "SUPERSO LIVE — MASTER CORE ARCHITECTURE, SECURITY & DUAL SDK AUDIT" (2026-12-08)
- Status: approval (decision: owner approves or rejects the remediation plan in audits/superso_core_sdk_architecture/PROPOSED_IMPLEMENTATION_PLAN.md; reviewer: project owner)
- Priority: high (Miftax 403s on admin features; Miftax payment status error)
- Owner: project owner
- Reviewer: independent AI reviewer subagents (labelled AI); owner review open
- Branch: main (no commits; audit files only)
- Target environment: local source, local Staging fixtures, published npm/pub.dev 0.5.2 artifacts, read-only public Production endpoints
- Credential reference/purpose (no values): none retrieved; local Staging accounts per docs/environments/accounts.md only if a fixture needs them
- Backend/API impact: none (investigation only; no source change)
- JavaScript skill impact: no change in this task; proposed corrections recorded in the audit's PROPOSED_IMPLEMENTATION_PLAN
- Flutter skill impact: no change in this task; proposed corrections recorded likewise
- JS SDK impact: no change in this task; 0.5.3 proposal only
- Flutter SDK impact: no change in this task; 0.5.3 proposal only
- Dependencies: PLAT-01, PLAT-02, PLAT-03 (read-only)

## Objective
Investigate URL handling, payment, users:admin authorization, user management, SDK parity, authentication and Production state; deliver the audit set at `audits/superso_core_sdk_architecture/`.

## Scope / out of scope
In: read-only source/artifact inspection, local harnesses that intercept SDK HTTP clients (no network to Production with credentials), Go tests on disposable PostgreSQL, unauthenticated read-only Production GETs (health/ready/route status codes).
Out: production code changes, migrations, SDK publication, pushes, deployments, real payments, paid SMS, destructive operations, modifying Miftax.

## Placement decision
The owner's mission names the path `audits/superso_core_sdk_architecture/` and the 19 file names explicitly. The documentation policy prefers initiative folders for historical audits; the explicit owner instruction is the documented justification for this new top-level folder. It contains no root Markdown. Note: `audits/` is not one of the checker's scanned categories, so its internal links are not validated by `check-docs.py`; this record and PROJECT_INDEX link to it.

## Acceptance checklist
- [x] 19 audit files delivered
- [x] Every finding has ID, severity, file:line, commit, reproduction, evidence, root cause, classification, review
- [x] Independent AI review recorded
- [x] Documentation checker clean

## Test evidence
See [test evidence](../../audits/superso_core_sdk_architecture/TEST_EVIDENCE.md) and the [final report](../../audits/superso_core_sdk_architecture/FINAL_AUDIT_REPORT.md). Go gate 33 packages ok; JS 187/187; Flutter 237/237; authorization matrix 101/101 as designed; Production read-only checks.

## Blockers
Production DB/journal reads require the owner's sudo (not requested unless needed).

## Next action
Owner reviews the audit and approves (or not) the proposed 0.5.3 remediation plan.

## Verification status
Investigation; no runtime change.

## Deployment status
Not applicable (investigation only).

## Session history
- 2026-12-08 Claude: registered pending, moved to in-progress.
- 2026-12-08 Claude: 19 files + evidence delivered; two independent AI reviewers; corrections applied (route count 273, AUD-019 root cause, AUD-006 widened, AUD-022 added); checker clean; moved to approval. No commit.
