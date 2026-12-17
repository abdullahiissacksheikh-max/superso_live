# Future acceptance specifications

These are pending implementation acceptance tests. No application, provider, browser, native media, migration, load or security execution is claimed in this research. Test authority must be granted for the named fixture and target before execution. Existing restricted or failed native harness attempts remain in their owning initiative; this specification does not authorize a retry.

## Fixture and evidence design

Use two synthetic projects A/B, two private rooms per project, a public room, host/co-host/speaker/listener/guest/nonmember, and two devices for one invited recipient. Use distinct subject and participant IDs, old and current API credentials, expired/revoked credentials and session/grant revisions. Keep clocks controllable for unit tests and record real elapsed time for transport tests. Isolate local disposable DB and media ports from shared credentials.

Each future result records candidate commit plus dirty diff/source hashes, SDK package/archive hashes and exact runtime versions, approved test network, fixture IDs, input/outcome, expected result, pass/fail/skip and reason, redacted logs, cleanup and reviewer. Use an explicit capability matrix per OS/browser/device/codec. A suite run with an omitted camera, relay or native adapter cannot pass that omitted capability.

## End-to-end and security cases

| ID | Setup / action | Observable acceptance | Relevant work |
|---|---|---|---|
| AT-01 | Existing SDK0.7.0 and new candidate call every preserved Media REST operation, signal frame and event helper under permitted actors. | Golden method/path/error compatibility; unknown optional fields do not break old clients; denied operations remain denied. | F01, F04 |
| AT-02 | Missing/invalid/expired/revoked project credentials; projectB against projectA resources. Include nested participant, breakout, telemetry and SSE. | Correct sanitized rejection, no resource metadata or packets; legitimate credentials still work. | F02 |
| AT-03 | Same-project nonmember, waiting participant and removed member request private roster/history/tracks/events/replay. Revoke an existing subscription. | No unauthorized private payload before or after revocation. Record authorized public-project disclosure separately. | F02 |
| AT-04 | Low-ranked actor changes own role, targets higher/equal rank, replays stale grant, spoofs target or supplies client user ID. | No escalation or unauthorized target change. Log safe actor/resource decision. | F02, F05 |
| AT-05 | Settings reads, signal grants, denied handshake and diagnostics use synthetic TURN/participant credentials. | Safe public configuration; no reusable relay secret or raw token in diagnostics. Expiring relay allocation and concurrent caps enforced. | F02 |
| AT-06 | Two browser/native clients join with both devices off, then mic/camera toggle cycles and permission denied/unavailable. | Subscriber audio/video remains functional where permitted, no unexpected capture, actual RTP/decoded media follows effective state, denied intent reverts visibly. | F03 |
| AT-07 | Add screen, stop and restart it on the same publisher peer; switch camera/device; unplug device. | Valid SDP direction handling, accurate source identity, no ghost screen or leaked capture. User receives actionable recovery. | F03 |
| AT-08 | Join → disconnect → reconnect → leave → rejoin; refresh; newer same-role connection supersedes old; stale close callback arrives. | Same authorized participant policy, one live connection per role/room, stale callbacks cannot remove replacement, timers/tracks/listeners released on leave. | F03 |
| AT-09 | Delay/lose/reorder events and control responses while concurrently granting/revoking moderation or moving breakouts. | Snapshot/revision convergence, latest authority wins, no packet leak across rooms; rejected optimistic UI resets. | F03–F05 |
| AT-10 | Invite recipient on two devices; accept both, late cancel, decline, busy, timeout, missed, duplicate and delayed push. | One acceptance winner per recipient, correct durable outcomes, dismissed losing rings and no join from expired invitation. Other group recipients keep independent states. | F06 |
| AT-11 | Supported iOS/Android locked/background/terminated app, call interruption, Bluetooth/headset, notification denied and native back/foreground transitions. | Native call policy respected, capture/disposal correct, no promised receipt when OS prevents it. Every claimed OS adapter has device evidence. | F06 |
| AT-12 | Lobby/admit/ban, temporary speaker expiry, host return vs succession race, breakout close/return and session end. | Server rank and roster enforced, attendance intervals correct, no orphan peers, ended room refuses join. | F05 |
| AT-13 | End-user logout/disable, participant proof expiry, waiting/admission change and kick during active stream and reconnect. | Fresh authority required for resume; existing delivery stops within approved bound. Retain legacy semantics explicitly where current baseline differs. | F02–F05 |
| AT-14 | Record with absent consent, late joiner opt-out, consent withdrawal, encrypted profile and worker crash/finalization failure. | Start denied or paused according to approved policy, visible recording state, bounded retry, restricted partial files, playable output only at ready. | F09 |
| AT-15 | Delete artifact/job, concurrent retry, replay URL expiry and loss of entitlement; inspect derivatives/caches/manifests. | Tombstone prevents recreation; reads denied; all active derivatives removed, backups expire on approved retention schedule. | F09, F10 |
| AT-16 | Passive viewer switches to stage and back; reactions/comments have capture/playback timestamps; origin/worker fails. | No double audio or count, authorized transition, measured delay, honest unavailable state and recovery. Existing panel continues if independent. | F10 |
| AT-17 | Node/signal/TURN restart, control DB unavailable, stale placement owner, two coordinators and join during drain. | No split authority; bounded stale grants, visible reconnect, placement only under live lease and new rooms avoid draining node. | F08, F11 |
| AT-18 | Duplicate accounting intervals, crashed reservations, retry storms, malicious bitrate/track count and noisy neighboring project. | Enforced resource ceilings, reconciled units, bounded queue/CPU/memory and unaffected authorized traffic within measured SLO. | F07–F11 |
| AT-19 | E2EE proposal with member removal/device replacement, unsupported client, altered key messages and compromised intermediary fixture. | No silent downgrade; old member cannot decrypt new epoch; intermediary cannot recover content; declared trusted processors match policy. | F12 |
| AT-20 | Independent fresh coding agent receives only exact official skill/package and supported profile requirements. | Discovers real methods, handles errors/disposal, identifies OS requirements, uses trusted backend for privileged operations and does not invent room/call/CDN APIs. | F04, F06 |

## Reliability fault matrix

| Fault | Owner / signal | Expected recovery and evidence |
|---|---|---|
| Slow setup or no candidate pair | Client deadline and ICE stats | One bounded attempt; useful retry/network message. Time out without reporting connected. |
| Network loss / mobile handover | Client connection controller | Cancel old retry generation, refresh policy, ICE restart or rebuild once; show first decoded media after recovery. |
| Browser refresh / app foreground | SDK adapter + Auth + Media authority | Restore only scoped identity; reconcile membership and role; explicitly reacquire permitted devices. |
| Host missing / participant grace expiry | Core lifecycle service | Existing timeout applies until new succession policy is approved. Race return/timeout atomically. |
| Signaling lost while RTP survives | Client + signal service | Mark control degraded; reconnect/reconcile without assuming policy survived; bound stale authorization. |
| SFU process dies | Placement authority and clients | Media stops, new placement renegotiates. Report interruption duration and lost frames; no continuity claim from DB restore. |
| TURN unavailable | ICE controller and authorized relay pool | Attempt permitted alternatives within deadline; expose network restriction if none succeeds. |
| Duplicate/out-of-order intent | Core idempotency/revision and client generation | Return canonical decision; stale callback cannot reopen media or obsolete modal state. |
| Session ended or permission revoked | Core and SFU | Session end closes all transport/retries/capture. A scoped revocation closes only the affected capture/publication/subscription intent and suppresses its packets within the approved window; other permitted receive-only paths may continue. |
| Storage/encoder/model outage | Job controller | Partial/failed optional output, queue budget enforced, interactive forwarding maintained. |

## Proposed measurable qualification envelope

The following are **candidate engineering targets**, subject to owner workload and UX approval. They are neither measurements nor guarantees. Report distributions and worst cases, sample count, bandwidth/path mix, device matrix, room shapes and network impairment. Each accepted target must name its tested envelope.

| Measure | Candidate target and workload condition | Evidence method |
|---|---|---|
| Join to first decoded media | ≥99% of admitted attempts ≤5s on stable qualified broadband, permitted devices and warm service; separate TURN and cold start | Monotonic timestamps at request, admission, ICE connected and first decoded frame/audio. Include failed joins in success denominator. |
| Reconnect | p95 ≤8s after connectivity is restored on the tested path | Impair network, record restored reachability and decoded media; distinguish terminal rejection. |
| Grant revocation | p99 ≤1s from committed restriction to last disallowed forwarded packet on healthy control path | Correlate server revision and packet observation. State separate behavior under partition and lease expiry. |
| Audio quality | Publish loss/jitter/RTT and concealment; candidate target ≤1% residual packet loss for the tested stable path | Receiver stats and listening fixtures. RTP counter alone cannot prove intelligibility. |
| Subscriber scale | Sustained tested target from capacity model plus 30% available network/CPU headroom | Mixed rooms and longest approved soak; all relevant track/relay patterns. |
| Cleanup | No owned live peer/capture/retry/listener after terminal leave; candidate sweep target ≤30s for bounded abandoned resources | Heap/FD/socket/room snapshots before/after repeated lifecycle and forced close; document intentional DB history. |
| Processing | Candidate finalization p95 ≤2×recorded duration after stop for approved layout/codec | Validate playable duration, timestamp continuity, A/V sync, partial states and worker backlog. |
| Metering | Candidate ≤1% reconciliation difference over known-duration/byte fixtures, with exact duplicate suppression | Compare source intervals and server records; separate wire/SFU/CDN bytes and rounding policy. |

## Load and interoperability plan

Use increasing concurrent users 10, 100, 1,000, 10,000 only after the previous stage is safe and resources approved. Run pair calls, groups, meetings, teacher broadcasts, audio stages, passive distribution, recording and TURN as separate scenarios before mixtures. Track active publishers/subscribers and room sizes. Increase ramp and join churn independently from steady-state streams. Record actual NIC throughput, CPU by goroutine/process, GC, RSS, packet queue/drop, socket/FD counts, event loop/signaling latency and room authority. Stop at predefined safe thresholds; do not infer capacity from a marketed port speed.

Run Chrome/Edge/Firefox/Safari and supported native Flutter/iOS/Android versions against matching and mixed clients, with Opus/VP8/H.264 baseline capability checks. VP9/AV1, simulcast/SVC, screen extensions, hardware encode and encoded E2EE transforms each require their own negotiated and decoded-media evidence. Do not make version-independent compatibility promises from standards alone.

Qualification must include actual direct UDP and TURN/UDP/TCP/TLS paths, IPv4/IPv6 where supported, restrictive enterprise network, high RTT/loss, Wi-Fi/cellular transition, device permissions and autoplay/gesture constraints. Browser-only mocks, simulator-only capture and local Pion fixtures remain narrower evidence.

Use an independent reviewer for fixture intent, provenance, negative cases and observed packets before promotion. Save failures with their exact candidate and do not silently rerun on a different implementation.
