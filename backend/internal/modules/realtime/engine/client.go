// Package engine contains the in-memory WebSocket engine: Client, Hub, and Dispatcher.
// None of the types in this package persist state to the database — all persistence
// is handled by the service and repository layers.
package engine

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/realtime/model"
)

// InboundMessage is a message received from the WebSocket client.
type InboundMessage struct {
	databaseStateChecked    bool
	databaseStateAllowed    bool
	databaseStateGeneration string
	Type                    string          `json:"type"` // subscribe|unsubscribe|publish|presence|ping
	Channel                 string          `json:"channel,omitempty"`
	Event                   string          `json:"event,omitempty"` // for publish
	Data                    json.RawMessage `json:"data,omitempty"`
	Status                  string          `json:"status,omitempty"` // for presence: online|away|busy|invisible
	ID                      string          `json:"id,omitempty"`     // client request ID — echoed in response
}

// OutboundMessage is a message sent to the WebSocket client.
type OutboundMessage struct {
	Type      string      `json:"type"` // event|subscribed|unsubscribed|pong|error|connected|presence|published|presence_set
	Channel   string      `json:"channel,omitempty"`
	Event     string      `json:"event,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	ID        string      `json:"id,omitempty"`      // echoes the client's request ID
	Code      string      `json:"code,omitempty"`    // machine-readable error code
	Message   string      `json:"message,omitempty"` // human-readable
	Timestamp int64       `json:"timestamp"`         // unix milliseconds
}

// Client represents a single active WebSocket connection.
// It is created per connection and discarded when the socket closes.
type Client struct {
	// Identity
	ID        string
	ProjectID uuid.UUID
	UserID    *string // nil for anonymous (API-key-only) connections
	// TokenExpiresAt is the access token's expiry (nil: no token, or a
	// non-expiring token). After it passes, the connection is treated as
	// anonymous for authorization (ARCH-04).
	TokenExpiresAt *time.Time
	IPAddress      string
	UserAgent      string
	ConnectedAt    time.Time
	// Settings is the project's realtime configuration, fetched once before
	// registration (see websocket_handler.go's Handle) so the Hub's
	// single-threaded event loop never needs to block on a DB call just to
	// build the `connected` frame. May be nil if the settings lookup failed
	// — the connected frame then omits `settings` rather than blocking the
	// connection entirely (docs/realtime.md's SDK client tolerates a
	// missing `settings` object; see connection.ts's `if (settings)` guard).
	Settings *model.RealtimeSettings

	// Internal
	conn     *websocket.Conn
	hub      *Hub
	send     chan []byte
	mu       sync.RWMutex
	channels map[string]struct{}
	ctx      context.Context
	cancel   context.CancelFunc

	// sendMu guards sendClosed and the send channel against concurrent close/write.
	// closeSend() and Send() acquire this mutex so that closing the channel and
	// writing to it are mutually exclusive — eliminating the "send on closed channel"
	// panic that occurs when inbound messages are dispatched after unregister.
	sendMu     sync.Mutex
	sendClosed bool
}

// NewClient constructs a Client for the given WebSocket connection.
// Call Run() to start the read/write pumps. Run blocks until the socket closes.
func NewClient(
	conn *websocket.Conn,
	hub *Hub,
	projectID uuid.UUID,
	userID *string,
	ip, ua string,
	settings *model.RealtimeSettings,
) *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		ID:          uuid.NewString(),
		ProjectID:   projectID,
		UserID:      userID,
		IPAddress:   ip,
		UserAgent:   ua,
		ConnectedAt: time.Now().UTC(),
		Settings:    settings,
		conn:        conn,
		hub:         hub,
		send:        make(chan []byte, 256),
		channels:    make(map[string]struct{}),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Run registers the client with the hub, starts the write pump in a goroutine,
// and runs the read pump synchronously. Returns when the socket is closed.
func (c *Client) Run() {
	c.hub.register <- c
	// Fiber recycles its WebSocket wrapper immediately after Handle returns.
	// Both pumps must relinquish the connection first, even on a write error.
	written := make(chan struct{})
	go func() { defer close(written); c.writePump() }()
	defer func() {
		c.CloseConn()
		<-written
		c.hub.unregister <- c
	}()
	c.readPump()
}

// EndSession tells the client its authenticated session is no longer valid
// (ARCH-04: logout, revocation and disabled users end realtime access within
// the revalidation interval). The connection handler closes the socket.
func (c *Client) EndSession(reason string) {
	c.Send(OutboundMessage{Type: "error", Code: "SESSION_ENDED", Message: reason})
}

// CloseConn interrupts both pumps while the handler still owns the socket.
// A hijacked transport may defer physical close until the callback returns.
func (c *Client) CloseConn() {
	if c.cancel != nil {
		c.cancel()
	}
	if c.conn != nil {
		_ = c.conn.UnderlyingConn().SetDeadline(time.Now())
		_ = c.conn.Close()
	}
}

// Send queues a message for delivery. It is safe to call from any goroutine.
// If the client has already been closed or the send buffer is full the message
// is silently dropped — the client is disconnecting and the data is irrelevant.
func (c *Client) Send(msg OutboundMessage) {
	msg.Timestamp = time.Now().UnixMilli()
	raw, err := json.Marshal(msg)
	if err != nil {
		slog.Error("realtime: marshal outbound message", "client", c.ID, "error", err)
		return
	}
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	if c.sendClosed {
		return // channel is closed; discard silently
	}
	select {
	case c.send <- raw:
	default:
		slog.Warn("realtime: send buffer full; dropping message", "client", c.ID)
	}
}

// closeSend marks the client as closed and closes the send channel exactly once.
// It is idempotent and safe to call from any goroutine.
// Holding sendMu ensures no concurrent Send() can write to the channel after it
// is closed, which would panic with "send on closed channel".
func (c *Client) closeSend() {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	if !c.sendClosed {
		c.sendClosed = true
		close(c.send)
	}
}

// Subscribe marks the client as a subscriber of channel.
func (c *Client) Subscribe(channel string) {
	c.mu.Lock()
	c.channels[channel] = struct{}{}
	c.mu.Unlock()
}

// Unsubscribe removes the client's subscription from channel.
func (c *Client) Unsubscribe(channel string) {
	c.mu.Lock()
	delete(c.channels, channel)
	c.mu.Unlock()
}

// IsSubscribed reports whether the client is currently subscribed to channel.
func (c *Client) IsSubscribed(channel string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.channels[channel]
	return ok
}

// Channels returns a snapshot of the client's current channel subscriptions.
func (c *Client) Channels() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]string, 0, len(c.channels))
	for ch := range c.channels {
		out = append(out, ch)
	}
	return out
}

// ── Internal pumps ────────────────────────────────────────────────────────────

const (
	readDeadline  = 120 * time.Second
	writeDeadline = 10 * time.Second
	pingInterval  = 30 * time.Second
	maxMsgSize    = 512 * 1024 // 512 KB
)

// readPump continuously reads messages from the WebSocket and forwards them to
// the hub's inbound channel. It blocks until the connection is closed.
func (c *Client) readPump() {
	c.conn.SetReadLimit(maxMsgSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(readDeadline))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(readDeadline))
	})

	for c.ctx.Err() == nil {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			// Normal close or network error — exit silently.
			break
		}
		// Reset deadline on each message received.
		_ = c.conn.SetReadDeadline(time.Now().Add(readDeadline))

		var msg InboundMessage
		if jsonErr := json.Unmarshal(raw, &msg); jsonErr != nil {
			c.Send(OutboundMessage{
				Type:    "error",
				Code:    "INVALID_MESSAGE",
				Message: "message must be valid JSON",
			})
			continue
		}

		select {
		case c.hub.inbound <- clientMsg{client: c, msg: msg}:
		case <-c.ctx.Done():
			return
		}
	}
}

// writePump drains the send channel and writes to the WebSocket.
// It also sends periodic ping frames to detect dead connections.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		c.CloseConn()
	}()

	for {
		select {
		case raw, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeDeadline))
			if !ok {
				// Hub closed the channel — send a close frame.
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, raw); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeDeadline))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-c.ctx.Done():
			return
		}
	}
}

// EffectiveUserID returns the authenticated user id, or nil when the
// connection is anonymous or its access token has expired (ARCH-04).
func (c *Client) EffectiveUserID(now time.Time) *string {
	if c.UserID == nil {
		return nil
	}
	if c.TokenExpiresAt != nil && !now.Before(*c.TokenExpiresAt) {
		return nil
	}
	return c.UserID
}

// Check membership again after authorization I/O. The short read lock orders
// the nonblocking enqueue against Unsubscribe without holding any hub lock.
func (c *Client) sendCurrentMedia(ctx context.Context, msg OutboundMessage, identity *string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if _, ok := c.channels[msg.Channel]; !ok || ctx.Err() != nil {
		return false
	}
	if identity != nil {
		current := c.EffectiveUserID(time.Now())
		if current == nil || *current != *identity {
			return false
		}
	}
	c.Send(msg)
	return true
}
