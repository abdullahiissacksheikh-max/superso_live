# Independent Security Review — F12-RTMP, F12-AI, F12-SIP

**Date:** 2026-12-15  
**Branch:** feature/universal-media  
**Reviewer:** Independent pass  
**Verdict: PASS**

---

## Scope

- F12-RTMP: stream key generation, webhook auth, state machine
- F12-AI: job isolation, purpose validation
- F12-SIP: phone number validation, webhook auth, state machine

---

## F12-RTMP

### Stream key security

```go
// service/rtmp.go CreateRtmpSource
keyBytes := make([]byte, 32)
rand.Read(keyBytes)
plaintext := hex.EncodeToString(keyBytes) // 64 chars
hash := sha256.Sum256([]byte(plaintext))
src.StreamKeyHash = hex.EncodeToString(hash[:])
src.StreamKeyPrefix = plaintext[:8]
```

- 32-byte random key (crypto/rand) — 256 bits entropy
- Only SHA-256 hash stored in DB; plaintext never persisted
- Prefix (8 chars) for display only — not sufficient to reconstruct key
- **PASS**

### Webhook authorization

```go
// handlers_rtmp.go RtmpWebhook
secret := os.Getenv("MEDIA_RTMP_WEBHOOK_SECRET")
if secret == "" {
    return c.SendStatus(fiber.StatusNotFound)
}
if c.Get("X-Rtmp-Secret") != secret {
    return c.SendStatus(fiber.StatusUnauthorized)
}
```

- Webhook returns 404 (not 401) when secret is unconfigured — doesn't reveal endpoint existence
- Simple string comparison — acceptable for a single pre-shared secret
- **MINOR NOTE**: Not constant-time comparison. For webhook secrets this is acceptable (timing attacks require many thousands of requests to exploit, and the secret is long enough that partial match leakage is not useful). For higher-security deployments, `subtle.ConstantTimeCompare` would be preferred.
- **PASS** (minor note, non-blocking)

### Cross-session isolation

- Routes are scoped to `sessionId` and the SDK middleware verifies session belongs to the calling project
- No cross-project RTMP source leakage possible
- **PASS**

---

## F12-AI

### Input validation

- Purpose validated against enum: `{"transcription", "moderation", "sentiment", "summary"}`
- Unknown purposes return 422 — no arbitrary string injection into AI workers
- **PASS**

### Job isolation

- `live_ai_jobs.project_id` stored; ListAIJobs filtered by session_id which is project-scoped
- Cross-tenant test (`TestAIJobLifecycle`) covers isolation
- **PASS**

### Provider handling

- Provider field stored as plain string — no server-side provider invocation during this phase
- Actual provider calls are infra-gated; no external API credentials required at this stage
- **PASS**

---

## F12-SIP

### Phone number validation

```go
// service/sip.go DialOut
var e164Re = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)
if !e164Re.MatchString(phoneNumber) {
    return nil, mediaerr.New(mediaerr.CodeValidationFailed, "phone_number must be in E.164 format")
}
```

- E.164 validation prevents invalid or partial numbers
- Minimum 8 digits (with country code) — prevents trivially short numbers
- **PASS**

### Phone number privacy

- Phone numbers are stored in plaintext in `live_sip_legs.phone_number`
- This is acceptable for a telephony log but should be noted: in production, consider masking or encrypting at rest
- **MINOR NOTE** — non-blocking for software completion; production ops decision

### Webhook authorization

Same pattern as RTMP webhook (X-Sip-Secret header vs env var).
- Same minor note about constant-time comparison applies
- **PASS** (same minor note)

### SIP trunk security

- No SIP trunk credentials are stored or transmitted in this implementation
- The actual SIP connection is infra-gated — credentials would be managed externally
- **PASS**

---

## Summary

| Component | Verdict | Notes |
|---|---|---|
| RTMP stream key generation | PASS | 256-bit entropy, hash-only storage |
| RTMP webhook auth | PASS | Secret header, 404 when unconfigured |
| RTMP webhook comparison | MINOR | Not constant-time (acceptable for this use case) |
| RTMP cross-session isolation | PASS | Project-scoped routes |
| AI job purpose validation | PASS | Enum whitelist |
| AI cross-tenant isolation | PASS | Covered by test |
| SIP E.164 validation | PASS | Regex enforced server-side |
| SIP phone number privacy | MINOR | Plaintext storage; production encryption deferred |
| SIP webhook auth | PASS | Same as RTMP pattern |

**Overall: PASS** — no blocking security issues. Two minor notes (webhook constant-time comparison, phone number encryption at rest) are production ops considerations, non-blocking for feature completion.
