# ai: models

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ModelsModule

Root runtime export.

Evidence: `dist/src/ai/models.d.ts:24`.

```ts
export declare class ModelsModule implements IModelsModule  {
  constructor(providers: AIProvidersModule);
  list(): AIModelNotes[];
  byProvider(provider: string): AIModelNotes;
}
```
