# payment: stripe

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## StripeModule

Root runtime export.

Evidence: `dist/src/payment/stripe.d.ts:62`.

```ts
export declare class StripeModule implements IStripeModule  {
  readonly gateway: StripeGatewayModule;
  readonly paymentIntents: PaymentIntentsModule;
  readonly customers: CustomersModule;
  readonly setupIntents: SetupIntentsModule;
  readonly checkout: CheckoutModule;
  readonly refunds: RefundsModule;
  readonly polling: PollingModule;
  constructor(client: HttpClient, sharedGateway: GatewayModule);
}
```
