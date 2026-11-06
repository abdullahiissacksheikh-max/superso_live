# Admin-controlled developer access

Verified locally on 4 November 2026 (Africa/Nairobi). The feature runs in the existing Go API and React app. No new identity store, service, or external SDK dependency was introduced.

## Observation and approved scope

The read-only observation was delivered before the revised implementation resumed. The continuation authorized the additive migration, first-party stream revocation and restoration of SDK-facing files. No applicable project-memory file was found.

- [Original schema](../../backend/migrations/001_create_admins_table.sql) and [embedded migration](../../backend/internal/modules/admin/migrations/001_create_admins_table.sql): PostgreSQL `admins` stores UUID, unique username/email, bcrypt hash, profile, role, status, verification and timestamps. The original migrations were not edited.
- Former React Register → `POST /api/v1/admin/register` → Admin handler/service → validation and bcrypt → repository insert into `admins` as active `admin`. The existing Login calls `POST /api/v1/admin/login`, looks up the same table by email, verifies the same hash and issues a JWT. There was no separate Admin identity or login. The old `super_admin` role existed in the schema and claims but had no dedicated management area; legacy `admin` meant developer and remains compatible.
- The [new create handler](../../backend/internal/modules/admin/handler/developer_handler.go) validates the same account fields and inserts the bcrypt-backed developer into `admins`. The disposable browser suite checks the actual row and signs in through existing Developer Login without manual changes to that created account.
- Protected `/admin` uses the existing React app and website API client; a second app would duplicate routing, authentication and deployment. Existing project ownership checks remain in place. The only service-level integration outside website account management is the **first-party dashboard** Media event stream revocation check. It does not change SDK streams.
- [Additive migration](../../backend/internal/modules/admin/migrations/002_developer_access.sql) adds the developer role, session version, deactivation and password-change flags to the same table, and an account audit table. Existing rows are preserved. No bulk role migration.

## Access and lifecycle

| Identity | Website access | Developer administration |
|---|---|---|
| Visitor | Login; public signup rejected | None |
| Enabled developer or legacy `admin` | Existing dashboard and owned projects | None |
| Disabled or deactivated developer | Login and protected access denied | None |
| Super Admin | Protected Admin area; existing project ownership rules still apply | List, create, edit allowed fields, enable, disable, reset and deactivate developers; read audit |

Public `/register` redirects to Login and `POST /api/v1/admin/register` returns 403. Server guards use the live account role/status and session version. Disable, reset, and logout revoke old sessions; enabling an account does not make those sessions valid again. The dashboard uses an HttpOnly SameSite Strict cookie and removes legacy localStorage JWTs; bearer API compatibility is retained. Cookie writes check trusted origins. Open first-party event streams recheck authorization before events and on heartbeat. This does not revoke project API keys or SDK WebSocket identities.

The prior website backend had no account recovery email flow. Super Admins set a temporary password, deliver it through their trusted channel, and the developer must replace it through existing Change Password before accessing projects. No email, plaintext password response or reset token is generated. Deactivation retains the account, projects and audit history and cannot be undone through Enable. Super Admin accounts cannot be targeted through developer management; destructive self-deletion is blocked. Audit writes accompany lifecycle transactions, and developers have no audit mutation route.

## Website setup and rollout

1. Deploy the frontend and backend together with the existing database and signing configuration. Serve the website and API over HTTPS in production, preferably under the same origin. The existing development origin allowlist is for localhost. This rework adds no migration.
2. If a trusted Super Admin already exists, sign in and open `/admin`; no setup code is necessary. Otherwise generate a random 32-byte code encoded as 64 hex characters in a trusted environment (for example, with `openssl rand -hex 32`). Keep the code private. Calculate the SHA-256 digest of the **exact 64-character text**, without a newline (for example, `printf '%s' "$owner_code" | openssl dgst -sha256`). Configure only the 64-character digest as the backend secret environment setting `SUPER_ADMIN_SETUP_SHA256`, using the existing deployment configuration. Never use a frontend/Vite environment variable or put the code in a URL.
3. Open `/admin/setup` on the website and enter the private code and a new owner's account details. Use an unused email and username: setup never promotes an existing developer. The backend validates the proof and fields, hashes the password, and creates the owner plus an audit record atomically. The page then redirects to the existing sign-in form.
4. Sign in and open `/admin`. The setup form is closed after the first owner or setup audit record exists. Remove the digest from deployment configuration after successful setup. Subsequent management requires a server-verified Super Admin session.

No production deployment, owner promotion, migration against real data, or production TLS/cookie verification was performed.

## Acceptance

| Area | Result | Evidence |
|---|---|---|
| Original architecture and persistence | PASS | Original migration and signup/login traced; no duplicate identity store. |
| Existing Developer Login | PASS | Chrome signs in an Admin-created account, opens the existing dashboard and reloads an owned project; legacy account login also passes. |
| Public registration disabled | PASS | No signup link; direct register redirects; public backend attempts denied. |
| Bootstrap and server authorization | PASS | Disposable website setup, single-owner concurrency and replay rejection; unauthenticated and developer requests denied; role injection rejected. |
| Creation and profile edits | PASS | Existing `admins` row, bcrypt format, validated profile, duplicate/invalid request rejection; UI changes survive reload. |
| Enable, disable and session revocation | PASS | Login and old JWT blocked, fresh login after enable, pre-existing first-party SSE closed within test deadline. |
| Password reset | PASS | Temporary password flow tested through existing change form; old credentials revoked; no password leakage. |
| Audit and safe deactivation | PASS | Actor/target/action/time verified; developer audit mutations denied; Super Admin protected and owned project retained. |
| Desktop/mobile | PASS | Chrome 1440px and 390px, list/detail/overview and visual inspection. |
| Regression and scope | PASS | First-party acceptance and full default backend suite; SDK packages and SDK-facing files match pre-task baseline. |
| Independent security review | PASS | Password-change revocation race, CSRF continuation and open-stream revocation fixed and verified. Final scope review found no unresolved critical/high findings within scope. |
| Production, external SDK acceptance | NOT VERIFIED | No rollout or final SDK suite. Restored SDK acceptance scripts are unchanged and still assume public signup for fixtures; they are not part of this website acceptance. |

Exact verification:

- `UI_TOOLS=/tmp/superso-focused-tools/node_modules acceptance/admin-access/run.sh`: 23 real Chrome/PostgreSQL acceptance groups. [Detailed QA evidence](../../acceptance/admin-access/QA_REPORT.md).
- From `frontend`: `UI_TOOLS=/tmp/superso-focused-tools/node_modules node tests/admin-access/ui/run_ui_tests.mjs`: 14 passed, zero failures or skips. `npm run build -- --outDir /tmp/superso-admin-access-dist`: passed, with Vite bundle-size and external-output-directory warnings.
- From `backend`: `go test -p 1 ./...` and `go vet ./...`: passed; 19 packages reported successful tests. Opt-in database cases require disposable DSNs. Independent `go test -race ./internal/middleware ./internal/modules/admin/service -count=1 -v`: three top-level tests passed, including three password-race subcases. The current website setup race check uses concurrent HTTP requests and disposable PostgreSQL.
- Earlier first-party regression runners for API-key copy and focused dashboard operations passed after adapting disposable developer fixture creation. No SDK regression result is claimed for the revised scope.

The architecture reviewer, backend implementer, frontend implementer and independent QA worked in bounded roles. The manager integrated fixes and reran the final checks. No real accounts, project data, SDK files, or unrelated production configuration were modified.

## Changed source, tests and documentation

Paths below are relative to the repository root. Generated caches and build outputs are excluded.

- `acceptance/admin-access/QA_REPORT.md`
- `acceptance/admin-access/browser.cjs`
- `acceptance/admin-access/run.sh`
- `acceptance/api-key-copy/browser.cjs`
- `acceptance/api-key-copy/run.sh`
- `acceptance/focused-tasks/browser.cjs`
- `acceptance/focused-tasks/run.sh`
- `acceptance/lib/developer-fixtures.cjs`
- `acceptance/lib/provision-owner.sh`
- `backend/cmd/api/main.go`
- `backend/internal/middleware/account_auth_test.go`
- `backend/internal/middleware/auth.go`
- `backend/internal/middleware/browser_session.go`
- `backend/internal/middleware/stream_session_security_test.go`
- `backend/internal/modules/admin/dto/admin_dto.go`
- `backend/internal/modules/admin/handler/admin_handler.go`
- `backend/internal/modules/admin/handler/developer_handler.go`
- `backend/internal/modules/admin/migrations/002_developer_access.sql`
- `backend/internal/modules/admin/migrations/migrations.go`
- `backend/internal/modules/admin/model/admin.go`
- `backend/internal/modules/admin/repository/admin_repository.go`
- `backend/internal/modules/admin/repository/logout.go`
- `backend/internal/modules/admin/routes/admin_routes.go`
- `backend/internal/modules/admin/routes/developer_routes.go`
- `backend/internal/modules/admin/service/admin_service.go`
- `backend/internal/modules/admin/service/logout.go`
- `backend/internal/modules/admin/service/password_revocation_test.go`
- `backend/internal/modules/admin/validator/admin_validator.go`
- `backend/internal/modules/analytics/tests/analytics_test.go`
- `backend/internal/modules/apikey/tests/lifecycle_test.go`
- `backend/internal/modules/database/repository/collection_purge_test.go`
- `backend/internal/modules/extauth/tests/token_expiry_test.go`
- `backend/internal/modules/media/api/stream.go`
- `backend/internal/modules/media/tests/harness_test.go`
- `backend/internal/testsupport/dashboard_auth.go`
- `backend/pkg/auth/jwt.go`
- `docs/internal/ADMIN_CONTROLLED_DEVELOPER_ACCESS_REPORT.md`
- `frontend/README.md`
- `frontend/src/components/ui/AvatarDropdown.tsx`
- `frontend/src/hooks/useMediaEvents.ts`
- `frontend/src/pages/admin/AdminArea.tsx`
- `frontend/src/pages/admin/admin-access.css`
- `frontend/src/pages/auth/Login.tsx`
- `frontend/src/pages/auth/Register.tsx`
- `frontend/src/pages/dashboard/ChangePassword.tsx`
- `frontend/src/pages/dashboard/DeleteAccount.tsx`
- `frontend/src/routes/AppRoutes.tsx`
- `frontend/src/routes/ProtectedRoute.tsx`
- `frontend/src/routes/SuperAdminRoute.tsx`
- `frontend/src/services/api.ts`
- `frontend/src/services/auth.service.ts`
- `frontend/src/services/developer-access.service.ts`
- `frontend/src/store/authStore.ts`
- `frontend/src/types/admin.types.ts`
- `frontend/src/utils/token.ts`
- `frontend/tests/admin-access/ui/run_ui_tests.mjs`
- `frontend/tests/admin-access/ui/ui.test.tsx`

## React first-owner rework: current verification and changes

Before editing, the current source was traced from the Developer dashboard's New Project modal through `useProjects` and the existing project service, and separately from Login through the Admin handler, account repository, bcrypt check and shared dashboard JWT guard. Developer management already used the first-party React API client and PostgreSQL `admins`. The separate offline provisioner was the only rejected workflow; the setup rework leaves the approved website account, login, project and developer-management contracts in place.

Current path: `OwnerSetup.tsx` → `GET /api/v1/admin/setup` for availability and `POST /api/v1/admin/setup` for submission → Admin setup handler → account repository → existing `admins` and `admin_access_audit`. A fixed server-assigned role, strict request fields, random-code digest verification, and a transaction lock with a fresh closure check prevent arbitrary role selection, promotion, and competing first owners. Neither the code nor the password is returned. The setup form does not persist the code or put it in the URL. Do not enable request-body logging on this route at the reverse proxy or API gateway.

| Check | Result | Evidence |
|---|---|---|
| First-run React and subsequent access | PASS | 23 live groups, zero failures; Chrome submitted setup and signed in through the existing login. Closed form and API replay rejection verified. |
| Proof, role injection, concurrent requests | PASS | 4 isolated HTTP/PostgreSQL groups; concurrent responses 201 and 409, one owner and one audit record. Existing developer remained unchanged. Audit-based closure survived a fixture-only role demotion. |
| Developer and project continuity | PASS | Admin-created developer stored in `admins`, signs in through the website, creates an owned project with the unchanged New Project form; disabled and old re-enabled sessions denied; existing project retained on deactivation. |
| Independent review | PASS | Read-only review of the setup handler, repository, main wiring and React form reported no critical/high issues. |
| SDK and unrelated services | PASS | 454 baseline SDK-related files compared by digest, zero differences. No unrelated service runtime or project-flow code modified by this rework. |
| Production rollout and third-party logging | NOT VERIFIED | Only disposable databases and local Chrome were used. Configure the digest and HTTPS on the intended deployment before first use. |

Commands for this rework:

- `UI_TOOLS=/tmp/superso-focused-tools/node_modules acceptance/admin-access/run.sh` — 23 groups passed.
- `ADMIN_ACCESS_RACE=1 UI_TOOLS=/tmp/superso-focused-tools/node_modules acceptance/admin-access/run.sh` — 4 groups passed.
- From `backend`: `go test -count=1 ./...` — 19 packages reported successful tests, including two focused setup handler tests. `go vet ./...` — passed. Opt-in cases may skip without their disposable DSNs.
- From `frontend`: `UI_TOOLS=/tmp/superso-focused-tools/node_modules node tests/admin-access/ui/run_ui_tests.mjs` — 14 passed, 0 failed/skipped. `npm run build -- --outDir /tmp/superso-web-setup-dist` — TypeScript and Vite build passed; Vite emitted bundle-size and external-output-directory notices. No frontend lint script is configured.
- `UI_TOOLS=/tmp/superso-focused-tools/node_modules acceptance/api-key-copy/run.sh` — 6 groups passed. Same environment with `acceptance/focused-tasks/run.sh` — 3 groups passed. Both used the new shared website setup fixture.
- `gofmt` on changed Go files, `bash -n` on edited fixture scripts, and `node --check acceptance/admin-access/browser.cjs` — passed.

Files specific to this rework:

| File | Change |
|---|---|
| `backend/cmd/api/main.go` | Mount first-run setup before the protected Admin route group using the running API database and server environment. |
| `backend/internal/modules/admin/handler/owner_setup.go` | Availability and proof-gated setup; strict payload and safe responses. |
| `backend/internal/modules/admin/handler/owner_setup_test.go` | Missing/malformed configuration, bad proof, injected role, origin denial, and no-store checks. |
| `backend/internal/modules/admin/repository/owner_setup.go` | Transactional account and audit insertion with one-time closure. |
| `backend/cmd/admin-bootstrap/main.go` | Removed retired CLI. |
| `backend/internal/modules/admin/bootstrap/bootstrap.go` | Removed offline provisioner and promotion path. |
| `backend/internal/modules/admin/bootstrap/bootstrap_integration_test.go` | Removed CLI-only integration tests; covered by real HTTP race acceptance. |
| `frontend/src/pages/auth/OwnerSetup.tsx` | One-time React form and closed state, using existing form controls and API client. |
| `frontend/src/routes/AppRoutes.tsx` | Add first-run route without changing protected Admin or Developer Login. |
| `frontend/README.md` | Point operators to website setup and deployment instructions. |
| `acceptance/admin-access/browser.cjs` | Real setup, race, closure, authorization and New Project browser checks. |
| `acceptance/admin-access/run.sh` | Configure disposable proof and remove CLI build. |
| `acceptance/lib/provision-owner.sh` | Create disposable fixture owners through the same setup API. |
| `acceptance/lib/developer-fixtures.cjs` | Update fixture documentation to web setup. |
| `acceptance/api-key-copy/run.sh` | Adapt shared disposable owner fixture; no API-key runtime change. |
| `acceptance/focused-tasks/run.sh` | Adapt shared disposable owner fixture; no runtime change. |
| `acceptance/admin-access/QA_REPORT.md` | Current acceptance instructions and evidence. |
| `docs/internal/ADMIN_CONTROLLED_DEVELOPER_ACCESS_REPORT.md` | Architecture, rollout, exact evidence and scope. |

No real developer accounts, projects, API keys or production data were changed.
