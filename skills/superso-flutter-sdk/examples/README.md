# Isolated Flutter examples

Copy this directory into a temporary Flutter project and run:

```sh
flutter pub get --enforce-lockfile
dart format --output=none --set-exit-if-changed lib test
flutter analyze --no-pub
flutter test --no-pub --reporter expanded
```

The fixture pins `superso_flutter_sdk: 0.6.0` and uses strict casts, inference and raw-type checks. Its tests use a mock HTTP client or local WebSocket. Use the [reproducible verification script](../scripts/verify.sh) to also check published archive integrity, catalogs and the shipped package tests.

| Example | Workflow |
|---|---|
| [Authentication](lib/authentication.dart) | Session and identity flows |
| [OAuth PKCE](lib/oauth.dart) | Start, application-owned browser/deep link, single-use completion |
| [Database](lib/database.dart) | Collections, queries, paging and mutations |
| [Realtime](lib/realtime.dart) | Subscription, reconnect and cleanup |
| [Media](lib/media.dart) | Admission, plugin boundary and signaling lifecycle |
| [Storage](lib/storage.dart) | File upload, CDN and events |
| [Notifications](lib/notifications.dart) | Send, inbox and event administration |
| [Payments](lib/payments.dart) | WaafiPay and Stripe; app-side order purchase, server-only refund with idempotency key, payment error codes |
| [AI](lib/ai_gateways.dart) | Chat and conversation history |
| [Integration](lib/integration.dart) | Sign-in, authenticated query and logout |
| [Widget ownership](lib/sdk_scope.dart) | Flutter stream and SDK ownership |

For every HTTP operation, the [route catalog](../references/http/index.md) links to typed call adapters. The [domain guides](../SKILL.md) explain credentials and response handling. Placeholder hosts and values are fixture data.

Full verification: `bash scripts/verify.sh NEW_SCRATCH_DIRECTORY` from the skill directory. The directory must be new and within your authorized workspace; it is retained for review. Current results and scope are in [verification](../evaluations/verification-0.6.0.md).
