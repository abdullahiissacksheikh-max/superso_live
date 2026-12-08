# database: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CreateCollectionRequest

Root type-only export.

Evidence: `dist/src/database/types.d.ts:23`.

```ts
export interface CreateCollectionRequest  {
  path: string;
  name?: string;
  parent_path?: string;
}
```

## CreateDocumentRequest

Root type-only export.

Evidence: `dist/src/database/types.d.ts:67`.

```ts
export interface CreateDocumentRequest  {
  doc_id?: string;
  data: Record<string, unknown>;
}
```

## DatabaseBatchOperation

Root type-only export.

Evidence: `dist/src/database/types.d.ts:81`.

```ts
export interface DatabaseBatchOperation  {
  operation: DatabaseBatchOperationType;
  collection: string;
  doc_id?: string;
  data?: Record<string, unknown>;
}
```

## DatabaseBatchOperationType

Root type-only export.

Evidence: `dist/src/database/types.d.ts:80`.

```ts
export type DatabaseBatchOperationType = 'create' | 'update' | 'patch' | 'delete';
```

## DatabaseBatchRequest

Root type-only export.

Evidence: `dist/src/database/types.d.ts:87`.

```ts
export interface DatabaseBatchRequest  {
  operations: DatabaseBatchOperation[];
}
```

## DatabaseBatchResult

Root type-only export.

Evidence: `dist/src/database/types.d.ts:90`.

```ts
export interface DatabaseBatchResult  {
  succeeded: number;
  failed: number;
  errors: string[];
}
```

## DatabaseBulkUpsertItem

Root type-only export.

Evidence: `dist/src/database/types.d.ts:96`.

```ts
export interface DatabaseBulkUpsertItem  {
  doc_id?: string;
  data: Record<string, unknown>;
}
```

## DatabaseCollection

Root type-only export.

Evidence: `dist/src/database/types.d.ts:12`.

```ts
export interface DatabaseCollection  {
  id: string;
  path: string;
  name: string;
  parent_path?: string | null;
  document_count: number;
  size_bytes: number;
  created_at: string;
  updated_at: string;
}
```

## DatabaseCountResult

Root type-only export.

Evidence: `dist/src/database/types.d.ts:169`.

```ts
export interface DatabaseCountResult  {
  count: number;
  total: number;
  collection: string;
  execution_ms: number;
}
```

## DatabaseCursor

Root type-only export.

Evidence: `dist/src/database/types.d.ts:187`.

```ts
export type DatabaseCursor = string;
```

## DatabaseDocument

Root type-only export.

Evidence: `dist/src/database/types.d.ts:54`.

```ts
export interface DatabaseDocument<T = Record<string, unknown>>  {
  id: string;
  doc_id: string;
  collection: string;
  path: string;
  data: T;
  version: number;
  size_bytes: number;
  created_by?: string | null;
  updated_by?: string | null;
  created_at: string;
  updated_at: string;
}
```

## DatabaseErrorResponse

Root type-only export.

Evidence: `dist/src/database/types.d.ts:213`.

```ts
export interface DatabaseErrorResponse  {
  success: false;
  error: {
        code: string;
        message: string;
    };
}
```

## DatabaseExistsResult

Root type-only export.

Evidence: `dist/src/database/types.d.ts:182`.

```ts
export interface DatabaseExistsResult  {
  exists: boolean;
  collection: string;
  execution_ms?: number;
}
```

## DatabaseIncrement

Root type-only export.

Evidence: `dist/src/database/types.d.ts:207`.

```ts
export interface DatabaseIncrement  {
  __increment__: number;
}
```

## DatabasePage

Root type-only export.

Evidence: `dist/src/database/types.d.ts:193`.

```ts
export interface DatabasePage<T>  {
  items: T[];
  total: number;
  hasMore: boolean;
  nextCursor: DatabaseCursor | null;
  explain?: DatabaseQueryExplain;
}
```

## DatabasePagination

Root type-only export.

Evidence: `dist/src/database/types.d.ts:188`.

```ts
export interface DatabasePagination  {
  limit?: number;
  offset?: number;
}
```

## DatabaseQuery

Root type-only export.

Evidence: `dist/src/database/types.d.ts:101`.

```ts
export interface DatabaseQuery  {
  collection: string;
  where?: WhereFilter[];
  order_by?: OrderBy[];
  limit?: number;
  offset?: number;
  select?: string[];
  start_after?: string;
  start_at?: string;
  count?: boolean;
  distinct?: string;
  explain?: boolean;
}
```

## DatabaseQueryExplain

Root type-only export.

Evidence: `dist/src/database/types.d.ts:141`.

```ts
export interface DatabaseQueryExplain  {
  scan_type: string;
  index_used?: string | null;
  estimated_cost: number;
  documents_scanned: number;
  documents_returned: number;
  planning_ms: number;
  execution_ms: number;
  raw_plan: string;
  recommended_index?: string | null;
  warnings?: string[];
}
```

## DatabaseQueryResult

Root type-only export.

Evidence: `dist/src/database/types.d.ts:122`.

```ts
export interface DatabaseQueryResult<T = Record<string, unknown>>  {
  documents: DatabaseDocument<T>[];
  total: number;
  has_more: boolean;
  next_cursor: string | null;
  execution_ms?: number;
  index_used?: string | null;
  count?: number;
  explain?: DatabaseQueryExplain;
}
```

## DatabaseServerTimestamp

Root type-only export.

Evidence: `dist/src/database/types.d.ts:205`.

```ts
export type DatabaseServerTimestamp = typeof SERVER_TIMESTAMP;
```

## DatabaseSuccessResponse

Root type-only export.

Evidence: `dist/src/database/types.d.ts:211`.

```ts
export type DatabaseSuccessResponse<T> = ApiResponse<T>;
```

## ListCollectionsQuery

Root type-only export.

Evidence: `dist/src/database/types.d.ts:28`.

```ts
export interface ListCollectionsQuery  {
  parent_path?: string;
}
```

## ListDocumentsQuery

Root type-only export.

Evidence: `dist/src/database/types.d.ts:74`.

```ts
export interface ListDocumentsQuery  {
  limit?: number;
  offset?: number;
}
```

## MAX_BATCH_OPERATIONS

Root runtime export.

Evidence: `dist/src/database/types.d.ts:79`.

```ts
const MAX_BATCH_OPERATIONS = 500
```

## SERVER_TIMESTAMP

Root runtime export.

Evidence: `dist/src/database/types.d.ts:204`.

```ts
const SERVER_TIMESTAMP: "__server_timestamp__"
```

## WriteDocumentRequest

Root type-only export.

Evidence: `dist/src/database/types.d.ts:71`.

```ts
export interface WriteDocumentRequest  {
  data: Record<string, unknown>;
}
```
