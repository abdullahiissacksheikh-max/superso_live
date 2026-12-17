# Native broker authority independent review

State: **Scoped PASSED after NB01 author correction**. Reviewer: build_recovery.
Authors: root (native workerengine delta), result_delivery (pure brokercap).
Review date: 2026-12-12T05:34:04.147085+00:00. No self-approval of
reviewer-owned artifact/buildpolicy/analytics implementation is included.

Native scope: broker_effects.go, capability_authority.go, BrokerCapabilities
contract and terminal/settlement normalization. Existing proof/state/snapshot
helpers were inspected as dependencies for this seam, not approved as a whole
platform. Pure brokercap capability/transaction package was frozen by its author.
Broker runtime, service grants/rules/effect initiation/replay/domain IO remain
excluded and actively authored elsewhere. A generic metadata helper is not
permission to call a service.

## Finding NB01 — earlier uncertainty lost after raw operation history vanished

Before correction, brokerEffectsUnknown checked only the CURRENT attempt flag,
although pending/uncertain operation lookup already spanned the execution.
An earlier same-execution uncertainty flag with absent raw operation rows let a
clean guest finish persist a clean result. Independent actual-SQL reproduction:
TestRecoveryReviewEarlierAttemptUncertaintySurvivesMissingOperationHistory.
The fixture explicitly reconstructs SYNTHETIC legacy recovery history and does
not claim that an automatic retry after uncertainty was valid.

The failing capture is preserved:
`.run/functions/native-broker-authority-review/nb01-before-fix.jsonl`.
Root corrected the query to retain any same-execution/project/environment
attempt flag other than none; current physical ancestry remains mandatory.
Corrected broker_effects.go SHA256:
`4e913409d0a9f8b60932b74863ed1ed98dcbbce62e1816bcc466f89316e1d29e`.
The unchanged failing regression and unrelated-execution negative both passed:
`.run/functions/native-broker-authority-review/nb01-after-fix.jsonl`.

## Independent evidence

- Initial53 independent race cases passed before the additional NB01 regression.
- Final corrected scoped capture: **workerengine79 +brokercap16 =95 passes,
  zero failures/skips**. Worker cases include55 independent review cases and24
  existing native author cases; pure crypto has16 cases.
- Command: `go -C backend test -race -count=1 -json ./internal/modules/functions/workerengine ./internal/modules/functions/brokercap -run 'TestRecoveryReview|TestBrokerUnknownEffects|TestBrokerEffectInsertedByLateCallback|TestNativeCapabilityMatches|TestDedicatedCapability|TestCapabilityRejects'`.
- Capture: `.run/functions/native-broker-authority-review/corrected-capture.jsonl`.
- Vet workerengine/brokercap passed.
- Exact source fingerprints unchanged throughout corrected verification:
  `.run/functions/native-broker-authority-review/source-corrected-before.json`.
  Relative to original frozen source, only the documented root NB01 correction
  changed an author file. Original fingerprints/failure evidence remain retained.

The reviewer tests exercise real native claim encryption/decryption, PostgreSQL
and real Ed25519 signatures with explicitly SIMULATED qualification, dedicated
key policy, host meter/stop and result proof hooks. They verify:

- Exact job/lease/worker/certificate/function/deployment/configuration revision
  and content hash/attempt/generation/runtime/version/artifact/actor mismatch
  denial before metadata callbacks, including corrupt original sealed custody,
  closed log flags and the hard8KiB capability bound.
- No raw privileged lease token in capability JSON or callback Lease. Current
  key-policy verify role receives the SAME SQL transaction and is rechecked
  before/after. Callbacks have a1second metadata bound clamped to actual live
  lease/capability expiry; expired SQL work cannot commit.
- Real same-TX revocation/archive/epoch/disable/runtime/artifact/configuration/
  closure/lease-expiry mutations roll back marker metadata. Each mutation is
  required to actually change its expected SQL row. Detached callback snapshot
  mutations do not alter native authority.
- Uncertainty survives stop-time intent creation, clearing a prior flag, or
  resolving a prior pending intent. It is normalized before success publication;
  prior output is nil and Successes is bypassed. Late Successes/log-flush intent
  or uncertainty mutations fail and roll back results, usage, quota, operations
  and terminal/deadletter writes. Known succeeded/failed broker operations do
  not poison clean success/failure/cancel/timeout outcomes.

No provider, host, VM, guest, tenant handler, compiler, shared stage or Production
was executed. These scoped checks do not qualify the actual broker/runtime,
key provisioning, provider effects, hardware isolation, release or full platform.
The earlier unknown terminal restriction ("This content can't be shown") remains
UNRESOLVED; no hidden content/rejected action was reconstructed or retried.
