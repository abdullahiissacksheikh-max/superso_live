# payment: stripe-gateway

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## StripeGatewayModule

Root runtime export.

Evidence: `dist/src/payment/stripe-gateway.d.ts:18`.

```ts
export declare class StripeGatewayModule implements IStripeGatewayModule  {
  constructor(gatewayModule: GatewayModule);
  get(options?: CallOptions): Promise<StripeGateway>;
}
```
