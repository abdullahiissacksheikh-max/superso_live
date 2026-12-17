# Superso Universal Media · master design

14 December 2026 · Architecture recommendation for owner decision. No implementation approval. Start with the [index](ARCHITECTURE_INDEX.md), [evidence boundary](BASELINE.md) and [owner decision aid](OWNER_ARCHITECTURE_BRIEFING.md).

Keep the existing Go/Pion engine, two role connections and one authoritative session. A session owns a policy snapshot and zero or more room executions. An invitation can exist before a participant, a participant before a transport, a publisher alongside a subscriber, and a viewer without either peer. Recording and delayed delivery consume named sources only through explicit authorization. This separation lets an audio host, teacher, caller and presenter share packet routing while their authority and user experience differ.

## Authority and topology

~~~mermaid
flowchart LR
  APP[App and SDK adapters] -->|authenticated commands| C[Core control]
  UI[Owner dashboard] -->|management| C
  AUTH[Auth, policy and trusted app] --> C
  C -->|transaction| D[(PostgreSQL and outbox)]
  D --> E[Restricted Realtime and Notifications]
  E -->|hints| APP
  C -->|placement and scoped grant| APP
  APP -->|ticket over WSS| S[Signaling]
  S -->|redeem and reconcile| C
  S -->|fenced negotiation| M[Room SFU]
  APP <-->|DTLS-SRTP| M
  APP <-->|restricted relay| T[TURN]
  T <--> M
  C -->|leased jobs| W[Isolated workers]
  M -->|consented sources| W
  W --> O[Private Storage and origin]
  O --> CDN[Authorized edge]
  CDN --> APP
  M --> Q[Async observations]
  W --> Q
  Q --> C
~~~

No separate public service credentials per machine. Internal workload identities and authenticated routing bind every hop to a stage, audience and authority. Keep plane interfaces in process while feasible. Extract independently through [U2 contracts](CONTRACTS.md). The same project, actor, session, room, grant generation and placement epoch survive routing decisions. A node address never confers authority.

| Plane and owner | Components, state and dependencies | Deployment, budget, interruption and compatibility |
|---|---|---|
| Control · Core | Fiber handlers, policy compiler, call and job controllers, admission ledger, allocator, reconciliation. Only scoped services write [U3 durable state](DATA_AND_TRUST.md). Auth and business assertions evaluated before effects. | Embedded first, stateless API replicas around one transactional authority later. Limit DB pool, lock time, requests, pending invitations, jobs and outbox backlog. On authority loss refuse new grants, recover by revision and intent. Keep v1 projections, capability-gate v2 and mixed readers. |
| Signaling · gateway | Owns active authenticated socket, peer role, SDP and candidate queues. Validates current admission with control. Routes to the selected room owner. No durable SDP or replay of peer state. | Start co-located with Pion, route WSS by placement after extraction. Bound pre-auth time, frame bytes, offers, candidates and sockets per subject and node. Disconnect stale generations. On loss resnapshot and negotiate with a new one-use grant. Pin subprotocol per connection. |
| Media · SFU and relay | Room actor owns ephemeral transceivers, SSRC mapping, per-receiver forwarding and feedback. TURN forwards bounded allocations. Enforce latest authorized source, destination, epoch and deadline at output. | Embedded then dedicated pools. Reserve packet rate, bandwidth in each direction, memory, CPU, ports and peer counts before assignment. On lease loss fence, reassign and rebuild. Match engine capabilities, codecs and extension versions before placement. No packet-path DB or analytics round trip. |
| Processing · job controller and workers | Controller owns desired state. Workers own temporary buffers and attempt outputs. Depend on fresh source consent, validated sink, quota and worker lease. Storage owns bytes. | Separate resource pools, never in the packet loop. Limit encoders, inference minutes, scratch, transfer and concurrent jobs. Resume verified segments only. Fence late writes, report partial and preserve interactive session. Match job schema and output profile at claim. |
| Management and observation · platform and project operators | Owner projections, restricted fleet console, audit, usage and quality aggregation. Each metric carries producer, unit, time window and coverage. Management uses the same revisioned handlers. | Scale read projections and bounded async exporters independently. Drop sampled diagnostics before harming rooms, keep audit and reservation enforcement transactional. Mark unknown on outage, rebuild from authorized intervals. Version meters independently and never add incompatible units. |

[U4](MEDIA_RUNTIME.md) defines resource equations, algorithms, infrastructure stages, reference tests, observability and recovery. [U5](EXPERIENCES.md) defines profile defaults, user workflows and platform responsibilities. Every configured budget must be finite and exercised before discovery. Unconfigured features remain unavailable.

## Admission and revocation

~~~mermaid
sequenceDiagram
  participant A as App
  participant C as Control
  participant D as Database
  participant N as Room owner
  participant R as Restricted events
  A->>C: Join with project and subject proof
  C->>D: Lock limits and session, persist applicant
  alt Waiting
    C-->>A: Own waiting state only
  else Admitted or later approved
    A->>C: Request role grant at current revision
    C->>D: Reserve, bind epoch and record nonce digest
    C-->>A: Single-use ticket and temporary ICE
    A->>N: Authenticate over WSS
    N->>C: Redeem atomically
    N-->>A: Ready, negotiate, observe first media
  end
  C->>D: Commit restriction, newer generation, audit and outbox
  C->>N: Enforce restriction
  N->>N: Drop unauthorized queued packets and detach
  N-->>C: Applied revision
  D-->>R: Publish authorized change hint
  R-->>A: Reconcile current rights
~~~

Event delivery can race node acknowledgment. Neither event nor ready establishes packet delivery. Use enforcement acknowledgments for displayed effect. On partition restrict until confirmed or authority expires. Proposed qualification defaults for new protected sessions are a 60-second maximum unused ticket, renewable 10-second forwarding authority with renewal before one third elapses and a stricter deadline when membership, placement or consent ends sooner. No extension on failed renewal. Revalidate after suspend. The healthy-path p99 revocation target of one second is distinct from the partition cutoff. If acceptable exposure is shorter, shorten leases or disable that mode. Measure control load including renewals before increasing capacity.

## Decisions and extension contracts

Adopt the [eight ADR records](decisions/ARCHITECTURE_DECISIONS.md) as recommendations with their [alternatives, drawbacks, dependencies and future gates](OWNER_ARCHITECTURE_BRIEFING.md#what-the-eight-adrs-ask-you-to-decide). All owner dispositions remain pending.

| ADR | Selected design and reason | Accountable package |
|---|---|---|
| 001 | Compile five families and immutable presets so business rules can change without duplicating transport. | F04–06 |
| 002 | WebRTC interactive, optional HLS passive when latency and cost fit. Audience size alone cannot select a transport. | F03, F10 |
| 003 | Single room authority with epochs before any regional relay. Prevent split forwarding and localize recovery. | F08, F11 |
| 004 | Reuse Auth and project checks plus resource and recipient checks to protect reads, packets and replay. | F02 |
| 005 | Explicit SFU trust today. Endpoint encryption requires a separate verified key lifecycle and incompatible-feature exclusions. | F02, F12 |
| 006 | Separate workers limit encoder failure and spending independently of calls. | F09–10, F12 |
| 007 | Preserve secure v1 semantics. Discover v2 explicitly because generation, revision and device requirements change the contract. | F01, F03–07 |
| 008 | Commit intent and audit atomically. Rebuild transient connections after loss because database restore cannot restore packets. | F02–04, F06–12 |

Use the [comparative evidence and license inventory](research/INDUSTRY_COMPARISON.md) and [transport study](research/TRANSPORT_AND_PROCESSING.md). LiveKit illustrates room affinity, mediasoup isolates routers, Janus separates plugin responsibilities and Jitsi illustrates bridge relays. Replacing the existing engine would reopen moderation, SDK and transport qualification. No managed SFU dependency. Review [GStreamer LGPL and plugin terms](https://gstreamer.freedesktop.org/documentation/frequently-asked-questions/licensing.html) per binary and preserve [MediaMTX MIT notices](https://raw.githubusercontent.com/bluenviron/mediamtx/main/LICENSE) if selected. Compare cost per verified output minute, resident memory, codec rights, upstream maintenance, provenance, isolation, upgrade cadence and rollback evidence against simpler remux before adoption. Freeze actual versions, dependencies and license notices at each release. No assumption of future support from a current URL.

Extension registration requires a reviewed descriptor with stable key, major schema, min/max compatible peer version, trust class, required permissions, resource vector, platform matrix, observability units, shutdown deadline and conformance suite. Unknown required fields or no common major disable negotiation. Additive optional outputs may be ignored. Bind descriptors to approved builds. Tenant-supplied code or shell arguments never load into the SFU.

| Extension | Stable boundary and evolution test |
|---|---|
| Profile | validate and compile to effective policy, persist digest, evaluate actions. Test frozen revision and host rollback. |
| Transport | discover, reserve, open, negotiate, observe, fence, close. Reuse authorization, deterministic cancellation and counters. Require mixed clients and denial at egress. |
| Codec | Match parameters, parse dependency and refresh points, select layers, translate feedback and bound cache. Replay synthetic keyframe, loss and unsupported combinations. |
| Processor | Claim, authorize sources, renew, progress, commit manifest or fail, reconcile and erase. Kill during finalization and verify no unauthorized retry. |
| Platform adapter | Discover, request permission, capture, select route, share, stop and dispose. Test permission withdrawal and process restart on each declared host. |

Introduce side by side, canary new sessions only, drain old versions and retain readers until all retained manifests, clients and jobs can be handled. The [delivery plan](DELIVERY.md) owns sequence, tests and rollback. Existing programmable and Functions candidates are outside this design's release authority.
