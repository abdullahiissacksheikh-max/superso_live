# ai: requests

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ChatRequest

Root type-only export.

Evidence: `dist/src/ai/requests.d.ts:27`.

```ts
export interface ChatRequest  {
  messages: ChatMessage[];
  provider?: string;
  model?: string;
  temperature?: number;
  maxTokens?: number;
  stream?: boolean;
  userId?: string;
}
```

## ChatRequestBody

Root type-only export.

Evidence: `dist/src/ai/requests.d.ts:10`.

```ts
export interface ChatRequestBody  {
  messages: ChatMessage[];
  provider?: string;
  model?: string;
  temperature?: number;
  max_tokens?: number;
  stream?: boolean;
  user_id?: string;
}
```

## CompleteOptions

Root type-only export.

Evidence: `dist/src/ai/requests.d.ts:37`.

```ts
export interface CompleteOptions  {
  provider?: string;
  model?: string;
  temperature?: number;
  maxTokens?: number;
  userId?: string;
}
```
