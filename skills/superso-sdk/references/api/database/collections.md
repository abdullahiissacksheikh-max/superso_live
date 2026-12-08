# database: collections

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CollectionsModule

Root runtime export.

Evidence: `dist/src/database/collections.d.ts:13`.

```ts
export declare class CollectionsModule implements ICollectionsModule  {
  constructor(client: HttpClient);
  list(parentPath?: string): Promise<ApiResponse<DatabaseCollection[]>>;
  create(body: CreateCollectionRequest): Promise<ApiResponse<DatabaseCollection>>;
  get(path: string): Promise<ApiResponse<DatabaseCollection>>;
  rename(path: string, newName: string): Promise<ApiResponse<DatabaseCollection>>;
  delete(path: string): Promise<ApiResponse<null>>;
}
```
