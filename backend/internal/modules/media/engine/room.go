package engine

import (
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/pion/rtcp"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v3"
)

// Connection roles.
const (
	RolePublisher  = "publisher"
	RoleSubscriber = "subscriber"
)

// Track sources.
const (
	SourceCamera     = "camera"
	SourceMicrophone = "microphone"
	SourceScreen     = "screen"
	SourceUnknown    = "unknown"
)

// Policy is the server media policy of one participant. A false flag makes
// the SFU drop that source's RTP packets.
type Policy struct {
	Audio  bool
	Camera bool
	Screen bool
}

// policyState is the live, concurrently-read policy of one participant.
type policyState struct {
	sessionID uuid.UUID
	mu        sync.RWMutex
	v         Policy
}

func (p *policyState) set(v Policy) {
	p.mu.Lock()
	p.v = v
	p.mu.Unlock()
}

func (p *policyState) snapshot() Policy {
	if p == nil {
		return Policy{Audio: true, Camera: true, Screen: true}
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.v
}

func (p *policyState) allows(kind webrtc.RTPCodecType, source string) bool {
	if p == nil {
		return true
	}
	v := p.snapshot()
	if kind == webrtc.RTPCodecTypeAudio {
		return v.Audio
	}
	if source == SourceScreen {
		return v.Screen
	}
	return v.Camera
}

// Conn is one client signaling connection with its PeerConnection.
type Conn struct {
	Epoch         int64
	ID            uuid.UUID
	ParticipantID uuid.UUID
	Role          string
	PC            *webrtc.PeerConnection

	// closeFn tells the transport to send a `disconnect` frame and close.
	closeFn   func(code, reason string)
	closeOnce sync.Once

	mu      sync.Mutex
	tracks  map[string]*PubTrack            // publisher: trackID → track
	senders map[*PubTrack]*webrtc.RTPSender // subscriber: track → sender
	labels  map[string]string               // publisher: pending trackID → source label

	// Per-receiver forwarding depth (F03). Incremented by the publisher pump
	// on each write; counts only packets that passed policy. Gives an
	// application-layer proxy for queue depth (a large value with slow growth
	// indicates head-of-line blocking in the subscriber's send queue).
	ReceivedPackets atomic.Int64
	ReceivedBytes   atomic.Int64
}

// Close asks the transport to terminate this connection (idempotent).
func (c *Conn) Close(code, reason string) {
	c.closeOnce.Do(func() {
		if c.closeFn != nil {
			c.closeFn(code, reason)
		}
	})
}

// PubTrack is a forwarded publisher track.
type PubTrack struct {
	owner  *Conn
	remote *webrtc.TrackRemote
	local  *webrtc.TrackLocalStaticRTP
	kind   webrtc.RTPCodecType
	ssrc   uint32
	dbID   uuid.UUID
	info   TrackInfo

	source    atomic.Value // string
	packets   atomic.Int64
	bytes     atomic.Int64
	keyframes atomic.Int64
	dropped   atomic.Int64 // policy-dropped packets (muted, hidden, force-muted)
}

func (t *PubTrack) Source() string {
	if v, ok := t.source.Load().(string); ok {
		return v
	}
	return SourceUnknown
}

// Room is one media room (a session's main room or a breakout room).
type Room struct {
	sfu       *SFU
	key       RoomKey
	projectID uuid.UUID

	mu    sync.RWMutex
	conns map[uuid.UUID]*Conn

	// recorder is set while the room is being recorded.
	recorder  atomic.Pointer[Recorder]
	voiceTaps sync.Map // participant UUID -> chan *rtp.Packet
}

func newRoom(s *SFU, key RoomKey, projectID uuid.UUID) *Room {
	return &Room{sfu: s, key: key, projectID: projectID, conns: map[uuid.UUID]*Conn{}}
}

// Key returns the room key.
func (r *Room) Key() RoomKey { return r.key }

func (r *Room) connCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.conns)
}

func (r *Room) counts() (publishers, subscribers int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.conns {
		if c.Role == RolePublisher {
			publishers++
		} else {
			subscribers++
		}
	}
	return
}

func (r *Room) publisherParticipants() []uuid.UUID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []uuid.UUID
	for _, c := range r.conns {
		if c.Role == RolePublisher {
			out = append(out, c.ParticipantID)
		}
	}
	return out
}

// Join registers a connection. For a subscriber, every existing track of
// every OTHER participant is added to its PeerConnection.
func (r *Room) Join(c *Conn, closeFn func(code, reason string)) bool {
	c.closeFn = closeFn
	c.tracks = map[string]*PubTrack{}
	c.senders = map[*PubTrack]*webrtc.RTPSender{}
	c.labels = map[string]string{}

	r.mu.Lock()
	if !r.sfu.forwardingEpoch(r.key.SessionID, c.Epoch) {
		r.mu.Unlock()
		c.Close("MEDIA_OWNER_CHANGED", "refresh room placement")
		return false
	}
	// A participant has at most one connection per role per room. A reconnect
	// (new socket + PeerConnection) while the previous one has not been
	// noticed as dead yet must REPLACE it: otherwise two publisher conns of
	// the same person coexist and subscribers receive duplicate (ghost) tracks
	// until the idle timeout fires. The superseded conn is closed after the
	// lock is released; its deferred Leave detaches its tracks.
	var superseded []*Conn
	for id, o := range r.conns {
		if o.Epoch != c.Epoch {
			r.mu.Unlock()
			c.Close("MEDIA_OWNER_CHANGED", "old room draining")
			return false
		}
		if o.ParticipantID == c.ParticipantID && o.Role == c.Role && id != c.ID {
			superseded = append(superseded, o)
		}
	}
	r.conns[c.ID] = c
	var existing []*PubTrack
	if c.Role == RoleSubscriber {
		for _, o := range r.conns {
			if o.Role != RolePublisher || o.ParticipantID == c.ParticipantID {
				continue
			}
			o.mu.Lock()
			for _, t := range o.tracks {
				existing = append(existing, t)
			}
			o.mu.Unlock()
		}
	}
	r.mu.Unlock()

	for _, o := range superseded {
		// Close is idempotent (closeOnce): a concurrent kick/leave of the same
		// conn cannot produce a second disconnect frame.
		o.Close(DisconnectSuperseded, "replaced by a newer connection of the same participant")
	}
	for _, t := range existing {
		r.attach(c, t)
	}
	return true
}

// DisconnectSuperseded is the `disconnect` code sent to a connection that a
// newer connection of the same participant and role replaced. It is terminal
// for SDKs (never auto-reconnect — the newer connection is the live one).
const DisconnectSuperseded = "MEDIA_SUPERSEDED"

// attach adds a publisher track to a subscriber connection.
func (r *Room) attach(sub *Conn, t *PubTrack) {
	sender, err := sub.PC.AddTrack(t.local)
	if err != nil {
		slog.Warn("sfu: add track to subscriber failed", "room", r.key.String(), "subscriber", sub.ParticipantID, "error", err)
		return
	}
	sub.mu.Lock()
	sub.senders[t] = sender
	sub.mu.Unlock()
	go r.rtcpLoop(sender, t)
}

// rtcpLoop forwards subscriber keyframe requests (PLI/FIR) to the publisher,
// remapped to the publisher's SSRC. NACKs are answered by the interceptor.
func (r *Room) rtcpLoop(sender *webrtc.RTPSender, t *PubTrack) {
	for {
		pkts, _, err := sender.ReadRTCP()
		if err != nil {
			return
		}
		for _, p := range pkts {
			switch p.(type) {
			case *rtcp.PictureLossIndication, *rtcp.FullIntraRequest:
				_ = t.owner.PC.WriteRTCP([]rtcp.Packet{&rtcp.PictureLossIndication{MediaSSRC: t.ssrc}})
			}
		}
	}
}

// Leave removes a connection: a publisher's tracks are detached from every
// subscriber (triggering renegotiation) and its PeerConnection is closed.
func (r *Room) Leave(c *Conn) {
	r.mu.Lock()
	if _, ok := r.conns[c.ID]; !ok {
		r.mu.Unlock()
		return
	}
	delete(r.conns, c.ID)
	var subs []*Conn
	for _, o := range r.conns {
		if o.Role == RoleSubscriber {
			subs = append(subs, o)
		}
	}
	r.mu.Unlock()

	if c.Role == RolePublisher {
		c.mu.Lock()
		tracks := make([]*PubTrack, 0, len(c.tracks))
		for _, t := range c.tracks {
			tracks = append(tracks, t)
		}
		c.mu.Unlock()
		for _, t := range tracks {
			r.detach(t, subs)
		}
	}
	_ = c.PC.Close()
	r.sfu.removeRoomIfEmpty(r)
}

// detach removes a track from every subscriber.
func (r *Room) detach(t *PubTrack, subs []*Conn) {
	for _, s := range subs {
		s.mu.Lock()
		sender, ok := s.senders[t]
		delete(s.senders, t)
		s.mu.Unlock()
		if ok {
			_ = s.PC.RemoveTrack(sender)
		}
	}
}

// Publish registers a newly received publisher track, forwards it to every
// other participant's subscriber connection, and pumps RTP until the track
// ends. It blocks — call it from pion's OnTrack goroutine.
func (r *Room) Publish(pub *Conn, remote *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
	codec := remote.Codec()

	pub.mu.Lock()
	source := pub.labels[remote.ID()]
	pub.mu.Unlock()
	if source == "" {
		source = inferSource(remote)
	}

	// Identity travels with the media. The forwarded track keeps the
	// publisher's track id (unique per PeerConnection) but its MediaStream
	// id (SDP msid) is derived from the PARTICIPANT, not copied from the
	// publisher's browser-generated stream id. A subscriber therefore learns
	// who owns a remote track from `ontrack` alone — `event.streams[0].id` —
	// with no REST lookup, no event race, and no stale mapping after a
	// leave/rejoin (the browser mints new random ids every time; the
	// participant id is stable). See SubscriberStreamID.
	local, err := webrtc.NewTrackLocalStaticRTP(codec.RTPCodecCapability, remote.ID(), SubscriberStreamID(pub.ParticipantID, source))
	if err != nil {
		slog.Error("sfu: create forwarding track failed", "error", err)
		return
	}
	t := &PubTrack{owner: pub, remote: remote, local: local, kind: remote.Kind(), ssrc: uint32(remote.SSRC())}
	t.source.Store(source)
	t.info = TrackInfo{
		SessionID: r.key.SessionID, ProjectID: r.projectID, ParticipantID: pub.ParticipantID,
		TrackID: remote.ID(), Kind: remote.Kind().String(), Source: source,
		Codec: codec.MimeType, SSRC: t.ssrc, RID: remote.RID(),
	}
	t.dbID = r.sfu.getHooks().TrackStarted(t.info)

	pub.mu.Lock()
	pub.tracks[remote.ID()] = t
	pub.mu.Unlock()

	r.mu.RLock()
	var subs []*Conn
	for _, o := range r.conns {
		if o.Role == RoleSubscriber && o.ParticipantID != pub.ParticipantID {
			subs = append(subs, o)
		}
	}
	r.mu.RUnlock()
	for _, s := range subs {
		r.attach(s, t)
	}

	levelExt := audioLevelExtID(receiver)
	r.pump(t, levelExt)

	// Track ended: detach from current subscribers and report.
	pub.mu.Lock()
	delete(pub.tracks, remote.ID())
	pub.mu.Unlock()
	r.mu.RLock()
	subs = subs[:0]
	for _, o := range r.conns {
		if o.Role == RoleSubscriber {
			subs = append(subs, o)
		}
	}
	r.mu.RUnlock()
	r.detach(t, subs)
	t.info.Source = t.Source()
	r.sfu.getHooks().TrackEnded(t.info, t.dbID, TrackStats{
		Packets: t.packets.Load(), Bytes: t.bytes.Load(), Keyframes: int(t.keyframes.Load()), Dropped: t.dropped.Load(),
	})
}

// pump reads RTP from the publisher and writes it to the forwarding track,
// dropping packets the participant's server policy disallows.
func (r *Room) pump(t *PubTrack, levelExt uint8) {
	var (
		pkt        rtp.Packet
		buf        = make([]byte, 1500)
		speaking   bool
		lastLoud   time.Time
		lastChange time.Time
		lastLevel  float64
	)
	isVideo := t.kind == webrtc.RTPCodecTypeVideo
	mime := t.remote.Codec().MimeType
	pid := t.owner.ParticipantID
	policy := r.sfu.policyOf(pid)
	policyCheck := time.Now()

	for {
		n, _, err := t.remote.Read(buf)
		if err != nil {
			if rec := r.recorder.Load(); rec != nil {
				rec.end(t)
			}
			if speaking {
				r.sfu.getHooks().SpeakingChanged(r.key.SessionID, r.projectID, pid, false, 0)
			}
			return
		}
		t.packets.Add(1)
		t.bytes.Add(int64(n))

		if time.Since(policyCheck) > 250*time.Millisecond {
			policy = r.sfu.policyOf(pid)
			policyCheck = time.Now()
		}
		if !r.sfu.forwardingEpoch(r.key.SessionID, t.owner.Epoch) || !policy.allows(t.kind, t.Source()) {
			t.dropped.Add(1)
			continue
		}
		if err := pkt.Unmarshal(buf[:n]); err != nil {
			continue
		}
		if isVideo {
			if isKeyframe(mime, pkt.Payload) {
				t.keyframes.Add(1)
			}
		} else if levelExt != 0 {
			if ext := pkt.GetExtension(levelExt); len(ext) > 0 {
				dBov := float64(ext[0] & 0x7F) // 0 = loudest, 127 = silence
				lastLevel = 100 - dBov*100/127
				now := time.Now()
				if dBov <= 50 {
					lastLoud = now
				}
				want := now.Sub(lastLoud) < 700*time.Millisecond
				if want != speaking && now.Sub(lastChange) > 300*time.Millisecond {
					speaking, lastChange = want, now
					go r.sfu.getHooks().SpeakingChanged(r.key.SessionID, r.projectID, pid, speaking, lastLevel)
				}
			}
		}
		r.forwardLive(t, buf[:n])
		// Only media that passed the participant's policy is recorded.
		if rec := r.recorder.Load(); rec != nil {
			rec.write(t, buf[:n])
		}
		if !isVideo && strings.EqualFold(mime, webrtc.MimeTypeOpus) {
			r.relayVoice(pid, &pkt)
		}
		if _, err := t.local.Write(buf[:n]); err != nil {
			return
		}
		// Update per-receiver counters (F03 instrumentation). Snapshot
		// subs with a read lock — the hot path only does atomic increments.
		r.mu.RLock()
		for _, s := range r.conns {
			if s.Role == RoleSubscriber && s.ParticipantID != pid {
				s.ReceivedPackets.Add(1)
				s.ReceivedBytes.Add(int64(n))
			}
		}
		r.mu.RUnlock()
	}
}

// Label sets the source of a publisher track (client `track_info` frame).
func (r *Room) Label(pub *Conn, trackID, source string) {
	switch source {
	case SourceCamera, SourceMicrophone, SourceScreen:
	default:
		return
	}
	pub.mu.Lock()
	pub.labels[trackID] = source
	t := pub.tracks[trackID]
	pub.mu.Unlock()
	if t != nil && t.Source() != source {
		t.source.Store(source)
		info := t.info
		info.Source = source
		r.sfu.getHooks().TrackSourceChanged(info, t.dbID)
		if t.kind == webrtc.RTPCodecTypeVideo {
			_ = pub.PC.WriteRTCP([]rtcp.Packet{&rtcp.PictureLossIndication{MediaSSRC: t.ssrc}})
		}
	}
}

// RequestKeyframes asks every publisher in the room for a keyframe (used when
// a subscriber connects mid-stream).
func (r *Room) RequestKeyframes() {
	r.mu.RLock()
	var pubs []*Conn
	for _, c := range r.conns {
		if c.Role == RolePublisher {
			pubs = append(pubs, c)
		}
	}
	r.mu.RUnlock()
	for _, p := range pubs {
		r.keyframesOf(p)
	}
}

func (r *Room) requestKeyframesFrom(participantID uuid.UUID) {
	r.mu.RLock()
	var pubs []*Conn
	for _, c := range r.conns {
		if c.Role == RolePublisher && c.ParticipantID == participantID {
			pubs = append(pubs, c)
		}
	}
	r.mu.RUnlock()
	for _, p := range pubs {
		r.keyframesOf(p)
	}
}

func (r *Room) keyframesOf(p *Conn) {
	p.mu.Lock()
	var pkts []rtcp.Packet
	for _, t := range p.tracks {
		if t.kind == webrtc.RTPCodecTypeVideo && t.ssrc != 0 {
			pkts = append(pkts, &rtcp.PictureLossIndication{MediaSSRC: t.ssrc})
		}
	}
	p.mu.Unlock()
	if len(pkts) > 0 {
		_ = p.PC.WriteRTCP(pkts)
	}
}

// disconnectParticipant closes a participant's connections (optionally only
// one role). Returns how many were closed.
func (r *Room) disconnectParticipant(participantID uuid.UUID, code, reason, role string) int {
	r.mu.RLock()
	var targets []*Conn
	for _, c := range r.conns {
		if c.ParticipantID == participantID && (role == "" || c.Role == role) {
			targets = append(targets, c)
		}
	}
	r.mu.RUnlock()
	for _, c := range targets {
		c.Close(code, reason)
	}
	return len(targets)
}

func (r *Room) disconnectAll(code, reason string) {
	r.mu.RLock()
	targets := make([]*Conn, 0, len(r.conns))
	for _, c := range r.conns {
		targets = append(targets, c)
	}
	r.mu.RUnlock()
	for _, c := range targets {
		c.Close(code, reason)
	}
}

// ScreenStreamSuffix is appended to a participant's id to form the msid of
// their screen-share stream, so a subscriber can tell a participant's screen
// video from their camera video without any out-of-band lookup.
const ScreenStreamSuffix = "-screen"

// SubscriberStreamID is the MediaStream id (SDP msid) a subscriber sees on
// every forwarded track of `participantID`:
//
//	"<participant_id>"          microphone + camera (one stream per person)
//	"<participant_id>-screen"   screen share
//
// Both are valid msid-id tokens (RFC 8830: ≤64 chars from the SDP token
// alphabet — UUID hex, "-" and ASCII letters only). The SDKs expose the
// inverse, ParseRemoteStreamID, so applications map tracks → participants.
func SubscriberStreamID(participantID uuid.UUID, source string) string {
	if source == SourceScreen {
		return participantID.String() + ScreenStreamSuffix
	}
	return participantID.String()
}

// inferSource derives a source from the track/stream id when the client did
// not label it: "screen" anywhere in the ids → screen; audio → microphone;
// other video → camera.
func inferSource(t *webrtc.TrackRemote) string {
	if t.Kind() == webrtc.RTPCodecTypeAudio {
		return SourceMicrophone
	}
	id := strings.ToLower(t.ID() + " " + t.StreamID())
	if strings.Contains(id, "screen") {
		return SourceScreen
	}
	return SourceCamera
}

// audioLevelExtID returns the negotiated id of the audio-level extension (0 if none).
func audioLevelExtID(receiver *webrtc.RTPReceiver) uint8 {
	if receiver == nil {
		return 0
	}
	for _, e := range receiver.GetParameters().HeaderExtensions {
		if e.URI == AudioLevelURI {
			// #nosec G115 -- RTP header extension IDs are 1-255 by RFC 8285
			return uint8(e.ID)
		}
	}
	return 0
}
