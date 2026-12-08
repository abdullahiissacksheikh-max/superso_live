# storage: multipart

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## buildUploadFormData

Root runtime export.

Evidence: `dist/src/storage/multipart.d.ts:32`.

```ts
export declare function buildUploadFormData(file: UploadableFile, options: UploadFileOptions): FormData;
```

## isBrowserRuntime

Root runtime export.

Evidence: `dist/src/storage/multipart.d.ts:24`.

```ts
export declare function isBrowserRuntime(): boolean;
```

## UploadableFile

Root type-only export.

Evidence: `dist/src/storage/multipart.d.ts:22`.

```ts
export type UploadableFile = File | Blob | ArrayBuffer | Uint8Array;
```
