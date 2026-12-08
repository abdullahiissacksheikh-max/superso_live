# storage: errors

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## BucketError

Root runtime export.

Evidence: `dist/src/storage/errors.d.ts:21`.

```ts
export declare class BucketError extends StorageError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## MultipartError

Root runtime export.

Evidence: `dist/src/storage/errors.d.ts:48`.

```ts
export declare class MultipartError extends StorageError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## QuotaExceededError

Root runtime export.

Evidence: `dist/src/storage/errors.d.ts:39`.

```ts
export declare class QuotaExceededError extends StorageError  {
  constructor(message?: string, details?: unknown);
}
```

## StorageError

Root runtime export.

Evidence: `dist/src/storage/errors.d.ts:17`.

```ts
export declare class StorageError extends SupersoError  {
  constructor(message: string, status?: number, code?: string, details?: unknown);
}
```

## StorageProviderError

Root runtime export.

Evidence: `dist/src/storage/errors.d.ts:35`.

```ts
export declare class StorageProviderError extends StorageError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## UploadError

Root runtime export.

Evidence: `dist/src/storage/errors.d.ts:25`.

```ts
export declare class UploadError extends StorageError  {
  constructor(message?: string, status?: number, details?: unknown);
}
```

## withStorageErrors

Root runtime export.

Evidence: `dist/src/storage/errors.d.ts:61`.

```ts
export declare function withStorageErrors<T>(operation: () => Promise<T>, ErrorClass: StorageErrorConstructor): Promise<T>;
```
