# database: interfaces

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## IBatchBuilder

Root type-only export.

Evidence: `dist/src/database/interfaces.d.ts:49`.

```ts
export interface IBatchBuilder  {
  create(collection: string, data: Record<string, unknown>, docId?: string): IBatchBuilder;
  update(collection: string, docId: string, data: Record<string, unknown>): IBatchBuilder;
  patch(collection: string, docId: string, data: Record<string, unknown>): IBatchBuilder;
  delete(collection: string, docId: string): IBatchBuilder;
  commit(): Promise<ApiResponse<DatabaseBatchResult>>;
}
```

## ICollectionsModule

Root type-only export.

Evidence: `dist/src/database/interfaces.d.ts:9`.

```ts
export interface ICollectionsModule  {
  list(parentPath?: string): Promise<ApiResponse<DatabaseCollection[]>>;
  create(body: CreateCollectionRequest): Promise<ApiResponse<DatabaseCollection>>;
  get(path: string): Promise<ApiResponse<DatabaseCollection>>;
  rename(path: string, newName: string): Promise<ApiResponse<DatabaseCollection>>;
  delete(path: string): Promise<ApiResponse<null>>;
}
```

## IDocumentsModule

Root type-only export.

Evidence: `dist/src/database/interfaces.d.ts:18`.

```ts
export interface IDocumentsModule  {
  create(collection: string, data: Record<string, unknown>, docId?: string): Promise<ApiResponse<DatabaseDocument>>;
  set(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
  update(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
  patch(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
  delete(collection: string, docId: string): Promise<ApiResponse<null>>;
  get(collection: string, docId: string): Promise<ApiResponse<DatabaseDocument>>;
  exists(collection: string, docId: string): Promise<boolean>;
  list(collection: string, query?: ListDocumentsQuery): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
  restore(collection: string, docId: string): Promise<ApiResponse<DatabaseDocument>>;
}
```

## IQueryBuilder

Root type-only export.

Evidence: `dist/src/database/interfaces.d.ts:31`.

```ts
export interface IQueryBuilder  {
  where(field: string, op: string, value?: unknown, value2?: unknown): IQueryBuilder;
  orderBy(field: string, direction?: 'asc' | 'desc'): IQueryBuilder;
  limit(n: number): IQueryBuilder;
  offset(n: number): IQueryBuilder;
  select(fields: string[]): IQueryBuilder;
  startAfter(docId: string): IQueryBuilder;
  startAt(docId: string): IQueryBuilder;
  distinct(field: string): IQueryBuilder;
  explain(): IQueryBuilder;
  get(): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
  count(): Promise<ApiResponse<DatabaseCountResult>>;
  exists(): Promise<ApiResponse<DatabaseExistsResult>>;
  toQuery(): DatabaseQuery;
}
```
