# storage: bucket

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## BucketModule

Root runtime export.

Evidence: `dist/src/storage/bucket.d.ts:12`.

```ts
export declare class BucketModule implements IBucketModule  {
  constructor(client: HttpClient);
  create(request: CreateBucketRequest): Promise<ApiResponse<StorageBucket>>;
  list(): Promise<ApiResponse<StorageBucket[]>>;
  get(bucketId: string): Promise<ApiResponse<StorageBucket>>;
  update(bucketId: string, request: UpdateBucketRequest): Promise<ApiResponse<StorageBucket>>;
  delete(bucketId: string): Promise<ApiResponse<StorageActionResult>>;
}
```
