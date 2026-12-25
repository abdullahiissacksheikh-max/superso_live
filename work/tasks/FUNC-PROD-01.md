# FUNC-PROD-01: Functions production deployment/rollback plan and consolidated owner decision package
Hierarchy: Product → ENG-048 final completion → M4 Functions production / M10 → paper preparation
- Initiative / feature: [ENG-048](ENG-048.md) (owner-approved parallel preparation, 24 December 2026)
- Status: approval
- Priority: high (production release preparation)
- Owner: master integration session (delegated preparation agent)
- Reviewer: open. An independent reviewer and the owner decide the package. The author does not self-approve.
- Branch: prep/functions-production-plan; revision 5 on prep/production-decision-package (worktree only, not pushed)
- Target environment: none. Documentation plus local reproducible builds (worktree `.run/`, ignored). No host, production, staging or VDS access.
- Credential reference/purpose: none used
- Backend/API impact: no change (documentation only)
- JavaScript skill impact: no change
- Flutter skill impact: no change
- JS SDK impact: no change
- Flutter SDK impact: no change
- Dependencies: ENG-048 staging owner run (E1, M2); Workstream B P4/P6; owner decisions A1–H6 (revision 2)

## Objective
Prepare (1) a Functions production deployment and rollback plan that follows Master Runbook §6/§8, and (2) one consolidated owner decision package for the Functions release and the remaining ENG-048 milestones.

## Scope / out of scope
In scope: [plan](../../docs/operations/functions-production-release.md), [candidate manifest and decision package](../../releases/reports/FUNCTIONS-production-candidate-1.md), and their index/registry entries. Out of scope: any execution, host check, push, publication, signature or source change.

## Acceptance checklist
- [x] Plan maps every Master Runbook phase A–I and scenario A–E, and adds a Functions-disable rollback
- [x] Reusable staging tooling separated from items that need new production qualification
- [x] Staging-only exceptions listed as not carried into production (P10b, P1 300 s, observer configuration read, D-remediate/break-glass/ad-hoc grants)
- [x] One decision package covering infrastructure P1–P13, Workstream G and milestones M1–M11, with MANDATORY/OPTIONAL marking, options, recommendation, risk, evidence and gate
- [x] Evidence-based tracker for the 11 milestones
- [x] Documentation checker run (no new errors)
- [ ] Independent review of both documents
- [ ] Owner decisions recorded

## Completed / current / remaining
Done: both documents written from ENG-048 (to the 24 Dec ~17:15 UTC entry) and the two infrastructure drafts. Remaining: independent review; the owner sitting; then update with the staging run result and the exact candidate SHA.

## Modified paths
`docs/operations/functions-production-release.md`, `releases/reports/FUNCTIONS-production-candidate-1.md`, `docs/operations/README.md` (one row), revision 5 status note in the plan, `releases/RELEASE_REGISTRY.md` (one entry), `work/TASK_REGISTRY.md` (one row), this record.

## Decisions
None taken. Recommendations only.

## Test evidence
`python3 local/engineering-tools/check-docs.py`, worktree on prep/functions-production-plan from 7c45551, 24 Dec 2026. Revision 1 result: only the pre-existing ENG-048 anchor error. Revision 2 (after merging 22bcedc, where that anchor is fixed): 0 errors, 0 warnings.

## Blockers
E1 (staging owner run not finished; staging receipts expire 2026-12-25 08:16:12Z). Shared production/staging host (DNS evidence; owner decision A1). Engineering package not yet reviewed.

## Next action
Master: link this record from ENG-048, request an independent review, and present the package to the owner in one sitting.

## Verification status
Documentation only. The stated facts come from repository records and the infrastructure drafts. None were re-observed on a host.

## Deployment status
Not applicable. Nothing deployed.

## Session history
- 26 Dec 2026, revision 6.5: step 1b (asset placement) described in §5.3. Docs checker run before commit.
- 26 Dec 2026, revision 6.4: step 3 under S2a before S2b; order updated in §1.2/§1.4/§5.3/§7. Docs checker run before commit.
- 26 Dec 2026, revision 6.3: explicit R1 → S2a → R2 deploy → steps 1–2c → S2b → 4–9 → go-live order; S2a/S2b document lists (Part 1 plan moved to S2b; image_procedure 084285b9); S2a owner steps (OWNER-STEPS-S2.md d6b0b258); records_gid 1993. Docs checker run before commit.
- 25 Dec 2026, revision 6.2: S2 split into S2a/S2b (count S1, S2a, S2b), OD-11 (b) forced, host conditions, jail ids, image pipeline accepted. Docs checker run before commit.
- 25 Dec 2026, revision 6.1: go-live product scope (development-environment projects only), N8 rollback B satisfied (scenario B valid again), R2 deploy package 3ea04b7 and production build 263f904d/1117fe50 recorded. Docs checker run before commit.
- 25 Dec 2026, revision 6 (FINAL owner authorization package): AUTHORIZE page (S1 statement, R1 gates/waivers, G3 check; S2 scope and hardware steps; owner non-signature actions); P6 acceptance PASSED; final R1/R2 artifacts; tooling complete; 30-day rotation obligation. Docs checker run before commit.
- 25 Dec 2026, revision 5.3: OD-17 updated with the GitHub Pro requirement, usage estimate and the single "CI required gate" check; OD-14 review status (APPROVE WITH NITS). Docs checker run before commit.
- 25 Dec 2026, revision 5.2: OD-14 updated with the prepared observer change (7473e28, FUNC-PROD-06, pending), exact columns, plaintext environment-value statement, observer digest 4b2900d5…. Docs checker run before commit.
- 25 Dec 2026, revision 5.1: added the security review findings (OD-27 token stage binding B1, O-09 known risk B2, shared alarm key in OD-15, new G1 flow in OD-18, blocked host separation check in OD-19). Docs checker run before commit.
- 25 Dec 2026, revision 5 (branch prep/production-decision-package from prep/functions-production-plan 7df6466): package rewritten as the single authorization document: one-page summary; exact R1 (PR #17 head = bf98b84 tree, API 89c84fe2, dist ecc6347b, rollback 3b1b400/381ed21d + 3b1b400-ui-storage2) and R2 versions (merge(main after R1, r2b 4d949dd); API TBD; Functions binaries = r2b; observer TBD if OD-14); 26 mandatory decisions OD-01…OD-26; optional O-01…O-08; release sequence with backups, per-step rollback and shared-host safeguards; evidence with OPEN items (build pool OPEN); signatures S1 + S2 (+S3 image approval if not folded) and staging T1. Stale revision 4 items corrected (multi-PR order, 13.140 host, background workers, previous-binary rollback, A3, B9). Sources: ENG-048 to the consolidated dependency review, infrastructure run sheet and prd-tools plans, r2b `observer/role.go` read-only. Docs checker run before commit.
- 25 Dec 2026, revision 4: merged integration tip bf98b84 (registry conflict: kept both sides). Re-derived R1 (backend storage-only, 0 migrations; frontend storage + flag-gated Functions + dependency upgrades); recommended shipping the tip as-is. Built R1 artifacts reproducibly in `.run/r1-bf98b84/` (ignored): API production recipe `89c84fe2…` and stripped recipe `f7ee7bc3…` (each built twice, identical), dist manifest `ecc6347b…` (built twice, identical). Found that plain `-trimpath` reproduces deployed 3b1b400 `381ed21d…` while the stripped recipe does not. Added P14–P16 (B7–B9), G2 re-sign, M1 PASSED (pending verification), rollback targets.
- 24 Dec 2026, revision 3: tracker uses the 11 milestone names from the owner directive, with a separate completed list; A1 and plan §2 record the master's DNS evidence (superso.live → 84.247.188.51 = vmi3850216, shared with Functions staging).
- 24 Dec 2026, revision 2 (coordinator owner directive): merged integration tip 22bcedc into the branch (registry conflicts resolved by keeping both sides). Package rewritten as one final package (sections A–H, MANDATORY/OPTIONAL) and an 11-milestone tracker. SDK publication decisions dropped (published, REL-SDK-080). P10 recast as accepted risk B3 (b1819e2 line). Storage fix release R1 added. Observer lifetimes B1/B2. Credential rotation steps G1–G3. Plan updated to the new IDs. Checker: 0 errors.
- 24 Dec 2026: pending → in-progress → approval (documents complete; awaiting independent review and owner decisions).
