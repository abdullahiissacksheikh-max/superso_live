# payment: hpp

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## HPPModule

Root runtime export.

Evidence: `dist/src/payment/hpp.d.ts:20`.

```ts
export declare class HPPModule implements IHPPModule  {
  constructor(client: HttpClient);
  purchase(request: HPPPurchaseRequest, options?: CallOptions): Promise<HPPPurchase>;
  refund(request: HPPRefundRequest, options?: CallOptions): Promise<HPPRefund>;
}
```
