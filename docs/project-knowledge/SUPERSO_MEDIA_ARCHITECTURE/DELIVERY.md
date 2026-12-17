# U7 · Future engineering registry and acceptance

**All F01–F12 pending.** Keep the [original registry, ownership and migration matrix](implementation/IMPLEMENTATION_BLUEPRINT.md) and [twelve detailed package cards](OWNER_ARCHITECTURE_BRIEFING.md#foundation-selected-products-and-demand-led-expansion). Each task specification consists of its same-ID card (scope, dependencies, preserve/change, backend, dashboard, JS, Flutter, independent tests, infrastructure, external gates and rollback), original registry owner and evidence, the row below, and common completion rules. U2–U5 in the [index](ARCHITECTURE_INDEX.md) supply exact operation, relation, security, topology and journey references. No package inherits authorization from another. Phases inside a package are ordered work within that ID. Record separately selected options and remaining scope without declaring the whole package done.

## Release base and ownership

The inspected main HEAD and dirty overlay in [U1](BASELINE.md) are the research reference. Neither that tree, a branch tip nor an SDK version string establishes a clean releasable base. Select the **owner-confirmed last mutually compatible Core, dashboard and deployed migration lineage plus exact retained published SDK artifacts**, by immutable digests, then isolate approved Media changes against that set. No verified deployed Core commit was provided. Do not guess it or inspect Production to find it. F01 requires recorded provenance before editing shared source.

Compare selected base against the audit, list needed differences and assign ownership before any patch. Include bootstrap, authorization middleware, migrations, Media interop fixtures, Realtime dispatcher, shared SDK clients/URL encoding, generated coverage and dashboard routing. Obtain a separate decision for every dependency on unpublished programmable behavior. Prefer the established owner/session API where sufficient. Otherwise hold that interface until approved integration, rebase by coordinated change and rerun both suites. Do not reset or package the current dirty tree. Never assume the version-identical successor clients can replace the published packages. Future Functions hooks are optional consumers only. Use trusted app policy without a Functions runtime. [Conflict register](OWNER_ARCHITECTURE_BRIEFING.md#implications-for-applications-and-for-the-paused-initiatives)

## Execution graph

~~~mermaid
flowchart TD
 F01 --> F02
 F01 --> F03
 F02 --> F04
 F03 --> F04
 F04 --> F05
 F04 --> F06
 F04 --> Q[F07 shared accounting and limits]
 F05 --> P[Selected application acceptance]
 F06 --> P
 Q --> P
 P --> G[F07 release evidence for selected scope]
 G --> F08
 G --> F09
 F09 -->|processing primitives| F10
 F08 --> F11
 F04 --> F12
 F09 -. processor options .-> F12
 F10 -. distribution options .-> F12
~~~

P joins only the selected branches. G means a qualified application baseline, independent of deployment. F07 instrumentation starts with F01 and becomes a strict promotion gate for **every** increment, including F08–F12. F09 requires a selected source application and approved consent. A packaging-only F10 uses F09 interfaces, budgets and fencing without requiring a recording product. F11 needs F10 only for passive regional delivery. F12 is split by capability below. Repeat integration gates after each change. This resolves ordering ambiguity in the historical graph.

| ID | Work in order and affected boundaries | Durable change and acceptance evidence |
|---|---|---|
| F01 | Freeze release base, inspect Media API/service/engine, dashboard pages and service, both packaged Media modules and skill manifests. Build compatibility oracles, isolate disposable fixtures and establish control performance. | No schema change. AT-01 and historical failure replay with exact candidate, platform, excluded paths and reproducible traces. |
| F02 | Narrow reads and actor policies across handlers, Realtime, SSE and old/new client projections. Enforce creator trust, grants, revocation, relay issuer, node acknowledgment and security audit before private enablement. | U3 membership, grants, connections, emergency restrictions, intents and audit. AT-02–05, 09, 13. Show last disallowed packet, no secret markers or foreign replay, relay cutoff and denied legacy bypass. |
| F03 | Qualify current roles and SDP first. Repair teardown and restart in Go engine, browser and native adapters. Instrument per-receiver queues. After F04 capability availability separately qualify selection, repair cache, pacing, simulcast and SVC per codec. | Bind stable track IDs and optional selections. AT-06–09, 13, 18. Provide decoded markers, negotiated traces, link-switch recovery and denied-track byte counts. Baseline F03 suffices for F04. Gate advanced modes separately. |
| F04 | Add profile compiler and immutable snapshots, capability discovery, versioned transport, event authorization, SDK facade and policy editor. Keep compatible v1 operations. | U3 profile keys, session fields, outbox and destination cursors. AT-01–05, 09, 20 plus conflicting default/override tests and shadow projection diff. |
| F05 | Integrate meeting, school, audio and interactive stage workflows on existing session, voice, queue, attendance and breakout handlers. Add subject invitations, expiring grants and opt-in succession. Add webinar preset, trusted Q&A and moderation. | U3 invitations, generation, action and consent records. AT-06–09, 12–13, 20. Run U5 scenarios separately, including wrong roster, exam screen, revoked speaker, host race, paid gate and simultaneous breakout limits. Passive and recorded variants require F09–10. |
| F06 | Bind conversation authority, calls and decisions to participation. Integrate Notifications and platform bridges, SDK history and privacy-preserving dashboard counts. | U3 attempts, recipients, decisions, handoff and own visibility. AT-10–11, 13, 20. Verify duplicate wakes, deadline races, simultaneous devices, cold start, audio interruption, cancellation, handoff failure, and partial group acceptance. |
| F07 | Establish reservations before allocation, measure U4 metrics and enforce release ceilings. Integrate dashboard projections, operator denials, reconciler and alarms. | Reservations, usage intervals, aggregate samples, audit. AT-18 and every U5 panel. Compare known byte and minute ledgers with crash replay. Distinguish missing, stale and zero. Verify kill switch on budget exhaustion. |
| F08 | Extract signaling and SFU behind authenticated placement interfaces, relay controllers, inventory, operator drain and epoch-aware SDK reconnect. | U3 nodes, placements, connection leases. AT-17–18. Record N+1 room repack, suspended owner fencing, allocator race, renewal loss, rollback to new placements and Core latency. |
| F09 | Introduce worker claim and isolated recording, opt-in audio, screen, individual and composite variants. Add validation, playback, captions where separately enabled, thumbnails, retention and deletion. | Jobs, sources, consent, artifacts and dispositions. AT-14–15, 18. Validate playable A/V markers and gaps, hold, crash and cache/backup disposition. Reconcile storage and stop charges. |
| F10 | Add packaging, rendition ladder, authorized origin and edge playback. Integrate passive, speaker transition and replay rights across apps. | Viewer leases, handoff reservations and broadcast jobs. AT-15–16, 18. Measure live delay, startup, stall, overlap, entitlement withdrawal and egress. Fail origin without displacing the stage. |
| F11 | Regional admission first, then bounded one-hop relay only if measurements justify it. Add operator policy and failover rehearsal. | U3 regional link and placement history. AT-17–18 plus denied residency, duplicate source, feedback storms and regional partition. Count inter-region bytes and prove single authority. |
| F12 | Select independent options below and bind to U2 capabilities, U3 scope, U4 isolation and U5 consent UI. Ship no implicit option bundle. | AT-14–20 as relevant plus option-specific evidence. Preserve rollback readability and revoke incompatible processing before changing trust mode. |

### F12 option gates

- Encryption requires F02–04 and F07. Verify endpoint key protocol independently, then signed roster, encrypted transforms, confirmation and rekey using U3 epochs. Both SDK adapters must expose verification and refusal. Inspect synthetic ciphertext and denied old devices. Roll back by stopping admission, never by falling back to readable media.
- AI requires F05 or F06 source authority, F07 and F09 worker controls. Sequence visible service participant, captions, translation, transcription, summary, voice turn cancellation, advisory moderation and opt-in video transform by separately enabled purpose. Use U3 result segments, turn generations and retention. Approve thresholds per language, cost and latency before fixtures. Compare reference word errors, translation human judgments, hallucinated summary claims, false moderation flags, interruption delay and video frame budget. Stop workers and purge derivatives by disposition. Untested languages stay disabled.
- Ingress and export require F07 and F09 isolation, F10 only for packaged output. Bind approved connector profiles to constrained parsers, output slot, destination and credentials. Gate each protocol on interoperability, reconnection, malformed inputs, source revocation, redirect and loop denials. Remove routes after drain and reconcile external artifacts.
- Telephony additionally requires F06, reviewed carrier integration, verified destination classes, jurisdiction policy, fraud limits and explicit spend approval. Map carrier leg to visible participant, answer to verified leg state and hangup to terminal job. Race duplicate callbacks, failed teardown, spoofed destinations and budget exhaustion in sandbox. Reconcile carrier receipt before retry or release. Disconnect and deny new dialing on rollback.

Each option adds only its scoped management/SDK methods, consent or capability display and metered job/key state. Require relevant independent cryptography, privacy, media or carrier review. Shared admission, audit and release gates always apply.

## Evidence contract for every row

1. Register exact authorization, dependent phases, module owners, evidence location, cost and stop limits. Follow pending → in-progress → approval → passed → done. Track deployment independently. A failed review returns to in-progress. Preserve failed runs and omissions.
2. Run pure unit/property tests on transitions, serialization, policy precedence, bounds and clocks. Use isolated real PostgreSQL for foreign keys, concurrent decisions, outbox rollback and migration tests. Compare every relevant v1 and v2 route, object, event and error projection with both language fixtures. Recheck cross-tenant, same-project nonmember, waiting, revoked, alternate mount, worker, relay, event and packet boundaries. Exercise duplicate, reordered and dropped delivery.
3. Follow [AT-01 through AT-20, fault cases, quality thresholds and load protocol](verification/FUTURE_ACCEPTANCE_SPECIFICATIONS.md) with [U4 measurements](MEDIA_RUNTIME.md). Declared browser, Flutter web, desktop and physical iOS/Android versions need actual capture, permission, screen, reconnect and disposal proof where applicable. Record missing access as blocked. Test browser ↔ native and mixed old/new versions, permission denial, simultaneous mute and revocation, repeated user switches, real decoded synthetic markers, stale peer teardown and both devices initially off. Run every applicable [reference app](EXPERIENCES.md) independently from a clean consumer outside the engine with only proposed release artifacts, public docs and matching skills.
4. Migrate by U3 expand, validate, backfill, compare, opt-in and drain sequence. Rehearse pristine, legacy and mixed-version upgrade, rollback and isolated restore. Time locks and sweeps. Verify row counts, orphan denial, consent, tombstones and no stale lease on rollback. If old code can bypass policy, hold admission closed and forward-fix. Data loss or unbounded cost fails the gate.
5. Archive authorized candidate digests, command and environment identifiers, test seed, expected/actual result, timestamps, sample sizes, sanitized packet/quality summaries, UI evidence, resource deltas, migration and recovery timings, residual risks, named independent verdict and owner decision. Never retain credentials, private media or raw SDP. Mock results cannot close physical, provider or end-to-end criteria.
6. Development → identical candidate Staging → owner release approval → separately authorized Production with rollback owner, canary, monitoring and stop conditions. Repeat affected tests after corrections. Complete a package only when its approved scope is integrated, independently accepted, documented, and no mandatory test remains open. An unselected branch remains pending.

## First-use prerequisites

F01 verifies the 014 lineage. F02 installs all authorization prerequisites before any protected exposure, including scoped constraints, reservation buckets and reconciliation, restriction generation, intents, mandatory audit and the outbox subset needed for revocation. F04 extends that outbox to general event replay. F07 expands the same accounting to measurements and release verification. F09 includes playback leases for replay and consent heads before jobs. F10 extends those leases to live viewers and negotiation-only preparations. If a required dependency is absent, disable the affected surface. Never postpone a security or quota guard to a later reporting package.
