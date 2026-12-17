package api

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/service"
)

const localPlan = "media.plan"

// SignalUpgrade validates a signaling connection BEFORE the WebSocket
// upgrade (contract §6): API key project, session tenancy, participant
// identity (participant_token, or end-user ?token= / implicit guest join),
// kicked/banned/ended/waiting refusals, breakout routing, capacity and the
// publish policy. Refusals are plain HTTP errors with MEDIA_* codes.
func (h *Handlers) SignalUpgrade(c *fiber.Ctx) error {
	if !websocket.IsWebSocketUpgrade(c) {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "WebSocket upgrade required"))
	}
	pid := extMiddleware.GetProjectID(c)
	if pid == uuid.Nil {
		return fail(c, mediaerr.New(mediaerr.CodeUnauthorized, "API key required"))
	}
	sid, err := uuid.Parse(c.Query("session_id"))
	if err != nil {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "session_id must be a UUID"))
	}
	var breakout uuid.UUID
	if b := c.Query("breakout_room_id"); b != "" {
		if breakout, err = uuid.Parse(b); err != nil {
			return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "breakout_room_id must be a UUID"))
		}
	}
	var uid *uuid.UUID
	tok := c.Query("token")
	if tok == "" {
		tok = bearer(c)
	}
	if tok != "" {
		if uid, err = verifyEndUser(h.secret, pid, tok); err != nil {
			return fail(c, err)
		}
	}
	if h.svcs.RoutesOwners() || c.Get(ownerEpochHeader) != "" {
		sess, e := h.svcs.SessionInProject(c.UserContext(), pid, sid)
		if e != nil {
			return fail(c, e)
		}
		if handled, e := routeOwner(c, h.svcs, sess, true); handled {
			return e
		}
	}
	role := c.Query("role", engine.RoleSubscriber)
	plan, err := h.svcs.PrepareConnection(c.UserContext(), service.ConnectInput{
		ProjectID: pid, SessionID: sid, Role: role, BreakoutID: breakout,
		ParticipantToken: c.Query("participant_token"), UserID: uid, DisplayName: c.Query("display_name"),
		Client: clientOf(c, c.Query("platform"), c.Query("sdk_version"), c.Query("app_version"), c.Query("network_type")),
	})
	if err != nil {
		// A refused handshake is invisible to the client beyond "failed"
		// (browsers cannot read an upgrade response body), so operators must
		// be able to see why from the server log.
		slog.Info("media: signaling refused", "code", mediaerr.CodeOf(err), "reason", mediaerr.PublicMessage(err),
			"project_id", pid, "session_id", sid, "role", role, "has_participant_token", c.Query("participant_token") != "", "has_user", uid != nil)
		return fail(c, err)
	}
	c.Locals(localPlan, plan)
	c.Locals("media.role", role)
	return c.Next()
}

// SignalHandle drives an upgraded signaling connection.
func (h *Handlers) SignalHandle(conn *websocket.Conn) {
	plan, _ := conn.Locals(localPlan).(*service.ConnectPlan)
	role, _ := conn.Locals("media.role").(string)
	if plan == nil {
		_ = conn.Close()
		return
	}
	if err := h.svcs.ConnectionOpened(context.Background(), plan, role); err != nil {
		code := string(mediaerr.CodeOf(err))
		_ = conn.WriteJSON(map[string]string{"type": "disconnect", "code": code, "reason": mediaerr.PublicMessage(err)})
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(4000, code))
		_ = conn.Close()
		return
	}
	var lastPing time.Time
	sess := &engine.Session{
		Epoch: plan.Epoch,
		OnPing: func() {
			if time.Since(lastPing) < 10*time.Second {
				return
			}
			lastPing = time.Now()
			h.svcs.ObserveTransport(plan)
		},
		WS: conn, SFU: h.svcs.SFU(), Room: plan.Room, ProjectID: plan.Session.ProjectID,
		ParticipantID: plan.Participant.ID, ParticipantToken: plan.Token, Role: role,
		ICE: plan.ICE, Constraints: plan.Constraints, IdleTimeout: plan.IdleTimeout,
		OnDisconnect: func(_ uuid.UUID, code string) {
			h.svcs.ConnectionClosed(plan.Session.ID, plan.Participant.ID, role, code, plan.Epoch)
		},
	}
	slog.Info("media: signaling connected", "session_id", plan.Session.ID, "participant_id", plan.Participant.ID,
		"role", role, "room", plan.Room.String())
	sess.Run()
}
