---
name: superso-flutter-sdk
description: Integrate or debug superso_flutter_sdk v0.6.0 in Flutter or Dart, including authentication, database, realtime, media signaling and WebRTC, storage, notifications, payments, and AI chat. Use for Dart signatures, wire contracts, platform lifecycle, and mock verification.
---

# Superso Flutter SDK v0.6.0

1. Read the target project's `pubspec.lock` or resolved dependencies. Apply these contracts only to `superso_flutter_sdk: 0.6.0`. For another version follow the [update guide](evaluations/update-guide.md).
2. Import `package:superso_flutter_sdk/superso_flutter_sdk.dart`. Follow [installation](references/installation.md) and use [initialization](references/initialization.md) for client lifetime. Canonical configuration is two values, `SUPERSO_BASE_URL=https://api.superso.live/v1` and `SUPERSO_API_KEY`: create **one** `Superso` with that versioned base for every module, including payments and Stripe. An invalid or unversioned base throws `ConfigurationError` (a `ValidationError`) since 0.6.0; only a reverse proxy that adds the version itself may pass `allowUnversionedBaseUrl: true`. The property is `notification`.
3. Read the domain guide and look up exact names, Dart types and defaults in the [public API](references/api/index.md). Use the [HTTP catalog](references/http/index.md) and [socket contracts](references/websocket-events.md) for wire behavior. Consult [platform compatibility](references/platform-compatibility.md) for capture and transport constraints.
4. Validate with a pinned Flutter fixture and local mocks. Use `SupersoHttpClient` injection for HTTP. Preserve stream subscription and SDK disposal boundaries. Keep credentials and credential-bearing socket URLs out of logs. See [transport and errors](references/transport-and-errors.md).

| Work | Reference |
|---|---|
| Sessions, OTP, OAuth, identity, devices, account and user administration (`users.create`) | [Authentication](references/authentication.md) |
| Roles, rules, policies, trusted server keys, report-only vs enforced, policy errors | [Authorization model](references/authorization.md) |
| Collections, documents, query filters, pagination and batches | [Database](references/database.md) |
| Channels, presence, reconnect, broadcast and database events | [Realtime](references/realtime.md) |
| Admission, signaling, moderation, voice rooms and media controls | [Media](references/media.md) |
| Buckets, multipart, CDN downloads and storage events | [Storage](references/storage.md) |
| Inbox (click is POST), send, templates, devices, preferences and queue list/cancel (queue get/statistics/worker/history and `logs` were removed in 0.6.0); inbox owner from the token | [Notifications](references/notifications.md) |
| WaafiPay operations, Stripe Checkout, trusted order amounts, idempotency keys, server-only refunds/captures, status and payment error codes | [Payments](references/payments.md) |
| Chat, history, static provider data and response limits | [AI](references/ai-gateways.md) |

Start with the [runnable fixture](examples/README.md) for mock workflows. See the [reference index](references/INDEX.md), [current verification](evaluations/verification-0.6.0.md), [coverage report](evaluations/coverage-report.md), [0.5.4 → 0.6.0 migration](references/migration-0.6.0.md), [0.5.3 → 0.5.4 migration](references/migration-0.5.4.md), [0.5.2 → 0.5.3 migration](references/migration-0.5.3.md) and [0.5.1 → 0.5.2 migration](references/migration-0.5.2.md). Historical evaluations remain explicitly dated and are not current proof.

OAuth uses PKCE `start`/`complete`, not the deprecated `signInUrl`. `Pkce.codeChallenge` accepts a SHA-256 digest, not a verifier. Authorization (0.6.0) is decided by the project owner's server-side policies and data rules, not by the SDK or a public key: read the [authorization model](references/authorization.md). User administration (`auth.users.*`, including `users.create`) is for a signed-in app admin allowed by users.* policies, or a trusted server key; legacy users:admin keys keep working. Never embed a trusted or privileged key in an app. Roles live in the developer's own write-protected collection (`<collection>/<userId>`); there are no built-in role names, and profile `role` is a label, not authorization. Payments: start purchases in the app (prefer `order: PaymentOrderRef(...)` from a write-protected collection for trusted amounts); refunds, reversals, `commit`, `cancel` and Stripe capture/cancel/refund need a trusted server or `payments:server` key on your server, or a signed-in user allowed by `payments.merchant` (`TrustedKeyRequiredError`). Handle `PolicyDeniedError`, `TrustedKeyRequiredError` and `UserTokenRequiredError` (`isAuthorizationPolicyError`). Read failures via `backendCode` and `PaymentErrorCodes`.
