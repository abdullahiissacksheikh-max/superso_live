# ai: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AIModelNotes

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:87`.

```ts
export interface AIModelNotes  {
  provider: AIProviderName;
  notes: string;
}
```

## AIProvider

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:74`.

```ts
export interface AIProvider  {
  name: string;
  value: AIProviderName;
  notes: string;
}
```

## ChatMessage

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:10`.

```ts
export interface ChatMessage  {
  role: MessageRole;
  content: string;
}
```

## ChatResponse

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:53`.

```ts
export interface ChatResponse  {
  provider: string;
  model: string;
  message: ChatMessage;
  tokens_in: number;
  tokens_out: number;
  total_tokens: number;
  latency_ms: number;
  choices: Choice[];
  usage: TokenUsage;
}
```

## Choice

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:26`.

```ts
export interface Choice  {
  index: number;
  message: ChatMessage;
  finish_reason?: string;
}
```

## Completion

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:65`.

```ts
export type Completion = ChatResponse;
```

## ConversationOptions

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:92`.

```ts
export interface ConversationOptions  {
  systemPrompt?: string;
  provider?: AIProviderName | string;
  model?: string;
}
```

## ConversationSendOptions

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:101`.

```ts
export interface ConversationSendOptions  {
  provider?: AIProviderName | string;
  model?: string;
  temperature?: number;
  maxTokens?: number;
}
```

## TokenUsage

Root type-only export.

Evidence: `dist/src/ai/types.d.ts:38`.

```ts
export interface TokenUsage  {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
}
```
