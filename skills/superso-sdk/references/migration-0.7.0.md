# Migrating to supersosdk 0.7.0

0.7.0 (npm gitHead `395ee80cb61c3e909e03196db0f4270d29fd8445`) is an additive minor release with no breaking SDK API changes: eight new notification methods plus optional `userId` on user-scoped notification calls. Pin it with `npm install --save-exact supersosdk@0.7.0`. Everything in [migration to 0.6.0](migration-0.6.0.md) still applies when upgrading from 0.5.x.

## What changes in your code

1. **Optional user ids (source-compatible).** `preferences.get(params?)`, `preferences.update(request?)`, `preferences.reset(request?)`, `devices.register(request)` (`device_token` and `platform` stay required) and `devices.list()` no longer require `user_id`; the SDK sends it only when given. In an app with a signed-in user, delete the `user_id` arguments: the backend takes the user from the access token. A different `user_id` is 403 `FORBIDDEN_USER`, another user's device is 404. Only a trusted server key (with no user token) may name a user. Apps that still pass their own id keep working.
2. **Only `preferences.listAll()` needs a trusted server key.** `listAll()` (`GET /preferences/all`) is the project-wide listing (403 `TRUSTED_KEY_REQUIRED` otherwise). `preferences.list()` (`GET /preferences`) is scoped to the signed-in user and returns that user's single record; a key-only call without a user token gets 401 `MISSING_ACCESS_TOKEN` in an enforced project (report-only: continues, logged), and a trusted key with no user token may list project-wide. With a user token prefer `preferences.get()`. The published 0.7.0 package README/CHANGELOG/JSDoc still call `list()` project-wide; this skill is the corrected statement.
3. **New methods** (all server-checked; see [notifications](notifications.md)): `notification.queue.retry(id)`, `preferences.categories(userId?)`, `preferences.languages()`, `preferences.preview(request?)`, `notification.getEventTemplates(id)` (alias `events.templates`), `notification.testEvent(id, request)` (alias `events.test`) and `notification.channels.list()` / `.get(channel)` (`NotificationChannelsModule`). `testEvent` **really delivers** unless you pass `dry_run: true`; the backend does not default it. `queue.retry` and `testEvent` need the `notifications.send` policy for the signed-in user or a trusted server key.
4. **Earlier validation.** `devices.update('')` / `devices.unregister('')` now throw `ValidationError` before any request (previously an asynchronous `ProviderError`); `id`, `channel` and `recipient_id` of the new methods are validated the same way.
5. **Not added on purpose.** The backend aliases `PUT /events/:id`, `PUT /events/:id/templates`, `GET /inbox/users/:id` and `GET /preferences/users/:id` are not SDK methods. Keep using `updateEvent`, `mapTemplates`, `inbox.list({ user_id })` and `preferences.get({ user_id })`.

## Backend behaviour now live (Production `b101644`), independent of the SDK version

- **Payments:** reading a user's payment needs that user's token, a trusted / `payments:server` key, or a signed-in user allowed by `payments.merchant`; a public key without a user token gets 404. An invalid or expired bearer on purchase is still ignored (the payment is unowned) — refresh tokens before paying.
- **Realtime:** signed-in users may subscribe to owner-ruled collections and receive only their documents' events; anonymous subscriptions are refused.
- **Policy admins** cannot modify peer admins (403 `PROTECTED_TARGET`); use a trusted server key.
- **Tokens:** dashboard tokens and end-user tokens are not interchangeable; SDKs treat tokens as opaque, so no app change.
- Report-only projects still enforce `FORBIDDEN_USER`, `TRUSTED_KEY_REQUIRED` on project-wide preferences for signed-in callers and the 415; key-only calls with no user token follow the project's enforcement mode.

## Checklist

- Search for `preferences.*({ user_id` and `devices.*({ user_id` in app code and drop the id for signed-in users.
- Move `preferences.listAll()` and any `testEvent`/`queue.retry` automation to your server with a trusted key.
- Re-run your type check: parameters became optional only; no type was removed.
