# ai: ai

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AIModule

Root runtime export.

Evidence: `dist/src/ai/ai.d.ts:59`.

```ts
export declare class AIModule implements SdkModule  {
  readonly client: HttpClient;
  readonly chat: IChatModule;
  readonly providers: AIProvidersModule;
  readonly models: ModelsModule;
  constructor(client: HttpClient);
}
```
