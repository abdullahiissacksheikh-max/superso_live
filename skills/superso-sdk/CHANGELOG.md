# Skill changelog


## SDK 0.8.0 / skill revision 2 — 2026-12-24 (skill-only correction; SDK version unchanged)

- Independent review corrections: the [media room event guide](references/media-events.md) listed only the 77 pre-0.8.0 events. It is now generated from the published declarations by the new `scripts/render-media-events.mjs` (105 names), which `verify.sh` runs and compares. All event declaration and helper source lines in `inventories/media-events.json` were refreshed to the 0.8.0 files (revision 1 kept 0.7.0 line numbers for the older events). The websocket aggregate was regenerated.
- The media WebSocket mock always dispatched all `MEDIA_EVENT_NAMES`; its hard-coded "77" log line now prints the real count (105), and [coverage](references/coverage.md) is corrected.
- SKILL.md now says id percent-encoding has the 0.8.0 media-route exceptions described in [media](references/media.md).

## SDK 0.8.0 / skill revision 1 — 2026-12-24

- Synchronized to the exact published `supersosdk@0.8.0` (archive SHA-256 `14d76620…8e9d`, SHA-1 `d01b2340…` equal to the registry shasum, integrity `sha512-swYUij7F…`, gitHead `9f61733`). Regenerated declaration, HTTP, package, version-diff, websocket and coverage inventories, API/HTTP catalogs and callable recipes (968/968 callable entries, 301 unique verb/path templates).
- Added availability statements: Auth, Database, Realtime and Storage were accepted against superso.live; **Functions and Media are NOT available on superso.live** (mandatory policy rule 11). Added [functions](references/functions.md), [management entrypoint](references/management.md) and [migration to 0.8.0](references/migration-0.8.0.md); storage reference covers `uploads.putPart/complete/abort` and `file.createToken`.
- Recorded a published 0.8.0 defect instead of hiding it: several new media routes insert ids without percent-encoding (media mock expects the shipped behavior; references/media.md warns to pass only Superso-issued ids).
- Mock counts: media REST 105 → 142 dispatches; 22/22 mocks pass. Previous 0.7.0 revisions and archives are unchanged.

## SDK 0.7.0 / skill revision 3 — 2026-12-09 (mandatory integration policy)

- Added [MANDATORY_INTEGRATION_POLICY.md](MANDATORY_INTEGRATION_POLICY.md) at the skill root (mandatory rules: Superso is the mandatory backend, official SDK only, no separate backend or other provider, no custom HTTP when an SDK method exists, never invent APIs, respect the authorization model, stop and file a gap report for missing capabilities, never expose trusted/privileged keys; named non-violations; decision checklist; gap-report template). Reading it is the mandatory first step in `SKILL.md` and is referenced from the frontmatter description and `references/INDEX.md`. Conflict check: the three private-notes paragraphs that suggested a trusted-server workaround now require a gap report and owner approval; no raw-HTTP or alternative-provider guidance existed. SDK version and package unchanged.

## SDK 0.7.0 / skill revision 2 — 2026-12-09

- Correction after independent review (SDK version and package unchanged): only `preferences.listAll()` (`GET /preferences/all`) is project-wide and needs a trusted server key. `preferences.list()` (`GET /preferences`) is scoped to the signed-in user and returns that user's single record; key-only without a user token → 401 `MISSING_ACCESS_TOKEN` when enforced (report-only: continues, logged), and a trusted key with no user token may list project-wide. The published 0.7.0 package README/CHANGELOG/JSDoc still carry the older wording; the skill is the corrected statement. Revision 1 wording is superseded.
- Added exact `dist/src/notification/*.js` source lines for the eight new endpoint rows in the notifications reference.

## SDK 0.7.0 / skill revision 1 (superseded by revision 2 for the `preferences.list` wording) — 2026-12-09

- Synchronized to the exact published `supersosdk@0.7.0` (archive SHA-256 `e3b6ab33…43e`, registry integrity `sha512-IZDml1JF…`, gitHead `395ee80`); regenerated declaration, HTTP, coverage and callable-recipe inventories (799 root names, 873 callables, 261 dispatch rows, 256 unique HTTP templates, 8 deep-only) and the package/version-diff inventories (717 files; 43 changed paths, all under `dist/src/notification/` plus README/CHANGELOG/package.json).
- New: `notification.queue.retry`, `preferences.categories/languages/preview`, `getEventTemplates` / `testEvent` (really delivers unless `dry_run: true`) and `notification.channels.list/get` (`NotificationChannelsModule`); optional `userId` on `preferences.get/update/reset` and `devices.register/list` (token-bound; `FORBIDDEN_USER`, device 404, 415); project-wide `preferences.listAll` needs a trusted server key (revision 1 also wrongly said `list`; corrected in revision 2); earlier `deviceId` validation. The four backend alias routes (`PUT /events/:id`, `PUT /events/:id/templates`, `GET /inbox/users/:id`, `GET /preferences/users/:id`) are documented as intentionally not SDK methods.
- Backend behaviour now live (Production `b101644`), documented without SDK change: payment reads need the user's token or a trusted / `payments:server` key (public key alone → 404; invalid bearer on purchase still ignored, refresh tokens before paying); owner-ruled realtime subscriptions for signed-in users; peer-admin protection (`PROTECTED_TARGET`); dashboard and end-user tokens are not interchangeable.
- New [migration to 0.7.0](references/migration-0.7.0.md) and version delta; 0.6.0 content kept as historical where labelled. Examples/mocks: recipes for the new calls, a new notification mock test (22/22 mock tests).

## SDK 0.6.0 / skill revision 1 — 2026-12-08

- Synchronized to the exact published `supersosdk@0.6.0` (archive SHA-256 `0c516364…5510b2db6`, registry integrity `sha512-BqHsHNe/…`, gitHead `03c3b2d`); regenerated declaration, HTTP, coverage and callable-recipe inventories (789 root names, 861 callables, 253 dispatch rows, 248 unique HTTP templates, 8 deep-only) and the package/version-diff inventories (713 files; 67 changed paths).
- Breaking guidance: strict versioned base URL (`ConfigurationError`; `allowUnversionedBaseUrl` only for version-adding proxies), removed queue/logs methods, typed policy errors and `err.name` change.
- New: `auth.users.create`, `auth.devices`, `PolicyDeniedError`/`TrustedKeyRequiredError`/`UserTokenRequiredError`, `AuthorizationErrorCodes`, `isAuthorizationPolicyError`, token-bound inbox (`FORBIDDEN_USER`, `USER_ID_REQUIRED`).
- New references: [authorization model](references/authorization.md) (application-owned role collections, owner/owner_field/role/any/all, dashboard locations, trusted server keys with Allowed IPs, report-only vs enforced, role-only ≠ admin-only) and [migration to 0.6.0](references/migration-0.6.0.md). All `users:admin`-only guidance (including the coverage generator) replaced by "a signed-in app admin allowed by users.* policies, or a trusted server key; legacy users:admin keys keep working".
- Examples/mocks: `createUserAsAdmin`, `trustCurrentDevice`, inbox batch calls without `userId`, typed-error and strict-base assertions.

## SDK 0.5.4 / skill revision 1 — 2026-12-08

- Synchronized to the exact published `supersosdk@0.5.4` (archive SHA-256 `789d6fd3…10fb7fca`, registry integrity `sha512-c5eJM+xY…`, gitHead `01c3c63`); regenerated declaration, HTTP, coverage and callable-recipe inventories (781 root names, 858 callables, 249 dispatch rows, 244 unique HTTP templates, 8 deep-only) and the package/version-diff inventories (713 files; 56 changed paths, payment only).
- Payments: trusted `order: { collection, docId }` amounts (amount optional with an order; write-protected collection or `422 ORDER_NOT_PAYABLE`), `options.idempotencyKey` → `Idempotency-Key`, automatic per-call Stripe refund key, `PaymentResult.idempotentReplay`, `referenceId` de-duplication, `PaymentErrorCodes` via `backendCode`, `PurchaseError` real status.
- Security: refunds, reversals, commit, cancel and Stripe capture/cancel/refund are server-only (`payments:server`, `403 TRUSTED_KEY_REQUIRED`); example shows purchase-on-client / refund-on-server; ownership-scoped reads and deprecated key-only reads; Stripe webhook endpoint is merchant-configured, not an SDK call.
- Payments mock extended (order wire, idempotency headers, replay flag, backend codes, validation).

## SDK 0.5.3 / skill revision 1 — 2026-12-08

- Synchronized to the exact published `supersosdk@0.5.3` (archive SHA-256 `5539caa1…25fe0e2`, gitHead `7bcd397`); regenerated declaration, HTTP, coverage and callable-recipe inventories (858 callables, 249 dispatch rows, 244 unique HTTP templates).
- One client for every module with `SUPERSO_BASE_URL=https://api.superso.live/v1` and `SUPERSO_API_KEY`; removed the origin-only/separate payment client guidance. Payment and Stripe paths are relative to the versioned base; the payment mock asserts `/v1/payment/gateway`.
- Documented base URL validation (`ConfigurationError`, unversioned deprecation warning), id percent-encoding/rejection, payment `referenceId`/`invoiceId` requirements, caller signal plus timeout, and the real error envelope (`backendCode`, `retryAfterSeconds`, new `requiredPermission`).
- Marked `notification.queue.get/statistics/worker/history` and `notification.logs()` as deprecated dashboard-only methods that reject with `UnsupportedOperationError`; removed them from recipes and added a no-request mock.
- Extractor recognizes `encodeSegment(...)` path parameters. `users:admin` guidance is unchanged for 0.5.3.

## SDK 0.5.2 / skill revision 1 — 2026-12-07

- Rebuilt exact published declaration, runtime export and HTTP inventories; retained useful 0.5.1 service guides and local mock suites after reviewing the distribution delta.
- Added OAuth redirect start/complete with PKCE S256; deprecated unusable signIn navigation guidance.
- Updated metadata, role label, phone-only email change, users:admin and backend error policy guidance.
- Added per-callable coverage/usage recipes, exact denominators, portable offline verification and distribution checksum metadata.
- Preserved prior reports as labeled historical evidence; no global installation or live provider verification performed.
