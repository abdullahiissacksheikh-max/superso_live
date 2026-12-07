# PLAT-03: Authentication management — status derivation, provider enforcement, Edit User, Hormuud settings
Hierarchy: Product → Authentication → PLAT-03 → workstreams PLAT-03-01…08
- Initiative / feature: authentication management improvements (owner mission 2026-12-07)
- Status: passed (acceptance checks passed; owner release approval granted 2026-12-07 in chat: "Approve release"; Production deployment and live verification pending)
- Priority: high (phone-authenticated users shown UNVERIFIED in Production)
- Owner: project owner
- Reviewer: independent reviewer (open)
- Branch: main (local, uncommitted until owner release approval)
- Target environment: Development → Staging → Production (after owner release approval)
- Credential reference/purpose (no values): local Dev/Staging accounts per docs/environments/accounts.md; no real SMS without owner approval
- JS SDK impact: to be assessed per change (goal: no change; supersosdk 0.5.2)
- Flutter SDK impact: to be assessed per change (goal: no change; superso_flutter_sdk 0.5.2)
- Dependencies: PLAT-02 (open until its acceptance evidence is complete)

## Workstreams
| ID | Workstream | Status |
|---|---|---|
| PLAT-03-01 | Investigation and planning | passed |
| PLAT-03-02 | Account status derivation (phone verified but UNVERIFIED) | passed (tests + Staging) |
| PLAT-03-03 | Provider enforcement verification (backend) | passed (15-route e2e test + Staging) |
| PLAT-03-04 | Edit User (owner API + dashboard) | passed (tests + Staging) |
| PLAT-03-05 | Hormuud Settings dialog (limits + prepaid credit) | passed (tests + Staging) |
| PLAT-03-06 | Automated regression tests | passed |
| PLAT-03-07 | Independent security and QA review | passed (approve with fixes; fixes applied) |
| PLAT-03-08 | Staging verification, release approval, deployment | in-progress (approved; deploying) |

## Investigation findings (2026-12-07, source on e0b8677)
1. **UNVERIFIED phone users (root cause).** `auth_users.verified` is the *email* verification flag; phone verification is `phone_verified`. The dashboard (`AuthUsers.tsx`, `AuthUserDetail.tsx`: `!user.verified → Unverified`), the owner list status filter (`repository/user_repository.go` `active`/`unverified` conditions) and the verified-user count on Usage (`service/usage_service.go`) all use `verified` alone, so a phone-only user can never be Active even after a successful OTP login. OTP verification and persistence are correct (`phone_verified=TRUE`, last login recorded). Fix is derivation only: no stored record is wrong, so no data correction or bulk update is needed.
2. **Provider enforcement already exists in the backend.** Every SDK route that registers, logs in, sends or verifies an OTP passes `extauth/middleware.ProviderPolicy` (403 `AUTH_PROVIDER_DISABLED` before the handler: no OTP, no SMS, no credit, no user). OAuth `start`/`complete` are behind the same policy and the browser `callback` re-reads provider + integration state (`oauth_handler.settings`), so a provider disabled mid-flow cannot create a session. Recovery (forgot/reset password) is deliberately allowed while disabled (documented: avoids lock-out; never creates a session). Existing sessions are not revoked (documented). Gap: no test proves every route is wired to the policy.
3. **Missing provider row.** A project that never saved a provider row keeps the pre-control behavior (email/phone allowed; OAuth refused because `settings` requires an enabled row). The dashboard labels this "Not configured". Changing it to deny would break existing applications that never opened the Providers page, so it is kept and the dashboard wording is made explicit (owner decision recorded below).
4. **No owner profile edit exists.** Owner routes cover role, metadata, disable/enable, reset password, delete. End-user `PATCH /v1/auth/profile` exists (name, username, avatar, country, timezone, metadata; email/phone only through OTP change flows). Uniqueness is enforced by indexes: email per project (lower), phone per project and by phone identity key.
5. **Hormuud settings layout.** SMS sending limits are project-wide (all SMS providers, gate in `credit/gate.go`); the prepaid credit ledger is Hormuud-only. Both cards render under the integrations list in `SmsControlsPanel.tsx`.

## Decisions
- Account status (owner list, filters, counts): verified identity = `phone_verified` for phone-provider accounts, `verified` (email) for all others (email/password follows the email verification policy; Google/Facebook follow the provider's verified email). Disabled always wins. No change to the SDK response contract (`verified`, `phone_verified` unchanged); the owner API adds `identity_verified` and `account_status`.
- Missing provider row: unchanged backend behavior (see finding 3); dashboard says so.
- Edit User: new owner endpoint; changing email clears email verification, changing phone clears phone verification; the account's own sign-in identity (email for email accounts, phone for phone accounts) cannot be removed; every edit is audited (changed field names only, no values).

## Changes (uncommitted)
- **Status derivation:** `model.AuthUser.IdentityVerified/AccountStatus` + `model.IdentityVerifiedSQL` (phone accounts: `phone_verified`; Google/Facebook: provider-verified email or a completed provider sign-in (`provider_uid`); email/password: `verified`); used by the owner list filters, the Usage verified count and the owner API (`identity_verified`, `account_status`, additive). Owner-created phone users: the "verified" flag now sets `phone_verified` (was the email flag). Dashboard uses `account_status` (`components/auth/accountStatus.ts`).
- **Edit User:** `PATCH /api/v1/projects/:projectId/auth/users/:userId/profile` (strict JSON: full_name, username, email, phone, country, timezone only). Service validation (email, E.164 via `CanonicalPhone`, username, country incl. accented names, IANA timezone); repository `AdminUpdateProfile` in one transaction with `FOR UPDATE`, project-scoped; new email → `verified=false`, new phone → `phone_verified=false` (phones compared canonically); the account's existing sign-in identity cannot be removed; uniqueness conflicts → 409; audit row `profile_updated_by_owner` (actor + field names, no values). Dashboard: "Edit User" in the table menu and on the user page (`components/auth/EditUserModal.tsx`; validates and sends only changed fields; custom fields stay in the existing Custom fields panel).
- **Hormuud / SMS settings:** gear (Settings) action on the Hormuud SMS and Africa's Talking cards opens a dialog with the existing SMS sending limits (labelled project-wide, all providers) and, for Hormuud, the existing prepaid credit ledger; the standalone cards are removed from the Integrations page. Same components, APIs and data (no duplication). Configure keeps credentials, sender ID and enablement.
- **Providers page:** a provider with no saved policy explains the real default (email/phone usable; Google/Facebook off). Shared dialog close button gets an accessible name.

## Verification
- Go: full `.run/gate.sh` after all fixes (incl. the activity fix): 33 packages ok, exit 0. New: `model.TestAccountStatusFollowsSignInIdentity`; e2e `extauth/tests/plat03_test.go` — status by identity incl. OAuth without email and owner-created phone users; owner edit (fields, unverified new contacts, canonical phone compare, audit content, activity view still loads, refusals: mass assignment 400, duplicate email 409, identity removal 422, invalid timezone/phone/username 422, other owner 404, other project 404, no token 401); disabled email/phone/Google/Facebook refuse 15 SDK routes with 403 AUTH_PROVIDER_DISABLED with no user, message log or SMS dispatch created; recovery stays available; re-enable lifts the refusal.
- Frontend: `tsc` clean, `vite build` ok; auth UI 23/23 (new: status helper, Edit User validation/changed-fields/legacy phone, Settings dialogs), accessibility 4/4, admin-access 17/17, analytics 9/9, api-keys 22/22, database 3/3, website-settings 11/11, api-client 4/4, query-export 6/6.
- Independent review (separate AI reviewer): approve with fixes, no high findings. Fixed: client validation of unchanged legacy values, OAuth accounts without a verified email stuck Unverified, owner-created phone users flipping to Unverified, identity guard on accounts without that identity, formatting-only phone edits clearing verification, accented countries/timezone rule, more enforcement routes in the test. Documented (not changed): an owner contact edit does not revoke sessions or a user's pending change code (a later user-confirmed change can replace it).
- Staging (owner signed in; Staging restarted on this code, no migration): Integrations shows no inline limits/credit; Hormuud and Africa's Talking gears open the dialogs (Hormuud: limits + credit; scope note shown); hourly cap 20→25 saved and persisted after a full reload ("Last saved"); verified phone user shown ACTIVE in the table; Edit User from the table menu saved email (stored unverified) and timezone, account stayed active; a second edit (country, username) saved, mass assignment refused 400, Activity view 200 with the audit entry; Phone OTP disabled → SDK `send-otp` 403 AUTH_PROVIDER_DISABLED with no message log, re-enabled → 200. Found and fixed on Staging: the audit insert left `ip_address`/`user_agent` NULL, which made the user Activity view return 500 (now '' like the existing writer; regression test added). One Staging-only audit row written by the pre-fix build remains.

## SDK / migration impact
- JS SDK `supersosdk` 0.5.2: no change. Flutter `superso_flutter_sdk` 0.5.2: no change. `/v1` request and response shapes are unchanged; only the owner (dashboard) API gains fields and one route.
- Migrations: none.

## Release approval report
- Root causes: (1) status used the email flag for every account; (2) owner profile editing did not exist; (3) provider enforcement already existed in the backend (now proven by tests); (4) SMS limits and credit were laid out as standalone cards.
- Behavior changes to note: phone accounts and Google/Facebook accounts signed in through the provider now show Active (Usage "verified users" count changes accordingly); owner-created phone users ticked "verified" now have a verified phone.
- Deployment plan: commit only PLAT-03 files; build backend and dashboard on the VPS as `deploy`; owner-run sudo script (gates, backup + isolated restore test, backend swap with automatic rollback, dashboard switch). No migration, no Nginx change.
- Rollback: previous binary `api.prev-e0b8677` and dashboard `dist-before-<commit>`, plus the backup.
