package engine

import (
	"context"
	"errors"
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
	EventType    string  // CONNECTED | DISCONNECTED | SUBSCRIBED | UNSUBSCRIBED | PUBLISHED | MESSAGE_DELIVERED | ERROR
	ConnectionID string  // client.ID
	Channel      string  // empty for project-level events (CONNECTED/DISCONNECTED)
	UserID       *string // nil for anonymous connections
	ActorType    string  // "sdk_client" | "server" | "system"
	IPAddress    string
	UserAgent    string
	Result       string // "success" | "failure"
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
	mediaCtx  context.Context // bounded authorization and cancellation for media only
	completed chan error      // internal durable-outbox dispatch acknowledgement, never client supplied.
	ProjectID uuid.UUID
	Channel   string
	Event     string
	Data      interface{}
	ExcludeID string // client ID to exclude (the SDK client that published)

	// Doc is the changed document for database:* events (nil for
	// collection-lifecycle events). Subscribers admitted under an ownership
	// rule receive an event only when their read rule allows this document.
	Doc *DocResource

	// AudienceUserIDs is an optional audience predicate. When non-empty only
	// authenticated subscribers whose user ID appears in this set receive the
	// event. Anonymous and non-matching connections are silently skipped.
	// Use this for role-scoped and personally addressed events (F04).
	AudienceUserIDs []string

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
// DatabaseReadAuthorizer reports whether a caller may read a database
// collection (operation "list") or a single document (operation "read"),
// using the same rules as the database REST API. userID is nil for an
// anonymous (API-key-only) caller. ARCH-04 (A0b).
type DatabaseReadAuthorizer func(ctx context.Context, projectID uuid.UUID, collection, operation string, userID *string) bool

// DocResource is the document an event is about (owner and data only).
type DocResource struct {
	CreatedBy string
	Data      map[string]interface{}
}

// DatabaseFilterAuthorizer decides ownership-ruled reads (F7, closure
// review 2026-12-08). Filterable reports whether a signed-in user whose
// collection-level read is denied may still subscribe and receive only the
// documents the read rule allows them (an ownership-based rule); Doc
// evaluates the read rule for one event's document.
type DatabaseFilterAuthorizer interface {
	Filterable(ctx context.Context, projectID uuid.UUID, collection string, userID string) bool
	Doc(ctx context.Context, projectID uuid.UUID, collection string, userID string, doc DocResource) bool
}

// SetDatabaseFilterAuthorizer installs the per-document authorizer.
func (h *Hub) SetDatabaseFilterAuthorizer(f DatabaseFilterAuthorizer) {
	h.dbAuthzMu.Lock()
	h.dbFilter = f
	h.dbAuthzMu.Unlock()
}

// databaseChannelTarget splits "database:<collection>[/<docId>]" into the
// collection and the read operation it needs. ok=false for other channels
// or a malformed database channel.
func databaseChannelTarget(channel string) (collection, operation string, isDatabase, ok bool) {
	if !strings.HasPrefix(channel, "database:") {
		return "", "", false, false
	}
	// Collection paths may contain subcollections ("users/abc/posts"), so the
	// segment count decides: odd = collection (list), even = document (read,
	// last segment is the document id). Empty segments are malformed.
	segs := strings.Split(strings.TrimPrefix(channel, "database:"), "/")
	for _, s := range segs {
		if strings.TrimSpace(s) == "" {
			return "", "", true, false
		}
	}
	if len(segs)%2 == 1 {
		return strings.Join(segs, "/"), "list", true, true
	}
	return strings.Join(segs[:len(segs)-1], "/"), "read", true, true
}

// SetDatabaseReadAuthorizer installs the database read check. Without one,
// every database:* subscription and delivery is refused (fail closed).
func (h *Hub) SetDatabaseReadAuthorizer(fn DatabaseReadAuthorizer) {
	h.dbAuthzMu.Lock()
	h.dbAuthz = fn
	h.dbAuthzMu.Unlock()
}

// Decisions are cached briefly so a burst of subscribes or events costs at
// most one rule evaluation per (project, collection, operation, identity)
// per databaseAuthTTL; rule changes and revocations therefore take effect
// within that bound. Rule evaluation never runs on the hub's event loop
// (see onSubscribe and runDatabaseDelivery), so a slow database cannot
// stall unrelated channels (ARCH-04 review finding F2).
const (
	databaseAuthTTL           = 2 * time.Second
	databaseAuthTimeout       = 3 * time.Second // off the event loop; generous so a slow (remote) database does not fail closed and drop events
	databaseAuthMaxConcurrent = 64              // background lookups across the hub
	databaseDeliveryShards    = 8
)

// projectShard maps a project to a delivery worker, so one slow project
// cannot delay database events of every other project (review R2).
func projectShard(pid uuid.UUID, n int) int {
	return int(pid[0]) % n
}

// TryAcquireAuthSlot reserves a background rule-lookup slot; false when the
// hub is saturated (the caller answers BUSY instead of spawning work).
func (h *Hub) tryAcquireAuthSlot() bool {
	select {
	case h.dbAuthSlots <- struct{}{}:
		return true
	default:
		return false
	}
}

func (h *Hub) releaseAuthSlot() { <-h.dbAuthSlots }

type databaseAuthEntry struct {
	stateVersion string
	allowed      bool
	filtered     bool // allowed only per document (ownership rule)
	expires      time.Time
}

func databaseAuthKey(c *Client, channel string, now time.Time) (string, bool) {
	collection, op, _, ok := databaseChannelTarget(channel)
	if !ok {
		return "", false
	}
	who := "anon"
	if uid := c.EffectiveUserID(now); uid != nil {
		who = "user:" + *uid
	}
	return c.ProjectID.String() + "|" + collection + "|" + op + "|" + who, true
}

// cachedDatabaseDecision returns a cached decision without evaluating.
func (h *Hub) cachedDatabaseDecision(c *Client, channel string) (allowed, known bool) {
	allowed, _, known = h.cachedDatabaseEntry(c, channel)
	return allowed, known
}

func (h *Hub) cachedDatabaseEntry(c *Client, channel string) (allowed, filtered, known bool) {
	now := time.Now()
	key, ok := databaseAuthKey(c, channel, now)
	if !ok {
		return false, false, true // malformed: always denied
	}
	stateVersion := h.databaseStateVersion(c.ProjectID)
	h.dbAuthCacheMu.Lock()
	defer h.dbAuthCacheMu.Unlock()
	e, hit := h.dbAuthCache[key]
	if !hit || now.After(e.expires) || e.stateVersion != stateVersion {
		return false, false, false
	}
	return e.allowed, e.filtered, true
}

// databaseReadAllowed evaluates (or reuses a fresh cached decision for) the
// database read rule for one client and channel. Fail closed on a malformed
// channel, a missing authorizer or an evaluation timeout. Must not be called
// on the hub's event loop.
func (h *Hub) databaseReadAllowed(c *Client, channel string) bool {
	allowed, _ := h.databaseReadDecision(c, channel)
	return allowed
}

// databaseReadDecision is databaseReadAllowed plus whether the subscriber is
// admitted only per document (filtered).
func (h *Hub) databaseReadDecision(c *Client, channel string) (bool, bool) {
	return h.databaseReadDecisionState(c, channel, false)
}
func (h *Hub) databaseReadDecisionState(c *Client, channel string, stateChecked bool) (bool, bool) {
	if !stateChecked && !h.databaseCollectionActive(c.ProjectID, channel) {
		return false, false
	}
	stateVersion := h.databaseStateVersion(c.ProjectID)

	if allowed, filtered, known := h.cachedDatabaseEntry(c, channel); known {
		return allowed, filtered
	}
	now := time.Now()
	key, ok := databaseAuthKey(c, channel, now)
	if !ok {
		return false, false
	}
	// Singleflight: concurrent callers for the same decision wait for the
	// first evaluation instead of issuing their own (review R1).
	h.dbAuthCacheMu.Lock()
	if wait, busy := h.dbInflight[key]; busy {
		h.dbAuthCacheMu.Unlock()
		<-wait
		allowed, filtered, known := h.cachedDatabaseEntry(c, channel)
		return known && allowed, known && filtered
	}
	done := make(chan struct{})
	h.dbInflight[key] = done
	h.dbAuthCacheMu.Unlock()
	defer func() {
		h.dbAuthCacheMu.Lock()
		delete(h.dbInflight, key)
		h.dbAuthCacheMu.Unlock()
		close(done)
	}()
	collection, op, _, _ := databaseChannelTarget(channel)
	h.dbAuthzMu.RLock()
	fn, filter := h.dbAuthz, h.dbFilter
	h.dbAuthzMu.RUnlock()
	allowed, filtered := false, false
	if fn != nil {
		ctx, cancel := context.WithTimeout(context.Background(), databaseAuthTimeout)
		uid := c.EffectiveUserID(now)
		allowed = fn(ctx, c.ProjectID, collection, op, uid)
		if !allowed && filter != nil && uid != nil && *uid != "" {
			filtered = filter.Filterable(ctx, c.ProjectID, collection, *uid)
			allowed = filtered
		}
		cancel()
	}
	h.dbAuthCacheMu.Lock()
	if len(h.dbAuthCache) > 10000 { // bound memory; entries are cheap to recompute
		h.dbAuthCache = map[string]databaseAuthEntry{}
	}
	h.dbAuthCache[key] = databaseAuthEntry{allowed: allowed, filtered: filtered, expires: now.Add(databaseAuthTTL), stateVersion: stateVersion}
	h.dbAuthCacheMu.Unlock()
	if stateVersion != h.databaseStateVersion(c.ProjectID) {
		return false, false
	}
	return allowed, filtered
}

// databaseDocAllowed evaluates the read rule for one event's document for a
// filtered subscriber. Collection-lifecycle events (no document) are not
// delivered to filtered subscribers. Fail closed.
func (h *Hub) databaseDocAllowed(c *Client, channel string, doc *DocResource) bool {
	if doc == nil {
		return false
	}
	uid := c.EffectiveUserID(time.Now())
	collection, _, _, ok := databaseChannelTarget(channel)
	h.dbAuthzMu.RLock()
	filter := h.dbFilter
	h.dbAuthzMu.RUnlock()
	if !ok || uid == nil || *uid == "" || filter == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), databaseAuthTimeout)
	defer cancel()
	return filter.Doc(ctx, c.ProjectID, collection, *uid, *doc)
}

// databaseReadAllowedCached reads the decision cached by databaseReadAllowed
// (safe on the event loop; unknown counts as denied).
func (h *Hub) databaseReadAllowedCached(c *Client, channel string) bool {
	allowed, known := h.cachedDatabaseDecision(c, channel)
	return known && allowed
}

// runDatabaseDelivery delivers database:* events in order on their own
// goroutine, so per-subscriber rule checks never block the event loop.
func (h *Hub) runDatabaseDelivery(ch chan BroadcastRequest) {
	for req := range ch {
		h.deliver(req)
		if req.completed != nil {
			req.completed <- nil
		}
	}
}

// MediaChannelAuthorizer decides whether a client may subscribe to a session's
// media channel. projectID and sessionID identify the channel; userID is nil
// for anonymous (API-key-only) connections.
// Return true to allow; false to deny. Called off the Hub event loop so
// database I/O is acceptable.
type MediaChannelAuthorizer func(ctx context.Context, projectID, sessionID uuid.UUID, userID *string) bool

// SetMediaChannelAuthorizer installs the per-session subscription check.
// Without one every media.* subscription is allowed (fail open: backward compatible
// with pre-F02 deployments and with the test harness before wiring).
func (h *Hub) SetMediaChannelAuthorizer(fn MediaChannelAuthorizer) {
	h.mediaAuthzMu.Lock()
	h.mediaAuthz = fn
	h.mediaAuthzMu.Unlock()
}

// mediaChannelAllowed calls the authorizer off the event loop.
// Returns true when no authorizer is installed (fail open).
func (h *Hub) mediaChannelAllowed(ctx context.Context, c *Client, sessionID uuid.UUID) bool {
	return h.mediaIdentityAllowed(ctx, c.ProjectID, sessionID, c.EffectiveUserID(time.Now()))
}
func (h *Hub) mediaIdentityAllowed(ctx context.Context, projectID, sessionID uuid.UUID, user *string) bool {
	h.mediaAuthzMu.RLock()
	fn := h.mediaAuthz
	h.mediaAuthzMu.RUnlock()
	if fn == nil {
		return true
	}
	return fn(ctx, projectID, sessionID, user)
}

type Hub struct {
	// Media channel subscription authorization (F02).
	mediaAuthz   MediaChannelAuthorizer
	mediaAuthzMu sync.RWMutex

	// Database read authorization for database:* channels (ARCH-04).
	dbAuthz         DatabaseReadAuthorizer
	dbFilter        DatabaseFilterAuthorizer
	dbStateGuard    DatabaseCollectionStateGuard
	dbStateVersions map[uuid.UUID]string
	dbAuthzMu       sync.RWMutex
	dbAuthCache     map[string]databaseAuthEntry
	dbAuthCacheMu   sync.Mutex
	dbInflight      map[string]chan struct{} // singleflight per decision key (guarded by dbAuthCacheMu)
	dbAuthSlots     chan struct{}            // bounds concurrent background rule lookups
	dbDeliver       []chan BroadcastRequest  // per-project shards, ordered within a project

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
		clients:     make(map[*Client]struct{}),
		channels:    make(map[string]map[*Client]struct{}),
		presence:    make(map[string]*PresenceEntry),
		stats:       make(map[string]*channelStat),
		register:    make(chan *Client, 64),
		unregister:  make(chan *Client, 64),
		inbound:     make(chan clientMsg, 2048),
		broadcast:   make(chan BroadcastRequest, 2048),
		onAudit:     onAudit,
		dbAuthCache: map[string]databaseAuthEntry{},
		dbInflight:  map[string]chan struct{}{},
		dbAuthSlots: make(chan struct{}, databaseAuthMaxConcurrent),
	}
	for i := 0; i < databaseDeliveryShards; i++ {
		ch := make(chan BroadcastRequest, 512)
		h.dbDeliver = append(h.dbDeliver, ch)
		go h.runDatabaseDelivery(ch)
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
	// Allocate only shards that actually receive Media traffic.
	var media [8]chan BroadcastRequest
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
					"heartbeat_interval_sec": s.HeartbeatIntervalSec,
					"reconnect_enabled":      s.ReconnectEnabled,
					"reconnect_interval_sec": s.ReconnectIntervalSec,
					"reconnect_max_attempts": s.ReconnectMaxAttempts,
					"max_message_size_kb":    s.MaxMessageSizeKB,
					"offline_queue_enabled":  s.OfflineQueueEnabled,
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
			if strings.HasPrefix(req.Channel, "media.") {
				index := projectShard(req.ProjectID, len(media))
				if media[index] == nil {
					media[index] = make(chan BroadcastRequest, 512)
					go h.runMediaDelivery(media[index])
				}
				select {
				case media[index] <- req:
				default:
					if req.completed != nil {
						req.completed <- errors.New("realtime media delivery queue full")
					}
					slog.Warn("realtime: media delivery queue full", "event", req.Event)
				}
				continue
			}
			if _, _, isDatabase, _ := databaseChannelTarget(req.Channel); isDatabase {
				shard := h.dbDeliver[projectShard(req.ProjectID, len(h.dbDeliver))]
				select {
				case shard <- req:
				default:
					if req.completed != nil {
						req.completed <- errors.New("realtime delivery queue full")
					}
					slog.Warn("realtime: database delivery queue full; event dropped",
						"channel", req.Channel, "event", req.Event)
				}
				continue
			}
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

// BroadcastDatabaseAndWait acknowledges a dispatch attempt after current
// ownership/rule filtering, not receipt by disconnected or slow clients. Queue
// pressure and cancellation remain retryable in the durable outbox. Repeated
// attempts carry the same event ID in their payload.
func (h *Hub) BroadcastDatabaseAndWait(ctx context.Context, req BroadcastRequest) error {
	if _, _, database, _ := databaseChannelTarget(req.Channel); !database {
		return errors.New("database channel required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	req.completed = make(chan error, 1)
	select {
	case h.broadcast <- req:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-req.completed:
		return err
	case <-ctx.Done():
		return ctx.Err()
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
			info.Publishers = len(stat.publishers)
			info.MessagesSent = stat.msgSent
			info.MessagesRecv = stat.msgReceived
			info.LastActivity = stat.lastActivity
			info.CreatedAt = stat.createdAt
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
// Called from the Hub loop or an ordered authorization shard.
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

	// database:* events are re-authorized per subscriber at delivery time, so
	// a rule change, a role revocation or an expired access token takes
	// effect on the next event, not only at subscribe time (ARCH-04).
	_, _, isDatabase, _ := databaseChannelTarget(req.Channel)
	if isDatabase && !h.databaseCollectionActive(req.ProjectID, req.Channel) {
		return
	}
	decided := map[string]bool{}
	mediaID := uuid.Nil
	if raw, ok := strings.CutPrefix(req.Channel, "media."); ok {
		sid, err := uuid.Parse(raw)
		if err != nil || sid == uuid.Nil || sid.String() != raw || req.mediaCtx == nil {
			return
		}
		mediaID = sid
	}

	// Build audience set for role-scoped events (F04 event authorization).
	var audienceSet map[string]struct{}
	if len(req.AudienceUserIDs) > 0 {
		audienceSet = make(map[string]struct{}, len(req.AudienceUserIDs))
		for _, uid := range req.AudienceUserIDs {
			audienceSet[uid] = struct{}{}
		}
	}

	var delivered int64
	for _, c := range subsCopy {
		if c.ID == req.ExcludeID {
			continue
		}
		uid := c.EffectiveUserID(time.Now())
		if audienceSet != nil {
			if uid == nil {
				continue
			}
			if _, ok := audienceSet[*uid]; !ok {
				continue
			}
		}
		if mediaID != uuid.Nil {
			// An earlier subscription is not proof of current membership.
			// Scope decisions to this event only. Recheck expiry after I/O.
			identity := ""
			if uid != nil {
				identity = *uid
			}
			allowed, known := decided[identity]
			if !known {
				allowed = h.mediaIdentityAllowed(req.mediaCtx, c.ProjectID, mediaID, uid)
				decided[identity] = allowed
			}
			if req.mediaCtx.Err() != nil {
				return
			}
			if allowed && c.sendCurrentMedia(req.mediaCtx, msg, uid) {
				delivered++
			}
			continue
		}
		if isDatabase {
			identity := ""
			if uid := c.EffectiveUserID(time.Now()); uid != nil {
				identity = *uid
			}
			allowed, seen := decided[identity]
			if !seen {
				var filtered bool
				allowed, filtered = h.databaseReadDecisionState(c, req.Channel, true)
				if allowed && filtered {
					allowed = h.databaseDocAllowed(c, req.Channel, req.Doc)
				}
				decided[identity] = allowed
			}
			if !allowed {
				continue
			}
		}
		c.Send(msg)
		delivered++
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
