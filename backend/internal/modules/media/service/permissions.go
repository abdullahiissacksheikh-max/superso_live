package service

import (
	"context"

	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// Participant self-service actions (contract §9.1, auth P).
const (
	SelfRequestStage       = "request-stage"
	SelfCancelStageRequest = "cancel-stage-request"
	SelfAcceptStageInvite  = "accept-stage-invite"
	SelfDeclineStageInvite = "decline-stage-invite"
	SelfRequestCamera      = "request-camera"
	SelfRequestMicrophone  = "request-microphone"
	SelfRequestScreen      = "request-screen"
	SelfCancelRequest      = "cancel-request"
	SelfStopScreenShare    = "stop-screen-share"
)

// SelfActions lists every participant self-service action.
var SelfActions = []string{
	SelfRequestStage, SelfCancelStageRequest, SelfAcceptStageInvite, SelfDeclineStageInvite,
	SelfRequestCamera, SelfRequestMicrophone, SelfRequestScreen, SelfCancelRequest, SelfStopScreenShare,
}

// SelfInput carries optional self-service parameters.
type SelfInput struct {
	Reason      string
	RequestType model.RequestType // cancel-request
}

// SelfResult is the outcome of a self-service action.
type SelfResult struct {
	Participant *model.LiveParticipant
	Request     *model.PermissionRequest
}

// SelfService performs a participant's own permission/stage action.
func (s *MediaServices) SelfService(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant, action string, in SelfInput) (*SelfResult, error) {
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	if p.Status.IsRemoved() {
		return nil, mediaerr.New(mediaerr.CodeKicked, "you were removed from this session")
	}
	if p.Status == model.ParticipantStatusWaiting {
		return nil, mediaerr.New(mediaerr.CodeNotAdmitted, "waiting for a host to admit you")
	}
	now := s.now()
	actor := ParticipantActor(sess.ProjectID, p)
	reason := strPtr(in.Reason)
	if len(in.Reason) > 500 {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "reason must be at most 500 characters")
	}
	var (
		u      repository.ParticipantUpdate
		events []string
		reqT   model.RequestType
		cancel []model.RequestType
	)
	switch action {
	case SelfRequestStage:
		switch p.ParticipantState {
		case model.ParticipantStatePublisher, model.ParticipantStatePresenter, model.ParticipantStateStage:
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "you are already on stage")
		}
		st := model.ParticipantStateRequested
		rt := string(model.RequestTypeStage)
		u = repository.ParticipantUpdate{ParticipantState: &st, StageRequestedAt: &now, RequestType: &rt, RequestReason: reason}
		reqT = model.RequestTypeStage
		events = []string{EvRequestedStage, EvParticipantStateChanged}
	case SelfCancelStageRequest:
		if p.ParticipantState != model.ParticipantStateRequested {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "you have no pending stage request")
		}
		st := model.ParticipantStateViewer
		u = repository.ParticipantUpdate{ParticipantState: &st, ClearRequest: true}
		cancel = []model.RequestType{model.RequestTypeStage}
		events = []string{EvCancelledRequest, EvParticipantStateChanged}
	case SelfAcceptStageInvite:
		if p.ParticipantState != model.ParticipantStateInvited {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "you have no pending stage invitation")
		}
		st, t := model.ParticipantStatePublisher, true
		u = repository.ParticipantUpdate{ParticipantState: &st, PublishPermission: &t, AcceptedAt: &now, StagePromotedAt: &now, ClearInvitedAt: true}
		events = []string{EvInviteAccepted, EvPromoted, EvParticipantStateChanged}
	case SelfDeclineStageInvite:
		if p.ParticipantState != model.ParticipantStateInvited {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "you have no pending stage invitation")
		}
		st := model.ParticipantStateViewer
		u = repository.ParticipantUpdate{ParticipantState: &st, ClearInvitedAt: true}
		events = []string{EvInviteDeclined, EvParticipantStateChanged}
	case SelfRequestCamera:
		if p.CameraPermission {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "camera permission is already granted")
		}
		rt := string(model.RequestTypeCamera)
		u = repository.ParticipantUpdate{CameraRequestedAt: &now, RequestType: &rt, RequestReason: reason}
		reqT, events = model.RequestTypeCamera, []string{EvCameraRequested}
	case SelfRequestMicrophone:
		if p.MicrophonePermission && !p.ForceMuted {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "microphone permission is already granted")
		}
		rt := string(model.RequestTypeMicrophone)
		u = repository.ParticipantUpdate{MicRequestedAt: &now, RequestType: &rt, RequestReason: reason}
		reqT, events = model.RequestTypeMicrophone, []string{EvMicRequested}
	case SelfRequestScreen:
		if sess.VoiceRoom {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "voice rooms are audio-only")
		}
		if p.ScreenPermission || IsPrivileged(sess, p) {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "screen sharing is already allowed")
		}
		rt := string(model.RequestTypeScreen)
		u = repository.ParticipantUpdate{ScreenRequestedAt: &now, RequestType: &rt, RequestReason: reason}
		reqT, events = model.RequestTypeScreen, []string{EvScreenRequested}
	case SelfCancelRequest:
		// "speaking" is a legacy stored value only; no route creates it.
		if !in.RequestType.Valid() || in.RequestType == model.RequestTypeSpeaking {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "request_type must be camera, microphone, screen or stage")
		}
		cancel = []model.RequestType{in.RequestType}
		u = repository.ParticipantUpdate{ClearRequest: true}
		if in.RequestType == model.RequestTypeStage && p.ParticipantState == model.ParticipantStateRequested {
			st := model.ParticipantStateViewer
			u.ParticipantState = &st
		}
		events = []string{EvCancelledRequest}
	case SelfStopScreenShare:
		f := false
		u = repository.ParticipantUpdate{ScreenShareActive: &f}
		events = []string{EvScreenShareStopped, EvParticipantMediaState}
	default:
		return nil, mediaerr.New(mediaerr.CodeNotFound, "unknown action")
	}

	res := &SelfResult{}
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		locked, err := tx.LockParticipant(ctx, sess.ID, p.ID)
		if err != nil {
			return err
		}
		if len(cancel) > 0 {
			n, err := tx.ResolvePendingRequests(ctx, sess.ID, locked.ID, cancel, model.RequestStatusCancelled, nil)
			if err != nil {
				return err
			}
			if action == SelfCancelRequest && n == 0 {
				return mediaerr.New(mediaerr.CodeRequestNotFound, "no pending request of this type")
			}
		}
		if reqT != "" {
			if res.Request, err = tx.UpsertPendingRequest(ctx, sess.ID, sess.ProjectID, locked.ID, reqT, reason); err != nil {
				return err
			}
		}
		if res.Participant, err = tx.UpdateParticipant(ctx, sess.ID, locked.ID, u); err != nil {
			return err
		}
		return s.writePermissionAudit(ctx, tx, sess, locked, res.Participant, action, nil, reason)
	})
	if err != nil {
		return nil, internal(err, "update participant")
	}
	if action == SelfAcceptStageInvite || action == SelfStopScreenShare {
		s.applyPolicy(sess, res.Participant)
	}
	extra := map[string]interface{}{}
	if res.Request != nil {
		extra["request_id"] = res.Request.ID
		extra["request_type"] = res.Request.RequestType
	}
	if in.Reason != "" {
		extra["reason"] = in.Reason
	}
	if action == SelfCancelRequest {
		extra["request_type"] = in.RequestType
	}
	for _, ev := range events {
		s.emitParticipant(sess, res.Participant, ev, &actor, extra)
	}
	s.auditSession(ctx, sess, res.Participant, "participant."+action, actor, in.Reason, nil)
	return res, nil
}
