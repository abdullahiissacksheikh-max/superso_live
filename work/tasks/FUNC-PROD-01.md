# FUNC-PROD-01: Functions production deployment/rollback plan and consolidated owner decision package
Hierarchy: Product → ENG-048 final completion → M4 Functions production / M10 → paper preparation
- Initiative / feature: [ENG-048](ENG-048.md) (owner-approved parallel preparation, 24 December 2026)
- Status: approval
- Priority: high (production release preparation)
- Owner: master integration session (delegated preparation agent)
- Reviewer: open. An independent reviewer and the owner decide the package. The author does not self-approve.
- Branch: prep/functions-production-plan (worktree only, not pushed)
- Target environment: none. Documentation only. No host, production, staging or VDS access.
- Credential reference/purpose: none used
- Backend/API impact: no change (documentation only)
- JavaScript skill impact: no change
- Flutter skill impact: no change
- JS SDK impact: no change
- Flutter SDK impact: no change
- Dependencies: ENG-048 staging owner run (E1); consolidated production engineering package (parallel workstream); owner decisions D1–D28

## Objective
Prepare (1) a Functions production deployment and rollback plan that follows Master Runbook §6/§8, and (2) one consolidated owner decision package for the Functions release and the remaining ENG-048 milestones.

## Scope / out of scope
In scope: [plan](../../docs/operations/functions-production-release.md), [candidate manifest and decision package](../../releases/reports/FUNCTIONS-production-candidate-1.md), and their index/registry entries. Out of scope: any execution, host check, push, publication, signature or source change.

## Acceptance checklist
- [x] Plan maps every Master Runbook phase A–I and scenario A–E, and adds a Functions-disable rollback
- [x] Reusable staging tooling separated from items that need new production qualification
- [x] Staging-only exceptions listed as not carried into production (P10b, P1 300 s, observer configuration read, D-remediate/break-glass/ad-hoc grants)
- [x] One decision package covering infrastructure P1–P12 and milestones M2, M5–M10, with options, recommendation, risk, evidence and staging-gate status
- [x] Documentation checker run (no new errors)
- [ ] Independent review of both documents
- [ ] Owner decisions recorded

## Completed / current / remaining
Done: both documents written from ENG-048 (to the 24 Dec ~17:15 UTC entry) and the two infrastructure drafts. Remaining: independent review; the owner sitting; then update with the staging run result and the exact candidate SHA.

## Modified paths
`docs/operations/functions-production-release.md`, `releases/reports/FUNCTIONS-production-candidate-1.md`, `docs/operations/README.md` (one row), `releases/RELEASE_REGISTRY.md` (one entry), `work/TASK_REGISTRY.md` (one row), this record.

## Decisions
None taken. Recommendations only.

## Test evidence
`python3 local/engineering-tools/check-docs.py`, worktree on prep/functions-production-plan from 7c45551, 24 Dec 2026. Result: the only error is pre-existing (`work/tasks/ENG-048.md:5` broken anchor to ENG-047); this task adds none.

## Blockers
E1 (staging owner run not finished; staging receipts expire 2026-12-25 08:16:12Z). Unverified host topology (plan §2). Engineering package not yet reviewed.

## Next action
Master: link this record from ENG-048, request an independent review, and present the package to the owner in one sitting.

## Verification status
Documentation only. The stated facts come from repository records and the infrastructure drafts. None were re-observed on a host.

## Deployment status
Not applicable. Nothing deployed.

## Session history
- 24 Dec 2026: pending → in-progress → approval (documents complete; awaiting independent review and owner decisions).
