# notification: providers

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ProvidersModule

Root runtime export.

Evidence: `dist/src/notification/providers.d.ts:11`.

```ts
export declare class ProvidersModule implements IProvidersModule  {
  constructor(client: HttpClient);
  list(): Promise<ApiResponse<ProviderConfigMap>>;
  status(): Promise<ApiResponse<ProviderStatusMap>>;
}
```
