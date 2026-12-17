# Durable invocation persistence checkpoint

This package implements store-level durable admission, own-execution status, cancellation and timeout of never-assigned queued executions. It registers no HTTP route and launches no code. No real authorization/host/input qualifier implementation is installed by default. Current native public API and infrastructure acceptance must be tracked separately.

## Required trusted boundaries

`Principal` comes only from the native verified application JWT/API-key or dashboard owner boundary. It is never constructed from guest fields or request JSON. The store independently locks the current project/environment and native key/account rows, checks exact Functions scope plus legacy permission, active/expiry state, project owner, and current trusted-server requirement for key-only access. Application status/cancel queries bind **both** key and subject; owner inspection is separately project-owner scoped.

An injected `Authority.Authorize` must verify the actual current native subject/session/audience and request network restrictions, relevant current project/environment policies and operation rights. A caller-supplied subject string is not authentication proof. `Authority.Qualify` must verify the signed artifact/readiness/runtime/host pool, full immutable configuration/ceiling/grant/secret usability and availability through `DeploymentAuthority.DeadlineAt`. Its `Manifest` is a JSONB metadata projection; exact canonical signed bytes/signatures must be retrieved and checked through the private artifact gateway rather than treating JSONB byte ordering as signature material. Neither hook is a worker/guest-provided boolean. Missing hooks deny; the supplied tests use explicitly limited trusted fixtures only.

The store additionally pins and locks the enabled function's active deployment, qualified runtime, verified artifact and immutable configuration, and checks pinned secret revocation. The qualifier receives the complete grants/secret-reference snapshot. Activation changes cannot redirect an admitted execution, which stores its deployment ID. No provider keys, secret values or unbounded input bytes enter execution/job/audit/idempotency rows.

`InputVerifier` must attest an already registered **private encrypted** object, project/actor binding, finite/depth-bounded JSON and <=256KiB encoded plaintext. Its `RequestFingerprint` must be a keyed canonical-input MAC with stable24h replay semantics, not a plaintext/low-entropy digest. The uploader must account for encrypted input storage under the same project quota boundary before marking the object verified and must clean up orphan uploads after denied admission. The store validates tenant/object ancestry and state, accepts only the attested fingerprint/size, and never decrypts or returns input. A real gateway/custody/backup/rotation implementation is not supplied here.

## Durable acceptance and accounting

Admission is bounded by a5s engineering control-operation timeout and transactionally creates execution, one queued job, versioned reservation, safe audit and24h idempotency reply. It reserves the project queue and worst-case output/log storage. No202/accepted value is returned before commit. Duplicate same-actor/function/body keys return the original accepted projection; changed body/mode conflicts. Replay checks current actor/key authority and verified input but creates no new work or reservation. Sync requests still return an **accepted** handle at this layer; a separately implemented20s waiter and real worker result must produce any completed outcome.

All positive admissions acquire transaction advisory namespace `(1398097486,1793)` before the project row. This serializes the illustrative global1000 queued/retry-wait ceiling; project quota rows enforce their <=100 queue and storage ceilings. Quota accounting is project-wide even when its historical environment stamp differs after relabel; it never allocates a second environment budget, and overflow/high-counter states deny admission. Future trigger/HTTP producers and claims must respect the same lock/counter contracts. No global running-slot or fairness scheduler is implemented.

Admission applies project60/min burst10, subject/service-key/owner10/min burst3 and function-configured max/min ceilings. It uses actual durable refill token buckets plus rolling-minute ceilings. Private `functions_idempotency.operation='internal_rate_bucket'` rows contain only hashed bucket identity and versioned token/time metadata, expire after60s and are distinct from public24h request replay rows. Project/subject buckets are found across labels and retagged under the project lock while preserving their token budget; immutable function buckets retain function identity. The project lock serializes refill/consumption; denial rolls back every tentative bucket update. Server-only invocation requires an explicit current trusted-key allowlist, while authenticated mode requires a real subject; anonymous mode denies. Operator-approved/measured capacity and distributed-load qualification remain separate gates.

Reservation JSON profile `superso.functions.execution-reservation/1` records worst-case `storage_bytes` for256KiB result plus1MiB logs per declared attempt (<=3), CPU milliseconds, MiB-milliseconds and max attempts. Input storage is already uploader-accounted. This is private versioned accounting metadata, not billing or a public wire extension. Terminal worker metering/usage settlement is not implemented. Any consumer of this profile must preserve one-project quota locking and settle unused reservation exactly once.

## Cancellation and recovery limits

A known-unstarted queued execution can terminalize as canceled and settle its unused reservation at zero execution usage. This requires exactly one pristine generation0 job and **no** historical physical attempt/lease. A running, leased or previously attempted/retry-wait execution receives a durable cancellation request only; its reservation remains held for proper fenced worker/uncertainty reconciliation. The authenticated supervisor must observe revocation and destroy its guest; no teardown claim is made here.

`TimeoutUnstarted` requires a separate trusted recovery qualifier. It uses database wall time and the same pristine-job proof to terminalize expired unstarted work and settle zero usage. Multiple reconcilers/cancel calls serialize and cannot double-release reservations. Unknown accounting profiles, inconsistent counters or physical history fail closed. An accounting-invariant failure requires operator reconciliation; no fake zero-usage completion is emitted.

Result resolution/A03, owner history, fair bounded worker claims, encrypted claim-response replay, worker mTLS, lease heartbeat/physical completion integration, signed success proof, retry/dead-letter decisions for uncertain effects, trusted usage/log metering and running/leased crash reconciliation remain pending. Existing `persistence.WithLease` and `orchestration.Heartbeat` are not automatically wired to this new admission state. Scheduled/service-event producers do not call this package yet. No exactly-once external-effect promise is made.

## Local verification

From `backend`:

```sh
go test ./internal/modules/functions/execution -count=1 -race
go vet ./internal/modules/functions/execution
```

Private Unix-socket PostgreSQL tests verify concurrent same-key single admission, complete atomic row/reservation/audit writes, key-scope revocation on replay/read, cross-subject status/cancel denial, bounded queue admission concurrency, queued cancel capacity reuse, missing qualifier/custody/runtime denials, individual storage reservation ceilings, actual token-bucket denial/refill, queued timeout/cancel races, deadline-crossing qualification rollback without phantom accepted handles, historical quota-label balance preservation, overflow denial and preservation of reservations for previously assigned work. Server-only tests require current trusted key plus explicit allowlist and deny key-only reads after trust revocation. All qualifier/runtime/object data in these tests is explicitly synthetic; no private encrypted gateway, JWT session, real qualified artifact, sandbox or tenant code is qualified by fixture success.

Full global-cap cross-project load, current native actor/gateway implementations, production custody, owner-approved budgets/rate policy, all126 acceptance specifications, Development/Staging worker/SDK lifecycle and independent review remain mandatory. This checkpoint is not complete IMP07/IMP12/IMP16 or platform DONE.

Native storage integration checkpoint 2026-12-11T19:57:45Z (author source frozen,
independent review pending): admission now requires kind=input, verified custody
metadata and a known charged per-object native ledger marker matching actual bytes
before private InputVerifier resolution. Plaintext encoded byte count must match
that immutable object. Upload publication/direct charge belongs to the same native
SQL transaction; encrypted filesystem overhead is a separate physical custody hold,
not a guessed logical charge. Unknown legacy input accounting denies admission.

Exported ExecutionReservationValidator verifies immutable tenant/deployment/config
ancestry, deadline and exact budget/limits/retry profile for the accounting ledger.
Known-unstarted cancel/timeout uses Ledger.SettleReservation exactly once and adjusts
only the queued slot separately; unexpected lifetime consumed bytes with no physical
attempt/lease fail closed. Runtime qualification or revoked secret availability is
not required merely to settle canceled immutable accounting. Native worker completion
now integrates the same validator, exact object charge IDs and remaining reservation
settlement; actual custody/host/worker acceptance remains separately gated.

Fresh workerengine+execution race suite PASS55 cases and two-package vet PASS,
including new unknown-input-charge and unexpected unstarted consumed-byte denial
regressions. All database tests use owned private Unix-socket clusters. No shared
stage database, provider or Production operation ran. Application/nativeauth/workerapi
fixture updates for genuine charged input are owned by root, not this source scope.

## Transactional input admission —2026-12-12

Task registered pending → inprogress → approval under the root's input-admission assignment. This section supersedes the earlier ordinary-application upload-before-Admit boundary. `Admit` remains the legacy preverified/known-charged-object Go entry point; ordinary A01 now exclusively calls `AdmitWithInput`. No public request/response or runtime endpoint was added.

`TransactionalInputPublisher` is mandatory for the new method. Its Database pointer must equal Store.DB; nil and typed-nil publishers deny after current actor/function scope. Fingerprint and Plan are nonpublishing bounded operations using the passed transaction; Publish must independently verify actual private encrypted custody/current keys and use the native direct ledger in that SAME transaction. It cannot commit/rollback, perform background writes or open another Core connection that reacquires project/quota locks. VerifyInputAtKey explicitly verifies the authorized MAC key version; an active-key substitution after rotation is denied. No production adapter, test toggle, fallback uploader or engineering/JWT key is supplied.

The first bounded transaction validates current actor/project/function and an exact cached request, before touching fingerprint authority. Exact existing replay computes under its retained original MAC key and returns its original accepted history without upload, new rates or queue/storage mutation. Fresh requests validate active deployment/current invocation policy and known input plan/quota, then commit separate authenticated request-attempt buckets. The second transaction takes the existing global admission fence, rechecks current authority/cache, pins current native parent/configuration, locks quota then input object state, consumes the existing admission buckets ONCE, verifies actual qualified artifact/runtime and combined execution/input capacity, and only then calls Publish. Native postchecks enforce exact object IDs/project/environment/kind/state/SHA/size, known charge, explicit-key MAC, exact used-storage delta and unchanged other quota fields. Actor clock expiry is rechecked before/after custody and the absolute DB deadline before commit. Input charge, execution, job, reservation, ordinary rate consumption, audit and idempotency reply commit atomically; accepted is never fabricated before commit.

Private operation `internal_input_attempt_bucket` is separate from `internal_rate_bucket`. It has project60/min burst10, subject/key/owner10/min burst3 and configured-function ceilings, actual bounded rolling60s timestamps and token refill, under the project lock. Two independent same-ceiling budgets do not halve accepted quota: an ordinary successful request consumes one token from each, not twice from either. Failed publication retains its committed attempt charge while the admission transaction rolls back every ordinary bucket/counter/object/job/reservation. A concurrent retry before the first request commits may consume an attempt or return429; once exact replay exists it is free. Quota/policy/actor/unknown-plan denials publish nothing. Missing historical MAC keys fail503; retain all keys required by cache and object reference lifetimes rather than silently changing fingerprints.

Canonicalization validates finite bounded JSON and uses Decoder.UseNumber plus sorted-key JSON marshal. Whitespace/key order normalize; large integer lexemes are preserved without float64 conversion. Finite lexical numbers1,1.0,1e0 remain distinct requests. The exact canonical bytes determine MAC, SHA, size, publication and verification. Plaintext never enters execution/job/audit/cache rows or errors/logs; callback input bytes are detached and cleared after use. New private cache schema input-admission/1 carries only original MAC key ID and Accepted; the legacy reader accepts old/direct and new caches. The new path denies an old cache lacking a verifiable historical key ID, rather than guessing a MAC or uploading again. Cached original handles can survive function disable; a new disabled invocation is denied.

Plan resolves exact registered known charge under the same quota lock. New object IDs reserve/charge their exact canonical bytes; known charged identical input can reuse its existing object without a second storage charge, known uncharged input needs the full charge, unknown/released/foreign metadata denies. The canonical existing per-project/environment/kind/SHA uniqueness is preserved. Physical publication that survives a later SQL rollback retains gateway/orphan holds for actual guarded reconciliation; this package neither claims erasure nor performs unsafe blind deletion. Gateway adapters must not reacquire the held Core project lock from another connection. Global admission/project locks remain held through bounded custody I/O within the5s control context; latency/fairness/physical capacity qualification remains an explicit infrastructure gate.

Current author evidence: execution44/application21/nativeauth3/workerapi25 =93 race test/subtest passes,0 failures/skips; vet all4 passed. Logs `.run/functions/transactional-input-integrated.jsonl`; exact author hashes in INPUT_ADMISSION_EVIDENCE.json. Tests use actual disposable PostgreSQL/native ledger and explicitly SIMULATED custody/MAC/artifact/subject/runtime qualification; no ciphertext backend, tenant handler, provider or VM was executed. Native zero-byte synthetic artifact fixtures receive an explicit native ledger charge rather than inferred free storage. The initial quota-denial test used a cap below the schema minimum; corrected to the legal1MiB cap (below execution reservation), then all tests passed. Tests cover precision/rotation/replay, concurrent same-key publication, dedup charging, independent successful burst, failures before/after charge retaining attempt limits, current key expiry during publication, actor/policy/runtime/quota/charge/database/nil denials, disabled historical replay and strict body caps. Reviewers own independent approval; no full IMP/runtime/stage gate is claimed.
