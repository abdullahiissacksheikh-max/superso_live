# SUPERSO LIVE — master core architecture, security and dual SDK audit

Task: [AUDIT-01](../../work/tasks/AUDIT-01.md). Date: 2026-12-08. Investigation only: no production code, migration, SDK publication, push, deployment, real payment, paid SMS or destructive operation was performed. Subject versions: backend `69b62a4` (= Production), `supersosdk` 0.5.2 (npm), `superso_flutter_sdk` 0.5.2 (pub.dev).

**Start with [FINAL_AUDIT_REPORT](FINAL_AUDIT_REPORT.md).**

## Placement

The owner's mission named this directory and its 19 files explicitly; that instruction is the documented justification under the [documentation policy](../../docs/engineering/documentation-policy.md) (which otherwise prefers initiative folders). No root Markdown was added. `audits/` is not one of the categories scanned by `local/engineering-tools/check-docs.py`, so links inside this folder are not validated by that checker; they were checked separately (see [INDEPENDENT_QA_REPORT](INDEPENDENT_QA_REPORT.md#documentation-checker)).

## Files

| File | Content |
|---|---|
| [FINAL_AUDIT_REPORT](FINAL_AUDIT_REPORT.md) | executive summary, answers to the eight questions, decisions needed |
| [TASK_TRACKER](TASK_TRACKER.md) | 19 sub-tasks with status and measured coverage |
| [DEFECT_REGISTER](DEFECT_REGISTER.md) | 22 findings (ID, severity, file:line, commit, reproduction, evidence, root cause, classification, review) |
| [SUPERSO_CORE_ARCHITECTURE_INVESTIGATION](SUPERSO_CORE_ARCHITECTURE_INVESTIGATION.md) | principals, authorization model, ranked architecture gaps |
| [BACKEND_ROUTE_INVENTORY](BACKEND_ROUTE_INVENTORY.md) | all 681 route registrations with auth and source |
| [JAVASCRIPT_SDK_FULL_AUDIT](JAVASCRIPT_SDK_FULL_AUDIT.md) | provenance, surface, transport, per-service results |
| [FLUTTER_SDK_FULL_AUDIT](FLUTTER_SDK_FULL_AUDIT.md) | same for Flutter |
| [SDK_FEATURE_PARITY_MATRIX](SDK_FEATURE_PARITY_MATRIX.md) | 273 `/v1` routes × JS × Flutter |
| [UNIFIED_BASE_URL_AUDIT](UNIFIED_BASE_URL_AUDIT.md) | runtime URL traces, edge cases, WS/storage derivation, credential leakage |
| [USERS_ADMIN_AUTHORIZATION_AUDIT](USERS_ADMIN_AUTHORIZATION_AUDIT.md) | every `users:admin` occurrence, 403 explanation, authorization matrix, recommendation |
| [API_KEY_SECURITY_AUDIT](API_KEY_SECURITY_AUDIT.md) | key model and risks |
| [PAYMENT_ARCHITECTURE_AUDIT](PAYMENT_ARCHITECTURE_AUDIT.md) | WaafiPay/Stripe method ↔ route map, auth, ownership, idempotency |
| [AUTHENTICATION_REGRESSION_AUDIT](AUTHENTICATION_REGRESSION_AUDIT.md) | auth parity and regression checks |
| [MIFTAX_ROOT_CAUSE_REPORT](MIFTAX_ROOT_CAUSE_REPORT.md) | the two Miftax symptoms, separated |
| [PRODUCTION_VERIFICATION](PRODUCTION_VERIFICATION.md) | read-only Production checks |
| [TEST_EVIDENCE](TEST_EVIDENCE.md) | every command, environment and result |
| [INDEPENDENT_QA_REPORT](INDEPENDENT_QA_REPORT.md) | independent AI review outcome and documentation checker |
| [PROPOSED_IMPLEMENTATION_PLAN](PROPOSED_IMPLEMENTATION_PLAN.md) | SDK 0.5.3 and backend remediation proposal (not implemented) |
| `evidence/` | harness scripts, raw traces, route table, matrix output (dummy credentials only) |
