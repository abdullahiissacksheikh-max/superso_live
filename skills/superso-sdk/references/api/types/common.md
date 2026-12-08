# types: common

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ApiError

Root type-only export.

Evidence: `dist/src/types/common.d.ts:13`.

```ts
export interface ApiError  {
  success: false;
  message: string;
  error?: string;
}
```

## ApiResponse

Root type-only export.

Evidence: `dist/src/types/common.d.ts:6`.

```ts
export interface ApiResponse<T = unknown>  {
  success: boolean;
  message: string;
  data: T;
  meta?: Record<string, unknown>;
}
```

## HttpMethod

Root type-only export.

Evidence: `dist/src/types/common.d.ts:30`.

```ts
export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
```

## PaginatedResult

Root type-only export.

Evidence: `dist/src/types/common.d.ts:26`.

```ts
export interface PaginatedResult<T>  {
  items: T[];
  pagination: Pagination;
}
```

## Pagination

Root type-only export.

Evidence: `dist/src/types/common.d.ts:19`.

```ts
export interface Pagination  {
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}
```

## RequestOptions

Root type-only export.

Evidence: `dist/src/types/common.d.ts:32`.

```ts
export interface RequestOptions  {
  headers?: Record<string, string>;
  query?: Record<string, string | number | boolean | undefined>;
  signal?: AbortSignal;
}
```
