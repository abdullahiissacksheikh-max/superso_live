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
