package service

// Restricted SIP trunk profile for a co-located gateway. No registration,
// redirects, DNS, proxy discovery or arbitrary destinations. Only the local
// test exchange is permitted. A paid carrier requires separate qualification.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pion/rtp"
	"superso.io/core/internal/modules/media/model"
)

func localGateway() (*net.UDPAddr, error) {
	port, err := strconv.ParseUint(os.Getenv("MEDIA_SIP_TEST_PORT"), 10, 16)
	if err != nil || port < 1024 {
		return nil, errors.New("test SIP gateway disabled")
	}
	return &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: int(port)}, nil
}

type localDialog struct {
	sock                              *net.UDPConn
	target, from, to, id, via, byeVia string
}

func (d *localDialog) send(method, body string) error {
	seq := 1
	if method == "BYE" {
		seq = 2
	}
	via := d.via
	if method == "BYE" {
		if d.byeVia == "" {
			d.byeVia = "SIP/2.0/UDP " + d.sock.LocalAddr().String() + ";branch=z9hG4bK" + uuid.NewString()
		}
		via = d.byeVia
	} else if method == "ACK" {
		via = "SIP/2.0/UDP " + d.sock.LocalAddr().String() + ";branch=z9hG4bK" + uuid.NewString()
	}
	_, err := fmt.Fprintf(d.sock, "%s %s SIP/2.0\r\nVia: %s\r\nMax-Forwards: 1\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: %d %s\r\nContact: <sip:room@%s>\r\nContent-Type: application/sdp\r\nContent-Length: %d\r\n\r\n%s", method, d.target, via, d.from, d.to, d.id, seq, method, d.sock.LocalAddr(), len(body), body)
	return err
}

var dialogTag = regexp.MustCompile(`^;tag=[A-Za-z0-9_.+-]{1,128}$`)

// The loopback gateway profile does not support proxies or route rewriting.
// Pin the dialog and the client transaction before changing any call state.
func (d *localDialog) accepts(line string, h map[string]string) bool {
	if line == "CANCEL sip:room@"+d.sock.LocalAddr().String()+" SIP/2.0" {
		return h["cseq"] == "1 CANCEL" && h["from"] == d.to && h["to"] == "<sip:room@"+d.sock.LocalAddr().String()+">" && h["via"] == d.via
	}
	if line == "ACK sip:room@"+d.sock.LocalAddr().String()+" SIP/2.0" {
		return h["cseq"] == "1 ACK" && h["from"] == d.to && h["to"] == d.from && h["via"] != ""
	}
	if line == "BYE sip:room@"+d.sock.LocalAddr().String()+" SIP/2.0" {
		seq, ok := strings.CutSuffix(h["cseq"], " BYE")
		n, err := strconv.ParseUint(seq, 10, 31)
		return ok && err == nil && n > 0 && h["from"] == d.to && h["to"] == d.from && h["via"] != ""
	}
	if !strings.HasPrefix(line, "SIP/2.0 ") || h["from"] != d.from {
		return false
	}
	switch h["cseq"] {
	case "1 INVITE", "1 CANCEL":
		return h["via"] == d.via && (h["to"] == d.to || d.to == "<"+d.target+">" && strings.HasPrefix(h["to"], d.to) && dialogTag.MatchString(strings.TrimPrefix(h["to"], d.to)))
	case "2 BYE":
		return d.byeVia != "" && h["via"] == d.byeVia && h["to"] == d.to
	}
	return false
}

func (d *localDialog) read(ctx context.Context, until time.Time) (string, map[string]string, string, error) {
	var buf [8192]byte
	for time.Now().Before(until) {
		if ctx.Err() != nil {
			return "", nil, "", ctx.Err()
		}
		if err := d.sock.SetReadDeadline(time.Now().Add(100 * time.Millisecond)); err != nil {
			return "", nil, "", err
		}
		n, err := d.sock.Read(buf[:])
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			continue
		}
		if err != nil {
			return "", nil, "", err
		}
		head, body, ok := strings.Cut(string(buf[:n]), "\r\n\r\n")
		if !ok {
			continue
		}
		lines := strings.Split(head, "\r\n")
		h := map[string]string{}
		for _, line := range lines[1:] {
			k, v, valid := strings.Cut(line, ":")
			k = strings.ToLower(k)
			if _, dup := h[k]; !valid || dup || strings.ContainsAny(line, "\r\n") {
				h = nil
				break
			}
			h[k] = strings.TrimSpace(v)
		}
		if h["call-id"] != d.id || h["content-length"] != strconv.Itoa(len(body)) || !d.accepts(lines[0], h) {
			continue
		}
		return lines[0], h, body, nil
	}
	return "", nil, "", context.DeadlineExceeded
}

func (d *localDialog) hangup() error {
	for i := 0; i < 3; i++ {
		if err := d.send("BYE", ""); err != nil {
			return err
		}
		status, h, _, err := d.read(context.Background(), time.Now().Add(500*time.Millisecond))
		if err == nil && strings.HasPrefix(status, "SIP/2.0 200 ") && h["cseq"] == "2 BYE" {
			return nil
		}
	}
	return errors.New("gateway did not acknowledge BYE")
}

func parseOpusAnswer(sdp string) (*net.UDPAddr, error) {
	var port int
	var local, opus, sendrecv, media bool
	for _, line := range strings.Split(sdp, "\r\n") {
		switch {
		case strings.HasPrefix(line, "m="):
			f := strings.Fields(line)
			if len(f) != 4 || media || f[0] != "m=audio" || f[2] != "RTP/AVP" || f[3] != "111" {
				return nil, errors.New("unsupported audio profile")
			}
			media = true
			port, _ = strconv.Atoi(f[1])
		case strings.HasPrefix(line, "c="):
			if line != "c=IN IP4 127.0.0.1" {
				return nil, errors.New("gateway must use loopback")
			}
			local = true
		case strings.EqualFold(line, "a=rtpmap:111 opus/48000/2"):
			opus = true
		case line == "a=inactive" || line == "a=recvonly" || line == "a=sendonly" || strings.HasPrefix(line, "a=rtpmap:111 "):
			return nil, errors.New("conflicting audio profile")
		case line == "a=sendrecv":
			sendrecv = true
		}
	}
	if !local || !opus || !sendrecv || port < 1024 || port > 65535 {
		return nil, errors.New("need local sendrecv Opus")
	}
	return &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port}, nil
}

func (s *MediaServices) dialLocal(b *mediaBridge, leg *model.LiveSipLeg, remote *net.UDPAddr, t bridgeTracks) (err error) {
	sock, err := net.DialUDP("udp4", nil, remote)
	if err != nil {
		return err
	}
	defer sock.Close()
	audio, err := loopbackSocket()
	if err != nil {
		return err
	}
	defer audio.Close()
	uri := "sip:" + leg.PhoneNumber + "@" + remote.String()
	d := localDialog{sock: sock, id: leg.ID.String(), target: uri, to: "<" + uri + ">", from: "<sip:room@" + sock.LocalAddr().String() + ">;tag=" + uuid.NewString(), via: "SIP/2.0/UDP " + sock.LocalAddr().String() + ";branch=z9hG4bK" + uuid.NewString()}
	offer := fmt.Sprintf("v=0\r\no=- 1 1 IN IP4 127.0.0.1\r\ns=Superso\r\nc=IN IP4 127.0.0.1\r\nt=0 0\r\nm=audio %d RTP/AVP 111\r\na=rtpmap:111 opus/48000/2\r\na=sendrecv\r\n", audio.LocalAddr().(*net.UDPAddr).Port)
	if err = d.send("INVITE", offer); err != nil {
		return err
	}
	var dest *net.UDPAddr
	deadline := time.Now().Add(6 * time.Second)
	for {
		status, h, body, e := d.read(b.ctx, deadline)
		if e != nil {
			if cancelErr := d.cancelInvite(); cancelErr != nil {
				return cancelErr
			}
			if errors.Is(e, context.Canceled) {
				return nil
			}
			return e
		}
		if h["cseq"] != "1 INVITE" {
			continue
		}
		if strings.HasPrefix(status, "SIP/2.0 1") {
			if strings.HasPrefix(status, "SIP/2.0 180 ") {
				if err = s.HandleSipWebhook(b.ctx, leg.ID, "ringing", ""); err != nil {
					if cancelErr := d.cancelInvite(); cancelErr != nil {
						return cancelErr
					}
					if errors.Is(err, context.Canceled) {
						return nil
					}
					return err
				}
			}
			continue
		}
		d.to = h["to"]
		if err = d.send("ACK", ""); err != nil {
			return err
		}
		if !strings.HasPrefix(status, "SIP/2.0 200 ") {
			return errors.New("gateway declined call")
		}
		dest, err = parseOpusAnswer(body)
		if err != nil {
			_ = d.hangup()
			return err
		}
		break
	}
	return s.connectedAudio(b, leg, t, &d, audio, dest)
}

// Share the same consent, audio and teardown lifecycle with inbound dialogs.
func (s *MediaServices) connectedAudio(b *mediaBridge, leg *model.LiveSipLeg, t bridgeTracks, d *localDialog, audio *net.UDPConn, dest *net.UDPAddr) (err error) {
	sock := d.sock
	defer func() {
		if dest != nil {
			if e := d.hangup(); e != nil {
				err = e
			} else if errors.Is(b.ctx.Err(), context.Canceled) && errors.Is(err, context.Canceled) {
				// Local hangup may race the answered-state write or consent lookup.
				// Only the matching BYE receipt resolves that cancellation.
				err = nil
			}
		}
	}()
	// Persist the accepted answer even if hangup raced the INVITE ACK.
	answerCtx, stopAnswer := context.WithTimeout(context.WithoutCancel(b.ctx), 2*time.Second)
	err = s.HandleSipWebhook(answerCtx, leg.ID, "answered", d.id)
	stopAnswer()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(b.ctx)
	defer cancel()
	peer := dest
	lock := &s.recordingLocks[leg.SessionID[0]%64]
	lock.Lock()
	consents, err := s.store.ListConsents(ctx, leg.SessionID)
	for _, c := range consents {
		if c.ParticipantID != nil {
			b.allowVoice(*c.ParticipantID, c.ConsentState, c.Scope)
		}
	}
	lock.Unlock()
	if err != nil {
		return err
	}
	var pumps sync.WaitGroup
	voice, release := t.room.VoiceTap(t.participant)
	defer release()
	defer func() {
		cancel()
		_ = audio.Close()
		pumps.Wait()
	}()
	pumps.Add(2)
	go func() {
		defer pumps.Done()
		var buf [1500]byte
		for {
			n, src, e := audio.ReadFromUDP(buf[:])
			if e != nil {
				return
			}
			if !src.IP.Equal(peer.IP) || src.Port != peer.Port {
				continue
			}
			var p rtp.Packet
			if ctx.Err() == nil && p.Unmarshal(buf[:n]) == nil && p.Version == 2 && p.PayloadType == 111 {
				_ = t.audio.WriteRTP(&p)
			}
		}
	}()
	go func() {
		defer pumps.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case pkt := <-voice:
				// Relay distinct room SSRCs as separate Opus sources to the local mixer.
				if ctx.Err() != nil {
					return
				}
				p := rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: 111, SSRC: pkt.SSRC, Timestamp: pkt.Timestamp, SequenceNumber: pkt.SequenceNumber, Marker: pkt.Marker}, Payload: pkt.Payload}
				if data, e := p.Marshal(); e == nil {
					b.voice.RLock()
					if b.allowed[pkt.Sender] && ctx.Err() == nil {
						_, _ = audio.WriteToUDP(data, peer)
					}
					b.voice.RUnlock()
				}
			}
		}
	}()
	for {
		line, h, _, e := d.read(ctx, time.Now().Add(4*time.Hour))
		if ctx.Err() != nil {
			return nil
		}
		if e != nil {
			return e
		}
		// A lost ACK causes a UDP peer to retransmit the final answer.
		// Re-acknowledge only this dialog and never install a new media target.
		if leg.Direction == model.SipDirectionOutbound && strings.HasPrefix(line, "SIP/2.0 200 ") && h["cseq"] == "1 INVITE" && h["to"] == d.to {
			if e = d.send("ACK", ""); e != nil {
				return e
			}
			continue
		}
		if strings.HasPrefix(line, "BYE ") {
			_, e = fmt.Fprintf(sock, "SIP/2.0 200 OK\r\nVia: %s\r\nFrom: %s\r\nTo: %s\r\nCall-ID: %s\r\nCSeq: %s\r\nContent-Length: 0\r\n\r\n", h["via"], h["from"], h["to"], d.id, h["cseq"])
			if e == nil {
				dest = nil
			}
			return e
		}
	}
}

// The CANCEL receipt alone is insufficient. Await the final INVITE. An answer
// crossing CANCEL creates a dialog which still needs ACK followed by BYE.
func (d *localDialog) cancelInvite() error {
	if err := d.send("CANCEL", ""); err != nil {
		return err
	}
	until := time.Now().Add(1500 * time.Millisecond)
	for {
		status, h, _, err := d.read(context.Background(), until)
		if err != nil {
			return err
		}
		if h["cseq"] != "1 INVITE" || strings.HasPrefix(status, "SIP/2.0 1") {
			continue
		}
		d.to = h["to"]
		if err = d.send("ACK", ""); err != nil {
			return err
		}
		if strings.HasPrefix(status, "SIP/2.0 2") {
			return d.hangup()
		}
		return nil
	}
}
