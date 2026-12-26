# storage: responses

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ListFilesResult

Root type-only export.

Evidence: `dist/src/storage/responses.d.ts:11`.

```ts
export interface ListFilesResult  {
  files: StorageFile[];
  total: number;
  limit: number;
  offset: number;
}
```

## StorageActionResult

Root type-only export.

Evidence: `dist/src/storage/responses.d.ts:23`.

```ts
export interface StorageActionResult  {
  deleted?: boolean;
  success?: boolean;
  message?: string;
}
```
