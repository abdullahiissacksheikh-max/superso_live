# payment: customers

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CustomersModule

Root runtime export.

Evidence: `dist/src/payment/customers.d.ts:19`.

```ts
export declare class CustomersModule implements IStripeCustomersModule  {
  constructor(client: HttpClient);
  create(request: CreateCustomerRequest, options?: CallOptions): Promise<Customer>;
  get(customerId: string, options?: CallOptions): Promise<Customer>;
}
```
