package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// PermissionAudit is a single immutable entry in the permission audit trail.
// Rows are never updated or deleted — only inserted. The complete history of
// every permission change for every participant is preserved here.
//
// Applies uniformly to video sessions, voice rooms, and screen share actions.
type PermissionAudit struct {
	ID            uuid.UUID `db:"id"             json:"id"`
	SessionID     uuid.UUID `db:"session_id"     json:"session_id"`
	ParticipantID uuid.UUID `db:"participant_id" json:"participant_id"`
	ProjectID     uuid.UUID `db:"project_id"     json:"project_id"`

	// ChangedBy is the participant ID of the moderator/host who triggered the change.
	// NULL when the change was triggered by the participant themselves (e.g. cancel request).
	ChangedBy *uuid.UUID `db:"changed_by" json:"changed_by,omitempty"`

	// Action describes what happened.
	// Examples: grant_camera, revoke_camera, grant_microphone, revoke_microphone,
	//           grant_screen, revoke_screen, approve_stage, reject_stage,
	//           promote, demote, remove_stage, mute, unmute, kick, pin, unpin,
	//           spotlight, unspotlight, request_camera, request_microphone,
	//           request_screen, request_stage, cancel_request
	Action string `db:"action" json:"action"`

	// PreviousState is a JSON snapshot of relevant participant fields before the change.
	PreviousState json.RawMessage `db:"previous_state" json:"previous_state,omitempty"`
	// NewState is a JSON snapshot of relevant participant fields after the change.
	NewState json.RawMessage `db:"new_state"      json:"new_state,omitempty"`

	// Reason is an optional note supplied by the moderator or participant.
	Reason *string `db:"reason" json:"reason,omitempty"`

	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// PermissionSnapshot is the minimal set of participant fields captured in
// PreviousState / NewState for every audit entry. Kept small and stable.
type PermissionSnapshot struct {
	ParticipantState     string `json:"participant_state"`
	CameraPermission     bool   `json:"camera_permission"`
	MicrophonePermission bool   `json:"microphone_permission"`
	ScreenPermission     bool   `json:"screen_permission"`
	PublishPermission    bool   `json:"publish_permission"`
	CanUnmute            bool   `json:"can_unmute"`
	IsMuted              bool   `json:"is_muted"`
	IsPinned             bool   `json:"is_pinned"`
	IsSpotlighted        bool   `json:"is_spotlighted"`
}

// PermissionStats is a real-time breakdown of participant permission states
// across all live sessions for a project. Returned by GetOverview.
type PermissionStats struct {
	PendingRequests int `json:"pending_requests"`
	WaitingUsers    int `json:"waiting_users"`
	Audience        int `json:"audience"`        // viewer state
	OnStage         int `json:"on_stage"`        // accepted + stage states
	Publishing      int `json:"publishing"`      // publisher state
	ScreenSharing   int `json:"screen_sharing"`  // presenter state
	Muted           int `json:"muted"`           // muted state or is_muted=true
	CameraDisabled  int `json:"camera_disabled"` // camera_permission=false
	Pinned          int `json:"pinned"`
	Spotlighted     int `json:"spotlighted"`
}
