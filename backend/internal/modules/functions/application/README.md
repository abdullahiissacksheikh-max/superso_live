# Application HTTP implementation task

Status: approval (author implementation submitted, review pending). Owner: Database/Execution specialist. Independent reviewer: not
assigned. Dependencies: execution store, native verified application actor resolver,
qualified private encrypted input custody/result reader and synchronous waiter.
File ownership: application/** only. Root owns native auth/main registration.

Acceptance: exact A01–A04 contracts from the canonical79-operation inventory;
strict bounded JSON and required Idempotency-Key; native actor/tenant/key/subject
isolation; durable admission before202; only persisted terminal+matching qualified
result yields200 completed; finite20second sync wait; no-store; result pending,
expiry and typed terminal failure; real disposable PostgreSQL HTTP tests with
explicitly simulated qualification hooks, no actual handler execution.

No route registration constitutes all79 endpoints implemented. No provider,
production environment, shared database or untrusted handler is accessed here.

## Author checkpoint 2026-12-11T18:09:52Z

Lifecycle: pending registered before source creation → inprogress implementation
and failure correction → approval requested, independent reviewer unassigned.
No passed/done status or author self-approval is recorded.

Modified files: contracts.go, http.go, application_test.go, ENDPOINTS.json, README.md.
Four routes exactly map A01–A04 (the roadmap's R1–R4); the package exposes no owner,
worker, ingress, secret or replacement authentication route. Static executions
paths precede functionId. Five SDK methods share these four operations.

The outer native router is supplied by root. ActorResolver must validate current
native API key/JWT subject, exact+legacy scopes, project/env and browser-origin
policy; this package rejects owner principals and JSON/query credentials. Missing
required adapters return503. InputCustody must authorize the function policy and
ancestry before encrypted writes, deduplicate canonical input and reconcile orphan
objects after failed admission. No live custody or permissive default is shipped.

Sync requires waiter/results before admission, then waits at most20seconds through
its context and re-reads actor-visible persisted status. Waiter implementations
must honor cancellation; no guest is executed by a waiter. Only matching terminal
state plus authenticated retained result yields200 completed. Explicit JSON null
is retained; typed function failures remain200 completed with error and no output.
Pending sync returns202 accepted; async always202 after actual admission commit.
A03 returns409 RESULT_NOT_READY/410 RESULT_EXPIRED. A04 returns202 after committed
cancellation, with server cancellation distinct from client transport cancellation.
Results must be authenticated private retained payloads with redacted public errors;
no plaintext inline database or host-file result adapter is provided.

Encoded input/output values cap256KiB, ordinary envelope320KiB, finite JSON depth32,
exact required keys and UUID idempotency headers. All handler responses set no-store;
the outer server must preserve equivalent coded/no-store handling for any earlier
framework body-limit/auth rejection. Unknown query parameters and encoded mutation
bodies are rejected. Internal errors/credentials are never returned to clients.

Validation: `go test -race -count=1 ./internal/modules/functions/application
./internal/modules/functions/execution ./internal/modules/functions/workerengine`
PASS53 test/subtest cases, zero skips/failures. Targeted three-package go vet PASS.
Application tests use actual private Unix-socket PostgreSQL, native execution
admission/status/cancellation and Fiber HTTP. They prove durable async replay,
subject isolation, pending result, cancellation, matching terminal/null/failure
wire outcomes,20second waiter context, missing adapter denial before admission,
strict fields/caps/encoding/idempotency/query rejection, expiry and mismatched result
custody denial. They explicitly simulate input/subject/runtime/custody qualification
and terminal metadata transitions; no source, handler, VMM or provider runs.

Remaining gates: independent review; root's native ActorResolver and main wiring;
qualified live encrypted input/result custody and durable waiter; real worker
execution integration, npm/Flutter external application tests and actual isolated
Development/Staging runtime lifecycle acceptance. Local HTTP qualification is not
runtime, infrastructure, release or production approval.

Pre-review correction: the /functions prefix rejects every Content-Encoding
(including identity) before any body read; mutation parsing uses BodyRaw only.
A real1MiB gzip expansion regression proves415 rejection precedes decoded-size
handling and any private custody call. Scoped application race suite PASS13 and
vet PASS after this correction; aggregate rerun with worker fairness/migrations
is recorded separately when complete.

AP01 independent review correction: A01 does not invent an unsupported410 response.
When a sync waiter observes a persisted terminal execution but qualified result
custody reports expiration, it returns202 accepted with that durable terminal
handle and no result payload. A03 remains410 RESULT_EXPIRED. Regression proves
both behaviors on the same persisted execution; no completed payload is fabricated.

AP02 independent review correction: A01's postwait native state recheck now uses
private execution.InvocationStatus with current legacy write+functions:invoke and
same key/subject visibility. A02/A03 retain legacy read+functions:read-execution;
invocation does not grant general status/result read permission. Qualified result
custody receives operation A01 orA03 explicitly and must revalidate corresponding
current authority. Waiters belong to A01 only and must use InvocationStatus for
private polling. Invoke-only key tests prove pending202/completed200 while both
A02 andA03 remain403 and never reach unauthorized result custody.

AP01/AP02 final author checkpoint: application+execution `go test -race -count=1`
PASS41 test/subtest cases; targeted two-package go vet PASS. Application/execution
source frozen for independent re-review; gateway source has not been started.

## Transactional A01 input boundary —2026-12-12

A01 now requires Service to implement TransactionalAdmission.AdmitWithInput. Handler.Inputs/InputCustody remain Go assembly compatibility types only and are NEVER called by A01. There is no upload-before-admission or legacy fallback. Missing native transactional publisher fails503. Current scopes, strict public body, 200/202 distinction, A01 invoke-only InvocationStatus waiter, A03 result authority/expiration and A04 cancellation contracts remain unchanged.

The execution service owns current authorization, keyed canonical body replay, durable authenticated request-attempt accounting, ordinary admission rates/quota and same-TX private input publication/known charge before execution/job/reservation commit. No actual custody adapter is wired here. The exact body is bounded/detached and cleared after the call; no input values are logged or returned. Existing accepted replay does not upload again. Source tests use explicitly simulated custody with real SQL ledger; ordinary app routes cannot select a publisher, signing key, object ID or owner authority.

Final affected-package author capture: execution44/application21/nativeauth3/workerapi25=93 race cases,0 failures/skips, vet all4 passed. Evidence and limits: ../execution/INPUT_ADMISSION_EVIDENCE.json. Independent review, actual encrypted input/result adapters and Development/Staging runtime acceptance remain pending.
