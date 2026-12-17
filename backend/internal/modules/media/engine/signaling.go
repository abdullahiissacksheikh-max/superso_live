package engine

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gofiber/websocket/v2"
	"github.com/google/uuid"
	"github.com/pion/webrtc/v3"
)

// ICEServerConfig is the ICE server descriptor sent to the client in `ready`.
type ICEServerConfig struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// MediaConstraints are client capture/encoding hints from project settings.
// The SFU does not transcode; SDKs apply these to getUserMedia/encodings.
type MediaConstraints struct {
	MaxVideoBitrateKbps int    `json:"max_video_bitrate_kbps"`
	MaxAudioBitrateKbps int    `json:"max_audio_bitrate_kbps"`
	Resolution          string `json:"resolution"`
	FPS                 int    `json:"fps"`
	NoiseSuppression    bool   `json:"noise_suppression"`
	EchoCancellation    bool   `json:"echo_cancellation"`
	Simulcast           bool   `json:"simulcast"` // always false: single-layer SFU
}

// SignalMessage is the WebSocket signaling frame.
//
//	client → server: offer | answer | ice_candidate (| ice-candidate) | ping | track_info
//	server → client: ready | offer | answer | ice_candidate | pong | error | disconnect
//
// SDP/ICE payloads are accepted at top level or inside `data`, and emitted in
// both shapes, so every SDK convention interoperates.
type SignalMessage struct {
	Type       string            `json:"type"`
	SDP        string            `json:"sdp,omitempty"`
	SDPType    string            `json:"sdp_type,omitempty"`
	Candidate  *ICECandidate     `json:"candidate,omitempty"`
	Role       string            `json:"role,omitempty"`
	Error      string            `json:"error,omitempty"`
	Code       string            `json:"code,omitempty"`
	Reason     string            `json:"reason,omitempty"`
	ICEServers []ICEServerConfig `json:"ice_servers,omitempty"`
	Timestamp  int64             `json:"timestamp"`

	// ready extras
	SessionID        string            `json:"session_id,omitempty"`
	ParticipantID    string            `json:"participant_id,omitempty"`
	ParticipantToken string            `json:"participant_token,omitempty"`
	BreakoutRoomID   string            `json:"breakout_room_id,omitempty"`
	MediaConstraints *MediaConstraints `json:"media_constraints,omitempty"`

	// track_info
	TrackID string `json:"track_id,omitempty"`
	Source  string `json:"source,omitempty"`

	Data *signalPayload `json:"data,omitempty"`
}

type signalPayload struct {
	Type          string  `json:"type,omitempty"`
	SDP           string  `json:"sdp,omitempty"`
	Candidate     string  `json:"candidate,omitempty"`
	SDPMid        *string `json:"sdpMid,omitempty"`
	SDPMLineIndex *uint16 `json:"sdpMLineIndex,omitempty"`
	TrackID       string  `json:"track_id,omitempty"`
	Source        string  `json:"source,omitempty"`
}

// ICECandidate carries a trickle ICE candidate.
type ICECandidate struct {
	Candidate     string `json:"candidate"`
	SDPMid        string `json:"sdpMid"`
	SDPMLineIndex uint16 `json:"sdpMLineIndex"`
}

func (m *SignalMessage) normalizeInbound() {
	if m.Data == nil {
		return
	}
	if m.SDP == "" {
		m.SDP = m.Data.SDP
	}
	if m.SDPType == "" {
		m.SDPType = m.Data.Type
	}
	if m.Candidate == nil && m.Data.Candidate != "" {
		c := &ICECandidate{Candidate: m.Data.Candidate}
		if m.Data.SDPMid != nil {
			c.SDPMid = *m.Data.SDPMid
		}
		if m.Data.SDPMLineIndex != nil {
			c.SDPMLineIndex = *m.Data.SDPMLineIndex
		}
		m.Candidate = c
	}
	if m.TrackID == "" {
		m.TrackID = m.Data.TrackID
	}
	if m.Source == "" {
		m.Source = m.Data.Source
	}
}

func (m SignalMessage) withEnvelope() SignalMessage {
	switch m.Type {
	case "offer", "answer":
		if m.SDP != "" && m.Data == nil {
			m.Data = &signalPayload{Type: m.SDPType, SDP: m.SDP}
		}
	case "ice_candidate":
		if m.Candidate != nil && m.Data == nil {
			mid, idx := m.Candidate.SDPMid, m.Candidate.SDPMLineIndex
			m.Data = &signalPayload{Candidate: m.Candidate.Candidate, SDPMid: &mid, SDPMLineIndex: &idx}
		}
	}
	return m
}

// Session is the configuration of one signaling connection.
type Session struct {
	Epoch            int64
	WS               *websocket.Conn
	SFU              *SFU
	Room             RoomKey
	ProjectID        uuid.UUID
	ParticipantID    uuid.UUID
	ParticipantToken string
	Role             string
	ICE              ICEConfig
	Constraints      MediaConstraints
	IdleTimeout      time.Duration
	// OnDisconnect is invoked exactly once after the connection is torn
	// down, with the server-initiated close code ("" for a client close).
	OnPing       func()
	OnDisconnect func(connID uuid.UUID, serverCode string)

	writeMu    sync.Mutex
	writesDone bool // set when Run returns: the socket goes back to the pool
	closeMu    sync.Mutex
	serverCode string
}

// Run drives the connection until the WebSocket closes. It blocks.
func (s *Session) Run() {
	connID := uuid.New()
	// Registered first so it runs last: once Run returns the WebSocket is
	// released (and pooled) by the upgrader, so late writes from Pion
	// callbacks (renegotiation after Leave, ICE candidates) must be dropped
	// instead of reaching a recycled connection.
	defer func() {
		s.writeMu.Lock()
		s.writesDone = true
		s.writeMu.Unlock()
	}()
	defer func() {
		if s.OnDisconnect != nil {
			s.closeMu.Lock()
			code := s.serverCode
			s.closeMu.Unlock()
			s.OnDisconnect(connID, code)
		}
	}()

	pc, err := s.SFU.NewPeerConnection(s.ICE)
	if err != nil {
		slog.Error("signaling: peer connection failed", "error", err)
		s.sendError("PEER_CONNECTION_FAILED", "could not create peer connection")
		return
	}
	room := s.SFU.Room(s.Room, s.ProjectID)
	conn := &Conn{Epoch: s.Epoch, ID: connID, ParticipantID: s.ParticipantID, Role: s.Role, PC: pc}

	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		ci := c.ToJSON()
		out := &ICECandidate{Candidate: ci.Candidate}
		if ci.SDPMid != nil {
			out.SDPMid = *ci.SDPMid
		}
		if ci.SDPMLineIndex != nil {
			out.SDPMLineIndex = *ci.SDPMLineIndex
		}
		s.send(SignalMessage{Type: "ice_candidate", Candidate: out})
	})
	pc.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		if st == webrtc.PeerConnectionStateConnected && s.Role == RoleSubscriber {
			go room.RequestKeyframes()
		}
	})

	if s.Role == RolePublisher {
		pc.OnTrack(func(remote *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
			room.Publish(conn, remote, receiver)
		})
	} else {
		// Registered before Join so the offers for existing tracks fire.
		pc.OnNegotiationNeeded(func() {
			offer, err := pc.CreateOffer(nil)
			if err != nil {
				s.sendError("SDP_ERROR", "failed to create offer")
				return
			}
			if err := pc.SetLocalDescription(offer); err != nil {
				s.sendError("SDP_ERROR", "failed to set local description")
				return
			}
			s.send(SignalMessage{Type: "offer", SDP: offer.SDP, SDPType: "offer"})
		})
	}

	if !room.Join(conn, func(code, reason string) {
		s.closeMu.Lock()
		if s.serverCode == "" {
			s.serverCode = code
		}
		s.closeMu.Unlock()
		s.send(SignalMessage{Type: "disconnect", Code: code, Reason: reason})
		s.writeMu.Lock()
		if !s.writesDone {
			_ = s.WS.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(4000, code), time.Now().Add(time.Second))
			_ = s.WS.Close()
		}
		s.writeMu.Unlock()
	}) {
		_ = pc.Close()
		s.SFU.removeRoomIfEmpty(room)
		return
	}
	defer room.Leave(conn)

	ready := SignalMessage{
		Type: "ready", Role: s.Role, ICEServers: s.ICE.ClientServers(),
		SessionID: s.Room.SessionID.String(), ParticipantID: s.ParticipantID.String(),
		ParticipantToken: s.ParticipantToken, MediaConstraints: &s.Constraints,
	}
	if s.Room.BreakoutID != uuid.Nil {
		ready.BreakoutRoomID = s.Room.BreakoutID.String()
	}
	s.send(ready)

	for {
		if s.IdleTimeout > 0 {
			_ = s.WS.SetReadDeadline(time.Now().Add(s.IdleTimeout))
		}
		_, raw, err := s.WS.ReadMessage()
		if err != nil {
			if ne, ok := err.(interface{ Timeout() bool }); ok && ne.Timeout() {
				s.closeMu.Lock()
				if s.serverCode == "" {
					s.serverCode = "MEDIA_CONNECTION_TIMEOUT"
				}
				s.closeMu.Unlock()
			}
			return
		}
		var msg SignalMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			s.sendError("INVALID_MESSAGE", "message must be a JSON object with a 'type' field")
			continue
		}
		msg.normalizeInbound()
		switch msg.Type {
		case "offer":
			if s.Role != RolePublisher {
				s.sendError("INVALID_MESSAGE", "only publisher connections send offers")
				continue
			}
			answerSDP, public, err := answerPublisherOffer(pc, msg.SDP)
			if err != nil {
				slog.Warn("signaling: publisher offer failed", "session_id", s.Room.SessionID, "participant_id", s.ParticipantID, "reason", public, "error", err)
				s.sendError("SDP_ERROR", public)
				continue
			}
			s.send(SignalMessage{Type: "answer", SDP: answerSDP, SDPType: "answer"})
		case "answer":
			if s.Role != RoleSubscriber {
				s.sendError("INVALID_MESSAGE", "only subscriber connections send answers")
				continue
			}
			if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: msg.SDP}); err != nil {
				s.sendError("SDP_ERROR", "invalid answer")
			}
		case "ice_candidate", "ice-candidate":
			if msg.Candidate == nil {
				continue
			}
			mid, idx := msg.Candidate.SDPMid, msg.Candidate.SDPMLineIndex
			_ = pc.AddICECandidate(webrtc.ICECandidateInit{Candidate: msg.Candidate.Candidate, SDPMid: &mid, SDPMLineIndex: &idx})
		case "track_info":
			if s.Role == RolePublisher && msg.TrackID != "" {
				room.Label(conn, msg.TrackID, msg.Source)
			}
		case "ping":
			s.send(SignalMessage{Type: "pong"})
			if s.OnPing != nil {
				s.OnPing()
			}
		default:
			s.sendError("UNKNOWN_TYPE", "unrecognised message type")
		}
	}
}

func (s *Session) send(msg SignalMessage) {
	msg.Timestamp = time.Now().UnixMilli()
	raw, err := json.Marshal(msg.withEnvelope())
	if err != nil {
		return
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if s.writesDone {
		return
	}
	_ = s.WS.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_ = s.WS.WriteMessage(websocket.TextMessage, raw)
}

func (s *Session) sendError(code, message string) {
	// A signaling failure (bad SDP, PeerConnection error) used to reach only the
	// client; operators could not diagnose a failed session from server logs.
	// Malformed / out-of-role client frames are client-caused and cheap to
	// generate, so they are DEBUG (no log amplification); server-side SDP or
	// PeerConnection failures stay WARN for diagnosis.
	level := slog.LevelWarn
	if code == "INVALID_MESSAGE" || code == "UNKNOWN_TYPE" {
		level = slog.LevelDebug
	}
	slog.Log(context.Background(), level, "signaling: error frame sent", "code", code, "message", message,
		"project_id", s.ProjectID, "session_id", s.Room.SessionID, "participant_id", s.ParticipantID, "role", s.Role)
	s.send(SignalMessage{Type: "error", Code: code, Error: message})
}
