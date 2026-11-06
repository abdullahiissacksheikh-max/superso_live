package service

import (
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
)

// ── Actors ────────────────────────────────────────────────────────────────────

// ActorKind identifies who performs an operation.
type ActorKind string

const (
	ActorAdmin       ActorKind = "admin"       // dashboard developer (project owner)
	ActorParticipant ActorKind = "participant" // end user / guest acting as a session participant
	ActorAPIKey      ActorKind = "api_key"     // server-side app acting with an API key only
	ActorSystem      ActorKind = "system"      // lifecycle sweeper, SFU callbacks
)

// Actor is the authenticated principal of a request.
type Actor struct {
	Kind        ActorKind
	ProjectID   uuid.UUID
	AdminID     *uuid.UUID             // ActorAdmin
	UserID      *uuid.UUID             // end-user JWT subject, if any
	Participant *model.LiveParticipant // ActorParticipant acting within a session
}

// AdminActor builds a dashboard actor.
func AdminActor(projectID, adminID uuid.UUID) Actor {
	return Actor{Kind: ActorAdmin, ProjectID: projectID, AdminID: &adminID}
}

// SystemActor builds the internal actor.
func SystemActor(projectID uuid.UUID) Actor { return Actor{Kind: ActorSystem, ProjectID: projectID} }

// ParticipantActor builds an actor acting as a session participant.
func ParticipantActor(projectID uuid.UUID, p *model.LiveParticipant) Actor {
	return Actor{Kind: ActorParticipant, ProjectID: projectID, UserID: p.UserID, Participant: p}
}

// id is the audit/permission identity of the actor (participant id for
// participants, admin id for admins, nil otherwise).
func (a Actor) id() *uuid.UUID {
	switch a.Kind {
	case ActorParticipant:
		if a.Participant != nil {
			id := a.Participant.ID
			return &id
		}
	case ActorAdmin:
		return a.AdminID
	}
	return nil
}

// participantID returns the acting participant's id (nil for non-participants).
// Stored in participant-referencing columns (approved_by, reviewed_by, …).
func (a Actor) participantID() *uuid.UUID {
	if a.Kind == ActorParticipant && a.Participant != nil {
		id := a.Participant.ID
		return &id
	}
	return nil
}

// ── Rank hierarchy ────────────────────────────────────────────────────────────

// Privilege ranks — see contract §2. Higher outranks lower.
const (
	RankParticipant = 0
	RankModerator   = 40
	RankAssistant   = 60
	RankTeacher     = 80
	RankOwner       = 100
	RankAdmin       = 1000 // dashboard / project owner: outranks every participant
)

// RankOf computes a participant's rank in its session. This is the single Go
// definition; repository.PrivilegedSQL is its SQL twin.
func RankOf(s *model.LiveSession, p *model.LiveParticipant) int {
	if p == nil || p.Status.IsRemoved() {
		return RankParticipant
	}
	if (s != nil && s.HostParticipantID != nil && *s.HostParticipantID == p.ID) ||
		p.ClassroomRole == model.ClassroomRoleOwner ||
		(p.VoiceRole != nil && *p.VoiceRole == model.VoiceRoleHost) {
		return RankOwner
	}
	switch p.ClassroomRole {
	case model.ClassroomRoleTeacher, model.ClassroomRoleCoHost:
		return RankTeacher
	case model.ClassroomRoleAssistantTeacher:
		return RankAssistant
	case model.ClassroomRoleModerator:
		return RankModerator
	}
	if (p.VoiceRole != nil && *p.VoiceRole == model.VoiceRoleModerator) || p.Role == model.ParticipantRoleModerator {
		return RankModerator
	}
	return RankParticipant
}

// IsPrivileged reports whether a participant holds moderation authority.
func IsPrivileged(s *model.LiveSession, p *model.LiveParticipant) bool {
	return RankOf(s, p) >= RankModerator
}

// actorRank is the rank of an actor within a session.
func actorRank(s *model.LiveSession, a Actor) int {
	switch a.Kind {
	case ActorAdmin, ActorSystem, ActorAPIKey:
		return RankAdmin
	case ActorParticipant:
		return RankOf(s, a.Participant)
	}
	return RankParticipant
}

// roleRank is the rank a classroom role grants.
func roleRank(r model.ClassroomRole) int {
	switch r {
	case model.ClassroomRoleOwner:
		return RankOwner
	case model.ClassroomRoleTeacher, model.ClassroomRoleCoHost:
		return RankTeacher
	case model.ClassroomRoleAssistantTeacher:
		return RankAssistant
	case model.ClassroomRoleModerator:
		return RankModerator
	}
	return RankParticipant
}

// ── Publish & media policy ────────────────────────────────────────────────────

// MayPublish reports whether a participant may open a publisher connection.
func MayPublish(s *model.LiveSession, p *model.LiveParticipant) bool {
	if IsPrivileged(s, p) {
		return true
	}
	if s.VoiceRoom {
		if p.VoiceRole == nil {
			return false
		}
		switch *p.VoiceRole {
		case model.VoiceRoleHost, model.VoiceRoleModerator, model.VoiceRoleSpeaker:
			return true
		}
		return s.AllowListenersToSpeak && s.RoomType == model.VoiceRoomTypeOpen
	}
	if s.SessionMode == model.SessionModeWebinar {
		return p.PublishPermission
	}
	return true
}

// MediaPolicy computes the SFU policy of a participant from server state.
func MediaPolicy(s *model.LiveSession, p *model.LiveParticipant) engine.Policy {
	privileged := IsPrivileged(s, p)
	audio := p.MicrophonePermission && !p.ForceMuted && !p.IsMuted
	if s.VoiceRoom && !privileged && !MayPublish(s, p) {
		audio = false
	}
	// Voice rooms are audio-only: video is never forwarded.
	camera := !s.VoiceRoom && p.CameraPermission && !p.VideoHidden
	screen := !s.VoiceRoom && (privileged || p.ScreenPermission)
	if p.Status.IsRemoved() {
		audio, camera, screen = false, false, false
	}
	return engine.Policy{Audio: audio, Camera: camera, Screen: screen}
}

// DefaultScreenPermission is the screen permission a new participant starts
// with: granted in sessions that allow screen sharing (except webinars, where
// only the stage may present), otherwise it must be requested and approved.
func DefaultScreenPermission(s *model.LiveSession) bool {
	return s.ScreenShareEnabled && !s.VoiceRoom && s.SessionMode != model.SessionModeWebinar
}

// CanSelfEnable checks a participant's own media-state change against policy.
// Returns "" when allowed, or the reason it is forbidden.
func CanSelfEnable(s *model.LiveSession, p *model.LiveParticipant, source string) string {
	switch source {
	case engine.SourceMicrophone:
		if p.ForceMuted {
			return "microphone is force-muted by a moderator"
		}
		if !p.MicrophonePermission {
			return "microphone permission has been revoked"
		}
		if p.IsMuted && (!p.CanUnmute || !s.AllowSelfUnmute) {
			return "a moderator muted you; self-unmute is not allowed"
		}
		if s.VoiceRoom && !MayPublish(s, p) {
			return "only speakers can use the microphone in this room"
		}
	case engine.SourceCamera:
		if !p.CameraPermission {
			return "camera permission has been revoked"
		}
		if s.VoiceRoom {
			return "voice rooms are audio-only"
		}
	case engine.SourceScreen:
		if s.VoiceRoom {
			return "voice rooms are audio-only"
		}
		if !IsPrivileged(s, p) && !p.ScreenPermission {
			return "screen sharing requires permission"
		}
	}
	return ""
}
