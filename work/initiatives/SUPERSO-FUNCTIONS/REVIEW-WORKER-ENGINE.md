# Independent worker engine completion/recovery review

Reviewer: sdk agent, independent of database-agent workerengine author. Updated: 2026-12-11T18:13:09.917242+00:00

Scope workerengine/** claim, sealed original authority, heartbeat/assignment, completion/replay, metering/reservation settlement and expired physical recovery. Reviewer owns review_test.go and this record; no production edits. No review/approval of reviewer's application SDK source. All tests use private disposable PostgreSQL, actual injected AES replay cipher and trusted **SIMULATED** qualifier/assignment/metering/success/teardown/recovery hooks. No source/dependency code, sandbox, actual encrypted object service, host receipt, real native application actor, provider, infrastructure or stage execution occurs.

## Findings

- **WE-01 corrected contract:** prior cipher/README retained replay keys only through original control deadline, but expiry+5s/backlogged recovery still decrypts original context. Author now requires retention until every referencing live/unsettled physical lease is durably reconciled, including postdeadline grace/backlog. Terminal commit clears ciphertext and terminal replay requires no decryption key. Reviewer missing-historical-key fixture proves blocked recovery retains full reservation/no usage, never releases uncertain capacity. Actual rotation/custody controller implementing this retention remains software/operations work.
- **WE-02 corrected, independently verified:** build finish accepted Metering.MemoryMiB1 despite fixed1024MiB build profile, undercounting allocated memory. Reviewer realPG regression reproduced accepted settlement; author now additionally requires1024MiB/1000millicores/300000ms build allocation. Final independent regression rejects mismatch before settlement. Nonbuild allocation must equal immutable configuration; tests verify256MiB×100ms=25600 memory meter despite4KiB peak.
- **WE-03 correction required:** Claim immediately returns on first SQL-eligible candidate's loadJob/reservation/per-job qualifier failure. Revoked/invalid queued work in earliest tenant can repeatedly starve valid work in other projects; SKIPLOCKED handles row contention only. Reviewer two-owner/project fixture reproduces ErrUnavailable instead of claiming valid second project; log .run/functions/worker-engine-tenant-starvation.jsonl. Require bounded eligible-candidate progress/durable deferral retaining denied reservation and creating no physical attempt. Release skipped tenant locks before moving across projects to avoid cross-pool lock-order cycles. Root notified; reviewer fixture frozen pending correction. No full engine source approval yet.

## Independently tested corrected boundaries

Before WE-03 fixture addition, final workerengine/privateAPI race run {'workerapi': Counter({'pass': 25}), 'workerengine': Counter({'pass': 20})} with0fail/skip; matching vet both packages exit0. Log .run/functions/worker-engine-reviewed-final.jsonl. Earlier WE-02 failure logs remain .run/functions/worker-engine-review-regressions.jsonl and .run/functions/worker-engine-review-matrix.jsonl. These failures were not relabeled passes. WE-03 reproduction remains an open failing fixture.

Reviewer added execution/readiness real-PG valid ancestor chains. Both failure branches settle quotas/parent/attempt/physical lease once, preserve4unique physical meters and replay exact terminal request without another settlement. Missing success hook and wrong persisted result/readiness proof deny and roll back callback object writes. Static positive execution hook verifies atomic result pointer/storage4bytes and released running/reservation; static readiness hook marks ready without activating function pointer. These are structural transaction fixtures, not real result/artifact/encryption/build qualification. Delayed teardown/success hook crossing absolute deadline invokes the write callback, then rejects stale with all object/version/usage/quota writes rolled back. Exact replay, changed/forged replay, revoked epoch cancellation, postdeadline bounded telemetry and proof-backed revoked-worker recovery are covered by author fixtures independently rerun.

Source review verifies current peer registration/pool/token/hash/generation/current job/lease/attempt pointer, immutable sealed original epoch/resource/deadline, required current success qualification, no expired success/grace extension, exact teardown before resource release, unique lease/meter rows, worst-case reservation profiles and project-wide quotas, terminal ciphertext erasure and keyed finish replay fingerprint. Recovery never returns success or retries uncertain external effects; uncertainty becomes execution dead letter. Ordinary lease expiry is stale; only absolute-deadline timeout/cancel/uncertain telemetry has5sgrace. Real Metering must authenticate supplied telemetry, Successes must verify exact bytes/receipts/actor/artifact/result binding and correct newly charged storage, and Teardown must prove exact physical destruction; arbitrary injected test hooks are not those adapters.

## Mandatory remaining gates

WE-03 scheduler isolation remains blocking for scoped engine approval. Real signed Qualifications, private input/assignment/result/artifact custody, Metering, Successes, Teardown and RecoveryAuthority implementations remain absent. Full actor/session/current policy and paid-effect adapters, all runtime/language lifecycles, other private binary/broker/log operations, retry/fairness/load qualification, usage aggregation, infrastructure/OP01–OP10, Development/Staging and release acceptance are not approved. Pool capacity settings/default database flags do not qualify actual availability. Existing owner decision keeps current VPS without buy/upgrade/repeated probe.

## Current review snapshot SHA-256

- backend/internal/modules/functions/workerengine/README.md: 0ac3783b9bb1321483724fec67d7d27fa0a046920025a50c19c151a735ce7a71
- backend/internal/modules/functions/workerengine/cipher.go: 88f281da51c7606cae96bc69ed34ceac2fb69d8bdbc7fe6add3c8220f1e070c4
- backend/internal/modules/functions/workerengine/claim.go: adabf5af15c1a0a148b4b28fa933d8c6282918d6c245ef1872bc75efcdf96ceb
- backend/internal/modules/functions/workerengine/contracts.go: fccdad2ee451a4c57710a75b609ef4f086f81fc005122147f5c3bbac41851150
- backend/internal/modules/functions/workerengine/proof.go: 37503ebae2d30bb8907d854f651dceb6a2f31d5375ff7e4c53243ec372b54055
- backend/internal/modules/functions/workerengine/recovery.go: 2185b9c1181af3dd7d60219f9d5950fde7679cf5c773cb10e3d6437d9a185638
- backend/internal/modules/functions/workerengine/review_test.go: 7de10bfb964db9d1e9715f9db764198f080ee5734f18e16307ea2b8c8391c8ee
- backend/internal/modules/functions/workerengine/settlement.go: 425333ab0e1ec68fefa867a522494f5247f92ef3f2f53ebd4b6ca8b0e362b1e4
- backend/internal/modules/functions/workerengine/state.go: 5c9aac193208a5411788dad39ac1abf69f6237820ef5724252b0e32b1f50fb45
- backend/internal/modules/functions/workerengine/terminal.go: b739abeae5d0ce535a2ab25f84bf202dc5fdeec7308316f86ed59a8586ea4898
- backend/internal/modules/functions/workerengine/terminal_test.go: ff39c23e18f6eaf8df8cdb8d9b6c8e9e3e57722c6b843685f7740a727fc79aed
- backend/internal/modules/functions/workerengine/workerengine_test.go: ccff44706efc9bba0acfc1c375a0c31b5f8506ef997ce57d0a14bd2be652359a

## Final correction follow-up

Updated: 2026-12-11T18:23:22.153576+00:00

WE-03 scoped correction independently PASSED. Per-candidate qualification has250ms child context/savepoint; timeout/aborted SQL falls back to a fresh authenticated pool→project deferral transaction. Each invalid candidate commits30s deferral, held reservation and generic real deferral audit; all candidate project/function/resource locks release before the next fresh transaction. Request work bounds8candidates/5seconds. Selection's logical project turn uses latest actual physical assignment OR actual system job.claim_deferred audit for the fixed pool, so expired backoffs cannot recycle ahead of unexamined qualified tenants. No physical lease is fabricated. Dedicated migration003indexes support bounded newest-turn probes; no new entity or rewrite of canonical290research constraints occurs.

Reviewer two-owner invalid-first/valid-second regression passed;17invalidprojects plus1valid slow-poll/restart eligibility simulation passed within3bounded requests after shifting all queued availability/creation timestamps together to preserve ordering. An earlier attempt of this larger fixture failed on my repeated global storage_key (C021), not scheduler behavior; reviewer corrected it to unique keys before successful independent run. Initial two-project pre-correction failure was genuine. That fixture-construction failure is not claimed as proof of a second source bug.

Final independent go test -race -count=1 -json workerengine/workerapi/migrations: workerengine26/privateAPI25/migrations10pass,0fail/skip; matchingvet3packages exit0. Log .run/functions/worker-engine-final-fairness-reviewed.jsonl. Includes actual local PostgreSQL pg_sleep cancellation and fresh transaction deferral, index-plan fixtures, corrected build allocation, lost-key held reservation, execution/readiness settlement/success proof/terminal replay and delayed success callback rollback. No remaining blocking defect found within reviewed local engine source snapshot. Scoped source review PASSED; real adapters/runtime/stage/infrastructure/full scheduler-load acceptance remain pending.

### Final SHA-256 snapshot

- backend/internal/modules/functions/workerengine/README.md: 99b30ba1e8b7d4170a75b7ac0dd876aeba379ead23eb7e3a9d99a9a3d6fa2d06
- backend/internal/modules/functions/workerengine/cipher.go: 88f281da51c7606cae96bc69ed34ceac2fb69d8bdbc7fe6add3c8220f1e070c4
- backend/internal/modules/functions/workerengine/claim.go: 88e6ea8218130b4dce5611b205ec9038dff574bdd452e59491f52779c0229810
- backend/internal/modules/functions/workerengine/contracts.go: fccdad2ee451a4c57710a75b609ef4f086f81fc005122147f5c3bbac41851150
- backend/internal/modules/functions/workerengine/fairness_test.go: 452c223a72ce913cc1e51f9d77d889b35dbff8590e393fbbc2da28cbbdd28ac7
- backend/internal/modules/functions/workerengine/proof.go: 37503ebae2d30bb8907d854f651dceb6a2f31d5375ff7e4c53243ec372b54055
- backend/internal/modules/functions/workerengine/recovery.go: 2185b9c1181af3dd7d60219f9d5950fde7679cf5c773cb10e3d6437d9a185638
- backend/internal/modules/functions/workerengine/review_test.go: ace48e24b688f57e40b815d149440aa33fe7b2f809c9d0e31b7c4eea92349bf2
- backend/internal/modules/functions/workerengine/settlement.go: 425333ab0e1ec68fefa867a522494f5247f92ef3f2f53ebd4b6ca8b0e362b1e4
- backend/internal/modules/functions/workerengine/state.go: 5c9aac193208a5411788dad39ac1abf69f6237820ef5724252b0e32b1f50fb45
- backend/internal/modules/functions/workerengine/terminal.go: b739abeae5d0ce535a2ab25f84bf202dc5fdeec7308316f86ed59a8586ea4898
- backend/internal/modules/functions/workerengine/terminal_test.go: ff39c23e18f6eaf8df8cdb8d9b6c8e9e3e57722c6b843685f7740a727fc79aed
- backend/internal/modules/functions/workerengine/workerengine_test.go: ccff44706efc9bba0acfc1c375a0c31b5f8506ef997ce57d0a14bd2be652359a
- backend/internal/modules/functions/migrations/003_claim_fairness_indexes.sql: 22ccad1e0a111b8cbdbf8302a285093cfa3010595bd9c11eca6c38e0301384b4
- backend/internal/modules/functions/migrations/migrations.go: dcfec85e3a19c88b21567738573009910c832a4b0f087952cea4c6db8d2eaf99

## Native ledger fixture adaptation checkpoint (authoring still active)

Root/database author explicitly authorized updating only reviewer fixtures to the new storage contract. Both separately seeded build fairness graphs now call pinBuildReservationFixture with historicalv1 (full strict source/runtime/manifest/profile fields,100MiB historical hold). Simulated result callback inserts explicit known-uncharged0 object metadata and returns singleton StorageObjectIDs, omitting deprecated NewStorageBytes. Missing/invalid returned ID still fails the persisted-proof test. The intended assertions and physical provider/lease/deadline/fairness negative boundaries remain unchanged.

Reviewer-only `go test -race -count=1 -json ./internal/modules/functions/workerengine -run '^TestReview'` passed11cases/0fail/0skip, `.run/functions/worker-ledger-reviewer-fixtures.jsonl`. This is fixture compatibility on active author source, not independent approval of the still-changing native worker/execution ledger integration. Final author freeze and complete rerun remain pending. No production file changed by reviewer.

## Frozen native storage integration independent disposition

Database author froze workerengine/execution source at2026-12-11T19:57:45Z; root confirmed source scope and native application input fixture integration. Independent full race rerun across workerengine/execution/workerapi/application passed100test/subtest cases (workerengine31,execution24,workerapi25,application20),0fail/0skip; `.run/functions/native-ledger-engine-independent.jsonl`. Four-package vet passed. This supersedes the active-source reviewer-only11case checkpoint above for current storage integration acceptance. Actual disposable PostgreSQL and local mTLS transport execute; qualification/success/teardown/metering/custody remain synthetic trusted hooks. No handler or real VM runs. No SDK source is approved by this review.

Read native integration: execution admission requires current known charged verified input and exact byte length, never adopts unknown legacy rows; queued cancel/recovery accepts only exact native reservation and zero lifetime consumption. Worker reservationInfo uses native execution/build validators before completion effects and exact deadline/tenant/resource ancestry. SuccessAccounting rejects nonzero advisory bytes; build/execution successes require exact singleton submitted artifact/result object identity and persisted matching native version/result, readiness has no storage object list. Native ledger charges only known uncharged objects, uses shared known charges without double charging, settles only remaining hold and retains already charged log bytes on canceled/revoked work. Physical teardown, current success authority and final time fences remain mandatory; quota/running state/usage/terminal metadata/replay commit together. Missing key/authority/unknown marker retain custody/counters.

Full current tests include v2 artifact100MiB plus16distinct64KiB log objects/log_chunks under verified WithAuthority consuming exact101MiB, v1 overspend denial with no version leak, replay without duplicate charge, canceled runtime-revoked build retaining charged logs while releasing remaining hold, unknown artifact rollback, native charged input contract, and all prior reviewer deadline/teardown/fairness/proof cases. Synthetic metadata does not prove actual artifact bytes, log writer redaction/transport, result custody or host qualification. Historical v1 reservation is exactly100MiB combined; v2 changes resource/profile binding to101MiB; historical admission-policy digest is syntactically retained, not independently re-derived during cancel settlement.

Scoped LOCAL source review PASSED for this frozen native storage integration. No new blocking defect found. This does not qualify real Successes/Metering/Teardown/Assignments adapters, native gateway intent/oracle/accounting deployment, actual runtime language lifecycle, private remaining W routes, scheduler/retry orchestration, Development/Staging, all-service integration or full platform acceptance. Root005usage rollup migration is a separate independent review assigned to database agent; this review does not independently approve that SQL or claim operational rollups based on test schema availability.

Current snapshot SHA-256:

- backend/internal/modules/functions/execution/README.md: 546bbdfce11245aa5aeedf1572b9f9df80e20184d6c2bc77b71223ee901b0961
- backend/internal/modules/functions/execution/accounting_test.go: 422fb4e44eb9033306b655cbe750f480c7f7c18cfe83d2387b61b31fd77681fd
- backend/internal/modules/functions/execution/admission.go: 39d0c283492f7116755c599d30fd0f28a5e0e81efd1f5bf47ffc113bdeddad58
- backend/internal/modules/functions/execution/cancellation.go: acfeaa8e16641e4f7a952ba623953a1f368bee5eee69cc16c44507b4fafc35ab
- backend/internal/modules/functions/execution/execution_test.go: 47c33d6f7f6f19c2ea62889c1c8657868892859d6954bfc1a0bdd60376e8c408
- backend/internal/modules/functions/execution/model.go: e7b6ba32965b88eb3deb002029f787f227e537c944e14283ab761255e8933b8c
- backend/internal/modules/functions/execution/rates.go: a456ae2748bcc36fb030337164f3339adddfe91cbb664a0e240c9ef7a8e93375
- backend/internal/modules/functions/execution/recovery.go: bc58ee80db6f43234de98704e6f723003f0ea72b40bf5793d6912318e4fbf781
- backend/internal/modules/functions/execution/reservations.go: 6157e4a496160a5bfb13447532de299f6c4326ae068d0030a67e1d720acc25e4
- backend/internal/modules/functions/execution/reservations_test.go: 1722786941d06e5a10ca12c6c18e053791fb33d0aba522032bdc5369bac79b6c
- backend/internal/modules/functions/execution/review_test.go: d3b07eadb3152334724a34dce9f454293822df827635e99413da662e28cb99b6
- backend/internal/modules/functions/execution/store.go: f0463569991f358cf93ead5c45d21675725589ac078ba56c9977b7bcba1eba5e
- backend/internal/modules/functions/execution/unavailable_test.go: 904d3a7b048b308b4cbaa513311d4213bd94512eede378acbde6057a58c048c9
- backend/internal/modules/functions/workerengine/README.md: 456e8a5972deb9a4e357af2af7223d09b24326012aed8499a8ad72bb29c5bbc0
- backend/internal/modules/functions/workerengine/accounting_fixture_test.go: 41980d64cb86b66d787abc890d11dcfd90e508695db8d085c94cae2b8d0fc437
- backend/internal/modules/functions/workerengine/accounting_test.go: d19ba698b01da7e14b6831d9cf8bedba62b3090491433307852b68c4c871746f
- backend/internal/modules/functions/workerengine/cipher.go: 88f281da51c7606cae96bc69ed34ceac2fb69d8bdbc7fe6add3c8220f1e070c4
- backend/internal/modules/functions/workerengine/claim.go: 88e6ea8218130b4dce5611b205ec9038dff574bdd452e59491f52779c0229810
- backend/internal/modules/functions/workerengine/contracts.go: b361dbeb3981419ee963e1d06dbb0f09586858f19ae63d430fca37fac33e4da2
- backend/internal/modules/functions/workerengine/fairness_test.go: 5dd1f096366ec737f1c190e0ebf3433f6a1fddb39ad101b53d4bae878c018de0
- backend/internal/modules/functions/workerengine/proof.go: 37503ebae2d30bb8907d854f651dceb6a2f31d5375ff7e4c53243ec372b54055
- backend/internal/modules/functions/workerengine/recovery.go: 2185b9c1181af3dd7d60219f9d5950fde7679cf5c773cb10e3d6437d9a185638
- backend/internal/modules/functions/workerengine/review_test.go: 8f07f563045b0f3aaccfc54452bb8ccd00df284ffdaebfe5f4d6c787cd8c132a
- backend/internal/modules/functions/workerengine/settlement.go: 1c6767154eb646871ad35157df43af6b9a64c3632dad9a74f12627526aef8798
- backend/internal/modules/functions/workerengine/state.go: 5c9aac193208a5411788dad39ac1abf69f6237820ef5724252b0e32b1f50fb45
- backend/internal/modules/functions/workerengine/terminal.go: 771283e876e4fdbab51b61ebfc350538e76e1a8af6389d35032af30bb215029e
- backend/internal/modules/functions/workerengine/terminal_test.go: 5300ca51ef8119ca4bebf641e32f584e140fcf4b0988522f9a02dc20cc2e1208
- backend/internal/modules/functions/workerengine/workerengine_test.go: df2ae9ccfe168c8ed1a09a1814baecc32359df383314f61d09a1b93027883de8
- backend/internal/modules/functions/application/application_test.go: f0aa186ac692e7d05740eb8ddf2b0789d39fe83771fc194cb9b260f76c74053f
- backend/internal/modules/functions/application/review_test.go: 1a0ca7743e6bbcc62f7ee39334b9c4cfcac3490f30eb07db9a010458d1f3e8f2
- backend/internal/modules/functions/workerapi/server.go: c235bfe77c60193c51f287742a2105b4685687e132afaa486f6fa8cdbe878c72
- backend/internal/modules/functions/workerapi/engine_http.go: 86510f1b90b0a22510166a8a9105ae9a344c0cbb026810018fcf8246bdf863b6

## Signed readiness fixture compatibility follow-up

Root authorized reviewer-only adaptation after the database author's signed readiness profile consumer changed. Only readiness branch now calls author-owned prepareSignedReadinessFixture, using actual deployments.Prepare and owned synthetic Ed25519/profile metadata with known-charged artifact. Removed the legacy manual readiness deployment/job insert (helper creates the job); execution branch remains unchanged. This validates fixture compatibility, not real host/image/worker qualification or independent production engine approval (root owns that review).

Reviewer-only `go test -race -count=1 -json ./internal/modules/functions/workerengine -run '^TestReview'` passed11cases/0fail/0skip; `.run/functions/readiness-profile-reviewer-refresh.jsonl`. Reviewer test frozen for root's combined regression.

- backend/internal/modules/functions/workerengine/review_test.go: b5f2f30c978b9eb127963f41fb1867da516c8c78a84f5225daf7e5e66a3c2ebb
