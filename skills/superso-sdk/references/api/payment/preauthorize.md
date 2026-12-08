# payment: preauthorize

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## preauthorize

Root runtime export.

Evidence: `dist/src/payment/preauthorize.d.ts:11`.

```ts
export declare function preauthorize(client: HttpClient, request: PreauthorizeRequest, options?: CallOptions): Promise<PaymentResult>;
```
