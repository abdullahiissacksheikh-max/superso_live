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

## Round 2 (r2 re-review)

Reviewer: independent AI re-reviewer (not a human audit), 2026-12-09. Narrow scope: skill revision 2 for 0.7.0 (commit 85f4354). Static/local only; no Superso environment calls, no network fetch, no secrets printed.

Verdict: PASS-WITH-CORRECTIONS (two cosmetic/low items, none blocking release of r2).

### Round-1 findings
1. Finding 1 (`preferences.list` overclaim): FIXED. Verified against user_scope_guard.go and sdk_notification_routes.go (`/preferences/all` uses `projectWide` = trusted-key-only; `GET /preferences` uses `userRead` = UserScopeGuard: token user injected, key-only enforced = 401 MISSING_ACCESS_TOKEN, report-only = logged `would-deny notifications.user_data` and continues, trusted key without token passes to the handler without user_id = project-wide). Grepped every `preferences.list`/`listAll`/`/preferences` occurrence in both SKILL.md files, README, both CHANGELOGs, migration-0.7.0, notifications.md (both), troubleshooting, examples (notifications.ts comment), mock-notifications.mjs, verification-0.7.0.md, coverage.md: all state "only listAll is project-wide / list is user-scoped (one record) / key-only 401 or logged / trusted key no token may list project-wide", and disclose that the published package README/CHANGELOG/JSDoc still say otherwise. No remaining overclaim inside skills/ (generated inventories and signatures carry no wording). Residual outside skills/: supersosdk/CHANGELOG.md:25 and superso_flutter_sdk/CHANGELOG.md:23 plus the JSDoc/dartdoc on `list()` still say project-wide (these are published-package docs; skill discloses it; fix in the next SDK docs patch, not a skill matter).
2. Finding 2 (payments.md): FIXED. skills/superso-flutter-sdk/references/payments.md lines 11 and 18 now agree with canRead (public key without user token gets 404; deprecation window closed). No "deprecated server-side" text remains.
3. Finding 3 (8 line references): FIXED and correct. Checked against the pinned published-equal package (.run/sdk-skills/packages-070/js/0.7.0/extracted/package/dist/src/notification): events.js:98 (templates GET), events.js:114 (test POST), queue.js:32 (retry POST), preferences.js:80 (categories GET), :86 (languages GET), :102 (preview POST), channels.js:17 (list GET), channels.js:24 (get GET) all land on the exact call lines. The working-tree supersosdk/dist gives the same lines.

### r2 bookkeeping
- skillRevision 2: consistent in both VERSION.json, both coverage-manifest.json, release-manifest.json (skills + releaseHistory + distributions), README, generator (`archive_name` adds `-r2`). Pins and sourceTreeSha256 values match manifest (JS fe914353..., Flutter b6b64c1b...; 267 / 203 files).
- SHA256SUMS: 12 lines; every listed ZIP exists and hashes to its listed value (0.5.2-0.7.0 r1, both r2); no extra files in dist. r2 hashes b6e95dd61b66fea5... (sdk) and 5926ba7ff8f6232d... (flutter) match both SHA256SUMS and manifest. Append-only: dist is git-ignored, so shown via release-manifest.json: releaseHistory at HEAD~2 (8 entries) is an exact prefix of the current 12; the 4 additions are 0.7.0 r1 and r2 pairs, and r1 ZIPs plus all 0.6.0-and-older ZIPs are byte-identical to their recorded hashes and present.
- ZIP contents clean: no .env/keys/tokens (only scan-fixture regexes and the literal `Bearer fixture-access-token` fixture), no /Users/ or private paths, no user name or email (only example.invalid fixtures); the only owner-ish string is the public repository URL in VERSION.json, same as r1.

### Commands
- `verify-dist`: errors [] (default dir).
- `validate`: errors [] when run with `--package-dir .run/sdk-skills/packages-070` (existing local pinned packages, read-only). With the default `.run/sdk-skills/packages` it reports "published package missing/digest mismatch" for both skills because that default dir lacks 0.7.0; this is environment setup, not a skill defect, and I did not fetch.

### Remaining items (low, non-blocking)
A. superso-sdk/references/troubleshooting.md:7 has a sentence fragment starting lowercase: "...may name a user. only `preferences.listAll()` is project-wide..." (typo; capitalize "Only"). A fix needs revision 3 if archives must match source exactly, otherwise fold into the next revision.
B. superso-sdk/references/notifications.md rows 147-154 (`preferences.js:16/22/31/38/45/49/53/57` for listAll, list, get, update, reset, defaults, timezones, frequencies) are stale pre-0.7.0 line numbers; in the 0.7.0 package they are at 26/37/47/53/57/61/65/69 (the method headers; http/notification.md already uses :27 for listAll). Not misleading about behaviour; correct in the next revision.
C. release-manifest.json top-level `reviewedCandidateHashes` still holds 0.5.2-era hashes (labelled review data from an earlier round); suggest renaming or adding the 0.7.0 r1/r2 candidate hashes to avoid confusion.
D. `skillReleaseStatus` still says "revision 2 re-review pending"; update to reflect this round once the owner accepts it.

Caveat: static comparison; no live backend exercised.
