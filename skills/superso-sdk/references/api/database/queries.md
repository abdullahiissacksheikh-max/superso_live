# database: queries

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## executeCount

Root runtime export.

Evidence: `dist/src/database/queries.d.ts:28`.

```ts
export declare function executeCount(client: HttpClient, query: Omit<DatabaseQuery, 'count'>): Promise<ApiResponse<DatabaseCountResult>>;
```

## executeExists

Root runtime export.

Evidence: `dist/src/database/queries.d.ts:38`.

```ts
export declare function executeExists(client: HttpClient, query: Omit<DatabaseQuery, 'count'>): Promise<ApiResponse<DatabaseExistsResult>>;
```

## executeQuery

Root runtime export.

Evidence: `dist/src/database/queries.d.ts:12`.

```ts
export declare function executeQuery(client: HttpClient, query: DatabaseQuery): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
```

## QueryBuilder

Root runtime export.

Evidence: `dist/src/database/queries.d.ts:55`.

```ts
export declare class QueryBuilder implements IQueryBuilder  {
  constructor(client: HttpClient, collection: string);
  where(field: string, op: WhereOperator, value?: unknown, value2?: unknown): this;
  orderBy(field: string, direction?: OrderByDirection): this;
  limit(n: number): this;
  offset(n: number): this;
  select(fields: string[]): this;
  startAfter(docId: string): this;
  startAt(docId: string): this;
  distinct(field: string): this;
  explain(): this;
  toQuery(): DatabaseQuery;
  get(): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
  count(): Promise<ApiResponse<DatabaseCountResult>>;
  exists(): Promise<ApiResponse<DatabaseExistsResult>>;
}
```
