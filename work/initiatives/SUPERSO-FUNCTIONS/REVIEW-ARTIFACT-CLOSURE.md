# Independent W05/W08 artifact closure review

Status: scoped passed after AC01/AC02 corrections, 2026-12-12. Author: build_recovery. Reviewer:
independent recovery QA. All13source/doc hashes match frozen artifactclosure
IMPLEMENTATION_EVIDENCE at start. Saved author183racepasses/0fail/skip and vet/
Linux cross-compilation are historical local software evidence. Root dependency
server.go changed for separately reviewed W11/OT03 registration/recovery; own13
source files remain frozen. Reviewer owns only new *_recovery_review_test.go
fixtures plus this record/manifests; no production fixes.

Scope: original /3 build lease/quota checks, bounded encrypted quarantine upload,
strict stored ZIP/provenance/SBOM/manifest inspection, mandatory qualified scanner/
sealer native version closure, and private W05/W08 facade. Runtime/scanner/sealer/
host/key providers remain explicitly simulated. No archive/compiler/guest/tenant/
handler/adapter/VM or production operation. Unknown terminal restriction "This
content can't be shown" remains UNRESOLVED, affectedverification UNKNOWN; no
reproduction, bypass or hidden-content reconstruction.

## AC01: post-IO custody snapshot missing (open)

`.run/functions/artifact-custody-independent-postio-regression.jsonl` independently
reproduces both source charge-reference and quarantine artifact storage-key
mutation from a same-TX gateway callback after actual encrypted Open. Both
readers returned bytes with nil error instead of rolling back. These are hostile
trusted-provider/read-only metadata failures, not demonstrated tenant/host code
execution or cross-tenant bypass. Author notified and correction in progress;
reviewer changed no production source. A further late-scanner provenance mutation
regression has been authored but remains unexecuted pending refreeze.

Dependency drift from183author capture includes root workerengine terminal.go,
settlement.go, contracts.go and private server.go, not merely server.go. Those
are newer integration candidates and are not retroactively covered by author
source-fidelity capture. Prior scoped root gate/transfer reviews are separate.

## AC01 corrected; AC02 late scanner mutation (open)

Author refroze custody/artifacts.go at
f65005aa08aafe94a906af5945d0a25a3ae34fda0606fd0f2c74e81b6384a3bc with full
pre/post Charge snapshots for reads/publication; unchanged two-reader negative
now passes (three test/subtest cases including parent). Evidence remains in
artifact-custody-independent-ac01-correction-late-scanner.jsonl.

That run independently confirms AC02: after the protected ReadSource returned,
a Scanner callback changed original source storage_charge_ref and delegated to
the valid signed scan fixture. W05 Register returned success and committed the
changed native source provenance. Reader-local IO guards do not cover later
scanner/sealer callbacks; current() verifies physical ancestry/capacity but not
unchanged original source charge. TestArtifactRecoveryScannerCannotRewriteOriginalSourceCharge
failed both registration and persisted-reference assertions. Author notified;
review approval still withheld. No provider/guest/tenant executable was run and
no production fix made by reviewer.

## Final independent correction review (scoped passed)

Author added private logical snapshots around every custody/scanner/sealer and
native version-policy callback: complete original source/target Charges, full
native quota and pinned reservation/timestamps. Upload guards both body and
publisher boundaries. Native CommitVersion is allowed only its exact controlled
artifact verified/manifest/signing promotion fields; charge provenance, source,
quota and reservation stay unchanged until engine settlement. AC01 retains full
read/publish charge post-IO guards. No reviewer edited production source.

`.run/functions/artifact-closure-independent-corrected.jsonl` passed79focused
race test/subtest cases, zero failures/skips across artifactclosure/custody/
privateAPI; vet passed all three packages. All15refrozen author source/doc hashes
match before/after. Exact current source/reviewer/dependency fingerprints:
[ARTIFACT_CLOSURE_RECOVERY_SOURCE.json](ARTIFACT_CLOSURE_RECOVERY_SOURCE.json).
Historical183author and earlier AC01/AC02 failure evidence remain unchanged;
79is a focused current scope, not a full backend/platform total.

Unchanged independent AC01 reader negatives and AC02 late-scanner source
charge-reference negative now deny, return no raw bytes and roll back. Additional
independent upload/scan quota-manufacture callbacks also deny with unchanged
native usage. Positive actual encrypted W08 upload/replay, native W05 strict
inspection/registration and native physical build success/version/charge exactly
once still pass. Author late sealer/version-policy corruption negatives are
independently rerun in this scope. Old deployment pointer remains unchanged in
native terminal success; no activation is performed by this closure.

Source review verifies v3 original lease/reservation/capacity before the bounded
100MiB upload allocation, caller body cancellation/deadline, shared-budget slot
release and plaintext clearing, immutable per-lease upload metadata/replay with
fresh actual cipher reads, canonical private keys and uncharged quarantine.
Strict stored ZIP parser bounds encoded/expanded artifact bytes/count/path/CRC,
rejects links/collisions/trailing data, and never extracts. Reconstructed manifest
binds exact payload inventory, source/build/job/lease/profile/resources/TARGET
image/adapter, original lock hashes, SBOM/provenance, fixed tool/argv/environment
and step/deadline records. JavaScript/Python entry bytes match source; Go/Dart
metadata parses pinned-architecture64bit ELF without executing it. Source archive
validation is independently bounded; parser/crypto overhead is not a physical
host-memory qualification claim.

Dedicated same-DB scanner/sealer and trusted keys are mandatory and nil denies.
Fresh signed scan/native verification/object receipts and artifact manifest
signature bind original physical authority/content; parsing guest provenance
alone is never qualification. Callback scope clones strip bearer tokens and
prevent Go reference alias mutation. Commit re-verifies/scans/seals registered
quarantine in the SAME native terminal transaction, delegates narrowly bound
CommitVersion, and returns exact object/version IDs. Engine alone charges and
settles; rollback preserves real physical orphan responsibility.

No unresolved finding in this named adapter/facade scope. Scanner/sealer/key/
physical quota/host/stop/meter hooks are explicitly simulated; SQL, AES gateway,
native proof/claim/terminal/accounting and signed synthetic receipts are real
local software fixtures. No source/compiler/handler/guest/adapter/VM ran. Original
Linux compile evidence is historical; no new runtime/cross-build qualification
is inferred. Root Options.Artifacts registration, same-budget dispatcher assembly,
qualified actual scanner/sealer/signing/host/key providers, artifact output from a
real guest, orphan reconciliation, shared stages/full platform/release remain
separate. Unknown terminal-restricted verification stays UNRESOLVED.

## Private registration delta (separate scoped passed)

Root subsequently added artifactclosure import, Options.Artifacts and
registerArtifacts inside existing private TLS/registry/durable limiter/abort
handler. Adapter scope above remains79case passed. A narrow independent real
loopback mTLS/SQL current-registry/rate test is required for this registration;
native default factory/shared budget/success mux assembly remains explicitly open.

Independent TestArtifactRecoveryCanonicalRegistrationUsesMTLSAndSQLGuard passed
one race case and privateAPI vet in
`.run/functions/artifacts-registration-independent-recovery.jsonl`. Real loopback
TLS with synthetic CA/client certificate and disposable SQL registry/rate state
verifies canonical200W08 upload and201W05 registration, missing service503,
central query400,600retained request markers429with Retry-After, and online
revocation401on a reused connection with no further service calls. Provider here
is explicitly a byte-only fake, not native build/host/scanner qualification.
Native adapter behavior is the separate79case scope above.

Source hash6faac6b82bdea64b8e571cc11d1bf74d87a232c92eeac7b9464ee9aef2292c36
was unchanged through this registration check; exact facade/fixture hashes:
[ARTIFACT_REGISTRATION_RECOVERY_SOURCE.json](ARTIFACT_REGISTRATION_RECOVERY_SOURCE.json).
No new listener/auth/key source/fallback or error-abort weakening was introduced.
Full same-budget native factory/success dispatcher remains open. Unknown terminal
verification stays UNRESOLVED; no shared-stage/runtime/release approval inferred.
