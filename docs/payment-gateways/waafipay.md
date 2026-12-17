# WaafiPay Enterprise Gateway

## Overview

Superso Core integrates WaafiPay as a payment gateway. External applications **never** call WaafiPay directly — the Superso backend is the sole intermediary. Credentials are encrypted at rest using AES-256-GCM and are never exposed in API responses.

WaafiPay handles EVC Plus, ZAAD, eDahab, and Sahal internally. From Superso's perspective, there is one gateway: WaafiPay.

---

## Architecture

```
External App  →  Superso SDK API (API key auth)  →  Superso Backend  →  WaafiPay /asm
```

- **Module**: `backend/internal/modules/payment/`
- **Client**: `client/waafipay_client.go` — thread-safe HTTP client, 30 s timeout
- **Encryption**: `pkg/crypto` (AES-256-GCM, key derived from `JWT_SECRET`)
- **All operations** are scoped to `project_id`

---

## Environments

| Environment | API URL | HPP URL |
|---|---|---|
| `sandbox` | `https://sandbox.waafipay.com/asm` | WaafiPay sandbox |
| `production` | `https://api.waafipay.net/asm` | WaafiPay production |

Override the API URL per-gateway via the `api_url` field (leave blank to use the default).

---

## Credentials

### Direct API
| Field | Description |
|---|---|
| `merchant_uid` | WaafiPay merchant UID (e.g. `M0910291`) |
| `api_user_id` | API user ID (e.g. `1000216`) |
| `api_key` | API secret key — encrypted at rest, never returned |
| `api_url` | Optional — override the default API endpoint. Leave blank to use the environment default. |

### HPP (Hosted Payment Page)
| Field | Description |
|---|---|
| `store_id` | HPP store ID (e.g. `5002`) |
| `hpp_key` | HPP secret key — encrypted at rest, never returned |

When updating credentials, send an empty string for `api_key` / `hpp_key` to preserve the existing encrypted value. An omitted, `null` or blank `store_id` also keeps the stored value.

**Dashboard (PLAT-01, 2026-12-07):** the Payment Gateways page configures the Direct API only: Merchant UID, API User ID, API Key, API URL and Environment. HPP fields are no longer shown. The Direct API does not need HPP credentials. HPP credentials, the `/v1/payment/hpp/purchase` and `/v1/payment/refund` routes and the SDK `payment.hpp.*` methods are unchanged; existing stored HPP values are preserved, and HPP can still be configured through this Admin API.

---

## Admin API

All admin routes require a **JWT** (`Authorization: Bearer <token>`) and are scoped to a project.

Base path: `/api/v1/projects/:projectId/payment`

### Gateway

| Method | Path | Description |
|---|---|---|
| `POST` | `/gateway` | Create or update gateway config |
| `GET` | `/gateway` | Get current gateway config (keys omitted) |
| `PATCH` | `/gateway/status` | Enable / disable gateway |
| `GET` | `/gateway/health` | Run connectivity health check |
| `DELETE` | `/gateway` | Remove gateway config |

#### Save gateway — request body
```json
{
  "merchant_uid": "M0910291",
  "api_user_id": "1000216",
  "api_key": "your-api-key",
  "api_url": "",
  "store_id": "5002",
  "hpp_key": "your-hpp-key",
  "environment": "sandbox",
  "currency": "USD"
}
```

`currency` (ISO 4217, e.g. `"USD"`, `"SOS"`) is the merchant's default currency for this gateway. Optional — when omitted or blank, the backend falls back to `"USD"` at request time. This is also the currency used whenever a `purchase`/`preauthorize`/`hpp.purchase` SDK request omits its own `currency` field (see "SDK API" below).

#### Gateway response shape
```json
{
  "id": "uuid",
  "project_id": "uuid",
  "provider": "waafipay",
  "merchant_uid": "M0910291",
  "api_user_id": "1000216",
  "api_url": "",
  "store_id": "5002",
  "environment": "sandbox",
  "currency": "USD",
  "status": "active",
  "health_status": "healthy",
  "health_message": "",
  "health_checked_at": "2026-01-01T00:00:00Z",
  "created_at": "...",
  "updated_at": "..."
}
```

### Transactions

| Method | Path | Description |
|---|---|---|
| `GET` | `/transactions` | List transactions (paginated) |
| `GET` | `/transactions/:transactionId` | Get single transaction |

Query params: `operation`, `status`, `limit` (default 20, max 200), `offset`.

### Webhooks

The current Go API does not register WaafiPay webhook management or event-log routes. Use the transaction endpoints above to check payment status.

### Logs & Analytics

| Method | Path | Description |
|---|---|---|
| `GET` | `/logs` | Paginated outbound API audit log |
| `GET` | `/analytics` | Aggregated payment metrics |

---

## SDK API

External applications authenticate with an **API key** (`X-API-Key` header). Scope: `read` or `write`.

Base path: `/v1/payment`

### Operations

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/gateway` | read | **Active gateway config for external SDKs (no secrets)** |
| `POST` | `/purchase` | write | Direct mobile money charge |
| `POST` | `/reversal` | write | Reverse a transaction |
| `POST` | `/preauthorize` | write | Preauthorize (hold funds) |
| `POST` | `/commit` | write | Commit a preauthorized transaction |
| `POST` | `/cancel` | write | Cancel a preauthorized transaction |
| `POST` | `/hpp/purchase` | write | Initiate HPP (Hosted Payment Page) purchase |
| `POST` | `/refund` | write | Full or partial refund of a completed transaction (exposed by SDKs as `payment.hpp.refund()`; the registered path is `/v1/payment/refund`, **not** `/v1/payment/hpp/refund`) |
| `GET` | `/transaction/:id` | read | Read Core’s recorded transaction by its internal UUID |
| `GET` | `/status` | read | Provider enquiry through HPP credentials (`?reference_id=` or `?transaction_id=`) |

`currency` is optional on `purchase`, `preauthorize`, and `hpp/purchase`. When omitted, the backend resolves it automatically: the gateway's configured `currency` (see "Save gateway — request body" above), falling back to `"USD"` if the merchant hasn't set one. Only pass `currency` to override that resolution for a specific request.

### GET /v1/payment/gateway — Enterprise Multi-Gateway Endpoint

External applications **must** call this endpoint to retrieve gateway configuration. Never hardcode publishable keys or gateway settings in the application — all configuration is managed through the Admin Dashboard and read from the database at request time.

**Authentication:** `X-API-Key` (read scope)

**Query parameter:** `?gateway=<name>` — tells the backend which gateway table to query.

Multiple gateways can be active simultaneously for the same project. The external SDK selects the gateway it intends to use; the backend returns only that gateway's configuration without affecting any other gateway.

---

#### WaafiPay request

```bash
curl -H "X-API-Key: YOUR_API_KEY" \
  "https://api.superso.live/v1/payment/gateway?gateway=waafipay"
```

Response — WaafiPay active:

```json
{
  "success": true,
  "message": "Gateway configuration",
  "data": {
    "active": true,
    "gateway": "waafipay",
    "environment": "production"
  }
}
```

Response — WaafiPay inactive:

```json
{
  "success": true,
  "message": "Gateway configuration",
  "data": {
    "active": false,
    "gateway": "waafipay",
    "environment": "production"
  }
}
```

Response — WaafiPay not configured (404):

```json
{
  "success": false,
  "error": {
    "code": "ERROR",
    "message": "WaafiPay gateway is not configured for this project — save credentials in the dashboard first"
  }
}
```

---

#### Stripe request

```bash
curl -H "X-API-Key: YOUR_API_KEY" \
  "https://api.superso.live/v1/payment/gateway?gateway=stripe"
```

Response — Stripe active:

```json
{
  "success": true,
  "message": "Gateway configuration",
  "data": {
    "active": true,
    "gateway": "stripe",
    "environment": "sandbox",
    "publishable_key": "pk_test_xxxxxxxxx"
  }
}
```

---

#### Future gateways

The same endpoint supports any future gateway once implemented:

```bash
GET /v1/payment/gateway?gateway=paypal
GET /v1/payment/gateway?gateway=mpesa
GET /v1/payment/gateway?gateway=razorpay
```

Unsupported gateway names return 400:

```json
{
  "success": false,
  "error": {
    "code": "ERROR",
    "message": "unsupported gateway \"razorpay\" — valid values: 'stripe', 'waafipay'"
  }
}
```

---

#### Response fields

| Field | Type | Present for |
|---|---|---|
| `active` | bool | All gateways — whether the gateway is currently enabled |
| `gateway` | string | All gateways — `"waafipay"` or `"stripe"` |
| `environment` | string | All gateways — `"sandbox"` or `"production"` |
| `publishable_key` | string | **Stripe only** — safe to use client-side |

No API keys, HPP keys, restricted keys, or merchant credentials are ever included.

---

#### Enterprise architecture

```
Admin Dashboard
      ↓ (single source of truth)
Database (payment_gateways + stripe_gateways)
      ↓
GET /v1/payment/gateway?gateway=waafipay   ←── WaafiPay SDK
GET /v1/payment/gateway?gateway=stripe     ←── Stripe SDK / Flutter
```

Both gateways can be active simultaneously. Neither disables the other.

### Incoming Webhooks

Superso Core currently has no incoming WaafiPay webhook route. Applications can read the transaction recorded by Core through the official SDK. Live provider enquiry has separate credential requirements.

### Recovering an uncertain Direct Purchase

These behaviors have been verified on programmable-platform candidate `64e13361`. Keep the project's purchase reference and protected order linked throughout recovery.

| Observation | Application or operator action |
|---|---|
| Core returns an approved original purchase with matching transaction evidence | Confirm that the protected order, amount and currency match before granting its entitlement. |
| The request times out or Core returns pending, unknown or IN_PROGRESS | Keep the order unresolved. Preserve the reference and withhold fulfillment. A new reference for the same payment can prompt the customer a second time. |
| An authorized caller reads the local transaction | Treat the returned status as Core's last recorded outcome. Reading the record does not contact WaafiPay. |
| A Direct-only project needs fresh provider confirmation | Core's current live enquiry requires HPP credentials and cannot settle this case. Keep the charge reserved pending independently qualified provider evidence. |

The Direct Purchase request itself uses the merchant UID, API user ID and API key, with an optional endpoint override. Existing HPP integrations retain their status enquiry. The [provider dependency record](../../work/tasks/PROG-16.md) tracks the evidence required for Direct-only recovery.

---

## Purchase Request Example

`merchant_uid`/`api_user_id`/`api_key` are **not** request fields — they are gateway-level WaafiPay credentials configured once via the Admin Dashboard ("Save gateway", above), not sent on every purchase. Including them in a purchase request body has no effect (Go's JSON unmarshaling silently drops unknown fields).

```bash
curl -X POST https://api.superso.live/v1/payment/purchase \
  -H "X-API-Key: sk_live_..." \
  -H "Content-Type: application/json" \
  -d '{
    "amount": "10.00",
    "currency": "USD",
    "account_no": "252615000000",
    "invoice_id": "INV-2026-001",
    "reference_id": "INV-2026-001",
    "description": "Order payment"
  }'
```

Approved original purchase on the programmable-platform candidate (selected fields)

```json
{
  "success": true,
  "message": "Purchase request processed",
  "data": {
    "transaction_id": "<provider-transaction-id>",
    "reference_id": "INV-2026-001",
    "status": "approved",
    "amount": 10.00,
    "currency": "USD",
    "phone": "252615000000",
    "provider_response_code": "2001",
    "provider_error_code": "0",
    "http_status": 200
  }
}
```

`provider_response_code`/`provider_error_code` surface WaafiPay's own `responseCode`/`errorCode` verbatim, and `http_status` is the raw HTTP status of the WaafiPay call itself (WaafiPay normally returns `200` even for business-logic declines, so a non-200 value here usually indicates a transport/auth-level failure rather than an ordinary decline).

Response (declined — HTTP 402):
```json
{
  "success": false,
  "message": "transaction declined by WaafiPay: responseCode=5001 errorCode=E10101 message=\"The server encountered an error processing the request\"",
  "data": {
    "transaction_id": "<provider-transaction-id>",
    "status": "declined",
    "provider_response_code": "5001",
    "provider_error_code": "E10101",
    "http_status": 200
  }
}
```

---

## Database Tables

| Table | Purpose |
|---|---|
| `payment_gateways` | One row per project — WaafiPay credentials (encrypted) |
| `payment_transactions` | Every outbound transaction record |
| `payment_webhook_registrations` | Webhook registration schema reserved for a future route implementation |
| `payment_webhook_logs` | Webhook event log schema reserved for a future route implementation |
| `payment_logs` | Outbound API audit log (no credentials recorded) |

---

## Health Check

`GET /api/v1/projects/:projectId/payment/gateway/health`

Never sends a financial request. Since PLAT-01 the result distinguishes configuration, reachability and verified authentication:

| Situation | `health_status` | Meaning |
|---|---|---|
| Merchant UID / API User ID / API Key missing | `unhealthy` | Not configured |
| `api_url` not `https://api.waafipay.net/...` or `https://sandbox.waafipay.com/...` | `unhealthy` | Invalid API URL (never contacted) |
| HPP credentials stored, no Direct API credentials | `healthy` if `HPP_GETTRANINFO` for a dummy reference returns `2001`/`2006`; `unhealthy` on `5301` (credentials rejected), other codes, timeouts or connection failures | Credentials verified by WaafiPay |
| HPP and Direct API credentials stored | as above, but a successful lookup gives `unknown`: "HPP credentials verified… Direct API key is not verified" | The lookup proves the HPP key only |
| Direct API credentials only | `unknown` if an HTTPS GET (no credentials, no payload) reaches the endpoint; `unhealthy` if it times out, does not resolve or fails TLS/connection | Reachable, credentials **not verified**: WaafiPay documents no non-financial Direct API call ([API reference](https://docs.waafipay.com/api-introduction)); credentials are checked on the first payment |

Saving a configuration resets the stored health result to `unknown` (the previous result no longer applies). Results written by the pre-PLAT-01 check ("Connected successfully", which never contacted WaafiPay) are shown by the dashboard as "Not checked".

**SSRF and credential protection:** `api_url` is accepted only as `https` on the documented hosts `api.waafipay.net` or `sandbox.waafipay.com`, port 443, without user info, query or fragment (`400` otherwise; empty = environment default). Every payment operation re-checks the stored URL and refuses (`ErrInvalidAPIURL`, SDK `503`) a non-conforming legacy value instead of sending credentials to it. The client never follows redirects.

Result is persisted to `health_status` / `health_message` / `health_checked_at` on the gateway row.

---

## Error Codes

Confirmed against `backend/internal/modules/payment/errors/errors.go` (the complete sentinel list) and `handler/sdk_handler.go`'s `mapSDKErr` (the SDK's `X-API-Key` error mapping — Admin-JWT routes may map some of the same sentinels differently).

| HTTP | Sentinel | Meaning |
|---|---|---|
| 400 | `ErrMissingPhone` / `ErrMissingAmount` / `ErrInvalidAmount` / `ErrMissingReference` / `ErrMissingTransaction` | Request failed validation |
| 400 | `ErrInvalidCurrency` | `currency`, if supplied, is not a valid 3-letter ISO 4217 code |
| 401 | — | JWT / API key invalid or missing |
| 402 | `ErrWaafiDeclined` / `ErrWaafiTimeout` / `ErrWaafiCancelled` | Transaction declined, timed out, or cancelled by the customer — response body includes `provider_response_code`/`provider_error_code`/`http_status` (see "Purchase Request Example" below) |
| 404 | `ErrGatewayNotFound` / `ErrTransactionNotFound` | Resource not found |
| 503 | `ErrGatewayNotActive` / `ErrCredentialsNotSet` / `ErrHPPCredentialsNotSet` | Gateway is not active, or is missing API/HPP credentials |
| 500 | — | Internal server error (unmapped error) |
| 502 | `ErrWaafiAPIError` | WaafiPay itself failed or was unreachable |

`ErrInvalidEnvironment` (`environment` must be `sandbox`/`production`) and `ErrInvalidGateway` (unsupported gateway type) are Admin-Dashboard-only validation errors, raised by "Save gateway" — never returned by any `X-API-Key` SDK route.
