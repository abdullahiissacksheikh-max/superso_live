# payment: checkout

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CheckoutModule

Root runtime export.

Evidence: `dist/src/payment/checkout.d.ts:27`.

```ts
export declare class CheckoutModule implements IStripeCheckoutModule  {
  constructor(client: HttpClient);
  create(request: CreateCheckoutSessionRequest, options?: CallOptions): Promise<CheckoutSession>;
}
```
