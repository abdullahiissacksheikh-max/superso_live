# Storage service

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Final acceptance status — 24 December 2026

Production storage uses self-hosted Garage behind `https://superso.live:8443`, with project-level S3 provider configuration (ENG-048 M5). The acceptance checklist, its evidence and the remaining owner actions are in [ENG-048-SF](../../work/tasks/ENG-048-SF.md). Matrix checks 1–9 and 11 passed on the host (historical, 23 December). Checks 10 and 12 passed only as local tests; live checks remain open. SDK acceptance on `eng048-acceptance` is blocked because no S3 provider configuration has been saved yet.

Provider responses never return `secret_access_key` or `api_secret`. Since fix 3848197, an empty or absent secret in an upsert keeps the stored value. That fix is not deployed: the production API 3b1b400 still overwrites the stored secret with an empty one. A tenant S3 endpoint that resolves to a non-public address is refused unless the operator sets `STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS=true`. Keep that flag unset in production.

Update, 24 December 2026, evening: the owner saved the `eng048-acceptance` S3 configuration (about 20:50 local). Live acceptance is pending a rerun of the SDK suite. Since c600d7a, a blank secret keeps the stored one only while the endpoint and key ID (S3: `endpoint`, `access_key_id`; Cloudinary: `cloud_name`, `api_key`) are unchanged. Otherwise the upsert returns 400 `VALIDATION_ERROR`. A secret can be cleared only by deleting the provider configuration. This change is not deployed yet.

## Overview
Buckets and files with multipart and chunked upload, signed access, quotas, events.

## Architecture
Provider interface in `provider/`. Cloudinary is the working adapter; S3 and local adapters contain stubs.
Source: [backend/internal/modules/storage](../../backend/internal/modules/storage).

## API contract
Dashboard `/api/v1/projects/:projectId/storage/*`; SDK `/v1/storage/*`. Reference: [docs/storage.md](../storage.md).
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>26 registrations in <code>backend/internal/modules/storage/routes/storage_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/projects/:projectId/storage/overview` | 51 |
| GET | `/api/v1/projects/:projectId/storage/buckets` | 54 |
| POST | `/api/v1/projects/:projectId/storage/buckets` | 55 |
| GET | `/api/v1/projects/:projectId/storage/buckets/:bucketId` | 56 |
| PATCH | `/api/v1/projects/:projectId/storage/buckets/:bucketId` | 57 |
| DELETE | `/api/v1/projects/:projectId/storage/buckets/:bucketId` | 58 |
| GET | `/api/v1/projects/:projectId/storage/buckets/:bucketId/files` | 61 |
| POST | `/api/v1/projects/:projectId/storage/files/upload` | 64 |
| GET | `/api/v1/projects/:projectId/storage/files/:fileId` | 65 |
| PATCH | `/api/v1/projects/:projectId/storage/files/:fileId` | 66 |
| DELETE | `/api/v1/projects/:projectId/storage/files/:fileId` | 67 |
| GET | `/api/v1/projects/:projectId/storage/files/:fileId/tokens` | 70 |
| POST | `/api/v1/projects/:projectId/storage/files/:fileId/tokens` | 71 |
| DELETE | `/api/v1/projects/:projectId/storage/files/:fileId/tokens/:tokenId` | 72 |
| POST | `/api/v1/projects/:projectId/storage/uploads/initiate` | 75 |
| GET | `/api/v1/projects/:projectId/storage/uploads` | 76 |
| GET | `/api/v1/projects/:projectId/storage/uploads/:uploadId` | 77 |
| GET | `/api/v1/projects/:projectId/storage/providers` | 80 |
| PUT | `/api/v1/projects/:projectId/storage/providers` | 81 |
| GET | `/api/v1/projects/:projectId/storage/usage` | 84 |
| GET | `/api/v1/projects/:projectId/storage/logs` | 87 |
| GET | `/api/v1/projects/:projectId/storage/webhooks` | 90 |
| POST | `/api/v1/projects/:projectId/storage/webhooks` | 91 |
| GET | `/api/v1/projects/:projectId/storage/webhooks/:webhookId` | 92 |
| PATCH | `/api/v1/projects/:projectId/storage/webhooks/:webhookId` | 93 |
| DELETE | `/api/v1/projects/:projectId/storage/webhooks/:webhookId` | 94 |

</details>

Source: [backend/internal/modules/storage/routes/storage_routes.go](../../backend/internal/modules/storage/routes/storage_routes.go)

<details><summary>11 registrations in <code>backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/v1/storage/buckets` | 42 |
| GET | `/v1/storage/buckets` | 43 |
| GET | `/v1/storage/buckets/:bucketId` | 44 |
| PATCH | `/v1/storage/buckets/:bucketId` | 45 |
| DELETE | `/v1/storage/buckets/:bucketId` | 46 |
| GET | `/v1/storage/buckets/:bucketId/files` | 47 |
| POST | `/v1/storage/files/upload` | 50 |
| GET | `/v1/storage/files/:fileId` | 51 |
| DELETE | `/v1/storage/files/:fileId` | 52 |
| POST | `/v1/storage/uploads` | 55 |
| GET | `/v1/storage/uploads/:uploadId` | 56 |

</details>

Source: [backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go](../../backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go)

## Data model
`storage_*` tables; binary objects live at the provider.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `storage_access_tokens` | yes | admins, projects, storage_files |
| `storage_activity_logs` | yes | projects, storage_buckets, storage_files |
| `storage_buckets` | yes | projects |
| `storage_files` | yes | admins, projects, storage_buckets |
| `storage_provider_configs` | yes | projects |
| `storage_uploads` | yes | projects, storage_buckets, storage_files |
| `storage_usage` | yes | projects |
| `storage_webhooks` | yes | projects |

## Security
Scoped keys, signed download. Provider credentials stay server side.

## SDK integration
JS: [supersosdk/src/storage](../../supersosdk/src/storage). Flutter: [superso_flutter_sdk/lib/src/storage](../../superso_flutter_sdk/lib/src/storage). Existing reference: [docs/storage.md](../../docs/storage.md). Wire parity (0.5.1 inventory): [docs/internal/SDK_ROUTE_COMPATIBILITY.md](../../docs/internal/SDK_ROUTE_COMPATIBILITY.md).

## Tests
`provider/cloudinary/destroy_verified_test.go`, SDK module tests. Gap: upload/signed-URL isolation suite.

Risk acceptance: cross-project file denial, signature expiry, size limits, delete consistency, sandbox provider only outside production.
Historical results and gate rules: [testing](../engineering/testing.md).

## Change history
See `git log -- backend/internal/modules/storage`. No per-service release history is recorded.

On macOS, local downloads and Media segments use bounded reads through the Storage Engine to avoid the file descriptor fast path under sandbox restrictions. The normal stream owner closes the reader. Linux retains its existing transfer path. TestStorageEngineIntegration checks delivery and TestStorageDeliveryQualification decodes lease-authorized HLS through FFmpeg on loopback. Keep the sandbox enabled and suppress player diagnostics containing lease URLs.
