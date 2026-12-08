# payment: payment

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PaymentModule

Root runtime export.

Evidence: `dist/src/payment/payment.d.ts:68`.

```ts
export declare class PaymentModule implements IPaymentModule, SdkModule  {
  readonly client: HttpClient;
  readonly gateway: GatewayModule;
  readonly hpp: HPPModule;
  readonly transactions: PaymentTransactionsModule;
  readonly stripe: StripeModule;
  constructor(client: HttpClient);
  purchase(request: PurchaseRequest, options?: CallOptions): Promise<PaymentResult>;
  reversal(request: ReversalRequest, options?: CallOptions): Promise<PaymentResult>;
  preauthorize(request: PreauthorizeRequest, options?: CallOptions): Promise<PaymentResult>;
  commit(request: CommitRequest, options?: CallOptions): Promise<PaymentResult>;
  cancel(request: CancelRequest, options?: CallOptions): Promise<PaymentResult>;
  status(params: StatusLookupParams, options?: CallOptions): Promise<PaymentResult>;
  transaction(transactionId: string, options?: CallOptions): Promise<Transaction>;
}
```
