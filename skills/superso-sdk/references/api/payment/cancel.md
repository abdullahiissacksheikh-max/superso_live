# payment: cancel

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## cancel

Root runtime export.

Evidence: `dist/src/payment/cancel.d.ts:10`.

```ts
export declare function cancel(client: HttpClient, request: CancelRequest, options?: CallOptions): Promise<PaymentResult>;
```
