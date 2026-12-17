# Capability, qualification and gap matrix

“Existing source” below means an inspected implementation and its registered contracts. Historical tests retain their original candidate and scope. Current deployed Media behavior was not inspected. Published SDK0.7.0 methods are a verified retained-artifact fact. Feature correctness on physical clients and real networks remains separate. [Source audit](current/CURRENT_STATE.md) · [contract inventory](current/HTTP_INVENTORY.md) · [SDK evidence](sdk/SDK_AUDIT.md)

| Capability | Existing implementation / client access | Present evidence and missing acceptance | Proposed action |
|---|---|---|---|
| Session create/list/edit/start/end/cancel/archive/purge | Shared service, REST; archive/purge owner dashboard only | Source, golden routes, historical tests. Current Production status unknown. | Preserve distinct lifecycle and owner policy. |
| Participants, publishers, subscribers | Durable participant plus role-specific peers; SDK joins and state | Source and historical packet fixtures. Publisher flag is different from subscriber peer count. | Clarify metric labels; qualify no-device and double-role cases. |
| Guest and authenticated identity | Project key, optional Auth JWT, session participant proof | Source, tenant/actor checks. Current token/session revocation needs ongoing transport acceptance. | Reuse identity and strengthen bounded revocation. |
| Pending participation and stage | Requests, moderator decisions, invitation acceptance, audience/stage state | HTTP, both SDKs and moderation UI; no private-call ringing controller. | Preserve stage policy. Keep call invitations separate. |
| Camera/microphone/screen restrictions | Server grants/rank and packet forwarding policy | Source/historical RTP tests. Source label cannot prove camera content from arbitrary clients. | Qualify actual capture/stop behavior; bound track count and packet policy. |
| Self mute / camera off | Participant state and SDK control helpers | UI/server confirmation and source controls. OS capture remains app-owned. | Verify cycles, denied permission and disposal on all supported clients. |
| Screen share | Source labels, SDP direction correction, stream identity | Implemented; older physical screen failures and follow-up fixes do not constitute a new full pass. | Preserve fix; require same-peer stop/restart browser/native evidence. |
| Device observation / switching | Participant telemetry, SDK metadata; OS capture outside engine | Devices page observes clients. No remote switch-hardware API found. | Explicit app adapters and tested permissions/routes. |
| Waiting room | Queue/admit/reject/ban/admit-all | Backend, SDK, dashboard and historical tests | Preserve admission vs connected distinction. |
| Breakouts | Create/move/return/close, separate SFU room keys | Implemented single-node path; cross-node move unqualified | Preserve room isolation; future placement-aware recovery. |
| Voice rooms | Same session store, speaker/listener/moderator, raise hand, transfer host | Both SDKs and dashboard | Reuse audio profile; verify camera denial and offline grant expiry. |
| Speaker queue | Ordered requests, promote/end/remove/priority | Service/persistence/events/SDK | Preserve; define temporary turn expiry only where needed. |
| Pin and spotlight | Moderator/session layout state | Implemented state change; no selected-track forwarding guarantee | Preserve UI meaning; add separate subscription selection contract if justified. |
| Active speaker | Audio-level extension and speaking event | Source implementation depends on negotiated audio level; universal device behavior unverified | Measure false switches, silence, competing speech and unsupported extension. |
| Attendance | Connect/reconnect/leave intervals and summaries | Historical tests; presence is different from actual viewing/learning | Preserve intervals and define app attendance policy. |
| Analytics / usage / audit | Daily stats, timeline, permission audit, best-effort logs | Current incoming byte counters cannot establish outbound billing or complete quality | Add measured producers and reconciled units before SLO/billing claims. |
| Settings and limits | Persisted project config, admission/capture hints | Read DTO exposes relay fields; GET can initialize defaults; cross-session hard-limit race needs qualification | Safe projection, scoped relay access and project reservation accounting. |
| Private metadata/events | Project scope and server-only event publication | Room-member disclosure and generic subscribe path need explicit policy | Foundation gap before private calling claims. |
| Encrypted media | WebRTC DTLS-SRTP terminates at SFU | Transport security source/protocol; E2EE absent in inspected Media | Accurate transport claim; optional endpoint encryption with separate key design. |
| Simulcast, SVC, Last-N/adaptive selection | Single-layer SFU; unused flags removed in migration014 | No operational layer scheduler or per-receiver selector found | Add measured subscription optimization incrementally. |
| Ringing, acceptance, busy/missed, multi-device arbitration | Session join exists; legacy invitation tables were removed | Dedicated call lifecycle not implemented in inspected Media | Durable call/recipient/device controller and Notifications adapter. |
| Host recovery / succession | Existing timeout, graceful shutdown, reconciliation and voice transfer | Restart stops connections. Automatic profile-specific succession not established | Preserve existing defaults; approve succession policy before additions. |
| Recording/replay | Legacy schema names/metadata do not establish executable pipeline | No qualified recorder/worker/artifact lifecycle found | Optional consented processing plane and Storage jobs. |
| Passive large-audience playback | Interactive subscribers receive SFU tracks | No Media HLS packager/origin/CDN pipeline found | Conditional hybrid delivery; measure audience and delay first. |
| Cross-node / regional sessions | Current process-local room and reservations | No qualified distributed owner/lease/placement/cascade | Optional room-affine scaling, then conditional cascading. |
| RTMP/SRT / SIP/PSTN | No supported gateway in inspected Media | External dependencies, costs and security acceptance open | Defer to separately justified optional work. |
| AI agents, captions, translation and media bots | Existing AI service is an integration boundary | No qualified Media processing participant/consent pipeline | Optional scoped worker/client, with budget and consent. |

## Priority and preservation

F01–F04 in the [future registry](implementation/IMPLEMENTATION_BLUEPRINT.md) cover the baseline, privacy/relay, lifecycle qualification and profile contract foundation. F05 reuses existing meetings, education and audio-room controls. Calling adds F06. Measured telemetry applies per release through F07. Multi-node, recording, CDN, regional scaling and optional protocols remain demand-led increments.

The architecture already has useful separation between durable domain service, API/signaling and packet forwarding. Preserve this and the two current public surfaces, participant correlation, supersession guard, per-source policy, breakout room key and lifecycle reconciliation. The gap is evidence and specified extensions around these components. Replacing the SFU or adopting a managed BaaS is not required by the source findings.
