import {
  PaymentErrorCodes,
  Superso,
  SupersoError,
  type CallOptions,
  type CapturePaymentIntentRequest,
  type CreateCheckoutSessionRequest,
  type CreateCustomerRequest,
  type CreateRefundRequest,
  type CreateSetupIntentRequest,
  type HPPPurchaseRequest,
  type HPPRefundRequest,
  type OrderReference,
  type PaymentIntent,
  type PaymentIntentRequest,
  type PollingOptions,
  type PreauthorizeRequest,
  type PurchaseRequest,
  type StatusLookupParams,
} from "supersosdk";

// One client for every module: baseUrl is the versioned API base, e.g.
// SUPERSO_BASE_URL=https://api.superso.live/v1. Payment and Stripe paths are
// relative to it (since supersosdk 0.5.3), so no separate payment client is needed.
//
// Security split (0.5.4, extended in 0.6.0): an app (browser/mobile) uses the
// ordinary project key plus the signed-in user's token, sees only that user's
// own transactions and may START payments. Refunds, reversals, commit, cancel
// and Stripe capture/cancel/refund need a trusted server key or a key with the
// `payments:server` scope on your server, or a signed-in user allowed by the
// project's `payments.merchant` policy (otherwise 403 TRUSTED_KEY_REQUIRED,
// thrown as TrustedKeyRequiredError). Never bundle a server key into a client.
// Since 0.6.0 an unversioned baseUrl throws ConfigurationError.
export function createPaymentSdk(baseUrl: string, apiKey: string): Superso {
  return new Superso({ baseUrl, apiKey });
}

// App side (0.5.4): charge the trusted price stored in a write-protected order
// document. The server reads the amount from `order`; the client sends none.
// The order collection's rules must deny end-user writes (else 422 ORDER_NOT_PAYABLE).
export async function payOrderFromApp(
  appSdk: Superso, accountNo: string, order: OrderReference, options?: CallOptions,
) {
  // referenceId de-duplicates the purchase: a retry with the same reference
  // returns the stored result (`idempotentReplay === true`) instead of charging again.
  const result = await appSdk.payment.purchase({ accountNo, order, referenceId: order.docId }, options);
  return { result, replayed: result.idempotentReplay === true };
}

// Trusted server (0.5.4+): `serverSdk` uses a trusted server or `payments:server` key.
// Reuse the same idempotencyKey when retrying one refund after an ambiguous failure.
export function refundOnServer(
  serverSdk: Superso, transactionId: string, amount: number | undefined, idempotencyKey: string,
) {
  return serverSdk.payment.hpp.refund({ transactionId, amount }, { idempotencyKey });
}

// Map payment backend codes (0.5.4) to application actions.
export function describePaymentFailure(error: unknown): string {
  if (!(error instanceof SupersoError)) return "unexpected";
  switch (error.backendCode) {
    case PaymentErrorCodes.TRUSTED_KEY_REQUIRED: return "server-only operation: call it from your trusted server";
    case PaymentErrorCodes.ORDER_NOT_PAYABLE: return "order missing, paid, not yours, or its collection is not write-protected";
    case PaymentErrorCodes.IDEMPOTENCY_KEY_REUSED: return "reference already used for a different payment: use a new reference";
    case PaymentErrorCodes.IN_PROGRESS: return "still processing: retry later with the same reference/key";
    case PaymentErrorCodes.PAYMENT_NOT_RECORDED: return "not recorded and provider not called: safe to retry";
    case PaymentErrorCodes.REFUND_EXCEEDS_ORIGINAL: return "refund larger than what remains";
    case PaymentErrorCodes.RATE_LIMITED: return "too many payment prompts: wait";
    default: return error.backendCode ?? error.code ?? "unknown";
  }
}

export async function discoverGateways(sdk: Superso, options?: CallOptions) {
  const waafipay = await sdk.payment.gateway.get({ gateway: "waafipay" }, options);
  const stripe = await sdk.payment.stripe.gateway.get(options);
  return { waafipay, stripe };
}

export function purchaseFromWallet(sdk: Superso, request: PurchaseRequest, options?: CallOptions) {
  return sdk.payment.purchase(request, options);
}

export function reserveWalletFunds(sdk: Superso, request: PreauthorizeRequest, options?: CallOptions) {
  return sdk.payment.preauthorize(request, options);
}

// Trusted server only (payments:server): commit/cancel, reversal and refunds below.
export function settleWalletHold(
  sdk: Superso, transactionId: string, action: "commit" | "release", options?: CallOptions,
) {
  return action === "commit"
    ? sdk.payment.commit({ transactionId }, options)
    : sdk.payment.cancel({ transactionId }, options);
}

export function reverseWalletPurchase(sdk: Superso, transactionId: string, options?: CallOptions) {
  return sdk.payment.reversal({ transactionId }, options);
}

export async function prepareHostedPayment(sdk: Superso, request: HPPPurchaseRequest, options?: CallOptions) {
  const result = await sdk.payment.hpp.purchase(request, options);
  return { result, redirectUrl: result.hppUrl ?? result.directPaymentLink };
}

export function refundHostedPayment(sdk: Superso, request: HPPRefundRequest, options?: CallOptions) {
  return sdk.payment.hpp.refund(request, options);
}

export async function inspectWalletPayment(
  sdk: Superso, lookup: StatusLookupParams, options?: CallOptions,
) {
  const status = await sdk.payment.status(lookup, options);
  const transaction = status.transactionId === undefined
    ? undefined
    : await sdk.payment.transaction(status.transactionId, options);
  return { status, transaction };
}

export async function prepareStripePayment(
  sdk: Superso, request: PaymentIntentRequest, options?: CallOptions,
) {
  const intent = await sdk.payment.stripe.paymentIntents.create(request, options);
  return {
    intent,
    paymentIntentId: intent.stripePaymentIntentId,
    clientSecret: intent.clientSecret,
  };
}

export function readStripePayment(sdk: Superso, piId: string, options?: CallOptions) {
  return sdk.payment.stripe.paymentIntents.get(piId, options);
}

// Trusted server only (payments:server): capture, cancel and refunds.
export function captureStripePayment(
  sdk: Superso, piId: string, request?: CapturePaymentIntentRequest, options?: CallOptions,
) {
  return sdk.payment.stripe.paymentIntents.capture(piId, request, options);
}

export function cancelStripePayment(sdk: Superso, piId: string, options?: CallOptions) {
  return sdk.payment.stripe.paymentIntents.cancel(piId, options);
}

export async function addStripeCustomer(sdk: Superso, request: CreateCustomerRequest, options?: CallOptions) {
  const stripe = sdk.payment.stripe;
  const customer = await stripe.customers.create(request, options);
  return stripe.customers.get(customer.stripeCustomerId, options);
}

export function prepareCardSetup(sdk: Superso, request: CreateSetupIntentRequest, options?: CallOptions) {
  return sdk.payment.stripe.setupIntents.create(request, options);
}

export function prepareStripeCheckout(sdk: Superso, request: CreateCheckoutSessionRequest, options?: CallOptions) {
  return sdk.payment.stripe.checkout.create(request, options);
}

// Trusted server only. Without options.idempotencyKey the SDK sends a new random
// key per call (two partial refunds are never merged); pass your own key to retry one refund.
export function refundStripePayment(sdk: Superso, request: CreateRefundRequest, options?: CallOptions) {
  return sdk.payment.stripe.refunds.create(request, options);
}

export function checkStripePayment(sdk: Superso, piId: string) {
  return sdk.payment.stripe.polling.status(piId);
}

export async function waitForStripePayment(sdk: Superso, piId: string, options?: PollingOptions) {
  const result = await sdk.payment.stripe.polling.wait(piId, options);
  return { result, paid: result.paymentIntent.status === "succeeded" };
}

export function watchStripePayment(
  sdk: Superso, piId: string, onUpdate: (intent: PaymentIntent) => void, options?: PollingOptions,
): () => void {
  return sdk.payment.stripe.polling.watch(piId, onUpdate, options);
}
