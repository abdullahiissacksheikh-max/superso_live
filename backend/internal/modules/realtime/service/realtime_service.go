// Package service provides the business logic layer for the realtime module.
// It sits between the HTTP handlers and the engine/repository layers.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/realtime/dto"
	"superso.io/core/internal/modules/realtime/engine"
	"superso.io/core/internal/modules/realtime/model"
	"superso.io/core/internal/modules/realtime/repository"
)

// RealtimeServices is the dependency-injection container for the realtime module.
// It is passed to all handlers and provides a single coherent API surface.
type RealtimeServices struct {
	hub  *engine.Hub
	repo repository.RealtimeRepository
}

// NewRealtimeServices constructs the DI container.
// It wires the audit callback so that every Hub lifecycle event is persisted
// to rt_audit automatically — no extra configuration required.
func NewRealtimeServices(db *database.DB) *RealtimeServices {
	repo := repository.NewRealtimeRepository(db)
	s := &RealtimeServices{repo: repo}
	// Pass the audit callback before starting the Hub so no events are missed.
	s.hub = engine.NewHub(s.recordAuditEvent)
	return s
}

// recordAuditEvent is the AuditFunc callback provided to the Hub.
// It is called in a new goroutine for every lifecycle event, so DB writes
// never block the Hub's event loop.
func (s *RealtimeServices) recordAuditEvent(ev *engine.AuditEvent) {
	// Build the model.RealtimeAudit from the engine event.
	a := &model.RealtimeAudit{
		ProjectID: ev.ProjectID,
		EventType: ev.EventType,
		ActorID:   ev.UserID,
		ActorType: ev.ActorType,
		Result:    ev.Result,
		Metadata:  ev.Metadata,
	}

	if ev.Channel != "" {
		a.Channel = &ev.Channel
	}
	if ev.IPAddress != "" {
		a.IPAddress = &ev.IPAddress
	}
	if ev.UserAgent != "" {
		a.UserAgent = &ev.UserAgent
	}
	if ev.Message != "" {
		a.Message = &ev.Message
	}
	if a.Metadata == nil {
		a.Metadata = map[string]interface{}{}
	}
	// Always store connection_id in metadata so the inspector can group events
	// by connection lifecycle (connect → subscribe → publish → disconnect).
	if ev.ConnectionID != "" {
		a.Metadata["connection_id"] = ev.ConnectionID
	}

	if err := s.repo.CreateAudit(context.Background(), a); err != nil {
		slog.Error("realtime: event audit record failed",
			"event", ev.EventType,
			"channel", ev.Channel,
			"connection", ev.ConnectionID,
			"user", ev.UserID,
			"project", ev.ProjectID,
			"error", err,
		)
	} else {
		slog.Debug("realtime: event audit recorded",
			"event", ev.EventType,
			"channel", ev.Channel,
			"connection", ev.ConnectionID,
			"user", ev.UserID,
		)
	}
}

// Hub returns the underlying WebSocket hub.
// The hub is passed directly to the WebSocket handler so it can register new clients.
func (s *RealtimeServices) Hub() *engine.Hub {
	return s.hub
}

// ── Settings ──────────────────────────────────────────────────────────────────

// GetSettings returns the project's realtime settings, creating defaults if none exist.
func (s *RealtimeServices) GetSettings(ctx context.Context, projectID uuid.UUID) (*model.RealtimeSettings, error) {
	settings, err := s.repo.GetSettings(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if settings != nil {
		return settings, nil
	}
	// Bootstrap defaults.
	return s.repo.UpsertSettings(ctx, defaultSettings(projectID))
}

// UpdateSettings applies a partial update to the project's realtime settings.
func (s *RealtimeServices) UpdateSettings(ctx context.Context, projectID uuid.UUID, req *dto.UpdateSettingsRequest) (*model.RealtimeSettings, error) {
	current, err := s.GetSettings(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Apply non-nil fields from the request.
	if req.Enabled != nil {
		current.Enabled = *req.Enabled
	}
	if req.MaxConnections != nil {
		current.MaxConnections = *req.MaxConnections
	}
	if req.MaxChannels != nil {
		current.MaxChannels = *req.MaxChannels
	}
	if req.MaxSubscribersPerChannel != nil {
		current.MaxSubscribersPerChannel = *req.MaxSubscribersPerChannel
	}
	if req.HeartbeatIntervalSec != nil && *req.HeartbeatIntervalSec >= 5 {
		current.HeartbeatIntervalSec = *req.HeartbeatIntervalSec
	}
	if req.ConnectionTimeoutSec != nil && *req.ConnectionTimeoutSec >= 30 {
		current.ConnectionTimeoutSec = *req.ConnectionTimeoutSec
	}
	if req.PresenceEnabled != nil {
		current.PresenceEnabled = *req.PresenceEnabled
	}
	if req.BroadcastEnabled != nil {
		current.BroadcastEnabled = *req.BroadcastEnabled
	}
	if req.OfflineQueueEnabled != nil {
		current.OfflineQueueEnabled = *req.OfflineQueueEnabled
	}
	if req.OfflineQueueTTLSec != nil {
		current.OfflineQueueTTLSec = *req.OfflineQueueTTLSec
	}
	if req.MaxMessageSizeKB != nil {
		current.MaxMessageSizeKB = *req.MaxMessageSizeKB
	}
	if req.RateLimitPerSec != nil {
		current.RateLimitPerSec = *req.RateLimitPerSec
	}
	if req.ReconnectEnabled != nil {
		current.ReconnectEnabled = *req.ReconnectEnabled
	}
	if req.ReconnectMaxAttempts != nil {
		current.ReconnectMaxAttempts = *req.ReconnectMaxAttempts
	}
	if req.ReconnectIntervalSec != nil {
		current.ReconnectIntervalSec = *req.ReconnectIntervalSec
	}
	if req.AuditEnabled != nil {
		current.AuditEnabled = *req.AuditEnabled
	}

	return s.repo.UpsertSettings(ctx, current)
}

// IsEnabled reports whether realtime is enabled for the project.
// Returns true (permissive) if settings cannot be loaded.
func (s *RealtimeServices) IsEnabled(ctx context.Context, projectID uuid.UUID) bool {
	settings, err := s.repo.GetSettings(ctx, projectID)
	if err != nil || settings == nil {
		return true // default to enabled
	}
	return settings.Enabled
}

// ── Overview ──────────────────────────────────────────────────────────────────

// GetOverview assembles the realtime overview response.
func (s *RealtimeServices) GetOverview(ctx context.Context, projectID uuid.UUID) (*dto.OverviewResponse, error) {
	usage, err := s.repo.GetUsageToday(ctx, projectID)
	if err != nil {
		return nil, err
	}

	settings, _ := s.repo.GetSettings(ctx, projectID)
	enabled := true
	if settings != nil {
		enabled = settings.Enabled
	}

	channels := s.hub.ListChannels(projectID)
	totalSubs := 0
	for _, ch := range channels {
		totalSubs += ch.Subscribers
	}

	return &dto.OverviewResponse{
		ActiveConnections:   s.hub.ConnectionCount(projectID),
		ActiveChannels:      len(channels),
		ActiveSubscribers:   totalSubs,
		TodayMessages:       usage.TotalMessages,
		TodayBroadcasts:     usage.TotalBroadcasts,
		TodayConnections:    usage.TotalConnections,
		TodayBandwidthBytes: usage.TotalBandwidthBytes,
		RealtimeEnabled:     enabled,
		UpdatedAt:           time.Now().UTC(),
	}, nil
}

// ── Connections ───────────────────────────────────────────────────────────────

// ListConnections returns all active connections for a project.
func (s *RealtimeServices) ListConnections(projectID uuid.UUID) []dto.ConnectionResponse {
	clients := s.hub.ListConnections(projectID)
	now := time.Now().UTC()
	out := make([]dto.ConnectionResponse, 0, len(clients))
	for _, c := range clients {
		out = append(out, dto.ConnectionResponse{
			ID:          c.ID,
			UserID:      c.UserID,
			IPAddress:   c.IPAddress,
			UserAgent:   c.UserAgent,
			Channels:    c.Channels(),
			ConnectedAt: c.ConnectedAt,
			DurationSec: int64(now.Sub(c.ConnectedAt).Seconds()),
		})
	}
	return out
}

// DisconnectClient forcibly closes a WebSocket connection.
func (s *RealtimeServices) DisconnectClient(projectID uuid.UUID, clientID string) bool {
	return s.hub.DisconnectClient(projectID, clientID)
}

// ── Channels ──────────────────────────────────────────────────────────────────

// classifyChannelType returns the channel type from its name prefix.
// Mirrors the engine.classifyChannel private function.
func classifyChannelType(name string) string {
	switch {
	// Colon separator — matches PublishDatabaseEvent's "database:<collection>"
	// format below, not the slash convention used by presence/broadcast.
	case strings.HasPrefix(name, "database:"):
		return "database"
	case strings.HasPrefix(name, "presence/"):
		return "presence"
	case strings.HasPrefix(name, "broadcast/"):
		return "broadcast"
	default:
		return "custom"
	}
}

// ListChannels returns all active channels for a project with full metrics.
// Merges in-memory (Hub) channels with dashboard-created (DB) channels.
// SDK/WebSocket channels continue to be created automatically by the Hub.
func (s *RealtimeServices) ListChannels(ctx context.Context, projectID uuid.UUID) ([]dto.ChannelResponse, error) {
	// ── In-memory channels from active WebSocket subscribers ──────────────────
	liveChannels := s.hub.ListChannels(projectID)
	liveSet := make(map[string]bool, len(liveChannels))
	out := make([]dto.ChannelResponse, 0, len(liveChannels))

	for _, ch := range liveChannels {
		status := "idle"
		if ch.Subscribers > 0 {
			status = "active"
		}
		out = append(out, dto.ChannelResponse{
			Name:         ch.Name,
			Type:         ch.Type,
			Subscribers:  ch.Subscribers,
			Publishers:   ch.Publishers,
			MessagesSent: ch.MessagesSent,
			MessagesRecv: ch.MessagesRecv,
			LastActivity: ch.LastActivity,
			CreatedAt:    ch.CreatedAt,
			Status:       status,
			ProjectID:    projectID.String(),
		})
		liveSet[ch.Name] = true
	}

	// ── Dashboard-created channels not currently live ─────────────────────────
	stored, err := s.repo.ListStoredChannels(ctx, projectID)
	if err != nil {
		slog.Warn("realtime: failed to load stored channels", "project", projectID, "error", err)
		return out, nil // degrade gracefully; return live channels only
	}
	for _, ch := range stored {
		if liveSet[ch.Name] {
			continue // live stats already included above
		}
		out = append(out, dto.ChannelResponse{
			Name:         ch.Name,
			Type:         classifyChannelType(ch.Name),
			Subscribers:  0,
			Publishers:   0,
			MessagesSent: 0,
			MessagesRecv: 0,
			LastActivity: ch.CreatedAt,
			CreatedAt:    ch.CreatedAt,
			Status:       "idle",
			ProjectID:    projectID.String(),
		})
	}
	return out, nil
}

// CreateChannel stores a dashboard-created channel record.
// The channel will appear in ListChannels immediately with 0 subscribers.
// When SDK clients subscribe to the same channel name, live stats are overlaid.
func (s *RealtimeServices) CreateChannel(ctx context.Context, projectID uuid.UUID, req dto.CreateChannelRequest) (*dto.ChannelResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("channel name is required")
	}
	if req.Visibility != "public" && req.Visibility != "private" {
		req.Visibility = "public"
	}
	if req.Persistence != "temporary" && req.Persistence != "persistent" {
		req.Persistence = "temporary"
	}

	ch := &model.RealtimeChannel{
		ProjectID:   projectID,
		Name:        name,
		Description: req.Description,
		Visibility:  req.Visibility,
		Persistence: req.Persistence,
	}
	stored, err := s.repo.CreateChannel(ctx, ch)
	if err != nil {
		return nil, fmt.Errorf("create channel: %w", err)
	}

	// Audit channel creation.
	s.hub.Audit(&engine.AuditEvent{
		ProjectID: projectID,
		EventType: "CHANNEL_CREATED",
		Channel:   name,
		ActorType: "dashboard",
		Result:    "success",
		Metadata: map[string]interface{}{
			"visibility":  req.Visibility,
			"persistence": req.Persistence,
		},
	})

	resp := &dto.ChannelResponse{
		Name:         stored.Name,
		Type:         classifyChannelType(stored.Name),
		Subscribers:  0,
		Publishers:   0,
		MessagesSent: 0,
		MessagesRecv: 0,
		LastActivity: stored.CreatedAt,
		CreatedAt:    stored.CreatedAt,
		Status:       "idle",
		ProjectID:    projectID.String(),
	}
	return resp, nil
}

// ── Presence ──────────────────────────────────────────────────────────────────

// GetPresence returns all presence entries for a specific channel.
func (s *RealtimeServices) GetPresence(projectID uuid.UUID, channel string) []dto.PresenceResponse {
	entries := s.hub.GetPresence(projectID, channel)
	out := make([]dto.PresenceResponse, 0, len(entries))
	for _, e := range entries {
		out = append(out, dto.PresenceResponse{
			Channel:   channel,
			UserID:    e.UserID,
			Status:    e.Status,
			Metadata:  e.Metadata,
			UpdatedAt: e.UpdatedAt,
		})
	}
	return out
}

// ── Broadcast ─────────────────────────────────────────────────────────────────

// Broadcast sends an event to all subscribers of a channel.
// Used by the admin dashboard and internal server-side publish paths.
func (s *RealtimeServices) Broadcast(projectID uuid.UUID, req *dto.BroadcastRequest) {
	s.hub.Broadcast(engine.BroadcastRequest{
		ProjectID: projectID,
		Channel:   req.Channel,
		Event:     req.Event,
		Data:      req.Data,
		ActorType: "server",
	})
}

// PublishDatabaseEvent is called by the database service layer after a
// successful document OR collection operation. For document events (docID
// non-empty) it broadcasts to two channels:
//
//	"database:{collection}"          — all document events for the collection
//	"database:{collection}/{docId}"  — events for this specific document
//
// For collection-lifecycle events (database.collection.created/deleted —
// there is no single document to scope to, so callers pass docID=""), only
// the first channel is broadcast; skipping the second avoids a spurious
// broadcast to a malformed "database:{collection}/" channel that no
// subscriber could ever legitimately be on.
//
// This is the integration point between the database module and realtime.
// Channel names use a colon separator (matching docs/realtime.md §8 "Channel
// Naming" and every SDK's `realtime.database.collection()`/`.document()`
// helpers) — NOT a slash. A prior slash-separated implementation here never
// matched what any subscriber actually subscribed to, silently dropping
// every database change event.
func (s *RealtimeServices) PublishDatabaseEvent(
	projectID uuid.UUID,
	eventType, collection, docID string,
	data interface{},
) {
	s.publishDatabaseEvent(projectID, eventType, collection, docID, data, nil)
}

func (s *RealtimeServices) publishDatabaseEvent(projectID uuid.UUID, eventType, collection, docID string, data interface{}, doc *engine.DocResource) {
	collectionChannel := "database:" + collection

	payload := map[string]interface{}{
		"event":      eventType,
		"collection": collection,
		"doc_id":     docID,
		"data":       data,
		"timestamp":  time.Now().UnixMilli(),
	}

	s.hub.Broadcast(engine.BroadcastRequest{
		ProjectID: projectID,
		Channel:   collectionChannel,
		Event:     eventType,
		Data:      payload,
		ActorType: "server",
		Doc:       doc,
	})

	if docID == "" {
		// Collection-lifecycle event — no per-document channel to notify.
		return
	}

	documentChannel := "database:" + collection + "/" + docID
	s.hub.Broadcast(engine.BroadcastRequest{
		ProjectID: projectID,
		Channel:   documentChannel,
		Event:     eventType,
		Data:      payload,
		ActorType: "server",
		Doc:       doc,
	})
}

// PublishDatabaseDocEvent is PublishDatabaseEvent with the changed document's
// owner and data, so subscribers admitted under an ownership rule receive
// only the documents their read rule allows (F7).
func (s *RealtimeServices) PublishDatabaseDocEvent(projectID uuid.UUID, eventType, collection, docID string, data interface{}, createdBy string, docData map[string]interface{}) {
	s.publishDatabaseEvent(projectID, eventType, collection, docID, data, &engine.DocResource{CreatedBy: createdBy, Data: docData})
}

// ── Usage ─────────────────────────────────────────────────────────────────────

// GetUsage returns usage data for the past N days.
func (s *RealtimeServices) GetUsage(ctx context.Context, projectID uuid.UUID, days int) ([]model.RealtimeUsageDaily, error) {
	return s.repo.GetUsageDays(ctx, projectID, days)
}

// TrackConnection increments today's connection counter and updates peak connections.
// Errors are logged but never propagate — usage tracking must never crash the server.
func (s *RealtimeServices) TrackConnection(projectID uuid.UUID) {
	ctx := context.Background()
	if err := s.repo.IncrementUsage(ctx, projectID, "total_connections", 1); err != nil {
		slog.Error("realtime: track connection usage", "project", projectID, "error", err)
	}
	count := s.hub.ConnectionCount(projectID)
	if err := s.repo.UpdatePeakConnections(ctx, projectID, count); err != nil {
		slog.Error("realtime: update peak connections", "project", projectID, "error", err)
	}
}

// TrackMessage increments the message counter.
func (s *RealtimeServices) TrackMessage(projectID uuid.UUID) {
	ctx := context.Background()
	if err := s.repo.IncrementUsage(ctx, projectID, "total_messages", 1); err != nil {
		slog.Error("realtime: track message usage", "project", projectID, "error", err)
	}
}

// TrackBroadcast increments the broadcast counter.
func (s *RealtimeServices) TrackBroadcast(projectID uuid.UUID) {
	ctx := context.Background()
	if err := s.repo.IncrementUsage(ctx, projectID, "total_broadcasts", 1); err != nil {
		slog.Error("realtime: track broadcast usage", "project", projectID, "error", err)
	}
}

// ── Audit ─────────────────────────────────────────────────────────────────────

// WriteAudit persists a manually constructed audit log entry.
// Used by handlers that need to record events not covered by the Hub callback.
// Errors are logged and never propagated.
func (s *RealtimeServices) WriteAudit(ctx context.Context, a *model.RealtimeAudit) {
	if err := s.repo.CreateAudit(context.Background(), a); err != nil {
		slog.Error("realtime: write audit log", "event", a.EventType, "error", err)
	}
}

// GetAudit returns a paginated list of audit entries.
func (s *RealtimeServices) GetAudit(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]model.RealtimeAudit, int64, error) {
	return s.repo.ListAudit(ctx, projectID, limit, offset)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func defaultSettings(projectID uuid.UUID) *model.RealtimeSettings {
	return &model.RealtimeSettings{
		ProjectID:                projectID,
		Enabled:                  true,
		MaxConnections:           0,
		MaxChannels:              0,
		MaxSubscribersPerChannel: 0,
		HeartbeatIntervalSec:     30,
		ConnectionTimeoutSec:     300,
		PresenceEnabled:          true,
		BroadcastEnabled:         true,
		OfflineQueueEnabled:      false,
		OfflineQueueTTLSec:       300,
		MaxMessageSizeKB:         256,
		RateLimitPerSec:          0,
		ReconnectEnabled:         true,
		ReconnectMaxAttempts:     10,
		ReconnectIntervalSec:     1,
		AuditEnabled:             true,
	}
}
