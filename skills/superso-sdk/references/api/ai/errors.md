# ai: errors

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AIError

Root runtime export.

Evidence: `dist/src/ai/errors.d.ts:11`.

```ts
export declare class AIError extends SupersoError  {
  constructor(options: SupersoErrorOptions);
}
```

## AIProviderError

Root runtime export.

Evidence: `dist/src/ai/errors.d.ts:25`.

```ts
export declare class AIProviderError extends AIError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## AITimeoutError

Root runtime export.

Evidence: `dist/src/ai/errors.d.ts:41`.

```ts
export declare class AITimeoutError extends GatewayError  {
  constructor(message?: string, details?: unknown);
}
```

## ChatError

Root runtime export.

Evidence: `dist/src/ai/errors.d.ts:15`.

```ts
export declare class ChatError extends AIError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## GatewayError

Root runtime export.

Evidence: `dist/src/ai/errors.d.ts:37`.

```ts
export declare class GatewayError extends AIError  {
  constructor(message: string, details?: unknown);
}
```

## LimitExceededError

Root runtime export.

Evidence: `dist/src/ai/errors.d.ts:33`.

```ts
export declare class LimitExceededError extends AIError  {
  constructor(message?: string, details?: unknown);
}
```

## ModelError

Root runtime export.

Evidence: `dist/src/ai/errors.d.ts:29`.

```ts
export declare class ModelError extends AIError  {
  constructor(message: string, details?: unknown);
}
```

## withAIErrors

Root runtime export.

Evidence: `dist/src/ai/errors.d.ts:55`.

```ts
export declare function withAIErrors<T>(fn: () => Promise<T>): Promise<T>;
```
