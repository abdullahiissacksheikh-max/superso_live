package tests

import (
	"context"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"net"
	"net/http"
	"strings"
	keys "superso.io/core/internal/modules/apikey/repository"
	"superso.io/core/internal/modules/media/api"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/service"
	"sync/atomic"
	"testing"
	"time"
)

type routedPair struct {
	entry        string
	http, signal atomic.Int32
}

// A unique region and new session prevent the registry from reusing a test's
// global embedded placement. Both APIs use real key and project middleware.
func regionalPair(t *testing.T, e *env, id uuid.UUID) *routedPair {
	t.Helper()
	region := "region-" + uuid.NewString()
	ctx := context.Background()
	if _, err := e.db.ExecContext(ctx, "UPDATE live_sessions SET preferred_region=$1 WHERE id=$2", region, id); err != nil {
		t.Fatal(err)
	}
	bind := func() net.Listener {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		return l
	}
	a, b := bind(), bind()
	r := &routedPair{entry: "http://" + b.Addr().String()}
	t.Setenv("MEDIA_NODE_CAPACITY", "2")
	t.Setenv("MEDIA_NODE_REGION", region)
	secure := t.Name() != "TestRegionalCommandAffinity"
	configure := func(string) {}
	routes := "primary=" + a.Addr().String() + ",other=" + b.Addr().String()
	if secure {
		privateA, privateB := bind(), bind()
		routes = "primary=" + privateA.Addr().String() + ",other=" + privateB.Addr().String()
		privateA.Close()
		privateB.Close()
		configure = meshFixture(t)
	}
	t.Setenv("MEDIA_NODE_ROUTES", routes)
	start := func(name string, l net.Listener) *service.MediaServices {
		configure(name)
		t.Setenv("MEDIA_NODE_ID", name)
		s, err := service.NewMediaServices(e.db, testJWTSecret, engine.NetworkConfig{LoopbackOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.ConfigureNode(ctx); err != nil {
			t.Fatal(err)
		}
		nodeCtx, cancel := context.WithCancel(ctx)
		exited := make(chan struct{})
		go func() { defer close(exited); s.RunNode(nodeCtx) }()
		app := fiber.New(fiber.Config{DisableStartupMessage: true})
		if name == "primary" {
			app.Use(func(c *fiber.Ctx) error {
				if c.Get("X-Superso-Owner-Epoch") != "" {
					if c.Path() == "/v1/media/signal" {
						r.signal.Add(1)
					} else {
						r.http.Add(1)
					}
				}
				return c.Next()
			})
		}
		api.RegisterSDKRoutes(app, s, keys.NewAPIKeyRepository(e.db), testJWTSecret)
		mesh, err := api.PrepareOwnerListener(app, s)
		if err != nil {
			t.Fatal(err)
		}
		ready := make(chan struct{})
		app.Hooks().OnListen(func(fiber.ListenData) error { close(ready); return nil })
		go func() { _ = app.Listener(l) }()
		select {
		case <-ready:
		case <-time.After(5 * time.Second):
			t.Fatal("listener timeout")
		}
		t.Cleanup(func() {
			s.BeginShutdown()
			drain, stop := context.WithTimeout(ctx, 3*time.Second)
			defer stop()
			if e := mesh.Shutdown(drain); e != nil {
				t.Error(e)
			}
			cancel()
			<-exited
			s.StopNode(ctx)
			_ = app.ShutdownWithTimeout(2 * time.Second)
		})
		return s
	}
	first := start("primary", a)
	if _, err := first.EnsurePlacement(ctx, id); err != nil {
		t.Fatal(err)
	}
	start("other", b)
	return r
}

func TestRegionalCommandAffinity(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	h := newUser(t, e, a, "host")
	s := createLiveSession(t, e, a, h, nil)
	pair := regionalPair(t, e, s.ID)
	get := func(key, marker string) int {
		req, err := http.NewRequest(http.MethodGet, pair.entry+"/v1/media/sessions/"+s.ID.String(), nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("x-api-key", key)
		if marker != "" {
			req.Header.Set("X-Superso-Owner-Epoch", marker)
		}
		res, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	if status := get(a.ReadKey, ""); status != 200 || pair.http.Load() != 1 {
		t.Fatalf("forwarding %d count %d", status, pair.http.Load())
	}
	if status := get(a.ReadKey, "999"); status != 503 || pair.http.Load() != 1 {
		t.Fatal("attempted a second handoff", status)
	}
	if status := get(newTenant(t, e).ReadKey, ""); status != 404 || pair.http.Load() != 1 {
		t.Fatal("foreign project routed", status)
	}
}

func TestRegionalCallbackAffinity(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	h := newUser(t, e, a, "host")
	s := createLiveSession(t, e, a, h, nil)
	pair := regionalPair(t, e, s.ID)
	ctx := context.Background()
	key := uuid.NewString()
	t.Setenv("MEDIA_SIP_WEBHOOK_SECRET", key)
	t.Setenv("MEDIA_RTMP_WEBHOOK_SECRET", key)
	t.Setenv("MEDIA_RTMP_PULL_PORT", "")
	post := func(route, header, auth, body string) int {
		req, err := http.NewRequest(http.MethodPost, pair.entry+"/internal/"+route+"/webhook", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set(header, auth)
		req.Header.Set("Content-Type", "application/json")
		res, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	leg, err := e.svcs.ActiveRepository().CreateSipLeg(ctx, &model.LiveSipLeg{ProjectID: a.ProjectID, SessionID: s.ID, Direction: model.SipDirectionOutbound, PhoneNumber: "+12025550134", State: model.SipLegStateDialing})
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"leg_id":%q,"event":"ringing"}`, leg.ID.String())
	if status := post("sip", "X-Sip-Secret", "", body); status != 401 || pair.http.Load() != 0 {
		t.Fatal("unauthenticated callback routed", status)
	}
	if status := post("sip", "X-Sip-Secret", key, body); status != 200 || pair.http.Load() != 1 {
		t.Fatal("SIP callback not routed", status)
	}
	updated, err := e.svcs.ActiveRepository().GetSipLeg(ctx, leg.ID)
	if err != nil || updated.State != model.SipLegStateRinging {
		t.Fatal("SIP state not persisted")
	}
	src, plain, err := e.svcs.CreateRtmpSource(ctx, s.ID, a.ProjectID, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	body = fmt.Sprintf(`{"plain_key":%q,"event":"publish"}`, plain)
	if status := post("rtmp", "X-Rtmp-Secret", key, body); status != 200 || pair.http.Load() != 2 {
		t.Fatal("RTMP callback not routed", status)
	}
	r, err := e.svcs.ActiveRepository().GetRtmpSource(ctx, src.ID)
	if err != nil || r.State != model.RtmpStateLive {
		t.Fatal("RTMP state not persisted")
	}
}
