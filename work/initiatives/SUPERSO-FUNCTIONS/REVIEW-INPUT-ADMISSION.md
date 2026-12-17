# Independent transactional input-admission review

Task input-admission-independent-review: pending → inprogress → approval → passed
for the scoped LOCAL SOFTWARE review. Reviewer artifact_runtime; author database
specialist. Updated 2026-12-11T22:43:40.233956+00:00. Candidate feature/superso-functions at base
ceae0d359e3d7c0721fc16dd54b6307204ed96dd plus exact working-tree hashes below.
Reviewer wrote ONLY execution/input_admission_review_test.go and this record.
No implementation source was changed by reviewer. This supersedes the earlier
partial/held record; actual crypto/infrastructure/stage/full IMP gates stay open.

No confirmed blocking defect found in this scoped implementation. Unproven
read-only concerns from the partial checkpoint are not reported as findings.

## Independent evidence

- Original4-package baseline independently reproduced93reported test/subtest
  passes: execution44, nativeauth3, workerapi25, application21; vetall4 PASS.
-24new reviewer cases passed, using actual disposable PostgreSQL/ledger and
  explicitly SIMULATED publication/MAC/policy hooks.
- Final4-package race run129reported passes: execution68, nativeauth3,
  workerapi37, application21;0failures/skipped testcases. Vetall4 PASS.
- Exact scoped author input/admission/application source hashes match
  INPUT_ADMISSION_EVIDENCE.json; scoped source plus reviewer fixture unchanged
  before/after final checks. These are NOT claims that the entire repository or
  all4packages were frozen: workerapi grew25→37 during separately owned W03 work.
  Those37checks are compatibility reproduction only, NOT independent W03 approval.
- Evidence .run/functions/input-admission-review/{baseline.jsonl,
  baseline-vet.log,reviewer-tests.jsonl,final.jsonl,final-vet.log,
  baseline-source.json,final-source.json}. Distinct runs are not summed together.

Reviewer checks:

1. Fingerprint/Publish mutation of their detached raw body buffers and local
   AuthorizedInput values cannot retag original canonical request or SQL object.
   Large integer lexeme900719925474099312345 remains exact.
2. Wrong published ID, SHA, object kind, unknown charge state, used/reserved quota
   delta, quota policy, MAC or plaintext length each deny. The actual charge,
   object creation, execution/job/reservation, ordinary buckets and replay roll
   back; the independent committed attempt rows remain.
3. Null entire attempt state, null recent list or future timestamp fails closed
   and never reaches a second publication. No reset-to-full corrupted budget.
4. Retired/unavailable historical MAC key denies exact replay without publishing
   under a new active key; restoring old verification capability recovers the same
   durable handle. Current revoked application key cannot read even cached
   invocation authority or reach fingerprint custody.
5. One failed publication plus two valid new requests consumes the3-attempt burst
   while permitting both valid admissions; fourth attempt denies. Independent
   same-ceiling budgets do not halve admissions or erase failed request counts.
6. Valid foreign-project function row is denied before fingerprint/plan/publication.
   Missing qualified execution policy never reaches Publish.
7. Actual Fiber A01 handler returns503 for legacy-only Service, nil publisher and
   mismatched Database publisher; it never calls legacy Admit or InputCustody.

Existing reproduced tests additionally cover current key/function/runtime/artifact/
allowlist/quota denials, nil/typednil adapters, exact body precision/lexical-number
conflict and MAC rotation, concurrent same-key publication once, failures before/
after charge, cached history after disable, strict JSON/body/encoding limits,
key clock expiry AFTER custody IO, async202 and sync only real persisted terminal
state with matching typed result. Invoke-only sync authority remains separate
from A02/A03 read permission; A01 expired result returns accepted handle while
A03 preserves410. These are trusted fixture terminal outcomes, not executed
functions or real result encryption.

## Source/security assessment

Current native principal/project/environment/fence and function ancestry precede
publisher access. Nil/typednil/mismatched DB denies. Native SQL project/function
locking serializes actor/config changes. Fingerprint/Plan are contractually
nonpublishing. First bounded transaction commits only authenticated request-
attempt state; exact existing replay remains free. Second bounded transaction
uses the existing global admission fence, repeats current scope/deployment/policy,
quota/rate and qualified execution checks before publication. No upload-before-
Admit fallback remains in ordinary A01.

Publisher receives THIS SQL transaction and a detached value-only authorized
binding: tenant/function/deployment/configuration/epoch/deadline, intended object,
keyed fingerprint, exact canonical body SHA/length/new charge and idempotency key.
Native postchecks enforce exact charged verified input identity/content metadata,
explicit historical-key MAC, expected used-storage delta and unchanged other
quota fields. Current actor clock and absolute DB deadline are checked after IO.
Input charge, execution, job, reservation, ordinary rates, audit and replay commit
atomically. Publication failure cannot roll back the already committed attempt
throttle. Old public wire A01–A04 and five-method SDK behavior remain unchanged.

Canonicalization validates bounded finite/duplicate-free JSON with UseNumber and
sorted-key marshaling; whitespace/object order normalize without float64 rounding.
Lexical numeric1/1.0/1e0 intentionally differ. Cache holds keyed fingerprint/key ID
and safe Accepted projection, not plaintext input. Historical MAC availability is
required, never silently replaced after rotation. Original cached accepted handles
may survive disable without creating new work; new disabled invocation denies.

## Actual cipher-custody contracts still missing

This review approves no nonexistent native publisher. Required integration:

- A qualified encrypted private gateway adapter, bound to Store.DB and using the
  passed transaction, must verify actual signed encrypted receipts/content and
  native ledger transitions. It must NOT commit, open another Core transaction
  reacquiring project/quota locks, publish from Plan/Fingerprint, retain plaintext
  logs/traces or provide a local plaintext/legacy fallback.
- Dedicated purpose-separated per-stage MAC custody must bind canonical bytes to
  actual InputScope/function/actor/environment and key version. VerifyInputAtKey
  must verify actual decrypted bytes/cipher integrity and authorized historical
  key, rather than deriving an apparently matching MAC from SQL SHA alone as the
  test fixture does. Engineering Infisical/JWT/provider keys must not be reused or
  exposed to guest code. Keep all required historical MAC/wrap keys through cache
  and referenced object lifetime; revoke/restore rules must be explicit.
- Physical publication/orphan reservation and logical tenant charge are separate.
  A write that survives SQL rollback needs durable encrypted gateway journal/hold,
  exact idempotent reconciliation and erase proof. Quota/lock latency and gateway
  failures must be measured on actual qualified storage, with no fabricated zero
  physical cost or charged-state guess.
- Input/result payload expiry must coordinate exact erasure, ledger release and
  nullable execution object references while retaining required metadata. After
  fully unreferenced erasure, finalize old Core object IDs and retain gateway
  tombstone journal; a same-SHA new request must get a fresh object incarnation,
  never reuse an erased ID/key or let stale erasure delete new bytes. Preserve
  canonical uniqueness; unknown legacy charge/custody must fail closed pending
  explicit reconciliation.
- Native result reader/waiter and worker admission must use the same current
  scope/DB/custody domains. Durable trigger producers need an explicitly qualified
  transaction-safe admission seam; do not call a new Store transaction while
  holding the same project lock or invent owner/application identities.

All tests use self-owned disposable clusters, test-only real SQL ledger writes
and SIMULATED crypto/qualification/publication/result/actor fixtures. No actual
cipher store, signer/key service, private upload, runtime, handler, dependency
script, VM, paid provider, engineering secret, shared-stage API or Production
operation ran. Existing nativeauth token tests are local middleware/SQL evidence
only. Real encrypted custody, physical orphan/restore/retention, qualified worker/
language/SDK/dashboard workflows, Development/Staging runtime acceptance and all
full IMP/platform/release gates remain OPEN. No task DONE or published/prod
readiness follows from this scoped review.

## Candidate SHA256

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/application/application_test.go` | `01ebab5ae4426463dd51ed31093efa9f25403c31eaa0c865d2f95bdefed41e14` |
| `backend/internal/modules/functions/application/contracts.go` | `45f996ef6a72784a33bf3e92ad9207907f02c722baf6dc863f7ecd6145919df2` |
| `backend/internal/modules/functions/application/http.go` | `26b78ba371bd409de2170fc52759db3c5fbd16ae25088b8c2f6a6715fc32b305` |
| `backend/internal/modules/functions/application/input_fixture_test.go` | `5cf6951b2188a4c05ba0d08a8b91302af5276085869d22d58df264d3947e9b2f` |
| `backend/internal/modules/functions/execution/accounting_test.go` | `422fb4e44eb9033306b655cbe750f480c7f7c18cfe83d2387b61b31fd77681fd` |
| `backend/internal/modules/functions/execution/admission.go` | `87395396450d0a10cf5da17bcd7f368092164962bc2ca10cf8b81a0b6a9dc72e` |
| `backend/internal/modules/functions/execution/cancellation.go` | `acfeaa8e16641e4f7a952ba623953a1f368bee5eee69cc16c44507b4fafc35ab` |
| `backend/internal/modules/functions/execution/execution_test.go` | `ac922a628c0c448f3d04a07ffd944bc2f28cb24c633b57cbdbac13c2f5e76e4f` |
| `backend/internal/modules/functions/execution/input_admission.go` | `131ac7bc88adbdcea3e60aa634946861ca5aa33f2f6294b0a320d187195067f4` |
| `backend/internal/modules/functions/execution/input_admission_test.go` | `493c9aa0d17ec3e36951fc340145e22fc24974114b181f017228b0644910e6aa` |
| `backend/internal/modules/functions/execution/input_attempt.go` | `6b86d265d6e1495268cf9618ef1f13ab5f05cc245e7d90cdb698969220abbedf` |
| `backend/internal/modules/functions/execution/input_cache.go` | `7a4691887629c6b1ba2a2d331b94f07ab12208c7f488176bd06d40f533dc9557` |
| `backend/internal/modules/functions/execution/input_contract.go` | `48ea2fb58064d47fc877c708e82f1181b79f90528b24c97a42ff270a6d4df535` |
| `backend/internal/modules/functions/execution/input_fixture_test.go` | `582e002929102725b0a10ec68b90f9f45d99710e33296e146f0f14cc272fca96` |
| `backend/internal/modules/functions/execution/model.go` | `4ca6f2fcac713cab8b711babca8659e25db2f0ac078b5834f927b8f0e543ba1d` |
| `backend/internal/modules/functions/execution/rates.go` | `a456ae2748bcc36fb030337164f3339adddfe91cbb664a0e240c9ef7a8e93375` |
| `backend/internal/modules/functions/execution/recovery.go` | `bc58ee80db6f43234de98704e6f723003f0ea72b40bf5793d6912318e4fbf781` |
| `backend/internal/modules/functions/execution/reservations.go` | `6157e4a496160a5bfb13447532de299f6c4326ae068d0030a67e1d720acc25e4` |
| `backend/internal/modules/functions/execution/reservations_test.go` | `1722786941d06e5a10ca12c6c18e053791fb33d0aba522032bdc5369bac79b6c` |
| `backend/internal/modules/functions/execution/store.go` | `9d6cbe77453e9ce8dbceea000c289d84322ff1aaecedc8abe72d0b2a700866f7` |
| `backend/internal/modules/functions/execution/unavailable_test.go` | `904d3a7b048b308b4cbaa513311d4213bd94512eede378acbde6057a58c048c9` |
| `backend/internal/modules/functions/execution/input_admission_review_test.go` | `e0e3ea66ba62139463a09e0ba0e72ad1669140e8281338af73a2437a6a832015` |
