// Package waaficlient provides a thread-safe HTTP client for the WaafiPay API.
//
// The client implements the WaafiPay operations used by the Superso payment service:
//
//   - Purchase          (API_PURCHASE)
//   - Reversal          (API_REVERSAL)
//   - PreAuthorize      (API_PREAUTHORIZE)
//   - Commit            (API_PREAUTHORIZE_COMMIT)
//   - Cancel            (API_PREAUTHORIZE_CANCEL)
//   - HPP Purchase      (HPP_PURCHASE)
//   - HPP Refund        (HPP_REFUNDPURCHASE)
//   - Transaction Lookup(HPP_GETTRANINFO)
//
// Credentials are passed per-call — the client holds no secrets.
package waaficlient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Client is a stateless, thread-safe WaafiPay HTTP client.
type Client struct {
	http *http.Client
}

// New creates a Client with a 30-second timeout. Redirects are never
// followed: a WaafiPay endpoint does not redirect, and following one could
// send a request to a host that was not validated (SSRF).
func New() *Client {
	return &Client{
		http: &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// allowedHosts are WaafiPay's documented API hosts (production and sandbox,
// docs.waafipay.com/api-introduction). A configured API URL must be https on
// one of them, so a project setting can never point the server, or the
// merchant credentials it sends, at another host.
var allowedHosts = map[string]bool{"api.waafipay.net": true, "sandbox.waafipay.com": true}

// ErrInvalidAPIURL is returned for an API URL that is not an https WaafiPay URL.
var ErrInvalidAPIURL = errors.New("API URL must be https://api.waafipay.net/... or https://sandbox.waafipay.com/...")

// ValidateAPIURL checks a configured WaafiPay API URL. Empty means "use the
// environment default" and is valid.
func ValidateAPIURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" || u.RawQuery != "" || u.Fragment != "" {
		return ErrInvalidAPIURL
	}
	if p := u.Port(); p != "" && p != "443" {
		return ErrInvalidAPIURL
	}
	if allowedHosts[strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")] {
		return nil
	}
	return ErrInvalidAPIURL
}

// Probe checks that apiURL answers over HTTPS. It sends a plain GET with no
// credentials and no payment payload; any HTTP status proves DNS, TLS and
// reachability. It does not verify credentials.
func (c *Client) Probe(ctx context.Context, apiURL string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return 0, fmt.Errorf("waafipay: build probe: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode, nil
}

// ── Wire format ───────────────────────────────────────────────────────────────

// waafiEnvelope is the standard request wrapper for every WaafiPay API call.
type waafiEnvelope struct {
	SchemaVersion string      `json:"schemaVersion"`
	RequestID     string      `json:"requestId"`
	Timestamp     string      `json:"timestamp"`
	ChannelName   string      `json:"channelName"`
	ServiceName   string      `json:"serviceName"`
	ServiceParams interface{} `json:"serviceParams"`
}

// Response is the standard response wrapper returned by every WaafiPay API call.
type Response struct {
	SchemaVersion string                 `json:"schemaVersion"`
	Timestamp     string                 `json:"timestamp"`
	ResponseID    string                 `json:"responseId"`
	ResponseCode  string                 `json:"responseCode"`
	ErrorCode     string                 `json:"errorCode"`
	ResponseMsg   string                 `json:"responseMsg"`
	Params        map[string]interface{} `json:"params"`

	// HTTPStatus is the raw HTTP status code of the underlying response. Not
	// part of WaafiPay's JSON envelope — populated by the transport layer so
	// callers can distinguish "WaafiPay declined the transaction" (HTTP 200
	// with a business responseCode) from "the HTTP call itself failed"
	// (non-2xx). Excluded from JSON since it's transport metadata, not part
	// of the WaafiPay wire format.
	HTTPStatus int `json:"-"`
	// RawBody is the exact response bytes WaafiPay returned, kept verbatim
	// for diagnostic logging even when JSON-unmarshaling into the typed
	// fields above succeeds — lets operators see anything WaafiPay returns
	// that this struct doesn't explicitly model.
	RawBody string `json:"-"`
}

// IsSuccess returns true when responseCode is "2001" (RCS_SUCCESS).
func (r *Response) IsSuccess() bool {
	return r.ResponseCode == "2001"
}

// StringParam safely returns a string value from the Params map.
func (r *Response) StringParam(key string) string {
	if r.Params == nil {
		return ""
	}
	if v, ok := r.Params[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// redactedKeys are serviceParams fields that must never appear in logs.
var redactedKeys = map[string]bool{
	"apiKey": true,
	"hppKey": true,
}

// redactEnvelope returns a copy of env with any credential field inside
// ServiceParams replaced by a placeholder, so it is safe to log verbatim.
// Only the top-level serviceParams map is redacted — every call site in
// this package builds serviceParams as a flat map[string]interface{}, so a
// shallow copy is sufficient and preserves the exact structure/field names
// WaafiPay actually received for comparison against their spec.
func redactEnvelope(env waafiEnvelope) waafiEnvelope {
	m, ok := env.ServiceParams.(map[string]interface{})
	if !ok {
		return env
	}
	redacted := make(map[string]interface{}, len(m))
	for k, v := range m {
		if redactedKeys[k] {
			redacted[k] = "***REDACTED***"
			continue
		}
		redacted[k] = v
	}
	if pi, ok := m["payerInfo"].(map[string]interface{}); ok {
		cp := make(map[string]interface{}, len(pi))
		for k, v := range pi {
			cp[k] = v
		}
		if acc, ok := cp["accountNo"].(string); ok {
			cp["accountNo"] = maskDigits(acc)
		}
		redacted["payerInfo"] = cp
	}
	env.ServiceParams = redacted
	return env
}

// maskDigits keeps the last three characters of a wallet number (ARCH-07:
// no full phone numbers in logs).
func maskDigits(v string) string {
	if len(v) <= 3 {
		return strings.Repeat("*", len(v))
	}
	return strings.Repeat("*", len(v)-3) + v[len(v)-3:]
}

// accountNoInJSON matches wallet/account numbers in provider response bodies.
var accountNoInJSON = regexp.MustCompile(`("(?:accountNo|payerId|customerMobile|msisdn)"\s*:\s*")([^"]*)(")`)

// maskAccountNumbers masks wallet numbers inside a raw JSON body for logging.
func maskAccountNumbers(body string) string {
	return accountNoInJSON.ReplaceAllStringFunc(body, func(m string) string {
		parts := accountNoInJSON.FindStringSubmatch(m)
		return parts[1] + maskDigits(parts[2]) + parts[3]
	})
}

// ── Internal call helper ──────────────────────────────────────────────────────

func (c *Client) call(ctx context.Context, apiURL, serviceName string, params interface{}) (*Response, error) {
	env := waafiEnvelope{
		SchemaVersion: "1.0",
		RequestID:     uuid.New().String(),
		// WaafiPay's documented timestamp format is "YYYY-MM-DD HH:mm:ss.SSS"
		// (a space separator, millisecond precision, no "T", no timezone
		// designator) — e.g. "2024-11-05 09:04:44.741" per docs.waafipay.com's
		// own request examples. The previous format ("2006-01-02T15:04:05",
		// ISO8601-style with a literal "T" and no fractional seconds) did not
		// match this and is the confirmed cause of WaafiPay's generic
		// responseCode=5001/errorCode=E10101 ("server encountered an error
		// processing the request") — a malformed-envelope rejection, not a
		// business decline.
		Timestamp:     time.Now().UTC().Format("2006-01-02 15:04:05.000"),
		ChannelName:   "WEB",
		ServiceName:   serviceName,
		ServiceParams: params,
	}

	b, err := json.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("waafipay: marshal request: %w", err)
	}

	// Log the exact outbound payload, with credential fields redacted, so
	// the literal request WaafiPay receives is always inspectable — this is
	// what let us catch the timestamp-format mismatch (see Timestamp comment
	// above) that a business-level audit log alone would never have shown,
	// since it only reported the resolved business fields, not the raw wire
	// envelope actually serialized and sent.
	if redactedBody, marshalErr := json.Marshal(redactEnvelope(env)); marshalErr == nil {
		slog.Info("waafipay: outbound request",
			"service_name", serviceName,
			"endpoint", apiURL,
			"payload", string(redactedBody),
		)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("waafipay: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("waafipay: http transport: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("waafipay: read body: %w", err)
	}

	slog.Info("waafipay: raw response",
		"service_name", serviceName,
		"endpoint", apiURL,
		"http_status", resp.StatusCode,
		"body", maskAccountNumbers(string(raw)),
	)

	var result Response
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("waafipay: unmarshal response (status %d): %w", resp.StatusCode, err)
	}
	result.HTTPStatus = resp.StatusCode
	result.RawBody = string(raw)

	return &result, nil
}

// ── Purchase ──────────────────────────────────────────────────────────────────

// PurchaseParams are the call-time parameters for API_PURCHASE.
type PurchaseParams struct {
	MerchantUID string
	APIUserID   string
	APIKey      string
	Phone       string
	Amount      float64
	Currency    string
	ReferenceID string
	InvoiceID   string
	Description string
}

// Purchase charges the payer's wallet account.
func (c *Client) Purchase(ctx context.Context, apiURL string, p PurchaseParams) (*Response, error) {
	params := map[string]interface{}{
		"merchantUid":   p.MerchantUID,
		"apiUserId":     p.APIUserID,
		"apiKey":        p.APIKey,
		"paymentMethod": "MWALLET_ACCOUNT",
		"payerInfo":     map[string]interface{}{"accountNo": p.Phone},
		"transactionInfo": map[string]interface{}{
			"referenceId": p.ReferenceID,
			"invoiceId":   p.InvoiceID,
			"amount":      fmt.Sprintf("%.2f", p.Amount),
			"currency":    p.Currency,
			"description": p.Description,
		},
	}
	return c.call(ctx, apiURL, "API_PURCHASE", params)
}

// ── Reversal ──────────────────────────────────────────────────────────────────

// ReversalParams are the call-time parameters for API_REVERSAL.
type ReversalParams struct {
	MerchantUID   string
	APIUserID     string
	APIKey        string
	TransactionID string
	Description   string
}

// Reversal reverses a purchase that has not yet settled (within 24 hours).
func (c *Client) Reversal(ctx context.Context, apiURL string, p ReversalParams) (*Response, error) {
	params := map[string]interface{}{
		"merchantUid":   p.MerchantUID,
		"apiUserId":     p.APIUserID,
		"apiKey":        p.APIKey,
		"transactionId": p.TransactionID,
		"description":   p.Description,
	}
	return c.call(ctx, apiURL, "API_REVERSAL", params)
}

// ── PreAuthorize ──────────────────────────────────────────────────────────────

// PreauthorizeParams are the call-time parameters for API_PREAUTHORIZE.
type PreauthorizeParams struct {
	MerchantUID string
	APIUserID   string
	APIKey      string
	Phone       string
	Amount      float64
	Currency    string
	ReferenceID string
	Description string
}

// Preauthorize reserves funds on the payer's account without deducting them.
func (c *Client) Preauthorize(ctx context.Context, apiURL string, p PreauthorizeParams) (*Response, error) {
	params := map[string]interface{}{
		"merchantUid":   p.MerchantUID,
		"apiUserId":     p.APIUserID,
		"apiKey":        p.APIKey,
		"paymentMethod": "MWALLET_ACCOUNT",
		"payerInfo":     map[string]interface{}{"accountNo": p.Phone},
		"transactionInfo": map[string]interface{}{
			"referenceId": p.ReferenceID,
			"amount":      fmt.Sprintf("%.2f", p.Amount),
			"currency":    p.Currency,
			"description": p.Description,
		},
	}
	return c.call(ctx, apiURL, "API_PREAUTHORIZE", params)
}

// ── Commit ────────────────────────────────────────────────────────────────────

// CommitParams are the call-time parameters for API_PREAUTHORIZE_COMMIT.
type CommitParams struct {
	MerchantUID   string
	APIUserID     string
	APIKey        string
	TransactionID string
	Description   string
}

// Commit finalizes a preauthorized transaction, capturing the reserved funds.
func (c *Client) Commit(ctx context.Context, apiURL string, p CommitParams) (*Response, error) {
	params := map[string]interface{}{
		"merchantUid":   p.MerchantUID,
		"apiUserId":     p.APIUserID,
		"apiKey":        p.APIKey,
		"transactionId": p.TransactionID,
		"description":   p.Description,
	}
	return c.call(ctx, apiURL, "API_PREAUTHORIZE_COMMIT", params)
}

// ── Cancel ────────────────────────────────────────────────────────────────────

// CancelParams are the call-time parameters for API_PREAUTHORIZE_CANCEL.
type CancelParams struct {
	MerchantUID   string
	APIUserID     string
	APIKey        string
	TransactionID string
	Description   string
}

// Cancel releases a preauthorized hold, returning the funds to the customer.
func (c *Client) Cancel(ctx context.Context, apiURL string, p CancelParams) (*Response, error) {
	params := map[string]interface{}{
		"merchantUid":   p.MerchantUID,
		"apiUserId":     p.APIUserID,
		"apiKey":        p.APIKey,
		"transactionId": p.TransactionID,
		"description":   p.Description,
	}
	return c.call(ctx, apiURL, "API_PREAUTHORIZE_CANCEL", params)
}

// ── HPP Purchase ──────────────────────────────────────────────────────────────

// HPPPurchaseParams are the call-time parameters for HPP_PURCHASE.
type HPPPurchaseParams struct {
	MerchantUID        string
	StoreID            string
	HPPKey             string
	Phone              string
	Amount             float64
	Currency           string
	ReferenceID        string
	Description        string
	SuccessCallbackURL string
	FailureCallbackURL string
}

// HPPPurchase creates a Hosted Payment Page session.
// Returns hppUrl, directPaymentLink, orderId, referenceId in Params.
func (c *Client) HPPPurchase(ctx context.Context, apiURL string, p HPPPurchaseParams) (*Response, error) {
	params := map[string]interface{}{
		"merchantUid":           p.MerchantUID,
		"storeId":               p.StoreID,
		"hppKey":                p.HPPKey,
		"paymentMethod":         "MWALLET_ACCOUNT",
		"hppSuccessCallbackUrl": p.SuccessCallbackURL,
		"hppFailureCallbackUrl": p.FailureCallbackURL,
		"hppRespDataFormat":     1,
		"payerInfo":             map[string]interface{}{"subscriptionId": p.Phone},
		"transactionInfo": map[string]interface{}{
			"referenceId": p.ReferenceID,
			"amount":      fmt.Sprintf("%.2f", p.Amount),
			"currency":    p.Currency,
			"description": p.Description,
		},
	}
	return c.call(ctx, apiURL, "HPP_PURCHASE", params)
}

// ── HPP Refund ────────────────────────────────────────────────────────────────

// HPPRefundParams are the call-time parameters for HPP_REFUNDPURCHASE.
// Supports both full and partial refunds.
type HPPRefundParams struct {
	MerchantUID   string
	StoreID       string
	HPPKey        string
	TransactionID string
	ReferenceID   string
	Amount        float64
	Description   string
}

// HPPRefund refunds a previously completed HPP transaction.
func (c *Client) HPPRefund(ctx context.Context, apiURL string, p HPPRefundParams) (*Response, error) {
	params := map[string]interface{}{
		"merchantUid":   p.MerchantUID,
		"storeId":       p.StoreID,
		"hppKey":        p.HPPKey,
		"transactionId": p.TransactionID,
		"amount":        fmt.Sprintf("%.2f", p.Amount),
		"description":   p.Description,
	}
	if p.ReferenceID != "" {
		params["referenceId"] = p.ReferenceID
	}
	return c.call(ctx, apiURL, "HPP_REFUNDPURCHASE", params)
}

// ── Transaction Lookup ────────────────────────────────────────────────────────

// TransactionLookupParams are the call-time parameters for HPP_GETTRANINFO.
type TransactionLookupParams struct {
	MerchantUID   string
	StoreID       string
	HPPKey        string
	ReferenceID   string // use one of reference_id or transaction_id
	TransactionID string
}

// TransactionLookup fetches the status and details of a transaction.
func (c *Client) TransactionLookup(ctx context.Context, apiURL string, p TransactionLookupParams) (*Response, error) {
	params := map[string]interface{}{
		"merchantUid": p.MerchantUID,
		"storeId":     p.StoreID,
		"hppKey":      p.HPPKey,
	}
	if p.ReferenceID != "" {
		params["referenceId"] = p.ReferenceID
	}
	if p.TransactionID != "" {
		params["transactionId"] = p.TransactionID
	}
	return c.call(ctx, apiURL, "HPP_GETTRANINFO", params)
}
