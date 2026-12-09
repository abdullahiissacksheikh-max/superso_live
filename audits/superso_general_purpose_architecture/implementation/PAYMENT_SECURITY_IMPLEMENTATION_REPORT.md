# Payment security report — Workstream B (ARCH-07)

Status: **passed** — implemented, tested, independently reviewed (AI, two rounds: FAIL → PASS-WITH-CORRECTIONS, corrections applied), Staging-verified, **deployed to Production 2026-12-08 08:51 UTC** (`1e8d068`, [VPS report](VPS_DEPLOYMENT_REPORT.md)). SDK 0.5.4 published (npm run `48024300592`, pub.dev `d807fc4`) and verified ([npm](NPM_PUBLICATION_REPORT.md), [pub.dev](PUB_DEV_PUBLICATION_REPORT.md)); skills update to 0.5.4 in progress. Owner approved the release ("Approve ARCH-07 release"); the transition read exposure (item 1 below) was presented with that request but not separately confirmed — recorded as open.

## What changed (backend)

| Area | Change | Findings closed |
|---|---|---|
| Merchant-side mutations | refund, reversal, commit, cancel and Stripe capture/cancel/refund require the exact key scope `payments:server`; `users:admin` and read/write/delete never imply it; 403 `TRUSTED_KEY_REQUIRED` (also through the `/v1/v1` alias) | AUD-006 |
| Local originals | the original must exist in the project, in the right operation and state, before any provider call (404 otherwise); Stripe capture/cancel/refund need a local PaymentIntent | ARCH-F07 |
| Reserve-then-call | a `pending` row is written before every provider call; a failed write stops the call (503 `PAYMENT_NOT_RECORDED`); transport failure → `timeout`, key held | reviewer P |
| Idempotency | one key per merchant reference for every purchase-like operation (`ref:<reference>`), header key only without a reference (`hdr:<op>:<key>`); replay only for the same caller, amount, currency and phone, else 409 `IDEMPOTENCY_KEY_REUSED`; declined/failed/cancelled release the key; child operations with an `Idempotency-Key` replay an approved child | AUD-022, H1, L1 |
| Children | reserved under `SELECT … FOR UPDATE`: refund ceiling (pending/timeout/unknown count), commit/cancel exclusivity; no lock across HTTP | — |
| Unknown outcomes | reconciliation only on an explicit provider state, never on code 2001 alone; a non-charge state releases only the reference's single attempt; transaction id / amount must not contradict | H2 |
| HPP | session creation stored as `pending` (response unchanged for 0.5.x); retry returns the same `hpp_url`; refund only after an explicit APPROVED lookup; callback URLs https-only and checked against `payment_gateways.callback_hosts` when set (warning while empty) | M1 |
| Status lookup | untrusted callers: provider queried only with the local row's identifiers | M2 |
| Reads | one rule (WaafiPay + Stripe): trusted keys see all; a signed-in user never sees another user's payment; key-only reads of a user's payment allowed during a **transition** (masked phone, no raw data, `Deprecation`/`Warning` headers, logged) until the owner signs off and enforces non-server reads (ARCH-08 and SDK 0.6.0 have shipped; the transition read remains); Stripe customers (email/name) never readable key-only | M3, M4 |
| Tokens | payment routes ignore an invalid/expired token (0.5.x SDKs attach it automatically) instead of 401 | M4 |
| Trusted amounts | `order: {collection, doc_id}` reads `amount`/`amount_minor`/`currency`/`user_id`/`paid` from a document whose collection denies create/update/delete to end users (422 `ORDER_NOT_PAYABLE` otherwise) — owner decision 6 | AUD-001 class |
| Rate limits | 120/min/project (non-trusted), 10 per 10 min per user, 5 per 10 min per phone (last 9 digits); expired windows evicted | L3 |
| Logs | wallet numbers masked in request/response logs and provider bodies; request bodies logged as byte counts | reviewer P |
| Stripe webhooks | `POST /v1/stripe/webhook/:projectId`, signature verified with the stored encrypted `whsec`; applied then recorded; ignores older events, final statuses and live/test-mode mismatches | ARCH-F07, L5 |
| Stripe refunds | idempotency key `refund_<pi>_<order>_<request key>` (header or random per request) | AUD-022 |
| ARCH-12 | data race in `extauth/service/email_service.go` fixed (strings detached before goroutines) | ARCH-12 |

Migrations (additive, rollback-compatible with the previous binary): `payment_003_security` (owner/actor/parent/idempotency columns, unique partial index, `callback_hosts`), `stripe_009_security` (user_id on four tables), `stripe_010_webhook_order` (`last_event_created`). All run inside the SERIALIZABLE runner (no `CONCURRENTLY`); the release must confirm the `payment_transactions` size and PostgreSQL ≥ 11 (reviewer L4).

## Verification

| Check | Result |
|---|---|
| Integration tests `extauth/tests/arch07_payment_test.go` (real routes + disposable PostgreSQL + fake WaafiPay; 11 tests) | pass, also with `-race` |
| Full Go suite (`.run/gate.sh`) | 35 packages ok, 0 failures |
| `-race` on extauth, payment, stripe (×3) | clean |
| Independent review round 1 (AI) | FAIL — H1, H2, M1–M4, L1–L5 |
| Independent review round 2 (AI, re-ran adversarial tests on the fixed code) | PASS-WITH-CORRECTIONS — two Low items (shared reference namespace; `stripe_009` edited in place) fixed afterwards; transition read exposure needs owner sign-off |
| Staging (`evidence/staging_b_payment_verify.mjs`, disposable project, no gateway configured → no provider call) | 23/23 ([result](evidence/staging_b_payment_result.json)); migrations `payment_003`, `stripe_009`, `stripe_010` applied on Staging |

No real payment, refund, reversal or SMS was sent. Provider behaviour is proven only against the fake provider; HPP lookup state names (`state: APPROVED|DECLINED|…`) are an assumption to confirm on WaafiPay sandbox.

## Open items for the owner

1. **Transition read exposure (accepted, Medium):** a caller holding the public key and omitting the user token can read another user's WaafiPay transactions and Stripe PaymentIntents (masked, no raw data) until the owner signs off and non-server reads are enforced (ARCH-08 and 0.6.0 shipped; the transition read remains). Needs owner sign-off.
2. **Merchant migration:** server code that calls refund/reversal/commit/cancel or Stripe capture/cancel/refund needs a new key with `payments:server` (dashboard scope option is ARCH-09; until then the owner API accepts the scope).
3. **Callback host allowlist** is enforced only once configured (dashboard in ARCH-09).
4. **Stripe webhook URL** to register in Stripe: `https://api.superso.live/v1/stripe/webhook/<projectId>` (events `payment_intent.*`).
5. Deferred: trusted amounts for Stripe Checkout sessions; recording the order reference on the transaction; operational resolution of child rows stuck in `timeout`/`unknown` (merchant support via trusted status lookup).

## SDK impact

| Component | Impact |
|---|---|
| Backend | minor (new scope, codes, routes, columns) |
| JS SDK | **patch 0.5.4** (additive: `order`, `idempotencyKey`, `idempotentReplay`, `PaymentErrorCodes`) — tests 201/201 |
| Flutter SDK | **patch 0.5.4** (same; fixes lost `backendCode` on re-wrapped payment errors) — tests all pass |
| JS skill / Flutter skill | update to 0.5.4 required before release completion (plus the skill review corrections from 0.5.3) |

## Closure 2026-12-08: key-only reads of a user's payment end (owner decision)

The owner approved ending the transition: "Public API keys without authenticated user tokens must not be able to read private user transactions."

**Change.** `canRead` (`backend/internal/modules/payment/handler/sdk_handler.go`) is shared by the WaafiPay and Stripe read routes. Reading a payment that belongs to a user (`owner_user_id` set) now needs one of:
- that user's access token;
- a trusted server key or a `payments:server` key;
- a signed-in user allowed by the project's `payments.merchant` policy.

A public key without a user token gets **404**, the same answer as an absent payment, so a refused read does not confirm the payment exists. The Deprecation/Warning headers of the transition are gone. Payments made without a user token (no owner) stay readable with the project key, so guest checkout keeps working.

**Compatibility.**

| Caller | Before | After | Action |
|---|---|---|---|
| App reading the signed-in user's own payment with their token | 200 | 200 | none |
| Backend with a trusted or `payments:server` key | 200 | 200 | none |
| Browser or mobile app reading a user's payment with only the public key | 200 + Deprecation header | **404** | send the user's access token (SDK: sign the user in), or read it from your server with a trusted key |
| Merchant/staff app reading other users' payments with a user token | 404 | 200 when the user satisfies `payments.merchant` | set the policy (Payments → Gateways) |
| Guest payment (no user token at creation) | 200 | 200 | none |

**Exposure in Production.** The earlier exposure check found 0 trusted keys and 0 `users:admin` keys, and every request on this path logged the "transition" warning. Before the release, the logged count of `payment: key-only read of a user's payment (transition)` lines should be checked. Any project with hits needs the action above; that check is part of release verification.

**SDK.** No API change. 0.7.0 CHANGELOGs and README explain the new answer.

**Tests.** `TestARCH07*`: key-only read of a user's payment → 404, key-only status lookup → 404, and a `payments.merchant` user → 200. All pass.
