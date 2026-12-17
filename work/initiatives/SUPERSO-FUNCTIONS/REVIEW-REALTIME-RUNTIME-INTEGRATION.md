# Realtime runtime integration review

Independent reviewer: `qa_recovery`; author: root; 2026-12-12. Verdict: **scoped local software integration passed**. Scope: optional native Realtime dispatch, exact database/operator bound, native current-policy digest in internal Scope, and actual native SQL/Hub/cipher operation pipeline. All four REALTIME_RUNTIME_SOURCE.json fingerprints matched before/after review. The eight previously reviewed native component hashes in REALTIME_NATIVE_REVIEW_SOURCE.json also still match. Unchanged ST01 operations.go is guard context, not a newly authored Realtime change.

The optional provider remains unavailable when nil/typed-nil, foreign-DB or lacking a positive1..1000/s operator ceiling. Every currentCall validates native project/environment/settings and the conservative serialized outbound envelope in its existing transaction, without enqueue/rate/provider IO. Scope.NativePolicySHA256 covers the actual native policy plus operator cap and participates in the existing exact callback-boundary comparisons. It is internal metadata, not a public/private wire change or part of semanticBrokerRequest's stable operation identity. A permitted policy change between requests therefore reauthorizes the old operation without republishing or fingerprint conflict.

Fresh dispatch retains durable pending intent/response holds before native publication. Native project-wide Functions rate reservation, transient Hub enqueue and known usage run outside Core locks through the separately reviewed native publisher. Known replay rechecks current eligibility and returns the original authenticated encrypted accepted:true projection, without a new rate slot or publication. Post-enqueue accounting failure remains uncertain with an unsettled hold; retry does not resend/refund. The ST01 full currentCall fences protect publication and final encrypted reads, including still-valid native policy changes, not just disabled-state mutations.

Independent reviewer fixtures added only two meaningful boundary cases:

- A real operation-MAC callback changes native rate10→11 in the same caller transaction. Admission denies before publication, operation intent or rate reservation, and the settings mutation rolls back.
- A real AES/receipt gateway Put changes native max-message64→32KiB after the event was enqueued. The current-policy fence denies output and rolls back policy/publication custody. Original native queue acceptance remains conservatively uncertain: exactly one publication/known usage/rate admission, one unsettled response hold, no result object and no resend on the same-operation retry.

Both pass in `.run/functions/realtime-runtime-independent-callbacks.jsonl`. No production correction or blocking defect was needed in this scoped review.

Final independent verification:

- `go test -race -count=1 -json ./internal/modules/functions/broker`: **33 pass events, zero fail/skip**, `.run/functions/realtime-runtime-independent-broker.jsonl`.
- Custody `-run '^Test(RealtimePipeline|RecoveryRealtime|StoragePipeline|RecoveryStorage|BrokerPipeline)'`: **52 pass events, zero fail/skip**, `.run/functions/realtime-runtime-independent-native-compatibility.jsonl`. This includes new Realtime actual queue/replay/current policy/uncertainty checks, unchanged ST01 Storage guards and prior native database CRUD/rules/idempotency/limits/concurrency compatibility.
- Vet realtime engine/service, broker and custody: exit0, `.run/functions/realtime-runtime-independent-vet.log`.

The final85 events overlap earlier component/Storage captures; do not add them to prior totals or call them complete platform acceptance. Reviewer file `custody/realtime_pipeline_recovery_review_test.go` SHA256 `e9f6647cd2283103d4ecae638ff3508f2ec911c43a0c63dfe74a6444dd405bdb`. Reviewer owns only that new file and this report, and edited no author source/tests.

Evidence uses owned disposable PostgreSQL, actual Ed25519/AES, native Core leases/capabilities/ledger and transient Hub queue, with physical worker/host/key qualification explicitly simulated. Accepted means a queue entry, not subscriber delivery, durable event delivery or exactly-once external effects. Existing SDK/WebSocket traffic is not folded into the Functions-only rate ceiling. No operational assembly, private mTLS whole-action acceptance, real provider, tenant/guest/compiler/VM, shared Development/Staging, publication, deployment or Production claim follows. The historical1988/110 snapshot predates this integration. No whole-backend or restricted package/source/test/verification was run; both unresolved restrictions and all full release/platform gates remain open.
