# Defect register — AUDIT-01

Audit date 2026-12-08. Backend source: `main` at `69b62a4` (the same commit Production runs, see [PRODUCTION_VERIFICATION](PRODUCTION_VERIFICATION.md)). JS SDK: published npm `supersosdk@0.5.2` (gitHead `d2ef19d`, integrity verified), local `supersosdk/src` builds byte-identical JavaScript and declarations. Flutter SDK: published pub.dev `superso_flutter_sdk@0.5.2` (archive SHA-256 `e51c86f4…582c59d` verified); its `lib/` is byte-identical to the local `superso_flutter_sdk/lib`. File:line references point at the local sources, which match the published artifacts.

Severity: **Critical / High / Medium / Low / Info**. Classification uses the owner's eight categories. "Review" is the independent AI review outcome recorded in [INDEPENDENT_QA_REPORT](INDEPENDENT_QA_REPORT.md).

## Summary

| ID | Severity | Title | Classification | Scope | Review |
|---|---|---|---|---|---|
| AUD-001 | High | JS payment module sends `/v1/v1/payment/…` and `/v1/v1/stripe/…` | confirmed defect; parity gap | JS 0.5.2 only | confirmed, re-run identical (B) |
| AUD-002 | Medium | Official JS skill and mocks codify the `/v1/v1` defect and recommend a second SDK instance | doc inconsistency | JS skill r1 | confirmed (B) |
| AUD-003 | High | Miftax "Payment gateway status unavailable (Superso: `baseUrl` is required…)" | SDK origin confirmed; Miftax-side link unverified hypothesis | SDK constructor + Miftax | confirmed with correction: SDK origin confirmed, JS attribution inferred (B) |
| AUD-004 | High | Miftax admin features get 403: client keys lack `users:admin`, and the dashboard can no longer issue it | correct behavior + architecture gap | backend, dashboard | confirmed with wording correction (A) |
| AUD-005 | Medium | No application-admin authorization model (user JWT + owner-granted capability) | architecture gap | backend | confirmed (A) |
| AUD-006 | High | Payment mutations (refund, reversal, capture, cancel, commit, purchase) need only an ordinary `write` key | security risk | backend payment/stripe | confirmed; understated, widened (A) |
| AUD-007 | Medium | WaafiPay operations have no server-side idempotency | architecture gap | backend payment | confirmed (A) |
| AUD-008 | Medium | Four notification-queue methods call routes that do not exist on the SDK router | confirmed defect | both SDKs | confirmed with correction: 5 methods (B) |
| AUD-009 | Medium | Flutter `inbox.click` sends `PATCH`; backend accepts `POST` only | confirmed defect; parity gap | Flutter 0.5.2 | confirmed; citation corrected (B) |
| AUD-010 | Low | JS `auth.users.get/update/delete` interpolate the id unencoded | confirmed defect; parity gap | JS 0.5.2 | confirmed (B) |
| AUD-011 | Low | `baseUrl` validation only rejects empty values; an unversioned base silently drops `/v1` | architecture gap | both SDKs | confirmed (B) |
| AUD-012 | Low | WebSocket handshakes carry the API key and access token in the query string | security risk (intentional limitation) | both SDKs + backend | confirmed with addition (A) |
| AUD-013 | Low | 403 errors surface a generic `PERMISSION_ERROR`; the backend's `INSUFFICIENT_PERMISSIONS` and `required_permission` are only in `details` | doc inconsistency / DX | both SDKs | confirmed (B) |
| AUD-014 | Low | Payment API shape differs between SDKs (nested vs flat Stripe, polling helpers) | parity gap | both SDKs | confirmed (B) |
| AUD-015 | Low | 23 SDK routes have no method in either SDK | parity gap | both SDKs | count disputed and corrected 28→23 (B) |
| AUD-016 | Low | `referenceId` is optional client-side but required by the backend for purchase/preauthorize/HPP | confirmed defect | both SDKs | confirmed; citations added (B) |
| AUD-017 | Medium | Status documents disagree with Production (69b62a4 deployed; `users:admin` described as undeployed) | doc inconsistency | docs | confirmed; citations corrected (A) |
| AUD-018 | Low | Production binary reports `vcs.modified=true` (untracked build artifacts in the VPS source tree) | release hygiene (doc inconsistency) | Production | not verifiable by reviewer (Production); author-verified |
| AUD-019 | Low | Cross-project `PATCH /v1/users/:id` returns 422 before the project lookup instead of 404 | confirmed defect (minor) | backend | symptom confirmed, root cause corrected (A) |
| AUD-020 | Info | Stale Dart sources (52 tracked files) inside the JS SDK repository | release hygiene | JS repo | confirmed (B) |
| AUD-021 | Info | Local JS SDK Git history does not contain the published gitHead `d2ef19d` | doc inconsistency (provenance) | JS repo | confirmed (B) |
| AUD-022 | Low | Stripe refund idempotency key `refund_`+`order_id` blocks or replays a second partial refund for the same order | architecture gap (inferred, not live-tested) | backend stripe | found by review A |

Counts: 22 findings — High 4 (AUD-001, 003, 004, 006), Medium 6 (002, 005, 007, 008, 009, 017), Low 10 (010-016, 018, 019, 022), Info 2 (020, 021). Confirmed defects (incl. minor): 7 (AUD-001, 008, 009, 010, 016, 019, plus the SDK-side origin in AUD-003). Security risks: 2 (AUD-006, AUD-012). Architecture gaps: 4 (AUD-004 part, 005, 007, 011). Parity gaps: 5 (AUD-001, 009, 010, 014, 015). Doc inconsistencies: 5 (AUD-002, 013, 017, 018, 021). Unverified hypothesis: 1 (Miftax-side part of AUD-003).

---

## AUD-001 — JS payment module duplicates `/v1`

- **Severity:** High. Every payment call made with the documented base URL fails with 404.
- **Classification:** confirmed defect (JS 0.5.2); parity gap (Flutter is correct).
- **Commit:** published `supersosdk@0.5.2` (gitHead `d2ef19d`); local source `supersosdk` `c38c244`.
- **Location:** 19 request paths in `supersosdk/src/payment/`: `gateway.ts:34`, `purchase.ts:17`, `reversal.ts:17`, `preauthorize.ts:18`, `commit.ts:17`, `cancel.ts:17`, `status.ts:18`, `transactions.ts:32`, `hpp.ts:30`, `hpp.ts:51`, `payment-intents.ts:29,49,61,74`, `customers.ts:31,48`, `setup-intents.ts:30`, `checkout.ts:39`, `refunds.ts:31`. All other modules use unversioned paths (`/auth/login`, `/database/…`) and `SupersoConfig.resolveUrl` (`src/config/SupersoConfig.ts:100-104`) prefixes the configured base, which the README (`supersosdk/README.md:39,54`) and the constructor doc (`SupersoConfig.ts:10`) say must include `/v1`.
- **Reproduction:** `node audits/superso_core_sdk_architecture/evidence/js_url_harness.mjs <extracted published package>` (fetch intercepted; no network).
- **Evidence (sanitized):** base `https://api.superso.live/v1` → `GET https://api.superso.live/v1/v1/payment/gateway`, `POST …/v1/v1/payment/purchase`, `POST …/v1/v1/stripe/payment-intents` (19/19 payment and Stripe endpoints). Same with a trailing slash and with `http://localhost:8081/v1`. With an unversioned base `https://api.superso.live`, payment is correct but every other module loses `/v1` (`POST https://api.superso.live/auth/login`). Flutter with `…/v1`: `GET https://api.superso.live/v1/payment/gateway` (correct). Production: `GET /v1/v1/payment/gateway` → 404 `Cannot GET /v1/v1/payment/gateway`; `GET /v1/payment/gateway` → 401 `MISSING_API_KEY` (route exists).
- **Root cause:** the payment and Stripe modules were written with absolute `/v1/...` paths while the shared client contract is "versioned base + unversioned path". No JS payment test exists (`supersosdk/tests/` has no payment file), so the contract break was never exercised.
- **Recommendation:** 0.5.3 patch: change the 19 literals to `/payment/…` and `/stripe/…`; add a URL-contract test that asserts no request URL contains `/v1/v1` for every module. See [PROPOSED_IMPLEMENTATION_PLAN](PROPOSED_IMPLEMENTATION_PLAN.md).

## AUD-002 — Skill and mocks codify AUD-001

- **Severity:** Medium. **Classification:** doc inconsistency.
- **Location:** `skills/superso-sdk/references/payment-gateways.md:7` (tells integrators to use an origin without `/v1` for payment and "a separate `Superso` instance" for the other modules), `skills/superso-sdk/references/troubleshooting.md:4`, `skills/superso-sdk/scripts/payments-mock.mjs:57` (mock asserts `GET /v1/v1/payment/gateway`). `docs/payment-gateways/stripe.md:283,351` shows raw-HTTP examples with `$baseUrl/v1/...` (origin convention), unlike the SDK convention.
- **Evidence:** text quoted in [JAVASCRIPT_SDK_FULL_AUDIT](JAVASCRIPT_SDK_FULL_AUDIT.md#skill-and-documentation-findings).
- **Root cause:** the SDK-SKILLS mission documented the published behavior faithfully ("published artifacts are authoritative") instead of raising it as a defect; the workaround then became guidance.
- **Recommendation:** skill revision 2 after 0.5.3: remove the two-instance workaround, state one versioned base for all modules, update the mock. Keep a short note for 0.5.2 users.

## AUD-003 — Miftax "Payment gateway status unavailable (Superso: `baseUrl` is required to initialize the SDK.)"

- **Severity:** High for Miftax payments. **Classification:** SDK origin confirmed; the Miftax-side cause is an **unverified hypothesis** (Miftax source is outside the authorized workspace and was not read).
- **Location:** the inner string is thrown only by `new SupersoConfig()` when `baseUrl` is falsy: JS `supersosdk/src/config/SupersoConfig.ts:33-35` (called from `supersosdk/index.ts:47`, i.e. `new Superso({...})`); Flutter `superso_flutter_sdk/lib/src/config/superso_config.dart:190-194` (Flutter's `ValidationError.message` is the same bare text; only `toString()` appends `(code: VALIDATION_ERROR)` (`superso_error.dart:69-73`), so attributing the Miftax text to the JS SDK rather than Flutter is an inference — Miftax display code not inspected). The outer text "Payment gateway status unavailable (…)" appears in no Superso backend, SDK, dashboard, docs or skill file (`rg` over all of them: 0 matches), so it is Miftax's own wrapper.
- **Reproduction:** harness `init` cases: `new Superso({ baseUrl: '' | undefined | null })` → `Error: Superso: \`baseUrl\` is required to initialize the SDK.`; no request is sent.
- **Evidence chain:** (1) the error is raised synchronously during construction, before any HTTP call, so the backend, CORS, API keys and WaafiPay are not involved; (2) the official JS skill tells integrators to build a second, payment-only `Superso` instance with an unversioned origin (AUD-002); (3) a second instance needs a second base-URL setting; (4) if that setting is missing at runtime (for example a build-time variable not defined in the Miftax production build, or a server variable read in a browser bundle), the construction throws exactly this message. Steps 3-4 are inference.
- **Unrelated errors kept separate:** Miftax's 403 "This operation is not permitted" is AUD-004; CORS/allowed-domain rejections were fixed in PLAT-01 and are not involved (no request leaves the SDK).
- **Recommendation:** Miftax (owner action, not done here): check how the Miftax payment code constructs its Superso client and which variable supplies `baseUrl`; after 0.5.3, use one client with `https://api.superso.live/v1`. Superso: AUD-001 fix removes the reason for a second instance.

## AUD-004 — Miftax admin features return 403 with read/write/delete keys

- **Severity:** High (blocks Miftax's student/teacher directory, search, pending approvals, account management and complimentary-premium flows). **Classification:** backend behavior correct as designed; architecture/product gap in key issuance.
- **Location:** `backend/internal/modules/extauth/routes/extauth_routes.go:147-155` (`/v1/users/*` = action key + `PrivilegedUserKey()`); `backend/internal/modules/extauth/middleware/apikey.go:107-123` (exact `users:admin` required); `backend/internal/modules/apikey/policy/policy.go` `HasPermission` (only read/write/delete ranked, so `users:admin` alone is not an action permission); dashboard `frontend/src/components/api-keys/EditApiKeyModal.tsx:259` and tests `frontend/tests/api-keys/ui/ui.test.tsx:126-156` (since `afa2c87`, the dashboard no longer offers `users:admin` for new or edited keys; an existing grant is preserved).
- **Reproduction:** Go authorization matrix (scratch copy, disposable PostgreSQL), see [USERS_ADMIN_AUTHORIZATION_AUDIT](USERS_ADMIN_AUTHORIZATION_AUDIT.md).
- **Evidence:** read, write and read/write/delete client keys → `403 INSUFFICIENT_PERMISSIONS` on the five `/v1/users/*` routes exercised (list, get, patch, disable, enable; `DELETE /v1/users/:id` with an ordinary key is 403 by static reading of `extauth_routes.go:155` and the existing `TestUserAdministrationRequiresExplicitServerScope`), with or without a student, teacher-role or admin-role user JWT; `users:admin` alone → 403; `read,write,delete,users:admin` → 200. The response body is `"API key does not have the required permission"` with `details.required_permission = "users:admin"`; the text "This operation is not permitted" exists nowhere in Superso, so Miftax maps the 403 to its own message.
- **Root cause:** AUTH VNEXT (`1827f09`, released in 34d0d57) made user administration a server-only scope; PLAT-01 (`afa2c87`) then hid the scope from the dashboard, so the owner has no UI to issue the key Miftax needs. Miftax still calls `/v1/users/*` with an ordinary key (from its browser or server path; not inspected).
- **Recommendation:** minimum secure correction in [USERS_ADMIN_AUTHORIZATION_AUDIT](USERS_ADMIN_AUTHORIZATION_AUDIT.md#recommendation).

## AUD-005 — No application-admin authorization model

- **Severity:** Medium. **Classification:** architecture gap.
- **Location:** `backend/internal/modules/auth/model/user.go:23` (`Role` is an "owner-managed label; does not grant API permissions"); `UserAuthMiddleware` (`extauth/middleware/userauth.go:22-45`) sets only `user_id`/`session_id`; no `/v1` middleware reads a role or capability.
- **Evidence:** matrix rows "client key + admin-role JWT" identical to "client key + student JWT" (403 on `/v1/users/*`).
- **Root cause:** the platform has two principals for `/v1` (project key, end user) and none for "an end user the owner trusts to administer other end users".
- **Recommendation:** design (ADR) an owner-granted, revocable capability bound to the user record and enforced server-side; never derive it from the free-text role label or from metadata the user can edit.

## AUD-006 — Payment mutations need only an ordinary `write` key

- **Severity:** High. **Classification:** security risk.
- **Location:** `backend/internal/modules/payment/sdk/routes/sdk_payment_routes.go:48-63` (purchase, reversal, refund, preauthorize, commit, cancel, hpp/purchase: `writeKey()`; transaction, status: `readKey()`); `backend/internal/modules/stripe/sdk/routes/sdk_routes.go` (payment-intent create/capture/cancel, refund: `writeKey()`). No user JWT, no ownership binding, no server-only scope.
- **Evidence:** static; `write` is the same permission the public sign-up/login routes require (`extauth_routes.go:93-99`), so any browser application that can register users ships a key that can also refund, reverse, commit or cancel. WaafiPay `Reversal`, `Commit`, `Cancel` and `Refund` (`payment_service.go:612-640` and later operations) never look up a local transaction: the caller-supplied `transaction_id`/`reference_id` and amount go straight to WaafiPay with the merchant credentials, so the reach is **any transaction on the project's WaafiPay merchant account, including ones not created through Superso, with no local refund-amount check**. Stripe refund likewise takes a client-supplied `stripe_payment_intent_id` (`stripe/dto/dto.go:160`). Transactions can be read by id or reference with a read key. No handler check or rate limiter restricts this (`main.go` registers only recover and CORS globally) — review A finding. Allowed Domains (PLAT-01) restrict browsers by Origin but not non-browser clients, which can send any Origin.
- **Root cause:** the payment SDK routes were designed for trusted servers but share the key classes used by client applications.
- **Recommendation:** add a server-only `payments:server` (or reuse the privileged-scope pattern) for refund/reversal/capture/cancel/commit; consider binding purchase/status to an authenticated end user. Requires backend change, migration of keys, SDK documentation; no SDK signature change.

## AUD-007 — WaafiPay operations are not idempotent

- **Severity:** Medium. **Classification:** architecture gap.
- **Location:** `backend/internal/modules/payment/migrations/001_payment_gateways.sql:76-78` (non-unique index on `(project_id, reference_id)`); `backend/internal/modules/payment/service/payment_service.go:530-560` (purchase requires `reference_id` but never checks for an existing transaction). Stripe uses `order_id` idempotency keys (`backend/internal/modules/stripe/client/client.go:74,315`).
- **Evidence:** static. A retried purchase with the same `reference_id` is sent to WaafiPay again. Both SDKs do not retry POST automatically (Flutter `RetryPolicy` retries idempotent verbs only; JS has no retry), so duplicates come from application retries.
- **Recommendation:** unique `(project_id, operation, reference_id)` or an `Idempotency-Key` header with stored result replay. Backend + migration (owner approval).

## AUD-008 — Phantom notification-queue methods (both SDKs)

- **Scope corrected after review B:** four routes, **five methods per SDK** — `notification.logs()` also calls `GET /notifications/queue/history` (JS `src/notification/logs.ts:31`; Flutter `notification_module.dart:1596`).

- **Severity:** Medium. **Classification:** confirmed defect.
- **Location:** SDK router registers only `GET /v1/notifications/queue`, `POST /queue/:id/retry`, `DELETE /queue/:id` (`backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go:149-151`). `statistics`, `worker`, `history` and `GET /queue/:id` exist only on the owner router (`backend/internal/modules/notification/routes/notification_routes.go:95-98`, dashboard JWT). Both SDKs call them on `/v1` (JS `supersosdk/src/notification/queue.ts`, `logs.ts:31`; Flutter `lib/src/notification/notification_module.dart:851` history, `:866-875` get, `:878-885` statistics, `:888-895` worker, `:1596` logs).
- **Evidence:** Production `GET /v1/notifications/queue/statistics` → `405 Method Not Allowed` (matches `DELETE /queue/:id`); parity script lists the four calls with no SDK route.
- **Recommendation:** either expose read-only queue endpoints on the SDK router with an explicit scope, or deprecate the four methods in 0.5.3 (documented as owner-only). Both SDKs + both skills.

## AUD-009 — Flutter inbox click verb

- **Severity:** Medium. **Classification:** confirmed defect; parity gap.
- **Location:** backend `POST /v1/notifications/inbox/:id/click` (`sdk_notification_routes.go:129`); Flutter sends `PATCH` (`superso_flutter_sdk/lib/src/notification/notification_module.dart:189-190`, `_item('PATCH', id, '/click')`); JS sends `POST` (`supersosdk/src/notification/inbox.ts:124`).
- **Evidence:** Production `PATCH /v1/notifications/inbox/x/click` → 405; `POST` → 401 `MISSING_API_KEY` (route exists).
- **Recommendation:** Flutter 0.5.3 patch: use POST; add a verb test.

## AUD-010 — JS user-admin ids not encoded

- **Severity:** Low. **Classification:** confirmed defect; parity gap.
- **Location:** `supersosdk/src/auth/user.ts:26,31,36` (`` `/users/${id}` ``). Flutter encodes (`superso_flutter_sdk/lib/src/auth/user_module.dart:38,49,58`).
- **Evidence:** harness: JS `users.get('../auth/me')` → `GET …/v1/users/../auth/me` (a fetch client normalizes this to `/v1/auth/me`); `users.get('a?b#c')` → `GET …/v1/users/a?b#c`. Flutter: `…/v1/users/..%2Fauth%2Fme`.
- **Recommendation:** `encodeURIComponent(id)` in 0.5.3.

## AUD-011 — Weak `baseUrl` validation

- **Severity:** Low. **Classification:** architecture gap.
- **Location:** JS `SupersoConfig.ts:33-36,106-108` (falsy check; strips one trailing slash); Flutter `superso_config.dart:190-195,289-290` (empty check only).
- **Evidence:** accepted without error: `https://api.superso.live` (all non-payment calls lose `/v1`, 404), `https://api.superso.live/v1//` (`/v1//auth/login`), `api.superso.live/v1` (scheme-less), `ftp://x/v1`, `https://evil.example/v1?x=` (path appended after the query), and in Flutter a whitespace-only base. Credentials (`x-api-key`, `Authorization`) are sent to whatever origin is configured; there is no origin pinning (by design, `skills/superso-sdk/references/security.md:4`).
- **Recommendation:** 0.5.3: parse with `URL`/`Uri`, require http(s), reject query/fragment, normalize trailing slashes, warn (not fail) when the path does not end in `/v1`.

## AUD-012 — Credentials in WebSocket query strings

- **Severity:** Low. **Classification:** security risk; intentional limitation (browsers cannot set headers on WebSocket).
- **Location:** JS `src/realtime/connection.ts:212-214`, `src/media/connection.ts:525`, `src/storage/realtime.ts:110`; Flutter `lib/src/realtime/realtime_socket.dart:291-300`, media signaling; backend reads `?api_key=` (`extauth/middleware/apikey.go:137-142`) and `?token=` (`realtime/handler/helpers.go:38`, `media/api/signaling.go:42`).
- **Evidence:** harness: `wss://api.superso.live/v1/realtime?api_key=sk_test_HARNESS&token=jwt_HARNESS`. The realtime upgrade reads `?api_key=` itself (`realtime/handler/websocket_handler.go:49`), and the shared `extractRawKey` (`apikey.go:137-142`) accepts `?api_key=` on **every** REST route, payment mutations included.
- **Recommendation:** short-lived single-use WebSocket tickets; ensure Nginx access logs drop query strings for `/v1/realtime` and `/v1/media/signal` (not verified; needs owner sudo).

## AUD-013 — Generic 403 code

- **Severity:** Low. **Classification:** doc inconsistency / developer experience.
- **Location:** JS `src/errors/SupersoError.ts:115-118` (403 → `PermissionError`, code `PERMISSION_ERROR`); Flutter `lib/src/errors/superso_error.dart:208`. Backend returns `INSUFFICIENT_PERMISSIONS`, `ORIGIN_NOT_ALLOWED`, `IP_NOT_ALLOWED`, `PROJECT_INACTIVE` (`apikey.go:183-205`).
- **Evidence:** the specific code and `required_permission` survive only inside `error.details`, which encourages generic UI text like Miftax's.
- **Recommendation:** expose `backendCode` (or keep `code` = backend code) in 0.5.3; document the `details` shape.

## AUD-014 — Payment API shape divergence

- **Severity:** Low. **Classification:** parity gap.
- **Evidence:** JS `payment.stripe.paymentIntents.create(...)`, `stripe.customers.get`, `stripe.refunds.create`, `stripe.polling.wait/watch`, `stripe.gateway.get`; Flutter `payment.stripe.createPaymentIntent(...)`, `getCustomer`, `createRefund`, and WaafiPay `payment.waitForCompletion/watch` (Flutter only). Wire requests are equivalent (harness).
- **Recommendation:** document the mapping in both skills; align naming in a future minor version (not 0.5.3).

## AUD-015 — Backend SDK routes without SDK methods

- **Severity:** Low. **Classification:** parity gap (both SDKs equally).
- **Evidence:** 23 of 273 `/v1` routes (list in [SDK_FEATURE_PARITY_MATRIX](SDK_FEATURE_PARITY_MATRIX.md)): device trust (3), legacy database shorthand `/v1/database/:collection…` (8), notification events update/templates/test, channels, preferences categories/languages/preview/user, inbox by user, queue retry (12). (First draft also counted five media admin routes; review B showed they are registered only on the owner router — `media/api/routes.go:75-79,93-96` inside `if admin`.)
- **Recommendation:** classify each as intentional (server/admin only) or add methods; record in skills.

## AUD-016 — `referenceId` required by backend, optional in SDKs

- **Severity:** Low. **Classification:** confirmed defect.
- **Location:** backend `payment_service.go:538-539` (purchase), `:684-685` (preauthorize), `:886-887` (HPP) (`ErrMissingReference`); JS `src/payment/validators.ts:58-62` does not require it; Flutter sends it only when non-null.
- **Evidence:** harness `payment.purchase` without `referenceId` sends the request (backend would answer 400).
- **Recommendation:** client-side validation in both SDKs (0.5.3) and documentation.

## AUD-017 — Status documents disagree with Production

- **Severity:** Medium (operators may act on stale state). **Classification:** doc inconsistency.
- **Evidence:** Production runs `69b62a4` since 2026-12-07 18:23 UTC (binary build info and deploy log). `PROJECT_STATUS.md:5-10` still says release 34d0d57 is current; `work/tasks/PLAT-03.md:4,25` says "deploying"; `docs/security/security.md:14,22` and `docs/services/auth.md:164` describe `users:admin` as a working-tree candidate "not deployed" (deployed since 34d0d57).
- **Recommendation:** owner/maintainer updates these records (not changed by this audit, which only reports).

## AUD-018 — Production binary built from a "modified" tree

- **Severity:** Low. **Classification:** release hygiene.
- **Evidence:** `go version -m /opt/superso/current/api`: `vcs.revision=69b62a4…`, `vcs.modified=true`. `git status --short` in `/home/deploy/apps/superso_live` shows only untracked build artifacts (`backend/api-*`, `frontend/dist-*`), no tracked modification. The deployed code is therefore 69b62a4, but the build is not marked clean.
- **Recommendation:** move build artifacts outside the source tree (or ignore them) so future binaries report `vcs.modified=false`.

## AUD-019 — Cross-project PATCH returns 422

- **Severity:** Low. **Classification:** confirmed defect (minor; no data disclosed or modified).
- **Location:** `backend/internal/modules/extauth/handler/user_handler.go:88-90` sends `UpdateUser` errors through `domainError`, which maps `ErrUserNotFound` to **422** (`extauth/handler/helpers.go:182-189`); the other user handlers use `notFound()` (404). (Root cause corrected after independent review A; the first draft blamed validation order.)
- **Evidence:** matrix: server key of project B → `PATCH /v1/users/<project A user>` → 422, while GET/DELETE/disable/enable → 404.
- **Recommendation:** return `notFound()` for `ErrUserNotFound` in `UserHandler.Update` (or map it to 404 in `domainError` after checking other callers).

## AUD-020 — Stale Dart sources in the JS repository

- **Severity:** Info. **Evidence:** `git -C supersosdk ls-files lib` → 52 files (`lib/src/...dart`, older Flutter copy; e.g. `supersosdk/lib/src/config/superso_config.dart` differs from the Flutter SDK). Not published (`package.json` `files`: `dist`, `CHANGELOG.md`). **Recommendation:** remove from the JS repo after owner approval.

## AUD-021 — JS SDK provenance gap

- **Severity:** Info. **Evidence:** npm `gitHead d2ef19d`; local `supersosdk` history is `c38c244` → `02914f1` and lacks `d2ef19d`. Code equality was proven instead by rebuilding: local `src` compiles to JavaScript/declarations identical to the published `dist` (0 differing files excluding source maps). **Recommendation:** fetch/push so the local and GitHub histories contain the published commit.

## AUD-022 — Stripe refund idempotency key per order

- **Severity:** Low. **Classification:** architecture gap (inferred from code; not live-tested). Found by independent review A.
- **Location:** `backend/internal/modules/stripe/client/client.go:315` (`IdempotencyKey = "refund_" + OrderID`).
- **Evidence:** static. A second partial refund for the same `order_id` within Stripe's idempotency window would be replayed or rejected by Stripe.
- **Recommendation:** include a refund-specific id (or amount + client request id) in the key.
