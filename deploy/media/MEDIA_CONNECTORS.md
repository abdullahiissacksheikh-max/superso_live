# Local transport qualification

These adapters require a guest-enabled live main room with normal guest publishing rights, no waiting room or announced encryption keys, and placement on the process handling the connector. The application applies the room admission and publish policies. External media is never implicitly granted recording rights.

## Reproducible fixture

Use a disposable isolated PostgreSQL database provisioned for the Media harness. The harness runs migrations on that database. Use a clean environment containing only PATH, HOME, a writable temporary directory, offline Go cache settings and MEDIA_TEST_DATABASE_URL. Install Go 1.25, MediaMTX 1.22 and FFmpeg with libx264, AAC, concat, RTMP, VP8 and Opus. Run from backend.

```sh
go test -race -count=1 -timeout 3m -run 'TestRtmpLiveIntegration|TestLocalSIP' -v ./internal/modules/media/tests
```

Require explicit test PASS for each named test. A skipped port, missing executable or missing database is an incomplete qualification. Keep output private. The fixture uses synthetic stream keys, selects loopback UDP ports dynamically and requires loopback TCP 19352. Check that the new guest has fresh consent following reconnect. Confirm that an expired key cannot start room tracks. For SIP require both decoded tones and a confirmed BYE, plus refusal, busy, timeout, cancellation, lost acknowledgement and remote termination cases.

## Controlled integration

For an already approved isolated API configure MEDIA_RTMP_PULL_PORT=19352 and MEDIA_RTMP_WEBHOOK_SECRET via the authorized environment. Run MediaMTX in a disposable working directory with local/rtmp/rtmp-notify.sh at its relative path, RTMP_WEBHOOK_URL set to the isolated API origin and RTMP_WEBHOOK_SECRET matching the API. Use the adjacent YAML. Require a single-user isolated host or network namespace. This template trusts loopback. The private publish hook verifies the registered source key before admission to Superso. MediaMTX accepts a syntactically matching local publish before the hook runs. It does not provide public edge admission. Keep it inaccessible externally. Use a trusted local publisher with a live video plus audio stream. FFmpeg reads the URL through stdin. Protect stream keys as credentials in the local publisher and gateway. End the publisher before rotating or deleting a key. Enforce upstream connection and compute limits. Never expose credentials in receipts.

For SIP use only provider local-sip, MEDIA_SIP_TEST_PORT set to the isolated test gateway UDP port and MEDIA_SIP_CARRIER_PROJECTS limited to the disposable fixture project. Only the fictional North American 555-0100 to 555-0199 range is accepted. Offer and answer require local IPv4, sendrecv, Opus at 48 kHz, two channels, RTP payload type 111. Each speaking room participant must grant sip_audio explicitly. The gateway receives separate SSRCs and must mix them. A SIP participant is a new guest and needs its own recording consent. Confirm any local hangup at the gateway. Failed teardown is not an acknowledged hangup. This profile has no paid carrier, registration, public SIP listener, public RTMP endpoint, TLS termination, NAT negotiation, vendor call-control implementation or cloud deployment. Select and qualify those separately.

## Pre-publish authorization

Use MediaMTX HTTP authorization before accepting any external publisher. In the isolated edge configuration keep overridePublisher false, the existing live path restriction and the online/offline hooks. Replace the local internal-user block with the following settings. The loopback address is an example for an operator-provisioned private authorization proxy.

```yaml
authMethod: http
authHTTPAddress: http://127.0.0.1:19353/internal/rtmp/authorize
authHTTPExclude: []
```

Restrict the proxy to MediaMTX using a dedicated network namespace and process controls. Deny general loopback users. Forward only that POST to the private API over an authenticated channel. Strip incoming authentication headers and inject X-Rtmp-Secret from the private hook secret at the trusted proxy. Preserve the MediaMTX JSON body including its observed IP. Disable request-body, stream-path and upstream debug logging. Never put the secret in a URL or pass a caller-supplied IP through an untrusted proxy. Never expose the authorization or webhook endpoints at the public ingress.

HTTP 204 grants one decision. Any other status must fail closed. The edge accepts the canonical live path and a current stream key only for an active project's live, unlocked, unencrypted guest room. The local read action is limited to the co-located reader during a claimed pull. The publish callback still needs an atomic claim and ordinary guest authorization. Key regeneration invalidates the old path. TestRtmpLiveIntegration exercises both publish/read pairs over real MediaMTX, a temporary private proxy, tenant state, announced keys, stale credentials and a reconnect. Public RTMPS termination, external publisher identity, outage drills and remote transport remain separate.

## Carrier accounting

A project-row lock serializes Africa's Talking call attempts. The post-lock database clock and committed ledger enforce five attempts per session and thirty per project per rolling hour, including ended or failed legs. Callback updates cannot reopen terminal legs, reassign existing carrier identities or substitute ambiguous references. Duration is based on connection time. These observations are local accounting, not a bill or proof of remote hangup. Live dialing remains disabled without verified carrier teardown. Require a provider-supported disconnect operation, authoritative terminal event and charge reconciliation before any separate paid qualification.

## Local SIP dialog qualification

Echo the exact Via and From on responses, the original To with an optional single tag on establishment, and the same To thereafter. Use one header per name and the exact Call-ID, CSeq and body length. The connected loopback socket fixes the peer. A remote BYE must address the offered room contact and reverse the established From and To. Repeated BYEs retain a single transaction branch. A cancellation racing an accepted INVITE still requires an ACK and confirmed BYE. A CANCEL receipt alone cannot settle a leg. The adapter closes both audio pumps before reporting completion.

Run TestLocalSIPAudio and TestLocalSIPTerminal under the race detector. Require ringing before decline, both crossed and retry-bye cases, and the existing positive and negative teardown cases. These observations cover a restricted direct gateway profile. They establish no paid-carrier interoperability or billing result.

## Private outbound RTMP

The host of a live unlocked main room can authorize the existing policy-filtered SFU feed for a dedicated local receiver. The receiver must be a trusted process in the same isolated network namespace. The encoder always publishes H.264 and AAC to `rtmp://127.0.0.1:<port>/relay/program`. There is no arbitrary target, public listener, stream key in the process arguments, direct Internet output or automatic retry.

Pin one canonical project UUID in MEDIA_RTMP_PUSH_PROJECT and one session UUID in MEDIA_RTMP_PUSH_SESSION. Set MEDIA_RTMP_PUSH_PORT to an unprivileged port distinct from the ingest port. Set MEDIA_RTMP_PUSH_TTL_SEC to a positive integer up to 3600. Without all four settings the permission is disabled. Isolate the namespace from other local users and prevent external egress.

After publishing the camera and microphone, the authenticated current host supplies both user and participant proofs on the existing consent PUT. Include `rtmp_push`, `live_audio` and `live_camera` in a granted scope. SDK consumers can use the existing string list. Saving scope replaces the previous consent, so include any still-authorized recording permissions explicitly. Delegated grants, ordinary HLS permission alone, guests and other participants cannot initiate output. A successful grant starts the encoder but does not guarantee receiver acceptance. If startup fails after the grant, the conflict response reports the saved consent and a fresh request is required.

Local withdrawal or replacement synchronously stops and reaps that host's encoder. Changing tracks, authorization loss, database failure, encryption or session closure also end delivery. The periodic authorization check runs once per second with a one-second query budget. Do not treat prior media already delivered to a receiver as retractable. Expiry requires a fresh grant. No room recording artifact is created by this connector.

In the disposable database harness run TestRTMPHostPush, TestRtmpLiveIntegration and TestLiveHLSHostRenditions with the race detector. Require independent FFmpeg receiver decoding of the test tone and moving pattern, closure on withdrawal, lifetime expiry and archive, and the existing ingest and HLS cases. For kill recovery run TestActiveCaptureProcessRecovery and TestCaptureProcessRecovery. The active test kills a Media server process, starts a fresh process, decodes the partial recording from Storage, waits for real placement expiry and verifies new WebRTC delivery. This is a local process drill with durable PostgreSQL and filesystem storage. It does not simulate a host or disk failure.

## Private inbound SIP

This optional direct gateway profile supports one call at a time. It binds a connected IPv4 UDP socket on 127.0.0.1 only. Leave MEDIA_SIP_INBOUND_PORT unset to disable it. On an isolated test API, pin all of the following before starting.

| Setting | Requirement |
| --- | --- |
| MEDIA_SIP_INBOUND_PORT | Distinct unprivileged local port |
| MEDIA_SIP_TEST_PORT | Fixed loopback gateway peer port |
| MEDIA_SIP_INBOUND_PROJECT | Project UUID listed in MEDIA_SIP_CARRIER_PROJECTS |
| MEDIA_SIP_INBOUND_SESSION | Session UUID inside that project |
| MEDIA_SIP_INBOUND_PUBLIC_KEY | Gateway Ed25519 public key in unpadded base64url |

Keep the gateway signing key outside the API. Enforce namespace isolation and bind the gateway to its configured peer port. The profile uses a single fictional test caller and no general dial plan. Invalid configuration prevents startup. The active authenticated host supplies both user and participant proofs and grants `sip_inbound` on the existing consent endpoint after joining. No permission is armed by default or restored from a previous process. Any new decision from that host stops the current call. A participant must separately grant `sip_audio` for their audio to leave the room. A recording grant alone conveys neither permission.

The canonical packet builder is in TestLocalSIPInbound. Use CRLF for the SIP message. Sign the ASCII string `superso-sip-v1`, project UUID and session UUID with one LF after each, followed by the complete unsigned INVITE, including the blank line and SDP bytes. Append the unpadded base64url signature as the last header, X-Superso-Signature. The signed request pins both socket addresses, Call-ID, branch, caller tag, media address, body length and Unix time in seconds. Allow at most 15 seconds of clock skew. The original Call-ID remains reserved in the session ledger and each session allows five attempts per rolling hour. A missing signature, replay, invalid media profile or ineligible room cannot create a second call.

The gateway can cancel during ringing. Otherwise it must acknowledge the 200 answer before media starts. On consent loss or local hangup require a matching BYE transaction receipt. A failed teardown is recorded as failed and conveys no billing confirmation. Run TestLocalSIPInbound and TestLocalSIPAudio together. The former observes a signed INVITE, remote RTP at the WebRTC subscriber, withdrawal, BYE receipt, cancellation and rejection after restarting the node. The latter verifies decoded audio in both directions. Do not use this configuration for a public SIP trunk.

## Worker delivery qualification

Run TestWorkerBinaryEndToEnd, TestWorkerRenewalAndRecovery and TestWorkerInterruptActiveEncode with disposable PostgreSQL and FFmpeg. The compiled binary completes real work before a new Media dispatcher and the Realtime WebSocket service begin delivery. Require ordered event IDs at the authorized subscriber, silence at the removed participant, nonmember, anonymous and foreign sockets, and committed recipient acknowledgements. Realtime rechecks the current media audience outside the central hub loop. Dispatch timeout and queue pressure leave the durable attempt retryable. Consumers deduplicate stable event IDs and refresh from the scoped job endpoint after reconnecting. The acknowledgement covers dispatch attempts, without a guarantee that a slow or disconnected device consumed a message.

### A06 · AT sandbox teardown and reconciliation

Production carrier dialing remains disabled. A sandbox leg now has a durable stop request. A host DELETE before a terminal receipt returns HTTP 409, including while the dial is waiting for the carrier reference. Retry after the carrier callback or a verified disconnect receipt. An unbound failed dial remains unconfirmed. An authenticated terminal webhook establishes the call outcome independently of a bill. A duplicate or late callback cannot reopen a terminal leg. These changes reuse the existing leg metadata and the current API and SDK methods.

An optional operator relay can control **sandbox calls only**. No vendor disconnect endpoint or relay is supplied by this repository. The default is off. The local rehearsal uses an ephemeral HTTP server, never a vendor account. Only configure this integration after validating the operator relay's actual carrier behavior. Supply MEDIA_AT_SANDBOX_CONTROL_PORT (1024–65535), MEDIA_AT_SANDBOX_CONTROL_HMAC (a separate random 32-byte key encoded as 64 hex characters through secret injection) and MEDIA_SIP_CARRIER_PROJECTS (explicit comma-separated project UUIDs). Omit both control variables to disable. Partial configuration fails startup. No project-supplied URL, proxy, redirect, production key or telephone number participates in control requests. Protect the loopback process and prevent other local users from reading its traffic.

RunNode claims eligible outbound Africa's Talking legs for 15 seconds using a PostgreSQL row lock. Only new sandbox-marked legs with a unique bound carrier session are eligible. Legacy legs and ambiguous or missing references require separate operator reconciliation. Keep the project allowance and relay active through settlement. An explicit stop, a session no longer live, a disabled or archived project, or an hour of call age requests disconnect. A terminal leg without a settlement requests reconciliation instead. The checks run periodically and are not a hard remote duration guarantee. The lease and retry survive restart while the leg exists. Reconcile outstanding calls before deleting session or project records. An unavailable relay leaves the request outstanding.

The adapter sends POST to http://127.0.0.1 on the configured port at /v1/africastalking/sandbox/control. The UTF-8 JSON request contains project, session and leg UUIDs, sessionId (the AT reference), operation (disconnect or reconcile), attempt (a fresh UUID) and issued (Unix seconds). Idempotency-Key is leg/operation. The relay must authenticate requests, reject stale or replayed attempts, verify the sandbox account and binding, deduplicate the actual disconnect by idempotency key, and sign each response for its exact request. Reconciliation is read-only. Both sides use X-Control-MAC with hex HMAC-SHA256. Request input is `at-request-v1\n` followed by the exact request bytes. Response input is `at-response-v1\n` followed by those same request bytes, another LF and the exact response bytes.

Only HTTP 200 with a signed JSON object of at most 4096 bytes, matching attempt and sessionId, callSessionState (Completed or Failed), uppercase three-letter currency, nonnegative integer amountMicros and billedSeconds is final. Return 202 while pending. Do not infer a zero bill from silence. Retries use a fresh attempt with the same operation key. An expired attempt or a contradictory terminal state cannot settle. Metadata at_settlement records currency, amount_micros, billed_seconds and received_at once. Local connected_ms measures observed connection time independently. This ledger does not debit accounts. Native AT forced disconnect, charge correctness, network reachability and paid carrier behavior require independent provider evidence.

Local verification uses TestATSandboxStopAndSettlement, TestATSettlementFences and TestATControlConfiguration with the isolated Media harness and Go race detector. The first two use seeded synthetic carrier references and real PostgreSQL. Require matching signed receipts, rejected malformed or delayed replies, one persisted settlement across worker restarts, no duplicate terminal transition, and no network access outside loopback.

On local SIP owner loss the successor records failed with terminal_at, teardown_unconfirmed set to true, and connected_ms set to null because the time of remote disconnection is unknown. A missing bridge or an unconfirmed durable state cannot acknowledge a local hangup. TestLocalSIPRecoveredTeardown verifies this case separately from a matching BYE.
