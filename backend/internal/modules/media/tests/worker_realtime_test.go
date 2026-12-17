package tests

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fasthttp/websocket"
	"github.com/gofiber/fiber/v2"
	keys "superso.io/core/internal/modules/apikey/repository"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/service"
	rt "superso.io/core/internal/modules/realtime/engine"
	routes "superso.io/core/internal/modules/realtime/sdk/routes"
	realtime "superso.io/core/internal/modules/realtime/service"
)

// Start a fresh Media publisher and the production Realtime transport only
// after the compiled worker committed all job states. Keep a removed member's
// socket open to distinguish subscription authorization from delivery checks.
func workerSubscribers(t *testing.T, e *env, a *tenant, s sessionDTO, host *endUser) (*service.MediaServices, func(map[string]bool)) {
	t.Helper()
	restarted, err := service.NewMediaServices(e.db, testJWTSecret, engine.NetworkConfig{LoopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	svc := realtime.NewRealtimeServices(e.db)
	svc.Hub().SetMediaChannelAuthorizer(restarted.MediaChannelAllowed)
	restarted.SetHub(svc.Hub())
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	routes.RegisterSDKRealtimeRoutes(app, svc, keys.NewAPIKeyRepository(e.db), testJWTSecret)
	go func() { _ = app.Listener(ln) }()
	t.Cleanup(func() { _ = app.ShutdownWithTimeout(2 * time.Second) })
	channel := service.Channel(s.ID)
	read := func(c *websocket.Conn) rt.OutboundMessage {
		var msg rt.OutboundMessage
		c.SetReadDeadline(time.Now().Add(4 * time.Second))
		if err := c.ReadJSON(&msg); err != nil {
			t.Fatal("realtime receipt", err)
		}
		return msg
	}
	connect := func(tenant *tenant, user *endUser, allowed bool) *websocket.Conn {
		header := http.Header{}
		header.Set("X-Api-Key", tenant.ReadKey)
		if user != nil {
			header.Set("Authorization", "Bearer "+user.Token)
		}
		c, res, err := websocket.DefaultDialer.Dial("ws://"+ln.Addr().String()+"/v1/realtime", header)
		if err != nil {
			code := 0
			if res != nil {
				code = res.StatusCode
				res.Body.Close()
			}
			t.Fatal("realtime upgrade", code)
		}
		t.Cleanup(func() { c.Close() })
		if msg := read(c); msg.Type != "connected" {
			t.Fatal("missing connection acknowledgement", msg.Type)
		}
		if err := c.WriteJSON(map[string]string{"type": "subscribe", "channel": channel, "id": "scope"}); err != nil {
			t.Fatal(err)
		}
		msg := read(c)
		if allowed {
			if msg.Type != "subscribed" || msg.Channel != channel {
				t.Fatal("private member rejected", msg.Code)
			}
		} else if msg.Type != "error" || msg.Code != "ACCESS_DENIED" {
			t.Fatal("unauthorized media subscription", msg.Type, msg.Code)
		}
		return c
	}
	invite, err := restarted.SessionInProject(context.Background(), a.ProjectID, s.ID)
	if err != nil || invite.JoinToken == nil {
		t.Fatal("missing invitation", err)
	}
	member := newUser(t, e, a, "Temporary")
	admitted := mustJoin(t, e, a, s.ID, member, map[string]any{"join_token": *invite.JoinToken})
	foreign := newTenant(t, e)
	owner := connect(a, host, true)
	excluded := []*websocket.Conn{connect(a, member, true), connect(a, newUser(t, e, a, "Nonmember"), false), connect(foreign, newUser(t, e, foreign, "Foreign"), false), connect(a, nil, false)}
	expect(t, moderate(t, e, a, s.ID, admitted.Participant.ID, host, "kick", nil), 200, "")
	return restarted, func(expected map[string]bool) {
		// The bus receives each event only after the Hub delivery attempt.
		// A pong is an ordered barrier on the same socket's output queue.
		for _, c := range append(excluded, owner) {
			if err := c.WriteJSON(map[string]string{"type": "ping", "id": "barrier"}); err != nil {
				t.Fatal(err)
			}
			var previous int64
			for {
				msg := read(c)
				if msg.Type == "pong" && msg.ID == "barrier" {
					break
				}
				if c != owner || msg.Type != "event" || msg.Channel != channel {
					t.Fatal("unexpected private worker notification", msg.Type)
				}
				data, ok := msg.Data.(map[string]any)
				if !ok || data["session_id"] != s.ID.String() || data["result_ref"] != nil || data["error_message"] != nil || data["source_ref"] != nil {
					t.Fatal("worker projection mismatch")
				}
				id, _ := data["event_id"].(string)
				seq, err := strconv.ParseInt(strings.TrimPrefix(id, "worker:"), 10, 64)
				if !expected[id] || err != nil || seq <= previous {
					t.Fatal("worker event duplicated, unexpected or reordered")
				}
				previous = seq
				delete(expected, id)
			}
		}
		if len(expected) != 0 {
			t.Fatal("missing worker events on real subscriber", len(expected))
		}
	}
}
