# Independent execution admission and accounting review

Reviewer: sdk agent, independent of database-agent execution author. Updated: 2026-12-11T17:56:25.875767+00:00

Scope execution/** only; workerengine active completion implementation excluded. Reviewer owns review_test.go and this record; no production edits. SQL fixtures use private disposable PostgreSQL/native admin/project/API-key/Functions migrations. Authority/InputVerifier/recovery hooks qualify synthetic metadata only, never real native JWT/session, private encrypted input, artifact signature, sandbox or tenant code.

## Reproduced findings and corrections

- **EX-01 corrected:** Store{} Admit/Status/Cancel/TimeoutUnstarted panicked on missing DB. Reviewer four-method regression reproduced panic; author added nil receiver/DB unavailable guards.
- **EX-02 corrected:** active project metadata with retained internal_project_delete fence admitted work. Reviewer real-PG regression reproduced accepted execution; authorize now denies new admission under project lock on durable fence. Owner status/cancel remain separately scoped; no broad mutable status fallback replaces fence.
- **EX-03 corrected:** cancellation and unstarted timeout accepted schema-tagged storage_bytes0 corruption, terminalized execution and marked reservation settled while orphaning held budget. Reviewer both paths reproduced nil success. checkedReservation now matches exact5keys and full CPU/memory/storage/maxattempt profile against immutable deployment configuration, plus project/environment/function and reservation absolute-deadline ancestry. Case aliases/unknown fields fail closed before typed decoding. Author matrix includes schema/storage/CPU/memory/maxattempt/null/unknown/case corruption and verifies held counters unchanged. Reviewer timeout fixture expires execution/job/reservation together to isolate budget corruption from deadline mismatch.

## Source observations

New admission serializes global queue→project→key/function/deployment/config/object/quota state; actor IDs originate at trusted native boundary only. Current key scope+legacy permission, active/expiry/trusted-server state are rechecked under native row locks; subject/session/network/current policy validation remains required in injected Authority.Authorize. OwnerID/key/subject mixtures deny. Execution lookup binds key AND subject; owner lookup validates actual current project owner/admin state. Anonymous policy denies, server policy requires trusted allowlisted key and no subject. Deployment/runtime/verified artifact/config are pinned, secret revocation rows locked, grants/secret snapshots passed to required qualifier through absolute deadline. Qualifier must verify actual signed artifact/readiness/host/current grants/limits; synthetic fixtures cannot qualify availability.

InputVerifier must verify private encrypted input tenant/actor/type/finite JSON/size and keyed canonical24h fingerprint. Store never decrypts input; absent hooks fail closed. Same-actor/function/body replay creates no new work, verifies current actor/key/input and returns only original accepted projection. New admission reserves queue plus worst-case result/log storage transactionally with job/audit/replay; post-qualification DB deadline check prevents phantom acceptance. Status/result completion is not fabricated. Quotas aggregate project-wide independent of historical environment labels. Token buckets and rolling windows persist per project/subject/function; cancellation does not refund rate admissions. Unstarted settlement requires exactly one pristine generation0job and no historical attempts/leases. Prior physical/uncertain work retains reservations for trusted teardown/recovery.

## Evidence and limits

Initial reviewer regression log .run/functions/execution-review-regressions.jsonl records the actual failures. First corrected combined race run execution21/control28/workerrate9 passed, zero skips; final exact-key follow-up independently passed execution21/control28/workerrate9,0fail/skip; log .run/functions/execution-worker-rate-http-reviewed.jsonl. Scoped execution source review PASSED; no remaining blocking defect found within reviewed module. Vet execution/control/workerrate passed. Existing admission tests cover concurrent replay, actor/key revocation, trusted server allowlist, quota race/overflow/historical labels, durable burst/refill, qualification deadline rollback, timeout/cancel races and physical-history no-zero-settlement.

No HTTP A01/A02/A03/A04/M32/M37 assembly, real native Authority/InputVerifier, result custody,20s sync waiter, five-language execution, worker completion, external paid effects, Development/Staging or OP/security infrastructure acceptance approved by this module review. Real gateway input kind/actor/key custody is a mandatory hook boundary, not demonstrated by its permissive fixture. Complete IMP07/IMP12/IMP16 and platform DONE remain open.

## Correction snapshot SHA-256

- backend/internal/modules/functions/execution/README.md: ec603c0461655e2712399c2972ea8c6b067bc1494ef69d84cdc8044fb590e808
- backend/internal/modules/functions/execution/admission.go: 45a3660461fb629c6b8fa16270aff11984a8d653db46bbf0e84d43fffe38160f
- backend/internal/modules/functions/execution/cancellation.go: 1d845da05698e9e605674bd4b5b9b15c76c466632b2f8f6e91d5a8bdc9f13b98
- backend/internal/modules/functions/execution/execution_test.go: 05c7443a6e18b28a9d5ef1a3d9681c2f8ef41f3bb519f7ade3896e36d9198388
- backend/internal/modules/functions/execution/model.go: e7b6ba32965b88eb3deb002029f787f227e537c944e14283ab761255e8933b8c
- backend/internal/modules/functions/execution/rates.go: a456ae2748bcc36fb030337164f3339adddfe91cbb664a0e240c9ef7a8e93375
- backend/internal/modules/functions/execution/recovery.go: 658b54d264b4171fb17867c58d69b7b171fb3c9d642586e62fb3cd263e787ac3
- backend/internal/modules/functions/execution/reservations.go: 1e1bfe71ca6d13033bf6a0604caa97f319e6c25e4befd7bf473cfbe2374ad65d
- backend/internal/modules/functions/execution/reservations_test.go: 1722786941d06e5a10ca12c6c18e053791fb33d0aba522032bdc5369bac79b6c
- backend/internal/modules/functions/execution/review_test.go: d3b07eadb3152334724a34dce9f454293822df827635e99413da662e28cb99b6
- backend/internal/modules/functions/execution/store.go: 60774c4f29688b06cbc8aa90479b5e478851d77dc7f637f8028034003d240806
