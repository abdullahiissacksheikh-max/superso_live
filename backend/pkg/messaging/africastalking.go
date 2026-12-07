package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const africasTalkingSMSURL = "https://api.africastalking.com/version1/messaging"

// AfricasTalkingSandboxURL is Africa's Talking's free sandbox. The provider
// reserves the username "sandbox" for it; sandbox messages are not delivered
// or charged.
const AfricasTalkingSandboxURL = "https://api.sandbox.africastalking.com/version1/messaging"

// AfricasTalkingEndpoint picks the sandbox for the reserved sandbox username.
func AfricasTalkingEndpoint(username string) string {
	if username == "sandbox" {
		return AfricasTalkingSandboxURL
	}
	return africasTalkingSMSURL
}

// AfricasTalkingAdapter sends SMS via the Africa's Talking HTTP API.
type AfricasTalkingAdapter struct {
	apiKey   string
	username string
	senderID string
	client   *http.Client
}

// NewAfricasTalkingAdapter constructs a ready-to-use Africa's Talking SMS adapter.
// apiKey and username are required. senderID is optional (may be empty).
func NewAfricasTalkingAdapter(apiKey, username, senderID string) *AfricasTalkingAdapter {
	return &AfricasTalkingAdapter{
		apiKey:   apiKey,
		username: username,
		senderID: senderID,
		client:   &http.Client{Timeout: 15 * time.Second},
	}
}

// Name returns the canonical provider identifier.
func (a *AfricasTalkingAdapter) Name() string { return "africastalking" }

// Send dispatches a single SMS via Africa's Talking and returns the result.
func (a *AfricasTalkingAdapter) Send(ctx context.Context, msg SMSMessage) (SMSSendResult, error) {
	form := url.Values{}
	form.Set("username", a.username)
	form.Set("to", msg.To)
	form.Set("message", msg.Body)
	if a.senderID != "" {
		form.Set("from", a.senderID)
	} else if msg.From != "" {
		form.Set("from", msg.From)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, AfricasTalkingEndpoint(a.username), strings.NewReader(form.Encode()))
	if err != nil {
		return SMSSendResult{Status: "failed", Error: err.Error()}, fmt.Errorf("africastalking: build request: %w", err)
	}
	req.Header.Set("apiKey", a.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.client.Do(req)
	if err != nil {
		return SMSSendResult{Status: "failed", Error: err.Error()}, fmt.Errorf("africastalking: http: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errMsg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, sanitizeProviderText(string(body)))
		return SMSSendResult{Status: "failed", Error: errMsg}, fmt.Errorf("africastalking: %s", errMsg)
	}

	// Parse Africa's Talking envelope response.
	var envelope struct {
		SMSMessageData struct {
			// Message explains a rejection such as "InvalidSenderId" when no
			// recipient was accepted.
			Message    string `json:"Message"`
			Recipients []struct {
				Number    string `json:"number"`
				MessageID string `json:"messageId"`
				Status    string `json:"status"`
			} `json:"Recipients"`
		} `json:"SMSMessageData"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return SMSSendResult{Status: "failed", Error: "invalid response"}, fmt.Errorf("africastalking: parse: %w", err)
	}

	if len(envelope.SMSMessageData.Recipients) == 0 {
		reason := "no recipients in response"
		if m := sanitizeProviderText(envelope.SMSMessageData.Message); m != "" {
			reason += ": " + m
		}
		return SMSSendResult{Status: "failed", Error: reason}, nil
	}

	r := envelope.SMSMessageData.Recipients[0]
	if strings.Contains(strings.ToLower(r.Status), "success") {
		return SMSSendResult{MessageID: r.MessageID, Status: "sent"}, nil
	}
	return SMSSendResult{MessageID: r.MessageID, Status: "failed", Error: sanitizeProviderText(r.Status)}, nil
}

var longDigits = regexp.MustCompile(`\+?\(?[0-9][0-9 ()./-]{2,}[0-9]`)

// sanitizeProviderText keeps a provider's diagnostic text for logs and the
// message log while removing phone numbers and codes (any run of 4+ digits,
// with spaces, dots, dashes or parentheses) and bounding its length to 200
// characters without splitting a UTF-8 sequence. Never returned to clients.
func sanitizeProviderText(s string) string {
	s = strings.TrimSpace(longDigits.ReplaceAllString(s, "<number>"))
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200]) + "…"
	}
	return s
}
