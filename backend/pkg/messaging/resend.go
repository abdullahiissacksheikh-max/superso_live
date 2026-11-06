package messaging

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const resendSendURL = "https://api.resend.com/emails"

// ResendAdapter sends email via the Resend API.
type ResendAdapter struct {
	apiKey  string
	from    string
	replyTo string
	client  *http.Client
}

// NewResendAdapter constructs a ready-to-use Resend email adapter.
// apiKey and from are required. replyTo is optional.
func NewResendAdapter(apiKey, from, replyTo string) *ResendAdapter {
	return &ResendAdapter{
		apiKey:  apiKey,
		from:    from,
		replyTo: replyTo,
		client:  &http.Client{Timeout: 15 * time.Second},
	}
}

// Name returns the canonical provider identifier.
func (r *ResendAdapter) Name() string { return "resend" }

// Send dispatches a single email via the Resend API and returns the result.
func (r *ResendAdapter) Send(ctx context.Context, msg EmailMessage) (EmailSendResult, error) {
	from := r.from
	if msg.From != "" {
		from = msg.From
	}
	replyTo := r.replyTo
	if msg.ReplyTo != "" {
		replyTo = msg.ReplyTo
	}

	body := map[string]interface{}{
		"from":    from,
		"to":      []string{msg.To},
		"subject": msg.Subject,
		"html":    msg.HTML,
	}
	if msg.Text != "" {
		body["text"] = msg.Text
	}
	if replyTo != "" {
		body["reply_to"] = replyTo
	}

	payload, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, resendSendURL, bytes.NewReader(payload))
	if err != nil {
		return EmailSendResult{Status: "failed", Error: err.Error()}, fmt.Errorf("resend: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+r.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return EmailSendResult{Status: "failed", Error: err.Error()}, fmt.Errorf("resend: http: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errMsg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respBody))
		return EmailSendResult{Status: "failed", Error: errMsg}, fmt.Errorf("resend: %s", errMsg)
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return EmailSendResult{Status: "failed", Error: "invalid response"}, fmt.Errorf("resend: parse: %w", err)
	}

	return EmailSendResult{MessageID: result.ID, Status: "sent"}, nil
}
