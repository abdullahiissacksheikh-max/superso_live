// Package stripemodel defines all data models for the Stripe module.
package stripemodel

import (
	"time"

	"github.com/google/uuid"
)

// ── Constants ─────────────────────────────────────────────────────────────────

const (
	GatewayStatusActive   = "active"
	GatewayStatusInactive = "inactive"

	EnvSandbox    = "sandbox"
	EnvProduction = "production"

	PIStatusRequiresPaymentMethod = "requires_payment_method"
	PIStatusRequiresConfirmation  = "requires_confirmation"
	PIStatusRequiresAction        = "requires_action"
	PIStatusProcessing            = "processing"
	PIStatusSucceeded             = "succeeded"
	PIStatusCanceled              = "canceled"
	PIStatusRequiresCapture       = "requires_capture"

	CaptureMethodAutomatic = "automatic"
	CaptureMethodManual    = "manual"

	CheckoutModePayment      = "payment"
	CheckoutModeSubscription = "subscription"
	CheckoutModeSetup        = "setup"

	SetupUsageOffSession = "off_session"
	SetupUsageOnSession  = "on_session"
)

// ── StripeGateway ─────────────────────────────────────────────────────────────

// StripeGateway stores encrypted Stripe credentials per project.
type StripeGateway struct {
	ID                     uuid.UUID `json:"id"`
	ProjectID              uuid.UUID `json:"project_id"`
	Status                 string    `json:"status"`
	Environment            string    `json:"environment"`
	RestrictedKeyEncrypted string    `json:"-"`
	PublishableKey         string    `json:"publishable_key"`
	WebhookSecretEncrypted string    `json:"-"`
	APIVersion             string    `json:"api_version"`
	// Currency is the merchant-configured default currency (ISO 4217, e.g.
	// "usd", "eur") for payment operations on this gateway. Empty string
	// means the merchant has not set one explicitly — the service layer then
	// falls back to DefaultCurrency ("usd"). This is the backend's single
	// source of truth for currency: external applications never need to
	// supply or know it.
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DefaultCurrency is the backend's global fallback currency for Stripe
// operations, used whenever neither the SDK request nor the merchant's
// gateway configuration specifies one. Stripe currency codes are
// conventionally lowercase.
const DefaultCurrency = "usd"

// ResolveCurrency implements the backend's currency resolution order:
//  1. requested (from the SDK request), if non-empty — trusted as-is; the
//     service layer is responsible for any format validation before calling this.
//  2. g.Currency (merchant configuration), if the merchant has set one.
//  3. DefaultCurrency ("usd") — the global backend default.
func (g *StripeGateway) ResolveCurrency(requested string) string {
	if requested != "" {
		return requested
	}
	if g != nil && g.Currency != "" {
		return g.Currency
	}
	return DefaultCurrency
}

// ── StripeCustomer ────────────────────────────────────────────────────────────

// StripeCustomer mirrors a Stripe Customer object for a project.
type StripeCustomer struct {
	ID               uuid.UUID         `json:"id"`
	ProjectID        uuid.UUID         `json:"project_id"`
	StripeCustomerID string            `json:"stripe_customer_id"`
	InternalUserID   string            `json:"internal_user_id"`
	Email            string            `json:"email"`
	Name             string            `json:"name"`
	Metadata         map[string]string `json:"metadata"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

// ── StripePaymentIntent ───────────────────────────────────────────────────────

// StripePaymentIntent mirrors a Stripe PaymentIntent record.
type StripePaymentIntent struct {
	ID               uuid.UUID         `json:"id"`
	ProjectID        uuid.UUID         `json:"project_id"`
	StripePIID       string            `json:"stripe_pi_id"`
	StripeCustomerID string            `json:"stripe_customer_id"`
	OrderID          string            `json:"order_id"`
	AmountMinor      int64             `json:"amount_minor"`
	Currency         string            `json:"currency"`
	Status           string            `json:"status"`
	CaptureMethod    string            `json:"capture_method"`
	ClientSecret     string            `json:"client_secret"`
	Description      string            `json:"description"`
	Metadata         map[string]string `json:"metadata"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

// ── StripeSetupIntent ─────────────────────────────────────────────────────────

// StripeSetupIntent mirrors a Stripe SetupIntent record.
type StripeSetupIntent struct {
	ID               uuid.UUID `json:"id"`
	ProjectID        uuid.UUID `json:"project_id"`
	StripeSIID       string    `json:"stripe_si_id"`
	StripeCustomerID string    `json:"stripe_customer_id"`
	Status           string    `json:"status"`
	ClientSecret     string    `json:"client_secret"`
	Usage            string    `json:"usage"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ── StripeCheckoutSession ─────────────────────────────────────────────────────

// StripeCheckoutSession mirrors a Stripe Checkout Session record.
type StripeCheckoutSession struct {
	ID               uuid.UUID         `json:"id"`
	ProjectID        uuid.UUID         `json:"project_id"`
	StripeCSID       string            `json:"stripe_cs_id"`
	StripePIID       string            `json:"stripe_pi_id"`
	StripeCustomerID string            `json:"stripe_customer_id"`
	Mode             string            `json:"mode"`
	Status           string            `json:"status"`
	AmountTotal      int64             `json:"amount_total"`
	Currency         string            `json:"currency"`
	URL              string            `json:"url"`
	SuccessURL       string            `json:"success_url"`
	CancelURL        string            `json:"cancel_url"`
	Metadata         map[string]string `json:"metadata"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

// ── StripeRefund ──────────────────────────────────────────────────────────────

// StripeRefund mirrors a Stripe Refund record.
type StripeRefund struct {
	ID             uuid.UUID `json:"id"`
	ProjectID      uuid.UUID `json:"project_id"`
	StripeRefundID string    `json:"stripe_refund_id"`
	StripePIID     string    `json:"stripe_pi_id"`
	AmountMinor    int64     `json:"amount_minor"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	Reason         string    `json:"reason"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

