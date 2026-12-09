# Closure security and integration review (AI review)

- Date: 2026-12-08
- Reviewer: an AI reviewer (Claude). This is **not** a human security audit.
- Scope: the uncommitted closure changes in `~/Desktop/superso_live` (backend, dashboard, JS SDK 0.7.0, Flutter SDK 0.7.0), as listed in the review request. Unrelated uncommitted changes in the tree were not reviewed.
- Method: read the diffs and the code around them; ran a temporary in-tree probe test against `UserScopeGuard` (file removed afterwards; no other files changed apart from this report); ran the local test gates listed below. No Production, Neon, or network access to any Superso environment.

## Verdict

**FAIL. One blocking finding (H1).** The notification user scoping, the main security claim of this closure, can be bypassed by a signed-in end user. The other areas (payment reads, F8, ARCH-14 tokens, F7, dashboard, SDKs) pass with the corrections listed below. After H1 is fixed and has regression tests, re-review H1 only. With that fix the verdict can become PASS-WITH-CORRECTIONS.

## Findings

### High

**H1. A signed-in user can still act on another user's notification preferences and devices.** The bypass was confirmed with a probe.
- Files: `backend/internal/modules/notification/sdk/handler/user_scope_guard.go:87-101` (`injectUserID`), `backend/internal/modules/notification/sdk/handler/inbox_guard.go:71-87` (`suppliedUserID`), and the handlers in `sdk_notification_handler.go` (`RegisterDevice` :793, `UpdatePreferences` :966, `ResetPreferences` :988, `PreviewPreferences` :1045). These handlers read `user_id` with `c.BodyParser` and never take it from the token-bound local.
- Cause: the guard inspects and rewrites the body only when the first byte is `{` and only when the JSON is a plain object. Fiber's `BodyParser` accepts JSON, form-urlencoded, multipart and XML. It also matches form and XML keys to the Go field name without regard to case, and `encoding/json` folds Unicode case.
- Probe results (actor `me`, signed in; the handler's `BodyParser` got `user_id`):

  | Body | Guard result | Handler got |
  |---|---|---|
  | `{"user_id":"victim"}` | 403 (correct) | n/a |
  | `{"USER_ID":"victim"}` | 403 (correct) | n/a |
  | ` {"user_id":"victim"}` (leading space) | 200 | **victim** |
  | form `UserID=victim` or `userid=victim` | 200 | **victim** |
  | `application/xml` `<UserID>victim</UserID>` | 200 | **victim** |
  | `{"uſer_id":"victim","user_id":"me"}` (U+017F) | 200 | **victim** (re-marshal sorts the folded key last) |
  | query `?user_id=me&user_id=victim`, `?User_ID=victim` | 200 | me (query handling is safe) |
- Impact: any end user of an app can register their own push token under another user's account and then receive that user's push notifications. They can also reset, overwrite or preview another user's preferences, for example to silence security notifications. The closure records say these caller-chosen `user_id` writes are closed. They are not.
- Fix:
  1. In every user-scoped handler, bind the user after parsing, as the inbox handlers already do: `req.UserID = inboxUser(c, req.UserID)` (or read `c.Locals(localInboxUser)` directly). Do this in `RegisterDevice`, `UpdatePreferences`, `ResetPreferences`, `PreviewPreferences`, `ListDevices`, `GetPreferences` and `GetPreferenceCategories`. Keep injection only as defence in depth.
  2. In `UserScopeGuard`, refuse bodies that are not JSON on these routes (415), or parse with the same decoder the handler uses. Trim leading whitespace before checking for a JSON object.
  3. Add regression tests for each row of the table above.

### Medium

**M1. The would-deny counter does a synchronous upsert on one hot row for every report-only denial.**
- Files: `backend/internal/authz/store.go:333` (in `Checker.Check`), `store.go:340-348`, `store.go:352-355`. Callers: `inbox_guard.go`, `user_scope_guard.go` `keyOnly`.
- Scenario: in report-only projects, which is the default for existing projects, every key-only inbox, preference or device request and every report-only policy check runs `INSERT … ON CONFLICT DO UPDATE count+1` on the same `(project, policy, day)` row, inline on the request. Public keys ship in client apps, so anyone can generate unlimited row-lock-contended writes. This adds latency to the request path and write load on the shared database, and concurrent requests serialise on the row lock. There is no rate limit or batching.
- Fix: count in memory (for example a `sync.Map` of atomic counters keyed by project, policy and day) and flush on a timer (around 30 s) or at shutdown. Or record asynchronously through a bounded channel that drops when full. Keep it best effort.

**M2. The F7 per-document filter runs a database query for every event and every filtered subscriber, serially, in delivery shards that all projects share.**
- Files: `backend/internal/modules/realtime/engine/hub.go:314-329` (`databaseDocAllowed`), `hub.go:847-853` (in `deliver`), `backend/cmd/api/main.go` `dbRealtimeFilter.Doc`, and `backend/internal/modules/database/service/rules_service.go:111-124`. `Allow` calls `Expr`, then `Get`, which makes one or two repository queries per call, plus any role lookups.
- Scenario: each database event makes one rules query or more per distinct filtered subscriber identity, each with a 3 s timeout. Delivery runs in order on 8 shards shared by every project (`projectShard`). A project with many signed-in subscribers under an ownership rule, or a slow role collection, delays database realtime events for other projects on the same shard (head-of-line blocking).
- Fix: resolve the read expression once per broadcast, not once per subscriber. Cache the parsed rules per `(project, collection)` with a short TTL, similar to the decision cache. Evaluate owner-only expressions in memory. Bound the total evaluation time per event, and fail closed for the rest.

### Low

- **L1. A Stripe owner lookup that fails continues as if there were no owner.** `backend/internal/modules/stripe/handler/sdk_handler.go:140` and `:245` deny only when `oerr == nil`. If the owner query fails for a reason other than no-rows, the read goes ahead. `GetPaymentIntent` then needs the local row, which limits the effect, but `GetCustomer` has no such second check. Fix: deny on any error other than `sql.ErrNoRows`.
- **L2. An invalid or expired bearer token silently turns a purchase into a guest purchase.** `backend/internal/modules/payment/handler/sdk_handler.go:766-781` (`OptionalPayer`). With an expired token, `/purchase` and Stripe creates are recorded with owner `""`. With key-only reads now refused for owned payments, guest payments are exactly the ones any project-key holder can read (masked). Fix: return 401 when an `Authorization: Bearer` header is present but invalid.
- **L3. `OwnDevice` lists up to 1000 devices to check ownership.** `user_scope_guard.go:105-122`. The cost grows with the number of devices, and the 1000-device cap gives a wrong 404 beyond it. Fix: use one repository query, `WHERE id=$1 AND project_id=$2 AND user_id=$3`.
- **L4. Report-only mode does not apply to signed-in callers.** `ProjectWideGuard` (`user_scope_guard.go:45-52`) returns 403 to a signed-in user with a non-trusted key even in report-only mode. `UserScopeGuard` returns `FORBIDDEN_USER` in report-only mode too. This matches the inbox, but it is a behaviour change that the report-only mode does not cover. It needs explicit mention in the release notes, migration notes and dashboard text.
- **L5. The `days` value in the response is not the value used.** `backend/internal/modules/security/routes.go:151-158` echoes the raw `days` query value, while the store clamps it to 1-90 days (defaulting to 7). Fix: return the effective value.
- **L6. Legacy tokens have no acceptance deadline by default.** `backend/internal/config/config.go`, `backend/pkg/tokenkeys/tokenkeys.go` `AcceptLegacy`. When `TOKEN_LEGACY_UNTIL` is unset, legacy finite tokens are accepted until they expire naturally. Legacy unlimited, session-bound end-user tokens are accepted with no end date; session revocation still applies. Forging a legacy token is not possible without the old key, so this is not a forgery risk. Recommend setting `TOKEN_LEGACY_UNTIL` in the Staging and Production release configuration and recording it in the runbook.
- **L7. The SDK contract has drifted from the backend.** `supersosdk/src/notification/preferences.ts` `list()` is documented as "project-wide (Admin)". With a user token, the backend now injects the user and returns that user's single preference, not a page. The response shape changes. `get`, `update`, `reset` and `devices.register` still require `user_id` on the client, while the backend takes it from the token. Fix: document `list()` and `listAll()` as trusted-key-only. Consider making `user_id` optional where a token is present, in both SDKs and both skills.
- **L8. An untracked 32 MB binary is not gitignored.** `backend/api` is a Mach-O build output that `.gitignore` does not cover, so a broad `git add` would commit it. Delete it or add it to `.gitignore`. This needs the owner's decision; the reviewer did not touch it.

### Informational

- **I1. `-race` reports data races in `extauth/tests`.** `TestARCH08SecurityOwnerAPI` and `TestARCH13DashboardTenantIsolation` race at `app.Shutdown()`: database `awaitDone` goroutines read `fasthttp.RequestCtx.Done()`. The racing paths are pre-existing (`security.listModes` → `Store.Modes`, `JWTProtected` → `adminRepository.FindByID`) and come from passing `c.Context()` (the RequestCtx) to `database/sql`. The new `wouldDeny` handler uses the same pattern (`routes.go:153`). This only shows at test shutdown and has no product impact. Prefer `c.UserContext()`.
- **I2. Pre-existing, outside this closure's scope:** notification template and event CRUD (`sdk_notification_routes.go:171-175`, `:219-223`) and `DELETE /queue/:id` accept any write key, including public keys.
- **I3. Registering an existing device token moves it to the caller.** `RegisterDevice` upserts on `(project_id, device_token)` and reassigns `user_id`. This is intended for device handover and requires knowing the token. After H1 is fixed it is bound to the caller's own account.
- **I4. The media `aud` check refers back to the token's own `prj`.** `aud` is checked against `MediaAudience(c.ProjectID)` from the same token, so project binding depends on callers comparing `ProjectID` with the session's project. That is the existing behaviour; the key separation is sound.
- **I5. `GetCustomer` does not use `canRead`.** The `payments.merchant` policy does not grant customer reads. This is stricter than for payments and safe. Document it.

## Area results (what was verified)

1. **Payment reads: PASS (L1, L2).**
   - `canRead` is used by `GetTransaction` and `GetStatus` (both check before the provider lookup and send the provider only the local identifiers) and by Stripe `GetPaymentIntent`.
   - Refusals return the same 404 as a missing record, so nothing leaks.
   - Guest payments (owner `""`) stay readable with the project key, masked.
   - `payments.merchant` maps to no mode and is always enforced, so report-only cannot let it through.
   - The admin `/projects/:projectId/payment|stripe` routes are dashboard-JWT routes and outside this rule.
2. **Notification user scoping: FAIL (H1, L3, L4).**
   - Every preferences and devices route on the SDK router is guarded.
   - The `/preferences/defaults|timezones|languages|frequencies` routes stay key-only and are not user data.
   - Query handling is safe: duplicate keys, case variants and encoded keys were all tested.
   - Body handling is not safe (see H1).
   - `ProjectWideGuard` and the trusted-key bypass are correct.
3. **Would-deny counters: PASS-WITH-CORRECTIONS (M1, L5).**
   - The migration is additive.
   - Policy names are server constants, so the table's size stays bounded.
   - `/would-deny` and `/capabilities` sit behind `JWTProtected` and the `owner` check (the project's developer only).
   - `capabilities` returns one boolean.
4. **F8: PASS.**
   - `ProtectedAdminTarget` covers all four mutation handlers: Update, Delete, Disable and Enable. Enable is behind `users.disable`.
   - The `users.*` policies have no enforcement mode, so report-only cannot apply.
   - Key actors (trusted keys and `users:admin` keys) are not limited.
   - A missing checker or an evaluation error fails closed with 503.
5. **F7: PASS-WITH-CORRECTIONS (M2).**
   - Collection and document channels both work: subscribe admits the user under `Filterable` (list scope), and each event is evaluated against the read rule with the document's `created_by` and data.
   - Delete events carry the document as it was before deletion. Restore events carry the restored document.
   - Collection lifecycle events and anything without `Doc` are not delivered to filtered subscribers (fail closed).
   - Clients cannot publish to `database:*` (dispatcher and admin handler both refuse).
   - Cache keys include the project, collection, operation and user, and the `filtered` flag is cached with the decision.
   - An expired user, a missing filter or a timeout all deny.
   - Within one broadcast, `decided[identity]` caches the decision per user for the same document, which is correct.
6. **ARCH-14 tokens: PASS (L6, I4).**
   - All three validators pin HS256 (`WithValidMethods`).
   - New tokens must carry `typ=access` and the right `aud` (`superso:dashboard` or `superso:project:<id>`). End-user tokens must also have `ProjectID` equal to the validator's project.
   - The HKDF salt `superso/token-keys/v1` is used with the distinct info labels `dashboard/access`, `project-access/<uuid>` and `media-participant/v2`. Media uses the `mpt2.` prefix with typ and aud; `mpt1.` is legacy.
   - The legacy-or-new key choice is made from unverified claims, but each branch needs its own secret key. Legacy `iat` cannot be forged without the old key, and a missing `iat` is refused.
   - The only remaining signers are the two derived-key `jwt.NewWithClaims` sites, so no raw-secret token can be minted anywhere else.
   - Refresh tokens are opaque and stored hashed. Unlimited tokens stay session-verified (`verifyUnlimited`).
   - The cross-context matrix test passes.
7. **Dashboard: PASS.**
   - The `securityApi` additions are type-safe, and `days` is numeric.
   - `TrustedServerField` reads `:id`, which matches the `/dashboard/projects/:id` route. The capability check only affects the interface; the backend still enforces with `TRUSTED_PROXIES_NOT_CONFIGURED`. An unknown capability leaves the toggle enabled, and the backend remains the authority.
   - `tsc --noEmit -p tsconfig.app.json` passes. There are no unit tests for these components.
8. **SDKs 0.7.0: PASS (L7).**
   - The new methods map to existing backend routes with the same policy gates: `queue/:id/retry` and `events/:id/test` sit behind `send()`, and channels and event templates behind `readKey`.
   - No privileged credential is exposed.
   - Flutter drops null query values, so leaving out `userId` sends no `user_id`.
   - `dry_run` is documented as not defaulted.

## Tests run

| Command | Result |
|---|---|
| `GATE_PORT=55671 bash .run/gate.sh` (full suite, disposable local Postgres) | **PASS**: 38 packages ok, 0 FAIL, exit 0 |
| `go vet` on the touched packages (tokenkeys, pkg/auth, authz, config, payment, stripe, notification, extauth, realtime, media, database, security, cmd/api) | **PASS**, no issues |
| `gate.sh -race` on the same packages | All ok except `internal/modules/extauth/tests`: **FAIL** from 2 `DATA RACE` reports at test shutdown (I1). The tests pass without `-race`. |
| Temporary probe `zz_review_probe_test.go` in `notification/sdk/handler` (removed afterwards) | Confirmed H1 (see the table) |
| `python3 local/engineering-tools/parity/parity_gate.py --no-write` | As expected: only the 4 alias routes are unexplained, `GET /inbox/users/:p`, `GET /preferences/users/:p`, `PUT /events/:p` and `PUT /events/:p/templates`, each for JS and Flutter (8 lines). They await the owner's decision. |
| `supersosdk`: `npm run typecheck`, `npm test` | **PASS**: 220/220 |
| `superso_flutter_sdk`: `flutter test` | **PASS**: 285 tests, all passed |
| `superso_flutter_sdk`: `dart analyze lib/src/notification` | 15 infos, 0 warnings or errors |
| `frontend`: `npx tsc --noEmit -p tsconfig.app.json` | **PASS** |

## Statement

This is an AI review generated by Claude. It is not a human security audit and does not replace one. An independent human security review remains an external acceptance requirement before release. Findings were checked against the local code and disposable local test databases only. No Staging or Production behaviour was observed.

---

## Round 2 (re-review of the fixes, 2026-12-08, AI review)

### Updated verdict

**PASS-WITH-CORRECTIONS.** H1 is fixed and has regression tests. M1, M2, L1, L3, L5 and the closure part of I1 are fixed. No blocking findings remain. The open items below are Low or Informational. The owner may accept them or schedule them. A human security review is still an external acceptance requirement.

### Verification of the fixes

| Item | Result | Evidence |
|---|---|---|
| H1 | **Fixed** | The handlers now bind the user after parsing, with `inboxUser(c, …)`. This is in all 8 user-scoped handlers in `sdk_notification_handler.go`, at lines 799, 823, 909, 955, 976, 999, 1021 and 1054. `UserScopeGuard` returns 415 for any non-empty body that is not a JSON object sent as `application/json…`. Re-ran the Round 1 probe against the new guard: form, multipart, XML, `application/vnd.api+json` and a missing Content-Type all get 415, and query handling is unchanged. The leading-space and `ſ` JSON variants still get past the guard, but the handler rebinding neutralises them, so the handler is the effective control (N3). `arch08_user_data_test.go` covers the real handlers. Both SDKs send `Content-Type: application/json` on JSON bodies (JS `HttpClient.ts:119`, Flutter `superso_http_client.dart:353`), so the 415 rule does not break current clients. |
| M1 | **Fixed** (one new Low, N1) | Denials are now counted in memory under a mutex, with at most 100k keys, and flushed every 10 s in batched `count + EXCLUDED.count` upserts. The request path no longer writes to the database. |
| M2 | **Fixed** (residual noted, N4) | The read expression is cached per `(project, collection)` for 5 s (`exprCache`, at most 10k entries, initialised in `main.go:296`) and evaluated with `AllowExpr`. Rules are no longer loaded once per subscriber. |
| L1 | **Fixed** | Stripe payment-intent and customer owner lookups now return 500 on any error other than `sql.ErrNoRows`. |
| L2 | **Accepted risk (owner)** | Reverted, with the reason documented in the code: 0.5.x SDKs attach stored tokens automatically. The risk stays as described in Round 1. Record it in the risk register or release notes. |
| L3 | **Fixed** | `DeviceBelongsTo` is a single `EXISTS` query on project, id and user. |
| L5 | **Fixed** | `days` is clamped before the store call and before it is echoed in the response. |
| I1 | **Closure part fixed; pre-existing product frame remains** | `security/routes.go` no longer uses `c.Context()`. Under `-race`, `TestARCH08SecurityOwnerAPI` and `TestARCH13DashboardTenantIsolation` still report two races. These are **not** only in fasthttp teardown: both race stacks include the product middleware `internal/middleware/auth.go:81`, `lookup(c.Context(), claims.AdminID)`, which `JWTProtected` and `dashboardIdentity` reach through `adminRepository.FindByID`. That call passes the recycled `fasthttp.RequestCtx` into `database/sql` (`Rows.awaitDone` reads `Done()`/`Err()`), and this races with `Server.Shutdown`. The code is pre-existing (`auth.go` is unchanged in this closure) and is a Low product hygiene issue. Fix: use `c.UserContext()` there. |
| L4, L6 | Release notes | Not code. L6 (setting `TOKEN_LEGACY_UNTIL`) remains an owner decision. |
| L7 | **Fixed in the working tree** | JS SDK: `withOptionalUserId`, optional `user_id` for preferences and devices, and `list()`/`listAll()` documented as trusted-key-only. `list()` notes it returns a single record when called with a user token. Flutter: `userId` is optional throughout the notification module. Both skills still need the same update and archive verification before release, as the SDK skill policy requires. That was not reviewed here. |
| L8 | Owner statement | `backend/api` will not be committed. It is still untracked and not ignored. |

### New findings (Round 2)

- **N1 (Low): `WouldDeny()` flushes every project's buffer on the owner's request.** `authz/store.go` `FlushWouldDeny`, called from `WouldDeny` with the owner's request context. It flushes every project's buffered counts, up to 100k upserts, inside one owner's dashboard request. The batch has already been swapped out of the buffer, so if that request is cancelled or times out, the unflushed counts and any failed upserts are lost. Fix: flush only the requesting project's keys, or use a detached context with a timeout, and put failed entries back in the buffer.
- **N2 (Info): two different day boundaries.** The bucket day is computed in Go as UTC, while the query window uses `CURRENT_DATE` in the database time zone. If the database is not on UTC, counts at the window edges can fall into the wrong day. Use `(NOW() AT TIME ZONE 'UTC')::date` in the query, or compute both sides in the same place.
- **N3 (Info): the guard does not catch every JSON variant, and the 415 rule also applies to trusted keys.** The guard does not reject a leading-whitespace body or Unicode-folded `user_id` keys. Handler rebinding is the effective control, and the regression tests cover it. The 415 rule also applies to trusted server keys, so a server integration that posts form bodies to these routes changes behaviour. Mention this in the release notes.
- **N4 (Info): residual cost in the F7 filter.**
  - Role-based read rules still look up roles once per filtered subscriber.
  - A failed `Expr` load is not cached. During a database outage, every subscriber retries; the result is still fail-closed.
  - Both costs are bounded by the existing 3 s timeout and sharding.
  - Acceptable for now; revisit if role-based realtime rules become common.

### Tests run (Round 2)

| Command | Result |
|---|---|
| `GATE_PORT=55675 bash .run/gate.sh` (full suite) | **PASS**: 38 packages ok, exit 0 |
| `go vet` on the touched packages | **PASS**, no issues |
| `gate.sh -race` on the touched packages | All ok except `extauth/tests`, which fails on the same 2 races at test shutdown. Their stacks include `middleware/auth.go:81`, which is pre-existing (see I1 above). |
| Temporary probe `zz_review_probe_test.go` (removed afterwards) | Non-JSON bodies get 415. The JSON variants reach the handler and are rebound there (see N3). |
| JS SDK: `npm run typecheck`, `npm test` | **PASS**: 224/224 |
| Flutter SDK: `flutter test` | **PASS**: 290, all passed |
| Flutter SDK: `dart analyze lib` | 77 infos, 0 warnings or errors |
| `parity_gate.py --no-write` | Unchanged: only the 4 alias routes × 2 SDKs, awaiting the owner's decision |

This round is also an AI review. It is not a human security audit, and an independent human security review remains an external acceptance requirement.
