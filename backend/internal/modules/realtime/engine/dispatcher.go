package engine

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Dispatcher routes inbound client messages to the appropriate Hub action.
// It runs inside the Hub's single-threaded event loop — no synchronisation needed.
type Dispatcher struct {
	hub *Hub
}

// NewDispatcher creates a Dispatcher bound to hub.
func NewDispatcher(hub *Hub) *Dispatcher {
	return &Dispatcher{hub: hub}
}

// Handle dispatches a single inbound message.
func (d *Dispatcher) Handle(c *Client, msg InboundMessage) {
	// Internal list query — skip (used by ListConnections stub).
	if c == nil {
		return
	}

	switch msg.Type {
	case "ping":
		c.Send(OutboundMessage{Type: "pong", ID: msg.ID})

	case "subscribe":
		d.onSubscribe(c, msg)

	case "unsubscribe":
		d.onUnsubscribe(c, msg)

	case "publish":
		d.onPublish(c, msg)

	case "presence":
		d.onPresence(c, msg)

	default:
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "UNKNOWN_TYPE",
			Message: "unknown message type: " + msg.Type,
			ID:      msg.ID,
		})
	}
}

// ── Handlers ──────────────────────────────────────────────────────────────────

func (d *Dispatcher) onSubscribe(c *Client, msg InboundMessage) {
	channel := strings.TrimSpace(msg.Channel)
	if channel == "" {
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "CHANNEL_REQUIRED",
			Message: "channel is required",
			ID:      msg.ID,
		})
		return
	}

	// Presence channels require an authenticated user.
	if strings.HasPrefix(channel, "presence/") && c.EffectiveUserID(time.Now()) == nil {
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "AUTH_REQUIRED",
			Message: "presence channels require authentication",
			ID:      msg.ID,
		})
		d.hub.Audit(&AuditEvent{
			ProjectID:    c.ProjectID,
			EventType:    "SUBSCRIBED",
			ConnectionID: c.ID,
			Channel:      channel,
			UserID:       c.UserID,
			ActorType:    "sdk_client",
			IPAddress:    c.IPAddress,
			UserAgent:    c.UserAgent,
			Result:       "failure",
			Message:      "presence channel requires authentication",
		})
		return
	}

	// media.<sessionId> channels: check the installed authorizer (F02).
	// Without an authorizer, subscriptions are allowed (fail open).
	if strings.HasPrefix(channel, "media.") {
		sid, err := uuid.Parse(strings.TrimPrefix(channel, "media."))
		if err != nil || sid == uuid.Nil {
			c.Send(OutboundMessage{Type: "error", Code: "CHANNEL_INVALID", Message: "invalid media channel: expected media.<sessionId>", ID: msg.ID})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		allowed := d.hub.mediaChannelAllowed(ctx, c, sid)
		cancel()
		if !allowed {
			c.Send(OutboundMessage{Type: "error", Code: "ACCESS_DENIED", Message: "not a participant in this session", ID: msg.ID})
			d.hub.Audit(&AuditEvent{
				ProjectID:    c.ProjectID,
				EventType:    "SUBSCRIBED",
				ConnectionID: c.ID,
				Channel:      channel,
				UserID:       c.UserID,
				ActorType:    "sdk_client",
				IPAddress:    c.IPAddress,
				UserAgent:    c.UserAgent,
				Result:       "failure",
				Message:      "media channel denied: not a participant",
			})
			return
		}
	}

	// database:* channels follow the collection's read rules, exactly like
	// the database REST API (ARCH-04): a subscription must never expose
	// documents the same caller cannot read.
	if _, _, isDatabase, _ := databaseChannelTarget(channel); isDatabase {
		// A managed collection check must run off-loop for EVERY subscribe, even
		// when a rule allow is cached. These markers are private Go fields and
		// cannot be supplied through client JSON.
		if d.hub.hasDatabaseStateGuard() && !msg.databaseStateChecked {
			if !d.hub.tryAcquireAuthSlot() {
				c.Send(OutboundMessage{Type: "error", Code: "BUSY", Message: "server busy, retry subscribe", ID: msg.ID})
				return
			}
			go func() {
				defer d.hub.releaseAuthSlot()
				msg.databaseStateAllowed = d.hub.databaseReadAllowed(c, channel)
				msg.databaseStateGeneration = d.hub.databaseStateVersion(c.ProjectID)
				msg.databaseStateChecked = true
				select {
				case d.hub.inbound <- clientMsg{client: c, msg: msg}:
				default:
					c.Send(OutboundMessage{Type: "error", Code: "BUSY", Message: "server busy, retry subscribe", ID: msg.ID})
				}
			}()
			return
		}
		if msg.databaseStateChecked && (!msg.databaseStateAllowed || msg.databaseStateGeneration != d.hub.databaseStateVersion(c.ProjectID)) {
			c.Send(OutboundMessage{Type: "error", Code: "ACCESS_DENIED", Message: "collection state changed or access denied", ID: msg.ID})
			return
		}
		// Never evaluate rules on the event loop: on a cache miss, decide in
		// the background and re-enqueue this subscribe; the loop handles it
		// again with the cached decision (and drops it if the client has
		// disconnected meanwhile).
		if _, known := d.hub.cachedDatabaseDecision(c, channel); !known {
			if !d.hub.tryAcquireAuthSlot() {
				c.Send(OutboundMessage{Type: "error", Code: "BUSY", Message: "server busy, retry subscribe", ID: msg.ID})
				return
			}
			go func() {
				defer d.hub.releaseAuthSlot()
				d.hub.databaseReadAllowed(c, channel)
				select {
				case d.hub.inbound <- clientMsg{client: c, msg: msg}:
				default:
					c.Send(OutboundMessage{Type: "error", Code: "BUSY", Message: "server busy, retry subscribe", ID: msg.ID})
				}
			}()
			return
		}
	}
	if _, _, isDatabase, _ := databaseChannelTarget(channel); isDatabase && !d.hub.databaseReadAllowedCached(c, channel) {
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "ACCESS_DENIED",
			Message: "access denied by the collection's security rules",
			ID:      msg.ID,
		})
		d.hub.Audit(&AuditEvent{
			ProjectID:    c.ProjectID,
			EventType:    "SUBSCRIBED",
			ConnectionID: c.ID,
			Channel:      channel,
			UserID:       c.UserID,
			ActorType:    "sdk_client",
			IPAddress:    c.IPAddress,
			UserAgent:    c.UserAgent,
			Result:       "failure",
			Message:      "database channel denied by security rules",
		})
		return
	}

	d.hub.SubscribeClient(c, channel)

	c.Send(OutboundMessage{
		Type:    "subscribed",
		Channel: channel,
		ID:      msg.ID,
		Message: "subscribed to " + channel,
	})

	// Audit successful subscription.
	d.hub.Audit(&AuditEvent{
		ProjectID:    c.ProjectID,
		EventType:    "SUBSCRIBED",
		ConnectionID: c.ID,
		Channel:      channel,
		UserID:       c.UserID,
		ActorType:    "sdk_client",
		IPAddress:    c.IPAddress,
		UserAgent:    c.UserAgent,
		Result:       "success",
	})

	// For presence channels, immediately push the current presence snapshot.
	if strings.HasPrefix(channel, "presence/") {
		entries := d.hub.GetPresence(c.ProjectID, channel)
		if len(entries) > 0 {
			users := make([]map[string]interface{}, 0, len(entries))
			for _, e := range entries {
				users = append(users, map[string]interface{}{
					"user_id":    e.UserID,
					"status":     e.Status,
					"metadata":   e.Metadata,
					"updated_at": e.UpdatedAt,
				})
			}
			c.Send(OutboundMessage{
				Type:    "presence",
				Channel: channel,
				Data:    map[string]interface{}{"users": users},
			})
		}
	}
}

func (d *Dispatcher) onUnsubscribe(c *Client, msg InboundMessage) {
	channel := strings.TrimSpace(msg.Channel)
	if channel == "" {
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "CHANNEL_REQUIRED",
			Message: "channel is required",
			ID:      msg.ID,
		})
		return
	}

	d.hub.UnsubscribeClient(c, channel)
	c.Send(OutboundMessage{Type: "unsubscribed", Channel: channel, ID: msg.ID})

	// Audit unsubscription.
	d.hub.Audit(&AuditEvent{
		ProjectID:    c.ProjectID,
		EventType:    "UNSUBSCRIBED",
		ConnectionID: c.ID,
		Channel:      channel,
		UserID:       c.UserID,
		ActorType:    "sdk_client",
		IPAddress:    c.IPAddress,
		UserAgent:    c.UserAgent,
		Result:       "success",
	})
}

func (d *Dispatcher) onPublish(c *Client, msg InboundMessage) {
	channel := strings.TrimSpace(msg.Channel)
	event := strings.TrimSpace(msg.Event)

	if channel == "" || event == "" {
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "INVALID_PUBLISH",
			Message: "channel and event are required",
			ID:      msg.ID,
		})
		return
	}

	// Database channels are server-only; clients may not publish to them.
	// The database module publishes as "database:<collection>" and
	// "database:<collection>/<docId>" (realtime_service.go's
	// PublishDatabaseEvent) — colon-separated, not slash-prefixed.
	// Media channels ("media.<sessionId>") carry authoritative Media Engine
	// state changes; a client forging e.g. participant_kicked there would
	// mislead every other participant, so they are server-only as well.
	if strings.HasPrefix(channel, "database:") || strings.HasPrefix(channel, "media.") {
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "CHANNEL_READONLY",
			Message: "database:* and media.* channels are server-only",
			ID:      msg.ID,
		})
		d.hub.Audit(&AuditEvent{
			ProjectID:    c.ProjectID,
			EventType:    "ERROR",
			ConnectionID: c.ID,
			Channel:      channel,
			UserID:       c.UserID,
			ActorType:    "sdk_client",
			IPAddress:    c.IPAddress,
			UserAgent:    c.UserAgent,
			Result:       "failure",
			Message:      "attempt to publish to a read-only server channel",
			Metadata: map[string]interface{}{
				"event": event,
				"code":  "CHANNEL_READONLY",
			},
		})
		return
	}

	// Broadcast carries publisher context so deliver() can audit PUBLISHED correctly.
	d.hub.Broadcast(BroadcastRequest{
		ProjectID:       c.ProjectID,
		Channel:         channel,
		Event:           event,
		Data:            msg.Data,
		ExcludeID:       c.ID,
		ActorType:       "sdk_client",
		PublisherUserID: c.UserID,
		PublisherIP:     c.IPAddress,
		PublisherUA:     c.UserAgent,
	})

	// Track per-channel publish metrics for the admin monitor.
	d.hub.TrackPublish(c.ProjectID, channel, c.ID)

	c.Send(OutboundMessage{Type: "published", Channel: channel, ID: msg.ID})
}

func (d *Dispatcher) onPresence(c *Client, msg InboundMessage) {
	if c.UserID == nil {
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "AUTH_REQUIRED",
			Message: "presence requires authentication",
			ID:      msg.ID,
		})
		return
	}

	channel := strings.TrimSpace(msg.Channel)
	if channel == "" {
		channel = "presence/default"
	}

	status := strings.TrimSpace(msg.Status)
	if status == "" {
		status = "online"
	}

	// Validate status value.
	switch status {
	case "online", "away", "busy", "invisible":
		// valid
	default:
		c.Send(OutboundMessage{
			Type:    "error",
			Code:    "INVALID_STATUS",
			Message: "status must be one of: online, away, busy, invisible",
			ID:      msg.ID,
		})
		return
	}

	d.hub.SetPresence(c.ProjectID, channel, *c.UserID, status, nil)

	c.Send(OutboundMessage{
		Type:    "presence_set",
		Channel: channel,
		ID:      msg.ID,
		Data:    map[string]interface{}{"status": status},
	})

	// Audit presence update.
	d.hub.Audit(&AuditEvent{
		ProjectID:    c.ProjectID,
		EventType:    "PRESENCE_JOIN",
		ConnectionID: c.ID,
		Channel:      channel,
		UserID:       c.UserID,
		ActorType:    "sdk_client",
		IPAddress:    c.IPAddress,
		UserAgent:    c.UserAgent,
		Result:       "success",
		Metadata: map[string]interface{}{
			"status": status,
		},
	})
}
