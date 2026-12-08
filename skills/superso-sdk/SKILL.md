---
name: superso-sdk
description: Integrate or debug Superso SDK (supersosdk) v0.6.0, including auth, database, realtime, media/WebRTC, storage, notifications, payments, and AI chat. Use for Superso SDK setup, API signatures, wire contracts, and integration workflows.
---

# Superso SDK v0.6.0

1. Check the target project's installed version and lockfile (for npm, use `npm ls supersosdk --all`). Apply these contracts to **0.6.0**. For another version, verify against that exact published artifact before applying examples; see [version updates](references/version-updates.md).
2. Prefer the package-root `Superso` entry point. Start with [installation and initialization](references/initialization.md). Canonical configuration is two values, `SUPERSO_BASE_URL=https://api.superso.live/v1` and `SUPERSO_API_KEY`: create **one** `Superso` client with that versioned base for every module, including payments and Stripe. An invalid or unversioned base throws `ConfigurationError` (0.6.0); only a reverse proxy that adds the version itself may set `allowUnversionedBaseUrl: true`. The property is `notification` (singular).
3. Read the domain reference and its example before choosing a method. Look up exact names and fields in [the API index](references/api/index.md). A type-only name, a JavaScript private implementation detail, and a callable package-root export are different surfaces.
4. When troubleshooting, compare the actual path, wire keys, and response handling in [HTTP contracts](references/endpoints.md) or [socket contracts](references/websocket-events.md). Every path, including payment and Stripe, is relative to the versioned base. Ids are percent-encoded and empty/`.`/`..` ids throw `ValidationError`. Use [transport and errors](references/core-architecture.md) to trace headers, timeout behavior, and wrappers.
5. Verify at least the imports and the wire request in an isolated strict TypeScript or mock fixture when integrating a new flow. OAuth uses start/complete with PKCE; signIn is deprecated. Authorization (0.6.0) is decided by the project owner's server-side policies and data rules, not by the SDK or a public key: read the [authorization model](references/authorization.md). User administration (`auth.users.*`, including the new `users.create`) is for a signed-in app admin allowed by users.* policies, or a trusted server key; legacy users:admin keys keep working. Roles live in the developer's own write-protected collection (`<collection>/<userId>`); there are no built-in role names. Payments: start purchases on the client (prefer `order: { collection, docId }` from a write-protected collection for trusted amounts); refunds, reversals, commit, cancel and Stripe capture/cancel/refund need a trusted server or `payments:server` key on your server, or a signed-in user allowed by `payments.merchant`, never a key in browser/mobile apps (`TrustedKeyRequiredError`). Handle `PolicyDeniedError`, `TrustedKeyRequiredError` and `UserTokenRequiredError` (`isAuthorizationPolicyError`). Read payment failures via `error.backendCode` and `PaymentErrorCodes`. Use the target application's approved credential handling. Keep real keys, JWTs, participant tokens, upload contents, and payment details out of fixtures and logs.

| Task | Read |
|---|---|
| Registration, sign-in, OAuth, tokens, devices, account and user administration (`users.create`) | [Authentication](references/authentication.md) |
| Roles, rules, policies, trusted server keys, report-only vs enforced, policy errors | [Authorization model](references/authorization.md) |
| Upgrading from 0.5.x | [Migration to 0.6.0](references/migration-0.6.0.md) |
| Collections, documents, filters, queries, cursors and batch operations | [Database](references/database.md) |
| Channels, presence, broadcast, reconnect and database events | [Realtime](references/realtime.md) |
| Sessions, voice rooms, participants, moderation, signaling and WebRTC | [Media](references/media.md) |
| Buckets, files, multipart, upload sessions and storage events | [Storage](references/storage.md) |
| Send, inbox, preferences, templates, push devices and queue list/cancel (queue get/statistics/worker/history and `logs()` were removed in 0.6.0); inbox owner from the token | [Notifications](references/notifications.md) |
| WaafiPay, Stripe, trusted order amounts, idempotency, server-only refunds/captures, hosted checkout, polling and payment error codes | [Payments](references/payment-gateways.md) |
| Chat, local provider/model catalogs, conversations and streaming limits | [AI gateway](references/ai-gateways.md) |

Use the [cross-module sign-in and query example](examples/integration.ts) and [credential boundaries](references/security.md) when combining services. Use the [reference index](references/INDEX.md), [current coverage](references/coverage.md), and [version delta](references/version-delta.md) for provenance and verification boundaries. All SDK evidence comes from the exact npm distribution.
