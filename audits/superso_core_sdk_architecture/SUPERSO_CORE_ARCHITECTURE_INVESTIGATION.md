# Superso Core architecture investigation — AUDIT-01

## System shape (at `69b62a4`, running in Production)

| Layer | Component | Notes |
|---|---|---|
| API | Go/Fiber monolith `backend/cmd/api` | one binary; migrations run on start; `/health`, `/ready` |
| SDK surface | `/v1/*` — 273 routes over auth (33), users (6), database (25), storage (11), realtime (4), media (106), notifications (68), payment (10), stripe (9), ai (1) | project API key on every route; user JWT where the route needs a person |
| Owner surface | `/api/v1/*` — 406 routes for the dashboard (incl. 110 media routes shared with the SDK router through `register(..., admin=true)`) | developer/owner JWT |
| Dashboard | React/Vite `frontend/` served at `https://superso.live` | owner tools: projects, keys, auth settings, payments, SMS |
| SDKs | `supersosdk` (TypeScript) and `superso_flutter_sdk` (Dart), both 0.5.2 | one config + one HTTP client per instance; versioned base URL |
| Skills | `skills/superso-sdk`, `skills/superso-flutter-sdk` (revision 1) | generated from the published artifacts |
| Hosting | single VPS; Nginx in front; PostgreSQL local; also hosts Miftax | Master Runbook |

## Principals and authorization

| Principal | Credential | Can do |
|---|---|---|
| Project application (client or server) | API key `read`/`write`/`delete` (+ Allowed Domains/IPs, expiry) | every `/v1` route at its permission level, **including payment mutations** (AUD-006) |
| Trusted server | API key + `users:admin` | `/v1/users/*` directory administration |
| End user | access JWT (+ refresh), project-bound, session-bound | own profile/account, own devices, rule-governed database/storage/realtime/media actions |
| Application admin (end user trusted by the owner) | — | **no model** (AUD-005); role is a label |
| Owner/developer | dashboard JWT | `/api/v1` everything for owned projects |

Observations:

1. Authorization is key-class based for most SDK routes; end-user identity is enforced only where a route adds `userJWT` or where the rules engine evaluates it (database/storage/realtime/media). Payments and user administration are key-only.
2. The key classes do not distinguish "public client" from "trusted server" except through the single `users:admin` scope. Allowed Domains is a browser hint, not authentication.
3. The SDK URL contract is "versioned base + unversioned path" and is implemented by one function in each SDK; the JS payment module is the only place that breaks it (AUD-001). No cross-module URL-contract test exists in either SDK.
4. SDK provenance: published artifacts are traceable (integrity/sha verified) and the sources reproduce them, but the JS repository history lacks the published commit (AUD-021).
5. Documentation drift: release state (AUD-017) and skills encoding defects as guidance (AUD-002) show that "published artifact is authoritative" needs a companion rule: defects found while documenting must be raised as defects.

## Architecture gaps (ranked)

| Rank | Gap | Finding | Direction |
|---|---|---|---|
| 1 | Payment mutations available to client keys | AUD-006 | server-only payment scope; optionally user-bound purchases |
| 2 | No safe way to grant user administration | AUD-004, AUD-005 | short term: dashboard server-key flow + Miftax server gateway; long term: owner-granted application-admin capability (ADR) |
| 3 | No idempotency for WaafiPay | AUD-007 | unique reference or `Idempotency-Key` |
| 4 | SDK contract tests missing (URL, verbs) | AUD-001, AUD-008, AUD-009 | shared contract fixture generated from the backend route table, run by both SDK suites |
| 5 | Credentials in URLs | AUD-012 | WebSocket tickets; restrict `?api_key=` to upgrades |
