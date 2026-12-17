# Offline build policy integration

Task OFFLINE-POLICY-INTEGRATION: pending → inprogress. Author artifact_runtime;
independent reviewer pending. Ownership: pure buildpolicy package, guestbuild
policy delegation/native BUILD-root guard, buildplane offline admission/budget,
new workerengine/build_profile files. Root owns shared workerengine patches.

Acceptance: byte-identical legacy policy/profile vectors; explicit new signed
build-policy/2, offline profile/2 and reservation/3; exact build-root/builder and
target runtime domains; pinned resources/cache/tool/template digests; detached
worker snapshots; real disposable SQL regression and independent review.
Historical v1/v2 reservation settlement must not require fresh qualification.
No dependency tools, tenant handlers, guest agent or VM runs on the host.

This implements software authority binding only. Actual qualified images, cache
provisioning, custody, private worker guard/signing, artifact transfer/verifier,
isolation and Development/Staging runtime acceptance remain mandatory gates.

Current contract (author in progress):

- Historical offline policy/profile `/1` retains its exact serialized vectors.
  New offline policy/profile `/2` binds the actual BUILD root and builder,
  TARGET runtime image/adapter, exact tool/template/cache inventory digests,
  fixed command/environment/generator/layout policy and fixed build resources.
- Native `build-policy/2` is an independently operator-signed
  `buildplane.OfflineRuntimePolicy`. New admissions require it and persist
  `build-reservation/3` with the same 101MiB total (100MiB artifact +1MiB logs).
  The original signature payload is base64 bytes in JSONB, preserving signed
  bytes. Historical v1/v2 holds/structural allocation are not reinterpreted.
- New signed policy payload is bounded4KiB. Native registry capabilities are
  bounded canonical string arrays and toolchain name<=128bytes. W10 gains no
  top-level field/type. Native reconstruction appends bounded capability tokens
  `superso.functions.offline-build-profile/2/sha256/<composite>` and
  `superso.functions.offline-build-receipt/2/sha256/<recorded receipt SHA>`.
  Registry data cannot prepopulate these reserved tokens. A worker resolves its
  protected signed profile by exact composite identity, never a request path.
- Parsed Policy is Go-only (`json:"-"`), reconstructed from retained-key verified
  original receipt after sealed-envelope decoding, before external hooks.
  Clone helpers detach receipt bytes and policy maps, preserving nil shapes.
- New claims deny historical v1/v2 profiles; direct historical accounting and
  already-installed physical-original cancellation remain supported. Tests
  clearly distinguish reconstructed synthetic physical history from new claims.

No native operator profile attestor/protected image/cache loader or dedicated
worker launch guard is configured by this package. Nil keys, wrong profile or
missing qualification denies new work. Actual cache population, image scanning,
artifact transfer/verification/signing, fixed trusted worker binary wiring,
Linux/KVM qualification, runtime execution and shared-stage acceptance remain
open. A signature from a synthetic fixture is not infrastructure evidence.

Native /2 now requires original signed physical assignment evidence on separate
bounded fd5, verified against operator-anchored BootProfile.AssignmentKeys and
exact fd3 request bytes before source access. The physical Binding.ImageSHA256
must equal offline BuildRootSHA256; the target request image remains distinct.
The builder compares builder/runtime/adapter/profile/budget/resource authority,
and refuses missing, corrupt, stale, mismatched or trailing evidence. No root
image self-hash or unsigned image metadata substitutes for the signed physical
binding. Actual host qualification/current guard and physical image provisioning
remain mandatory unresolved gates. New bridge evidence is separately captured
in BUILDER_ASSIGNMENT_TASK.json; prior evidence below remains historical.

Frozen resume checkpoint:

- `IMPLEMENTATION_EVIDENCE.json` contains exact27 author-source hashes and5
  separately root-owned dependency hashes. Four-package race111PASS; vetall5
  packagesPASS; Linuxamd64/arm64 trusted CLI cross-compilationPASS. No guest,
  handler, dependency tool or compiled CLI was executed.
- Worker final combined author run84PASS/5FAIL, all5 in untouched reviewer
  fixtures:3 old100MiB assertions and2 newly claimed legacy-job seeds. Original
  reviewer must adapt these to explicit v3/101MiB; do not weaken new-claim checks.
- Next root patch: claim envelope exact16KiB bound before Cipher.Seal. Next
  coordinated bridge contract: original signed physical assignment on separate
  bounded builderFD5, verified by operator-anchored BootProfile.AssignmentKeys;
  compare actualBinding.Image against offlinePolicy.BuildRootSHA and exact
  signed request bytes against fd3. This is proposed, NOT implemented/approved.
- After those corrections and independent review, rerun unfiltered five-package
  race, vet and native/Linux checks; regenerate exact hashes/evidence. Preserve
  source freeze until ownership is explicitly coordinated. No live-stage or
  full platform acceptance follows from these local checks.
