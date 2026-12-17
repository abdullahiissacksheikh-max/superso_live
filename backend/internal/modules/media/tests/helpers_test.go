package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

// sessionDTO is the subset of the session response the tests use.
type sessionDTO struct {
	ID                uuid.UUID  `json:"id"`
	ProjectID         uuid.UUID  `json:"project_id"`
	Status            string     `json:"status"`
	EndedReason       *string    `json:"ended_reason"`
	JoinToken         *string    `json:"join_token"`
	HostParticipantID *uuid.UUID `json:"host_participant_id"`
	CreatedBy         *uuid.UUID `json:"created_by"`
	VoiceRoom         bool       `json:"voice_room"`
}

// participantDTO is the subset of the participant response the tests use.
type participantDTO struct {
	ID                   uuid.UUID  `json:"id"`
	SessionID            uuid.UUID  `json:"session_id"`
	UserID               *uuid.UUID `json:"user_id"`
	Status               string     `json:"status"`
	IsHost               bool       `json:"is_host"`
	IsGuest              bool       `json:"is_guest"`
	ClassroomRole        string     `json:"classroom_role"`
	VoiceRole            *string    `json:"voice_role"`
	ParticipantState     string     `json:"participant_state"`
	IsMuted              bool       `json:"is_muted"`
	ForceMuted           bool       `json:"force_muted"`
	MicrophoneEnabled    bool       `json:"microphone_enabled"`
	CameraEnabled        bool       `json:"camera_enabled"`
	ScreenShareActive    bool       `json:"screen_share_active"`
	CameraPermission     bool       `json:"camera_permission"`
	ScreenPermission     bool       `json:"screen_permission"`
	PublishPermission    bool       `json:"publish_permission"`
	Email                *string    `json:"email"`
	IPAddress            *string    `json:"ip_address"`
	ConnectionScore      *int       `json:"connection_score"`
	IsPublisher          bool       `json:"is_publisher"`
	MicrophonePermission bool       `json:"microphone_permission"`
}

type joinDTO struct {
	Participant  participantDTO `json:"participant"`
	Token        string         `json:"participant_token"`
	Admission    string         `json:"admission"`
	WaitingEntry *struct {
		ID     uuid.UUID `json:"id"`
		Status string    `json:"status"`
	} `json:"waiting_entry"`
	BreakoutRoomID *uuid.UUID `json:"breakout_room_id"`
}

type listDTO struct {
	Items   json.RawMessage `json:"items"`
	Total   int64           `json:"total"`
	HasMore bool            `json:"has_more"`
}

// sdk builds SDK paths.
func sdk(format string, a ...interface{}) string { return "/v1/media" + fmt.Sprintf(format, a...) }

// adm builds Admin paths for a tenant.
func adm(tn *tenant, format string, a ...interface{}) string {
	return "/api/v1/projects/" + tn.ProjectID.String() + "/media" + fmt.Sprintf(format, a...)
}

// createLiveSession creates a session owned by owner (nil = server-managed)
// with extra body fields, starts it, and returns it.
func createLiveSession(t *testing.T, e *env, tn *tenant, owner *endUser, extra map[string]any) sessionDTO {
	t.Helper()
	body := map[string]any{"title": "Test session"}
	for k, v := range extra {
		body[k] = v
	}
	rq := req{Method: "POST", Path: sdk("/sessions"), APIKey: tn.WriteKey, Body: body}
	if owner != nil {
		rq.Bearer = owner.Token
	}
	r := do(t, e, rq)
	expect(t, r, 201, "")
	var s sessionDTO
	r.into(t, &s)
	start := req{Method: "POST", Path: sdk("/sessions/%s/start", s.ID), APIKey: tn.WriteKey}
	if owner != nil {
		start.Bearer = owner.Token
	}
	r = do(t, e, start)
	expect(t, r, 200, "")
	r.into(t, &s)
	return s
}

// join admits a user (or a guest when u is nil).
func join(t *testing.T, e *env, tn *tenant, sessionID uuid.UUID, u *endUser, body map[string]any) (*joinDTO, *resp) {
	t.Helper()
	rq := req{Method: "POST", Path: sdk("/sessions/%s/join", sessionID), APIKey: tn.WriteKey, Body: body}
	if u != nil {
		rq.Bearer = u.Token
	}
	r := do(t, e, rq)
	if r.Status != 200 {
		return nil, r
	}
	var j joinDTO
	r.into(t, &j)
	return &j, r
}

func mustJoin(t *testing.T, e *env, tn *tenant, sessionID uuid.UUID, u *endUser, body map[string]any) *joinDTO {
	t.Helper()
	j, r := join(t, e, tn, sessionID, u, body)
	if j == nil {
		t.Fatalf("join failed: %d %s", r.Status, r.Raw)
	}
	return j
}

// moderate performs a host moderation action via the SDK.
func moderate(t *testing.T, e *env, tn *tenant, sessionID, target uuid.UUID, actor *endUser, action string, body map[string]any) *resp {
	t.Helper()
	return do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/%s", sessionID, target, action),
		APIKey: tn.WriteKey, Bearer: actor.Token, Body: body})
}

const time2s = 2 * time.Second

// wsStatus performs a WebSocket upgrade handshake and returns the HTTP
// status (101 when the upgrade is accepted).
func wsStatus(t *testing.T, e *env, path string) int {
	t.Helper()
	hr, _ := http.NewRequest("GET", e.base+path, nil)
	hr.Header.Set("Connection", "Upgrade")
	hr.Header.Set("Upgrade", "websocket")
	hr.Header.Set("Sec-WebSocket-Version", "13")
	hr.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	res, err := e.client.Do(hr)
	if err != nil {
		t.Fatalf("ws handshake: %v", err)
	}
	res.Body.Close()
	return res.StatusCode
}

// trustedKey returns a server key the project owner marked as trusted.
func trustedKey(t *testing.T, e *env, tn *tenant) string {
	t.Helper()
	key := insertKey(t, e, tn, `["read","write","delete"]`)
	mustExec(t, e, `UPDATE api_keys SET trusted_server=TRUE WHERE project_id=$1 AND key_prefix=$2`, tn.ProjectID, key[:12])
	return key
}
