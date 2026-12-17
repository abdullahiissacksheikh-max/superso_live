# Superso Storage Engine

Enterprise file storage for Superso projects. Provider-agnostic architecture with first-class Cloudinary support, chunked multipart uploads, signed URL access control, bucket-level quotas, and real-time event broadcasting.

---

## Architecture

```
Admin Dashboard (JWT)
  └── /api/v1/projects/:projectId/storage/*
      Auth: Authorization: Bearer <admin_jwt>
      Project ID: from URL path parameter

SDK / Public API (API Key)
  └── /v1/storage/*
      Auth: X-API-Key: <project_api_key>
      Project ID: resolved internally from the API key — never in the URL
```

Every storage operation is authenticated. Two authentication models are supported:

| Layer | Base path | Authentication | Project resolution |
|-------|-----------|----------------|--------------------|
| Admin Dashboard | `/api/v1/projects/:projectId/storage/*` | `Authorization: Bearer <admin_jwt>` | URL path parameter |
| SDK / Public API | `/v1/storage/*` | `X-API-Key: <project_api_key>` | Resolved from the API key |

SDK clients never embed a project ID in the URL. The middleware extracts it from the validated API key and scopes every operation automatically.

Storage is provider-agnostic at the service layer. Each project independently configures which provider handles each bucket. Providers: **Cloudinary** (production), **S3** (preview), **Local** (development only).

---

## Project Provider Configuration

Each project owns its own provider configuration, independent of every other project. Buckets never store credentials — they store only a **provider name** (`"cloudinary"`, `"s3"`, or `"local"`). Credentials (Cloud Name, Upload Preset, S3 keys, etc.) live exclusively in `storage_provider_configs`, one row per `(project_id, provider)` pair.

This separation exists so that:

- Rotating a credential (e.g. a new Cloudinary Upload Preset) never requires touching existing buckets.
- A project can have many buckets that all resolve to the same underlying provider credentials.
- Provider credentials are scrubbed of secrets (`api_secret`, `secret_access_key`) before ever being sent to the dashboard.

**Resolution pipeline**

Every upload resolves the provider at request time — nothing is cached or duplicated onto the bucket record:

```
Bucket (stores: provider = "cloudinary")
   │
   ▼
Project Provider Config  (storage_provider_configs: project_id + provider → credentials)
   │
   ▼
Cloudinary  (cloud_name + upload_preset)
   │
   ▼
Upload
```

If a project has never saved a Provider Configuration row for the bucket's provider, or the saved configuration is not enabled, the upload fails fast with a clear error rather than silently falling back to a different provider:

| Condition | Error |
|-----------|-------|
| No `storage_provider_configs` row for `(project_id, provider)` | `cloudinary: provider not configured` |
| Row exists but `is_enabled = false` | `cloudinary: provider not enabled` |

**If you see this after saving a correct Cloud Name and Upload Preset:** as of 2026-07, this is fixed — see [Cloudinary Provider Configuration](#cloudinary-provider-configuration) below for the historical root cause (a signed/unsigned credential mismatch inside the Cloudinary client). If you see it *before* ever saving a configuration, this is expected, correct behavior: it means the upload pipeline itself is working, and the fix is to open **Storage → Providers**, select the provider tab matching the bucket (e.g. Cloudinary), fill in **Cloud Name** and **Upload Preset**, make sure **Enabled** is checked, and click **Save Configuration**.

**Providers page fields**

| Field | Applies to | Description |
|-------|-----------|--------------|
| Cloud Name | Cloudinary | Your Cloudinary account identifier |
| Upload Preset | Cloudinary | An **unsigned** upload preset name |
| Enabled | All | Whether uploads may use this provider. Unchecking disables it without deleting the saved credentials. |
| Default provider | All | Marks this provider as the project's default (informational; buckets still declare their own provider explicitly at creation) |
| Provider status | All | Live summary: Configured / Enabled / Default / Health check result / Last saved |
| Health check ("Test Connection") | Cloudinary | Pings Cloudinary's public `/ping` endpoint to confirm the Cloud Name resolves. The Upload Preset can only be validated by an actual upload, since preset validation requires a real upload request. |

Saving is idempotent per `(project_id, provider)` — submitting the form again updates the existing row (`ON CONFLICT (project_id, provider) DO UPDATE`) rather than creating a duplicate.

---

## Cloudinary Provider Configuration

### Cloud Name and Upload Preset

Superso's Cloudinary integration uses Cloudinary's **unsigned upload** pattern by design. The Providers page collects exactly two fields for Cloudinary:

- **Cloud Name** — the account identifier, visible at the top of the Cloudinary Dashboard.
- **Upload Preset** — the name of an *unsigned* upload preset, created under Cloudinary Dashboard → Settings → Upload → Upload presets, with Signing Mode set to **Unsigned**.

No API Key or API Secret is ever collected, stored, or transmitted by Superso for this integration. This is intentional: unsigned uploads are Cloudinary's recommended pattern for integrations that don't need to hold a long-lived secret.

### Configuration lifecycle

```
Load                      GET  /storage/providers  →  populate Providers page form
Edit                       (Cloud Name, Upload Preset, Enabled, Default — all local state)
Save                      PUT  /storage/providers  →  validate  →  upsert row  →  return saved config
Reload (browser refresh)  GET  /storage/providers  →  same row  →  form repopulated identically
```

Save is idempotent per `(project_id, provider)`: the repository performs `INSERT ... ON CONFLICT (project_id, provider) DO UPDATE`, so saving twice updates the same row — it never creates a duplicate. Refreshing the page always re-fetches from the database, so what you see after a refresh is exactly what's persisted.

### Database storage

```sql
storage_provider_configs (
  id, project_id, provider,      -- provider = 'cloudinary' | 's3' | 'local'
  is_enabled, is_default,
  config JSONB,                  -- { "cloud_name": "...", "upload_preset": "..." }
  created_at, updated_at
)
UNIQUE (project_id, provider)
```

`config` is stored as-is for Cloudinary — just `cloud_name` and `upload_preset`. There is no `api_key`/`api_secret` field populated by the current UI, and the backend correctly treats their absence as normal, not an error.

### Provider loading (Upload Service)

`StorageServices.loadProvider(ctx, projectID, providerName)` is the single place uploads resolve credentials. It never hardcodes a Cloud Name or Upload Preset:

```
loadProvider(projectID, "cloudinary")
   │
   ▼
repo.GetProviderConfig(projectID, "cloudinary")   -- SELECT ... WHERE project_id=$1 AND provider=$2
   │
   ▼
if not found            → ErrProviderNotConfigured
if found, !is_enabled   → ErrProviderNotEnabled
   │
   ▼
unmarshal config JSONB → { cloud_name, upload_preset }
   │
   ▼
cloudinaryprovider.New(Config{ CloudName, UploadPreset, APIKey: "", APISecret: "" })
```

The Cloudinary client is constructed fresh, per request, from whatever is currently saved in the database — never from a package-level constant or environment variable.

### Upload lifecycle and the historical bug (fixed 2026-07)

**Root cause of `cloudinary: provider not configured` recurring even after a correct save:** the Cloudinary client (`internal/modules/storage/provider/cloudinary/cloudinary.go`) was originally written for **signed** uploads — `IsConfigured()` required `cloud_name` **and** `api_key` **and** `api_secret`. Since the Providers page (by earlier, intentional design) never collects an API Key or Secret, `api_key`/`api_secret` were always empty strings, so `IsConfigured()` returned `false` unconditionally — regardless of how correctly Cloud Name and Upload Preset were saved. Every upload failed at the very first line of `Upload()`.

**Fix:** the Cloudinary client now recognizes two independent, valid configurations:

| Mode | Required fields | Used for |
|------|-----------------|----------|
| Unsigned (default, current UI) | `cloud_name` + `upload_preset` | Upload |
| Signed (legacy/advanced, not exposed in the UI) | `cloud_name` + `api_key` + `api_secret` | Upload, Delete, signed URL generation |

`Upload()` now branches at request time: if signed credentials are present it builds an HMAC-SHA1-signed request exactly as before; otherwise it builds an **unsigned** request containing only `upload_preset` (plus `folder`/`tags` if provided) — `api_key`, `timestamp`, and `signature` are omitted entirely, since Cloudinary rejects unsigned requests that include them.

`Delete()` and `GenerateSignedURL()` still require full signed credentials — Cloudinary's Destroy API and signed-URL generation are inherently signed operations with no unsigned equivalent. A project configured only for unsigned uploads will get a clear, specific error from these two operations rather than a misleading "not configured"; deleting a file still succeeds locally (the database row is removed) even when the remote Cloudinary asset cannot be destroyed via the API.

The full upload lifecycle:

```
POST /files/upload (multipart/form-data)
   │
   ▼
Validate bucket exists, active, quota, MIME type
   │
   ▼
loadProvider(projectID, bucket.provider)        -- resolves cloud_name + upload_preset
   │
   ▼
Cloudinary client, resource_type auto-detected from MIME:
   image/*        → resource_type=image
   video/*        → resource_type=video
   audio/*        → resource_type=video   (Cloudinary convention — audio delivered as "video")
   everything else → resource_type=raw     (pdf, zip, docx, and any other binary)
   │
   ▼
POST https://api.cloudinary.com/v1_1/{cloud_name}/{resource_type}/upload
   (unsigned: upload_preset only | signed: api_key + timestamp + signature)
   │
   ▼
Cloudinary response → { public_id, secure_url, width, height, format, bytes, duration }
   │
   ▼
storage_files row persisted — provider_url and cdn_url both set to secure_url
   │
   ▼
Bucket usage counters incremented, activity log written, daily usage upserted
   │
   ▼
Realtime broadcast: file.uploaded  (channel "storage")
```

### secure_url

Cloudinary's `secure_url` (the HTTPS delivery URL) is stored in both `storage_files.provider_url` and `storage_files.cdn_url`. The Files page and the SDK's file response both surface it as `cdn_url` — this is what your application should use to display or link to the uploaded asset.

### Supported content types

The upload path is content-type agnostic — `Upload()` accepts any `io.Reader`, so the same code path serves multipart form uploads, chunked/resumable uploads, and in-memory `[]byte` buffers (wrap with `bytes.NewReader`) identically. Resource type is auto-detected from MIME type:

| Content | MIME example | Cloudinary `resource_type` |
|---------|-------------|------------------------------|
| Images | `image/jpeg`, `image/png`, `image/webp` | `image` |
| Videos | `video/mp4`, `video/webm` | `video` |
| Voice recordings / Audio | `audio/mpeg`, `audio/webm`, `audio/wav` | `video` (Cloudinary's audio convention) |
| PDF | `application/pdf` | `raw` |
| ZIP | `application/zip` | `raw` |
| DOCX | `application/vnd.openxmlformats-officedocument.wordprocessingml.document` | `raw` |

### What external applications provide — and what they never provide

Every external application integrating via the SDK provides exactly three things per upload:

```
bucket_id   — which bucket to upload into
file        — the binary content (multipart form field)
path        — optional logical path prefix
```

The SDK — authenticated only by `X-API-Key` — automatically resolves everything else:

```
X-API-Key
   │
   ▼
Project            (resolved from the key; never supplied by the caller)
   │
   ▼
Bucket             (looked up by bucket_id, scoped to the resolved project)
   │
   ▼
Provider name      (bucket.provider, e.g. "cloudinary")
   │
   ▼
Provider config    (storage_provider_configs for this project + provider)
   │
   ▼
Cloudinary          (cloud_name + upload_preset — loaded server-side only)
   │
   ▼
Credentials         (never leave the server; never appear in any SDK request or response)
```

**No external application should ever send a Cloud Name or Upload Preset.** Those values belong exclusively to the project's Provider Configuration and are resolved server-side. An SDK request that included them would be ignored — the server always uses its own stored configuration, never client-supplied provider credentials.

---

## Admin API

Base: `/api/v1/projects/:projectId/storage`  
Auth: `Authorization: Bearer <jwt>`

### Overview

```
GET /overview
```

Returns a high-level summary of the project's storage state.

**Response**

```json
{
  "total_files": 4820,
  "total_bytes": 2147483648,
  "total_bytes_human": "2.0 GB",
  "total_buckets": 6,
  "active_buckets": 4,
  "total_bandwidth": 10737418240,
  "recent_files": [ /* StorageFile[] */ ],
  "top_buckets": [ /* StorageBucket[] */ ],
  "provider_status": [
    { "provider": "cloudinary", "is_enabled": true, "is_default": true, "is_healthy": true },
    { "provider": "s3",         "is_enabled": false, "is_default": false, "is_healthy": false }
  ]
}
```

---

### Buckets

Buckets are logical containers for files. Each bucket has its own quota, allowed MIME types, visibility, and provider assignment.

```
GET    /buckets              — list all buckets
POST   /buckets              — create bucket
GET    /buckets/:bucketId    — get bucket
PATCH  /buckets/:bucketId    — update bucket
DELETE /buckets/:bucketId    — delete bucket
```

**Bucket object**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "project_id": "...",
  "name": "user-avatars",
  "description": "User profile photos",
  "visibility": "public",
  "max_file_size": 10485760,
  "allowed_types": ["image/jpeg", "image/png", "image/webp"],
  "quota_bytes": 10737418240,
  "is_unlimited": false,
  "used_bytes": 2684354560,
  "used_percent": 25.0,
  "file_count": 1400,
  "retention_days": null,
  "provider": "cloudinary",
  "is_active": true,
  "created_at": "2026-01-01T00:00:00Z",
  "updated_at": "2026-07-06T12:00:00Z"
}
```

`quota_bytes` is `null` and `is_unlimited` is `true` for a bucket with no storage cap — see [Quota — Unlimited and Limited Buckets](#quota--unlimited-and-limited-buckets) for the full model, examples, and usage-reporting behavior.

**Create bucket**

```json
POST /buckets
{
  "name": "user-avatars",
  "description": "User profile photos",
  "visibility": "public",
  "max_file_size": 10485760,
  "allowed_types": ["image/jpeg", "image/png", "image/webp"],
  "quota_bytes": 10737418240,
  "provider": "cloudinary"
}
```

`allowed_types` — array of MIME type strings. Empty array allows all types.  
`quota_bytes` — **optional.** Omit it (or send `null`) for an Unlimited bucket — this is the default. Send a positive byte count to cap the bucket. See [Quota](#quota--unlimited-and-limited-buckets).  
`visibility` — `"public"` | `"private"`. Public buckets serve files over the provider's CDN URL.

**Update bucket**

```json
PATCH /buckets/:bucketId
{
  "is_active": false,
  "quota_bytes": 21474836480
}
```

All fields optional. Disabling a bucket (`is_active: false`) blocks new uploads but does not delete existing files. Omitting `quota_bytes` leaves the current limit unchanged; sending `null`, `0`, or a negative number makes the bucket Unlimited.

---

### Files

```
GET    /buckets/:bucketId/files   — list files in a bucket (paginated)
POST   /files/upload              — upload a file (multipart)
GET    /files/:fileId             — get file metadata
PATCH  /files/:fileId             — update file metadata
DELETE /files/:fileId             — delete file
```

**File object**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440001",
  "project_id": "...",
  "bucket_id": "...",
  "name": "avatar.jpg",
  "path": "/users/42/",
  "mime_type": "image/jpeg",
  "size_bytes": 98304,
  "size_human": "96.0 KB",
  "checksum": "sha256:abc123...",
  "provider": "cloudinary",
  "provider_id": "superso/users/42/avatar",
  "provider_url": "https://res.cloudinary.com/...",
  "cdn_url": "https://res.cloudinary.com/my-cloud/image/upload/avatar.jpg",
  "thumbnail_url": "https://res.cloudinary.com/my-cloud/image/upload/w_200,h_200,c_fill/avatar.jpg",
  "width": 800,
  "height": 800,
  "format": "jpg",
  "tags": ["profile", "user-42"],
  "metadata": {},
  "is_public": true,
  "uploaded_by": "user-uuid",
  "created_at": "2026-07-06T12:00:00Z",
  "updated_at": "2026-07-06T12:00:00Z"
}
```

**Upload file**

```
POST /files/upload
Content-Type: multipart/form-data
```

Form fields:

| Field | Required | Description |
|-------|----------|-------------|
| `file` | ✓ | The file binary |
| `bucket_id` | ✓ | Target bucket UUID |
| `path` | ✗ | Logical path prefix (default `/`) |
| `tags` | ✗ | Comma-separated or JSON array of tags |
| `metadata` | ✗ | JSON object of arbitrary key-value pairs |

The upload pipeline:
1. Validates bucket exists, is active, and quota not exceeded
2. Validates MIME type against bucket's `allowed_types`
3. Validates file size against bucket's `max_file_size`
4. Computes SHA-256 checksum via `io.TeeReader` during streaming — no disk buffering
5. Uploads to configured provider (Cloudinary: multipart POST to Upload API)
6. Persists metadata to `storage_files`
7. Increments `storage_usage` daily counters
8. Writes to `storage_activity_logs`
9. Broadcasts `file.uploaded` event over real-time hub (channel: `"storage"`)

**List files**

```
GET /buckets/:bucketId/files?limit=20&offset=0
```

```json
{
  "files": [ /* StorageFile[] */ ],
  "total": 1400,
  "limit": 20,
  "offset": 0
}
```

**Update file**

```json
PATCH /files/:fileId
{
  "name": "avatar-v2.jpg",
  "tags": ["profile"],
  "metadata": { "alt": "User avatar" },
  "is_public": false
}
```

**Delete file**

```
DELETE /files/:fileId
```

Deletes from both the provider and the database. Decrements usage counters. Broadcasts `file.deleted`.

---

### Signed URL Tokens (per-file)

Access tokens create time-limited signed URLs for controlled access to private files.

```
GET    /files/:fileId/tokens             — list tokens for file
POST   /files/:fileId/tokens             — create signed URL token
DELETE /files/:fileId/tokens/:tokenId    — revoke token
```

**Create token**

```json
POST /files/:fileId/tokens
{
  "file_id": "550e8400-...",
  "expires_in": 3600,
  "max_downloads": 5,
  "ip_whitelist": ["203.0.113.0/24"]
}
```

`expires_in` — seconds until expiry.  
`max_downloads` — optional. Token is auto-revoked after this many successful downloads.  
`ip_whitelist` — optional CIDR list. Empty array allows all IPs.

**Token object**

The token response includes a relative `signed_url` field. This checkout does not register a dedicated token-download handler for that path.

```json
{
  "id": "...",
  "file_id": "...",
  "token": "sk_live_abc123...",
  "signed_url": "/v1/storage/files/download?token=sk_live_...",
  "max_downloads": 5,
  "download_count": 0,
  "ip_whitelist": [],
  "expires_at": "2026-07-07T12:00:00Z",
  "is_revoked": false,
  "created_at": "2026-07-06T12:00:00Z"
}
```

---

### Chunked Uploads

Use local or S3 buckets with a permitted MIME type and sufficient size and quota. Cloudinary requires its existing direct upload flow. The SDK property is `storage.uploads` in JS and Dart. The authenticated user owns the upload, or the originating API key for anonymous writes. Use that identity throughout. A dashboard administrator can manage project uploads through the admin API.

1. Call `create` with bucket ID, file name, MIME type, total size and requested chunk size. Use snake_case request keys in JS and camelCase named arguments in Dart. The server reserves the full size against ordinary and concurrent uploads. Respect the bucket file limit. There are at most 10,000 parts.
2. Use the returned `chunk_size` (at most 2,097,152 bytes) even when you requested more. Call `putPart(id, index, bytes)` sequentially from zero with Uint8Array or Uint8List. Only the last part can be shorter. The HTTP payload is a JSON object with a standard base64 string in `data`.
3. On interruption, call `status(id)` and resume at `uploaded_chunks` (Dart `uploadedChunks`). Repeating identical bytes at an acknowledged index is safe. A conflicting replay or a gap fails.
4. Call `complete(id)` once all bytes are acknowledged. Retry after a lost response or temporary provider failure. Only a complete session returns a file ID. To abandon unfinished work, call `abort(id)` (terminal failed status). Expiry and abort release quota. The worker retries outstanding provider cleanup. Drain active files and cleanup intents before switching destinations.

File responses expose metadata as a JSON object and tags as an array, including empty values. Progress is a percentage from 0 through 100. The SDK examples are in the [candidate Storage guide](../skills/candidates/programmable-platform/storage.md.in). These additions require the matching candidate package.

Admin routes relative to the project storage prefix:

```
POST   /uploads/initiate
GET    /uploads
GET    /uploads/:uploadId
PUT    /uploads/:uploadId/parts/:index
POST   /uploads/:uploadId/complete
DELETE /uploads/:uploadId
```

---

### Provider Configuration

Each project independently configures provider credentials. Provider configs are stored encrypted.

```
GET /providers    — list configured providers
PUT /providers    — upsert a provider config
```

**Upsert**

```json
PUT /providers
{
  "provider": "cloudinary",
  "is_enabled": true,
  "is_default": true,
  "config": {
    "cloud_name": "my-cloud",
    "upload_preset": "superso_unsigned"
  }
}
```

Supported providers:

| Provider | Config keys |
|----------|-------------|
| `cloudinary` | `cloud_name`, `upload_preset` |
| `s3` | `bucket`, `region`, `access_key_id`, `secret_access_key` |
| `local` | _(none)_ |

S3 and Local are stubs in the current release. Only Cloudinary is production-ready.

**Provider config object**

```json
{
  "id": "...",
  "project_id": "...",
  "provider": "cloudinary",
  "is_enabled": true,
  "is_default": true,
  "config": { "cloud_name": "my-cloud", "upload_preset": "superso_unsigned" },
  "created_at": "...",
  "updated_at": "..."
}
```

**Cloudinary unsigned upload workflow**

Superso uses Cloudinary's [unsigned upload](https://cloudinary.com/documentation/upload_images#unsigned_upload) pattern. External applications upload files directly to Cloudinary using only the `cloud_name` and `upload_preset` — no API key or secret is ever embedded in client code or transmitted through your application.

To create an unsigned upload preset:

1. Log in to [cloudinary.com](https://cloudinary.com) and open your Dashboard.
2. Go to **Settings → Upload** and scroll to *Upload presets*.
3. Click **Add upload preset**.
4. Set **Signing Mode** to *Unsigned*.
5. Optionally restrict allowed formats, set a target folder, or configure transformations.
6. Save the preset and copy its name (e.g. `superso_unsigned`).

Paste the preset name and your Cloud Name into the Admin Dashboard under **Storage → Providers → Cloudinary**.

---

### Quota — Unlimited and Limited Buckets

Every bucket is either **Unlimited** (no storage cap — the default) or **Limited** (a fixed byte ceiling you set explicitly). This is a per-bucket choice made at creation time, and changeable later via update.

**Unlimited bucket**

A bucket is Unlimited when you omit `quota_bytes` (or send `null`) on creation. Uploads to an Unlimited bucket are never rejected for quota reasons — `used_bytes` and `file_count` are still tracked for reporting, there's simply no ceiling to compare against.

Create request (Admin API or SDK — same body shape):

```json
POST /buckets
{
  "name": "user-uploads",
  "visibility": "private",
  "provider": "cloudinary"
}
```

Note `quota_bytes` is absent entirely — this is the normal way to create an Unlimited bucket; sending `"quota_bytes": null` is equivalent.

Response:

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "user-uploads",
  "quota_bytes": null,
  "is_unlimited": true,
  "used_bytes": 327680,
  "used_percent": 0,
  "file_count": 1,
  "...": "..."
}
```

`used_percent` is always `0` on an Unlimited bucket and must not be rendered as a progress bar — check `is_unlimited`, not `quota_bytes`, to decide how to display a bucket. A Storage/Buckets page should show `"320 KB used • Unlimited"` rather than `"320 KB / 0 B"`.

**Limited bucket**

Send a positive `quota_bytes` to cap a bucket. Uploads that would push `used_bytes` past `quota_bytes` are rejected with `413 QUOTA_EXCEEDED`.

Create request:

```json
POST /buckets
{
  "name": "product-images",
  "visibility": "public",
  "provider": "cloudinary",
  "quota_bytes": 10737418240
}
```

Response:

```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "name": "product-images",
  "quota_bytes": 10737418240,
  "is_unlimited": false,
  "used_bytes": 2684354560,
  "used_percent": 25.0,
  "file_count": 1400,
  "...": "..."
}
```

**Changing a bucket's limit later**

```
PATCH /buckets/:bucketId
{ "quota_bytes": 21474836480 }   // sets a 20 GB cap
{ "quota_bytes": null }          // makes the bucket Unlimited
{ "quota_bytes": 0 }             // also makes the bucket Unlimited (0/negative both normalize to Unlimited)
```

Omitting `quota_bytes` from a `PATCH` body leaves the current limit (or lack of one) unchanged — only an explicit value changes it.

**Internal representation (implementation note, not part of the public API contract):** `quota_bytes` is stored as a `BIGINT NOT NULL` column exactly as it always was — no schema migration was needed. Unlimited is represented internally as `-1`. The API layer translates `-1` to `quota_bytes: null` + `is_unlimited: true` on the way out, and `null`/`0`/negative on the way in all normalize to `-1` on the way in — SDK and dashboard consumers never need to know the internal sentinel exists.

**Backward compatibility:** every bucket created before this feature shipped has a positive `quota_bytes` (typically the old `10737418240` / 10 GB default) and continues to behave exactly as before — `is_unlimited: false`, quota enforced, percentage displayed. Only buckets created (or explicitly updated) without a limit become Unlimited.

**Usage reporting** — see [Usage](#usage) below: `quota_used_percent` is computed only from buckets that have an explicit limit. If a project has one or more Unlimited buckets, the response also carries `"has_unlimited_bucket": true`, and dashboards should show a "Capacity: Unlimited" tile instead of a blended quota percentage in that case, since there's no real total ceiling to divide by.

---

### Usage

```
GET /usage?days=30
```

Returns aggregated storage consumption statistics.

```json
{
  "total_files": 4820,
  "total_bytes": 2147483648,
  "total_bytes_human": "2.0 GB",
  "total_buckets": 6,
  "total_bandwidth": 10737418240,
  "uploads_today": 42,
  "bytes_uploaded_today": 104857600,
  "quota_used_percent": 20.5,
  "has_unlimited_bucket": false,
  "daily": [
    {
      "date": "2026-07-06",
      "uploads_count": 42,
      "deletes_count": 3,
      "bytes_uploaded": 104857600,
      "bytes_deleted": 3145728,
      "bandwidth_bytes": 524288000,
      "transformations": 120
    }
  ]
}
```

`days` — number of days to include in `daily` array (default 30, max 90). Records are in descending order (newest first).  
`has_unlimited_bucket` — `true` if this project has one or more Unlimited buckets. When `true`, `quota_used_percent` is computed only from the project's *limited* buckets and should not be presented as the whole project's capacity — show "Unlimited" instead.

---

### Activity Logs

```
GET /logs?limit=50&offset=0&action=upload
```

Immutable audit trail of all storage operations.

**Log object**

```json
{
  "id": "...",
  "project_id": "...",
  "bucket_id": "...",
  "file_id": "...",
  "actor_type": "admin",
  "actor_id": "user-uuid",
  "action": "upload",
  "resource_type": "file",
  "resource_id": "file-uuid",
  "ip_address": "203.0.113.1",
  "status": "success",
  "error_message": null,
  "created_at": "2026-07-06T12:00:00Z"
}
```

`actor_type`: `"admin"` | `"sdk_user"` | `"system"`  
`action`: `"upload"` | `"delete"` | `"download"` | `"update"` | `"access"`  
`status`: `"success"` | `"failure"`

---

### Webhooks

```
GET    /webhooks              — list webhooks
POST   /webhooks              — create webhook
GET    /webhooks/:webhookId   — get webhook
PATCH  /webhooks/:webhookId   — update webhook
DELETE /webhooks/:webhookId   — delete webhook
```

**Create webhook**

```json
POST /webhooks
{
  "name": "Production Webhook",
  "url": "https://example.com/hooks/storage",
  "events": ["file.uploaded", "file.deleted", "bucket.created"]
}
```

Available events: `file.uploaded`, `file.deleted`, `file.updated`, `bucket.created`, `bucket.deleted`

**Webhook object**

```json
{
  "id": "...",
  "project_id": "...",
  "name": "Production Webhook",
  "url": "https://example.com/hooks/storage",
  "events": ["file.uploaded", "file.deleted"],
  "is_active": true,
  "failure_count": 0,
  "last_fired_at": "2026-07-06T12:00:00Z",
  "last_status": "200",
  "created_at": "...",
  "updated_at": "..."
}
```

Webhook payloads are delivered via HTTP POST with `Content-Type: application/json`. Failed deliveries increment `failure_count`. Webhooks are not automatically deactivated on failure — implement retry logic on the receiver side.

---

## SDK API

Base: `/v1/storage`  
Auth: `X-API-Key: <project_api_key>`

SDK routes are scoped to the project the API key belongs to. No `:projectId` in the path — the project is resolved from the key.

### External Application Workflow

The typical integration from an external application has exactly two calls:

**1. Create a bucket (once, or reuse an existing `bucket_id`)**

```
POST /v1/storage/buckets
X-API-Key: <project_api_key>

{ "name": "...", "visibility": "public", "provider": "cloudinary", ... }
   │
   ▼
Receive bucket_id
```

**2. Upload a file**

```
POST /v1/storage/files/upload
X-API-Key: <project_api_key>
Content-Type: multipart/form-data

bucket_id, file, path
```

Internally, that single upload request runs the full resolution chain:

```
Storage resolves project from X-API-Key
        │
        ▼
Storage resolves bucket (bucket_id + project_id)
        │
        ▼
Storage resolves provider configuration (bucket.provider + project's storage_provider_configs)
        │
        ▼
Cloudinary upload
        │
        ▼
Database (storage_files row persisted, bucket usage counters incremented)
        │
        ▼
Realtime (file.uploaded broadcast on the "storage" channel)
```

If step 3 finds no enabled provider configuration for the project, the request fails with `cloudinary: provider not configured` before any provider call is attempted — see [Project Provider Configuration](#project-provider-configuration).

### Bucket management

```
POST   /v1/storage/buckets              — create bucket            (scope: write)
GET    /v1/storage/buckets              — list active buckets       (scope: read)
GET    /v1/storage/buckets/:bucketId    — get bucket                (scope: read)
PATCH  /v1/storage/buckets/:bucketId    — update bucket             (scope: write)
DELETE /v1/storage/buckets/:bucketId    — delete bucket             (scope: delete)
```

`quota_bytes` on `POST`/`PATCH` is optional — omit it for an Unlimited bucket (the default), or send a positive byte count for a Limited bucket. See [Quota — Unlimited and Limited Buckets](#quota--unlimited-and-limited-buckets).

### File operations

```
GET    /v1/storage/buckets/:bucketId/files   — list files in bucket    (scope: read)
POST   /v1/storage/files/upload              — upload file (multipart) (scope: write)
GET    /v1/storage/files/:fileId             — get file metadata        (scope: read)
DELETE /v1/storage/files/:fileId             — delete file              (scope: write)
```

#### Upload file — multipart/form-data

```
POST /v1/storage/files/upload
X-API-Key: <project_api_key>
Content-Type: multipart/form-data
```

This endpoint accepts **only** `multipart/form-data`. It is never JSON — `bucket_id` and every other field below are read directly from multipart form fields (`c.FormValue` / `c.FormFile` server-side), not from a parsed JSON body. Sending a JSON body with `Content-Type: application/json` is rejected immediately with `415 Unsupported Media Type` — see [Multipart Upload Requirements](#multipart-upload-requirements) for the full validation sequence and every possible error response.

| Field | Required | Description |
|-------|----------|--------------|
| `file` | ✓ | The file binary (multipart file field) |
| `bucket_id` | ✓ | Target bucket UUID |
| `path` | ✗ | Logical path prefix inside the bucket. Default `/`. |
| `visibility` | ✗ | `"public"` or `"private"`. Defaults to private. `is_public: "true"/"false"` is accepted as a legacy alias. |
| `metadata` | ✗ | A JSON object **encoded as a string** in the form field, e.g. `'{"alt":"profile photo"}'`. Invalid JSON is rejected with `400`. |
| `tags` | ✗ | Comma-separated tag list, e.g. `"profile,avatar"`. |

**bucket_id aliases** — for backward compatibility with clients that used a different field name, the server also accepts `bucketId` (camelCase) and `bucket` (shorthand) if `bucket_id` itself is absent. Resolution priority: `bucket_id` → `bucketId` → `bucket`. New integrations should always send `bucket_id`.

**curl example**

```bash
curl -X POST https://api.superso.live/v1/storage/files/upload \
  -H "X-API-Key: sk_live_..." \
  -F "file=@photo.jpg" \
  -F "bucket_id=3108a96e-204b-4188-9396-d4d8751f262e" \
  -F "path=/" \
  -F "visibility=public" \
  -F 'metadata={"alt":"profile photo"}' \
  -F "tags=profile,avatar"
```

**JavaScript (FormData) example**

```javascript
const fd = new FormData();
fd.append('file', fileInput.files[0]);
fd.append('bucket_id', bucketId);   // must match this exact field name
fd.append('path', '/');
fd.append('visibility', 'public');

await fetch('https://api.superso.live/v1/storage/files/upload', {
  method: 'POST',
  headers: { 'X-API-Key': SUPERSO_KEY },   // do NOT set Content-Type manually —
  body: fd,                                 // the browser sets it (with boundary) for you
});
```

Do not set `Content-Type` manually when sending a `FormData` body from a browser or `fetch`/`axios` — the runtime must generate the `multipart/form-data; boundary=...` header itself. Manually setting a bare `Content-Type: multipart/form-data` (without the boundary) prevents the server from parsing the form at all.

**Response**

```json
{
  "success": true,
  "message": "file uploaded",
  "data": {
    "id": "...",
    "bucket_id": "3108a96e-204b-4188-9396-d4d8751f262e",
    "name": "photo.jpg",
    "cdn_url": "https://res.cloudinary.com/my-cloud/image/upload/photo.jpg",
    "...": "..."
  }
}
```

### Multipart Upload Requirements

`POST /v1/storage/files/upload` accepts **ONLY** `multipart/form-data`. **JSON uploads are rejected** — there is no JSON-body variant of this endpoint, by design. This section is the complete contract for integrating against it, for any client (browser, mobile, server-side SDK).

**Required headers**

| Header | Value | Notes |
|--------|-------|-------|
| `X-API-Key` | your project API key | write scope required |
| `Content-Type` | `multipart/form-data; boundary=...` | Must be set by your HTTP client/runtime, **including the boundary parameter**. Never set this manually to a bare `multipart/form-data` with no boundary — the server cannot parse the body without it. |

**Required fields**

| Field | Description |
|-------|--------------|
| `file` | The file binary, as a multipart file part |
| `bucket_id` | Target bucket UUID. Aliases `bucketId` and `bucket` are accepted for backward compatibility, in that priority order, if `bucket_id` is absent. |

**Optional fields**

| Field | Description |
|-------|--------------|
| `path` | Logical path prefix inside the bucket. Default `/`. |
| `visibility` | `"public"` or `"private"`. `is_public: "true"/"false"` accepted as a legacy alias. |
| `metadata` | A JSON object encoded as a string form field, e.g. `'{"alt":"profile photo"}'`. |
| `tags` | Comma-separated tags, e.g. `"profile,avatar"`. |

**Supported file MIME types** — any MIME type is accepted by the endpoint itself; the *bucket* may additionally restrict allowed types via its own `allowed_types` list (empty = allow all). Resource type at the Cloudinary layer is auto-detected: `image/*` → image, `video/*` → video, `audio/*` → video (Cloudinary's audio convention), everything else (PDF, ZIP, DOCX, etc.) → raw.

**Example multipart request (raw wire format, illustrative)**

```
POST /v1/storage/files/upload HTTP/1.1
Host: api.superso.live
X-API-Key: sk_live_...
Content-Type: multipart/form-data; boundary=----WebKitFormBoundaryAbc123

------WebKitFormBoundaryAbc123
Content-Disposition: form-data; name="bucket_id"

3108a96e-204b-4188-9396-d4d8751f262e
------WebKitFormBoundaryAbc123
Content-Disposition: form-data; name="path"

/
------WebKitFormBoundaryAbc123
Content-Disposition: form-data; name="file"; filename="photo.jpg"
Content-Type: image/jpeg

<binary bytes>
------WebKitFormBoundaryAbc123--
```

**curl**

```bash
curl -X POST https://api.superso.live/v1/storage/files/upload \
  -H "X-API-Key: sk_live_..." \
  -F "bucket_id=3108a96e-204b-4188-9396-d4d8751f262e" \
  -F "path=/" \
  -F "file=@photo.jpg;type=image/jpeg"
```

Note curl sets `Content-Type: multipart/form-data; boundary=...` automatically when you use `-F` — never add your own `-H "Content-Type: ..."` alongside `-F` flags.

**JavaScript / TypeScript (fetch)**

```typescript
const fd = new FormData();
fd.append('bucket_id', bucketId);
fd.append('path', '/');
fd.append('file', fileInput.files[0]);

await fetch('https://api.superso.live/v1/storage/files/upload', {
  method: 'POST',
  headers: { 'X-API-Key': SUPERSO_KEY }, // do NOT set Content-Type — see mistakes below
  body: fd,
});
```

**Common integration mistakes, by platform**

| Platform | Mistake | Fix |
|----------|---------|-----|
| React / JavaScript / TypeScript | Manually setting `headers: { 'Content-Type': 'multipart/form-data' }` alongside a `FormData` body | Never set `Content-Type` yourself for `FormData` — `fetch`/`axios`/`XMLHttpRequest` generate it (with the required `boundary`) automatically. A manually-set header without a boundary is indistinguishable from a malformed request and is rejected. |
| React / JavaScript / TypeScript | Serializing the payload with `JSON.stringify()` and sending `Content-Type: application/json` | Build a `FormData` object and `.append()` each field; never JSON-encode this request. |
| Node SDK / server-side JS | Using a JSON HTTP client (e.g. a bare `axios.post(url, { bucket_id, file })`) instead of a multipart library | Use `form-data` (Node) or the runtime's native `FormData`/`multipart` support, and pass the resulting stream/boundary through untouched. |
| Flutter / Flutter Web | Using `http.post()` with a JSON-encoded body instead of `http.MultipartRequest` | Use `http.MultipartRequest('POST', uri)`, add fields via `.fields['bucket_id'] = bucketId`, and the file via `.files.add(await http.MultipartFile.fromPath('file', path))`. |
| Flutter / Flutter Web | Setting a custom `Content-Type` header on a `MultipartRequest` | Let `MultipartRequest` set its own `Content-Type` with the generated boundary — do not override it. |
| Any external SDK user | Sending `bucket_id` under a different field name (e.g. `bucketId`, `bucket`, or nested inside a JSON object) | Send it as a top-level multipart field named exactly `bucket_id` (or one of the accepted aliases: `bucketId`, `bucket`). |

**Expected server responses**

| Status | Body (`error.message`) | Cause |
|--------|--------------------------|-------|
| `201 Created` | — (`success: true`, file object returned) | Upload succeeded end-to-end: multipart parsed, bucket resolved, Cloudinary upload succeeded, database row persisted. |
| `415 Unsupported Media Type` | `Expected multipart/form-data. Received application/json.` (or whatever Content-Type was actually sent) | The request's `Content-Type` was not `multipart/form-data`. This is checked **before** any field is read — it is impossible to get a `bucket_id is required` error from a non-multipart request as of this fix. |
| `400 Bad Request` | `invalid multipart/form-data body: ...` | `Content-Type` claimed `multipart/form-data` but the body itself failed to parse (missing/malformed boundary, truncated body). |
| `400 Bad Request` | `bucket_id is required` | The multipart form parsed successfully, but no `bucket_id` (or an accepted alias) field was present, or it wasn't a valid UUID. Only returned once Content-Type and multipart parsing have both already succeeded. |
| `400 Bad Request` | `file field is required` | The form parsed, `bucket_id` resolved, but no `file` part was present. |
| `400 Bad Request` | `metadata must be a valid JSON object` | The `metadata` field was present but not valid JSON. |
| `404 Not Found` | bucket-not-found message | `bucket_id` was a valid UUID but didn't resolve to a bucket in the project the API key belongs to. |
| `400 Bad Request` | provider-not-configured message | The project has no enabled provider configuration for the bucket's provider. |

### Chunked uploads

```
POST   /v1/storage/uploads              — initiate chunked upload   (scope: write)
GET    /v1/storage/uploads/:uploadId    — get upload session status  (scope: read)
PUT    /v1/storage/uploads/:uploadId/parts/:index
POST   /v1/storage/uploads/:uploadId/complete
DELETE /v1/storage/uploads/:uploadId
```

Session mutations require write scope and the storage.write policy. Status requires read scope. Use the signed URL returned by token creation as supplied. HEAD does not consume a redemption. GET counts toward the configured download limit.

### API key scopes

| Scope | Grants |
|-------|--------|
| `read` | List and get buckets, files, upload sessions |
| `write` | Create/update buckets, upload files, delete files, initiate uploads |
| `delete` | Delete buckets |

---

## SDK Usage Examples

Authentication for all SDK requests: `X-API-Key: <project_api_key>`. No `Authorization` header is used.

### JavaScript / TypeScript

```typescript
const SUPERSO_KEY = 'sk_live_...';
const BASE = 'https://api.superso.live/v1/storage';
const HEADERS = { 'X-API-Key': SUPERSO_KEY, 'Content-Type': 'application/json' };

// Create a bucket
async function createBucket(): Promise<string> {
  const res = await fetch(`${BASE}/buckets`, {
    method: 'POST',
    headers: HEADERS,
    body: JSON.stringify({
      name: 'product-images',
      description: 'Public product photos',
      visibility: 'public',
      max_file_size: 10485760,           // 10 MB
      allowed_types: ['image/jpeg', 'image/png', 'image/webp'],
      quota_bytes: 10737418240,          // 10 GB
      provider: 'cloudinary',
    }),
  });
  const data = await res.json();
  return data.data.id;  // bucket UUID
}

// Update a bucket
async function updateBucket(bucketId: string): Promise<void> {
  await fetch(`${BASE}/buckets/${bucketId}`, {
    method: 'PATCH',
    headers: HEADERS,
    body: JSON.stringify({ quota_bytes: 21474836480, is_active: true }),
  });
}

// Delete a bucket
async function deleteBucket(bucketId: string): Promise<void> {
  await fetch(`${BASE}/buckets/${bucketId}`, {
    method: 'DELETE',
    headers: { 'X-API-Key': SUPERSO_KEY },
  });
}

// Upload a file
async function uploadFile(bucketId: string, file: File): Promise<void> {
  const fd = new FormData();
  fd.append('file', file);
  fd.append('bucket_id', bucketId);
  fd.append('path', '/uploads/');

  const res = await fetch(`${BASE}/files/upload`, {
    method: 'POST',
    headers: { 'X-API-Key': SUPERSO_KEY },
    body: fd,
  });

  const data = await res.json();
  console.log('Uploaded:', data.data.cdn_url);
}

// List files in a bucket
async function listFiles(bucketId: string): Promise<void> {
  const res = await fetch(`${BASE}/buckets/${bucketId}/files?limit=50`, {
    headers: { 'X-API-Key': SUPERSO_KEY },
  });
  const data = await res.json();
  console.log('Files:', data.data.files);
}
```

### Python

```python
import requests

SUPERSO_KEY = 'sk_live_...'
BASE = 'https://api.superso.live/v1/storage'
HEADERS = {'X-API-Key': SUPERSO_KEY}

def create_bucket(name: str, provider: str = 'cloudinary') -> dict:
    r = requests.post(
        f'{BASE}/buckets',
        headers=HEADERS,
        json={
            'name': name,
            'visibility': 'public',
            'max_file_size': 10485760,
            'allowed_types': ['image/jpeg', 'image/png', 'image/webp'],
            'quota_bytes': 10737418240,
            'provider': provider,
        },
    )
    r.raise_for_status()
    return r.json()['data']

def update_bucket(bucket_id: str, **fields) -> dict:
    r = requests.patch(f'{BASE}/buckets/{bucket_id}', headers=HEADERS, json=fields)
    r.raise_for_status()
    return r.json()['data']

def delete_bucket(bucket_id: str) -> None:
    r = requests.delete(f'{BASE}/buckets/{bucket_id}', headers=HEADERS)
    r.raise_for_status()

def upload_file(bucket_id: str, file_path: str) -> dict:
    with open(file_path, 'rb') as f:
        r = requests.post(
            f'{BASE}/files/upload',
            headers=HEADERS,
            files={'file': f},
            data={'bucket_id': bucket_id, 'path': '/uploads/'},
        )
    r.raise_for_status()
    return r.json()['data']

def list_files(bucket_id: str) -> list:
    r = requests.get(
        f'{BASE}/buckets/{bucket_id}/files',
        headers=HEADERS,
        params={'limit': 50},
    )
    r.raise_for_status()
    return r.json()['data']['files']
```

### Go

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "mime/multipart"
    "net/http"
    "os"
)

const (
    supersKey = "sk_live_..."
    base      = "https://api.superso.live/v1/storage"
)

func apiKey() string { return supersKey }

func createBucket(name string) (string, error) {
    body, _ := json.Marshal(map[string]interface{}{
        "name":          name,
        "visibility":    "public",
        "max_file_size": 10485760,
        "allowed_types": []string{"image/jpeg", "image/png"},
        "quota_bytes":   10737418240,
        "provider":      "cloudinary",
    })
    req, _ := http.NewRequest("POST", base+"/buckets", bytes.NewReader(body))
    req.Header.Set("X-API-Key", apiKey())
    req.Header.Set("Content-Type", "application/json")
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    var result struct {
        Data struct{ ID string `json:"id"` } `json:"data"`
    }
    json.NewDecoder(resp.Body).Decode(&result)
    return result.Data.ID, nil
}

func updateBucket(bucketID string, fields map[string]interface{}) error {
    body, _ := json.Marshal(fields)
    req, _ := http.NewRequest("PATCH", base+"/buckets/"+bucketID, bytes.NewReader(body))
    req.Header.Set("X-API-Key", apiKey())
    req.Header.Set("Content-Type", "application/json")
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    fmt.Println("Update status:", resp.Status)
    return nil
}

func deleteBucket(bucketID string) error {
    req, _ := http.NewRequest("DELETE", base+"/buckets/"+bucketID, nil)
    req.Header.Set("X-API-Key", apiKey())
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    fmt.Println("Delete status:", resp.Status)
    return nil
}

func uploadFile(bucketID, filePath string) error {
    f, err := os.Open(filePath)
    if err != nil {
        return err
    }
    defer f.Close()

    var buf bytes.Buffer
    w := multipart.NewWriter(&buf)
    _ = w.WriteField("bucket_id", bucketID)
    _ = w.WriteField("path", "/uploads/")
    fw, _ := w.CreateFormFile("file", filePath)
    io.Copy(fw, f)
    w.Close()

    req, _ := http.NewRequest("POST", base+"/files/upload", &buf)
    req.Header.Set("X-API-Key", apiKey())
    req.Header.Set("Content-Type", w.FormDataContentType())

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    fmt.Println("Upload status:", resp.Status)
    return nil
}
```

---

## Real-time Events

Storage events are broadcast over the Superso Realtime channel `"storage"`. Subscribe via WebSocket:

```javascript
const ws = new WebSocket('wss://api.superso.live/v1/realtime?api_key=sk_live_...');

ws.onopen = () => {
  ws.send(JSON.stringify({ type: 'subscribe', channel: 'storage' }));
};

ws.onmessage = (msg) => {
  const event = JSON.parse(msg.data);
  // event.event: "file.uploaded" | "file.deleted"
  // event.data: StorageFile
};
```

| Event | Trigger |
|-------|---------|
| `file.uploaded` | File successfully uploaded and persisted |
| `file.deleted` | File deleted from provider and database |

---

## Error Reference

| HTTP | Code | Description |
|------|------|-------------|
| 400 | `INVALID_REQUEST` | Missing or invalid fields |
| 401 | `UNAUTHORIZED` | Missing or invalid JWT / API key |
| 403 | `FORBIDDEN` | API key lacks required scope |
| 404 | `BUCKET_NOT_FOUND` | Bucket does not exist or belongs to another project |
| 404 | `FILE_NOT_FOUND` | File does not exist |
| 404 | `UPLOAD_NOT_FOUND` | Upload session does not exist |
| 409 | `BUCKET_NAME_TAKEN` | Bucket name already exists in this project |
| 413 | `FILE_TOO_LARGE` | File exceeds bucket `max_file_size` |
| 413 | `QUOTA_EXCEEDED` | Upload would exceed bucket quota |
| 415 | `MIME_NOT_ALLOWED` | MIME type not in bucket `allowed_types` |
| 422 | `PROVIDER_NOT_CONFIGURED` | No active provider configured for this project |
| 500 | `PROVIDER_ERROR` | Provider (Cloudinary/S3) returned an error |

All error responses follow the standard envelope:

```json
{
  "success": false,
  "message": "File too large",
  "error": "FILE_TOO_LARGE"
}
```

---

## Database Schema

```sql
-- Buckets
storage_buckets (id, project_id, name, description, visibility,
                 max_file_size, allowed_types TEXT[], quota_bytes,
                 used_bytes, file_count, retention_days, provider,
                 is_active, created_at, updated_at)

-- Files
storage_files (id, project_id, bucket_id, name, path, mime_type,
               size_bytes, checksum, provider, provider_id, provider_url,
               cdn_url, thumbnail_url, width, height, duration_secs,
               format, tags TEXT[], metadata JSONB, uploaded_by,
               sdk_user_id, is_public, created_at, updated_at)

-- Chunked upload sessions
storage_uploads (id, project_id, bucket_id, file_name, mime_type,
                 total_size, chunk_size, total_chunks, uploaded_chunks,
                 received_bytes, status, file_id, expires_at,
                 created_at, updated_at)

-- Provider credentials (config stored as JSONB)
storage_provider_configs (id, project_id, provider, is_enabled,
                           is_default, config JSONB, created_at, updated_at)

-- Per-file signed URL tokens
storage_access_tokens (id, file_id, token, signed_url, max_downloads,
                        download_count, ip_whitelist TEXT[], expires_at,
                        is_revoked, last_used_at, created_at)

-- Daily usage rollups
storage_usage (id, project_id, date, uploads_count, deletes_count,
               bytes_uploaded, bytes_deleted, bandwidth_bytes,
               transformations, created_at, updated_at)

-- Immutable audit log
storage_activity_logs (id, project_id, bucket_id, file_id, actor_type,
                        actor_id, action, resource_type, resource_id,
                        ip_address, status, error_message, created_at)

-- Event webhooks
storage_webhooks (id, project_id, name, url, events TEXT[], secret,
                  is_active, failure_count, last_fired_at, last_status,
                  created_at, updated_at)
```

---

## Configuration

The following environment variables must be set when using Cloudinary:

```env
# Set via the Providers page in the dashboard — stored per-project in the database.
# No global Cloudinary credentials required at the server level.
```

Provider credentials are stored per-project in `storage_provider_configs`. There are no global provider environment variables — each project configures its own credentials through the dashboard.

---

## Changelog

### SDK Bucket Management (2026-07)

The SDK API now supports full bucket lifecycle management. External applications can create, update, and delete buckets using only an `X-API-Key` — no Admin JWT required.

**New SDK endpoints**

| Method | Path | Scope |
|--------|------|-------|
| `POST` | `/v1/storage/buckets` | `write` |
| `PATCH` | `/v1/storage/buckets/:bucketId` | `write` |
| `DELETE` | `/v1/storage/buckets/:bucketId` | `delete` |

**Authentication alignment**

The Storage SDK now follows the same authentication architecture as the Database Engine: the project is resolved automatically from the validated API key. SDK clients never pass a project ID in the URL.

**Summary of changes**

- SDK: bucket creation via `POST /v1/storage/buckets` (write key)
- SDK: bucket update via `PATCH /v1/storage/buckets/:bucketId` (write key)
- SDK: bucket deletion via `DELETE /v1/storage/buckets/:bucketId` (delete key)
- SDK: project ID is resolved from the API key, never from the URL
- SDK authentication is aligned with the Database Engine pattern
- Admin Dashboard routes (`/api/v1/projects/:projectId/storage/*`) are unchanged and continue to require `Authorization: Bearer <admin_jwt>`

### Provider Configuration Workflow (2026-07)

Documented and hardened the Project Provider Configuration workflow. No backend logic, repositories, upload pipeline, Cloudinary integration, or database schema were changed — this was a documentation and dashboard-UX pass triggered by uploads failing with `cloudinary: provider not configured`.

**Root cause:** that error is the pipeline working correctly — it means the project has no saved (and enabled) `storage_provider_configs` row for the bucket's provider yet. The upload service, repositories, and Cloudinary integration were verified end-to-end and require no changes.

**Dashboard fixes**

- `StorageProviders.tsx`: added explicit **Enabled** and **Set as default provider** checkboxes (previously `is_enabled`/`is_default` were fixed at save time and not user-editable). Added a **Provider Status** panel showing Configured / Enabled / Default / Health check result / Last saved.
- `StorageFiles.tsx` and `StorageBuckets.tsx`: fixed error handling that was discarding the backend's precise error message and showing a generic "Upload failed" / "Failed to create bucket" instead. The real reason (e.g. `cloudinary: provider not configured`) is now shown, with a direct pointer to the Providers page when that specific error occurs.

**Documentation additions**

- New [Project Provider Configuration](#project-provider-configuration) section: ownership model, resolution pipeline diagram, and the Providers page field reference.
- New [External Application Workflow](#external-application-workflow) section under SDK API: the two-call integration (create bucket → upload file) and the full internal resolution chain (API key → project → bucket → provider config → Cloudinary → database → realtime).
- New [Quota](#quota--unlimited-and-limited-buckets) section: documents current `quota_bytes` behavior (positive integer required; non-positive values fall back to a 10 GB default) and flags `NULL`/`-1` "unlimited" semantics as a recommended future enhancement, not yet implemented, since it would require changing the upload-path quota check.

### Cloudinary Signed/Unsigned Credential Fix (2026-07)

**Supersedes the "no changes required" note above** — a subsequent, deeper investigation found and fixed the actual root cause of `cloudinary: provider not configured` persisting after a correct Cloud Name + Upload Preset save.

**Root cause:** `internal/modules/storage/provider/cloudinary/cloudinary.go`'s `IsConfigured()` required `cloud_name` **and** `api_key` **and** `api_secret`. The Providers page has never collected an API Key or Secret (by earlier, intentional design — Cloudinary unsigned uploads don't need them), so `api_key`/`api_secret` were always empty strings and `IsConfigured()` always returned `false`. Every upload failed at the first line of `Upload()`, regardless of how correctly Cloud Name and Upload Preset were saved and regardless of `is_enabled`.

**Fix — `cloudinary.go` only:**

- `IsConfigured()` / `ValidateConfig()` now accept **either** unsigned credentials (`cloud_name` + `upload_preset`) **or** signed credentials (`cloud_name` + `api_key` + `api_secret`).
- `Upload()` now branches: signed credentials present → HMAC-SHA1-signed request (unchanged from before); otherwise → unsigned request containing only `upload_preset` (+ `folder`/`tags`), with `api_key`/`timestamp`/`signature` omitted entirely, since Cloudinary rejects unsigned requests that include them.
- `Delete()` and `GenerateSignedURL()` now explicitly require signed credentials (they always did need them to function correctly; previously they were gated on the same `IsConfigured()` check as `Upload()`, which could have let an unsigned config through to a broken signed call). They now fail fast with a clear, specific message instead.

**Nothing else changed:** the SDK API, bucket logic, upload business rules (quota/MIME/size validation in `storage_service.go`), authentication, and database schema are all untouched. `storage_provider_configs`, `GetProviderConfig`, `UpsertProviderConfig`, and `loadProvider()` were re-verified and required no changes — the bug was isolated entirely to the Cloudinary client's credential-mode assumption.

See [Cloudinary Provider Configuration](#cloudinary-provider-configuration) for the full explanation of both credential modes, the upload lifecycle, and supported content types (images, video, audio/voice, PDF, ZIP, DOCX, and in-memory buffers).

### Cloudinary public_id Leading-Slash Fix (2026-07)

With provider configuration working, uploads reached Cloudinary but failed with `cloudinary: upload failed (400): public_id (/xxxxxxxx) is invalid`.

**Root cause:** the file upload handler defaults a file's logical `path` to `"/"` when the caller doesn't specify one (`c.FormValue("path", "/")`). That value flows through unchanged as `UploadRequest.Folder` and was sent verbatim to Cloudinary's `folder` upload parameter. Cloudinary uses `folder` as a literal prefix when auto-generating `public_id`, so a folder value of `"/"` produced a `public_id` beginning with a slash — which Cloudinary rejects.

**Fix — `cloudinary.go` only:** added `normalizeFolderKey()`, applied to both the project-level default folder and the per-request folder before they're joined. It trims leading/trailing slashes and collapses duplicate slashes, so `"/"` becomes `""` (root — no folder param sent at all) rather than being forwarded as a literal slash. Examples: `"/uuid"` → `"uuid"`, `"//bucket/x"` → `"bucket/x"`, `"bucket//x/"` → `"bucket/x"`.

No bucket logic, provider configuration, business rules, or database schema changed — this was isolated entirely to how the folder/path value is prepared before being handed to Cloudinary.

### storage_files_uploaded_by Foreign Key Fix (2026-07)

With Cloudinary uploads succeeding end-to-end, the final failure occurred at persistence: `insert or update on table "storage_files" violates foreign key constraint "storage_files_uploaded_by_fkey" (SQLSTATE 23503)`.

**Which table the FK references:** `storage_files.uploaded_by UUID REFERENCES admins(id) ON DELETE SET NULL` — nullable, and explicitly allowed to be `NULL`. The same pattern applies to `storage_access_tokens.created_by`, also `REFERENCES admins(id)`.

**What was actually being inserted:** the admin dashboard's `UploadFile` handler called a helper, `extractUserID(c)`, that read `c.Locals("user_id")`. The JWT middleware (`internal/middleware/auth.go`) never sets a `"user_id"` local — it sets `"admin_id"` (see `c.Locals("admin_id", claims.AdminID)`). So `extractUserID` always returned `uuid.Nil` (`00000000-0000-0000-0000-000000000000`), and the handler unconditionally passed `&actorID` — a non-nil pointer to that zero value — through to the service and repository. The INSERT therefore always attempted `uploaded_by = '00000000-0000-0000-0000-000000000000'`, a syntactically valid UUID that matches no row in `admins`, violating the FK on every single upload regardless of who was logged in.

**Fix — `storage_handler.go` only (no repository or schema changes):** replaced `extractUserID` with `extractAdminID(c) (uuid.UUID, bool)`, which reads the correct `"admin_id"` local (matching the pattern already used in `apikey/handler/api_key_handler.go`'s `mustDeveloperID`), and a new `adminIDPtr(c) *uuid.UUID` that returns `nil` when no admin is resolved instead of a pointer to `uuid.Nil`. `UploadFile`, `DeleteFile`, and `CreateAccessToken` (the three call sites that had the identical bug) now pass `adminIDPtr(c)` — so when an admin is authenticated, their real ID is stored; when not, `nil` reaches `database/sql`, which converts a nil pointer argument to SQL `NULL`, exactly what the nullable FK column allows.

This satisfies referential integrity without weakening it: the constraint, the column's nullability, and every other module's authentication are untouched — only the (incorrect) identity-extraction key was corrected.

### Unlimited Bucket Capacity (2026-07)

**Supersedes the "not yet implemented" note above** — Unlimited buckets are now a supported, first-class feature.

**What changed:**

- `quota_bytes` on `CreateBucketRequest` changed from a required `int64` to an optional `*int64`. Omitting it (or sending `null`) creates an Unlimited bucket — the new default, replacing the old implicit 10 GB fallback.
- `UpdateBucketRequest.QuotaBytes` (already a pointer) now normalizes any explicit `0` or negative value to Unlimited, in addition to accepting a positive cap.
- `BucketResponse` gained `is_unlimited: bool`, and `quota_bytes` changed from always-present `int64` to `*int64` — `null` when unlimited.
- The quota check inside `UploadFile` is skipped entirely for Unlimited buckets (`bucket.QuotaBytes >= 0 && ...`) — uploads to an Unlimited bucket are never rejected for capacity reasons.
- `GetUsageSummary`'s project-wide `quota_used_percent` now excludes Unlimited buckets from the total-quota sum and sets a new `has_unlimited_bucket: bool` flag, so a blended percentage is never computed against a bucket that has no real ceiling.
- **No database migration.** Internally, Unlimited is represented by the existing `quota_bytes BIGINT NOT NULL` column holding `-1` — a sentinel value within the column's existing type, not a schema change. The DTO layer (`BucketToResponse`) is solely responsible for translating `-1` ↔ `null`/`is_unlimited` at the API boundary.

**Backward compatibility:** every bucket that existed before this change has a positive `quota_bytes` and is completely unaffected — `is_unlimited: false`, quota enforcement, and the used/quota percentage all behave exactly as before. Only newly created buckets (or buckets explicitly updated to remove their limit) become Unlimited.

**Dashboard changes:**

- `StorageBuckets.tsx`: the New Bucket dialog gained a **Storage Limit** selector (Unlimited / 5 GB / 10 GB / 50 GB / 100 GB / Custom…), defaulting to Unlimited. The bucket list now shows `"320 KB used • Unlimited"` for uncapped buckets instead of a fake `"320 KB / 0 B"`, and hides the quota progress bar for them.
- `StorageUsage.tsx`: the "Quota Used" tile is replaced with a "Capacity: Unlimited" tile whenever the project has at least one Unlimited bucket, and the "Total Storage" tile was relabeled "Used Storage" to match the terminology used throughout this feature.

See [Quota — Unlimited and Limited Buckets](#quota--unlimited-and-limited-buckets) for the full request/response contract.

### SDK Multipart Upload Robustness Fix (2026-07)

**Symptom:** an external application's `POST /v1/storage/files/upload` request — with `bucket_id` visibly present in the browser's outgoing `FormData` — was rejected with `400 { "error": { "message": "bucket_id is required" } }`.

**What was inspected:** `sdk/handler/sdk_storage_handler.go`'s `UploadFile`. On inspection, the handler was already reading `bucket_id` via `c.FormValue("bucket_id")` — the correct multipart-aware accessor, not `c.BodyParser()` (which is for JSON/urlencoded bodies) and not a mismatched field name. No JSON-binding bug or wrong-field-name bug was present in the code as written.

**What changed anyway, to close the gap:**

- The handler now calls `c.MultipartForm()` explicitly up front, so a genuine multipart parse failure (malformed boundary, missing `Content-Type`, etc.) is captured and logged as `multipart_parse_error`, distinct from "the field was simply empty."
- `bucket_id` resolution now falls back through aliases if the primary field is absent: `bucket_id` → `bucketId` → `bucket`. This means an external client using a differently-named field (a very plausible real-world cause of exactly this symptom, since our own docs and examples all use `bucket_id`, but a developer writing their own multipart-construction code could easily default to the camelCase `bucketId` they use elsewhere in their JS) now works without any change on their end.
- Structured debug/warn logging was added at every decision point: `content_type`, `form_keys` (the actual field names Fiber saw), `bucket_id_value` and `bucket_id_source`, `path`, `filename`, `size_bytes`, and the specific parse/service error on failure. This turns "bucket_id is required" from an opaque 400 into a fully diagnosable request server-side.
- `visibility` (public/private) and `metadata` (a JSON-object-as-string form field) are now read into the existing `UploadFileRequest.IsPublic` / `.Metadata` fields — those DTO fields already existed and were already passed to the unchanged upload service, they simply weren't populated by this handler before. `tags` (comma-separated) is now read as well.

**Explicitly not changed:** the Storage service, repositories, business/validation rules, Cloudinary upload logic, database schema, SDK routes, and the DTO shapes themselves. Only `sdk_storage_handler.go`'s `UploadFile` function (plus a small `splitAndTrim` helper in the same file) was touched. No frontend change is required — this is a pure backend fix, and any client already sending `bucket_id` continues to work exactly as before.

### Content-Type Validation for Multipart Uploads (2026-07)

**New symptom investigated:** debug logging from the previous fix (above) showed `content_type=application/json` and `multipart_parse_error="request Content-Type has bad boundary or is not multipart/form-data"` on a real failing request — meaning the request Fiber received genuinely had `Content-Type: application/json`, not multipart.

**Full middleware trace performed:** global middleware in `cmd/api/main.go` is exactly `fiberrecover.New(...)` and `cors.New(...)` — neither reads or mutates the request body or Content-Type header. The route-level middleware on `POST /v1/storage/files/upload` is exactly `extMiddleware.APIKeyMiddleware(akRepo, "write")`, which only reads the `X-API-Key` header/query param and never touches the body. No `c.BodyParser`, `json.Unmarshal`, `Bind`, `ShouldBind`, or raw body read exists anywhere in the request path before `UploadFile` runs. **Conclusion: no backend component rewrites, consumes, or misreports the Content-Type header.** The `content_type=application/json` value logged is the literal header value the client sent — this is a client-side integration issue in whatever external application is calling the endpoint, not a backend defect.

**Route audit:** `RegisterSDKStorageRoutes` and `RegisterStorageRoutes` are each called exactly once in `main.go`. `POST /v1/storage/files/upload` is registered exactly once in `sdk/routes/sdk_storage_routes.go`. There is no duplicate upload route and no middleware that converts multipart to JSON anywhere in the codebase.

**Hardening applied anyway, since the backend cannot control what an external client sends but must respond correctly regardless:** `UploadFile` now validates in two explicit gates before reading any field:

1. **Content-Type gate** — the media type (ignoring `; boundary=...`/`; charset=...` parameters) must be exactly `multipart/form-data`. Anything else — `application/json`, `application/x-www-form-urlencoded`, a missing header — is rejected immediately with `415 Unsupported Media Type` and a message naming the Content-Type actually received (e.g. `"Expected multipart/form-data. Received application/json."`).
2. **Multipart body gate** — if Content-Type claims `multipart/form-data` but `c.MultipartForm()` still errors (bad/missing boundary, truncated body), the handler returns `400` with the literal parse error, distinct from a missing-field error.

Only once both gates pass does the handler proceed to resolve `bucket_id` (with its aliases) and `file`. This guarantees `bucket_id is required` can now **only** be returned for a request that is genuinely multipart and genuinely missing the field — never for a JSON request or a malformed multipart body, which get their own distinct, accurate error codes and messages.

**Files modified:** `backend/internal/modules/storage/sdk/handler/sdk_storage_handler.go` only (added the two gates, a `boundary` field in logging, and a `firstNonEmpty` helper). No other file changed for this pass. `docs/storage.md` gained the [Multipart Upload Requirements](#multipart-upload-requirements) section documenting the full contract, per-platform (React/Flutter/Node/curl) integration mistakes, and the complete expected-response table.
