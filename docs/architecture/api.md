# API architecture

Status: current implementation.

Owner: project owner. Last verified: 2026-12-04 (static reading, base `c167bce` + working tree).

| Surface | Prefix | Authentication |
|---|---|---|
| Dashboard | `/api/v1` | mostly session cookie / JWT; project routes add ownership, admin routes require Super Admin; login, owner setup and `/website-settings/login` are public ([model](../security/security.md)) |
| SDK | `/v1` | project API key; user JWT where required |
| Health | `/health`, `/ready` | none; `/ready` pings the database |

- Sources of truth: route registrations (per-[service](../services/README.md) tables), DTOs, [response helpers](../../backend/pkg/response). No versioned OpenAPI schema exists (gap).
- Envelope: success/message/data or error code/message/details. Pagination differs by route.
- CORS allowlist: [cors.go](../../backend/cmd/api/cors.go) includes localhost origins in the same list used by production (review item).
- Compatibility rule: changes to paths, required fields, envelopes, status codes or auth requirements are breaking and need the [release process](../operations/release.md).
- SDK wire parity: [0.5.1 inventory](../internal/SDK_ROUTE_COMPATIBILITY.md).
