# realtime: errors

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ConnectionError

Root runtime export.

Evidence: `dist/src/realtime/errors.d.ts:22`.

```ts
export declare class ConnectionError extends RealtimeError  {
  constructor(message?: string, errorCode?: string, details?: unknown);
}
```

## mapRealtimeErrorFrame

Root runtime export.

Evidence: `dist/src/realtime/errors.d.ts:41`.

```ts
export declare function mapRealtimeErrorFrame(frame: ErrorFrame): SupersoError;
```

## mapRealtimeRestError

Root runtime export.

Evidence: `dist/src/realtime/errors.d.ts:49`.

```ts
export declare function mapRealtimeRestError(err: unknown): SupersoError;
```

## ProtocolError

Root runtime export.

Evidence: `dist/src/realtime/errors.d.ts:34`.

```ts
export declare class ProtocolError extends RealtimeError  {
  constructor(message?: string, errorCode?: string, details?: unknown);
}
```

## RealtimeError

Root runtime export.

Evidence: `dist/src/realtime/errors.d.ts:17`.

```ts
export declare class RealtimeError extends SupersoError  {
  readonly errorCode?: string;
  constructor(message: string, errorCode?: string, status?: number, details?: unknown);
}
```

## SubscriptionError

Root runtime export.

Evidence: `dist/src/realtime/errors.d.ts:26`.

```ts
export declare class SubscriptionError extends RealtimeError  {
  constructor(message?: string, errorCode?: string, details?: unknown);
}
```

## TimeoutError

Root runtime export.

Evidence: `dist/src/realtime/errors.d.ts:30`.

```ts
export declare class TimeoutError extends RealtimeError  {
  constructor(message?: string, details?: unknown);
}
```

## withRealtimeRestErrors

Root runtime export.

Evidence: `dist/src/realtime/errors.d.ts:51`.

```ts
export declare function withRealtimeRestErrors<T>(operation: () => Promise<T>): Promise<T>;
```
