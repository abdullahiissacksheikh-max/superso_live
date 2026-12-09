# notification: client

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## toNotificationQuery

Root runtime export.

Evidence: `dist/src/notification/client.d.ts:16`.

```ts
export declare function toNotificationQuery<T extends object>(params?: T): Record<string, string | number | boolean> | undefined;
```

## withOptionalUserId

Root runtime export.

Evidence: `dist/src/notification/client.d.ts:22`.

```ts
export declare function withOptionalUserId<T extends {
    user_id?: string;
}>(body: T): T;
```
