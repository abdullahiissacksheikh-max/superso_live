// Package paymentservice implements all business logic for the Payment Gateways module.
//
// The service is the only layer that:
//   - decrypts credentials (using pkg/crypto) before passing them to the WaafiPay client
//   - encrypts credentials before persisting them via the repository
//   - records an audit PaymentLog entry for every outbound API call
package paymentservice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/pkg/crypto"

	waaficlient "superso.io/core/internal/modules/payment/client"
	paymentdto "superso.io/core/internal/modules/payment/dto"
	paymenterrors "superso.io/core/internal/modules/payment/errors"
	paymentmodel "superso.io/core/internal/modules/payment/model"
	paymentrepo "superso.io/core/internal/modules/payment/repository"
)

// PaymentService exposes all operations for the Payment Gateways module.
type PaymentService interface {
	// Gateway configuration
	SaveGateway(ctx context.Context, projectID uuid.UUID, req paymentdto.SaveGatewayRequest) (*paymentmodel.PaymentGateway, error)
	GetGateway(ctx context.Context, projectID uuid.UUID) (*paymentmodel.PaymentGateway, error)
	ListGateways(ctx context.Context, projectID uuid.UUID) ([]*paymentmodel.PaymentGateway, error)
	UpdateGatewayStatus(ctx context.Context, projectID uuid.UUID, req paymentdto.UpdateGatewayStatusRequest) error
	DeleteGateway(ctx context.Context, projectID uuid.UUID) error
	CheckGatewayHealth(ctx context.Context, projectID uuid.UUID) (*paymentmodel.PaymentGateway, error)
	// HPP callback host allowlist (ARCH-07/ARCH-09 owner API).
	GetCallbackHosts(ctx context.Context, projectID uuid.UUID) ([]string, error)
	SetCallbackHosts(ctx context.Context, projectID uuid.UUID, hosts []string) ([]string, error)

	// Direct API operations
	Purchase(ctx context.Context, projectID uuid.UUID, req paymentdto.PurchaseRequest) (*paymentdto.PaymentResult, error)
	Reversal(ctx context.Context, projectID uuid.UUID, req paymentdto.ReversalRequest) (*paymentdto.PaymentResult, error)
	Preauthorize(ctx context.Context, projectID uuid.UUID, req paymentdto.PreauthorizeRequest) (*paymentdto.PaymentResult, error)
	Commit(ctx context.Context, projectID uuid.UUID, req paymentdto.CommitRequest) (*paymentdto.PaymentResult, error)
	Cancel(ctx context.Context, projectID uuid.UUID, req paymentdto.CancelRequest) (*paymentdto.PaymentResult, error)

	// HPP operations
	HPPPurchase(ctx context.Context, projectID uuid.UUID, req paymentdto.HPPPurchaseRequest) (*paymentdto.PaymentResult, error)
	Refund(ctx context.Context, projectID uuid.UUID, req paymentdto.RefundRequest) (*paymentdto.PaymentResult, error)
	TransactionLookup(ctx context.Context, projectID uuid.UUID, req paymentdto.TransactionLookupRequest) (*paymentdto.PaymentResult, error)

	// Transactions
	GetTransaction(ctx context.Context, projectID, id uuid.UUID) (*paymentmodel.PaymentTransaction, error)
	// LocalTransaction finds a transaction recorded in this project by
	// provider transaction id or merchant reference (ARCH-07 ownership).
	LocalTransaction(ctx context.Context, projectID uuid.UUID, referenceID, transactionID string) (*paymentmodel.PaymentTransaction, error)
	ListTransactions(ctx context.Context, projectID uuid.UUID, f paymentdto.TransactionFilter) ([]*paymentmodel.PaymentTransaction, int, error)

	// Logs & Analytics
	ListLogs(ctx context.Context, projectID uuid.UUID, f paymentdto.LogFilter) ([]*paymentmodel.PaymentLog, int, error)
	GetAnalytics(ctx context.Context, projectID uuid.UUID) (*paymentmodel.PaymentAnalytics, error)
}

// ── Implementation ────────────────────────────────────────────────────────────

type paymentService struct {
	repo   paymentrepo.PaymentRepository
	client *waaficlient.Client
	encKey []byte // AES-256 key derived from JWT secret
	// validateURL guards every configured API URL (SSRF / credential
	// leakage). Tests replace it to reach a local test server.
	validateURL func(string) error
}

// New creates a PaymentService.
// jwtSecret is used to derive the AES-256 encryption key for credentials at rest.
func New(repo paymentrepo.PaymentRepository, jwtSecret string) PaymentService {
	return &paymentService{
		repo:   repo,
		client: waaficlient.New(),
		encKey: crypto.DeriveKey(jwtSecret),

		validateURL: waaficlient.ValidateAPIURL,
	}
}

// NewWithURLValidator is New with a replaceable API URL validator. Tests
// use it to reach a local fake provider; production code uses New.
func NewWithURLValidator(repo paymentrepo.PaymentRepository, jwtSecret string, validate func(string) error) PaymentService {
	s := New(repo, jwtSecret).(*paymentService)
	s.validateURL = validate
	return s
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// loadGateway fetches and validates the gateway, then decrypts credentials.
// If requireAPI is true, HasAPICredentials() must be satisfied.
// If requireHPP is true, HasHPPCredentials() must be satisfied.
func (s *paymentService) loadGateway(ctx context.Context, projectID uuid.UUID, requireAPI, requireHPP bool) (*paymentmodel.PaymentGateway, error) {
	gw, err := s.repo.GetGatewayByProject(ctx, projectID, paymentmodel.GatewayWaafipay)
	if err != nil {
		return nil, err
	}
	if gw.Status != paymentmodel.GatewayStatusActive {
		return nil, paymenterrors.ErrGatewayNotActive
	}
	if requireAPI && !gw.HasAPICredentials() {
		return nil, paymenterrors.ErrCredentialsNotSet
	}
	if requireHPP && !gw.HasHPPCredentials() {
		return nil, paymenterrors.ErrHPPCredentialsNotSet
	}
	// A stored URL that is not a WaafiPay https URL (for example saved before
	// validation existed) is never called: credentials would leave for it.
	if s.validateURL(gw.APIURL) != nil {
		return nil, paymenterrors.ErrInvalidAPIURL
	}
	return gw, nil
}

// decryptAPIKey decrypts api_key_encrypted and returns the plaintext key.
func (s *paymentService) decryptAPIKey(gw *paymentmodel.PaymentGateway) (string, error) {
	k, err := crypto.Decrypt(s.encKey, gw.APIKeyEncrypted)
	if err != nil {
		return "", fmt.Errorf("payment: decrypt api_key: %w", err)
	}
	return k, nil
}

// decryptHPPKey decrypts hpp_key_encrypted and returns the plaintext key.
func (s *paymentService) decryptHPPKey(gw *paymentmodel.PaymentGateway) (string, error) {
	k, err := crypto.Decrypt(s.encKey, gw.HPPKeyEncrypted)
	if err != nil {
		return "", fmt.Errorf("payment: decrypt hpp_key: %w", err)
	}
	return k, nil
}

// apiURL returns the effective WaafiPay API endpoint for the gateway.
func apiURL(gw *paymentmodel.PaymentGateway) string {
	if u := strings.TrimSpace(gw.APIURL); u != "" {
		return u
	}
	if gw.Environment == paymentmodel.EnvProduction {
		return "https://api.waafipay.net/asm"
	}
	return "https://sandbox.waafipay.com/asm"
}

// auditLog writes a sanitized PaymentLog entry (no credentials in request_data).
func (s *paymentService) auditLog(ctx context.Context, projectID uuid.UUID, op, status string, reqData, respData map[string]interface{}, dur time.Duration, errMsg string) {
	l := &paymentmodel.PaymentLog{
		ProjectID:    projectID,
		Gateway:      paymentmodel.GatewayWaafipay,
		Operation:    op,
		Status:       status,
		RequestData:  reqData,
		ResponseData: respData,
		DurationMs:   int(dur.Milliseconds()),
		Error:        errMsg,
	}
	if _, err := s.repo.CreateLog(ctx, l); err != nil {
		slog.Error("payment: write audit log", "error", err)
	}
}

// recordTransaction persists a PaymentTransaction to the database.
func (s *paymentService) recordTransaction(ctx context.Context, gw *paymentmodel.PaymentGateway, op string, result *paymentdto.PaymentResult, raw map[string]interface{}) {
	t := &paymentmodel.PaymentTransaction{
		ProjectID:     gw.ProjectID,
		GatewayID:     &gw.ID,
		Gateway:       paymentmodel.GatewayWaafipay,
		Operation:     op,
		ReferenceID:   result.ReferenceID,
		TransactionID: result.TransactionID,
		OrderID:       result.OrderID,
		Amount:        result.Amount,
		Currency:      result.Currency,
		Phone:         result.Phone,
		Description:   result.Description,
		Status:        result.Status,
		RawResponse:   raw,
	}
	if _, err := s.repo.CreateTransaction(ctx, t); err != nil {
		slog.Error("payment: persist transaction", "error", err)
	}
}

// logGatewayRequest logs the fully-resolved gateway configuration immediately
// before a WaafiPay API call, so the exact config used for that call is
// always visible in logs — independent of what the merchant's dashboard
// currently shows, and independent of whether the call ultimately succeeds,
// is declined, or fails at the transport level. Never includes credentials
// (api_key/hpp_key) — only identifiers and business fields.
func logGatewayRequest(projectID uuid.UUID, gw *paymentmodel.PaymentGateway, operation, resolvedCurrency string, extra map[string]interface{}) {
	fields := []interface{}{
		"gateway", paymentmodel.GatewayWaafipay,
		"operation", operation,
		"project_id", projectID,
		"merchant_uid", gw.MerchantUID,
		"environment", gw.Environment,
		"endpoint", apiURL(gw),
		"resolved_currency", resolvedCurrency,
	}
	for k, v := range extra {
		fields = append(fields, k, v)
	}
	slog.Info("payment: waafipay request", fields...)
}

// logGatewayResponse logs the raw WaafiPay response — HTTP status, business
// responseCode/errorCode/responseMsg, and the full params payload — for
// every call regardless of outcome. This is what lets an operator see the
// *actual* reason a transaction was declined instead of only the generic
// "transaction declined by WaafiPay" sentinel message.
func logGatewayResponse(projectID uuid.UUID, operation string, resp *waaficlient.Response, dur time.Duration) {
	slog.Info("payment: waafipay response",
		"gateway", paymentmodel.GatewayWaafipay,
		"operation", operation,
		"project_id", projectID,
		"http_status", resp.HTTPStatus,
		"response_code", resp.ResponseCode,
		"error_code", resp.ErrorCode,
		"response_msg", resp.ResponseMsg,
		"params", resp.Params,
		"duration_ms", dur.Milliseconds(),
	)
}

// waafiRespData merges WaafiPay's top-level responseCode/errorCode/responseMsg/
// httpStatus into a copy of the response params, so the persisted PaymentLog's
// response_data (visible in the Admin Dashboard's log viewer) carries the same
// diagnostic detail as the structured logs, not just the params sub-object.
func waafiRespData(resp *waaficlient.Response) map[string]interface{} {
	data := make(map[string]interface{}, len(resp.Params)+4)
	for k, v := range resp.Params {
		data[k] = v
	}
	data["response_code"] = resp.ResponseCode
	data["error_code"] = resp.ErrorCode
	data["response_msg"] = resp.ResponseMsg
	data["http_status"] = resp.HTTPStatus
	return data
}

// declinedErr wraps the ErrWaafiDeclined sentinel with the actual provider
// response code/error code/message, so the error text itself (surfaced to
// SDK/API callers via mapSDKErr) shows the real decline reason rather than
// only a generic message. errors.Is(err, paymenterrors.ErrWaafiDeclined)
// still matches — %w preserves the wrapped chain.
func declinedErr(resp *waaficlient.Response) error {
	if resp.ErrorCode != "" {
		return fmt.Errorf("%w: responseCode=%s errorCode=%s message=%q",
			paymenterrors.ErrWaafiDeclined, resp.ResponseCode, resp.ErrorCode, resp.ResponseMsg)
	}
	return fmt.Errorf("%w: responseCode=%s message=%q",
		paymenterrors.ErrWaafiDeclined, resp.ResponseCode, resp.ResponseMsg)
}

// resolveCurrency determines the effective currency for a payment operation.
// The backend is the single source of truth for currency — external
// applications are never required to know or send it.
//
// Resolution order:
//  1. requested — the SDK-supplied currency, if present. It is validated as
//     a 3-letter alphabetic ISO 4217 code and normalized to uppercase. SDKs
//     that already send a currency keep working exactly as before.
//  2. gw.Currency — the merchant's configured default currency for this
//     gateway, if the merchant has explicitly set one.
//  3. paymentmodel.DefaultCurrency ("USD") — the global backend default,
//     used only when neither of the above is present.
func resolveCurrency(requested string, gw *paymentmodel.PaymentGateway) (string, error) {
	if requested == "" {
		return gw.ResolveCurrency(""), nil
	}
	normalized := strings.ToUpper(strings.TrimSpace(requested))
	if len(normalized) != 3 {
		return "", paymenterrors.ErrInvalidCurrency
	}
	for _, c := range normalized {
		if c < 'A' || c > 'Z' {
			return "", paymenterrors.ErrInvalidCurrency
		}
	}
	return normalized, nil
}

// waafiStatusToTxStatus interprets a transaction outcome, not just request
// acceptance. WaafiPay documents that responseCode 2001 alone does not prove
// capture/completion. Ambiguous responses keep the reservation held.
func waafiStatusToTxStatus(resp *waaficlient.Response) string {
	if resp == nil || resp.HTTPStatus < 200 || resp.HTTPStatus >= 300 {
		return paymentmodel.TxUnknown
	}
	state := lookupState(resp.Params)
	if resp.IsSuccess() {
		if (resp.ErrorCode != "" && resp.ErrorCode != "0") || state == "" {
			return paymentmodel.TxUnknown
		}
		if state == paymentmodel.TxApproved && (strings.TrimSpace(resp.StringParam("transactionId")) == "" || resp.StringParam("transactionId") == "0") {
			return paymentmodel.TxUnknown
		}
		return state
	}
	// Preserve known rejection/timeout codes, but never interpret a
	// contradictory or malformed state as proof that it is safe to retry.
	status := paymentmodel.TxUnknown
	switch resp.ResponseCode {
	case "5007":
		status = paymentmodel.TxTimeout
	case "5009":
		status = paymentmodel.TxDeclined
	case "5050":
		status = paymentmodel.TxCancelled
	}
	for _, field := range []string{"state", "status", "transactionStatus", "tranStatusDesc"} {
		if _, present := resp.Params[field]; present && state != status {
			return paymentmodel.TxUnknown
		}
	}
	return status
}

// Rejection is determined by the operation outcome as well as request
// processing. A 2001 envelope containing DECLINED must not return a successful
// purchase response. Pending/unknown remain observable without claiming success.
func waafiOperationRejected(resp *waaficlient.Response, status string) bool {
	return !resp.IsSuccess() || isNonChargeFinal(status)
}

// waafiEvidenceMatches rejects any supplied contradictory field. Required
// positive evidence differs by operation: direct purchases expose processed
// amounts; child-operation examples expose reference and new transaction ID.
func waafiEvidenceMatches(params map[string]interface{}, reference, transaction string, amount *float64, currency string, requireReference, requireAmount, requireCurrency bool) bool {
	for field, expected := range map[string]string{"referenceId": reference, "transactionId": transaction, "currency": currency} {
		raw, supplied := params[field]
		required := (field == "referenceId" && requireReference) || (field == "currency" && requireCurrency) || (field == "transactionId" && transaction != "")
		if !supplied {
			if required {
				return false
			}
			continue
		}
		value, ok := raw.(string)
		if !ok || strings.TrimSpace(value) == "" {
			return false
		}
		if expected != "" {
			if field == "currency" {
				if !strings.EqualFold(strings.TrimSpace(value), expected) {
					return false
				}
			} else if value != expected {
				return false
			}
		}
	}
	suppliedAmount := false
	for _, field := range []string{"amount", "txAmount", "tranAmount"} {
		if _, present := params[field]; present {
			suppliedAmount = true
		}
	}
	if suppliedAmount || requireAmount {
		value, ok := lookupAmount(params)
		if !ok || (requireAmount && amount == nil) || (amount != nil && !sameAmount(&value, amount)) {
			return false
		}
	}
	return true
}

func waafiOriginalStatus(resp *waaficlient.Response, row *paymentmodel.PaymentTransaction) string {
	status := waafiStatusToTxStatus(resp)
	if resp == nil || row == nil || !waafiEvidenceMatches(resp.Params, row.ReferenceID, row.TransactionID, row.Amount, row.Currency, status == paymentmodel.TxApproved, status == paymentmodel.TxApproved, false) {
		return paymentmodel.TxUnknown
	}
	return status
}

// A reversal/refund/cancellation may receive a new provider operation ID.
// Preserve parent linkage and validate the child's reference/amount evidence,
// without incorrectly comparing the new child ID to the original charge ID.
func waafiChildStatus(resp *waaficlient.Response, row *paymentmodel.PaymentTransaction) string {
	status := waafiStatusToTxStatus(resp)
	if resp == nil || row == nil || !waafiEvidenceMatches(resp.Params, row.ReferenceID, "", row.Amount, row.Currency, status == paymentmodel.TxApproved, false, false) {
		return paymentmodel.TxUnknown
	}
	return status
}

// waafiHPPSessionStatus preserves the existing HPP session-creation response
// contract. Its approved response denotes a usable page, never a payment;
// HPPPurchase persists that session as pending. Direct operations never use it.
func waafiHPPSessionStatus(resp *waaficlient.Response) string {
	if resp == nil {
		return paymentmodel.TxUnknown
	}
	for _, field := range []string{"state", "status", "transactionStatus", "tranStatusDesc"} {
		if _, present := resp.Params[field]; present {
			return waafiStatusToTxStatus(resp)
		}
	}
	if resp != nil && resp.HTTPStatus >= 200 && resp.HTTPStatus < 300 && resp.IsSuccess() &&
		(resp.ErrorCode == "" || resp.ErrorCode == "0") &&
		resp.StringParam("hppUrl") != "" && resp.StringParam("orderId") != "" {
		return paymentmodel.TxApproved
	}
	return waafiStatusToTxStatus(resp)
}

// ── Gateway configuration ─────────────────────────────────────────────────────

func (s *paymentService) SaveGateway(ctx context.Context, projectID uuid.UUID, req paymentdto.SaveGatewayRequest) (*paymentmodel.PaymentGateway, error) {
	if req.Environment != paymentmodel.EnvSandbox && req.Environment != paymentmodel.EnvProduction {
		req.Environment = paymentmodel.EnvSandbox
	}

	// Encrypt credentials before persisting.
	var apiKeyEnc, hppKeyEnc string
	if req.APIKey != "" {
		enc, err := crypto.Encrypt(s.encKey, req.APIKey)
		if err != nil {
			return nil, fmt.Errorf("payment: encrypt api_key: %w", err)
		}
		apiKeyEnc = enc
	}
	if req.HPPKey != "" {
		enc, err := crypto.Encrypt(s.encKey, req.HPPKey)
		if err != nil {
			return nil, fmt.Errorf("payment: encrypt hpp_key: %w", err)
		}
		hppKeyEnc = enc
	}

	// If the gateway already exists, preserve existing encrypted values when
	// the caller did not supply a new plaintext secret (empty string = no change).
	var storeID string
	if req.StoreID != nil {
		storeID = strings.TrimSpace(*req.StoreID)
	}
	existing, err := s.repo.GetGatewayByProject(ctx, projectID, paymentmodel.GatewayWaafipay)
	if err == nil {
		if storeID == "" {
			storeID = existing.StoreID
		}
		// Gateway exists — only overwrite encrypted fields when new value provided.
		if apiKeyEnc == "" {
			apiKeyEnc = existing.APIKeyEncrypted
		}
		if hppKeyEnc == "" {
			hppKeyEnc = existing.HPPKeyEncrypted
		}
	}

	// Normalize the merchant-configured currency, if supplied. An empty value
	// is a valid, meaningful state — "the merchant has not configured one" —
	// distinct from an invalid one, so it is not defaulted here; resolution
	// to paymentmodel.DefaultCurrency happens at request time.
	req.APIURL = strings.TrimSpace(req.APIURL)
	if s.validateURL(req.APIURL) != nil {
		return nil, paymenterrors.ErrInvalidAPIURL
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency != "" && len(currency) != 3 {
		return nil, paymenterrors.ErrInvalidCurrency
	}

	gw := &paymentmodel.PaymentGateway{
		ProjectID:       projectID,
		Gateway:         paymentmodel.GatewayWaafipay,
		Status:          paymentmodel.GatewayStatusActive,
		Environment:     req.Environment,
		MerchantUID:     req.MerchantUID,
		APIUserID:       req.APIUserID,
		APIKeyEncrypted: apiKeyEnc,
		APIURL:          req.APIURL,
		StoreID:         storeID,
		HPPKeyEncrypted: hppKeyEnc,
		Currency:        currency,
		HealthStatus:    paymentmodel.HealthUnknown,
	}

	saved, err := s.repo.UpsertGateway(ctx, gw)
	if err != nil {
		return nil, fmt.Errorf("payment: save gateway: %w", err)
	}
	// Never expose encrypted keys in the response.
	saved.APIKeyEncrypted = ""
	saved.HPPKeyEncrypted = ""
	return saved, nil
}

func (s *paymentService) GetGateway(ctx context.Context, projectID uuid.UUID) (*paymentmodel.PaymentGateway, error) {
	gw, err := s.repo.GetGatewayByProject(ctx, projectID, paymentmodel.GatewayWaafipay)
	if err != nil {
		return nil, err
	}
	gw.APIKeyEncrypted = ""
	gw.HPPKeyEncrypted = ""
	return gw, nil
}

func (s *paymentService) ListGateways(ctx context.Context, projectID uuid.UUID) ([]*paymentmodel.PaymentGateway, error) {
	gws, err := s.repo.ListGateways(ctx, projectID)
	if err != nil {
		return nil, err
	}
	for _, g := range gws {
		g.APIKeyEncrypted = ""
		g.HPPKeyEncrypted = ""
	}
	return gws, nil
}

func (s *paymentService) UpdateGatewayStatus(ctx context.Context, projectID uuid.UUID, req paymentdto.UpdateGatewayStatusRequest) error {
	if req.Status != paymentmodel.GatewayStatusActive && req.Status != paymentmodel.GatewayStatusInactive {
		return paymenterrors.ErrInvalidGateway
	}
	gw, err := s.repo.GetGatewayByProject(ctx, projectID, paymentmodel.GatewayWaafipay)
	if err != nil {
		return err
	}
	return s.repo.UpdateGatewayStatus(ctx, gw.ID, projectID, req.Status)
}

func (s *paymentService) DeleteGateway(ctx context.Context, projectID uuid.UUID) error {
	gw, err := s.repo.GetGatewayByProject(ctx, projectID, paymentmodel.GatewayWaafipay)
	if err != nil {
		return err
	}
	return s.repo.DeleteGateway(ctx, gw.ID, projectID)
}

// CheckGatewayHealth performs a lightweight transaction lookup to test connectivity.
func (s *paymentService) CheckGatewayHealth(ctx context.Context, projectID uuid.UUID) (*paymentmodel.PaymentGateway, error) {
	gw, err := s.repo.GetGatewayByProject(ctx, projectID, paymentmodel.GatewayWaafipay)
	if err != nil {
		return nil, err
	}

	health, message := s.gatewayHealth(ctx, gw)

	if err := s.repo.UpdateGatewayHealth(ctx, gw.ID, health, message); err != nil {
		slog.Error("payment: update gateway health", "error", err)
	}

	gw.HealthStatus = health
	gw.HealthMessage = message
	gw.APIKeyEncrypted = ""
	gw.HPPKeyEncrypted = ""
	return gw, nil
}

// Health messages. "healthy" is reported only when WaafiPay itself accepted
// the credentials; WaafiPay documents no non-financial Direct API call, so
// Direct-API-only gateways can be checked for configuration and
// reachability but not for credential validity ("unknown").
const (
	healthMsgNoCredentials   = "Not configured: Merchant UID, API User ID and API Key are required."
	healthMsgInvalidURL      = "Invalid API URL: use https://api.waafipay.net/asm or https://sandbox.waafipay.com/asm (or leave it empty for the environment default)."
	healthMsgDecryptFailed   = "Stored credentials could not be decrypted. Re-enter the API key and save."
	healthMsgUnverified      = "WaafiPay is reachable, but the credentials are not verified: WaafiPay has no test call for the Direct API without a transaction. They are checked on the first payment."
	healthMsgVerified        = "Credentials verified with WaafiPay."
	healthMsgHPPOnlyVerified = "HPP credentials verified with WaafiPay. The Direct API key is not verified: WaafiPay has no test call for it without a transaction."
	healthMsgRejected        = "WaafiPay rejected the credentials (invalid API or HPP key)."
	healthMsgUnreachablePref = "WaafiPay is unreachable: "
)

// gatewayHealth classifies a gateway as configuration-invalid, unreachable,
// reachable-but-unverified or verified. It never sends a financial request.
func (s *paymentService) gatewayHealth(ctx context.Context, gw *paymentmodel.PaymentGateway) (string, string) {
	if !gw.HasAPICredentials() && !gw.HasHPPCredentials() {
		return paymentmodel.HealthUnhealthy, healthMsgNoCredentials
	}
	if s.validateURL(gw.APIURL) != nil {
		return paymentmodel.HealthUnhealthy, healthMsgInvalidURL
	}
	endpoint := apiURL(gw)

	if gw.HasHPPCredentials() {
		hppKey, decErr := s.decryptHPPKey(gw)
		if decErr != nil {
			return paymentmodel.HealthUnhealthy, healthMsgDecryptFailed
		}
		// HPP_GETTRANINFO is a read-only lookup: an unknown reference proves
		// the credentials without touching money.
		resp, callErr := s.client.TransactionLookup(ctx, endpoint, waaficlient.TransactionLookupParams{
			MerchantUID: gw.MerchantUID,
			StoreID:     gw.StoreID,
			HPPKey:      hppKey,
			ReferenceID: "health-check-probe",
		})
		switch {
		case callErr != nil:
			return paymentmodel.HealthUnhealthy, healthMsgUnreachablePref + transportReason(callErr)
		case resp.ResponseCode == "2001" || resp.ResponseCode == "2006":
			// The lookup proves the HPP key only. If Direct API credentials
			// are configured too, they remain unverified.
			if gw.APIKeyEncrypted != "" || gw.APIUserID != "" {
				return paymentmodel.HealthUnknown, healthMsgHPPOnlyVerified
			}
			return paymentmodel.HealthHealthy, healthMsgVerified
		case resp.ResponseCode == "5301":
			return paymentmodel.HealthUnhealthy, healthMsgRejected
		default:
			msg := strings.TrimSpace(resp.ResponseMsg)
			if msg == "" {
				msg = fmt.Sprintf("HTTP %d", resp.HTTPStatus)
			}
			return paymentmodel.HealthUnhealthy, "WaafiPay returned an error: " + truncate(msg, 160)
		}
	}

	if _, err := s.decryptAPIKey(gw); err != nil {
		return paymentmodel.HealthUnhealthy, healthMsgDecryptFailed
	}
	if _, err := s.client.Probe(ctx, endpoint); err != nil {
		return paymentmodel.HealthUnhealthy, healthMsgUnreachablePref + transportReason(err)
	}
	return paymentmodel.HealthUnknown, healthMsgUnverified
}

// transportReason is a short, credential-free description of a transport error.
func transportReason(err error) string {
	var nerr net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &nerr) && nerr.Timeout()):
		return "the request timed out."
	case strings.Contains(err.Error(), "no such host"):
		return "the API URL host does not resolve."
	case strings.Contains(strings.ToLower(err.Error()), "certificate") || strings.Contains(err.Error(), "tls"):
		return "the TLS connection failed."
	case strings.Contains(err.Error(), "connection refused"):
		return "the connection was refused."
	default:
		return "the connection failed."
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// ── Purchase ──────────────────────────────────────────────────────────────────

func (s *paymentService) Purchase(ctx context.Context, projectID uuid.UUID, req paymentdto.PurchaseRequest) (*paymentdto.PaymentResult, error) {
	if req.Phone == "" {
		return nil, paymenterrors.ErrMissingPhone
	}
	if !validPaymentAmount(req.Amount) {
		return nil, paymenterrors.ErrInvalidAmount
	}
	if req.ReferenceID == "" {
		return nil, paymenterrors.ErrMissingReference
	}

	gw, err := s.loadGateway(ctx, projectID, true, false)
	if err != nil {
		return nil, err
	}
	currency, err := resolveCurrency(req.Currency, gw)
	if err != nil {
		return nil, err
	}
	apiKey, err := s.decryptAPIKey(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: reserve before the provider call (idempotency, no unrecorded charges).
	row, replay, err := s.reserveOriginal(ctx, gw, paymentmodel.OpPurchase, req.ReferenceID, &paymentmodel.PaymentTransaction{ReferenceID: req.ReferenceID, Amount: &req.Amount, Currency: currency, Phone: req.Phone, Description: req.Description})
	if err != nil {
		return nil, err
	}
	if replay != nil {
		return replay, nil
	}

	logGatewayRequest(projectID, gw, paymentmodel.OpPurchase, currency, map[string]interface{}{
		"account_no": MaskPhone(req.Phone), "amount": req.Amount, "reference_id": req.ReferenceID, "invoice_id": req.InvoiceID,
	})

	start := time.Now()
	resp, callErr := s.client.Purchase(ctx, apiURL(gw), waaficlient.PurchaseParams{
		MerchantUID: gw.MerchantUID,
		APIUserID:   gw.APIUserID,
		APIKey:      apiKey,
		Phone:       req.Phone,
		Amount:      req.Amount,
		Currency:    currency,
		ReferenceID: req.ReferenceID,
		InvoiceID:   req.InvoiceID,
		Description: req.Description,
	})
	dur := time.Since(start)

	// Sanitized request log — no credentials.
	reqData := map[string]interface{}{
		"phone": req.Phone, "amount": req.Amount, "currency": currency,
		"reference_id": req.ReferenceID, "description": req.Description,
	}
	if callErr != nil {
		s.finalizeTimeout(ctx, row, callErr)
		slog.Error("payment: waafipay transport error", "gateway", paymentmodel.GatewayWaafipay, "operation", paymentmodel.OpPurchase, "project_id", projectID, "error", callErr.Error(), "duration_ms", dur.Milliseconds())
		s.auditLog(ctx, projectID, paymentmodel.OpPurchase, paymentmodel.LogError, reqData, nil, dur, callErr.Error())
		return nil, fmt.Errorf("%w: %s", paymenterrors.ErrWaafiAPIError, callErr.Error())
	}
	logGatewayResponse(projectID, paymentmodel.OpPurchase, resp, dur)

	status := waafiOriginalStatus(resp, row)
	result := &paymentdto.PaymentResult{
		Status:               status,
		TransactionID:        resp.StringParam("transactionId"),
		ReferenceID:          req.ReferenceID,
		Amount:               &req.Amount,
		Currency:             currency,
		Phone:                req.Phone,
		Description:          resp.ResponseMsg,
		ProviderResponseCode: resp.ResponseCode,
		ProviderErrorCode:    resp.ErrorCode,
		HTTPStatus:           resp.HTTPStatus,
		Raw:                  resp.Params,
	}

	respData := waafiRespData(resp)
	logStatus, errMsg := paymentmodel.LogSuccess, ""
	if waafiOperationRejected(resp, status) {
		logStatus, errMsg = paymentmodel.LogError, resp.ResponseMsg
	}
	s.auditLog(ctx, projectID, paymentmodel.OpPurchase, logStatus, reqData, respData, dur, errMsg)
	if err := s.finalize(ctx, row, result, respData); err != nil {
		result.Status = paymentmodel.TxUnknown
		return result, err
	}

	if waafiOperationRejected(resp, status) {
		return result, declinedErr(resp)
	}
	return result, nil
}

// ── Reversal ──────────────────────────────────────────────────────────────────

func (s *paymentService) Reversal(ctx context.Context, projectID uuid.UUID, req paymentdto.ReversalRequest) (*paymentdto.PaymentResult, error) {
	if req.TransactionID == "" {
		return nil, paymenterrors.ErrMissingTransaction
	}

	gw, err := s.loadGateway(ctx, projectID, true, false)
	if err != nil {
		return nil, err
	}
	apiKey, err := s.decryptAPIKey(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: the original must exist in this project and be in the right
	// state; the child is reserved under a row lock before the provider call.
	_, row, replay, err := s.reserveChild(ctx, gw, paymentmodel.OpReversal, req.TransactionID, "", []string{paymentmodel.OpPurchase}, nil, paymentrepo.ChildRule{Ceiling: true, CeilingOperations: refundOperations})
	if err != nil {
		return nil, err
	}
	if replay != nil {
		return replay, nil
	}

	logGatewayRequest(projectID, gw, paymentmodel.OpReversal, "", map[string]interface{}{"transaction_id": req.TransactionID})

	start := time.Now()
	resp, callErr := s.client.Reversal(ctx, apiURL(gw), waaficlient.ReversalParams{
		MerchantUID:   gw.MerchantUID,
		APIUserID:     gw.APIUserID,
		APIKey:        apiKey,
		TransactionID: req.TransactionID,
		Description:   req.Description,
	})
	dur := time.Since(start)

	reqData := map[string]interface{}{"transaction_id": req.TransactionID, "description": req.Description}
	if callErr != nil {
		s.finalizeTimeout(ctx, row, callErr)
		slog.Error("payment: waafipay transport error", "gateway", paymentmodel.GatewayWaafipay, "operation", paymentmodel.OpReversal, "project_id", projectID, "error", callErr.Error(), "duration_ms", dur.Milliseconds())
		s.auditLog(ctx, projectID, paymentmodel.OpReversal, paymentmodel.LogError, reqData, nil, dur, callErr.Error())
		return nil, fmt.Errorf("%w: %s", paymenterrors.ErrWaafiAPIError, callErr.Error())
	}
	logGatewayResponse(projectID, paymentmodel.OpReversal, resp, dur)

	status := waafiChildStatus(resp, row)
	result := &paymentdto.PaymentResult{
		Status:               status,
		TransactionID:        resp.StringParam("transactionId"),
		ReferenceID:          row.ReferenceID,
		Description:          resp.ResponseMsg,
		ProviderResponseCode: resp.ResponseCode,
		ProviderErrorCode:    resp.ErrorCode,
		HTTPStatus:           resp.HTTPStatus,
		Raw:                  resp.Params,
	}

	respData := waafiRespData(resp)
	logStatus, errMsg := paymentmodel.LogSuccess, ""
	if waafiOperationRejected(resp, status) {
		logStatus, errMsg = paymentmodel.LogError, resp.ResponseMsg
	}
	s.auditLog(ctx, projectID, paymentmodel.OpReversal, logStatus, reqData, respData, dur, errMsg)
	if err := s.finalize(ctx, row, result, respData); err != nil {
		result.Status = paymentmodel.TxUnknown
		return result, err
	}

	if waafiOperationRejected(resp, status) {
		return result, declinedErr(resp)
	}
	return result, nil
}

// ── Preauthorize ──────────────────────────────────────────────────────────────

func (s *paymentService) Preauthorize(ctx context.Context, projectID uuid.UUID, req paymentdto.PreauthorizeRequest) (*paymentdto.PaymentResult, error) {
	if req.Phone == "" {
		return nil, paymenterrors.ErrMissingPhone
	}
	if !validPaymentAmount(req.Amount) {
		return nil, paymenterrors.ErrInvalidAmount
	}
	if req.ReferenceID == "" {
		return nil, paymenterrors.ErrMissingReference
	}

	gw, err := s.loadGateway(ctx, projectID, true, false)
	if err != nil {
		return nil, err
	}
	currency, err := resolveCurrency(req.Currency, gw)
	if err != nil {
		return nil, err
	}
	apiKey, err := s.decryptAPIKey(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: reserve before the provider call (idempotency, no unrecorded charges).
	row, replay, err := s.reserveOriginal(ctx, gw, paymentmodel.OpPreauthorize, req.ReferenceID, &paymentmodel.PaymentTransaction{ReferenceID: req.ReferenceID, Amount: &req.Amount, Currency: currency, Phone: req.Phone, Description: req.Description})
	if err != nil {
		return nil, err
	}
	if replay != nil {
		return replay, nil
	}

	logGatewayRequest(projectID, gw, paymentmodel.OpPreauthorize, currency, map[string]interface{}{
		"account_no": MaskPhone(req.Phone), "amount": req.Amount, "reference_id": req.ReferenceID,
	})

	start := time.Now()
	resp, callErr := s.client.Preauthorize(ctx, apiURL(gw), waaficlient.PreauthorizeParams{
		MerchantUID: gw.MerchantUID,
		APIUserID:   gw.APIUserID,
		APIKey:      apiKey,
		Phone:       req.Phone,
		Amount:      req.Amount,
		Currency:    currency,
		ReferenceID: req.ReferenceID,
		Description: req.Description,
	})
	dur := time.Since(start)

	reqData := map[string]interface{}{
		"phone": req.Phone, "amount": req.Amount, "currency": currency,
		"reference_id": req.ReferenceID,
	}
	if callErr != nil {
		s.finalizeTimeout(ctx, row, callErr)
		slog.Error("payment: waafipay transport error", "gateway", paymentmodel.GatewayWaafipay, "operation", paymentmodel.OpPreauthorize, "project_id", projectID, "error", callErr.Error(), "duration_ms", dur.Milliseconds())
		s.auditLog(ctx, projectID, paymentmodel.OpPreauthorize, paymentmodel.LogError, reqData, nil, dur, callErr.Error())
		return nil, fmt.Errorf("%w: %s", paymenterrors.ErrWaafiAPIError, callErr.Error())
	}
	logGatewayResponse(projectID, paymentmodel.OpPreauthorize, resp, dur)

	status := waafiOriginalStatus(resp, row)
	result := &paymentdto.PaymentResult{
		Status:               status,
		TransactionID:        resp.StringParam("transactionId"),
		ReferenceID:          req.ReferenceID,
		Amount:               &req.Amount,
		Currency:             currency,
		Phone:                req.Phone,
		Description:          resp.ResponseMsg,
		ProviderResponseCode: resp.ResponseCode,
		ProviderErrorCode:    resp.ErrorCode,
		HTTPStatus:           resp.HTTPStatus,
		Raw:                  resp.Params,
	}

	respData := waafiRespData(resp)
	logStatus, errMsg := paymentmodel.LogSuccess, ""
	if waafiOperationRejected(resp, status) {
		logStatus, errMsg = paymentmodel.LogError, resp.ResponseMsg
	}
	s.auditLog(ctx, projectID, paymentmodel.OpPreauthorize, logStatus, reqData, respData, dur, errMsg)
	if err := s.finalize(ctx, row, result, respData); err != nil {
		result.Status = paymentmodel.TxUnknown
		return result, err
	}

	if waafiOperationRejected(resp, status) {
		return result, declinedErr(resp)
	}
	return result, nil
}

// ── Commit ────────────────────────────────────────────────────────────────────

func (s *paymentService) Commit(ctx context.Context, projectID uuid.UUID, req paymentdto.CommitRequest) (*paymentdto.PaymentResult, error) {
	if req.TransactionID == "" {
		return nil, paymenterrors.ErrMissingTransaction
	}

	gw, err := s.loadGateway(ctx, projectID, true, false)
	if err != nil {
		return nil, err
	}
	apiKey, err := s.decryptAPIKey(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: the original must exist in this project and be in the right
	// state; the child is reserved under a row lock before the provider call.
	_, row, replay, err := s.reserveChild(ctx, gw, paymentmodel.OpCommit, req.TransactionID, "", []string{paymentmodel.OpPreauthorize}, nil, paymentrepo.ChildRule{ExclusiveOperations: []string{paymentmodel.OpCommit, paymentmodel.OpCancel}})
	if err != nil {
		return nil, err
	}
	if replay != nil {
		return replay, nil
	}

	logGatewayRequest(projectID, gw, paymentmodel.OpCommit, "", map[string]interface{}{"transaction_id": req.TransactionID})

	start := time.Now()
	resp, callErr := s.client.Commit(ctx, apiURL(gw), waaficlient.CommitParams{
		MerchantUID:   gw.MerchantUID,
		APIUserID:     gw.APIUserID,
		APIKey:        apiKey,
		TransactionID: req.TransactionID,
		Description:   req.Description,
	})
	dur := time.Since(start)

	reqData := map[string]interface{}{"transaction_id": req.TransactionID}
	if callErr != nil {
		s.finalizeTimeout(ctx, row, callErr)
		slog.Error("payment: waafipay transport error", "gateway", paymentmodel.GatewayWaafipay, "operation", paymentmodel.OpCommit, "project_id", projectID, "error", callErr.Error(), "duration_ms", dur.Milliseconds())
		s.auditLog(ctx, projectID, paymentmodel.OpCommit, paymentmodel.LogError, reqData, nil, dur, callErr.Error())
		return nil, fmt.Errorf("%w: %s", paymenterrors.ErrWaafiAPIError, callErr.Error())
	}
	logGatewayResponse(projectID, paymentmodel.OpCommit, resp, dur)

	status := waafiChildStatus(resp, row)
	result := &paymentdto.PaymentResult{
		Status:               status,
		TransactionID:        resp.StringParam("transactionId"),
		ReferenceID:          row.ReferenceID,
		Description:          resp.ResponseMsg,
		ProviderResponseCode: resp.ResponseCode,
		ProviderErrorCode:    resp.ErrorCode,
		HTTPStatus:           resp.HTTPStatus,
		Raw:                  resp.Params,
	}

	respData := waafiRespData(resp)
	logStatus, errMsg := paymentmodel.LogSuccess, ""
	if waafiOperationRejected(resp, status) {
		logStatus, errMsg = paymentmodel.LogError, resp.ResponseMsg
	}
	s.auditLog(ctx, projectID, paymentmodel.OpCommit, logStatus, reqData, respData, dur, errMsg)
	if err := s.finalize(ctx, row, result, respData); err != nil {
		result.Status = paymentmodel.TxUnknown
		return result, err
	}

	if waafiOperationRejected(resp, status) {
		return result, declinedErr(resp)
	}
	return result, nil
}

// ── Cancel ────────────────────────────────────────────────────────────────────

func (s *paymentService) Cancel(ctx context.Context, projectID uuid.UUID, req paymentdto.CancelRequest) (*paymentdto.PaymentResult, error) {
	if req.TransactionID == "" {
		return nil, paymenterrors.ErrMissingTransaction
	}

	gw, err := s.loadGateway(ctx, projectID, true, false)
	if err != nil {
		return nil, err
	}
	apiKey, err := s.decryptAPIKey(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: the original must exist in this project and be in the right
	// state; the child is reserved under a row lock before the provider call.
	_, row, replay, err := s.reserveChild(ctx, gw, paymentmodel.OpCancel, req.TransactionID, "", []string{paymentmodel.OpPreauthorize}, nil, paymentrepo.ChildRule{ExclusiveOperations: []string{paymentmodel.OpCommit, paymentmodel.OpCancel}})
	if err != nil {
		return nil, err
	}
	if replay != nil {
		return replay, nil
	}

	logGatewayRequest(projectID, gw, paymentmodel.OpCancel, "", map[string]interface{}{"transaction_id": req.TransactionID})

	start := time.Now()
	resp, callErr := s.client.Cancel(ctx, apiURL(gw), waaficlient.CancelParams{
		MerchantUID:   gw.MerchantUID,
		APIUserID:     gw.APIUserID,
		APIKey:        apiKey,
		TransactionID: req.TransactionID,
		Description:   req.Description,
	})
	dur := time.Since(start)

	reqData := map[string]interface{}{"transaction_id": req.TransactionID}
	if callErr != nil {
		s.finalizeTimeout(ctx, row, callErr)
		slog.Error("payment: waafipay transport error", "gateway", paymentmodel.GatewayWaafipay, "operation", paymentmodel.OpCancel, "project_id", projectID, "error", callErr.Error(), "duration_ms", dur.Milliseconds())
		s.auditLog(ctx, projectID, paymentmodel.OpCancel, paymentmodel.LogError, reqData, nil, dur, callErr.Error())
		return nil, fmt.Errorf("%w: %s", paymenterrors.ErrWaafiAPIError, callErr.Error())
	}
	logGatewayResponse(projectID, paymentmodel.OpCancel, resp, dur)

	status := waafiChildStatus(resp, row)
	result := &paymentdto.PaymentResult{
		Status:               status,
		TransactionID:        resp.StringParam("transactionId"),
		ReferenceID:          row.ReferenceID,
		Description:          resp.ResponseMsg,
		ProviderResponseCode: resp.ResponseCode,
		ProviderErrorCode:    resp.ErrorCode,
		HTTPStatus:           resp.HTTPStatus,
		Raw:                  resp.Params,
	}

	respData := waafiRespData(resp)
	logStatus, errMsg := paymentmodel.LogSuccess, ""
	if waafiOperationRejected(resp, status) {
		logStatus, errMsg = paymentmodel.LogError, resp.ResponseMsg
	}
	s.auditLog(ctx, projectID, paymentmodel.OpCancel, logStatus, reqData, respData, dur, errMsg)
	if err := s.finalize(ctx, row, result, respData); err != nil {
		result.Status = paymentmodel.TxUnknown
		return result, err
	}

	if waafiOperationRejected(resp, status) {
		return result, declinedErr(resp)
	}
	return result, nil
}

// ── HPP Purchase ──────────────────────────────────────────────────────────────

func (s *paymentService) HPPPurchase(ctx context.Context, projectID uuid.UUID, req paymentdto.HPPPurchaseRequest) (*paymentdto.PaymentResult, error) {
	if !validPaymentAmount(req.Amount) {
		return nil, paymenterrors.ErrInvalidAmount
	}
	if req.ReferenceID == "" {
		return nil, paymenterrors.ErrMissingReference
	}

	gw, err := s.loadGateway(ctx, projectID, false, true)
	if err != nil {
		return nil, err
	}
	currency, err := resolveCurrency(req.Currency, gw)
	if err != nil {
		return nil, err
	}
	hppKey, err := s.decryptHPPKey(gw)
	if err != nil {
		return nil, err
	}

	if err := s.validateCallbackURLs(ctx, gw, req.SuccessCallbackURL, req.FailureCallbackURL); err != nil {
		return nil, err
	}
	// ARCH-07: reserve before the provider call (idempotency, no unrecorded charges).
	row, replay, err := s.reserveOriginal(ctx, gw, paymentmodel.OpHPPPurchase, req.ReferenceID, &paymentmodel.PaymentTransaction{ReferenceID: req.ReferenceID, Amount: &req.Amount, Currency: currency, Phone: req.Phone, Description: req.Description})
	if err != nil {
		return nil, err
	}
	if replay != nil {
		return replay, nil
	}

	logGatewayRequest(projectID, gw, paymentmodel.OpHPPPurchase, currency, map[string]interface{}{
		"account_no": MaskPhone(req.Phone), "amount": req.Amount, "reference_id": req.ReferenceID,
	})

	start := time.Now()
	resp, callErr := s.client.HPPPurchase(ctx, apiURL(gw), waaficlient.HPPPurchaseParams{
		MerchantUID:        gw.MerchantUID,
		StoreID:            gw.StoreID,
		HPPKey:             hppKey,
		Phone:              req.Phone,
		Amount:             req.Amount,
		Currency:           currency,
		ReferenceID:        req.ReferenceID,
		Description:        req.Description,
		SuccessCallbackURL: req.SuccessCallbackURL,
		FailureCallbackURL: req.FailureCallbackURL,
	})
	dur := time.Since(start)

	reqData := map[string]interface{}{
		"phone": req.Phone, "amount": req.Amount, "currency": currency,
		"reference_id": req.ReferenceID,
	}
	if callErr != nil {
		s.finalizeTimeout(ctx, row, callErr)
		slog.Error("payment: waafipay transport error", "gateway", paymentmodel.GatewayWaafipay, "operation", paymentmodel.OpHPPPurchase, "project_id", projectID, "error", callErr.Error(), "duration_ms", dur.Milliseconds())
		s.auditLog(ctx, projectID, paymentmodel.OpHPPPurchase, paymentmodel.LogError, reqData, nil, dur, callErr.Error())
		return nil, fmt.Errorf("%w: %s", paymenterrors.ErrWaafiAPIError, callErr.Error())
	}
	logGatewayResponse(projectID, paymentmodel.OpHPPPurchase, resp, dur)

	status := waafiHPPSessionStatus(resp)
	result := &paymentdto.PaymentResult{
		Status:               status,
		ReferenceID:          req.ReferenceID,
		OrderID:              resp.StringParam("orderId"),
		Amount:               &req.Amount,
		Currency:             currency,
		Phone:                req.Phone,
		HPPUrl:               resp.StringParam("hppUrl"),
		DirectLink:           resp.StringParam("directPaymentLink"),
		Description:          resp.ResponseMsg,
		ProviderResponseCode: resp.ResponseCode,
		ProviderErrorCode:    resp.ErrorCode,
		HTTPStatus:           resp.HTTPStatus,
		Raw:                  resp.Params,
	}

	respData := waafiRespData(resp)
	logStatus, errMsg := paymentmodel.LogSuccess, ""
	if waafiOperationRejected(resp, status) {
		logStatus, errMsg = paymentmodel.LogError, resp.ResponseMsg
	}
	s.auditLog(ctx, projectID, paymentmodel.OpHPPPurchase, logStatus, reqData, respData, dur, errMsg)
	// ARCH-07: a created HPP session is not a payment. The row stays pending
	// (with the page URL for replays) until a status lookup reports the
	// customer's outcome; refunds need an approved original.
	stored := *result
	if stored.Status == paymentmodel.TxApproved {
		stored.Status = "pending"
	}
	if err := s.finalize(ctx, row, &stored, respData); err != nil {
		result.Status = paymentmodel.TxUnknown
		return result, err
	}

	if waafiOperationRejected(resp, status) {
		return result, declinedErr(resp)
	}
	return result, nil
}

// ── Refund ────────────────────────────────────────────────────────────────────

func (s *paymentService) Refund(ctx context.Context, projectID uuid.UUID, req paymentdto.RefundRequest) (*paymentdto.PaymentResult, error) {
	if !validPaymentAmount(req.Amount) {
		return nil, paymenterrors.ErrInvalidAmount
	}
	if req.TransactionID == "" && req.ReferenceID == "" {
		return nil, paymenterrors.ErrMissingTransaction
	}

	gw, err := s.loadGateway(ctx, projectID, false, true)
	if err != nil {
		return nil, err
	}
	hppKey, err := s.decryptHPPKey(gw)
	if err != nil {
		return nil, err
	}

	// ARCH-07: the original must exist in this project and be in the right
	// state; the child is reserved under a row lock before the provider call.
	orig, row, replay, err := s.reserveChild(ctx, gw, paymentmodel.OpHPPRefund, req.TransactionID, req.ReferenceID, []string{paymentmodel.OpHPPPurchase, paymentmodel.OpPurchase}, &req.Amount, paymentrepo.ChildRule{Ceiling: true, CeilingOperations: refundOperations})
	if err != nil {
		return nil, err
	}
	if replay != nil {
		return replay, nil
	}
	// Send the original's identifiers to the provider, not the request's
	// (the local check may have matched on one of them only).
	req.TransactionID, req.ReferenceID = orig.TransactionID, orig.ReferenceID

	logGatewayRequest(projectID, gw, paymentmodel.OpHPPRefund, "", map[string]interface{}{
		"transaction_id": req.TransactionID, "reference_id": req.ReferenceID, "amount": req.Amount,
	})

	start := time.Now()
	resp, callErr := s.client.HPPRefund(ctx, apiURL(gw), waaficlient.HPPRefundParams{
		MerchantUID:   gw.MerchantUID,
		StoreID:       gw.StoreID,
		HPPKey:        hppKey,
		TransactionID: req.TransactionID,
		ReferenceID:   req.ReferenceID,
		Amount:        req.Amount,
		Description:   req.Description,
	})
	dur := time.Since(start)

	reqData := map[string]interface{}{
		"transaction_id": req.TransactionID, "reference_id": req.ReferenceID,
		"amount": req.Amount,
	}
	if callErr != nil {
		s.finalizeTimeout(ctx, row, callErr)
		slog.Error("payment: waafipay transport error", "gateway", paymentmodel.GatewayWaafipay, "operation", paymentmodel.OpHPPRefund, "project_id", projectID, "error", callErr.Error(), "duration_ms", dur.Milliseconds())
		s.auditLog(ctx, projectID, paymentmodel.OpHPPRefund, paymentmodel.LogError, reqData, nil, dur, callErr.Error())
		return nil, fmt.Errorf("%w: %s", paymenterrors.ErrWaafiAPIError, callErr.Error())
	}
	logGatewayResponse(projectID, paymentmodel.OpHPPRefund, resp, dur)

	status := waafiChildStatus(resp, row)
	result := &paymentdto.PaymentResult{
		Status:               status,
		TransactionID:        resp.StringParam("transactionId"),
		ReferenceID:          row.ReferenceID,
		Amount:               &req.Amount,
		Description:          resp.ResponseMsg,
		ProviderResponseCode: resp.ResponseCode,
		ProviderErrorCode:    resp.ErrorCode,
		HTTPStatus:           resp.HTTPStatus,
		Raw:                  resp.Params,
	}

	respData := waafiRespData(resp)
	logStatus, errMsg := paymentmodel.LogSuccess, ""
	if waafiOperationRejected(resp, status) {
		logStatus, errMsg = paymentmodel.LogError, resp.ResponseMsg
	}
	s.auditLog(ctx, projectID, paymentmodel.OpHPPRefund, logStatus, reqData, respData, dur, errMsg)
	if err := s.finalize(ctx, row, result, respData); err != nil {
		result.Status = paymentmodel.TxUnknown
		return result, err
	}

	if waafiOperationRejected(resp, status) {
		return result, declinedErr(resp)
	}
	return result, nil
}

// ── Transaction Lookup ────────────────────────────────────────────────────────

func (s *paymentService) TransactionLookup(ctx context.Context, projectID uuid.UUID, req paymentdto.TransactionLookupRequest) (*paymentdto.PaymentResult, error) {
	if req.ReferenceID == "" && req.TransactionID == "" {
		return nil, paymenterrors.ErrMissingTransaction
	}

	local, localErr := s.LocalTransaction(ctx, projectID, req.ReferenceID, req.TransactionID)
	if localErr != nil && !errors.Is(localErr, paymenterrors.ErrTransactionNotFound) {
		return nil, paymenterrors.ErrPersistence
	}
	if localErr == nil && local != nil && ((req.ReferenceID != "" && req.ReferenceID != local.ReferenceID) || (req.TransactionID != "" && req.TransactionID != local.TransactionID)) {
		return nil, paymenterrors.ErrTransactionNotFound
	}
	if (localErr != nil || local == nil) && !metaFrom(ctx).Trusted {
		return nil, paymenterrors.ErrTransactionNotFound
	}

	gw, err := s.loadGateway(ctx, projectID, false, true)
	if err != nil {
		return nil, err
	}
	hppKey, err := s.decryptHPPKey(gw)
	if err != nil {
		return nil, err
	}

	logGatewayRequest(projectID, gw, paymentmodel.OpTransactionLookup, "", map[string]interface{}{
		"reference_id": req.ReferenceID, "transaction_id": req.TransactionID,
	})

	start := time.Now()
	resp, callErr := s.client.TransactionLookup(ctx, apiURL(gw), waaficlient.TransactionLookupParams{
		MerchantUID:   gw.MerchantUID,
		StoreID:       gw.StoreID,
		HPPKey:        hppKey,
		ReferenceID:   req.ReferenceID,
		TransactionID: req.TransactionID,
	})
	dur := time.Since(start)

	reqData := map[string]interface{}{"reference_id": req.ReferenceID, "transaction_id": req.TransactionID}
	if callErr != nil {
		slog.Error("payment: waafipay transport error", "gateway", paymentmodel.GatewayWaafipay, "operation", paymentmodel.OpTransactionLookup, "project_id", projectID, "error", callErr.Error(), "duration_ms", dur.Milliseconds())
		s.auditLog(ctx, projectID, paymentmodel.OpTransactionLookup, paymentmodel.LogError, reqData, nil, dur, callErr.Error())
		return nil, fmt.Errorf("%w: %s", paymenterrors.ErrWaafiAPIError, callErr.Error())
	}
	logGatewayResponse(projectID, paymentmodel.OpTransactionLookup, resp, dur)

	status := waafiStatusToTxStatus(resp)
	if !resp.IsSuccess() {
		status = paymentmodel.TxUnknown
	}
	if !waafiEvidenceMatches(resp.Params, req.ReferenceID, req.TransactionID, nil, "", true, false, false) {
		status = paymentmodel.TxUnknown
	}
	if local != nil && !waafiEvidenceMatches(resp.Params, local.ReferenceID, local.TransactionID, local.Amount, local.Currency, true, true, true) {
		status = paymentmodel.TxUnknown
	}

	result := &paymentdto.PaymentResult{
		Status:               status,
		TransactionID:        resp.StringParam("transactionId"),
		ReferenceID:          req.ReferenceID,
		Description:          resp.ResponseMsg,
		ProviderResponseCode: resp.ResponseCode,
		ProviderErrorCode:    resp.ErrorCode,
		HTTPStatus:           resp.HTTPStatus,
		Raw:                  resp.Params,
	}

	respData := waafiRespData(resp)
	s.auditLog(ctx, projectID, paymentmodel.OpTransactionLookup, paymentmodel.LogSuccess, reqData, respData, dur, "")
	return result, nil
}

// ── Transactions ──────────────────────────────────────────────────────────────

func (s *paymentService) GetTransaction(ctx context.Context, projectID, id uuid.UUID) (*paymentmodel.PaymentTransaction, error) {
	return s.repo.GetTransactionByID(ctx, id, projectID)
}

func (s *paymentService) ListTransactions(ctx context.Context, projectID uuid.UUID, f paymentdto.TransactionFilter) ([]*paymentmodel.PaymentTransaction, int, error) {
	if f.Limit <= 0 {
		f.Limit = 20
	}
	return s.repo.ListTransactions(ctx, projectID, f.Operation, f.Status, f.Limit, f.Offset)
}

// ── Logs & Analytics ──────────────────────────────────────────────────────────

func (s *paymentService) ListLogs(ctx context.Context, projectID uuid.UUID, f paymentdto.LogFilter) ([]*paymentmodel.PaymentLog, int, error) {
	if f.Limit <= 0 {
		f.Limit = 20
	}
	return s.repo.ListLogs(ctx, projectID, f.Operation, f.Status, f.Limit, f.Offset)
}

func (s *paymentService) GetAnalytics(ctx context.Context, projectID uuid.UUID) (*paymentmodel.PaymentAnalytics, error) {
	return s.repo.GetAnalytics(ctx, projectID)
}

// ── Helpers ───────────────────────────────────────────────────────────────────
