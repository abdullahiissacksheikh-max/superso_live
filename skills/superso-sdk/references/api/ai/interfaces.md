# ai: interfaces

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## IAIProvidersModule

Root type-only export.

Evidence: `dist/src/ai/interfaces.d.ts:23`.

```ts
export interface IAIProvidersModule  {
  list(): AIProvider[];
  get(provider: string): AIProvider;
  supports(provider: string): boolean;
  exists(provider: string): boolean;
}
```

## IChatModule

Root type-only export.

Evidence: `dist/src/ai/interfaces.d.ts:4`.

```ts
export interface IChatModule  {
  (request: ChatRequest): Promise<ChatResponse>;
  create(request: ChatRequest): Promise<ChatResponse>;
  complete(messages: ChatMessage[] | string, options?: CompleteOptions): Promise<ChatResponse>;
  session(options?: ConversationOptions): IConversationSession;
}
```

## IConversationSession

Root type-only export.

Evidence: `dist/src/ai/interfaces.d.ts:11`.

```ts
export interface IConversationSession  {
  send(content: string, options?: ConversationSendOptions): Promise<string>;
  history(): ChatMessage[];
  clear(): void;
  reset(): void;
}
```

## IModelsModule

Root type-only export.

Evidence: `dist/src/ai/interfaces.d.ts:30`.

```ts
export interface IModelsModule  {
  list(): AIModelNotes[];
  byProvider(provider: string): AIModelNotes;
}
```
