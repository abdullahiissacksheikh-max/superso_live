# Production verification report

Production = `https://api.superso.live` (backend) and `https://superso.live` (dashboard) on the VPS. Agents have no Production credentials and never sign in to the Production dashboard; Production project keys are created by the owner.

## Verified (by release scripts, owner-run with sudo)

| Release | Checks |
|---|---|
| every release | live API ready before the change; running binary hash = expected previous build; staged binary `vcs.revision` = released commit; backup + isolated restore test; health/ready 200 within 3 s after activation; dashboard 200 |
| `2438cdd` … `a62c4f7` | unauthenticated SDK and dashboard routes answer 401 (`/v1/database/collections`, `/v1/v1/payment/gateway` via alias, `/v1/payment/refund`, `/api/v1/projects/<id>/{payment/gateway,security/policies,payment/gateway/callback-hosts}`); unknown Stripe webhook project 404 |
| `1e8d068` | 3 payment/Stripe migrations recorded; 5 new `payment_transactions` columns present |
| `20b7625` | 2 authorization migrations recorded; 6 report-only service rows (2 projects × 3); 0 trusted keys |
| read-only exposure counts | 1 developer account, 1 project owner, 2 projects (ARCH-13: no cross-developer exposure possible); 0 `users:admin` keys; 0 rule rows whose meaning changes |

TRUSTED_PROXIES in Production: set, loopback proxy, `X-Real-IP` (owner-verified, decision 8).

## Pending — key-based Production check (owner action)

The authorization contract with a real Production project key needs a key that only the owner can create. Script: [production_verify_060.mjs](evidence/production_verify_060.mjs) (published `supersosdk@0.6.0`; 14 checks, all refused before any side effect: no user registration, no email/SMS, no payment, no document/file/notification created). **Dry run against Staging: 14/14** ([result](evidence/production_verify_060_staging_dryrun.json)).

Owner steps: create a disposable project in the Production dashboard and an ordinary key (read/write/delete, no domains/IPs, not trusted); run the script as documented in its header with `SUPERSO_API_KEY` in the environment (the key is never printed); share the JSON output (contains no secrets); delete the disposable project.

Status: **not yet verified in Production with a project key**. Not verified either: the new dashboard screens in a signed-in Production browser session.

## Closure verification on Production b101644 (2026-12-08, 22:47-23:05 EAT)

Owner-authorised disposable project and restricted key, created through the owner's signed-in dashboard session (built-in browser).

| Step | Result |
|---|---|
| Disposable project "ZZ closure verify (disposable)" created in the dashboard | ok |
| Key `closure-verify`, read/delete, 30 days, **not trusted**, no IP/domain | created in the dashboard UI |
| Dashboard rejections: trusted key without IP → "requires at least one Allowed IP"; trusted key with private IP → "must be public addresses"; invalid domain; invalid IPv4 | all refused with field messages |
| `production_verify_060.mjs` (supersosdk@0.6.0) | **14/14** ([json](evidence/production_verify_060_b101644_result.json)) |
| Closure key-only checks (`prod_closure_extra.mjs`) | **6/6** ([json](evidence/production_closure_b101644_result.json)): key-only device list 401 MISSING_ACCESS_TOKEN; `preferences/all` 403 TRUSTED_KEY_REQUIRED; languages 200; channels 200; garbage bearer 401; unknown payment 404 |
| Key handling | the key went from the dashboard Copy button to the clipboard to the script's environment; it was never printed or written to a file; the clipboard was cleared afterwards |
| Side effects | none: no user registered, no email/SMS, no payment, no notification, no file. (A refused document create left a default "Auth Only" rules row for `prod_check_collection` in the disposable project: pre-existing behaviour, tracked.) |
| Cleanup | key deleted in the dashboard (list shows "No API keys yet"); project deleted (name confirmation); "All" filter no longer lists it; the owner's 2 projects untouched |

### Authenticated dashboard verification (same session, desktop and 375 px mobile)

| Area | Result |
|---|---|
| Security overview | enforcement modes, would-deny panel ("No would-deny requests recorded"), policy pickers, role review all load; no horizontal overflow at 375 px |
| Mode switch | Notifications → report-only needs a confirmation naming the weakening; persisted after reload; badge "Report-only" |
| Policies | `ai.chat` → "No one" saved (custom v1); role policy on a user-writable collection refused (422 "Role source not protected") with an inline message; empty role fields show inline validation |
| API keys | creation, validation messages, copy, delete with typed confirmation |
| Callback hosts (Payments → Gateways) | section present; shows "Connect WaafiPay first" when no gateway (404 handled). Saving hosts was **not** tested on Production because it needs a real gateway; covered on Staging (D API check) |
| Trusted-proxy capability | `GET …/security/capabilities` answered 200 on Production and the trusted-key toggle stayed enabled (the dashboard disables it only when the server reports `trusted_proxies_configured: false`), so **Production reports trusted proxies as configured**. The exact `TRUSTED_PROXIES` value was not read (no Production environment access); whether it matches the real proxy chain remains an owner-verified item |
| Dashboard findings (minor, not fixed) | project card shows "Created -1d ago" for a just-created project (relative-time sign/timezone); a stale trusted-key IP error stays visible after the toggle is turned off and the IP removed |
