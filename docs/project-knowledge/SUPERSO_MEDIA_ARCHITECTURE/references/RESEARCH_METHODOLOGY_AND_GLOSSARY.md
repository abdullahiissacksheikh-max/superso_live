# Evidence method, primary references and terminology

Research date is 13 December 2026, Africa/Nairobi. The authoritative checkout is the sole Superso implementation source. The owner’s master mission and continuation define scope. Only Markdown in this research folder is writable. Source, package archives, schemas, dashboard and earlier test records are read-only evidence. Public research requests contain public technology names and URLs.

## Evidence interpretation

| Class | What it establishes | What it leaves open |
|---|---|---|
| Registered source | Named route, handler, model, state transition or packet policy exists in the inspected working tree | Deployment, actual external/network/device success and throughput |
| Retained published artifact | Exact package hash, method/type/event surface in that published baseline | Current registry freshness, deployed Core compatibility or native device success |
| Candidate | A separate source/artifact checkpoint with its own provenance | Publication, production deployment and applicability to a different candidate |
| Historical verification | Specific test/assertion/fixture ran on its recorded candidate | New-candidate pass, omitted platforms and current live operation |
| Current research check | Read-only route/event/SDK reconciliation, arithmetic, links and source preservation | Product runtime/security/load acceptance |
| Proposed design | Interface, state, profile, node/worker/transport or future test specification | Any implemented or operational capability |
| Unknown / unresolved | Evidence is insufficient or a prior qualification failed/stopped | No inferred pass, deployment or private-room privacy guarantee |

Use exact local paths and symbols from the [source index](../SOURCE_EVIDENCE_INDEX.md). Prefer emitter/handler/model assertions over a historical “complete” heading. Existing references contain older SDK version/publication statements. Current artifact evidence takes precedence for SDK identity; a newer package does not retroactively complete physical acceptance.

RTK bulk-read was attempted in the interrupted session and required an unavailable provider key. Targeted local Python/ripgrep reading supplied the complete mission instead. No credentials were fetched. Reconciliation reused the already installed `rg`, `git`, Python standard library and existing read-only documentation checker. No new tooling, external code execution or global configuration was required. Graph/index services were unnecessary for the targeted Media surface.

## Primary public research entrypoints

These primary sources were consulted by specialists, with source-specific conclusions and dated standards in [transport](../research/TRANSPORT_AND_PROCESSING.md), [industry](../research/INDUSTRY_COMPARISON.md), [economics](../research/CAPACITY_AND_OPERATIONS.md) and [SDK interoperability](../sdk/SDK_AUDIT.md). They document public contracts, rather than inaccessible internal architectures. Mutable upstream branches are research references; any future adoption must pin its own version/build and requalify.

| Topic | Primary references |
|---|---|
| WebRTC security and media transport | [RFC8827](https://www.rfc-editor.org/rfc/rfc8827), [RFC8834](https://www.rfc-editor.org/rfc/rfc8834), [RFC8835](https://www.rfc-editor.org/rfc/rfc8835) |
| Relay and media feedback | [TURN RFC8656](https://www.rfc-editor.org/rfc/rfc8656), [audio level RFC6464](https://www.rfc-editor.org/rfc/rfc6464), [audio RFC7874](https://www.rfc-editor.org/rfc/rfc7874) |
| Codec/adaptation specifications | [video RFC7742](https://www.rfc-editor.org/rfc/rfc7742), [simulcast RFC8853](https://www.rfc-editor.org/rfc/rfc8853), [SVC dated draft](https://www.w3.org/TR/2026/WD-webrtc-svc-20260914/) |
| Encryption | [SFrame RFC9605](https://www.rfc-editor.org/rfc/rfc9605), [November2026 RFC10079 update](https://www.rfc-editor.org/rfc/rfc10079) |
| Emerging distribution and ingest | [WebTransport dated snapshot](https://www.w3.org/TR/2026/CR-webtransport-20260730/), [MOQ draft23](https://datatracker.ietf.org/doc/html/draft-ietf-moq-transport-23), [WHIP RFC9725](https://www.rfc-editor.org/rfc/rfc9725) |
| Measurements | [WebRTC statistics dated draft](https://www.w3.org/TR/2026/CRD-webrtc-stats-20261210/) |
| Passive streaming | [Apple LL-HLS](https://developer.apple.com/documentation/http-live-streaming/enabling-low-latency-http-live-streaming-hls), [Agora Media Push](https://docs.agora.io/en/realtime-media/media-push) |
| Native calling | [Apple PushKit](https://developer.apple.com/documentation/pushkit/responding-to-voip-notifications-from-pushkit), [Android Telecom](https://developer.android.com/develop/connectivity/telecom/voip-app) |
| Industry implementation concepts | [LiveKit SFU](https://docs.livekit.io/reference/internals/livekit-sfu/), [Daily participant controls](https://docs.daily.co/reference/daily-js/instance-methods/update-participant), [Twilio bandwidth policy](https://www.twilio.com/docs/video/tutorials/using-bandwidth-profile-api), [Zoom raw media](https://developers.zoom.us/docs/video-sdk/ios/raw-data/) |
| Open-source media and relay | [Pion](https://github.com/pion/webrtc), [mediasoup](https://mediasoup.org/documentation/v3/scalability/), [Janus](https://janus.conf.meetecho.com/docs/videoroom.html), [Jitsi relay](https://github.com/jitsi/jitsi-videobridge/blob/master/doc/relay.md), [coturn](https://github.com/coturn/coturn), [FFmpeg legal/build](https://www.ffmpeg.org/legal.html), [SRT](https://github.com/Haivision/srt) |
| Traffic pricing conditions | [Hetzner billing policy](https://docs.hetzner.com/cloud/billing/faq/) is an example of provider-specific billing. No actual quote or purchase assumed. |

Blocked or JavaScript-only source pages are not evidence of their invisible contents. Use the accessible official Markdown or source when available. Current normative dates and license families are research findings, not browser-conformance proof or legal approval.

## Glossary

| Term | Meaning in this blueprint |
|---|---|
| Control plane | Project, session, identity, grant, quota and administrative authority |
| Signaling plane | Authenticated SDP/ICE negotiation and connection coordination |
| Media plane | RTP/RTCP transport, crypto and forwarding |
| Processing plane | Optional bounded recording, packaging, conversion and AI feed jobs |
| Session / SFU room | Durable occurrence vs process-owned execution keyed by session and optional breakout |
| Participant / connection | Admitted session identity vs one role-specific transport; replacement semantics apply per role/room |
| Publisher / subscriber | Source sending tracks vs receive transport; a person may be both |
| Profile | Proposed versioned set of policy defaults, capped by project and evaluated on the server |
| SFU / MCU | Encoded-track forwarding vs decoded mixing/composition and re-encoding |
| ICE / STUN / TURN | Candidate connectivity checks / mapped-address and check protocol / packet relay |
| SDP / RTP / RTCP | Negotiation description / timestamped media packets / transport feedback |
| DTLS-SRTP / E2EE | Per-leg WebRTC encryption / endpoint content protection with a separate key and identity lifecycle |
| Simulcast / SVC | Multiple independently encoded versions / dependency layers within an encoding |
| Last-N | Subscription policy limiting visible/active sources; does not inherently enforce privacy |
| LL-HLS / CDN | Low-latency segment distribution / edge content delivery with its own cache and entitlement |
| Epoch / lease / drain | Ownership generation / bounded authority lifetime / stop new placements and finish or end existing work |
| Idempotency / revision / outbox | Retry identity / conflict-order authority / durable side-effect record committed with state |
| First media | Receiver observation of usable decoded audio/video, separate from join or signaling success |
| RPO / RTO | Accepted durable data loss window / target recovery duration, both owner-selected |
| Concurrent connected / publishing / subscribed | Different workload populations; registered users or DAU cannot substitute for them |
