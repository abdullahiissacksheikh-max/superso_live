package service

import (
	"context"

	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// Voice-room actions (URL segments).
const (
	VoiceRaiseHand       = "raise-hand"
	VoiceLowerHand       = "lower-hand"
	VoicePromote         = "promote"
	VoiceDemote          = "demote"
	VoiceMute            = "mute"
	VoiceUnmute          = "unmute"
	VoiceAcceptHand      = "accept-hand"
	VoiceRejectHand      = "reject-hand"
	VoiceAddModerator    = "add-moderator"
	VoiceRemoveModerator = "remove-moderator"
)

// VoiceHostActions lists host-only voice actions.
var VoiceHostActions = []string{VoicePromote, VoiceDemote, VoiceMute, VoiceUnmute, VoiceAcceptHand, VoiceRejectHand, VoiceAddModerator, VoiceRemoveModerator}

// VoiceSelfActions lists participant voice actions.
var VoiceSelfActions = []string{VoiceRaiseHand, VoiceLowerHand}

// VoiceAction applies a voice-room action. Self actions (raise/lower hand)
// require actor == target; host actions require the rank rules.
func (s *MediaServices) VoiceAction(ctx context.Context, actor Actor, sess *model.LiveSession, target *model.LiveParticipant, action string) (*model.LiveParticipant, error) {
	if !sess.VoiceRoom {
		return nil, mediaerr.ErrSessionNotFound
	}
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	if target.Status.IsRemoved() {
		return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant was removed from the session")
	}
	self := actor.Participant != nil && actor.Participant.ID == target.ID
	host := false
	for _, a := range VoiceHostActions {
		host = host || a == action
	}
	if host {
		if actor.Kind == ActorParticipant {
			if !IsPrivileged(sess, actor.Participant) {
				return nil, mediaerr.New(mediaerr.CodeNotHost, "this action requires host or moderator privileges")
			}
			if st, err := s.Settings(ctx, sess.ProjectID); err != nil {
				return nil, err
			} else if !st.ModerationEnabled {
				return nil, mediaerr.New(mediaerr.CodeModerationDisabled, "moderation from the SDK is disabled for this project")
			}
		}
		if action != VoiceAcceptHand && action != VoiceRejectHand && action != VoicePromote && action != VoiceUnmute {
			if self {
				return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "you cannot apply this action to yourself")
			}
			if actorRank(sess, actor) <= RankOf(sess, target) {
				return nil, mediaerr.New(mediaerr.CodeInsufficientRank, "you cannot moderate a participant of equal or higher rank")
			}
		}
		if (action == VoiceAddModerator || action == VoiceRemoveModerator) && actorRank(sess, actor) < RankOwner {
			return nil, mediaerr.New(mediaerr.CodeInsufficientRank, "only the room host can manage moderators")
		}
	} else if !self {
		return nil, mediaerr.New(mediaerr.CodeParticipantMismatch, "you can only raise or lower your own hand")
	}

	now := s.now()
	t, f := true, false
	speaker, listener, moderator := model.VoiceRoleSpeaker, model.VoiceRoleListener, model.VoiceRoleModerator
	var u repository.ParticipantUpdate
	var event string
	switch action {
	case VoiceRaiseHand:
		if target.HandRaisedAt != nil {
			return target, nil
		}
		u, event = repository.ParticipantUpdate{HandRaisedAt: &now}, EvVoiceHandRaised
	case VoiceLowerHand, VoiceRejectHand:
		if target.HandRaisedAt == nil && action == VoiceRejectHand {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant has not raised a hand")
		}
		u, event = repository.ParticipantUpdate{ClearHandRaised: true}, EvVoiceHandLowered
	case VoicePromote, VoiceAcceptHand:
		if action == VoiceAcceptHand && target.HandRaisedAt == nil {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant has not raised a hand")
		}
		if target.VoiceRole != nil && (*target.VoiceRole == model.VoiceRoleHost || *target.VoiceRole == model.VoiceRoleModerator) {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant already speaks")
		}
		u, event = repository.ParticipantUpdate{VoiceRole: &speaker, ClearHandRaised: true, IsMuted: &f}, EvVoiceSpeakerPromoted
	case VoiceDemote:
		u, event = repository.ParticipantUpdate{VoiceRole: &listener, ClearHandRaised: true, MicrophoneEnabled: &f}, EvVoiceSpeakerRemoved
	case VoiceMute:
		u, event = repository.ParticipantUpdate{IsMuted: &t, CanUnmute: &t, MicrophoneEnabled: &f}, EvVoiceMuted
	case VoiceUnmute:
		if target.ForceMuted {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant is force-muted")
		}
		u, event = repository.ParticipantUpdate{IsMuted: &f}, EvVoiceUnmuted
	case VoiceAddModerator:
		u, event = repository.ParticipantUpdate{VoiceRole: &moderator}, EvVoiceModeratorAdded
	case VoiceRemoveModerator:
		if target.VoiceRole == nil || *target.VoiceRole != model.VoiceRoleModerator {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "participant is not a moderator")
		}
		u, event = repository.ParticipantUpdate{VoiceRole: &speaker}, EvVoiceModeratorRemoved
	default:
		return nil, mediaerr.New(mediaerr.CodeNotFound, "unknown voice action")
	}
	u.PermissionUpdatedBy = actor.participantID()
	updated, err := s.store.UpdateParticipant(ctx, sess.ID, target.ID, u)
	if err != nil {
		return nil, internal(err, "update voice participant")
	}
	s.applyPolicy(sess, updated)
	if action == VoiceDemote && !MayPublish(sess, updated) {
		s.sfu.DisconnectPublisher(sess.ID, updated.ID, "MEDIA_PUBLISH_REVOKED", "you are now a listener")
	}
	warn("AddSessionEvent", s.store.AddSessionEvent(ctx, sess.ID, sess.ProjectID, &updated.ID, model.SessionEventType(event), nil))
	s.emitParticipant(sess, updated, event, &actor, map[string]interface{}{"voice_role": updated.VoiceRole})
	s.auditSession(ctx, sess, updated, "voice."+action, actor, "", nil)
	return updated, nil
}

// TransferHost makes target the voice-room host (current owner or admin only).
func (s *MediaServices) TransferHost(ctx context.Context, actor Actor, sess *model.LiveSession, target *model.LiveParticipant) (*model.LiveParticipant, error) {
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	if actorRank(sess, actor) < RankOwner {
		return nil, mediaerr.New(mediaerr.CodeInsufficientRank, "only the current host can transfer host")
	}
	if target.Status.IsRemoved() || target.IsGuest {
		return nil, mediaerr.New(mediaerr.CodeInvalidState, "host must be an authenticated, active participant")
	}
	host := model.VoiceRoleHost
	owner := model.ClassroomRoleOwner
	var updated *model.LiveParticipant
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		if _, err := tx.LockSession(ctx, sess.ID); err != nil {
			return err
		}
		if sess.HostParticipantID != nil && *sess.HostParticipantID != target.ID {
			prev := model.ClassroomRoleTeacher
			u := repository.ParticipantUpdate{ClassroomRole: &prev}
			if sess.VoiceRoom {
				mod := model.VoiceRoleModerator
				u.VoiceRole = &mod
			}
			if _, err := tx.UpdateParticipant(ctx, sess.ID, *sess.HostParticipantID, u); err != nil && err != repository.ErrNotFound {
				return err
			}
		}
		u := repository.ParticipantUpdate{ClassroomRole: &owner}
		if sess.VoiceRoom {
			u.VoiceRole = &host
			if err := tx.ClearVoiceHosts(ctx, sess.ID, target.ID); err != nil {
				return err
			}
		}
		var err error
		if updated, err = tx.UpdateParticipant(ctx, sess.ID, target.ID, u); err != nil {
			return err
		}
		return tx.SetSessionHost(ctx, sess.ID, &target.ID)
	})
	if err != nil {
		return nil, internal(err, "transfer host")
	}
	sess.HostParticipantID = &updated.ID
	s.emitParticipant(sess, updated, EvVoiceHostChanged, &actor, map[string]interface{}{"new_host_participant_id": updated.ID})
	s.auditSession(ctx, sess, updated, "session.host_transferred", actor, "", nil)
	return updated, nil
}
