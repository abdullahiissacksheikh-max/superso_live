# payment: refunds

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## RefundsModule

Root runtime export.

Evidence: `dist/src/payment/refunds.d.ts:21`.

```ts
export declare class RefundsModule implements IStripeRefundsModule  {
  constructor(client: HttpClient);
  create(request: CreateRefundRequest, options?: CallOptions): Promise<Refund>;
}
```
