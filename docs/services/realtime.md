# Realtime service

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Overview
WebSocket channels with publish, broadcast and presence.

## Architecture
In-process hub (`engine/`), persistent settings and audit. Presence and fan-out are per process; running multiple API instances is not supported by evidence in this repository.
Source: [backend/internal/modules/realtime](../../backend/internal/modules/realtime).

## API contract
SDK `/v1/realtime` (WebSocket) and `/v1/realtime/*`; dashboard `/api/v1/projects/:projectId/realtime/*`. Reference: [docs/realtime.md](../realtime.md). No delivery guarantee is asserted here.
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>11 registrations in <code>backend/internal/modules/realtime/routes/realtime_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/projects/:projectId/realtime/overview` | 37 |
| GET | `/api/v1/projects/:projectId/realtime/connections` | 38 |
| DELETE | `/api/v1/projects/:projectId/realtime/connections/:connId` | 39 |
| GET | `/api/v1/projects/:projectId/realtime/channels` | 40 |
| POST | `/api/v1/projects/:projectId/realtime/channels` | 41 |
| GET | `/api/v1/projects/:projectId/realtime/presence` | 42 |
| POST | `/api/v1/projects/:projectId/realtime/broadcast` | 43 |
| GET | `/api/v1/projects/:projectId/realtime/usage` | 44 |
| GET | `/api/v1/projects/:projectId/realtime/audit` | 45 |
| GET | `/api/v1/projects/:projectId/realtime/settings` | 46 |
| PUT | `/api/v1/projects/:projectId/realtime/settings` | 47 |

</details>

Source: [backend/internal/modules/realtime/routes/realtime_routes.go](../../backend/internal/modules/realtime/routes/realtime_routes.go)

<details><summary>4 registrations in <code>backend/internal/modules/realtime/sdk/routes/sdk_realtime_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/v1/realtime` | 50 |
| POST | `/v1/realtime/publish` | 54 |
| POST | `/v1/realtime/broadcast` | 55 |
| GET | `/v1/realtime/presence/:channel` | 56 |

</details>

Source: [backend/internal/modules/realtime/sdk/routes/sdk_realtime_routes.go](../../backend/internal/modules/realtime/sdk/routes/sdk_realtime_routes.go)

## Data model
`rt_channels`, `rt_settings`, `rt_audit`, `rt_usage_daily`.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `rt_audit` | yes | projects |
| `rt_channels` | yes | projects |
| `rt_settings` | yes | projects |
| `rt_usage_daily` | yes | projects |

## Security
Key validated at handshake. Socket URLs can carry credentials in query strings (ingress template disables access logs). Revocation of already-open sockets is a documented limitation.

## SDK integration
JS: [supersosdk/src/realtime](../../supersosdk/src/realtime). Flutter: [superso_flutter_sdk/lib/src/realtime](../../superso_flutter_sdk/lib/src/realtime). Existing reference: [docs/realtime.md](../../docs/realtime.md). Wire parity (0.5.1 inventory): [docs/internal/SDK_ROUTE_COMPATIBILITY.md](../../docs/internal/SDK_ROUTE_COMPATIBILITY.md).

## Tests
`engine/dispatcher_media_test.go`, `acceptance/api-base-url`. Gap: no dedicated channel isolation suite found.

Risk acceptance: cross-project channel denial, reconnect, presence cleanup, shutdown behaviour.
Historical results and gate rules: [testing](../engineering/testing.md).

## Change history
See `git log -- backend/internal/modules/realtime`. No per-service release history is recorded.
