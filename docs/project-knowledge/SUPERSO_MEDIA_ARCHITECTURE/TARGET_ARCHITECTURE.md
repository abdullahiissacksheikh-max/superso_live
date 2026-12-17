# One session authority, two delivery paths

**Decision requested.** Retain the Go/Pion forwarder and existing project-scoped session contract. Introduce versioned policy presets and qualify the interactive path first. Add separate distribution only for passive audiences whose latency budget permits it. Selecting a profile sets creation-time defaults. Authorization still evaluates the effective policy for each participant, operation and track.

```mermaid
flowchart LR
  App[Browser or mobile] -->|HTTPS control| Core[Superso API and Auth]
  Core -->|session, grants, audit| DB[(PostgreSQL)]
  Core -->|session event| Bus[Realtime and dashboard feed]
  App -->|SDP and ICE over WSS| Signal[Signaling admission]
  Signal -->|authorized room and role| SFU[Pion room]
  App <-->|DTLS-SRTP direct or TURN| SFU
  SFU -. scoped subscription .-> Worker[Optional processing worker]
  Worker -. segments .-> CDN[Origin and CDN]
  CDN -. playback .-> Viewer[Passive viewer]
  Core -. expiring invitation .-> Push[Notifications]
```

Solid paths represent the existing design direction. TURN traversal in the field still needs evidence. Dotted paths are proposed. Apps own invitation UX, contact lists, class rosters and commerce. A viewer can watch the proposed broadcast without consuming a publisher slot. Moving to the stage requires a fresh authorized interactive join.

## Where state lives

| Object | Authority and key | Consistency and recovery |
|---|---|---|
| Defaults and profile | Core. Proposed profile ID and immutable revision snapshot on session | Changing tomorrow’s classroom default must not open a live classroom’s microphone. Validate effective limits against the project ceiling. |
| Session and breakout | Existing durable session and breakout. Execution room belongs to one SFU instance and breakout | Preserve existing IDs. Proposed placement adds node, epoch and lease. A unique current epoch fences old owners. |
| Membership | Auth subject or scoped guest proof maps to session participant. Moderator assignment is a session decision | A new device is a new connection attempt. Existing same-role replacement semantics continue. Revocation and ended state precede reconnection. |
| Track and subscription | SFU owns negotiated track, source, SSRC and receivers. DB records lifecycle | Reconcile actual first/last RTP and receiver state. Future selection must obey room and policy on every attachment. |
| Permissions | Core derives effective rights from scope, membership, role, admission, stage and restrictions. SFU enforces forwarding | User intent cannot override moderator denial. Tightening a grant must stop existing delivery and survive reconnect. |
| Call attempt | Proposed durable call attempt and recipient decisions. Device rings are expiring delivery records | Atomic first acceptance per recipient. Dismiss other devices. Record each recipient outcome separately from the room. |
| Recording / broadcast | Proposed job scoped to project, session and consent revision | One lease per job. Durable transitions, idempotent manifests, retry budget and visible partial failure. |
| SDP, jitter, presence and devices | Ephemeral signaling/peer state with sampled diagnostic aggregates | Recreate negotiation after loss. Exclude raw SDP, host candidates, IPs and personal device labels from default logs. |
| Usage and quotas | Project meter keyed by window, unit and reconciliation state | Reserve before allocation and reconcile on release/timeout. Separate participant-minutes, relay bytes, SFU egress, recording and CDN bytes. |

See [session states](../../../backend/internal/modules/media/model/live_session.go), [participant proofs](../../../backend/internal/modules/media/service/token.go), [signal admission](../../../backend/internal/modules/media/api/signaling.go) and [SFU messages](../../../backend/internal/modules/media/engine/signaling.go).

## Plane boundaries

Core can initially host the SFU in-process. Establish an internal boundary for admission, epoch, grants, track events and usage before extracting a service. Authenticate future nodes by service identity over private links. Only Core can place a room. Signaling checks actor, project, participant, role, session state, room and capacity before upgrade. Cap outstanding negotiations and forget ephemeral state on close. The SFU handles RTP/RTCP locally. Database round trips per packet would couple latency to database load. Use bounded policy refresh and explicit invalidation.

A processing worker is an optional authorized subscriber with independent budgets, retry limits and scoped Storage write rights. Worker failure marks its job degraded while interactive media continues. Push or commerce failure cannot terminate existing calls. If the session authority cannot confirm a new join or privileged change, defer it. Define and measure the maximum stale-policy interval before distributing enforcement across nodes.

## Product profiles

| Profile | Join and publication policy | Lifecycle, UX and evidence needed |
|---|---|---|
| Private voice/video | Named recipients. Audio by user action, camera optional. One accepting device per recipient. | Ring, busy, decline, timeout, cancel and missed outcomes. Verify two devices, late push, denied camera and locked phone. |
| Group call | Application conversation membership. Bound invites per project and sender. | One recipient declining leaves others ringing. Concurrent acceptance and leave must preserve other participants. |
| Professional meeting | Scheduled or instant, host/co-host, lobby, screen and scoped breakouts | Distinguish local pin, shared spotlight and actual subscriptions. Verify breakout isolation, attendance intervals, host timeout, revocation and end. |
| Interactive live | WebRTC for hosts and approved guests. Viewers may use delayed CDN playback. | Queue and promote. Mute delayed playback before stage join. Return to live edge on demotion. Timestamp comments and reactions. Verify no echo or double metering. |
| Audio social | Disable camera/screen. Host/moderator manages requests, queue and temporary speaking grants. | Expire grants during disconnect. Verify succession, turn expiry and revocation while offline. |
| Education | Verify teacher assignment and enrollment in the app backend. Students initially listen. | Teacher screen, controlled stage, breakout attendance intervals. Distinguish absence from network loss. School recording policy and retention review required. |
| Webinar/event | Timed event, presenters, moderated questions. Check entitlement for either transport. | Panel on WebRTC, audience on playback. Authorize replay independently. Verify presenter loss, playback token expiry and replay deletion. |

## Growth options

| Option | Dependency and cost | Security and adoption gate |
|---|---|---|
| Bot or AI voice participant | Scoped headless client, model cost and conversational latency | Visible bot identity, consent, bounded tools and spend. Require subscriber isolation first. |
| Caption, transcription, translation | Audio subscriber, language evaluation, compute per audio minute | Name processors. Define deletion and shutoff. Measure language accuracy and latency on consented fixtures. |
| RTMP/SRT ingress | Protocol gateway, timestamp correction, sometimes transcoding | Ephemeral source credential, bounded source count. Require an actual encoder use case. |
| Recording, thumbnails, export | Storage, isolated encoders, layout and queue budgets | Consent and retention on derived assets. Test worker crash and partial manifests. |
| LL-HLS origin/CDN | Packaging, origin and cache. Variant count drives transcode cost | Separate playback entitlement, URL expiry and cache purge. Product accepts delayed interaction. |
| SIP/PSTN | SIP gateway, carrier, codec conversion and per-minute fees | Fraud caps, regional number policy and privacy review. Require a separate business case. |

An SFU consumes bandwidth in proportion to authorized subscriptions. Separate backends for classrooms and meetings would multiply tenant, moderation and cleanup paths. An unparameterized room would push important distinctions into clients. Profiles retain one authority while permitting a second transport. The owner can approve the core without buying a CDN or recording capacity.

SFrame research must also account for the November 2026 cipher-suite registry update. The update adds algorithm identifiers and does not supply application key distribution. [RFC 10079](https://www.rfc-editor.org/rfc/rfc10079)
