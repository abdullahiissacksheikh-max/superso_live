# storage: requests

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CreateBucketRequest

Root type-only export.

Evidence: `dist/src/storage/requests.d.ts:12`.

```ts
export interface CreateBucketRequest  {
  name: string;
  provider: StorageProviderName;
  description?: string;
  visibility?: StorageVisibility;
  max_file_size?: number;
  allowed_types?: string[];
  quota_bytes?: number | null;
  retention_days?: number;
}
```

## CreateTokenOptions

Root type-only export.

Evidence: `dist/src/storage/requests.d.ts:81`.

```ts
export interface CreateTokenOptions  {
  expiresIn?: number;
  maxDownloads?: number;
  ipWhitelist?: string[];
}
```

## InitiateUploadRequest

Root type-only export.

Evidence: `dist/src/storage/requests.d.ts:67`.

```ts
export interface InitiateUploadRequest  {
  bucket_id: string;
  file_name: string;
  mime_type: string;
  total_size: number;
  chunk_size: number;
  path?: string;
  tags?: string[];
  metadata?: Record<string, unknown>;
}
```

## ListBucketsParams

Root type-only export.

Evidence: `dist/src/storage/requests.d.ts:40`.

```ts
export type ListBucketsParams = Record<string, never>;
```

## ListFilesParams

Root type-only export.

Evidence: `dist/src/storage/requests.d.ts:42`.

```ts
export interface ListFilesParams  {
  limit?: number;
  offset?: number;
}
```

## UpdateBucketRequest

Root type-only export.

Evidence: `dist/src/storage/requests.d.ts:28`.

```ts
export interface UpdateBucketRequest  {
  name?: string;
  description?: string;
  visibility?: StorageVisibility;
  max_file_size?: number;
  allowed_types?: string[];
  quota_bytes?: number | null;
  retention_days?: number | null;
  provider?: StorageProviderName;
  is_active?: boolean;
}
```

## UploadFileOptions

Root type-only export.

Evidence: `dist/src/storage/requests.d.ts:52`.

```ts
export interface UploadFileOptions  {
  bucketId: string;
  path?: string;
  visibility?: StorageVisibility;
  metadata?: Record<string, unknown>;
  tags?: string[];
  filename?: string;
}
```
