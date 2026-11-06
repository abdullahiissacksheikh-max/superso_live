// Package pushprovider delivers push notifications via Firebase Cloud Messaging (FCM) v1 API.
// Credentials are read from the Notification Engine's push provider config
// (notification_push_providers table) — never from Authentication Integrations.
// The private_key from the service account JSON is used to sign a short-lived JWT
// which is exchanged for an OAuth2 access token at runtime.
package pushprovider

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	notificationprovider "superso.io/core/internal/modules/notification/provider"
)

const (
	fcmScope  = "https://www.googleapis.com/auth/firebase.messaging"
	fcmV1Base = "https://fcm.googleapis.com/v1/projects"
)

// FCMProvider sends push notifications via Firebase Cloud Messaging v1 API
// using a service account JSON credential. private_key is used in-memory only
// to generate a short-lived OAuth2 access token — it is never logged or returned.
type FCMProvider struct {
	projectID   string // Firebase project_id (e.g. "my-app-12345")
	clientEmail string // service_account client_email
	privateKey  string // PEM RSA private key (decrypted at send time only)
	tokenURI    string // e.g. "https://oauth2.googleapis.com/token"
}

// NewFCMProvider constructs an FCMProvider from decrypted service account fields.
// All four fields are required. privateKey must be a PEM-encoded RSA private key.
func NewFCMProvider(projectID, clientEmail, privateKey, tokenURI string) *FCMProvider {
	return &FCMProvider{
		projectID:   projectID,
		clientEmail: clientEmail,
		privateKey:  privateKey,
		tokenURI:    tokenURI,
	}
}

func (p *FCMProvider) Channel() string      { return "push" }
func (p *FCMProvider) ProviderName() string { return "fcm" }

// fcmErrorResponse is the Google API error envelope.
type fcmErrorResponse struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
		Details []struct {
			Type      string `json:"@type"`
			ErrorCode string `json:"errorCode"`
			FieldViolations []struct {
				Field       string `json:"field"`
				Description string `json:"description"`
			} `json:"fieldViolations,omitempty"`
		} `json:"details"`
	} `json:"error"`
}

// humanizeFCMError converts Firebase error codes into administrator-friendly messages.
// httpStatus, googleStatus, errorCode, and rawMessage come from the Google API error envelope.
func humanizeFCMError(httpStatus int, googleStatus, errorCode, fieldViolation, rawMessage string) string {
	// Error codes returned inside the Google error details array
	switch errorCode {
	case "UNREGISTERED":
		return "Device token is not registered — the user may have uninstalled the app or the FCM token has expired."
	case "INVALID_ARGUMENT":
		if fieldViolation != "" {
			return "Invalid FCM request parameter: " + fieldViolation
		}
		return "Invalid FCM device token or request parameters. Verify the token is a valid FCM registration token."
	case "QUOTA_EXCEEDED":
		return "Firebase Cloud Messaging message quota exceeded for this project. Upgrade your Firebase plan."
	case "SENDER_ID_MISMATCH":
		return "Device token was registered with a different Firebase project (sender ID mismatch). Verify the FCM project ID."
	case "UNAVAILABLE":
		return "Firebase Cloud Messaging service is temporarily unavailable. Retry the notification."
	case "INTERNAL":
		return "Firebase Cloud Messaging internal server error. Retry the notification."
	case "THIRD_PARTY_AUTH_ERROR":
		return "Firebase APNs credentials are invalid. Reconfigure APNs in the Firebase Console."
	}

	// HTTP-level / Google status errors
	switch googleStatus {
	case "PERMISSION_DENIED":
		return "Firebase Cloud Messaging API is disabled for this project. Enable it at console.firebase.google.com → Project Settings → Cloud Messaging."
	case "UNAUTHENTICATED":
		return "Firebase service account authentication failed. Verify the private key and client email in your push configuration."
	case "NOT_FOUND":
		return "Firebase resource not found. Verify the FCM project ID in your push configuration."
	case "RESOURCE_EXHAUSTED":
		return "Firebase Cloud Messaging quota exhausted. Upgrade your Firebase plan."
	}

	if httpStatus == 401 {
		return "Firebase authentication failed (HTTP 401). Verify your service account private key and client email."
	}
	if httpStatus == 403 {
		return "Firebase permission denied (HTTP 403). The service account may lack the Firebase Messaging API role."
	}
	if httpStatus == 404 {
		return "Firebase project not found (HTTP 404). Verify the project_id in your push configuration."
	}
	if httpStatus == 429 {
		return "Firebase rate limit exceeded (HTTP 429). Slow down message sending."
	}
	if rawMessage != "" {
		return fmt.Sprintf("Firebase Cloud Messaging error (HTTP %d): %s", httpStatus, rawMessage)
	}
	return fmt.Sprintf("Firebase Cloud Messaging request failed with HTTP %d.", httpStatus)
}

// getAccessToken signs a JWT with the service account private key and exchanges
// it for a Google OAuth2 access token. Uses only the Go standard library.
func (p *FCMProvider) getAccessToken(ctx context.Context) (string, error) {
	now := time.Now().Unix()

	slog.Info("fcm: exchanging service account JWT for access token",
		"client_email", p.clientEmail,
		"token_uri", p.tokenURI,
		"project_id", p.projectID,
	)

	// ── 1. Build JWT header + payload ──────────────────────────────────────────
	headerJSON, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	payloadJSON, _ := json.Marshal(map[string]interface{}{
		"iss":   p.clientEmail,
		"sub":   p.clientEmail,
		"aud":   p.tokenURI,
		"scope": fcmScope,
		"iat":   now,
		"exp":   now + 3600,
	})

	enc := base64.RawURLEncoding
	signingInput := enc.EncodeToString(headerJSON) + "." + enc.EncodeToString(payloadJSON)

	// ── 2. Sign with RS256 ──────────────────────────────────────────────────────
	block, _ := pem.Decode([]byte(p.privateKey))
	if block == nil {
		return "", fmt.Errorf("Firebase service account private key is invalid — ensure it starts with '-----BEGIN PRIVATE KEY-----'")
	}
	rawKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("Firebase service account private key could not be parsed (PKCS8 format expected): %s", err.Error())
	}
	rsaKey, ok := rawKey.(*rsa.PrivateKey)
	if !ok {
		return "", fmt.Errorf("Firebase service account private key is not RSA — got %T", rawKey)
	}

	h := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, h[:])
	if err != nil {
		return "", fmt.Errorf("Firebase JWT signing failed: %s", err.Error())
	}
	jwt := signingInput + "." + enc.EncodeToString(sig)

	// ── 3. Exchange JWT for access token ────────────────────────────────────────
	form := url.Values{
		"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion":  {jwt},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("Firebase token request build failed: %s", err.Error())
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Firebase token exchange network error: %s", err.Error())
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	slog.Debug("fcm: token exchange response",
		"http_status", resp.StatusCode,
		"body_length", len(body),
	)

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("Firebase token exchange returned unparseable response (HTTP %d): %q", resp.StatusCode, string(body))
	}
	if tokenResp.Error != "" {
		slog.Error("fcm: token exchange failed",
			"error", tokenResp.Error,
			"error_description", tokenResp.ErrorDesc,
			"http_status", resp.StatusCode,
			"client_email", p.clientEmail,
		)
		// Translate common token exchange errors
		switch tokenResp.Error {
		case "invalid_grant":
			return "", fmt.Errorf("Firebase service account authentication failed: invalid_grant — the private key or client_email may be incorrect, or the service account may be disabled.")
		case "invalid_client":
			return "", fmt.Errorf("Firebase service account is invalid: invalid_client — verify the client_email field in your push configuration.")
		}
		return "", fmt.Errorf("Firebase token exchange failed: %s — %s", tokenResp.Error, tokenResp.ErrorDesc)
	}
	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("Firebase token exchange returned empty access token (HTTP %d). Check your service account configuration.", resp.StatusCode)
	}

	slog.Info("fcm: access token obtained successfully",
		"token_type", tokenResp.TokenType,
		"expires_in", tokenResp.ExpiresIn,
	)
	return tokenResp.AccessToken, nil
}

// Send delivers a single push notification via FCM v1 API.
// msg.RecipientRef MUST be the FCM device registration token — NOT a user ID.
// The token is registered by the client app when it calls Firebase SDK.
func (p *FCMProvider) Send(ctx context.Context, msg notificationprovider.Message) (notificationprovider.Result, error) {
	// ── Guard: device token must be present ────────────────────────────────────
	if msg.RecipientRef == "" {
		err := fmt.Errorf("FCM device token is empty — a valid FCM registration token is required.")
		slog.Error("fcm: send aborted", "reason", err.Error(), "project_id", p.projectID)
		return notificationprovider.Result{Status: "failed", ErrorMessage: err.Error()}, err
	}

	slog.Info("fcm: initiating push send",
		"project_id", p.projectID,
		"token_length", len(msg.RecipientRef),
		"subject", msg.Subject,
	)

	// ── 1. Obtain OAuth2 access token ──────────────────────────────────────────
	accessToken, err := p.getAccessToken(ctx)
	if err != nil {
		slog.Error("fcm: failed to obtain access token",
			"project_id", p.projectID,
			"error", err.Error(),
		)
		return notificationprovider.Result{Status: "failed", ErrorMessage: err.Error()}, err
	}

	// ── 2. Build FCM message payload ───────────────────────────────────────────
	// notification: title + body shown in the system tray
	notification := map[string]interface{}{
		"title": msg.Subject,
		"body":  msg.Body,
	}
	if msg.ImageURL != "" {
		notification["image"] = msg.ImageURL
	}

	// data: string key-value pairs available to the app
	data := map[string]string{}
	if msg.ActionURL != "" {
		data["action_url"] = msg.ActionURL
	}
	if msg.Category != "" {
		data["category"] = msg.Category
	}
	if msg.Icon != "" {
		data["icon"] = msg.Icon
	}

	// android: CRITICAL — priority must be "high" for background delivery.
	// Without this, Android Doze mode will silently suppress the notification.
	androidConfig := map[string]interface{}{
		"priority": "high",
		"notification": map[string]interface{}{
			"sound":        "default",
			"click_action": "FLUTTER_NOTIFICATION_CLICK",
		},
	}
	if msg.Icon != "" {
		if notif, ok := androidConfig["notification"].(map[string]interface{}); ok {
			notif["icon"] = msg.Icon
		}
	}

	// apns: iOS configuration
	apnsConfig := map[string]interface{}{
		"headers": map[string]string{
			"apns-priority": "10",
		},
		"payload": map[string]interface{}{
			"aps": map[string]interface{}{
				"alert": map[string]interface{}{
					"title": msg.Subject,
					"body":  msg.Body,
				},
				"sound":             "default",
				"content-available": 1,
			},
		},
	}

	// webpush: Web Push configuration
	webpushConfig := map[string]interface{}{
		"headers": map[string]string{
			"Urgency": "high",
		},
		"notification": map[string]interface{}{
			"title": msg.Subject,
			"body":  msg.Body,
		},
	}

	// Assemble the message object
	message := map[string]interface{}{
		"token":        msg.RecipientRef,
		"notification": notification,
		"android":      androidConfig,
		"apns":         apnsConfig,
		"webpush":      webpushConfig,
	}
	if len(data) > 0 {
		message["data"] = data
	}

	payload := map[string]interface{}{"message": message}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return notificationprovider.Result{Status: "failed", ErrorMessage: err.Error()}, err
	}

	// ── 3. POST to FCM v1 endpoint ─────────────────────────────────────────────
	endpoint := fmt.Sprintf("%s/%s/messages:send", fcmV1Base, p.projectID)

	slog.Info("fcm: sending to FCM v1 API",
		"endpoint", endpoint,
		"project_id", p.projectID,
		"token_length", len(msg.RecipientRef),
		"payload_bytes", len(bodyBytes),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return notificationprovider.Result{Status: "failed", ErrorMessage: err.Error()}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	httpClient := &http.Client{Timeout: 15 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		humanMsg := fmt.Sprintf("Firebase Cloud Messaging network error: %s", err.Error())
		slog.Error("fcm: HTTP request to FCM failed",
			"endpoint", endpoint,
			"project_id", p.projectID,
			"error", err.Error(),
		)
		return notificationprovider.Result{Status: "failed", ErrorMessage: humanMsg}, fmt.Errorf("%s", humanMsg)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	respBodyStr := strings.TrimSpace(string(respBody))

	slog.Info("fcm: received response from FCM",
		"http_status", resp.StatusCode,
		"response_body", respBodyStr,
		"project_id", p.projectID,
		"token_length", len(msg.RecipientRef),
	)

	// ── 4. Handle FCM error response ───────────────────────────────────────────
	if resp.StatusCode >= 400 {
		// Parse the Google error envelope for the exact reason
		var fcmErr fcmErrorResponse
		_ = json.Unmarshal(respBody, &fcmErr)

		googleStatus := fcmErr.Error.Status
		googleMessage := fcmErr.Error.Message
		var googleErrorCode string
		var fieldViolation string
		for _, d := range fcmErr.Error.Details {
			if d.ErrorCode != "" {
				googleErrorCode = d.ErrorCode
			}
			for _, fv := range d.FieldViolations {
				fieldViolation = fmt.Sprintf("field=%s: %s", fv.Field, fv.Description)
			}
		}

		humanMsg := humanizeFCMError(resp.StatusCode, googleStatus, googleErrorCode, fieldViolation, googleMessage)

		slog.Error("fcm: API returned error",
			"http_status", resp.StatusCode,
			"google_status", googleStatus,
			"google_message", googleMessage,
			"google_error_code", googleErrorCode,
			"field_violation", fieldViolation,
			"human_message", humanMsg,
			"raw_body", respBodyStr,
			"project_id", p.projectID,
			"token_length", len(msg.RecipientRef),
		)

		return notificationprovider.Result{
			Status:       "failed",
			ErrorMessage: humanMsg,
			RawResponse:  respBodyStr,
		}, fmt.Errorf("%s", humanMsg)
	}

	// ── 5. Parse success response ──────────────────────────────────────────────
	var fcmResp struct {
		Name string `json:"name"` // e.g. projects/my-app/messages/0:1234567890
	}
	_ = json.Unmarshal(respBody, &fcmResp)

	slog.Info("fcm: push delivered successfully",
		"message_name", fcmResp.Name,
		"project_id", p.projectID,
		"token_length", len(msg.RecipientRef),
		"subject", msg.Subject,
	)

	return notificationprovider.Result{ProviderID: fcmResp.Name, Status: "sent"}, nil
}
