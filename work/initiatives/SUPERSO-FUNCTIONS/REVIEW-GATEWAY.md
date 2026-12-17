# Independent encrypted gateway security review

Reviewer: sdk agent, independent of database-agent gateway author. Updated: 2026-12-11T19:00:40.316544+00:00

Scope gateway/** descriptor-relative encrypted filesystem, AEAD/key/receipt and journal bindings, durable publication/erasure, backup/restore and orphan seams. Reviewer owns review_test.go and this record only; no production edits. All payloads, keys, policy, quota, backup and signing identities are synthetic owned test fixtures. Actual AES-GCM/Ed25519 and owned filesystem operations execute; no tenant handler, untrusted source, provider, real credential, shared DB or production host executes. No review/approval of reviewer's SDK source.

## Blocking reproduced findings

- **GW-01 confidentiality:** encrypted object header embeds full plaintext ObjectSpec, including unkeyed plaintext SHA256 and storage key containing it. Ciphertext-only readers can dictionary-test lowentropy input/result/log JSON without Vault keys; execution's keyed request fingerprint does not protect this separate header. Reviewer stores synthetic input and finds its exact plaintext digest in encrypted file bytes. Signed backup manifest likewise contains sensitive plain metadata and must be separately encrypted/protected, not signature-only confidentiality. Require protected metadata/header plus qualified backup metadata protection before private payload encryption approval. No actual payload/key/hash values printed. Source log .run/functions/gateway-review-regressions.jsonl.
- **GW-02 current key revocation:** Vault wrapping policy is checked at Wrap, then may revoke while input is read; Put still publishes and returns a valid receipt because receipt signing never rechecks current wrapping-key eligibility. Reviewer input reader revokes synthetic wrapping key at EOF and Put succeeds with receipt. Require current key verification before publication/receipt (including Stat/read verification/signing seams), with no receipt on denied key and no invented logical quota release for already published files. Same log.
- **GW-03 project logical revocation:** Open reader retains shared data-root flock; RevokeProject takes exclusive data-root flock before writing protected journal. Reviewer opens reader and retains it, then1s RevokeProject context expires with no marker and reader still returns plaintext. Logical protected project revocation must commit independently of abandoned/slow data readers; physical unlink may remain pending. Existing per-read journal check is ineffective until marker is written. Same log.
- **GW-04 exact erasure journal payload:** writeMarker verifies purpose/signature but does not require signed.Payload==requested tombstone, unlike receipt/Backup. A signer returning valid signature for another project/object is persisted under current marker name; Delete unlinks requested file and returns nil. Reviewer injected wrong-scope signed response reproduces both acceptance and destructive unlink. Reject mismatched payload before durable marker or physical effect; .run/functions/gateway-journal-scope-regression.jsonl. Actual EdSigner is faithful, but the signer interface may be backed by remote/HSM/replayed responses and must bind the requested message.

- **GW-05 restore scope:** a valid signed empty backup from a fresh owned root is accepted as a completed restore over a populated root sharing the current journal; the existing object lies outside the signed snapshot and remains. Reviewer regression reaches the explicit successful-completion assertion, not a fixture prerequisite. This contradicts the documented fresh-root/resume-only restore contract. Deny unmanifested pre-existing objects (or maintain an explicit incomplete reconciliation state); never declare an unchecked overlay complete. Log .run/functions/gateway-restore-scope-regression.jsonl.

Root/author notified. Reviewer source frozen; correction/re-review pending. No scoped security approval or full gateway acceptance.

## Correction checkpoint

Independent fresh race run after author GW-01–04 corrections:20 cases passed,0skipped,1failed (GW-05), .run/functions/gateway-corrections-independent.jsonl. The original four reviewer regressions now pass. Source review confirms format2 protects and pads object metadata, rounds data records to64KiB, encrypts backup manifest contents before signing; current vault checks occur before publication and before/after receipt signing; logical object/project journal writes precede waiting on physical reader locks; journal signer payload equality is enforced before publication/unlink. Full gateway review remains open for GW-05 and integration gates below. Baseline/initial hashes below are historical, not hashes of this correction checkpoint.

## Existing positive evidence and trust limits

Baseline independent go test -race -count=1 gateway passed12author cases,0fail/skip; .run/functions/gateway-independent.jsonl. Those passes do not erase the4new failing regressions. Actual owned-FS tests cover encrypted streaming/CAS/tamper/path/symlink/current reader-key denial, backup/current journal restore rejection, incomplete restore fence, trusted test-helper SIGKILL quarantine and newID/sameSHA stale-delete isolation. No actual KVM/host/key custody/storage durability qualification is established.

Source uses private owned0700 opened roots with descriptor identity checks, flat generated names, nofollow regular0600/nlink checks and hardlink CAS/fsync. Host policy must separately exclude untrusted sameUID writers, mutable parents/mount injection and root compromise. Chunk length/index/full-header AAD, authenticated final empty record, count/digest and full preverify before Open are useful integrity boundaries. Consumer must verify complete expected signed digest before unpack/execution; a partial stream is never executable acceptance. New object UUID controls independent physical filename/key, so old-ID deletion cannot unlink new-ID same-content bytes. Project tombstones cover all environment labels. Current protected journal/root custody must be independently rollback resistant; entire-host journal transfer/recovery is absent and cannot be substituted with stale backup state.

## Explicit remaining integration/software gates

- CleanupOrphans scans generated .tmp quarantine only. Published.object left by successful Put followed by Core SQL rollback is not scanned; no Core reachability/ledger-backed published-orphan reaper/scheduler exists. Keep full OP04<=24h orphan acceptance open. Quota hooks concern physical custody, never native logical tenant charges; no actual accounting adapter installed.
- Private mTLS gateway transport, native scoped current intent/actor/job policy attestor, actual qualified key custody/journal durability, encrypted backup sink and metadata protection, full-host restore/current-journal transfer, scheduling and operational load/power-loss evidence remain missing/unverified. Nil gates and unsupported hosts deny; no dev boolean or engineering/JWT key fallback is authorized.
- External readers/sinks/adapters must honor bounded context/transport deadlines; arbitrary blocked io.Reader implementations cannot be interrupted safely by this library without an actual controlled transport. Physical filesystem fsync/mount/capacity behavior needs qualified Linux evidence, not Darwin fixtures.

No Development/Staging/public hostile-tenant storage, real source-to-artifact lifecycle, all5language, OP04/05/07/09, release or production acceptance is approved. No installation, remote probe, credentials, paid call or shared migration occurred.

## Initial reviewed snapshot SHA-256

- backend/internal/modules/functions/gateway/EVIDENCE.json: 8b52a12a5d25f97e3061574d95143abc4700bc7f141e3e3f7928b7f4fdf24030
- backend/internal/modules/functions/gateway/README.md: 8a075df0a8c50b4fac91a8e23e47efede48a772f36a5bcac1a5c517192ccb6d3
- backend/internal/modules/functions/gateway/backup.go: 6293f24712c435575a7e782a2c0706eee19fc42186d6c3f25bd5909ca6faeff9
- backend/internal/modules/functions/gateway/cleanup.go: a7b3f7dd34d8bd6229ee490e57100df1623b0ce58e3dec841cfead7c49a7e213
- backend/internal/modules/functions/gateway/contracts.go: 60f40829eda87f15c3d4a4b4c9fe8cb4f5a84e38242d70b184d9b9082f122e39
- backend/internal/modules/functions/gateway/envelope.go: 5eb4e60160fe8a3a72627fdc0c01ab774ddda2880db90679bc2306552c85f91c
- backend/internal/modules/functions/gateway/filesystem.go: 05a8f446092eebaad17b76391fa254d71f475c50571a11c0459ba89ceb55141f
- backend/internal/modules/functions/gateway/gateway_test.go: 1fe70119f656cb0454ec504e59277ae4e3b47a18fc0d717b5b9d559d74269d6c
- backend/internal/modules/functions/gateway/keys.go: 8627d927da16ae2bfa6825f6d878d089255353a16f760129717450953bdbddc4
- backend/internal/modules/functions/gateway/review_test.go: 356d1eccf0825ff301dab5a3ad3d47af39a803f7f1bc450a1bd17c60b27100af
- backend/internal/modules/functions/gateway/store.go: 40822acee128fdcd77ed104d48390b3c95091e80effd8b537fdfb98ee1bcef4d

## GW-01–04 correction snapshot (GW-05 still failing)

Independent gateway vet passed with no diagnostics. Fresh race log reports20passed/1failed/0skipped as stated above.

- backend/internal/modules/functions/gateway/EVIDENCE.json: ef010902ad5f73ad56a8a7f398f6edd50ffff3bf6339dfde362c06935a586332
- backend/internal/modules/functions/gateway/README.md: bca1b3abca1b3ea5f09c8b820d736ef8f407106bbe3e704c95be7570c3175421
- backend/internal/modules/functions/gateway/backup.go: 6293f24712c435575a7e782a2c0706eee19fc42186d6c3f25bd5909ca6faeff9
- backend/internal/modules/functions/gateway/cleanup.go: a7b3f7dd34d8bd6229ee490e57100df1623b0ce58e3dec841cfead7c49a7e213
- backend/internal/modules/functions/gateway/contracts.go: 60f40829eda87f15c3d4a4b4c9fe8cb4f5a84e38242d70b184d9b9082f122e39
- backend/internal/modules/functions/gateway/envelope.go: 5eb4e60160fe8a3a72627fdc0c01ab774ddda2880db90679bc2306552c85f91c
- backend/internal/modules/functions/gateway/filesystem.go: 05a8f446092eebaad17b76391fa254d71f475c50571a11c0459ba89ceb55141f
- backend/internal/modules/functions/gateway/gateway_test.go: e7795a99f6f4874953a54d5d2b11941cd95c993b54ac4af14180ad761110d117
- backend/internal/modules/functions/gateway/keys.go: 8627d927da16ae2bfa6825f6d878d089255353a16f760129717450953bdbddc4
- backend/internal/modules/functions/gateway/review_test.go: 5b6e234a6fa2f6820f30b9a399c5e2357c6119297675e769757fe198453ac0fc
- backend/internal/modules/functions/gateway/store.go: 40822acee128fdcd77ed104d48390b3c95091e80effd8b537fdfb98ee1bcef4d

## GW-05 correction preliminary independent run

Fresh `go test -race -count=1 -json ./internal/modules/functions/gateway` passed24cases,0fail/0skip (.run/functions/gateway-restore-correction-independent.jsonl), and targeted gateway vet passed with no diagnostics. All5 reviewer regressions now pass. Source read confirms restoreTarget executes under the exclusive custody lock before fence creation: no-fence targets must contain only custody.lock; resume requires exact encrypted snapshot payload digest and rejects published names absent from the manifest. Author tests independently reproduced preserve-working-root on rejected empty/same-manifest overlay, reject unmanifested resumed published object while preserving disabled state, and genuine interrupted two-object restore followed by exact-fence successful resume. Unknown generated quarantine remains nonservable and is bounded by the existing cleanup/capacity rules.

Author final freeze/hash confirmation is pending; this is a preliminary tested snapshot, not final scoped acceptance. Published-orphan reconciliation is a separate future source slice, not covered by this run.

## Frozen baseline independent disposition

Author/root confirmed GW05 baseline freeze. Scoped local source review PASSED for baseline backup.go,cleanup.go,contracts.go,envelope.go,filesystem.go,gateway_test.go,keys.go,store.go and reviewer review_test.go, with24racecases/0fail/0skip and vet success above. All5 reproduced findings corrected in this scope. This excludes later reconcile.go/reconcile_test.go and all native/host/stage gates stated above. Author EVIDENCE hashes are checked separately; this reviewer inventory is authoritative for this disposition.

- backend/internal/modules/functions/gateway/backup.go: a0b7dd02905c9a1a8f430ee1e9e092004080d2efd7ffcafc24f5eef1308d2b13
- backend/internal/modules/functions/gateway/cleanup.go: a7b3f7dd34d8bd6229ee490e57100df1623b0ce58e3dec841cfead7c49a7e213
- backend/internal/modules/functions/gateway/contracts.go: 60f40829eda87f15c3d4a4b4c9fe8cb4f5a84e38242d70b184d9b9082f122e39
- backend/internal/modules/functions/gateway/envelope.go: 5eb4e60160fe8a3a72627fdc0c01ab774ddda2880db90679bc2306552c85f91c
- backend/internal/modules/functions/gateway/filesystem.go: 05a8f446092eebaad17b76391fa254d71f475c50571a11c0459ba89ceb55141f
- backend/internal/modules/functions/gateway/gateway_test.go: 2142c0041daa61dc29aa89bfffc34f062a470ea6cbf5ce5959171cd355b4d78c
- backend/internal/modules/functions/gateway/keys.go: 8627d927da16ae2bfa6825f6d878d089255353a16f760129717450953bdbddc4
- backend/internal/modules/functions/gateway/review_test.go: 5b6e234a6fa2f6820f30b9a399c5e2357c6119297675e769757fe198453ac0fc
- backend/internal/modules/functions/gateway/store.go: 40822acee128fdcd77ed104d48390b3c95091e80effd8b537fdfb98ee1bcef4d
