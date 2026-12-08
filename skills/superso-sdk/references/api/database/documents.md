# database: documents

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## DocumentsModule

Root runtime export.

Evidence: `dist/src/database/documents.d.ts:33`.

```ts
export declare class DocumentsModule implements IDocumentsModule  {
  constructor(client: HttpClient);
  create(collection: string, data: Record<string, unknown>, docId?: string): Promise<ApiResponse<DatabaseDocument>>;
  set(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
  update(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
  patch(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
  delete(collection: string, docId: string): Promise<ApiResponse<null>>;
  restore(collection: string, docId: string): Promise<ApiResponse<DatabaseDocument>>;
  get(collection: string, docId: string): Promise<ApiResponse<DatabaseDocument>>;
  exists(collection: string, docId: string): Promise<boolean>;
  list(collection: string, query?: ListDocumentsQuery): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
}
```
