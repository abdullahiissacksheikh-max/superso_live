# storage: client

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## toStorageQuery

Root runtime export.

Evidence: `dist/src/storage/client.d.ts:9`.

```ts
export declare function toStorageQuery<T extends object>(params?: T): Record<string, string | number | boolean> | undefined;
```
