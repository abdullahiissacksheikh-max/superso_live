# ARCH-10: Workstream E — dual SDK parity gate, 0.6.0 SDKs, skills
Hierarchy: Product → Platform → ARCH-01 → ARCH-10
- Initiative / feature: ARCH-01 implementation (owner approval 2026-12-08, master implementation mission)
- Status: passed (SDK 0.6.0 published + verified on npm and pub.dev; skills 0.6.0 synced + reviewed; fresh external tests pass; parity gate FAIL pending owner decision on 12 notification routes)
- Owner: project owner
- Responsible agent: Claude (implementation); independent AI reviewers (verification)
- Dependencies: ARCH-05, ARCH-08
- Affected files: supersosdk, superso_flutter_sdk, skills/
- Plan: [ARCH-01 plan](../../audits/superso_general_purpose_architecture/21_FINAL_IMPLEMENTATION_PLAN.md)
- Backend/JS SDK/Flutter SDK/JS skill/Flutter skill impact: recorded in the implementation report for this task

## Acceptance
See the ARCH-01 plan documents (18_TESTING_AND_ACCEPTANCE_PLAN.md) and audits/superso_general_purpose_architecture/implementation/.

## Evidence
(recorded as work proceeds)

## Session history
- 2026-12-08 Claude: registered.
- 2026-12-08 agents: supersosdk 0.6.0 (211 tests) and superso_flutter_sdk 0.6.0 (269 tests): strict base URL (+ allowUnversionedBaseUrl), removed queue/logs, auth.users.create, auth.devices, typed policy errors, inbox user from token. Independent review: PASS-WITH-CORRECTIONS (parity of isAuthorizationPolicyError, Flutter POLICY_UNAVAILABLE pass-through, media wrapper, changelog backend-behaviour bullet, JS payments.merchant docs) — corrections in progress.
- 2026-12-08: corrections applied (JS docs/changelog/parity note; Flutter isAuthorizationPolicyError, POLICY_UNAVAILABLE pass-through, media wrapper, CreateUserRequest trimming); JS 211/211, Flutter 275/275; committed JS 03c3b2d (supersosdk), Flutter a62c4f7. Next: owner approval → push → npm workflow + pub.dev → verification → skills 0.6.0 → fresh external tests.
