# Payment architecture audit — AUDIT-01

No payment was made. All payment evidence is static source reading, the intercepted URL harness (no network) and unauthenticated Production status codes.

## SDK method → backend route map

Backend: `backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:48-63` (WaafiPay, gateway-agnostic `/v1/payment`) and `backend/internal/modules/stripe/sdk/routes/sdk_routes.go` (`/v1/stripe`). Auth is the project API key only; the handlers take the project from the key (`payment/handler/sdk_handler.go:58-59`).

| Backend route | Key | JS 0.5.2 method | JS URL (base `…/v1`) | Flutter 0.5.2 method | Flutter URL | Ownership | Idempotency |
|---|---|---|---|---|---|---|---|
| `GET /v1/payment/gateway` | read | `payment.gateway.get()`, `payment.stripe.gateway.get()` | `/v1/v1/…` ✗ | `payment.gateway.get()` | ✓ | project | n/a |
| `POST /v1/payment/purchase` | write | `payment.purchase()` | ✗ | `payment.purchase()` | ✓ | project; no end user | none (AUD-007) |
| `POST /v1/payment/reversal` | write | `payment.reversal()` | ✗ | `payment.reversal()` | ✓ | any merchant-account transaction (no local lookup) | none |
| `POST /v1/payment/refund` | write | `payment.hpp.refund()` | ✗ | `payment.hpp.refund()` | ✓ | any merchant-account transaction (no local lookup, no local amount check) | none |
| `POST /v1/payment/preauthorize` | write | `payment.preauthorize()` | ✗ | `payment.preauthorize()` | ✓ | project | none |
| `POST /v1/payment/commit` | write | `payment.commit()` | ✗ | `payment.commit()` | ✓ | any merchant-account hold (no local lookup) | none |
| `POST /v1/payment/cancel` | write | `payment.cancel()` | ✗ | `payment.cancel()` | ✓ | any merchant-account hold (no local lookup) | none |
| `POST /v1/payment/hpp/purchase` | write | `payment.hpp.purchase()` | ✗ | `payment.hpp.purchase()` | ✓ | project | none |
| `GET /v1/payment/transaction/:id` | read | `payment.transaction()`, `payment.transactions.get()` | ✗ | `payment.transaction()`, `payment.transactions.get()` | ✓ | any project transaction | n/a |
| `GET /v1/payment/status` | read | `payment.status()` | ✗ | `payment.status()`, `waitForCompletion()`, `watch()` (Flutter only) | ✓ | by reference/transaction id | n/a |
| `POST /v1/stripe/payment-intents` | write | `stripe.paymentIntents.create()` | ✗ | `stripe.createPaymentIntent()` | ✓ | project | `order_id` → Stripe idempotency key (`stripe/client/client.go:74`) |
| `GET /v1/stripe/payment-intents/:piId` | read | `stripe.paymentIntents.get()`, `stripe.polling.*` (JS only) | ✗ | `stripe.getPaymentIntent()` | ✓ | project | n/a |
| `POST /v1/stripe/payment-intents/:piId/capture` | write | `stripe.paymentIntents.capture()` | ✗ | `stripe.capturePaymentIntent()` | ✓ | project | Stripe-side |
| `POST /v1/stripe/payment-intents/:piId/cancel` | write | `stripe.paymentIntents.cancel()` | ✗ | `stripe.cancelPaymentIntent()` | ✓ | project | Stripe-side |
| `POST /v1/stripe/customers` | write | `stripe.customers.create()` | ✗ | `stripe.createCustomer()` | ✓ | project | none |
| `GET /v1/stripe/customers/:customerId` | read | `stripe.customers.get()` | ✗ | `stripe.getCustomer()` | ✓ | project | n/a |
| `POST /v1/stripe/setup-intents` | write | `stripe.setupIntents.create()` | ✗ | `stripe.createSetupIntent()` | ✓ | project | none |
| `POST /v1/stripe/checkout-sessions` | write | `stripe.checkout.create()` | ✗ | `stripe.createCheckoutSession()` | ✓ | project | `order_id` (handler comment `stripe/handler/sdk_handler.go:277`) |
| `POST /v1/stripe/refund` | write | `stripe.refunds.create()` | ✗ | `stripe.createRefund()` | ✓ | project | `order_id` (`client.go:315`); per-order key blocks a second partial refund (AUD-022) |

19 routes; 19/19 present in both SDKs; 19/19 wrong in JS 0.5.2 (AUD-001), 19/19 correct in Flutter 0.5.2. Admin-only payment features (health, transaction list, analytics, logs, webhooks) are intentionally absent from both SDKs and live on the owner router (`/api/v1/projects/:projectId/payment/...`).

## Findings

| ID | Severity | Summary |
|---|---|---|
| AUD-001 | High | JS duplicates `/v1` in every payment/Stripe call; Production `GET /v1/v1/payment/gateway` → 404 |
| AUD-006 | High | every mutation (including refund, reversal, capture, cancel, commit) accepts an ordinary `write` key, the same class public sign-up needs; reads of any transaction accept a `read` key |
| AUD-007 | Medium | WaafiPay `reference_id` required but not unique; retries re-charge |
| AUD-016 | Low | SDKs let `referenceId` be omitted; backend rejects with 400 |
| AUD-014 | Low | Stripe API shape and polling helpers differ between SDKs |

## Security notes

- Secrets: gateway API keys are stored encrypted and decrypted server-side (`payment_service.go` `decryptAPIKey`); `GET /v1/payment/gateway` documents "no secrets ever exposed" (`sdk_payment_routes.go:8,47`). Not re-tested live.
- WaafiPay sandbox/real distinction is gateway configuration; a browser key with `write` can initiate a real wallet prompt (purchase) or a reversal on a real transaction — the main reason for AUD-006.
- Webhooks: no implemented webhook route (JS SDK `src/payment/webhooks.ts` explains the omission).

## Recommendation (summary)

0.5.3 SDK patch for AUD-001/AUD-016; backend design change (owner approval, separate task) for AUD-006 and AUD-007: server-only payment scope for mutations, and idempotent purchase keyed by `(project_id, operation, reference_id)` or an `Idempotency-Key`. Details in [PROPOSED_IMPLEMENTATION_PLAN](PROPOSED_IMPLEMENTATION_PLAN.md).
