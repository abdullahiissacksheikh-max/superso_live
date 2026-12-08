// Package paymentdto defines request and response DTOs for the Payment Gateways module.
package paymentdto

// ── Public SDK response ───────────────────────────────────────────────────────

// PublicGatewayResponse is returned by GET /v1/payment/gateway.
// It exposes only the information external SDK consumers need to initialise
// the correct payment gateway — never credentials or secrets.
//
// WaafiPay active:  Active, Gateway="waafipay", Environment
// Stripe active:    Active, Gateway="stripe",   Environment, PublishableKey
type PublicGatewayResponse struct {
	Active         bool   `json:"active"`
	Gateway        string `json:"gateway"`                   // "waafipay" | "stripe"
	Environment    string `json:"environment"`               // "sandbox" | "production"
	PublishableKey string `json:"publishable_key,omitempty"` // Stripe only; safe to expose
}

// ── Gateway configuration ─────────────────────────────────────────────────────

// SaveGatewayRequest creates or updates the WaafiPay gateway configuration.
// APIKey and HPPKey are received as plaintext and encrypted before storage.
type SaveGatewayRequest struct {
	MerchantUID string `json:"merchant_uid"`
	APIUserID   string `json:"api_user_id"`
	APIKey      string `json:"api_key"` // plaintext — encrypted before DB write
	APIURL      string `json:"api_url"`
	// StoreID and HPPKey are optional Hosted Payment Page credentials. The
	// Direct API needs neither. Omitted, null or blank keeps the stored value
	// (like the secret keys), so a dashboard form without HPP fields never
	// erases existing HPP data.
	StoreID     *string `json:"store_id,omitempty"`
	HPPKey      string  `json:"hpp_key"`     // plaintext — encrypted before DB write
	Environment string  `json:"environment"` // sandbox | production
	// Currency is the merchant's default currency for this gateway (ISO 4217,
	// e.g. "SOS", "USD"). Optional — when omitted, the service layer falls
	// back to paymentmodel.DefaultCurrency ("USD") at request time.
	Currency string `json:"currency"`
}

// UpdateGatewayStatusRequest toggles the gateway on or off.
type UpdateGatewayStatusRequest struct {
	Status string `json:"status"` // active | inactive
}

// ── Direct API operations ─────────────────────────────────────────────────────

// PurchaseRequest initiates a wallet deduction from the customer's phone.
type PurchaseRequest struct {
	Phone       string  `json:"phone"`        // E.164 without +, e.g. 252611111111
	Amount      float64 `json:"amount"`       // Two decimal places, e.g. 10.50
	Currency    string  `json:"currency"`     // ISO 4217, e.g. USD
	ReferenceID string  `json:"reference_id"` // Your unique order/invoice ID
	InvoiceID   string  `json:"invoice_id"`   // Can be same as reference_id
	Description string  `json:"description"`
}

// ReversalRequest reverses a purchase within 24 hours of settlement.
type ReversalRequest struct {
	TransactionID string `json:"transaction_id"` // WaafiPay transactionId from purchase
	Description   string `json:"description"`
}

// PreauthorizeRequest reserves funds without deducting them.
type PreauthorizeRequest struct {
	Phone       string  `json:"phone"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	ReferenceID string  `json:"reference_id"`
	Description string  `json:"description"`
}

// CommitRequest finalizes a preauthorized transaction.
type CommitRequest struct {
	TransactionID string `json:"transaction_id"` // WaafiPay transactionId from preauthorize
	Description   string `json:"description"`
}

// CancelRequest releases a preauthorized hold.
type CancelRequest struct {
	TransactionID string `json:"transaction_id"` // WaafiPay transactionId from preauthorize
	Description   string `json:"description"`
}

// ── HPP operations ────────────────────────────────────────────────────────────

// HPPPurchaseRequest creates a Hosted Payment Page session.
// Returns hppUrl and directPaymentLink for redirecting the customer.
type HPPPurchaseRequest struct {
	Phone              string  `json:"phone"` // Pre-fill customer phone
	Amount             float64 `json:"amount"`
	Currency           string  `json:"currency"`
	ReferenceID        string  `json:"reference_id"`
	Description        string  `json:"description"`
	SuccessCallbackURL string  `json:"success_callback_url"` // HTTPS, must return 200
	FailureCallbackURL string  `json:"failure_callback_url"` // HTTPS
}

// RefundRequest refunds a completed transaction (full or partial).
// Either transaction_id or reference_id is required.
type RefundRequest struct {
	TransactionID string  `json:"transaction_id"` // WaafiPay transaction ID
	ReferenceID   string  `json:"reference_id"`   // Merchant reference from original purchase
	Amount        float64 `json:"amount"`         // Refund amount (may be less than original)
	Description   string  `json:"description"`
}

// TransactionLookupRequest fetches a transaction's current status and details.
// Provide at least one of reference_id or transaction_id.
type TransactionLookupRequest struct {
	ReferenceID   string `json:"reference_id"`
	TransactionID string `json:"transaction_id"`
}

// ── Unified payment result ────────────────────────────────────────────────────

// PaymentResult is the normalised response returned for every payment operation.
type PaymentResult struct {
	Status        string   `json:"status"` // approved | declined | failed | …
	TransactionID string   `json:"transaction_id,omitempty"`
	ReferenceID   string   `json:"reference_id,omitempty"`
	OrderID       string   `json:"order_id,omitempty"`
	Amount        *float64 `json:"amount,omitempty"`
	Currency      string   `json:"currency,omitempty"`
	Phone         string   `json:"phone,omitempty"`
	HPPUrl        string   `json:"hpp_url,omitempty"`
	DirectLink    string   `json:"direct_payment_link,omitempty"`
	Description   string   `json:"description,omitempty"`
	// ProviderResponseCode / ProviderErrorCode surface WaafiPay's own
	// responseCode/errorCode verbatim (e.g. "5206"/"E10205") so callers can
	// see the actual reason for a decline rather than only a generic
	// "transaction declined" message. Populated whenever the gateway
	// returned a parseable response, including declines/failures.
	ProviderResponseCode string `json:"provider_response_code,omitempty"`
	ProviderErrorCode    string `json:"provider_error_code,omitempty"`
	// HTTPStatus is the raw HTTP status code of the gateway call. WaafiPay
	// normally returns 200 even for business-logic declines, so a non-200
	// here usually means a transport/auth-level problem rather than a
	// declined transaction.
	HTTPStatus int `json:"http_status,omitempty"`
	// IdempotentReplay is true when the result was returned from an earlier
	// request with the same idempotency key (no new provider call; ARCH-07).
	IdempotentReplay bool                   `json:"idempotent_replay,omitempty"`
	Raw              map[string]interface{} `json:"raw,omitempty"`
}

// ── List filters ──────────────────────────────────────────────────────────────

// TransactionFilter is used by admin list endpoints.
type TransactionFilter struct {
	Operation string
	Status    string
	Limit     int
	Offset    int
}

// LogFilter is used by the admin log list endpoint.
type LogFilter struct {
	Operation string
	Status    string
	Limit     int
	Offset    int
}
