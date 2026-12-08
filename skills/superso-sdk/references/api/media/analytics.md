# media: analytics

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## MediaAnalyticsModule

Root runtime export.

Evidence: `dist/src/media/analytics.d.ts:5`.

```ts
export declare class MediaAnalyticsModule implements IMediaAnalyticsModule  {
  constructor(client: HttpClient);
  overview(): Promise<MediaOverview>;
}
```
