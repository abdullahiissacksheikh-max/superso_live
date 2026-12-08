# storage: chunked

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ChunkedUploadModule

Root runtime export.

Evidence: `dist/src/storage/chunked.d.ts:20`.

```ts
export declare class ChunkedUploadModule implements IChunkedUploadModule  {
  constructor(client: HttpClient);
  create(request: InitiateUploadRequest): Promise<ApiResponse<UploadSession>>;
  status(uploadId: string): Promise<ApiResponse<UploadSession>>;
}
```
