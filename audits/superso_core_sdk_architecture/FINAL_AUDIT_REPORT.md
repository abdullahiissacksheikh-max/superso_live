# Final audit report — AUDIT-01

Date: 2026-12-08. Subject: backend `69b62a4` (verified to be the Production build), `supersosdk` 0.5.2, `superso_flutter_sdk` 0.5.2, dashboard, SDK docs and official skills (revision 1). Investigation only; nothing was implemented, deployed, published or pushed.

## Executive summary

1. **The JS SDK 0.5.2 breaks every payment call.** Its 19 WaafiPay and Stripe requests carry a hard-coded `/v1`, so with the documented base `https://api.superso.live/v1` they go to `/v1/v1/payment/...` and Production answers 404. Flutter 0.5.2 is correct. The official JS skill documents this as normal behaviour and tells developers to run a second SDK client with a different base URL (AUD-001, AUD-002).
2. **Miftax's "baseUrl is required" error is raised by the JS SDK constructor before any request is sent**: some Miftax code builds a Superso client with an empty base URL. The most likely reason is the second, payment-only client the skill recommends, configured from a variable that is missing at runtime — Miftax was not inspected, so that last link is a hypothesis (AUD-003).
3. **Miftax's admin 403s are correct backend behaviour with no usable way out.** Since 34d0d57 `/v1/users/*` needs a server-only `users:admin` key on top of read/write/delete; since PLAT-01 the dashboard cannot create such a key; the role label on a user grants nothing. "This operation is not permitted" is Miftax's own text for Superso's `INSUFFICIENT_PERMISSIONS` (AUD-004, AUD-005).
4. **Security: payment mutations need only an ordinary `write` key** — the same key a browser app needs to sign users up — so refunds, reversals, commits and cancellations are reachable by anyone holding the client key, for any transaction on the project's WaafiPay merchant account (the backend passes caller-supplied ids and amounts straight to WaafiPay) (AUD-006). WaafiPay calls are not idempotent (AUD-007).
5. Smaller SDK defects: five notification methods (four queue routes) call routes that exist only for the dashboard (both SDKs, 405 in Production), Flutter's inbox click uses the wrong verb, JS does not encode user ids, `baseUrl` is barely validated, and 403 errors lose the backend's precise code (AUD-008 … AUD-016).
6. Authentication: no regression found in either SDK or the backend (33/33 auth routes at parity; revocation, disabled users, cross-project tokens and provider enforcement verified).
7. Documentation: status records still describe 34d0d57 as current, but Production has run `69b62a4` since 2026-12-07 18:23 UTC (AUD-017).

## Answers to the mission's questions

| # | Question | Answer | Evidence |
|---|---|---|---|
| 1 | Does either SDK duplicate or drop `/v1`? | JS duplicates it in all 19 payment/Stripe requests; both drop it when the base lacks `/v1` (not detected). Flutter correct with the documented base. Query/segment encoding correct (except JS users ids); WS URLs derived correctly; CDN downloads send no credentials; credentials go to whatever base is configured and appear in WS query strings | [UNIFIED_BASE_URL_AUDIT](UNIFIED_BASE_URL_AUDIT.md) |
| 2 | Payment mapping | 19 routes, all exposed by both SDKs, key-only auth, project-level ownership, Stripe idempotent via `order_id`, WaafiPay not idempotent | [PAYMENT_ARCHITECTURE_AUDIT](PAYMENT_ARCHITECTURE_AUDIT.md) |
| 3 | Miftax `baseUrl` error | SDK constructor with empty base; wrapper is Miftax's; no request sent; likely two-client workaround (hypothesis) | [MIFTAX_ROOT_CAUSE_REPORT](MIFTAX_ROOT_CAUSE_REPORT.md) |
| 4 | `users:admin` and Miftax 403 | correct enforcement + missing issuance path + no app-admin model; recommended: server key in a Miftax server gateway now, dashboard server-key flow, app-admin capability by ADR | [USERS_ADMIN_AUTHORIZATION_AUDIT](USERS_ADMIN_AUTHORIZATION_AUDIT.md) |
| 5 | User-management inventory + matrix | 6 `/v1/users` routes (+ `/v1/auth/me`), 16 actors, 101/101 results as designed; one minor inconsistency (cross-project PATCH 422) | same |
| 6 | Dual-SDK parity | 273 routes: 226 parity, 19 JS-broken, 1 JS-only (Flutter verb bug), 4 browser-navigation, 23 in neither SDK; 4 phantom routes (5 methods) in both | [SDK_FEATURE_PARITY_MATRIX](SDK_FEATURE_PARITY_MATRIX.md) |
| 7 | Production (read-only) | `69b62a4` running since 2026-12-07 18:23 UTC; health/ready 200; route behaviour matches source | [PRODUCTION_VERIFICATION](PRODUCTION_VERIFICATION.md) |
| 8 | Authentication regression | none found | [AUTHENTICATION_REGRESSION_AUDIT](AUTHENTICATION_REGRESSION_AUDIT.md) |

## Findings by severity

High 4 (AUD-001, 003, 004, 006), Medium 6, Low 10, Info 2 — 22 findings; full list in the [DEFECT_REGISTER](DEFECT_REGISTER.md). Classification counts and the independent review outcome are in [INDEPENDENT_QA_REPORT](INDEPENDENT_QA_REPORT.md).

## Impact assessment (this audit)

| Component | Impact of AUD-01 itself | Proposed change |
|---|---|---|
| Backend | none (no code change) | release 2: payment scope, idempotency, `?api_key=` restriction, PATCH 404 |
| JS SDK | none | 0.5.3 patch (items 1-3, 5-7) |
| Flutter SDK | none | 0.5.3 patch (items 2, 4-7) |
| JS skill | none | revision 2 for 0.5.3 (remove two-client workaround) |
| Flutter skill | none | revision 2 for 0.5.3 |

## Decisions for the owner

1. Approve (or not) the SDK 0.5.3 patch plan for both SDKs and both skills.
2. Approve issuing a server-only `users:admin` key for the Miftax server now, and the dashboard "server key" flow.
3. Approve a separate backend task for the payment server scope (AUD-006) and WaafiPay idempotency (AUD-007).
4. Ask the Miftax maintainer to check the payment client's `baseUrl` source.

Work stops here pending the owner's implementation approval.
