# Superso Media owner architecture briefing

13 December 2026. This briefing synthesizes the completed 31-document research corpus. It adds a concrete first-release recommendation for owner consideration. **Architecture approval and F01–F12 remain pending.** Its recommendations grant no implementation, environment, provider, infrastructure or release authority.

The existing platform already has a useful shared Media engine. Retain Go/Pion, existing Auth/project identity, durable sessions/participants, role-based moderation, breakout isolation and the published SDK control/signaling contracts. Prioritize private-room disclosure, relay credentials, reliable client lifecycle and measured operating limits before adding product categories or infrastructure.

A source implementation, a published SDK method, a successful localhost test and a usable call on a physical device establish different facts. Current Production media traversal/capacity and full supported browser/native interoperability remain unqualified in this research. The complete [current-state audit](current/CURRENT_STATE.md), [capability matrix](CAPABILITY_AND_GAP_MATRIX.md), [SDK audit](sdk/SDK_AUDIT.md) and [independent review](verification/INDEPENDENT_REVIEW.md) retain those distinctions.

## Recommended decision and first release

Recommend a **controlled interactive Media pilot**, comprising F01–F04, a bounded F05 and the applicable F07. Its deliverable is a qualified shared engine for small moderated meetings, teacher-led classrooms and audio rooms. A new multi-device calling product is F06. Recording, passive distribution, separate node placement and regional cascades enter later when justified.

| Release boundary proposed for approval | Concrete recommendation |
|---|---|
| Topology | One current-style Core/Pion instance and room-local forwarding, using only a separately approved and qualified network/relay path. Reuse existing service and database boundaries. |
| Admission planning ceiling | Test at most two simultaneously active parent sessions, ten total participants per session and four publishing participants per session, with a total pilot ceiling of twenty participants. These are unmeasured proposed limits to test, never a claim that the existing server supports them. |
| Breakouts and alternate rooms | Propose at most one active breakout per parent, giving at most four SFU execution room keys across the two parent sessions. Breakout participants and publishing grants count toward the same parent and node budgets. A voice room counts as a session. Preserve existing breakout contracts and deny new allocations when the qualified total room/peer budget is exhausted. |
| Media | Single-layer audio/video using negotiated qualified baseline codecs. At most one approved screen source per parent session. Its extra bitrate and client decode cost must be included in qualification. App capture/renderers remain explicit dependencies. |
| Profiles | Moderated meeting, classroom and audio-room defaults with a stored effective revision. Keep existing host timeout and explicit host-transfer behavior. Automatic succession and timed speaking grants can remain deferred unless a selected profile requires them. |
| Participants and authority | Begin with authenticated identities and owner-provisioned trusted hosts. Classroom enrollment must be enforced by existing trusted application/server logic or owner-controlled admission. Public project keys and user metadata cannot assign teacher/host rights. General guest/private-call flows require their own accepted policy. |
| UX | Waiting vs admitted vs media-connected states, both devices off, explicit camera/mic consent, screen stop/restart, terminal leave, bounded retry and truthful failure/stale state. Reuse existing dashboard controls. |
| Metering | Real producer-backed health, admission quotas and reconciled operational usage. No new paid media charging from the present ingress-byte counter. Billing-grade evidence is required before any later media billing promise. |
| Platform promise | Gate each advertised JS browser and Flutter native/web combination independently. Choose the exact initial platform/version matrix during F01. Missing native evidence leaves native release acceptance pending, even if a browser-only scope qualifies. |
| Expansion boundary | Ringing/background incoming calls, recorder/replay, CDN, adaptive track/layer selection, multi-node placement, E2EE, AI media and gateways remain outside this pilot recommendation. Existing working low-level functions remain preserved. |

The two-session/ten-person/four-publisher envelope is a new owner-reviewable planning choice, narrower than the broad research scenarios. Server-side accounting must enforce it atomically across concurrent starts, joins and publication, including overlapping projects sharing the node. The current audit flags per-session locking before a project live-count check. A dashboard limit or successful single-room test cannot establish a hard node/project ceiling. If this accounting or the measured safety envelope fails, reduce or withhold admission. Do not assume an optional infrastructure expansion is approved.

At the research model's illustrative combined AV payload of 1.55 Mbps and 15% transport overhead, current full fan-out with four publishers and ten receive-capable participants gives `1.15 × 1.55 × 4 × 9 = 64.17 Mbps` egress per room. Two rooms project 128.34 Mbps SFU egress and 14.26 Mbps ingress before screens, bursts and retransmits beyond the assumed factor. Keeping 30% directional headroom would require roughly 183.34 Mbps of usable directional network capacity for that egress alone. At 120 occupied hours the same graph projects 6,930.36 GB SFU outbound transfer. Those figures are arithmetic under the stated hypothetical activity, not a server or monthly-demand forecast.

If each room also has one screen stream at measured payload bitrate q Mbps, add `2 × 1.15 × q × 9` Mbps SFU egress before headroom. With separate SFU and relay nodes and all that baseline traffic relayed, the relay adds approximately `14.26 + 128.34 = 142.60 Mbps` in each direction, before screens/headroom. Co-location changes shared NIC/internal-leg billing and contention. Qualify actual topology and provider rules rather than summing a fictional port specification. CPU, memory, packet rate, shared Core/DB latency and device decoder limits must also pass. [Model and current fan-out alternatives](research/CAPACITY_AND_OPERATIONS.md)

The historical server inventory of eight vCPU and about 23 GiB supplies context only. No current spare CPU, NIC guarantee, UDP reachability or TURN availability is established here. Start Development/disposable qualification under future authorization, then same-candidate Staging. A Production pilot requires separate owner release and environment authority. If its relay/network prerequisites are unavailable, finish permitted local work and retain the release gate. No purchase or infrastructure change is implied.

## What the eight ADRs ask you to decide

All eight decisions remain recommendations. The [canonical ADR register](decisions/ARCHITECTURE_DECISIONS.md) holds their source evidence and full decision records.

### ADR-001 — Shared engine and revisioned profiles

| Owner question | Briefing |
|---|---|
| Alternatives | Separate engines for calling/classrooms/live events; one universal room with client-side switches; or one engine with versioned server policy profiles. |
| Recommendation | Keep the existing shared engine and add a revisioned effective policy per new session. Application-specific rosters, schedules, contacts and commerce remain application decisions. |
| Benefits | Reuse existing sessions, queues, moderation, voice rooms and breakouts. One transport/lifecycle fix benefits multiple products. A frozen profile revision makes the active policy explainable. |
| Disadvantages | Policy combinations and overrides need testing. A change to shared logic can affect several profiles, so the regression matrix grows. |
| Dependencies | F01 baseline, F02 authorization and F03 lifecycle before F04 profiles. F05 integrates the selected products. |
| Security implications | Profile names confer no authority. Server-derived membership/rank and project ceilings constrain overrides. A default update must not unexpectedly enable capture in an existing classroom. |
| Acceptance / migration | Prove cross-profile denial, immutable session defaults, concurrent configuration handling, old SDK compatibility and dashboard/API agreement. Preserve existing session IDs and legacy defaults. |

### ADR-002 — WebRTC interaction with optional passive broadcast

| Owner question | Briefing |
|---|---|
| Alternatives | P2P for pairs, MCU/composite delivery, WebRTC SFU for every viewer, or WebRTC stage plus optional worker/origin/CDN playback. |
| Recommendation | Use the current SFU for pilot participants. Add passive delivery through F10 only after measured audience size, decoder limits, latency and costs justify it. |
| Benefits | Preserves low-latency interaction. Later passive audiences can avoid a separate interactive peer per viewer and reduce SFU fan-out. |
| Disadvantages | CDN delivery introduces processing, packaging/cache operations and playback delay. Stage promotion must prevent delayed playback and live audio from playing together. |
| Dependencies | Qualified F01–F05/F07 core; F10 uses F09 processing primitives or a separately approved packaging foundation. Full recording/replay is not an intrinsic prerequisite to packaging. |
| Security implications | Admission and entitlement apply to both paths. Signed playback, cache policy and access revocation need independent design. A passive viewer never inherits publishing permission. |
| Acceptance / migration | Compare the same event's measured cost and delay, test cache/access expiry and promotion/demotion without double audio or billing. Keep existing WebRTC clients within qualified limits. |

### ADR-003 — Room affinity before distributed media

| Owner question | Briefing |
|---|---|
| Alternatives | Continue one instance, rely on sticky routing alone, introduce leased room-affine nodes, or immediately cascade a room over several nodes/regions. |
| Recommendation | Keep the pilot's room on one instance. Adopt F08 when measured contention or failure isolation warrants it, with node identity, capacity reservation, ownership epoch/lease and draining. F11 cascading is conditional. |
| Benefits | Local forwarding stays simple. Independent rooms can later scale horizontally without replacing the public room contract. |
| Disadvantages | One instance remains a shared failure domain. A node loss interrupts its active media. Distributed ownership adds leases, fencing, placement and capacity operations. |
| Dependencies | F07 measured limits and an approved infrastructure plan precede F08. F11 requires F08 and region/workload justification. F10 is relevant only when the passive path is selected. |
| Security implications | A stale node must lose forwarding/admission authority. Authenticate private service traffic and bind grants to current room/epoch. |
| Acceptance / migration | Prove no split ownership, safe drain, lease expiry, node loss and bounded reauthorization. Preserve stable session IDs, place new rooms gradually and drain existing rooms before rollback. |

### ADR-004 — Extend existing authorization across every media path

| Owner question | Briefing |
|---|---|
| Alternatives | Rely on project-key possession/client roles, create a second Media identity system, or extend existing Auth/project/participant checks to reads, events, tracks, grants and outputs. |
| Recommendation | Reuse existing identity and close private disclosure and relay boundaries through F02. Include trusted session creation/host assignment/start policy in the operation matrix. |
| Benefits | One identity authority, explicit room privacy and lower relay abuse risk. Uses the current actor and participant model. |
| Disadvantages | Tightened read/event policy may affect old applications. Ongoing revocation, cache invalidation and legacy token migration require care. |
| Dependencies | F01 freezes the actor/endpoint baseline. F02 is mandatory before private-profile promises. F04 and every subsequent output inherit its policy. |
| Security implications | Source confirms project access exists while private event-recipient checks and reusable relay disclosure need work. An unowned session's write-key start exception and key-only host assignment require explicit trusted-creator policy. Keep server credentials out of client apps. |
| Acceptance / migration | Test missing/invalid/revoked credentials, cross-project and same-project nonmember reads/events, rank escalation, proof replay and live revocation. Redact settings/logs and qualify scoped TURN expiry/limits. Roll back by disabling affected features, retaining fixed privacy boundaries. |

### ADR-005 — Honest encryption profiles and consented processing

| Owner question | Briefing |
|---|---|
| Alternatives | Trusted SFU transport encryption, a separate endpoint-E2EE profile, and explicitly trusted decryption processors where policy allows them. |
| Recommendation | Describe the first release as encrypted transport. Treat endpoint E2EE as a separate F12 project if the owner requires it. |
| Benefits | The privacy promise matches the current SFU trust model. Tenants can later select a qualified stronger content-confidentiality mode with explicit processing consequences. |
| Disadvantages | E2EE needs endpoint identity, key distribution/rotation and compatible clients. Recording or AI requires a disclosed trusted endpoint with keys or must remain unavailable for that mode. |
| Dependencies | F02 identity/membership, F03 interoperable media and F04 capability contracts. F09/F12 need approved consent, retention and trust policy. |
| Security implications | DTLS-SRTP ends at the SFU. SFrame and its registry update do not solve application key management. Encrypted profiles must reject unsupported clients or prevent downgrade. |
| Acceptance / migration | Demonstrate intermediary content inaccessibility, sender/member authentication, device replacement, removal rekey, no downgrade and consent withdrawal. No upgrade or rollback may silently lower an accepted privacy mode. |

### ADR-006 — Processing workers outside packet forwarding

| Owner question | Briefing |
|---|---|
| Alternatives | Encode inside the Core/SFU, send continuous packets through Functions, or use separately bounded authorized media workers. |
| Recommendation | Keep forwarding responsive and add the worker plane only for approved F09/F10/F12 capabilities. Functions may orchestrate a job later, while workers handle media processing. |
| Benefits | Independent CPU/storage budgets and failure containment. A recorder or model outage can leave the live conversation running. |
| Disadvantages | Adds job scheduling, queue/lease handling, storage reconciliation, observability and deletion obligations. Exact encoder builds have dependency/license implications. |
| Dependencies | Qualified core plus consent, private Storage, worker isolation and spend authority. Packaging can reuse these primitives without requiring every recording feature. |
| Security implications | Workers are named, scoped subscribers. Limit tracks, output destinations, credentials, CPU/time/network, consent and retention. A recording flag alone grants nothing. |
| Acceptance / migration | Require playable output, correct timing, safe partial/failure states, crash/retry idempotency, quota and derivative deletion. Feature-gate new jobs and reconcile artifacts on rollback. |

### ADR-007 — Stable contracts with explicit platform lifecycle

| Owner question | Briefing |
|---|---|
| Alternatives | Hide OS differences behind identical wrappers, let languages evolve independently, or share domain contracts with platform-specific media adapters and evidence. |
| Recommendation | Preserve published controls/signaling, expose capabilities explicitly and keep native/browser capture/rendering responsibilities visible. Use one recovery owner and terminal cleanup per app session. |
| Benefits | More predictable integration and accurate AI-agent discovery. Contract parity and platform limitations can both be represented truthfully. |
| Disadvantages | JS callbacks and Dart streams require different handling. Native screen capture, permissions and incoming calls need their own adapters/tests. |
| Dependencies | F01 exact package identity, F03 lifecycle, F04 typed capabilities. F06 separately adds native incoming-call behavior. |
| Security implications | Recheck admission/grants on resume; stale callbacks cannot restore removed permissions. Device denial is different from network retry. Public keys remain public when embedded. |
| Acceptance / migration | Retest old/new SDKs, missing devices, denied permission, screen cycling, terminal supersession, network switches and disposal. Assess backend, JS, Flutter and both skills independently, without an automatic package version bump. |

### ADR-008 — Durable intent and transient transport

| Owner question | Briefing |
|---|---|
| Alternatives | Keep every decision in memory, persist transport internals, or persist domain intent/history while rebuilding ephemeral peers after failure. |
| Recommendation | Preserve PostgreSQL domain records. Add durable call/job decisions, idempotency, revisions and outbox delivery only for newly promised durable effects. Keep SDP/ICE and packet state transient. |
| Benefits | Auditable decisions, deduplicated retries and observable recovery. Stored policy/history can survive a process loss. |
| Disadvantages | Outbox retention, replay filtering, tombstones and usage reconciliation add operational responsibilities. A database restore cannot reconstruct an active call transport. |
| Dependencies | F02 identity and current rights; F04 versioned contracts. Detailed call intent arrives in F06, usage reconciliation in F07 and jobs in F09/F10. |
| Security implications | Replay uses current permissions. Restoring an old grant/history row must not revive a terminated room or expired execution authority. |
| Acceptance / migration | Test duplicates, out-of-order events, crash/retry and mixed-version rollback. Preserve existing best-effort event semantics until a versioned durable contract ships. Additive schema changes require approved upgrade/restore evidence. |

## Foundation, selected products and demand-led expansion

| Classification | Work | Release consequence |
|---|---|---|
| Mandatory foundation | F01–F04 | Qualify the baseline, privacy/relay boundaries, lifecycle and effective policy/contracts before a new private-profile release. |
| Selected first product scope | Bounded F05 | Reuse small meetings, classroom moderation and audio rooms. Add only required corrections; automatic host succession and temporary-grant automation are separate opt-ins. |
| Mandatory for the selected release | Applicable F07 | Enforced admission/resource limits, trustworthy metrics, operational usage reconciliation and honest dashboard states. Future worker/CDN units are added only with those features. |
| A separate product increment | F06 | Required for incoming-call ringing, atomic multi-device acceptance, busy/missed history and native background call behavior. Existing manual room joining does not provide this product lifecycle. |
| Demand-led infrastructure/processing | F08–F11 | Add only after measured load, failure-domain, recording, passive audience or regional requirements justify the dependencies and spend. |
| Independently justified options | F12 | E2EE, bots/AI media, ingest/export and telephony each need their own scope, budget, security and interoperability review. |

The following package briefs expand the [canonical future registry](implementation/IMPLEMENTATION_BLUEPRINT.md); they do not change its statuses or authorize its work. Each package preserves the common baseline of existing project/tenant checks, durable identities and histories, supported secure API semantics, and all pre-existing concurrent work. Exact method/schema selection must reconcile the [existing HTTP inventory](current/HTTP_INVENTORY.md) with [proposed contracts](PROPOSED_CONTRACTS.md) before coding.

### F01 — Freeze and qualify the baseline

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | Owner-approved implementation/fixture boundary first. Freeze candidate source, dirty diff, routes/events, SDK artifacts, topology and platform matrix. Reuse existing tests and retain failed October/December evidence. |
| Preserve / correct | Preserve current Pion/session/role/SDP/cleanup behavior. Produce a reproducible baseline and identify actual failing acceptance rather than replacing modules preemptively. |
| Backend | Review all 216 registrations and actor/schema/error bindings, lifecycle/reconciliation and existing test applicability. Starting an API/migrating fixture requires its own permission. |
| Dashboard | Preserve fourteen tabs/detail workflows. Verify controls, loading/error/stale state and observed effects against the frozen backend. |
| JavaScript SDK | Pin exact published 0.7.0 and separate candidate hashes. Confirm 105 REST bindings, signaling/events, return/error conventions and app-provided peer/capture integration. |
| Flutter SDK | Pin exact artifact and media plugin/platform versions. Check typed response, stream/token/disposal behavior separately from JS. |
| Tests / independent acceptance | AT01 plus baseline actor/lifecycle cases. Reviewer validates provenance, exclusions, old/new mapping and failed/skipped cases. No new live success claim from historical reports. |
| Infrastructure / external blockers | Approved disposable DB/media/network fixtures, supported browsers/native devices and safe test authority. Existing restrictive/failed native harness gates must be respected. |
| Migration / rollback | No schema or publication needed to identify/qualify a baseline. Stop failed fixtures, retain evidence and release only resources created under that approved fixture scope. |

### F02 — Private room access, relay and connection authority

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | After F01, define visibility/creator/guest/role policy and enforce it across HTTP reads, Realtime recipients, admission, ongoing tracks and reconnect. Add safe settings, scoped expiring TURN and bounded connection credentials. |
| Preserve / correct | Reuse Auth, API keys, project and participant proofs/rank. Correct private-event subscription/disclosure gaps and relay read exposure. Review key-only host assignment/unowned starts without duplicating authorization. |
| Backend | Add resource-aware projections/checks, subscription invalidation and bounded revocation. Reserve expensive connection/relay capacity. Scope and redact credentials, including token-bearing diagnostics. |
| Dashboard | Keep privileged configuration under owner authority, display safe configured/expiry state, show denied actions accurately. Keep reusable relay secrets out of reads and UI output. |
| JavaScript SDK | Preserve permitted v1 calls; handle tightened disclosure/terminal denial. Add typed grant/ICE flow only if the selected contract requires a package change. Do not expose trusted creation/admin credentials in browsers. |
| Flutter SDK | Match authority and errors with Dart models/token handling; securely dispose denied peers. Native app public keys cannot bypass room membership. |
| Tests / independent acceptance | AT02–05/13 plus create/host/start policy and concurrent project/node reservations. Prove same-project nonmember and cross-project denial, no leakage after removal, scoped relay expiry and measured last unauthorized packet. Independent security reviewer required. |
| Infrastructure / external blockers | A relay must support the selected expiring-credential mechanism, allocation caps and actual transports. Live relay/network authority and safe credentials are separate gates. Scope cannot be proven from a settings field. |
| Migration / rollback | Publish actor/method change matrix and supported legacy transition. Existing apps relying on broad reads need migration. Disable private profiles/admissions if rollback is needed while retaining corrected privacy and credential protections. |

### F03 — Reliable interactive lifecycle and media

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | After F01 and approved media-test authority, resolve actual negotiation/rejoin/disposal failures. Coordinate F02 revocation. Separate source/capture intent, signaling, transport and first decoded media. |
| Preserve / correct | Preserve Pion, stream identity, role-specific peers, SDP direction adjustment and stale-close supersession guards. Add jitter or retry/terminal parity only with targeted evidence. Selection/layer optimization remains a separate measured extension. |
| Backend | Verify RTP policy, track start/end, ICE/SDP paths, bounded reservations and shutdown. Graceful shutdown's terminal session behavior remains visible; network reconnection cannot resurrect ended rooms. |
| Dashboard | Accurate connected vs admitted and capture vs permitted state, useful retry messages and fresh authoritative snapshots after events/gaps. |
| JavaScript SDK | Keep one retry owner, register handlers before connect, repair room-event recovery only if needed, generation-guard stale callbacks and release app-owned peers/tracks/listeners. |
| Flutter SDK | Qualify disconnect-frame/close behavior, terminal dispose vs reusable disconnect and stream cancellation. App/plugin owns hardware, renderers, routing and native projection. |
| Tests / independent acceptance | AT06–09/13, device denial/removal, both devices off, same-peer screen cycling, screen revocation, network switches, terminal reasons and leak checks. Reviewer requires decoded frames/intelligible audio alongside packet/state evidence. |
| Infrastructure / external blockers | Supported browser/native/plugin combinations, secure-context capture, direct and forced relay paths, network impairment fixtures and actual hardware for device claims. Existing native qualification failure stays unresolved until new authorized evidence. |
| Migration / rollback | Preserve wire messages and baseline codec paths. Feature-gate new negotiation behavior, revert only its bounded change and verify old-client interoperability and no abandoned capture. |

### F04 — Effective profiles, capability discovery and typed contracts

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | F02 and F03. Add stored profile revision/effective policy and supported-feature discovery. Resolve the draft namespace/field casing against actual management and v1 contracts before selecting new APIs. |
| Preserve / correct | Preserve old defaults, IDs, v1 methods and secure allowed behavior. Add bounded overrides, immutable session policy and explicit unsupported-feature responses. |
| Backend | Enforce project/profile/session/participant policy consistently; add only necessary schema fields and mutations. Reuse the current coordinator/mutation authority where it applies after an approved integration decision. |
| Dashboard | Profile selection, effective limits/revision, validation and policy comparison. Existing controls remain available under their real authority. |
| JavaScript SDK | Add typed optional fields/capability methods or adapters only for real Core contracts. Keep the existing return shape and version-gate optional features. |
| Flutter SDK | Add Dart profile/capability models and corresponding supported methods independently; preserve ApiResponse and streams. Each OS capability can differ. |
| Tests / independent acceptance | AT01/04/09/13/20, old artifact/new Core and new artifact/old Core, concurrent revisions, forbidden overrides, default stability and skill/package traceability. Independent API/security/dual-SDK reviewers. |
| Infrastructure / external blockers | Approved migration fixtures and contract decision. Core candidate management methods are not a published dependency merely because source exists. No new node needed for profiles. |
| Migration / rollback | Add fields/tables through expand-contract changes with explicit old-session defaults. Disable new profile creation first, preserve histories/policy snapshots, and prove old binary/schema readers before rollback. |

### F05 — Bounded meetings, classrooms and audio rooms

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | F04. Integrate the selected meeting/classroom/audio profiles and examples. Add timed grants or automatic succession only if explicitly selected; preserve current host semantics for the pilot. |
| Preserve / correct | Reuse waiting/admission, stage/queue, rank, explicit voice-host transfer, breakouts, screen grants and attendance. Trusted enrollment determines teacher/admin authority. |
| Backend | Close concrete policy/race gaps, enforce camera/screen prohibition in audio profiles and keep attendance/rejoin identity coherent. Room limits must include breakout and role-peer allocations. |
| Dashboard | Qualify current controls and contextual policy/error messages. Distinguish breakout assignment from reconnection, admission from media and attendance intervals from actual viewing. |
| JavaScript SDK | Versioned examples using existing typed controls; profile additions only from F04. App owns capture/render/layout. Pin and spotlight do not promise adaptive subscriptions. |
| Flutter SDK | Equivalent authorized journeys using actual Dart methods, waiting states, proof storage and plugin lifecycle. Browser/native teaching screen share remains independently qualified. |
| Tests / independent acceptance | AT04/06–09/12/13, two-room isolation, simultaneous moderators, waiting refusal, roster removal, host loss, breakouts and listen-only education/audio. Review full UI→backend→media effects. |
| Infrastructure / external blockers | Qualified pilot topology and client matrix. Existing trusted enrollment/admission authority is required for a real class. A guest/open-live expansion needs a separately chosen policy. |
| Migration / rollback | Default legacy sessions unchanged. Gate new presets/examples; stop new affected rooms, finish or visibly end active rooms, preserve attendance/audit and retain working old controls. |

### F06 — Calls, recipient arbitration and native incoming-call behavior

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | F04, plus F02/F03 foundations. Add durable call/recipient/device states, ringing, first-device acceptance, cancel/decline/busy/missed/history and native incoming-call integration. |
| Preserve / correct | Preserve room transport and participant identity. Manual session joining remains valid; a room token must not become a general call invitation or shared push secret. |
| Backend | Transactional decisions/idempotency, addressed device delivery and expiry, authorized history and duplicate suppression. Notifications is a wake/delivery boundary; Core owns the decision. |
| Dashboard | Optional support views require explicit read authority and minimized data. Existing session UI stays separate from user-private call history; do not expose recipient devices to other callers. |
| JavaScript SDK | Typed call intent/decision/history methods only after contract approval; app ringing UI and browser media adapter. Reuse existing session transport after acceptance. |
| Flutter SDK | Typed contracts plus app/native CallKit/PushKit or Android calling/foreground adapter and device registration. Do not present platform calling as already bundled in the SDK. |
| Tests / independent acceptance | AT10/11/13/20, competing devices, late/duplicate push, cancellation vs acceptance, expiry, group recipient independence, locked/background app and audio interruptions. Independent native/security reviewer. |
| Infrastructure / external blockers | Push provider/device registrations, signing/entitlements, native builds, supported real OS versions, provider cost/authority and reliable addressed notification path. |
| Migration / rollback | Add call/recipient/device history separately from session transport. Disable new calls and expire outstanding rings before reverting. Preserve durable decisions, reject late pushes and verify old clients can continue ordinary rooms. |

### F07 — Enforced budgets, trustworthy telemetry and release dashboard

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | F05 or F06 for the selected release. Meter from actual producers, reconcile intervals/reservations, enforce concurrent room/participant/publisher budgets and report first-media/recovery/error distributions. |
| Preserve / correct | Keep current ingress counters/daily history with their true labels. Correct the receive-only “subscriber” label. Add SFU outbound and relay units separately; future recording/CDN units arrive with those features. |
| Backend | Atomic project/node admission accounting, unit/version/window identifiers, retry/crash reconciliation and bounded privacy-safe telemetry. Operational raw counters remain distinct from billable finalized usage. |
| Dashboard | Actual producer/API-backed charts with sample size, freshness, missing/stale/error state and role-specific peer counts. Operator-only load/addresses remain separate from project data. |
| JavaScript SDK | Upload real peer statistics with units and timestamps through supported telemetry. Add response models only for an approved aggregate contract; missing fields stay unknown. |
| Flutter SDK | Map actual native/web RTC stats and sampling through Dart telemetry; preserve unsupported-field semantics and platform differences. |
| Tests / independent acceptance | AT18 plus applicable profile cases, crash/retry/duplicate conservation, simultaneous sessions/projects, leakage denial, quota release and false-zero/stale UI. Candidate ≤1% reconciliation difference requires measured evidence and exact duplicate suppression. Independent metrics/security/QA review. |
| Infrastructure / external blockers | Access to approved measurement surfaces and an attributable relay meter if relay usage is promised. Owner chooses retention, cost/window caps and load stop thresholds. |
| Migration / rollback | Version unit definitions; preserve old records and annotate gaps. Disable unqualified charging/report claims, retain admission safety limits and reconcile reservations before changing meter logic. |

### F08 — Separate room-affine media nodes

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | F07, measured capacity/failure-domain trigger and separately approved infrastructure plan. Extract the existing media boundary into nodes with authenticated placement, epoch/lease, reservation and drain. |
| Preserve / correct | Preserve room IDs, moderation, signaling semantics and per-room forwarding. Add real ownership fencing; adding API replicas alone does not distribute an active room. |
| Backend | Placement/registry/health and private node control, bounded policy propagation and crash recovery. Keep each room on one owner until F11 justification. |
| Dashboard | Operator-only node load/lease/drain/placement; developer views show session status and safe reconnect guidance without infrastructure credentials. |
| JavaScript SDK | Placement-aware connection/grant response if needed, stale-epoch terminal handling and peer rebuild. Keep public REST contract stable where possible. |
| Flutter SDK | Same authority/recovery semantics with native peer disposal and re-negotiation, separately tested against node transitions. |
| Tests / independent acceptance | AT17/18, join during drain, expired lease, former-owner fencing, control outage, largest-node loss and N+1 capacity. Independent distributed/load/security review. |
| Infrastructure / external blockers | Approved nodes/network/certificates/service identities, relay placement and capacity budget. Single-node architecture has no spare-node continuity. |
| Migration / rollback | Add placement metadata compatibly, route new rooms progressively and drain old rooms. On rollback stop new placements, finish or terminate affected rooms visibly and never let two owners serve one epoch. |

### F09 — Consented recordings and artifact lifecycle

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | F05 plus approved processing isolation, exact encoder build, storage/retention/consent and budget. Add jobs, selected-track or composite output, manifests and deletion. |
| Preserve / correct | Keep forwarding independent and treat old recording flags/metadata as metadata until actual capability qualifies. Preserve room/participant identity and Storage access controls. |
| Backend | Admission and job lease/state machine, consent revision checks, scoped worker subscription, idempotent finalization, artifact entitlement, quota and tombstones. |
| Dashboard | Requested/running/finalizing/partial/failed/ready/deleting states, consent and retention. A ready status requires validated playable artifacts. |
| JavaScript SDK | Typed job/status/delete methods only after contract approval; authorized artifact access and playback in the app. No fabricated record method in current SDK examples. |
| Flutter SDK | Dart job models, safe status observation/disposal and separately qualified playback/storage integration; OS/media format compatibility matters. |
| Tests / independent acceptance | AT14/15/18, absent/withdrawn consent, late join, worker crash, sync/duration, partial upload, quota, unauthorized replay and derivatives/backups expiry. Independent privacy/operations/SDK review. |
| Infrastructure / external blockers | Isolated CPU/encoder workers, private object storage, queue, exact license/build review and owner retention/jurisdiction policy. Provider costs separately approved. |
| Migration / rollback | Add versioned job/manifests without reviving legacy tables blindly. Stop new jobs, stop ingest, reconcile partials and deletion; preserve consent/history and prevent delayed workers recreating deleted output. |

### F10 — Passive broadcast delivery and stage transition

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | Qualified F04/F05/F07 interaction and F09 processing primitives or separately approved packaging foundation. Add live packaging/origin/CDN, playback entitlement, timeline alignment and stage promotion/demotion. |
| Preserve / correct | Preserve WebRTC panel/guest moderation. Add a distinct passive-viewer population; avoid crediting current SFU with future selective subscriptions or CDN fan-out. |
| Backend | Bounded rendition/output profiles, job lifecycle, signed playback, cache/access expiry and coherent transition/usage identities. Existing Realtime handles app comments/reactions under their own access policy. |
| Dashboard | Broadcast/job/health, measured delay, passive vs interactive counts and safe interruption status. No simulated audience or billable duration. |
| JavaScript SDK | Approved typed job/playback/transition contracts; browser player adapter handles live edge and mute/dispose. Reuse publisher/subscriber signaling on stage. |
| Flutter SDK | Equivalent typed contracts plus supported native/web player and transition lifecycle. Requalify player codecs, live latency and device routes independently. |
| Tests / independent acceptance | AT15/16/18, cache isolation, expiry/revocation, decode/start delay, comments vs playback timing, promotion without echo/double count, origin/worker failure with live panel retained. Independent streaming/cost/security review. |
| Infrastructure / external blockers | Encoder/packager, private origin, compatible CDN/player, dated traffic/request quote, latency choice and actual event audience. No universal viewer-count break-even. |
| Migration / rollback | Advertise transport capability separately; legacy clients stay in qualified interactive limits. Stop new jobs/grants, reconcile audience usage/cache, and never silently allocate every passive viewer an interactive seat. |

### F11 — Regional placement and conditional cascading

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | F08 and measured geographic/hot-room demand. F10 applies only where passive distribution is selected. Add region-aware placement/residency, authenticated inter-node paths and failure policy; cascade only after a specific benefit is measured. |
| Preserve / correct | Preserve single-room authority, moderation and stable public IDs. Distinguish scaling many independent rooms from splitting one hot room. |
| Backend | Regional locators, capacity reservation, ownership fencing and policy propagation with bounded stale authority. Keep minimal locator state outside the room home where possible. |
| Dashboard | Operator region/placement/drain/latency/transfer view; project-level safe status/residency. No cross-tenant infrastructure disclosure. |
| JavaScript SDK | Region/placement hints only as needed; reconnect with fresh authority and explicit interruption. Region switch cannot silently restore stale grants. |
| Flutter SDK | Same contract with mobile path changes, energy/reconnection and media decoder recovery qualified for native clients. |
| Tests / independent acceptance | AT17/18, inter-region partition, split ownership denial, failover, latency, cascading revocation and cross-region cost/residency. Independent distributed/security/performance review. |
| Infrastructure / external blockers | Multiple approved regions/nodes, private authenticated links, global capacity and regional failure budgets, data residency and cross-region pricing. |
| Migration / rollback | Place new rooms region-by-region, drain before withdrawal, preserve existing home ownership until transfer/end. Roll new traffic back to qualified regions; a failed room still needs peer renegotiation. |

### F12 — Independently scoped advanced capabilities

| Dimension | Required scope and implication |
|---|---|
| Scope / dependencies | F04 plus appropriate F07/F08/F09/F10 foundations per feature. Separate work for E2EE, bots/transcription/translation, ingress/export and SIP/PSTN. The package is an option portfolio, not a bundled first release. |
| Preserve / correct | Preserve default transport, existing permissions and optional failure isolation. Add only the selected missing interface/processor; reuse admission, metering and job contracts. |
| Backend | E2EE adds membership/key epoch coordination. AI/bots add scoped service participants and budgets. Ingest adds authenticated constrained parsers. Telephony adds routing/fraud and carrier boundaries. |
| Dashboard | Capability-specific consent/status/key-verification or spend controls, safe failure/unsupported states and authorized operator configuration. No universal “AI/E2EE enabled” claim without implementation evidence. |
| JavaScript SDK | Separately negotiated typed capabilities/adapters for frame transforms, bot/ingest APIs or approved jobs. No silent fallback from encrypted profiles. |
| Flutter SDK | Native/web transform and plugin compatibility verified per feature, with Dart types and explicit unsupported platforms. Telephony/native agent behavior can require additional OS integration. |
| Tests / independent acceptance | AT19 for E2EE; AT14–18 and feature fixtures as applicable. Rekey/downgrade/intermediary tests, language quality/latency/cost, malformed ingress, and telephony fraud/destination limits. Independent crypto, privacy, gateway or carrier reviewer as appropriate. |
| Infrastructure / external blockers | Keys/identity design, model and language evaluation/provider policy, supported encoder protocols, gateway/carrier contracts, spend limits and legal/consent requirements depend on the option. |
| Migration / rollback | Version each option and data flow independently. Disable new option admissions, drain processors/reconcile charges, retain deletion/consent history and prevent encrypted mode downgrades. |

## Implications for applications and for the paused initiatives

| Application | What the bounded pilot can aim to qualify | Separate increment / qualification |
|---|---|---|
| Private voice/video | Named, explicitly admitted users can manually enter a protected interactive session after F02 and media acceptance. | Full private calling requires F06 ringing/acceptance/history and native background proof. The pilot makes no E2EE claim. |
| Meetings | Small moderated meetings, lobby, screen share, existing breakout/attendance controls and explicit termination within tested budgets. | Large grids, adaptive subscriptions, automatic succession, recording and unqualified devices remain gated. |
| Education | Trusted teacher/roster authority, students initially listening, question/stage moderation and screen presentation. | Large classes, lesson recording/LMS processing and any unsupported native capture need their own evidence. |
| Audio social rooms | Small host/moderator/speaker/listener rooms with hand/queue and explicit transfer, microphone consent and revocation. | Public discovery/open guest scale, automated turn expiry or succession and paid events are separate choices. |
| Interactive live | Small WebRTC host/guest/audience room can reuse stage requests/moderation if explicitly selected within the same caps. | Large passive audiences, delayed-player promotion, CDN, gifts/payment entitlement and event processing require additional approved scope. |

Fully Programmable Backend and Functions are integration boundaries, not prerequisites to shipping this bounded Media foundation. The existing Core/Auth/owner dashboard and application server can provide approved admission and trusted business decisions. Avoid creating a parallel management backend while their candidate contracts are paused.

F01 must also select and freeze an owner-approved release base. The authoritative dirty tree already contains paused programmable candidate changes. Matching published and candidate Media subtrees does not qualify the whole Core/shared SDK candidate for release. A future Media release must neither silently ship those unrelated changes nor undo them. Any base selection, isolation or coordinated integration is a separate owner-scoped decision before source work or release packaging.

| Potential overlap / conflict | Required boundary for future planning |
|---|---|
| Core bootstrap, middleware, session authority and migrations | Media wiring, grant changes and new schema may touch files already modified by the programmable initiative. Freeze the combined baseline, allocate disjoint ownership and obtain a specific integration decision before editing shared files. Do not cherry-pick or merge a candidate by implication. |
| Management Core grants, revisions and mutation coordinator | Proposed Media configuration should reuse the approved management model where applicable. The research found no distinct current Media-specific programmable management registration. If a new admin/profile operation depends on unfinished candidate behavior, defer that surface or request a separately bounded integration decision. Existing owner controls remain a possible narrow pilot path. |
| SDK shared clients, public errors, capability discovery and skills | Preserve published 0.7.0 separately from same-version successor artifacts. Media-subtree equality does not qualify every shared client or management change. Coordinate future package/skill impacts by exact artifact, without releasing paused candidate functionality accidentally. |
| Database isolation, migrations and access policies | New profile/call/job fields require approved migration/restore and policy paths. No migration, shared environment access or policy rewrite is authorized by the briefing. Tenant/app business tables retain their existing ownership. |
| Realtime event rights, durable delivery and audit | Media needs room-recipient policy and current-rights replay. Preserve existing database-channel guards, ownership filters, app channels and auth behavior. Add durable effects only for promised new contracts. |
| Functions execution/orchestration | Future hooks may check entitlements, report attendance or request a job through an authenticated API. Baseline server policy must work while Functions is unavailable. Continuous RTP, recording encode loops and per-packet authorization stay in Media/processing. |
| Functions runtime infrastructure | SFU packet forwarding has different latency/resource/isolation demands from a future invocation runtime. Media qualification does not depend on KVM/Firecracker provisioning or resuming that worktree. |
| Shared host / storage / network / release resources | A Media test or process change can disturb Core, DB and other workloads. Future tests and releases need exact resource/network/stop/rollback scope. A documentation approval cannot authorize VPS changes or a deployment. |

No paused initiative was resumed or modified. The briefing uses the research's read-only integration evidence, preserves its failed/restricted qualification history and proposes no coordinated release on the owner's behalf.

## Acceptance and owner decision boundary

The first release is eligible for a later release decision only after all of the following are observed on the approved candidate and matrix.

1. F01 artifacts and safe fixture authority are fixed. F02 private read/event/track/relay and trusted creator/host policy negatives pass independent security review.
2. F03 lifecycle tests show real decoded audio/video where advertised, including both devices off, repeated screen cycles, leave/rejoin, network loss and terminal cleanup. Device/OS paths have their own evidence.
3. F04 effective policies are server-enforced and legacy secure callers remain compatible. New profile/capability APIs and SDK changes are accepted explicitly.
4. F05 selected workflows preserve roster/rank, admission, breakout isolation and attendance semantics. Any deferred automatic behavior remains unavailable and accurately documented.
5. Applicable F07 enforces pilot caps under simultaneous multi-project/multi-session attempts and reconciles usage. Metrics reflect real producers and expose missing/stale data.
6. Qualified direct and relay paths, CPU/PPS/RSS/NIC and co-resident Core/DB regression evidence establish a safe operating envelope. Keep at least the proposed 30% relevant capacity reserve, or lower admission. An unsupported path remains an explicit gate.
7. Owner-agreed reference-network targets are tested. The research proposes ≥99% admitted attempts reaching decoded media within 5 seconds, p95 rejoin within 8 seconds after network restoration, and p99 healthy-control revocation within 1 second. These remain proposed targets, not measurements or a promise through node failure.
8. Migration/restore and mixed-version rollback are demonstrated on authorized synthetic data. Independent reviewers accept security, SDK/app behavior, resource safety and evidence before owner release approval.
9. Development → same-candidate Staging → Owner Release Approval → separately authorized Production remains the promotion path. Environment, migration, paid provider, infrastructure and release permissions are recorded independently.

The owner decision record should select ADRs and F-package scope, profile/platform/guest policy, proposed caps or replacements, network and load targets, test/environment authority, supported privacy/retention, cost ceiling and required external evidence. A decision to fund only F01 baseline qualification is also possible. No package status changes from pending until the owner explicitly approves its scope.

This briefing is the decision aid. The [owner checklist](OWNER_REVIEW_AND_APPROVAL.md), [canonical pending registry](implementation/IMPLEMENTATION_BLUEPRINT.md) and [future test specifications](verification/FUTURE_ACCEPTANCE_SPECIFICATIONS.md) remain the underlying records.
