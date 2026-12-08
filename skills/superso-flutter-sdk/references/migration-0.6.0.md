# Published 0.5.4 → 0.6.0

This comparison uses the exact two pub.dev archives (0.6.0 SHA-256 `36af7da0bf78cdf47338676331847522d08ecbf4a035485222874c3d4c8bd2c0`, 204,186 bytes, published 2026-12-08T13:55:01Z, release repository commit `a2f236e`). Thirteen library files changed and one was added (`lib/src/auth/device_module.dart`); the published `lib/` is byte-identical to the canonical source. Requires a backend with the authorization layer (ARCH-08). Pin `superso_flutter_sdk: 0.6.0`.

## Breaking

- **Strict base URL:** a `baseUrl` without an API version segment (`https://api.superso.live`) throws `ConfigurationError` (a `ValidationError`) instead of logging a warning, and payment/Stripe requests no longer get `/v1` added. Use `baseUrl: 'https://api.superso.live/v1'` with one client for every module. `allowUnversionedBaseUrl: true` (on `Superso`/`SupersoConfig`) is only for a reverse proxy that adds the version itself; the base is then used exactly as given.
- **Removed:** `notification.queue.get/history/statistics/worker` and `notification.logs()` (dashboard-only; they never reached an SDK route). `queue.list` and `queue.cancel` remain.
- **Typed errors:** 403 `POLICY_DENIED` → `PolicyDeniedError`, 403 `TRUSTED_KEY_REQUIRED` → `TrustedKeyRequiredError` (both `PermissionError`), 401 `MISSING_ACCESS_TOKEN` → `UserTokenRequiredError` (an `AuthenticationError`). `on PermissionError`/`on AuthenticationError` handlers keep working; only exact `runtimeType` comparisons change. `errorFromResponse` takes an optional fourth `backendCode` argument.

## Added

- `auth.users.create(CreateUserRequest(email:, phone:, fullName:, password:, metadata:))` → `POST /users`, for a signed-in app admin allowed by the project's `users.create` policy or a trusted server key (legacy `users:admin` keys keep working); never a public key in a client app. Without a non-empty `email` or `phone` it fails with `ValidationError` before any request.
- `auth.devices.list()`, `trust(id)`, `untrust(id)` (`/auth/devices*`, signed-in user) and `AuthDevice`.
- `PolicyDeniedError.policy`, `AuthorizationErrorCodes` (+ `all`), `isAuthorizationPolicyError(error)`, `backendCodeOf(error)`. Typed errors pass through Notification, Storage, AI and Payment wrappers; `POLICY_UNAVAILABLE` (503) passes every wrapper (Media included) as `ServerError`; Media also passes `PermissionError` through. Notification/AI/Storage errors keep `backendCode` when re-wrapped.
- Inbox: `readAll`, `archiveAll`, `deleteAll` take an optional `userId`; omit it for the signed-in user. Another user's id → `PermissionError` with `FORBIDDEN_USER`; key-only `listAll()` → `TrustedKeyRequiredError`; enforced projects without a token → `UserTokenRequiredError`.

## Migration steps

1. One client with the versioned base.
2. Remove queue/logs calls (use the dashboard).
3. Sign users in before inbox calls and drop `userId`; keep it only on your server with a trusted key.
4. Move user administration to signed-in app admins (users.* policies) or your server (trusted key); catch `PolicyDeniedError`.
5. Ask the project owner to set role collections, rules and policies, then switch report-only services to enforced. See the [authorization model](authorization.md).

Inventory deltas: root exported names 338 → 347 (`AuthDevice`, `AuthorizationErrorCodes`, `CreateUserRequest`, `DeviceModule`, `PolicyDeniedError`, `TrustedKeyRequiredError`, `UserTokenRequiredError`, `backendCodeOf`, `isAuthorizationPolicyError`; none removed); explicit callables 1,045 → 1,055 (15 added, 5 removed queue/logs methods); shipped libraries 52 → 53; direct HTTP sites 195 → 199; fixed dispatch rows 247 → 251 plus one dynamic CDN row; unique fixed endpoints 244 → 248 (`POST /users`, `GET /auth/devices`, `POST`/`DELETE /auth/devices/:id/trust`).
