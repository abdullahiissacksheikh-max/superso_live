# Media engineering closure

Baseline 1339630f05629d5cc7144b2f3f96e7d51ac114aa. Overnight implementation through 7736240ced596873eff10a6d2439e0e02b7e554b. Earlier checkpoint 6b13ee05812bf8190161f8180d3dc3f72d409447. The supplemental retention test was reviewed at 0a2231f. The branch owns the Media module, media-worker, Media SDK code and tests, deployment examples and Media documentation. Shared API startup, Realtime queue helper, SDK dependency and route inventory need integration coordination. Nothing here authorizes promotion.

## Lifecycle and review

Local software requirements below entered pending in 1adde1d, then inprogress during implementation. A11 was identified separately during reconciliation against the master register. Changes entered approval with independent reviewers. Rejected items returned to inprogress. Corrected items passed their executable checks and independent rechecks before local done. The table distinguishes local closure from integration, staging and external gates. See receipts for actual names, durations and exceptions. No row certifies the complete product feature family.

| Requirement | Local completion and primary evidence | Local status |
|---|---|---|
| A07 F02 and F09 consent | engine/capture_scope.go, engine/recorder.go, service/processing.go. TestCaptureScopeBoundaries, TestConsentRevisionWinsOverDelayedGrant, TestScreenRecordingScope and TestScopedRecordingPause cover grant, late change, pause and screen separation | done |
| A07 F09 recovery and disposal | service/recording.go, service/capture_recovery.go and service/sessions.go. TestServerRecordingCapturesConsentingParticipants and TestCaptureProcessRecovery cover composite decode, recovered breakout tone, restart twice, pending purge refusal and object deletion. TestCaptureRetentionBoundary verifies old terminal expiry and preservation of pending and recent objects | done |
| A08 F09 job leasing and delivery | cmd/media-worker, migrations 032 and 033, repository/worker_events.go, service/worker_events.go. TestWorkerBinaryEndToEnd, TestWorkerInterruptActiveEncode, TestWorkerRenewalAndRecovery and TestMediaQueuePressure | done |
| A08 F10 origin | engine/live.go, service/live.go and api/live.go. TestLiveHLSHostRenditions checks NGINX loopback, two decodes, playlist change, SFU handoff, withdrawal, regrant and expiry. TestStorageDeliveryQualification exercises local and MinIO-backed VOD | done |
| A05 F12 inbound | service/rtmp_pull.go and service/media_bridge.go. TestRtmpLiveIntegration exercises timestamp progression, sound and motion, granted tracks, new guest, delayed callback, retirement and termination | done |
| A06 F12 local gateway | service/sip_local.go, engine/voice_tap.go and repository/sip.go. TestLocalSIPAudio, TestLocalSIPTerminal and TestJobsAndSessionResourcesStayIsolated cover negotiated Opus, withdrawal, dialog results, duration, repeat failure and limits | done |
| A09 F06 queue | service/ringing.go and service/calling.go. TestMediaCallQueue, TestCallAcceptIdempotency and TestCallCancelledOnSessionEnd exercise canonical notification queue, sibling dismissal and invitation lifecycle | done |
| A09 F07 accounting | repository/participants.go and migration 034. TestStayReplayAccounting and TestTransportObservation prove one departure charge, observed recovery and authenticated ping | done |
| A09 F08 and F11 placement | repository/cluster.go, service/cluster.go and engine/fence.go. TestRegionalOwnerAdmissionAndFailover exercises concurrent placement, capacity, regional exclusion, simulated owner expiry, stale update and publisher fencing | done |
| A09 F12 encoded frame contract | JS e2ee-crypto.ts, Dart media_cipher.dart, tests/interop/media-frame.cjs. Eight VP8 frames cross JS and Dart with two epochs. Negative tests reject stale epochs and changed ciphertext | done |
| A11 F12 project Gateway | service/ai_pipeline.go and service/ai_processor.go. TestNoSpeechJobWithoutGatewaySupport and TestAIJobProcessThroughGateway cover rejection before enqueue, scoped text processing and failed verdicts | done |
| A13 F04 and F12 targeted parity | Both Media SDK route suites, encrypted-frame tests and identical captured AI fixtures. Consent selector, proof, call payloads, connectors and result fields aligned | done |
| B01 F01, F03, F05 and F07 local regressions | TestRouteInventory, TestWebRTCEndToEnd, TestWebRTCBreakoutIsolation, TestConcurrentBreakoutModeration, TestModerationMatrix, TestConcurrencyLimits and TestBudgetExhausted | done |

## Independent review trail

* Transport reviewer checked capture, worker and playback across 1339630..d1bf814 and corrections through ba41d6b. Rechecked outbox age and missing recipients at 1d710f8.
* SDK reviewer checked RTMP and SIP, including failure states, stale callbacks, decoding and SDK metadata through 1d710f8. Rechecked F12 proof and speech admission through fbdb51b and both captured fixtures at 245030f.
* Worker reviewer checked client proof, bounded frame views, call payloads, node shutdown and stale leave fencing through 1d710f8. Reviewed atomic duration at 67d1291 and independently approved the separate transport observation at 6b13ee0.
* The lead installed the staged connector changes, reviewed integration and reran the tests. Reviewers used source and recorded evidence. They did not independently run every command. Final packaging and evidence changes carry no application logic.

## Open gates

| Scope | State | Boundary |
|---|---|---|
| Full A05 public edge and outbound | blocked | No named outbound destination, approved ingest edge, public authenticator or export acceptance profile. Keep loopback private. |
| A06 C08 paid telephony | blocked | Local SIP uses the fictional test range and a separate mixer. Live carrier teardown and carrier-specific receipts require a supported adapter and qualification. |
| A07 extended capture | done | Local trusted individual job, video poster, active and paused process crash, grant revision and cleanup interlocks. Media never written to disk cannot be reconstructed. |
| A08 and A09 extended delivery | inprogress | Local NGINX proxy and live payload accounting verified. Prolonged outage, capacity ceilings, provider egress, cross-host affinity, signed membership and native peer binding are outside these tests. |
| A13 cross-platform acceptance | inprogress | Real SDK HTTP sessions and focused AI response replay passed. The full consumer and native matrix is unqualified. |
| C03, C04, AT-05 to AT-08, AT-11 and AT-20 | blocked | Approved infrastructure, physical devices, private native interop fixture, release artifacts and same-candidate staging required. |
| Platform integration and release | blocked | Integration lead must reconcile shared edits, validate schema ordering and run the staged candidate. No merge or release action was authorized. |

## Overnight checkpoint f06ea5d

New tasks registered pending. Scope stays on the Media branch. Dependencies are local Pion, test-only service credentials generated inside the harness, cached dashboard packages and isolated services. No new service provider is authorized.

| Task | Acceptance | Initial state |
|---|---|---|
| O1 | Real loopback STUN binding and TURN relay-only media, close and reject stale access | pending |
| O2 | Execute both client implementations against ephemeral backend HTTP and compare returned identities, state, errors and consent | pending |
| O3 | Media dashboard controls, rendering and behavioral checks | pending |
| O4 | Stage configuration, health, operations and isolated bundle restoration | pending |

## Overnight outcome

The initial states above are historical. O1–O4 moved from pending at b4dea83 to inprogress, then approval with the named reviewers below. The recording dashboard and export reviews returned to inprogress for corrections. Independent rechecks and executable evidence moved the listed local work through passed to done. Deployment remains separate. The offline recovery artifact is recorded in the external closure report to avoid referring to a commit from inside its own tree.

| Work | Evidence and reviewer | State |
|---|---|---|
| O1 | f5e4b10, TestLoopbackRelayOnlySFU, transport reviewer. Real UDP STUN and TURN, relay-selected SFU audio and video, release and stale authenticator rejection. | done |
| O2 | 7ffafc8, TestMediaHTTPClients/node and /dart, SDK reviewer. Session identity, grant, recording status, key rotation, AI cancellation, internal SIP and missing consent 404. | done |
| O3 | e1e7a9d and dc9a650, SDK reviewer. TestMediaDashboard drives the actual session tab in Chrome using a synthetic administrator on the loopback proxy. Seven action tests. A lost successful stop response prompts status reconciliation and preserves the notice. No login UI tested. | done |
| O4 local tooling | 05d1201 and b06e93c, worker and SDK reviewers. TestWorkerInterruptActiveEncode checks positive and negative preflight, real encoding interruption and retry. API health policy tests and deployment contract recorded. | done |
| A06 explicit capability | d23ac17, transport reviewer. Unknown and unconfigured carriers fail before insertion. Historical webhook leg fixtures retain terminal coverage. | done |
| A08 origin payload | 0ac139c, transport reviewer. TestLiveHLSHostRenditions checks authorized payload lengths, denied requests, unsupported HTTP lease types and real HLS decoding. | done |
| A07 extended | ab3390b, be73b8c and 7736240, worker, transport and SDK reviewers. TestServerRecordingCapturesConsentingParticipants checks decoded 440 and 880 Hz composite markers, audio-only individual isolation, JPEG, revocation, refusal of invalid bindings and deletion. TestExportRemovalInterlocks covers cancellation, running conflict and interrupted cleanup. TestActiveCaptureProcessRecovery and TestCaptureProcessRecovery check playable timeline after abrupt exit with and without a pause. | done |

Evidence files contain final results. Earlier failures included a 500 on missing consent, development-mode dashboard action disposal, lost stop acknowledgement, initial browser startup and teardown failures, an unfinished Matroska file without duration, a participant-bound poster fixture returning 401 and a missing JS non-REST helper registration. The final poster test requests an administrator lease through HTTP. Participant and revocation checks remain separate. No live service or physical qualification follows from the local states.
