# Global Developer Login Access

## Local setup diagnosis — 4 November 2026

The frontend at localhost:5173 uses the existing API on localhost:8080. The running API's `GET /api/v1/admin/setup` returned `available: false`. The API process was running from the backend directory. Neither its launch environment nor the backend dotenv configuration supplied `SUPER_ADMIN_SETUP_SHA256`. Using that configured database connection in a **read-only transaction**, the count was **0 Super Admins and 0 first-owner audit records**. The page correctly interpreted the boolean but showed the same generic text for completed and unconfigured setup. Missing configuration, not completed setup, was the observed cause.

The revised API reports a safe setup reason. The page distinguishes unconfigured setup from completed setup. The proof is still verified only on the server; the original transaction and permanent closure rules are unchanged. Normal navigation exposes no setup or signup link. Public registration is still blocked in React and the backend. No real Super Admin was created or promoted. To create the first owner, use the secure digest and website setup instructions in [the account access report](ADMIN_CONTROLLED_DEVELOPER_ACCESS_REPORT.md).

## Persistence and enforcement

The Admin overview reads and updates `/api/v1/admin/developer-login`. Both methods require an authenticated account whose current database role is Super Admin. Cookie writes use the existing origin guard. The UI confirms OFF, shows status and last update, and reports the actual save result.

The additive Admin migration `admin_003_developer_login_policy` seeds one PostgreSQL policy row, default ON. It records the last change and actor. The row lock serializes writes; changing to OFF advances the session versions of the `developer` and legacy `admin` roles in the same transaction as the policy and audit event. Changing to ON does not restore revoked tokens or rewrite any individual account status. No-op updates do not create audit events.

Developer login checks the policy before minting a token. The shared dashboard guard reads the account and policy in the same database snapshot and rejects blocked developer sessions. The existing first-party stream guard uses the same account lookup. The Super Admin login and session checks are exempt from the global gate. This does not change project API-key authentication or SDK behavior.

## Acceptance

| Requirement | Result | Evidence |
|---|---|---|
| Existing Super Admin logs in and opens Admin | PASS | Disposable owner signs in after setup, while OFF, and again after backend restart. |
| Setup cannot create a second Super Admin | PASS | Closed form and replay rejection after the first owner; developer promotion denied. |
| No public signup | PASS | Chrome finds no signup link; /register redirects and the public API rejects creation. |
| ON permits active developers | PASS | Fresh active credentials accepted before OFF and after re-enabling. |
| OFF blocks new and existing developer access | PASS | Browser login shows explanatory error; old authenticated request receives the policy denial. |
| Super Admin independent of OFF | PASS | Fresh Chrome session signs in and renders Admin with switch OFF. |
| Old sessions and individual disable preserved | PASS | Prior JWT still rejected after ON; individually disabled account cannot sign in. |
| Persistence | PASS | OFF survives Chrome refresh and an actual stop/start of the API process against the same disposable database. A separate frontend process restart was not tested. |
| Unauthorized read/write denied | PASS | Authenticated developer receives 403 for both GET and PUT; cancelling confirmation leaves ON unchanged. |
| Project and service continuity | PASS | Existing Developer New Project form works; project, API-key and Database settings fixture rows match before and after toggling. |
| Independent review | PASS | Read-only review found no critical/high issues in authorization, proof, atomic updates or revocation. |
| Production activation | NOT VERIFIED | Existing backend was only queried for diagnosis. No real migration, config changes, switch update or account creation was performed. |

Commands:

- `UI_TOOLS=/tmp/superso-focused-tools/node_modules acceptance/admin-access/run.sh` — exit 0, **25 Chrome/PostgreSQL groups passed**, plus backend restart verification.
- From backend: `go test -count=1 ./...` — exit 0, 19 packages reported successful tests; opt-in cases may skip without their disposable DSNs. `go vet ./...` — exit 0.
- From frontend: `UI_TOOLS=/tmp/superso-focused-tools/node_modules node tests/admin-access/ui/run_ui_tests.mjs` — **14 passed, 0 failed/skipped**. `npm run build -- --outDir /tmp/superso-global-login-dist` — TypeScript and production build passed; Vite emitted bundle-size and external-directory notices. No frontend lint script is configured.
- Shell and JavaScript syntax checks: `bash -n acceptance/admin-access/run.sh` and `node --check acceptance/admin-access/browser.cjs` — passed.

## Changed files

| File | Purpose |
|---|---|
| `backend/internal/modules/admin/migrations/003_developer_login_policy.sql` and `migrations.go` in the same directory | Default-ON persisted singleton and migration registration. |
| `backend/internal/modules/admin/repository/developer_login.go` and `admin_repository.go` in the same directory | Read policy, atomically save/revoke/audit, expose login lookup. |
| `backend/internal/modules/admin/handler/developer_login.go` and `backend/internal/modules/admin/routes/developer_routes.go` | Super Admin policy endpoints. |
| `backend/internal/modules/admin/service/admin_service.go` and `backend/internal/modules/admin/handler/admin_handler.go` | Enforce policy at login and return the clear denial. |
| `backend/internal/modules/admin/handler/owner_setup.go` and `owner_setup_test.go` in the same directory | Distinguish setup status without weakening proof or closure; adapt unconfigured handler test. |
| `backend/cmd/api/main.go` and `backend/internal/middleware/auth.go` | Necessary shared session enforcement, including existing first-party stream checks, without edits to service implementations. |
| `frontend/src/pages/admin/DeveloperLoginControl.tsx` and `AdminArea.tsx` in the same directory | Overview switch, status, update timestamp, confirmation, feedback. |
| `frontend/src/pages/auth/OwnerSetup.tsx` and `frontend/src/services/api.ts` | Setup explanations and session rejection handling. |
| `acceptance/admin-access/browser.cjs` and `run.sh` in the same directory | Real UI, policy, isolation and restart checks; wait for deactivation completion before asserting. |
| `docs/internal/DEVELOPER_LOGIN_ACCESS_REPORT.md` | Diagnosis, rollout and verification evidence. |

454 baseline SDK-related files compared with zero differences. No SDK, unrelated service runtime, real account or project data was changed. Deploy/restart the updated API to apply the new migration before using the switch; first-owner setup still needs securely configured proof.
