package service

// One private gateway and at most one inbound call at a time. No proxy,
// address discovery, forwarded destination or paid number is supported.
import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

const inboundNumber = "+12125550123"

type inboundSIP struct {
	project, session uuid.UUID
	key              ed25519.PublicKey
	sock             *net.UDPConn
	mu               sync.Mutex
	host, user       uuid.UUID
	active           *mediaBridge
	revision         time.Time
}

func RequestsInbound(scope json.RawMessage) bool {
	var names []string
	return json.Unmarshal(scope, &names) == nil && slices.Contains(names, "sip_inbound")
}

// A grant is local to the current API lifetime. Do not silently reopen an
// inbound line from a persisted pre-crash permission.
func (g *inboundSIP) consent(host uuid.UUID, user *uuid.UUID, granted bool, revision time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !granted && host != g.host {
		return
	}
	if g.active != nil {
		g.active.stop()
	}
	g.revision = revision
	g.host, g.user = uuid.Nil, uuid.Nil
	if granted && user != nil {
		g.host, g.user = host, *user
	}
}

func (s *MediaServices) configureInbound() error {
	port := os.Getenv("MEDIA_SIP_INBOUND_PORT")
	if port == "" {
		return nil
	}
	bad := errors.New("invalid private SIP gateway configuration")
	local, err := strconv.ParseUint(port, 10, 16)
	remote, re := localGateway()
	if err != nil || local < 1024 || re != nil || int(local) == remote.Port {
		return bad
	}
	g := new(inboundSIP)
	g.project, err = uuid.Parse(os.Getenv("MEDIA_SIP_INBOUND_PROJECT"))
	if err != nil || g.project == uuid.Nil || !carrierEnabled(g.project) {
		return bad
	}
	g.session, err = uuid.Parse(os.Getenv("MEDIA_SIP_INBOUND_SESSION"))
	if err != nil || g.session == uuid.Nil {
		return bad
	}
	key, err := base64.RawURLEncoding.DecodeString(os.Getenv("MEDIA_SIP_INBOUND_PUBLIC_KEY"))
	if err != nil || len(key) != ed25519.PublicKeySize {
		return bad
	}
	g.key = key
	g.sock, err = net.DialUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: int(local)}, remote)
	if err != nil {
		return bad
	}
	s.inbound = g
	return nil
}

type localInvite struct {
	issued            int64
	id, via, from, to string
	peer              *net.UDPAddr
}

// Canonical loopback profile. Authenticate every byte before trusting SDP,
// including the destination, gateway source, timestamp and transaction ID.
func (g *inboundSIP) verify(raw string) (*localInvite, error) {
	bad := errors.New("invalid inbound SIP request")
	head, body, ok := strings.Cut(raw, "\r\n\r\n")
	lines := strings.Split(head, "\r\n")
	if !ok || len(lines) != 10 {
		return nil, bad
	}
	id := strings.TrimPrefix(lines[4], "Call-ID: ")
	parsed, err := uuid.Parse(id)
	if err != nil || parsed == uuid.Nil || parsed.String() != id {
		return nil, bad
	}
	ts, err := strconv.ParseInt(strings.TrimPrefix(lines[6], "X-Superso-Time: "), 10, 64)
	now := time.Now().Unix()
	if err != nil || ts < now-15 || ts > now+15 {
		return nil, bad
	}
	remote, local := g.sock.RemoteAddr().String(), g.sock.LocalAddr().String()
	inv := &localInvite{issued: ts, id: id, via: "SIP/2.0/UDP " + remote + ";branch=z9hG4bK" + id, from: "<sip:" + inboundNumber + "@" + remote + ">;tag=" + id, to: "<sip:room@" + local + ">"}
	expected := fmt.Sprintf("INVITE sip:room@%s SIP/2.0\r\nVia: %s\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 1 INVITE\r\nX-Superso-Time: %d\r\nContent-Type: application/sdp\r\nContent-Length: %d", local, inv.via, inv.from, inv.to, id, ts, len(body))
	if strings.Join(lines[:9], "\r\n") != expected {
		return nil, bad
	}
	encoded, ok := strings.CutPrefix(lines[9], "X-Superso-Signature: ")
	sig, err := base64.RawURLEncoding.DecodeString(encoded)
	signed := "superso-sip-v1\n" + g.project.String() + "\n" + g.session.String() + "\n" + expected + "\r\n\r\n" + body
	if !ok || err != nil || !ed25519.Verify(g.key, []byte(signed), sig) {
		return nil, bad
	}
	inv.peer, err = parseOpusAnswer(body)
	if err != nil || inv.peer.Port == g.sock.LocalAddr().(*net.UDPAddr).Port || inv.peer.Port == g.sock.RemoteAddr().(*net.UDPAddr).Port {
		return nil, bad
	}
	return inv, nil
}

func (s *MediaServices) serveInbound(ctx context.Context) {
	g := s.inbound
	defer g.sock.Close()
	var buf [8193]byte
	for ctx.Err() == nil {
		if g.sock.SetReadDeadline(time.Now().Add(200*time.Millisecond)) != nil {
			return
		}
		n, err := g.sock.Read(buf[:])
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil || n > 8192 {
			continue
		}
		inv, err := g.verify(string(buf[:n]))
		if err != nil {
			continue
		}
		s.acceptInbound(ctx, g, inv)
	}
}

func (s *MediaServices) acceptInbound(ctx context.Context, g *inboundSIP, inv *localInvite) {
	g.mu.Lock()
	host, user, revision := g.host, g.user, g.revision
	g.mu.Unlock()
	if host == uuid.Nil || inv.issued < revision.Unix() {
		return
	}
	permitted := func(check context.Context) bool {
		if s.stopping.Load() || !carrierEnabled(g.project) || !s.store.PushHostAllowed(check, g.project, g.session, host, user) || !s.sfu.ForwardingAllowed(g.session) {
			return false
		}
		c, err := s.store.GetConsent(check, g.session, &host)
		if err != nil || c.ProjectID != g.project || c.ConsentState != model.ConsentGranted || !revision.Equal(c.UpdatedAt) || !RequestsInbound(c.Scope) {
			return false
		}
		p, err := s.ParticipantInSession(check, g.session, host)
		return err == nil && !p.JoinedAt.After(revision)
	}
	check, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if _, err := s.localEpoch(check, g.session); err != nil || !permitted(check) {
		return
	}
	leg, err := s.store.ReserveInbound(check, g.project, g.session, inboundNumber, inv.id)
	if err != nil {
		return
	}
	b, err := s.reserveBridge(leg.ID, g.session)
	if err != nil {
		_ = s.HandleSipWebhook(bg(), leg.ID, "failed", inv.id)
		return
	}
	defer s.finishBridge(leg.ID, b)
	stop := context.AfterFunc(ctx, b.stop)
	defer stop()
	g.mu.Lock()
	if host != g.host || user != g.user || !revision.Equal(g.revision) {
		b.stop()
	}
	g.active = b
	g.mu.Unlock()
	defer func() { g.mu.Lock(); g.active = nil; g.mu.Unlock() }()
	checked := make(chan struct{})
	defer func() { b.stop(); <-checked }()
	go func() {
		defer close(checked)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-b.ctx.Done():
				return
			case <-tick.C:
				check, done := context.WithTimeout(b.ctx, time.Second)
				ok := permitted(check)
				done()
				if !ok {
					b.stop()
					return
				}
			}
		}
	}()
	b.err = s.publishBridge(b, g.project, g.session, "SIP guest", false, func(t bridgeTracks) error {
		if !permitted(b.ctx) {
			return errors.New("inbound consent unavailable")
		}
		return s.answerInbound(g, inv, b, leg, t)
	})
	event := "ended"
	if b.err != nil {
		event = "failed"
	}
	if err := s.HandleSipWebhook(bg(), leg.ID, event, inv.id); err != nil {
		b.err = err
	}
}

func (s *MediaServices) answerInbound(g *inboundSIP, inv *localInvite, b *mediaBridge, leg *model.LiveSipLeg, t bridgeTracks) error {
	audio, err := loopbackSocket()
	if err != nil {
		return err
	}
	defer audio.Close()
	d := localDialog{via: inv.via, sock: g.sock, id: inv.id, from: inv.to + ";tag=" + uuid.NewString(), to: inv.from, target: "sip:" + inboundNumber + "@" + g.sock.RemoteAddr().String()}
	// Ring only after admission. The direct gateway may cancel its
	// matching transaction before the final INVITE answer.
	reply := func(status, method string) error {
		_, err := fmt.Fprintf(g.sock, "SIP/2.0 %s\r\nVia: %s\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 1 %s\r\nContent-Length: 0\r\n\r\n", status, inv.via, inv.from, d.from, inv.id, method)
		return err
	}
	if err := reply("180 Ringing", "INVITE"); err != nil {
		return err
	}
	line, _, _, early := d.read(b.ctx, time.Now().Add(300*time.Millisecond))
	if early == nil && strings.HasPrefix(line, "CANCEL ") {
		if err := reply("200 OK", "CANCEL"); err != nil {
			return err
		}
		return reply("487 Request Terminated", "INVITE")
	}
	if early != nil && !errors.Is(early, context.DeadlineExceeded) {
		if err := reply("487 Request Terminated", "INVITE"); err != nil {
			return err
		}
		if errors.Is(early, context.Canceled) {
			return nil
		}
		return early
	}
	answer := fmt.Sprintf("v=0\r\no=- 1 1 IN IP4 127.0.0.1\r\ns=Superso\r\nc=IN IP4 127.0.0.1\r\nt=0 0\r\nm=audio %d RTP/AVP 111\r\na=rtpmap:111 opus/48000/2\r\na=sendrecv\r\n", audio.LocalAddr().(*net.UDPAddr).Port)
	for i := 0; i < 3; i++ {
		if b.ctx.Err() != nil {
			break
		}
		if _, err = fmt.Fprintf(g.sock, "SIP/2.0 200 OK\r\nVia: %s\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 1 INVITE\r\nContact: %s\r\nContent-Type: application/sdp\r\nContent-Length: %d\r\n\r\n%s", inv.via, inv.from, d.from, inv.id, inv.to, len(answer), answer); err != nil {
			return err
		}
		line, _, _, err := d.read(b.ctx, time.Now().Add(500*time.Millisecond))
		if err == nil && strings.HasPrefix(line, "ACK ") {
			return s.connectedAudio(b, leg, t, &d, audio, inv.peer)
		}
	}
	_ = d.hangup()
	return errors.New("inbound SIP acknowledgement missing")
}
