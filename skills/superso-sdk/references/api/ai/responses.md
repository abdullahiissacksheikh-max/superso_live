# ai: responses

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ChatResponseBody

Root type-only export.

Evidence: `dist/src/ai/responses.d.ts:12`.

```ts
export interface ChatResponseBody  {
  provider: string;
  model: string;
  message: ChatMessage;
  tokens_in: number;
  tokens_out: number;
  total_tokens: number;
  latency_ms: number;
}
```
