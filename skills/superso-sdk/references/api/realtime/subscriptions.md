# realtime: subscriptions

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SubscriptionRegistry

Root runtime export.

Evidence: `dist/src/realtime/subscriptions.d.ts:9`.

```ts
export declare class SubscriptionRegistry  {
  add(channel: string): void;
  remove(channel: string): void;
  has(channel: string): boolean;
  list(): string[];
  clear(): void;
}
```
