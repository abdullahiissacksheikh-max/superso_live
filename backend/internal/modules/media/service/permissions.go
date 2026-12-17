package service

import (
	"context"

	"superso.io/core/internal/modules/media/dto"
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
	// F05 opt-in succession: a participant offered the host role may accept or decline.
	SelfAcceptSuccession  = "accept-succession"
	SelfDeclineSuccession = "decline-succession"
	// F06 calling lifecycle: a recipient accepts or declines an incoming call invite.
	SelfAcceptCall  = "accept-call"
	SelfDeclineCall = "decline-call"
)

// SelfActions lists every participant self-service action.
var SelfActions = []string{
	SelfRequestStage, SelfCancelStageRequest, SelfAcceptStageInvite, SelfDeclineStageInvite,
	SelfRequestCamera, SelfRequestMicrophone, SelfRequestScreen, SelfCancelRequest, SelfStopScreenShare,
	SelfAcceptSuccession, SelfDeclineSuccession,
	SelfAcceptCall, SelfDeclineCall,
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
	case SelfAcceptSuccession:
		// The participant accepts the host-succession offer (F05 opt-in succession).
		// Requires a session host update in addition to participant role change.
		if !p.SuccessionOffered {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "no succession offer is pending for this participant")
		}
		return s.completeSuccession(ctx, sess, p, true)
	case SelfDeclineSuccession:
		if !p.SuccessionOffered {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "no succession offer is pending for this participant")
		}
		u = repository.ParticipantUpdate{ClearSuccessionOffered: true}
		events = []string{EvSuccessionDeclined}
	case SelfAcceptCall:
		// Accept a pending call invite (F06). Dispatches the event and transition outside the tx.
		return &SelfResult{}, s.AcceptCall(ctx, sess, p)
	case SelfDeclineCall:
		// Decline a pending call invite (F06).
		return &SelfResult{}, s.DeclineCall(ctx, sess, p)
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
	// Stage-request events are scoped to privileged participants (F04 event
	// authorization). EvParticipantStateChanged is always broadcast so the
	// requester and all observers see the state transition.
	privilegedEvents := map[string]bool{
		EvRequestedStage:   true,
		EvCancelledRequest: true,
	}
	for _, ev := range events {
		if privilegedEvents[ev] {
			privData := map[string]interface{}{}
			for k, v := range extra {
				privData[k] = v
			}
			privData["participant_id"] = res.Participant.ID
			s.enrichOne(ctx, res.Participant)
			privData["participant"] = dto.ToParticipant(res.Participant, sess.HostParticipantID, false)
			s.emitToPrivileged(ctx, sess, ev, privData)
		} else {
			s.emitParticipant(sess, res.Participant, ev, &actor, extra)
		}
	}
	s.auditSession(ctx, sess, res.Participant, "participant."+action, actor, in.Reason, nil)
	return res, nil
}

// OfferSuccession marks p as the pending host-succession candidate and
// emits succession.offered on the session channel (F05).
func (s *MediaServices) OfferSuccession(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant) (*model.LiveParticipant, error) {
	u := repository.ParticipantUpdate{SetSuccessionOffered: true}
	updated, err := s.store.UpdateParticipant(ctx, sess.ID, p.ID, u)
	if err != nil {
		return nil, internal(err, "offer succession")
	}
	// succession.offered is personally addressed — only the offered participant
	// receives it (F04 event authorization).
	var audienceIDs []string
	if p.UserID != nil {
		audienceIDs = []string{p.UserID.String()}
	}
	extraData := map[string]interface{}{
		"offered_participant_id": p.ID,
		"participant_id":         updated.ID,
		"session_id":             sess.ID,
	}
	if len(audienceIDs) > 0 {
		s.emitToUsers(sess.ProjectID, sess.ID, EvSuccessionOffered, extraData, audienceIDs)
	} else {
		s.emit(sess.ProjectID, sess.ID, EvSuccessionOffered, extraData)
	}
	return updated, nil
}

// completeSuccession finalises an accepted succession offer: promotes the
// participant to owner and updates the session's host pointer (F05).
func (s *MediaServices) completeSuccession(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant, accepted bool) (*SelfResult, error) {
	if !accepted {
		// Decline path falls through the normal SelfService update.
		return nil, nil
	}
	role := model.ClassroomRoleOwner
	var updated *model.LiveParticipant
	err := s.store.Tx(ctx, func(tx *repository.Store) error {
		locked, err := tx.LockSession(ctx, sess.ID)
		if err != nil {
			return err
		}
		// If the host returned before the cohost accepted, the succession offer
		// was cancelled — reject the stale accept.
		if locked.HostLeftAt == nil {
			return mediaerr.New(mediaerr.CodeInvalidState, "host has returned; succession offer is no longer valid")
		}
		u := repository.ParticipantUpdate{ClassroomRole: &role, ClearSuccessionOffered: true}
		var e2 error
		if updated, e2 = tx.UpdateParticipant(ctx, sess.ID, p.ID, u); e2 != nil {
			return e2
		}
		if e2 = tx.SetSessionHost(ctx, sess.ID, &p.ID); e2 != nil {
			return e2
		}
		return nil
	})
	if err != nil {
		return nil, internal(err, "accept succession")
	}
	sess.HostParticipantID = &updated.ID
	s.emitParticipant(sess, updated, EvSuccessionAccepted, nil, map[string]interface{}{
		"new_host_participant_id": updated.ID,
	})
	return &SelfResult{Participant: updated}, nil
}
