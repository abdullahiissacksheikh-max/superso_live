# ai: client

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## buildChatRequestBody

Root runtime export.

Evidence: `dist/src/ai/client.d.ts:11`.

```ts
export declare function buildChatRequestBody(params: {
    messages: ChatRequestBody['messages'];
    provider?: string;
    model?: string;
    temperature?: number;
    maxTokens?: number;
    stream?: boolean;
    userId?: string;
}): ChatRequestBody;
```

## normalizeChatResponse

Root runtime export.

Evidence: `dist/src/ai/client.d.ts:27`.

```ts
export declare function normalizeChatResponse(body: ChatResponseBody): ChatResponse;
```
