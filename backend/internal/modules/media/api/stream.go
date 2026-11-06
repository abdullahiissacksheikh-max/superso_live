package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp"
	"superso.io/core/internal/middleware"
	"superso.io/core/pkg/response"
)

// EventStream serves the dashboard's live Media event feed as Server-Sent
// Events (Admin API only — the SDK uses the Realtime channel media.<sessionId>).
// Scope: one session (/sessions/:sessionId/events) or the whole project
// (/events). A comment keep-alive is sent every 15 s.
func (h *Handlers) EventStream(c *fiber.Ctx) error {
	adminID, idOK := c.Locals("admin_id").(uuid.UUID)
	version, versionOK := c.Locals("admin_session_version").(int64)
	expires, expiryOK := c.Locals("admin_token_expires_at").(time.Time)
	if !idOK || !versionOK || !expiryOK {
		return response.Error(c, 401, "session verification required")
	}
	active := func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		return middleware.DashboardSessionActive(ctx, adminID, version, expires)
	}
	sid := uuid.Nil
	if s := session(c); s != nil {
		sid = s.ID
	}
	ch, cancel := h.svcs.Subscribe(projectID(c), sid)
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")
	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		defer cancel()
		ping := time.NewTicker(15 * time.Second)
		defer ping.Stop()
		if !active() {
			return
		}
		fmt.Fprintf(w, ": connected\n\n")
		if w.Flush() != nil {
			return
		}
		for {
			select {
			case e, ok := <-ch:
				if !ok || !active() {
					return
				}
				b, err := json.Marshal(e)
				if err != nil {
					continue
				}
				fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.Event, b)
			case <-ping.C:
				if !active() {
					return
				}
				fmt.Fprintf(w, ": ping\n\n")
			}
			if w.Flush() != nil {
				return // client went away
			}
		}
	}))
	return nil
}
