# storage: upload

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## UploadService

Root runtime export.

Evidence: `dist/src/storage/upload.d.ts:15`.

```ts
export declare class UploadService  {
  constructor(client: HttpClient);
  upload(file: UploadableFile, options: UploadFileOptions): Promise<ApiResponse<StorageFile>>;
}
```
