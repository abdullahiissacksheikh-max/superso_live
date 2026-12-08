import assert from "node:assert/strict";
import { CaptureError, ConfigurationError, PaymentErrorCodes, PaymentGatewayError, PollingError, PurchaseError, Superso, SupersoError, TrustedKeyRequiredError, ValidationError, isAuthorizationPolicyError } from "supersosdk";
import {
  createPaymentSdk, discoverGateways, purchaseFromWallet, reserveWalletFunds,
  settleWalletHold, reverseWalletPurchase, prepareHostedPayment, refundHostedPayment,
  inspectWalletPayment, prepareStripePayment, readStripePayment, captureStripePayment,
  cancelStripePayment, addStripeCustomer, prepareCardSetup, prepareStripeCheckout,
  refundStripePayment, checkStripePayment, waitForStripePayment, watchStripePayment,
  payOrderFromApp, refundOnServer, describePaymentFailure,
} from "../examples/payments.ts";

// Since supersosdk 0.5.3: one client with the versioned base; payment paths are relative to it.
const origin = "https://superso.example.invalid";
const base = origin + "/v1";
const sdk = createPaymentSdk(base, "fixture-project-key");
sdk.setAccessToken("fixture-token");
const signal = new AbortController().signal;
const options = { signal };
const waafi = { gateway: "waafipay", environment: "sandbox", active: true };
const stripe = { gateway: "stripe", environment: "sandbox", active: true, publishableKey: "fixture-publishable" };
const walletResult = { status: "approved", transaction_id: "wallet/one", reference_id: "order&one", phone: "test-wallet", provider_response_code: "fixture-code" };
const wallet = { accountNo: "test-wallet", amount: 2, referenceId: "order&one" };
const walletWire = { account_no: "test-wallet", amount: 2, reference_id: "order&one" };
const piWire = { id: "superso-row", stripe_pi_id: "pi_one/two", client_secret: "fixture-secret", amount_minor: 500, currency: "usd", status: "requires_payment_method", order_id: "order-1", capture_method: "manual" };
const pi = "/stripe/payment-intents/pi_one%2Ftwo";
const paid = { ...piWire, status: "succeeded" };
const setup = { stripe_si_id: "seti_1", client_secret: "fixture-setup-secret" };
const checkout = { stripe_cs_id: "cs_1", url: "https://checkout.example.invalid/session", mode: "subscription", amount_total: 2000 };
const refund = { stripe_refund_id: "re_1", stripe_pi_id: piWire.stripe_pi_id, amount_minor: 100 };
const customer = { id: "local-customer", stripe_customer_id: "cus_one/two", internal_user_id: "user-1" };
const expected = [
  ["GET", "/payment/gateway?gateway=waafipay", undefined, waafi],
  ["GET", "/payment/gateway?gateway=stripe", undefined, stripe],
  ["POST", "/payment/purchase", { ...walletWire, invoice_id: "invoice-1" }, walletResult],
  ["POST", "/payment/preauthorize", walletWire, walletResult],
  ["POST", "/payment/commit", { transaction_id: walletResult.transaction_id }, walletResult],
  ["POST", "/payment/cancel", { transaction_id: "wallet/two" }, walletResult],
  ["POST", "/payment/reversal", { transaction_id: walletResult.transaction_id }, walletResult],
  ["POST", "/payment/hpp/purchase", { ...walletWire, success_callback_url: "https://app.example.invalid/success", failure_callback_url: "https://app.example.invalid/failure" }, { ...walletResult, hpp_url: "https://hpp.example.invalid/payment" }],
  ["POST", "/payment/refund", { reference_id: wallet.referenceId, amount: 1 }, walletResult],
  ["GET", "/payment/status?reference_id=order%26one", undefined, walletResult],
  ["GET", "/payment/transaction/wallet%2Fone", undefined, { transaction_id: walletResult.transaction_id, project_id: "project-1", raw_response: { fixture: true } }],
  ["POST", "/stripe/payment-intents", { amount_minor: 500, order_id: "order-1", capture_method: "manual" }, piWire],
  ["GET", pi, undefined, piWire],
  ["POST", pi + "/capture", { amount_to_capture: 400 }, paid],
  ["POST", pi + "/cancel", undefined, { ...piWire, status: "canceled" }],
  ["POST", "/stripe/customers", { email: "customer@example.invalid", internal_user_id: "user-1" }, customer],
  ["GET", "/stripe/customers/cus_one%2Ftwo", undefined, customer],
  ["POST", "/stripe/setup-intents", { stripe_customer_id: customer.stripe_customer_id, usage: "on_session" }, setup],
  ["POST", "/stripe/checkout-sessions", { mode: "subscription", line_items: [{ price_id: "price_1", quantity: 2 }], success_url: "https://app.example.invalid/success", cancel_url: "https://app.example.invalid/cancel", customer_id: customer.stripe_customer_id }, checkout],
  ["POST", "/stripe/refund", { stripe_payment_intent_id: piWire.stripe_pi_id, order_id: "order-1", amount_minor: 100 }, refund, 200, "auto"],
  ["GET", pi, undefined, piWire],
  ["GET", pi, undefined, piWire],
  ["GET", pi, undefined, paid],
  ["GET", pi, undefined, { ...piWire, status: "canceled" }],
  ["GET", pi, undefined, { ...piWire, status: "processing" }],
  ["POST", pi + "/capture", {}, { message: "capture unavailable" }, 503],
  ["POST", "/payment/purchase", walletWire, { message: "declined" }, 402],
  ["GET", "/payment/gateway?gateway=stripe", undefined, { message: "missing" }, 404],
  // 0.5.4: trusted order amount, referenceId de-duplication, Idempotency-Key, backend codes.
  ["POST", "/payment/purchase", { account_no: "test-wallet", order: { collection: "orders", doc_id: "order/1" }, reference_id: "order/1" }, { ...walletResult, idempotent_replay: true }],
  ["POST", "/payment/refund", { transaction_id: "wallet/one", amount: 1 }, walletResult, 200, "refund-key-1"],
  ["POST", "/stripe/refund", { stripe_payment_intent_id: "pi_1", order_id: "order-1" }, refund, 200, "stripe-refund-1"],
  ["POST", "/payment/purchase", walletWire, { success: false, error: { code: "PAYMENT_NOT_RECORDED", message: "not recorded" } }, 503],
  ["POST", "/payment/refund", { transaction_id: "wallet/one", amount: 1 }, { success: false, error: { code: "TRUSTED_KEY_REQUIRED", message: "server key required", details: { required_permission: "payments:server" } } }, 403, "refund-key-2"],
  ["POST", "/payment/purchase", { account_no: "test-wallet", order: { collection: "orders", doc_id: "order/2" }, reference_id: "order/2" }, { success: false, error: { code: "ORDER_NOT_PAYABLE", message: "order not payable" } }, 422],
];

const originalFetch = globalThis.fetch;
const count = expected.length;
let served = 0;
globalThis.fetch = async (url, init) => {
  const [method, path, body, data, status = 200, idempotencyKey = null] = expected.shift() ?? [];
  served += 1;
  assert.equal(url, base + path);
  assert.ok(!url.includes("/v1/v1/"), url);
  if (path.startsWith("/payment/gateway")) assert.ok(url.startsWith("https://superso.example.invalid/v1/payment/gateway"), url);
  assert.equal(init.method, method);
  const headers = new Headers(init.headers);
  assert.equal(headers.get("x-api-key"), "fixture-project-key");
  assert.equal(headers.get("authorization"), "Bearer fixture-token");
  if (idempotencyKey === "auto") assert.match(headers.get("idempotency-key") ?? "", /^[0-9a-z-]{16,}$/);
  else assert.equal(headers.get("idempotency-key"), idempotencyKey);
  // Since 0.5.3 the SDK combines the caller signal with the SDK timeout (AbortSignal.any), so it is a derived signal.
  if (served <= 20) assert.ok(init.signal instanceof AbortSignal && !init.signal.aborted);
  assert.deepEqual(init.body === undefined ? undefined : JSON.parse(init.body), body);
  return Response.json(status === 200 ? { success: true, message: "", data } : data, { status });
};

try {
  assert.deepEqual(await discoverGateways(sdk, options), { waafipay: waafi, stripe });
  const walletPurchase = await purchaseFromWallet(sdk, { ...wallet, invoiceId: "invoice-1" }, options);
  assert.equal(walletPurchase.accountNo, "test-wallet");
  assert.equal(walletPurchase.providerResponseCode, "fixture-code");
  await reserveWalletFunds(sdk, wallet, options);
  await settleWalletHold(sdk, walletResult.transaction_id, "commit", options);
  await settleWalletHold(sdk, "wallet/two", "release", options);
  await reverseWalletPurchase(sdk, walletResult.transaction_id, options);
  const hosted = await prepareHostedPayment(sdk, { ...wallet, successCallbackUrl: "https://app.example.invalid/success", failureCallbackUrl: "https://app.example.invalid/failure" }, options);
  assert.equal(hosted.redirectUrl, "https://hpp.example.invalid/payment");
  await refundHostedPayment(sdk, { referenceId: wallet.referenceId, amount: 1 }, options);
  const inspected = await inspectWalletPayment(sdk, { referenceId: wallet.referenceId }, options);
  assert.equal(inspected.transaction.projectId, "project-1");
  assert.deepEqual(inspected.transaction.rawResponse, { fixture: true });

  const intent = await prepareStripePayment(sdk, { amountMinor: 500, orderId: "order-1", captureMethod: "manual" }, options);
  assert.equal(intent.paymentIntentId, piWire.stripe_pi_id);
  assert.equal(intent.clientSecret, piWire.client_secret);
  assert.equal((await readStripePayment(sdk, intent.paymentIntentId, options)).amountMinor, 500);
  assert.equal((await captureStripePayment(sdk, intent.paymentIntentId, { amountToCapture: 400 }, options)).status, "succeeded");
  assert.equal((await cancelStripePayment(sdk, intent.paymentIntentId, options)).status, "canceled");
  assert.equal((await addStripeCustomer(sdk, { email: "customer@example.invalid", internalUserId: "user-1" }, options)).stripeCustomerId, customer.stripe_customer_id);
  assert.equal((await prepareCardSetup(sdk, { stripeCustomerId: customer.stripe_customer_id, usage: "on_session" }, options)).stripeSetupIntentId, setup.stripe_si_id);
  const cs = await prepareStripeCheckout(sdk, {
    mode: "subscription",
    lineItems: [{ priceId: "price_1", quantity: 2 }],
    successUrl: "https://app.example.invalid/success",
    cancelUrl: "https://app.example.invalid/cancel",
    customerId: customer.stripe_customer_id,
  }, options);
  assert.equal(cs.amountTotal, 2000);
  const rf = await refundStripePayment(sdk, { stripePaymentIntentId: intent.paymentIntentId, orderId: "order-1", amountMinor: 100 }, options);
  assert.equal(rf.stripeRefundId, refund.stripe_refund_id);

  assert.equal((await checkStripePayment(sdk, intent.paymentIntentId)).status, "requires_payment_method");
  const waited = await waitForStripePayment(sdk, intent.paymentIntentId, { intervalMs: 0, maxAttempts: 2 });
  assert.equal(waited.result.attempts, 2);
  assert.equal(waited.paid, true);
  await new Promise(resolve => {
    const stop = watchStripePayment(sdk, intent.paymentIntentId, payment => {
      stop();
      assert.equal(payment.status, "canceled");
      resolve();
    }, { intervalMs: 0 });
  });
  const unsettled = await waitForStripePayment(sdk, intent.paymentIntentId, { intervalMs: 0, maxAttempts: 1 });
  assert.equal(unsettled.result.settled, false);
  await assert.rejects(waitForStripePayment(sdk, intent.paymentIntentId, { signal: AbortSignal.abort() }), PollingError);
  await assert.rejects(captureStripePayment(sdk, intent.paymentIntentId), CaptureError);
  await assert.rejects(purchaseFromWallet(sdk, wallet), PurchaseError);
  await assert.rejects(sdk.payment.stripe.gateway.get(), PaymentGatewayError);
  await assert.rejects(purchaseFromWallet(sdk, { ...wallet, amount: 0 }), ValidationError);
  await assert.rejects(sdk.payment.status({}), ValidationError);
  await assert.rejects(refundStripePayment(sdk, { stripePaymentIntentId: "pi_1", orderId: "" }), ValidationError);

  await assert.rejects(sdk.payment.purchase({ accountNo: "test-wallet", amount: 2 }), ValidationError);
  await assert.rejects(sdk.payment.hpp.purchase({ accountNo: "test-wallet", amount: 2 }), ValidationError);
  await assert.rejects(sdk.payment.preauthorize({ accountNo: "test-wallet", amount: 2, invoiceId: "invoice-1" }), ValidationError);
  await assert.rejects(sdk.payment.transaction(".."), ValidationError);

  // 0.5.4 payment hardening (backend ARCH-07)
  const ordered = await payOrderFromApp(sdk, "test-wallet", { collection: "orders", docId: "order/1" });
  assert.equal(ordered.replayed, true);
  await refundOnServer(sdk, "wallet/one", 1, "refund-key-1");
  await refundStripePayment(sdk, { stripePaymentIntentId: "pi_1", orderId: "order-1" }, { idempotencyKey: "stripe-refund-1" });
  await assert.rejects(purchaseFromWallet(sdk, wallet), e => e instanceof PurchaseError && e.status === 503 && e.backendCode === PaymentErrorCodes.PAYMENT_NOT_RECORDED);
  await assert.rejects(refundOnServer(sdk, "wallet/one", 1, "refund-key-2"), e => {
    // 0.6.0: typed error passes through the payment wrapper unchanged.
    assert.ok(e instanceof TrustedKeyRequiredError && e instanceof SupersoError && e.status === 403 && e.backendCode === "TRUSTED_KEY_REQUIRED");
    assert.equal(isAuthorizationPolicyError(e), true);
    assert.equal(describePaymentFailure(e), "server-only operation: call it from your trusted server");
    return true;
  });
  await assert.rejects(payOrderFromApp(sdk, "test-wallet", { collection: "orders", docId: "order/2" }), e => e.backendCode === PaymentErrorCodes.ORDER_NOT_PAYABLE);
  await assert.rejects(sdk.payment.purchase({ accountNo: "test-wallet", order: { collection: "orders", docId: "" }, referenceId: "r" }), ValidationError);
  await assert.rejects(sdk.payment.stripe.paymentIntents.create({ orderId: "order-1" }), ValidationError);
  assert.equal(Object.keys(PaymentErrorCodes).length, 10);
  assert.throws(() => new Superso({ baseUrl: origin + "/v1/v1" }), e => e instanceof ConfigurationError);
  // 0.6.0: an unversioned base throws; only a proxy that adds the version itself may opt out.
  assert.throws(() => createPaymentSdk(origin, "fixture-project-key"), e => e instanceof ConfigurationError);
  const proxied = new Superso({ baseUrl: origin + "/superso", apiKey: "fixture-project-key", allowUnversionedBaseUrl: true });
  assert.ok(proxied.payment);
  assert.equal(expected.length, 0);
  console.log("PASS payments mock: " + count + " requests, 19 route templates, validation, polling, order/idempotency/server-only codes, strict base URL");
} finally {
  globalThis.fetch = originalFetch;
}
