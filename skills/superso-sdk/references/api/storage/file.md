# storage: file

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## FileModule

Root runtime export.

Evidence: `dist/src/storage/file.d.ts:22`.

```ts
export declare class FileModule implements IFileModule  {
  constructor(client: HttpClient);
  upload(file: UploadableFile, options: UploadFileOptions): Promise<ApiResponse<StorageFile>>;
  list(bucketId: string, params?: ListFilesParams): Promise<ApiResponse<ListFilesResult>>;
  get(fileId: string): Promise<ApiResponse<StorageFile>>;
  delete(fileId: string): Promise<ApiResponse<StorageActionResult>>;
  createToken(fileId: string, options?: CreateTokenOptions): Promise<ApiResponse<StorageSignedToken>>;
}
```
