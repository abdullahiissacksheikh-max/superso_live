# ARCH-09: Workstream D — dashboard for implemented functionality
Hierarchy: Product → Platform → ARCH-01 → ARCH-09
- Initiative / feature: ARCH-01 implementation (owner approval 2026-12-08, master implementation mission)
- Status: passed (deployed to Production 2026-12-08 13:55 UTC, build a62c4f7; signed-in browser check pending owner)
- Owner: project owner
- Responsible agent: Claude (implementation); independent AI reviewers (verification)
- Dependencies: ARCH-07, ARCH-08
- Affected files: frontend/src/*
- Plan: [ARCH-01 plan](../../audits/superso_general_purpose_architecture/21_FINAL_IMPLEMENTATION_PLAN.md)
- Backend/JS SDK/Flutter SDK/JS skill/Flutter skill impact: recorded in the implementation report for this task

## Acceptance
See the ARCH-01 plan documents (18_TESTING_AND_ACCEPTANCE_PLAN.md) and audits/superso_general_purpose_architecture/implementation/.

## Evidence
(recorded as work proceeds)

## Session history
- 2026-12-08 Claude: registered.
- 2026-12-08 Claude + agent: dashboard D implemented under frontend/ (expression picker, trusted-key toggle/badges, rule picker with role-source hints, User management access, notification/storage/payment policy rows, Security section with modes and role-source review, callback-host editor, Stripe webhook URL). Build + unit tests pass (security 15, api-keys 8, existing suites). Backend addition: owner API GET/PUT /payment/gateway/callback-hosts (uncommitted, test TestARCH07CallbackHostsOwnerAPI). Staging owner-API check [9/9](../../audits/superso_general_purpose_architecture/implementation/evidence/staging_d_api_result.json). Visual browser check not done (needs the owner's sign-in). Missing backend APIs: would-deny counts, payments enforcement mode, project-wide inbox policy, TRUSTED_PROXIES capability flag.
- 2026-12-08: independent review (AI) PASS-WITH-CORRECTIONS — 6 minor fixes applied (field-error merge, announced field errors, confirmation + focus for report-only downgrade, UTF-8 name length, no subcollection suggestions, legacy-key wording); build + tests pass; committed 7b48b2b; release script release-deploy-a62c4f7.sh (backend + dashboard).
