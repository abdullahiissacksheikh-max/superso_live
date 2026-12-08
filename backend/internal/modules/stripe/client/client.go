// Package stripeclient wraps the stripe-go SDK with a clean internal API.
// It uses stripe.NewClient() (not the deprecated global stripe.Key pattern)
// and maps all stripe SDK errors to internal sentinel errors.
package stripeclient

import (
	"context"
	"errors"
	"fmt"

	"github.com/stripe/stripe-go/v85"
	stripeerrors "superso.io/core/internal/modules/stripe/errors"
)

// Client wraps the stripe-go SDK client.
type Client struct {
	sc *stripe.Client
}

// New returns a Stripe Client authenticated with the given restricted API key.
// Always uses stripe.NewClient() — never the deprecated stripe.Key global.
func New(restrictedKey string) *Client {
	return &Client{sc: stripe.NewClient(restrictedKey)}
}

// ── PaymentIntent ─────────────────────────────────────────────────────────────

// CreatePaymentIntentInput holds parameters for creating a PaymentIntent.
type CreatePaymentIntentInput struct {
	AmountMinor   int64
	Currency      string
	OrderID       string
	CustomerID    string
	CaptureMethod string // "automatic" | "manual"
	Description   string
	Metadata      map[string]string
}

// PaymentIntentOutput holds the result of a PaymentIntent operation.
type PaymentIntentOutput struct {
	StripeID     string
	ClientSecret string
	Status       string
	AmountMinor  int64
	Currency     string
}

// CreatePaymentIntent creates a new Stripe PaymentIntent.
// AutomaticPaymentMethods is enabled so Flutter Payment Sheet can present all
// payment methods configured in the Stripe Dashboard (cards, Apple Pay, Google Pay, etc.)
// without hardcoding a specific list. PaymentMethodTypes must NOT be set when
// AutomaticPaymentMethods is enabled.
func (c *Client) CreatePaymentIntent(ctx context.Context, in CreatePaymentIntentInput) (*PaymentIntentOutput, error) {
	params := &stripe.PaymentIntentCreateParams{
		Amount:   stripe.Int64(in.AmountMinor),
		Currency: stripe.String(in.Currency),
		AutomaticPaymentMethods: &stripe.PaymentIntentCreateAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	}
	if in.CustomerID != "" {
		params.Customer = stripe.String(in.CustomerID)
	}
	if in.CaptureMethod == "manual" {
		params.CaptureMethod = stripe.String("manual")
	}
	if in.Description != "" {
		params.Description = stripe.String(in.Description)
	}
	for k, v := range in.Metadata {
		params.AddMetadata(k, v)
	}
	params.AddMetadata("order_id", in.OrderID)
	params.IdempotencyKey = stripe.String("pi_create_" + in.OrderID)

	pi, err := c.sc.V1PaymentIntents.Create(ctx, params)
	if err != nil {
		return nil, mapStripeError(err)
	}
	return &PaymentIntentOutput{
		StripeID:     pi.ID,
		ClientSecret: pi.ClientSecret,
		Status:       string(pi.Status),
		AmountMinor:  pi.Amount,
		Currency:     string(pi.Currency),
	}, nil
}

// CapturePaymentIntent captures funds on a PaymentIntent in manual capture mode.
func (c *Client) CapturePaymentIntent(ctx context.Context, piID string, amountToCapture *int64) (*PaymentIntentOutput, error) {
	params := &stripe.PaymentIntentCaptureParams{}
	if amountToCapture != nil {
		params.AmountToCapture = amountToCapture
	}
	pi, err := c.sc.V1PaymentIntents.Capture(ctx, piID, params)
	if err != nil {
		return nil, mapStripeError(err)
	}
	return &PaymentIntentOutput{
		StripeID:    pi.ID,
		Status:      string(pi.Status),
		AmountMinor: pi.Amount,
		Currency:    string(pi.Currency),
	}, nil
}

// CancelPaymentIntent cancels an uncaptured PaymentIntent.
func (c *Client) CancelPaymentIntent(ctx context.Context, piID string) (*PaymentIntentOutput, error) {
	pi, err := c.sc.V1PaymentIntents.Cancel(ctx, piID, nil)
	if err != nil {
		return nil, mapStripeError(err)
	}
	return &PaymentIntentOutput{
		StripeID: pi.ID,
		Status:   string(pi.Status),
	}, nil
}

// GetPaymentIntent fetches the live state of a PaymentIntent directly from Stripe.
// This is the authoritative source of truth for payment status — it must be called
// on every polling request because the local database is only updated on creation.
func (c *Client) GetPaymentIntent(ctx context.Context, piID string) (*PaymentIntentOutput, error) {
	pi, err := c.sc.V1PaymentIntents.Retrieve(ctx, piID, nil)
	if err != nil {
		return nil, mapStripeError(err)
	}
	return &PaymentIntentOutput{
		StripeID:    pi.ID,
		Status:      string(pi.Status),
		AmountMinor: pi.Amount,
		Currency:    string(pi.Currency),
	}, nil
}

// ── Customer ──────────────────────────────────────────────────────────────────

// CreateCustomerInput holds parameters for creating a Stripe Customer.
type CreateCustomerInput struct {
	Email          string
	Name           string
	InternalUserID string
	Metadata       map[string]string
}

// CustomerOutput holds the result of a Customer operation.
type CustomerOutput struct {
	StripeID string
	Email    string
	Name     string
}

// CreateCustomer creates a new Stripe Customer.
func (c *Client) CreateCustomer(ctx context.Context, in CreateCustomerInput) (*CustomerOutput, error) {
	params := &stripe.CustomerCreateParams{}
	if in.Email != "" {
		params.Email = stripe.String(in.Email)
	}
	if in.Name != "" {
		params.Name = stripe.String(in.Name)
	}
	params.AddMetadata("internal_user_id", in.InternalUserID)
	for k, v := range in.Metadata {
		params.AddMetadata(k, v)
	}
	cust, err := c.sc.V1Customers.Create(ctx, params)
	if err != nil {
		return nil, mapStripeError(err)
	}
	return &CustomerOutput{
		StripeID: cust.ID,
		Email:    cust.Email,
		Name:     cust.Name,
	}, nil
}

// ── SetupIntent ───────────────────────────────────────────────────────────────

// CreateSetupIntentInput holds parameters for creating a SetupIntent.
type CreateSetupIntentInput struct {
	StripeCustomerID string
	Usage            string
}

// SetupIntentOutput holds the result of a SetupIntent operation.
type SetupIntentOutput struct {
	StripeID     string
	ClientSecret string
	Status       string
}

// CreateSetupIntent creates a SetupIntent to save a payment method without charging.
func (c *Client) CreateSetupIntent(ctx context.Context, in CreateSetupIntentInput) (*SetupIntentOutput, error) {
	usage := in.Usage
	if usage == "" {
		usage = "off_session"
	}
	params := &stripe.SetupIntentCreateParams{
		PaymentMethodTypes: []*string{stripe.String("card")},
		Usage:              stripe.String(usage),
	}
	if in.StripeCustomerID != "" {
		params.Customer = stripe.String(in.StripeCustomerID)
	}
	si, err := c.sc.V1SetupIntents.Create(ctx, params)
	if err != nil {
		return nil, mapStripeError(err)
	}
	return &SetupIntentOutput{
		StripeID:     si.ID,
		ClientSecret: si.ClientSecret,
		Status:       string(si.Status),
	}, nil
}

// ── CheckoutSession ───────────────────────────────────────────────────────────

// CreateCheckoutSessionInput holds parameters for creating a Checkout Session.
type CreateCheckoutSessionInput struct {
	Mode       string
	LineItems  []CheckoutLineItem
	SuccessURL string
	CancelURL  string
	CustomerID string
	Metadata   map[string]string
}

// CheckoutLineItem represents a single line item in a Checkout Session.
type CheckoutLineItem struct {
	PriceID  string
	Quantity int64
}

// CheckoutSessionOutput holds the result of a Checkout Session operation.
type CheckoutSessionOutput struct {
	StripeID    string
	URL         string
	Status      string
	AmountTotal int64
	Currency    string
	PiID        string
}

// CreateCheckoutSession creates a new Stripe Checkout Session.
func (c *Client) CreateCheckoutSession(ctx context.Context, in CreateCheckoutSessionInput) (*CheckoutSessionOutput, error) {
	mode := in.Mode
	if mode == "" {
		mode = "payment"
	}
	lineItems := make([]*stripe.CheckoutSessionCreateLineItemParams, len(in.LineItems))
	for i, li := range in.LineItems {
		qty := li.Quantity
		lineItems[i] = &stripe.CheckoutSessionCreateLineItemParams{
			Price:    stripe.String(li.PriceID),
			Quantity: stripe.Int64(qty),
		}
	}
	params := &stripe.CheckoutSessionCreateParams{
		Mode:       stripe.String(mode),
		LineItems:  lineItems,
		SuccessURL: stripe.String(in.SuccessURL),
		CancelURL:  stripe.String(in.CancelURL),
	}
	if in.CustomerID != "" {
		params.Customer = stripe.String(in.CustomerID)
	}
	for k, v := range in.Metadata {
		params.AddMetadata(k, v)
	}
	cs, err := c.sc.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return nil, mapStripeError(err)
	}
	out := &CheckoutSessionOutput{
		StripeID:    cs.ID,
		URL:         cs.URL,
		Status:      string(cs.Status),
		AmountTotal: cs.AmountTotal,
		Currency:    string(cs.Currency),
	}
	if cs.PaymentIntent != nil {
		out.PiID = cs.PaymentIntent.ID
	}
	return out, nil
}

// ── Refund ────────────────────────────────────────────────────────────────────

// CreateRefundInput holds parameters for creating a Refund.
type CreateRefundInput struct {
	PaymentIntentID string
	AmountMinor     *int64
	Reason          string
	OrderID         string
	// RequestKey makes the idempotency key unique per refund request
	// (ARCH-07 / AUD-022): retries of one request reuse it; a second partial
	// refund uses a new one.
	RequestKey string
}

// RefundOutput holds the result of a Refund operation.
type RefundOutput struct {
	StripeID    string
	Status      string
	AmountMinor int64
	Currency    string
}

// CreateRefund creates a refund against a PaymentIntent.
func (c *Client) CreateRefund(ctx context.Context, in CreateRefundInput) (*RefundOutput, error) {
	params := &stripe.RefundCreateParams{
		PaymentIntent: stripe.String(in.PaymentIntentID),
	}
	if in.AmountMinor != nil {
		params.Amount = in.AmountMinor
	}
	if in.Reason != "" {
		params.Reason = stripe.String(in.Reason)
	}
	params.IdempotencyKey = stripe.String("refund_" + in.PaymentIntentID + "_" + in.OrderID + "_" + in.RequestKey)
	ref, err := c.sc.V1Refunds.Create(ctx, params)
	if err != nil {
		return nil, mapStripeError(err)
	}
	return &RefundOutput{
		StripeID:    ref.ID,
		Status:      string(ref.Status),
		AmountMinor: ref.Amount,
		Currency:    string(ref.Currency),
	}, nil
}

// ── Error mapping ─────────────────────────────────────────────────────────────

func mapStripeError(err error) error {
	var stripeErr *stripe.Error
	if errors.As(err, &stripeErr) {
		switch stripeErr.Type {
		case stripe.ErrorTypeCard:
			return fmt.Errorf("%w: %s", stripeerrors.ErrStripeCardDeclined, stripeErr.Msg)
		case stripe.ErrorTypeInvalidRequest:
			return fmt.Errorf("%w: %s (param: %s)", stripeerrors.ErrStripeInvalidRequest, stripeErr.Msg, stripeErr.Param)
		default:
			return fmt.Errorf("%w: %s", stripeerrors.ErrStripeAPIError, stripeErr.Msg)
		}
	}
	return fmt.Errorf("%w: %s", stripeerrors.ErrStripeAPIError, err.Error())
}
