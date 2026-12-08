// Package paymentmodel defines all data models for the Payment Gateways module.
package paymentmodel

import (
	"time"

	"github.com/google/uuid"
)

// ── Gateway constants ─────────────────────────────────────────────────────────

const (
	GatewayWaafipay = "waafipay"
	GatewayStripe   = "stripe"

	GatewayStatusActive   = "active"
	GatewayStatusInactive = "inactive"

	EnvSandbox    = "sandbox"
	EnvProduction = "production"

	HealthHealthy   = "healthy"
	HealthUnhealthy = "unhealthy"
	HealthUnknown   = "unknown"
)

// ── Transaction constants ─────────────────────────────────────────────────────

const (
	OpPurchase          = "purchase"
	OpReversal          = "reversal"
	OpRefund            = "refund"
	OpPreauthorize      = "preauthorize"
	OpCommit            = "commit"
	OpCancel            = "cancel"
	OpHPPPurchase       = "hpp_purchase"
	OpHPPRefund         = "hpp_refund"
	OpTransactionLookup = "transaction_lookup"

	TxPending   = "pending"
	TxApproved  = "approved"
	TxDeclined  = "declined"
	TxFailed    = "failed"
	TxCancelled = "cancelled"
	TxExpired   = "expired"
	TxTimeout   = "timeout"
	TxUnknown   = "unknown"
)

// ── Log constants ─────────────────────────────────────────────────────────────

const (
	LogSuccess = "success"
	LogError   = "error"
)

// ── PaymentGateway ────────────────────────────────────────────────────────────

// PaymentGateway stores the configuration and encrypted credentials for one
// payment gateway, scoped to a project. Only one gateway of each type exists
// per project (enforced by UNIQUE constraint on project_id + gateway).
type PaymentGateway struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Gateway     string    `json:"gateway"`
	Status      string    `json:"status"`
	Environment string    `json:"environment"`
	MerchantUID string    `json:"merchant_uid"`
	APIUserID   string    `json:"api_user_id"`
	APIURL      string    `json:"api_url"`
	StoreID     string    `json:"store_id"`
	// Currency is the merchant-configured default currency (ISO 4217, e.g.
	// "SOS", "USD") for every payment operation on this gateway. Empty string
	// means the merchant has not set one explicitly — the service layer then
	// falls back to DefaultCurrency ("USD"). This is the backend's single
	// source of truth for currency: external applications never need to
	// supply or know it.
	Currency        string     `json:"currency"`
	HealthStatus    string     `json:"health_status"`
	LastHealthCheck *time.Time `json:"last_health_check"`
	HealthMessage   string     `json:"health_message"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	// Never serialized — used only within the service layer for decryption.
	APIKeyEncrypted string `json:"-"`
	HPPKeyEncrypted string `json:"-"`
}

// DefaultCurrency is the backend's global fallback currency, used whenever
// neither the SDK request nor the merchant's gateway configuration specifies
// one. This is the single hardcoded currency default in the entire payment
// module — everything else resolves through merchant configuration.
const DefaultCurrency = "USD"

// ResolveCurrency implements the backend's currency resolution order:
//  1. requested (from the SDK request), if non-empty — trusted as-is; the
//     service layer is responsible for any format validation before calling this.
//  2. g.Currency (merchant configuration), if the merchant has set one.
//  3. DefaultCurrency ("USD") — the global backend default.
//
// External applications are never required to supply a currency; when they
// do, it is honored (SDKs remain backward compatible and callers who already
// pass a currency keep working exactly as before).
func (g *PaymentGateway) ResolveCurrency(requested string) string {
	if requested != "" {
		return requested
	}
	if g != nil && g.Currency != "" {
		return g.Currency
	}
	return DefaultCurrency
}

// HasAPICredentials returns true when all required direct API credentials are set.
// APIURL is optional — the service falls back to environment-based defaults when empty.
func (g *PaymentGateway) HasAPICredentials() bool {
	return g.MerchantUID != "" && g.APIUserID != "" && g.APIKeyEncrypted != ""
}

// HasHPPCredentials returns true when both HPP credentials are set.
func (g *PaymentGateway) HasHPPCredentials() bool {
	return g.StoreID != "" && g.HPPKeyEncrypted != ""
}

// ── PaymentTransaction ────────────────────────────────────────────────────────

// PaymentTransaction is an immutable record of every payment API operation.
type PaymentTransaction struct {
	ID            uuid.UUID              `json:"id"`
	ProjectID     uuid.UUID              `json:"project_id"`
	GatewayID     *uuid.UUID             `json:"gateway_id"`
	Gateway       string                 `json:"gateway"`
	Operation     string                 `json:"operation"`
	ReferenceID   string                 `json:"reference_id"`
	TransactionID string                 `json:"transaction_id"`
	OrderID       string                 `json:"order_id"`
	Amount        *float64               `json:"amount"`
	Currency      string                 `json:"currency"`
	Phone         string                 `json:"phone"`
	Description   string                 `json:"description"`
	Status        string                 `json:"status"`
	ErrorCode     string                 `json:"error_code"`
	ErrorMessage  string                 `json:"error_message"`
	RawResponse   map[string]interface{} `json:"raw_response"`
	CreatedAt     time.Time              `json:"created_at"`
	// ARCH-07: ownership, linkage and idempotency.
	UserID              string     `json:"user_id,omitempty"`
	Actor               string     `json:"actor,omitempty"`
	ParentTransactionID *uuid.UUID `json:"parent_transaction_id,omitempty"`
	IdempotencyKey      string     `json:"-"`
}

// ── PaymentLog ────────────────────────────────────────────────────────────────

// PaymentLog is an audit entry for every outbound payment API request.
// Request data is sanitized — credentials are never logged.
type PaymentLog struct {
	ID           uuid.UUID              `json:"id"`
	ProjectID    uuid.UUID              `json:"project_id"`
	Gateway      string                 `json:"gateway"`
	Operation    string                 `json:"operation"`
	Status       string                 `json:"status"`
	RequestData  map[string]interface{} `json:"request_data"`
	ResponseData map[string]interface{} `json:"response_data"`
	DurationMs   int                    `json:"duration_ms"`
	Error        string                 `json:"error"`
	CreatedAt    time.Time              `json:"created_at"`
}

// ── PaymentAnalytics ──────────────────────────────────────────────────────────

// PaymentAnalytics summarizes transaction outcomes for a project.
type PaymentAnalytics struct {
	TotalTransactions int     `json:"total_transactions"`
	TotalRevenue      float64 `json:"total_revenue"`
	Approved          int     `json:"approved"`
	Declined          int     `json:"declined"`
	Failed            int     `json:"failed"`
	Pending           int     `json:"pending"`
	Cancelled         int     `json:"cancelled"`
	Expired           int     `json:"expired"`
	Timeout           int     `json:"timeout"`
	Refunds           int     `json:"refunds"`
	Reversals         int     `json:"reversals"`
}
