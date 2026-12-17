package service

// Africa's Talking Voice carrier adapter for outbound SIP call legs (F12-SIP).
//
// Activation: set AFRICAS_TALKING_API_KEY, AFRICAS_TALKING_USERNAME, and
// AFRICAS_TALKING_CALLER_ID in the environment. Provider name in DialOut must
// be "africastalking".
//
// This connector only admits an explicitly enabled sandbox account.
// Production dialing remains disabled until remote teardown is qualified.
//
// Webhook registration: configure the AT Voice dashboard to POST call events to
// /internal/sip/africastalking/webhook (handled by HandleATSipWebhook).
//
// AT call lifecycle:
//   DialOut → AT POST /voice/call → state: dialing (carrier_ref = AT sessionId)
//   AT webhook → Ringing → ringing
//   AT webhook → Active  → connected
//   AT webhook → Completed/Failed → ended/failed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
	"time"

	"github.com/google/uuid"
)

const (
	atVoiceEndpoint = "https://voice.africastalking.com/call"
	// AT Voice sandbox uses the same endpoint as production. Sandbox mode
	// is activated by using sandbox credentials (username="sandbox" and
	// the sandbox API key from the AT sandbox environment), not a separate URL.
	atVoiceSandboxEndpoint = "https://voice.africastalking.com/call"
	atHTTPTimeout          = 15 * time.Second
)

// ATVoiceConfig holds Africa's Talking Voice API credentials loaded from env.
type ATVoiceConfig struct {
	APIKey   string
	Username string
	CallerID string // E.164 sender number registered with AT
	Sandbox  bool
}

func loadATVoiceConfig() ATVoiceConfig {
	return ATVoiceConfig{
		APIKey:   os.Getenv("AFRICAS_TALKING_API_KEY"),
		Username: os.Getenv("AFRICAS_TALKING_USERNAME"),
		CallerID: os.Getenv("AFRICAS_TALKING_CALLER_ID"),
		Sandbox:  strings.EqualFold(os.Getenv("AFRICAS_TALKING_SANDBOX"), "true"),
	}
}

// IsATConfigured returns true when Africa's Talking Voice credentials are present.
func (c ATVoiceConfig) IsConfigured() bool {
	return c.APIKey != "" && c.Username != ""
}

// The carrier has no separate sandbox URL: only the account named "sandbox"
// places no real call.
func (c ATVoiceConfig) isSandboxAccount() bool { return strings.EqualFold(c.Username, "sandbox") }

// atVoiceEndpointURL returns the correct endpoint (live vs. sandbox).
func (c ATVoiceConfig) endpointURL() string {
	if c.Sandbox {
		return atVoiceSandboxEndpoint
	}
	return atVoiceEndpoint
}

// DialViaAfricasTalkingExported is the exported version for integration testing.
// Production callers should use dialViaAfricasTalking (internal).
var DialViaAfricasTalkingExported = dialViaAfricasTalking

// dialViaAfricasTalking initiates an outbound voice call and returns the AT sessionId.
func dialViaAfricasTalking(ctx context.Context, cfg ATVoiceConfig, to string) (sessionID string, err error) {
	if !cfg.Sandbox || !cfg.isSandboxAccount() || !cfg.IsConfigured() || !e164Re.MatchString(to) {
		return "", fmt.Errorf("at voice: sandbox mode needs the sandbox account; refusing to place a real call")
	}
	form := url.Values{}
	form.Set("username", cfg.Username)
	form.Set("to", to)
	if cfg.CallerID != "" {
		form.Set("from", cfg.CallerID)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.endpointURL(),
		strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("at voice: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("apiKey", cfg.APIKey)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: atHTTPTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("at voice: http: %w", err)
	}
	defer resp.Body.Close()

	return acceptedDial(resp, to)
}

func acceptedDial(resp *http.Response, to string) (string, error) {
	const maxResponse = 64 << 10
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("at voice: API error %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil || len(body) > maxResponse {
		return "", fmt.Errorf("at voice: incomplete or oversized response")
	}
	var atResp struct {
		Status  string `json:"status"`
		Entries []struct {
			Status      string `json:"status"`
			PhoneNumber string `json:"phoneNumber"`
			SessionID   string `json:"sessionId"`
		} `json:"entries"`
	}
	if json.Unmarshal(body, &atResp) != nil || atResp.Status != "Success" || len(atResp.Entries) != 1 {
		return "", fmt.Errorf("at voice: no unique dial acknowledgement")
	}
	entry := atResp.Entries[0]
	if entry.PhoneNumber != to || !validCarrierRef(entry.SessionID) || (entry.Status != "Queued" && entry.Status != "Success") {
		return "", fmt.Errorf("at voice: unconfirmed destination or session")
	}
	return entry.SessionID, nil
}

func validCarrierRef(ref string) bool {
	if len(ref) == 0 || len(ref) > 256 {
		return false
	}
	for _, c := range ref {
		if c < 33 || c > 126 {
			return false
		}
	}
	return true
}

// ATSipWebhookEvent maps Africa's Talking Voice webhook fields to our SIP state machine.
type ATSipWebhookEvent struct {
	CallSessionState  string `form:"callSessionState"` // Ringing | Active | Completed | CallEnded | Failed | ...
	SessionID         string `form:"sessionId"`        // AT sessionId (= carrier_ref)
	Direction         string `form:"direction"`
	CallerNumber      string `form:"callerNumber"`
	DestinationNumber string `form:"destinationNumber"`
	IsActive          string `form:"isActive"`
}

// MapATEventToSIPEvent converts AT's callSessionState string to our canonical SIP event name.
func MapATEventToSIPEvent(state string) string {
	switch strings.ToLower(state) {
	case "ringing":
		return "ringing"
	case "active":
		return "connected"
	case "completed", "callended":
		return "ended"
	case "failed", "rejected", "busy", "noanswer":
		return "failed"
	default:
		return ""
	}
}

// HandleATSipWebhook processes an Africa's Talking voice webhook and routes it
// to the SIP state machine. The leg is looked up by carrier_ref = AT sessionId.
// Called from the HTTP handler at /internal/sip/africastalking/webhook.
func (s *MediaServices) HandleATSipWebhook(ctx context.Context, evt ATSipWebhookEvent) error {
	if !validCarrierRef(evt.SessionID) {
		return mediaerr.New(mediaerr.CodeInvalidRequest, "invalid carrier session")
	}
	sipEvent := MapATEventToSIPEvent(evt.CallSessionState)
	if sipEvent == "" {
		return nil
	}

	// Resolve our internal leg ID from carrier_ref = AT sessionId.
	leg, err := s.store.GetSipLegByCarrierRef(ctx, evt.SessionID)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			return internal(err, "resolve carrier session")
		}
		return nil // Unknown callbacks cannot change state.
	}
	if evt.Direction != "" && !strings.EqualFold(evt.Direction, string(leg.Direction)) || evt.DestinationNumber != "" && evt.DestinationNumber != leg.PhoneNumber {
		return mediaerr.New(mediaerr.CodeInvalidRequest, "carrier callback does not match call")
	}
	return s.HandleSipWebhook(ctx, leg.ID, sipEvent, evt.SessionID)
}

// DialOutViaAfricasTalking is the carrier-wired variant of DialOut.
// It creates the leg record then asynchronously initiates the AT call.
// If the carrier refuses the call, the leg is marked failed.
func (s *MediaServices) DialOutViaAfricasTalking(ctx context.Context, legID uuid.UUID, phoneNumber string, cfg ATVoiceConfig) {
	atCtx, cancel := context.WithTimeout(ctx, atHTTPTimeout+5*time.Second)
	defer cancel()

	sessionID, err := dialViaAfricasTalking(atCtx, cfg, phoneNumber)
	if err != nil {
		slog.Error("at voice: dial failed",
			"leg_id", legID)
		if _, updErr := s.store.UpdateSipLegState(ctx, legID, model.SipLegStateFailed, nil); updErr != nil {
			slog.Error("at voice: cannot mark leg failed", "leg_id", legID)
		}
		return
	}
	if err := s.store.SetSipLegCarrierRef(ctx, legID, sessionID); err != nil {
		slog.Error("at voice: session binding failed", "leg_id", legID)
		return
	}
	// The setter intentionally ignores a delayed response on a terminal leg.
	// Check the unique mapping before recording a successful acknowledgement.
	bound, err := s.store.GetSipLegByCarrierRef(ctx, sessionID)
	if err != nil || bound.ID != legID {
		slog.Warn("at voice: late or ambiguous acknowledgement", "leg_id", legID)
		return
	}
	slog.Info("at voice: sandbox call acknowledged", "leg_id", legID)
}
