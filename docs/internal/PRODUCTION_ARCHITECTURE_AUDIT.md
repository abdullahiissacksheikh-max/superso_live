# Production architecture audit

The existing Go executable in `backend/cmd/api` serves dashboard routes under `/api/v1` and SDK routes under `/v1`. It opens a PGX pool, applies embedded migrations, then reconciles Media state at startup. Starting it against a production database can write data before the first request. The process health endpoint alone does not verify the database.

The platform includes developer and Super Admin access, projects and API keys, project end-user authentication, database, storage, realtime, Media, notifications, payments, AI Gateway and analytics. All use the existing backend. No replacement service, schema rewrite or school application changes were made.

The Vite app in `frontend/` is the production React dashboard and includes Super Admin routes. Acceptance harnesses, SDK examples and Media source assets are separate from this deployment. The browser package is `supersosdk`; Flutter uses `superso_flutter_sdk`. Both take caller-supplied base URLs. The SDK-only school-app memory applies to those separate applications.

The VPS currently has SSH on TCP 22 and loopback PostgreSQL on TCP 5432. Public 80 and 443 timed out. The candidate uses Nginx on 80 and 443, Go on 8080 protected by the host firewall, and the existing loopback database. The dashboard and API share the hostname so dashboard session cookies work within the existing origin model. Media UDP bypasses Nginx and needs separately verified ICE routing and a narrow port range.
