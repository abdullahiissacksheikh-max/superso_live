package tests

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v3"
	"github.com/pion/webrtc/v3/pkg/media/oggreader"
	"github.com/pion/webrtc/v3/pkg/media/oggwriter"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"superso.io/core/internal/modules/media/model"
	"testing"
	"time"
)

func TestLocalSIPAudio(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	j := mustJoin(t, e, a, s.ID, host, nil)
	sub := dialSignal(t, e, a, s.ID, "subscriber", j.Token)
	defer sub.close()
	pub := dialSignal(t, e, a, s.ID, "publisher", j.Token)
	defer pub.close()
	dir := t.TempDir()
	tone := func(hz int) string {
		path := filepath.Join(dir, fmt.Sprint(hz)+".ogg")
		if err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=%d:sample_rate=48000", hz), "-t", "8", "-c:a", "libopus", "-page_duration", "20000", path).Run(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	f, err := os.Open(tone(880))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	src, _, err := oggreader.NewWith(f)
	if err != nil {
		t.Fatal(err)
	}
	publishEncoded(t, pub, "", tone(440))
	listen := func() *net.UDPConn {
		c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	ctrl, media := listen(), listen()
	t.Setenv("MEDIA_SIP_TEST_PORT", fmt.Sprint(ctrl.LocalAddr().(*net.UDPAddr).Port))
	t.Setenv("MEDIA_SIP_CARRIER_PROJECTS", a.ProjectID.String())
	incoming := make(chan *rtp.Packet, 100)
	sub.pc.OnTrack(func(tr *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		for {
			p, _, err := tr.ReadRTP()
			if err != nil {
				return
			}
			select {
			case incoming <- p:
			default:
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	leg, err := e.svcs.DialOut(ctx, s.ID, a.ProjectID, "+12125550123", "", "local-sip")
	if err != nil {
		t.Fatal(err)
	}
	read := func(method string) (string, *net.UDPAddr) {
		var buf [4096]byte
		ctrl.SetReadDeadline(time.Now().Add(4 * time.Second))
		n, r, err := ctrl.ReadFromUDP(buf[:])
		if err != nil {
			t.Fatal(method, err)
		}
		msg := string(buf[:n])
		if !strings.HasPrefix(msg, method+" ") || !strings.Contains(msg, "Call-ID: "+leg.ID.String()) {
			t.Fatalf("invalid %s dialog", method)
		}
		return msg, r
	}
	respond := func(msg string, to *net.UDPAddr, body string) {
		headers := ""
		for _, line := range strings.Split(msg, "\r\n") {
			for _, prefix := range []string{"Via: ", "From: ", "To: ", "CSeq: ", "Call-ID: "} {
				if strings.HasPrefix(line, prefix) {
					headers += line + "\r\n"
				}
			}
		}
		_, err := ctrl.WriteToUDP([]byte(fmt.Sprintf("SIP/2.0 200 OK\r\n%sContent-Length: %d\r\n\r\n%s", headers, len(body), body)), to)
		if err != nil {
			t.Fatal(err)
		}
	}
	invite, from := read("INVITE")
	t.Setenv("MEDIA_SIP_WEBHOOK_SECRET", "synthetic")
	expect(t, do(t, e, req{Method: "POST", Path: "/internal/sip/webhook", Headers: map[string]string{"X-Sip-Secret": "synthetic"}, Body: map[string]any{"leg_id": leg.ID, "event": "ended"}}), 404, "")
	_, offer, _ := strings.Cut(invite, "\r\n\r\n")
	_, port, _ := strings.Cut(offer, "m=audio ")
	n, err := strconv.Atoi(strings.Fields(port)[0])
	if err != nil {
		t.Fatal(err)
	}
	peer := &net.UDPAddr{IP: from.IP, Port: n}
	respond(invite, from, strings.Replace(offer, "m=audio "+fmt.Sprint(n), "m=audio "+fmt.Sprint(media.LocalAddr().(*net.UDPAddr).Port), 1))
	read("ACK")
	expectSilent := func() {
		var data [1500]byte
		media.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
		if _, _, e := media.ReadFromUDP(data[:]); e == nil {
			t.Fatal("unexpected audio without SIP consent")
		}
	}
	expectSilent()
	if _, err = e.svcs.SetConsent(ctx, s.ID, a.ProjectID, &j.Participant.ID, &host.ID, model.ConsentGranted, json.RawMessage(`["sip_audio"]`)); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.svcs.SessionHasConsent(ctx, s.ID); err != nil || ok {
		t.Fatal("SIP permission must not authorize capture", err)
	}

	result := make(chan error, 1)
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for seq := 1; seq <= 160; seq++ {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			frame, _, e := src.ParseNextPage()
			if e != nil {
				result <- e
				return
			}
			p := rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: 111, SequenceNumber: uint16(seq), Timestamp: uint32(seq) * 960, SSRC: 1234}, Payload: frame}
			data, e := p.Marshal()
			if e != nil {
				result <- e
				return
			}
			if _, e = media.WriteToUDP(data, peer); e != nil {
				result <- e
				return
			}
		}
		result <- nil
	}()
	verify := func(hz int, next func() *rtp.Packet) {
		path := filepath.Join(dir, fmt.Sprintf("received-%d.ogg", hz))
		writer, err := oggwriter.New(path, 48000, 2)
		if err != nil {
			t.Fatal(err)
		}
		for range 60 {
			if err = writer.WriteRTP(next()); err != nil {
				t.Fatal(err)
			}
		}
		if err = writer.Close(); err != nil {
			t.Fatal(err)
		}
		pcm, err := exec.Command("ffmpeg", "-loglevel", "error", "-i", path, "-f", "s16le", "-ac", "1", "-ar", "48000", "pipe:1").Output()
		if err != nil || len(pcm) < 48000 {
			t.Fatalf("unable to decode %d Hz, %v", hz, err)
		}
		// Correlate decoded samples against the expected tone.
		var re, im float64
		for i := 0; i < 48000; i += 2 {
			x := float64(int16(binary.LittleEndian.Uint16(pcm[i:])))
			angle := math.Pi * float64(i*hz) / 48000
			re += x * math.Cos(angle)
			im += x * math.Sin(angle)
		}
		if math.Hypot(re, im)/24000 < 200 {
			t.Fatalf("missing %d Hz marker", hz)
		}
	}
	verify(440, func() *rtp.Packet {
		var buf [1500]byte
		media.SetReadDeadline(time.Now().Add(3 * time.Second))
		n, addr, err := media.ReadFromUDP(buf[:])
		if err != nil || addr.String() != peer.String() {
			t.Fatal("return RTP", err)
		}
		p := new(rtp.Packet)
		if p.Unmarshal(buf[:n]) != nil || p.PayloadType != 111 {
			t.Fatal("unexpected return format")
		}
		return p
	})
	if _, err = e.svcs.SetConsent(ctx, s.ID, a.ProjectID, &j.Participant.ID, &host.ID, model.ConsentWithdrawn, json.RawMessage(`["sip_audio"]`)); err != nil {
		t.Fatal(err)
	}
	// Drain datagrams already on the wire before the withdrawal acknowledged.
	media.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	for {
		var data [1500]byte
		if _, _, e := media.ReadFromUDP(data[:]); e != nil {
			break
		}
	}
	expectSilent()
	verify(880, func() *rtp.Packet {
		select {
		case p := <-incoming:
			return p
		case <-time.After(3 * time.Second):
			t.Fatal("no room audio")
			return nil
		}
	})
	if err = <-result; err != nil {
		t.Fatal(err)
	}
	go func() { result <- e.svcs.HangupSipLeg(ctx, leg.ID, s.ID, a.ProjectID) }()
	bye, from := read("BYE")
	respond(bye, from, "")
	if err = <-result; err != nil {
		t.Fatal(err)
	}
	legs, err := e.svcs.ListSipLegs(ctx, s.ID)
	if err != nil || len(legs) != 1 || legs[0].State != "ended" {
		t.Fatalf("expected one ended leg, %v", err)
	}
	var receipt struct {
		Duration int64     `json:"connected_ms"`
		End      time.Time `json:"terminal_at"`
	}
	if json.Unmarshal(legs[0].Metadata, &receipt) != nil || receipt.Duration <= 0 || receipt.End.IsZero() {
		t.Fatal("missing SIP duration receipt")
	}
}

func TestLocalSIPTerminal(t *testing.T) {
	for _, outcome := range []string{"busy", "decline", "timeout", "remote", "cancel", "lost-bye", "crossed", "retry-bye"} {
		t.Run(outcome, func(t *testing.T) {
			e := getEnv(t)
			a := newTenant(t, e)
			host := newUser(t, e, a, "Host")
			s := createLiveSession(t, e, a, host, nil)
			mustJoin(t, e, a, s.ID, host, nil)
			ctrl, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer ctrl.Close()
			t.Setenv("MEDIA_SIP_TEST_PORT", fmt.Sprint(ctrl.LocalAddr().(*net.UDPAddr).Port))
			t.Setenv("MEDIA_SIP_CARRIER_PROJECTS", a.ProjectID.String())
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if _, err = e.svcs.DialOut(ctx, s.ID, a.ProjectID, "+12125550000", "", "local-sip"); err == nil {
				t.Fatal("non-test destination accepted")
			}
			leg, err := e.svcs.DialOut(ctx, s.ID, a.ProjectID, "+12125550123", "", "local-sip")
			if err != nil {
				t.Fatal(err)
			}
			read := func(prefix string) (string, *net.UDPAddr) {
				var buf [4096]byte
				ctrl.SetReadDeadline(time.Now().Add(9 * time.Second))
				n, r, e := ctrl.ReadFromUDP(buf[:])
				if e != nil {
					t.Fatal(prefix, e)
				}
				packet := string(buf[:n])
				if !strings.HasPrefix(packet, prefix) || !strings.Contains(packet, "Call-ID: "+leg.ID.String()) {
					t.Fatalf("expected %s", prefix)
				}
				return packet, r
			}
			invite, addr := read("INVITE ")
			field := func(msg, k string) string {
				_, tail, _ := strings.Cut(msg, "\r\n"+k+": ")
				v, _, _ := strings.Cut(tail, "\r\n")
				return v
			}
			from, to := field(invite, "From"), field(invite, "To")+";tag=1"
			respond := func(code, seq, body, via string) {
				_, err := ctrl.WriteToUDP([]byte(fmt.Sprintf("SIP/2.0 %s\r\nVia: %s\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: %s\r\nContent-Length: %d\r\n\r\n%s", code, via, from, to, leg.ID, seq, len(body), body)), addr)
				if err != nil {
					t.Fatal(err)
				}
			}
			reply := func(code, seq, body string) { respond(code, seq, body, field(invite, "Via")) }
			want := "failed"
			switch outcome {
			case "busy", "decline":
				reply("180 Ringing", "1 INVITE", "")
				waitFor(t, 2*time.Second, "ringing", func() bool {
					legs, err := e.svcs.ListSipLegs(ctx, s.ID)
					return err == nil && len(legs) == 1 && legs[0].State == "ringing"
				})
				status := "486 Busy Here"
				if outcome == "decline" {
					status = "603 Decline"
				}
				reply(status, "1 INVITE", "")
				read("ACK ")
			case "timeout", "cancel":
				result := make(chan error, 1)
				if outcome == "cancel" {
					go func() { result <- e.svcs.HangupSipLeg(ctx, leg.ID, s.ID, a.ProjectID) }()
				}
				read("CANCEL ")
				reply("200 OK", "1 CANCEL", "")
				reply("487 Request Terminated", "1 INVITE", "")
				read("ACK ")
				if outcome == "cancel" {
					want = "ended"
					if err = <-result; err != nil {
						t.Fatal(err)
					}
				}
			case "crossed", "retry-bye":
				_, body, _ := strings.Cut(invite, "\r\n\r\n")
				result := make(chan error, 1)
				if outcome == "retry-bye" {
					reply("200 OK", "1 INVITE", body)
					read("ACK ")
				}
				go func() { result <- e.svcs.HangupSipLeg(ctx, leg.ID, s.ID, a.ProjectID) }()
				if outcome == "crossed" {
					read("CANCEL ")
					reply("200 OK", "1 CANCEL", "")
					reply("200 OK", "1 INVITE", body)
					read("ACK ")
				}
				bye, _ := read("BYE ")
				via := field(bye, "Via")
				// A receipt from a different transaction must not confirm teardown.
				reply("200 OK", "2 BYE", "")
				retry, _ := read("BYE ")
				if retry != bye {
					t.Fatal("BYE transaction changed during retry")
				}
				respond("200 OK", "2 BYE", "", via)
				if err := <-result; err != nil {
					t.Fatal(err)
				}
				want = "ended"
			case "remote", "lost-bye":
				_, body, _ := strings.Cut(invite, "\r\n\r\n")
				reply("200 OK", "1 INVITE", body)
				read("ACK ")
				if outcome == "remote" {
					reply("200 OK", "1 INVITE", body)
					read("ACK ")
					want = "ended"
					_, err = ctrl.WriteToUDP([]byte(fmt.Sprintf("BYE sip:room@%s SIP/2.0\r\nVia: SIP/2.0/UDP 127.0.0.1;branch=z9hG4bKtest\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: 80 BYE\r\nContent-Length: 0\r\n\r\n", addr, to, from, leg.ID)), addr)
					if err != nil {
						t.Fatal(err)
					}
					read("SIP/2.0 200 ")
				} else {
					if err = e.svcs.HangupSipLeg(ctx, leg.ID, s.ID, a.ProjectID); err == nil {
						t.Fatal("unconfirmed teardown accepted")
					}
					read("BYE ")
				}
			}
			waitFor(t, 3*time.Second, "terminal leg accounting", func() bool {
				legs, e2 := e.svcs.ListSipLegs(ctx, s.ID)
				return e2 == nil && len(legs) == 1 && string(legs[0].State) == want && legs[0].UpdatedAt.After(legs[0].CreatedAt)
			})
			if outcome == "lost-bye" && e.svcs.HangupSipLeg(ctx, leg.ID, s.ID, a.ProjectID) == nil {
				t.Fatal("retry falsely confirmed failed BYE")
			}
			if err = e.svcs.HandleSipWebhook(ctx, leg.ID, "answered", "late"); err != nil {
				t.Fatal(err)
			}
			legs, err := e.svcs.ListSipLegs(ctx, s.ID)
			if err != nil || len(legs) != 1 || string(legs[0].State) != want {
				t.Fatal("late answer resurrected leg")
			}
		})
	}
}

func TestLocalSIPRecoveredTeardown(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	session := createLiveSession(t, e, a, newUser(t, e, a, "Host"), nil)
	ctx := context.Background()
	repo := e.svcs.ActiveRepository()
	leg, err := repo.CreateSipLeg(ctx, &model.LiveSipLeg{ProjectID: a.ProjectID, SessionID: session.ID, Direction: model.SipDirectionOutbound, PhoneNumber: "+12025550101", CarrierProvider: "local-sip", State: model.SipLegStateDialing})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = repo.UpdateSipLegState(ctx, leg.ID, model.SipLegStateConnected, nil); err != nil {
		t.Fatal(err)
	}
	if e.svcs.HangupSipLeg(ctx, leg.ID, session.ID, a.ProjectID) == nil {
		t.Fatal("missing dialog acknowledged")
	}
	at := seedATLeg(t, e, session.ID, a.ProjectID)
	if err = repo.ReconcileConnectors(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	if e.svcs.HangupSipLeg(ctx, leg.ID, session.ID, a.ProjectID) == nil {
		t.Fatal("owner loss acknowledged as BYE")
	}
	if err = e.svcs.HandleSipWebhook(ctx, leg.ID, "ended", ""); err != nil {
		t.Fatal(err)
	}
	var valid bool
	if err = e.db.QueryRow(`SELECT state='failed' AND metadata?'connected_at' AND metadata?'terminal_at'
 AND metadata @> '{"teardown_unconfirmed":true,"connected_ms":null}'::jsonb
 AND (select state='dialing' from live_sip_legs where id=$2)
 FROM live_sip_legs WHERE id=$1`, leg.ID, at).Scan(&valid); err != nil || !valid {
		t.Fatal("incorrect orphan accounting", err)
	}
}
