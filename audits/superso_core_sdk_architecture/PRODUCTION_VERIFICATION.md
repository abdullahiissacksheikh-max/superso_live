# Production verification (read-only) — AUDIT-01

Date: 2026-12-08 (02:59-06:10 UTC). Method: unauthenticated HTTPS requests from the audit machine (no API key, no token) and SSH as `deploy` using the existing, previously verified key, running read-only commands only (`ls`, `sha256sum`, `go version -m`, `systemctl show/list-units`, `git log/status`, `grep`/`tail` of the deploy script and log). No sudo, no database query, no journal read, no restart, no write. Sudo-only reads (`api.env`, journal, PostgreSQL) were **not** requested; nothing in this audit needed them.

## Running build

| Check | Result |
|---|---|
| Active binary | `/opt/superso/current/api`, 32,211,177 bytes, mtime 2026-12-07 19:23:27 CET, SHA-256 `6c53f62ce3aa49cdfeecd88ca9d11264dc515529f0abe61a1df79cbf320a0fb3` |
| Embedded build info | `go1.25.14`, `vcs.revision=69b62a4ff7ec789c4fbc2aae146023cd4aee0ea2`, `vcs.time=2026-12-07T18:20:45Z`, `vcs.modified=true` (AUD-018) |
| Source tree on VPS | `/home/deploy/apps/superso_live` at `69b62a4`; `git status` shows only untracked artifacts (`backend/api-<commit>`, `frontend/dist-*`) |
| Service | `superso-api.service` active since 2026-12-07 19:23:28 CET (18:23:28 UTC) |
| Deploy log | `/home/deploy/release-deploy-69b62a4.log`: gates passed, backup `/home/deploy/backups/superso-pre-69b62a4-20261207T182252Z`, restore test 103/103 tables, backend healthy (sha `6c53f62ce3aa49cd`), frontend switched, "DEPLOYMENT COMPLETE" 18:23:32 UTC |
| Rollback binaries | `api.prev-e0b8677` (previous), and older `api.prev-*` back to `c167bce` |
| Other app | `miftax-auth-gateway.service` active (not inspected) |

Conclusion: **Production runs `69b62a4` (PLAT-03)**, deployed 2026-12-07 18:23 UTC. Repository status records still say 34d0d57 / "deploying" (AUD-017).

## Endpoint behaviour (unauthenticated)

| Request | Status | Body (truncated) | Interpretation |
|---|---|---|---|
| `GET /health` | 200 | `{"app":"Superso Core","status":"ok"}` | up |
| `GET /ready` | 200 | `{"database":"ok","status":"ok"}` | DB reachable |
| `GET /v1/payment/gateway` | 401 | `MISSING_API_KEY` | route exists |
| `GET /v1/v1/payment/gateway` | 404 | `Cannot GET /v1/v1/payment/gateway` | JS 0.5.2 payment URL fails (AUD-001) |
| `GET /payment/gateway` | 404 | `Cannot GET /payment/gateway` | unversioned base fails (AUD-011) |
| `GET /v1/users/` | 401 | `MISSING_API_KEY` | key checked before `users:admin` |
| `GET /v1/auth/me` | 401 | `MISSING_API_KEY` | |
| `GET /v1/notifications/queue/statistics` | 405 | `Method Not Allowed` | SDK route absent (AUD-008) |
| `GET /v1/notifications/queue` | 401 | `MISSING_API_KEY` | real SDK route |
| `PATCH /v1/notifications/inbox/x/click` | 405 | `Method Not Allowed` | Flutter verb wrong (AUD-009) |
| `POST /v1/notifications/inbox/x/click` | 401 | `MISSING_API_KEY` | real route |
| `OPTIONS /v1/payment/gateway`, Origin `https://miftax.com` | 204 | `Access-Control-Allow-Origin: https://miftax.com`, headers include `x-api-key` | PLAT-01 CORS active |
| `GET https://superso.live/` | 200 | | dashboard up |
| `/version`, `/api/v1/version` | 404 | | no version endpoint (commit only visible via SSH) |

Not verified (requires credentials or sudo; owner decision): authenticated `/v1/users/*` with a real `users:admin` key, real payment calls (forbidden), Nginx access-log format for WebSocket query strings, Production key inventory (which Miftax keys hold which scopes).
