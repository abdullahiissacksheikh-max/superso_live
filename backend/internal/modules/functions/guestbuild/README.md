# Trusted offline guest builder

Task guest-offline-builder: pending → inprogress (2026-12-12).
Author artifact_runtime. Ownership this package and cmd/functions-guest-builder
only. Independent review pending. No host/guest/compiler/tenant function execution
is authorized in author tests: trusted ZIP and FAKE executor fixtures only.

This is a new versioned offline engine policy. It must not be represented as
current buildplane.ProfileSHA256 or as a qualified source-to-version lifecycle.
Native admission/attestor/worker policy binding must be integrated separately.
The sole exported execution entry RunGuest requires actual Linux guest checks,
shared signed build boot profile, exact builder/tool/template/cache policy and
fixed input/work/output paths. There is no environment/test bypass. Unit engine
seams are unexported and production always selects native fixed execution.

Status: approval pending independent review. Author source frozen after37 reported
race test/subtest passes, native/Linux vet and Linuxamd64/arm64 CLI cross-builds.
No step compiler, dependency manager, handler, module import, builder executable,
guest agent, VM or provider was executed on the workstation. Five positive
language pipelines use a deliberately FAKE private executor, authored source ZIP
bytes and tiny non-runnable ELF metadata fixtures. These are source/control tests,
not build/language/runtime qualification.

## Trust and image domains

| Value | Meaning and verifier |
| --- | --- |
| BuildRequest.ImageSHA256 | TARGET execution runtime root; used in ArtifactManifest |
| BuildRequest.AdapterSHA256 | TARGET execution adapter/template; used in ArtifactManifest |
| guestbridge.Binding.ImageSHA256 | Actual qualified BUILD root, separately verified by host/current guard |
| BootProfile.BuilderSHA256 / Policy.BuilderSHA256 | Actual fixed `/superso/builder` file and `/proc/self/exe` hash |
| Policy.Tools/Templates/CacheInventorySHA256 | Exact operator-provisioned offline build inputs |
| Request.BuildProfileSHA256 | NEW guestbuild.ProfileSHA256 composite; historical buildplane hashes reject |

`RunGuest` requires actual Linux UID/GID10000 with no supplementary groups,
no_new_privs, zero effective/permitted/ambient capabilities, actual AF_VSOCK CID3,
kernel poolbuild exactly once, read-only root and fresh ext4 `/workspace` on
/dev/vdb (rw,nosuid,nodev,at most1GiB filesystem), process limit at most128,
shared signed build BootProfile and separately signed canonical build policy.
No caller boolean/environment flag can qualify this path. Fixed immutable files
must be root-owned, non-symlink regular files with one link and no group/world
write. Actual self executable, fixed builder, tools, templates, public authority
and signatures are checked before use. Public keys only; no signing private key,
Core credential, engineering Infisical credential or service broker grant exists
in request/policy/child environment.

Build control uses private fd3/fd4 pipes. Offline policy `/2` additionally requires
the original operator-signed physical assignment on private fd5, bounded64KiB
before allocation, with exactly one frame and EOF. The immutable boot keys verify
its signature and exact fd3 bytes, lease/nonce/body ancestry and deadline. The
signed physical BUILD image/builder must match the separately signed offline
policy; TARGET image/adapter/profile and fixed v3 resources remain distinct.
These software checks do not qualify the physical host or image.
All control pipes are close-on-exec, input has a5s
unassigned deadline and closes before commands; cancellation closes control pipes.
Only sanitized existing protocol errors or a quarantined-result summary is
returned. Compiler/dependency programs never inherit build control descriptors.
Every actual command runs as a fixed argument vector with explicit environment,
private cwd, absolute deadline and process-group cancellation; no shell or
source-supplied command/environment/registry is accepted.

## Versioned offline policy

`PolicySHA256(language,arch)` hashes versioned fixed argv/env/generator/layout/
cache rules. `ProfileSHA256(Policy)` additionally hashes the exact builder binary,
tool binaries, templates, cache inventory and TARGET image/adapter/runtime/budget.
Signed policy uses domain `superso.functions.offline-build-policy/1` plusNUL.
Profile namespace is `superso.functions.offline-build-profile/1`; this is NOT
buildplane.ProfileSHA256. Times/evidence prove bounded operator provisioning, not
host qualification. Native admission/attestor and original worker/current guard
must explicitly bind both engine and host profiles before live use. The initial
engine accepts only budgetv2 (100MiB artifact+1MiB logs); it never rewrites legacy
v1/v2 reservation history, and existing cleanup/release semantics are untouched.

Fixed inputs: `/workspace/source.zip`, verified≤10MiB/exact length/SHA and source
manifest binding. Archive bounds reuse canonical ZIP validation (≤50MiB expanded,
2000entries,100x ratio,depth20, portable paths/no links). Extraction occurs only
inside RunGuest after real guest checks. Fresh source/cache/home/output paths are
exclusive; stale attempts deny. Original archive files and dependency locks must
remain byte-identical after EVERY successful tool step.

| Language | Offline command behavior and generated runtime |
| --- | --- |
| JS | npmci offline/ignore-scripts/omit-dev/no-audit/no-fund; registry lock URLs only npmjs with validSRI; node syntax-only check; original ESM entry |
| TS | Same npm policy; pinned trusted tsc+fixed NodeNext/ES2022/noEmitOnError config; separately emitted app/...js ESM entry and package boundary before node syntax check |
| Python | Isolated pip with no-index, pinned local wheels, require-hashes, only-binary, no-cache/no-compile; fully pinned requirements only; syntax compilation inside guest; pure runtime payload+deps |
| Go | Locked file proxy; checksum DB SIGNATURE verification retained with explicit local file URL; moddownload/modverify/list graph; CGO0/GOTOOLCHAINlocal/GOENVoff/GOWORKoff/modreadonly/buildvcsfalse/trimpath; fixed template-generated cmd/runner |
| Dart | Offline/enforce-lockfile pubget, actual dependency graph/config verification, noFlutter/git/path/overrides/nativehooks/FFI; fixed pinned runner/context generators then native AOT compile |

Go's explicit `GOSUMDB=sum.golang.org file:///workspace/cache/go-sumdb` preserves
the known transparency verification key and fails on missing local records rather
than contacting a registry or disabling checksums. This behavior was verified by
reading the installed Go1.25 cmd/go modfetch and web file-URL implementation, not
by executing tenant builds. Actual qualified image/tool compatibility remains a
gate. File proxy/checksum cache miss is an explicit offline failure.

Read-only `/superso/cache/inventory.json` is digest-pinned by signed policy; all
listed cache bytes are size/SHA checked with no extra files/links and copied fresh
into the bounded workspace (≤512MiB/20000files). Only known cache roots are allowed.
Caches, npm .bin/internal lock files, pip CLI bins and development executables are
excluded from output. No private-tenant or cross-tenant cache is supplied here.
Missing cache data fails; it is never synthesized or downloaded. Initial support
is deliberately conservative: linked/git/custom registry dependencies, source
distributions/native extensions, Go replace, Dart Flutter/native hooks/FFI and
unsupported source layouts fail before unsafe operations. Supporting additional
dependency forms requires new explicit qualified resolver policies.

## Output contract and provenance

Fixed `/workspace/output/artifact.zip` is unsigned runtime PAYLOAD only (ZIPstore,
fixed1980headers,≤100MiB/2000files, no links/native dependency binaries/unsafe case
aliases). `/workspace/output/manifest.json` is the separate canonical artifact
manifest sidecar, so it cannot self-hash. Payload has a small runtime entry
manifest named manifest.json plus sbom.json/provenance.json. Canonical Files
inventory covers every ZIP payload byte, including both metadata files; SBOM and
provenance digests match those files. Entry is validated; Go/Dart output must be
Linux64-bit ELF for target architecture. ELF syntax is not a runtime success test.

SBOM records actual post-step installed/locked dependency metadata and integrity.
A successful Python install with no dependencies records an empty packages array
even when pip creates the target directory. The verifier rejects null inventories.
Explicit observed npm license strings are retained; other unknown licenses are
NOASSERTION, not guessed approvals. This custom versioned inventory is not a
qualified SPDX/CycloneDX/scanner/legal acceptance claim. Provenance records real
successful step argv, environment/tool hashes, observed timestamps/exit0, captured
inventory-output hashes where applicable, exact original private BuildRequest,
source/profile/template/cache/lock hashes and pre-metadata application files.
No successful manifest/result is emitted after failed/mutated/expired work. ZIP
ordering/wrapper generation is deterministic; reproducible build bytes are NOT
claimed because actual step timestamps/provenance and compiler behavior vary.

Result `{protocol:"superso.functions/1",output:{state:"quarantined",...digests}}`
never includes a version, signature, promotion, worker identity/proof or self-issued
qualification. Guestbridge currently rejects ALL build success output until exact
artifact/provenance transport and an independent native verifier are qualified.
Native Core/gateway must recompute ZIP/files/manifest/provenance, validate actual
isolation/supply-chain evidence and ledger accounting, sign/promote and create a
version. Sealed application DRIVE production is separate from this payload ZIP;
never mount this ZIP as an application block device or reuse its digest as a disk
signature. Failed builds preserve the active deployment.

## Evidence and open gates

Author tests37reported passes,0skip/fail: five FAKE language pipelines, source/
target/template/cache tampering, unsafe dependency forms, source/lock mutations,
failed commands, missing/bad/symlink/native runtime output, TS emitted ESM boundary,
module import injection, absent/wrong Go inventory, cancellation, policy signature
and pinned-tool/environment binding. Node/Python/Go/Dart source text in ZIPs is
parsed/copied only; FakeExecutor performs no subprocess invocation. Native/Linux
vet and two Linux CLI cross-builds pass; binaries were never run. Evidence under
.run/functions/guestbuild-author/; source fingerprints in IMPLEMENTATION_EVIDENCE.

Development/Staging actual runtime, actual cache/tool/image provisioning and
qualified signing custody, Core engine-policy admission/attestor/worker binding,
private artifact/provenance output transfer and native verification/sealing,
SBOM/scanner/license acceptance, real five-language lifecycle, teardown/metrics,
KVM/OP/SEC and full IMP acceptance remain open. This package is implemented source
and locally verified controls, not a qualified multi-tenant builder or DONE.


GBU01 independent review correction: Python repeated regex capture retained only
the last permitted wheel hash. Parser now records the entire canonical sorted
unique allowed hash set. This does not claim the installed wheel was identified
by that set alone. The independent reviewer test remains unchanged. Updated full
package race/vet/two-architecture cross-build checks pass; final reviewer approval
is separate. The only RunGuest call in native tests is the non-Linux unavailable
stub, which touches no descriptors/source files and runs no Linux path/CLI/tools.

## Detached native V2 approval

The native V2 build policy binds the SHA-256 of the **finished build disk**. Embedding the signed policy in that disk would require a self-referential digest. Finalize and independently verify the immutable image containing the boot public key, build boot profile, agent, builder, tools, templates and offline cache first. The builder no longer reads an embedded build-policy.json. The signed target runtime image remains a separate measurement.

For a positive build slot count the protected native profile must include BuildBootAuthority (base64 Ed25519 public key matching the build disk) and BuildPolicyApprovals (one to 128 distinct detached envelopes). Each envelope contains payload as the exact canonical JSON object for the buildpolicy.Policy stored in the approved offline receipt and signature as base64. The independent boot custodian signs the V2 schema string followed by one NUL byte and those exact payload bytes. Keep this authority separate from assignment, scan, artifact and Core receipt keys. Verify key enrollment against the actual boot image and ensure each approved runtime has an exact matching policy covering its deadline and ending no later than boot expiry. Rotate through a new reviewed profile pin and fresh control decision. Never copy private signing material into the API or guest.

Startup rejects missing or invalid approvals for a configured build pool. Issuance selects only a matching signed canonical policy, including its evidence and times. The original assignment on fd5 carries build_policy inside its signed payload. The request on fd3 is unchanged. Existing 64 KiB frame, 48 KiB envelope and 32 KiB policy limits remain. The builder verifies the immutable boot key, original assignment, separate policy signature, exact physical and target image identities, builder, runtime, budget, profile, time and file digests before reading the source. There is no unsigned or legacy fallback. Upgrade issuer, worker, launcher and guest programs as one cohort. This affects only private runtime provisioning. No JavaScript SDK, Flutter SDK or public skill changes.
