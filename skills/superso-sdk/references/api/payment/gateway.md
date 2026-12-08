# payment: gateway

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## GatewayModule

Root runtime export.

Evidence: `dist/src/payment/gateway.d.ts:27`.

```ts
export declare class GatewayModule implements IGatewayModule  {
  constructor(client: HttpClient);
  get(params?: GatewayQueryParams, options?: CallOptions): Promise<Gateway>;
}
```
