package service

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"

	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

var e164Re = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)

// DialOut creates an outbound SIP call leg for a session.
// When provider is "africastalking" and AT credentials are configured via env,
// only the explicitly enabled sandbox account may initiate a test call.
func (s *MediaServices) DialOut(ctx context.Context, sessionID, projectID uuid.UUID, phoneNumber, displayName, provider string) (*model.LiveSipLeg, error) {
	if !e164Re.MatchString(phoneNumber) {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "phone_number must be in E.164 format (e.g. +12125551234)")
	}

	gateway, gatewayErr := localGateway()
	if provider == "local-sip" && (gatewayErr != nil || !carrierEnabled(projectID) || !regexp.MustCompile("^\\+1[2-9][0-9]{2}55501[0-9]{2}$").MatchString(phoneNumber)) {
		return nil, mediaerr.New(mediaerr.CodeForbidden, "local SIP requires a test destination, project allowance and loopback gateway")
	}
	atCfg := loadATVoiceConfig()
	carrier := atCfg.IsConfigured() && carrierEnabled(projectID)
	// Resolve the provider first, so the limits below also apply to the default.
	if provider == "" {
		if carrier && (!atCfg.Sandbox || atCfg.isSandboxAccount()) {
			provider = "africastalking"
		} else {
			provider = "internal"
		}
	}
	switch provider {
	case "internal", "local-sip":
	case "africastalking":
		if !atCfg.IsConfigured() {
			return nil, mediaerr.New(mediaerr.CodeForbidden, "requested carrier is not configured")
		}
	default:
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "unsupported SIP provider")
	}
	if provider == "africastalking" {
		if atCfg.Sandbox && !atCfg.isSandboxAccount() {
			return nil, mediaerr.New(mediaerr.CodeForbidden, "live carrier disabled pending confirmed teardown support")
		}
		if !carrier {
			return nil, mediaerr.New(mediaerr.CodeForbidden, "carrier dial-out is not enabled for this project")
		}

		if !atCfg.Sandbox {
			return nil, mediaerr.New(mediaerr.CodeForbidden, "live carrier disabled pending confirmed teardown support")
		}
	}
	var dn *string
	if displayName != "" {
		dn = &displayName
	}
	var metadata json.RawMessage
	if provider == "africastalking" {
		metadata = json.RawMessage(`{"at_account":"sandbox"}`)
	}
	leg, err := s.store.CreateSipLeg(ctx, &model.LiveSipLeg{
		SessionID:       sessionID,
		ProjectID:       projectID,
		Direction:       model.SipDirectionOutbound,
		PhoneNumber:     phoneNumber,
		DisplayName:     dn,
		State:           model.SipLegStateDialing,
		CarrierProvider: provider, Metadata: metadata,
	})
	if errors.Is(err, repository.ErrCarrierBudget) {
		return nil, mediaerr.New(mediaerr.CodeConflict, "carrier call limit for this hour reached")
	}
	if err != nil {
		return nil, internal(err, "dial out")
	}
	s.emit(projectID, sessionID, EvSipLegDialing, map[string]interface{}{
		"sip_leg_id":   leg.ID,
		"phone_number": leg.PhoneNumber,
		"direction":    string(leg.Direction),
	})

	if provider == "local-sip" {
		b, err := s.reserveBridge(leg.ID, leg.SessionID)
		if err != nil {
			return nil, internal(err, "reserve SIP bridge")
		}
		go func() {
			defer s.finishBridge(leg.ID, b)
			b.err = s.publishBridge(b, leg.ProjectID, leg.SessionID, "SIP guest", false, func(t bridgeTracks) error { return s.dialLocal(b, leg, gateway, t) })
			event := "ended"
			if b.err != nil {
				event = "failed"
			}
			if err := s.HandleSipWebhook(bg(), leg.ID, event, ""); err != nil {
				b.err = err
			}
		}()
	}
	// Initiate the real carrier call asynchronously when AT is configured.
	if provider == "africastalking" && carrier {
		legID := leg.ID
		go s.DialOutViaAfricasTalking(context.Background(), legID, phoneNumber, atCfg) // #nosec G118 -- the dial-out must outlive the request that started it
	}

	return leg, nil
}

// carrierEnabled reports whether the operator allows the project to place
// calls with the platform's carrier account.
func carrierEnabled(projectID uuid.UUID) bool {
	for _, id := range strings.Split(os.Getenv("MEDIA_SIP_CARRIER_PROJECTS"), ",") {
		if strings.EqualFold(strings.TrimSpace(id), projectID.String()) {
			return true
		}
	}
	return false
}

// ListSipLegs returns all SIP legs for a session.
func (s *MediaServices) ListSipLegs(ctx context.Context, sessionID uuid.UUID) ([]*model.LiveSipLeg, error) {
	legs, err := s.store.ListSipLegs(ctx, sessionID)
	if err != nil {
		return nil, internal(err, "list sip legs")
	}
	return legs, nil
}

// HangupSipLeg ends a SIP call leg.
func (s *MediaServices) HangupSipLeg(ctx context.Context, legID, sessionID, projectID uuid.UUID) error {
	leg, err := s.store.GetSipLeg(ctx, legID)
	if err != nil {
		if err == repository.ErrNotFound {
			return mediaerr.New(mediaerr.CodeNotFound, "SIP leg not found")
		}
		return internal(err, "hangup sip leg: get")
	}
	if leg.ProjectID != projectID || leg.SessionID != sessionID {
		return mediaerr.New(mediaerr.CodeNotFound, "SIP leg not found")
	}
	if leg.CarrierProvider == "local-sip" && leg.State == model.SipLegStateFailed {
		return mediaerr.New(mediaerr.CodeConflict, "gateway teardown unconfirmed")
	}
	if leg.CarrierProvider == "africastalking" && leg.State == model.SipLegStateFailed && leg.CarrierRef == nil {
		// A failed dial without a bound reference can be an ambiguous network failure.
		return mediaerr.New(mediaerr.CodeConflict, "carrier session could not be confirmed")
	}
	if leg.State == model.SipLegStateEnded || leg.State == model.SipLegStateFailed {
		return nil
	}
	if leg.CarrierProvider == "local-sip" {
		if err := s.stopBridge(ctx, legID); err != nil {
			return mediaerr.New(mediaerr.CodeConflict, "gateway teardown unconfirmed")
		}
		// Owner takeover can fence the bridge during teardown. Require
		// both the completed dialog and its durable local outcome.
		final, err := s.store.GetSipLeg(ctx, legID)
		if err != nil || final.State != model.SipLegStateEnded {
			return mediaerr.New(mediaerr.CodeConflict, "gateway teardown unconfirmed")
		}
		return nil
	}
	if leg.CarrierProvider == "africastalking" {
		if err := s.store.RequestATStop(ctx, leg); err != nil {
			return internal(err, "request carrier stop")
		}
		return mediaerr.New(mediaerr.CodeConflict, "carrier teardown requires confirmation from gateway")
	}
	if err := s.store.HangupSipLeg(ctx, legID); err != nil {
		return internal(err, "hangup sip leg")
	}
	s.emit(projectID, leg.SessionID, EvSipLegEnded, map[string]interface{}{
		"sip_leg_id": legID,
	})
	return nil
}

// HandleSipWebhook transitions a SIP leg state machine based on a carrier event.
func (s *MediaServices) HandleSipWebhook(ctx context.Context, legID uuid.UUID, event, carrierRef string) error {
	leg, err := s.store.GetSipLeg(ctx, legID)
	if err != nil {
		if err == repository.ErrNotFound {
			return mediaerr.New(mediaerr.CodeNotFound, "SIP leg not found")
		}
		return internal(err, "sip webhook: get leg")
	}
	if leg.State == model.SipLegStateEnded || leg.State == model.SipLegStateFailed {
		return nil
	}
	var newState model.SipLegState
	switch event {
	case "ringing":
		newState = model.SipLegStateRinging
	case "connected", "answered":
		newState = model.SipLegStateConnected
	case "ended", "completed":
		newState = model.SipLegStateEnded
	case "failed", "busy", "no-answer":
		newState = model.SipLegStateFailed
	default:
		return mediaerr.New(mediaerr.CodeInvalidRequest, "unknown SIP event: "+event)
	}
	var cref *string
	if carrierRef != "" {
		cref = &carrierRef
	}
	if leg.CarrierProvider == "local-sip" && (newState == model.SipLegStateEnded || newState == model.SipLegStateFailed) {
		if raw, active := s.bridges.Load(legID); active {
			raw.(*mediaBridge).stop()
		}
	}
	updated, err := s.store.UpdateSipLegState(ctx, legID, newState, cref)
	if err == repository.ErrNotFound {
		return nil
	}
	if err != nil {
		return internal(err, "sip webhook: update state")
	}
	if updated.State == model.SipLegStateRinging {
		return nil
	}
	evName := EvSipLegEnded
	if updated.State == model.SipLegStateConnected {
		evName = EvSipLegConnected
	}
	s.emit(leg.ProjectID, leg.SessionID, evName, map[string]interface{}{
		"sip_leg_id": legID,
		"state":      string(updated.State),
	})
	return nil
}
