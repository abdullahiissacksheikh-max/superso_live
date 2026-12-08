# 18 — Testing and acceptance plan

Environments: local disposable PostgreSQL (`.run/gate.sh`), local Staging (`local/superso-local.sh restart staging`, Neon `superso-staging`), Production smoke only after release approval. No real payments, refunds, reversals or SMS without explicit owner approval; providers mocked (existing service tests) or Stripe test mode with approval.

## Per workstream

| WS | Automated tests | Staging acceptance |
|---|---|---|
| A0 | table test over all 11 `checkRule` call sites: deny-all / `auth` without token / `public` / `auth` with token → expected status **and** no side effect (row counts, audit rows); legacy shorthand routes; batch unchanged | dashboard app with deny-all collection returns 403 via SDK; existing Staging projects' smoke flows |
| A (SDKs) | URL-contract test over every public request method (both SDKs); base edge-case table; verb test for inbox click; id encoding; error `backendCode`; `npm test`, `flutter test`, `dart analyze` | URL harness against Staging (`http://localhost:8081/v1`): payment gateway/status return real responses, not 404 |
| B | service tests with mocked WaafiPay/Stripe: unknown transaction → 404 without provider call (WaafiPay and Stripe); refund ceiling incl. pending reservations; two partial refunds succeed; currency mismatch; state rules; concurrent refunds → ceiling holds; duplicate idempotency key → replay, pending → 409; provider timeout → `timeout` row → reconciliation; insert failure → no provider call; old binary against the new index; webhook signature valid/invalid/replayed/out-of-order; T1 amount read server-side for purchase, preauthorize, HPP, Stripe intent and checkout; Stripe refund with empty `order_id`; rate limits; HPP callback host allowlist; user A cannot read B's transaction; phone numbers absent from logs | Staging sandbox gateway status/purchase only with approval; report-only counts visible |
| C | policy evaluator unit tests (grammar, depth/leaf limits, fail-closed); role lookup; protected-role-source deploy check; ownership filters on list/query/count/exists; users policy matrix; trusted key; audit entries | two sample apps (learning + delivery shape) on Staging |
| D | frontend unit tests for new toggles/pickers; accessibility tests | owner walkthrough |
| E | parity generator; skill `validate/pack/verify-dist`; fresh external projects | AI-agent acceptance (labelled simulated) |
| F | full gate, both SDK suites, frontend build, doc checker | Production smoke after deploy |

## Security acceptance criteria (gate for approving C)

Each demonstrated by an automated test and independently re-run by a reviewer:

1. Public client key alone cannot perform privileged operations (users, notifications send, payment mutations, storage management, non-public data).
2. Users cannot promote themselves (protected role source; profile update cannot change role/verification fields).
3. No cross-project access (key/token project mismatch, role lookup scoped).
4. Disabled users lose access immediately (tokens and refresh).
5. Application admins cannot reach `/api/v1`, provider secrets or other projects.
6. Provider secrets never returned by any `/v1` route (response scans in tests).
7. Users cannot read or mutate other users' transactions.
8. Authorization lives in the backend (tests call HTTP directly, no SDK/front-end checks).
9. Legacy keys gain no authority; legacy `users:admin` keys keep exactly their old authority.
10. Error bodies carry codes and operation names only.
11. Existing workflows (sign-up, login, OTP, OAuth handoff, profile, refresh, logout, disable, delete, realtime, media) pass the existing suites unchanged.

## Authentication regression set (must stay green)

Email registration/login/verification, password recovery, phone OTP (mocked Hormuud, no real SMS), Google/Facebook handoff (mocked provider), profile and custom fields, session restore, refresh, logout, disable, delete — existing `extauth/tests`, `plat03_test.go`, JS `auth-*` contract tests, Flutter `auth_*` tests.
