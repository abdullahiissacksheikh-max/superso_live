# Native execution broker (W09/W12)

Implementation is a candidate backend slice, not runtime or release acceptance.
`Runtime` requires the SAME native DB/engine, dedicated capability signer/current
verifier, qualified broker policy, dedicated retained operation-MAC policy,
actual encrypted response custody and existing native Rules/Documents adapters.
Every missing or typed-nil provider fails closed. Nothing is provisioned or
assembled by default, and no application SDK/authentication client is introduced.

The exact W12 LeaseProof issues a dedicated `sfc1` Ed25519 capability for the
original execution supervisor. Claims bind peer/certificate, project/environment,
function/deployment/configuration/revision/content hash, runtime/version/artifact,
execution/attempt/job/lease/generation/epoch, actual actor/subject and qualified
current grants/policy limits. The pure `brokercap` package is not a JWT issuer;
current dedicated signing-key policy and the caller's existing transaction are
mandatory. Expiry is <=60seconds and clamped to CURRENT physical lease/deadline.
No raw lease token or database/wrapping/engineering/provider credential enters
capability or W09 wire. Unknown actors and currently disabled trigger actors deny;
future triggers require real native trigger/delivery ancestry, not syntax trust.

W09 accepts only canonical BrokerCall fields with one Bearer execution capability
on the private mTLS supervisor plane. Native engine verification reopens its OWN
original sealed claim internally; broker never decodes that envelope or receives
the raw lease token from capability authority. Current actor, epoch, physical
lease/attempt, immutable configuration and qualified policy are checked on every
metadata transaction. The actual management-canonical configuration body/grants
are reconstructed and its SHA256 must match persisted `content_hash`.

Only database.document.get/create/update/delete dispatch in this slice. The
frozen guarded Database adapter still applies exact service grants, explicit
caller/service mode, current native Rules.Evaluate and stable named IDs before
native Documents methods. Stored projection replay ALSO checks today's native
collection/role rules outside Core locks. Storage/realtime and other adapters
remain unavailable until their real guarded implementations qualify.

The owner config is intersected with explicit Project/Environment/Admitted/
Current policy layers. Each layer's positive `Limits.MaxBytes` is mandatory:
**zero means no byte allowance**, never unlimited. Each canonical input and safe
projected output must fit the effective byte intersection. Operator request and
response limits narrow this further, with hard64KiB BrokerCall/256KiB BrokerResult
bounds; mutation data has <=100 properties. MaxCalls is cumulative across the
execution (<=100); max8 pending/uncertain outstanding operations. Known replay
consumes neither another call nor a response hold.

## Initiation, replay and uncertainty

Native intent transaction ordering is project→quota→current physical authority.
A new operation reserves its maximum response bytes DIRECTLY and atomically
inserts `functions_service_operations.pending`. This commit is the explicit
initiation boundary before ANY native Rule initialization or domain I/O. The
Core transaction/locks are released before native Rules/Documents use their
separate connection pools. No domain callback runs under those locks.

The fence is checked again immediately before dispatch. Already initiated effects
can remain uncertain if cancellation, revocation, context/commit/storage failure
or process death occurs around domain I/O. This slice makes no exactly-once
external-effect promise. After initiation, any callback failure is conservatively
uncertain: even an authorization/projection error can follow a native mutation.
Pending or uncertain rows NEVER invoke the native callback again. Native terminal
normalization preserves pending/uncertain broker effects instead of accepting a
worker's requested success as proof of clean completion.

The unique `(execution_id,operation_id)` row retains the ORIGINAL initiation
attempt for audit. Its dedicated keyed fingerprint binds stable execution,
configuration, actor/key/real subject, service/action/normalized resource and
canonical UseNumber input. It deliberately EXCLUDES attempt, generation and
capability nonce, permitting exact known-result replay across automatic attempts.
Conflicting target/input/actor returns409. Retained historical MAC keys are
explicitly checked, never silently replaced by a rotated active key. Fingerprint
keys are separate from capability signing, wrapping, JWT and engineering keys.

A known success requires actual authenticated encrypted finite JSON custody and
same-TX direct charge, unused-hold release, immutable result pointer and operation
state. Replay reads the same authenticated charged object; no plaintext SQL,
process cache, fake object placeholder or guessed legacy charge qualifies.
Response holds do not consume terminal-output/log reservation bytes. Per-object
origin is `direct`, referenced by service-operation UUID; shared known ciphertext
charges zero new bytes. Physical gateway/orphan holds remain separate.

009 adds nullable legacy-UNKNOWN reserved/consumed/settled/fingerprint metadata.
Legacy rows are never inferred as zero-byte holds or adopted by Reserve. A known
unsettled hold row cannot be deleted by purge: its durable quota authority stays
until real reconciliation. Unresolved holds remain reserved; there is no clock-
expiry refund, automatic abandonment, blind effect retry or fake erasure proof.
Qualified pending-effect/orphan reconciliation remains a separate mandatory gate.

## Assembly and evidence

Root must register009 only after independent schema/ledger/cipher review, inject
real qualified providers, and add the private Broker service option plus
`registerBroker` beneath the existing mTLS/current-registry/durable rate guard.
No public route is added. `IMPLEMENTATION_EVIDENCE.json`,
`RESPONSE_HOLD_EVIDENCE.json` and pure `brokercap/IMPLEMENTATION_EVIDENCE.json`
record hashes, scoped checks and independent review boundaries. Tests use real
owned PostgreSQL, native Rules/Documents, Ed25519 and AES-GCM; host/runtime/key/
physical quota qualification is explicitly simulated. No guest/tenant handler,
provider call, production/shared-stage migration or release occurs.
