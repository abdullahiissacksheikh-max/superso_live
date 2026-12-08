# database: errors

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CollectionLimitReachedError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:39`.

```ts
export declare class CollectionLimitReachedError extends DatabaseError  {
  constructor(message?: string, details?: unknown);
}
```

## CollectionNotFoundError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:19`.

```ts
export declare class CollectionNotFoundError extends DatabaseError  {
  constructor(message?: string, details?: unknown);
}
```

## DatabaseError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:14`.

```ts
export declare class DatabaseError extends SupersoError  {
  readonly errorCode?: string;
  constructor(message: string, errorCode?: string, status?: number, details?: unknown);
}
```

## DocumentNotFoundError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:23`.

```ts
export declare class DocumentNotFoundError extends DatabaseError  {
  constructor(message?: string, details?: unknown);
}
```

## IndexRequiredError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:50`.

```ts
export declare class IndexRequiredError extends DatabaseError  {
  constructor(message?: string, details?: unknown);
}
```

## mapDatabaseError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:62`.

```ts
export declare function mapDatabaseError(err: unknown): SupersoError;
```

## PermissionDeniedError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:27`.

```ts
export declare class PermissionDeniedError extends DatabaseError  {
  constructor(message?: string, details?: unknown);
}
```

## QueryPatternInvalidError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:35`.

```ts
export declare class QueryPatternInvalidError extends DatabaseError  {
  constructor(message?: string, details?: unknown);
}
```

## ReservedFieldConflictError

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:31`.

```ts
export declare class ReservedFieldConflictError extends DatabaseError  {
  constructor(message?: string, details?: unknown);
}
```

## withDatabaseErrors

Root runtime export.

Evidence: `dist/src/database/errors.d.ts:64`.

```ts
export declare function withDatabaseErrors<T>(operation: () => Promise<T>): Promise<T>;
```
