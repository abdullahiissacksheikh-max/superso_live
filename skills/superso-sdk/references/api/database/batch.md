# database: batch

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## BatchBuilder

Root runtime export.

Evidence: `dist/src/database/batch.d.ts:18`.

```ts
export declare class BatchBuilder implements IBatchBuilder  {
  constructor(client: HttpClient);
  create(collection: string, data: Record<string, unknown>, docId?: string): this;
  update(collection: string, docId: string, data: Record<string, unknown>): this;
  patch(collection: string, docId: string, data: Record<string, unknown>): this;
  delete(collection: string, docId: string): this;
  size(): number;
  commit(): Promise<ApiResponse<DatabaseBatchResult>>;
}
```

## bulkUpsert

Root runtime export.

Evidence: `dist/src/database/batch.d.ts:45`.

```ts
export declare function bulkUpsert(client: HttpClient, collection: string, documents: DatabaseBulkUpsertItem[]): Promise<ApiResponse<DatabaseBatchResult>>;
```
