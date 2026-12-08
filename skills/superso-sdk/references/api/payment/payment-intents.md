# payment: payment-intents

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PaymentIntentsModule

Root runtime export.

Evidence: `dist/src/payment/payment-intents.d.ts:17`.

```ts
export declare class PaymentIntentsModule implements IStripePaymentIntentsModule  {
  constructor(client: HttpClient);
  create(request: PaymentIntentRequest, options?: CallOptions): Promise<PaymentIntent>;
  get(piId: string, options?: CallOptions): Promise<PaymentIntent>;
  capture(piId: string, request?: CapturePaymentIntentRequest, options?: CallOptions): Promise<PaymentIntent>;
  cancel(piId: string, options?: CallOptions): Promise<PaymentIntent>;
}
```
