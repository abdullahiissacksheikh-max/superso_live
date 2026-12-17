# Proposed contract supplement

**Every interface in this document is PROPOSED — NOT IMPLEMENTED as specified.** Paths are design candidates for a new namespace. Freeze names against the current route inventory and separately approved Management Core contracts before coding. Keep existing v1 methods, response envelopes, SDK participant-token stores and signal frames working.

## Rules common to the draft

The server derives project and actor from verified credentials. App clients never supply an authoritative host, user, entitlement or project claim. A room ID alone grants no access. Mutations require an idempotency key bound to project, actor, operation and body digest. Repeat returns the original result; reuse with different intent returns conflict. Retain keys at least through the retry window. Compare a server revision on concurrent decisions. Use opaque identifiers; UTC timestamps and explicit expiry. Lists require bounded cursor pagination with stable ordering. Hide unauthorized resources consistently. Preserve compatibility by feature discovery and optional fields; older clients use the existing interactive path. Do not expose secrets in discoverable configuration.

| Proposed method and path | Authorized actor, input | Success | Expected errors and acceptance |
|---|---|---|---|
| GET /v2/media/capabilities | Project actor; current SDK/platform hints optional | Profile IDs/revisions, supported transports and negotiated feature flags | Offline or disabled features remain unavailable. No infrastructure credentials. |
| POST /v2/media/sessions | Authorized creator; profile + revision, start time, admission policy and bounded overrides | Session ID, effective policy revision and timing | Invalid override, policy denied, quota or conflict. Provisioning a paid worker requires its own grant. |
| POST /v2/media/calls | Authenticated caller; authorized recipient IDs, audio/video intent, expiry | Call attempt ID, recipient states, revision | Blocked recipient/abuse limits, conflicting retry. Persist attempt before asynchronous notification. No private destination discovery in errors. |
| POST /v2/media/calls/{id}/decisions | Caller cancel or invited recipient accept/decline/busy; device handle, expected revision | Canonical recipient result; winner receives scoped join reference | Stale, expired, terminal or wrong actor. Atomic winner on competing device accepts; repeated accept on winner idempotent. |
| GET /v2/media/calls | Own subject, bounded cursor and time interval | Visible calls and own outcomes; next cursor | Project/user isolation on every page. Deleted history is excluded. |
| POST /v2/media/sessions/{id}/connect-grants | Admitted participant; role, breakout, reconnect generation | Short-lived, audience-bound, single-use signal ticket and expiring ICE config | Recheck role, bans, session lifecycle, capacity and placement. Redact grants from URLs/logs; enforce ticket use atomically. |
| PUT /v2/media/sessions/{id}/subscriptions/self | Current subscriber; track IDs or visible slots, quality ceilings, expected revision | Applied subset, refusal reasons and revision | Unknown/foreign tracks, outdated revision, expired grant. Never attach new sources while revalidating a denied set. |
| POST /v2/media/sessions/{id}/recordings | Authorized host/operator; consent revision, tracks, layout, retention class | Accepted job ID and pending state | Consent missing/withdrawn, encrypted profile incompatible or quota. No “recorded” status before durable artifact validation. |
| GET /v2/media/recordings/{id} | Authorized project owner or entitled participant | Job state, timestamps, safe failure code and separately entitled artifact reference | Artifact unready/expired/deleted. Reauthorize playback independently. |
| DELETE /v2/media/recordings/{id} | Authorized retention operator | Deletion request ID; tombstone on reconciliation | Revoked job cannot recreate object. Verify derivatives and cached manifests. |
| POST /v2/media/sessions/{id}/broadcasts | Entitled operator; permitted rendition set and audience policy | Job ID, pending status | Encoder/origin failure isolated from conversation. Bound job count and expenditure. |
| POST /v2/media/broadcasts/{id}/playback-grants | Entitled viewer with fresh project context | Short-lived playback URL, expiry, approximate delay | Denied region/entitlement, stream unavailable, revoked access. Cache configuration must respect access scope. |

For host succession, use a server-side policy with an explicit eligible successor and timeout. Existing transfer capabilities should be reused where supported. No arbitrary network-destination fields are proposed for worker output. Extending an existing API rather than adding a v2 operation is acceptable if parity review proves identical old defaults and no changed privilege.

## Event contracts

Proposed envelope fields: eventId, schemaVersion, projectId, resourceId, resourceRevision, occurredAt, deliveryAudience, payload. Sequence within a resource; do not impose a total order across rooms. Commit state and an outbox record together; a dispatcher retries with bounded backoff, then records delivery failure. Permission-filter delivery and replay. Disconnected clients fetch an authorized snapshot before applying newer deltas.

| Proposed event | Trigger and destination | Minimal payload / reconciliation |
|---|---|---|
| call.invited / call.recipient-decided / call.closed | Committed call transition; addressed identities or devices only | Opaque call ID, expiry, decision, revision. Push is a wake hint. Fetch authoritative decision before showing ringing or joining. |
| session.grant-changed | Grant update; affected participant, active node and moderators | Capability, effective revision and deadline. Node acknowledges enforcement; stale epoch cannot acknowledge. |
| session.placement-changed | Placement lease takeover; current authorized participants | Epoch and reconnect hint. No node credentials; exchange a fresh grant. |
| recording.state-changed | Durable worker update; consented participants and entitled operator | Job ID, state, timestamp and safe failure code. Artifact URL issued separately. |
| broadcast.state-changed | Publish/stop/failure; entitled viewers | Broadcast ID, state and timeline offset. Fallback is explicit; do not silently move viewers into interactive seats. |

Continue to recognize existing MEDIA_* codes. Proposed conflict, throttled and unavailable families should include safe action hints and optional bounded retry delays. Treat user denial, terminal session, bans, supersession and expired invitations as terminal for that intent. Exponential backoff with jitter applies to transient connectivity. Clients should distinguish permission to try, accepted intent, network connection, first decoded media and playable recording in their UI.

## Proposed recovery state machines

| Owner | Transition | Race and recovery rule |
|---|---|---|
| Session service, existing | scheduled → waiting/live; waiting → live/ended/cancelled; scheduled → cancelled; live → ended; ended/cancelled → archived | Same-state retry is allowed by the model. No resurrection. Purge is separate from archive. |
| Call controller | created → ringing → accepted / declined / busy / missed / cancelled per recipient; accepted → joined or failed | Deadline uses server time. A delayed push cannot reopen a terminal call. Joining and answering are separate facts. |
| Client signaling | idle → obtaining grant → negotiating → connected → interrupted → reconciling → negotiating or closed | Slow negotiation gets a deadline. Network switch/foreground triggers one active recovery attempt. Fetch current policy before rebuilding peer connections. |
| Participant authority | admitted → connected → grace → rejoined / left; waiting → admitted / denied; terminal kicked/banned | Browser refresh restores scoped identity if permitted. Stale peers cannot close replacements. Leaving cancels timers and stops capture/releases devices. |
| Host authority | present → missing → restored / successor assigned / ended | Use one transactional decision for simultaneous return and succession. Existing sessions keep current host behavior by default. |
| SFU coordinator | placed → serving → draining → released; lost lease → fenced | Drain admits no new rooms. New node rebuilds peers, never promises RTP continuity. Signaling restart triggers fresh negotiation and scoped resubscription. |
| Worker | requested → admitted → running → finalizing → ready / partial / failed → deleting → deleted | On consent loss stop ingest; retry finalization only if still authorized. Handle orphan objects and retain a deletion audit. |

On TURN failure try authorized alternate candidates within a deadline, expose a usable audio-only/leave choice where possible, and release relay reservations. On token expiration refresh via Auth and reevaluate admission. A simultaneous moderator grant/revoke must resolve by revision; stale events cannot restore the older permission. The server owns role state; remote unmute can permit capture but the device user must opt in.

## Proposed wire schema supplement

The following schema choices complete this draft sufficiently for implementation review. They remain PROPOSED — NOT IMPLEMENTED. The owner may revise bounds during F01/F04 contract approval. Use the existing credential validation and actor resolution, with additional operation/member policy. A public project key alone cannot create privileged grants. No role/entitlement supplied in metadata is authoritative.

All path IDs are UUID strings except opaque playback references. JSON properties below use camelCase in this proposed v2 supplement. This differs from some existing wire DTOs and requires explicit new-version client serialization; existing v1 field names remain unchanged. Keep the platform success/message/data convention, with a resource revision string and safe error code. Decimal revision/epoch strings avoid JavaScript integer truncation. Request arrays reject duplicates and unknown IDs. Dates use RFC3339 UTC. Credentials use Cache-Control no-store.

| Draft structure | Required fields and proposed validation |
|---|---|
| Capability response | profiles[{id:string,revision:string,features:string[]}], transports:string[], sdkConstraints:object, policyRevision:string. Only actually enabled capabilities returned. |
| Session create | profileId:string, profileRevision:string, title:string≤200; optional scheduledAt, admissionPolicyId, overrides:allowlisted policy fields. Reject unknown override keys and values beyond project caps. Effective policy snapshot returned with sessionId, revision, status and createdAt. |
| Call create | recipientIds:UUID[1..32], mediaIntent:audio or audioVideo, expiresInSeconds:integer15..120 with proposed default30. Optional applicationContextRef:string≤128, checked against trusted conversation/roster logic. Return callId, revision, expiresAt and recipient summaries. |
| Recipient summary | recipientId, state:invited/accepted/declined/busy/missed/cancelled/joined/failed, decidedAt nullable. State visibility is restricted to permitted conversation participants. Device identifiers are never shared with other recipients. |
| Call decision | action:accept/decline/busy/cancel, expectedRevision:string, deviceHandle:string≤128 bound to the requesting subject and trusted device registration. Return canonical call and recipient revision. Only winning acceptance receives a connect reference; no other device credential is exposed. |
| Call/history list | cursor:string≤1024, limit:integer1..100 default25; optional after/before UTC interval with configured retention bound. Return items:CallSummary[], nextCursor nullable. The cursor is opaque and scoped to current actor/filter. |
| Connect grant | role:publisher/subscriber, expectedSessionRevision:string, optional breakoutRoomId:UUID, reconnectGeneration:string. Derive participant from authenticated admission. Return grantId, oneUseTicket, expiresAt, placementEpoch, role, iceServers with scoped expiring credentials and effective policy revision. Proposed ticket TTL60s, independent of the longer participant proof. A ticket authorizes one connection role and cannot replace room membership. |
| Subscription selection | trackIds:UUID[] and/or layout slots with a server-defined maximum, maxVideoTracks:nonnegative integer within profile cap, qualityCeiling:baseline/low/medium/high, expectedRevision:string. Return appliedTrackIds, denied[{trackId,code}], revision. No promise of encoded layers until capability discovery advertises them. |
| Recording create | consentRevision:string, sourceParticipantIds:UUID[] or explicitly approved all-consented scope, layout:tracks/composite, retentionClassId:string, optional outputProfileId:string. Every source must still be eligible at capture time. Return jobId,state:requested,revision,createdAt. |
| Recording job response | jobId,sessionId,state,revision,createdAt,startedAt?,stoppedAt?,durationMs?,artifactRef?,failureCode?. States requested/admitted/running/finalizing/ready/partial/failed/deleting/deleted. URLs are issued only by a separately authorized artifact read. |
| Recording deletion | expectedRevision:string and optional reason:string≤200; return deletionRequestId,state:deleting,revision. A terminal deletion receipt includes completedAt and retention disposition without object secrets. |
| Broadcast create | outputProfileId:string, audiencePolicyId:string, consentRevision if capture/processing policy requires it, expectedSessionRevision:string. Profile references approved rendition/destination allowlists; no arbitrary outbound URL. Return jobId,state:requested,revision. |
| Playback grant | optional device/playback capability hints; derive viewer entitlement from trusted actor. Return playbackRef,expiresAt,estimatedLiveDelayMs nullable,transport and revision. Short TTL follows owner policy; unknown delay remains null. |
| New event envelope | eventId:UUID,schemaVersion:integer,projectId:UUID,resourceId:UUID,resourceRevision:string,occurredAt:UTC,deliveryAudience:server-owned descriptor,payload:versioned allowlisted object. Redact internal audience and routing fields from client projections. |

Proposed HTTP behavior is 200 for reads and canonical idempotent decisions, 201 for a newly created session/call, 202 for admitted asynchronous job/deletion, 400 for invalid schema, 401 for missing/invalid required identity, 403 for a known permitted-to-disclose resource with denied action, 404 for invisible or absent resources, 409 for revision/intent conflict, 410 for a safely disclosable expired/terminal reference, 429 for a quota/rate rejection and 503 for temporarily unavailable authority/worker admission. Detailed denial must not reveal a private room or recipient. Browser WebSocket handshake errors require a safe HTTP preflight reason and an actionable generic fallback because the browser may hide an upgrade error body.

Proposed new error families are MEDIA_CAPABILITY_UNAVAILABLE, MEDIA_REVISION_CONFLICT, MEDIA_INTENT_CONFLICT, MEDIA_GRANT_EXPIRED, MEDIA_JOB_UNAVAILABLE and MEDIA_CONSENT_REQUIRED. These names must be checked against the final backend error registry before adoption. Reuse existing codes where their semantics match. Include requestId and optional bounded retryAfterMs with sanitized messages. No stack traces, raw provider responses or credential values.

Idempotency keys cover retries for at least the longest admitted operation/retry window. A fresh key cannot bypass the active-call or active-job uniqueness constraints. Store the digest and outcome atomically with the intent. Recording and broadcast cancellation/deletion require permanent job tombstones long enough to reject delayed worker output.
