// Package service — webhook dispatcher.
//
// WebhookService fires auth events to all registered, active webhook endpoints
// for a project. Each delivery is:
//   - Signed with HMAC-SHA256 (header: X-Superso-Signature)
//   - Dispatched asynchronously in a background goroutine
//   - Logged to auth_webhook_deliveries for debugging / retry auditing
//
// Failures never block the caller — webhook delivery is always best-effort.
// The caller receives no indication of delivery success or failure; the
// delivery log is the source of truth.
package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
	"superso.io/core/internal/modules/auth/repository"
	"superso.io/core/pkg/crypto"
)

// WebhookService dispatches auth events to registered webhook endpoints.
type WebhookService interface {
	// Dispatch fires the given event payload to all active webhooks for the project.
	// The call returns immediately; delivery runs in background goroutines.
	// Safe to call with a request context — always uses context.Background() internally.
	Dispatch(ctx context.Context, projectID uuid.UUID, eventType string, data map[string]interface{})
}

type webhookService struct {
	repo       repository.WebhookRepository
	encKey     []byte
	httpClient *http.Client
}

// NewWebhookService constructs a WebhookService.
// masterSecret is the application master secret used to derive the AES key
// for decrypting webhook signing secrets stored at rest.
func NewWebhookService(repo repository.WebhookRepository, masterSecret string) WebhookService {
	return &webhookService{
		repo:   repo,
		encKey: crypto.DeriveKey(masterSecret),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Dispatch looks up active webhooks subscribed to eventType, then fires each
// one in a separate goroutine. Errors are logged, never propagated.
func (s *webhookService) Dispatch(ctx context.Context, projectID uuid.UUID, eventType string, data map[string]interface{}) {
	// Load webhooks synchronously — fast DB query, needed before goroutine launch.
	webhooks, err := s.repo.ListActive(ctx, projectID, eventType)
	if err != nil {
		slog.Warn("webhookService.Dispatch: failed to load webhooks",
			"project_id", projectID, "event_type", eventType, "error", err)
		return
	}
	if len(webhooks) == 0 {
		return
	}

	deliveryID := uuid.New()
	event := model.WebhookEvent{
		ID:        deliveryID.String(),
		Event:     eventType,
		ProjectID: projectID.String(),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Data:      data,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		slog.Warn("webhookService.Dispatch: failed to marshal payload",
			"event_type", eventType, "error", err)
		return
	}

	for _, wh := range webhooks {
		wh := wh // capture loop variable
		// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
		go s.fire(wh, eventType, payload, deliveryID)
	}
}

// fire sends one webhook delivery and records the outcome in auth_webhook_deliveries.
// Must always use context.Background() — called from a goroutine after the
// request context may have been cancelled.
func (s *webhookService) fire(wh *model.AuthWebhook, eventType string, payload []byte, deliveryID uuid.UUID) {
	bgCtx := context.Background()

	// Log delivery attempt (pending).
	var payloadMap map[string]interface{}
	_ = json.Unmarshal(payload, &payloadMap)
	record := &model.WebhookDelivery{
		WebhookID:    wh.ID,
		EventType:    eventType,
		Payload:      payloadMap,
		Status:       model.WebhookDeliveryPending,
		AttemptCount: 0,
	}
	logged, err := s.repo.LogDelivery(bgCtx, record)
	if err != nil {
		slog.Warn("webhookService.fire: failed to log delivery attempt",
			"webhook_id", wh.ID, "event_type", eventType, "error", err)
		return // without a delivery record we cannot update status later
	}

	// Decrypt the signing secret.
	secret, err := crypto.Decrypt(s.encKey, wh.Secret)
	if err != nil {
		slog.Error("webhookService.fire: failed to decrypt signing secret",
			"webhook_id", wh.ID, "error", err)
		_ = s.repo.UpdateDelivery(bgCtx, logged.ID, model.WebhookDeliveryFailed, nil, strPtr("secret decryption failed"))
		return
	}

	// Sign the payload: X-Superso-Signature: sha256=<hex>
	sig := signPayload(secret, payload)

	// Build and send the HTTP request.
	req, err := http.NewRequestWithContext(bgCtx, http.MethodPost, wh.URL, bytes.NewReader(payload))
	if err != nil {
		slog.Error("webhookService.fire: failed to build request",
			"webhook_id", wh.ID, "url", wh.URL, "error", err)
		_ = s.repo.UpdateDelivery(bgCtx, logged.ID, model.WebhookDeliveryFailed, nil, strPtr(fmt.Sprintf("request build error: %s", err)))
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Superso-Signature", "sha256="+sig)
	req.Header.Set("X-Superso-Event", eventType)
	req.Header.Set("X-Superso-Delivery", logged.ID.String())

	resp, err := s.httpClient.Do(req)
	if err != nil {
		slog.Warn("webhookService.fire: HTTP delivery failed",
			"webhook_id", wh.ID, "url", wh.URL, "error", err)
		errMsg := err.Error()
		_ = s.repo.UpdateDelivery(bgCtx, logged.ID, model.WebhookDeliveryFailed, nil, &errMsg)
		return
	}
	defer resp.Body.Close()

	status := resp.StatusCode
	var bodyBuf bytes.Buffer
	bodyBuf.ReadFrom(resp.Body) // best-effort; truncate in repo if needed
	body := bodyBuf.String()
	if len(body) > 1024 {
		body = body[:1024]
	}

	deliveryStatus := model.WebhookDeliveryDelivered
	if status < 200 || status >= 300 {
		deliveryStatus = model.WebhookDeliveryFailed
		slog.Warn("webhookService.fire: endpoint returned non-2xx",
			"webhook_id", wh.ID, "url", wh.URL, "status", status)
	}
	_ = s.repo.UpdateDelivery(bgCtx, logged.ID, deliveryStatus, &status, &body)
}

// signPayload returns HMAC-SHA256(secret, payload) as a lowercase hex string.
func signPayload(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// strPtr is a convenience helper for creating string pointer.
func strPtr(s string) *string { return &s }
