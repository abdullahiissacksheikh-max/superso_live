# payment: transactions

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PaymentTransactionsModule

Root runtime export.

Evidence: `dist/src/payment/transactions.d.ts:23`.

```ts
export declare class PaymentTransactionsModule implements IPaymentTransactionsModule  {
  constructor(client: HttpClient);
  get(transactionId: string, options?: CallOptions): Promise<Transaction>;
}
```
