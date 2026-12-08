# notification: analytics

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AnalyticsModule

Root runtime export.

Evidence: `dist/src/notification/analytics.d.ts:13`.

```ts
export declare class AnalyticsModule implements IAnalyticsModule  {
  constructor(client: HttpClient);
  get(params?: AnalyticsParams): Promise<ApiResponse<Analytics>>;
}
```
