# Proposed architecture decisions

All decisions are **recommended, awaiting owner architecture approval**. Research review validates reasoning and traceability. Implementation and operational acceptance remain pending. This consolidated ADR register avoids repeating the same current-state audit in separate files.

## ADR-001 — Shared engine and revisioned profiles

| Field | Decision record |
|---|---|
| Context and problem | Existing [session and voice-room service](../../../../backend/internal/modules/media/service/voice.go) already shares a session model. Calls, classes and webinars need different admission and lifecycle rules. |
| Requirements | Preserve stable session/participant identities and SDK methods, centralize moderation, allow separate application business rules. |
| Alternatives | Separate backend per app duplicates tenant and cleanup paths. One universal room with client switches leaves policy ambiguous. Configurable shared profiles give explicit defaults and server enforcement. |
| Recommendation and evidence | Preserve Go/Pion, the shared register/service/repository boundary and voice-room specialization. Add immutable profile revisions and persist the effective session policy. See [current audit](../current/CURRENT_STATE.md). |
| Benefits / disadvantages | Common fixes and one permission model. Profile interactions require a tested compatibility matrix and careful defaults. |
| Security | Roster, role and entitlement remain server decisions. A preset grants no authority beyond project ceilings. |
| Performance / cost | Share code and deployment initially. Profile count itself does not increase media CPU. Subscription count determines resource demand. |
| Migration / backward compatibility | Existing sessions retain old effective policy. New optional fields require capability discovery. Existing SDK methods keep their semantics. |
| Open questions | Which initial profile and limit tiers are approved? Proposed first release is small interactive meeting/classroom plus audio rooms. |
| Acceptance evidence | Cross-profile policy tests, old SDK fixtures, no live default changes and SDK/dashboard policy agreement. |

## ADR-002 — Interactive WebRTC with optional passive broadcast

| Field | Decision record |
|---|---|
| Context and problem | Current SFU forwards tracks to subscribers. Large passive audiences multiply server egress and per-client connections. |
| Requirements | Interactive stage, economical view-only scale, honest latency and entitlement transitions. |
| Alternatives | P2P saves server traffic for simple calls but adds another transport behavior and group topology. MCU reduces client decoders but adds encode cost. WebRTC for all retains low latency at rising fan-out. CDN delivery trades latency for passive scale. |
| Recommendation and evidence | Keep WebRTC/SFU for interactive participants. Propose a worker/origin/CDN path when measured audience size, cost or device decoder limits justify it. No universal viewer cutoff. See [capacity](../research/CAPACITY_AND_OPERATIONS.md) and [transport](../research/TRANSPORT_AND_PROCESSING.md). |
| Benefits / disadvantages | Reuse current interactive engine and avoid thousands of unnecessary peer connections. CDN stage switching, delay alignment and extra jobs add complexity. |
| Security | Both paths require current entitlement. Public CDN cache behavior must not bypass private event access. |
| Performance / cost | Compare actual egress, viewer minutes, recording/transcode cost and latency against the same workload. |
| Migration / backward compatibility | Feature flag playback separately. Legacy clients remain WebRTC within qualified limits. Do not silently fall back viewers into interactive seats. |
| Open questions | Acceptable viewer delay, maximum stage size, geographic audience and CDN budget. |
| Acceptance evidence | Measured same-event latency/egress, entitled playback, stage promotion without echo and revocation on both paths. |

## ADR-003 — Room affinity before multi-node distribution

| Field | Decision record |
|---|---|
| Context and problem | Current room state and packet forwarding are process-local. Adding API replicas alone cannot distribute one room. |
| Requirements | Deterministic placement, tenant isolation, bounded failure recovery and gradual infrastructure spending. |
| Alternatives | Current single instance is operationally simple. Sticky routing without durable ownership cannot fence old owners. Room-affine nodes plus leases permit horizontal room scaling. Cascading one room adds multi-hop traffic and coordination. |
| Recommendation and evidence | Keep a room on one node initially. Extract only after a load or failure-domain trigger. Proposed placement uses authenticated node registration, capacity reservation, room epoch, lease and draining. Cascading follows a measured single-room bottleneck. [Existing engine](../../../../backend/internal/modules/media/engine/room.go). |
| Benefits / disadvantages | Efficient local fan-out and modest control complexity. A failed node drops its active media and clients must renegotiate. |
| Security | Epoch fences old owners. Private service identity, grant audience and bounded stale-policy leases apply. |
| Performance / cost | Horizontal rooms distribute CPU/network. N+1 capacity must cover loss of the largest node. Cascading pays inter-node and possible cross-region transfer. |
| Migration / backward compatibility | Preserve room/session IDs and public signal semantics through placement-aware admission. Drain before upgrade. Old sessions finish on old nodes. |
| Open questions | Target recovery time, room size distribution, measured node capacity and data residency. |
| Acceptance evidence | No split ownership, join during drain, lease expiry, largest-node loss, revoked grant on reconnect and observed recovery time. |

## ADR-004 — Extend current authorization across all delivery paths

| Field | Decision record |
|---|---|
| Context and problem | Project access, participant proof and host policy already exist. Project-scoped reads, relay configuration and generic Realtime subscription need explicit private-room disclosure review. |
| Requirements | Protect session metadata and packets, prevent role escalation, revoke ongoing access, avoid a parallel identity system. |
| Alternatives | Trust client claims or a distributed public key as secret is insufficient. A separate Media identity store duplicates Auth. Extend current Auth/project/participant checks with resource policy and scoped transient grants. |
| Recommendation and evidence | Reuse existing identity and authorization. Restrict private reads/event recipients, redact configuration, issue expiring restricted relay credentials and connection grants. See [security evidence](../INTEGRATIONS_AND_SECURITY.md). |
| Benefits / disadvantages | One identity authority with auditable scope. Revocation across cached, streaming and worker paths needs more coordination. |
| Security | Apply project, session, participant, role, track and operation checks. Keep privileged server credentials away from browser/mobile. Bound credential replay and query-log exposure. |
| Performance / cost | Admission and cache invalidation add control traffic. Rate/relay caps reduce abuse cost. Per-packet SQL is excluded. |
| Migration / backward compatibility | Tightening unauthorized reads may affect clients. Publish the affected endpoint/role matrix, SDK migration examples and explicit deprecation/security notice. Security defects cannot be preserved as promised functionality. |
| Open questions | Default private-session visibility, guest policy, token lifetime and revocation deadline. |
| Acceptance evidence | Authorized and denied synthetic cross-project/cross-room cases, removed-member event denial, secret-free settings and redacted logs, stream revocation timing. |

## ADR-005 — Encryption profiles and consented processing

| Field | Decision record |
|---|---|
| Context and problem | Current SFU terminates WebRTC encryption. Recording and AI require access to content, while some apps need intermediary confidentiality. |
| Requirements | Accurate privacy claims, explicit participant consent and compatible browser/native clients. |
| Alternatives | Transport encryption supports trusted server processing. Endpoint E2EE adds key lifecycle and restricts processing. Claiming E2EE from TLS/SRTP alone would misstate trust. |
| Recommendation and evidence | Default claim is encrypted transport. A separate optional E2EE profile requires endpoint identity, membership rekey, downgrade protection and compatible encoded transforms. SFrame alone is incomplete key management. [WebRTC security](https://www.rfc-editor.org/rfc/rfc8827) · [SFrame](https://www.rfc-editor.org/rfc/rfc9605) · [cipher-suite update RFC10079](https://www.rfc-editor.org/rfc/rfc10079). |
| Benefits / disadvantages | Explicit choices let tenants evaluate content processors. E2EE limits server transcription/recording unless a disclosed trusted endpoint receives keys. |
| Security | Processor visibility, regional policy, retention and consent revisions are part of admission. Audit key access without recording keys. |
| Performance / cost | Endpoint encryption and key coordination need measurement. Processing adds compute/storage/transfer costs. |
| Migration / backward compatibility | Never silently downgrade an encrypted profile. Unsupported SDK/platform fails with an actionable capability error. |
| Open questions | First-release privacy tier, consent policy and supported encrypted clients. |
| Acceptance evidence | Compatible-client encryption tests, intermediary content inaccessibility, membership rekey, no downgrade and consent withdrawal. Legal policy needs owner counsel approval. |

## ADR-006 — Separate processing jobs from packet forwarding

| Field | Decision record |
|---|---|
| Context and problem | Recording metadata and related flags exist in schemas, while a complete recording pipeline is unverified. Forwarding must remain responsive under encode load. |
| Requirements | Honest job states, bounded CPU/spend, partial failure handling and independently authorized artifacts. |
| Alternatives | Encode in the API/SFU risks shared stalls. Functions per packet couples media to invocation latency. Dedicated workers subscribe under scoped identity and publish durable artifacts. |
| Recommendation and evidence | Optional worker plane for recording, packaging, ingress conversion and AI media feeds. Keep FFmpeg/decoder workloads isolated with queues, leases, time limits and permitted outputs. [Transport/processing](../research/TRANSPORT_AND_PROCESSING.md). |
| Benefits / disadvantages | Failure isolation and separate scaling. Requires worker scheduling, metering, storage reconciliation and deletion. |
| Security | Consent and artifact authorization are independent of room membership. Constrain media inputs, network destinations and worker credentials. |
| Performance / cost | Encoding capacity and storage have separate models. Queue admission reserves spend; partial artifacts remain restricted. |
| Migration / backward compatibility | Existing flags remain metadata until capability qualification. Add jobs and capability responses without pretending old clients can record. |
| Open questions | Track vs composite recording, retention, layouts and supported encoder provenance/license build. |
| Acceptance evidence | Consent gate, worker crash/retry, orphan reconciliation, quota, playable artifact and full derivative deletion. |

## ADR-007 — Versioned contracts and platform-specific client lifecycle

| Field | Decision record |
|---|---|
| Context and problem | Published JS/Flutter Media surfaces align on 105 REST operations, yet native device and background behavior differ. A current source delta is distinct from the published artifacts. |
| Requirements | Preserve contracts, reliable cleanup and accurately discoverable SDK capabilities for human and AI developers. |
| Alternatives | Uniform wrappers that hide OS requirements risk false capability claims. Independent APIs drift. A common domain contract with explicit platform adapters preserves intent. |
| Recommendation and evidence | Stable IDs and errors, explicit intent/connection/first-media states, one recovery controller, terminal supersession, platform capability discovery and exact-version skill links. [SDK audit](../sdk/SDK_AUDIT.md). |
| Benefits / disadvantages | Consistent app flows and fewer invented APIs. Device capture, screen broadcast extensions and native calling need separate integration evidence. |
| Security | Refresh admission before reconnect; no replay of stale moderator permissions. App credentials remain public where embedded. |
| Performance / cost | Bounded retries prevent reconnect storms. Audio-only and selective subscriptions may reduce load after qualification. |
| Migration / backward compatibility | Additive changes first; independently assess backend, JS, Flutter and both skills. Publish only the justified package changes. |
| Open questions | Supported OS/browser versions and whether a particular gap requires a major or minor contract change. |
| Acceptance evidence | Old/new artifact matrix, denied permissions, no-device join, network switch, supersession, disposal and fresh-agent discovery. |

## ADR-008 — Durable intent, transient execution and observable recovery

| Field | Decision record |
|---|---|
| Context and problem | Session/participant/history records are durable while peer connections and RTP streams are ephemeral. Restart recovery cannot restore a live socket from a database backup. |
| Requirements | Truthful recovery, bounded stale state, concurrent decisions and usage reconciliation. |
| Alternatives | Persisting all transport state adds cost without restoring media. In-memory call decisions lose user history. Durable intent plus leased execution separates recovery responsibilities. |
| Recommendation and evidence | Preserve PostgreSQL domain records, append durable call/job intent, use transactional outbox for new guaranteed side effects and resource revisions for new events. Keep SDP/ICE transient. Existing events remain their current best-effort contract until upgraded. [Proposed contracts](../PROPOSED_CONTRACTS.md). |
| Benefits / disadvantages | Auditable decisions, replay and deduplication. Outbox retention, idempotency and reconciliation require operational ownership. |
| Security | Replay filters use current rights. A restored old grant must not authorize a new execution epoch. |
| Performance / cost | Batch durable event delivery, retain bounded history and avoid high-cardinality/raw media logs. Measure storage growth. |
| Migration / backward compatibility | Add tables/fields through expand-contract migrations after approval. Old events retain schema; new envelopes are explicitly versioned. |
| Open questions | Event replay retention, authoritative usage interval and recovery objectives. |
| Acceptance evidence | Duplicate/out-of-order delivery, rollback during mixed versions, restore without grant resurrection and reconciled accounting under crash. |
