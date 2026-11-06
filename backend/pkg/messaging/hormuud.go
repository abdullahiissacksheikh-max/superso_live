package messaging

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Hormuud SMS gateway endpoint.
// Replace with the actual production URL when confirmed with the Hormuud integration team.
const hormuudSMSURL = "https://smsapi.hormuud.com/api/SendSMS"

// HormuudAuthType controls how credentials are sent to the gateway.
type HormuudAuthType string

const (
	HormuudAuthBearer HormuudAuthType = "bearer_token"
	HormuudAuthBasic  HormuudAuthType = "basic_auth"
)

// HormuudAdapter sends SMS via the Hormuud SMS gateway.
// Hormuud is a Somali telecom provider supporting transactional and marketing SMS.
type HormuudAdapter struct {
	username        string
	password        string
	senderID        string
	defaultValidity int // TTL in seconds
	authType        HormuudAuthType
	client          *http.Client
}

// NewHormuudAdapter constructs a ready-to-use Hormuud SMS adapter.
// username, password required. senderID optional. authType defaults to bearer_token.
func NewHormuudAdapter(username, password, senderID string, defaultValidity int, authType HormuudAuthType) *HormuudAdapter {
	if authType == "" {
		authType = HormuudAuthBearer
	}
	if defaultValidity <= 0 {
		defaultValidity = 3600
	}
	return &HormuudAdapter{
		username:        username,
		password:        password,
		senderID:        senderID,
		defaultValidity: defaultValidity,
		authType:        authType,
		client:          &http.Client{Timeout: 15 * time.Second},
	}
}

// Name returns the canonical provider identifier.
func (h *HormuudAdapter) Name() string { return "hormuud" }

// Send dispatches a single SMS via the Hormuud gateway and returns the result.
func (h *HormuudAdapter) Send(ctx context.Context, msg SMSMessage) (SMSSendResult, error) {
	senderID := h.senderID
	if senderID == "" {
		senderID = msg.From
	}

	payload := map[string]interface{}{
		"senderid": senderID,
		"mobile":   msg.To,
		"message":  msg.Body,
		"validity": h.defaultValidity,
	}
	payloadBytes, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, hormuudSMSURL, strings.NewReader(string(payloadBytes)))
	if err != nil {
		return SMSSendResult{Status: "failed", Error: err.Error()}, fmt.Errorf("hormuud: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Attach credentials per auth type.
	switch h.authType {
	case HormuudAuthBasic:
		creds := base64.StdEncoding.EncodeToString([]byte(h.username + ":" + h.password))
		req.Header.Set("Authorization", "Basic "+creds)
	default: // bearer_token — obtain a token via username/password first
		token, err := h.fetchBearerToken(ctx)
		if err != nil {
			return SMSSendResult{Status: "failed", Error: "auth failed: " + err.Error()},
				fmt.Errorf("hormuud: fetch token: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return SMSSendResult{Status: "failed", Error: err.Error()}, fmt.Errorf("hormuud: http: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errMsg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body))
		return SMSSendResult{Status: "failed", Error: errMsg}, fmt.Errorf("hormuud: %s", errMsg)
	}

	var result struct {
		Status    int    `json:"status"`
		MessageID string `json:"messageId"`
		Message   string `json:"message"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return SMSSendResult{Status: "failed", Error: "invalid response"}, fmt.Errorf("hormuud: parse: %w", err)
	}

	if result.Status == 200 || result.Status == 0 {
		return SMSSendResult{MessageID: result.MessageID, Status: "sent"}, nil
	}
	return SMSSendResult{MessageID: result.MessageID, Status: "failed", Error: result.Message}, nil
}

// fetchBearerToken authenticates with the Hormuud gateway and returns a short-lived token.
// In production this should be cached with a TTL to avoid re-authenticating on every send.
func (h *HormuudAdapter) fetchBearerToken(ctx context.Context) (string, error) {
	const tokenURL = "https://smsapi.hormuud.com/token"

	payload := "grant_type=password&username=" + h.username + "&password=" + h.password
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := h.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return "", fmt.Errorf("parse token response: %w", err)
	}
	if tok.AccessToken == "" {
		return "", fmt.Errorf("empty access_token in response")
	}
	return tok.AccessToken, nil
}
