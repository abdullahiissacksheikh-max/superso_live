---
task: MEDIA-F12-SIP
title: F12 SIP/PSTN telephony integration
status: done
feature: F12
---

## Scope

SIP/PSTN call leg management API: dial out, list legs, hang up. Actual SIP trunk is infra-gated (Twilio, Vonage, etc.). Phone number validation (E.164 format) enforced.

## Acceptance

- [x] `live_sip_legs` table (migration 031) — call leg tracking
- [x] `POST /sessions/:sessionId/sip/dial` — dial out (host required, E.164 phone number)
- [x] `GET /sessions/:sessionId/sip/legs` — list legs (SDK read scope)
- [x] `DELETE /sessions/:sessionId/sip/legs/:legId` — hang up (host required)
- [x] `POST /internal/sip/webhook` — carrier webhook (X-Sip-Secret header auth)
- [x] Phone number validation: E.164 format (`^\+[1-9]\d{7,14}$`)
- [x] State machine: dialing → ringing → connected → held → ended/failed
- [x] Events: `sip.leg_dialing`, `sip.leg_connected`, `sip.leg_ended`
- [x] `TestSipDialOut` integration test passes (including E.164 rejection)

## Implementation evidence

- Migration: `backend/internal/modules/media/migrations/031_media_sip.sql`
- Model: `backend/internal/modules/media/model/live_sip_leg.go`
- Repository: `backend/internal/modules/media/repository/sip.go`
- Service: `backend/internal/modules/media/service/sip.go`
- Handlers: `backend/internal/modules/media/api/handlers_sip.go`
- Routes: `backend/internal/modules/media/api/routes.go` (lines 207-209, 39)

## Infra gates

- SIP trunk provisioning (Twilio, Vonage) required for actual call delivery
- `MEDIA_SIP_WEBHOOK_SECRET` env var required for production webhook security
- `MEDIA_SIP_TRUNK_PROVIDER` + credentials for outbound SIP

## Test evidence

- `TestSipDialOut` — PASS (dial, list, hangup, E.164 validation rejection)
- Backend: 476/476 passing
- JS SDK: 217/217 passing (`sip.dial`, `sip.listLegs`, `sip.hangup`)
- Flutter SDK: 165/165 passing (`dialOut`, `listSipLegs`, `hangupSipLeg`)
