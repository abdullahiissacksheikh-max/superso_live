# Superso Live login and production database

## Login branding

**PASS locally.** The fallback and fresh API defaults now display Superso Live and omit the retired supporting sentence. The login presentation also normalizes legacy published copy at render time. Existing stored settings, custom content, logos, authentication requests, sessions and redirects are preserved. The login tab title is Superso Live · Developer Login.

Files changed: `frontend/src/services/websiteSettings.ts`, `frontend/src/components/website/LoginPresentation.tsx`, `frontend/src/pages/auth/Login.tsx`, and `backend/internal/modules/admin/websettings/settings.go`. No migration is required to update the presentation.

## Production database configuration

**PASS for startup protections.** The production process loads its injected environment without a dotenv fallback. It accepts only PostgreSQL on the intended VPS loopback host and port, the intended application role and database, an actual password, and the sole URI option `sslmode=disable`. The production startup error omits connection details. Database startup and readiness have bounded timeouts. `/health` remains process health and `/ready` reports database health or HTTP 503 without connection details. The Nginx candidate routes `/ready` to Go.

Files changed: `backend/internal/config/config.go`, `backend/internal/database/postgres.go`, `backend/cmd/api/{main,readiness}.go`, and `deploy/production/api.superso.live.conf.example`. Tests changed or added: `backend/internal/config/production_database_test.go`, `backend/cmd/api/readiness_test.go`, `backend/internal/modules/admin/routes/website_settings_integration_test.go`, and `acceptance/website-settings/browser.cjs`.

**BLOCKED for active production.** At 06:32 EAT, strict SSH verified PostgreSQL accepted connections on loopback TCP 5432 and no API service was installed or active. The protected `/home/deploy/.config/superso/api.env` has one loopback target assignment, no Neon settings, mode 0600 and deploy ownership. Its containing directory is 0700. The database password remains a placeholder and the signing/encryption values are not configured. The external health probe timed out, curl exit 28 and HTTP 000. No remote environment values were changed. The Git-ignored development Neon configuration remains intact. The staged file is not evidence of the active database connection.

**NOT TESTED on production.** Authenticated identity, grants, extensions, real schema/data/migration comparison, application connectivity, restart and readiness remain pending. The previous isolated PostgreSQL restore is synthetic. This task did not run a real backup, restore or cutover. See [database migration evidence and gates](DATABASE_MIGRATION_REPORT.md).

## Test evidence

- **PASS** `npm run build` in frontend and 14 existing admin-access UI tests.
- **PASS** `go test -count=1 -p 1 ./...` reported 21 packages OK. `go vet ./...` exited 0.
- **PASS** Independent targeted Go tests checked valid encoded credentials, invalid, placeholder and remote URL rejection, developer mode compatibility, and redacted readiness responses.
- **PASS** A built API executable with a production placeholder exited 1 before connecting and emitted one redacted error line.
- **PASS** Independent Chrome, Go and disposable PostgreSQL verified fresh defaults and previously published legacy text on desktop, tablet and mobile, followed by successful developer sign-in. The manager runner also checks real local database readiness. Its first assertion expected the shorter browser title and was corrected to the shipped title.
