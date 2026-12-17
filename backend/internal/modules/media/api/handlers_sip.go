package api

// F12-SIP: telephony call leg handlers.

import (
	"crypto/subtle"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	mediaerr "superso.io/core/internal/modules/media/errors"
	mediaService "superso.io/core/internal/modules/media/service"
)

// DialOut creates an outbound SIP call leg for a session.
// Body: {"phone_number": "+12125551234", "display_name": "Support Line", "provider": "internal"}
func (h *Handlers) DialOut(c *fiber.Ctx) error {
	sess := session(c)
	var req struct {
		PhoneNumber string `json:"phone_number"`
		DisplayName string `json:"display_name,omitempty"`
		Provider    string `json:"provider,omitempty"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	if req.PhoneNumber == "" {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "phone_number required"))
	}
	leg, err := h.svcs.DialOut(c.UserContext(), sess.ID, sess.ProjectID, req.PhoneNumber, req.DisplayName, req.Provider)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusCreated, "SIP leg created", leg)
}

// ListSipLegs returns all SIP legs for a session.
func (h *Handlers) ListSipLegs(c *fiber.Ctx) error {
	sess := session(c)
	legs, err := h.svcs.ListSipLegs(c.UserContext(), sess.ID)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "SIP legs loaded", legs)
}

// HangupSipLeg ends a SIP call leg.
func (h *Handlers) HangupSipLeg(c *fiber.Ctx) error {
	sess := session(c)
	legID, err := uuidParam(c, "legId")
	if err != nil {
		return fail(c, err)
	}
	if err := h.svcs.HangupSipLeg(c.UserContext(), legID, sess.ID, sess.ProjectID); err != nil {
		return fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// SipWebhook processes carrier call state events.
// Auth: X-Sip-Secret header must match MEDIA_SIP_WEBHOOK_SECRET env var.
func (h *Handlers) SipWebhook(c *fiber.Ctx) error {
	secret := os.Getenv("MEDIA_SIP_WEBHOOK_SECRET")
	if secret == "" {
		return c.SendStatus(fiber.StatusNotFound)
	}
	if subtle.ConstantTimeCompare([]byte(c.Get("X-Sip-Secret")), []byte(secret)) != 1 {
		return c.SendStatus(fiber.StatusUnauthorized)
	}
	var req struct {
		LegID      string `json:"leg_id"`
		Event      string `json:"event"`
		CarrierRef string `json:"carrier_ref,omitempty"`
	}
	if err := body(c, &req); err != nil {
		return fail(c, err)
	}
	legID, err := uuid.Parse(req.LegID)
	if err != nil {
		return fail(c, mediaerr.New(mediaerr.CodeInvalidRequest, "invalid leg_id"))
	}
	// Only internal legs accept generic events. Provider callbacks and
	// local dialog receipts have independent correlation requirements.
	obj, e := h.svcs.ActiveRepository().GetSipLeg(c.UserContext(), legID)
	if e != nil || obj.CarrierProvider != "internal" {
		return c.SendStatus(fiber.StatusNotFound)
	}
	if h.svcs.RoutesOwners() || c.Get(ownerEpochHeader) != "" {
		if handled, e := routeCallback(c, h.svcs, obj.SessionID); handled {
			return e
		}
	}
	if err := h.svcs.HandleSipWebhook(c.UserContext(), legID, req.Event, req.CarrierRef); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "SIP webhook processed", nil)
}

// AfricasTalkingSipWebhook handles Africa's Talking Voice call state callbacks.
// AT sends form-encoded data. MEDIA_SIP_WEBHOOK_SECRET must be set; the endpoint
// returns 404 when it is absent so callers cannot probe for its existence.
// Endpoint: POST /internal/sip/africastalking/webhook
func (h *Handlers) AfricasTalkingSipWebhook(c *fiber.Ctx) error {
	secret := os.Getenv("MEDIA_SIP_WEBHOOK_SECRET")
	if secret == "" {
		// No secret configured — treat the endpoint as not found rather than
		// accepting unauthenticated call-state events from arbitrary callers.
		return c.SendStatus(fiber.StatusNotFound)
	}
	if subtle.ConstantTimeCompare([]byte(c.Get("X-Sip-Secret")), []byte(secret)) != 1 {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	evt := mediaService.ATSipWebhookEvent{
		CallSessionState:  c.FormValue("callSessionState"),
		SessionID:         c.FormValue("sessionId"),
		Direction:         c.FormValue("direction"),
		CallerNumber:      c.FormValue("callerNumber"),
		DestinationNumber: c.FormValue("destinationNumber"),
		IsActive:          c.FormValue("isActive"),
	}

	if h.svcs.RoutesOwners() || c.Get(ownerEpochHeader) != "" {
		obj, e := h.svcs.ActiveRepository().GetSipLegByCarrierRef(c.UserContext(), evt.SessionID)
		if e != nil {
			return c.SendStatus(fiber.StatusNotFound)
		}
		if handled, e := routeCallback(c, h.svcs, obj.SessionID); handled {
			return e
		}
	}
	if err := h.svcs.HandleATSipWebhook(c.UserContext(), evt); err != nil {
		return fail(c, err)
	}
	return ok(c, fiber.StatusOK, "AT SIP webhook processed", nil)
}
