# Master completion report — canonical Superso, 16 December 2026

Branch `feature/canonical-convergence`, local only. Nothing was pushed,
published, deployed, purchased or run against a shared or production system.
The final commit and recovery bundle fingerprint are recorded in
`~/Desktop/superso_integration/RECOVERY.md`.

**Status: ENG-045 passed, not done.** Local acceptance checks pass. It is not
integrated, infrastructure and provider gates are open, and some local
engineering remains (last section).

## 1. Owner architecture decisions

| Decision | State | Evidence or limit |
|---|---|---|
| Storage Engine is the canonical store | Done for media | The worker reads sources and writes output only through it; direct Cloudinary and `aws` uploads removed |
| Contabo S3 is the planned primary | Ready, unproven | Shown on MinIO, including multipart; never against Contabo |
| Recordings and processed artifacts use Storage Engine | Done | Capture, sources, HLS and playback |
| Media uses the project AI Gateway only | Done | `DEEPSEEK_API_KEY` fallback removed; runs against a stub provider through the real Gateway |
| Functions use the project AI Gateway only | Partial | `ai.chat` works through the native broker pipeline in tests; **the running server does not assemble that broker**, so no function can call it yet |
| No separate AI or storage configuration | Done for AI and media storage | Africa's Talking telephony still uses operator environment variables |
| Functions custody, signatures, isolation preserved | Held | SDK candidate regenerated only by the approved generator; migration 011 unregistered; no microVM claim |
| Automated, encrypted, off-host, recoverable backups | Built, drilled locally | 10/10 on a disposable cluster and MinIO; no real off-host run |

## 2. Completed in this continuation

- Server-side recording of consenting participants, composited into the
  playback that already existed. Previously nothing captured media.
- AI jobs can be processed (`.../process`); before, they stayed pending forever.
- Job sources from the Storage Engine; unsupported job types refused; missing
  FFmpeg fails a job instead of reporting it done; scratch files removed; stale
  jobs recovered.
- Recording playback URL in both SDKs and participant proof on leases; AI
  processing and recording methods and events in both; Flutter upload tags fixed.
- Request contexts: every handler now passes one that outlives the request.
- Backup: streamed dumps, read-only role, failure and staleness alerts,
  deletion-protection guidance.
- Media worker unit, coturn example, VDS activation checklist.
- The documentation checker's 23 errors fixed (link syntax only).

## 3. Security results

Found in the code that had previously passed, and fixed, with regression tests:

- Any project's server key could claim, finish or read other tenants' jobs.
- Hosts could control other sessions' stream keys and call legs, and forge
  others' recording consent; a session host could turn any project file into
  playable output.
- Any end user hosting a session could dial any number on the operator's
  carrier account; "sandbox" mode used the live endpoint.
- Project-supplied AI base URLs could reach internal addresses.
- Any developer could drain shared media nodes.

An independent agent reviewed the changes and reported nine defects, mostly in
the new recorder (a 10-second pause ended a track, shutdown lost recordings, a
database error deleted them). Eight are fixed; the ninth (jobs without a source)
is intended for customers' own workers and documented.
A re-review of those fixes found three more: a dial without `provider` skipped
the billing limit, one empty capture segment failed the whole composite, and one
unguarded map read. All three are fixed with tests; those last fixes were not
reviewed again.

`go vet` clean. Race detector clean on the Media packages, worker and AI client.
gosec: 3 HIGH (cgo-generated code of a macOS test utility), 0 MEDIUM, 197 LOW.
This is a review of the changes, **not an audit of the whole platform**.

The behaviour changes you approved were checked against dashboard and SDK use:
the dashboard uses admin routes, which are unaffected apart from media node
routes (super-admin only; the dashboard does not call them). SDK apps gained the
missing participant proof. Server integrations that used a plain write or read
key for jobs, SIP legs, consent or AI results now need a trusted server key.

## 4. Test evidence

| Check | Result |
|---|---|
| Backend regression on code commit `2c6e861`, fresh databases | 104 packages, 4,484 tests pass, 0 fail, 4 skipped |
| JavaScript SDK | 305/305, build passes |
| Flutter SDK | 355/355, analyzer no errors |
| Dashboard | production build passes |
| Recording end to end (real VP8/Opus over WebRTC, worker binary, decode) | pass |
| Storage local and S3, multipart | pass |
| Backup and restore drill | 10/10 |
| Documentation checker | no errors |

Logs are in `~/Desktop/superso_integration/evidence/`.

Skipped:

- `TestDeepSeekHealthCheck`, `TestDeepSeekMeetingSummary`: live, billable calls.
  The live provider was **not** re-exercised after the outbound address guard.
- `TestATVoiceSandboxDial`: needs the sandbox account. The stored credential
  could not be read: Infisical returned HTTP 403 for the shell's `TOKEN`, and no
  fallback to an owner session was attempted.
- `TestWebSDKInterop`: pinned to a reviewed fixture whose SDK build predates this
  candidate.
- The former Cloudinary worker test was removed with the upload path it tested.

**Correction to the previous report.** The ENG-044 regression made real DeepSeek
calls (five tests) using `API_KEY` and `GPT_MODEL` from the shell, without saying
so. `local/qualify-backend.sh` now strips provider variables unless
`LIVE_PROVIDERS=1`.

## 5. Infrastructure and release

[EXTERNAL_CHECKLIST.md](EXTERNAL_CHECKLIST.md) holds the VDS, KVM, Contabo,
backup, monitoring, provider and device requirements, and the release sequence:
audit, registry reconciliation, SDK versions and skills, history decision, owner
approval and push, Staging then Production, SDK publication, smoke and records.

## 6. Local engineering still open

These need no infrastructure and are **not done**:

- Functions: no worker host daemon; the running server cannot store secrets,
  admit invocations or serve the broker; no maintenance loop, signed HTTP
  triggers or event producers (IMP01–17 remain open).
- Telephony audio bridging and RTMP ingest do not exist.
- Breakout rooms are not recorded; a crash (not a clean shutdown) loses a
  recording in progress.
- Chunked uploads can be created but not completed.
- Flutter lacks end-to-end encryption frame protection.
- SDK versions and official skills are not updated for publication.
