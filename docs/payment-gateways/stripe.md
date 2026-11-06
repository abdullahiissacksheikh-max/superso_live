# Stripe Enterprise Gateway — Complete Integration Reference

**API Version:** `2026-04-22.dahlia`  
**Go SDK:** `github.com/stripe/stripe-go/v85`  
**Flutter SDK:** `flutter_stripe ^11.1.0`  
**Status:** Production-Ready  

---

## Table of Contents

1. [Overview](#1-overview)
2. [Architecture](#2-architecture)
3. [Credentials & Setup](#3-credentials--setup)
4. [Environment Variables](#4-environment-variables)
5. [Flutter Integration](#5-flutter-integration)
6. [Backend Flow](#6-backend-flow)
7. [PaymentIntent Lifecycle](#7-paymentintent-lifecycle)
8. [Payment Sheet Flow](#8-payment-sheet-flow)
9. [Checkout Session Flow](#9-checkout-session-flow)
10. [Refund Flow](#10-refund-flow)
11. [Payment Confirmation — Polling](#11-payment-confirmation--polling)
12. [Payment Status Mapping](#12-payment-status-mapping)
13. [Database Schema](#13-database-schema)
14. [Complete API Reference](#14-complete-api-reference)
15. [SDK Endpoints (Flutter/Mobile)](#15-sdk-endpoints-fluttermobile)
16. [Admin Endpoints (Dashboard)](#16-admin-endpoints-dashboard)
17. [Analytics Mapping](#17-analytics-mapping)
18. [Security](#18-security)
19. [Testing](#19-testing)
20. [Production Deployment](#20-production-deployment)
21. [Troubleshooting](#21-troubleshooting)
22. [Best Practices](#22-best-practices)
23. [Complete Sequence Diagrams](#23-complete-sequence-diagrams)
24. [Production Go-Live Checklist](#24-production-go-live-checklist)

---

## 1. Overview

Stripe is the second payment gateway supported by Superso Core, operating alongside WaafiPay. While WaafiPay handles East African mobile-money rails (EVC, ZAAD, eDahab, Sahal), Stripe covers:

- **Global card payments** — Visa, Mastercard, Amex, Discover, JCB, Diners, UnionPay
- **Digital wallets** — Apple Pay, Google Pay, Link
- **Bank debits** — ACH (US), SEPA (EU), BACS (UK)
- **Buy-now-pay-later** — Klarna, Afterpay, Affirm
- **Checkout Sessions** — hosted payment pages with automatic tax, shipping, discounts
- **Subscriptions** — recurring billing with trials, metered usage, invoices
- **Saved cards** — SetupIntent-based card vaulting for future charges

### Key Design Principles

1. **Flutter never calls Stripe directly.** All Stripe API calls originate from the Go backend using a Restricted API Key. Flutter only receives a `client_secret` or `url` to complete the payment client-side.
2. **Status is polling-based.** After `presentPaymentSheet()` completes, the external SDK polls `GET /v1/stripe/payment-intents/:piId`. The backend queries Stripe live on every call and syncs the database before responding — the SDK always receives the current Stripe status.
3. **No global `stripe.Key`.** The Go SDK uses `stripe.NewClient(rak)` per request, never the deprecated package-level global.
4. **Credentials are encrypted at rest.** The Restricted API Key is AES-256-GCM encrypted before storage. The Publishable Key is stored plaintext (safe for client-side use).

---

## 2. Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Flutter / Mobile App                     │
│                                                             │
│  flutter_stripe SDK                                         │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Payment Sheet  │  Apple Pay  │  Google Pay          │   │
│  │  SetupIntent    │  Checkout   │  Saved Cards         │   │
│  └──────────────────────────────────────────────────────┘   │
│                         │                                   │
│              POST /v1/stripe/payment-intents                 │
│              ← { client_secret }                            │
│                         │                                   │
│   presentPaymentSheet() confirms payment client-side        │
│              GET /v1/stripe/payment-intents/:piId (poll)    │
│              ← { status: "succeeded" }                      │
└─────────────────────────────────────────────────────────────┘
                          │
                          ▼ HTTPS + X-API-Key
┌─────────────────────────────────────────────────────────────┐
│                 Superso Core Go Backend                     │
│                                                             │
│  ┌────────────────────────────────────────────────────┐     │
│  │                 Stripe Adapter                      │     │
│  │  stripe.NewClient(decryptedRAK)                    │     │
│  │  sc.V1PaymentIntents.Create(ctx, params)           │     │
│  │  sc.V1PaymentIntents.Get(ctx, piID, nil) ← poll   │     │
│  │  sc.V1Customers.Create(ctx, params)                │     │
│  │  sc.V1Refunds.Create(ctx, params)                  │     │
│  │  sc.V1CheckoutSessions.Create(ctx, params)         │     │
│  │  sc.V1SetupIntents.Create(ctx, params)             │     │
│  └────────────────────────────────────────────────────┘     │
│                          │                                   │
│  PostgreSQL (Neon)        │                                   │
│  stripe_gateways          │                                   │
│  stripe_payment_intents   │                                   │
│  stripe_customers         │                                   │
│  stripe_refunds           │                                   │
│  stripe_checkout_sessions │                                   │
│  stripe_setup_intents     │                                   │
└─────────────────────────────────────────────────────────────┘
                          │
                          ▼ rk_live_ / rk_test_
┌─────────────────────────────────────────────────────────────┐
│                      Stripe API                             │
│            api.stripe.com  (2026-04-22.dahlia)              │
└─────────────────────────────────────────────────────────────┘
```

### Module Structure

```
backend/internal/modules/stripe/
├── client/
│   └── client.go          — stripe-go/v85 wrapper (NewClient, Create/Get PaymentIntent, etc.)
├── dto/
│   └── dto.go             — request/response types for every operation
├── errors/
│   └── errors.go          — sentinel errors (ErrGatewayNotFound, ErrStripeCardDeclined, etc.)
├── handler/
│   ├── admin_handler.go   — admin dashboard handlers (JWT protected)
│   └── sdk_handler.go     — external SDK handlers (API key)
├── migrations/
│   └── migrations.go      — SQL migration scripts
├── model/
│   └── models.go          — Go structs for all DB tables
├── repository/
│   └── repository.go      — PostgreSQL CRUD for all Stripe entities
├── routes/
│   └── admin_routes.go    — /api/v1/projects/:projectId/stripe/* (JWT)
├── sdk/
│   └── routes/
│       └── sdk_routes.go  — /v1/stripe/* (API key)
└── service/
    └── service.go         — business logic, encryption/decryption, Stripe API calls
```

---

## 3. Credentials & Setup

### What You Need

| Credential | Format | Where Used | Stored |
|---|---|---|---|
| Publishable Key | `pk_test_...` / `pk_live_...` | Flutter only | DB plaintext |
| Restricted API Key | `rk_test_...` / `rk_live_...` | Go backend only | DB encrypted |
| Merchant Identifier | `merchant.com.yourapp` | Apple Pay (Xcode) | Flutter app config |

### Creating a Restricted API Key

Stripe recommends Restricted API Keys (RAK) over Secret Keys for all server-side operations. A RAK limits the blast radius of a key leak.

1. Dashboard → Developers → API Keys → **Create restricted key**
2. Set permissions:
   - **Payment Intents:** Write
   - **Customers:** Write
   - **Refunds:** Write
   - **SetupIntents:** Write
   - **Checkout Sessions:** Write
   - **PaymentMethods:** Read
3. Name it `superso-backend-{environment}`
4. Copy the key — shown only once

### Saving Credentials to Superso

```bash
curl -X POST https://api.superso.live/api/v1/projects/{projectId}/stripe/gateway \
  -H "Authorization: Bearer {adminJwt}" \
  -H "Content-Type: application/json" \
  -d '{
    "restricted_key": "rk_live_...",
    "publishable_key": "pk_live_...",
    "environment": "production"
  }'
```

The backend encrypts `restricted_key` with AES-256-GCM before storing it. `publishable_key` is stored plaintext and returned in `GET /v1/payment/gateway?gateway=stripe` responses.

---

## 4. Environment Variables

Stripe credentials are stored in the database (encrypted), not in environment variables. The only Stripe-related configuration outside the DB is the Flutter build-time publishable key.

### Flutter Build Configuration

**Never hardcode the publishable key.** Always fetch it from the backend at runtime via `GET /v1/payment/gateway?gateway=stripe`. See §5.2.

### Go Backend

No Stripe-specific environment variables are required. The backend decrypts credentials from the database using the `JWT_SECRET` as the AES-256 key derivation seed.

```env
# Existing required env vars (no Stripe additions needed)
DATABASE_URL=postgresql://...
JWT_SECRET=your-32-char-minimum-secret
PORT=8080
APP_ENV=production
```

---

## 5. Flutter Integration

### 5.1 Installation

```yaml
# pubspec.yaml
dependencies:
  flutter_stripe: ^11.1.0
  http: ^1.2.0
```

### 5.2 Initialization

External applications **must never hardcode** the Stripe publishable key. Use `GET /v1/payment/gateway?gateway=stripe` to fetch the key from the database at runtime. The Admin Dashboard is the single source of truth — any credential rotation in the dashboard is reflected immediately without a client release.

**Enterprise multi-gateway architecture:** multiple gateways can be active simultaneously for the same project. The external SDK explicitly requests the gateway it intends to use via the `?gateway=` parameter; the backend returns only that gateway's configuration.

```bash
# Fetch Stripe configuration
curl -H "X-API-Key: YOUR_API_KEY" \
  "https://api.superso.live/v1/payment/gateway?gateway=stripe"
```

Response:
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

**Endpoint reference**

| Field | Value |
|---|---|
| Method | `GET` |
| Route | `/v1/payment/gateway` |
| Authentication | `X-API-Key` (read scope) |
| Query param | `?gateway=stripe` |
| Purpose | Returns the Stripe gateway configuration for external SDKs |

**Response fields**

| Field | Type | Description |
|---|---|---|
| `active` | bool | Whether the gateway is currently enabled |
| `gateway` | string | Always `"stripe"` when `?gateway=stripe` is used |
| `environment` | string | `"sandbox"` or `"production"` |
| `publishable_key` | string | Safe to use client-side — never contains the restricted key |

**Error responses**

| HTTP | Condition |
|---|---|
| 400 | Unknown `?gateway=` value |
| 401 | Missing or invalid API key |
| 404 | Stripe gateway not configured in the dashboard |

**Flutter implementation**

```dart
// lib/services/gateway_service.dart
import 'dart:convert';
import 'package:http/http.dart' as http;

/// Fetches Stripe gateway configuration from the Superso backend.
/// The publishable key is read from the database — never hardcoded.
Future<Map<String, dynamic>> fetchStripeConfig({
  required String baseUrl,
  required String apiKey,
}) async {
  final res = await http.get(
    Uri.parse('$baseUrl/v1/payment/gateway?gateway=stripe'),
    headers: {'X-API-Key': apiKey},
  );
  if (res.statusCode == 404) {
    throw Exception('Stripe is not configured for this project');
  }
  if (res.statusCode != 200) {
    throw Exception('Failed to load Stripe config: ${res.statusCode}');
  }
  final body = jsonDecode(res.body) as Map<String, dynamic>;
  return body['data'] as Map<String, dynamic>;
}
```

```dart
// main.dart
import 'package:flutter_stripe/flutter_stripe.dart';
import 'services/gateway_service.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  // Always fetch the publishable key from the backend.
  // Rotating keys in the dashboard takes effect immediately — no client update needed.
  final stripeConfig = await fetchStripeConfig(
    baseUrl: const String.fromEnvironment('API_BASE_URL'),
    apiKey: const String.fromEnvironment('API_KEY'),
  );

  if (stripeConfig['active'] == true) {
    Stripe.publishableKey = stripeConfig['publishable_key'] as String;

    // Required for Apple Pay — must match your Apple Developer Merchant ID.
    Stripe.merchantIdentifier = 'merchant.com.yourapp';

    await Stripe.instance.applySettings();
  }

  runApp(const MyApp());
}
```

### 5.3 Payment Sheet Flow (Cards, Apple Pay, Google Pay)

This is the primary checkout flow. The backend creates the PaymentIntent; Flutter presents the sheet.

```dart
import 'package:flutter_stripe/flutter_stripe.dart';
import 'package:http/http.dart' as http;
import 'dart:convert';

class StripeService {
  final String _baseUrl;
  final String _apiKey;

  StripeService({required String baseUrl, required String apiKey})
      : _baseUrl = baseUrl,
        _apiKey = apiKey;

  /// Step 1: Call your backend to create a PaymentIntent.
  /// The backend calls Stripe and returns client_secret + stripe_pi_id.
  Future<Map<String, dynamic>> _createPaymentIntent({
    required int amountMinor,
    required String currency,
    required String orderId,
    String? stripeCustomerId,
  }) async {
    final res = await http.post(
      Uri.parse('$_baseUrl/v1/stripe/payment-intents'),
      headers: {
        'Content-Type': 'application/json',
        'x-api-key': _apiKey,
      },
      body: jsonEncode({
        'amount_minor': amountMinor,
        'currency': currency,
        'order_id': orderId,
        if (stripeCustomerId != null) 'customer_id': stripeCustomerId,
      }),
    );

    if (res.statusCode != 201) {
      final err = jsonDecode(res.body);
      throw Exception(err['message'] ?? 'Failed to create payment intent');
    }

    final body = jsonDecode(res.body);
    return body['data'] as Map<String, dynamic>;
  }

  /// Full checkout flow: create PI → init sheet → present sheet → poll status.
  Future<String> checkout({
    required int amountMinor,
    required String currency,
    required String orderId,
    String? stripeCustomerId,
    String merchantDisplayName = 'Your Store',
  }) async {
    // 1. Create PaymentIntent server-side — get client_secret + stripe_pi_id.
    final piData = await _createPaymentIntent(
      amountMinor: amountMinor,
      currency: currency,
      orderId: orderId,
      stripeCustomerId: stripeCustomerId,
    );
    final clientSecret = piData['client_secret'] as String;
    final stripePiId = piData['stripe_pi_id'] as String;

    // 2. Initialize the Payment Sheet.
    await Stripe.instance.initPaymentSheet(
      paymentSheetParameters: SetupPaymentSheetParameters(
        paymentIntentClientSecret: clientSecret,
        merchantDisplayName: merchantDisplayName,
        applePay: const PaymentSheetApplePay(
          merchantCountryCode: 'US',
        ),
        googlePay: const PaymentSheetGooglePay(
          merchantCountryCode: 'US',
          testEnv: false,
        ),
        style: ThemeMode.system,
      ),
    );

    // 3. Present the Payment Sheet to the user.
    try {
      await Stripe.instance.presentPaymentSheet();
      // presentPaymentSheet() returned without exception — payment method was submitted.
      // Return the Stripe PI ID so the caller can poll for the final status.
      return stripePiId;
    } on StripeException catch (e) {
      if (e.error.code == FailureCode.Canceled) {
        throw Exception('canceled');
      }
      throw Exception(e.error.localizedMessage ?? 'Payment failed');
    }
  }
}
```

### 5.4 Apple Pay

Apple Pay is automatically included in the Payment Sheet when `applePay` is configured. For a standalone Apple Pay button:

```dart
import 'package:flutter_stripe/flutter_stripe.dart';

class ApplePayButton extends StatelessWidget {
  final String orderId;
  final int amountMinor;
  final String currency;
  final StripeService stripeService;

  const ApplePayButton({
    required this.orderId,
    required this.amountMinor,
    required this.currency,
    required this.stripeService,
    super.key,
  });

  @override
  Widget build(BuildContext context) {
    return PlatformPayButton(
      onPressed: () async {
        final piData = await stripeService._createPaymentIntent(
          amountMinor: amountMinor,
          currency: currency,
          orderId: orderId,
        );
        await Stripe.instance.confirmPlatformPayPaymentIntent(
          clientSecret: piData['client_secret'] as String,
          confirmParams: PlatformPayConfirmParams.applePay(
            applePay: ApplePayParams(
              cartItems: [
                ApplePayCartSummaryItem.immediate(
                  label: 'Order $orderId',
                  amount: (amountMinor / 100).toStringAsFixed(2),
                ),
              ],
              merchantCountryCode: 'US',
              currencyCode: currency.toUpperCase(),
            ),
          ),
        );
      },
      type: PlatformButtonType.pay,
    );
  }
}
```

**Apple Pay Requirements (outside Dart code):**
- Apple Developer account with Merchant ID registered
- `Stripe.merchantIdentifier` set to exactly that Merchant ID
- Apple Pay capability enabled in Xcode → your target → Signing & Capabilities
- Domain verification completed in Stripe Dashboard (for web; not required for iOS apps)

### 5.5 Google Pay

Google Pay is automatically included in the Payment Sheet when `googlePay` is configured. For a standalone button:

```dart
import 'package:flutter_stripe/flutter_stripe.dart';

class GooglePayButton extends StatelessWidget {
  final String orderId;
  final int amountMinor;
  final String currency;
  final StripeService stripeService;

  const GooglePayButton({
    required this.orderId,
    required this.amountMinor,
    required this.currency,
    required this.stripeService,
    super.key,
  });

  @override
  Widget build(BuildContext context) {
    return PlatformPayButton(
      onPressed: () async {
        final piData = await stripeService._createPaymentIntent(
          amountMinor: amountMinor,
          currency: currency,
          orderId: orderId,
        );
        await Stripe.instance.confirmPlatformPayPaymentIntent(
          clientSecret: piData['client_secret'] as String,
          confirmParams: PlatformPayConfirmParams.googlePay(
            googlePay: GooglePayParams(
              merchantCountryCode: 'US',
              currencyCode: currency.toUpperCase(),
              testEnv: false,
            ),
          ),
        );
      },
      type: PlatformButtonType.pay,
    );
  }
}
```

**Google Pay Requirements (outside Dart code):**
- `com.google.android.gms.wallet` metadata in `AndroidManifest.xml`:
  ```xml
  <meta-data
    android:name="com.google.android.gms.wallet.api.enabled"
    android:value="true" />
  ```
- Production requires Google Pay API production access approval (apply at pay.google.com/business/console)
- Test on real Android device — emulators do not support Google Pay

### 5.6 Saved Cards (SetupIntent + Customer)

To save a card without charging (e.g., on signup), use SetupIntent:

```dart
class SavedCardsService {
  final String _baseUrl;
  final String _apiKey;

  SavedCardsService({required String baseUrl, required String apiKey})
      : _baseUrl = baseUrl,
        _apiKey = apiKey;

  /// Create a Stripe Customer and save a payment method without charging.
  Future<void> addPaymentMethod({
    required String email,
    required String name,
    String? internalUserId,
  }) async {
    // Step 1: Create a Stripe Customer (or reuse existing).
    final custRes = await http.post(
      Uri.parse('$_baseUrl/v1/stripe/customers'),
      headers: {
        'Content-Type': 'application/json',
        'x-api-key': _apiKey,
      },
      body: jsonEncode({
        'email': email,
        'name': name,
        if (internalUserId != null) 'internal_user_id': internalUserId,
      }),
    );
    final custBody = jsonDecode(custRes.body);
    final stripeCustomerId = custBody['data']['stripe_customer_id'] as String;

    // Step 2: Create a SetupIntent for saving a card.
    final siRes = await http.post(
      Uri.parse('$_baseUrl/v1/stripe/setup-intents'),
      headers: {
        'Content-Type': 'application/json',
        'x-api-key': _apiKey,
      },
      body: jsonEncode({
        'stripe_customer_id': stripeCustomerId,
        'usage': 'off_session',
      }),
    );
    final siBody = jsonDecode(siRes.body);
    final setupIntentClientSecret = siBody['data']['client_secret'] as String;

    // Step 3: Present the Payment Sheet in SetupIntent mode.
    await Stripe.instance.initPaymentSheet(
      paymentSheetParameters: SetupPaymentSheetParameters(
        setupIntentClientSecret: setupIntentClientSecret,
        merchantDisplayName: 'Your Store',
        customerId: stripeCustomerId,
      ),
    );

    try {
      await Stripe.instance.presentPaymentSheet();
    } on StripeException catch (e) {
      if (e.error.code == FailureCode.Canceled) return;
      throw Exception(e.error.localizedMessage ?? 'Failed to save card');
    }
  }
}
```

### 5.7 Checkout Session (Redirect to Stripe-Hosted Page)

```dart
import 'package:url_launcher/url_launcher.dart';

class CheckoutService {
  final String _baseUrl;
  final String _apiKey;

  CheckoutService({required String baseUrl, required String apiKey})
      : _baseUrl = baseUrl,
        _apiKey = apiKey;

  Future<void> startCheckout({
    required String priceId,
    required int quantity,
    required String successUrl,
    required String cancelUrl,
    String? stripeCustomerId,
  }) async {
    final res = await http.post(
      Uri.parse('$_baseUrl/v1/stripe/checkout-sessions'),
      headers: {
        'Content-Type': 'application/json',
        'x-api-key': _apiKey,
      },
      body: jsonEncode({
        'mode': 'payment',
        'line_items': [
          {'price_id': priceId, 'quantity': quantity},
        ],
        'success_url': successUrl,
        'cancel_url': cancelUrl,
        if (stripeCustomerId != null) 'customer_id': stripeCustomerId,
      }),
    );

    if (res.statusCode != 201) {
      throw Exception('Failed to create checkout session');
    }

    final body = jsonDecode(res.body);
    final checkoutUrl = body['data']['url'] as String;

    await launchUrl(Uri.parse(checkoutUrl), mode: LaunchMode.externalApplication);
  }
}
```

### 5.8 Error Handling

```dart
Future<void> safeCheckout(StripeService service, int amountMinor, String currency, String orderId) async {
  try {
    final stripePiId = await service.checkout(
      amountMinor: amountMinor,
      currency: currency,
      orderId: orderId,
    );
    // Poll for final status
    await waitForPaymentConfirmation(service, stripePiId, orderId);
  } on StripeException catch (e) {
    switch (e.error.code) {
      case FailureCode.Canceled:
        return; // User closed the sheet — no charge attempted
      case FailureCode.Failed:
        showErrorSnackbar(e.error.localizedMessage ?? 'Payment failed');
        break;
      case FailureCode.Timeout:
        showErrorSnackbar('Request timed out. Please try again.');
        break;
      default:
        showErrorSnackbar('An unexpected error occurred.');
    }
  } on Exception catch (e) {
    if (e.toString().contains('canceled')) return;
    showErrorSnackbar(e.toString());
  }
}
```

### 5.9 Polling Payment Status

After `presentPaymentSheet()` completes, poll the backend until the payment settles. The backend queries the Stripe API live on every poll call and syncs the database before responding — you always receive the authoritative Stripe status, never a stale cached value.

```dart
Future<Map<String, dynamic>> checkPaymentStatus(
  String apiKey,
  String baseUrl,
  String stripePIId,
) async {
  final res = await http.get(
    Uri.parse('$baseUrl/v1/stripe/payment-intents/$stripePIId'),
    headers: {'x-api-key': apiKey},
  );
  return jsonDecode(res.body)['data'] as Map<String, dynamic>;
}

/// Poll until succeeded/canceled or timeout (12 × 5s = 60s).
Future<void> waitForPaymentConfirmation(
  StripeService service,
  String stripePIId,
  String orderId,
) async {
  for (int i = 0; i < 12; i++) {
    await Future.delayed(const Duration(seconds: 5));
    final pi = await checkPaymentStatus(service._apiKey, service._baseUrl, stripePIId);
    final status = pi['status'] as String;
    switch (status) {
      case 'succeeded':
        showReceipt(orderId);
        return;
      case 'canceled':
        showPaymentFailed(orderId);
        return;
      case 'requires_payment_method':
        // Payment Sheet dismissed without completing — user may retry
        showPaymentFailed(orderId);
        return;
    }
    // processing / requires_action — keep polling
  }
  showOrderPending(orderId); // Timeout — still processing, check again later
}
```

---

## 6. Backend Flow

### PaymentIntent Creation Flow

```
Flutter App                   Superso Backend                  Stripe API
    │                               │                               │
    │  POST /v1/stripe/             │                               │
    │  payment-intents              │                               │
    │  { amount_minor, currency,    │                               │
    │    order_id }                 │                               │
    │ ──────────────────────────── ►│                               │
    │                               │  GetGateway(projectID)        │
    │                               │  DecryptRAK(encryptedKey)     │
    │                               │  stripe.NewClient(rak)        │
    │                               │                               │
    │                               │  V1PaymentIntents.Create()    │
    │                               │  AutomaticPaymentMethods=true │
    │                               │  IdempotencyKey="pi_create_   │
    │                               │    "+orderID                  │
    │                               │ ─────────────────────────── ► │
    │                               │                               │
    │                               │     { id, client_secret }     │
    │                               │ ◄ ─────────────────────────── │
    │                               │                               │
    │                               │  CreatePaymentIntent(DB)      │
    │                               │  persist pi_id, client_secret │
    │                               │  status=requires_payment_method│
    │                               │                               │
    │   { client_secret, pi_id }    │                               │
    │ ◄ ─────────────────────────── │                               │
    │                               │                               │
    │  initPaymentSheet(clientSecret│                               │
    │  presentPaymentSheet()        │                               │
    │                               │                               │
    │  ── user enters card ──────────────────────────────────────► │
    │                               │   Flutter SDK confirms PI     │
    │                               │   client-side (direct to      │
    │                               │   Stripe, no server call)     │
    │  ◄── { no exception = submitted }                             │
    │                               │                               │
    │  GET /v1/stripe/              │                               │
    │  payment-intents/:piId (poll) │                               │
    │ ──────────────────────────── ►│                               │
    │                               │  V1PaymentIntents.Get(piID)  │
    │                               │ ─────────────────────────── ► │
    │                               │  ◄─ { status: "succeeded" }   │
    │                               │  Update DB if status changed   │
    │ ◄ { status: "succeeded" } ─── │                               │
    │                               │                               │
    │  show receipt                 │                               │
```

---

## 7. PaymentIntent Lifecycle

A PaymentIntent moves through the following states:

```
                    ┌─────────────────────────────────────────┐
                    │         requires_payment_method          │
                    │   (created; no payment method yet)       │
                    └────────────────┬────────────────────────┘
                                     │ payment method attached
                                     ▼
                    ┌─────────────────────────────────────────┐
                    │         requires_confirmation            │
                    │  (payment method attached; not confirmed)│
                    └────────────────┬────────────────────────┘
                                     │ confirm() called
                                     ▼
                    ┌─────────────────────────────────────────┐
                    │           requires_action                │
                    │   (3DS challenge, bank redirect, etc.)  │
                    └────────────────┬────────────────────────┘
                                     │ customer completes action
                                     ▼
                    ┌─────────────────────────────────────────┐
                    │             processing                   │
                    │   (submitted to bank; awaiting result)   │
                    └────────────────┬────────────────────────┘
                           ┌─────────┴──────────┐
                           ▼                    ▼
               ┌──────────────────┐  ┌─────────────────────┐
               │    succeeded     │  │ payment_failed /     │
               │ (funds captured) │  │    canceled          │
               └──────────────────┘  └─────────────────────┘

Manual Capture variant:
  processing → requires_capture → capture() → succeeded
                                │
                                └─ cancel() → canceled
```

| Status | Description | Next Action |
|---|---|---|
| `requires_payment_method` | PaymentIntent created; waiting for card | Present Payment Sheet |
| `requires_confirmation` | Card attached; waiting for confirm | Auto-confirmed by Payment Sheet |
| `requires_action` | 3DS challenge or redirect needed | Payment Sheet handles automatically |
| `processing` | Submitted to card network | Poll until terminal status |
| `requires_capture` | Authorization hold placed (manual capture mode) | Call capture endpoint |
| `succeeded` | Payment complete; funds moving | Fulfill order |
| `canceled` | Payment voided | Create new PaymentIntent to retry |

**Database sync:** `GET /v1/stripe/payment-intents/:piId` calls the Stripe API on every request and updates the local database if the status has changed. The SDK always receives the current Stripe status.

---

## 8. Payment Sheet Flow

The Payment Sheet is the recommended UI for collecting payment. It handles:
- All payment methods enabled in your Stripe Dashboard
- 3D Secure / SCA challenges automatically
- Apple Pay and Google Pay (when configured)
- Saved cards for authenticated customers
- Localization into 40+ languages

### Sequence

```
1. Your app calls your backend:
   POST /v1/stripe/payment-intents
   { amount_minor: 1099, currency: "usd", order_id: "ORD-123" }
   
2. Backend creates PaymentIntent on Stripe with AutomaticPaymentMethods=true,
   persists to DB, returns:
   { client_secret: "pi_xxx_secret_yyy", stripe_pi_id: "pi_xxx" }

3. Flutter calls:
   Stripe.instance.initPaymentSheet(
     paymentSheetParameters: SetupPaymentSheetParameters(
       paymentIntentClientSecret: clientSecret,
       merchantDisplayName: 'Your Store',
       applePay: PaymentSheetApplePay(merchantCountryCode: 'US'),
       googlePay: PaymentSheetGooglePay(merchantCountryCode: 'US'),
     ),
   )

4. Flutter calls:
   Stripe.instance.presentPaymentSheet()
   — The sheet handles card entry, wallets, 3DS internally —
   — Flutter SDK confirms the PI directly with Stripe (no server call) —

5. presentPaymentSheet() returns (or throws StripeException):
   - No exception → payment method confirmed client-side; status is changing
   - FailureCode.Canceled → user dismissed, no charge attempted
   - FailureCode.Failed → card declined, network error, etc.

6. Poll GET /v1/stripe/payment-intents/{piId} every 5 seconds:
   - Backend calls Stripe API live on every request
   - Backend syncs DB if status changed
   - Returns authoritative status to your app

7. When status == "succeeded":
   - Show receipt / unlock product
   
8. When status == "canceled":
   - Show payment failed message
   - Create a new PaymentIntent to retry
```

---

## 9. Checkout Session Flow

For a fully-hosted Stripe checkout page (simpler than Payment Sheet, automatically handles taxes and coupons):

```
1. Flutter calls your backend:
   POST /v1/stripe/checkout-sessions
   {
     "mode": "payment",
     "line_items": [{ "price_id": "price_xxx", "quantity": 1 }],
     "success_url": "https://yourapp.com/success?session_id={CHECKOUT_SESSION_ID}",
     "cancel_url": "https://yourapp.com/cancel"
   }

2. Backend creates CheckoutSession on Stripe, persists to DB, returns:
   { url: "https://checkout.stripe.com/pay/cs_xxx..." }

3. Flutter opens URL in browser or WebView:
   launchUrl(Uri.parse(checkoutUrl), mode: LaunchMode.externalApplication)

4. Customer completes checkout on Stripe's hosted page.

5. Stripe redirects to success_url.
   ⚠️  Do NOT fulfill here — customer may close tab before redirect.

6. Poll GET /v1/stripe/checkout-sessions/:csId to confirm status = "complete".
```

---

## 10. Refund Flow

```
1. Admin or app calls:
   POST /v1/stripe/refund
   {
     "stripe_payment_intent_id": "pi_xxx",
     "amount_minor": 500,    // partial refund of $5.00; omit for full refund
     "reason": "customer_request",
     "order_id": "ORD-123"  // used as idempotency key
   }

2. Backend:
   - Validates request
   - Gets gateway, decrypts RAK
   - Calls sc.V1Refunds.Create() with IdempotencyKey="refund_"+orderID
   - Persists refund record
   - Returns RefundResponse

3. Refund is immediately reflected on the Stripe Dashboard.
```

### Refund vs. Cancel

| Operation | When | Cost | API |
|---|---|---|---|
| **Cancel** | Before payment succeeds (or uncaptured hold) | Free | `POST /payment-intents/:piId/cancel` |
| **Refund** | After payment succeeds | May incur network fees | `POST /refund` |

Always cancel an uncaptured authorization instead of refunding — cancellation is free and faster.

---

## 11. Payment Confirmation — Polling

This implementation uses polling as the confirmation mechanism. Webhooks are not used.

### How It Works

When the external SDK calls `GET /v1/stripe/payment-intents/:piId`, the backend:

1. Loads the active gateway and decrypts the Restricted API Key
2. Calls `sc.V1PaymentIntents.Get(ctx, piID, nil)` on the Stripe API — **live on every request**
3. Logs: `stripe: Stripe API status pi_id=pi_xxx stripe_status=succeeded`
4. Fetches the local DB record for enriched fields (order_id, metadata, timestamps)
5. Logs: `stripe: database status pi_id=pi_xxx db_status=requires_payment_method`
6. If Stripe status ≠ DB status, updates the DB immediately
7. Logs: `stripe: returning status to SDK pi_id=pi_xxx status=succeeded`
8. Returns the full response with the authoritative Stripe status

### Diagnostic Log Sequence

```
INFO stripe: reading PaymentIntent from Stripe API       pi_id=pi_xxx
INFO stripe: Stripe API status                           pi_id=pi_xxx stripe_status=succeeded
INFO stripe: database status                             pi_id=pi_xxx db_status=requires_payment_method
INFO stripe: status mismatch — updating database         pi_id=pi_xxx old_status=requires_payment_method new_status=succeeded
INFO stripe: returning status to SDK                     pi_id=pi_xxx status=succeeded
```

### Recommended Poll Interval

| Phase | Interval | Stop When |
|---|---|---|
| Immediately after payment sheet | 5s × 12 = 60s max | `succeeded` or `canceled` |
| Background check (optional) | 30s | `succeeded` or `canceled` |

### Why `requires_payment_method` After Payment Sheet

If polling returns `requires_payment_method` immediately after `presentPaymentSheet()`:
- The Flutter SDK may still be confirming the PI with Stripe — wait one more poll interval
- The payment method was attached but confirmation failed — the sheet will surface a `FailureCode.Failed` exception in this case; if no exception was thrown, the PI is still in-flight
- The `client_secret` may be stale (e.g., amount changed after creation) — create a new PaymentIntent

If status stays at `requires_payment_method` after 60s of polling, the payment did not succeed. Create a new PaymentIntent and re-present the sheet.

---

## 12. Payment Status Mapping

### Stripe → Internal Status

| Stripe PI Status | Internal Status | Fulfillment? |
|---|---|---|
| `requires_payment_method` | `requires_payment_method` | No |
| `requires_confirmation` | `requires_confirmation` | No |
| `requires_action` | `requires_action` | No |
| `processing` | `processing` | No — keep polling |
| `requires_capture` | `requires_capture` | No — capture first |
| `succeeded` | `succeeded` | **Yes** |
| `canceled` | `canceled` | No — create new PI |

### Database Sync

The local database is updated on every `GET /v1/stripe/payment-intents/:piId` call when the status differs from Stripe's live status. No manual sync step is required.

---

## 13. Database Schema

### stripe_gateways

Stores encrypted Stripe credentials per project (one row per project, enforced by UNIQUE constraint).

```sql
CREATE TABLE stripe_gateways (
  id                      UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id              UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  status                  VARCHAR(20) NOT NULL DEFAULT 'inactive'
                          CHECK (status IN ('active','inactive')),
  environment             VARCHAR(20) NOT NULL DEFAULT 'sandbox'
                          CHECK (environment IN ('sandbox','production')),
  restricted_key_encrypted TEXT       NOT NULL DEFAULT '',  -- AES-256-GCM ciphertext
  publishable_key          TEXT       NOT NULL DEFAULT '',  -- plaintext, safe for client
  webhook_secret_encrypted TEXT       NOT NULL DEFAULT '',  -- reserved; not used in current impl
  api_version              VARCHAR(50) NOT NULL DEFAULT '2026-04-22.dahlia',
  created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id)
);
```

### stripe_payment_intents

Mirrors each Stripe PaymentIntent for audit, analytics, and status tracking.

```sql
CREATE TABLE stripe_payment_intents (
  id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id        UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_pi_id      TEXT        NOT NULL,
  stripe_customer_id TEXT       NOT NULL DEFAULT '',
  order_id          TEXT        NOT NULL DEFAULT '',
  amount_minor      BIGINT      NOT NULL,  -- in smallest currency unit
  currency          TEXT        NOT NULL,  -- ISO 4217 lowercase (e.g. "usd")
  status            TEXT        NOT NULL DEFAULT 'requires_payment_method',
  capture_method    TEXT        NOT NULL DEFAULT 'automatic',
  client_secret     TEXT        NOT NULL DEFAULT '',
  description       TEXT        NOT NULL DEFAULT '',
  metadata          JSONB       NOT NULL DEFAULT '{}',
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_pi_id)
);
```

### stripe_customers

Maps internal user IDs to Stripe Customer objects.

```sql
CREATE TABLE stripe_customers (
  id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id         UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_customer_id TEXT        NOT NULL,  -- cus_...
  internal_user_id   TEXT        NOT NULL DEFAULT '',
  email              TEXT        NOT NULL DEFAULT '',
  name               TEXT        NOT NULL DEFAULT '',
  metadata           JSONB       NOT NULL DEFAULT '{}',
  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_customer_id)
);
```

### stripe_setup_intents

Tracks SetupIntents used for saving cards without an immediate charge.

```sql
CREATE TABLE stripe_setup_intents (
  id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id         UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_si_id       TEXT        NOT NULL,  -- seti_...
  stripe_customer_id TEXT        NOT NULL DEFAULT '',
  status             TEXT        NOT NULL DEFAULT 'requires_payment_method',
  client_secret      TEXT        NOT NULL DEFAULT '',
  usage              TEXT        NOT NULL DEFAULT 'off_session',
  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_si_id)
);
```

### stripe_checkout_sessions

Tracks Checkout Sessions and their URL for the admin dashboard.

```sql
CREATE TABLE stripe_checkout_sessions (
  id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id         UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_cs_id       TEXT        NOT NULL,  -- cs_...
  stripe_pi_id       TEXT        NOT NULL DEFAULT '',
  stripe_customer_id TEXT        NOT NULL DEFAULT '',
  mode               TEXT        NOT NULL DEFAULT 'payment',
  status             TEXT        NOT NULL DEFAULT 'open',
  amount_total       BIGINT      NOT NULL DEFAULT 0,
  currency           TEXT        NOT NULL DEFAULT '',
  url                TEXT        NOT NULL DEFAULT '',
  success_url        TEXT        NOT NULL DEFAULT '',
  cancel_url         TEXT        NOT NULL DEFAULT '',
  metadata           JSONB       NOT NULL DEFAULT '{}',
  created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_cs_id)
);
```

### stripe_refunds

Tracks all refund records.

```sql
CREATE TABLE stripe_refunds (
  id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id       UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  stripe_refund_id TEXT        NOT NULL,  -- re_...
  stripe_pi_id     TEXT        NOT NULL,
  amount_minor     BIGINT      NOT NULL,
  currency         TEXT        NOT NULL DEFAULT '',
  status           TEXT        NOT NULL DEFAULT 'pending',
  reason           TEXT        NOT NULL DEFAULT '',
  created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (project_id, stripe_refund_id)
);
```

---

## 14. Complete API Reference

### Authentication

**SDK routes** (used by Flutter/mobile apps):
```
x-api-key: your_project_api_key
```

**Admin routes** (used by the dashboard):
```
Authorization: Bearer {adminJwt}
```

### Common Response Envelope

```json
{
  "success": true,
  "message": "Human-readable message",
  "data": { ... }
}
```

Error response:
```json
{
  "success": false,
  "error": {
    "code": "ERROR",
    "message": "Error description"
  }
}
```

---

## 15. SDK Endpoints (Flutter/Mobile)

Base URL: `https://api.superso.live`  
Auth: `x-api-key: {projectApiKey}`

---

### GET /v1/payment/gateway?gateway=stripe

Fetches Stripe gateway configuration (publishable key + status). Must be called at app startup — never hardcode the publishable key.

```bash
curl -H "x-api-key: sk_superso_..." \
  "https://api.superso.live/v1/payment/gateway?gateway=stripe"
```

**Success Response (200)**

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

### POST /v1/stripe/payment-intents

Creates a PaymentIntent. Returns `client_secret` needed by Flutter's Payment Sheet.

**Request Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `amount_minor` | integer | ✅ | Amount in smallest currency unit (e.g. 1099 = $10.99) |
| `currency` | string | — | ISO 4217 lowercase (e.g. `"usd"`). Optional — when omitted, the backend resolves it automatically: the gateway's configured `currency` (see §16 "Gateway Configuration"), falling back to `"usd"` if the merchant hasn't set one. Only pass this to override that resolution for a specific request. |
| `order_id` | string | ✅ | Your internal order ID (used for idempotency) |
| `customer_id` | string | — | Stripe `cus_...` ID (for saved cards) |
| `capture_method` | string | — | `"automatic"` (default) or `"manual"` |
| `description` | string | — | Visible on Stripe Dashboard |
| `metadata` | object | — | Key-value pairs attached to the PI |

**Request Example**

```bash
curl -X POST https://api.superso.live/v1/stripe/payment-intents \
  -H "x-api-key: sk_superso_..." \
  -H "Content-Type: application/json" \
  -d '{
    "amount_minor": 1099,
    "currency": "usd",
    "order_id": "ORD-20240117-001",
    "description": "2x Premium Plan",
    "metadata": {
      "product_id": "plan_premium",
      "user_id": "usr_abc123"
    }
  }'
```

**Success Response (201)**

```json
{
  "success": true,
  "message": "Payment intent created",
  "data": {
    "id": "a1b2c3d4-...",
    "stripe_pi_id": "pi_3abc...",
    "client_secret": "pi_3abc..._secret_xyz...",
    "status": "requires_payment_method",
    "amount_minor": 1099,
    "currency": "usd",
    "order_id": "ORD-20240117-001",
    "capture_method": "automatic",
    "created_at": "2024-01-17T10:00:00Z",
    "updated_at": "2024-01-17T10:00:00Z"
  }
}
```

**Error Responses**

| Status | Condition |
|---|---|
| 400 | Missing required fields or invalid request |
| 402 | Card declined |
| 503 | Gateway not active or credentials not set |
| 502 | Stripe API error |

---

### GET /v1/stripe/payment-intents/:piId

Retrieves the live status of a PaymentIntent by its Stripe ID. The backend calls the Stripe API on every request and syncs the database before responding.

**Request Example**

```bash
curl https://api.superso.live/v1/stripe/payment-intents/pi_3abc... \
  -H "x-api-key: sk_superso_..."
```

**Success Response (200)**

```json
{
  "success": true,
  "message": "Payment intent retrieved",
  "data": {
    "id": "a1b2c3d4-...",
    "stripe_pi_id": "pi_3abc...",
    "status": "succeeded",
    "amount_minor": 1099,
    "currency": "usd",
    "order_id": "ORD-20240117-001",
    "capture_method": "automatic",
    "created_at": "2024-01-17T10:00:00Z",
    "updated_at": "2024-01-17T10:01:30Z"
  }
}
```

---

### POST /v1/stripe/payment-intents/:piId/capture

Captures funds on a PaymentIntent created with `capture_method: "manual"`.

**Request Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `amount_to_capture` | integer | — | Partial capture amount. Omit for full capture. |

**Request Example**

```bash
curl -X POST https://api.superso.live/v1/stripe/payment-intents/pi_3abc.../capture \
  -H "x-api-key: sk_superso_..." \
  -H "Content-Type: application/json" \
  -d '{"amount_to_capture": 750}'
```

**Success Response (200)**

```json
{
  "success": true,
  "message": "Payment intent captured",
  "data": {
    "stripe_pi_id": "pi_3abc...",
    "status": "succeeded",
    "amount_minor": 750
  }
}
```

---

### POST /v1/stripe/payment-intents/:piId/cancel

Cancels an uncaptured PaymentIntent (releases authorization hold at no cost).

**Request Example**

```bash
curl -X POST https://api.superso.live/v1/stripe/payment-intents/pi_3abc.../cancel \
  -H "x-api-key: sk_superso_..."
```

**Success Response (200)**

```json
{
  "success": true,
  "message": "Payment intent cancelled",
  "data": {
    "stripe_pi_id": "pi_3abc...",
    "status": "canceled"
  }
}
```

---

### POST /v1/stripe/customers

Creates a Stripe Customer object for saved-card flows.

**Request Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `email` | string | — | Customer email |
| `name` | string | — | Customer display name |
| `internal_user_id` | string | — | Your internal user ID (stored in Stripe metadata) |
| `metadata` | object | — | Additional key-value pairs |

**Request Example**

```bash
curl -X POST https://api.superso.live/v1/stripe/customers \
  -H "x-api-key: sk_superso_..." \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "name": "Ahmed Hassan",
    "internal_user_id": "usr_abc123"
  }'
```

**Success Response (201)**

```json
{
  "success": true,
  "message": "Customer created",
  "data": {
    "id": "a1b2c3d4-...",
    "stripe_customer_id": "cus_abc...",
    "email": "user@example.com",
    "name": "Ahmed Hassan",
    "internal_user_id": "usr_abc123",
    "created_at": "2024-01-17T10:00:00Z"
  }
}
```

---

### GET /v1/stripe/customers/:customerId

Retrieves a Customer by Stripe customer ID (`cus_...`).

```bash
curl https://api.superso.live/v1/stripe/customers/cus_abc... \
  -H "x-api-key: sk_superso_..."
```

---

### POST /v1/stripe/setup-intents

Creates a SetupIntent for saving a card without charging.

**Request Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `stripe_customer_id` | string | — | Stripe `cus_...` to attach the card to |
| `usage` | string | — | `"off_session"` (default) or `"on_session"` |

`off_session`: triggers stronger upfront authentication since the bank won't be able to ask again.

**Success Response (201)**

```json
{
  "success": true,
  "message": "Setup intent created",
  "data": {
    "id": "a1b2c3d4-...",
    "stripe_si_id": "seti_abc...",
    "client_secret": "seti_abc..._secret_xyz...",
    "status": "requires_payment_method",
    "stripe_customer_id": "cus_abc...",
    "usage": "off_session",
    "created_at": "2024-01-17T10:00:00Z"
  }
}
```

---

### POST /v1/stripe/checkout-sessions

Creates a Stripe-hosted Checkout Session.

**Request Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `mode` | string | ✅ | `"payment"`, `"subscription"`, or `"setup"` |
| `line_items` | array | ✅ | Array of `{ price_id, quantity }` |
| `success_url` | string | ✅ | Redirect URL after payment |
| `cancel_url` | string | ✅ | Redirect URL if customer cancels |
| `customer_id` | string | — | Stripe `cus_...` to prefill customer details |
| `metadata` | object | — | Key-value pairs attached to the session |

**Success Response (201)**

```json
{
  "success": true,
  "message": "Checkout session created",
  "data": {
    "id": "a1b2c3d4-...",
    "stripe_cs_id": "cs_test_abc...",
    "url": "https://checkout.stripe.com/pay/cs_test_abc...",
    "status": "open",
    "mode": "payment",
    "amount_total": 0,
    "created_at": "2024-01-17T10:00:00Z"
  }
}
```

---

### POST /v1/stripe/refund

Issues a full or partial refund against a PaymentIntent.

**Request Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `stripe_payment_intent_id` | string | ✅ | Stripe PI ID (`pi_...`) to refund |
| `order_id` | string | ✅ | Your order ID (used as idempotency key) |
| `amount_minor` | integer | — | Partial refund amount. Omit for full refund. |
| `reason` | string | — | `"duplicate"`, `"fraudulent"`, `"customer_request"` |

**Success Response (200)**

```json
{
  "success": true,
  "message": "Refund issued",
  "data": {
    "id": "a1b2c3d4-...",
    "stripe_refund_id": "re_abc...",
    "stripe_pi_id": "pi_3abc...",
    "amount_minor": 1099,
    "currency": "usd",
    "status": "succeeded",
    "reason": "customer_request",
    "created_at": "2024-01-17T10:05:00Z"
  }
}
```

---

## 16. Admin Endpoints (Dashboard)

Base URL: `https://api.superso.live`  
Auth: `Authorization: Bearer {adminJwt}`

---

### POST /api/v1/projects/:projectId/stripe/gateway

Save or update Stripe credentials.

```bash
curl -X POST https://api.superso.live/api/v1/projects/{projectId}/stripe/gateway \
  -H "Authorization: Bearer {jwt}" \
  -H "Content-Type: application/json" \
  -d '{
    "restricted_key": "rk_live_...",
    "publishable_key": "pk_live_...",
    "environment": "production",
    "currency": "usd"
  }'
```

`currency` (ISO 4217 lowercase, e.g. `"usd"`, `"eur"`) is the merchant's default currency for this gateway. Optional — when omitted or blank, the backend falls back to `"usd"` at request time. This is also the currency used whenever a `paymentIntents.create()` SDK request omits its own `currency` field (see §14 "POST /v1/stripe/payment-intents").

### GET /api/v1/projects/:projectId/stripe/gateway

Get gateway configuration (credentials are never returned; only `has_restricted_key: true`).

```json
{
  "data": {
    "id": "...",
    "status": "active",
    "environment": "production",
    "publishable_key": "pk_live_...",
    "currency": "usd",
    "api_version": "2026-04-22.dahlia",
    "has_restricted_key": true,
    "has_webhook_secret": false,
    "created_at": "...",
    "updated_at": "..."
  }
}
```

### PATCH /api/v1/projects/:projectId/stripe/gateway/status

Enable or disable the gateway.

```bash
curl -X PATCH .../stripe/gateway/status \
  -H "Authorization: Bearer {jwt}" \
  -d '{"status": "active"}'
```

### GET /api/v1/projects/:projectId/stripe/payment-intents

List all PaymentIntents. Query: `?limit=20&offset=0`.

### GET /api/v1/projects/:projectId/stripe/payment-intents/:piId

Get a single PaymentIntent.

### GET /api/v1/projects/:projectId/stripe/customers

List all Customers. Query: `?limit=20&offset=0`.

### GET /api/v1/projects/:projectId/stripe/customers/:customerId

Get a single Customer.

### GET /api/v1/projects/:projectId/stripe/setup-intents

List all SetupIntents.

### GET /api/v1/projects/:projectId/stripe/setup-intents/:siId

Get a single SetupIntent.

### GET /api/v1/projects/:projectId/stripe/checkout-sessions

List all Checkout Sessions.

### GET /api/v1/projects/:projectId/stripe/checkout-sessions/:csId

Get a single Checkout Session.

### GET /api/v1/projects/:projectId/stripe/refunds

List all Refunds.

---

## 17. Analytics Mapping

Stripe data is available in the admin dashboard for analytics:

### Revenue Metrics

```
Total Revenue    = SUM(stripe_payment_intents.amount_minor WHERE status='succeeded') / 100
Monthly Revenue  = SUM grouped by DATE_TRUNC('month', created_at)
Daily Revenue    = SUM grouped by DATE(created_at)
```

### Transaction Metrics

```
Total Transactions    = COUNT(stripe_payment_intents WHERE project_id=?)
Successful Rate       = COUNT(WHERE status='succeeded') / COUNT(*) * 100
Failed Rate           = COUNT(WHERE status='canceled') / COUNT(*) * 100
Processing Rate       = COUNT(WHERE status='processing') / COUNT(*) * 100
```

### Refund Metrics

```
Total Refunded       = SUM(stripe_refunds.amount_minor WHERE status='succeeded') / 100
Refund Rate          = COUNT(stripe_refunds) / COUNT(stripe_payment_intents) * 100
Failed Refunds       = COUNT(stripe_refunds WHERE status='failed')
```

### Customer Metrics

```
Total Customers      = COUNT(DISTINCT stripe_customers WHERE project_id=?)
Returning Customers  = COUNT DISTINCT customers with 2+ succeeded payment intents
```

---

## 18. Security

### API Key Security

| Key Type | Storage | Who Has Access | Scope |
|---|---|---|---|
| Restricted API Key (`rk_`) | DB — AES-256-GCM encrypted | Go backend only | Write PI, Write Customers, Write Refunds |
| Publishable Key (`pk_`) | DB plaintext; returned in gateway response | Flutter/web frontend | Read-only, client-safe |

### Encryption

Credentials are encrypted using the existing `pkg/crypto` package:
- Algorithm: AES-256-GCM
- Key derivation: HKDF-SHA256 from `JWT_SECRET`
- Nonce: 12 random bytes prepended to ciphertext
- Ciphertext: base64-encoded

The `JWT_SECRET` must be at least 32 characters (enforced at startup).

### What NEVER Goes in Flutter

```dart
// ❌ WRONG — never put a restricted or secret key in Flutter
const apiKey = 'rk_live_...';
const secretKey = 'sk_live_...';

// ✅ CORRECT — fetch publishable key from the backend at runtime
final config = await fetchStripeConfig(baseUrl: baseUrl, apiKey: apiKey);
Stripe.publishableKey = config['publishable_key'] as String;
```

Mobile binaries are trivially reversible. Any key shipped to a device is effectively public.

### PCI Compliance

Stripe's Payment Sheet and Checkout Session ensure card numbers never touch your server:
- Customer enters card data directly into Stripe's hosted UI
- Your server receives only `payment_method_id`, never raw card numbers
- Qualifies for **SAQ A** (simplest PCI self-assessment), not SAQ D

---

## 19. Testing

### Test Card Numbers

All test cards use any future expiry date, any 3-digit CVC (4 digits for Amex), and any postal code.

| Scenario | Card Number |
|---|---|
| Payment succeeds | `4242 4242 4242 4242` |
| Requires 3DS authentication | `4000 0025 0000 3155` |
| 3DS optional | `4000 0027 6000 3184` |
| Payment declined (generic) | `4000 0000 0000 9995` |
| Declined (insufficient funds) | `4000 0000 0000 9995` |
| Declined (card expired) | `4000 0000 0000 0069` |
| Declined (incorrect CVC) | `4000 0000 0000 0127` |
| Declined (lost card) | `4000 0000 0000 9987` |
| Declined (stolen card) | `4000 0000 0000 9979` |
| Processing (async) | `4000 0000 0000 0077` |

### Apple Pay Testing

- Requires a physical device (not simulator)
- Add a test card in iOS Settings → Wallet & Apple Pay → Add Card
- Use Stripe test card: `4242 4242 4242 4242`

### Google Pay Testing

- Requires physical Android device
- Enable test mode: `testEnv: true` in `PaymentSheetGooglePay`
- Builds must be internal/alpha track or Play Billing Sandbox

### End-to-End Test Pattern (Polling)

```go
// Simulate a full payment intent lifecycle without webhooks
func TestPaymentIntentPolling(t *testing.T) {
    // 1. Create PI
    pi := createTestPaymentIntent(t, 1099, "usd", "ORD-TEST-001")
    assert.Equal(t, "requires_payment_method", pi.Status)
    
    // 2. Poll — backend queries Stripe live on every call
    // In test mode, use Stripe test card 4242... via Payment Sheet
    // then poll until succeeded
    for i := 0; i < 12; i++ {
        time.Sleep(5 * time.Second)
        fetched := getPaymentIntent(t, pi.StripePIID)
        if fetched.Status == "succeeded" || fetched.Status == "canceled" {
            break
        }
    }
}
```

---

## 20. Production Deployment

### Go-Live Steps

1. **Complete Stripe business verification** in the Dashboard
2. **Add bank account** for payouts
3. **Create live-mode Restricted API Key** with minimum required permissions
4. **Save live credentials** via `POST /api/v1/projects/:projectId/stripe/gateway`
5. **Activate the gateway** via `PATCH .../stripe/gateway/status { "status": "active" }`
6. **Test with a real $0.50 charge** before launching

### Environment Separation

| Environment | Restricted Key | Publishable Key | `testEnv` (Google Pay) |
|---|---|---|---|
| Development | `rk_test_...` | `pk_test_...` | `true` |
| Staging | `rk_test_...` | `pk_test_...` | `true` |
| Production | `rk_live_...` | `pk_live_...` | `false` |

Never mix test-mode and live-mode in the same environment. Test and live keys don't share data.

---

## 21. Troubleshooting

### "stripe gateway not configured for this project"

**Cause:** No gateway row exists for this project.  
**Fix:** Call `POST /api/v1/projects/:projectId/stripe/gateway` with credentials.

### "stripe gateway is not active"

**Cause:** Gateway exists but `status = 'inactive'`.  
**Fix:** Call `PATCH .../stripe/gateway/status {"status": "active"}`.

### "stripe restricted key is not configured"

**Cause:** `restricted_key` was empty or not provided when saving the gateway.  
**Fix:** Re-save gateway with a valid `rk_test_...` or `rk_live_...` key.

### PaymentIntent stuck at `requires_payment_method`

**Cause:** The PI was polled before `presentPaymentSheet()` completed, or payment failed.

**Diagnostic steps:**
1. Check backend logs for: `stripe: Stripe API status pi_id=pi_xxx stripe_status=...`
2. If Stripe reports `succeeded` but you see `requires_payment_method`, the DB sync logged: `stripe: status mismatch — updating database` — this resolves on the next poll
3. If Stripe also reports `requires_payment_method`, the payment method was never attached — either the sheet was dismissed or confirmation failed
4. If `presentPaymentSheet()` threw no exception but status stays at `requires_payment_method` after 60s, create a new PaymentIntent and re-present the sheet

### "card was declined: ..."

**Cause:** The card was rejected by the bank or Stripe Radar.  
**Flutter Fix:** Show the error message from `e.error.localizedMessage`.  
**Test Fix:** Use test card `4242 4242 4242 4242` instead.

### "invalid stripe request: ..."

**Cause:** A parameter is incorrect (wrong format, wrong value, wrong permission on RAK).  
**Fix:** Check the `param` field in the error — it names the specific field that failed.

### Payment Sheet doesn't show Apple Pay button

**Causes:**
1. `Stripe.merchantIdentifier` not set or wrong
2. Apple Pay capability not enabled in Xcode
3. Running on simulator instead of real device
4. Testing in a sandbox region where Apple Pay isn't available

### Payment Sheet doesn't show Google Pay button

**Causes:**
1. Missing `com.google.android.gms.wallet` metadata in `AndroidManifest.xml`
2. App not approved for Google Pay production access
3. `testEnv: false` on a non-release build

### GET /v1/payment/gateway returns 404

**Cause:** Stripe gateway not saved in the database for this project.  
**Fix:** Call `POST /api/v1/projects/:projectId/stripe/gateway` via the Admin Dashboard first.

---

## 22. Best Practices

### Payment

1. **Always use `order_id` as idempotency key base** — `"pi_create_" + orderID` ensures a retry for the same order never creates a second PaymentIntent.
2. **Never fulfill from the client** — always poll `GET /v1/stripe/payment-intents/:piId` and wait for `status == "succeeded"` from the backend.
3. **Rebuild Payment Sheet on cart total change** — a stale `client_secret` has the wrong amount; create a new PaymentIntent.
4. **Handle `FailureCode.Canceled` silently** — the user dismissed the sheet; no payment was attempted.
5. **Manual capture for hotel/rental flows** — capture only when the service is rendered; release authorization on cancellation.

### Security

1. **Rotate Restricted API Keys on a schedule** — use the 7-day dual-key grace period for zero-downtime rotation.
2. **Never log the decrypted key** — even at DEBUG level.
3. **Attach IP access policy to live-mode keys** — Dashboard → API Keys → Edit → Access Restrictions.

### Flutter

1. **Always fetch publishable key from backend** — use `GET /v1/payment/gateway?gateway=stripe`, never hardcode.
2. **Test Apple Pay and Google Pay on real devices** — simulators/emulators don't support them.
3. **Show "Order Processing" after presentPaymentSheet()** — poll for confirmation before showing a receipt.
4. **Store `stripe_pi_id` from the create response** — you need it to poll status.

---

## 23. Complete Sequence Diagrams

### Payment Sheet — Happy Path (Polling)

```
Flutter          Backend                    Stripe
  │                │                           │
  │ GET /v1/payment/gateway?gateway=stripe     │
  │────────────────►│                           │
  │◄─{ publishable_key }─────────────────────  │
  │                │                           │
  │ Stripe.publishableKey = pk_test_xxx        │
  │                │                           │
  │ POST /v1/stripe/payment-intents            │
  │────────────────►│                           │
  │                │ GetGateway                 │
  │                │ DecryptRAK                 │
  │                │ NewClient(rak)             │
  │                │ V1PaymentIntents.Create()  │
  │                │ AutomaticPaymentMethods=true
  │                │───────────────────────────►│
  │                │◄───────────────────────────│
  │                │ { id, client_secret }       │
  │                │ SavePaymentIntent(DB)       │
  │◄───────────────│                           │
  │ { client_secret, stripe_pi_id }            │
  │                │                           │
  │ initPaymentSheet(clientSecret)             │
  │ presentPaymentSheet()                      │
  │ ─── user pays ─────────────────────────── ►│
  │◄─── { confirmed } ──────────────────────── │
  │                │                           │
  │ show "processing"                          │
  │                │                           │
  │ GET /v1/stripe/payment-intents/:piId (poll)│
  │────────────────►│                           │
  │                │ V1PaymentIntents.Get(piID) │
  │                │───────────────────────────►│
  │                │◄── { status: succeeded }   │
  │                │ Update DB (status changed) │
  │◄───────────────│                           │
  │ { status: "succeeded" }                    │
  │                │                           │
  │ show receipt                               │
```

### Refund Flow

```
Admin/App        Backend                    Stripe
  │                │                           │
  │ POST /v1/stripe/refund                    │
  │ { pi_id, order_id, amount }               │
  │────────────────►│                           │
  │                │ GetGateway                 │
  │                │ DecryptRAK                 │
  │                │ V1Refunds.Create()         │
  │                │ IdempotencyKey="refund_"+orderId
  │                │───────────────────────────►│
  │                │◄───────────────────────────│
  │                │ { refund_id, status }       │
  │                │ SaveRefund(DB)              │
  │◄───────────────│                           │
  │ { refund_id, status }                      │
```

---

## 24. Production Go-Live Checklist

### Account & Keys
- [ ] Stripe account business verification complete
- [ ] Bank account added for payouts
- [ ] Statement descriptor set to your business name (customer sees this on bank statement)
- [ ] All server keys are Restricted API Keys, not full Secret Keys
- [ ] Live-mode RAK scoped to: Write PaymentIntents, Write Customers, Write Refunds, Write SetupIntents, Write CheckoutSessions
- [ ] Access policy (IP allowlist) attached to live-mode RAK
- [ ] Keys stored in Superso DB — never in source code, environment files, or CI logs

### Gateway Configuration
- [ ] Live credentials saved via `POST .../stripe/gateway`
- [ ] Environment set to `"production"`
- [ ] Gateway status set to `"active"` via `PATCH .../stripe/gateway/status`
- [ ] `GET .../stripe/gateway` returns `has_restricted_key: true`
- [ ] `GET /v1/payment/gateway?gateway=stripe` returns `active: true` with live publishable key

### Flutter
- [ ] Publishable key fetched from `GET /v1/payment/gateway?gateway=stripe` — not hardcoded
- [ ] `testEnv: false` in `PaymentSheetGooglePay` for release builds
- [ ] Apple Pay tested on real iOS device (not simulator)
- [ ] Google Pay tested on real Android device (not emulator)
- [ ] After `presentPaymentSheet()`, app polls `GET /v1/stripe/payment-intents/:piId`
- [ ] App shows receipt only when backend confirms `status == "succeeded"`

### Payments
- [ ] `amount_minor` always resolved server-side from your own catalog — never trusted from client
- [ ] Idempotency keys attached to every PaymentIntent and Refund
- [ ] Manual capture timing policy documented (if using `capture_method: "manual"`)
- [ ] 3DS / requires_action path tested with card `4000 0025 0000 3155`
- [ ] Decline path tested with card `4000 0000 0000 9995`
- [ ] Cancel (pre-payment) and Refund (post-payment) paths both tested

### Security
- [ ] No Stripe secret or restricted key in any client bundle or source repository
- [ ] Stripe Dashboard users have MFA enabled (passkey or hardware key preferred)
- [ ] Role-scoped Dashboard access (no shared logins)
- [ ] TLS certificate valid and auto-renewed

### Final Steps
- [ ] End-to-end test with real `pk_live_`/`rk_live_` and a real $0.50 charge
- [ ] Confirm polling returns `status == "succeeded"` after payment sheet completes
- [ ] Confirm refund endpoint works against live PI
- [ ] Confirm Apple Pay and Google Pay work on live builds with real cards

---

*This document is the single source of truth for Stripe integration in Superso Core.*  
*Stripe API version: `2026-04-22.dahlia` | stripe-go: `v85` | flutter_stripe: `^11.1.0`*  
*Confirmation mechanism: polling — no webhooks.*  
*For Stripe's own live docs: https://docs.stripe.com*
