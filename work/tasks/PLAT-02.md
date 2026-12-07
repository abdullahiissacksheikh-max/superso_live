# PLAT-02: Authentication statuses, SMS template provider selection, Hormuud credit readiness, OTP delivery
Hierarchy: Product → Authentication → SMS integrations → PLAT-02 → workstreams PLAT-02-01…14
- Initiative / feature: authentication and SMS provider completion (owner mission 2026-12-07)
- Status: passed (acceptance checks passed; owner release approval granted 2026-12-07 in chat: "Approve release"; Production deployment and the owner's real OTP test pending; not done until both are verified)
- Priority: high (phone OTP fails in Production with 502 DELIVERY_FAILED; Hormuud cannot be selected for OTP)
- Owner: project owner
- Reviewer: independent reviewer (open)
- Branch: main (local, uncommitted until owner release approval)
- Target environment: Development → Staging → Production (after owner release approval)
- Credential reference/purpose (no values): local Dev/Staging accounts per docs/environments/accounts.md; provider mocks only; no real SMS without explicit owner approval
- JS SDK impact: no change (no contract change; `POST /v1/auth/phone/send-otp` unchanged)
- Flutter SDK impact: no change
- Migrations: none
- Dependencies: PLAT-01 (deployed afa2c87; its own live dashboard verification is still open in work/tasks/PLAT-01.md)

## Workstreams
| ID | Workstream | Status |
|---|---|---|
| PLAT-02-01 | Initialization and investigation | passed (Production evidence 2026-12-07) |
| PLAT-02-02 | Authentication status UX | passed (Staging) |
| PLAT-02-03 | Hormuud credit readiness | passed (Staging) |
| PLAT-02-04 | Manual credit ledger verification | passed (architecture unchanged per owner; no migration; adjustment workflow not added) |
| PLAT-02-05 | SMS template provider selection | passed (Staging) |
| PLAT-02-06 | OTP delivery root cause and fix | passed in Staging (root cause confirmed from Production; Production fix = deploy + select Hormuud in OTP SMS template) |
| PLAT-02-07 | Automated regression tests | passed (full Go suite, all frontend suites, build) |
| PLAT-02-08 | Independent security and QA review | passed (approve with fixes; fixes applied and retested) |
| PLAT-02-09 | Staging end-to-end verification | passed (browser + routing evidence below) |
| PLAT-02-10 | Owner release approval | passed ("Approve release", 2026-12-07) |
| PLAT-02-11 | GitHub commit and push | in-progress |
| PLAT-02-12 | Production VPS deployment | pending |
| PLAT-02-13 | Production end-to-end OTP verification (one owner-approved real SMS) | pending |
| PLAT-02-14 | Documentation and final report | pending |

## Root causes found in code (2026-12-07)
1. **Hormuud not selectable in SMS templates.** `frontend/src/pages/projects/auth/AuthTemplates.tsx` filtered SMS integrations with `provider === 'africastalking'` and labelled the field "SMS Integration (Africa's Talking)". The backend already accepted any integration ID without checking it (no project/channel validation).
2. **Phone OTP routing is decided by the OTP SMS template, not by the Phone provider's integration field.** `pkg/event/engine.go` `resolveIntegration` uses the template's pinned integration, else the most recently updated enabled SMS integration. `auth_provider_configs.integration_id` (phone) is saved but never used for routing; the credit gate only checks the phone provider's on/off flag. The Production OTP SMS template is pinned to Africa's Talking (owner screenshot), so the failed `send-otp` was most likely handled by Africa's Talking, not Hormuud. **Not yet confirmed from Production data** (see Evidence pending).
3. **"Hormuud sending is blocked" always shown.** `handler/usage_sms_handler.go` `ListCreditAccounts` returned a constant `"send_ready": false`, so the list-level warning appeared regardless of the ledger. The account-detail readiness also differed from `Store.Reserve` (counted disabled tariffs; ignored the project link, caps enforcement and package start date).
4. **Africa's Talking rejection reason was discarded.** When AT accepts the HTTP call but returns no recipients, its `SMSMessageData.Message` (for example `InvalidSenderId`) was dropped, leaving only "no recipients in response"; HTTP error bodies were logged raw.
5. **Status labels.** `integrationStatus.ts` and `providerReadiness.ts` appended "delivery unverified" / "sign-in unverified" / "untested" to every configured state.

## Changes (uncommitted)
- Backend: `credit/manage.go` readiness (`Readiness`, `ProjectReadiness`, `accountReadiness`) mirroring `Store.Reserve`, with reason codes; `handler/usage_sms_handler.go` list returns real `send_ready` + `blocked_reason`; `service/template_service.go` validates a template's integration (same project, matching channel; disabled allowed, refused at send time) → 422 `ErrTemplateIntegration`; `errors/auth_errors.go`; `handler/provider_handler.go` mapping; `service/auth_service.go` wiring; `pkg/messaging/africastalking.go` keeps sanitized rejection reasons (phone numbers redacted, 200-char cap); `pkg/event/engine.go` logs the integration ID on OTP dispatch.
- Frontend: generic "SMS Integration"/"Email Integration" selector listing every enabled integration of the channel, keeping a disabled/deleted current selection visible with a warning; clean statuses (Enabled / Disabled / Configured / Credentials failed / Not configured); Providers page phone status follows the real OTP route; Phone provider dialog wording corrected; ledger "Ready to send" status or one specific blocked reason; provider-vs-local balance difference explained.

## Ledger (PLAT-02-04)
Existing design kept: `Reconcile` records a provider-confirmed balance in `auth_sms_credit_reconciliations` with an audit row and never changes spendable credits; purchases are never overwritten. A 999 provider balance against a 1,000 local estimate stays visible as two numbers plus an explanation. No adjustment workflow was added (would need a migration and a ledger-accounting decision): proposed as a follow-up for owner decision. If credits are consumed outside Superso, Hormuud's own 204/205 balance responses still stop sends and are recorded.

## Evidence pending (owner action)
The agent's read-only SSH query to Production was blocked by the client's safety classifier. The owner can run the read-only diagnostic (prints no phone numbers, bodies, OTPs or secrets): which integration the OTP template is pinned to, the masked recent SMS log rows (provider, status, sanitized error) and the ledger state.

## Test evidence (2026-12-07, uncommitted working tree on afa2c87)
- New Go tests: `TestTemplateIntegrationSelection` (14 cases), `TestLedgerReadinessPostgres` (every reason code, Reserve agreement, reconciliation separation, isolation), `TestAfricasTalkingRejectionReasonIsKeptAndRedacted`.
- Frontend: `tsc` clean, `vite build` ok; auth UI 20/20 (new: template selector with Hormuud, persistence after reload, disabled selection; route-based phone readiness; ledger texts; ready state); api-keys 22/22, accessibility 4/4, admin-access 17/17, analytics 9/9, database 3/3, website-settings 11/11, api-client 4/4, query-export 6/6.
- Full Go suite `.run/gate.sh` (disposable PostgreSQL): 33 packages ok, 0 failed (exit 0).

## Independent review (2026-12-07, separate AI reviewer agent, read-only)
Verdict: approve with fixes; no security blockers. All findings fixed the same day:
- Readiness "funded" now requires a package covering one segment at the cheapest enabled tariff (Reserve needs one package covering the cost); regression test added (2 credits/segment with 1 left → `insufficient_credits`, Reserve agrees).
- Label changed from "Ready to send" to "Credit ledger ready · Destination tariff, message length and credit caps are checked for each send" (readiness is a configuration check, not a per-send guarantee; it does not cover the Hormuud integration or the OTP route, which the Providers page shows).
- Provider-default ordering uses `Date.parse` (RFC3339Nano strings do not sort lexically).
- Template editor keeps the select when a stale selection exists, so it can be cleared (test added).
- Redaction covers 4+ digit runs with spaces/dots/dashes/parentheses (OTP-length codes, dashed numbers); truncation is rune-safe (test added).
- Providers page tolerates a failed template list.
Re-run after fixes: full `.run/gate.sh` 33 packages ok (exit 0); auth UI 20/20; `tsc` clean; `vite build` ok.
Remaining known limits: readiness does not evaluate per-destination prefix match or rolling caps (Reserve does at send time); the open account detail reports readiness for that account even if DispatchHormuud would select another (only relevant with several accounts per project).

## Staging evidence (2026-12-07 17:34–17:45 +03:00, PLAT-02 working tree, owner signed in)
- Staging restarted on the PLAT-02 build (`local/superso-local.sh restart staging`); `/ready` 200; startup applied no migration (only "already applied" lines; the last applied migrations are from 09:36).
- Test project "PLAT-02 SMS test" (`0dc04ab7-a08c-41f0-8c13-2ad16ccc1592`) with dummy credentials: Hormuud (basic auth, saved without network verification) and Africa's Talking (`sandbox`, saving makes no network call).
- Ledger readiness through the API as the configuration grew: account only → `no_package`; package 1,000 credits / USD 15 / 3 months → `no_enabled_tariff`; tariff +252 v1, 1 credit/segment → ready. Integrations page: "Credit ledger ready · Destination tariff, message length and credit caps are checked for each send."
- Integration cards: Africa's Talking "ENABLED", Hormuud SMS "ENABLED" (no "unverified" suffix). Providers page: Phone "ENABLED · Codes are sent with Hormuud SMS. Prepaid credit and SMS limits apply."
- Templates (real browser): OTP SMS editor label "SMS Integration"; options "— Use provider default — | Africa's Talking (sandbox) | Hormuud SMS (staging-dummy)"; Hormuud selected through the form, template enabled, saved; after a full page reload OTP SMS still shows Hormuud. Forgot Password, Phone Change, Welcome and Login Alert SMS editors offer the same options and kept their own state (provider default, disabled).
- Routing: one `POST /v1/auth/phone/send-otp` with a temporary API key to the fictional +254 test number (no +254 tariff, so the ledger refuses before any provider call). Message log: provider `hormuud`, integration `8e645f91…` (the selected one), template `otp_sms`, status failed, error `SMS_TARIFF_UNAPPROVED`. Server log: "messaging: integration found provider=hormuud" … "event: OTP send failed provider=hormuud integration=8e645f91…". Client response: `502 {"error":"DELIVERY_FAILED"}`, identical to the Production symptom, which shows the client error alone cannot distinguish a ledger refusal from a provider failure. No SMS was sent and Hormuud was not contacted. The temporary key was deleted.
- Found and fixed during Staging: the SMS limits card said "no SMS caps" for an unsaved project while the gate applies the default 20/100/1000 caps (the form already showed them); the notice now says the defaults apply. Providers page intro no longer carries a blanket "does not prove delivery" disclaimer.
- Not exercised on Staging: an accepted Hormuud send (no Hormuud mock in Staging and no real credentials; covered by the mocked `TestHormuudPrepaidDispatchPostgres`) and any Africa's Talking send.

## Production root cause, confirmed (read-only diagnostic run by the owner with sudo, 2026-12-07 ~15:44 +01; sanitized)
- Note_project SMS integrations: Africa's Talking (enabled, updated 2026-12-04) and Hormuud (enabled, updated 2026-12-07 14:08 +01).
- OTP SMS template: enabled, **pinned to the Africa's Talking integration** (last saved 2026-11-08). Phone provider: enabled, integration field = Hormuud (saved 2026-12-07 15:20 +01); this field does not route sends.
- Message log: both failed requests on 2026-12-07 (14:06 and 15:08 +01, +252 destination) and four earlier ones (2026-11-16) were sent through **africastalking** and failed with "no recipients in response". Dispatch gate: outcome `failed` with no block reason (the gate admitted them; the provider failed). API log: messaging "SMS send failed provider=africastalking" → event "OTP send failed provider=africastalking" → extauth "upstream provider delivery failed" → client 502 DELIVERY_FAILED.
- Hormuud was never contacted: zero credit reservations for the project.
- **Root cause:** the OTP SMS template routed every phone OTP to Africa's Talking. The dashboard could not offer Hormuud in that template, and the Hormuud choice in the Phone provider settings has no routing effect. Africa's Talking accepted the HTTP call but accepted no recipient; its reason (`SMSMessageData.Message`, for example an unapproved sender ID or an account/balance issue) was discarded by the adapter, so it cannot be recovered from these historical logs. After deployment that reason is recorded (sanitized).
- Ledger on Production already met every readiness rule (account and project link enabled, caps enforced, 1,000-credit package purchased 2026-12-07 11:01 +01 expiring 2027-03-07, +252 v1 tariff enabled); the "sending is blocked" banner came only from the constant `send_ready: false`.
- **Production fix:** deploy this release, then select Hormuud SMS in Authentication → Templates → OTP SMS and save (owner action, or by the agent in the owner's signed-in session).

## Release approval report (PLAT-02)
- Candidate: working tree on afa2c87 (PLAT-02 files only; commit created after approval).
- Migrations: none. Nginx: unchanged. SDKs: no change (JS and Flutter stay 0.5.2); external React app unchanged.
- Deployment plan (runbook pattern of afa2c87): stage source and artifacts on the VPS as `deploy` (git fetch/checkout of the approved commit, `go build`, `npm ci && npm run build`); then one owner-run `sudo` script: read-only gates → backup (binary, dashboard dist, env, unit, Nginx, pg_dump) → isolated restore test (temporary cluster) → binary swap with health/readiness wait and automatic rollback → dashboard dist switch → public checks.
- Rollback: previous binary kept as `/opt/superso/current/api.prev-afa2c87`, previous dashboard as `frontend/dist-before-<commit>`, plus the backup directory. No schema change, so rollback is the binary and dist swap only.
- Post-deploy verification: health/ready 200, artifact hashes, dashboard pages (Providers, Integrations, Templates) on Note_project, Hormuud selection saved and persisted, existing package/tariff/limits unchanged, CORS/API key regression probes, PLAT-01 dashboard checks. Then the owner performs the real Hormuud OTP test.
- Known limits: readiness does not evaluate per-destination prefix match or rolling caps (checked per send); no provider-balance adjustment workflow (owner decision: unchanged); historical Africa's Talking rejection reasons are not recoverable.

## Incident reopened: Hormuud OTP still 502 after b343ac9 (2026-12-07)
Status of the incident: in-progress. PLAT-02 stays open (not done) until the owner's real OTP test passes.

### Deployment of b343ac9 (owner ran the sudo script 14:48–14:49 UTC)
Gates passed; backup `/home/deploy/backups/superso-pre-b343ac9-20261207T144833Z` (dump 94M, restore test 103/103 tables, 0 differing); backend PID 539505 sha `af559b8876350640`; dashboard `d9fe7b69e55a9f78`; health/ready/site 200; rollback assets `/opt/superso/current/api.prev-afa2c87`, `frontend/dist-before-b343ac9`. Owner then selected Hormuud in the OTP SMS template (saved 15:49:44 +01).

### Evidence (read-only diagnostic `plat02-ro-diag2.sh`, owner sudo, sanitized)
- OTP SMS template → Hormuud integration `2d30eed6…` (same project). Hormuud: bearer_token, credentials verified 13:08 UTC (token endpoint accepted them), sender ID present (7 chars), username and password present.
- Three owner sends (15:50, 15:52, 16:00 +01) to a 12-digit +252 number: gate admitted (caps/prefix/emergency stop passed), ledger reserved 1 credit each (tariff v1), adapter obtained a token and called `/api/SendSMS`; Hormuud answered **ResponseCode "209"**; adapter classified it `HORMUUD_OUTCOME_UNCERTAIN` (undocumented code), reservations held `uncertain` (3 credits), client got 502 DELIVERY_FAILED. Hormuud's `ResponseMessage` was discarded by the adapter.
- VPS → smsapi.hormuud.com reachable (HTTPS 200 on `/`, `/token` answers), so network/TLS is not the cause.

### Root cause (narrowed; the meaning of 209 is not documented)
The request reached Hormuud with valid credentials and was refused with code 209, which neither Documentation.pdf nor the live help site (smsapi.hormuud.com/Help) defines. The one field where Superso's request diverges from the documentation's only working send example is `mobile`: the example (HTTP 200) uses the 9-digit Somali national number `"61xxxxxxx"`; Superso sent `"2526…"` (12 digits). Earlier records (AUTH_VNEXT_SECURITY_AUDIT.md) state the mobile format "need[s] the first live send to confirm"; these three sends were the first real Hormuud requests from Superso. The adapter comment claiming the format was confirmed by a live test was wrong. Most probable cause: mobile format. Not proven until a send with the documented format succeeds or Hormuud's ResponseMessage names the reason.

### Fix (backend only; no migration; no SDK or public contract change)
- `pkg/messaging/hormuud.go`: `+252` numbers are sent in the documented national form (9 digits, no 252, no leading 0); other countries unchanged; malformed +252 numbers refused before any request. Every non-200 response keeps Hormuud's `ResponseMessage` (sanitized: 4+ digit runs redacted, 200 runes) in the internal error / message log, never in the public response.
- `internal/modules/auth/credit/hormuud.go`: dispatch events record a fixed reason code for provider outcomes (`HORMUUD_OUTCOME_UNCERTAIN`, `HORMUUD_WRONG_MOBILE_NUMBER`, `HORMUUD_AUTHENTICATION_FAILED`, `HORMUUD_REJECTED`, `PROVIDER_TRANSPORT_UNCERTAIN`, …) instead of an empty reason, so operators can tell configuration, policy, ledger, token, transport, rejection and uncertain outcomes apart.
- Tests: `TestHormuudMobileForm`, `TestHormuudUndocumentedCodeKeepsSanitizedMessage`, `TestClassifyNamesProviderReason`; existing payload test updated to the national form.

### Ledger notes
The 3 uncertain reservations remain held (correct: charging not established). The owner can compare Hormuud's portal balance with the last recorded 999: unchanged means the 209 sends were not charged; record the observed balance with the existing reconciliation. No ledger architecture change.

### Not verifiable without a real send
Whether 209 meant the mobile format. If the owner's next send fails again, the message log will now contain Hormuud's own ResponseMessage. The help site also lists `POST api/checkbalance` (contract undocumented; not used). Hormuud support: info@hormuud.com.

### Verification of the incident fix
- Full Go suite `.run/gate.sh`: 33 packages ok (exit 0). After the review follow-up, the affected packages re-run on disposable PostgreSQL: messaging, auth/credit, auth/service, notification (sms, service), extauth (middleware, repository, service, tests) all ok.
- Independent review (separate AI reviewer, read-only): approve. Verified `%w` wrapping keeps every `errors.Is` caller working, the public response stays the generic DELIVERY_FAILED (`extauth/handler/helpers.go`), reasons are fixed constants, and the +252 mapping fits Somali 9-digit mobile numbers (fixed lines cannot receive SMS and are now refused locally, releasing the reservation). Follow-up applied: alphabetic/alphanumeric OTP formats exist, so code-like words of the sent body are also redacted from Hormuud's text (`TestHormuudEchoedCodeIsRedacted`). Remaining low items (out of scope): Africa's Talking/notification paths still record an empty gate reason.
- Staging (restarted on the fix, no migration applied): routing unchanged — OTP to a +254 number without tariff routes to the selected Hormuud integration and is refused by the ledger before any provider call (`SMS_TARIFF_UNAPPROVED`, client 502); a malformed phone is refused with 422 `INVALID_PHONE_FORMAT`. A real Hormuud send cannot be exercised on Staging (no mock host configurable outside tests, no real credentials); the documented request/response contract is covered by the mocked adapter tests.
- SDK impact: none (JS and Flutter stay 0.5.2). Migration: none. Dashboard: unchanged by this fix (backend only).

### 0e171af result (deployed 15:15 UTC, backup `superso-pre-0e171af-20261207T151446Z`, restore 103/103; backend `bc1ed499058335c8`)
- Owner sends 16:16 and 16:18 (+01) and the agent's single authorized send from the owner's external app (supersosdk 0.5.2) at 16:25 (+01): SDK initialised, key accepted, CORS readable, E.164 valid; Superso routed to the selected Hormuud integration, gate admitted, ledger reserved 1 credit, token accepted (integration re-verified 15:15:50 UTC), request sent with the 9-digit national number; **Hormuud answered ResponseCode "209", ResponseMessage "Failed."** Client: 502 DELIVERY_FAILED (2,083 ms).
- Conclusion: the national-number change did not change Hormuud's answer, so the mobile format is **not** the cause (hypothesis refuted). Hormuud's message carries no reason. 6 reservations are held `uncertain` (6 credits).
- Remaining differences from the documented working request: `refid` ("ml-<uuid>"), `senderid`, `validity` 3600, and the message text; or an account-side restriction. These cannot be distinguished from Superso's logs.
- Next step (evidence, not code): owner-run direct contract probe `.run/hormuud-probe.sh` (ignored by Git; credentials typed at hidden prompts on the owner's machine, token never printed), one approved SMS per step: A documented minimal {mobile, message} → B + senderid → C + refid/validity → D OTP-style text. The first failing step identifies the field; if A fails, the cause is on Hormuud's side (account/API route), for Hormuud support.

### Direct Hormuud probe, step A (owner-run, owner-approved, 2026-12-07 ~18:30 +03:00)
- Documented minimal request to `POST /api/SendSMS` with Bearer token, body `{mobile: <9-digit national>, message: "Superso test"}` only: **the SMS arrived on the owner's phone** (owner confirmation). Response body not retained (probe v1 summary had a quoting bug; fixed in v2, which also keeps sanitized results in `.run/hormuud-probe-results.txt`).
- Proven: the account, API access, credentials, token flow, documented national number format and Bearer send endpoint work. Hormuud's 209 is caused by something Superso adds: `senderid`, `refid` ("ml-<uuid>"), `validity` (3600) or the OTP message text.
- Probe v1 step C was stopped by the owner before sending (it would have sent an empty senderid).
- Next: probe v2, one added field per step (B senderid, R refid, V validity, T OTP text); the first 209 names the field.

### Probe v2 step B and payload correction (2026-12-07)
- Owner-run probe v2 step B (approved): `{mobile, message, senderid: ""}` (the sender prompt was left empty) → HTTP 200, ResponseCode 200 "SUCCESS!.", MessageID returned, TotalSMS 1 (`.run/hormuud-probe-results.txt`). Steps R, V, T not run. Verified working request: `{mobile: <9-digit national>, message[, senderid: ""]}` with Bearer.
- Correction (evidence baseline, documentation-supported): the adapter sends `{mobile, message}` plus `senderid` only when configured; `refid` (documented optional, used only for Hormuud delivery reports, which Superso does not consume) and `validity` (documented optional, "zero if you don't care"; OTP expiry is enforced by Superso) are no longer sent. Duplicate protection stays on Superso's own request id (ledger), provider MessageID is still recorded as provider_ref.
- Files: `pkg/messaging/hormuud.go`, `pkg/messaging/hormuud_test.go`, `internal/modules/auth/credit/hormuud_test.go` (mock no longer depends on refid), comment-only corrections in `internal/modules/auth/credit/hormuud.go`, `internal/modules/auth/service/message_log_service.go`, `internal/modules/notification/service/notification_service.go`; `docs/services/auth.md`.
- Tests: full `.run/gate.sh` 33 packages ok (exit 0); after the review fixes messaging, auth/credit, auth/service, notification/service ok. New `TestHormuudPayloadWithoutSenderIsDocumentedMinimal`; payload tests assert exact field sets.
- Independent review (separate AI reviewer): approve with fixes — stale refid comments fixed, test lookup ordering made deterministic, the now-ineffective dashboard "default validity" setting documented (UI change deferred; low impact). Open item M1 (not a code defect): the owner's configured non-empty sender ID has not been probed directly; if Production still returns 209, the remaining difference is the sender ID (owner can clear it in the dashboard; no code change) or the OTP text.
- Staging (restarted, no migration): routing to the selected Hormuud integration unchanged; ledger refusal before any provider call (`SMS_TARIFF_UNAPPROVED`). Real Hormuud contract proven only by the owner's direct probe; mocks are not delivery proof.
- SDK impact: none (supersosdk 0.5.2 and superso_flutter_sdk 0.5.2 unchanged; request/response contract of `/v1/auth/phone/send-otp` unchanged). Migration: none.

### e0b8677 deployment (owner ran the sudo script, 2026-12-07 15:44 UTC)
Gates passed (running binary was the 0e171af build); backup `/home/deploy/backups/superso-pre-e0b8677-20261207T154402Z` (dump 94M, restore test 103/103 tables, 0 differing); backend PID 544893, sha `2a5957d55f37fc5f` (matches the VPS build of e0b8677, vcs.revision verified); health/ready/site 200; rollback asset `/opt/superso/current/api.prev-0e171af`. No dashboard, Nginx or migration change.

### External application test after e0b8677 (fresh app `~/Desktop/superso-phone-auth-test`, React + TypeScript + Vite, published supersosdk 0.5.2 from npm, only `VITE_SUPERSO_API_KEY` / `VITE_SUPERSO_BASE_URL`)
- Phone OTP send (owner-authorized number, one SMS), 2026-12-07 15:47:47 UTC: SDK initialised against `https://api.superso.live/v1`, key loaded; `POST /v1/auth/phone/send-otp` → **HTTP 200, success true, 2,111 ms**; the app reached the code screen. First accepted Hormuud send through Superso in this incident (previous attempts: 502 / ResponseCode 209).
- **Not yet confirmed:** SMS receipt on the phone, OTP verification (`auth.phone.login`), session establishment, session restoration, sign-out, and the Production message log / credit ledger settlement for this send. The browser tab was closed before the outcome was observed.

### OAuth initiation milestone (owner report, 2026-12-07)
- The same external app was extended with Google and Facebook sign-in using only the SDK's documented API: `createPkcePair()` → `auth.{google,facebook}.start({ redirect_uri, code_challenge })` → redirect to `authorization_url` → return to `http://127.0.0.1:5180/auth/callback` (`?code=…&provider=…` or `?error=…`) → `auth.{provider}.complete({ code, code_verifier })`. No custom HTTP, no provider secrets in the app; type check and production build pass. The deprecated `signIn()` is not used.
- **Owner confirmed:** both Google and Facebook started through Superso Live Production and redirected to the providers' official sign-in pages (start endpoint, provider configuration and allowed return URL accepted).
- **Not yet confirmed:** provider callback to Superso, return to the app, `complete`, session creation, completed sign-in, restoration and sign-out, for each provider independently.
- No code change or deployment was made for this milestone (owner instruction: no further changes or deployments for now).

### Open acceptance items (PLAT-02 not done)
1. Phone OTP: SMS receipt, verification, session, restoration, sign-out; ledger shows the send confirmed (1 credit) and message log `sent`.
2. Six earlier `uncertain` Hormuud reservations (209 refusals): compare the Hormuud portal balance and record it with the existing reconciliation.
3. Google and Facebook: full callback → complete → session for each.
4. PLAT-01 Production dashboard checks (still open in work/tasks/PLAT-01.md).
5. Follow-ups: dashboard "default validity" setting is now ineffective for Hormuud (UI note or removal); the owner's configured non-empty sender ID was used in the successful 15:47 send only if configured at that time — confirm from the message log when convenient.

### Phone OTP sign-in evidence (owner Production dashboard screenshots, 2026-12-07)
- Note_project user `+252771210602` (public id `usr_45c368f7dbff5f6e`), provider PHONE, created and last login 2026-12-07 19:10:48 (owner local time), last IP recorded, **Phone verified: Yes**: a real OTP was delivered through Hormuud, verified and a sign-in session was created through Production. SMS usage today: 13 (dashboard).
- The same user is shown as Account status UNVERIFIED: account-status derivation defect, handled in PLAT-03 (status uses the email flag only).
- Still open for PLAT-02: session restoration and sign-out evidence from the external app, ledger settlement for the accepted sends, reconciliation of the six uncertain reservations.
