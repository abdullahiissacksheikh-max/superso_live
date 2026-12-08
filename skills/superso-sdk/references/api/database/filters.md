# database: filters

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## OrderBy

Root type-only export.

Evidence: `dist/src/database/filters.d.ts:41`.

```ts
export interface OrderBy  {
  field: string;
  direction: OrderByDirection;
}
```

## OrderByDirection

Root type-only export.

Evidence: `dist/src/database/filters.d.ts:40`.

```ts
export type OrderByDirection = 'asc' | 'desc';
```

## WHERE_OPERATORS

Root runtime export.

Evidence: `dist/src/database/filters.d.ts:27`.

```ts
const WHERE_OPERATORS: readonly ["==", "!=", "<", "<=", ">", ">=", "in", "not_in", "between", "contains", "starts_with", "ends_with", "array_contains", "array_contains_any", "exists", "not_exists", "is_null", "is_not_null", "matches_regex", "text_search", "has_key", "has_value", "json_path"]
```

## WhereFilter

Root type-only export.

Evidence: `dist/src/database/filters.d.ts:34`.

```ts
export interface WhereFilter  {
  field: string;
  op: WhereOperator;
  value?: unknown;
  value2?: unknown;
}
```

## WhereOperator

Root type-only export.

Evidence: `dist/src/database/filters.d.ts:28`.

```ts
export type WhereOperator = (typeof WHERE_OPERATORS)[number];
```
