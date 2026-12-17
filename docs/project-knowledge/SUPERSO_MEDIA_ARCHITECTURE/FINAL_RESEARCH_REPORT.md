# Superso Media research report — 13 December 2026

Superso already has a reusable Media core built on Go, PostgreSQL, Fiber/WebSocket signaling and a single-node Pion3.2.40 SFU. Voice rooms reuse sessions, breakouts map to separate forwarding rooms, and server-side moderation controls packet forwarding. Preserve that structure, shared Auth/project identity, participant proofs, room/track correlation, SDP direction handling, supersession and cleanup logic. The research recommends evolutionary qualification and explicit profiles.

## What the source and artifacts establish

The current inventory contains **216 registered HTTP method/path pairs**, represented by111 logical operations. Of these,105 REST operations are shared across the SDK and project-owner mounts, five are dashboard-only and one is the SDK signaling upgrade. Both retained published **SDK 0.7.0** artifacts expose the same105 REST pairs and77 room-event names. The callable catalogs include331 JS and301 Flutter Media-classified entries, including models and helpers. These counts have distinct denominators. [HTTP inventory](current/HTTP_INVENTORY.md) · [signal/events](current/SIGNALING_AND_EVENTS.md) · [SDK matrix](sdk/DUAL_SDK_PARITY.md)

Implemented source includes sessions, participants, publisher/subscriber transports, voice rooms, waiting and speaker queues, breakouts, stage/media permission decisions, mute/camera/screen restrictions, pin/spotlight, attendance, telemetry, settings, usage and audit. The existing dashboard has fourteen tabs plus session/voice detail workflows. Pin/spotlight and device telemetry do not prove adaptive forwarding or remote device control. Current usage records do not establish outbound billing or full QoE. [Source audit](current/CURRENT_STATE.md) · [dashboard](current/DASHBOARD.md) · [capability/gap matrix](CAPABILITY_AND_GAP_MATRIX.md)

Published artifacts establish API surface. Historical tests establish their recorded fixture/candidate outcomes. Physical screen-share failures and subsequent engineering fixes retain their original evidence, and the later strict native qualification remains open. This research ran no application, provider, security traffic, browser/native, database or load acceptance. Current Production Media behavior was not inspected.

## Confirmed design and evidence gaps

Project authentication exists. Private room membership and disclosure require additional policy across reads and event recipients. The generic Realtime Media namespace restriction concerns client publication; it must not be mistaken for private subscriber authorization. Current settings serialization can expose configured relay fields. Design safe public settings and expiring restricted TURN access before making private calling claims. These findings come from static source, without credential retrieval or a runtime exploit attempt. [Security boundaries](INTEGRATIONS_AND_SECURITY.md)

The inspected Media source does not provide a dedicated ringing/recipient/device acceptance controller, a qualified recorder/job pipeline, passive HLS/CDN delivery, a selective adaptive subscription scheduler, distributed placement/leases/cascading or endpoint E2EE key management. Legacy fields or removed invitation tables do not supply those features. Native calling, capture, renderers and OS background behavior also require application adapters and real supported-platform evidence. [SDK responsibility matrix](sdk/SDK_AUDIT.md)

## Recommended architecture

Use one shared engine with versioned effective policy profiles. Keep a room on one qualified SFU initially. Add private call intent and multi-device arbitration around the existing transport when calling is selected. Keep interactive hosts/speakers on WebRTC. An optional worker/origin/CDN path can serve passive viewers when measured latency and cost justify it. Recording, packaging and AI processors receive explicit scoped media access and independent budgets. [Target](TARGET_ARCHITECTURE.md) · [eight proposed ADRs](decisions/ARCHITECTURE_DECISIONS.md)

Private voice/video, group calls, professional meetings, live stages, audio social rooms, education and webinars share session, participant, track, grant and lifecycle machinery. Apps own conversation/class membership, schedules, commerce and enrollment. Profiles encode media defaults while trusted server policy still decides authority. Auth, Database, Realtime, Storage, Notifications, payment, AI and management retain their existing ownership. Functions remains an optional future orchestration integration whose initiative is paused. [Applications and target dashboard](APPLICATION_PROFILES_AND_DASHBOARD.md) · [eleven integration boundaries](INTEGRATIONS_AND_SECURITY.md)

This retains working controls and avoids duplicating transport per app. The trade-offs are increased policy/revocation coordination, native-specific client work and, if selected, processing/CDN latency and cost. E2EE needs a separately reviewed cryptographic design and restricts server-side processing. A managed vendor replacement has no demonstrated need from this audit. [Industry and license comparison](research/INDUSTRY_COMPARISON.md)

## Infrastructure and economics

The existing shared server is only a pilot candidate after safe qualification. Move SFU/TURN to dedicated resources when measured scheduling, egress, packet rate or failure isolation require it. Then use authenticated room-affine nodes, leases/epochs, capacity reservations and draining. Regional cascading follows a measured hot-room or geographic requirement. Database backups recover durable intent and artifacts; they cannot restore a live DTLS/decoder state.

The model includes32 scenarios for10/100/1,000/10,000 concurrent users across eight workloads and eight extra current full-fanout alternatives. At the illustrative1.55 Mbps AV and15% overhead assumption,100 paired AV users generate178.25 Mbps SFU egress. A100-person/eight-publisher full-fanout room generates1,411.74 Mbps. A proposed four-source audience selector lowers the latter to755.78 Mbps, subject to future implementation/quality trade-offs. CPU/RAM coefficients, actual supported capacity and provider quotes remain unmeasured. [Models, relay/recording, costs and operating stages](research/CAPACITY_AND_OPERATIONS.md)

## Delivery plan and owner choices

F01–F04 qualify baseline behavior, private disclosure/relay boundaries, interactive reliability and policy/SDK contracts. F05 reuses meeting/classroom/audio capabilities; F06 separately adds calling/native work. F07 metering applies to each applicable release. F08–F12 cover demand-led nodes, recording, CDN, regional scale and optional encryption/AI/gateways. All twelve implementation tasks remain pending. [Task registry, dependencies, migration and rollback](implementation/IMPLEMENTATION_BLUEPRINT.md) · [future implementation prompt](implementation/IMPLEMENTATION_MASTER_PROMPT.md)

Owner decisions remain first-release profile, supported platform/network matrix, privacy/guest/retention policy, recovery and QoE targets, admission limits, infrastructure/processing budget, passive viewer delay and separately scoped implementation/release authority. Real current Production traversal/capacity, native/browser/relay acceptance, provider quotes and optional processing qualify later under their own approvals. [Owner checklist](OWNER_REVIEW_AND_APPROVAL.md)

## Research completion and preservation

The folder is `docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/`. The [index](RESEARCH_INDEX.md) lists every document and dependency. The [traceability table](verification/REQUIREMENTS_TRACEABILITY.md) covers all29 mission sections and18 final criteria. The [review](verification/INDEPENDENT_REVIEW.md) records independently recomputed inventories/models, source/primary-reference checks and corrected findings. The [validation receipt](verification/DOCUMENTATION_VALIDATION.md) records actual checker counts and preservation results. Use the [ledger](RESEARCH_STATUS.md) for authoritative research status and lifecycle history.

Original four Markdown prefixes and all specialist files were retained. The non-research content receipt matches the interrupted checkpoint across 2,584 nonignored regular files, and HEAD remains unchanged. All mission writes are Markdown within this folder. No product/SDK/configuration/schema edits, parallel-initiative continuation, sibling worktree access, deployments, publishing, commits or pushes were performed. The final receipt describes the exact scope of that verification.
