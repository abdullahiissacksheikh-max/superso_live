# ARCH-05: Workstream A — canonical base URL and SDK defect fixes (JS/Flutter 0.5.3)
Hierarchy: Product → Platform → ARCH-01 → ARCH-05
- Initiative / feature: ARCH-01 implementation (owner approval 2026-12-08, master implementation mission)
- Status: passed
- Owner: project owner
- Responsible agent: Claude (implementation); independent AI reviewers (verification)
- Dependencies: ARCH-02
- Affected files: supersosdk/src/*, superso_flutter_sdk/lib/*
- Plan: [ARCH-01 plan](../../audits/superso_general_purpose_architecture/21_FINAL_IMPLEMENTATION_PLAN.md)
- Backend/JS SDK/Flutter SDK/JS skill/Flutter skill impact: recorded in the implementation report for this task

## Acceptance
See the ARCH-01 plan documents (18_TESTING_AND_ACCEPTANCE_PLAN.md) and audits/superso_general_purpose_architecture/implementation/.

## Evidence
(recorded as work proceeds)

## Session history
- 2026-12-08 Claude: registered.
- 2026-12-08 Claude: implemented, independently reviewed (W), findings fixed, Staging verified; awaiting owner release approval (push, npm workflow, pub.dev, VPS deploy).
- 2026-12-08 Claude: published supersosdk 0.5.3 (run 48017170167, gitHead 7bcd397) and superso_flutter_sdk 0.5.3 (release repo 97b0174); artifacts verified against source and in clean installs. Remaining for done: skill revision for 0.5.3.
