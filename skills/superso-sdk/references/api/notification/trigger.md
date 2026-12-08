# notification: trigger

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## TriggerModule

Root runtime export.

Evidence: `dist/src/notification/trigger.d.ts:15`.

```ts
export declare class TriggerModule implements ITriggerModule  {
  constructor(client: HttpClient);
  trigger(request: TriggerRequest): Promise<ApiResponse<TriggerResult>>;
}
```
