# functions: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AcceptedInvocation

Root type-only export.

Evidence: `dist/src/functions/types.d.ts:37`.

```ts
export interface AcceptedInvocation  {
  readonly kind: 'accepted';
  readonly execution: FunctionExecution;
}
```

## CompletedInvocation

Root type-only export.

Evidence: `dist/src/functions/types.d.ts:41`.

```ts
export interface CompletedInvocation<T = FunctionJsonValue>  {
  readonly kind: 'completed';
  readonly execution: FunctionExecution;
  readonly result: FunctionResult<T>;
}
```

## FunctionCallOptions

Root type-only export.

Evidence: `dist/src/functions/types.d.ts:6`.

```ts
export interface FunctionCallOptions extends RequestOptions  {
  idempotencyKey: string;
}
```

## FunctionExecution

Root type-only export.

Evidence: `dist/src/functions/types.d.ts:9`.

```ts
export interface FunctionExecution  {
  readonly id: string;
  readonly project_id: string;
  readonly environment: 'development' | 'production';
  readonly created_at: string;
  readonly function_id: string;
  readonly deployment_id: string;
  readonly state: FunctionExecutionState | (string & {});
  readonly attempt_count: number;
  readonly deadline_at: string;
  readonly cancel_requested: boolean;
  readonly error_code?: string;
  readonly logs_incomplete?: boolean;
}
```

## FunctionExecutionState

Root type-only export.

Evidence: `dist/src/functions/types.d.ts:5`.

```ts
export type FunctionExecutionState = 'queued' | 'leased' | 'running' | 'retry_wait' | 'succeeded' | 'failed' | 'timed_out' | 'canceled' | 'dead_letter';
```

## FunctionJsonValue

Root type-only export.

Evidence: `dist/src/functions/types.d.ts:2`.

```ts
export type FunctionJsonValue = null | boolean | number | string | FunctionJsonValue[] | {
    [key: string]: FunctionJsonValue;
};
```

## FunctionResult

Root type-only export.

Evidence: `dist/src/functions/types.d.ts:24`.

```ts
export type FunctionResult<T = FunctionJsonValue> = {
    readonly execution_id: string;
    readonly expires_at: string;
} & ({
    readonly state: 'succeeded';
    readonly output: T;
} | {
    readonly state: 'failed' | 'timed_out' | 'canceled' | 'dead_letter';
    readonly error: {
        readonly code: string;
        readonly message: string;
    };
});
```

## InvocationOutcome

Root type-only export.

Evidence: `dist/src/functions/types.d.ts:46`.

```ts
export type InvocationOutcome<T = FunctionJsonValue> = AcceptedInvocation | CompletedInvocation<T>;
```
