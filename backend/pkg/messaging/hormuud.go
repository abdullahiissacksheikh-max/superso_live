package messaging

// Hormuud SMS gateway, implemented from the official SMS API documentation
// (business.hormuud.com/Documentation.pdf, read 2026-12-07):
//   POST /token            form: grant_type=password, username, password -> access_token
//   POST /api/SendSMS      Bearer, JSON {mobile, message[, senderid]}
//   POST /api/sms/Send     Basic auth, same body
// Response: {ResponseCode, ResponseMessage, Data{MessageID, Details{TotalSMS}}}.
// Documented codes: 200 success, 201 authentication failed, 203 invalid sender
// ID, 204 zero balance, 205 insufficient balance, 206 too many message parts,
// 207 wrong mobile number, 500 unknown error.
// The PDF documents no balance endpoint; none is called here.
// This adapter never retries a send: an ambiguous outcome is reported as
// ErrHormuudUncertain so the caller keeps the credit reservation uncertain.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// HormuudAuthType selects the documented authentication flow.
type HormuudAuthType string

const (
	HormuudAuthBearer HormuudAuthType = "bearer_token"
	HormuudAuthBasic  HormuudAuthType = "basic_auth"
)

// DefaultHormuudBaseURL is the documented API host.
var DefaultHormuudBaseURL = "https://smsapi.hormuud.com" // replaced only by tests

var (
	// ErrHormuudNotReady is kept for callers that reported the old disabled state.
	ErrHormuudNotReady             = errors.New("HORMUUD_DELIVERY_NOT_READY")
	ErrHormuudAuthFailed           = errors.New("HORMUUD_AUTHENTICATION_FAILED")
	ErrHormuudInvalidSender        = errors.New("HORMUUD_INVALID_SENDER_ID")
	ErrHormuudZeroBalance          = errors.New("HORMUUD_ZERO_BALANCE")
	ErrHormuudInsufficientBalance  = errors.New("HORMUUD_INSUFFICIENT_BALANCE")
	ErrHormuudTooManyParts         = errors.New("HORMUUD_MESSAGE_PARTS_EXCEEDED")
	ErrHormuudWrongMobile          = errors.New("HORMUUD_WRONG_MOBILE_NUMBER")
	ErrHormuudRejected             = errors.New("HORMUUD_REJECTED")
	ErrHormuudUncertain            = errors.New("HORMUUD_OUTCOME_UNCERTAIN")
	ErrHormuudVerifyUnsupported    = errors.New("HORMUUD_VERIFY_UNSUPPORTED_FOR_BASIC_AUTH")
	ErrHormuudIncompleteCredential = errors.New("HORMUUD_CREDENTIALS_INCOMPLETE")
)

// IsDefinitiveHormuudFailure reports whether the gateway definitively did not
// accept the message, so a credit reservation can be released.
func IsDefinitiveHormuudFailure(err error) bool {
	for _, e := range []error{ErrHormuudAuthFailed, ErrHormuudInvalidSender, ErrHormuudZeroBalance,
		ErrHormuudInsufficientBalance, ErrHormuudTooManyParts, ErrHormuudWrongMobile, ErrHormuudIncompleteCredential} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

var hormuudCodes = map[string]error{
	"201": ErrHormuudAuthFailed, "203": ErrHormuudInvalidSender, "204": ErrHormuudZeroBalance,
	"205": ErrHormuudInsufficientBalance, "206": ErrHormuudTooManyParts, "207": ErrHormuudWrongMobile,
}

type hormuudToken struct {
	value   string
	expires time.Time
}

// Tokens are cached per base URL and username, never logged or persisted.
var hormuudTokens sync.Map

type HormuudAdapter struct {
	username, password, senderID string
	// validity is kept for configuration compatibility but is no longer sent
	// (PLAT-02): the dashboard "default validity" setting has no effect.
	validity int
	authType HormuudAuthType
	// BaseURL and Client may be replaced in tests.
	BaseURL string
	Client  *http.Client
}

func NewHormuudAdapter(username, password, senderID string, defaultValidity int, authType HormuudAuthType) *HormuudAdapter {
	if authType == "" {
		authType = HormuudAuthBearer
	}
	if defaultValidity < 0 {
		defaultValidity = 0
	}
	return &HormuudAdapter{username: username, password: password, senderID: senderID, validity: defaultValidity,
		authType: authType, BaseURL: DefaultHormuudBaseURL, Client: &http.Client{Timeout: 20 * time.Second}}
}

func (h *HormuudAdapter) Name() string { return "hormuud" }

func (h *HormuudAdapter) client() *http.Client {
	c := *h.Client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &c
}

// cacheKey binds a cached token to the exact credentials, so a token is never
// reused for a different password (another project or a rotated secret).
func (h *HormuudAdapter) cacheKey() string {
	sum := sha256.Sum256([]byte(h.BaseURL + "\x00" + h.username + "\x00" + h.password))
	return hex.EncodeToString(sum[:])
}

// token returns a cached bearer token or exchanges the credentials for one.
func (h *HormuudAdapter) token(ctx context.Context, fresh bool) (string, error) {
	if !fresh {
		if v, ok := hormuudTokens.Load(h.cacheKey()); ok {
			if t := v.(hormuudToken); time.Now().Before(t.expires) {
				return t.value, nil
			}
		}
	}
	form := url.Values{"grant_type": {"password"}, "username": {h.username}, "password": {h.password}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(h.BaseURL, "/")+"/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := h.client().Do(req)
	if err != nil {
		return "", fmt.Errorf("hormuud token request: %w", err)
	}
	defer resp.Body.Close()
	var body struct {
		AccessToken string      `json:"access_token"`
		ExpiresIn   json.Number `json:"expires_in"`
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized {
		return "", ErrHormuudAuthFailed
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(raw, &body) != nil || body.AccessToken == "" {
		return "", fmt.Errorf("%w: token endpoint returned HTTP %d", ErrHormuudRejected, resp.StatusCode)
	}
	ttl := 30 * time.Minute
	if n, err := body.ExpiresIn.Int64(); err == nil && n > 120 {
		ttl = time.Duration(n-60) * time.Second
	}
	hormuudTokens.Store(h.cacheKey(), hormuudToken{value: body.AccessToken, expires: time.Now().Add(ttl)})
	return body.AccessToken, nil
}

// VerifyCredentials checks the bearer credentials with the token endpoint only.
// It never sends an SMS. Basic auth has no documented check without sending.
func (h *HormuudAdapter) VerifyCredentials(ctx context.Context) error {
	if h.username == "" || h.password == "" {
		return ErrHormuudIncompleteCredential
	}
	if h.authType == HormuudAuthBasic {
		return ErrHormuudVerifyUnsupported
	}
	_, err := h.token(ctx, true)
	return err
}

// HormuudMobile converts the E.164 number accepted by the public API to the
// form sent to the gateway. The documentation's only working send example
// (Documentation.pdf, "Send Sms example", HTTP 200) uses the 9-digit Somali
// national number without country code or trunk prefix ("61xxxxxxx"), so a
// +252 number is sent as its national significant number. Production sends
// with the full 252… form were refused with the undocumented ResponseCode 209
// (PLAT-02, 2026-12-07). Other countries are not documented; they keep the
// international digits.
func HormuudMobile(to string) (string, bool) {
	d := strings.TrimPrefix(strings.TrimSpace(to), "+")
	if len(d) < 7 || len(d) > 15 || strings.Trim(d, "0123456789") != "" {
		return "", false
	}
	if national, ok := strings.CutPrefix(d, "252"); ok {
		if len(national) != 9 || national[0] == '0' {
			return "", false
		}
		return national, true
	}
	return d, true
}

// EstimateSMSParts estimates billable parts: GSM-7 160/153, otherwise UCS-2 70/67.
// The gateway's reported TotalSMS is authoritative after a send.
func EstimateSMSParts(body string) int {
	gsm := true
	for _, r := range body {
		if r > 0x7E || (r < 0x20 && r != '\n' && r != '\r') {
			gsm = false
			break
		}
	}
	// GSM-7 extension characters take two units each.
	n := len(body) + strings.Count(body, "[") + strings.Count(body, "]") + strings.Count(body, "{") +
		strings.Count(body, "}") + strings.Count(body, "\\") + strings.Count(body, "^") + strings.Count(body, "~") + strings.Count(body, "|")
	single, multi := 160, 153
	if !gsm {
		n = utf8.RuneCountInString(body)
		single, multi = 70, 67
	}
	if n <= single {
		return 1
	}
	return (n + multi - 1) / multi
}

type hormuudResponse struct {
	ResponseCode    json.RawMessage `json:"ResponseCode"`
	ResponseMessage string          `json:"ResponseMessage"`
	Data            struct {
		MessageID string `json:"MessageID"`
		Details   struct {
			TotalSMS int `json:"TotalSMS"`
		} `json:"Details"`
	} `json:"Data"`
}

func (r hormuudResponse) code() string {
	s := strings.Trim(strings.TrimSpace(string(r.ResponseCode)), `"`)
	return strings.TrimSpace(s)
}

// Send performs exactly one gateway request. The body is the request verified
// to deliver in Production (PLAT-02 direct probe, 2026-12-07): mobile in the
// national form, message, and senderid only when one is configured. The
// documented optional fields refid (delivery-report reference; Superso does not
// consume Hormuud delivery reports) and validity (Superso enforces OTP expiry
// itself) are not sent: requests that carried them were refused with code 209.
// Duplicate-send protection uses Superso's own request id (credit ledger),
// never a provider field.
func (h *HormuudAdapter) Send(ctx context.Context, msg SMSMessage) (SMSSendResult, error) {
	fail := func(err error) (SMSSendResult, error) {
		return SMSSendResult{Status: "failed", Error: err.Error()}, err
	}
	if h.username == "" || h.password == "" {
		return fail(ErrHormuudIncompleteCredential)
	}
	mobile, ok := HormuudMobile(msg.To)
	if !ok {
		return fail(ErrHormuudWrongMobile)
	}
	sender := h.senderID
	if msg.From != "" {
		sender = msg.From
	}
	body := map[string]any{"mobile": mobile, "message": msg.Body}
	if sender != "" {
		body["senderid"] = sender
	}
	payload, _ := json.Marshal(body)
	endpoint := "/api/SendSMS"
	var auth string
	if h.authType == HormuudAuthBasic {
		endpoint = "/api/sms/Send"
		auth = "Basic " + basicAuth(h.username, h.password)
	} else {
		tok, err := h.token(ctx, false)
		if err != nil {
			if errors.Is(err, ErrHormuudAuthFailed) {
				return fail(err)
			}
			// No SMS request was made, so nothing was charged.
			return fail(fmt.Errorf("%w: %v", ErrHormuudRejected, err))
		}
		auth = "Bearer " + tok
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(h.BaseURL, "/")+endpoint, bytes.NewReader(payload))
	if err != nil {
		return fail(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", auth)
	resp, err := h.client().Do(req)
	if err != nil {
		// The request may have reached the gateway: never resend automatically.
		return fail(fmt.Errorf("%w: %v", ErrHormuudUncertain, err))
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode == http.StatusUnauthorized {
		hormuudTokens.Delete(h.cacheKey())
		return fail(ErrHormuudAuthFailed)
	}
	var r hormuudResponse
	if json.Unmarshal(raw, &r) != nil || r.code() == "" {
		if resp.StatusCode >= 500 {
			return fail(fmt.Errorf("%w: HTTP %d", ErrHormuudUncertain, resp.StatusCode))
		}
		return fail(fmt.Errorf("%w: unreadable response, HTTP %d", ErrHormuudUncertain, resp.StatusCode))
	}
	code := r.code()
	if code == "200" {
		parts := r.Data.Details.TotalSMS
		if r.Data.MessageID == "" {
			return SMSSendResult{Status: "sent", Parts: parts}, nil
		}
		return SMSSendResult{MessageID: r.Data.MessageID, Status: "sent", Parts: parts}, nil
	}
	// The gateway's ResponseMessage explains a refusal; it is kept (numbers
	// redacted, length bounded) so an undocumented code can be diagnosed.
	reason := ""
	if m := sanitizeProviderText(redactBodyTokens(r.ResponseMessage, msg.Body)); m != "" {
		reason = ": " + strconv.Quote(m)
	}
	if known, ok := hormuudCodes[code]; ok {
		if known == ErrHormuudAuthFailed {
			hormuudTokens.Delete(h.cacheKey())
		}
		return fail(fmt.Errorf("%w%s", known, reason))
	}
	// 500 "Unknown Error" or an undocumented code: charging is not established.
	return fail(fmt.Errorf("%w: response code %s%s", ErrHormuudUncertain, strconv.Quote(code), reason))
}

// redactBodyTokens removes any code-like word of the sent message (4+
// characters, uppercase letters and digits, as OTP codes of every configured
// format are) from provider text, so an echoed body never stores a code.
func redactBodyTokens(text, body string) string {
	for _, w := range strings.FieldsFunc(body, func(r rune) bool {
		return !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if len(w) >= 4 && strings.Trim(w, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") == "" {
			text = strings.ReplaceAll(text, w, "<redacted>")
		}
	}
	return text
}

func basicAuth(user, pass string) string {
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
}
