# Independent function deletion/audit HTTP review

Reviewer: sdk agent, independent of artifact_runtime deletion author and root HTTP integration. Updated: 2026-12-11T18:41:28.423626+00:00

Scope deletion/**, root control/deletion_http.go/RegisterOwner registration and native Delete/operation/audit assertions added to update_test.go. Reviewer owns deletion/review_test.go/control/deletion_review_test.go and this record; no production edits. Private disposable PostgreSQL/native migrations only; signed proof, provider effect and storage-ledger callbacks are **SIMULATED**. No bytes, VMM, host, encrypted gateway or actual provider erasure is qualified/executed.

## Evidence

Independent go test -race -count=1 -json deletion/control returned deletion9/control32test/subtest passes,0fail/skip; matchingvet2packages exit0. Log .run/functions/deletion-reviewed-final.jsonl. After supplying complete schema-shaped response fields to the wire-only fixture, focused final TestReviewDelete passed again; .run/functions/deletion-wire-reviewed-final.jsonl. No failed test is relabeled pass. Native JWT and actual SQL stores in root update_test.go exercise delete202/replay/poll/audit, duplicate/stale CAS denial and real draining state. Reviewer wire fixture tests only parser/dispatch/no-store, not authentication.

## Verified local boundaries

M05 owner/project/current environment/archive/durable-project-fence authorization precedes generation CAS and24h immutable replay. Generation/policy epoch, deleting/disabled/pointerclear, trigger disable/schedule deletion and build/execution/readiness cancel intent commit with real operation+audit+replay.202meansdraining, never unverified purge. Jobs/reservations are not forged terminal or released. M60 only projects function_delete/secret_delete/retention_cleanup; private project fences/unknown kinds remain hidden. M59 projects exactly10canonical fields, excludes private metadata, signs purpose/owner/project/filter/sort/environment/logical timestamp cursor and rejects tamper/rebinding. Logical timestamp cutoff is not retained MVCC/commit-consistent snapshot.

Cleanup waits for terminal jobs and settled reservations, then binds exact function/generation/epoch/operation/environment/ordered physical lease and object snapshots. Distinct purpose signatures, issuer keys, canonical payload, current issuance/expiry<=5min and snapshot hash validate before/after settlement+sweep. Providers receive defensive copies and must not acquire parent SQL locks; trusted callbacks honor the30s context. Reviewer mutating snapshot proof is rejected before settlement and cannot shrink original erase scope. Missing providers/accounting leave draining. Shared/outbox-retained objects remain intact, and deletion order is ancestry scoped with function/operations/replay/audit/daily aggregates retained as documented. User cleanup endpoints/force overrides do not exist.

External effects cannot roll back with SQL. Reviewer simulated eraser effect followed by ledger failure verifies function stays committed deleting/disabled/pointerNULL and operationdraining even when metadata sweep rolls back. Retry with fresh exact proofs may finish tombstones; it never reenables function or recreates bytes. This proves control-state saga fencing only, not real physical erasure, backup exclusion or provider idempotency. Those remain mandatory qualified implementation boundaries.

## Open software/full-lifecycle gates

- **DEL-01 cross-module integration gap, source-observed:** Cleanup tombstones unshared object rows as deleted while canonical project/environment/kind/SHA unique identity remains. buildplane.UploadSource finds an existing deleted source object and returns conflict. Recreate-function/upload-identical-archive after last reference deletion is blocked. A fresh object-incarnation/tombstone strategy is needed; naive sameID/storagekey resurrection risks stale erase retries removing new bytes. Root notified. No full pipeline reproduction or fix is claimed by current deletion fixtures; this is observed from actual two-module source and schema, requiring coordinated M05/M09 regression and independent correction review.
- **DEL-02 explicit implementation limit:** snapshot>10000leases or>10000objects returns pending. Qualified pagination/batching with durable resumable proof/erasure/settlement progress is absent. Legitimate retained busy functions can exceed this cap; it is not hardware-only and full deletion acceptance remains blocked for them. Do not turn this pending outcome into succeeded or skip into pass.
- Real Drainer/Eraser/StorageSettlement adapters, authenticated exact sandbox teardown and byte loss, charged-byte accounting, encrypted custody/orphan cleanup, durable erasure/revocation evidence, backup/restore nonresurrection and actual worker drain integration remain absent/unverified. Nil adapters safely preserve draining; no physical completion is claimed.

No additional blocking defect found in the reviewed bounded local SQL/proof/parser boundary. Scoped LOCALLY VERIFIED evidence is recorded; complete function deletion/recreate lifecycle, Development/Staging, operational/security/release acceptance and task DONE remain open until these gates close. Existing owner infrastructure decision is unchanged; no install, remote probe, credential retrieval, shared migration or production action occurred.

## SHA-256 snapshot

- backend/internal/modules/functions/deletion/IMPLEMENTATION_EVIDENCE.json: 29184b9abc6add8d5b07941ede033ec4148caeaf6f4de8ada50439bf56f76150
- backend/internal/modules/functions/deletion/README.md: 97c542214ef03fb7f11b0644b2235676d632513fe000222f41ffc28bf4a595f2
- backend/internal/modules/functions/deletion/audit.go: 0c7e1cc69df555c335e1b02a5ac33542c8e7cd09bce35befefa54c41d8aab808
- backend/internal/modules/functions/deletion/cleanup.go: 49c01bcc408bc9f8ee834ac6eacecf5d50502a5596008516e72fa05bc9eb5e45
- backend/internal/modules/functions/deletion/deletion_test.go: d126d0d159eb5d75d96a5ec2428c737aee1d810811ed167da7f59269d6e1d5af
- backend/internal/modules/functions/deletion/erase.go: 4e0f9abd2ec2dd05f39e113eb7064318a9674e20de5f2a51ee9ba8d858823983
- backend/internal/modules/functions/deletion/models.go: 5187faa5cd871ebbcd5ac5620e5741bf14e22fff670113852b208716f3277ceb
- backend/internal/modules/functions/deletion/review_test.go: a8e1af79e37414926abfc08ad31e2a9778ae3c22887a4c4a337ffdcd7e65ee4e
- backend/internal/modules/functions/deletion/store.go: 9990e97858c4669dcafa20a1a854532fe41b1c5b2af486ca9b6828ab6235bfde
- backend/internal/modules/functions/control/deletion_http.go: 36cf30f4a74d2352b8567220152601de16fbb4fe0dfffa9f3a5c78ea5c78c8b4
- backend/internal/modules/functions/control/deletion_review_test.go: 6cc7eaf3d9e6308a2b553548d50a9b760b6b53ad513de9c42ef6a7243e7f12d6
- backend/internal/modules/functions/control/http.go: 30422cd469c1312bab8ba40ca99c822264099f0d746a762168fba2d8e6907282
- backend/internal/modules/functions/control/update_test.go: 87c8c82fc92192d2b15e490505832d22a4c2595d546c45ac4ca5d69099149379

## Native storage integration correction — independent local follow-up

Author artifact_runtime/root froze the source and authorized adapting the reviewer incarnation assertion: after authenticated erasure, transactional native ledger refund and descendant cleanup, old Core functions_objects row is absent; function remains deleted/disabled with no active pointer. This supersedes the earlier tombstone-row retention expectation, without weakening preceding irreversible-provider-effect rollback fence assertions. Reviewer source changed only the final SQL expectation and explanatory comment.

Independent combined `go test -race -count=1 -json ./internal/modules/functions/accounting ./internal/modules/functions/buildplane ./internal/modules/functions/deletion` passed52cases (accounting11,buildplane30,deletion11),0fail/0skip; `.run/functions/storage-ledger-independent.jsonl`. Targeted three-package vet passed. This includes real owned encrypted-FS plus disposable-PG same-digest source lifecycle: source charged once; successful cleanup refunds native ledger/removes old Core row; old ID remains gateway-journal denied; reupload same bytes yields a new UUID/storage key; delayed repeated old-ID deletion preserves new ciphertext and one fresh logical charge. Snapshot/drain/host/key/physical quota qualification use synthetic trusted hooks; archive source is packaged, never executed. This is locally verified storage identity/accounting, not a qualified host or complete Functions lifecycle.

Read native integration confirms ReleaseErased validates exact authenticated snapshot object identities before refund; current charged bytes are refunded once, unknown legacy state stays pending, shared objects stay retained, FinalizeUnreferenced runs after descendant cleanup with FK/ref guard and retained evidence. SettleStorage is supplemental and cannot bypass native ledger calls. Full graph/ref/cleanup remains bounded10000; pagination and native scheduler/drainer/qualified erasure deployments remain open. Physical provider effects cannot be rolled back with SQL, so earlier irreversible deletion pending/retry evidence still applies.

Read source upload direct reserve/charge is atomic with source/object/audit/replay; dedup requires known charged current custody. Build native v2 reserves100MiB artifact+1MiB bounded logs, strict schema/resource/source/runtime/profile checks and ledger lifetime consumed bytes; v1 historical cancellation remains explicit and rejects mixed schema aliases. These buildplane store paths passed current local tests. This does not review yet-changing worker/execution ledger integration or approve native runtime completion proof. No new Development/Staging/public endpoint acceptance.

DEL01 fresh same-SHA incarnation software gap from the earlier snapshot is corrected/locally verified here. DEL02 >10000 cleanup bound remains unresolved. Gateway physical orphan reconciliation library was separately reviewed; its native Core oracle/accounting/private transport/scheduling remain unimplemented/unverified.

Follow-up snapshot SHA-256:

- backend/internal/modules/functions/deletion/accounting.go: 26819d25e923ebea0a05f6abddbbd087431f4a250373a97a0bda81c5c652fa15
- backend/internal/modules/functions/deletion/accounting_integration_test.go: 32baffbbd6f56e9840c2f68b0ce3e8f4ee38c0e3f7aee8e8c17dbb007e175d5e
- backend/internal/modules/functions/deletion/cleanup.go: b0829e1d325c779ef2848432f0ccb44886d992ba5cf122a894383abd212c1a68
- backend/internal/modules/functions/deletion/review_test.go: e4555adfe8b8c3b2cce41dfe5d4c140265babc36ab641e78b15d948bd03e1cde
- backend/internal/modules/functions/buildplane/accounting.go: 3ba26e6f23669b7abca14428fdfd432aa10b71ad18f0f2c851bbf09cd9ef9013
- backend/internal/modules/functions/buildplane/accounting_integration_test.go: 1e0ed9c22582bca10d1985cdf6db328fda89ce04c4e485bc7e66e2cb33f10be4
- backend/internal/modules/functions/buildplane/sources.go: b359c40f8fb8f98cfe14f734f94f3e28f7e8c432159ed0c870da8a8c93cf00f2
- backend/internal/modules/functions/buildplane/versions.go: abbfda9a20092b69f051a625d52947c5dbc8020c72bd62959cbb4b767addf0cb
- backend/internal/modules/functions/buildplane/builds.go: 6b030bd8b30d170964df300acf63a1a074a6210ca24c36ab07098726a79bd315
- backend/internal/modules/functions/accounting/erasure.go: b99af62867e64266a730f58a8e32ad826cce17d1d9c6474ace539581806fcd11
