// Package emailprovider delivers notifications via email using Resend.
// Credentials (api_key_enc) are read from auth_integrations — this provider
// never stores or persists any secret.
package emailprovider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	notificationprovider "superso.io/core/internal/modules/notification/provider"
)

// ErrDeliveryUnconfirmed means retrying could send a duplicate message.
var ErrDeliveryUnconfirmed = errors.New("Resend delivery unconfirmed; reconcile before retry")

func uncertain() (notificationprovider.Result, error) {
	return notificationprovider.Result{Status: "failed", ErrorMessage: ErrDeliveryUnconfirmed.Error()}, ErrDeliveryUnconfirmed
}

const resendEndpoint = "https://api.resend.com/emails"

// ResendProvider sends email via the Resend API.
type ResendProvider struct {
	apiKey    string
	fromEmail string
	fromName  string
	replyTo   string // optional Reply-To address; loaded from Notification Settings
}

// NewResendProvider constructs a ResendProvider with the given decrypted credentials.
// replyTo may be empty — if set it is sent as the Reply-To header in every email.
func NewResendProvider(apiKey, fromEmail, fromName, replyTo string) *ResendProvider {
	return &ResendProvider{
		apiKey:    apiKey,
		fromEmail: fromEmail,
		fromName:  fromName,
		replyTo:   replyTo,
	}
}

func (p *ResendProvider) Channel() string      { return "email" }
func (p *ResendProvider) ProviderName() string { return "resend" }

// resendAPIError is the structured error body returned by the Resend API.
type resendAPIError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Name       string `json:"name"` // e.g. "validation_error", "domain_not_found"
}

// humanizeResendError translates Resend API error codes into administrator-friendly messages.
func humanizeResendError(httpStatus int, rawBody string) string {
	var resendErr resendAPIError
	_ = json.Unmarshal([]byte(rawBody), &resendErr)

	name := strings.ToLower(resendErr.Name)
	switch name {
	case "validation_error":
		return "Resend email validation error."
	case "missing_required_field":
		return "Resend email request is missing a required field."
	case "invalid_attachment":
		return "Invalid email attachment."
	case "domain_not_found":
		return "Email sending domain is not verified in Resend. Add and verify your domain at resend.com/domains."
	case "domain_not_verified":
		return "Email sending domain is not yet verified in Resend. Complete domain verification at resend.com/domains."
	case "invalid_api_key", "api_key_unauthorized":
		return "Resend API key is invalid or has been revoked. Update it in Authentication → Integrations."
	case "not_found":
		return "Resend resource not found."
	case "rate_limit_exceeded":
		return "Resend email rate limit exceeded. Upgrade your Resend plan or retry later."
	case "restricted_api_key":
		return "Resend API key is restricted and cannot send emails. Create a full-access API key at resend.com/api-keys."
	}

	if httpStatus == 401 || httpStatus == 403 {
		return "Resend API authentication failed. Verify your API key in Authentication → Integrations."
	}
	if httpStatus == 422 {
		return "Resend email request validation failed."
	}
	if httpStatus == 429 {
		return "Resend email rate limit exceeded. Upgrade your plan or retry in a few seconds."
	}
	if httpStatus >= 500 {
		return fmt.Sprintf("Resend server error (HTTP %d). Retry the notification.", httpStatus)
	}
	return fmt.Sprintf("Resend email delivery failed with HTTP %d.", httpStatus)
}

func (p *ResendProvider) Send(ctx context.Context, msg notificationprovider.Message) (notificationprovider.Result, error) {
	from := p.fromEmail
	if p.fromName != "" {
		from = fmt.Sprintf("%s <%s>", p.fromName, p.fromEmail)
	}
	// msg.RecipientRef is the destination email address
	payload := map[string]interface{}{
		"from":    from,
		"to":      []string{msg.RecipientRef},
		"subject": msg.Subject,
		"html":    msg.Body,
	}
	// Attach Reply-To if configured in Notification Settings
	if p.replyTo != "" {
		payload["reply_to"] = []string{p.replyTo}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return notificationprovider.Result{Status: "failed", ErrorMessage: err.Error()}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, resendEndpoint, bytes.NewReader(body))
	if err != nil {
		return notificationprovider.Result{Status: "failed", ErrorMessage: err.Error()}, err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return uncertain()
	}
	defer resp.Body.Close()
	const limit = 1 << 20
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(respBody) > limit || resp.StatusCode >= 500 || resp.StatusCode == http.StatusRequestTimeout || (resp.StatusCode >= 300 && resp.StatusCode < 400) {
		return uncertain()
	}
	respBodyStr := strings.TrimSpace(string(respBody))
	if resp.StatusCode >= 400 {
		humanMsg := humanizeResendError(resp.StatusCode, respBodyStr)
		slog.Error("resend: delivery failed",
			"status", resp.StatusCode,
			"project", msg.ProjectID,
		)
		return notificationprovider.Result{
			Status:       "failed",
			ErrorMessage: humanMsg,
		}, fmt.Errorf("%s", humanMsg)
	}

	// Parse provider message ID
	var resendResp struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal(respBody, &resendResp); err != nil || strings.TrimSpace(resendResp.ID) == "" {
		return uncertain()
	}

	slog.Info("resend: email sent", "provider_id", resendResp.ID, "project", msg.ProjectID)
	return notificationprovider.Result{
		ProviderID: resendResp.ID,
		Status:     "sent",
	}, nil
}
