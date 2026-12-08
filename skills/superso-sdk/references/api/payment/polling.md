# payment: polling

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PollingModule

Root runtime export.

Evidence: `dist/src/payment/polling.d.ts:20`.

```ts
export declare class PollingModule implements IStripePollingModule  {
  constructor(paymentIntents: IStripePaymentIntentsModule);
  wait(piId: string, options?: PollingOptions): Promise<PollingResult>;
  status(piId: string): Promise<PaymentIntent>;
  watch(piId: string, onUpdate: (paymentIntent: PaymentIntent) => void, options?: PollingOptions): () => void;
}
```
