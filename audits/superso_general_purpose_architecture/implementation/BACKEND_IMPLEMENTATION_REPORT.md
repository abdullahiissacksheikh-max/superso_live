# Backend implementation report

Backend in Production: **`a62c4f7`** (2026-12-08 13:55 UTC). Full Go suite at the final tree: 37 packages, 0 failures; `-race` clean on the touched packages.

| Workstream | Task | Commit | Summary | Report |
|---|---|---|---|---|
| A0 | ARCH-03 | `2438cdd` | `checkRule` denials stop the request (`(ok, err)` pattern) on all 11 SDK call sites + legacy routes; `parseProjectAndID` (ARCH-F01, F12); `EnsureDefault` respects a deployed project default | [A0](A0_DATABASE_SECURITY_REPORT.md) |
| A0b | ARCH-04 | `2438cdd` | realtime `database:<collection>[/doc]` subscriptions evaluate the read rule off-loop (cache, singleflight, bounded slots) with session revocation re-check; collection rename/delete rule-checked (ARCH-F10, F11) | [A0b](A0B_REALTIME_SECURITY_REPORT.md) |
| A-compat | ARCH-06 | `f8c71de` | narrow `/v1/v1/{payment,stripe}` alias for supersosdk 0.5.2, Deprecation + Sunset 2027-03-31 | [compatibility](BACKWARD_COMPATIBILITY_REPORT.md) |
| B | ARCH-07 | `1e8d068` | payments:server scope, local originals, reserve-then-call idempotency, refund ceiling, commit/cancel exclusivity, explicit-state reconciliation, HPP pending sessions + callback allowlist, read ownership, trusted order amounts, rate limits, masked logs, signed Stripe webhooks (AUD-006, AUD-022, ARCH-F07) | [payments](PAYMENT_SECURITY_IMPLEMENTATION_REPORT.md) |
| — | ARCH-12 | `1e8d068` | email login data race (strings detached before goroutines) | ARCH-12 record |
| — | ARCH-13 | `01e2da9`, `790d099` | dashboard tenant isolation guard on every `/api/v1/projects/:projectId/*` route (critical, found during C) | ARCH-13 record |
| C | ARCH-08 | `20b7625` | `internal/authz` policy grammar/evaluator, roles in the developer's collections, role-source protection, ownership filters, trusted server keys, users.* policies + `POST /v1/users` + AUD-019, notifications/storage/AI policies with report-only transition, inbox from token, database.manage, owner security API (ARCH-F02…F06, F08, F11, AUD-008, AUD-019) | [authorization](AUTHORIZATION_IMPLEMENTATION_REPORT.md) |
| D (backend part) | ARCH-09 | `7b48b2b` | owner API `GET/PUT /payment/gateway/callback-hosts` | [frontend](FRONTEND_IMPLEMENTATION_REPORT.md) |

Migrations: see [MIGRATION_AND_ROLLBACK_EVIDENCE](MIGRATION_AND_ROLLBACK_EVIDENCE.md). New SDK-visible error codes: `ACCESS_DENIED` (now enforced), `TRUSTED_KEY_REQUIRED`, `INVALID_TRANSACTION_STATE`, `REFUND_EXCEEDS_ORIGINAL`, `CURRENCY_MISMATCH`, `IDEMPOTENCY_KEY_REUSED`, `IN_PROGRESS`, `PAYMENT_NOT_RECORDED`, `CALLBACK_HOST_NOT_ALLOWED`, `RATE_LIMITED`, `ORDER_NOT_PAYABLE`, `POLICY_DENIED`, `POLICY_UNAVAILABLE`, `ROLE_SOURCE_NOT_PROTECTED`, `ROLE_SOURCE_IN_USE`, `INVALID_RULES`, `FORBIDDEN_USER`, `USER_ID_REQUIRED`, `MISSING_ACCESS_TOKEN` (inbox), `SELF_ACTION_NOT_ALLOWED`, `PROJECT_NOT_FOUND` (dashboard).

Open backend items: ARCH-14 (token aud/typ + HKDF keys, owner decision); F7 realtime filtering for ownership rules (fails closed); F8 protected targets for `/v1/users`; would-deny counts, payments enforcement mode, project-wide inbox policy, TRUSTED_PROXIES capability flag (dashboard gaps); removal of the `/v1/v1` alias by 2027-03-31 (ARCH-06).
