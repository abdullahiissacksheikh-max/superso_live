# 09 — Payment security remediation (workstream B — now, independent of C)

## Current state (evidence)

| Topic | Today | Source |
|---|---|---|
| Auth | every route key-only; mutations need `write` (same class as public sign-up) | `payment/sdk/routes/sdk_payment_routes.go:48-63`, `stripe/sdk/routes/sdk_routes.go` |
| Ownership | no `user_id` on `payment_transactions` nor on `stripe_payment_intents`, `stripe_checkout_sessions`, `stripe_customers`, `stripe_refunds`; any project transaction readable by id/reference with a read key | `payment/migrations/001_payment_gateways.sql:43-79`, `stripe/migrations/migrations.go` |
| Reversal/refund/commit/cancel | caller-supplied `transaction_id`/`reference_id`/amount passed to WaafiPay; no local lookup; no refund ceiling → any transaction of the **merchant account**, including ones not created via Superso | Reversal `payment_service.go:616`, Commit `:760`, Cancel `:821`, Refund `:966` (review A/P); Stripe capture/refund likewise call Stripe directly (`stripe/service/service.go:389,828`) and `GetPaymentIntent` returns live data for intents never created through Superso (`:465-475`) |
| Amount | client-supplied; validated only `> 0`; currency normalized/defaulted from gateway config | `payment_service.go:260-274,530-560` |
| Idempotency | WaafiPay none (`reference_id` required, index non-unique); Stripe keys `pi_create_`/`refund_` + `order_id` (per-order refund key blocks a second partial refund, AUD-022) | `001_payment_gateways.sql:76-78`, `stripe/client/client.go:74,315` |
| Webhooks | no receiver for WaafiPay or Stripe; unused tables already exist: `stripe_webhook_events` (`stripe/migrations/migrations.go:104`), `payment_webhook_registrations`, `payment_webhook_logs` (`001_payment_gateways.sql:87-126`); Stripe `whsec` stored encrypted (`stripe/service/service.go:103-117`) | reuse these |
| Secrets | gateway credentials encrypted, never returned by `GET /v1/payment/gateway` | `payment/handler/sdk_handler.go:386` |
| Rate limiting | none on `/v1/payment` or `/v1/stripe`: a write key can push wallet prompts to any phone number | route table, `cmd/api/main.go` (only recover + CORS globally) |
| HPP callbacks | `success_callback_url`/`failure_callback_url` client-supplied, unchecked | `payment/dto/dto.go:95-96`, `payment_service.go:917-918` |
| Personal data | phone numbers written to logs; `GET /transaction/:id` returns `raw_response` and phone to any read key | `payment/handler/sdk_handler.go:101`, `payment_service.go:555` |
| Persistence failures | transaction insert failures are only logged; transport errors write no row | `payment_service.go:150-152,172-174,578-582` |
| Audit log | `payment_logs` table and `logGatewayRequest` | `payment_service.go` |

## Authorization boundary per operation (target)

| Operation | Client key + user token | Trusted server key | Notes |
|---|---|---|---|
| `GET /payment/gateway` | ✔ | ✔ | public info only |
| purchase, preauthorize, HPP purchase, Stripe payment-intent create, checkout session, setup intent, customer create | ✔ records `user_id` | ✔ (may pass `on_behalf_of_user`) | key alone → 401 `USER_TOKEN_REQUIRED` in enforced mode |
| status, transaction, payment-intent get, customer get | ✔ own records only (404 otherwise) | ✔ any in project | |
| reversal, refund, commit, cancel, Stripe capture/cancel/refund | only if `payments.manage` policy allows the user | ✔ | default policy `false` |

## Required checks (all operations that touch an existing transaction — WaafiPay **and** Stripe)

1. Look up the original locally (`payment_transactions`, or `stripe_payment_intents`/`stripe_checkout_sessions`/`stripe_refunds`) by project; unknown → 404 with no provider call.
2. State rules use the real schema (`001_payment_gateways.sql:64-68`): commit/cancel only for an `operation='preauthorize'` row with `status='approved'`; reversal/refund only for an `approved` purchase.
3. Refund ceiling: the table is append-only by design (`001:41`); compute `already_refunded` from refund rows linked to the original (new `parent_transaction_id` column) rather than mutating the original row.
4. Currency must equal the original transaction currency.
5. Concurrency without holding locks across HTTP: lock the original row → insert a `pending` refund row reserving the amount → **commit** → call the provider → finalise the row (`approved`/`declined`/`timeout`). The ceiling counts pending rows.

## Idempotency

- New column `idempotency_key` with a unique partial index `(project_id, idempotency_key) WHERE idempotency_key IS NOT NULL`. The key is the client's `Idempotency-Key` header, or derived `purchase:<reference_id>` for purchase/preauthorize/HPP purchase. **Refunds/reversals always use a per-request key** (refund rows store the original purchase's `reference_id`, `payment_service.go:993,1014`, so a `(operation, reference_id)` index would block a second partial refund — AUD-022).
- Flow: insert `pending` row (failure aborts **before** any provider call) → commit → provider call → finalise. Replay rules: same key + finished row → stored result with `idempotent_replay: true` (declines replay as declines; a new attempt needs a new key); same key + `pending` younger than the provider timeout → 409 `IN_PROGRESS`; `timeout`/`unknown` (already allowed by the status CHECK) → resolved through the existing status lookup before any retry is accepted.
- Stripe keys: `pi_create_<order_id>` kept; refund key `refund_<order_id>_<request_key>`; when `order_id` is empty (`stripe/dto/dto.go:163` makes it optional) a random request key is used (today every such refund shares `refund_` for 24 h).
- Index creation: the migration runner wraps each migration in a SERIALIZABLE transaction (`backend/internal/migrations/runner.go:108`), so `CONCURRENTLY` is impossible; use a plain `CREATE UNIQUE INDEX` (new nullable column, no existing values → no conflicts, brief lock on a small table).

## Trusted amounts (owner decision)

Superso cannot know an application's prices. Options:

| Option | How | Trade-off |
|---|---|---|
| T1 (recommended) | purchase may reference a document: `{ order: { collection, doc_id } }`; the backend reads `amount`/`currency` from that document; the collection's `update` policy must not allow the buyer to change it (same protection check as role sources) | no custom backend; reuses policies |
| T2 | Stripe-style price catalogue in payment settings | new UI and table |
| T3 | client amount accepted; applications grant entitlements only after server-side verification | today's behavior; insecure for entitlements |

## Webhooks and reconciliation (B, second step)

Add `POST /v1/stripe/webhook/:projectId` with signature verification (`stripe.ConstructEvent`, stored `whsec`), event dedupe on `stripe_webhook_events`, out-of-order handling (ignore older event timestamps), transaction state update. WaafiPay: reuse `payment_webhook_registrations`/`payment_webhook_logs` for HPP callbacks; a reconciliation job resolves `pending`/`timeout` rows through the status lookup (owner decides frequency; alerting does not exist today — initially a dashboard count). Both write audit rows.

## Additional B scope (from review P)

- Rate limits on purchase/preauthorize/HPP per project, per user and per destination phone number.
- HPP callback URLs restricted to project-configured hosts; applications must confirm payment by server-side status, never by the browser redirect.
- Redact phone numbers in logs; `GET /transaction/:id` returns a public projection (no `raw_response`) to user tokens.
- T1 trusted amounts must cover purchase, preauthorize, HPP purchase, Stripe payment intents and checkout.

## Transition

Existing projects get `payments_enforcement = report_only` for a fixed window (owner decides length) where would-be denials are logged (until workstream D ships the UI, the owner reads counts with a provided read-only query); new projects start `enforced`. Refund/reversal/capture/cancel move to `enforced` immediately on deploy unless the owner chooses otherwise (they are merchant operations; a legitimate client-side use is unlikely). No real payment, refund or reversal is executed in testing — WaafiPay/Stripe are mocked (existing service tests) and Stripe test mode only with owner approval.
