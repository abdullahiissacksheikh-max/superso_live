# Migrating to supersosdk 0.6.0

0.6.0 (npm gitHead `03c3b2d`) requires a backend with the authorization layer (ARCH-08). Pin it with `npm install --save-exact supersosdk@0.6.0`.

## Breaking changes

1. **Strict versioned base URL.** `new Superso({ baseUrl })` throws `ConfigurationError` when the base has no API version segment. Use exactly two settings, `SUPERSO_BASE_URL=https://api.superso.live/v1` and `SUPERSO_API_KEY`, and **one** client for every module; delete any second payment-only client. Only a reverse proxy that adds the version itself may set `allowUnversionedBaseUrl: true`; its base is then used exactly as given (no `/v1` added anywhere).
2. **Removed methods.** `notification.queue.get()`, `.statistics()`, `.worker()`, `.history()`, `notification.logs()` and the `LogsModule`/`ILogsModule` exports are gone (dashboard-only; they never had an SDK route). Delete the calls; `queue.list()` and `queue.cancel()` remain.
3. **Typed authorization errors.** 403 `POLICY_DENIED` → `PolicyDeniedError`, 403 `TRUSTED_KEY_REQUIRED` → `TrustedKeyRequiredError`, 401 `MISSING_ACCESS_TOKEN` → `UserTokenRequiredError`. They extend `PermissionError`/`AuthenticationError`, so `instanceof` checks keep working, but `err.name` changes and notification/storage/AI/payment wrappers no longer re-wrap them (e.g. not `InboxError`/`PaymentGatewayError`). Compare with `instanceof` or `err.backendCode`, never `err.name`.

## New

- `auth.users.create({ email?, phone?, fullName?, password?, metadata? })` → `POST /users`. Needs an email or phone (`ValidationError` before any request). Allowed for a signed-in app admin allowed by the project's `users.create` policy, or a trusted server key on your server; never a public key in a client app.
- `auth.devices.list()`, `.trust(id)`, `.untrust(id)` for the signed-in user's own devices (`AuthDevice`).
- `PolicyDeniedError.policy`, `TrustedKeyRequiredError`, `UserTokenRequiredError`, `AuthorizationErrorCodes`, `isAuthorizationPolicyError()`.
- Inbox ownership: with a signed-in user the backend takes the inbox owner from the token. `inbox.readAll()`, `archiveAll()`, `deleteAll()` take an optional `userId`; drop it in apps. Another user's id → 403 `FORBIDDEN_USER` (stays an `InboxError` in JS; check `backendCode`); no user at all → 400 `USER_ID_REQUIRED`; `listAll()` without a trusted key → `TrustedKeyRequiredError`.

## Behaviour now decided by project policy

User administration (`auth.users.*`): a signed-in app admin allowed by the project's `users.*` policies, or a trusted server key; legacy `users:admin` keys keep working. Notification send/broadcast/trigger/schedules (`notifications.send`), storage writes/management (`storage.write`, `storage.manage`), AI chat (`ai.chat`), collection rename/delete (`database.manage`) and payment refunds/captures (`payments.merchant`, or a trusted/`payments:server` key) follow the same pattern. Existing projects stay report-only for notifications, storage and AI until the owner switches each service to enforced. Read the [authorization model](authorization.md).

## Checklist

1. Base URL ends in `/v1`; one client.
2. Remove queue/logs calls.
3. Replace `err.name` comparisons; handle `PolicyDeniedError` and `UserTokenRequiredError`.
4. Sign users in before inbox calls and drop `userId` in apps.
5. Move user administration to signed-in app admins (policies) or your server (trusted key).
6. Ask the project owner to define role collections, rules and policies, then switch services to enforced.
