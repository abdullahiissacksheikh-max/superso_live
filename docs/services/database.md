# Database service

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Overview
Project-scoped JSON document store: collections, documents, queries, batch/bulk, rules, indexes, history, audit, usage.

## Architecture
Dashboard routes and a public `sdk` sub-package over PostgreSQL.
Source: [backend/internal/modules/database](../../backend/internal/modules/database).

## API contract
Dashboard `/api/v1/projects/:projectId/database/*`; SDK `/v1/database/*`. Reference: [docs/database.md](../database.md).
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>41 registrations in <code>backend/internal/modules/database/routes/database_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/projects/:projectId/database/overview` | 42 |
| GET | `/api/v1/projects/:projectId/database/collections` | 45 |
| POST | `/api/v1/projects/:projectId/database/collections` | 46 |
| GET | `/api/v1/projects/:projectId/database/collections/:collection/documents/` | 55 |
| POST | `/api/v1/projects/:projectId/database/collections/:collection/documents/` | 56 |
| GET | `/api/v1/projects/:projectId/database/collections/:collection/documents/:docId` | 57 |
| PUT | `/api/v1/projects/:projectId/database/collections/:collection/documents/:docId` | 58 |
| PATCH | `/api/v1/projects/:projectId/database/collections/:collection/documents/:docId` | 59 |
| DELETE | `/api/v1/projects/:projectId/database/collections/:collection/documents/:docId` | 60 |
| POST | `/api/v1/projects/:projectId/database/collections/:collection/documents/:docId/restore` | 61 |
| GET | `/api/v1/projects/:projectId/database/collections/:collection/documents/:docId/history` | 62 |
| POST | `/api/v1/projects/:projectId/database/collections/:collection/documents/:docId/history/:version/restore` | 63 |
| GET | `/api/v1/projects/:projectId/database/collections/*` | 66 |
| DELETE | `/api/v1/projects/:projectId/database/collections/*` | 67 |
| POST | `/api/v1/projects/:projectId/database/query` | 70 |
| GET | `/api/v1/projects/:projectId/database/query-history` | 74 |
| GET | `/api/v1/projects/:projectId/database/query-history/:id` | 75 |
| GET | `/api/v1/projects/:projectId/database/indexes` | 78 |
| POST | `/api/v1/projects/:projectId/database/indexes` | 79 |
| GET | `/api/v1/projects/:projectId/database/indexes/:indexId` | 80 |
| PATCH | `/api/v1/projects/:projectId/database/indexes/:indexId` | 81 |
| POST | `/api/v1/projects/:projectId/database/indexes/:indexId/enable` | 82 |
| POST | `/api/v1/projects/:projectId/database/indexes/:indexId/disable` | 83 |
| DELETE | `/api/v1/projects/:projectId/database/indexes/:indexId` | 84 |
| POST | `/api/v1/projects/:projectId/database/saved-queries` | 87 |
| GET | `/api/v1/projects/:projectId/database/saved-queries` | 88 |
| GET | `/api/v1/projects/:projectId/database/saved-queries/:id` | 89 |
| PATCH | `/api/v1/projects/:projectId/database/saved-queries/:id` | 90 |
| PATCH | `/api/v1/projects/:projectId/database/saved-queries/:id/favorite` | 91 |
| POST | `/api/v1/projects/:projectId/database/saved-queries/:id/duplicate` | 92 |
| DELETE | `/api/v1/projects/:projectId/database/saved-queries/:id` | 93 |
| GET | `/api/v1/projects/:projectId/database/rules` | 96 |
| GET | `/api/v1/projects/:projectId/database/rules/default` | 97 |
| GET | `/api/v1/projects/:projectId/database/rules/collection/:collection` | 98 |
| PUT | `/api/v1/projects/:projectId/database/rules` | 99 |
| POST | `/api/v1/projects/:projectId/database/rules/deploy` | 100 |
| DELETE | `/api/v1/projects/:projectId/database/rules/collection/:collection` | 101 |
| GET | `/api/v1/projects/:projectId/database/usage` | 104 |
| GET | `/api/v1/projects/:projectId/database/settings` | 107 |
| PUT | `/api/v1/projects/:projectId/database/settings` | 108 |
| GET | `/api/v1/projects/:projectId/database/logs` | 111 |

</details>

Source: [backend/internal/modules/database/routes/database_routes.go](../../backend/internal/modules/database/routes/database_routes.go)

<details><summary>25 registrations in <code>backend/internal/modules/database/sdk/routes/sdk_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/v1/database/query` | 99 |
| POST | `/v1/database/count` | 101 |
| POST | `/v1/database/exists` | 103 |
| POST | `/v1/database/batch` | 105 |
| POST | `/v1/database/bulk` | 107 |
| GET | `/v1/database/collections` | 115 |
| POST | `/v1/database/collections` | 116 |
| GET | `/v1/database/collections/:collection/documents/` | 125 |
| POST | `/v1/database/collections/:collection/documents/` | 126 |
| GET | `/v1/database/collections/:collection/documents/:docId` | 127 |
| PUT | `/v1/database/collections/:collection/documents/:docId` | 128 |
| PATCH | `/v1/database/collections/:collection/documents/:docId` | 129 |
| DELETE | `/v1/database/collections/:collection/documents/:docId` | 130 |
| POST | `/v1/database/collections/:collection/documents/:docId/restore` | 131 |
| GET | `/v1/database/collections/:collection` | 135 |
| PATCH | `/v1/database/collections/:collection` | 136 |
| DELETE | `/v1/database/collections/:collection` | 137 |
| GET | `/v1/database/:collection` | 150 |
| POST | `/v1/database/:collection` | 151 |
| GET | `/v1/database/:collection/:docId` | 154 |
| POST | `/v1/database/:collection/:docId` | 155 |
| PUT | `/v1/database/:collection/:docId` | 156 |
| PATCH | `/v1/database/:collection/:docId` | 157 |
| DELETE | `/v1/database/:collection/:docId` | 158 |
| POST | `/v1/database/:collection/:docId/restore` | 161 |

</details>

Source: [backend/internal/modules/database/sdk/routes/sdk_routes.go](../../backend/internal/modules/database/sdk/routes/sdk_routes.go)

## Data model
`db_collections`, `db_documents`, `db_document_history`, `db_indexes`, `db_rules`, `db_saved_queries`, `db_query_history`, `db_audit_logs`, `db_settings`, `db_usage_daily`.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `db_audit_logs` | yes | projects |
| `db_collections` | yes | projects |
| `db_document_history` | yes | db_documents, projects |
| `db_documents` | yes | projects |
| `db_indexes` | yes | projects |
| `db_query_history` | yes | projects |
| `db_rules` | yes | projects |
| `db_saved_queries` | yes | projects |
| `db_settings` | yes | projects |
| `db_usage_daily` | yes | projects |

## Security
API key scope plus optional end-user JWT and rules. Every query must keep its project predicate.

## SDK integration
JS: [supersosdk/src/database](../../supersosdk/src/database). Flutter: [superso_flutter_sdk/lib/src/database](../../superso_flutter_sdk/lib/src/database). Existing reference: [docs/database.md](../../docs/database.md). Wire parity (0.5.1 inventory): [docs/internal/SDK_ROUTE_COMPATIBILITY.md](../../docs/internal/SDK_ROUTE_COMPATIBILITY.md).

## Tests
One Go test (`repository/collection_purge_test.go`), `frontend/tests/database`, SDK module tests. Gap: no dedicated cross-project isolation or rules suite found.

Risk acceptance: cross-project denial, rule enforcement, batch atomicity as documented, pagination, export.
Historical results and gate rules: [testing](../engineering/testing.md).

## Change history
See `git log -- backend/internal/modules/database`. No per-service release history is recorded.
