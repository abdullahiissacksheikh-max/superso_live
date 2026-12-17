package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// Moderation actions (contract §9.1). The same names are the URL segments.
const (
	ActApproveCamera     = "approve-camera"
	ActRejectCamera      = "reject-camera"
	ActRevokeCamera      = "revoke-camera"
	ActApproveMicrophone = "approve-microphone"
	ActRejectMicrophone  = "reject-microphone"
	ActRevokeMicrophone  = "revoke-microphone"
	ActApproveScreen     = "approve-screen"
	ActRejectScreen      = "reject-screen"
	ActRevokeScreen      = "revoke-screen"
	ActMute              = "mute"
	ActUnmute            = "unmute"
	ActForceMute         = "force-mute"
	ActClearForceMute    = "clear-force-mute"
	ActHideVideo         = "hide-video"
	ActShowVideo         = "show-video"
	ActPin               = "pin"
	ActUnpin             = "unpin"
	ActSpotlight         = "spotlight"
	ActUnspotlight       = "unspotlight"
	ActApproveStage      = "approve-stage"
	ActRejectStage       = "reject-stage"
	ActInviteToStage     = "invite-to-stage"
	ActRemoveFromStage   = "remove-from-stage"
	ActPromote           = "promote"
	ActDemote            = "demote"
	ActAssignRole        = "assign-role"
	ActKick              = "kick"
	ActBan               = "ban"
)

// ModerationActions lists every host moderation action (route registration).
var ModerationActions = []string{
	ActApproveCamera, ActRejectCamera, ActRevokeCamera,
	ActApproveMicrophone, ActRejectMicrophone, ActRevokeMicrophone,
	ActApproveScreen, ActRejectScreen, ActRevokeScreen,
	ActMute, ActUnmute, ActForceMute, ActClearForceMute,
	ActHideVideo, ActShowVideo, ActPin, ActUnpin, ActSpotlight, ActUnspotlight,
	ActApproveStage, ActRejectStage, ActInviteToStage, ActRemoveFromStage, ActPromote, ActDemote,
	ActAssignRole, ActKick, ActBan,
}

// actions that require the actor to strictly outrank the target, and that an
// actor may not apply to themselves.
var rankGuarded = map[string]bool{
	ActRevokeCamera: true, ActRevokeMicrophone: true, ActRevokeScreen: true,
	ActMute: true, ActForceMute: true, ActHideVideo: true,
	ActRemoveFromStage: true, ActDemote: true, ActAssignRole: true, ActKick: true, ActBan: true,
}

// ModerationInput carries optional action parameters.
type ModerationInput struct {
	Reason               string
	Role                 model.ClassroomRole // assign-role
	StageGrantDurationSec int               // F05: temporary stage grant (0 = no expiry)
}

// Moderate applies a host moderation action to target (contract §2 rank rules).
func (s *MediaServices) Moderate(ctx context.Context, actor Actor, sess *model.LiveSession, target *model.LiveParticipant, action string, in ModerationInput) (*model.LiveParticipant, error) {
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	if actor.Kind == ActorParticipant {
		st, err := s.Settings(ctx, sess.ProjectID)
		if err != nil {
			return nil, err
		}
		if !st.ModerationEnabled {
			return nil, mediaerr.New(mediaerr.CodeModerationDisabled, "moderation from the SDK is disabled for this project")
		}
		if !IsPrivileged(sess, actor.Participant) {
			return nil, mediaerr.New(mediaerr.CodeNotHost, "moderation requires host, teacher, co-host or moderator privileges")
		}
	}
	if target.Status.IsRemoved() && action != ActBan {
		return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant was already removed from the session")
	}
	self := actor.Participant != nil && actor.Participant.ID == target.ID
	if rankGuarded[action] {
		if self {
			return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "you cannot apply this action to yourself")
		}
		if actorRank(sess, actor) <= RankOf(sess, target) {
			return nil, mediaerr.New(mediaerr.CodeInsufficientRank, "you cannot moderate a participant of equal or higher rank")
		}
	}

	now := s.now()
	by := actor.participantID()
	reason := strPtr(in.Reason)
	u := repository.ParticipantUpdate{PermissionUpdatedBy: by, TouchPermission: true}
	var events []string
	var resolve []model.RequestType
	resolveTo := model.RequestStatusApproved
	disconnect := ""      // disconnect code (all connections)
	checkPublish := false // re-evaluate publish right after the change

	st, pub := model.ParticipantStatePublisher, true
	viewer := model.ParticipantStateViewer
	f, t := false, true
	switch action {
	case ActApproveCamera:
		u.CameraPermission = &t
		resolve = []model.RequestType{model.RequestTypeCamera}
		events = []string{EvCameraGranted}
	case ActRejectCamera, ActRejectMicrophone, ActRejectScreen:
		rt := map[string]model.RequestType{ActRejectCamera: model.RequestTypeCamera, ActRejectMicrophone: model.RequestTypeMicrophone, ActRejectScreen: model.RequestTypeScreen}[action]
		resolve, resolveTo = []model.RequestType{rt}, model.RequestStatusDenied
		events = []string{map[model.RequestType]string{model.RequestTypeCamera: EvCameraRejected,
			model.RequestTypeMicrophone: EvMicRejected, model.RequestTypeScreen: EvScreenRejected}[rt]}
	case ActRevokeCamera:
		u.CameraPermission, u.CameraEnabled = &f, &f
		events = []string{EvCameraRevoked}
	case ActApproveMicrophone:
		u.MicrophonePermission = &t
		resolve = []model.RequestType{model.RequestTypeMicrophone}
		events = []string{EvMicGranted}
	case ActRevokeMicrophone:
		u.MicrophonePermission, u.MicrophoneEnabled = &f, &f
		events = []string{EvMicRevoked}
	case ActApproveScreen:
		if sess.VoiceRoom {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "voice rooms are audio-only")
		}
		u.ScreenPermission = &t
		resolve = []model.RequestType{model.RequestTypeScreen}
		events = []string{EvScreenGranted}
	case ActRevokeScreen:
		u.ScreenPermission, u.ScreenShareActive = &f, &f
		events = []string{EvScreenRevoked}
		if target.ScreenShareActive {
			events = append(events, EvScreenShareStopped)
		}
	case ActMute:
		u.IsMuted, u.CanUnmute, u.MicrophoneEnabled = &t, &t, &f
		events = []string{EvMuted}
	case ActUnmute:
		if target.ForceMuted {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant is force-muted; clear the force mute first")
		}
		u.IsMuted, u.CanUnmute = &f, &t
		events = []string{EvUnmuted}
	case ActForceMute:
		u.ForceMuted, u.IsMuted, u.CanUnmute, u.MicrophoneEnabled = &t, &t, &f, &f
		events = []string{EvForceMuted}
	case ActClearForceMute:
		u.ForceMuted, u.CanUnmute = &f, &t
		events = []string{EvForceMuteCleared}
	case ActHideVideo:
		u.VideoHidden = &t
		events = []string{EvVideoHidden}
	case ActShowVideo:
		u.VideoHidden = &f
		events = []string{EvVideoVisible}
	case ActPin:
		u.IsPinned = &t
		events = []string{EvPinned}
	case ActUnpin:
		u.IsPinned = &f
		events = []string{EvUnpinned}
	case ActSpotlight:
		u.IsSpotlighted = &t
		events = []string{EvSpotlighted}
	case ActUnspotlight:
		u.IsSpotlighted = &f
		events = []string{EvUnspotlighted}
	case ActApproveStage:
		if target.ParticipantState != model.ParticipantStateRequested {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant has no pending stage request")
		}
		u.ParticipantState, u.PublishPermission, u.StagePromotedAt, u.ApprovedBy = &st, &pub, &now, by
		u.ClearRequest = true
		if in.StageGrantDurationSec > 0 {
			exp := now.Add(time.Duration(in.StageGrantDurationSec) * time.Second)
			u.StageExpiresAt = &exp
		}
		resolve = []model.RequestType{model.RequestTypeStage}
		events = []string{EvStageApproved, EvPromoted, EvParticipantStateChanged}
	case ActRejectStage:
		if target.ParticipantState != model.ParticipantStateRequested {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant has no pending stage request")
		}
		u.ParticipantState, u.ClearRequest = &viewer, true
		resolve, resolveTo = []model.RequestType{model.RequestTypeStage}, model.RequestStatusDenied
		events = []string{EvStageRejected, EvParticipantStateChanged}
	case ActInviteToStage:
		if target.ParticipantState == model.ParticipantStatePublisher || target.ParticipantState == model.ParticipantStatePresenter {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant is already on stage")
		}
		inv := model.ParticipantStateInvited
		u.ParticipantState, u.InvitedAt = &inv, &now
		events = []string{EvInvitedToStage, EvParticipantStateChanged}
	case ActRemoveFromStage, ActDemote:
		if action == ActRemoveFromStage && target.ParticipantState != model.ParticipantStatePublisher &&
			target.ParticipantState != model.ParticipantStatePresenter && target.ParticipantState != model.ParticipantStateStage {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant is not on stage")
		}
		u.ParticipantState, u.PublishPermission, u.StageDemotedAt, u.ClearStageExpiresAt = &viewer, &f, &now, true
		if sess.SessionMode == model.SessionModeWebinar {
			u.ScreenPermission, u.ScreenShareActive = &f, &f
		}
		events = []string{EvDemoted, EvParticipantStateChanged}
		if action == ActRemoveFromStage {
			events = append([]string{EvRemovedFromStage}, events...)
		}
		checkPublish = true
	case ActPromote:
		u.ParticipantState, u.PublishPermission, u.StagePromotedAt, u.ApprovedBy = &st, &pub, &now, by
		u.ClearRequest = true
		if in.StageGrantDurationSec > 0 {
			exp := now.Add(time.Duration(in.StageGrantDurationSec) * time.Second)
			u.StageExpiresAt = &exp
		}
		resolve = []model.RequestType{model.RequestTypeStage}
		events = []string{EvPromoted, EvParticipantStateChanged}
	case ActAssignRole:
		role := in.Role
		if !role.Valid() || role == model.ClassroomRoleOwner {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "role must be a valid classroom role other than owner")
		}
		if (role == model.ClassroomRoleGuest || role == model.ClassroomRoleExternalGuest) && !target.IsGuest {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "guest roles are reserved for guests")
		}
		if target.IsGuest && roleRank(role) > RankParticipant {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "guests cannot hold moderation roles")
		}
		if actor.Kind == ActorParticipant && roleRank(role) >= actorRank(sess, actor) {
			return nil, mediaerr.New(mediaerr.CodeInsufficientRank, "you cannot grant a role equal to or above your own")
		}
		u.ClassroomRole = &role
		events = []string{EvParticipantRoleChanged}
	case ActKick, ActBan:
		status := model.ParticipantStatusKicked
		disconnect = "MEDIA_KICKED"
		events = []string{EvParticipantKicked}
		if action == ActBan {
			status, disconnect, events = model.ParticipantStatusBanned, "MEDIA_BANNED", []string{EvParticipantBanned}
		}
		kicked := model.ParticipantStateKicked
		u.Status, u.ParticipantState, u.DisconnectReason = &status, &kicked, strPtr(action)
		u.IsPublisher = &f
		resolve, resolveTo = []model.RequestType{model.RequestTypeCamera, model.RequestTypeMicrophone, model.RequestTypeScreen, model.RequestTypeStage, model.RequestTypeSpeaking}, model.RequestStatusCancelled
	default:
		return nil, mediaerr.New(mediaerr.CodeNotFound, "unknown moderation action")
	}

	var updated *model.LiveParticipant
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		locked, err := tx.LockParticipant(ctx, sess.ID, target.ID)
		if err != nil {
			return err
		}
		if len(resolve) > 0 {
			n, err := tx.ResolvePendingRequests(ctx, sess.ID, locked.ID, resolve, resolveTo, by)
			if err != nil {
				return err
			}
			rejecting := action == ActRejectCamera || action == ActRejectMicrophone || action == ActRejectScreen
			if rejecting && n == 0 {
				return mediaerr.New(mediaerr.CodeRequestNotFound, "participant has no pending request of this type")
			}
		}
		if updated, err = tx.UpdateParticipant(ctx, sess.ID, locked.ID, u); err != nil {
			return err
		}
		if action == ActPin {
			// Unpin every other participant in the same transaction as the
			// pin itself: "exactly one pinned participant" is a session-wide
			// invariant, so a failure here must roll back the pin rather than
			// silently leaving two participants marked pinned (previously
			// this ran via a best-effort postTx hook after commit with its
			// error discarded — see MEDIA_ENGINE_AGENT_RECONCILIATION_AUDIT.md
			// §6/§19 "UnpinOthers silent error").
			if err := tx.UnpinOthers(ctx, sess.ID, locked.ID); err != nil {
				return err
			}
		}
		if action == ActKick || action == ActBan {
			if _, err := tx.EndAssignments(ctx, sess.ID, nil, &locked.ID); err != nil {
				return err
			}
			if a, err := tx.ActiveSpeakerEntry(ctx, sess.ID, locked.ID); err == nil && a != nil {
				if _, err := tx.SetSpeakerStatus(ctx, sess.ID, a.ID, []model.SpeakerQueueStatus{model.SpeakerQueueStatusWaiting, model.SpeakerQueueStatusSpeaking}, model.SpeakerQueueStatusRemoved); err != nil {
					return err
				}
			}
		}
		if action == ActBan || action == ActKick {
			// Close any waiting-room entry of the participant.
			if q, err := tx.ListWaitingQueue(ctx, sess.ID); err == nil {
				for _, e := range q {
					if e.ParticipantID == locked.ID {
						st := model.WaitingRoomStatusRejected
						if action == ActBan {
							st = model.WaitingRoomStatusBanned
						}
						if _, err := tx.ResolveWaitingEntry(ctx, sess.ID, e.ID, st, by, reason, nil); err != nil {
							return err
						}
					}
				}
			}
		}
		return s.writePermissionAudit(ctx, tx, sess, target, updated, action, by, reason)
	})
	if err != nil {
		return nil, internal(err, "moderate participant")
	}
	if action == ActSpotlight || action == ActUnspotlight || action == ActPin || action == ActUnpin {
		// layout only
	} else {
		s.applyPolicy(sess, updated)
	}
	if disconnect != "" {
		s.sfu.DisconnectParticipant(sess.ID, updated.ID, disconnect, in.Reason)
		if n := s.connCount(updated.ID); n == 0 {
			s.recordLeave(ctx, sess.ID, updated.ID, action)
		}
	} else if checkPublish && !MayPublish(sess, updated) {
		s.sfu.DisconnectPublisher(sess.ID, updated.ID, "MEDIA_PUBLISH_REVOKED", "you are no longer allowed to publish")
	}
	if action == ActKick || action == ActBan {
		s.emitSpeakerQueue(ctx, sess)
	}
	extra := map[string]interface{}{}
	if in.Reason != "" {
		extra["reason"] = in.Reason
	}
	if action == ActAssignRole {
		extra["role"] = in.Role
	}
	for _, ev := range events {
		s.emitParticipant(sess, updated, ev, &actor, extra)
	}
	s.auditSession(ctx, sess, updated, "participant."+action, actor, in.Reason, nil)
	return updated, nil
}

func (s *MediaServices) connCount(participantID uuid.UUID) int {
	s.connMu.Lock()
	defer s.connMu.Unlock()
	if cs := s.conns[participantID]; cs != nil {
		return cs.total
	}
	return 0
}

// writePermissionAudit appends a before/after permission snapshot.
func (s *MediaServices) writePermissionAudit(ctx context.Context, tx *repository.Store, sess *model.LiveSession, before, after *model.LiveParticipant, action string, by *uuid.UUID, reason *string) error {
	prev, _ := json.Marshal(snapshotOf(before))
	next, _ := json.Marshal(snapshotOf(after))
	return tx.AddPermissionAudit(ctx, &model.PermissionAudit{
		SessionID: sess.ID, ParticipantID: before.ID, ProjectID: sess.ProjectID, ChangedBy: by,
		Action: action, PreviousState: prev, NewState: next, Reason: reason,
	})
}

func snapshotOf(p *model.LiveParticipant) model.PermissionSnapshot {
	return model.PermissionSnapshot{
		ParticipantState: string(p.ParticipantState), CameraPermission: p.CameraPermission,
		MicrophonePermission: p.MicrophonePermission, ScreenPermission: p.ScreenPermission,
		PublishPermission: p.PublishPermission, CanUnmute: p.CanUnmute, IsMuted: p.IsMuted,
		IsPinned: p.IsPinned, IsSpotlighted: p.IsSpotlighted,
	}
}

// PendingRequests returns a session's pending permission requests.
func (s *MediaServices) PendingRequests(ctx context.Context, sessionID uuid.UUID) ([]model.PermissionRequest, error) {
	out, err := s.store.ListPendingRequests(ctx, sessionID)
	return out, internal(err, "list requests")
}

// PermissionAudit returns a session's permission audit trail.
func (s *MediaServices) PermissionAudit(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]model.PermissionAudit, int64, error) {
	out, total, err := s.store.ListPermissionAudit(ctx, sessionID, limit, offset)
	return out, total, internal(err, "list permission audit")
}
