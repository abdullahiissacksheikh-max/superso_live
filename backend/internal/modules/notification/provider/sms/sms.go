// Package smsprovider delivers notifications via SMS.
// Supported providers: Africa's Talking, Hormuud.
// Credentials are passed in from auth_integrations — never stored here.
package smsprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	notificationprovider "superso.io/core/internal/modules/notification/provider"
)

// ── Africa's Talking ──────────────────────────────────────────────────────────

const atEndpoint = "https://api.africastalking.com/version1/messaging"

type AfricasTalkingProvider struct {
	apiKey   string
	username string
	senderID string
}

func NewAfricasTalkingProvider(apiKey, username, senderID string) *AfricasTalkingProvider {
	return &AfricasTalkingProvider{apiKey: apiKey, username: username, senderID: senderID}
}

func (p *AfricasTalkingProvider) Channel() string      { return "sms" }
func (p *AfricasTalkingProvider) ProviderName() string { return "africastalking" }

// humanizeATError translates Africa's Talking API error responses into administrator-friendly messages.
func humanizeATError(httpStatus int, rawBody string) string {
	lower := strings.ToLower(rawBody)

	if strings.Contains(lower, "authentication") || strings.Contains(lower, "invalid credentials") {
		return "Africa's Talking authentication failed. Verify your API key and username in Authentication → Integrations."
	}
	if strings.Contains(lower, "insufficient balance") || strings.Contains(lower, "low balance") {
		return "Africa's Talking: insufficient account balance to send SMS. Top up your Africa's Talking account."
	}
	if strings.Contains(lower, "invalid phone") || strings.Contains(lower, "invalid number") || strings.Contains(lower, "invalid recipient") {
		return "Invalid phone number format. Use international format (e.g. +254700000000 for Kenya)."
	}
	if strings.Contains(lower, "blacklisted") {
		return "Phone number is blacklisted in Africa's Talking. The recipient may have opted out of SMS."
	}
	if strings.Contains(lower, "duplicate") {
		return "Duplicate SMS request detected by Africa's Talking. Retry with a delay."
	}
	if strings.Contains(lower, "invalid sender") || strings.Contains(lower, "sender id") {
		return "Invalid Africa's Talking sender ID. Verify your registered short code or alphanumeric sender ID."
	}

	if httpStatus == 401 {
		return "Africa's Talking authentication failed (HTTP 401). Verify your API key in Authentication → Integrations."
	}
	if httpStatus == 403 {
		return "Africa's Talking access denied (HTTP 403). Your account may be suspended or restricted."
	}
	if httpStatus == 429 {
		return "Africa's Talking rate limit exceeded (HTTP 429). Slow down your message sending."
	}
	if httpStatus >= 500 {
		return fmt.Sprintf("Africa's Talking server error (HTTP %d). Retry the SMS.", httpStatus)
	}

	body := strings.TrimSpace(rawBody)
	if body != "" {
		return fmt.Sprintf("Africa's Talking SMS delivery failed (HTTP %d): %s", httpStatus, body)
	}
	return fmt.Sprintf("Africa's Talking SMS delivery failed with HTTP %d.", httpStatus)
}

func (p *AfricasTalkingProvider) Send(ctx context.Context, msg notificationprovider.Message) (notificationprovider.Result, error) {
	form := url.Values{}
	form.Set("username", p.username)
	form.Set("to", msg.RecipientRef)
	form.Set("message", msg.Body)
	if p.senderID != "" {
		form.Set("from", p.senderID)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, atEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return notificationprovider.Result{Status: "failed", ErrorMessage: err.Error()}, err
	}
	req.Header.Set("apiKey", p.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		humanMsg := fmt.Sprintf("Africa's Talking SMS network error: %s", err.Error())
		slog.Error("africastalking: http request failed", "error", err)
		return notificationprovider.Result{Status: "failed", ErrorMessage: humanMsg}, fmt.Errorf("%s", humanMsg)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	respBodyStr := strings.TrimSpace(string(respBody))

	if resp.StatusCode >= 400 {
		humanMsg := humanizeATError(resp.StatusCode, respBodyStr)
		slog.Error("africastalking: delivery failed",
			"http_status", resp.StatusCode,
			"human_message", humanMsg,
			"raw_body", respBodyStr,
		)
		return notificationprovider.Result{
			Status:       "failed",
			ErrorMessage: humanMsg,
			RawResponse:  respBodyStr,
		}, fmt.Errorf("%s", humanMsg)
	}

	// Africa's Talking returns nested messageId — check per-recipient status
	var atResp struct {
		SMSMessageData struct {
			Message    string `json:"Message"`
			Recipients []struct {
				Number    string `json:"number"`
				MessageID string `json:"messageId"`
				Status    string `json:"status"`
				Cost      string `json:"cost"`
			} `json:"Recipients"`
		} `json:"SMSMessageData"`
	}
	_ = json.Unmarshal(respBody, &atResp)

	// Check per-recipient delivery status in the success response
	var providerID string
	if len(atResp.SMSMessageData.Recipients) > 0 {
		r := atResp.SMSMessageData.Recipients[0]
		providerID = r.MessageID
		// AT returns per-recipient status even on HTTP 200
		if strings.EqualFold(r.Status, "InvalidPhoneNumber") {
			humanMsg := fmt.Sprintf("Invalid phone number: %s. Use international format (e.g. +254700000000).", r.Number)
			return notificationprovider.Result{
				Status: "failed", ErrorMessage: humanMsg, RawResponse: respBodyStr,
			}, fmt.Errorf("%s", humanMsg)
		}
		if !strings.EqualFold(r.Status, "Success") && !strings.EqualFold(r.Status, "Sent") {
			humanMsg := fmt.Sprintf("Africa's Talking rejected the SMS to %s with status: %s.", r.Number, r.Status)
			return notificationprovider.Result{
				Status: "failed", ErrorMessage: humanMsg, RawResponse: respBodyStr,
			}, fmt.Errorf("%s", humanMsg)
		}
	}

	slog.Info("africastalking: sms sent", "provider_id", providerID, "to", msg.RecipientRef)
	return notificationprovider.Result{ProviderID: providerID, Status: "sent"}, nil
}

// ── Hormuud ───────────────────────────────────────────────────────────────────

type HormuudProvider struct {
	apiKey   string
	username string
	senderID string
}

func NewHormuudProvider(apiKey, username, senderID string) *HormuudProvider {
	return &HormuudProvider{apiKey: apiKey, username: username, senderID: senderID}
}

func (p *HormuudProvider) Channel() string      { return "sms" }
func (p *HormuudProvider) ProviderName() string { return "hormuud" }

// humanizeHormuudError translates Hormuud API error responses into administrator-friendly messages.
func humanizeHormuudError(httpStatus int, rawBody string) string {
	lower := strings.ToLower(rawBody)

	if strings.Contains(lower, "authentication") || strings.Contains(lower, "unauthorized") || strings.Contains(lower, "invalid credentials") {
		return "Hormuud authentication failed. Verify your API key and username in Authentication → Integrations."
	}
	if strings.Contains(lower, "balance") {
		return "Hormuud: insufficient account balance to send SMS."
	}
	if strings.Contains(lower, "invalid") && (strings.Contains(lower, "phone") || strings.Contains(lower, "number") || strings.Contains(lower, "recipient")) {
		return "Invalid phone number for Hormuud. Use international format (e.g. +252615000000 for Somalia)."
	}

	if httpStatus == 401 {
		return "Hormuud authentication failed (HTTP 401). Verify your API key in Authentication → Integrations."
	}
	if httpStatus == 403 {
		return "Hormuud access denied (HTTP 403). Your account may be suspended."
	}
	if httpStatus >= 500 {
		return fmt.Sprintf("Hormuud server error (HTTP %d). Retry the SMS.", httpStatus)
	}

	body := strings.TrimSpace(rawBody)
	if body != "" {
		return fmt.Sprintf("Hormuud SMS delivery failed (HTTP %d): %s", httpStatus, body)
	}
	return fmt.Sprintf("Hormuud SMS delivery failed with HTTP %d.", httpStatus)
}

// Hormuud uses Africa's Talking protocol (same API shape, different endpoint).
func (p *HormuudProvider) Send(ctx context.Context, msg notificationprovider.Message) (notificationprovider.Result, error) {
	form := url.Values{}
	form.Set("username", p.username)
	form.Set("to", msg.RecipientRef)
	form.Set("message", msg.Body)
	if p.senderID != "" {
		form.Set("from", p.senderID)
	}

	// Hormuud may differ in endpoint; using AT-compatible endpoint as placeholder.
	endpoint := atEndpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return notificationprovider.Result{Status: "failed", ErrorMessage: err.Error()}, err
	}
	req.Header.Set("apiKey", p.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		humanMsg := fmt.Sprintf("Hormuud SMS network error: %s", err.Error())
		slog.Error("hormuud: http request failed", "error", err)
		return notificationprovider.Result{Status: "failed", ErrorMessage: humanMsg}, fmt.Errorf("%s", humanMsg)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	respBodyStr := strings.TrimSpace(string(respBody))

	if resp.StatusCode >= 400 {
		humanMsg := humanizeHormuudError(resp.StatusCode, respBodyStr)
		slog.Error("hormuud: delivery failed",
			"http_status", resp.StatusCode,
			"human_message", humanMsg,
			"raw_body", respBodyStr,
		)
		return notificationprovider.Result{
			Status:       "failed",
			ErrorMessage: humanMsg,
			RawResponse:  respBodyStr,
		}, fmt.Errorf("%s", humanMsg)
	}

	slog.Info("hormuud: sms sent", "to", msg.RecipientRef)
	return notificationprovider.Result{Status: "sent"}, nil
}
