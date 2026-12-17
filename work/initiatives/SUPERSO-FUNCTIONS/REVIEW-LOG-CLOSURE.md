# Independent database physical log-closure review

Status: PASSED for the frozen database closure/append-authority seam only. Reviewer: SDK/independent QA specialist; author: database specialist. Updated: 2026-12-11T22:31:51.345214+00:00.

Scope: LOG_CLOSURE_EVIDENCE.json's five source/test files, terminal settlement integration, and reviewer-only real PostgreSQL fixtures. This does not approve this reviewer's separately authored logs core; root independently approved that in REVIEW-LOG-READERS.md.

Independent checks:

- `go test -race -count=1 -json ./internal/modules/functions/workerengine`: 74 existing test/subtest passes, zero failures/skips; `.run/functions/log-closure-independent.jsonl`.
- Two added PostgreSQL reviewer regressions, individually run under race: 2 passes, zero failures/skips; `.run/functions/log-closure-reviewer.jsonl`. These preserve a prior physical lease loss flag despite a later simulated flush-success proof and reject/roll back a callback changing the current policy epoch plus parent metadata.
- `go vet ./internal/modules/functions/workerengine`: passed, including final reviewer source.
- All five author evidence source hashes independently matched the frozen reviewed files. Author111 combined checks are historical author evidence (74 engine+37 reader); our independently executed scope is74 engine plus2 added regressions, not a repeated reader-core approval.

Source and actual disposable PostgreSQL review confirms: closure and paired007 flags are written in the physical terminal transaction after required metering and teardown, before the job terminal transition. Missing teardown and invalid flush proof deny without writing closure; the later-terminal SQL failure fixture rolls back closure, usage and reservation settlement together. Missing/typed-nil finalization proof and worker-reported loss retain incomplete=true. A prior lease or parent true flag is preserved. Only an independently injected final-flush verifier may establish lossless delivery; no native implementation is currently supplied. Exact terminal replay does not call settlement or invent closure for historical NULL flags.

WithLogAuthority serializes under project UPDATE, then native quota before resource/lease/object access. It resolves the original authenticated physical lease, current worker/pool, generation/token, epoch, parent and active pointer; rejects closed, terminal, expired and late streams; and revalidates after callback/qualification before commit. Author real pg_sleep regression demonstrates deadline-crossing callback changes roll back; our current-epoch mutation regression independently proves the second authority check is consequential. Callback uses the same SQL transaction; this seam is not an implemented append endpoint or object publisher. Qualification/meter/teardown/flush authorities in these fixtures are explicit simulations, not actual VM/handler/drain proof.

No blocking finding remains in this narrow database slice. No Production/shared-stage operations, handler/VM execution or source changes were performed. Initial reviewer-file shell redirection used an incorrect relative path and failed before writing; corrected reviewer-only file then compiled and passed the two targeted tests. All command sessions have completed.

W03 native integration gaps remain:

1. Wire the canonical private worker log operation through mandatory mTLS/current SQL worker registry/request limiter, strict six-field LogAppend decoding and exact physical proof into WithLogAuthority. Do not expose it through owner/application routing.
2. Implement the same-transaction writer and native encrypted gateway custody/ledger adapter. Enforce strict UTF-8 byte bounds64KiB,1MiB retained stream per physical lease,16KiB/s, monotonic raw per-lease sequence, digest checks and exact duplicate replay/conflict behavior. Reject closed leases and older overlapping jobs; do not renumber retries or hide inconsistent producer ancestry.
3. Supply mandatory redaction and bounded capture across guest log frames, durable encrypted object/index publication and acknowledgement. A failed publication must not create a success acknowledgement or missing object disguised as empty logs. Preserve exact reader semantics: ingestion timestamp, worker/unspecified provenance, opaque signed cursors.
4. Implement independently verified persisted-ack/sequence/content or exact signed physical drain verification, including EOF, dropped-frame and truncation evidence. A worker false flag or stop alone cannot prove lossless logs. Keep missing proof conservatively incomplete.
5. Integrate authenticated terminal/append races, crash/recovery and historical NULL behavior with actual writer/transport/custody, then real isolated Linux/guest execution and Development/Staging acceptance. The approved database seam is not those gates.

Frozen SHA256 scope:

```text
573ddafab0b30c801ff09bca4124d9e128780f7bb928fb6dc4642a8907924178  backend/internal/modules/functions/workerengine/contracts.go
c0a87a7336d9e3f2e33076daa1d05349283925829bddf41e6bf83d05c9159c97  backend/internal/modules/functions/workerengine/settlement.go
e4d0a6e2db777703fcad92660e49eede85361090409013e1305d255c22aa3f72  backend/internal/modules/functions/workerengine/terminal.go
886ef3cd1c96e00696f21089562f7e01d13002c4dce1e41c1792858107245057  backend/internal/modules/functions/workerengine/log_closure.go
e875abe5af92dae67592c501a3d0c1e3114e7ce923ed6f0d01ec3c6ed1f27e75  backend/internal/modules/functions/workerengine/log_closure_test.go
9ca8cd60f883f8c1b307500578e90836c17859175439e98ee4caf38fc776d998  backend/internal/modules/functions/workerengine/log_closure_review_test.go
```
