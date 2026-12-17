# Future implementation blueprint and pending task registry

Every task below is **pending**. This research grants no implementation, provider spend, shared migration, infrastructure change or release authority. The owner can authorize a bounded phase using the [master prompt](IMPLEMENTATION_MASTER_PROMPT.md) after resolving the decisions in [owner review](../OWNER_REVIEW_AND_APPROVAL.md). Functions and Fully Programmable Backend remain independent paused initiatives.

## Dependency and release order

```mermaid
flowchart TD
  F01[Qualification baseline and scope] --> F02[Privacy and relay access]
  F01 --> F03[Interactive lifecycle and quality]
  F02 --> F04[Revisioned profiles and clients]
  F03 --> F04
  F04 --> F05[Meeting classroom and audio rooms]
  F04 --> F06[Calling and mobile integration]
  F05 -->|if meeting or audio release| G{Applicable release scope}
  F06 -->|if calling release| G
  G --> F07[Metering and dashboard qualification]
  F07 --> F08[Dedicated room-affine nodes]
  F05 --> F09[Consented recording workers]
  F09 --> F10[Passive broadcast distribution]
  F08 --> F11[Regional placement or cascading]
  F10 -. if passive distribution selected .-> F11
  F04 --> F12[Optional E2EE bots and gateways]
```

F01–F04 establish the foundation. F05 is the recommended first qualified application scope because existing moderation, queues and breakouts already support much of it. F06 is a separate increment with native calling requirements. F07 applies to each product release, including an F05-only release. F08–F12 are conditional investments; a failed foundation gate cannot be bypassed by adding more features. Recording and CDN work need their own budget approval.

## Work packages

| ID / status / specialist | Scope, preserved components and proposed changes | Prerequisites and security boundary | Required evidence and independent review |
|---|---|---|---|
| F01 / pending / Media QA + release lead | Freeze current routes, Go SFU, published SDK artifacts and dashboard. Reuse existing route/event and negative tests. Requalify the candidate in disposable local environments within the approved test boundary. | Owner approves code phase and exact safe fixture/probe authority. Historical October and December failures remain visible. | Identified candidate/source/artifact hashes, old/new API mapping, supported-client matrix and observed failures. Independent reviewer verifies provenance and test scope. |
| F02 / pending / security + backend + Realtime | Preserve project/API key/Auth and participant identity. Close confirmed private-read/event-recipient gaps, safe settings projection, expiring scoped TURN issuance and bounded connection credentials. | F01. Define disclosure per profile and a migration path for affected consumers. No new identity authority or owner fallback. | Session/nonmember and cross-project negatives for read/write/events/packets/replay. Synthetic settings/log inspection and relay expiry/abuse tests. Independent security review approves threat model and measured revocation. |
| F03 / pending / WebRTC + JS + Flutter | Preserve existing Pion room, SDP direction correction, two peer roles, supersession and stream IDs. Resolve concrete negotiate/rejoin/dispose failures; measure selective subscription/layer support before additions. | F01, safe native/browser harness permission, known expected codecs and candidate configuration. Work within existing network restrictions. | No-device join, mic/camera cycles, screen stop/restart, device loss, ICE restart, low-bandwidth and terminal handling. Review includes RTP/decoded-media evidence beyond control responses. |
| F04 / pending / Core + SDK + DX | Revisioned profiles, effective policy and capability discovery. Keep old defaults and v1 paths. Add only contract gaps justified by the inventories. | F02 + F03. Project ceiling and role enforcement at creation and ongoing delivery. | Per-profile grants, immutable defaults, concurrent edits, published SDK regression and corresponding skills accuracy. Independent API/SDK review across all five impact categories. |
| F05 / pending / application integration + dashboard | Meeting/classroom/audio examples and accurate dashboard. Reuse waiting, queue, voice, host and breakout controls. Add bounded grant expiry or succession only where needed. | F04. Teacher roster and classroom authority come from the trusted app backend. | Two-room isolation, queue/rank races, host timeout, breakout moves, attendance intervals and audio-room restrictions. Review real backend-to-dashboard mappings and gaps. |
| F06 / pending / calling backend + native mobile | Durable call/recipient/device outcomes, multi-device acceptance, incoming push and native call UI. Preserve room transport. | F04. App controls contacts, membership and recipient privacy. Paid notification services require separately authorized fixtures. | Simultaneous accepts, delayed/duplicate pushes, cancellation, busy/missed states, real supported OS background/lock/audio interruptions. Independent native/security review. |
| F07 / pending / observability + billing + QA | Separate intent, connection and first-media metrics. Reconcile participant/publisher minutes, relay/media bytes and job units. Bind existing and new dashboards to real producers. | F05 or F06 as applicable. Avoid personal labels and unauthorized history. | Meter conservation under crash/retry, missing/stale metrics, tenant noise, cost ceilings and declared reporting delay. Review measured accuracy and loading/error UI. |
| F08 / pending / infrastructure + Go distributed systems | Extract room-affine SFU nodes only when qualified single-node limits or failure isolation justify it. Preserve public contracts. Add placement, lease/epoch, node identity and drain. | F07, measured target workload, private service trust and separately approved infrastructure plan. | Join during drain, stale epoch, node loss, control-plane outage, N+1 recovery and room isolation. Independent failure-domain/load review. |
| F09 / pending / processing + Storage/privacy | Consent-bound recording jobs, track/composite format, manifests, lifecycle and retention. Preserve existing metadata until capability is qualified. | F05, approved retention/consent, licensed encoder build, storage and worker budget. | Playable output, consent changes, failed finalization, worker restart, quota and derivative deletion. Independent privacy/operations review. |
| F10 / pending / streaming + CDN | Optional passive distribution, entitled playback, delay-aware comments, stage promotion and demotion. | F09 processing primitives or separately approved packaging foundation. Required latency, audience and cost comparison. | Measured live delay, playback expiry, cache isolation, event alignment, promotion without double audio and worker/origin outage. Independent cost/interoperability review. |
| F11 / pending / regional systems | Regional placement and only if necessary SFU cascading, authenticated inter-node paths, residency and regional failover. | F08 and workload demand. F10 where passive-scale strategy is selected. Owner approves regions and cross-region transfer. | Latency and failover under inter-region partitions, capacity reservations, split ownership denial, transfer cost and residency. Independent distributed systems review. |
| F12 / pending / specialist per optional capability | Separate projects for E2EE, transcription/translation, bots, ingress/export, SIP/PSTN. Reuse common admission, worker and metering contracts. | F04 plus required processing/node foundations. Each option has a business case, consent and spend gate. | Capability-specific secure media interoperability and failure tests. Independent cryptographic review for E2EE and fraud/cost review for telephony. |

## Migration and rollback by phase

| Phase | Proposed migration and mixed-version rule | Rollback and evidence |
|---|---|---|
| F01 | Capture immutable baseline and endpoint semantics; no schema change required merely to qualify. | Stop fixture execution, preserve failures and restore only authorized disposable resources. Record source unchanged. |
| F02 | Add safe projections/scoped credentials, explicit event admission and tighter private reads. Inventory every affected old method/role. Explain security changes to apps before rollout. | Disable new private profiles if necessary. Retain fixed privacy guards; a rollback cannot deliberately reopen disclosed metadata or static relay secrets. Review old-client behavior and fail closed on unsupported scope. |
| F03 | Add targeted transport fixes with current SDP/message compatibility. Feature flag any new negotiation/selection path. | Revert the bounded candidate before promotion; retain working room identities and baseline codec path. Show no stale connection after opt-out. |
| F04–F06 | Expand schema for profile snapshot, call attempt, recipient/device decisions and revisions. Backfill only approved defaults. Old clients remain on supported interactive semantics; native adapters expose explicit capability limits. | Stop new feature creation and drain new calls. Preserve durable histories. Dual-reader compatibility required before binary rollback. Defer destructive contract/schema removal until the compatibility window closes. |
| F07 | Add unit/version labels, interval deduplication and reconciliation. Keep raw operational counters distinct from billable final usage. | Disable charging from unqualified meter, retain audit/reconciliation, annotate affected intervals. Reporting may degrade visibly. |
| F08 | Placement fields and ownership lease added before node extraction. Complete room on its old node; assign new rooms to new nodes. | Stop admissions on new nodes, drain or terminate visibly, return new room placement to qualified topology. Never route the same live room to two authorities. |
| F09–F10 | Add versioned jobs/manifests; new artifacts private by default. Older clients see capability unavailable until qualified. | Stop new jobs, cancel authorized ingest, reconcile partial files and deletion. Do not promise uninterrupted recordings. Disable playback grants and purge scoped caches where required. |
| F11–F12 | Region/key/protocol change has its own reviewed expand-contract and data-flow plan. | Route new rooms to qualified regions, preserve cryptographic no-downgrade policy, retire providers only after drain/reconciliation and owner approval. |

No migration is executed by this mission. Verify restore plans on synthetic data before any approved shared migration. Retention and erasure obligations apply to backup copies on their documented expiry schedule.

## Promotion contract

For each authorized increment follow Development → same-candidate Staging → Owner Release Approval → separately authorized Production → smoke/monitoring. Record backend, JS SDK, Flutter SDK, JS skill and Flutter skill impacts independently. A local artifact, mocked provider or source test never substitutes for native media, external provider or actual Staging evidence. Obtain separate release authority. Published contract changes require migration guidance, exact package checksums, compatibility tests and corresponding skills synchronization. A skill-only correction increments skill revision without an SDK release.

The implementation lead owns the registry; the independent reviewer owns its evidence verdict. A task moves through pending → in-progress → approval → passed → done only when its mandatory implementation acceptance is satisfied. Keep deployment state separate. Optional nodes, CDN, AI and telephony do not block a narrowly qualified core release.
