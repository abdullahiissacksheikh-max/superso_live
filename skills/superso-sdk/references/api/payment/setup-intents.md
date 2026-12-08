# payment: setup-intents

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SetupIntentsModule

Root runtime export.

Evidence: `dist/src/payment/setup-intents.d.ts:18`.

```ts
export declare class SetupIntentsModule implements IStripeSetupIntentsModule  {
  constructor(client: HttpClient);
  create(request: CreateSetupIntentRequest, options?: CallOptions): Promise<SetupIntent>;
}
```
