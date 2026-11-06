# Super Admin Website Settings API route verification

## Root cause and resolution

The failing browser request used the configured Go API URL, `http://localhost:8080/api/v1/admin/website-settings`. Vite served the page from port 5173. The repository's Vite config has no API proxy. During the original inspection, port 8080 belonged to an older Go executable from 4 November. Its symbols lacked Website Settings registration. Its public presentation and readiness paths returned JSON 404 with `Cannot GET`. An anonymous request to the protected path returned 401 from the existing middleware, which by itself did not establish that the settings handler was registered.

At the 6 November continuation, neither original listener was running. A fresh build from the current tree, started with disposable local PostgreSQL, served the exact 8080 API and 5173 frontend URLs. Chrome observed authenticated GET 200 with JSON from Go and the workspace draft. Current Go already calls `RegisterWebsiteSettingsRoutes` and `RegisterWebsiteAssetRoutes` under `/api/v1`. No route duplication, proxy change, auth bypass or error suppression was needed. The temporary listeners were shut down and the disposable database cleaned up after acceptance.

The original local `backend/.env` is ignored and contains the development Neon pooler. Do not start the fresh backend against that old credential. Before running against the user's existing data, provision an approved development connection privately, or finish the separate VPS backup, restore and cutover. Starting the fresh binary against a new database or old credential is not a substitute for reconnecting the existing workspace data.

## Registered API

- `GET` and `PUT /api/v1/admin/website-settings` load and save the workspace.
- `POST /api/v1/admin/website-settings/{publish,discard,restore,assets}` use the existing JWT and Super Admin guards.
- `GET /api/v1/website-settings/login` exposes the published configuration. Production frontend config uses `https://api.superso.live/api/v1`. The Vite production bundle contains the expected HTTPS origin. Production routing was not exercised by the local browser.

## Evidence and changes

| Area | Status | Evidence |
|---|---|---|
| Development GET, PUT, publish, discard, restore | PASS | `acceptance/website-settings/run.sh` with ports 5173/8080 ran Chrome and the existing Go API. GET returned HTTP 200 and JSON. The saved draft survived browser reload and stayed private until publication. Discard and restore were checked against real persisted snapshots. |
| Asset workflow | PASS | The opt-in same-port run used the configured Cloudinary preset privately. PNG upload and replacement returned HTTP 201. Chrome rendered the published CDN image after an HTTP 200 fetch. The editor removed the asset reference. SVG disguised as PNG was rejected. |
| Authorization | PASS | Independent main-binary HTTP test on port 18084 verified 401 anonymous and 403 authenticated Developer for all six protected operations, unchanged revision, owner GET 200 and structured owner upload 422 for invalid raster. Independent PostgreSQL integration also passed draft/public isolation and stale-write conflict handling. |
| Branding | PASS | Super Admin and Developer headers and Login show Superso Live with current defaults. Existing custom published login content still applies. Chrome checked real sign-in and the headers at widths 390, 768 and 1440. Separate fixture screenshots verified Admin, Developer and Login at three sizes. |
| Build and regression | PASS | `go test -count=1 -p 1 ./...` reported 21 packages OK, `go vet ./...` exited 0 and `npm run build` succeeded. |
| Existing workspace and production | BLOCKED | No approved replacement connection was provided for the old development process, and the VPS database password remains a placeholder. VPS API and data cutover are not active. See the database readiness report. |

The continuation changed `acceptance/website-settings/run.sh` and `browser.cjs` to exercise the original ports, assert real network responses, draft reload, discard, and access boundaries. Header/title changes from the preceding checkpoint are in `frontend/index.html`, `frontend/src/layouts/{AppLayout,AuthLayout}.tsx` and `frontend/src/pages/admin/AdminArea.tsx`. The route implementation and API client did not require changes. One acceptance rerun exposed a timing-sensitive header assertion immediately after navigation. Waiting for the rendered header resolved it.

The existing React admin-access UI suite also passed all 14 tests with the temporary esbuild/jsdom tools. The final no-provider rerun exited 0 and verified all protected operations independently of the earlier Cloudinary pass. Logs for this checkpoint are `/tmp/superso-website-route-default-ports.log`, `/tmp/superso-website-route-auth-final.log`, `/tmp/superso-resume-admin-ui.log`, and `/tmp/superso-resume-go.log`.
