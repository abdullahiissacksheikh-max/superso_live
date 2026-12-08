# database: pagination

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## RawDocumentListResult

Root type-only export.

Evidence: `dist/src/database/pagination.d.ts:9`.

```ts
export interface RawDocumentListResult<T = Record<string, unknown>>  {
  documents: DatabaseDocument<T>[];
  total: number;
  has_more: boolean;
  next_cursor?: string | null;
}
```

## toPage

Root runtime export.

Evidence: `dist/src/database/pagination.d.ts:15`.

```ts
export declare function toPage<T = Record<string, unknown>>(raw: RawDocumentListResult<T> | DatabaseQueryResult<T>): DatabasePage<DatabaseDocument<T>>;
```
