# Storage · supersosdk 0.8.0

Use `sdk.storage.bucket` for bucket lifecycle, `sdk.storage.file` for multipart upload and file records, and `sdk.storage.uploads` for upload session creation and status. The [TypeScript examples](../examples/storage.ts) exercise all 11 HTTP operations and the storage socket API. The published JavaScript and declarations are the evidence for this reference.

## HTTP operations

`R<T>` means `Promise<ApiResponse<T>>`. Paths are appended to the configured API base, including any version prefix already in `baseUrl`. The shared client adds a configured `x-api-key` and a configured access token as `Authorization: Bearer …`. The scope column comes from the shipped storage declarations. The client itself does not validate scopes. It parses success response bodies as JSON and returns the envelope unchanged, including file-list pagination. If there is no body it returns the shared empty success envelope with `data: undefined`. The default fetch timeout is 30,000 ms and there is no automatic retry. Route identifiers are passed through `encodeURIComponent` before interpolation. The evidence paths in the table are under `dist/src/storage/`. Shared transport evidence is in `dist/src/client/HttpClient.js:94–151` and `dist/src/config/SupersoConfig.js:8–57`.

| Public operation | Method and path | Scope | Request and result | Evidence |
|---|---|---|---|---|
| `bucket.create(request: CreateBucketRequest): R<StorageBucket>` | POST `/storage/buckets` | Write | Validates and sends the request unchanged as JSON. | `bucket.js:14–16` |
| `bucket.list(): R<StorageBucket[]>` | GET `/storage/buckets` | Read | No query or body. | `bucket.js:19–20` |
| `bucket.get(bucketId: string): R<StorageBucket>` | GET `/storage/buckets/{bucketId}` | Read | Fetches metadata by bucket ID. | `bucket.js:23–24` |
| `bucket.update(bucketId: string, request: UpdateBucketRequest): R<StorageBucket>` | PATCH `/storage/buckets/{bucketId}` | Write | Sends optional update fields as JSON. | `bucket.js:31–32` |
| `bucket.delete(bucketId: string): R<StorageActionResult>` | DELETE `/storage/buckets/{bucketId}` | Delete | No body. | `bucket.js:35–36` |
| `file.upload(file: UploadableFile, options: UploadFileOptions): R<StorageFile>` | POST `/storage/files/upload` | Write | Sends multipart `FormData`, described below. | `file.js:31–32`, `upload.js:17–20` |
| `file.list(bucketId: string, params?: ListFilesParams): R<ListFilesResult>` | GET `/storage/buckets/{bucketId}/files` | Read | Optional `limit?: number` and `offset?: number`. The payload contains `files`, `total`, `limit`, `offset`. | `file.js:35–38`, `client.js:9–18` |
| `file.get(fileId: string): R<StorageFile>` | GET `/storage/files/{fileId}` | Read | Returns the file record. For example, use its `cdn_url` when it is suitable for the caller's access. | `file.js:41–42` |
| `file.delete(fileId: string): R<StorageActionResult>` | DELETE `/storage/files/{fileId}` | Write | No body. The declaration describes removal from storage and emission of `file.deleted`. | `file.js:45–46`, `file.d.ts` |
| `uploads.create(request: InitiateUploadRequest): R<UploadSession>` | POST `/storage/uploads` | Write | Validates and sends a JSON session initiation request. | `chunked.js:11–13` |
| `uploads.status(uploadId: string): R<UploadSession>` | GET `/storage/uploads/{uploadId}` | Read | Fetches the session once. Schedule subsequent reads in application code when needed. | `chunked.js:16–17` |
| `uploads.putPart(uploadId: string, index: number, bytes: Uint8Array): R<UploadSession>` (0.8.0) | PUT `/storage/uploads/{uploadId}/parts/{index}` | Write | JSON `{ data: <base64 of bytes> }`. Throws `RangeError` before any request unless `index` is a non-negative safe integer and `bytes` has 1 to 2,097,152 bytes. | `chunked.js:19–27` |
| `uploads.complete(uploadId: string): R<UploadSession>` (0.8.0) | POST `/storage/uploads/{uploadId}/complete` | Write | No body. | `chunked.js:29–30` |
| `uploads.abort(uploadId: string): R<UploadSession>` (0.8.0) | DELETE `/storage/uploads/{uploadId}` | Write | No body. | `chunked.js:32–33` |
| `file.createToken(fileId: string, options?: CreateTokenOptions): R<StorageSignedToken>` (0.8.0) | POST `/storage/files/{fileId}/tokens` | `storage.manage` policy (trusted server keys pass by default) | Body `expires_in` (default 3600), optional `max_downloads`, optional nonempty `ip_whitelist`. Returns `signed_url`, `token`, `expires_at`, `max_downloads`, `download_count`, `ip_whitelist`, `is_revoked`. | `file.js:54–60` |

`CreateBucketRequest` requires `name: string` and `provider: "cloudinary" | "s3" | "local"`. Optional fields are `description: string`, `visibility: "public" | "private"`, `max_file_size: number`, `allowed_types: string[]`, `quota_bytes: number | null`, and `retention_days: number`. `UpdateBucketRequest` makes all fields optional, allows null `retention_days`, and adds `is_active?: boolean`. For a quota update, omission leaves the quota unchanged and the declaration describes `null`, zero, or a negative number as unlimited. Bucket creation checks required values and recognized provider/visibility. Update forwards the object directly. Evidence is in `requests.d.ts`, `validators.js:8–27`, `bucket.js:13–15,30–31`.

`InitiateUploadRequest` requires `bucket_id`, `file_name`, and `mime_type` strings plus positive numeric `total_size` and `chunk_size`. `UploadSession` has `id`, `project_id`, those request fields, `total_chunks`, `uploaded_chunks`, `received_bytes`, `progress`, `status`, nullable `file_id`, `expires_at`, `created_at`, and `updated_at`. Status values are `pending`, `in_progress`, `complete`, `failed`, and `expired`. This SDK's session API ends at creation and status. It exposes no per-chunk send, resume, cancel, or progress callback. Evidence is in `requests.d.ts`, `types.d.ts`, `validators.js:38–53`, `chunked.js:17–29`.

## Resumable uploads and download tokens (0.8.0)

Create a session with `uploads.create`, then send sequential zero-based parts with `putPart` using the server-selected `chunk_size` from the returned session. To resume, read `uploads.status(uploadId)` and continue from `uploaded_chunks`; repeating the same part is safe. Finish with `complete`, or cancel with `abort`. Prefer resumable uploads for files larger than about 4 MB: a larger direct `file.upload` can be refused with HTTP 413, which the SDK reports as `QuotaExceededError`. Optional `path`, `tags` and `metadata` accompany session creation.

For a private file, issue a time-limited link with `file.createToken(fileId, { expiresIn, maxDownloads, ipWhitelist })` from a trusted server context and hand only the returned `signed_url` to the client; treat it as a bearer credential. `StorageActionResult` is `{ deleted: true }` and `StorageFile.cdn_url` is optional: the API omits it when the storage provider has no public URL. Storage operations need a storage provider configured for the project; without one, uploads fail with `UploadError` ("storage provider not configured").

## Multipart and file records

`UploadableFile` is `File | Blob | ArrayBuffer | Uint8Array`. Supply `options.bucketId` and any of `filename`, `path`, `visibility`, `metadata`, and `tags`. The multipart field `file` holds the blob with its filename. An explicit nonempty filename wins, a `File` otherwise keeps its name, and a bare `Blob` uses the runtime's default. Raw bytes require a filename and become a `Blob` without an explicit MIME type. Pass a typed `Blob` or `File` when MIME matters.

The multipart builder sets `bucket_id`, then `path` and `visibility` when defined. It JSON-encodes `metadata` and comma-joins nonempty `tags`. Use the runtime's native `FormData` and `Blob` and let fetch generate the boundary. Leave `Content-Type` unset in the configured default headers for multipart requests. The SDK skips its own JSON header for FormData but still applies supplied default headers. Upload accepts a complete file value and uses fetch with FormData. There is no public stream upload or callback for bytes sent. Use session status fields for tracking the upload session. Evidence is in `multipart.js:27–72`, `upload.js:17–20`, `dist/src/client/HttpClient.js:94–128`.

The `StorageFile` record contains `id`, `project_id`, `bucket_id`, `name`, `path`, `mime_type`, `size_bytes`, `provider`, `cdn_url`, `tags`, `metadata`, `is_public`, `created_at`, and `updated_at`. Optional fields are `size_human`, `checksum`, `provider_id`, `provider_url`, `thumbnail_url`, `width`, `height`, `duration_secs`, `format`, and `uploaded_by`. `StorageBucket` carries ID, name, visibility, size/type limits, quota counters, retention, provider, active state, and timestamps. `StorageActionResult` is declared as `{ success: boolean; message?: string }` within the shared envelope. The SDK forwards the actual response, so use the outer envelope to check a deletion result. The storage surface has no signed URL generation, file-download method, or file metadata update method. Evidence is in `types.d.ts`, `responses.d.ts`, `storage.d.ts`, and `file.d.ts`.

## Storage WebSocket

`storage.onUploaded(handler: (file: StorageFile) => void): Unsubscribe`, `storage.onDeleted(handler: (file: StorageFile) => void): Unsubscribe`, and `storage.subscribe(handler: (message: StorageRealtimeMessage) => void): Unsubscribe` start a lazy socket shared by those subscriptions. `StorageRealtimeMessage` has `event: "file.uploaded" | "file.deleted"` and `data: StorageFile`. See the [storage event inventory](../inventories/storage-events.json).

- The socket uses `client.resolveUrl("/realtime").replace(/^http/, "ws")` and adds `?api_key=${encodeURIComponent(apiKey)}` when the configured key is truthy. This path uses the global WebSocket and does not append the access token. The socket is separate from `sdk.realtime`.
- On open, it sends `{"type":"subscribe","channel":"storage"}` and resolves its internal promise immediately. The API gives callers a cleanup function synchronously. It has no public readiness promise, connection state, heartbeat, publish, or acknowledgement API.
- Dispatch accepts string frames containing valid JSON with either known event and truthy `data`. It drops malformed, binary, and unrecognized frames. It checks neither channel nor file shape. The per-event handlers receive `data`. The generic handler receives the parsed message with any extra fields intact.
- Each returned function removes the associated local callback. The socket stays open after the last callback is removed. `storage.disconnectRealtime(): void` closes the socket and clears all registrations. A passive socket close clears socket/promise references while retaining listeners. A subsequent registration opens a socket again. There is no automatic reconnect.
- Connection errors reject the internal promise and have no public error handler. Because subscription starts it without exposing that promise or attaching a rejection handler, a failure before open can surface as an unhandled rejection. Use the storage socket only where a global WebSocket exists.

Evidence is in `storage.js:54–67`, `realtime.js:17–102`, and `realtime.d.ts`.

## Errors and helpers

`withStorageErrors<T>(operation, ErrorClass)` preserves `AuthenticationError`, `PermissionError`, `RateLimitError`, and `NetworkError`. It maps any shared error carrying status 413 to `QuotaExceededError`, regardless of its body code. Other errors from bucket HTTP calls become `BucketError` with code `BUCKET_ERROR`. File and session calls use `UploadError` with code `UPLOAD_ERROR`. Mapping preserves a shared error's `status` and `details`, including the original response body. `StorageProviderError` and `MultipartError` are exported classes but the storage operation wrappers do not select them automatically. Client-side validation and form construction run before the request wrapper and can throw synchronously. For example, missing byte-array filename throws the shared `ValidationError`. The other shared re-exports are `ConflictError`, `NotFoundError`, and `ServerError`. Evidence is in `errors.js:15–94`, `validators.js:11–53`, and `upload.js:17–20`.

The root exports the `StorageModule`, `BucketModule`, `FileModule`, `UploadService`, `ChunkedUploadModule`, and `StorageRealtimeClient` classes, each with a shared `HttpClient` constructor parameter. `StorageModule.client` exposes that client. `UploadService.upload` is the same route used by `FileModule.upload`. `StorageRealtimeClient` has the same listener methods plus `disconnect()` for direct use. `IBucketModule`, `IFileModule`, and `IChunkedUploadModule` are their typed operation contracts.

| Helper | Behavior |
|---|---|
| `toStorageQuery<T extends object>(params?: T): Record<string, string \| number \| boolean> \| undefined` | Removes undefined values. The shared client handles query-string serialization. |
| `isBrowserRuntime(): boolean` | Checks for `window` and `window.document`. The upload path uses runtime fetch globals directly. |
| `buildUploadFormData(file: UploadableFile, options: UploadFileOptions): FormData` | Builds the multipart body as described above. Bucket and visibility validation happens in the upload service. |
| `validateCreateBucketRequest(request: CreateBucketRequest): void`, `validateUploadFileOptions(options: UploadFileOptions): void`, `validateInitiateUploadRequest(request: InitiateUploadRequest): void` | Exported fail-fast validation used by the operations above. |
| `resolveCloudinaryResourceType(mimeType: string): CloudinaryResourceType` | Case-sensitive prefix checks. `image/` maps to `image`, `audio/` and `video/` to `video`, and everything else to `raw`. No HTTP request. |

Other root type exports are `ListBucketsParams`, `StorageActorType`, `StorageLogAction`, `StorageWebhookEvent`, `StorageSignedToken`, `StorageProviderConfig`, `CloudinaryConfig`, `StorageUsage`, `StorageDailyUsage`, `StorageActivityLog`, and `StorageWebhook`. These are contracts only. Evidence is in `index.d.ts`, `interfaces.d.ts`, `types.d.ts`, `cloudinary.js:20–27`, and `client.js:9–18`.
