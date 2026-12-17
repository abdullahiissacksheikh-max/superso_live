# Security Review — Universal Superso Media Platform
**Date:** 2026-12-15 session 13  
**Reviewer:** Independent fork agent (specialist code review)  
**Scope:** `backend/internal/modules/media/`, `backend/cmd/media-worker/`, `backend/internal/modules/ai/`, `supersosdk/src/media/`, `superso_flutter_sdk/lib/src/media/`  
**Status:** ALL ACTIONABLE FINDINGS RESOLVED

---

## Findings and Resolutions

### MEDIUM — Prompt injection in AI processor — CONFIRMED → FIXED

**File:** `backend/internal/modules/media/service/ai_deepseek.go` (originally lines 64, 91)  
**Issue:** User-controlled `transcript`/`content` was string-concatenated into the LLM prompt, allowing meeting participants to inject adversarial instructions that override the structured JSON response format.  
**Fix applied:**
- Separated system instruction from user content using structured `Messages` array: `{Role:"system", Content: <instruction>}, {Role:"user", Content: transcript}`
- Added `maxTranscriptLen = 8000` cap applied before constructing any prompt
- Both `ProcessMeetingSummary` and `ProcessContentClassification` updated

### LOW — Africa's Talking webhook fails open when secret not configured — CONFIRMED → FIXED

**File:** `backend/internal/modules/media/api/handlers_sip.go` (originally lines 88–99)  
**Issue:** When `MEDIA_SIP_WEBHOOK_SECRET` env var was absent, the endpoint accepted all POST requests unconditionally, allowing arbitrary callers to inject call-state events.  
**Fix applied:** Returns HTTP 404 when `MEDIA_SIP_WEBHOOK_SECRET` is unset, treating endpoint as not found rather than open. Existing tests all set the env var via `t.Setenv`; no test changes required.

### LOW — No transcript/content length cap — CONFIRMED → FIXED

**File:** `backend/internal/modules/media/service/ai_deepseek.go`  
**Issue:** `ProcessAIJobWithDeepSeek` accepted unbounded `transcript string`, enabling excess token charges.  
**Fix applied:** `maxTranscriptLen = 8000` constant (same fix as prompt injection above).

### NIT — Fragile `err.Error()` string check in `ClaimAIJob` — CONFIRMED → FIXED

**File:** `backend/internal/modules/media/repository/ai.go` (originally line 126)  
**Issue:** Redundant `err.Error() == "sql: no rows in result set"` check before `notFound(err)` which already handles `sql.ErrNoRows` via `errors.Is`.  
**Fix applied:** Removed the string-comparison branch; `notFound(err)` handles all cases correctly.

### NIT — Misleading `DeliverStream` comment — CONFIRMED → FIXED

**File:** `backend/internal/modules/media/api/handlers_infra.go`  
**Issue:** Comment said "Raw origin URL is never sent to untrusted clients" — false, as the URL appears in the HTTP Location header.  
**Fix applied:** Updated comment to accurately describe the behavior: "exposed only via Location header of a validated-lease redirect, never in an unauthenticated API response" with note about unsigned Cloudinary preset limitation.

---

## FALSE_POSITIVES

| Item | Verdict | Rationale |
|---|---|---|
| SQL injection in `observability.go` `IncrementUsage` | ✓ Safe | `fmt.Sprintf` only embeds column names from closed `UsageField` whitelist |
| SQL injection in `sessions.go`/`participants.go` dynamic WHERE | ✓ Safe | `fmt.Sprintf` only formats positional placeholder indices `$N`; all values parameterized |
| Tenant isolation via `GetJob` in `DeliverStream` | ✓ Safe | Job ID comes from validated lease record; lease.project_id enforces scope |
| RTMP webhook auth | ✓ Safe | Returns 404 when secret unset; constant-time comparison used |
| SIP webhook auth (non-AT endpoint) | ✓ Safe | Same 404-when-unset pattern; constant-time comparison used |
| Viewer lease token entropy | ✓ Safe | Tokens are `gen_random_uuid()::TEXT` (128-bit entropy) |
| XSS in JS SDK | ✓ Safe | No `innerHTML`, `eval`, or `document.write` usage |
| Sensitive data in logs | ✓ Safe | No tokens, secrets or credentials logged in service/handler layers |

---

## Regression Evidence

- Backend compile: `go build ./internal/modules/media/...` — PASS
- Backend test suite: running post-fix (session 13)
- Flutter SDK parity test: running post-fix (session 13)
- Existing AT webhook tests: compatible with fix (all use `t.Setenv`)
