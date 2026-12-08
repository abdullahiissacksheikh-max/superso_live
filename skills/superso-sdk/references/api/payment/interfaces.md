# payment: interfaces

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## IGatewayModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:5`.

```ts
export interface IGatewayModule  {
  get(params?: GatewayQueryParams, options?: CallOptions): Promise<Gateway>;
}
```

## IHPPModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:9`.

```ts
export interface IHPPModule  {
  purchase(request: HPPPurchaseRequest, options?: CallOptions): Promise<HPPPurchase>;
  refund(request: HPPRefundRequest, options?: CallOptions): Promise<HPPRefund>;
}
```

## IPaymentModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:18`.

```ts
export interface IPaymentModule  {
  gateway: IGatewayModule;
  hpp: IHPPModule;
  transactions: IPaymentTransactionsModule;
  stripe: IStripeModule;
  purchase(request: PurchaseRequest, options?: CallOptions): Promise<PaymentResult>;
  reversal(request: ReversalRequest, options?: CallOptions): Promise<PaymentResult>;
  preauthorize(request: PreauthorizeRequest, options?: CallOptions): Promise<PaymentResult>;
  commit(request: CommitRequest, options?: CallOptions): Promise<PaymentResult>;
  cancel(request: CancelRequest, options?: CallOptions): Promise<PaymentResult>;
  status(params: StatusLookupParams, options?: CallOptions): Promise<PaymentResult>;
  transaction(transactionId: string, options?: CallOptions): Promise<Transaction>;
}
```

## IPaymentTransactionsModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:14`.

```ts
export interface IPaymentTransactionsModule  {
  get(transactionId: string, options?: CallOptions): Promise<Transaction>;
}
```

## IStripeCheckoutModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:53`.

```ts
export interface IStripeCheckoutModule  {
  create(request: CreateCheckoutSessionRequest, options?: CallOptions): Promise<CheckoutSession>;
}
```

## IStripeCustomersModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:44`.

```ts
export interface IStripeCustomersModule  {
  create(request: CreateCustomerRequest, options?: CallOptions): Promise<Customer>;
  get(customerId: string, options?: CallOptions): Promise<Customer>;
}
```

## IStripeGatewayModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:33`.

```ts
export interface IStripeGatewayModule  {
  get(options?: CallOptions): Promise<StripeGateway>;
}
```

## IStripeModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:70`.

```ts
export interface IStripeModule  {
  gateway: IStripeGatewayModule;
  paymentIntents: IStripePaymentIntentsModule;
  customers: IStripeCustomersModule;
  setupIntents: IStripeSetupIntentsModule;
  checkout: IStripeCheckoutModule;
  refunds: IStripeRefundsModule;
  polling: IStripePollingModule;
}
```

## IStripePaymentIntentsModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:37`.

```ts
export interface IStripePaymentIntentsModule  {
  create(request: PaymentIntentRequest, options?: CallOptions): Promise<PaymentIntent>;
  get(piId: string, options?: CallOptions): Promise<PaymentIntent>;
  capture(piId: string, request?: CapturePaymentIntentRequest, options?: CallOptions): Promise<PaymentIntent>;
  cancel(piId: string, options?: CallOptions): Promise<PaymentIntent>;
}
```

## IStripePollingModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:61`.

```ts
export interface IStripePollingModule  {
  wait(piId: string, options?: PollingOptions): Promise<PollingResult>;
  status(piId: string): Promise<PaymentIntent>;
  watch(piId: string, onUpdate: (paymentIntent: PaymentIntent) => void, options?: PollingOptions): () => void;
}
```

## IStripeRefundsModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:57`.

```ts
export interface IStripeRefundsModule  {
  create(request: CreateRefundRequest, options?: CallOptions): Promise<Refund>;
}
```

## IStripeSetupIntentsModule

Root type-only export.

Evidence: `dist/src/payment/interfaces.d.ts:49`.

```ts
export interface IStripeSetupIntentsModule  {
  create(request: CreateSetupIntentRequest, options?: CallOptions): Promise<SetupIntent>;
}
```
