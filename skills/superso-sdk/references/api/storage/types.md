# storage: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CloudinaryConfig

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:148`.

```ts
export interface CloudinaryConfig  {
  cloud_name: string;
  upload_preset: string;
}
```

## StorageActivityLog

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:185`.

```ts
export interface StorageActivityLog  {
  id: string;
  project_id: string;
  bucket_id?: string | null;
  file_id?: string | null;
  actor_type: StorageActorType;
  actor_id?: string | null;
  action: StorageLogAction;
  resource_type: string;
  resource_id: string;
  ip_address?: string;
  status: 'success' | 'failure';
  error_message?: string | null;
  created_at: string;
}
```

## StorageActorType

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:31`.

```ts
export type StorageActorType = 'admin' | 'sdk_user' | 'system';
```

## StorageBucket

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:45`.

```ts
export interface StorageBucket  {
  id: string;
  project_id: string;
  name: string;
  description?: string | null;
  visibility: StorageVisibility;
  max_file_size: number;
  allowed_types: string[];
  quota_bytes: number | null;
  is_unlimited: boolean;
  used_bytes: number;
  used_percent: number;
  file_count: number;
  retention_days?: number | null;
  provider: StorageProviderName;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}
```

## StorageDailyUsage

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:171`.

```ts
export interface StorageDailyUsage  {
  date: string;
  uploads_count: number;
  deletes_count: number;
  bytes_uploaded: number;
  bytes_deleted: number;
  bandwidth_bytes: number;
  transformations: number;
}
```

## StorageFile

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:68`.

```ts
export interface StorageFile  {
  id: string;
  project_id: string;
  bucket_id: string;
  name: string;
  path: string;
  mime_type: string;
  size_bytes: number;
  size_human?: string;
  checksum?: string;
  provider: StorageProviderName;
  provider_id?: string;
  provider_url?: string;
  cdn_url?: string;
  thumbnail_url?: string | null;
  width?: number | null;
  height?: number | null;
  duration_secs?: number | null;
  format?: string;
  tags: string[];
  metadata: Record<string, unknown>;
  is_public: boolean;
  uploaded_by?: string | null;
  created_at: string;
  updated_at: string;
}
```

## StorageLogAction

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:33`.

```ts
export type StorageLogAction = 'upload' | 'delete' | 'download' | 'update' | 'access';
```

## StorageProviderConfig

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:137`.

```ts
export interface StorageProviderConfig  {
  id: string;
  project_id: string;
  provider: StorageProviderName;
  is_enabled: boolean;
  is_default: boolean;
  config: CloudinaryConfig | Record<string, unknown>;
  created_at: string;
  updated_at: string;
}
```

## StorageProviderName

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:27`.

```ts
export type StorageProviderName = 'cloudinary' | 's3' | 'local';
```

## StorageRealtimeEvent

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:35`.

```ts
export type StorageRealtimeEvent = 'file.uploaded' | 'file.deleted';
```

## StorageSignedToken

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:116`.

```ts
export interface StorageSignedToken  {
  id: string;
  file_id: string;
  token: string;
  signed_url: string;
  max_downloads: number | null;
  download_count: number;
  ip_whitelist: string[];
  expires_at: string;
  is_revoked: boolean;
  created_at: string;
}
```

## StorageUsage

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:158`.

```ts
export interface StorageUsage  {
  total_files: number;
  total_bytes: number;
  total_bytes_human?: string;
  total_buckets: number;
  total_bandwidth: number;
  uploads_today: number;
  bytes_uploaded_today: number;
  quota_used_percent: number;
  has_unlimited_bucket: boolean;
  daily: StorageDailyUsage[];
}
```

## StorageVisibility

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:26`.

```ts
export type StorageVisibility = 'public' | 'private';
```

## StorageWebhook

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:205`.

```ts
export interface StorageWebhook  {
  id: string;
  project_id: string;
  name: string;
  url: string;
  events: StorageWebhookEvent[];
  is_active: boolean;
  failure_count: number;
  last_fired_at?: string | null;
  last_status?: string | null;
  created_at: string;
  updated_at: string;
}
```

## StorageWebhookEvent

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:37`.

```ts
export type StorageWebhookEvent = 'file.uploaded' | 'file.deleted' | 'file.updated' | 'bucket.created' | 'bucket.deleted';
```

## UploadSession

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:96`.

```ts
export interface UploadSession  {
  id: string;
  project_id: string;
  bucket_id: string;
  file_name: string;
  mime_type: string;
  total_size: number;
  chunk_size: number;
  total_chunks: number;
  uploaded_chunks: number;
  received_bytes: number;
  progress: number;
  status: UploadSessionStatus;
  file_id: string | null;
  expires_at: string;
  created_at: string;
  updated_at: string;
}
```

## UploadSessionStatus

Root type-only export.

Evidence: `dist/src/storage/types.d.ts:29`.

```ts
export type UploadSessionStatus = 'pending' | 'in_progress' | 'complete' | 'failed' | 'expired';
```
