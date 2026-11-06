// Package stripeerrors defines all sentinel errors for the Stripe module.
package stripeerrors

import "errors"

var (
	// Gateway configuration errors
	ErrGatewayNotFound     = errors.New("stripe gateway not configured for this project")
	ErrGatewayNotActive    = errors.New("stripe gateway is not active")
	ErrCredentialsNotSet   = errors.New("stripe restricted key is not configured")
	ErrWebhookSecretNotSet = errors.New("stripe webhook secret is not configured")

	// Object not found errors
	ErrPaymentIntentNotFound   = errors.New("stripe payment intent not found")
	ErrCustomerNotFound        = errors.New("stripe customer not found")
	ErrSetupIntentNotFound     = errors.New("stripe setup intent not found")
	ErrCheckoutSessionNotFound = errors.New("stripe checkout session not found")
	ErrRefundNotFound          = errors.New("stripe refund not found")

	// Stripe API errors
	ErrStripeCardDeclined   = errors.New("card was declined")
	ErrStripeInvalidRequest = errors.New("invalid stripe request")
	ErrStripeAPIError       = errors.New("stripe API error")

	// ── Environment / key validation errors ───────────────────────────────────
	// Publishable key prefix errors
	ErrInvalidPublishableKey              = errors.New("invalid Publishable Key: must begin with pk_test_ (sandbox) or pk_live_ (production)")
	ErrTestPublishableKeyInProduction     = errors.New("test Publishable Key (pk_test_) cannot be used in Production environment")
	ErrLivePublishableKeyInSandbox        = errors.New("live Publishable Key (pk_live_) cannot be used in Sandbox environment")

	// Restricted key prefix errors
	ErrInvalidRestrictedKey              = errors.New("invalid Restricted Key: must begin with rk_test_ (sandbox) or rk_live_ (production)")
	ErrTestRestrictedKeyInProduction     = errors.New("test Restricted Key (rk_test_) cannot be used in Production environment")
	ErrLiveRestrictedKeyInSandbox        = errors.New("live Restricted Key (rk_live_) cannot be used in Sandbox environment")

	// Webhook secret errors
	ErrInvalidWebhookSecret = errors.New("invalid Webhook Secret: must begin with whsec_")

	// Health check: environment mismatch detected after decrypting stored key
	ErrProductionGatewayUsingTestKeys = errors.New("production environment is configured with Stripe test keys — replace with live keys before activating")
	ErrSandboxGatewayUsingLiveKeys    = errors.New("sandbox environment is configured with Stripe live keys — replace with test keys")

	// Payload / operation validation errors
	ErrInvalidAmountMinor     = errors.New("amount_minor must be greater than 0")
	ErrMissingCurrency        = errors.New("currency is required")
	ErrInvalidCurrency        = errors.New("currency must be a valid 3-letter ISO 4217 code")
	ErrMissingOrderID         = errors.New("order_id is required")
	ErrMissingPaymentIntentID = errors.New("stripe_payment_intent_id is required")
	ErrMissingSuccessURL      = errors.New("success_url is required")
	ErrMissingCancelURL       = errors.New("cancel_url is required")
	ErrMissingLineItems       = errors.New("at least one line item is required")
)
