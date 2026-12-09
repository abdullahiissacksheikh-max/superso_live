# Independent review (AI) - SDK skills 0.7.0 revision 1

Reviewer: independent AI reviewer (Claude). This is not a human audit and not a live-client or live-provider test.
Date: 2026-12-09. Scope: uncommitted skills/superso-sdk and skills/superso-flutter-sdk 0.7.0 r1, README, manifest, dist.

## Verdict: PASS-WITH-CORRECTIONS

No invented API, no secrets, older archives untouched, validation green. One factual overclaim (preferences.list) repeated in 6 places, plus two minor items.

## Commands run (disposable dirs only)
- `manage_skills.py validate`: no errors. `unittest` (22 tests): OK. `verify-dist`: errors [].
- `superso-sdk/scripts/verify.sh` (published 0.7.0 package, repo TypeScript, scratch dir): 22/22 pass, incl. 0.7.0 notification mock.
- `superso-flutter-sdk/scripts/verify.sh` (scratch dir): analyze clean, acceptance fixture 8/8 pass. Note it ran `pub get` (network to pub.dev).
- Repo tracked files untouched by these runs.

## Findings

1. CORRECTION (accuracy). `preferences.list()` is documented as needing a trusted server key with 403 `TRUSTED_KEY_REQUIRED` -> `TrustedKeyRequiredError` otherwise. Backend: only `GET /preferences/all` (`listAll`) uses `ProjectWideGuard`. `GET /preferences` uses `UserScopeGuard` (sdk_notification_routes.go, `n.Get("/preferences", userRead(...))`; user_scope_guard.go injects the token user), so a signed-in user's `list()` is scoped to that user and returns one record, not 403 (the SDK's own source comment says this, supersosdk/src/notification/preferences.ts list()). A non-trusted key-only enforced call gets 401 `MISSING_ACCESS_TOKEN`, not 403. Only `listAll` is trusted-only with 403. Fix: say `listAll()` needs a trusted key (403); `list()` is project-wide only for a trusted key with no token, and with a user token returns that user's single record (use `get()`). Locations:
   - skills/superso-sdk/SKILL.md:12 (Notifications sentence)
   - skills/superso-sdk/references/notifications.md:14 and endpoint row for `preferences.list` (~line 148, "Response data type" is a page)
   - skills/superso-sdk/references/migration-0.7.0.md:8 and :24
   - skills/superso-flutter-sdk/references/notifications.md:39
   - skills/superso-flutter-sdk/references/migration-0.7.0.md:8
   - skills/README.md intro ("project-wide preferences.list/listAll need a trusted server key"), skills/*/CHANGELOG.md similar wording.
   Requires a skill revision 2 (r1 archives already pack the wording) per the repo's pack rules.

2. MINOR (internal inconsistency). skills/superso-flutter-sdk/references/payments.md:11 still says "key-only reads of a user's payment are deprecated server-side", contradicting line 18 of the same file (deprecation window closed, public key without user token gets 404, matches payment/handler/sdk_handler.go canRead). Fix: align line 11 with line 18.

3. MINOR (evidence precision). skills/superso-sdk/references/notifications.md endpoint tables cite `events.js`, `queue.js`, `preferences.js`, `channels.js` for 0.7.0 rows without line numbers (older rows have them). Also Flutter `retry(id)` has no explicit empty-id check in source (relies on encodeSegment); docs only claim ValidationError for event id/recipientId, which is fine, but confirm queue.retry('') is covered for Flutter if the migration doc implies it.

4. INFO. skills/dist is git-ignored (.gitignore: **/dist/), so "0.6.0 and older archives untouched / SHA256SUMS append-only" cannot be proven from git history. Evidence used instead: current SHA256SUMS hashes for 0.5.2, 0.5.3, 0.5.4 and 0.6.0 (both skills) equal the hashes recorded in the committed HEAD release-manifest.json (and 0.5.4/0.6.0 in HEAD SDK_SKILLS_FINAL_VERIFICATION.md); SHA256SUMS lists exactly the 10 ZIPs and matches shasum of each file; the manifest diff only changes the 0.7.0 entries and appends 0.7.0 provenance (earlier entries unchanged).

## Checked and OK
- (1) API parity: queue.retry(id), preferences.categories(userId?)/languages()/preview({user_id?,channel?,category?}), getEventTemplates(id) (alias events.templates), testEvent(id,{recipient_id,recipient_ref?,context?,channels?,dry_run?}) (alias events.test), channels.list()/get(channel) match supersosdk/src/notification/*.ts. Flutter: retry, categories({userId}), languages(), preview({userId,channel,category}), getEventTemplates, testEvent(id,{recipientId,recipientRef,context,channels,dryRun}) returning NotificationSendResult, NotificationChannelsModule.list/get(NotificationChannel) match lib/src/notification/notification_module.dart. Result field names (key/name/enabled, value/label, will_receive/blocked_by/channels/notes, ChannelDetail) match.
- Routes: all 8 exist in sdk_notification_routes.go. queue retry and events/:id/test sit behind `send` (notifications.send policy or trusted key) as documented. testEvent never defaults dry_run (Go bool zero value): real-delivery warning correct; examples use dry_run/dryRun true.
- User scoping text matches user_scope_guard.go: token user injected, mismatch 403 FORBIDDEN_USER, device 404 (OwnDevice), 415 for non-JSON-object bodies, report-only logging with `X-Superso-Policy: would-deny notifications.user_data`, enforced 401 MISSING_ACCESS_TOKEN, listAll 403 TRUSTED_KEY_REQUIRED even for signed-in users.
- Payment read rule matches canRead (trusted/payments:server, owner "" readable, owner==user, payments.merchant policy; key-only read of a user's payment -> 404). The "invalid/expired bearer on purchase is ignored; refresh before paying" caveat is stated in both skills. Not independently re-verified in backend code here (taken from the skills' own statement and backend comment context only for the purchase path).
- PROTECTED_TARGET (policy.go ProtectedAdminTarget) and aud/typ token separation (extauth jwt.go; legacy tokens still accepted within a bounded window, SDK treats tokens as opaque) are stated without overclaiming. Realtime owner filtering is labelled server behaviour with no SDK change.
- The 4 alias routes (PUT /events/:id, PUT /events/:id/templates, GET /inbox/users/:id, GET /preferences/users/:id) are listed as deliberately not SDK methods in both migration docs and notifications.md.
- (3) Pins consistent: SKILL.md/VERSION.json/README/manifest all 0.7.0 revision 1; package SHA-256 values and counts (JS 873/567/256, Flutter 1081/576/256, examples 10/29) agree across README, manifest and validate output.
- (4) ZIPs: one root each (superso-sdk 267 entries, superso-flutter-sdk 203). Secret/private-path scan (/Users/, abdullahi, superso_live, key/JWT/bearer patterns): only public repo URLs in VERSION.json/provenance.json and a scanner regex in scan-fixtures.py. No secrets.
- (5) Labels: README, manifest ("independent review pending"), CHANGELOGs and verification-0.7.0.md state local verification only, no live provider/backend/model-client discovery proof.

## Caveat
Static comparison against sources; I did not exercise any live Superso environment. The 0.7.0 payment purchase-bearer behaviour is asserted from skill text, not re-derived from the purchase handler.
