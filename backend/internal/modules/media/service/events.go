package service

import (
	"context"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/dto"
	"superso.io/core/internal/modules/media/model"
	realtimeEngine "superso.io/core/internal/modules/realtime/engine"
)

// Publisher delivers Media realtime events. Events are published AFTER the
// durable state change they describe has been committed — Realtime is
// synchronisation, PostgreSQL is the source of truth.
type Publisher interface {
	Publish(projectID, sessionID uuid.UUID, event string, data map[string]interface{})
	// PublishToUsers delivers a role-scoped event only to the listed user IDs
	// (F04 event authorization / audience predicate).
	PublishToUsers(projectID, sessionID uuid.UUID, event string, data map[string]interface{}, userIDs []string)
}

// Channel returns the realtime channel of a session.
func Channel(sessionID uuid.UUID) string { return "media." + sessionID.String() }

type hubPublisher struct{ hub *realtimeEngine.Hub }

func (h *hubPublisher) Publish(projectID, sessionID uuid.UUID, event string, data map[string]interface{}) {
	h.hub.Broadcast(realtimeEngine.BroadcastRequest{
		ProjectID: projectID, Channel: Channel(sessionID), Event: event, Data: data,
	})
}

func (h *hubPublisher) PublishToUsers(projectID, sessionID uuid.UUID, event string, data map[string]interface{}, userIDs []string) {
	h.hub.Broadcast(realtimeEngine.BroadcastRequest{
		ProjectID: projectID, Channel: Channel(sessionID), Event: event, Data: data,
		AudienceUserIDs: userIDs,
	})
}

type noopPublisher struct{}

func (noopPublisher) Publish(uuid.UUID, uuid.UUID, string, map[string]interface{})               {}
func (noopPublisher) PublishToUsers(uuid.UUID, uuid.UUID, string, map[string]interface{}, []string) {}

// Canonical event names — contract §10. Nothing outside this list is emitted.
const (
	EvSessionStarted  = "session_started"
	EvSessionUpdated  = "session_updated"
	EvSessionEnded    = "session_ended"
	EvSessionArchived = "session_archived"
	EvRoomEmpty       = "room_empty"
	EvHostLeft        = "host_left"
	EvHostReturned    = "host_returned"

	EvParticipantJoined       = "participant_joined"
	EvParticipantLeft         = "participant_left"
	EvParticipantReconnected  = "participant_reconnected"
	EvParticipantKicked       = "participant_kicked"
	EvParticipantBanned       = "participant_banned"
	EvParticipantMediaState   = "participant_media_state_changed"
	EvParticipantSpeaking     = "participant_speaking_changed"
	EvParticipantStateChanged = "participant_state_changed"
	EvParticipantRoleChanged  = "participant_role_changed"

	EvRequestedStage     = "participant_requested_stage"
	EvCancelledRequest   = "participant_cancelled_request"
	EvStageApproved      = "participant_stage_approved"
	EvStageRejected      = "participant_stage_rejected"
	EvInvitedToStage     = "participant_invited_to_stage"
	EvInviteAccepted     = "participant_invite_accepted"
	EvInviteDeclined     = "participant_invite_declined"
	EvRemovedFromStage   = "participant_removed_stage"
	EvPromoted           = "participant_promoted"
	EvDemoted            = "participant_demoted"
	EvCameraRequested    = "camera_requested"
	EvMicRequested       = "microphone_requested"
	EvScreenRequested    = "screen_requested"
	EvCameraGranted      = "camera_permission_granted"
	EvCameraRevoked      = "camera_permission_revoked"
	EvCameraRejected     = "camera_permission_rejected"
	EvMicGranted         = "microphone_permission_granted"
	EvMicRevoked         = "microphone_permission_revoked"
	EvMicRejected        = "microphone_permission_rejected"
	EvScreenGranted      = "screen_permission_granted"
	EvScreenRevoked      = "screen_permission_revoked"
	EvScreenRejected     = "screen_permission_rejected"
	EvScreenShareStarted = "screen_share_started"
	EvScreenShareStopped = "screen_share_stopped"
	EvMuted              = "participant_muted"
	EvUnmuted            = "participant_unmuted"
	EvForceMuted         = "participant_force_muted"
	EvForceMuteCleared   = "participant_force_mute_cleared"
	EvVideoHidden        = "participant_video_hidden"
	EvVideoVisible       = "participant_video_visible"
	EvPinned             = "participant_pinned"
	EvUnpinned           = "participant_unpinned"
	EvSpotlighted        = "participant_spotlighted"
	EvUnspotlighted      = "participant_unspotlighted"

	EvVoiceStarted          = "voice_room.started"
	EvVoiceUpdated          = "voice_room.updated"
	EvVoiceJoined           = "voice.participant_joined"
	EvVoiceHandRaised       = "voice.hand_raised"
	EvVoiceHandLowered      = "voice.hand_lowered"
	EvVoiceSpeakerPromoted  = "voice.speaker_promoted"
	EvVoiceSpeakerRemoved   = "voice.speaker_removed"
	EvVoiceMuted            = "voice.muted"
	EvVoiceUnmuted          = "voice.unmuted"
	EvVoiceHostChanged      = "voice.host_changed"
	EvVoiceModeratorAdded   = "voice.moderator_added"
	EvVoiceModeratorRemoved = "voice.moderator_removed"

	EvBreakoutCreated           = "breakout.created"
	EvBreakoutUpdated           = "breakout.updated"
	EvBreakoutClosed            = "breakout.closed"
	EvBreakoutDeleted           = "breakout.deleted"
	EvBreakoutParticipantJoined = "breakout.participant_joined"
	EvBreakoutParticipantLeft   = "breakout.participant_left"

	EvWaitingJoined   = "waiting.participant_joined"
	EvWaitingAdmitted = "waiting.admitted"
	EvWaitingRejected = "waiting.rejected"
	EvWaitingBanned   = "waiting.banned"

	EvAttendanceJoined     = "attendance.joined"
	EvAttendanceLeft       = "attendance.left"
	EvSpeakerQueueUpdated  = "speaker_queue.updated"
	EvSpeakerQueuePromoted = "speaker_queue.promoted"
	EvSpeakerQueueDone     = "speaker_queue.done"

	// F05 opt-in succession
	EvSuccessionOffered  = "succession.offered"
	EvSuccessionAccepted = "succession.accepted"
	EvSuccessionDeclined = "succession.declined"

	// F06 calling lifecycle
	EvCallInvited   = "call.invited"
	EvCallAccepted  = "call.accepted"
	EvCallDeclined  = "call.declined"
	EvCallMissed    = "call.missed"
	EvCallCancelled = "call.cancelled"

	// F09 recording consent and processing jobs
	EvRecordingConsentRequested = "recording.consent_requested"
	EvRecordingConsentUpdated   = "recording.consent_updated"
	EvRecordingStarted          = "recording.started"
	EvRecordingStopped          = "recording.stopped"
	EvJobCreated                = "job.created"
	EvJobStateChanged           = "job.state_changed"
	EvJobDone                   = "job.done"
	EvJobFailed                 = "job.failed"

	// F10 viewer leases
	EvViewerLeaseExpiring = "viewer.lease_expiring"

	// F12 E2EE key announcement
	EvE2EEKeyAnnounced = "e2ee.key_announced"
	EvE2EEEpochChanged = "e2ee.epoch_changed"

	// F12 RTMP ingest
	EvRtmpSourceLive  = "rtmp.source_live"
	EvRtmpSourceEnded = "rtmp.source_ended"

	// F12 AI pipeline
	EvAIJobRequested  = "ai.job_requested"
	EvAIJobCancelled  = "ai.job_cancelled"
	EvAIJobCompleted  = "ai.job_completed"
	EvAIJobFailed     = "ai.job_failed"

	// F12 SIP/telephony
	EvSipLegDialing   = "sip.leg_dialing"
	EvSipLegConnected = "sip.leg_connected"
	EvSipLegEnded     = "sip.leg_ended"
)

// AllEvents lists every canonical event (used by tests and the event matrix).
var AllEvents = []string{
	EvSessionStarted, EvSessionUpdated, EvSessionEnded, EvSessionArchived, EvRoomEmpty, EvHostLeft, EvHostReturned,
	EvParticipantJoined, EvParticipantLeft, EvParticipantReconnected, EvParticipantKicked, EvParticipantBanned,
	EvParticipantMediaState, EvParticipantSpeaking, EvParticipantStateChanged, EvParticipantRoleChanged,
	EvRequestedStage, EvCancelledRequest, EvStageApproved, EvStageRejected, EvInvitedToStage, EvInviteAccepted,
	EvInviteDeclined, EvRemovedFromStage, EvPromoted, EvDemoted, EvCameraRequested, EvMicRequested, EvScreenRequested,
	EvCameraGranted, EvCameraRevoked, EvCameraRejected, EvMicGranted, EvMicRevoked, EvMicRejected,
	EvScreenGranted, EvScreenRevoked, EvScreenRejected,
	EvScreenShareStarted, EvScreenShareStopped, EvMuted, EvUnmuted, EvForceMuted, EvForceMuteCleared,
	EvVideoHidden, EvVideoVisible, EvPinned, EvUnpinned, EvSpotlighted, EvUnspotlighted,
	EvVoiceStarted, EvVoiceUpdated, EvVoiceJoined, EvVoiceHandRaised, EvVoiceHandLowered, EvVoiceSpeakerPromoted,
	EvVoiceSpeakerRemoved, EvVoiceMuted, EvVoiceUnmuted, EvVoiceHostChanged, EvVoiceModeratorAdded, EvVoiceModeratorRemoved,
	EvBreakoutCreated, EvBreakoutUpdated, EvBreakoutClosed, EvBreakoutDeleted, EvBreakoutParticipantJoined, EvBreakoutParticipantLeft,
	EvWaitingJoined, EvWaitingAdmitted, EvWaitingRejected, EvWaitingBanned,
	EvAttendanceJoined, EvAttendanceLeft, EvSpeakerQueueUpdated, EvSpeakerQueuePromoted, EvSpeakerQueueDone,
	EvSuccessionOffered, EvSuccessionAccepted, EvSuccessionDeclined,
	EvCallInvited, EvCallAccepted, EvCallDeclined, EvCallMissed, EvCallCancelled,
	EvRecordingConsentRequested, EvRecordingConsentUpdated, EvRecordingStarted, EvRecordingStopped,
	EvJobCreated, EvJobStateChanged, EvJobDone, EvJobFailed,
	EvViewerLeaseExpiring,
	EvE2EEKeyAnnounced, EvE2EEEpochChanged,
	EvRtmpSourceLive, EvRtmpSourceEnded,
	EvAIJobRequested, EvAIJobCancelled, EvAIJobCompleted, EvAIJobFailed,
	EvSipLegDialing, EvSipLegConnected, EvSipLegEnded,
}

// emit publishes an event with the mandatory session_id field.
func (s *MediaServices) emit(projectID, sessionID uuid.UUID, event string, data map[string]interface{}) {
	if data == nil {
		data = map[string]interface{}{}
	}
	data["session_id"] = sessionID
	s.events.Publish(projectID, sessionID, event, data)
	s.bus.publish(Event{ProjectID: projectID, SessionID: sessionID, Event: event, Data: data, At: s.now()})
}

// emitToUsers delivers a role-scoped event only to the listed user IDs (F04).
// Use for personally-addressed events (e.g. succession offer to a specific user).
func (s *MediaServices) emitToUsers(projectID, sessionID uuid.UUID, event string, data map[string]interface{}, userIDs []string) {
	if data == nil {
		data = map[string]interface{}{}
	}
	data["session_id"] = sessionID
	s.events.PublishToUsers(projectID, sessionID, event, data, userIDs)
	s.bus.publish(Event{ProjectID: projectID, SessionID: sessionID, Event: event, Data: data, At: s.now()})
}

// emitToPrivileged delivers an event only to currently-joined hosts and
// moderators in the session. Falls back to full broadcast on query error (F04).
func (s *MediaServices) emitToPrivileged(ctx context.Context, sess *model.LiveSession, event string, data map[string]interface{}) {
	hostUserIDs, err := s.store.ListPrivilegedUserIDs(ctx, sess.ID)
	if err != nil || len(hostUserIDs) == 0 {
		// Fall back to full broadcast — never silently drop an event.
		s.emit(sess.ProjectID, sess.ID, event, data)
		return
	}
	s.emitToUsers(sess.ProjectID, sess.ID, event, data, hostUserIDs)
}

// emitParticipant publishes a participant event: participant_id + the public
// participant view (never ip/user-agent/email) + actor/reason when known.
func (s *MediaServices) emitParticipant(sess *model.LiveSession, p *model.LiveParticipant, event string, actor *Actor, extra map[string]interface{}) {
	data := map[string]interface{}{}
	for k, v := range extra {
		data[k] = v
	}
	data["participant_id"] = p.ID
	s.enrichOne(bg(), p)
	data["participant"] = dto.ToParticipant(p, sess.HostParticipantID, false)
	if actor != nil {
		if id := actor.participantID(); id != nil {
			data["actor_id"] = *id
		} else {
			data["actor_id"] = nil
		}
		data["actor_type"] = string(actor.Kind)
	}
	s.emit(sess.ProjectID, sess.ID, event, data)
}
