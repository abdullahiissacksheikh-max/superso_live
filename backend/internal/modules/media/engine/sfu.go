// Package engine is the Superso Media Engine SFU (Selective Forwarding Unit),
// built on pion/webrtc.
//
// Topology: every client connection is its own PeerConnection terminating at
// the server — a publisher connection sends media up, a subscriber
// connection receives every other participant's media down. RTP is forwarded
// without transcoding (single layer; simulcast is not supported).
//
// Rooms are keyed by (session, breakout room): the main room of a session has
// BreakoutID == uuid.Nil; each breakout room is an isolated media room.
//
// Server media policy (force mute, revoked permissions, hidden video) is
// enforced on the RTP path: packets of a disallowed source are dropped by the
// SFU, so a client cannot override a moderator decision.
//
// SFU state is process memory: a session's media must be served by a single
// backend instance.
package engine

import (
	"fmt"
	"log/slog"
	"net"
	"sync"

	"github.com/google/uuid"
	"github.com/pion/interceptor"
	"github.com/pion/webrtc/v3"
)

// AudioLevelURI is the RFC 6464 client-to-mixer audio level header extension.
const AudioLevelURI = "urn:ietf:params:rtp-hdrext:ssrc-audio-level"

// ICEConfig carries the ICE servers (STUN/TURN) of a project.
type ICEConfig struct {
	STUNURLs       []string
	TURNEnabled    bool
	TURNUrl        string
	TURNUsername   string
	TURNCredential string
}

// Servers converts the config to pion ICE servers.
func (c ICEConfig) Servers() []webrtc.ICEServer {
	var out []webrtc.ICEServer
	if len(c.STUNURLs) > 0 {
		out = append(out, webrtc.ICEServer{URLs: c.STUNURLs})
	}
	if c.TURNEnabled && c.TURNUrl != "" {
		out = append(out, webrtc.ICEServer{URLs: []string{c.TURNUrl}, Username: c.TURNUsername, Credential: c.TURNCredential})
	}
	return out
}

// ClientServers converts the config to the wire form sent in `ready`.
func (c ICEConfig) ClientServers() []ICEServerConfig {
	var out []ICEServerConfig
	if len(c.STUNURLs) > 0 {
		out = append(out, ICEServerConfig{URLs: c.STUNURLs})
	}
	if c.TURNEnabled && c.TURNUrl != "" {
		out = append(out, ICEServerConfig{URLs: []string{c.TURNUrl}, Username: c.TURNUsername, Credential: c.TURNCredential})
	}
	return out
}

// TrackInfo describes a publisher track to the service layer.
type TrackInfo struct {
	SessionID     uuid.UUID
	ProjectID     uuid.UUID
	ParticipantID uuid.UUID
	TrackID       string
	Kind          string // audio | video
	Source        string // camera | microphone | screen | unknown
	Codec         string
	SSRC          uint32
	RID           string
	MID           string
}

// TrackStats are a track's final counters.
type TrackStats struct {
	Packets   int64
	Bytes     int64
	Keyframes int
	Dropped   int64 // policy-dropped packets (muted, hidden video, force-muted)
}

// Hooks are callbacks from the SFU into the service layer. They are invoked
// on pion goroutines and must not block for long.
type Hooks interface {
	// TrackStarted is called when a publisher track starts; it returns an
	// opaque persistence id passed back to the other callbacks.
	TrackStarted(info TrackInfo) uuid.UUID
	// TrackSourceChanged is called when a client labels a live track.
	TrackSourceChanged(info TrackInfo, dbID uuid.UUID)
	// TrackEnded is called when a publisher track stops.
	TrackEnded(info TrackInfo, dbID uuid.UUID, stats TrackStats)
	// SpeakingChanged is called when a participant starts/stops speaking
	// (derived from the audio-level RTP extension). level is 0..100.
	SpeakingChanged(sessionID, projectID, participantID uuid.UUID, speaking bool, level float64)
}

// RoomKey identifies a media room.
type RoomKey struct {
	SessionID  uuid.UUID
	BreakoutID uuid.UUID // uuid.Nil = the session's main room
}

func (k RoomKey) String() string {
	if k.BreakoutID == uuid.Nil {
		return k.SessionID.String()
	}
	return k.SessionID.String() + "/" + k.BreakoutID.String()
}

// SFU is the process-wide room registry.
type SFU struct {
	pushes       sync.Map // session UUID -> liveOrigin for consent-bound RTMP output
	loopbackOnly bool
	leased       bool
	deadlines    sync.Map
	api          *webrtc.API
	hooks        Hooks

	mu        sync.RWMutex
	rooms     map[RoomKey]*Room
	recorders map[RoomKey]*Recorder // rooms being recorded

	// policies are per participant, shared by every room of the session so a
	// moderation change applies regardless of which room the client is in.
	polMu    sync.RWMutex
	policies map[uuid.UUID]*policyState
}

// NewSFU builds the SFU: default codecs, the audio-level header extension,
// and pion's default interceptors (NACK generator/responder, RTCP sender and
// receiver reports, TWCC) so publishers get congestion-control feedback and
// subscribers get retransmissions.
// NetworkConfig is the SFU's transport configuration (from .env).
//
//   - PublicIPs: public address(es) advertised as host candidates when the
//     server runs behind 1:1 NAT (cloud VMs, containers). Empty = interface IPs.
//   - UDPPortMin/UDPPortMax: restrict ICE/media UDP ports to a firewall range
//     (both zero = OS ephemeral ports).
//   - IncludeLoopback: also gather 127.0.0.1 candidates (single-host
//     development and integration tests only).
type NetworkConfig struct {
	PublicIPs       []string
	UDPPortMin      uint16
	UDPPortMax      uint16
	IncludeLoopback bool
	LoopbackOnly    bool // Isolated single-host media qualification.
}

// NewSFU builds the SFU. cfg configures ICE transport.
func NewSFU(hooks Hooks, cfg NetworkConfig) (*SFU, error) {
	if cfg.LoopbackOnly && len(cfg.PublicIPs) != 0 {
		return nil, fmt.Errorf("sfu: loopback-only conflicts with public addresses")
	}
	m := &webrtc.MediaEngine{}
	if err := m.RegisterDefaultCodecs(); err != nil {
		return nil, fmt.Errorf("sfu: register codecs: %w", err)
	}
	if err := m.RegisterHeaderExtension(webrtc.RTPHeaderExtensionCapability{URI: AudioLevelURI}, webrtc.RTPCodecTypeAudio); err != nil {
		return nil, fmt.Errorf("sfu: register audio level extension: %w", err)
	}
	reg := &interceptor.Registry{}
	if err := webrtc.RegisterDefaultInterceptors(m, reg); err != nil {
		return nil, fmt.Errorf("sfu: register interceptors: %w", err)
	}
	se := webrtc.SettingEngine{}
	if len(cfg.PublicIPs) > 0 {
		se.SetNAT1To1IPs(cfg.PublicIPs, webrtc.ICECandidateTypeHost)
	}
	if cfg.UDPPortMin != 0 || cfg.UDPPortMax != 0 {
		if err := se.SetEphemeralUDPPortRange(cfg.UDPPortMin, cfg.UDPPortMax); err != nil {
			return nil, fmt.Errorf("sfu: udp port range: %w", err)
		}
	}
	se.SetIncludeLoopbackCandidate(cfg.IncludeLoopback || cfg.LoopbackOnly)
	if cfg.LoopbackOnly {
		se.SetIPFilter(func(ip net.IP) bool { return ip.IsLoopback() })
	}
	api := webrtc.NewAPI(webrtc.WithMediaEngine(m), webrtc.WithInterceptorRegistry(reg), webrtc.WithSettingEngine(se))
	if hooks == nil {
		hooks = noopHooks{}
	}
	return &SFU{loopbackOnly: cfg.LoopbackOnly, api: api, hooks: hooks, rooms: map[RoomKey]*Room{}, policies: map[uuid.UUID]*policyState{}}, nil
}

// SetHooks replaces the service callbacks (wired after construction).
func (s *SFU) SetHooks(h Hooks) {
	if h == nil {
		h = noopHooks{}
	}
	s.mu.Lock()
	s.hooks = h
	s.mu.Unlock()
}

func (s *SFU) getHooks() Hooks {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.hooks
}

// NewPeerConnection creates a PeerConnection with the project's ICE servers.
func (s *SFU) NewPeerConnection(ice ICEConfig) (*webrtc.PeerConnection, error) {
	if s.loopbackOnly {
		ice = ICEConfig{}
	}
	return s.api.NewPeerConnection(webrtc.Configuration{ICEServers: ice.Servers()})
}

// Room returns (creating if needed) the room for key.
func (s *SFU) Room(key RoomKey, projectID uuid.UUID) *Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.rooms[key]; ok {
		return r
	}
	r := newRoom(s, key, projectID)
	r.recorder.Store(s.recorders[key])
	s.rooms[key] = r
	slog.Info("sfu: room created", "room", key.String())
	return r
}

// removeRoomIfEmpty drops an empty room from the registry.
func (s *SFU) removeRoomIfEmpty(r *Room) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, ok := s.rooms[r.key]; ok && cur == r && r.connCount() == 0 {
		delete(s.rooms, r.key)
	}
}

// sessionRooms returns every room of a session (main + breakouts).
func (s *SFU) sessionRooms(sessionID uuid.UUID) []*Room {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Room
	for k, r := range s.rooms {
		if k.SessionID == sessionID {
			out = append(out, r)
		}
	}
	return out
}

// CloseSession disconnects every connection of a session with code.
func (s *SFU) CloseSession(sessionID uuid.UUID, code, reason string) {
	s.StopPush(sessionID, uuid.Nil)
	for _, r := range s.sessionRooms(sessionID) {
		r.disconnectAll(code, reason)
	}
	s.polMu.Lock()
	for pid, p := range s.policies {
		if p.sessionID == sessionID {
			delete(s.policies, pid)
		}
	}
	s.polMu.Unlock()
}

// DisconnectParticipant closes every connection of a participant (any room
// of the session). Returns the number of connections closed.
func (s *SFU) DisconnectParticipant(sessionID, participantID uuid.UUID, code, reason string) int {
	n := 0
	for _, r := range s.sessionRooms(sessionID) {
		n += r.disconnectParticipant(participantID, code, reason, "")
	}
	return n
}

// DisconnectPublisher closes only the publisher connections of a participant.
func (s *SFU) DisconnectPublisher(sessionID, participantID uuid.UUID, code, reason string) int {
	n := 0
	for _, r := range s.sessionRooms(sessionID) {
		n += r.disconnectParticipant(participantID, code, reason, RolePublisher)
	}
	return n
}

// SetPolicy installs/updates the server media policy of a participant and
// requests keyframes where video became allowed again.
func (s *SFU) SetPolicy(sessionID, participantID uuid.UUID, p Policy) {
	s.polMu.Lock()
	cur, ok := s.policies[participantID]
	if !ok {
		cur = &policyState{sessionID: sessionID}
		s.policies[participantID] = cur
	}
	prev := cur.snapshot()
	cur.set(p)
	s.polMu.Unlock()
	if (!prev.Camera && p.Camera) || (!prev.Screen && p.Screen) {
		for _, r := range s.sessionRooms(sessionID) {
			r.requestKeyframesFrom(participantID)
		}
	}
}

// policyOf returns the participant's live policy (allow-all if unset).
func (s *SFU) policyOf(participantID uuid.UUID) *policyState {
	s.polMu.RLock()
	p := s.policies[participantID]
	s.polMu.RUnlock()
	return p
}

// Stats counts connections of a project.
type Stats struct {
	Rooms       int
	Sessions    int
	Publishers  int
	Subscribers int
}

// ReceiverStats are per-subscriber forwarding counters (F03 instrumentation).
// ReceivedPackets/Bytes count packets that passed the publisher's policy and
// were written to the forwarding track (application-layer proxy for queue depth).
type ReceiverStats struct {
	ParticipantID   uuid.UUID
	ConnectionID    uuid.UUID
	ReceivedPackets int64
	ReceivedBytes   int64
}

// SessionReceiverStats returns a snapshot of subscriber forwarding depth for
// all subscriber connections in a session. Used by the observability layer.
func (s *SFU) SessionReceiverStats(sessionID uuid.UUID) []ReceiverStats {
	s.mu.RLock()
	var rooms []*Room
	for k, r := range s.rooms {
		if k.SessionID == sessionID {
			rooms = append(rooms, r)
		}
	}
	s.mu.RUnlock()

	var out []ReceiverStats
	for _, r := range rooms {
		r.mu.RLock()
		for _, c := range r.conns {
			if c.Role == RoleSubscriber {
				out = append(out, ReceiverStats{
					ParticipantID:   c.ParticipantID,
					ConnectionID:    c.ID,
					ReceivedPackets: c.ReceivedPackets.Load(),
					ReceivedBytes:   c.ReceivedBytes.Load(),
				})
			}
		}
		r.mu.RUnlock()
	}
	return out
}

// ProjectStats returns live gauges of one project.
func (s *SFU) ProjectStats(projectID uuid.UUID) Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st := Stats{}
	sessions := map[uuid.UUID]bool{}
	for k, r := range s.rooms {
		if r.projectID != projectID {
			continue
		}
		p, sub := r.counts()
		if p+sub == 0 {
			continue
		}
		st.Rooms++
		sessions[k.SessionID] = true
		st.Publishers += p
		st.Subscribers += sub
	}
	st.Sessions = len(sessions)
	return st
}

// SessionPublisherParticipants counts distinct publishing participants of a session.
func (s *SFU) SessionPublisherParticipants(sessionID uuid.UUID) int {
	seen := map[uuid.UUID]bool{}
	for _, r := range s.sessionRooms(sessionID) {
		for _, pid := range r.publisherParticipants() {
			seen[pid] = true
		}
	}
	return len(seen)
}

type noopHooks struct{}

func (noopHooks) TrackStarted(TrackInfo) uuid.UUID                               { return uuid.Nil }
func (noopHooks) TrackSourceChanged(TrackInfo, uuid.UUID)                        {}
func (noopHooks) TrackEnded(TrackInfo, uuid.UUID, TrackStats)                    {}
func (noopHooks) SpeakingChanged(uuid.UUID, uuid.UUID, uuid.UUID, bool, float64) {}

func (s *SFU) SessionRecorders(id uuid.UUID) map[RoomKey]*Recorder {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[RoomKey]*Recorder{}
	for k, r := range s.recorders {
		if k.SessionID == id {
			out[k] = r
		}
	}
	return out
}
