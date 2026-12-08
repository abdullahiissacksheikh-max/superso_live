# payment: commit

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## commit

Root runtime export.

Evidence: `dist/src/payment/commit.d.ts:10`.

```ts
export declare function commit(client: HttpClient, request: CommitRequest, options?: CallOptions): Promise<PaymentResult>;
```
