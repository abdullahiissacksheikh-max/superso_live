# Native artifact closure

Status: implementation candidate; independent review pending. Author:
build_recovery. Scope: private W08 encrypted quarantine, W05 native verification
and transactional build-success closure. No guest, dependency tool, compiler,
tenant handler, signing provider or VM is executed by this package.

W08 preserves the approved raw binary PUT contract and three lease headers.
The native engine authenticates actual private build peer/token/current original
v3 admission, locks project/quota before physical ancestry, and checks the pinned
reservation before allocating a bounded100MiB memory buffer. The same explicitly
configured native TransferBudget instance must serve uploads, registrations and
W06/W07 downloads; no default/unlimited pool exists. Cancellation closes a
blocking HTTP body, and every exit clears its buffer and releases its slot.
No plaintext temporary file is created. Custody uses the actual gateway's
canonical private/project/environment/artifact/sha/objectUUID storage key.

Exactly one immutable upload is associated with each original physical lease
through functions_idempotency/internal_worker_artifact_upload. Its strict
metadata binds job, lease, worker, build, source, generation, policy epoch,
admitted profile, object, size and digest. Conflicting retries fail; exact retries
reverify current encrypted bytes. Quarantine is inserted through the native
ledger as uncharged. Gateway physical orphan holds remain required after SQL
rollback; this package neither erases them nor claims physical reconciliation.

W05 preserves the approved seven JSON fields and201 Artifact response. It
reconstructs the canonical sidecar manifest from the payload ZIP, original
source manifest and canonical SBOM/provenance; no new public field or guest
bundle layout is introduced. The strict reader accepts the fixed builder's
stored ZIP entries only, with100MiB encoded/expanded bounds,2000entries, portable
paths/depth, exact CRC/length, no links/devices/directories, case/parent collisions
or trailing data. It validates exact inventory/content digests and provenance
source/build/physical lease/runtime TARGET image/adapter, v3 profile/resources,
tool/template/cache/environment/argv/step/deadline and original lock hashes.
Uncompiled JavaScript/Python entry bytes must match source. Go/Dart entrypoints
must be64-bit ELF for the pinned architecture. It never extracts or runs files.
Scanner file access is read-only and does not copy another100MiB payload.

Parsing guest claims is not qualification. A separately configured qualified
scanner must sign a fresh artifact-scan/1 receipt binding original physical
authority, all content hashes, the admitted profile and the exact configured
scan policy. A dedicated qualified sealer must supply the existing artifact
manifest signature and verified-build-artifact/1 native receipt. All keys,
policies, same-database adapters and fresh authority checks are mandatory;
missing, stale, mismatched or mutated callbacks fail closed. No real scanner or
signing provider is installed or impersonated by a default/test adapter here.

Native source/artifact COMPLETE charge provenance, logical quota and pinned
reservation snapshots span custody IO and every scan/seal callback. Providers
cannot manufacture quota usage or rewrite source/object origin/reference fields
after a successful read. The version policy-attestor boundary receives the same
protection; only the native artifact's verified state/manifest/signing metadata
transition is allowed there. Native terminal ledger charging still occurs later.

The build Successes hook freshly reopens/verifies/scans/seals the registered
quarantine inside the native terminal transaction, then calls the existing
buildplane.CommitVersion with that SAME transaction and a narrowly bound
candidate verifier. It returns only the exact artifact object ID/version ID.
The native engine charges and settles the pinned reservation once. No owner
API, nested transaction, deployment activation or advisory byte precharge is
used; failed verification leaves the prior deployment intact.

Tests explicitly distinguish real disposable PostgreSQL/AES-GCM/native ledger
checks from simulated host, physical quota, scan, sealing, stop and meter hooks.
Exact current hashes/results are in IMPLEMENTATION_EVIDENCE.json. Actual guest
output transport, qualified runtime/host/scanner/sealer/key provisioning, physical
orphan reconciliation and shared-stage acceptance remain open. The earlier
unknown terminal restriction ("This content can't be shown") remains UNRESOLVED;
no hidden content was reconstructed and no rejected action was retried.

## Detached post-upload review over the policy socket

For isolated development builds on a development or staging host, the private
native profile can opt into `ArtifactReviews`. Pin `Artifacts` on the matching
policy authority, including the scan policy digest, scanner and verification
public keys, and scanner, verifier and manifest key IDs. Core must pin that
scan policy in `ScanDigest`, the scanner in `ScanKeys`, the independent verifier
in `VerifierKeys` and the manifest signer in `ArtifactKeys`. Reserve
`ReceiptKeys` for private object custody receipts. Both historical digest-only
decisions and detached reviews require `VerifierKeys` for
`superso.functions.verified-build-artifact/1` at registration and version
commit. There is no receipt-key fallback. An enabled review bridge has no
fallback to historical decisions. Recompute the native profile digest and
obtain fresh independent control approval after changing trust.

1. W05 Upload commits encrypted quarantine and its immutable metadata first.
   This is when the generated object ID becomes available. An independently
   authorized observer can now correlate that ID with the original physical
   job, worker, lease, generation, policy epoch, deadline and build profile.
   The workflow requires an external trusted intake of these records and
   independently authorized access to the exact quarantined bytes. Core
   sends no payload files or lease tokens to the policy socket.
2. Before W05 Register, the qualified scanner must evaluate the actual
   artifact under the pinned malware, dependency and license policy. It signs
   `artifact-scan/1`. The independent sealer validates that assessment,
   custody, source and build ancestry, and inventory. It produces the native
   `verified-build-artifact/1` receipt and signs the exact manifest. Neither
   Core nor functions-authority generates these independent signatures.
3. Submit canonical JSON matching `ReviewInput` in
   [artifacts.go](../../../../cmd/functions-authority/artifacts.go) on stdin
   to `functions-authority prepare artifact-review`. Use the actual generated
   IDs, UTC deadline and exact SHA-256 values. The observer checks the
   resulting domain-separated statement and signs it outside this process.
   Feed the signed message, signature and observer public key via the existing
   `functions-authority assemble` format. The trusted installer atomically
   installs the resulting envelope under `artifact-review-<Binding>.json`
   in the approved policy directory. Only its digest and the current
   callback digest, plus the scan digest at sealing, cross the request socket.
4. Register and terminal completion each perform a fresh read and recheck.
   Each sealing request binds the current ciphertext custody receipt. W05
   verifies the independent signatures against local bytes and current
   authority before version creation. Both signed receipt lifetimes are
   limited to 60 seconds and the build deadline. Missing, stale, removed
   or mismatched evidence denies progress. Refresh through the independent
   principals for the same immutable subject before retrying within the
   active lease. The callback does not pause or extend authority while
   waiting for external evidence.

The disposable test `TestDetachedArtifactReviewExecutable` exercises the
compiled command, Unix socket, upload, register and completion paths with
ephemeral fixture signatures and real PostgreSQL accounting. It does not
establish real scan coverage, key custody, provider integration or operational
turnaround. There is no new public HTTP, SDK or portable skill contract.
