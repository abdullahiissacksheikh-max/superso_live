# ai: providers

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AIProvidersModule

Root runtime export.

Evidence: `dist/src/ai/providers.d.ts:3`.

```ts
export declare class AIProvidersModule implements IAIProvidersModule  {
  list(): AIProvider[];
  get(provider: string): AIProvider;
  supports(provider: string): boolean;
  exists(provider: string): boolean;
}
```
