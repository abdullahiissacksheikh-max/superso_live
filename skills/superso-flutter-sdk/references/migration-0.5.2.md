# Published 0.5.1 → 0.5.2

This comparison uses the exact two pub.dev archives, not an unpublished checkout. The 11 changed library files are auth_module.dart, auth_types.dart, email_module.dart, oauth_module.dart, phone_module.dart, session_module.dart, user_module.dart, superso_http_client.dart, superso_error.dart, common.dart, and the root superso_flutter_sdk.dart (example key spelling). Other service implementations and socket contracts are byte-identical.

- OAuth adds `OAuthStartResult`, `Pkce.generateCodeVerifier` and `Pkce.codeChallenge`, `OAuthModule.start`/`complete`, optional constructor `onSession` callbacks, and top-level signed-in state emission. `signInUrl` remains deprecated. Start/complete are POST `/auth/google|facebook/start|complete`, use PKCE, and force one transport attempt. App computes SHA-256 and owns browser/deep-link handling.
- Registration (top-level/email/session) and phone login accept optional metadata. `AuthUser` adds nullable role and metadata; `AuthProfile` and `UpdateProfileRequest` add metadata. Role is an owner label, not platform authorization. No SDK identity link/unlink/list API was introduced.
- Email change password becomes optional; server reauthentication rules still apply. Do not infer passwordless access from Dart nullability.
- User admin comments require exact `users:admin` scope plus action permission on a trusted backend (superseded in 0.6.0: a signed-in app admin allowed by users.* policies, or a trusted server key; legacy users:admin keys keep working — see the [authorization model](authorization.md)). The callable user-admin method set is unchanged; no role assignment method appears.
- `RequestOptions.disableRetry = false` adds a per-request override. Only explicitly opted-out calls force one attempt. GET/DELETE default retries remain in the shared transport.
- `SupersoError.backendCode` and `retryAfterSeconds` expose typed nullable details. They do not automatically retry or refresh.

Exact signatures and source lines are in [API](api/index.md); request body/decoder expressions are in [route inventory](../inventories/http-routes.json). New behavior has [local mocks](../examples/test/oauth_v052_test.dart); external provider login, delivery and server enforcement are not proven by mocks. Existing 0.5.1 evaluation reports are preserved historical records.
