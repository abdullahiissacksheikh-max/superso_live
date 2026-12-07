# Payments service

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Overview
WaafiPay (purchase, preauthorize, commit, refund, reversal) and Stripe (intents, customers, checkout, refunds).

## Architecture
Two modules with separate routes and tables; payment client in `payment/client`.
Source: [backend/internal/modules/payment](../../backend/internal/modules/payment), [backend/internal/modules/stripe](../../backend/internal/modules/stripe).

## API contract
SDK `/v1/payment/*`, `/v1/stripe/*`; dashboard counterparts. References: [WaafiPay](../payment-gateways/waafipay.md), [Stripe](../payment-gateways/stripe.md). Incoming webhook processing and settlement are not asserted.
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>10 registrations in <code>backend/internal/modules/payment/routes/payment_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/api/v1/projects/:projectId/payment/gateway` | 38 |
| GET | `/api/v1/projects/:projectId/payment/gateway` | 39 |
| GET | `/api/v1/projects/:projectId/payment/gateways` | 40 |
| PATCH | `/api/v1/projects/:projectId/payment/gateway/status` | 41 |
| GET | `/api/v1/projects/:projectId/payment/gateway/health` | 42 |
| DELETE | `/api/v1/projects/:projectId/payment/gateway` | 43 |
| GET | `/api/v1/projects/:projectId/payment/transactions` | 46 |
| GET | `/api/v1/projects/:projectId/payment/transactions/:transactionId` | 47 |
| GET | `/api/v1/projects/:projectId/payment/logs` | 50 |
| GET | `/api/v1/projects/:projectId/payment/analytics` | 51 |

</details>

Source: [backend/internal/modules/payment/routes/payment_routes.go](../../backend/internal/modules/payment/routes/payment_routes.go)

<details><summary>10 registrations in <code>backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/v1/payment/gateway` | 48 |
| POST | `/v1/payment/purchase` | 51 |
| POST | `/v1/payment/reversal` | 52 |
| POST | `/v1/payment/refund` | 53 |
| POST | `/v1/payment/preauthorize` | 54 |
| POST | `/v1/payment/commit` | 55 |
| POST | `/v1/payment/cancel` | 56 |
| POST | `/v1/payment/hpp/purchase` | 59 |
| GET | `/v1/payment/transaction/:id` | 62 |
| GET | `/v1/payment/status` | 63 |

</details>

Source: [backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go](../../backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go)

<details><summary>13 registrations in <code>backend/internal/modules/stripe/routes/admin_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/api/v1/projects/:projectId/stripe/gateway` | 44 |
| GET | `/api/v1/projects/:projectId/stripe/gateway` | 45 |
| PATCH | `/api/v1/projects/:projectId/stripe/gateway/status` | 46 |
| GET | `/api/v1/projects/:projectId/stripe/gateway/health` | 47 |
| GET | `/api/v1/projects/:projectId/stripe/payment-intents` | 50 |
| GET | `/api/v1/projects/:projectId/stripe/payment-intents/:piId` | 51 |
| GET | `/api/v1/projects/:projectId/stripe/customers` | 54 |
| GET | `/api/v1/projects/:projectId/stripe/customers/:customerId` | 55 |
| GET | `/api/v1/projects/:projectId/stripe/setup-intents` | 58 |
| GET | `/api/v1/projects/:projectId/stripe/setup-intents/:siId` | 59 |
| GET | `/api/v1/projects/:projectId/stripe/checkout-sessions` | 62 |
| GET | `/api/v1/projects/:projectId/stripe/checkout-sessions/:csId` | 63 |
| GET | `/api/v1/projects/:projectId/stripe/refunds` | 66 |

</details>

Source: [backend/internal/modules/stripe/routes/admin_routes.go](../../backend/internal/modules/stripe/routes/admin_routes.go)

<details><summary>9 registrations in <code>backend/internal/modules/stripe/sdk/routes/sdk_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/v1/stripe/payment-intents` | 45 |
| GET | `/v1/stripe/payment-intents/:piId` | 46 |
| POST | `/v1/stripe/payment-intents/:piId/capture` | 47 |
| POST | `/v1/stripe/payment-intents/:piId/cancel` | 48 |
| POST | `/v1/stripe/customers` | 51 |
| GET | `/v1/stripe/customers/:customerId` | 52 |
| POST | `/v1/stripe/setup-intents` | 55 |
| POST | `/v1/stripe/checkout-sessions` | 58 |
| POST | `/v1/stripe/refund` | 61 |

</details>

Source: [backend/internal/modules/stripe/sdk/routes/sdk_routes.go](../../backend/internal/modules/stripe/sdk/routes/sdk_routes.go)

## Data model
`payment_*`, `stripe_*` tables.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `payment_gateways` | yes | projects |
| `payment_logs` | yes | projects |
| `payment_transactions` | yes | payment_gateways, projects |
| `payment_webhook_logs` | yes | projects |
| `payment_webhook_registrations` | yes | payment_gateways, projects |
| `stripe_checkout_sessions` | yes | projects |
| `stripe_customers` | yes | projects |
| `stripe_gateways` | yes | projects |
| `stripe_payment_intents` | yes | projects |
| `stripe_refunds` | yes | projects |
| `stripe_setup_intents` | yes | projects |
| `stripe_webhook_events` | yes | projects |

## Security
Gateway credentials are encrypted with a key derived from `JWT_SECRET`, so rotating it affects stored credentials. Sandbox keys only outside production; never charge real money in tests.

## SDK integration
JS: [supersosdk/src/payment](../../supersosdk/src/payment). Flutter: [superso_flutter_sdk/lib/src/payment](../../superso_flutter_sdk/lib/src/payment). Existing reference: [docs/payment-gateways/stripe.md](../../docs/payment-gateways/stripe.md). Wire parity (0.5.1 inventory): [docs/internal/SDK_ROUTE_COMPATIBILITY.md](../../docs/internal/SDK_ROUTE_COMPATIBILITY.md).

## Tests
**No Go tests found** in either module. SDK module tests only. This is a high-risk gap.

Risk acceptance: idempotency, amount/currency validation, cross-project denial, refund limits, sandbox end to end.
Historical results and gate rules: [testing](../engineering/testing.md).

## Change history
See `git log -- backend/internal/modules/payment backend/internal/modules/stripe`. No per-service release history is recorded.
