# Capacity, economics and operating envelopes

## Inputs and units

Registered users are identities. DAU counts distinct active users per day. Neither is a bandwidth input without session-duration and concurrency distributions. Let C be simultaneous connected participants, P active publishers, S subscribers and R simultaneous rooms. Many users belong to both P and S, and a receive-only user still costs ICE/DTLS, RTCP and signaling state. Count actual subscribed tracks. C alone cannot predict capacity.

All figures below are **illustrative planning assumptions**, independent of advertised capacity or historical test counts. Use decimal Mbps and GB. Let audio payload be 0.05 Mbps, camera plus audio 1.55 Mbps, all continuously transmitting. Multiply by 1.15 for illustrative packet overhead. It is a placeholder: 20 ms audio at low bitrate can have a much larger header fraction, and loss recovery, tunneling, TCP fallback and packet sizes alter it. An IP-layer capture or directional byte counters calibrate this factor. Reserve 30% throughput headroom separately. VBR screen sharing and simultaneous keyframes need a burst test beyond either constant.

For sender i with emitted layers l and receiver j selecting at most one simulcast layer per track, ingress I = 1.15 × Σ emitted layer bitrates. Egress O = 1.15 × Σ bitrate selected for each authorized sender–receiver pair. Sum over rooms. A full mesh of SFU subscriptions to equal-rate tracks has P × (P−1) recipient copies if everyone publishes. Last-N video, self-exclusion, active-receiver counts and independent audio subscriptions change the sum. Relay, bridge replication, capture workers and CDN are separate legs. Each direction must fit its own port and transit budget. For full duplex, required directional capacity = max(I,O)/0.70. For an aggregate shared limit use (I+O)/0.70. Outbound GB = O × 0.45 × hours at that sustained workload.

## Example peak workload per room

AV denotes the single combined 1.55 Mbps example. Fractions below rounded after computation. A receive subscription means audio and video together unless specified. The large-meeting and interactive-stage rows describe **proposed selective-subscription graphs**. The current SFU attaches every other participant’s permitted tracks to subscribers. Its full-fan-out alternatives are calculated below. Layer selection and selective subscriptions require future implementation and qualification.

| Profile and participant graph | In Mbps | Out Mbps | Out GB/hour |
|---|---:|---:|---:|
| Two people, two-way voice | 0.115 | 0.115 | 0.052 |
| Two people, two-way AV | 3.565 | 3.565 | 1.604 |
| Four-way AV, each receives three | 7.130 | 21.390 | 9.626 |
| Ten-way meeting, each receives nine | 17.825 | 160.425 | 72.191 |
| 100-person meeting, eight publishers each receive seven and 92 viewers each receive four | 14.260 | 755.780 | 340.101 |
| 100-person classroom, one teacher AV, 99 receive teacher | 1.783 | 176.468 | 79.410 |
| 1,000-person interactive event, four hosts each receive three, 996 viewers receive one host | 7.130 | 1,796.760 | 808.542 |
| 100-person voice room, five speakers hear four others, 95 listeners hear five | 0.288 | 28.463 | 12.808 |

In the meeting example the 92 viewers receive four complete AV subscriptions. If they must hear all eight speakers, add four audio-only feeds per viewer: 92 × 4 × 0.05 × 1.15 = 21.16 Mbps. Camera-off joins, pauses and silence suppression change actual usage. For passive CDN viewing at 1.5 Mbps, 996 viewers consume 672.3 GB payload per hour at the edges. Add audio if excluded from that rendition, packaging overhead and retransmits separately. The SFU needs only host interaction plus its worker subscriptions. Origin load depends on cache fills per rendition/edge and playlist request handling; CDN viewer delivery is still charged. A hypothetical 100,000 passive viewers consume 67,500 GB of 1.5 Mbps payload each hour.

## Concurrent room sensitivity

Below all users are in **separate two-way AV calls**. Daily workload assumption is four hours at these sustained levels and zero for the remaining hours, 30 days. Real forecasts integrate the time series and account for seasonality and peaks.

| C | R | P / S | In Mbps | Out Mbps | Required full-duplex directional Mbps | 120 h outbound GB |
|---:|---:|---:|---:|---:|---:|---:|
| 10 | 5 | 10 / 10 | 17.825 | 17.825 | 25.464 | 962.55 |
| 100 | 50 | 100 / 100 | 178.25 | 178.25 | 254.643 | 9,625.5 |
| 1,000 | 500 | 1,000 / 1,000 | 1,782.5 | 1,782.5 | 2,546.429 | 96,255 |
| 10,000 | 5,000 | 10,000 / 10,000 | 17,825 | 17,825 | 25,464.286 | 962,550 |

For 1,000 users in 100 ten-way meetings forwarding every other participant, peak egress is 16,042.5 Mbps. The same number of connected people in pairs yields 1,782.5 Mbps. Scaling room count separately from maximum room fan-out reveals the hot-room limit.

**TURN.** With separate relay/SFU nodes and symmetric fraction f of upstream and downstream bytes relayed, TURN ingress ≈ f(I+O) and TURN egress ≈ f(I+O). SFU bandwidth stays I and O. Separate the client-facing and SFU-facing legs when estimating Internet versus internal transit. For 100 paired users at f=0.30, TURN handles about 106.95 Mbps in and 106.95 out. A provider charging all egress from both nodes could meter 178.25 + 106.95 = 285.20 Mbps outbound; included internal traffic changes this. Co-located relay costs socket, crypto where applicable and CPU even when interprocess packets remain local. Always test 0%, representative and 100% relay.

**Recording.** One 2.5 Mbps composite for two hours is 2.25 GB payload. Ten raw AV tracks captured at the assumed compressed 1.55 Mbps each for two hours are 13.95 GB before mux overhead, derivatives and replicas. Uncompressed raw frames have a different and substantially higher storage model. Monthly retained storage = jobs/day × hours/job × bitrate × 0.45 × retention days × replica factor plus thumbnails/manifests. Measure real-time factor by rendition and layout. Bound concurrent workers so real-time factor under peak stays below one processing second per media second with a selected reserve.

**CPU and memory.** Estimate packets/sec per stream as payload bps/(8 × mean RTP payload bytes), measuring audio and video separately. Sum packet-copy fan-out and inbound decryption/outbound encryption. A calibrated CPU model is baseline + ingress pps × measured CPU-seconds/packet + egress pps × measured CPU-seconds/copy + signaling setup rate × CPU-seconds/setup + relay/codec worker CPU when colocated. Divide total CPU-seconds/second by target core utilization. Memory model is baseline RSS + per-room overhead + actual publisher/subscriber peer connections × measured bytes/connection + tracks × track buffers + retransmit caches + bounded worker queues. Derive coefficients from a load sweep with heap/RSS/GC/queue profiles. No defensible Superso CPU, RAM or max-user number exists until this is measured.

**Monthly cost.** Sum node and backup charges, public IPs, max(0, metered GB − included GB) × overage tariff per billing region, CDN egress, requests, storage GB-month, recording compute hours, inter-region transfers, observability and staff/on-call. Avoid billing included egress twice. Fictional example only: at 9,625.5 GB, 5,000 GB included, 0.02 currency units/GB incremental, and 100 units fixed, the compute-and-traffic subtotal is 192.51 units/month. Compare under the same quality, loss and failover target. A provider can differ by zone, endpoint and overage rounding; acquire a dated regional quote and fair-use/UDP/DDoS limits before purchase. [Example provider billing policy](https://docs.hetzner.com/cloud/billing/faq/)

## Cross-profile concurrency calculation

Reconciliation on 13 December 2026 recomputed the examples with decimal arithmetic. The next table applies the same payload and overhead assumptions to each requested concurrency level. Round to three decimals with half-up rounding after calculation. Each row is a whole workload across R rooms, not a claim that C users fit on one machine. The monthly outbound column assumes exactly 120 occupied hours. Obtain actual concurrency distributions before forecasting a bill.

For pair audio/AV, group video and small meetings use rooms of 2, 2, 5 and 10 people respectively, forwarding every other participant. For a large meeting use at most 100 people per room, eight publishers hearing seven others and each audience member receiving four AV sources. Classroom rooms contain at most 100 people with one AV teacher. Interactive rooms contain at most 1,000 people with four AV hosts hearing each other and each viewer receiving one selected host. Audio rooms contain at most 100 people, five 0.05 Mbps speakers hearing four others and listeners hearing all five. The C=10 rows for larger profiles use one partially occupied room. The large-meeting and interactive-stage rows use proposed viewer track selection and must not be used as estimates of the current SFU’s all-track subscription graph. Their current-source alternatives follow the table. P counts publishers and S counts receive peers, normally C in these examples except classrooms where S=C−R. An AV subscription combines camera and audio; the large-meeting extra-audio caveat above still applies.

| Profile | C | R | P | In Mbps | Out Mbps | Out GB / 120 h |
|---|---:|---:|---:|---:|---:|---:|
| Pair voice | 10 | 5 | 10 | 0.575 | 0.575 | 31.050 |
| Pair voice | 100 | 50 | 100 | 5.750 | 5.750 | 310.500 |
| Pair voice | 1,000 | 500 | 1,000 | 57.500 | 57.500 | 3,105.000 |
| Pair voice | 10,000 | 5,000 | 10,000 | 575.000 | 575.000 | 31,050.000 |
| Pair AV | 10 | 5 | 10 | 17.825 | 17.825 | 962.550 |
| Pair AV | 100 | 50 | 100 | 178.250 | 178.250 | 9,625.500 |
| Pair AV | 1,000 | 500 | 1,000 | 1,782.500 | 1,782.500 | 96,255.000 |
| Pair AV | 10,000 | 5,000 | 10,000 | 17,825.000 | 17,825.000 | 962,550.000 |
| Five-way AV | 10 | 2 | 10 | 17.825 | 71.300 | 3,850.200 |
| Five-way AV | 100 | 20 | 100 | 178.250 | 713.000 | 38,502.000 |
| Five-way AV | 1,000 | 200 | 1,000 | 1,782.500 | 7,130.000 | 385,020.000 |
| Five-way AV | 10,000 | 2,000 | 10,000 | 17,825.000 | 71,300.000 | 3,850,200.000 |
| Ten-way meeting | 10 | 1 | 10 | 17.825 | 160.425 | 8,662.950 |
| Ten-way meeting | 100 | 10 | 100 | 178.250 | 1,604.250 | 86,629.500 |
| Ten-way meeting | 1,000 | 100 | 1,000 | 1,782.500 | 16,042.500 | 866,295.000 |
| Ten-way meeting | 10,000 | 1,000 | 10,000 | 17,825.000 | 160,425.000 | 8,662,950.000 |
| Large meeting | 10 | 1 | 8 | 14.260 | 114.080 | 6,160.320 |
| Large meeting | 100 | 1 | 8 | 14.260 | 755.780 | 40,812.120 |
| Large meeting | 1,000 | 10 | 80 | 142.600 | 7,557.800 | 408,121.200 |
| Large meeting | 10,000 | 100 | 800 | 1,426.000 | 75,578.000 | 4,081,212.000 |
| Classroom | 10 | 1 | 1 | 1.783 | 16.043 | 866.295 |
| Classroom | 100 | 1 | 1 | 1.783 | 176.468 | 9,529.245 |
| Classroom | 1,000 | 10 | 10 | 17.825 | 1,764.675 | 95,292.450 |
| Classroom | 10,000 | 100 | 100 | 178.250 | 17,646.750 | 952,924.500 |
| Interactive stage | 10 | 1 | 4 | 7.130 | 32.085 | 1,732.590 |
| Interactive stage | 100 | 1 | 4 | 7.130 | 192.510 | 10,395.540 |
| Interactive stage | 1,000 | 1 | 4 | 7.130 | 1,796.760 | 97,025.040 |
| Interactive stage | 10,000 | 10 | 40 | 71.300 | 17,967.600 | 970,250.400 |
| Audio room | 10 | 1 | 5 | 0.288 | 2.588 | 139.725 |
| Audio room | 100 | 1 | 5 | 0.288 | 28.463 | 1,536.975 |
| Audio room | 1,000 | 10 | 50 | 2.875 | 284.625 | 15,369.750 |
| Audio room | 10,000 | 100 | 500 | 28.750 | 2,846.250 | 153,697.500 |

### Current full-fan-out alternatives

The source graph attaches each publisher’s tracks to every other admitted subscriber. At equal combined AV bitrate b, p publishers and n receive-capable participants per room, copies=p×(n−1) and O=1.15×b×p×(n−1). This assumes every publisher also receives and excludes only each publisher’s own track. It still assumes effective forwarding permissions allow these tracks. The proposed selective graphs above reduce viewer subscriptions and are future optimization scenarios. They do not describe current selective delivery.

| Workload | C | R | Current full-fan-out Out Mbps | Current Out GB / 120 h | Proposed selective Out Mbps |
|---|---:|---:|---:|---:|---:|
| Eight-publisher large meeting | 10 | 1 | 128.340 | 6,930.360 | 114.080 |
| Eight-publisher large meeting | 100 | 1 | 1,411.740 | 76,233.960 | 755.780 |
| Eight-publisher large meeting | 1,000 | 10 | 14,117.400 | 762,339.600 | 7,557.800 |
| Eight-publisher large meeting | 10,000 | 100 | 141,174.000 | 7,623,396.000 | 75,578.000 |
| Four-host interactive stage | 10 | 1 | 64.170 | 3,465.180 | 32.085 |
| Four-host interactive stage | 100 | 1 | 705.870 | 38,116.980 | 192.510 |
| Four-host interactive stage | 1,000 | 1 | 7,122.870 | 384,634.980 | 1,796.760 |
| Four-host interactive stage | 10,000 | 10 | 71,228.700 | 3,846,349.800 | 17,967.600 |

For the 100-person meeting, p=8, n=100, b=1.55 gives 1,411.740 Mbps egress and 635.283 GB/hour. For the 1,000-person interactive stage, p=4 and n=1,000 gives 7,122.870 Mbps and 3,205.292 GB/hour after half-up rounding. Ingress is unchanged between full and selective graphs. Headroom, TURN, recording workers, burst traffic and transit costs must be added to whichever graph is actually implemented. These are mathematical projections of source forwarding behavior, without measured throughput evidence. [Current forwarding source](../../../../backend/internal/modules/media/engine/room.go)

All SFU data columns retain their traffic when clients use TURN. For paired AV at relay fraction f, the additional relay node has ingress and egress each f×(I+O). At 30% relay, 10/100/1,000/10,000 users therefore need 10.695/106.950/1,069.500/10,695.000 Mbps in each TURN direction. At 100% relay the same levels need 35.650/356.500/3,565.000/35,650.000 Mbps per direction. Apply 30% headroom after summing node legs. Co-location and private-network billing affect transit costs, but neither removes packet processing or socket allocation cost. With different upstream and downstream relay fractions use f_up×I + f_down×O, rather than a user-average relay percentage.

Recording one 2.5 Mbps composite per ten-person meeting at these C values requires 1/10/100/1,000 concurrent recording jobs and adds 1.125/11.250/112.500/1,125.000 GB of payload each occupied hour. That is 135/1,350/13,500/135,000 GB for 120 recording hours before replica/retention policy, derived artifacts and mux overhead. Its worker subscriptions add SFU egress separately. Receiving all ten AV tracks per meeting adds 17.825 Mbps per job under these transport assumptions; worker output and storage transfer are different legs. Worker CPU is unknown until the exact codec, layout and hardware are measured. A recording count cannot be converted into a guaranteed core count.

Reproduction uses the formulae above. For each room n with p publishers, I=1.15×p×b; O=1.15×copies×b. Full forwarding gives copies=n(n−1). Large meetings give p(p−1)+(n−p)×min(4,p), classrooms n−1, interactive stages p(p−1)+(n−p), and audio rooms p(p−1)+(n−p)×p. Sum all rooms, then monthly GB=O×0.45×120. These are arithmetic checks only. No load generator, SFU, container, provider or network qualification ran during this research.

## Operating stages and failure containment

| Stage | Placement and decision trigger | Resilience and operational checks |
|---|---|---|
| Existing host | Historical runbook inventory lists 8 vCPU and 23 GiB. Resource availability, competing services, port behavior and real RTC delivery must be qualified independently. Treat as a limited pilot only after approval and measured headroom | Hard admission limits and traffic budget; monitor core API/DB latency under mixed load; cut media admission first under contention. Shared host failure affects unrelated services. No present Production capacity was inspected. [Historical inventory](../../../operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) |
| Dedicated Media resources | Isolate SFU and bounded TURN traffic when CPU scheduling, PPS, relay need or egress harms Core. Compare shared VPS steal and noisy neighbor variance against dedicated vCPU or bare metal on measured p95/p99; dedicated hardware may leave idle capacity | Qualify advertised IP behind NAT, UDP range, UDP/TCP/TLS fallback, allocation expiry, packet drops and NIC limits. Public TLS/WSS success proves only signaling. TURN credentials must expire and be revocable operationally. [ICE configuration source](../../../../backend/internal/modules/media/engine/sfu.go) · [TURN reference](https://www.rfc-editor.org/info/rfc8656/) |
| Multi-node single region | Separate Core/DB, media nodes, optional processing, object storage and independent encrypted backup. Functions uses a different workload/isolation model; SFU forwarding does not require KVM or Firecracker | Authenticate internal placement, worker and storage calls with distinct identities. Pin each room to node+epoch, lease ownership, place new rooms by reserved egress, PPS and connections. Admit only if spare capacity remains after one node loss. Expand vertically for an oversized room, horizontally for independent rooms |
| Multi-region | Choose home region from latency probes, policy/residency and measured spare capacity. Replicate minimal locator/epoch state. Start one interactive room per owner node; use CDN passive edges. Cascade only on measured hot-room/inter-region constraint | Drain by refusing new placements and allowing existing media to finish. On failure fence former owner and reauthorize/reconnect devices to a fresh node; live SRTP/decoder state cannot be restored from SQL. Document interruption time. Budget cross-region link and enforce revocation across every relay |

For node count n with equal usable capacity U after headroom, require peak demand ≤ (n−1)U for single-node fault tolerance, while each individual room must fit a surviving node. CPU, PPS, memory and ports must pass independently. Apply region failure budgets separately. A capacity model cannot guarantee continuity when every participant's transport terminates on the lost node.

A reconciler should expire dangling presence, leases and abandoned recordings. Durable recovery covers policy, audit, room metadata, recording job state, artifact index, encryption-key references and stored media subject to retention. Restore database and objects to a disposable tenant and verify owner access, deletion tombstones and job idempotency. Backups need a separate failure domain, controlled decryption and owner-selected RPO/RTO. In-flight conversation is transient. An authorized operator may restore metadata and invite clients to reconnect; no historical session should silently return as live.

## Future performance acceptance

1. Freeze candidate hash, topology, device/client versions, stream codec/resolution/bitrate/framerate, loss/jitter/RTT, relay fractions, sender count, tracks received and room graphs above. Preflight synthetic fixtures, egress budget and isolated network. Owner approves load budget and stop triggers before execution.
2. Independently verify audio/video packets and decoded frames at the receiver. Check audio continuity, lip sync, scene-change/keyframe recovery and switch to audio-only. Track join-to-first-media and reconnect-to-playback p50/p95/p99 by profile and region. Use physical devices for thermal, background and power claims. [W3C stats definitions](https://www.w3.org/TR/webrtc-stats/)
3. Ramp rooms and then separately ramp one hot room. Test relay-only and direct ICE, camera/screen churn, mass join, host loss, node drain/failover, packet loss bursts and 24-hour steady state. Validate that recording saturation or broken storage cannot starve RTP forwarding. Do not extrapolate by multiplying a single-node happy path.
4. Correlate accepted sessions with actual bytes/packets, selected ICE pair and transport type, jitter, RTT, packet loss and jitter-buffer delay deltas, frames decoded/dropped, freezes, keyframe request rate and audio concealment. Sample SFU CPU/core, sustained PPS/directional NIC, socket drops, heap slope, GC pauses, duplicate allocations, room skew, worker lag and per-tenant accounting. Use pseudonymous room/session correlation for a bounded retention period, never full SDP/IPs in customer charts. Keep missing data distinct from zero.
5. Suggested pilot targets for owner approval: ≥99% admitted sessions reach decodable media within 5 s on the signed-off reference network, p95 rejoin-to-media ≤8 s on a restored path, reserved CPU/NIC headroom ≥30% per direction after steady state, zero unauthorized deliveries and bounded memory growth. Report sample sizes, confidence intervals, device/network strata and every failed case. Set separate SLOs for passive live delay, geography and loss profiles. Require metrics and budgets to be signed before a run; these figures are **proposals, not test results**.
6. Deliver raw fixture definitions, time series, costs, failover timeline, test limitations and recommended admission envelope with headroom. Independent reviewer recomputes rates from counters and checks adverse strata. Staging → owner release decision → separately authorized Production. No load test, provider purchase or Production probe was performed for this research.
