# storage: storage

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## StorageModule

Root runtime export.

Evidence: `dist/src/storage/storage.d.ts:47`.

```ts
export declare class StorageModule implements SdkModule  {
  readonly client: HttpClient;
  readonly bucket: BucketModule;
  readonly file: FileModule;
  readonly uploads: ChunkedUploadModule;
  constructor(client: HttpClient);
  onUploaded(handler: StorageFileEventHandler): Unsubscribe;
  onDeleted(handler: StorageFileEventHandler): Unsubscribe;
  subscribe(handler: StorageEventHandler): Unsubscribe;
  disconnectRealtime(): void;
}
```
