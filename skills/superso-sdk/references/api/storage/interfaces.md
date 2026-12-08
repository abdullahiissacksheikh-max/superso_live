# storage: interfaces

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## IBucketModule

Root type-only export.

Evidence: `dist/src/storage/interfaces.d.ts:11`.

```ts
export interface IBucketModule  {
  create(request: CreateBucketRequest): Promise<ApiResponse<StorageBucket>>;
  list(): Promise<ApiResponse<StorageBucket[]>>;
  get(bucketId: string): Promise<ApiResponse<StorageBucket>>;
  update(bucketId: string, request: UpdateBucketRequest): Promise<ApiResponse<StorageBucket>>;
  delete(bucketId: string): Promise<ApiResponse<StorageActionResult>>;
}
```

## IChunkedUploadModule

Root type-only export.

Evidence: `dist/src/storage/interfaces.d.ts:24`.

```ts
export interface IChunkedUploadModule  {
  create(request: InitiateUploadRequest): Promise<ApiResponse<UploadSession>>;
  status(uploadId: string): Promise<ApiResponse<UploadSession>>;
}
```

## IFileModule

Root type-only export.

Evidence: `dist/src/storage/interfaces.d.ts:18`.

```ts
export interface IFileModule  {
  upload(file: UploadableFile, options: UploadFileOptions): Promise<ApiResponse<StorageFile>>;
  list(bucketId: string, params?: ListFilesParams): Promise<ApiResponse<ListFilesResult>>;
  get(fileId: string): Promise<ApiResponse<StorageFile>>;
  delete(fileId: string): Promise<ApiResponse<StorageActionResult>>;
}
```
