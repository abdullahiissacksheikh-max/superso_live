# Platform: accounts, projects, API keys, website settings

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Overview
Super Admin and developer accounts, developer access policy, projects, project API keys, public login branding.

## Architecture
Dashboard-only management; API key validation is shared by SDK routes.
Source: [backend/internal/modules/admin](../../backend/internal/modules/admin), [backend/internal/modules/project](../../backend/internal/modules/project), [backend/internal/modules/apikey](../../backend/internal/modules/apikey).

## API contract
`/api/v1/*`. References: [API keys and lifecycle](../internal/API_KEYS_AND_PROJECT_LIFECYCLE.md).
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>2 registrations in <code>backend/internal/modules/admin/handler/owner_setup.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/admin/setup/` | 31 |
| POST | `/api/v1/admin/setup/` | 45 |

</details>

Source: [backend/internal/modules/admin/handler/owner_setup.go](../../backend/internal/modules/admin/handler/owner_setup.go)

<details><summary>8 registrations in <code>backend/internal/modules/admin/routes/admin_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/session` | 13 |
| POST | `/api/v1/admin/register` | 18 |
| POST | `/api/v1/admin/login` | 21 |
| POST | `/api/v1/admin/logout` | 22 |
| GET | `/api/v1/admin/me` | 26 |
| PUT | `/api/v1/admin/profile` | 27 |
| PUT | `/api/v1/admin/password` | 28 |
| DELETE | `/api/v1/admin/account` | 29 |

</details>

Source: [backend/internal/modules/admin/routes/admin_routes.go](../../backend/internal/modules/admin/routes/admin_routes.go)

<details><summary>11 registrations in <code>backend/internal/modules/admin/routes/developer_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/admin/developers/stats` | 13 |
| GET | `/api/v1/admin/developer-login/` | 15 |
| PUT | `/api/v1/admin/developer-login/` | 16 |
| GET | `/api/v1/admin/developers/` | 17 |
| POST | `/api/v1/admin/developers/` | 18 |
| GET | `/api/v1/admin/developers/:id` | 19 |
| PUT | `/api/v1/admin/developers/:id` | 20 |
| PUT | `/api/v1/admin/developers/:id/status` | 21 |
| DELETE | `/api/v1/admin/developers/:id` | 22 |
| GET | `/api/v1/admin/developers/:id/audit` | 23 |
| POST | `/api/v1/admin/developers/:id/reset-password` | 24 |

</details>

Source: [backend/internal/modules/admin/routes/developer_routes.go](../../backend/internal/modules/admin/routes/developer_routes.go)

<details><summary>1 registrations in <code>backend/internal/modules/admin/routes/website_assets.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/api/v1/admin/website-settings/assets` | 88 |

</details>

Source: [backend/internal/modules/admin/routes/website_assets.go](../../backend/internal/modules/admin/routes/website_assets.go)

<details><summary>6 registrations in <code>backend/internal/modules/admin/routes/website_settings_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/website-settings/login` | 18 |
| GET | `/api/v1/admin/website-settings/` | 27 |
| PUT | `/api/v1/admin/website-settings/` | 35 |
| POST | `/api/v1/admin/website-settings/publish` | 36 |
| POST | `/api/v1/admin/website-settings/discard` | 37 |
| POST | `/api/v1/admin/website-settings/restore` | 38 |

</details>

Source: [backend/internal/modules/admin/routes/website_settings_routes.go](../../backend/internal/modules/admin/routes/website_settings_routes.go)

<details><summary>8 registrations in <code>backend/internal/modules/apikey/routes/api_key_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/api/v1/projects/:projectId/api-keys/` | 25 |
| POST | `/api/v1/projects/:projectId/api-keys/:id/copy` | 26 |
| GET | `/api/v1/projects/:projectId/api-keys/` | 27 |
| GET | `/api/v1/projects/:projectId/api-keys/:id` | 28 |
| PUT | `/api/v1/projects/:projectId/api-keys/:id` | 29 |
| PUT | `/api/v1/projects/:projectId/api-keys/:id/rotate` | 30 |
| PUT | `/api/v1/projects/:projectId/api-keys/:id/status` | 31 |
| DELETE | `/api/v1/projects/:projectId/api-keys/:id` | 32 |

</details>

Source: [backend/internal/modules/apikey/routes/api_key_routes.go](../../backend/internal/modules/apikey/routes/api_key_routes.go)

<details><summary>8 registrations in <code>backend/internal/modules/project/routes/project_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/api/v1/projects/` | 19 |
| GET | `/api/v1/projects/` | 20 |
| GET | `/api/v1/projects/:id` | 21 |
| PUT | `/api/v1/projects/:id` | 22 |
| PUT | `/api/v1/projects/:id/archive` | 23 |
| POST | `/api/v1/projects/:id/archive` | 24 |
| POST | `/api/v1/projects/:id/restore` | 25 |
| DELETE | `/api/v1/projects/:id` | 26 |

</details>

Source: [backend/internal/modules/project/routes/project_routes.go](../../backend/internal/modules/project/routes/project_routes.go)

## Data model
`admins`, `admin_*`, `projects`, `api_keys`, `website_login_*`.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `admin_access_audit` | no | admins |
| `admin_developer_login_policy` | no | admins |
| `admins` | no | — |
| `website_login_assets` | no | — |
| `website_login_settings` | no | — |
| `projects` | no | admins |
| `api_keys` | yes | admins, projects |

## Security
Dashboard session cookie (HttpOnly, SameSite Strict) with account revalidation. Keys: hash lookup, project status, expiry, IP and origin restrictions, read/write/delete scopes, key environment `development` or `production` (distinct from `APP_ENV`).

### Browser CORS and API key Allowed Domains (PLAT-01, 2026-12-07)
The API has two browser CORS policies (`backend/cmd/api/cors.go`):

| Routes | Authentication | CORS |
|---|---|---|
| Project SDK routes `/v1` and `/v1/...` | `x-api-key` header (+ end-user bearer token) — never cookies | Any well-formed `http`/`https` origin is reflected, **without** `Access-Control-Allow-Credentials`; `Vary: Origin`; preflight cached 10 min. Malformed origins and `null` get no CORS headers. |
| Everything else (`/api/v1` dashboard, admin, website settings) | HttpOnly dashboard cookie | Fixed credentialed allowlist (`dashboardOrigins`: superso.live, www, local dashboard ports). Arbitrary origins get no CORS headers. |

CORS only lets the browser complete the exchange. Whether a key may be used from an origin is decided on the actual request by the key's own **Allowed Domains** (`apikey/policy`, enforced by `APIKeyMiddleware` and the realtime/media WebSocket upgrades), read from the database on every request (no cache, so edits, revocation, expiry and permission changes apply to the next request without a restart):

- **Empty list:** no origin restriction for that key; requests without an Origin (mobile, server, CLI) are accepted. All other checks still apply (key validity, expiry, revocation, project status, permission, Allowed IPs, user authentication, resource authorization, rate limits).
- **Non-empty list:** the request's `Origin` (or `Referer` when Origin is absent) host must equal an entry. Scheme and port are ignored (`localhost` matches every localhost port). A request with neither header is rejected (`403 ORIGIN_NOT_ALLOWED`): a domain-restricted key is a browser key.
- **Wildcards:** `*.example.com` matches any subdomain depth (`app.example.com`, `a.b.example.com`) and **not** the apex `example.com` (add it separately). Lookalikes such as `evilexample.com` or `example.com.evil.net` never match. Only a single leading `*.` is accepted.
- Origin is not authentication: it can be forged outside a browser. It is an extra control on top of keeping the key secret, permissions and resource authorization.
- Rejections (401/403) carry the CORS headers, so browser SDKs report the JSON error (for example "Requests from this origin are not allowed for this API key") instead of "Failed to fetch".

Previous behaviour (until 34d0d57): one credentialed allowlist for all routes; any other origin (for example `http://127.0.0.1:5173`) failed the preflight before the key was evaluated.

Errors generated by Nginx itself (413 body over 4 MB, 502/503/504 while the API is down or restarting) follow the same split since PLAT-01: the Production site file [`deploy/production/nginx/superso-api`](../../deploy/production/nginx/superso-api) returns JSON (`PAYLOAD_TOO_LARGE`, `SERVICE_UNAVAILABLE`, `GATEWAY_TIMEOUT`) with the origin reflected for `/v1` (no credentials) or for dashboard origins only (credentialed) elsewhere. API-generated responses are never intercepted (`proxy_intercept_errors` off), so CORS headers are not duplicated. While the API is down, Nginx answers a CORS preflight itself (204 with the same methods/headers as the API), so the browser then receives the readable 502/503/504 JSON. Its origin check is stricter than the API's (no IPv6-literal origins); that only affects these Nginx error responses.

### Dashboard permission options
Create/Edit API Key offer **Read, Write, Delete** (delete ⊇ write ⊇ read). The server-only `users:admin` scope (required, in addition to an action permission, by `/v1/users/*`) is no longer offered in the dashboard. The backend still accepts and enforces it; an existing key that holds it keeps it when edited, and the key card still lists it.

## SDK integration
SDKs take a base URL, project API key and optional user token. No SDK change is needed for the CORS policy above (supersosdk 0.5.2 sends no cookies; its headers are in the allowed list).

## Tests
Go tests in `admin` and `apikey` (none in `project`), `frontend/tests/{admin-access,api-keys,website-settings}`, `acceptance/{admin-access,api-key-copy,website-settings,focused-tasks}`.
Historical results and gate rules: [testing](../engineering/testing.md).

Risk acceptance: developer cannot reach Super Admin routes or another developer's project; revoked, expired, IP- or origin-restricted keys denied; session invalidation on password change or deactivation.

## Change history
See `git log -- backend/internal/modules/admin backend/internal/modules/project backend/internal/modules/apikey`. No per-service release history is recorded.
