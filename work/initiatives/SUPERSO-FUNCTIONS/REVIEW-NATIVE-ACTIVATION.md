# Independent native activation review

Reviewer: sdk agent, independent of root M27 author; no approval of reviewer's M08 or SDK source. Scope: control activation.go,activation_http.go,activation_test.go, Store.ActivationValidator and RegisterOwner conditional registration, with persistence transaction reuse read for dependency verification. Source review not final acceptance; NA01 blocking.

## NA01 replay projection integrity — reproduced

A successful synthetic qualified activation persists its canonical deployment projection in the M27 cache. Replacing that private response_metadata with {} makes native ActivateDeployment return nil error with zero deployment ID; the owner HTTP adapter would report200 with invalid required public fields. Underlying persistence.Activate only json.Unmarshal's replay metadata without required-key/type/path/immutable-row/projection checks. This is a metadata/corruption robustness contract defect exposed by the new native route, not evidence that a tenant can write private SQL/cache rows.

Reviewer real disposable PostgreSQL regression TestReviewNativeActivationRejectsCorruptReplayProjection reproduces the explicit success assertion failure; `.run/functions/native-activation-review-regression.jsonl`. Extended reviewer matrix covers empty/null, omitted required cancel_requested:false, foreign project/deployment/function/version/configuration, changed environment, nonactivation state, canceled:true and unknown private field. All12malformed variants return accepted success on the initial reviewed source; `.run/functions/native-activation-review-matrix.jsonl`. No fake file/runtime/worker executes; fixture qualifier is explicitly trusted simulation. Require strict full canonical cached wire and target/immutable identity validation, while preserving historical successful replay semantics and never reactivating a pointer during replay. Root notified; author correction/re-review pending. Reviewer changed only activation_review_test.go and this record.

## Positive source scope and remaining gates

Initial whole current control tests (including root activation author11cases) passed as part of M08 author run165combined cases; that author run is historical cross-package regression, not independent M27 approval. Native wrapper validates principal/path/key/generation and resolves actual project/current-environment/function/deployment ancestry before selecting persistence service. Current project owner/environment/active/deletion fence is rechecked under native project transaction; existing pointer CAS, current qualified runtime/verified artifact/succeeded build, unrevoked secret references and mandatory fresh ActivationValidator govern new effects. Validator bool means revokeExisting, not approval; nil/error denies new activation. Failed replacement preserves current pointer/generation; stricter policy activation can fence old capabilities via existing persistence engine. No duplicate auth/lifecycle implementation introduced. HTTP reuses strict origin/query/JSON/idempotency guards and native JWT/request accounting registration, canonical M27path and Deployment DTO. No qualified native validator is installed in main; real activation remains503/blocked.

The synthetic graph has no actual source artifact signature, execution image/worker qualification or host readiness. Production ActivationValidator, actual source/build/readiness/deploy lifecycle, rollback/disable/cancel/full-service/cross-SDK/Development/Staging and release acceptance remain open. Passing metadata pointer tests cannot qualify execution. No shared environment, provider, tenant handler or remote host used.

## Initial reviewed snapshot hashes

- backend/internal/modules/functions/control/activation.go: 5840237b22d1b475592249f3912218c9cb6e3f129b852f13c57bbddb900c9d47
- backend/internal/modules/functions/control/activation_http.go: 250b26ce124998dc7f0ef431e4f244596184ea072e7641997ab76955af310b3b
- backend/internal/modules/functions/control/activation_test.go: cf72a4ce647c0d4305d22cbe4cb94b6ad7e86dc0bdf831710bba0f8435050d28
- backend/internal/modules/functions/control/store.go: 2219e714887d197a54a2a12201e3ab00be8d226222ddf361534332def7e36f0e
- backend/internal/modules/functions/control/http.go: 6264f9019cbdf96d4ebe46363b73054fe2b2bcbc6f2877ba76d6c57f6ae915be
- backend/internal/modules/functions/control/activation_review_test.go: eaaa3f312c6972d073f6aaee03a997f8f9819abafe76124a97fb393d42c6f317
- backend/internal/modules/functions/persistence/mutations.go: 436ae6b2c6f476454e1bb15f9df893b874fdc58d03570e301cd4e7a7a1d2ccb0

## NA01 correction and independent disposition

Root corrected persistence.mutate plus new wire_reply.go under project transaction. Exact required M27/M04 private projection keys are checked before both fresh commit and successful replay; status200 and exact function_id cache row required. M27 reply target/project/environment/function, active/noncanceled state and all immutable version/configuration/creation-time fields are checked against bound request and actual target row. Missing required false, null/empty/foreign/mutated/unknown metadata fails closed. No author production edit by reviewer.

Independent targeted M27 correction run passed24cases (author11 plus reviewer13matrix), `.run/functions/native-activation-correction-independent.jsonl`. Added final reviewer historical case activatesA thenB, commits a disabled generation3/no-active-pointer fence, then repeats A's original key: original immutable success projection returns and current disabled state/generation/pointer remain unchanged. This is a metadata fixture simulation of committed owner disable, not actual sandbox cancellation or readiness proof.

Final full `go test -race -count=1 -json ./internal/modules/functions/control ./internal/modules/functions/persistence` passed143test/subtest cases (control124,persistence19),0fail/0skip; `.run/functions/native-activation-final-independent.jsonl`. Targeted vet for both packages passed with no diagnostics. All12NA01corruption variants pass their deny assertions; original successful replay semantics preserved. Root's separately authored M08 reviewer tests are included as regression only; this reviewer does not independently approve own M08/source/SDK work or root's M08 route integration.

Scoped LOCAL M27 native wrapper/registration and referenced replay helper correction review PASSED. No remaining blocking defect found in this scope. Production fresh activation validator, actual artifact/configuration/grant/custody/current storage eligibility/readiness/worker evidence and full language/host/stage lifecycle remain mandatory unimplemented/unqualified gates. Nil fresh validator still denies new native activation. Cached historical success is an acknowledgment of a previous transaction, never current liveness or renewed effect authority. No full platform/Development/Staging/release/production acceptance. Reviewer source frozen.

Final correction snapshot SHA-256 (registration/Store hashes identify whole files; reviewed delta is activation-only):

- backend/internal/modules/functions/control/activation.go: 5840237b22d1b475592249f3912218c9cb6e3f129b852f13c57bbddb900c9d47
- backend/internal/modules/functions/control/activation_http.go: 250b26ce124998dc7f0ef431e4f244596184ea072e7641997ab76955af310b3b
- backend/internal/modules/functions/control/activation_test.go: cf72a4ce647c0d4305d22cbe4cb94b6ad7e86dc0bdf831710bba0f8435050d28
- backend/internal/modules/functions/control/store.go: 2219e714887d197a54a2a12201e3ab00be8d226222ddf361534332def7e36f0e
- backend/internal/modules/functions/control/http.go: 6264f9019cbdf96d4ebe46363b73054fe2b2bcbc6f2877ba76d6c57f6ae915be
- backend/internal/modules/functions/control/activation_review_test.go: a4c5e7fa8a892b69bf9d2c9016c81ef06561b3273eb23b1d7e4545a7492e876b
- backend/internal/modules/functions/persistence/mutations.go: 26b778b5d4f4e596db29acc1706c9eba03bb81e9dfb28f7a76516aba5d2abd71
- backend/internal/modules/functions/persistence/wire_reply.go: af0916e6a9f61b7de326938aac1e01a937c727152357b7158c0f8b568402760d

## Root M08 registration-only follow-up (no M27 logic change)

Root added conditional RuntimeValidationService registration immediately after the existing native dashboard JWT/no-store/encoding/request-accounting prefix, before static catalog/dynamic runtime routes. Independent source review covers ONLY that root-authored assembly delta and runtime_validate_native_test.go; this reviewer does not approve own M08core. Root separately independently approved the core in REVIEW-RUNTIME-VALIDATION.md. Native assembly test exercises actual JWT/current account lookup, SQL-backed service and owner accounting:401anonymous/403foreignOrigin/200static response then422revoked registry despite prior cache; source/build/job counts stay0. Qualification metadata remains synthetic.

Independent targeted native assembly plus M27 author/reviewer regression passed26test/subtest cases,0fail/0skip; `.run/functions/runtime-assembly-independent.jsonl`. Control vet passed. Scoped root M08assembly-only review PASSED; M27 registration behavior unchanged. No full language/source/worker/readiness/Development/Staging or own SDK/M08core approval.

Refreshed whole registration file/root integration test hashes:

- backend/internal/modules/functions/control/http.go: 41ab2c67d60969e51f7fd115bbed1db0c9d536af01bd80fcb673ff8a6a16b02b
- backend/internal/modules/functions/control/runtime_validate_native_test.go: db7dacf791c070569983b84966fd968acea2928daacf55b13501650a65becc89

## Migration006 immutable-plan fixture adaptation

Root authorized reviewer-only historical activation fixture correction: generation1 replacement is now a newly inserted ready deployment referencing the same immutable version/configuration, rather than UPDATE of an existing expected-generation plan. This aligns with006 immutable readiness references and does not weaken historical replay/disabled-pointer assertions. Native M27 author+reviewer targeted race run passed25cases/0fail/0skip; `.run/functions/native-activation-immutable-plan-refresh.jsonl`. No production edit or additional source approval. Reviewer fixture frozen again.

- backend/internal/modules/functions/control/activation_review_test.go: d7ae86757a8a2207fb708a5f689209364a9679d2cd7fec474274a965114560b9
