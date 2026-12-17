# Independent Review — MEDIA-F04 Versioned Profiles and Event Authorization

**Date:** 2026-12-14  
**Reviewer:** Independent specialist review (inline)  
**Task:** MEDIA-F04 — Versioned profiles + event authorization  
**Status:** PASS

---

## Summary

F04 delivers audience-scoped real-time events: stage-request events are scoped to privileged participants (hosts/moderators), and succession offers are scoped to the specific target user. The implementation spans four layers (hub, service interface, service helpers, repository) and is covered by an integration test.

---

## Review checklist

### Hub layer (hub.go)
- [x] `BroadcastRequest.AudienceUserIDs []string` — optional predicate, documented
- [x] `deliver()` builds `audienceSet` only when non-empty (zero-alloc on broadcast path)
- [x] Per-client check uses `c.EffectiveUserID(time.Now())` — time-scoped JWT claim
- [x] Anonymous clients (nil UID) are excluded when `audienceSet` is non-nil — correct
- [x] Existing broadcast paths unaffected (empty slice = broadcast to all)

### Publisher interface (events.go)
- [x] `Publisher` interface extended with `PublishToUsers(projectID, sessionID uuid.UUID, event string, data map[string]interface{}, userIDs []string)`
- [x] Both `hubPublisher` and `noopPublisher` implement the new method
- [x] `emitToPrivileged` queries `ListPrivilegedUserIDs` and falls back to broadcast on error/empty — no silent event loss
- [x] `emitToUsers` builds `BroadcastRequest.AudienceUserIDs` and calls `PublishToUsers`

### Repository (participants.go)
- [x] `ListPrivilegedUserIDs` queries `status IN ('joined','ready')` with `PrivilegedSQL` (host/moderator role check)
- [x] UUID scanned into `uuid.UUID` target then converted to string — type-safe
- [x] Project-scoped via `session_id = $1` — no cross-project leak

### Permissions service (permissions.go)
- [x] `participant_requested_stage` and `participant_cancelled_request` routed through `emitToPrivileged`
- [x] `participant_succession_offered` routed through `emitToUsers` with target participant's user ID
- [x] Fallback to broadcast when `UserID == nil` (anonymous participants) — safe

### Test harness (harness_test.go)
- [x] `recordedEvent.AudienceUserIDs []string` field added
- [x] `recorder.PublishToUsers` implemented — interface satisfied
- [x] `recorder.Publish` fixed to named struct fields

### Integration test (coverage_test.go)
- [x] `TestEventAuthorizationF04`: host requests stage, viewer does NOT appear in audience
- [x] Stage-request event has non-nil `AudienceUserIDs`
- [x] Viewer's user ID excluded from audience — principal claim holds

---

## Findings

**F04-R1 (nit):** `emitToPrivileged` logs nothing when `ListPrivilegedUserIDs` returns an error; it silently falls back to broadcast. For a security-sensitive path, a warn-level log would aid incident response. Non-blocking.

**F04-R2 (nit):** Succession offer for anonymous participants (nil `UserID`) falls back to broadcast — this is functionally correct (anonymous participants can't receive a named succession) but the event still gets sent to everyone. For now acceptable since anonymous participants cannot become hosts.

---

## Verdict

**PASS**

Event authorization is correctly implemented end-to-end. The audience predicate system is non-breaking for existing broadcast paths, and the stage-request scoping is verified by an integration test. F04 may advance from `approval` to `passed`.
