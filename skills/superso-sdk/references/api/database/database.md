# database: database

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## DatabaseModule

Root runtime export.

Evidence: `dist/src/database/database.d.ts:41`.

```ts
export declare class DatabaseModule implements SdkModule  {
  readonly client: HttpClient;
  readonly collections: CollectionsModule;
  readonly documents: DocumentsModule;
  constructor(client: HttpClient);
  collection(collection: string): QueryBuilder;
  query(request: DatabaseQuery): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
  batch(): BatchBuilder;
  count(collection: string, where?: WhereFilter[]): Promise<ApiResponse<DatabaseCountResult>>;
  exists(collection: string, where?: WhereFilter[]): Promise<ApiResponse<DatabaseExistsResult>>;
  bulkUpsert(collection: string, documents: DatabaseBulkUpsertItem[]): Promise<ApiResponse<DatabaseBatchResult>>;
}
```
