package engine

import (
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ── Audit ─────────────────────────────────────────────────────────────────────

// AuditEvent is emitted by the Hub at every significant lifecycle point.
// It is delivered asynchronously — the Hub fires `go h.onAudit(ev)` so
// database I/O in the callback never blocks the event loop.
type AuditEvent struct {
	ProjectID    uuid.UUID
	EventType    string                 // CONNECTED | DISCONNECTED | SUBSCRIBED | UNSUBSCRIBED | PUBLISHED | MESSAGE_DELIVERED | ERROR
	ConnectionID string                 // client.ID
	Channel      string                 // empty for project-level events (CONNECTED/DISCONNECTED)
	UserID       *string               // nil for anonymous connections
	ActorType    string                 // "sdk_client" | "server" | "system"
	IPAddress    string
	UserAgent    string
	Result       string                 // "success" | "failure"
	Message      string
	Metadata     map[string]interface{}
}

// AuditFunc is the callback signature for realtime audit events.
// Implementations MUST be non-blocking; use goroutines for I/O.
type AuditFunc func(ev *AuditEvent)

// ── channelStat ───────────────────────────────────────────────────────────────

// channelStat holds runtime metrics for a single active channel.
// Writes are protected by Hub.statsMu (held briefly); reads in ListChannels
// acquire a read lock.
type channelStat struct {
	publishers   map[string]struct{} // unique client IDs that have published
	msgSent      int64               // messages delivered OUT to subscribers
	msgReceived  int64               // publish events received INTO the channel
	lastActivity time.Time
	createdAt    time.Time
}

// clientMsg bundles a decoded inbound message with the client that sent it.
type clientMsg struct {
	client *Client
	msg    InboundMessage
}

// BroadcastRequest is a request to deliver an event to all channel subscribers.
type BroadcastRequest struct {
	ProjectID   uuid.UUID
	Channel     string
	Event       string
	Data        interface{}
	ExcludeID   string  // client ID to exclude (the SDK client that published)

	// Audit context — optional. Set by Dispatcher for client-originated publishes,
	// and by the service layer for server-originated broadcasts.
	ActorType       string  // "sdk_client" | "server"; defaults to "server" when empty
	PublisherUserID *string // nil for anonymous / server-originated
	PublisherIP     string
	PublisherUA     string
}

// ── PresenceEntry ─────────────────────────────────────────────────────────────

// PresenceEntry holds a user's current presence state in a channel.
type PresenceEntry struct {
	UserID    string
	Status    string
	Metadata  map[string]interface{}
	UpdatedAt time.Time
}

// ── ChannelInfo ───────────────────────────────────────────────────────────────

// ChannelInfo is a summary of an active channel returned by ListChannels.
type ChannelInfo struct {
	Name         string
	ProjectID    uuid.UUID
	Subscribers  int
	Type         string // database|presence|broadcast|custom
	Publishers   int
	MessagesSent int64
	MessagesRecv int64
	LastActivity time.Time
	CreatedAt    time.Time
}

// ── Hub ───────────────────────────────────────────────────────────────────────

// Hub is the central in-memory connection manager for all projects running on
// this server instance. It is safe for concurrent use.
//
// All state mutations (register, unregister, subscribe, broadcast) flow through
// a single goroutine started by NewHub(), eliminating the need for locks within
// the event loop itself. However, admin dashboard reads happen from HTTP handler
// goroutines concurrently with those mutations. Go's memory model does not
// guarantee that writes by one goroutine are visible to another without explicit
// synchronization — even on architectures where reads "work" in practice, the
// race detector will correctly flag this as undefined behavior.
//
// clientsMu and channelsMu provide the required synchronization:
//   - run() acquires write locks when modifying h.clients / h.channels
//   - admin HTTP handlers acquire read locks when reading those fields
//
// Presence and stats have always used their own RWMutex (presenceMu, statsMu).
type Hub struct {
	// Connection registry — protected by clientsMu.
	clients   map[*Client]struct{}
	clientsMu sync.RWMutex

	// Channel subscription registry — protected by channelsMu.
	// Key format: "projectID:channelName"
	channels   map[string]map[*Client]struct{}
	channelsMu sync.RWMutex

	// Presence state — protected by presenceMu for concurrent reads/writes.
	presence   map[string]*PresenceEntry // key: projectID:channel:userID
	presenceMu sync.RWMutex

	// Per-channel stats — protected by statsMu.
	// Written by SubscribeClient, UnsubscribeClient, deliver(), and TrackPublish().
	// Read by ListChannels() from admin HTTP handlers.
	stats   map[string]*channelStat // key: projectID:channel
	statsMu sync.RWMutex

	// Input channels to the run() loop.
	register   chan *Client
	unregister chan *Client
	inbound    chan clientMsg
	broadcast  chan BroadcastRequest

	dispatcher *Dispatcher
	onAudit    AuditFunc
}

// NewHub creates a Hub and starts its event loop. The Hub runs for the lifetime
// of the server — it is never stopped.
//
// onAudit is called asynchronously (in a new goroutine) for every realtime
// lifecycle event (connect, subscribe, publish, deliver, disconnect). Pass nil
// to disable auditing.
func NewHub(onAudit AuditFunc) *Hub {
	if onAudit == nil {
		onAudit = func(*AuditEvent) {} // no-op
	}
	h := &Hub{
		clients:    make(map[*Client]struct{}),
		channels:   make(map[string]map[*Client]struct{}),
		presence:   make(map[string]*PresenceEntry),
		stats:      make(map[string]*channelStat),
		register:   make(chan *Client, 64),
		unregister: make(chan *Client, 64),
		inbound:    make(chan clientMsg, 2048),
		broadcast:  make(chan BroadcastRequest, 2048),
		onAudit:    onAudit,
	}
	h.dispatcher = NewDispatcher(h)
	go h.run()
	return h
}

// Audit fires an audit event asynchronously in a new goroutine so that database
// I/O in the callback never blocks the Hub's event loop.
// Safe to call from any goroutine.
func (h *Hub) Audit(ev *AuditEvent) {
	go h.onAudit(ev)
}

// run is the hub's single-threaded event loop.
// It is the sole writer of h.clients and h.channels — all mutations are
// serialised here and wrapped in write locks so that concurrent HTTP reads
// (ListConnections, ListChannels, etc.) always see a consistent snapshot.
func (h *Hub) run() {
	for {
		select {
		case c := <-h.register:
			h.clientsMu.Lock()
			h.clients[c] = struct{}{}
			h.clientsMu.Unlock()

			slog.Debug("realtime: client connected",
				"id", c.ID, "project", c.ProjectID, "total", h.TotalConnections())

			// docs/realtime.md §6/§12 documents this frame's `data` as
			// {client_id, project_id, authenticated, settings}. This
			// previously sent only {connection_id}, a contract mismatch
			// with the documented shape (though not the cause of any
			// subscribe-timeout bug — the SDK's connection-ready gate does
			// not require these fields, confirmed by direct audit).
			connectedData := map[string]interface{}{
				"connection_id": c.ID,
				"client_id":     c.ID,
				"project_id":    c.ProjectID.String(),
				"authenticated": c.UserID != nil,
			}
			if c.UserID != nil {
				connectedData["user_id"] = *c.UserID
			}
			if c.Settings != nil {
				s := c.Settings
				connectedData["settings"] = map[string]interface{}{
					"heartbeat_interval_sec":  s.HeartbeatIntervalSec,
					"reconnect_enabled":       s.ReconnectEnabled,
					"reconnect_interval_sec":  s.ReconnectIntervalSec,
					"reconnect_max_attempts":  s.ReconnectMaxAttempts,
					"max_message_size_kb":     s.MaxMessageSizeKB,
					"offline_queue_enabled":   s.OfflineQueueEnabled,
				}
			}
			c.Send(OutboundMessage{
				Type:    "connected",
				Message: "connection established",
				Data:    connectedData,
			})
			h.Audit(&AuditEvent{
				ProjectID:    c.ProjectID,
				EventType:    "CONNECTED",
				ConnectionID: c.ID,
				UserID:       c.UserID,
				ActorType:    "sdk_client",
				IPAddress:    c.IPAddress,
				UserAgent:    c.UserAgent,
				Result:       "success",
				Metadata: map[string]interface{}{
					"connected_at": c.ConnectedAt.UnixMilli(),
				},
			})

		case c := <-h.unregister:
			// Check + delete under write lock.
			h.clientsMu.Lock()
			_, wasRegistered := h.clients[c]
			if wasRegistered {
				delete(h.clients, c)
			}
			h.clientsMu.Unlock()

			if !wasRegistered {
				break
			}

			// Prevent any concurrent Send() from panicking on a closed channel.
			c.closeSend()

			// Remove from all channel subscriptions.
			removedKeys := make([]string, 0)
			h.channelsMu.Lock()
			for key, subs := range h.channels {
				if _, ok := subs[c]; ok {
					delete(subs, c)
					if len(subs) == 0 {
						delete(h.channels, key)
						removedKeys = append(removedKeys, key)
					}
				}
			}
			h.channelsMu.Unlock()

			// Clean up stats for now-empty channels.
			if len(removedKeys) > 0 {
				h.statsMu.Lock()
				for _, key := range removedKeys {
					delete(h.stats, key)
				}
				h.statsMu.Unlock()
			}

			// Clear presence for this client.
			if c.UserID != nil {
				h.clearPresence(c)
			}

			slog.Debug("realtime: client disconnected",
				"id", c.ID, "project", c.ProjectID, "total", h.TotalConnections())

			h.Audit(&AuditEvent{
				ProjectID:    c.ProjectID,
				EventType:    "DISCONNECTED",
				ConnectionID: c.ID,
				UserID:       c.UserID,
				ActorType:    "sdk_client",
				IPAddress:    c.IPAddress,
				UserAgent:    c.UserAgent,
				Result:       "success",
				Metadata: map[string]interface{}{
					"channels_closed": len(removedKeys),
				},
			})

		case cm := <-h.inbound:
			// Guard: the client may have been unregistered between when it enqueued
			// this message and now. Read under RLock to get a memory-safe snapshot.
			h.clientsMu.RLock()
			_, stillRegistered := h.clients[cm.client]
			h.clientsMu.RUnlock()
			if stillRegistered {
				h.dispatcher.Handle(cm.client, cm.msg)
			}

		case req := <-h.broadcast:
			h.deliver(req)
		}
	}
}

// ── Public API (safe to call from any goroutine) ──────────────────────────────

// Broadcast enqueues a broadcast request. Returns immediately; delivery is async.
func (h *Hub) Broadcast(req BroadcastRequest) {
	select {
	case h.broadcast <- req:
	default:
		slog.Warn("realtime: broadcast queue full; event dropped",
			"channel", req.Channel, "event", req.Event)
	}
}

// SubscribeClient adds client to channel.
// Called from the run() goroutine via Dispatcher — all channel mutations are
// serialised through run(), so the write lock here synchronises with HTTP reads.
func (h *Hub) SubscribeClient(c *Client, channel string) {
	key := chanKey(c.ProjectID, channel)
	now := time.Now().UTC()

	h.channelsMu.Lock()
	if h.channels[key] == nil {
		h.channels[key] = make(map[*Client]struct{})
	}
	h.channels[key][c] = struct{}{}
	h.channelsMu.Unlock()

	c.Subscribe(channel)

	// Initialize stats when the channel is first created.
	h.statsMu.Lock()
	if _, ok := h.stats[key]; !ok {
		h.stats[key] = &channelStat{
			publishers:   make(map[string]struct{}),
			createdAt:    now,
			lastActivity: now,
		}
	} else {
		h.stats[key].lastActivity = now
	}
	h.statsMu.Unlock()
}

// UnsubscribeClient removes client from channel.
// Called from the run() goroutine via Dispatcher.
func (h *Hub) UnsubscribeClient(c *Client, channel string) {
	key := chanKey(c.ProjectID, channel)
	deleted := false

	h.channelsMu.Lock()
	if subs, ok := h.channels[key]; ok {
		delete(subs, c)
		if len(subs) == 0 {
			delete(h.channels, key)
			deleted = true
		}
	}
	h.channelsMu.Unlock()

	c.Unsubscribe(channel)

	if deleted {
		h.statsMu.Lock()
		delete(h.stats, key)
		h.statsMu.Unlock()
	}
}

// SetPresence sets or updates a user's presence in a channel and broadcasts
// the change to all subscribers of that channel.
func (h *Hub) SetPresence(
	projectID uuid.UUID,
	channel, userID, status string,
	metadata map[string]interface{},
) {
	key := presKey(projectID, channel, userID)
	h.presenceMu.Lock()
	h.presence[key] = &PresenceEntry{
		UserID:    userID,
		Status:    status,
		Metadata:  metadata,
		UpdatedAt: time.Now().UTC(),
	}
	h.presenceMu.Unlock()

	h.Broadcast(BroadcastRequest{
		ProjectID: projectID,
		Channel:   channel,
		Event:     "presence.changed",
		Data: map[string]interface{}{
			"user_id":  userID,
			"status":   status,
			"metadata": metadata,
		},
		ActorType: "sdk_client",
	})
}

// GetPresence returns all presence entries for a project+channel.
func (h *Hub) GetPresence(projectID uuid.UUID, channel string) []PresenceEntry {
	prefix := presKeyPrefix(projectID, channel)
	h.presenceMu.RLock()
	defer h.presenceMu.RUnlock()

	var out []PresenceEntry
	for k, v := range h.presence {
		if strings.HasPrefix(k, prefix) {
			out = append(out, *v)
		}
	}
	return out
}

// ListConnections returns all active connections for a project.
// Acquires a read lock so the snapshot is memory-safe with respect to
// concurrent register/unregister operations in run().
func (h *Hub) ListConnections(projectID uuid.UUID) []*Client {
	h.clientsMu.RLock()
	defer h.clientsMu.RUnlock()

	var out []*Client
	for c := range h.clients {
		if c.ProjectID == projectID {
			out = append(out, c)
		}
	}
	return out
}

// ListChannels returns a summary of all active channels for a project.
// Acquires read locks on channelsMu and statsMu for memory-safe snapshots.
func (h *Hub) ListChannels(projectID uuid.UUID) []ChannelInfo {
	prefix := projectID.String() + ":"
	now := time.Now().UTC()

	// Snapshot stats first (under statsMu) then channels (under channelsMu).
	// Both locks are short-lived read locks — no deadlock risk.
	h.statsMu.RLock()
	statsCopy := make(map[string]channelStat, len(h.stats))
	for k, v := range h.stats {
		if strings.HasPrefix(k, prefix) {
			statsCopy[k] = *v // shallow copy; publishers map is read-only here
		}
	}
	h.statsMu.RUnlock()

	h.channelsMu.RLock()
	var out []ChannelInfo
	for key, subs := range h.channels {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		channelName := key[len(prefix):]
		info := ChannelInfo{
			Name:         channelName,
			ProjectID:    projectID,
			Subscribers:  len(subs),
			Type:         classifyChannel(channelName),
			CreatedAt:    now, // default if no stat yet
			LastActivity: now,
		}
		if stat, ok := statsCopy[key]; ok {
			info.Publishers   = len(stat.publishers)
			info.MessagesSent = stat.msgSent
			info.MessagesRecv = stat.msgReceived
			info.LastActivity = stat.lastActivity
			info.CreatedAt    = stat.createdAt
		}
		out = append(out, info)
	}
	h.channelsMu.RUnlock()

	return out
}

// ConnectionCount returns the number of active connections for a project.
func (h *Hub) ConnectionCount(projectID uuid.UUID) int {
	h.clientsMu.RLock()
	defer h.clientsMu.RUnlock()

	count := 0
	for c := range h.clients {
		if c.ProjectID == projectID {
			count++
		}
	}
	return count
}

// TotalConnections returns the server-wide connection count.
func (h *Hub) TotalConnections() int {
	h.clientsMu.RLock()
	n := len(h.clients)
	h.clientsMu.RUnlock()
	return n
}

// ChannelSubscriberCount returns the number of subscribers for a specific channel.
func (h *Hub) ChannelSubscriberCount(projectID uuid.UUID, channel string) int {
	key := chanKey(projectID, channel)
	h.channelsMu.RLock()
	defer h.channelsMu.RUnlock()
	if subs, ok := h.channels[key]; ok {
		return len(subs)
	}
	return 0
}

// DisconnectClient forcibly closes a client connection by ID.
// Returns true if the client was found and disconnected.
func (h *Hub) DisconnectClient(projectID uuid.UUID, clientID string) bool {
	h.clientsMu.RLock()
	var target *Client
	for c := range h.clients {
		if c.ProjectID == projectID && c.ID == clientID {
			target = c
			break
		}
	}
	h.clientsMu.RUnlock()

	if target != nil {
		target.cancel()
		return true
	}
	return false
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// deliver sends an event to all subscribers of the requested channel.
// Called only from the run() goroutine (via the broadcast channel).
// Acquires channelsMu for a read-only subscriber snapshot, then releases the
// lock before actually sending — keeping the critical section minimal.
func (h *Hub) deliver(req BroadcastRequest) {
	key := chanKey(req.ProjectID, req.Channel)

	// Snapshot subscribers under read lock.
	h.channelsMu.RLock()
	subs, ok := h.channels[key]
	if !ok || len(subs) == 0 {
		h.channelsMu.RUnlock()
		return
	}
	subsCopy := make([]*Client, 0, len(subs))
	for c := range subs {
		subsCopy = append(subsCopy, c)
	}
	h.channelsMu.RUnlock()

	msg := OutboundMessage{
		Type:    "event",
		Channel: req.Channel,
		Event:   req.Event,
		Data:    req.Data,
	}

	var delivered int64
	for _, c := range subsCopy {
		if c.ID != req.ExcludeID {
			c.Send(msg)
			delivered++
		}
	}

	// Update channel stats.
	if delivered > 0 {
		now := time.Now().UTC()
		h.statsMu.Lock()
		if stat, ok := h.stats[key]; ok {
			stat.msgSent += delivered
			stat.lastActivity = now
		}
		h.statsMu.Unlock()

		actorType := req.ActorType
		if actorType == "" {
			actorType = "server"
		}

		// Audit: PUBLISHED — one entry per broadcast, regardless of subscriber count.
		h.Audit(&AuditEvent{
			ProjectID:    req.ProjectID,
			EventType:    "PUBLISHED",
			ConnectionID: req.ExcludeID,
			Channel:      req.Channel,
			UserID:       req.PublisherUserID,
			ActorType:    actorType,
			IPAddress:    req.PublisherIP,
			UserAgent:    req.PublisherUA,
			Result:       "success",
			Metadata: map[string]interface{}{
				"event":                req.Event,
				"subscribers_notified": delivered,
			},
		})

		// Audit: MESSAGE_DELIVERED — one batched entry per deliver() call.
		h.Audit(&AuditEvent{
			ProjectID: req.ProjectID,
			EventType: "MESSAGE_DELIVERED",
			Channel:   req.Channel,
			ActorType: "system",
			Result:    "success",
			Metadata: map[string]interface{}{
				"event":            req.Event,
				"subscriber_count": delivered,
			},
		})
	}
}

// TrackPublish records an inbound publish event for per-channel metrics.
// Safe to call from any goroutine — protected by statsMu.
func (h *Hub) TrackPublish(projectID uuid.UUID, channel, clientID string) {
	key := chanKey(projectID, channel)
	now := time.Now().UTC()
	h.statsMu.Lock()
	stat, ok := h.stats[key]
	if !ok {
		// Channel stats may not exist yet if the publisher subscribed from a different
		// goroutine race; initialize defensively.
		stat = &channelStat{
			publishers:   make(map[string]struct{}),
			createdAt:    now,
			lastActivity: now,
		}
		h.stats[key] = stat
	}
	stat.publishers[clientID] = struct{}{}
	stat.msgReceived++
	stat.lastActivity = now
	h.statsMu.Unlock()
}

// clearPresence removes all presence entries for a client across its channels.
// Called from run() after unregistering; reads c.Channels() snapshot.
func (h *Hub) clearPresence(c *Client) {
	userID := *c.UserID
	h.presenceMu.Lock()
	for _, ch := range c.Channels() {
		delete(h.presence, presKey(c.ProjectID, ch, userID))
	}
	h.presenceMu.Unlock()
}

// ── Key helpers ───────────────────────────────────────────────────────────────

func chanKey(projectID uuid.UUID, channel string) string {
	return projectID.String() + ":" + channel
}

func presKey(projectID uuid.UUID, channel, userID string) string {
	return projectID.String() + ":" + channel + ":" + userID
}

func presKeyPrefix(projectID uuid.UUID, channel string) string {
	return projectID.String() + ":" + channel + ":"
}

func classifyChannel(name string) string {
	switch {
	// Database-bridge channels use a colon separator ("database:<collection>"),
	// set exclusively by realtime_service.go's PublishDatabaseEvent — unlike
	// presence/broadcast below, which are slash-prefixed.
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
