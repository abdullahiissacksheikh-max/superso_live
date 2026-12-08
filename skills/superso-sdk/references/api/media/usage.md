# media: usage

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## UsageModule

Root runtime export.

Evidence: `dist/src/media/usage.d.ts:5`.

```ts
export declare class UsageModule implements IUsageModule  {
  constructor(client: HttpClient);
  get(days?: number): Promise<DailyUsageResult>;
}
```
