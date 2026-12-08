// Package stripedto defines all request/response types for the Stripe module.
package stripedto

// ── Gateway ───────────────────────────────────────────────────────────────────

// SaveGatewayRequest creates or updates Stripe gateway credentials.
type SaveGatewayRequest struct {
	RestrictedKey  string `json:"restricted_key"`  // rk_live_ or rk_test_
	PublishableKey string `json:"publishable_key"` // pk_live_ or pk_test_
	WebhookSecret  string `json:"webhook_secret"`  // whsec_...
	Environment    string `json:"environment"`     // "sandbox" | "production"
	// Currency is the merchant's default currency for this gateway (ISO
	// 4217, e.g. "usd", "eur"). Optional — when omitted, the service layer
	// falls back to stripemodel.DefaultCurrency ("usd") at request time.
	Currency string `json:"currency"`
}

// UpdateGatewayStatusRequest enables or disables the gateway.
type UpdateGatewayStatusRequest struct {
	Status string `json:"status"` // "active" | "inactive"
}

// GatewayHealthResponse reports the result of a gateway health / key-validation check.
type GatewayHealthResponse struct {
	Status      string `json:"status"`      // "healthy" | "error"
	Environment string `json:"environment"` // "sandbox" | "production"
	Message     string `json:"message"`     // human-readable result
}

// GatewayResponse is the sanitized gateway config returned to callers (no secrets).
type GatewayResponse struct {
	ID               string `json:"id"`
	Status           string `json:"status"`
	Environment      string `json:"environment"`
	PublishableKey   string `json:"publishable_key"`
	APIVersion       string `json:"api_version"`
	Currency         string `json:"currency"`
	HasRestrictedKey bool   `json:"has_restricted_key"`
	HasWebhookSecret bool   `json:"has_webhook_secret"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// ── PaymentIntent ─────────────────────────────────────────────────────────────

// CreatePaymentIntentRequest creates a new PaymentIntent on Stripe and persists it.
type CreatePaymentIntentRequest struct {
	// Order (ARCH-07, T1): protected database document with amount_minor/currency.
	Order *struct {
		Collection string `json:"collection"`
		DocID      string `json:"doc_id"`
	} `json:"order,omitempty"`
	AmountMinor   int64             `json:"amount_minor"`   // smallest currency unit (e.g. cents)
	Currency      string            `json:"currency"`       // e.g. "usd"
	OrderID       string            `json:"order_id"`       // your internal order reference
	CustomerID    string            `json:"customer_id"`    // stripe cus_... (optional)
	CaptureMethod string            `json:"capture_method"` // "automatic" | "manual"
	Description   string            `json:"description"`
	Metadata      map[string]string `json:"metadata"`
}

// CapturePaymentIntentRequest captures a previously authorized PaymentIntent.
type CapturePaymentIntentRequest struct {
	StripePaymentIntentID string `json:"stripe_payment_intent_id"`
	AmountToCapture       *int64 `json:"amount_to_capture"` // nil = full capture
}

// CancelPaymentIntentRequest cancels an uncaptured PaymentIntent.
type CancelPaymentIntentRequest struct {
	StripePaymentIntentID string `json:"stripe_payment_intent_id"`
}

// PaymentIntentResponse is returned for all PaymentIntent operations.
type PaymentIntentResponse struct {
	ID            string            `json:"id"`
	StripePIID    string            `json:"stripe_pi_id"`
	ClientSecret  string            `json:"client_secret,omitempty"` // only on create
	Status        string            `json:"status"`
	AmountMinor   int64             `json:"amount_minor"`
	Currency      string            `json:"currency"`
	OrderID       string            `json:"order_id"`
	CustomerID    string            `json:"customer_id,omitempty"`
	CaptureMethod string            `json:"capture_method"`
	Description   string            `json:"description,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	CreatedAt     string            `json:"created_at"`
	UpdatedAt     string            `json:"updated_at"`
}

// ── Customer ──────────────────────────────────────────────────────────────────

// CreateCustomerRequest creates a Stripe Customer.
type CreateCustomerRequest struct {
	Email          string            `json:"email"`
	Name           string            `json:"name"`
	InternalUserID string            `json:"internal_user_id"`
	Metadata       map[string]string `json:"metadata"`
}

// CustomerResponse is returned for customer operations.
type CustomerResponse struct {
	ID               string            `json:"id"`
	StripeCustomerID string            `json:"stripe_customer_id"`
	Email            string            `json:"email"`
	Name             string            `json:"name"`
	InternalUserID   string            `json:"internal_user_id,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	CreatedAt        string            `json:"created_at"`
}

// ── SetupIntent ───────────────────────────────────────────────────────────────

// CreateSetupIntentRequest creates a SetupIntent for saving a payment method.
type CreateSetupIntentRequest struct {
	StripeCustomerID string `json:"stripe_customer_id"`
	Usage            string `json:"usage"` // "off_session" | "on_session"
}

// SetupIntentResponse is returned for SetupIntent operations.
type SetupIntentResponse struct {
	ID               string `json:"id"`
	StripeSIID       string `json:"stripe_si_id"`
	ClientSecret     string `json:"client_secret"`
	Status           string `json:"status"`
	StripeCustomerID string `json:"stripe_customer_id,omitempty"`
	Usage            string `json:"usage"`
	CreatedAt        string `json:"created_at"`
}

// ── CheckoutSession ───────────────────────────────────────────────────────────

// CreateCheckoutSessionRequest creates a Stripe Checkout Session.
type CreateCheckoutSessionRequest struct {
	Mode       string            `json:"mode"` // "payment" | "subscription" | "setup"
	LineItems  []LineItemRequest `json:"line_items"`
	SuccessURL string            `json:"success_url"`
	CancelURL  string            `json:"cancel_url"`
	CustomerID string            `json:"customer_id"` // stripe cus_... (optional)
	Metadata   map[string]string `json:"metadata"`
}

// LineItemRequest describes a single line item for a Checkout Session.
type LineItemRequest struct {
	PriceID  string `json:"price_id"` // Stripe Price object ID
	Quantity int64  `json:"quantity"`
}

// CheckoutSessionResponse is returned for Checkout Session operations.
type CheckoutSessionResponse struct {
	ID               string `json:"id"`
	StripeCSID       string `json:"stripe_cs_id"`
	URL              string `json:"url"`
	Status           string `json:"status"`
	Mode             string `json:"mode"`
	AmountTotal      int64  `json:"amount_total"`
	Currency         string `json:"currency,omitempty"`
	StripeCustomerID string `json:"stripe_customer_id,omitempty"`
	CreatedAt        string `json:"created_at"`
}

// ── Refund ────────────────────────────────────────────────────────────────────

// RefundRequest creates a refund for a PaymentIntent.
type RefundRequest struct {
	StripePaymentIntentID string `json:"stripe_payment_intent_id"`
	AmountMinor           *int64 `json:"amount_minor"` // nil = full refund
	Reason                string `json:"reason"`
	OrderID               string `json:"order_id"` // used for idempotency key
	// RequestKey (ARCH-07): Idempotency-Key header, or a new random key.
	RequestKey string `json:"-"`
}

// RefundResponse is returned for refund operations.
type RefundResponse struct {
	ID             string `json:"id"`
	StripeRefundID string `json:"stripe_refund_id"`
	StripePIID     string `json:"stripe_pi_id"`
	AmountMinor    int64  `json:"amount_minor"`
	Currency       string `json:"currency"`
	Status         string `json:"status"`
	Reason         string `json:"reason,omitempty"`
	CreatedAt      string `json:"created_at"`
}

// ── Pagination ────────────────────────────────────────────────────────────────

// ListFilter provides pagination parameters.
type ListFilter struct {
	Limit  int `query:"limit"`
	Offset int `query:"offset"`
}
