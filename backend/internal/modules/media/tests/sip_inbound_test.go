package tests

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/pion/rtp"
	keys "superso.io/core/internal/modules/apikey/repository"
	"superso.io/core/internal/modules/media/api"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/service"
)

func inboundNode(t *testing.T, base *env) (*env, func()) {
	t.Helper()
	svc, err := service.NewMediaServices(base.db, testJWTSecret, engine.NetworkConfig{LoopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err = svc.ConfigureNode(ctx); err != nil {
		cancel()
		ln.Close()
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); svc.RunNode(ctx) }()
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	api.RegisterSDKRoutes(app, svc, keys.NewAPIKeyRepository(base.db), testJWTSecret)
	go func() { _ = app.Listener(ln) }()
	return &env{db: base.db, svcs: svc, base: "http://" + ln.Addr().String(), client: base.client, app: app}, func() {
		svc.BeginShutdown()
		cancel()
		<-done
		svc.StopNode(context.Background())
		_ = app.ShutdownWithTimeout(2 * time.Second)
	}
}

func TestLocalSIPInbound(t *testing.T) {
	base := getEnv(t)
	a := newTenant(t, base)
	host := newUser(t, base, a, "Host")
	s := createLiveSession(t, base, a, host, nil)
	listen := func() *net.UDPConn {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	ctrl, media, tmp := listen(), listen(), listen()
	target := tmp.LocalAddr().(*net.UDPAddr)
	tmp.Close()
	pubkey, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEDIA_SIP_INBOUND_PORT", fmt.Sprint(target.Port))
	t.Setenv("MEDIA_SIP_TEST_PORT", fmt.Sprint(ctrl.LocalAddr().(*net.UDPAddr).Port))
	t.Setenv("MEDIA_SIP_CARRIER_PROJECTS", a.ProjectID.String())
	t.Setenv("MEDIA_SIP_INBOUND_PROJECT", a.ProjectID.String())
	t.Setenv("MEDIA_SIP_INBOUND_SESSION", s.ID.String())
	t.Setenv("MEDIA_SIP_INBOUND_PUBLIC_KEY", base64.RawURLEncoding.EncodeToString(pubkey))
	e, stop := inboundNode(t, base)
	defer func() { stop() }()
	h := mustJoin(t, e, a, s.ID, host, nil)
	sub := dialSignal(t, e, a, s.ID, "subscriber", h.Token)
	defer sub.close()
	grant := func(state string, scope []string) {
		response := do(t, e, req{Method: "PUT", Path: sdk("/sessions/%s/consent", s.ID), APIKey: a.WriteKey, Bearer: host.Token, PToken: h.Token, Body: map[string]any{"consent_state": state, "scope": scope}})
		expect(t, response, 200, "")
	}
	id := uuid.NewString()
	caller := "<sip:+12125550123@" + ctrl.LocalAddr().String() + ">;tag=" + id
	uri := "sip:room@" + target.String()
	invite := func(project uuid.UUID, ts int64, ip string) string {
		body := fmt.Sprintf("v=0\r\nc=IN IP4 %s\r\nm=audio %d RTP/AVP 111\r\na=rtpmap:111 opus/48000/2\r\na=sendrecv\r\n", ip, media.LocalAddr().(*net.UDPAddr).Port)
		header := fmt.Sprintf("INVITE %s SIP/2.0\r\nVia: SIP/2.0/UDP %s;branch=z9hG4bK%s\r\nFrom: %s\r\nTo: <%s>\r\nCall-ID: %s\r\nCSeq: 1 INVITE\r\nX-Superso-Time: %d\r\nContent-Type: application/sdp\r\nContent-Length: %d", uri, ctrl.LocalAddr(), id, caller, uri, id, ts, len(body))
		signed := "superso-sip-v1\n" + project.String() + "\n" + s.ID.String() + "\n" + header + "\r\n\r\n" + body
		signature := base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, []byte(signed)))
		return header + "\r\nX-Superso-Signature: " + signature + "\r\n\r\n" + body
	}
	send := func(datagram string) {
		if _, err := ctrl.WriteToUDP([]byte(datagram), target); err != nil {
			t.Fatal(err)
		}
	}
	read := func(prefix string) string {
		var buf [4096]byte
		wait := 3 * time.Second
		if prefix == "" {
			wait = 260 * time.Millisecond
		}
		ctrl.SetReadDeadline(time.Now().Add(wait))
		n, _, err := ctrl.ReadFromUDP(buf[:])
		if prefix == "" {
			if e, ok := err.(net.Error); !ok || !e.Timeout() {
				t.Fatal("unexpected response to denied INVITE", err)
			}
			return ""
		}
		if err != nil || !strings.HasPrefix(string(buf[:n]), prefix) {
			t.Fatal("missing SIP response", prefix, err)
		}
		return string(buf[:n])
	}
	count := func(want int) {
		var n int
		if err := base.db.QueryRow("SELECT count(*) FROM live_sip_legs WHERE session_id=$1", s.ID).Scan(&n); err != nil || n != want {
			t.Fatal("unexpected admitted legs", n, err)
		}
	}
	const local = "127.0.0.1"
	now := time.Now().Unix()
	good := invite(a.ProjectID, now, local)
	send(good)
	read("")
	expect(t, do(t, e, req{Method: "PUT", Path: sdk("/sessions/%s/consent", s.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"consent_state": "granted", "scope": []string{"sip_inbound"}}}), 403, "")
	grant("granted", []string{"sip_inbound"})
	now = time.Now().Unix()
	good = invite(a.ProjectID, now, local)
	for _, invalid := range []string{invite(uuid.New(), now, local), invite(a.ProjectID, now-45, local), invite(a.ProjectID, now, "192.0.2.1"), strings.Replace(good, "X-Superso-Signature: ", "X-Superso-Signature: x", 1)} {
		send(invalid)
		read("")
	}
	mustExec(t, e, "UPDATE live_sessions SET room_locked=true WHERE id=$1", s.ID)
	send(good)
	read("")
	mustExec(t, e, "UPDATE live_sessions SET room_locked=false WHERE id=$1", s.ID)
	mustExec(t, e, "INSERT INTO media_e2ee_keys (session_id,participant_id,epoch,public_key,algorithm) VALUES ($1,$2,1,'eHl6','x25519')", s.ID, h.Participant.ID)
	send(good)
	read("")
	if err := e.svcs.ActiveRepository().DeleteE2EEKeys(context.Background(), s.ID); err != nil {
		t.Fatal(err)
	}
	count(0)
	good = invite(a.ProjectID, time.Now().Unix(), local)
	send(good)
	read("SIP/2.0 180 ")
	response := read("SIP/2.0 200 ")
	field := func(msg, k string) string {
		_, tail, _ := strings.Cut(msg, "\r\n"+k+": ")
		v, _, _ := strings.Cut(tail, "\r\n")
		return v
	}
	_, port, _ := strings.Cut(response, "m=audio ")
	if port == "" {
		t.Fatal("missing SDP")
	}
	n, err := strconv.Atoi(strings.Fields(port)[0])
	if err != nil {
		t.Fatal(err)
	}
	send(fmt.Sprintf("ACK %s SIP/2.0\r\nVia: SIP/2.0/UDP %s;branch=z9hG4bKack\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 1 ACK\r\nContent-Length: 0\r\n\r\n", uri, ctrl.LocalAddr(), caller, field(response, "To"), id))
	state := func(want string) bool {
		var value string
		return e.db.QueryRow("SELECT state FROM live_sip_legs WHERE session_id=$1 AND carrier_ref=$2 AND direction='inbound'", s.ID, id).Scan(&value) == nil && value == want
	}
	waitFor(t, 3*time.Second, "connected inbound call", func() bool { return state("connected") })
	if _, err := e.svcs.AnnounceE2EEKey(context.Background(), a.ProjectID, s.ID, h.Participant.ID, 2, "eHl6", "x25519"); !mediaerr.Is(err, mediaerr.CodeConflict) {
		t.Fatal("active inbound call did not fence encryption", err)
	}
	var seq uint16
	waitFor(t, 5*time.Second, "inbound RTP reached subscriber", func() bool {
		seq++
		p := rtp.Packet{Header: rtp.Header{Version: 2, SSRC: 6500, PayloadType: 111, SequenceNumber: seq, Timestamp: uint32(seq) * 960}, Payload: []byte{0xf8, 0xff, 0xfe}}
		buf, _ := p.Marshal()
		if _, err := media.WriteToUDP(buf, &net.UDPAddr{IP: target.IP, Port: n}); err != nil {
			t.Fatal(err)
		}
		ids := sub.trackIDs()
		return len(ids) == 1 && sub.count(ids[0]) > 5
	})
	grant("withdrawn", []string{"sip_inbound"})
	bye := read("BYE ")
	send(fmt.Sprintf("SIP/2.0 200 OK\r\nVia: %s\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 2 BYE\r\nContent-Length: 0\r\n\r\n", field(bye, "Via"), field(bye, "From"), field(bye, "To"), id))
	waitFor(t, 3*time.Second, "confirmed inbound termination", func() bool { return state("ended") })
	grant("granted", []string{"sip_inbound"})
	send(invite(a.ProjectID, time.Now().Unix(), local))
	read("")
	count(1)
	id = uuid.NewString()
	caller = "<sip:+12125550123@" + ctrl.LocalAddr().String() + ">;tag=" + id
	send(invite(a.ProjectID, time.Now().Unix(), local))
	read("SIP/2.0 180 ")
	send(fmt.Sprintf("CANCEL %s SIP/2.0\r\nVia: SIP/2.0/UDP %s;branch=z9hG4bK%s\r\nFrom: %s\r\nTo: <%s>\r\nCall-ID: %s\r\nCSeq: 1 CANCEL\r\nContent-Length: 0\r\n\r\n", uri, ctrl.LocalAddr(), id, caller, uri, id))
	read("SIP/2.0 200 ")
	read("SIP/2.0 487 ")
	waitFor(t, 3*time.Second, "cancelled inbound leg", func() bool { return state("ended") })
	count(2)
	stop()
	e, stop = inboundNode(t, base)
	id = uuid.NewString()
	caller = "<sip:+12125550123@" + ctrl.LocalAddr().String() + ">;tag=" + id
	send(invite(a.ProjectID, time.Now().Unix(), local))
	read("")
	count(2)
}
