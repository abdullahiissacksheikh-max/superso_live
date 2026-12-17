// Package notificationservice implements the Notification Engine business logic.
//
// Credential Architecture:
//
//	email  → resend  (reads api_key_enc from auth_integrations)
//	sms    → africastalking | hormuud (reads api_key_enc / sender_id_enc)
//	push   → fcm (reads service account JSON from notification_push_providers — NOT auth_integrations)
//	inapp  → direct DB write (no external provider)
//
// Push is the only channel that owns its own credentials in the Notification Engine.
// Email and SMS continue to read from the Authentication Integration Registry.
package notificationservice

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/credit"
	authmodel "superso.io/core/internal/modules/auth/model"
	authrepo "superso.io/core/internal/modules/auth/repository"
	notificationdto "superso.io/core/internal/modules/notification/dto"
	notificationerrors "superso.io/core/internal/modules/notification/errors"
	notificationmodel "superso.io/core/internal/modules/notification/model"
	notificationprovider "superso.io/core/internal/modules/notification/provider"
	emailprovider "superso.io/core/internal/modules/notification/provider/email"
	inappprovider "superso.io/core/internal/modules/notification/provider/inapp"
	pushprovider "superso.io/core/internal/modules/notification/provider/push"
	smsprovider "superso.io/core/internal/modules/notification/provider/sms"
	notificationrepo "superso.io/core/internal/modules/notification/repository"
	realtimeEngine "superso.io/core/internal/modules/realtime/engine"
	"superso.io/core/pkg/crypto"
	"superso.io/core/pkg/messaging"
)

// ── Hub interface ─────────────────────────────────────────────────────────────

type hub interface {
	Broadcast(req realtimeEngine.BroadcastRequest)
}

// ── NotificationServices ──────────────────────────────────────────────────────

type NotificationServices struct {
	repo      notificationrepo.NotificationRepository
	integRepo authrepo.IntegrationRepository
	hub       hub
	cryptoKey []byte
	db        *database.DB // raw DB access for cross-module operations

	// ── Queue worker state (all fields thread-safe via sync/atomic) ───────────
	smsGate                   *credit.Gate
	smsLedger                 *credit.Store // nil refuses Hormuud
	workerID                  string
	workerRunning             atomic.Bool
	workerStartedAt           atomic.Value // stores *time.Time
	workerHeartbeat           atomic.Value // stores *time.Time
	workerProcessedTotal      atomic.Int64
	workerProcessedSinceStart atomic.Int64
	workerCurrentlyProcessing atomic.Int32
}

// NewNotificationServices constructs the notification service.
// integRepo is the Authentication Integration Repository — notification reads
// provider credentials from it at send time; it never stores them.
func NewNotificationServices(db *database.DB, integRepo authrepo.IntegrationRepository, jwtSecret string) *NotificationServices {
	svc := &NotificationServices{
		repo:      notificationrepo.NewNotificationRepository(db),
		integRepo: integRepo,
		cryptoKey: crypto.DeriveKey(jwtSecret),
		db:        db,
		smsGate:   credit.NewGate(db),
	}
	// Stable worker identity: hostname + short UUID suffix
	hostname, _ := os.Hostname()
	if ledger, err := svc.smsGate.Ledger(svc.cryptoKey); err == nil {
		svc.smsLedger = ledger
	} else {
		slog.Error("notification: SMS credit ledger unavailable; Hormuud sends will be refused", "error", err)
	}
	svc.workerID = hostname + "-" + uuid.New().String()[:8]
	return svc
}

// SetHub wires the realtime hub for in-app notification broadcast.
func (s *NotificationServices) SetHub(h hub) {
	s.hub = h
}

func (s *NotificationServices) broadcast(projectID uuid.UUID, event string, data interface{}) {
	if s.hub == nil {
		return
	}
	s.hub.Broadcast(realtimeEngine.BroadcastRequest{
		ProjectID: projectID,
		Channel:   "notifications",
		Event:     event,
		Data:      data,
	})
}

// ── Settings ──────────────────────────────────────────────────────────────────

func (s *NotificationServices) GetSettings(ctx context.Context, projectID uuid.UUID) (*notificationmodel.NotificationSettings, error) {
	settings, err := s.repo.GetSettings(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if settings == nil {
		// Return defaults — settings are auto-provisioned on first update.
		// All channels enabled by default so a new project can send immediately.
		return &notificationmodel.NotificationSettings{
			ProjectID:        projectID,
			InAppEnabled:     true,
			PushEnabled:      true, // MUST be true — false silently blocks all push sends
			EmailEnabled:     true,
			SMSEnabled:       true,
			RateLimitPerMin:  60,
			RateLimitPerHour: 1000,
			RateLimitPerDay:  10000,
			QueueEnabled:     true,
			MaxRetries:       3,
			RetryDelaySecs:   60,
		}, nil
	}
	return settings, nil
}

func (s *NotificationServices) UpdateSettings(ctx context.Context, projectID uuid.UUID, req notificationdto.UpdateSettingsRequest) (*notificationmodel.NotificationSettings, error) {
	settings, err := s.GetSettings(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if req.InAppEnabled != nil {
		settings.InAppEnabled = *req.InAppEnabled
	}
	if req.PushEnabled != nil {
		settings.PushEnabled = *req.PushEnabled
	}
	if req.EmailEnabled != nil {
		settings.EmailEnabled = *req.EmailEnabled
	}
	if req.SMSEnabled != nil {
		settings.SMSEnabled = *req.SMSEnabled
	}
	if req.EmailProvider != nil {
		settings.EmailProvider = *req.EmailProvider
	}
	if req.SMSProvider != nil {
		settings.SMSProvider = *req.SMSProvider
	}
	if req.PushProvider != nil {
		settings.PushProvider = *req.PushProvider
	}
	if req.DefaultFromName != nil {
		settings.DefaultFromName = *req.DefaultFromName
	}
	if req.DefaultFromEmail != nil {
		settings.DefaultFromEmail = *req.DefaultFromEmail
	}
	if req.DefaultFromPhone != nil {
		settings.DefaultFromPhone = *req.DefaultFromPhone
	}
	if req.ReplyTo != nil {
		settings.ReplyTo = *req.ReplyTo
	}
	if req.SubjectPrefix != nil {
		settings.SubjectPrefix = *req.SubjectPrefix
	}
	if req.RateLimitPerMin != nil {
		settings.RateLimitPerMin = *req.RateLimitPerMin
	}
	if req.RateLimitPerHour != nil {
		settings.RateLimitPerHour = *req.RateLimitPerHour
	}
	if req.RateLimitPerDay != nil {
		settings.RateLimitPerDay = *req.RateLimitPerDay
	}
	if req.QueueEnabled != nil {
		settings.QueueEnabled = *req.QueueEnabled
	}
	if req.MaxRetries != nil {
		settings.MaxRetries = *req.MaxRetries
	}
	if req.RetryDelaySecs != nil {
		settings.RetryDelaySecs = *req.RetryDelaySecs
	}
	settings.ProjectID = projectID
	return s.repo.UpsertSettings(ctx, settings)
}

// ── Provider resolution ───────────────────────────────────────────────────────

// resolveEmailProvider fetches Resend credentials from auth_integrations and
// constructs a ResendProvider. Never stores or returns the API key.
func (s *NotificationServices) resolveEmailProvider(ctx context.Context, projectID uuid.UUID, settings *notificationmodel.NotificationSettings) (notificationprovider.Provider, error) {
	integration, err := s.integRepo.FindByProvider(ctx, projectID, authmodel.IntegrationProviderResend)
	if err != nil || integration == nil {
		return nil, notificationerrors.ErrProviderNotConfigured
	}
	if !integration.Enabled {
		return nil, notificationerrors.ErrProviderNotConfigured
	}

	apiKeyEnc, _ := integration.Credentials["api_key_enc"].(string)
	apiKey, err := crypto.Decrypt(s.cryptoKey, apiKeyEnc)
	if err != nil {
		return nil, fmt.Errorf("notification: failed to decrypt resend api_key: %w", err)
	}

	fromEmail := settings.DefaultFromEmail
	fromName := settings.DefaultFromName
	replyTo := settings.ReplyTo
	return emailprovider.NewResendProvider(apiKey, fromEmail, fromName, replyTo), nil
}

// VerifyEmailDomain checks whether the domain of the given sender email is verified
// in the authenticated Resend account. This is a lightweight read-only operation —
// it calls GET https://api.resend.com/domains and inspects the list.
//
// Returns (verified bool, domain string, message string).
// Never returns an error that blocks saving — if Resend is unreachable or the API key
// is not configured the caller should surface a warning, not block the settings save.
func (s *NotificationServices) VerifyEmailDomain(ctx context.Context, projectID uuid.UUID, senderEmail string) (bool, string, string) {
	// Extract domain from email
	at := strings.LastIndex(senderEmail, "@")
	if at < 0 || at == len(senderEmail)-1 {
		return false, "", "Invalid email address — no domain found."
	}
	domain := senderEmail[at+1:]

	// Fetch Resend API key from auth_integrations
	integration, err := s.integRepo.FindByProvider(ctx, projectID, authmodel.IntegrationProviderResend)
	if err != nil || integration == nil || !integration.Enabled {
		return false, domain, "Resend integration is not configured. Add your API key in Authentication → Integrations."
	}
	apiKeyEnc, _ := integration.Credentials["api_key_enc"].(string)
	apiKey, err := crypto.Decrypt(s.cryptoKey, apiKeyEnc)
	if err != nil {
		return false, domain, "Could not decrypt Resend API key."
	}

	// Call Resend GET /domains
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.resend.com/domains", nil)
	if err != nil {
		return false, domain, "Could not build domain verification request."
	}
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return false, domain, fmt.Sprintf("Resend domain check failed: %s", err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return false, domain, "Resend API key is invalid or has expired. Update it in Authentication → Integrations."
	}
	if resp.StatusCode != http.StatusOK {
		return false, domain, fmt.Sprintf("Resend domain check returned HTTP %d. Try again later.", resp.StatusCode)
	}

	// Parse Resend domain list response: {"data": [{"name": "...", "status": "verified", ...}]}
	var resendResp struct {
		Data []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&resendResp); err != nil {
		return false, domain, "Could not parse Resend domain list response."
	}

	for _, d := range resendResp.Data {
		if strings.EqualFold(d.Name, domain) {
			if strings.EqualFold(d.Status, "verified") {
				return true, domain, fmt.Sprintf("Domain %s is verified in Resend.", domain)
			}
			return false, domain, fmt.Sprintf("Domain %s is registered in Resend but not yet verified. Complete DNS verification at resend.com/domains.", domain)
		}
	}
	return false, domain, fmt.Sprintf("Domain %s is not found in your Resend account. Add it at resend.com/domains.", domain)
}

func (s *NotificationServices) resolveSMSProvider(ctx context.Context, projectID uuid.UUID, settings *notificationmodel.NotificationSettings) (notificationprovider.Provider, error) {
	// SMS routing must be explicit. An empty selection must never silently
	// promote a second paid gateway when the preferred one is unavailable.
	if settings == nil || settings.SMSProvider == "" {
		return nil, notificationerrors.ErrProviderNotConfigured
	}
	for _, providerName := range []authmodel.IntegrationProvider{
		authmodel.IntegrationProviderAfricasTalking,
		authmodel.IntegrationProviderHormuud,
	} {
		if string(providerName) != settings.SMSProvider {
			continue
		}
		integration, err := s.integRepo.FindByProvider(ctx, projectID, providerName)
		if err != nil || integration == nil {
			continue
		}
		if !integration.Enabled {
			continue
		}
		if providerName == authmodel.IntegrationProviderHormuud {
			// Same stored credentials and adapter as Auth SMS.
			sender, err := messaging.NewSMSProvider(integration.Provider, integration.Credentials, s.cryptoKey)
			if err != nil {
				return nil, notificationerrors.ErrProviderNotConfigured
			}
			return smsprovider.NewHormuudProvider(sender), nil
		}

		apiKeyEnc, _ := integration.Credentials["api_key_enc"].(string)
		apiKey, err := crypto.Decrypt(s.cryptoKey, apiKeyEnc)
		if err != nil {
			continue
		}
		username, _ := integration.Credentials["username"].(string)
		senderID, _ := integration.Credentials["sender_id"].(string)

		switch providerName {
		case authmodel.IntegrationProviderAfricasTalking:
			return smsprovider.NewAfricasTalkingProvider(apiKey, username, senderID), nil
		}
	}
	return nil, notificationerrors.ErrProviderNotConfigured
}

func (s *NotificationServices) resolvePushProvider(ctx context.Context, projectID uuid.UUID) (notificationprovider.Provider, error) {
	// Push provider credentials are owned by the Notification Engine.
	// They are stored in notification_push_providers, NOT in auth_integrations.
	pp, err := s.repo.GetPushProvider(ctx, projectID)
	if err != nil || pp == nil {
		return nil, notificationerrors.ErrPushConfigNotFound
	}
	if !pp.IsActive {
		return nil, notificationerrors.ErrProviderNotConfigured
	}

	projectIDVal, err := crypto.Decrypt(s.cryptoKey, pp.FCMProjectIDEnc)
	if err != nil {
		return nil, fmt.Errorf("notification: decrypt fcm project_id: %w", err)
	}
	clientEmail, err := crypto.Decrypt(s.cryptoKey, pp.ClientEmailEnc)
	if err != nil {
		return nil, fmt.Errorf("notification: decrypt fcm client_email: %w", err)
	}
	privateKey, err := crypto.Decrypt(s.cryptoKey, pp.PrivateKeyEnc)
	if err != nil {
		return nil, fmt.Errorf("notification: decrypt fcm private_key: %w", err)
	}
	tokenURI, err := crypto.Decrypt(s.cryptoKey, pp.TokenURIEnc)
	if err != nil {
		return nil, fmt.Errorf("notification: decrypt fcm token_uri: %w", err)
	}
	return pushprovider.NewFCMProvider(projectIDVal, clientEmail, privateKey, tokenURI), nil
}

// ── Base Context ──────────────────────────────────────────────────────────────

// buildBaseContext queries the database to build the automatic base context for
// template rendering. It loads data the backend already knows from project_id and
// recipient_id, so external applications never need to send these values.
//
// Namespace layout populated here:
//
//	user → auth_users row for the recipient (id, full_name, email, phone)
//	app  → projects row for the project (name)
//
// If the recipient is not found in auth_users (anonymous caller, non-UUID ID, or
// user from a different project), the user namespace is omitted silently — delivery
// still proceeds; templates that reference {{user.*}} simply leave those
// placeholders unreplaced.
func (s *NotificationServices) buildBaseContext(ctx context.Context, projectID uuid.UUID, recipientID string) map[string]interface{} {
	base := map[string]interface{}{}

	// ── app namespace: load project name ─────────────────────────────────────
	var projectName string
	if err := s.db.QueryRowContext(ctx,
		`SELECT name FROM projects WHERE id = $1`,
		projectID,
	).Scan(&projectName); err == nil && projectName != "" {
		base["app"] = map[string]interface{}{
			"name": projectName,
		}
	}

	// ── app namespace: augment with notification settings ─────────────────────
	// default_from_email → app.support_email (email footer, reply-to links)
	// default_from_name  → app.from_name     (sender display name in emails)
	// If app was not set above (project not found), initialise it here.
	var settingsFromEmail, settingsFromName sql.NullString
	if err := s.db.QueryRowContext(ctx,
		`SELECT default_from_email, default_from_name FROM notification_settings WHERE project_id = $1`,
		projectID,
	).Scan(&settingsFromEmail, &settingsFromName); err == nil {
		appCtx, _ := base["app"].(map[string]interface{})
		if appCtx == nil {
			appCtx = map[string]interface{}{}
		}
		if settingsFromEmail.Valid && settingsFromEmail.String != "" {
			appCtx["support_email"] = settingsFromEmail.String
		}
		if settingsFromName.Valid && settingsFromName.String != "" {
			appCtx["from_name"] = settingsFromName.String
		}
		base["app"] = appCtx
	}

	// ── user namespace: load auth_users by recipient_id ───────────────────────
	if recipientID != "" {
		var (
			userIDStr string
			fullName  string
			email     sql.NullString
			phone     sql.NullString
			username  sql.NullString
		)
		err := s.db.QueryRowContext(ctx,
			`SELECT id::text, COALESCE(full_name, ''), email, phone, username
			 FROM auth_users
			 WHERE project_id = $1 AND id::text = $2 AND deleted_at IS NULL`,
			projectID, recipientID,
		).Scan(&userIDStr, &fullName, &email, &phone, &username)
		if err == nil {
			userCtx := map[string]interface{}{
				"id":        userIDStr,
				"full_name": fullName,
			}
			if email.Valid && email.String != "" {
				userCtx["email"] = email.String
			}
			if phone.Valid && phone.String != "" {
				userCtx["phone"] = phone.String
			}
			if username.Valid && username.String != "" {
				userCtx["username"] = username.String
			}
			base["user"] = userCtx
		}
	}

	// ── TRACE: log exactly what buildBaseContext returns ──────────────────────
	{
		finalAppName := "(not set — project query returned no row or empty name)"
		if appMap, ok := base["app"].(map[string]interface{}); ok {
			if n, ok := appMap["name"].(string); ok && n != "" {
				finalAppName = n
			}
		}
		finalUserName := "(not set)"
		if userMap, ok := base["user"].(map[string]interface{}); ok {
			if n, ok := userMap["full_name"].(string); ok {
				finalUserName = n
			}
		}
		slog.Info("TRACE buildBaseContext returning",
			"project_id", projectID,
			"recipient_id", recipientID,
			"app_name_from_projects_table", projectName,
			"base_app_name_final", finalAppName,
			"base_user_full_name_final", finalUserName,
		)
	}

	return base
}

// ── Auth Variable Lookup ──────────────────────────────────────────────────────

// loadAuthUserFlat fetches all safe-to-expose columns from auth_users for the
// given recipient and returns them as a flat string map keyed by column name.
//
// The injection loop contains NO per-field branching — every column returned
// by the SELECT is added to the map automatically. Adding a new column to the
// query immediately makes it available as a template variable (e.g. {{country}},
// {{avatar_url}}, {{timezone}}) with zero further code changes.
//
// Sensitive columns (password_hash, verification_token, last_ip) are excluded
// from the SELECT query; they are never present in the output map.
//
// Derived convenience fields that do not exist as DB columns are appended after
// the dynamic scan:
//
//	first_name   — first word of full_name
//	last_name    — remainder of full_name after the first space
//	phone_number — alias for phone (common template convention)
func (s *NotificationServices) loadAuthUserFlat(
	ctx context.Context, projectID uuid.UUID, recipientID string,
) map[string]string {
	if recipientID == "" {
		return nil
	}

	// Only safe-to-expose columns are listed here. Sensitive fields such as
	// password_hash, verification_token, and last_ip are intentionally omitted.
	// Every column in this SELECT becomes a valid {{key}} in templates automatically.
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			id::text                    AS id,
			public_id,
			COALESCE(full_name, '')     AS full_name,
			email,
			phone,
			username,
			avatar_url,
			country,
			timezone,
			provider,
			verified::text              AS verified,
			phone_verified::text        AS phone_verified
		FROM auth_users
		WHERE project_id = $1 AND id::text = $2 AND deleted_at IS NULL
		LIMIT 1`,
		projectID, recipientID,
	)
	if err != nil {
		slog.Warn("notification: loadAuthUserFlat query failed",
			"recipient_id", recipientID,
			"error", err,
		)
		return nil
	}
	defer rows.Close()

	if !rows.Next() {
		return nil
	}

	cols, err := rows.Columns()
	if err != nil {
		return nil
	}

	// Allocate one interface{} per column; scan into pointer-to-interface.
	rawVals := make([]interface{}, len(cols))
	scanPtrs := make([]interface{}, len(cols))
	for i := range rawVals {
		scanPtrs[i] = &rawVals[i]
	}
	if err := rows.Scan(scanPtrs...); err != nil {
		slog.Warn("notification: loadAuthUserFlat scan failed",
			"recipient_id", recipientID,
			"error", err,
		)
		return nil
	}

	// Dynamic injection: iterate columns without naming any field individually.
	// Every non-empty column value becomes a template variable automatically.
	flat := make(map[string]string, len(cols)+4)
	for i, col := range cols {
		switch v := rawVals[i].(type) {
		case string:
			if v != "" {
				flat[col] = v
			}
		case []byte:
			if len(v) > 0 {
				flat[col] = string(v)
			}
		case bool:
			flat[col] = strconv.FormatBool(v)
		case int64:
			flat[col] = strconv.FormatInt(v, 10)
		case time.Time:
			flat[col] = v.UTC().Format(time.RFC3339)
			// nil → column is NULL; omit so the placeholder stays unresolved.
		}
	}

	// Derived convenience fields — not DB columns, but common in templates.
	// These are the only named fields in this function; they are additions,
	// not conditionals on what the renderer is allowed to resolve.
	if fullName := flat["full_name"]; fullName != "" {
		if idx := strings.Index(fullName, " "); idx > 0 {
			flat["first_name"] = fullName[:idx]
			flat["last_name"] = strings.TrimSpace(fullName[idx+1:])
		} else {
			flat["first_name"] = fullName
		}
	}
	if phone, ok := flat["phone"]; ok {
		flat["phone_number"] = phone // common template alias for phone
	}

	slog.Info("notification: loadAuthUserFlat resolved",
		"recipient_id", recipientID,
		"field_count", len(flat),
	)
	return flat
}

// ── Recipient Contact Resolution ──────────────────────────────────────────────

// resolveRecipientContact looks up the email and phone_number for a recipient
// from the auth_users table using recipient_id as the single source of truth.
//
// Returns empty strings (not an error) when the user is not found or the
// field is NULL — callers treat an empty result as a graceful skip condition.
// A non-nil error indicates a transient DB failure that should trigger a retry.
func (s *NotificationServices) resolveRecipientContact(ctx context.Context, projectID uuid.UUID, recipientID string) (email, phone string, err error) {
	if recipientID == "" {
		return "", "", nil
	}
	// COALESCE converts NULL → '' so we can scan directly into string variables.
	err = s.db.QueryRowContext(ctx, `
		SELECT COALESCE(email, ''), COALESCE(phone, '')
		FROM auth_users
		WHERE project_id = $1 AND id::text = $2 AND deleted_at IS NULL`,
		projectID, recipientID,
	).Scan(&email, &phone)
	if err == sql.ErrNoRows {
		return "", "", nil
	}
	return email, phone, err
}

// normalizePhoneE164 ensures a phone number is in E.164 format (+CCNUMBER).
//
// Numbers already in E.164 (leading "+") are returned unchanged after stripping
// common formatting characters (spaces, dashes, dots, parentheses).
// The "00" international dialling prefix is converted to "+".
// Numbers that arrive without any prefix are returned as-is — they may fail
// validation at the SMS provider, which is a configuration error on the user
// record, not a transient failure.
//
// The backend never assumes a country code. It uses the number exactly as stored
// in auth_users.phone. The only transformation applied is stripping formatting
// characters and converting the 00-prefix.
func normalizePhoneE164(phone string) string {
	r := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "")
	phone = r.Replace(strings.TrimSpace(phone))
	if phone == "" {
		return ""
	}
	// Convert 00-prefixed international numbers to + prefix (e.g. 00252... → +252...)
	if strings.HasPrefix(phone, "00") {
		phone = "+" + phone[2:]
	}
	return phone
}

// normalizeEventKey canonicalizes an event_key for storage and lookup:
// leading/trailing whitespace is trimmed and the key is lowercased.
//
// event_key is the sole lookup column for TriggerEvent (GetEventByKeyV2 does
// a byte-exact WHERE e.event_key = $2 match), and the only place that
// enforced lowercasing before this fix was the admin dashboard's UI
// (onChange handler on the event-key input) — a client-side-only guard that
// any direct API caller (curl, Postman, the SDK, a manually-created event)
// can bypass. Applying the same normalization on both the write path
// (CreateEventV2) and the read path (TriggerEvent) guarantees a manually or
// programmatically created event can always be triggered, regardless of the
// casing/whitespace the caller used at either step.
func normalizeEventKey(key string) string {
	return strings.ToLower(strings.TrimSpace(key))
}

// ── Engine Context ────────────────────────────────────────────────────────────

// buildEngineContext constructs the engine-owned context namespaces for a scheduled
// notification execution. These values are generated internally at execution time;
// external applications must never provide them.
//
// Namespaces generated:
//
//	schedule.*  — execution state of the schedule (id, run_count, is_first_run, ...)
//	time.*      — wall-clock values at execution time (today, month_name, quarter, ...)
//	meta.*      — execution metadata (environment, request_id, source, ...)
//	trigger.*   — trigger invocation info (id, type, created_at)
//	system.*    — infrastructure info (hostname, region, provider)
func buildEngineContext(s *notificationmodel.NotificationSchedule, triggerID, triggerType string) map[string]interface{} {
	now := time.Now().UTC()

	// ── schedule.* ────────────────────────────────────────────────────────────
	// run_count reflects the number AFTER this execution so templates can show
	// "Run 3 of 12" in the delivered notification.
	runCount := s.RunCount + 1
	isFirstRun := s.RunCount == 0
	isLastRun := s.MaxRuns != nil && runCount >= *s.MaxRuns

	scheduleCtx := map[string]interface{}{
		"id":             s.ID.String(),
		"name":           s.Name,
		"type":           s.ScheduleType,
		"status":         s.Status,
		"channel":        s.Channel,
		"timezone":       "UTC",
		"run_count":      runCount,
		"is_first_run":   isFirstRun,
		"is_last_run":    isLastRun,
		"retry_count":    0,
		"recipient_type": s.RecipientType,
		"recipient_ref":  s.RecipientRef,
		"started_at":     now.Format(time.RFC3339),
		"created_at":     s.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":     s.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if s.CronExpression != "" {
		scheduleCtx["cron"] = s.CronExpression
	}
	if s.MaxRuns != nil {
		scheduleCtx["max_runs"] = *s.MaxRuns
	}
	if s.TemplateID != nil {
		scheduleCtx["template"] = s.TemplateID.String()
	}
	if s.LastRunAt != nil {
		scheduleCtx["last_run_at"] = s.LastRunAt.UTC().Format(time.RFC3339)
	}
	// next_run_at: for recurring schedules, compute the run after this one.
	// For once schedules, there is no next run.
	if s.CronExpression != "" {
		if nextT, err := nextCronTime(s.CronExpression, now, loadTimezone(s.Timezone)); err == nil {
			scheduleCtx["next_run_at"] = nextT.Format(time.RFC3339)
		}
	} else if s.NextRunAt != nil {
		scheduleCtx["next_run_at"] = s.NextRunAt.UTC().Format(time.RFC3339)
	}

	// ── time.* ────────────────────────────────────────────────────────────────
	_, isoWeek := now.ISOWeek()
	quarter := (int(now.Month())-1)/3 + 1
	timeCtx := map[string]interface{}{
		"now":        now.Format("2006-01-02 15:04:05"),
		"today":      now.Format("2006-01-02"),
		"tomorrow":   now.Add(24 * time.Hour).Format("2006-01-02"),
		"yesterday":  now.Add(-24 * time.Hour).Format("2006-01-02"),
		"weekday":    now.Weekday().String(),
		"week":       isoWeek,
		"month":      int(now.Month()),
		"month_name": now.Month().String(),
		"year":       now.Year(),
		"day":        now.Day(),
		"hour":       now.Hour(),
		"minute":     now.Minute(),
		"second":     now.Second(),
		"quarter":    quarter,
		"iso8601":    now.Format(time.RFC3339),
		"unix":       now.Unix(),
		"timezone":   "UTC",
	}

	// ── meta.* ────────────────────────────────────────────────────────────────
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = os.Getenv("GO_ENV")
	}
	if env == "" {
		env = "production"
	}
	metaCtx := map[string]interface{}{
		"environment":    env,
		"source":         "scheduler",
		"request_id":     uuid.New().String(),
		"correlation_id": triggerID,
		"version":        "1.0",
		"locale":         "en",
	}

	// ── trigger.* ─────────────────────────────────────────────────────────────
	triggerCtx := map[string]interface{}{
		"id":         triggerID,
		"type":       triggerType,
		"source":     "schedule_runner",
		"created_at": now.Format(time.RFC3339),
	}

	// ── system.* ──────────────────────────────────────────────────────────────
	hostname, _ := os.Hostname()
	systemCtx := map[string]interface{}{
		"hostname":       hostname,
		"engine_version": "1.0",
		"provider":       s.Channel,
		"region":         os.Getenv("APP_REGION"),
	}

	return map[string]interface{}{
		"schedule": scheduleCtx,
		"time":     timeCtx,
		"meta":     metaCtx,
		"trigger":  triggerCtx,
		"system":   systemCtx,
	}
}

// ── Time parsing utilities ──────────────────────────────────────────────────────

// flexTimeFormats lists the date-time formats accepted by parseFlexTime,
// in order of specificity. The first successful parse wins.
var flexTimeFormats = []string{
	time.RFC3339Nano,      // 2006-01-02T15:04:05.999999999Z07:00
	time.RFC3339,          // 2006-01-02T15:04:05Z07:00
	"2006-01-02T15:04:05", // no timezone — treated as UTC
	"2006-01-02T15:04",    // short ISO — no seconds, no timezone
	"2006-01-02 15:04:05", // space separator — no timezone
	"2006-01-02 15:04",    // space separator — short
}

// parseFlexTime parses a date-time string in any of the accepted formats and
// returns the result in UTC. Returns an error if no format matches.
func parseFlexTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, f := range flexTimeFormats {
		if t, err := time.Parse(f, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf(
		"cannot parse %q as a date-time; accepted formats: RFC3339, YYYY-MM-DDTHH:mm, YYYY-MM-DD HH:mm:ss",
		s,
	)
}

// parseFlexTimeInZone is like parseFlexTime but interprets timezone-naive
// date-time strings in loc instead of UTC, so that a user who enters "20:06"
// in Africa/Nairobi gets 17:06 UTC stored — not 20:06 UTC.
// Timezone-aware strings (RFC3339 / RFC3339Nano) carry their own offset and
// are always converted to UTC regardless of loc.
func parseFlexTimeInZone(s string, loc *time.Location) (time.Time, error) {
	s = strings.TrimSpace(s)
	// Timezone-aware: parse normally, convert to UTC.
	for _, f := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(f, s); err == nil {
			return t.UTC(), nil
		}
	}
	// Timezone-naive: parse in loc so the face value is preserved.
	for _, f := range []string{
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	} {
		if t, err := time.ParseInLocation(f, s, loc); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf(
		"cannot parse %q as a date-time; accepted formats: RFC3339, YYYY-MM-DDTHH:mm, YYYY-MM-DD HH:mm:ss",
		s,
	)
}

// loadTimezone returns the *time.Location for an IANA timezone name.
// Returns time.UTC if name is empty or unrecognized.
func loadTimezone(name string) *time.Location {
	if name == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

// ── Cron utilities ─────────────────────────────────────────────────────────────

// parseCronField parses a standard cron field value into a sorted slice of
// matching integers in [min, max]. Supports wildcards (*), ranges (1-5),
// lists (1,3,5), steps (*/2, 1-5/2), and combinations.
func parseCronField(field string, min, max int) ([]int, error) {
	seen := make(map[int]bool)

	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Detect step
		step := 1
		base := part
		if idx := strings.Index(part, "/"); idx >= 0 {
			var err error
			step, err = strconv.Atoi(strings.TrimSpace(part[idx+1:]))
			if err != nil || step < 1 {
				return nil, fmt.Errorf("schedule: invalid cron step in %q", part)
			}
			base = strings.TrimSpace(part[:idx])
		}

		// Determine range
		var lo, hi int
		switch {
		case base == "*":
			lo, hi = min, max
		case strings.Contains(base, "-"):
			idx := strings.Index(base, "-")
			var e1, e2 error
			lo, e1 = strconv.Atoi(strings.TrimSpace(base[:idx]))
			hi, e2 = strconv.Atoi(strings.TrimSpace(base[idx+1:]))
			if e1 != nil || e2 != nil || lo > hi {
				return nil, fmt.Errorf("schedule: invalid cron range %q", base)
			}
		default:
			v, err := strconv.Atoi(base)
			if err != nil {
				return nil, fmt.Errorf("schedule: invalid cron value %q", base)
			}
			lo, hi = v, v
		}

		for v := lo; v <= hi; v += step {
			// Normalise Sunday: cron allows both 0 and 7 for Sunday
			nv := v
			if max == 6 && nv == 7 {
				nv = 0
			}
			if nv >= min && nv <= max {
				seen[nv] = true
			}
		}
	}

	result := make([]int, 0, len(seen))
	for v := range seen {
		result = append(result, v)
	}
	sort.Ints(result)
	return result, nil
}

// nextCronTime returns the earliest time strictly after `after` that satisfies
// the standard 5-field cron expression `expr` ("min hour dom month dow").
// tz is the timezone for evaluation; pass time.UTC when no timezone is configured.
// Returns an error for malformed expressions or expressions that cannot fire
// within 4 years.
func nextCronTime(expr string, after time.Time, tz *time.Location) (time.Time, error) {
	if tz == nil {
		tz = time.UTC
	}

	fields := strings.Fields(strings.TrimSpace(expr))
	if len(fields) != 5 {
		return time.Time{}, fmt.Errorf("schedule: cron requires 5 fields, got %d in %q", len(fields), expr)
	}

	mins, err := parseCronField(fields[0], 0, 59)
	if err != nil {
		return time.Time{}, err
	}
	hours, err := parseCronField(fields[1], 0, 23)
	if err != nil {
		return time.Time{}, err
	}
	// Dom uses 1-31; day-of-week normalises 0-6 (Sunday=0, also accepts 7→0)
	doms, err := parseCronField(fields[2], 1, 31)
	if err != nil {
		return time.Time{}, err
	}
	months, err := parseCronField(fields[3], 1, 12)
	if err != nil {
		return time.Time{}, err
	}
	dows, err := parseCronField(fields[4], 0, 6)
	if err != nil {
		return time.Time{}, err
	}

	if len(mins) == 0 || len(hours) == 0 || len(doms) == 0 || len(months) == 0 || len(dows) == 0 {
		return time.Time{}, fmt.Errorf("schedule: cron %q produced empty field set", expr)
	}

	// Build fast lookup maps
	domMap := make(map[int]bool, len(doms))
	for _, d := range doms {
		domMap[d] = true
	}
	dowMap := make(map[int]bool, len(dows))
	for _, d := range dows {
		dowMap[d] = true
	}

	// vixie-cron semantics: if both dom and dow are restricted (non-wildcard), a
	// day matches when EITHER dom OR dow matches. If only one is restricted, only
	// that one is consulted.
	domWild := fields[2] == "*" || fields[2] == "?"
	dowWild := fields[4] == "*" || fields[4] == "?"

	inSlice := func(s []int, v int) bool {
		for _, x := range s {
			if x == v {
				return true
			}
			if x > v {
				return false
			}
		}
		return false
	}

	// Start 1 minute after `after`, truncated to whole minute
	t := after.In(tz).Truncate(time.Minute).Add(time.Minute)
	limit := after.Add(4 * 365 * 24 * time.Hour)

	for t.Before(limit) {
		// ── Month check ───────────────────────────────────────────────────────
		if !inSlice(months, int(t.Month())) {
			found := false
			for i := 0; i < 13; i++ {
				t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, tz)
				if inSlice(months, int(t.Month())) {
					found = true
					break
				}
			}
			if !found {
				break
			}
			continue
		}

		// ── Day check (dom + dow) ─────────────────────────────────────────────
		dom := t.Day()
		dow := int(t.Weekday()) // 0 = Sunday
		var dayMatch bool
		switch {
		case domWild && dowWild:
			dayMatch = true
		case !domWild && !dowWild:
			dayMatch = domMap[dom] || dowMap[dow]
		case domWild:
			dayMatch = dowMap[dow]
		default: // dowWild
			dayMatch = domMap[dom]
		}
		if !dayMatch {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, tz)
			continue
		}

		// ── Hour check ────────────────────────────────────────────────────────
		if !inSlice(hours, t.Hour()) {
			found := false
			for _, h := range hours {
				if h > t.Hour() {
					t = time.Date(t.Year(), t.Month(), t.Day(), h, 0, 0, 0, tz)
					found = true
					break
				}
			}
			if !found {
				t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, tz)
			}
			continue
		}

		// ── Minute check ─────────────────────────────────────────────────────
		if !inSlice(mins, t.Minute()) {
			found := false
			for _, m := range mins {
				if m > t.Minute() {
					t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), m, 0, 0, tz)
					found = true
					break
				}
			}
			if !found {
				t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, tz)
			}
			continue
		}

		// All fields match
		return t.UTC(), nil
	}

	return time.Time{}, fmt.Errorf("schedule: cron %q has no occurrence within 4 years", expr)
}

// ── Template rendering ────────────────────────────────────────────────────────

// placeholderRe matches {{key}} tokens in a template body or subject.
var placeholderRe = regexp.MustCompile(`\{\{([^}]+)\}\}`)

// renderTemplate resolves all {{key}} placeholders in body using a flat
// dot-notation variable map. Works generically for any namespace and nesting depth:
//
//	{{user.full_name}} → vars["user.full_name"]
//	{{urls.verify}}    → vars["urls.verify"]
//	{{otp.code}}       → vars["otp.code"]
//	{{app.name}}       → vars["app.name"]
//
// The renderer never knows about specific namespaces — it iterates the map and
// replaces every key it finds. Unknown placeholders are left as-is (empty string
// replacement is intentionally skipped to avoid erasing unsupported keys).
func renderTemplate(body string, vars map[string]string) (string, error) {
	if len(vars) == 0 {
		return body, nil
	}
	result := body
	for k, v := range vars {
		placeholder := "{{" + k + "}}"
		if strings.Contains(result, placeholder) {
			// ── TRACE: log every active replacement ───────────────────────────
			slog.Info("TRACE renderTemplate: replacing placeholder",
				"placeholder", placeholder,
				"key", k,
				"value", v,
				"source_map", "effectiveVars (built by buildEffectiveVars from resolved+template defaults)",
			)
		}
		result = strings.ReplaceAll(result, placeholder, v)
	}
	return result, nil
}

// flattenContext recursively flattens a nested context map into a flat
// dot-notation key → string value map for use by renderTemplate.
//
//	{"user": {"full_name": "Ahmed", "email": "a@b.com"}}
//	→ {"user.full_name": "Ahmed", "user.email": "a@b.com"}
//
//	{"urls": {"verify": "https://..."}}
//	→ {"urls.verify": "https://..."}
//
// This is the only function that knows about map structure. The renderer only
// sees a flat map[string]string and does not need to understand nesting.
func flattenContext(m map[string]interface{}, prefix string, out map[string]string) {
	for k, v := range m {
		key := k
		if prefix != "" {
			key = prefix + "." + k
		}
		switch val := v.(type) {
		case map[string]interface{}:
			flattenContext(val, key, out)
		case string:
			out[key] = val
		case bool:
			if val {
				out[key] = "true"
			} else {
				out[key] = "false"
			}
		case nil:
			out[key] = ""
		default:
			// Numbers, arrays, unknown types: JSON-encode as string
			b, _ := json.Marshal(val)
			out[key] = string(b)
		}
	}
}

// deepMerge recursively merges overlay into base. When both base and overlay
// contain the same key and both values are nested maps, they are merged
// recursively rather than the base value being overwritten. This ensures that
// base-provided namespace keys (e.g. app.name from projects) survive when
// dynamic context only adds sibling keys (e.g. app.support_email) to the same
// namespace.
//
// Neither input map is mutated — a fresh map is always returned.
func deepMerge(base, overlay map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{}, len(base)+len(overlay))
	for k, v := range base {
		result[k] = v
	}
	for k, v := range overlay {
		if baseVal, ok := result[k]; ok {
			baseMap, baseIsMap := baseVal.(map[string]interface{})
			overlayMap, overlayIsMap := v.(map[string]interface{})
			if baseIsMap && overlayIsMap {
				result[k] = deepMerge(baseMap, overlayMap)
				continue
			}
		}
		result[k] = v
	}
	return result
}

// extractPlaceholders returns all unique {{key}} placeholder names found in text,
// in discovery order with duplicates removed.
func extractPlaceholders(text string) []string {
	matches := placeholderRe.FindAllStringSubmatch(text, -1)
	seen := make(map[string]bool, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		key := strings.TrimSpace(m[1])
		if !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	return out
}

// ── Template Variable Contract ────────────────────────────────────────────────

// parseTemplateVars decodes the template.Variables JSONB field (stored as
// interface{} after DB unmarshaling) into a typed slice of TemplateVariable.
// Returns nil if Variables is nil, empty, or cannot be decoded.
//
// The schema stores variables as:
//
//	[{"name":"app.name","required":true,"default":""},{"name":"urls.verify","required":false,"default":"https://..."}]
func parseTemplateVars(raw interface{}) []notificationmodel.TemplateVariable {
	// ── TRACE: parseTemplateVars ──────────────────────────────────────────────
	if raw == nil {
		slog.Info("TRACE parseTemplateVars: raw is nil → returning nil (no variable definitions)")
		return nil
	}
	b, err := json.Marshal(raw)
	if err != nil {
		slog.Info("TRACE parseTemplateVars: json.Marshal failed → returning nil",
			"error", err,
			"raw_type", fmt.Sprintf("%T", raw),
		)
		return nil
	}
	slog.Info("TRACE parseTemplateVars: marshaled raw to JSON",
		"json", string(b),
		"raw_go_type", fmt.Sprintf("%T", raw),
	)
	if string(b) == "null" || string(b) == "[]" {
		slog.Info("TRACE parseTemplateVars: JSON is null or empty array → returning nil (zero variable definitions)")
		return nil
	}
	var defs []notificationmodel.TemplateVariable
	if err := json.Unmarshal(b, &defs); err != nil {
		slog.Info("TRACE parseTemplateVars: json.Unmarshal failed → returning nil",
			"error", err,
			"json", string(b),
		)
		return nil
	}
	slog.Info("TRACE parseTemplateVars: decoded successfully",
		"var_def_count", len(defs),
	)
	for i, d := range defs {
		slog.Info("TRACE parseTemplateVars: variable definition",
			"index", i,
			"name", d.Name,
			"required", d.Required,
			"default", d.Default,
			"default_is_empty", d.Default == "",
		)
	}
	return defs
}

// buildEffectiveVars constructs the final variable map used by the renderer.
//
// Priority contract (authoritative, deterministic, no fuzzy matching):
//
//	STEP 1 — Template Variable Default (HIGHEST PRIORITY)
//	  For each variable declared in the template:
//	  If the template author supplied a non-empty Default value, that value is
//	  used unconditionally. Dynamic resolution is skipped entirely for that key.
//	  Runtime context, database values, and all other sources cannot override a
//	  configured Default. The template author's intent is authoritative.
//
//	STEP 2 — Dynamic Resolution (only when Default is absent or empty)
//	  The resolved map already contains the merged result of all dynamic layers
//	  (highest to lowest priority):
//	    Engine Context  (schedule.*, time.*, meta.*, trigger.*)
//	    Runtime Context (application-supplied variables)
//	    Base Context    (DB: app.name, app.support_email, user.full_name, etc.)
//	  If the exact key exists in resolved → use that value.
//
//	STEP 3 — Unresolved
//	  Key has no Default and was not found in any dynamic layer.
//	  The placeholder remains as-is (e.g. {{app.name}}) in the rendered output.
//
// Strict key lookup — no substitution, no fuzzy matching, no aliases.
// {{app.name}} is satisfied ONLY by key "app.name".
// "project.name", "organization.name", "title", etc. are never substituted.
//
// Superseded by resolveTemplateVars (which includes DB Collection lookup at Priority 2).
// Kept for reference; not called by any pipeline code.
func buildEffectiveVars(resolved map[string]string, defs []notificationmodel.TemplateVariable) map[string]string {
	// ── TRACE: buildEffectiveVars entry ──────────────────────────────────────
	slog.Info("TRACE buildEffectiveVars entry",
		"resolved_count", len(resolved),
		"var_def_count", len(defs),
		"resolved_app_name", resolved["app.name"],
		"resolved_user_full_name", resolved["user.full_name"],
	)
	if len(defs) == 0 {
		slog.Info("TRACE buildEffectiveVars: defs is EMPTY — template variable defaults will NOT be applied. resolved map is returned as-is.")
	}

	// Start from a shallow copy of dynamically resolved variables.
	// We never mutate the input map.
	effective := make(map[string]string, len(resolved)+len(defs))
	for k, v := range resolved {
		effective[k] = v
	}

	// Apply Template Variable Definitions.
	// A non-empty Default is authoritative and overrides any dynamically resolved
	// value for the same key. An empty Default leaves the resolved value intact.
	for _, def := range defs {
		if def.Name == "" {
			continue
		}
		resolvedVal, resolvedExists := resolved[def.Name]
		if def.Default != "" {
			// Template author explicitly configured a default — it is the final value.
			slog.Info("TRACE buildEffectiveVars: DEFAULT WINS",
				"key", def.Name,
				"default", def.Default,
				"resolved_value", resolvedVal,
				"resolved_existed", resolvedExists,
				"final", def.Default,
				"reason", "def.Default != '' → default overrides resolved",
			)
			effective[def.Name] = def.Default
		} else {
			// Empty default — keep the resolved value (or leave absent).
			slog.Info("TRACE buildEffectiveVars: RESOLVED WINS (default is empty)",
				"key", def.Name,
				"default", "(empty)",
				"resolved_value", resolvedVal,
				"resolved_existed", resolvedExists,
				"final", effective[def.Name],
				"reason", "def.Default == '' → keeping resolved value from context layers",
			)
		}
	}

	slog.Info("TRACE buildEffectiveVars exit",
		"effective_app_name", effective["app.name"],
		"effective_user_full_name", effective["user.full_name"],
	)
	return effective
}

// ── Variable Collection Lookup ────────────────────────────────────────────────

// lookupCollectionKey searches ALL db_documents for the given project for an
// EXACT top-level JSONB field key match. This implements Priority 2 of the
// template variable resolution pipeline.
//
// The search is across every collection, every document, every field in the
// project's document store (db_documents). Lookup contract:
//
//	Template Variable key "app.name"   → searches for JSONB field "app.name"
//	Template Variable key "guul.user"  → searches for JSONB field "guul.user"
//	Template Variable key "theme"      → searches for JSONB field "theme"
//
// The key is always the exact string from the Template Variable definition.
// No prefix matching, no fuzzy matching, no namespace expansion, no aliasing.
// "app.name" will NEVER match a nested {"app": {"name": "..."}} — only a
// top-level field whose name is literally the string "app.name".
//
// When the same key exists in multiple documents, the document created earliest
// (ORDER BY created_at ASC) is preferred, making the result deterministic.
//
// Performance: uses the jsonb_ops GIN index added by migration 006.
func (s *NotificationServices) lookupCollectionKey(ctx context.Context, projectID uuid.UUID, key string) (string, bool) {
	var value, collection, docID string

	// data->>$2 extracts the top-level JSONB field named exactly $2 as TEXT.
	// The IS NOT NULL guard skips documents where the field is absent or JSON null.
	// No ? operator is used here to avoid any driver escaping ambiguity.
	err := s.db.QueryRowContext(ctx,
		`SELECT data->>$2, collection, doc_id
		 FROM db_documents
		 WHERE project_id = $1
		   AND is_deleted = FALSE
		   AND (data->>$2) IS NOT NULL
		 ORDER BY created_at ASC
		 LIMIT 1`,
		projectID, key,
	).Scan(&value, &collection, &docID)

	if err != nil {
		slog.Info("DATABASE LOOKUP: no exact match found in any collection",
			"template_key", key,
			"project_id", projectID,
			"fallback", "Base Context",
		)
		return "", false
	}

	slog.Info("DATABASE LOOKUP: MATCH FOUND",
		"template_key", key,
		"collection", collection,
		"doc_id", docID,
		"value", value,
	)
	return value, true
}

// resolveTemplateVars is the single variable resolution entry point for ALL
// notification pipelines: Events, Schedules, Manual Send, Queue, Push, Email,
// SMS, and In-App. It replaces the parseTemplateVars + buildEffectiveVars pair.
//
// Resolution priority (highest → lowest) for each Template Variable key:
//
//	Priority 1 — Template Variable Default (non-empty)
//	  The template author's intent is authoritative. Used immediately; no lookup.
//
//	Priority 2 — Database Collections (exact JSONB field key match)
//	  Searches all db_documents for the project for a top-level JSONB field
//	  whose name matches the Template Variable key exactly.
//	  Works for any key — "app.name", "guul.user", "company.support.email",
//	  "settings.theme", "invoice.id" — no namespace assumptions, no aliasing.
//
//	Priority 3–5 — Merged Context (Base → Runtime → Engine)
//	  Pre-merged into the resolved map before Send is called:
//	    Base Context    buildBaseContext()  — project name, user info from DB
//	    Runtime Context schedule.Variables / event.Variables — app-supplied
//	    Engine Context  buildEngineContext() — schedule.*, time.*, meta.*
//
//	Priority 6 — Unresolved
//	  Placeholder left as-is in rendered output (e.g. {{app.name}}).
//
// Contract: the Template Variable key is used verbatim at every lookup stage.
// "app.name" is never satisfied by "project.name" or any other field.
// Any key — including "guul.user", "settings.theme.color" — is resolved identically.
func (s *NotificationServices) resolveTemplateVars(
	ctx context.Context,
	projectID uuid.UUID,
	resolved map[string]string,
	rawVarDefs interface{},
) map[string]string {
	defs := parseTemplateVars(rawVarDefs)

	// Shallow copy of merged context (base + runtime + engine).
	// This is the fallback for any key not satisfied by Priority 1 or 2.
	effective := make(map[string]string, len(resolved)+len(defs))
	for k, v := range resolved {
		effective[k] = v
	}

	slog.Info("TRACE resolveTemplateVars entry",
		"project_id", projectID,
		"var_def_count", len(defs),
		"resolved_count", len(resolved),
		"resolved_app_name", resolved["app.name"],
	)

	for _, def := range defs {
		if def.Name == "" {
			continue
		}

		// ── Priority 1: Template Variable Default ─────────────────────────────
		if def.Default != "" {
			slog.Info("TRACE resolveTemplateVars: PRIORITY 1 — Template Default wins",
				"key", def.Name,
				"default", def.Default,
				"final", def.Default,
			)
			effective[def.Name] = def.Default
			continue
		}

		// ── Priority 2: Database Collections (exact key lookup) ───────────────
		if val, found := s.lookupCollectionKey(ctx, projectID, def.Name); found {
			slog.Info("TRACE resolveTemplateVars: PRIORITY 2 — DB Collection wins",
				"key", def.Name,
				"collection_value", val,
				"final", val,
			)
			effective[def.Name] = val
			continue
		}

		// ── Priority 3–5: Merged context (base / runtime / engine) ────────────
		ctxVal, ctxFound := resolved[def.Name]
		slog.Info("TRACE resolveTemplateVars: PRIORITY 3-5 — merged context",
			"key", def.Name,
			"context_value", ctxVal,
			"context_found", ctxFound,
		)
		// effective[def.Name] is already populated from the initial copy above.
		// No assignment needed — we leave whatever the merged context provided.
		_ = ctxVal
	}

	slog.Info("TRACE resolveTemplateVars exit",
		"effective_app_name", effective["app.name"],
		"effective_user_full_name", effective["user.full_name"],
	)
	return effective
}

// ── Send ──────────────────────────────────────────────────────────────────────

// Send executes the 4-stage notification delivery pipeline:
//
//  1. Validate  — channel, recipient, settings, channel-enabled, template
//  2. Database  — optionally store payload in a DB collection (hard fail)
//  3. Realtime  — optionally publish to a realtime channel (soft fail — continue)
//  4. Enqueue   — write queue record; for immediate sends, call processQueueItem
//     synchronously; for future sends, return "queued" (worker delivers)
//
// Every failure returns a *notificationerrors.DeliveryError with the exact
// stage, channel, provider, human-readable message, and raw provider response.
// The handler converts this to structured JSON so the frontend never shows
// a generic "Failed to send notification" message.
func (s *NotificationServices) Send(ctx context.Context, projectID uuid.UUID, req notificationdto.SendNotificationRequest) (*notificationdto.SendNotificationResponse, error) {
	start := time.Now()

	// ── Stage 1: Validate ─────────────────────────────────────────────────────
	slog.Info("notification: send pipeline started",
		"project_id", projectID,
		"channel", req.Channel,
		"recipient_id", req.RecipientID,
		"recipient_ref_set", req.RecipientRef != "",
		"collection", req.Collection,
		"realtime_channel", req.RealtimeChannel,
	)

	switch req.Channel {
	case notificationmodel.ChannelInApp, notificationmodel.ChannelPush,
		notificationmodel.ChannelEmail, notificationmodel.ChannelSMS:
	default:
		elapsed := time.Since(start).Milliseconds()
		return nil, notificationerrors.NewDeliveryError("validate", req.Channel, "", notificationerrors.ErrInvalidChannel.Error(), "", elapsed)
	}

	if req.RecipientID == "" && req.RecipientRef == "" {
		elapsed := time.Since(start).Milliseconds()
		return nil, notificationerrors.NewDeliveryError("validate", req.Channel, "", notificationerrors.ErrInvalidRecipient.Error(), "", elapsed)
	}

	settings, err := s.GetSettings(ctx, projectID)
	if err != nil {
		elapsed := time.Since(start).Milliseconds()
		return nil, notificationerrors.NewDeliveryError("validate", req.Channel, "", "Failed to load notification settings: "+err.Error(), "", elapsed)
	}

	// Check channel enabled
	var channelEnabled bool
	switch req.Channel {
	case notificationmodel.ChannelInApp:
		channelEnabled = settings.InAppEnabled
	case notificationmodel.ChannelPush:
		channelEnabled = settings.PushEnabled
	case notificationmodel.ChannelEmail:
		channelEnabled = settings.EmailEnabled
	case notificationmodel.ChannelSMS:
		channelEnabled = settings.SMSEnabled
	}
	if !channelEnabled {
		elapsed := time.Since(start).Milliseconds()
		msg := fmt.Sprintf("The %s notification channel is disabled for this project. Enable it in Notification → Settings.", req.Channel)
		return nil, notificationerrors.NewDeliveryError("validate", req.Channel, "", msg, "", elapsed)
	}

	// Resolve template
	subject := req.Subject
	body := req.Body
	var templateID *uuid.UUID
	if req.TemplateID != nil {
		tmpl, err := s.repo.GetTemplateByID(ctx, *req.TemplateID, projectID)
		if err != nil || tmpl == nil {
			elapsed := time.Since(start).Milliseconds()
			return nil, notificationerrors.NewDeliveryError("validate", req.Channel, "", "Notification template not found.", "", elapsed)
		}
		if !tmpl.IsActive {
			elapsed := time.Since(start).Milliseconds()
			return nil, notificationerrors.NewDeliveryError("validate", req.Channel, "", "The selected notification template is inactive.", "", elapsed)
		}
		templateID = &tmpl.ID
		if subject == "" {
			subject = tmpl.Subject
		}

		// ── Variable Resolution (Priority 1–6) ────────────────────────────────
		// resolveTemplateVars is the single resolver for all pipelines.
		// Priority order:
		//   1. Template Variable Default (non-empty) — authoritative
		//   2. Database Collections   — exact key in notification_variable_collections
		//   3. Base Context           — project name, user info from buildBaseContext
		//   4. Runtime Context        — application-supplied variables
		//   5. Engine Context         — schedule.*, time.*, meta.*
		//   6. Unresolved             — placeholder left as {{key}}

		// ── TRACE: Send entry — req.Variables before resolution ───────────────
		{
			rawVarsJSON, _ := json.Marshal(tmpl.Variables)
			slog.Info("TRACE Send: template loaded from DB",
				"template_id", tmpl.ID,
				"template_name", tmpl.Name,
				"template_subject_raw", tmpl.Subject,
				"template_variables_raw_json", string(rawVarsJSON),
				"template_variables_go_type", fmt.Sprintf("%T", tmpl.Variables),
				"req_variables_app_name", req.Variables["app.name"],
				"req_variables_count", len(req.Variables),
			)
		}

		// ── Auth Variable Lookup ───────────────────────────────────────────────
		// Dynamically inject all safe auth_user fields as the lowest-priority
		// variable source. The renderer uses the extracted {{key}} to look up
		// the value in this map — no field name is special-cased here.
		//
		// Resolution priority (highest → lowest):
		//   1. Template variable defaults      (resolveTemplateVars Priority 1)
		//   2. Database collection values      (resolveTemplateVars Priority 2)
		//   3. Caller-supplied req.Variables
		//   4. Auth user fields from DB        ← injected here
		//
		// loadAuthUserFlat is the single dynamic lookup source. For
		// TriggerEvent/ExecuteSchedule flows the caller already passes auth
		// fields via req.Variables; the merge is idempotent (caller wins).
		resolvedVars := req.Variables
		if req.RecipientID != "" {
			authFlat := s.loadAuthUserFlat(ctx, projectID, req.RecipientID)
			if len(authFlat) > 0 {
				// Build enriched map: authFlat as base, req.Variables overrides.
				enriched := make(map[string]string, len(authFlat)+len(req.Variables))
				for k, v := range authFlat {
					enriched[k] = v
				}
				for k, v := range req.Variables {
					enriched[k] = v
				}
				resolvedVars = enriched
			}
		}

		effectiveVars := s.resolveTemplateVars(ctx, projectID, resolvedVars, tmpl.Variables)

		// ── Context validation ─────────────────────────────────────────────────
		// Log which placeholders resolved (from context or defaults) vs. which
		// remain missing. Missing placeholders are left as-is in the rendered
		// output and are visible to the recipient as raw {{key}} text.
		{
			allPH := append(extractPlaceholders(subject), extractPlaceholders(tmpl.Body)...)
			seen := make(map[string]bool, len(allPH))
			var resolvedPH, missingPH, defaultedPH []string
			for _, ph := range allPH {
				if seen[ph] {
					continue
				}
				seen[ph] = true
				if _, ok := req.Variables[ph]; ok {
					resolvedPH = append(resolvedPH, ph)
				} else if _, ok := effectiveVars[ph]; ok {
					// Present in effectiveVars but not in req.Variables → came from template default.
					defaultedPH = append(defaultedPH, ph)
				} else {
					missingPH = append(missingPH, ph)
				}
			}
			slog.Info("notification: context validation",
				"project_id", projectID,
				"channel", req.Channel,
				"template_slug", tmpl.Slug,
				"resolved_placeholders", resolvedPH,
				"defaulted_placeholders", defaultedPH,
				"missing_placeholders", missingPH,
				"missing_keys", len(missingPH),
				"variable_count", len(effectiveVars),
			)
		}

		// ── Render ────────────────────────────────────────────────────────────
		// renderTemplate performs exact {{key}} → value replacement using
		// effectiveVars (context-resolved + template defaults). The key used for
		// each replacement is always the exact placeholder name as written in the
		// template body — no transformation, no aliasing.
		renderedSubject, _ := renderTemplate(subject, effectiveVars)
		subject = renderedSubject

		renderedBody, err := renderTemplate(tmpl.Body, effectiveVars)
		if err != nil {
			elapsed := time.Since(start).Milliseconds()
			return nil, notificationerrors.NewDeliveryError("validate", req.Channel, "", "Template rendering failed: "+err.Error(), "", elapsed)
		}
		body = renderedBody

		slog.Info("notification: template rendered",
			"project_id", projectID,
			"channel", req.Channel,
			"subject_has_unresolved", strings.Contains(subject, "{{"),
			"body_has_unresolved", strings.Contains(body, "{{"),
		)
	}

	// Prepend subject prefix for email channel if configured in Notification Settings
	if req.Channel == notificationmodel.ChannelEmail && settings.SubjectPrefix != "" && subject != "" {
		subject = settings.SubjectPrefix + " " + subject
	}

	slog.Info("notification: validation passed",
		"project_id", projectID,
		"channel", req.Channel,
		"template_set", templateID != nil,
		"subject_length", len(subject),
		"body_length", len(body),
	)

	// ── Stage 2: Database storage (optional — hard fail) ─────────────────────
	dbSaved := false
	if req.Collection != "" {
		slog.Info("notification: storing payload in DB collection",
			"project_id", projectID,
			"collection", req.Collection,
		)
		docPayload := map[string]interface{}{
			"notification_id": uuid.New().String(),
			"project_id":      projectID.String(),
			"channel":         req.Channel,
			"recipient_id":    req.RecipientID,
			"recipient_ref":   req.RecipientRef,
			"subject":         subject,
			"body":            body,
			"sent_at":         time.Now().UTC().Format(time.RFC3339),
		}
		if _, err := s.storeInCollection(ctx, projectID, req.Collection, docPayload); err != nil {
			elapsed := time.Since(start).Milliseconds()
			slog.Error("notification: database storage failed",
				"project_id", projectID,
				"collection", req.Collection,
				"error", err.Error(),
				"elapsed_ms", elapsed,
			)
			return nil, notificationerrors.NewDeliveryError("database", req.Channel, "",
				fmt.Sprintf("Failed to store notification in collection %q: %s", req.Collection, err.Error()),
				err.Error(), elapsed,
			)
		}
		dbSaved = true
		slog.Info("notification: database storage succeeded",
			"project_id", projectID,
			"collection", req.Collection,
		)
	}

	// ── Stage 3: Realtime publish (optional — soft fail, continue delivery) ───
	rtPublished := false
	if req.RealtimeChannel != "" {
		if s.hub != nil {
			slog.Info("notification: publishing to realtime channel",
				"project_id", projectID,
				"channel", req.RealtimeChannel,
			)
			s.hub.Broadcast(realtimeEngine.BroadcastRequest{
				ProjectID: projectID,
				Channel:   req.RealtimeChannel,
				Event:     "notification.received",
				Data: map[string]interface{}{
					"channel":      req.Channel,
					"recipient_id": req.RecipientID,
					"subject":      subject,
					"body":         body,
					"sent_at":      time.Now().UTC().Format(time.RFC3339),
				},
			})
			rtPublished = true
			slog.Info("notification: realtime publish succeeded",
				"project_id", projectID,
				"rt_channel", req.RealtimeChannel,
			)
		} else {
			slog.Warn("notification: realtime channel requested but hub not wired — skipping publish",
				"project_id", projectID,
				"rt_channel", req.RealtimeChannel,
			)
		}
	}

	// ── Stage 4: Enqueue — EVERY notification MUST pass through the queue ────
	// Normalize source
	if req.Source == "" {
		req.Source = notificationmodel.QueueSourceAPI
	}
	// recipient_ref fallback: NOT NULL in schema, so use RecipientID if RecipientRef is empty
	recipientRef := req.RecipientRef
	if recipientRef == "" {
		recipientRef = req.RecipientID
	}

	// Payload carries extras and variables for the worker to reconstruct
	queuePayload := map[string]interface{}{
		"variables":  req.Variables,
		"action_url": req.ActionURL,
		"image_url":  req.ImageURL,
		"icon":       req.Icon,
		"category":   req.Category,
	}

	// Determine NextAttemptAt: use scheduled time or now (immediate)
	scheduledFor := req.ScheduledFor
	nextAttempt := time.Now()
	if scheduledFor != nil && scheduledFor.After(time.Now()) {
		nextAttempt = *scheduledFor
	}

	// Resolve template metadata for queue item
	// NOTE: the log entry (notification_logs row) is created by processQueueItem
	// once the worker claims the queue item — Send() must NOT write directly to
	// notification_logs. All log writes are the queue worker's responsibility.
	var tmplID *uuid.UUID
	var tmplName, tmplSlug string
	if req.TemplateID != nil {
		tmplID = templateID
		if tmpl, _ := s.repo.GetTemplateByID(ctx, *req.TemplateID, projectID); tmpl != nil {
			tmplName = tmpl.Name
			tmplSlug = tmpl.Slug
		}
	}

	queueItem := &notificationmodel.NotificationQueue{
		ProjectID:      projectID,
		LogID:          nil, // set by processQueueItem after the worker creates the log
		Channel:        req.Channel,
		Provider:       "", // resolved by worker at delivery time
		RecipientRef:   recipientRef,
		RecipientID:    req.RecipientID,
		TemplateID:     tmplID,
		TemplateName:   tmplName,
		TemplateSlug:   tmplSlug,
		EventID:        req.EventID,
		EventKey:       req.EventKey,
		ScheduleID:     req.ScheduleID,
		BroadcastID:    req.BroadcastID,
		Source:         req.Source,
		Subject:        subject,
		Body:           body,
		Payload:        queuePayload,
		Metadata:       req.Metadata,
		Status:         notificationmodel.QueueStatusPending,
		Attempts:       0,
		MaxAttempts:    settings.MaxRetries,
		NextAttemptAt:  nextAttempt,
		ScheduledFor:   scheduledFor,
		RetryDelaySecs: settings.RetryDelaySecs,
	}

	queued, err := s.repo.EnqueueItem(ctx, queueItem)
	if err != nil {
		// No data loss: fail immediately if enqueue fails
		slog.Error("notification: enqueue failed — aborting",
			"project_id", projectID,
			"channel", req.Channel,
			"error", err,
		)
		return nil, fmt.Errorf("notification: failed to enqueue item: %w", err)
	}

	slog.Info("notification: enqueued",
		"project_id", projectID,
		"channel", req.Channel,
		"queue_id", queued.ID,
		"source", req.Source,
		"scheduled", scheduledFor != nil,
	)

	// For future-scheduled sends, return immediately — worker will deliver later.
	// No LogID yet: the log entry is created by the worker when it processes the item.
	if scheduledFor != nil && scheduledFor.After(time.Now()) {
		return &notificationdto.SendNotificationResponse{
			QueueID:           &queued.ID,
			Status:            "queued",
			Message:           "Notification scheduled for future delivery",
			DatabaseSaved:     dbSaved,
			RealtimePublished: rtPublished,
			ExecutionTimeMs:   time.Since(start).Milliseconds(),
		}, nil
	}

	// Immediate send: process synchronously via the queue worker logic
	resp, processErr := s.processQueueItem(ctx, queued)
	elapsed := time.Since(start).Milliseconds()

	if processErr != nil {
		slog.Error("notification: synchronous queue processing failed",
			"project_id", projectID,
			"queue_id", queued.ID,
			"error", processErr,
		)
		return nil, notificationerrors.NewDeliveryError("provider", req.Channel, "", processErr.Error(), "", elapsed)
	}

	if resp == nil {
		// processQueueItem was a no-op (item already claimed — should not happen on immediate path)
		resp = &notificationdto.SendNotificationResponse{
			QueueID: &queued.ID,
			Status:  "queued",
			Message: "Notification queued for delivery",
		}
	}

	// Merge DB/RT stage results into final response.
	// LogID was set by processQueueItem after the worker created the log entry.
	resp.DatabaseSaved = dbSaved
	resp.RealtimePublished = rtPublished
	resp.QueueID = &queued.ID
	resp.ExecutionTimeMs = elapsed
	return resp, nil
}

// ── Pipeline helpers ──────────────────────────────────────────────────────────

// storeInCollection inserts a JSONB document into the specified DB collection.
// The collection must exist in db_documents under the same project. This operation
// uses the notification service's shared DB connection — no dbService dependency.
func (s *NotificationServices) storeInCollection(ctx context.Context, projectID uuid.UUID, collection string, payload map[string]interface{}) (string, error) {
	if s.db == nil {
		return "", fmt.Errorf("database connection not available")
	}
	docID := uuid.New().String()
	path := collection + "/" + docID
	dataJSON, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO db_documents (project_id, collection, doc_id, path, data, size_bytes)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6)
	`, projectID, collection, docID, path, dataJSON, len(dataJSON))
	if err != nil {
		return "", err
	}
	return docID, nil
}

// translateProviderConfigError converts provider-resolution errors into
// administrator-friendly messages that include remediation steps.
func (s *NotificationServices) translateProviderConfigError(channel string, err error) string {
	errStr := err.Error()
	switch {
	case strings.Contains(errStr, "push provider not configured"),
		strings.Contains(errStr, "ErrPushConfigNotFound"),
		err == notificationerrors.ErrPushConfigNotFound:
		return "Firebase push configuration not found. Upload a Firebase service account JSON in Notification → Channels → Push."
	case strings.Contains(errStr, "provider is not configured"),
		err == notificationerrors.ErrProviderNotConfigured:
		switch channel {
		case "email":
			return "Email provider is not configured. Add a Resend API key in Authentication → Integrations."
		case "sms":
			return "SMS provider is not configured. Add an Africa's Talking API key in Authentication → Integrations."
		case "push":
			return "Push provider is not configured. Upload a Firebase service account JSON in Notification → Channels → Push."
		}
	}
	return errStr
}

func (s *NotificationServices) resolveProvider(ctx context.Context, channel string, projectID uuid.UUID, settings *notificationmodel.NotificationSettings) (notificationprovider.Provider, string, error) {
	switch channel {
	case notificationmodel.ChannelEmail:
		p, err := s.resolveEmailProvider(ctx, projectID, settings)
		if err != nil {
			return nil, "", err
		}
		return p, p.ProviderName(), nil
	case notificationmodel.ChannelSMS:
		p, err := s.resolveSMSProvider(ctx, projectID, settings)
		if err != nil {
			return nil, "", err
		}
		return p, p.ProviderName(), nil
	case notificationmodel.ChannelPush:
		p, err := s.resolvePushProvider(ctx, projectID)
		if err != nil {
			return nil, "", err
		}
		return p, p.ProviderName(), nil
	case notificationmodel.ChannelInApp:
		return inappprovider.NewInAppProvider(), notificationmodel.ProviderInApp, nil
	}
	return nil, "", notificationerrors.ErrInvalidChannel
}

// ── Broadcast ─────────────────────────────────────────────────────────────────

func (s *NotificationServices) Broadcast(ctx context.Context, projectID uuid.UUID, req notificationdto.BroadcastRequest) (*notificationmodel.NotificationBatch, error) {
	recipientIDs := req.RecipientIDs

	// ── Recipient resolution by target_mode ───────────────────────────────────
	//
	//  device_users   (default / empty) — resolve from notification_devices.
	//                 Only users with at least one active push registration are
	//                 included. Preserves the original all-users behavior so
	//                 callers that omit target_mode continue to work unchanged.
	//
	//  auth_users     — resolve from auth_users (every active, non-disabled
	//                 account for the project). Independent of push devices.
	//                 Email: delivers if auth_users.email IS NOT NULL.
	//                 SMS:   delivers if auth_users.phone  IS NOT NULL.
	//                 Push:  sends to registered devices; skipped if none.
	//                 In-App: always delivered via inbox.
	//
	//  selected_users — use req.RecipientIDs exactly as supplied. No resolver
	//                 is invoked; the caller owns the list.
	//
	// Everything after this block (batch creation, queueing, worker) is shared
	// across all three modes — the only difference is how recipientIDs is built.
	targetMode := req.TargetMode
	if targetMode == "" {
		// Default: preserve backward-compatible behavior.
		if len(recipientIDs) > 0 {
			targetMode = "selected_users"
		} else {
			targetMode = "device_users"
		}
	}

	switch targetMode {
	case "device_users":
		slog.Info("notification: broadcast target=device_users — resolving from notification_devices",
			"project_id", projectID,
			"channel", req.Channel,
		)
		resolved, resolveErr := s.repo.ListAllActiveUserIDs(ctx, projectID)
		if resolveErr != nil {
			slog.Error("notification: broadcast device_users — resolver failed",
				"project_id", projectID,
				"error", resolveErr,
			)
			return nil, fmt.Errorf("broadcast: failed to resolve device users: %w", resolveErr)
		}
		recipientIDs = resolved
		slog.Info("notification: broadcast device_users — resolved",
			"project_id", projectID,
			"channel", req.Channel,
			"resolved_count", len(recipientIDs),
		)

	case "auth_users":
		slog.Info("notification: broadcast target=auth_users — resolving from auth_users",
			"project_id", projectID,
			"channel", req.Channel,
		)
		resolved, resolveErr := s.repo.ListAllAuthUserIDs(ctx, projectID)
		if resolveErr != nil {
			slog.Error("notification: broadcast auth_users — resolver failed",
				"project_id", projectID,
				"error", resolveErr,
			)
			return nil, fmt.Errorf("broadcast: failed to resolve auth users: %w", resolveErr)
		}
		recipientIDs = resolved
		slog.Info("notification: broadcast auth_users — resolved",
			"project_id", projectID,
			"channel", req.Channel,
			"resolved_auth_users", len(recipientIDs),
		)

	case "selected_users":
		slog.Info("notification: broadcast target=selected_users",
			"project_id", projectID,
			"channel", req.Channel,
			"recipient_count", len(recipientIDs),
		)
		if len(recipientIDs) == 0 {
			return nil, fmt.Errorf("broadcast: selected_users mode requires at least one recipient_id")
		}

	default:
		return nil, fmt.Errorf("broadcast: unknown target_mode %q — valid values: device_users, auth_users, selected_users", targetMode)
	}

	batch := &notificationmodel.NotificationBatch{
		ProjectID:  projectID,
		TemplateID: req.TemplateID,
		Name:       fmt.Sprintf("Broadcast %s %s [%s]", req.Channel, time.Now().Format("2006-01-02 15:04"), targetMode),
		Channel:    req.Channel,
		Status:     notificationmodel.BatchStatusQueued,
		TotalCount: len(recipientIDs),
	}
	created, err := s.repo.CreateBatch(ctx, batch)
	if err != nil {
		return nil, err
	}

	slog.Info("notification: broadcast started",
		"project_id", projectID,
		"channel", req.Channel,
		"batch_id", created.ID,
		"recipient_count", len(recipientIDs),
	)

	// ── Async delivery ────────────────────────────────────────────────────────
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go func() {
		bgCtx := context.Background()
		sentCount := 0
		failedCount := 0
		batchID := created.ID

		for _, recipientID := range recipientIDs {
			sendReq := notificationdto.SendNotificationRequest{
				Channel:      req.Channel,
				TemplateID:   req.TemplateID,
				RecipientID:  recipientID,
				RecipientRef: "", // Send() normalises to RecipientID; worker fans out to devices
				Subject:      req.Subject,
				Body:         req.Body,
				Variables:    req.Variables,
				Metadata:     req.Metadata,
				Source:       notificationmodel.QueueSourceBroadcast,
				BroadcastID:  &batchID,
			}
			_, sendErr := s.Send(bgCtx, projectID, sendReq)
			if sendErr != nil {
				failedCount++
				slog.Warn("notification: broadcast — enqueue failed for recipient",
					"batch_id", batchID,
					"recipient_id", recipientID,
					"error", sendErr,
				)
			} else {
				sentCount++
			}
		}

		slog.Info("notification: broadcast completed",
			"batch_id", batchID,
			"channel", req.Channel,
			"total_recipients", len(recipientIDs),
			"queued_count", sentCount,
			"failed_count", failedCount,
		)

		now := time.Now()
		status := notificationmodel.BatchStatusCompleted
		if failedCount > 0 && sentCount == 0 {
			status = notificationmodel.BatchStatusFailed
		}
		updated := &notificationmodel.NotificationBatch{
			ID:          created.ID,
			ProjectID:   projectID,
			Name:        created.Name,
			Channel:     created.Channel,
			Status:      status,
			TotalCount:  created.TotalCount,
			SentCount:   sentCount,
			FailedCount: failedCount,
			StartedAt:   created.StartedAt,
			CompletedAt: &now,
		}
		_, _ = s.repo.UpdateBatch(bgCtx, updated)
	}()

	return created, nil
}

// ── Templates ─────────────────────────────────────────────────────────────────

func (s *NotificationServices) CreateTemplate(ctx context.Context, projectID uuid.UUID, req notificationdto.CreateTemplateRequest) (*notificationmodel.NotificationTemplate, error) {
	existing, _ := s.repo.GetTemplateBySlug(ctx, req.Slug, req.Channel, projectID)
	if existing != nil {
		return nil, notificationerrors.ErrTemplateDuplicate
	}
	vars, _ := json.Marshal(req.Variables)
	meta, _ := json.Marshal(req.Metadata)
	t := &notificationmodel.NotificationTemplate{
		ProjectID: projectID,
		Name:      req.Name,
		Slug:      req.Slug,
		Channel:   req.Channel,
		Subject:   req.Subject,
		Body:      req.Body,
		Variables: json.RawMessage(vars),
		Metadata:  json.RawMessage(meta),
		IsActive:  req.IsActive,
	}
	return s.repo.CreateTemplate(ctx, t)
}

func (s *NotificationServices) GetTemplate(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationTemplate, error) {
	t, err := s.repo.GetTemplateByID(ctx, id, projectID)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, notificationerrors.ErrTemplateNotFound
	}
	return t, nil
}

func (s *NotificationServices) ListTemplates(ctx context.Context, projectID uuid.UUID, channel string, limit, offset int) ([]*notificationmodel.NotificationTemplate, int, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.ListTemplates(ctx, projectID, channel, limit, offset)
}

func (s *NotificationServices) UpdateTemplate(ctx context.Context, id, projectID uuid.UUID, req notificationdto.UpdateTemplateRequest) (*notificationmodel.NotificationTemplate, error) {
	t, err := s.repo.GetTemplateByID(ctx, id, projectID)
	if err != nil || t == nil {
		return nil, notificationerrors.ErrTemplateNotFound
	}
	if req.Name != nil {
		t.Name = *req.Name
	}
	if req.Subject != nil {
		t.Subject = *req.Subject
	}
	if req.Body != nil {
		t.Body = *req.Body
	}
	if req.Variables != nil {
		t.Variables = req.Variables
	}
	if req.IsActive != nil {
		t.IsActive = *req.IsActive
	}
	return s.repo.UpdateTemplate(ctx, t)
}

func (s *NotificationServices) DeleteTemplate(ctx context.Context, id, projectID uuid.UUID) error {
	t, err := s.repo.GetTemplateByID(ctx, id, projectID)
	if err != nil || t == nil {
		return notificationerrors.ErrTemplateNotFound
	}
	return s.repo.DeleteTemplate(ctx, id, projectID)
}

// ── Logs ──────────────────────────────────────────────────────────────────────

func (s *NotificationServices) ListLogs(ctx context.Context, projectID uuid.UUID, channel, status string, limit, offset int) ([]*notificationmodel.NotificationLog, int, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.ListLogs(ctx, projectID, channel, status, limit, offset)
}

// ── Queue ─────────────────────────────────────────────────────────────────────

func (s *NotificationServices) GetQueueItem(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationQueue, error) {
	item, err := s.repo.GetQueueItem(ctx, id, projectID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, notificationerrors.ErrItemNotFound
	}
	return item, nil
}

func (s *NotificationServices) ListQueue(ctx context.Context, projectID uuid.UUID, filter notificationdto.QueueFilter) ([]*notificationmodel.NotificationQueue, int, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	return s.repo.ListQueueItems(ctx, projectID, filter)
}

func (s *NotificationServices) CancelQueueItem(ctx context.Context, id, projectID uuid.UUID) error {
	return s.repo.CancelQueueItem(ctx, id, projectID)
}

func (s *NotificationServices) GetQueueStatistics(ctx context.Context, projectID uuid.UUID) (*notificationmodel.QueueStatistics, error) {
	return s.repo.GetQueueStatistics(ctx, projectID)
}

func (s *NotificationServices) GetQueueHistory(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*notificationmodel.NotificationQueue, int, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.ListQueueHistory(ctx, projectID, limit, offset)
}

func (s *NotificationServices) GetWorkerStatus() *notificationmodel.QueueWorkerStatus {
	status := &notificationmodel.QueueWorkerStatus{
		Running:             s.workerRunning.Load(),
		WorkerID:            s.workerID,
		ProcessedTotal:      s.workerProcessedTotal.Load(),
		ProcessedSinceStart: s.workerProcessedSinceStart.Load(),
		CurrentlyProcessing: int(s.workerCurrentlyProcessing.Load()),
	}
	if v := s.workerStartedAt.Load(); v != nil {
		if t, ok := v.(*time.Time); ok {
			status.StartedAt = t
		}
	}
	if v := s.workerHeartbeat.Load(); v != nil {
		if t, ok := v.(*time.Time); ok {
			status.LastHeartbeat = t
		}
	}
	return status
}

// ── Analytics ─────────────────────────────────────────────────────────────────

func (s *NotificationServices) GetAnalytics(ctx context.Context, projectID uuid.UUID, channel string, days int) (*notificationdto.AnalyticsSummary, error) {
	if days <= 0 {
		days = 30
	}
	rows, err := s.repo.ListAnalytics(ctx, projectID, channel, days)
	if err != nil {
		// Never return a 500 for analytics — an empty result is always valid.
		// Log the error for diagnostics and return an empty (but valid) summary.
		slog.Error("notification: ListAnalytics query failed — returning empty summary",
			"project_id", projectID,
			"channel", channel,
			"days", days,
			"error", err,
		)
		rows = nil
	}

	summary := &notificationdto.AnalyticsSummary{
		ByChannel: map[string]notificationdto.ChannelSummary{},
		Daily:     []notificationdto.DailyAnalytics{},
	}

	chMap := map[string]*notificationdto.ChannelSummary{}
	for _, r := range rows {
		summary.TotalSent += r.SentCount
		summary.TotalDelivered += r.DeliveredCount
		summary.TotalFailed += r.FailedCount
		summary.TotalOpened += r.OpenedCount
		summary.TotalClicked += r.ClickedCount

		if _, ok := chMap[r.Channel]; !ok {
			chMap[r.Channel] = &notificationdto.ChannelSummary{}
		}
		cs := chMap[r.Channel]
		cs.Sent += r.SentCount
		cs.Delivered += r.DeliveredCount
		cs.Failed += r.FailedCount
		cs.Opened += r.OpenedCount

		summary.Daily = append(summary.Daily, notificationdto.DailyAnalytics{
			Date:      r.Date.Format("2006-01-02"),
			Channel:   r.Channel,
			Sent:      r.SentCount,
			Delivered: r.DeliveredCount,
			Failed:    r.FailedCount,
			Opened:    r.OpenedCount,
		})
	}

	for ch, cs := range chMap {
		if cs.Sent > 0 {
			cs.Rate = float64(cs.Delivered) / float64(cs.Sent) * 100
		}
		summary.ByChannel[ch] = *cs
	}
	if summary.TotalSent > 0 {
		summary.DeliveryRate = float64(summary.TotalDelivered) / float64(summary.TotalSent) * 100
		summary.OpenRate = float64(summary.TotalOpened) / float64(summary.TotalSent) * 100
		summary.ClickRate = float64(summary.TotalClicked) / float64(summary.TotalSent) * 100
	}
	return summary, nil
}

// ── Overview ──────────────────────────────────────────────────────────────────

func (s *NotificationServices) GetOverview(ctx context.Context, projectID uuid.UUID) (*notificationmodel.NotificationOverview, error) {
	return s.repo.GetOverview(ctx, projectID)
}

// ── Devices ───────────────────────────────────────────────────────────────────

func (s *NotificationServices) RegisterDevice(ctx context.Context, projectID uuid.UUID, req notificationdto.RegisterDeviceRequest) (*notificationmodel.NotificationDevice, error) {
	provider := req.Provider
	if provider == "" {
		provider = "fcm"
	}
	d := &notificationmodel.NotificationDevice{
		ProjectID:   projectID,
		UserID:      req.UserID,
		DeviceToken: req.DeviceToken,
		Platform:    req.Platform,
		Provider:    provider,
		AppVersion:  req.AppVersion,
		DeviceModel: req.DeviceModel,
		IsActive:    true,
	}
	return s.repo.RegisterDevice(ctx, d)
}

// DeviceBelongsTo reports whether the device belongs to the user.
func (s *NotificationServices) DeviceBelongsTo(ctx context.Context, projectID, id uuid.UUID, userID string) (bool, error) {
	return s.repo.DeviceBelongsTo(ctx, projectID, id, userID)
}

func (s *NotificationServices) ListDevices(ctx context.Context, projectID uuid.UUID, userID string, limit, offset int) ([]*notificationmodel.NotificationDevice, int, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.ListDevices(ctx, projectID, userID, limit, offset)
}

func (s *NotificationServices) DeactivateDevice(ctx context.Context, id, projectID uuid.UUID) error {
	return s.repo.DeactivateDevice(ctx, id, projectID)
}

// ── Schedules ─────────────────────────────────────────────────────────────────

func (s *NotificationServices) CreateSchedule(ctx context.Context, projectID uuid.UUID, req notificationdto.CreateScheduleRequest) (*notificationmodel.NotificationSchedule, error) {
	// ── Merge Variables + Context ─────────────────────────────────────────────
	// Both fields carry the runtime context. Variables is the canonical field;
	// Context is an alias accepted from enterprise clients. Context wins on
	// collision so that clients sending only "context" always get their data.
	mergedVars := make(map[string]interface{})
	for k, v := range req.Variables {
		mergedVars[k] = v
	}
	for k, v := range req.Context {
		mergedVars[k] = v
	}

	// ── Strip base-owned namespaces ───────────────────────────────────────────
	// app.*, user.*, project.*, organization.* are loaded fresh from the
	// database at execution time by buildBaseContext. They must not be stored in
	// schedule.Variables — doing so would make them stale and cause the schedule
	// to render with incorrect app/user data if the project name or user profile
	// changes after the schedule is created.
	//
	// External applications must only store domain-specific namespaces in the
	// schedule context: urls.*, order.*, invoice.*, booking.*, payment.*, etc.
	for _, baseNS := range []string{"app", "user", "project", "organization"} {
		delete(mergedVars, baseNS)
	}

	// ── Resolve timezone ──────────────────────────────────────────────────────
	// Must happen before parsing run_at so that timezone-naive strings (e.g.
	// "2026-07-16T20:06" from datetime-local inputs) are interpreted in the
	// correct location rather than UTC. Timezone-aware strings (RFC3339) are
	// unaffected — parseFlexTimeInZone ignores loc for those.
	tz := loadTimezone(req.Timezone)

	// ── Parse run_at ─────────────────────────────────────────────────────────
	// RunAt is a raw string to support multiple date-time formats. Parse it
	// here and fail early with a descriptive error if the format is wrong.
	var runAt *time.Time
	if req.RunAt != nil && *req.RunAt != "" {
		t, err := parseFlexTimeInZone(*req.RunAt, tz)
		if err != nil {
			slog.Error("notification: schedule create invalid run_at",
				"project_id", projectID,
				"run_at", *req.RunAt,
				"error", err,
			)
			return nil, fmt.Errorf("run_at: %w", err)
		}
		runAt = &t
	}

	sc := &notificationmodel.NotificationSchedule{
		ProjectID:      projectID,
		TemplateID:     req.TemplateID,
		Name:           req.Name,
		Channel:        req.Channel,
		RecipientType:  req.RecipientType,
		RecipientRef:   req.RecipientRef,
		Variables:      mergedVars,
		ScheduleType:   req.ScheduleType,
		CronExpression: req.CronExpression,
		NextRunAt:      runAt,
		Timezone:       req.Timezone,
		MaxRuns:        req.MaxRuns,
		Status:         notificationmodel.ScheduleStatusActive,
		Metadata:       req.Metadata,
	}

	// For recurring schedules: validate the cron expression and compute the
	// first next_run_at from it. Without this, ListDueSchedules (which filters
	// on next_run_at <= NOW()) would never pick up the schedule.
	if req.ScheduleType == notificationmodel.ScheduleTypeRecurring && req.CronExpression != "" {
		firstRun, err := nextCronTime(req.CronExpression, time.Now(), tz)
		if err != nil {
			return nil, notificationerrors.ErrInvalidCron
		}
		sc.NextRunAt = &firstRun
	}

	slog.Info("notification: creating schedule",
		"project_id", projectID,
		"name", sc.Name,
		"channel", sc.Channel,
		"schedule_type", sc.ScheduleType,
		"timezone", req.Timezone,
		"variable_namespaces", len(mergedVars),
	)

	return s.repo.CreateSchedule(ctx, sc)
}

func (s *NotificationServices) ListSchedules(ctx context.Context, projectID uuid.UUID, status string, limit, offset int) ([]*notificationmodel.NotificationSchedule, int, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.ListSchedules(ctx, projectID, status, limit, offset)
}

func (s *NotificationServices) GetSchedule(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationSchedule, error) {
	sc, err := s.repo.GetScheduleByID(ctx, id, projectID)
	if err != nil || sc == nil {
		return nil, notificationerrors.ErrScheduleNotFound
	}
	return sc, nil
}

func (s *NotificationServices) UpdateSchedule(ctx context.Context, id, projectID uuid.UUID, req notificationdto.UpdateScheduleRequest) (*notificationmodel.NotificationSchedule, error) {
	sc, err := s.repo.GetScheduleByID(ctx, id, projectID)
	if err != nil || sc == nil {
		return nil, notificationerrors.ErrScheduleNotFound
	}
	if req.Name != nil {
		sc.Name = *req.Name
	}
	if req.CronExpression != nil {
		sc.CronExpression = *req.CronExpression
	}
	if req.Status != nil {
		sc.Status = *req.Status
	}
	if req.MaxRuns != nil {
		sc.MaxRuns = req.MaxRuns
	}
	if req.Timezone != nil {
		sc.Timezone = *req.Timezone
	}
	// RunAt — parse flexible time string and update NextRunAt.
	if req.RunAt != nil && *req.RunAt != "" {
		t, err := parseFlexTime(*req.RunAt)
		if err != nil {
			return nil, fmt.Errorf("run_at: %w", err)
		}
		sc.NextRunAt = &t
	}
	// Variables + Context — merge; Context wins on collision.
	if req.Variables != nil || req.Context != nil {
		merged := make(map[string]interface{})
		if existing, ok := sc.Variables.(map[string]interface{}); ok {
			for k, v := range existing {
				merged[k] = v
			}
		}
		for k, v := range req.Variables {
			merged[k] = v
		}
		for k, v := range req.Context {
			merged[k] = v
		}
		// Strip base-owned namespaces — same rule as CreateSchedule.
		for _, baseNS := range []string{"app", "user", "project", "organization"} {
			delete(merged, baseNS)
		}
		sc.Variables = merged
	}
	return s.repo.UpdateSchedule(ctx, sc)
}

func (s *NotificationServices) DeleteSchedule(ctx context.Context, id, projectID uuid.UUID) error {
	sc, err := s.repo.GetScheduleByID(ctx, id, projectID)
	if err != nil || sc == nil {
		return notificationerrors.ErrScheduleNotFound
	}
	return s.repo.DeleteSchedule(ctx, id, projectID)
}

// ── Preferences ───────────────────────────────────────────────────────────────

// defaultPreferences returns factory defaults for a user who has no saved record.
func (s *NotificationServices) defaultPreferences(projectID uuid.UUID, userID string) *notificationmodel.NotificationPreferences {
	return &notificationmodel.NotificationPreferences{
		ProjectID:            projectID,
		UserID:               userID,
		ReceiveNotifications: true,
		InAppEnabled:         true,
		PushEnabled:          true,
		EmailEnabled:         true,
		SMSEnabled:           true,
		Categories:           map[string]bool{},
		QuietHoursEnabled:    false,
		QuietHoursStart:      "22:00",
		QuietHoursEnd:        "07:00",
		Timezone:             "UTC",
		DeliveryFrequency:    notificationmodel.FrequencyImmediately,
		PreferredLanguage:    notificationmodel.LangEnglish,
		EmailPreferences: map[string]bool{
			"marketing": true, "security": true, "invoices": true,
			"receipts": true, "otp": true, "newsletter": true,
		},
		SMSPreferences: map[string]bool{
			"otp": true, "security": true, "transactions": true, "marketing": true,
		},
		PushPreferences: map[string]bool{
			"critical_alerts": true, "normal_notifications": true,
			"promotions": true, "reminders": true,
		},
		SoundSettings:   notificationmodel.SoundDefault,
		BadgeEnabled:    true,
		DeviceOverrides: map[string]bool{},
	}
}

// GetPreferences returns the user's saved preferences, or factory defaults if none exist.
func (s *NotificationServices) GetPreferences(ctx context.Context, projectID uuid.UUID, userID string) (*notificationmodel.NotificationPreferences, error) {
	p, err := s.repo.GetPreferences(ctx, projectID, userID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return s.defaultPreferences(projectID, userID), nil
	}
	return p, nil
}

// ListAllPreferences returns preferences for all users in a project, with optional filters.
func (s *NotificationServices) ListAllPreferences(ctx context.Context, projectID uuid.UUID, filter notificationdto.PreferencesFilter) ([]*notificationmodel.NotificationPreferences, int, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	if filter.Limit > 200 {
		filter.Limit = 200
	}
	return s.repo.ListAllPreferences(ctx, projectID, filter)
}

// UpdatePreferences applies a partial update (PATCH) over the user's current preferences.
func (s *NotificationServices) UpdatePreferences(ctx context.Context, projectID uuid.UUID, userID string, req notificationdto.UpdatePreferencesRequest) (*notificationmodel.NotificationPreferences, error) {
	p, err := s.GetPreferences(ctx, projectID, userID)
	if err != nil {
		return nil, err
	}
	if req.ReceiveNotifications != nil {
		p.ReceiveNotifications = *req.ReceiveNotifications
	}
	if req.InAppEnabled != nil {
		p.InAppEnabled = *req.InAppEnabled
	}
	if req.PushEnabled != nil {
		p.PushEnabled = *req.PushEnabled
	}
	if req.EmailEnabled != nil {
		p.EmailEnabled = *req.EmailEnabled
	}
	if req.SMSEnabled != nil {
		p.SMSEnabled = *req.SMSEnabled
	}
	if req.Categories != nil {
		p.Categories = req.Categories
	}
	if req.QuietHoursEnabled != nil {
		p.QuietHoursEnabled = *req.QuietHoursEnabled
	}
	if req.QuietHoursStart != nil {
		p.QuietHoursStart = *req.QuietHoursStart
	}
	if req.QuietHoursEnd != nil {
		p.QuietHoursEnd = *req.QuietHoursEnd
	}
	if req.Timezone != nil {
		if _, err := time.LoadLocation(*req.Timezone); err != nil {
			return nil, fmt.Errorf("invalid timezone %q: %w", *req.Timezone, err)
		}
		p.Timezone = *req.Timezone
	}
	if req.DeliveryFrequency != nil {
		p.DeliveryFrequency = *req.DeliveryFrequency
	}
	if req.PreferredLanguage != nil {
		p.PreferredLanguage = *req.PreferredLanguage
	}
	if req.EmailPreferences != nil {
		p.EmailPreferences = req.EmailPreferences
	}
	if req.SMSPreferences != nil {
		p.SMSPreferences = req.SMSPreferences
	}
	if req.PushPreferences != nil {
		p.PushPreferences = req.PushPreferences
	}
	if req.SoundSettings != nil {
		p.SoundSettings = *req.SoundSettings
	}
	if req.BadgeEnabled != nil {
		p.BadgeEnabled = *req.BadgeEnabled
	}
	if req.DeviceOverrides != nil {
		p.DeviceOverrides = req.DeviceOverrides
	}
	if req.UpdatedBy != nil {
		p.UpdatedBy = *req.UpdatedBy
	}
	return s.repo.UpsertPreferences(ctx, p)
}

// ResetPreferences deletes the user's preference record and returns factory defaults.
func (s *NotificationServices) ResetPreferences(ctx context.Context, projectID uuid.UUID, userID string, updatedBy string) (*notificationmodel.NotificationPreferences, error) {
	if err := s.repo.ResetPreferences(ctx, projectID, userID); err != nil {
		return nil, err
	}
	defaults := s.defaultPreferences(projectID, userID)
	defaults.UpdatedBy = updatedBy
	return defaults, nil
}

// GetPreferenceDefaults returns factory defaults without touching the database.
func (s *NotificationServices) GetPreferenceDefaults(projectID uuid.UUID, userID string) *notificationmodel.NotificationPreferences {
	return s.defaultPreferences(projectID, userID)
}

// GetPreferenceCategories returns system-defined categories with the user's current on/off state.
func (s *NotificationServices) GetPreferenceCategories(ctx context.Context, projectID uuid.UUID, userID string) ([]notificationdto.CategoryItem, error) {
	p, err := s.GetPreferences(ctx, projectID, userID)
	if err != nil {
		return nil, err
	}
	userCats, _ := p.Categories.(map[string]interface{})
	result := make([]notificationdto.CategoryItem, 0, len(notificationmodel.DefaultCategories))
	for _, cat := range notificationmodel.DefaultCategories {
		enabled := true
		if v, ok := userCats[cat]; ok {
			if b, ok := v.(bool); ok {
				enabled = b
			}
		}
		result = append(result, notificationdto.CategoryItem{
			Key:     cat,
			Name:    prefTitleCase(cat),
			Enabled: enabled,
		})
	}
	return result, nil
}

// GetPreferenceTimezones returns a curated list of IANA timezone names.
func (s *NotificationServices) GetPreferenceTimezones() []map[string]string {
	return []map[string]string{
		{"value": "UTC", "label": "UTC"},
		{"value": "Africa/Mogadishu", "label": "Africa/Mogadishu (EAT, UTC+3)"},
		{"value": "Africa/Nairobi", "label": "Africa/Nairobi (EAT, UTC+3)"},
		{"value": "Africa/Addis_Ababa", "label": "Africa/Addis_Ababa (EAT, UTC+3)"},
		{"value": "Africa/Cairo", "label": "Africa/Cairo (EET, UTC+2)"},
		{"value": "Africa/Lagos", "label": "Africa/Lagos (WAT, UTC+1)"},
		{"value": "Africa/Johannesburg", "label": "Africa/Johannesburg (SAST, UTC+2)"},
		{"value": "Africa/Accra", "label": "Africa/Accra (GMT, UTC+0)"},
		{"value": "Europe/London", "label": "Europe/London (GMT/BST)"},
		{"value": "Europe/Paris", "label": "Europe/Paris (CET/CEST, UTC+1/+2)"},
		{"value": "Europe/Berlin", "label": "Europe/Berlin (CET/CEST, UTC+1/+2)"},
		{"value": "America/New_York", "label": "America/New_York (EST/EDT, UTC-5/-4)"},
		{"value": "America/Chicago", "label": "America/Chicago (CST/CDT, UTC-6/-5)"},
		{"value": "America/Los_Angeles", "label": "America/Los_Angeles (PST/PDT, UTC-8/-7)"},
		{"value": "Asia/Dubai", "label": "Asia/Dubai (GST, UTC+4)"},
		{"value": "Asia/Kuwait", "label": "Asia/Kuwait (AST, UTC+3)"},
		{"value": "Asia/Riyadh", "label": "Asia/Riyadh (AST, UTC+3)"},
		{"value": "Asia/Karachi", "label": "Asia/Karachi (PKT, UTC+5)"},
		{"value": "Asia/Kolkata", "label": "Asia/Kolkata (IST, UTC+5:30)"},
		{"value": "Asia/Singapore", "label": "Asia/Singapore (SGT, UTC+8)"},
		{"value": "Australia/Sydney", "label": "Australia/Sydney (AEST/AEDT, UTC+10/+11)"},
	}
}

// GetPreferenceLanguages returns supported notification languages.
func (s *NotificationServices) GetPreferenceLanguages() []map[string]string {
	return []map[string]string{
		{"value": "en", "label": "English"},
		{"value": "so", "label": "Somali (Soomaali)"},
		{"value": "ar", "label": "Arabic (العربية)"},
		{"value": "sw", "label": "Swahili (Kiswahili)"},
		{"value": "fr", "label": "French (Français)"},
	}
}

// GetPreferenceFrequencies returns supported delivery frequencies.
func (s *NotificationServices) GetPreferenceFrequencies() []map[string]string {
	return []map[string]string{
		{"value": "immediately", "label": "Immediately", "description": "Send notifications as they occur"},
		{"value": "hourly_digest", "label": "Hourly Digest", "description": "Batch and send once per hour"},
		{"value": "daily_digest", "label": "Daily Digest", "description": "Batch and send once per day"},
		{"value": "weekly_digest", "label": "Weekly Digest", "description": "Batch and send once per week"},
	}
}

// PreviewPreferences simulates the preference gate for a specific notification scenario.
func (s *NotificationServices) PreviewPreferences(ctx context.Context, projectID uuid.UUID, req notificationdto.PreviewPreferencesRequest) (*notificationdto.PreviewPreferencesResponse, error) {
	p, err := s.GetPreferences(ctx, projectID, req.UserID)
	if err != nil {
		return nil, err
	}

	channels := map[string]bool{
		"inapp": p.InAppEnabled,
		"push":  p.PushEnabled,
		"email": p.EmailEnabled,
		"sms":   p.SMSEnabled,
	}

	var notes []string
	var blockedBy string

	if !p.ReceiveNotifications {
		blockedBy = "user_disabled_notifications"
		notes = append(notes, "User has globally disabled all notifications.")
		return &notificationdto.PreviewPreferencesResponse{
			WillReceive: false, BlockedBy: blockedBy, Channels: channels, Notes: notes,
		}, nil
	}

	if p.QuietHoursEnabled {
		if inQuiet, qErr := isInQuietHours(p.Timezone, p.QuietHoursStart, p.QuietHoursEnd); qErr == nil && inQuiet {
			blockedBy = "quiet_hours"
			notes = append(notes, fmt.Sprintf("Currently in quiet hours (%s–%s %s).", p.QuietHoursStart, p.QuietHoursEnd, p.Timezone))
		} else if qErr == nil {
			notes = append(notes, fmt.Sprintf("Quiet hours configured (%s–%s %s) — currently outside window.", p.QuietHoursStart, p.QuietHoursEnd, p.Timezone))
		}
	}

	if req.Channel != "" && blockedBy == "" {
		switch req.Channel {
		case notificationmodel.ChannelInApp:
			if !p.InAppEnabled {
				blockedBy = "channel_disabled"
				notes = append(notes, "In-app channel is disabled.")
			}
		case notificationmodel.ChannelPush:
			if !p.PushEnabled {
				blockedBy = "channel_disabled"
				notes = append(notes, "Push channel is disabled.")
			}
		case notificationmodel.ChannelEmail:
			if !p.EmailEnabled {
				blockedBy = "channel_disabled"
				notes = append(notes, "Email channel is disabled.")
			}
		case notificationmodel.ChannelSMS:
			if !p.SMSEnabled {
				blockedBy = "channel_disabled"
				notes = append(notes, "SMS channel is disabled.")
			}
		}
	}

	if req.Category != "" && blockedBy == "" {
		if cats, ok := p.Categories.(map[string]interface{}); ok {
			if v, exists := cats[req.Category]; exists {
				if enabled, ok := v.(bool); ok && !enabled {
					blockedBy = "category_disabled"
					notes = append(notes, fmt.Sprintf("Category %q is disabled.", req.Category))
				}
			}
		}
	}

	if p.DeliveryFrequency != notificationmodel.FrequencyImmediately {
		notes = append(notes, fmt.Sprintf("Delivery frequency is %q — notification may be batched.", p.DeliveryFrequency))
	}

	return &notificationdto.PreviewPreferencesResponse{
		WillReceive: blockedBy == "",
		BlockedBy:   blockedBy,
		Channels:    channels,
		Notes:       notes,
	}, nil
}

// GetProviderStatus returns configuration status for each channel without exposing credentials.
func (s *NotificationServices) GetProviderStatus(ctx context.Context, projectID uuid.UUID) (*notificationdto.ProviderStatusResponse, error) {
	integrations, err := s.integRepo.FindAllByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	resp := &notificationdto.ProviderStatusResponse{
		InApp: notificationdto.ProviderChannelStatus{Configured: true}, // always built-in
	}

	for _, integ := range integrations {
		if !integ.Enabled {
			continue
		}
		switch integ.Type {
		case authmodel.IntegrationTypeEmail:
			resp.Email.Configured = true
		case authmodel.IntegrationTypeSMS:
			resp.SMS.Configured = true
		}
	}

	pp, _ := s.repo.GetPushProvider(ctx, projectID)
	if pp != nil && pp.IsActive {
		resp.Push.Configured = true
	}

	return resp, nil
}

// GetChannels returns all delivery channels with their enabled state from project settings.
func (s *NotificationServices) GetChannels(ctx context.Context, projectID uuid.UUID) ([]notificationdto.ChannelDetail, error) {
	settings, err := s.GetSettings(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return []notificationdto.ChannelDetail{
		{
			Channel:     "inapp",
			Name:        "In-App",
			Description: "Real-time in-app notifications delivered to the user inbox.",
			Enabled:     settings.InAppEnabled,
		},
		{
			Channel:     "push",
			Name:        "Push",
			Description: "Mobile push notifications via Firebase Cloud Messaging (FCM).",
			Enabled:     settings.PushEnabled,
		},
		{
			Channel:     "email",
			Name:        "Email",
			Description: "Transactional and marketing emails via configured email provider.",
			Enabled:     settings.EmailEnabled,
		},
		{
			Channel:     "sms",
			Name:        "SMS",
			Description: "SMS messages via Africa's Talking or Hormuud SMS provider.",
			Enabled:     settings.SMSEnabled,
		},
	}, nil
}

// GetChannelDetail returns a single channel's detail by name.
func (s *NotificationServices) GetChannelDetail(ctx context.Context, projectID uuid.UUID, channel string) (*notificationdto.ChannelDetail, error) {
	channels, err := s.GetChannels(ctx, projectID)
	if err != nil {
		return nil, err
	}
	for _, ch := range channels {
		if ch.Channel == channel {
			return &ch, nil
		}
	}
	return nil, notificationerrors.ErrInvalidChannel
}

// ── Preference gate helpers ───────────────────────────────────────────────────

// checkPreferenceGate evaluates user preferences against a queue item.
// Returns a non-empty skip reason string if the engine should skip delivery,
// or an empty string to proceed with delivery.
//
// Gate order:
//  1. Global switch (receive_notifications)
//  2. Quiet hours (timezone-aware)
//  3. Channel toggle (inapp/push/email/sms)
//  4. Category preference (from payload)
//  5. Device override (for push)
func (s *NotificationServices) checkPreferenceGate(prefs *notificationmodel.NotificationPreferences, item *notificationmodel.NotificationQueue) string {
	// 1. Global switch
	if !prefs.ReceiveNotifications {
		return "user_disabled_notifications"
	}

	// 2. Quiet hours
	if prefs.QuietHoursEnabled && prefs.Timezone != "" {
		if inQuiet, err := isInQuietHours(prefs.Timezone, prefs.QuietHoursStart, prefs.QuietHoursEnd); err == nil && inQuiet {
			return "quiet_hours"
		}
	}

	// 3. Channel toggle
	switch item.Channel {
	case notificationmodel.ChannelInApp:
		if !prefs.InAppEnabled {
			return "channel_disabled"
		}
	case notificationmodel.ChannelPush:
		if !prefs.PushEnabled {
			return "channel_disabled"
		}
	case notificationmodel.ChannelEmail:
		if !prefs.EmailEnabled {
			return "channel_disabled"
		}
	case notificationmodel.ChannelSMS:
		if !prefs.SMSEnabled {
			return "channel_disabled"
		}
	}

	// 4. Category preference (extracted from payload)
	if item.Payload != nil {
		if raw, ok := item.Payload.(map[string]interface{}); ok {
			if cat, ok := raw["category"].(string); ok && cat != "" {
				if cats, ok := prefs.Categories.(map[string]interface{}); ok {
					if v, exists := cats[cat]; exists {
						if enabled, ok := v.(bool); ok && !enabled {
							return "category_disabled"
						}
					}
				}
			}
		}
	}

	// 5. Device override (push only — keyed by device token)
	if item.Channel == notificationmodel.ChannelPush && item.RecipientRef != "" && item.RecipientRef != item.RecipientID {
		if enabled, exists := prefs.DeviceOverrides[item.RecipientRef]; exists && !enabled {
			return "device_disabled"
		}
	}

	return "" // allow delivery
}

// isInQuietHours reports whether the current wall-clock time in the given IANA
// timezone falls within the quiet window defined by start and end ("HH:MM" strings).
// Overnight windows (e.g. 22:00–07:00) are handled correctly.
func isInQuietHours(timezone, start, end string) (bool, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return false, err
	}
	now := time.Now().In(loc)
	nowMin := now.Hour()*60 + now.Minute()

	parseHHMM := func(s string) (int, error) {
		parts := strings.SplitN(s, ":", 2)
		if len(parts) != 2 {
			return 0, fmt.Errorf("invalid time format %q", s)
		}
		h, e1 := strconv.Atoi(parts[0])
		m, e2 := strconv.Atoi(parts[1])
		if e1 != nil || e2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
			return 0, fmt.Errorf("invalid time %q", s)
		}
		return h*60 + m, nil
	}

	startMin, err := parseHHMM(start)
	if err != nil {
		return false, err
	}
	endMin, err := parseHHMM(end)
	if err != nil {
		return false, err
	}

	if startMin < endMin {
		// Normal daytime window, e.g. 09:00–17:00
		return nowMin >= startMin && nowMin < endMin, nil
	}
	// Overnight window, e.g. 22:00–07:00
	return nowMin >= startMin || nowMin < endMin, nil
}

// prefTitleCase converts a snake_case category key into a title-cased display name.
func prefTitleCase(s string) string {
	words := strings.Split(strings.ReplaceAll(s, "_", " "), " ")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// ── In-App inbox ──────────────────────────────────────────────────────────────

func (s *NotificationServices) ListInApp(ctx context.Context, projectID uuid.UUID, filter notificationdto.InboxFilter) ([]*notificationmodel.NotificationInApp, int, int, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	if filter.Limit > 200 {
		filter.Limit = 200
	}
	return s.repo.ListInApp(ctx, projectID, filter)
}

func (s *NotificationServices) MarkInAppRead(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*notificationmodel.NotificationInApp, error) {
	start := time.Now()

	// 1. Load full notification — 404 if not found
	n, err := s.repo.GetInAppByID(ctx, id, projectID)
	if err != nil {
		slog.ErrorContext(ctx, "mark_inapp_read: fetch failed",
			"notification_id", id,
			"project_id", projectID,
			"error", err,
			"execution_time_ms", time.Since(start).Milliseconds(),
		)
		return nil, err
	}

	// 2. Idempotent — already read, return current state with 200
	if n.IsRead {
		slog.InfoContext(ctx, "notification marked as read (already read — idempotent)",
			"notification_id", id,
			"project_id", projectID,
			"user_id", n.UserID,
			"read_at", n.ReadAt,
			"execution_time_ms", time.Since(start).Milliseconds(),
		)
		return n, nil
	}

	// 3. Perform update
	updated, err := s.repo.MarkInAppRead(ctx, id, projectID)
	if err != nil {
		slog.ErrorContext(ctx, "mark_inapp_read: SQL update failed",
			"notification_id", id,
			"project_id", projectID,
			"user_id", n.UserID,
			"error", err,
			"execution_time_ms", time.Since(start).Milliseconds(),
		)
		return nil, err
	}

	// 4. Overlay read state onto the full notification
	n.IsRead = true
	n.ReadAt = updated.ReadAt

	slog.InfoContext(ctx, "notification marked as read",
		"notification_id", id,
		"project_id", projectID,
		"user_id", n.UserID,
		"read_at", n.ReadAt,
		"execution_time_ms", time.Since(start).Milliseconds(),
	)

	// 5. Broadcast notification.read event over realtime channel
	s.broadcast(projectID, "notification.read", map[string]interface{}{
		"notification_id": id,
		"user_id":         n.UserID,
		"is_read":         true,
		"read_at":         n.ReadAt,
	})

	return n, nil
}

func (s *NotificationServices) MarkAllInAppRead(ctx context.Context, projectID uuid.UUID, userID string) error {
	return s.repo.MarkAllInAppRead(ctx, projectID, userID)
}

// ── Event triggers ────────────────────────────────────────────────────────────

// TriggerEvent fires a named event for a recipient across all configured channels.
// It resolves each channel's template by slug, renders content with the supplied
// context, and delivers via the appropriate provider. Channel skipping is automatic
// when: the channel is disabled in settings, the template is inactive, no device
// token is registered (push), or the user has opted out.
func (s *NotificationServices) TriggerEvent(ctx context.Context, projectID uuid.UUID, req notificationdto.TriggerEventRequest) (*notificationdto.TriggerEventResponse, error) {
	start := time.Now()

	slog.Debug("notification: DEBUG stage — trigger received",
		"project_id", projectID,
		"event_key", req.EventKey,
		"recipient_id", req.RecipientID,
		"dry_run", req.DryRun,
		"channels_filter", req.Channels,
	)

	// Normalize the lookup key the same way CreateEventV2 normalizes it at
	// write time, so casing/whitespace differences between creation and
	// trigger calls never cause a false "not found".
	eventKey := normalizeEventKey(req.EventKey)

	// Load the event and its template mappings.
	ev, err := s.repo.GetEventByKeyV2(ctx, projectID, eventKey)
	if err != nil {
		slog.Debug("notification: DEBUG stage — event resolve failed, returning early",
			"project_id", projectID,
			"event_key", eventKey,
			"reason", err.Error(),
		)
		return nil, err
	}
	if !ev.IsActive {
		slog.Debug("notification: DEBUG stage — event resolved but inactive, returning early",
			"project_id", projectID,
			"event_id", ev.ID,
			"event_key", ev.EventKey,
		)
		return nil, notificationerrors.ErrEventNotFound
	}
	slog.Debug("notification: DEBUG stage — event resolved",
		"project_id", projectID,
		"event_id", ev.ID,
		"event_key", ev.EventKey,
		"is_active", ev.IsActive,
		"template_mapping_count", len(ev.Templates),
	)

	// Guard against the "silent success" failure mode: an event can exist,
	// be active, and match on project_id + event_key, yet still have zero
	// rows in notification_event_templates (created directly via the API,
	// bypassing the dashboard's client-side "map at least one channel
	// template" rule — see CreateEventV2/UpdateEventV2, which now reject
	// this at write time; this guard covers any event that reached this
	// state before that validation existed). Without this check the loop
	// below simply iterates zero times and the function falls through to a
	// 200 response with empty deliveries — Send() is never called, so
	// nothing is ever written to notification_queue, notification_logs, or
	// notification_inbox, and the trigger *looks* successful even though
	// nothing happened.
	if len(ev.Templates) == 0 {
		slog.Warn("notification: DEBUG stage — trigger exiting early, template mapping is empty",
			"project_id", projectID,
			"event_id", ev.ID,
			"event_key", ev.EventKey,
		)
		return nil, notificationerrors.ErrEventNoTemplates
	}
	slog.Debug("notification: DEBUG stage — template mapping loaded",
		"project_id", projectID,
		"event_id", ev.ID,
		"channels", func() []string {
			chs := make([]string, 0, len(ev.Templates))
			for _, m := range ev.Templates {
				chs = append(chs, m.Channel)
			}
			return chs
		}(),
	)

	// ── Stage: Build Base Context ─────────────────────────────────────────────
	// Load user and project data from the database automatically.
	// External applications should NOT send user.full_name, user.email, or
	// app.name — the backend resolves these from project_id + recipient_id.
	baseCtx := s.buildBaseContext(ctx, projectID, req.RecipientID)

	// ── Stage: Merge Contexts ──────────────────────────────────────────────────
	// Deep merge: base and dynamic contexts are merged recursively so that nested
	// namespace objects are combined rather than replaced. If base has
	// {"app":{"name":"X"}} and dynamic has {"app":{"support_email":"y"}},
	// the result is {"app":{"name":"X","support_email":"y"}} — app.name is
	// preserved. Dynamic context scalar values still override base scalars at
	// the same key. External apps should only send domain-specific namespaces
	// (urls, order, invoice, otp, booking, etc.) the backend cannot determine.
	dynamicCtx := req.MergedContext()
	mergedCtx := deepMerge(baseCtx, dynamicCtx)

	// ── Stage: Flatten to dot-notation map ────────────────────────────────────
	// Converts {"user":{"full_name":"Ahmed"}} → {"user.full_name":"Ahmed"}.
	// The renderer only receives a flat map[string]string; it never knows about
	// specific namespaces and supports unlimited future placeholders with zero
	// backend changes.
	variables := make(map[string]string)
	flattenContext(mergedCtx, "", variables)

	slog.Info("notification: trigger context built",
		"event_key", req.EventKey,
		"recipient_id", req.RecipientID,
		"base_context_keys", len(baseCtx),
		"dynamic_context_keys", len(dynamicCtx),
		"merged_context_keys", len(mergedCtx),
		"variable_count", len(variables),
	)

	resp := &notificationdto.TriggerEventResponse{
		EventID:           ev.ID.String(),
		EventKey:          ev.EventKey,
		RecipientID:       req.RecipientID,
		Deliveries:        []notificationdto.EventDelivery{},
		ChannelsTriggered: []string{},
		ChannelsSkipped:   []notificationdto.SkippedChannel{},
	}

	// Filter to requested channels if caller specified a restriction.
	allowedChannels := map[string]bool{}
	if len(req.Channels) > 0 {
		for _, ch := range req.Channels {
			allowedChannels[ch] = true
		}
	}

	for _, mapping := range ev.Templates {
		ch := mapping.Channel

		// Apply caller-supplied channel filter.
		if len(allowedChannels) > 0 && !allowedChannels[ch] {
			resp.ChannelsSkipped = append(resp.ChannelsSkipped, notificationdto.SkippedChannel{
				Channel: ch,
				Reason:  "not in requested channels",
			})
			continue
		}

		if req.DryRun {
			// Dry-run: validate mapping exists, do not deliver. By design this
			// intentionally bypasses Send()/EnqueueItem entirely — dry_run=true
			// must never write to notification_queue, notification_logs, or
			// notification_inbox. If a caller sees empty queue/history/inbox
			// after a trigger, confirm dry_run was not left set to true.
			slog.Debug("notification: DEBUG stage — dry run, skipping queue insert",
				"project_id", projectID,
				"event_id", ev.ID,
				"channel", ch,
			)
			resp.ChannelsTriggered = append(resp.ChannelsTriggered, ch)
			resp.Deliveries = append(resp.Deliveries, notificationdto.EventDelivery{
				Channel:      ch,
				TemplateSlug: mapping.TemplateSlug,
				Status:       "dry_run",
			})
			continue
		}

		// Resolve template by slug for the channel (prefer cached template_id).
		var tmplID *uuid.UUID
		if mapping.TemplateID != nil {
			tmplID = mapping.TemplateID
		}

		sendReq := notificationdto.SendNotificationRequest{
			Channel:      ch,
			TemplateID:   tmplID,
			RecipientID:  req.RecipientID,
			RecipientRef: req.RecipientRef, // empty = auto-resolved per channel
			Variables:    variables,
			Source:       notificationmodel.QueueSourceEvent,
			EventID:      &ev.ID,
			EventKey:     ev.EventKey,
		}

		// For push, RecipientRef must stay empty so Send() resolves FCM tokens
		// from the device registry. Passing a user ID as a token causes FCM
		// to return INVALID_ARGUMENT.
		if ch == notificationmodel.ChannelPush {
			sendReq.RecipientRef = ""
		}

		slog.Debug("notification: DEBUG stage — channel processing / queue insert",
			"project_id", projectID,
			"event_id", ev.ID,
			"channel", ch,
			"template_slug", mapping.TemplateSlug,
			"template_id", tmplID,
		)

		result, sendErr := s.Send(ctx, projectID, sendReq)

		delivery := notificationdto.EventDelivery{
			Channel:      ch,
			TemplateSlug: mapping.TemplateSlug,
		}
		if sendErr != nil {
			slog.Error("notification: event trigger send failed",
				"event", req.EventKey,
				"channel", ch,
				"error", sendErr,
			)
			delivery.Status = "failed"
			delivery.Error = sendErr.Error()
			resp.ChannelsSkipped = append(resp.ChannelsSkipped, notificationdto.SkippedChannel{
				Channel: ch,
				Reason:  sendErr.Error(),
			})
		} else {
			delivery.Status = "sent"
			delivery.Provider = result.Provider
			delivery.LogID = result.LogID.String()
			resp.ChannelsTriggered = append(resp.ChannelsTriggered, ch)
			slog.Debug("notification: DEBUG stage — history + inbox written for channel",
				"project_id", projectID,
				"event_id", ev.ID,
				"channel", ch,
				"log_id", result.LogID,
			)
		}
		resp.Deliveries = append(resp.Deliveries, delivery)
	}

	resp.IsDryRun = req.DryRun
	resp.ExecutionTimeMs = time.Since(start).Milliseconds()
	slog.Debug("notification: DEBUG stage — completed",
		"project_id", projectID,
		"event_id", ev.ID,
		"event_key", ev.EventKey,
		"channels_triggered", resp.ChannelsTriggered,
		"channels_skipped", len(resp.ChannelsSkipped),
		"execution_time_ms", resp.ExecutionTimeMs,
	)
	return resp, nil
}

func (s *NotificationServices) ListEvents(ctx context.Context, projectID uuid.UUID, filter notificationdto.EventListFilter) ([]*notificationmodel.NotificationEvent, int, error) {
	return s.repo.ListEvents(ctx, projectID, filter)
}

// CreateEventV2 creates a new multi-channel event from a DTO.
// It resolves each template_slug to a template_id for efficient trigger-time lookups.
func (s *NotificationServices) CreateEventV2(ctx context.Context, projectID uuid.UUID, req notificationdto.CreateEventRequest) (*notificationmodel.NotificationEvent, error) {
	// Template mapping is intentionally OPTIONAL at creation (Workflow A: create
	// the event now, attach channel templates later via UpdateEventTemplates).
	// Workflow B (create with mappings already supplied) also goes through this
	// same path — req.Templates is simply non-empty in that case. Either way,
	// an event with zero mappings is a valid, storable state; it is TriggerEvent
	// — not creation — that must refuse to fire it (ErrEventNoTemplates, 422)
	// rather than silently succeeding with no deliveries. See TriggerEvent's
	// len(ev.Templates)==0 guard below.
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	ev := &notificationmodel.NotificationEvent{
		ProjectID: projectID,
		Name:      req.Name,
		// Normalized (trim + lowercase) so the key stored here always matches
		// what TriggerEvent's lookup normalizes an incoming trigger request
		// to. See normalizeEventKey for why this matters.
		EventKey:    normalizeEventKey(req.EventKey),
		Description: req.Description,
		Category:    req.Category,
		IsActive:    isActive,
		Templates:   []notificationmodel.EventTemplateMapping{},
	}

	// Resolve each template slug → template_id.
	for _, inp := range req.Templates {
		tmpl, err := s.repo.GetTemplateBySlug(ctx, inp.TemplateSlug, inp.Channel, projectID)
		if err != nil {
			return nil, err
		}
		if tmpl == nil {
			return nil, notificationerrors.ErrTemplateNotFound
		}
		ev.Templates = append(ev.Templates, notificationmodel.EventTemplateMapping{
			Channel:          inp.Channel,
			TemplateSlug:     inp.TemplateSlug,
			TemplateID:       &tmpl.ID,
			TemplateName:     tmpl.Name,
			IsTemplateActive: tmpl.IsActive,
		})
	}

	return s.repo.CreateEvent(ctx, ev)
}

// UpdateEventV2 partially updates an event from a DTO.
func (s *NotificationServices) UpdateEventV2(ctx context.Context, projectID, id uuid.UUID, req notificationdto.UpdateEventRequest) (*notificationmodel.NotificationEvent, error) {
	ev, err := s.repo.GetEventByID(ctx, id, projectID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		ev.Name = *req.Name
	}
	if req.Description != nil {
		ev.Description = *req.Description
	}
	if req.Category != nil {
		ev.Category = *req.Category
	}
	if req.IsActive != nil {
		ev.IsActive = *req.IsActive
	}

	// Resolve and replace template mappings only if caller supplied them.
	// An explicit `"templates": []` is a valid way to intentionally clear all
	// mappings (e.g. temporarily disabling delivery for an event without
	// deactivating it outright) — Workflow A depends on an event being able to
	// hold zero mappings, so this must not be rejected here. TriggerEvent is
	// solely responsible for refusing to fire a mapping-less event.
	if req.Templates != nil {
		resolved := make([]notificationmodel.EventTemplateMapping, 0, len(req.Templates))
		for _, inp := range req.Templates {
			tmpl, err := s.repo.GetTemplateBySlug(ctx, inp.TemplateSlug, inp.Channel, projectID)
			if err != nil {
				return nil, err
			}
			if tmpl == nil {
				return nil, notificationerrors.ErrTemplateNotFound
			}
			resolved = append(resolved, notificationmodel.EventTemplateMapping{
				Channel:          inp.Channel,
				TemplateSlug:     inp.TemplateSlug,
				TemplateID:       &tmpl.ID,
				TemplateName:     tmpl.Name,
				IsTemplateActive: tmpl.IsActive,
			})
		}
		ev.Templates = resolved
	}

	return s.repo.UpdateEvent(ctx, ev)
}

// UpdateEventStatus activates or deactivates an event without touching name,
// key, description, category, or template mappings. Fetches the current row
// (via the same GetEventByID every other event read uses), flips IsActive,
// and writes back through the same repo.UpdateEvent CreateEventV2/UpdateEventV2
// already use — no parallel write path, no duplicated SQL.
func (s *NotificationServices) UpdateEventStatus(ctx context.Context, projectID, id uuid.UUID, active bool) (*notificationmodel.NotificationEvent, error) {
	ev, err := s.repo.GetEventByID(ctx, id, projectID)
	if err != nil {
		return nil, err
	}
	ev.IsActive = active
	return s.repo.UpdateEvent(ctx, ev)
}

func (s *NotificationServices) DeleteEvent(ctx context.Context, id, projectID uuid.UUID) error {
	return s.repo.DeleteEvent(ctx, id, projectID)
}

// GetEventTemplates returns the template mappings for an event.
func (s *NotificationServices) GetEventTemplates(ctx context.Context, eventID, projectID uuid.UUID) ([]notificationmodel.EventTemplateMapping, error) {
	// Verify event belongs to project.
	if _, err := s.repo.GetEventByID(ctx, eventID, projectID); err != nil {
		return nil, err
	}
	return s.repo.GetEventTemplates(ctx, eventID)
}

// UpdateEventTemplates fully replaces the template mappings for an event.
func (s *NotificationServices) UpdateEventTemplates(ctx context.Context, eventID, projectID uuid.UUID, inputs []notificationdto.EventTemplateMappingInput) ([]notificationmodel.EventTemplateMapping, error) {
	// Verify event belongs to project.
	if _, err := s.repo.GetEventByID(ctx, eventID, projectID); err != nil {
		return nil, err
	}
	resolved := make([]notificationmodel.EventTemplateMapping, 0, len(inputs))
	for _, inp := range inputs {
		tmpl, err := s.repo.GetTemplateBySlug(ctx, inp.TemplateSlug, inp.Channel, projectID)
		if err != nil {
			return nil, err
		}
		if tmpl == nil {
			return nil, notificationerrors.ErrTemplateNotFound
		}
		resolved = append(resolved, notificationmodel.EventTemplateMapping{
			Channel:          inp.Channel,
			TemplateSlug:     inp.TemplateSlug,
			TemplateID:       &tmpl.ID,
			TemplateName:     tmpl.Name,
			IsTemplateActive: tmpl.IsActive,
		})
	}
	return s.repo.UpsertEventTemplates(ctx, eventID, resolved)
}

// GetEventHistory returns the event plus every delivery attempt (one entry per
// channel per trigger call) recorded against it in notification_queue —
// the exact same table Trigger writes to via Send()/EnqueueItem, so history
// can never drift from what actually happened. Verifies the event belongs to
// the project (same GetEventByID every other event read uses) before querying.
func (s *NotificationServices) GetEventHistory(ctx context.Context, eventID, projectID uuid.UUID, limit, offset int) (*notificationdto.EventHistoryResponse, error) {
	ev, err := s.repo.GetEventByID(ctx, eventID, projectID)
	if err != nil {
		return nil, err
	}
	items, total, err := s.repo.GetEventHistory(ctx, eventID, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("notificationService.GetEventHistory: %w", err)
	}
	if limit <= 0 {
		limit = 50
	}
	return &notificationdto.EventHistoryResponse{
		Event:  ev,
		Items:  items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}, nil
}

// TestEvent fires a test trigger for an event. dry_run defaults to true for safety.
func (s *NotificationServices) TestEvent(ctx context.Context, projectID, eventID uuid.UUID, req notificationdto.TestEventRequest) (*notificationdto.TriggerEventResponse, error) {
	ev, err := s.repo.GetEventByID(ctx, eventID, projectID)
	if err != nil {
		return nil, err
	}
	triggerReq := notificationdto.TriggerEventRequest{
		EventKey:     ev.EventKey,
		RecipientID:  req.RecipientID,
		RecipientRef: req.RecipientRef,
		Context:      req.Context,
		Channels:     req.Channels,
		DryRun:       req.DryRun, // caller controls; test UI defaults to true
	}
	return s.TriggerEvent(ctx, projectID, triggerReq)
}

// ── Test Push (direct, no queue, no template, no channel-enabled check) ──────

// ── Multi-device push delivery ────────────────────────────────────────────────

// sendPushToUser fans-out a push notification to every active FCM device
// registered for the given user. It:
//   - fetches all active devices via ListActiveDevicesByUser
//   - resolves the push provider once (avoids repeated credential decryption)
//   - sends one FCM request per device
//   - auto-deactivates tokens Firebase reports as UNREGISTERED/expired
//   - writes one notification_log row per device attempt
//   - returns aggregated notifications_sent / successful_devices / failed_devices
//
// On success (≥1 device delivered): returns (resp, nil) with HTTP 200.
// On total failure (0 devices delivered): returns (resp, nil) with status="failed".
// On no devices registered: returns (nil, error) so the caller gets HTTP 422.
func (s *NotificationServices) sendPushToUser(
	ctx context.Context,
	projectID uuid.UUID,
	req notificationdto.SendNotificationRequest,
	subject, body string,
	templateID *uuid.UUID,
) (*notificationdto.SendNotificationResponse, error) {
	devices, err := s.repo.ListActiveDevicesByUser(ctx, projectID, req.RecipientID)
	if err != nil {
		return nil, fmt.Errorf("push: failed to load devices for user %s: %w", req.RecipientID, err)
	}

	// Filter to FCM-capable entries only
	var fcmDevices []*notificationmodel.NotificationDevice
	for _, d := range devices {
		if d.Provider == "fcm" || d.Provider == "" {
			fcmDevices = append(fcmDevices, d)
		}
	}

	if len(fcmDevices) == 0 {
		slog.Error("notification: push send aborted — no active FCM devices for user",
			"project_id", projectID,
			"user_id", req.RecipientID,
			"total_devices", len(devices),
		)
		return nil, fmt.Errorf(
			"push: no active FCM device tokens found for user %s — register the device first via POST /notifications/devices",
			req.RecipientID,
		)
	}

	provider, err := s.resolvePushProvider(ctx, projectID)
	if err != nil {
		return nil, err
	}

	var (
		sentCount     int
		successIDs    []string
		failedReasons []string
		firstLogID    uuid.UUID
	)

	slog.Info("notification: push multi-device delivery starting",
		"project_id", projectID,
		"user_id", req.RecipientID,
		"device_count", len(fcmDevices),
		"subject", subject,
	)

	for _, device := range fcmDevices {
		msg := notificationprovider.Message{
			ProjectID:    projectID,
			RecipientRef: device.DeviceToken,
			Subject:      subject,
			Body:         body,
			ActionURL:    req.ActionURL,
			ImageURL:     req.ImageURL,
			Icon:         req.Icon,
			Category:     req.Category,
		}

		result, sendErr := provider.Send(ctx, msg)

		now := time.Now()
		logEntry := &notificationmodel.NotificationLog{
			ProjectID:    projectID,
			TemplateID:   templateID,
			Channel:      notificationmodel.ChannelPush,
			Provider:     provider.ProviderName(),
			RecipientID:  req.RecipientID,
			RecipientRef: device.DeviceToken,
			Subject:      subject,
			Body:         body,
			Metadata:     req.Metadata,
		}

		if sendErr != nil {
			logEntry.Status = notificationmodel.LogStatusFailed
			logEntry.ErrorMessage = sendErr.Error()
			logEntry.FailedAt = &now

			// Truncate token for safe logging
			tokenHint := device.DeviceToken
			if len(tokenHint) > 10 {
				tokenHint = tokenHint[:10] + "…"
			}
			failedReasons = append(failedReasons, tokenHint+": "+sendErr.Error())

			// Auto-deactivate tokens Firebase reports as unregistered / expired
			if isUnregisteredToken(sendErr.Error()) {
				slog.Warn("notification: auto-deactivating unregistered FCM token",
					"device_id", device.ID,
					"platform", device.Platform,
					"project_id", projectID,
					"user_id", req.RecipientID,
				)
				_ = s.repo.DeactivateDevice(ctx, device.ID, projectID)
			}
		} else {
			logEntry.Status = notificationmodel.LogStatusSent
			logEntry.ProviderID = result.ProviderID
			logEntry.SentAt = &now
			sentCount++
			successIDs = append(successIDs, result.ProviderID)
		}

		slog.Info("notification: writing notification_logs entry (push device)",
			"project_id", projectID,
			"recipient_id", req.RecipientID,
			"status", logEntry.Status,
		)
		if created, logErr := s.repo.CreateLog(ctx, logEntry); logErr != nil {
			slog.Error("notification: push per-device notification_logs write failed",
				"project_id", projectID,
				"recipient_id", req.RecipientID,
				"error", logErr,
			)
		} else {
			slog.Info("notification: notification_logs write successful (push device)",
				"project_id", projectID,
				"log_id", created.ID,
			)
			if firstLogID == uuid.Nil {
				firstLogID = created.ID
			}
		}

		// Async analytics — one goroutine per device to avoid blocking the loop
		failed := sendErr != nil
		// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
		go func() {
			bgCtx := context.Background()
			a := &notificationmodel.NotificationAnalytics{
				ProjectID: projectID,
				Date:      time.Now().UTC().Truncate(24 * time.Hour),
				Channel:   notificationmodel.ChannelPush,
			}
			if !failed {
				a.SentCount = 1
			} else {
				a.FailedCount = 1
			}
			_ = s.repo.UpsertAnalytics(bgCtx, a)
		}()
	}

	status := "sent"
	message := fmt.Sprintf("Push delivered to %d of %d device(s)", sentCount, len(fcmDevices))
	if sentCount == 0 {
		status = "failed"
		message = fmt.Sprintf("Push failed — all %d device(s) rejected the notification", len(fcmDevices))
	}

	slog.Info("notification: push multi-device delivery complete",
		"project_id", projectID,
		"user_id", req.RecipientID,
		"sent", sentCount,
		"failed", len(failedReasons),
		"total_devices", len(fcmDevices),
	)

	return &notificationdto.SendNotificationResponse{
		LogID:             firstLogID,
		Status:            status,
		Message:           message,
		NotificationsSent: sentCount,
		SuccessfulDevices: successIDs,
		FailedDevices:     failedReasons,
	}, nil
}

// isUnregisteredToken returns true when the FCM error indicates the device
// token is no longer valid and should be deactivated in notification_devices.
// FCM v1 returns HTTP 404 with errorCode=UNREGISTERED for expired tokens.
func isUnregisteredToken(errMsg string) bool {
	upper := strings.ToUpper(errMsg)
	return strings.Contains(upper, "UNREGISTERED") ||
		strings.Contains(upper, "NOT_REGISTERED") ||
		strings.Contains(errMsg, "fcm_status=404")
}

// TestPush sends a push notification directly to a supplied FCM device token.
// It bypasses the queue, templates, and the channel-enabled check so you can
// verify FCM connectivity independently of application settings.
// Returns the raw Google response or a detailed error.
func (s *NotificationServices) TestPush(ctx context.Context, projectID uuid.UUID, deviceToken, title, body string) (map[string]interface{}, error) {
	if deviceToken == "" {
		return nil, fmt.Errorf("test_push: device_token is required")
	}
	if title == "" {
		title = "Test Push"
	}
	if body == "" {
		body = "This is a test push notification from Superso."
	}

	slog.Info("notification: test push initiated",
		"project_id", projectID,
		"device_token_length", len(deviceToken),
		"title", title,
	)

	provider, err := s.resolvePushProvider(ctx, projectID)
	if err != nil {
		slog.Error("notification: test push — failed to resolve FCM credentials",
			"project_id", projectID,
			"error", err.Error(),
		)
		return nil, fmt.Errorf("test_push: cannot load FCM credentials: %w", err)
	}

	msg := notificationprovider.Message{
		ProjectID:    projectID,
		RecipientRef: deviceToken,
		Subject:      title,
		Body:         body,
	}

	result, err := provider.Send(ctx, msg)
	if err != nil {
		slog.Error("notification: test push FAILED",
			"project_id", projectID,
			"device_token_length", len(deviceToken),
			"error", err.Error(),
		)
		return map[string]interface{}{
			"success":      false,
			"error":        err.Error(),
			"provider_id":  result.ProviderID,
			"status":       result.Status,
			"project_id":   projectID.String(),
			"token_length": len(deviceToken),
		}, err
	}

	slog.Info("notification: test push SUCCEEDED",
		"project_id", projectID,
		"provider_id", result.ProviderID,
		"device_token_length", len(deviceToken),
	)
	return map[string]interface{}{
		"success":      true,
		"provider_id":  result.ProviderID,
		"status":       result.Status,
		"project_id":   projectID.String(),
		"token_length": len(deviceToken),
		"message":      "push delivered to Firebase successfully",
	}, nil
}

// ── Schedule runner ───────────────────────────────────────────────────────────

// StartScheduleRunner starts a background goroutine that polls due schedules
// and executes them. It runs on a 60-second tick so schedules fire within one
// minute of their scheduled time. Call once at server startup; stops when ctx
// is cancelled.
func (s *NotificationServices) StartScheduleRunner(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		slog.Info("schedule: runner started (60s poll interval)")
		// Run immediately on start so any already-due schedules fire without waiting
		s.processSchedules(ctx)
		for {
			select {
			case <-ctx.Done():
				slog.Info("schedule: runner stopped")
				return
			case <-ticker.C:
				s.processSchedules(ctx)
			}
		}
	}()
}

// processSchedules fetches all active schedules whose next_run_at has passed
// and executes each one in a separate goroutine so a slow send does not block
// subsequent schedules.
func (s *NotificationServices) processSchedules(ctx context.Context) {
	schedules, err := s.repo.ListDueSchedules(ctx)
	if err != nil {
		slog.Error("schedule: runner list due schedules failed", "error", err)
		return
	}
	if len(schedules) == 0 {
		return
	}
	slog.Info("schedule: runner processing due schedules", "count", len(schedules))
	for _, sc := range schedules {
		go func(sc *notificationmodel.NotificationSchedule) {
			if err := s.ExecuteSchedule(ctx, sc); err != nil {
				slog.Error("schedule: execution error",
					"schedule_id", sc.ID,
					"schedule_name", sc.Name,
					"error", err,
				)
			}
		}(sc)
	}
}

// ExecuteSchedule runs the full enterprise rendering pipeline for a single
// scheduled notification:
//
//  1. Generate Engine Context  (schedule.*, time.*, meta.*, trigger.*, system.*)
//  2. Extract Runtime Context  (urls.*, user.*, order.*, etc. from schedule.Variables)
//  3. Deep Merge               (runtime base, engine overlay — engine always wins)
//  4. Flatten                  (nested map → dot-notation map[string]string)
//  5. Render                   ({{key}} → resolved value via Send pipeline)
//  6. Deliver                  (Push / Email / SMS / In-App via provider)
//  7. Update schedule state    (run_count, last_run_at, next_run_at, status)
//
// Engine context namespaces are protected: external applications cannot override
// schedule.*, time.*, meta.*, trigger.*, or system.* values.
func (s *NotificationServices) ExecuteSchedule(ctx context.Context, schedule *notificationmodel.NotificationSchedule) error {
	start := time.Now()
	triggerID := uuid.New().String()

	slog.Info("schedule: executing",
		"schedule_id", schedule.ID,
		"schedule_name", schedule.Name,
		"channel", schedule.Channel,
		"run_count_before", schedule.RunCount,
		"trigger_id", triggerID,
	)

	if schedule.TemplateID == nil {
		return fmt.Errorf("schedule %s has no template configured — set template_id before activating", schedule.ID)
	}

	// ── Stage 1: Generate Engine Context ─────────────────────────────────────
	engineCtx := buildEngineContext(schedule, triggerID, "cron")

	// ── Stage 2: Resolve Recipients ───────────────────────────────────────────
	// device_users / auth_users — broadcast to all matched users (reuses the
	// same repo methods as the Broadcast pipeline; no logic duplication).
	// user / legacy — single RecipientRef user ID (existing behaviour).
	var recipientIDs []string
	baseContextUserID := "" // used for Stage 3; empty = skip user-specific base context
	switch schedule.RecipientType {
	case "device_users":
		resolved, resolveErr := s.repo.ListAllActiveUserIDs(ctx, schedule.ProjectID)
		if resolveErr != nil {
			return fmt.Errorf("schedule %s: resolve device_users: %w", schedule.ID, resolveErr)
		}
		recipientIDs = resolved
		slog.Info("schedule: resolved device_users recipients",
			"schedule_id", schedule.ID, "count", len(recipientIDs))
	case "auth_users":
		resolved, resolveErr := s.repo.ListAllAuthUserIDs(ctx, schedule.ProjectID)
		if resolveErr != nil {
			return fmt.Errorf("schedule %s: resolve auth_users: %w", schedule.ID, resolveErr)
		}
		recipientIDs = resolved
		slog.Info("schedule: resolved auth_users recipients",
			"schedule_id", schedule.ID, "count", len(recipientIDs))
	default: // "user" or legacy empty string
		if schedule.RecipientRef != "" {
			recipientIDs = []string{schedule.RecipientRef}
			baseContextUserID = schedule.RecipientRef
		}
	}

	// ── Stage 3: Base Context ─────────────────────────────────────────────────
	// Single-user mode: load user-specific data into base context.
	// Multi-recipient mode: omit user-specific data from base context;
	// Send() injects per-recipient auth fields via loadAuthUserFlat.
	baseCtx := s.buildBaseContext(ctx, schedule.ProjectID, baseContextUserID)

	// ── [DEBUG] Stage 3 snapshot ──────────────────────────────────────────────
	{
		appCtxRaw, _ := baseCtx["app"]
		appCtxMap, _ := appCtxRaw.(map[string]interface{})
		baseAppName, _ := appCtxMap["name"].(string)
		baseCtxJSON, _ := json.Marshal(baseCtx)
		slog.Info("SCHEDULE_DEBUG stage=3 buildBaseContext",
			"schedule_id", schedule.ID,
			"schedule_project_id", schedule.ProjectID,
			"recipient_id", baseContextUserID,
			"channel", schedule.Channel,
			"base_app_name", baseAppName,
			"base_ctx_json", string(baseCtxJSON),
		)
	}

	// ── Stage 4: Extract Runtime Context ─────────────────────────────────────
	runtimeCtx := map[string]interface{}{}
	if schedule.Variables != nil {
		switch v := schedule.Variables.(type) {
		case map[string]interface{}:
			for k, val := range v {
				runtimeCtx[k] = val
			}
		case map[string]string:
			for k, val := range v {
				runtimeCtx[k] = val
			}
		}
	}

	// ── [DEBUG] Stage 4 snapshot — raw runtimeCtx before any stripping ────────
	{
		rawVarsJSON, _ := json.Marshal(schedule.Variables)
		runtimeJSON, _ := json.Marshal(runtimeCtx)
		slog.Info("SCHEDULE_DEBUG stage=4 runtimeCtx extracted",
			"schedule_id", schedule.ID,
			"schedule_variables_raw_json", string(rawVarsJSON),
			"runtime_ctx_json", string(runtimeJSON),
			"runtime_has_app_key", func() bool { _, ok := runtimeCtx["app"]; return ok }(),
			"runtime_has_app_name_flat_key", func() bool { _, ok := runtimeCtx["app.name"]; return ok }(),
		)
	}

	// ── Stage 5: Enforce Base Context Authority ───────────────────────────────
	// Strip BOTH nested namespace keys AND flat dot-notation keys that start
	// with base-owned prefixes. schedule.Variables may store either format.
	for k := range runtimeCtx {
		if strings.HasPrefix(k, "app.") || k == "app" ||
			strings.HasPrefix(k, "user.") || k == "user" ||
			strings.HasPrefix(k, "project.") || k == "project" ||
			strings.HasPrefix(k, "organization.") || k == "organization" {
			delete(runtimeCtx, k)
		}
	}

	// ── [DEBUG] Stage 5 snapshot — runtimeCtx after stripping ────────────────
	{
		runtimeAfterJSON, _ := json.Marshal(runtimeCtx)
		slog.Info("SCHEDULE_DEBUG stage=5 runtimeCtx after strip",
			"schedule_id", schedule.ID,
			"runtime_ctx_after_strip_json", string(runtimeAfterJSON),
		)
	}

	// ── Stage 6: Three-layer Deep Merge ──────────────────────────────────────
	mergedCtx := deepMerge(deepMerge(baseCtx, runtimeCtx), engineCtx)

	// ── [DEBUG] Stage 6 snapshot — what merged context has for app ────────────
	{
		appMergedRaw, _ := mergedCtx["app"]
		appMergedMap, _ := appMergedRaw.(map[string]interface{})
		mergedAppName, _ := appMergedMap["name"].(string)
		// Also check if a flat "app.name" key snuck into mergedCtx
		flatAppName, flatExists := mergedCtx["app.name"]
		slog.Info("SCHEDULE_DEBUG stage=6 mergedCtx app values",
			"schedule_id", schedule.ID,
			"merged_app_nested_name", mergedAppName,
			"merged_app_flat_key_exists", flatExists,
			"merged_app_flat_key_value", flatAppName,
		)
	}

	// ── Stage 7: Flatten ──────────────────────────────────────────────────────
	variables := make(map[string]string)
	flattenContext(mergedCtx, "", variables)

	// ── [DEBUG] Stage 7 snapshot — final flat variables ───────────────────────
	{
		slog.Info("SCHEDULE_DEBUG stage=7 flattenContext result",
			"schedule_id", schedule.ID,
			"variables_app_name", variables["app.name"],
			"variables_user_full_name", variables["user.full_name"],
			"total_variable_count", len(variables),
		)
	}

	slog.Info("schedule: context built",
		"schedule_id", schedule.ID,
		"base_context_keys", len(baseCtx),
		"runtime_context_keys", len(runtimeCtx),
		"engine_context_namespaces", len(engineCtx),
		"merged_context_keys", len(mergedCtx),
		"variable_count", len(variables),
	)

	// ── Stage 7: Render + Deliver ─────────────────────────────────────────────
	// s.Send() uses the shared rendering pipeline:
	//   1. Load template (already selected via TemplateID)
	//   2. Render subject + body with renderTemplate(text, variables)
	//   3. Log resolved vs. missing placeholders (context validation)
	//   4. Deliver via the correct provider (push/email/SMS/in-app)
	// This is the EXACT same code path as TriggerEvent and the manual Send API.
	// There is ONE rendering engine in this system.

	// ── Stage 7: Render + Deliver ─────────────────────────────────────────────
	var sendErr error
	if len(recipientIDs) == 0 {
		slog.Warn("schedule: no recipients resolved — skipping delivery",
			"schedule_id", schedule.ID, "recipient_type", schedule.RecipientType)
	} else {
		failedCount := 0
		for _, rID := range recipientIDs {
			req := notificationdto.SendNotificationRequest{
				Channel:      schedule.Channel,
				TemplateID:   schedule.TemplateID,
				RecipientID:  rID,
				RecipientRef: "", // processQueueItem auto-resolves email/phone from auth_users
				Variables:    variables,
				Source:       notificationmodel.QueueSourceSchedule,
				ScheduleID:   &schedule.ID,
			}
			if _, err := s.Send(ctx, schedule.ProjectID, req); err != nil {
				failedCount++
				slog.Warn("schedule: delivery failed for recipient",
					"schedule_id", schedule.ID, "recipient_id", rID, "error", err)
				if len(recipientIDs) == 1 {
					// single-recipient mode: propagate error (backward-compatible)
					sendErr = fmt.Errorf("schedule %s delivery failed: %w", schedule.ID, err)
				}
			}
		}
		if failedCount > 0 && len(recipientIDs) > 1 {
			slog.Warn("schedule: some deliveries failed in broadcast mode",
				"schedule_id", schedule.ID,
				"total", len(recipientIDs),
				"failed", failedCount,
			)
		}
	}

	// ── Stage 8: Update Schedule State ───────────────────────────────────────
	now := time.Now()
	newRunCount := schedule.RunCount + 1
	schedule.RunCount = newRunCount
	schedule.LastRunAt = &now

	if schedule.ScheduleType == notificationmodel.ScheduleTypeRecurring {
		// Advance next_run_at to the next cron occurrence after this execution,
		// using the schedule's stored timezone so local-time cron expressions fire correctly.
		tz := loadTimezone(schedule.Timezone)
		if next, cronErr := nextCronTime(schedule.CronExpression, now, tz); cronErr == nil {
			schedule.NextRunAt = &next
		}
		// Mark completed if max_runs reached
		if schedule.MaxRuns != nil && newRunCount >= *schedule.MaxRuns {
			schedule.Status = notificationmodel.ScheduleStatusCompleted
			schedule.NextRunAt = nil
		}
	} else {
		// once: mark completed — no further executions
		schedule.Status = notificationmodel.ScheduleStatusCompleted
		schedule.NextRunAt = nil
	}

	if _, updateErr := s.repo.UpdateSchedule(ctx, schedule); updateErr != nil {
		slog.Error("schedule: failed to update schedule state after execution",
			"schedule_id", schedule.ID,
			"error", updateErr,
		)
	}

	elapsed := time.Since(start).Milliseconds()
	if sendErr != nil {
		slog.Error("schedule: delivery failed",
			"schedule_id", schedule.ID,
			"schedule_name", schedule.Name,
			"run_count", newRunCount,
			"channel", schedule.Channel,
			"error", sendErr,
			"elapsed_ms", elapsed,
		)
		return sendErr
	}

	slog.Info("schedule: execution succeeded",
		"schedule_id", schedule.ID,
		"schedule_name", schedule.Name,
		"run_count", newRunCount,
		"channel", schedule.Channel,
		"elapsed_ms", elapsed,
	)
	return nil
}

// ── Queue worker ──────────────────────────────────────────────────────────────

// StartQueueWorker starts the background queue worker.
// It is idempotent: a second call while the worker is running is a no-op.
// The worker stops when ctx is cancelled.
func (s *NotificationServices) StartQueueWorker(ctx context.Context) {
	if !s.workerRunning.CompareAndSwap(false, true) {
		slog.Warn("notification: queue worker already running — ignoring duplicate start", "worker_id", s.workerID)
		return
	}

	now := time.Now()
	s.workerStartedAt.Store(&now)
	s.workerProcessedSinceStart.Store(0)

	go func() {
		defer s.workerRunning.Store(false)

		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		// Bounded concurrency: at most 10 goroutines processing items simultaneously
		sem := make(chan struct{}, 10)

		slog.Info("notification: queue worker started",
			"worker_id", s.workerID,
			"interval_sec", 5,
			"max_concurrency", 10,
		)

		for {
			select {
			case <-ctx.Done():
				slog.Info("notification: queue worker stopping — draining semaphore", "worker_id", s.workerID)
				// Wait for all in-flight goroutines to complete
				for i := 0; i < 10; i++ {
					sem <- struct{}{}
				}
				slog.Info("notification: queue worker stopped", "worker_id", s.workerID)
				return

			case <-ticker.C:
				hb := time.Now()
				s.workerHeartbeat.Store(&hb)

				items, _, err := s.repo.ListDueQueueItems(ctx, 10)
				if err != nil {
					slog.Error("notification: worker list due items failed",
						"worker_id", s.workerID,
						"error", err,
					)
					continue
				}
				if len(items) == 0 {
					continue
				}

				slog.Info("notification: worker found due items",
					"worker_id", s.workerID,
					"count", len(items),
				)

				for _, item := range items {
					item := item      // capture loop variable
					sem <- struct{}{} // acquire slot (blocks if at capacity)
					s.workerCurrentlyProcessing.Add(1)
					go func() {
						defer func() {
							<-sem // release slot
							s.workerCurrentlyProcessing.Add(-1)
						}()
						_, err := s.processQueueItem(ctx, item)
						if err != nil {
							slog.Error("notification: queue item processing failed",
								"worker_id", s.workerID,
								"item_id", item.ID,
								"channel", item.Channel,
								"attempts", item.Attempts,
								"error", err,
							)
						}
						s.workerProcessedTotal.Add(1)
						s.workerProcessedSinceStart.Add(1)
					}()
				}
			}
		}
	}()
}

// retryDelaySecs returns the exponential back-off delay for the given attempt number.
// Attempt 1 → 30s, attempt 2 → 300s, attempt 3+ → 1800s.
func retryDelaySecs(attempt int) int {
	switch {
	case attempt <= 1:
		return 30
	case attempt == 2:
		return 300
	default:
		return 1800
	}
}

// processQueueItem atomically claims and delivers one queue item.
// Returns (response, nil) on success, (nil, err) on failure, (nil, nil) if the
// item was already claimed by another worker (harmless — skip it).
func (s *NotificationServices) processQueueItem(ctx context.Context, item *notificationmodel.NotificationQueue) (*notificationdto.SendNotificationResponse, error) {
	startTime := time.Now()
	attempts := item.Attempts + 1

	// Atomic claim: only proceed if item is still pending.
	// Use raw DB so we can check rows affected without a separate repo method.
	res, err := s.db.ExecContext(ctx, `
		UPDATE notification_queue
		SET status='processing', worker_id=$1, started_at=NOW(), attempts=$2, updated_at=NOW()
		WHERE id=$3 AND status='pending'`,
		s.workerID, attempts, item.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("claim queue item %s: %w", item.ID, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		// Already claimed or completed by another worker — skip silently
		slog.Debug("notification: queue item already claimed, skipping",
			"item_id", item.ID,
			"worker_id", s.workerID,
		)
		return nil, nil
	}

	slog.Info("notification: processing queue item",
		"worker_id", s.workerID,
		"item_id", item.ID,
		"channel", item.Channel,
		"source", item.Source,
		"attempt", attempts,
	)

	// ── Create the log entry now — queue worker owns all notification_logs writes ──
	// Send() must NOT write to notification_logs directly. The log is created here,
	// the first time the worker processes this queue item, so all delivery history
	// is authored exclusively by the queue worker.
	{
		workerLog := &notificationmodel.NotificationLog{
			ProjectID:    item.ProjectID,
			TemplateID:   item.TemplateID,
			BatchID:      item.BroadcastID,
			Channel:      item.Channel,
			RecipientID:  item.RecipientID,
			RecipientRef: item.RecipientRef,
			Subject:      item.Subject,
			Body:         item.Body,
			Status:       notificationmodel.LogStatusSending,
			Metadata:     item.Metadata,
		}
		slog.Info("notification: writing notification_logs entry",
			"queue_id", item.ID,
			"channel", item.Channel,
		)
		createdLog, logErr := s.repo.CreateLog(ctx, workerLog)
		if logErr != nil {
			slog.Error("notification: worker failed to create log entry — succeed()/fail() will attempt fallback write",
				"queue_id", item.ID,
				"channel", item.Channel,
				"error", logErr,
			)
		} else {
			item.LogID = &createdLog.ID
			slog.Info("notification: notification_logs write successful",
				"queue_id", item.ID,
				"log_id", createdLog.ID,
			)
			// Stamp log_id onto the queue row so it's queryable from the Queue UI
			if _, stampErr := s.db.ExecContext(ctx,
				`UPDATE notification_queue SET log_id=$1, updated_at=NOW() WHERE id=$2`,
				createdLog.ID, item.ID,
			); stampErr != nil {
				slog.Warn("notification: failed to stamp log_id onto queue row",
					"queue_id", item.ID,
					"log_id", createdLog.ID,
					"error", stampErr,
				)
			}
		}
	}

	// ── Preference gate ───────────────────────────────────────────────────────
	// Runs BEFORE device resolution and provider delivery.
	// Only applies to user-targeted notifications (RecipientID set).
	// If no preference record exists, defaults allow delivery — no action taken.
	if item.RecipientID != "" {
		prefs, prefsErr := s.repo.GetPreferences(ctx, item.ProjectID, item.RecipientID)
		if prefsErr == nil && prefs != nil {
			if skipReason := s.checkPreferenceGate(prefs, item); skipReason != "" {
				now := time.Now()
				execMs := now.Sub(startTime).Milliseconds()
				errMsg := "skipped: " + skipReason
				_ = s.repo.UpdateQueueStatus(ctx, item.ID, notificationmodel.QueueUpdateFields{
					Status:          notificationmodel.QueueStatusCompleted,
					LastError:       errMsg,
					Attempts:        attempts,
					CompletedAt:     &now,
					ExecutionTimeMs: &execMs,
					WorkerID:        s.workerID,
				})
				// Update the log entry to reflect the skip — the log must NOT
				// remain at status=sending (or any transient status) after the
				// queue item is closed.
				if item.LogID != nil {
					slog.Info("notification: writing notification_logs entry",
						"queue_id", item.ID,
						"log_id", *item.LogID,
						"status", notificationmodel.LogStatusSkipped,
					)
					if logErr := s.repo.UpdateLogStatus(ctx, *item.LogID,
						notificationmodel.LogStatusSkipped, "", "", errMsg, nil, &now); logErr != nil {
						slog.Error("notification: notification_logs write failed",
							"queue_id", item.ID,
							"log_id", *item.LogID,
							"status", notificationmodel.LogStatusSkipped,
							"error", logErr,
						)
					} else {
						slog.Info("notification: notification_logs write successful",
							"queue_id", item.ID,
							"log_id", *item.LogID,
						)
					}
				} else {
					// CreateLog failed earlier — write the skipped log entry directly
					slog.Warn("notification: LogID nil at skip — creating fallback log entry",
						"queue_id", item.ID,
						"channel", item.Channel,
					)
					fallbackLog := &notificationmodel.NotificationLog{
						ProjectID:    item.ProjectID,
						TemplateID:   item.TemplateID,
						BatchID:      item.BroadcastID,
						Channel:      item.Channel,
						RecipientID:  item.RecipientID,
						RecipientRef: item.RecipientRef,
						Subject:      item.Subject,
						Body:         item.Body,
						Status:       notificationmodel.LogStatusSkipped,
						ErrorMessage: errMsg,
						Metadata:     item.Metadata,
					}
					if created, logErr := s.repo.CreateLog(ctx, fallbackLog); logErr != nil {
						slog.Error("notification: fallback notification_logs write also failed",
							"queue_id", item.ID,
							"error", logErr,
						)
					} else {
						slog.Info("notification: notification_logs fallback write successful",
							"queue_id", item.ID,
							"log_id", created.ID,
						)
					}
				}
				slog.Info("notification: queue item skipped by preference gate",
					"item_id", item.ID,
					"recipient_id", item.RecipientID,
					"channel", item.Channel,
					"skip_reason", skipReason,
				)
				return &notificationdto.SendNotificationResponse{
					Status:  "skipped",
					Message: "Notification skipped by user preference: " + skipReason,
				}, nil
			}
		}
	}

	// Extract extras from payload JSONB
	var payloadExtras struct {
		ActionURL string `json:"action_url"`
		ImageURL  string `json:"image_url"`
		Icon      string `json:"icon"`
		Category  string `json:"category"`
	}
	if item.Payload != nil {
		if raw, ok := item.Payload.(map[string]interface{}); ok {
			if v, ok := raw["action_url"].(string); ok {
				payloadExtras.ActionURL = v
			}
			if v, ok := raw["image_url"].(string); ok {
				payloadExtras.ImageURL = v
			}
			if v, ok := raw["icon"].(string); ok {
				payloadExtras.Icon = v
			}
			if v, ok := raw["category"].(string); ok {
				payloadExtras.Category = v
			}
		}
	}

	// delivery helper: mark queue item as failed, schedule retry, update log
	fail := func(sendErr error, providerName, providerID string) (*notificationdto.SendNotificationResponse, error) {
		status := deliveryFailureStatus(sendErr, attempts, item.MaxAttempts)
		delay := retryDelaySecs(attempts)
		next := time.Now().Add(time.Duration(delay) * time.Second)
		now := time.Now()
		execMs := now.Sub(startTime).Milliseconds()

		_ = s.repo.UpdateQueueStatus(ctx, item.ID, notificationmodel.QueueUpdateFields{
			Status:          status,
			LastError:       sendErr.Error(),
			Attempts:        attempts,
			NextAttemptAt:   &next,
			ExecutionTimeMs: &execMs,
			WorkerID:        s.workerID,
			Provider:        providerName,
		})

		slog.Warn("notification: queue item failed",
			"item_id", item.ID,
			"channel", item.Channel,
			"attempt", attempts,
			"max_attempts", item.MaxAttempts,
			"next_status", status,
			"retry_in_sec", delay,
			"error", sendErr,
		)

		failedAt := now
		if item.LogID != nil {
			slog.Info("notification: writing notification_logs entry",
				"queue_id", item.ID,
				"log_id", *item.LogID,
				"status", notificationmodel.LogStatusFailed,
			)
			if logErr := s.repo.UpdateLogStatus(ctx, *item.LogID,
				notificationmodel.LogStatusFailed, providerName, providerID, sendErr.Error(), nil, &failedAt); logErr != nil {
				slog.Error("notification: notification_logs write failed",
					"queue_id", item.ID,
					"log_id", *item.LogID,
					"status", notificationmodel.LogStatusFailed,
					"error", logErr,
				)
			} else {
				slog.Info("notification: notification_logs write successful",
					"queue_id", item.ID,
					"log_id", *item.LogID,
				)
			}
		} else {
			// CreateLog failed earlier — write the failed log entry directly
			slog.Warn("notification: LogID nil at fail() — creating fallback log entry",
				"queue_id", item.ID,
				"channel", item.Channel,
			)
			fallbackLog := &notificationmodel.NotificationLog{
				ProjectID:    item.ProjectID,
				TemplateID:   item.TemplateID,
				BatchID:      item.BroadcastID,
				Channel:      item.Channel,
				RecipientID:  item.RecipientID,
				RecipientRef: item.RecipientRef,
				Subject:      item.Subject,
				Body:         item.Body,
				Status:       notificationmodel.LogStatusFailed,
				ErrorMessage: sendErr.Error(),
				Provider:     providerName,
				ProviderID:   providerID,
				Metadata:     item.Metadata,
			}
			if created, logErr := s.repo.CreateLog(ctx, fallbackLog); logErr != nil {
				slog.Error("notification: fallback notification_logs write also failed",
					"queue_id", item.ID,
					"error", logErr,
				)
			} else {
				item.LogID = &created.ID
				slog.Info("notification: notification_logs fallback write successful",
					"queue_id", item.ID,
					"log_id", created.ID,
				)
			}
		}
		return nil, sendErr
	}

	// delivery helper: mark queue item as completed and update log
	succeed := func(providerName, providerID, providerResponse string) {
		now := time.Now()
		execMs := now.Sub(startTime).Milliseconds()
		_ = s.repo.UpdateQueueStatus(ctx, item.ID, notificationmodel.QueueUpdateFields{
			Status:           notificationmodel.QueueStatusCompleted,
			Attempts:         attempts,
			CompletedAt:      &now,
			ExecutionTimeMs:  &execMs,
			WorkerID:         s.workerID,
			Provider:         providerName,
			ProviderResponse: providerResponse,
		})
		slog.Info("notification: queue item completed",
			"item_id", item.ID,
			"channel", item.Channel,
			"attempt", attempts,
			"exec_ms", execMs,
		)
		sentAt := now
		if item.LogID != nil {
			slog.Info("notification: writing notification_logs entry",
				"queue_id", item.ID,
				"log_id", *item.LogID,
				"status", notificationmodel.LogStatusSent,
			)
			if logErr := s.repo.UpdateLogStatus(ctx, *item.LogID,
				notificationmodel.LogStatusSent, providerName, providerID, "", &sentAt, nil); logErr != nil {
				slog.Error("notification: notification_logs write failed",
					"queue_id", item.ID,
					"log_id", *item.LogID,
					"status", notificationmodel.LogStatusSent,
					"error", logErr,
				)
			} else {
				slog.Info("notification: notification_logs write successful",
					"queue_id", item.ID,
					"log_id", *item.LogID,
				)
			}
		} else {
			// CreateLog failed earlier — write the sent log entry directly
			slog.Warn("notification: LogID nil at succeed() — creating fallback log entry",
				"queue_id", item.ID,
				"channel", item.Channel,
			)
			fallbackLog := &notificationmodel.NotificationLog{
				ProjectID:    item.ProjectID,
				TemplateID:   item.TemplateID,
				BatchID:      item.BroadcastID,
				Channel:      item.Channel,
				RecipientID:  item.RecipientID,
				RecipientRef: item.RecipientRef,
				Subject:      item.Subject,
				Body:         item.Body,
				Status:       notificationmodel.LogStatusSent,
				Provider:     providerName,
				ProviderID:   providerID,
				SentAt:       &sentAt,
				Metadata:     item.Metadata,
			}
			if created, logErr := s.repo.CreateLog(ctx, fallbackLog); logErr != nil {
				slog.Error("notification: fallback notification_logs write also failed",
					"queue_id", item.ID,
					"error", logErr,
				)
			} else {
				item.LogID = &created.ID
				slog.Info("notification: notification_logs fallback write successful",
					"queue_id", item.ID,
					"log_id", created.ID,
				)
			}
		}
	}

	// Async analytics
	recordAnalytics := func(success bool) {
		go func() {
			bgCtx := context.Background()
			a := &notificationmodel.NotificationAnalytics{
				ProjectID: item.ProjectID,
				Date:      time.Now().UTC().Truncate(24 * time.Hour),
				Channel:   item.Channel,
			}
			if success {
				a.SentCount = 1
			} else {
				a.FailedCount = 1
			}
			_ = s.repo.UpsertAnalytics(bgCtx, a)
		}()
	}

	// ── In-app: write to inbox directly ─────────────────────────────────────
	if item.Channel == notificationmodel.ChannelInApp {
		inApp := &notificationmodel.NotificationInApp{
			ProjectID: item.ProjectID,
			UserID:    item.RecipientID,
			LogID:     item.LogID,
			Title:     item.Subject,
			Body:      item.Body,
			ActionURL: payloadExtras.ActionURL,
			ImageURL:  payloadExtras.ImageURL,
			Icon:      payloadExtras.Icon,
			Category:  payloadExtras.Category,
			Priority:  "normal",
			Metadata:  item.Metadata,
		}
		slog.Debug("notification: DEBUG stage — writing notification_inbox entry",
			"queue_id", item.ID,
			"project_id", item.ProjectID,
			"recipient_id", item.RecipientID,
		)
		created, inAppErr := s.repo.CreateInApp(ctx, inApp)
		if inAppErr != nil {
			slog.Error("notification: DEBUG stage — notification_inbox write failed, returning early",
				"queue_id", item.ID,
				"project_id", item.ProjectID,
				"reason", inAppErr.Error(),
			)
			recordAnalytics(false)
			return fail(inAppErr, "inapp", "")
		}
		slog.Debug("notification: DEBUG stage — notification_inbox write successful",
			"queue_id", item.ID,
			"inbox_id", created.ID,
		)
		s.broadcast(item.ProjectID, "notification.inapp", map[string]interface{}{
			"id":      created.ID,
			"user_id": item.RecipientID,
			"title":   item.Subject,
			"body":    item.Body,
		})
		recordAnalytics(true)
		succeed("inapp", created.ID.String(), "")
		inAppResp := &notificationdto.SendNotificationResponse{
			Status:   "sent",
			Message:  "In-app notification delivered",
			Provider: "inapp",
		}
		if item.LogID != nil {
			inAppResp.LogID = *item.LogID
		}
		return inAppResp, nil
	}

	// ── Push fan-out: RecipientRef == RecipientID means user-based fan-out ──
	// sendPushToUser writes one analytics record PER DEVICE internally.
	// Do NOT call recordAnalytics() here — it would cause double-counting.
	if item.Channel == notificationmodel.ChannelPush && item.RecipientRef == item.RecipientID && item.RecipientID != "" {
		fanReq := notificationdto.SendNotificationRequest{
			Channel:     item.Channel,
			RecipientID: item.RecipientID,
			ActionURL:   payloadExtras.ActionURL,
			ImageURL:    payloadExtras.ImageURL,
			Icon:        payloadExtras.Icon,
			Category:    payloadExtras.Category,
		}
		resp, pushErr := s.sendPushToUser(ctx, item.ProjectID, fanReq, item.Subject, item.Body, item.TemplateID)
		if pushErr != nil {
			// sendPushToUser already wrote per-device analytics — do not record again
			return fail(pushErr, "fcm", "")
		}
		succeed("fcm", "", "")
		if resp != nil && item.LogID != nil {
			resp.LogID = *item.LogID
		}
		return resp, nil
	}

	// ── Regular provider delivery (email / SMS / push with token) ────────────
	settings, settingsErr := s.GetSettings(ctx, item.ProjectID)
	if settingsErr != nil {
		return fail(settingsErr, item.Channel, "")
	}
	// Force channel enabled — worker bypasses channel-enabled gate
	switch item.Channel {
	case notificationmodel.ChannelPush:
		settings.PushEnabled = true
	case notificationmodel.ChannelEmail:
		settings.EmailEnabled = true
	case notificationmodel.ChannelSMS:
		settings.SMSEnabled = true
	}

	provider, providerName, err := s.resolveProvider(ctx, item.Channel, item.ProjectID, settings)
	if err != nil {
		recordAnalytics(false)
		return fail(err, item.Channel, "")
	}

	// ── Recipient resolution: email / SMS ─────────────────────────────────────
	// recipient_id is the single source of truth. For email and SMS channels,
	// the delivery address (RecipientRef) is auto-resolved from auth_users.
	//
	// Resolution priority:
	//   1. If recipient_ref was explicitly provided by the caller (not the UUID
	//      fallback that Send() writes when RecipientRef is empty) → use it
	//      directly without querying auth_users.
	//   2. Otherwise → query auth_users for the email / phone and overwrite
	//      RecipientRef with the resolved value.
	//
	// Send() sets RecipientRef = RecipientID (the UUID) when the caller did not
	// supply an explicit address, so we detect an explicit ref by checking that
	// RecipientRef differs from RecipientID.
	//
	// Graceful skips (no retry):
	//   • recipient_email_missing — user exists but has no email on record
	//   • recipient_phone_missing — user exists but has no phone on record
	//
	// Transient errors (retry via fail()):
	//   • DB unreachable, query timeout, etc.
	//
	// SMS: the resolved phone is normalised to E.164 via normalizePhoneE164
	// before delivery. No country code is ever assumed or prepended —
	// the number stored in auth_users is used exactly as-is after formatting
	// cleanup.
	hasExplicitRef := item.RecipientRef != "" && item.RecipientRef != item.RecipientID

	if !hasExplicitRef && item.RecipientID != "" &&
		(item.Channel == notificationmodel.ChannelEmail || item.Channel == notificationmodel.ChannelSMS) {

		resolvedEmail, resolvedPhone, resolveErr := s.resolveRecipientContact(ctx, item.ProjectID, item.RecipientID)
		if resolveErr != nil {
			slog.Error("notification: recipient contact resolution failed — will retry",
				"item_id", item.ID,
				"recipient_id", item.RecipientID,
				"channel", item.Channel,
				"error", resolveErr,
			)
			recordAnalytics(false)
			return fail(fmt.Errorf("recipient contact resolution failed: %w", resolveErr), providerName, "")
		}

		skipDelivery := func(reason string) (*notificationdto.SendNotificationResponse, error) {
			now := time.Now()
			execMs := now.Sub(startTime).Milliseconds()
			errMsg := "skipped: " + reason
			_ = s.repo.UpdateQueueStatus(ctx, item.ID, notificationmodel.QueueUpdateFields{
				Status:          notificationmodel.QueueStatusCompleted,
				LastError:       errMsg,
				Attempts:        attempts,
				CompletedAt:     &now,
				ExecutionTimeMs: &execMs,
				WorkerID:        s.workerID,
			})
			if item.LogID != nil {
				if logErr := s.repo.UpdateLogStatus(ctx, *item.LogID,
					notificationmodel.LogStatusSkipped, "", "", errMsg, nil, &now); logErr != nil {
					slog.Error("notification: notification_logs write failed",
						"queue_id", item.ID,
						"log_id", *item.LogID,
						"status", notificationmodel.LogStatusSkipped,
						"error", logErr,
					)
				}
			} else {
				fallbackLog := &notificationmodel.NotificationLog{
					ProjectID:    item.ProjectID,
					TemplateID:   item.TemplateID,
					BatchID:      item.BroadcastID,
					Channel:      item.Channel,
					RecipientID:  item.RecipientID,
					RecipientRef: item.RecipientRef,
					Subject:      item.Subject,
					Body:         item.Body,
					Status:       notificationmodel.LogStatusSkipped,
					ErrorMessage: errMsg,
					Metadata:     item.Metadata,
				}
				if created, logErr := s.repo.CreateLog(ctx, fallbackLog); logErr != nil {
					slog.Error("notification: fallback notification_logs write failed",
						"queue_id", item.ID,
						"error", logErr,
					)
				} else {
					slog.Info("notification: notification_logs fallback write successful",
						"queue_id", item.ID,
						"log_id", created.ID,
					)
				}
			}
			return &notificationdto.SendNotificationResponse{
				Status:  "skipped",
				Message: "Notification skipped: " + reason,
			}, nil
		}

		switch item.Channel {
		case notificationmodel.ChannelEmail:
			if resolvedEmail == "" {
				slog.Info("notification: recipient has no email — skipping delivery",
					"item_id", item.ID,
					"recipient_id", item.RecipientID,
					"channel", item.Channel,
				)
				return skipDelivery("recipient_email_missing")
			}
			slog.Info("notification: resolved recipient email from Auth module",
				"item_id", item.ID,
				"recipient_id", item.RecipientID,
				"resolved_email", resolvedEmail,
			)
			item.RecipientRef = resolvedEmail

		case notificationmodel.ChannelSMS:
			if resolvedPhone == "" {
				slog.Info("notification: recipient has no phone number — skipping delivery",
					"item_id", item.ID,
					"recipient_id", item.RecipientID,
					"channel", item.Channel,
				)
				return skipDelivery("recipient_phone_missing")
			}
			// Normalise to E.164: strip formatting characters, convert 00-prefix to +.
			// No country code is assumed — the number from auth_users is used as-is
			// after cleanup. If the stored number lacks a country prefix, that is a
			// configuration error on the user record, not a transient failure.
			resolvedPhone = normalizePhoneE164(resolvedPhone)
			slog.Info("notification: resolved recipient phone from Auth module",
				"item_id", item.ID,
				"recipient_id", item.RecipientID,
				"resolved_phone", resolvedPhone,
			)
			item.RecipientRef = resolvedPhone
		}
	}

	msg := notificationprovider.Message{
		ProjectID:    item.ProjectID,
		RecipientRef: item.RecipientRef,
		Subject:      item.Subject,
		Body:         item.Body,
		ActionURL:    payloadExtras.ActionURL,
		ImageURL:     payloadExtras.ImageURL,
		Icon:         payloadExtras.Icon,
		Category:     payloadExtras.Category,
	}

	// Queued, scheduled and immediate SMS all dispatch here, through the same
	// gate as Auth SMS.
	var admission *credit.Admission
	if item.Channel == notificationmodel.ChannelSMS {
		var gateErr error
		admission, gateErr = s.smsGate.Admit(ctx, credit.DispatchRequest{
			ProjectID: item.ProjectID, Provider: providerName,
			Source: credit.SourceNotification, Destination: item.RecipientRef,
		})
		if gateErr != nil {
			recordAnalytics(false)
			var blocked *credit.BlockedError
			if !errors.As(gateErr, &blocked) || blocked.Reason != credit.BlockUnavailable {
				item.MaxAttempts = attempts // policy refusal: no automatic retry
			}
			return fail(gateErr, providerName, "")
		}
	}

	var result notificationprovider.Result
	var sendErr error
	if hp, ok := provider.(*smsprovider.HormuudProvider); ok && item.Channel == notificationmodel.ChannelSMS {
		// Prepaid: reserve under the queue id (Superso-side only; not sent to Hormuud), send once, settle.
		var res credit.DeliveryResult
		res, sendErr = s.smsLedger.DispatchHormuud(ctx, item.ProjectID, "nq-"+item.ID.String(), msg.RecipientRef, msg.Body, credit.HormuudSender{Provider: hp.Sender()})
		result = notificationprovider.Result{ProviderID: res.ProviderRef, Status: "sent"}
		item.MaxAttempts = attempts // a repeated request id never sends; no automatic retry
		outcome, reason := credit.Classify(sendErr)
		admission.Finish(ctx, outcome, reason)
		admission = nil
		if sendErr != nil {
			result.Status, result.ErrorMessage = "failed", sendErr.Error()
		}
	} else {
		result, sendErr = provider.Send(ctx, msg)
	}
	if admission != nil {
		var netErr net.Error
		switch {
		case errors.As(sendErr, &netErr):
			admission.Finish(ctx, credit.OutcomeUncertain, "")
			item.MaxAttempts = attempts // may already be sent: no blind paid retry
		case sendErr != nil:
			admission.Finish(ctx, credit.OutcomeFailed, "")
		default:
			admission.Finish(ctx, credit.OutcomeAccepted, "")
		}
	}
	if sendErr != nil {
		recordAnalytics(false)
		return fail(sendErr, providerName, result.RawResponse)
	}

	recordAnalytics(true)
	succeed(providerName, result.ProviderID, result.ProviderID)

	finalResp := &notificationdto.SendNotificationResponse{
		Status:           "sent",
		Message:          "Notification delivered successfully",
		Provider:         providerName,
		ProviderResponse: result.ProviderID,
	}
	if item.LogID != nil {
		finalResp.LogID = *item.LogID
	}
	return finalResp, nil
}

// ── Available providers (for dashboard display) ───────────────────────────────

// GetAvailableProviders returns which auth integrations are configured for
// each notification channel. This is used by the dashboard to populate dropdowns.
// Credentials are NEVER returned.
func (s *NotificationServices) GetAvailableProviders(ctx context.Context, projectID uuid.UUID) (map[string][]map[string]interface{}, error) {
	integrations, err := s.integRepo.FindAllByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	result := map[string][]map[string]interface{}{
		"email": {},
		"sms":   {},
		"push":  {},
		"inapp": {{"provider": "inapp", "enabled": true, "name": "In-App (built-in)"}},
	}

	for _, integ := range integrations {
		entry := map[string]interface{}{
			"provider": string(integ.Provider),
			"enabled":  integ.Enabled,
			"status":   string(integ.Status),
		}
		switch integ.Type {
		case authmodel.IntegrationTypeEmail:
			result["email"] = append(result["email"], entry)
		case authmodel.IntegrationTypeSMS:
			result["sms"] = append(result["sms"], entry)
		}
	}

	// Push providers are owned by the Notification Engine, NOT Authentication.
	// Read from notification_push_providers table.
	pp, _ := s.repo.GetPushProvider(ctx, projectID)
	if pp != nil && pp.IsActive {
		// Decrypt only the non-secret fields for display
		fcmProjectID, _ := crypto.Decrypt(s.cryptoKey, pp.FCMProjectIDEnc)
		clientEmail, _ := crypto.Decrypt(s.cryptoKey, pp.ClientEmailEnc)
		result["push"] = append(result["push"], map[string]interface{}{
			"provider":       pp.Provider,
			"enabled":        true,
			"status":         "connected",
			"name":           "Firebase Cloud Messaging",
			"fcm_project_id": fcmProjectID,
			"client_email":   clientEmail,
		})
	}

	return result, nil
}

// ── Push provider config ──────────────────────────────────────────────────────

// fcmServiceAccount is the expected structure of a Firebase service account JSON file.
type fcmServiceAccount struct {
	Type        string `json:"type"`
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// GetPushConfig returns the push provider configuration for this project,
// with private_key omitted from the response.
func (s *NotificationServices) GetPushConfig(ctx context.Context, projectID uuid.UUID) (*notificationdto.PushProviderResponse, error) {
	pp, err := s.repo.GetPushProvider(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if pp == nil {
		return nil, notificationerrors.ErrPushConfigNotFound
	}
	return s.pushProviderToResponse(pp), nil
}

// ConfigurePush validates a Firebase service account JSON and stores it encrypted.
// private_key is never returned after this call.
func (s *NotificationServices) ConfigurePush(ctx context.Context, projectID uuid.UUID, req notificationdto.ConfigurePushRequest) (*notificationdto.PushProviderResponse, error) {
	if req.ServiceAccountJSON == "" {
		return nil, notificationerrors.ErrInvalidPushConfig
	}

	var sa fcmServiceAccount
	if err := json.Unmarshal([]byte(req.ServiceAccountJSON), &sa); err != nil {
		return nil, fmt.Errorf("notification: invalid service account JSON: %w", err)
	}

	// Validate required fields
	if sa.ProjectID == "" || sa.ClientEmail == "" || sa.PrivateKey == "" || sa.TokenURI == "" {
		return nil, notificationerrors.ErrInvalidPushConfig
	}

	// Encrypt each field at rest
	fcmProjectIDEnc, err := crypto.Encrypt(s.cryptoKey, sa.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("notification: encrypt fcm_project_id: %w", err)
	}
	clientEmailEnc, err := crypto.Encrypt(s.cryptoKey, sa.ClientEmail)
	if err != nil {
		return nil, fmt.Errorf("notification: encrypt client_email: %w", err)
	}
	privateKeyEnc, err := crypto.Encrypt(s.cryptoKey, sa.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("notification: encrypt private_key: %w", err)
	}
	tokenURIEnc, err := crypto.Encrypt(s.cryptoKey, sa.TokenURI)
	if err != nil {
		return nil, fmt.Errorf("notification: encrypt token_uri: %w", err)
	}

	now := time.Now()
	pp := &notificationmodel.NotificationPushProvider{
		ProjectID:       projectID,
		Provider:        "fcm",
		FCMProjectIDEnc: fcmProjectIDEnc,
		ClientEmailEnc:  clientEmailEnc,
		PrivateKeyEnc:   privateKeyEnc,
		TokenURIEnc:     tokenURIEnc,
		IsActive:        true,
		LastValidatedAt: &now,
	}
	if req.Provider != "" {
		pp.Provider = req.Provider
	}

	saved, err := s.repo.UpsertPushProvider(ctx, pp)
	if err != nil {
		return nil, err
	}
	return s.pushProviderToResponse(saved), nil
}

// DeletePushConfig removes the push provider configuration for this project.
func (s *NotificationServices) DeletePushConfig(ctx context.Context, projectID uuid.UUID) error {
	return s.repo.DeletePushProvider(ctx, projectID)
}

// pushProviderToResponse converts the internal model to the safe public DTO.
// private_key is NEVER included in the response.
// ── SDK-only service wrappers ─────────────────────────────────────────────────
// These methods are thin wrappers that exist to give the SDK handler a stable
// public API. They are NOT called by the admin handler.

// GetInAppByID returns a single in-app notification owned by the project.
func (s *NotificationServices) GetInAppByID(ctx context.Context, projectID, id uuid.UUID) (*notificationmodel.NotificationInApp, error) {
	return s.repo.GetInAppByID(ctx, id, projectID)
}

// ArchiveInApp marks an in-app notification as archived.
func (s *NotificationServices) ArchiveInApp(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.ArchiveInApp(ctx, id, projectID)
}

// MarkInAppUnread marks an in-app notification as unread.
func (s *NotificationServices) MarkInAppUnread(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.MarkInAppUnread(ctx, id, projectID)
}

// StarInApp stars an in-app notification.
func (s *NotificationServices) StarInApp(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.StarInApp(ctx, id, projectID)
}

// UnstarInApp removes the star from an in-app notification.
func (s *NotificationServices) UnstarInApp(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.UnstarInApp(ctx, id, projectID)
}

// ArchiveAllInApp archives all non-archived inbox items for a user.
func (s *NotificationServices) ArchiveAllInApp(ctx context.Context, projectID uuid.UUID, userID string) error {
	return s.repo.ArchiveAllInApp(ctx, projectID, userID)
}

// RestoreInApp moves an archived notification back to the active inbox.
func (s *NotificationServices) RestoreInApp(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.RestoreInApp(ctx, id, projectID)
}

// SoftDeleteInApp soft-deletes an inbox item (hides from all views; recoverable via history).
func (s *NotificationServices) SoftDeleteInApp(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.SoftDeleteInApp(ctx, id, projectID)
}

// PermanentDeleteInApp hard-deletes an inbox item (irreversible).
func (s *NotificationServices) PermanentDeleteInApp(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.PermanentDeleteInApp(ctx, id, projectID)
}

// DeleteAllInApp soft-deletes all inbox items for a user.
func (s *NotificationServices) DeleteAllInApp(ctx context.Context, projectID uuid.UUID, userID string) error {
	return s.repo.DeleteAllInApp(ctx, projectID, userID)
}

// GetInboxCount returns total and unread counts for a user's active inbox.
func (s *NotificationServices) GetInboxCount(ctx context.Context, projectID uuid.UUID, userID string) (int, int, error) {
	return s.repo.GetInboxCount(ctx, projectID, userID)
}

// GetInboxCategories returns the distinct category values in the user's inbox.
func (s *NotificationServices) GetInboxCategories(ctx context.Context, projectID uuid.UUID, userID string) ([]string, error) {
	return s.repo.GetInboxCategories(ctx, projectID, userID)
}

// GetInboxHistory returns all items including archived and soft-deleted (audit trail).
func (s *NotificationServices) GetInboxHistory(ctx context.Context, projectID uuid.UUID, userID string, limit, offset int) ([]*notificationmodel.NotificationInApp, int, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	return s.repo.GetInboxHistory(ctx, projectID, userID, limit, offset)
}

// SearchInbox performs full-text search over title and body.
func (s *NotificationServices) SearchInbox(ctx context.Context, projectID uuid.UUID, userID, q string, limit, offset int) ([]*notificationmodel.NotificationInApp, int, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	return s.repo.SearchInbox(ctx, projectID, userID, q, limit, offset)
}

// TrackInAppClick records that the user clicked the notification CTA.
func (s *NotificationServices) TrackInAppClick(ctx context.Context, projectID, id uuid.UUID) error {
	return s.repo.TrackInAppClick(ctx, id, projectID)
}

// RetryQueueItem resets a failed or cancelled queue item to pending so the worker
// will re-attempt delivery on its next tick.
func (s *NotificationServices) RetryQueueItem(ctx context.Context, id, projectID uuid.UUID) error {
	item, err := s.repo.GetQueueItem(ctx, id, projectID)
	if err != nil {
		return err
	}
	if item == nil {
		return notificationerrors.ErrItemNotFound
	}
	// Reset to pending; UpdateQueueStatus sets next_attempt_at = NOW()+60s when NextAttemptAt is nil
	return s.repo.UpdateQueueStatus(ctx, id, notificationmodel.QueueUpdateFields{
		Status:   notificationmodel.QueueStatusPending,
		Attempts: 0,
	})
}

// GetEventByID returns a single notification event by its UUID, with all template mappings.
func (s *NotificationServices) GetEventByID(ctx context.Context, id, projectID uuid.UUID) (*notificationmodel.NotificationEvent, error) {
	return s.repo.GetEventByID(ctx, id, projectID)
}

// UpdateDevice updates mutable fields on a registered device (token rotation,
// app version bump, device model change). Empty strings are ignored — only
// non-empty values overwrite the stored value.
func (s *NotificationServices) UpdateDevice(ctx context.Context, id, projectID uuid.UUID, token, appVersion, deviceModel string) (*notificationmodel.NotificationDevice, error) {
	return s.repo.UpdateDevice(ctx, id, projectID, token, appVersion, deviceModel)
}

// ── Push provider (internal helper) ──────────────────────────────────────────

func (s *NotificationServices) pushProviderToResponse(pp *notificationmodel.NotificationPushProvider) *notificationdto.PushProviderResponse {
	resp := &notificationdto.PushProviderResponse{
		Provider:        pp.Provider,
		IsConnected:     pp.IsActive,
		IsActive:        pp.IsActive,
		LastValidatedAt: pp.LastValidatedAt,
		CreatedAt:       pp.CreatedAt,
		UpdatedAt:       pp.UpdatedAt,
	}
	// Decrypt non-secret fields for display — private_key is never decrypted here
	if v, err := crypto.Decrypt(s.cryptoKey, pp.FCMProjectIDEnc); err == nil {
		resp.FCMProjectID = v
	}
	if v, err := crypto.Decrypt(s.cryptoKey, pp.ClientEmailEnc); err == nil {
		resp.ClientEmail = v
	}
	if v, err := crypto.Decrypt(s.cryptoKey, pp.TokenURIEnc); err == nil {
		resp.TokenURI = v
	}
	return resp
}

// An ambiguous provider receipt requires reconciliation before any manual resend.
func deliveryFailureStatus(err error, attempts, limit int) string {
	if attempts < limit && !errors.Is(err, emailprovider.ErrDeliveryUnconfirmed) {
		return notificationmodel.QueueStatusPending
	}
	return notificationmodel.QueueStatusFailed
}
