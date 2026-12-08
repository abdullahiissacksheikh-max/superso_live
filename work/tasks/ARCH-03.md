# ARCH-03: A0 — enforce database rules on SDK routes (checkRule, parseProjectAndID)
Hierarchy: Product → Platform → ARCH-01 → ARCH-03
- Initiative / feature: ARCH-01 implementation (owner approval 2026-12-08, master implementation mission)
- Status: passed
- Owner: project owner
- Responsible agent: Claude (implementation); independent AI reviewers (verification)
- Dependencies: ARCH-02
- Affected files: backend/internal/modules/database/sdk/handler/*, database/handler/saved_query_handler.go
- Plan: [ARCH-01 plan](../../audits/superso_general_purpose_architecture/21_FINAL_IMPLEMENTATION_PLAN.md)
- Backend/JS SDK/Flutter SDK/JS skill/Flutter skill impact: recorded in the implementation report for this task

## Acceptance
See the ARCH-01 plan documents (18_TESTING_AND_ACCEPTANCE_PLAN.md) and audits/superso_general_purpose_architecture/implementation/.

## Evidence
See audits/superso_general_purpose_architecture/implementation/ (task reports and evidence/).

## Session history
- 2026-12-08 Claude: registered.
- 2026-12-08 Claude: implemented (commit 2438cdd, local, not pushed); tests fixed/unfixed; reviewer V PASS after fixes; Staging 22/22. Decision pending: owner release approval (push, VPS build, read-only impact query, deploy). Reviewer: project owner.
- 2026-12-08 Claude: deployed to Production 2026-12-08 04:28 UTC (2438cdd); artifact verified; Production functional check with a project key pending (ARCH-11). Status passed.
