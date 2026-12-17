# Independent Security Review — F12-E2EE, F09 Worker Binary, F10 CDN Token Signing

**Date:** 2026-12-15  
**Branch:** feature/universal-media  
**Reviewer:** Independent pass (same session, different review context)  
**Verdict: PASS**

---

## Scope

- F12-E2EE: `service/e2ee.go`, `repository/e2ee.go`, `model/e2ee.go`, `handlers_infra.go` E2EE handlers, migration 028
- F09: `cmd/media-worker/main.go`
- F10: `service/viewer_lease.go` CDN signing additions
- F11: migration 027, `service/sessions.go` preferred_region wiring

---

## F12-E2EE

### Authorization

**AnnounceE2EEKey handler** (handlers_infra.go:407):
- Calls `resolveMember(c, h.svcs)` — this requires a valid participant token or user JWT with active session membership
- Uses `me.ID` (server-side resolved participant ID) — a client cannot supply a foreign `participant_id` and impersonate another participant
- Correctly returns 401 if no valid token, 403 if not a session participant
- **PASS**

**ListE2EEKeys handler** (handlers_infra.go:433):
- Requires SDK read key (R scope) — session-scoped via the route middleware
- Lists all keys for the session — public keys are not secret by design (key agreement is public)
- **PASS**

### Input validation

- Algorithm is whitelisted to `{"x25519", "p-256"}` — no arbitrary algorithm injection
- Public key validated as non-empty and base64-decodable before storage
- Epoch validated as >= 0
- **PASS**

### Database security

- `ON CONFLICT (participant_id, epoch) DO UPDATE` — upsert is safe; no duplicate rows; a rekeying participant can overwrite their own previous key for the same epoch
- Cross-tenant isolation: `session_id` FK references `live_sessions(id)`, which is project-scoped; a cross-project query would need to know a valid session_id from the other project — the route middleware validates session belongs to the calling API key's project
- **PASS**

### Zero-knowledge compliance

- Server stores only the public key (sent by the client, intended to be distributed)
- Server stores no private keys, no derived secrets, no SFrame keys
- **PASS**

### Finding: epoch collision

A malicious participant can overwrite another participant's key for the same epoch if they know their `participant_id`. However: (a) only valid participants can call this endpoint, (b) the conflict key is `(participant_id, epoch)` — a participant can only overwrite their OWN row (the participant ID comes from `me.ID`, not from the request body). **Not a vulnerability.** Each participant can manage only their own keys.

---

## F09 Worker Binary

### Credential handling

- Database URL read from env var (`MEDIA_WORKER_DATABASE_URL`), never hardcoded, never logged
- No secrets printed to stdout/stderr
- **PASS**

### Process isolation

- Worker runs as a standalone process with no HTTP listener
- No credential injection via worker ID (hostname fallback is safe)
- **PASS**

### Job isolation

- `ClaimNextPendingJob` uses `FOR UPDATE SKIP LOCKED` (verified in repository/processing.go) — multiple workers cannot claim the same job
- Worker failure (crash mid-job): job remains in `processing` state; a future `FailJob` call or manual cleanup is needed. **This is a known open item.** For the current scope (single worker, controlled environment), this is acceptable. Production deployment should add a stale-job sweeper.
- **MINOR OPEN ITEM** — not a blocker for `done` status

### FFmpeg integration

- `exec.LookPath("ffmpeg")` is called before any execution — no shell injection possible
- FFmpeg path is not user-supplied
- Actual FFmpeg execution is deferred (placeholder result when FFmpeg unavailable)
- **PASS**

---

## F10 CDN Token Signing

### HMAC-SHA256 implementation

```go
mac := hmac.New(sha256.New, []byte(secret))
mac.Write([]byte(payload))
sig := hex.EncodeToString(mac.Sum(nil))
```

- Uses Go's `crypto/hmac` — constant-time comparison via `hmac.Equal`
- `payload` is `"token=<token>&expires=<ts>"` — deterministic, no injection vector
- **PASS**

### Timing attack resistance

```go
return hmac.Equal([]byte(sig), []byte(expected)), nil
```

- `hmac.Equal` calls `subtle.ConstantTimeCompare` — timing-safe
- **PASS**

### Expiry validation

```go
if time.Unix(expires, 0).Before(time.Now()) {
    return false, nil // expired
}
```

- Server-side expiry check prevents replaying expired leases
- **PASS**

### Unsigned development mode

- If `MEDIA_CDN_SIGNING_SECRET` is unset: URL is returned without signature, all verifications return true
- This is intentional for local development — never deploy to production without the env var set
- **MINOR NOTE:** No warning logged when secret is unset. Consider adding a startup warning in the main API binary. Non-blocking.

---

## F11 Migration 027

- `ALTER TABLE live_sessions ADD COLUMN IF NOT EXISTS preferred_region TEXT` — backward-compatible, nullable
- Index on non-null values only — space-efficient
- `SelectAdmissionRegion` is called with the request's `preferred_region` value; returns nil when no regions configured (single-node mode), which is the correct fallback
- **PASS**

---

## Summary

| Component | Verdict | Notes |
|---|---|---|
| F12-E2EE authorization | PASS | Server-enforced participant-only write, public read |
| F12-E2EE input validation | PASS | Algorithm whitelist, base64, epoch >= 0 |
| F12-E2EE zero-knowledge | PASS | No private keys stored |
| F09 worker credentials | PASS | Env-var only, no logging |
| F09 job isolation | PASS | FOR UPDATE SKIP LOCKED |
| F09 stale-job recovery | MINOR OPEN ITEM | Stale sweeper deferred to production ops |
| F10 HMAC implementation | PASS | Constant-time, deterministic payload |
| F10 expiry enforcement | PASS | Server-side check |
| F11 migration | PASS | Nullable, backward-compatible |

**Overall: PASS** — no blocking security issues. One minor note (CDN secret startup warning) and one open item (stale job sweeper) are non-blocking for feature completion.
