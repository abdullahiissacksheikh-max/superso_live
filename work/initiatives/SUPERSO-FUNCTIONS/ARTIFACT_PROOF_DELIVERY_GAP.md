# Original artifact proof delivery gap

Status: read-only implementation assessment, 2026-12-12. Author: build_recovery.
Scope: the path from original migration010 retained artifact identity to trusted
`supervisor.Application`. No implementation, endpoint, SDK, test, runtime,
installation or activation change is authorized by this document.

The exact proof is retained in Core and verified by current W10 custody, but no
current worker wire response delivers its original bytes/key/signature to the
supervisor. A digest alone cannot fill `Application.Manifest`, `KeyID` and
`Signature`. This is a concrete software integration gap, not evidence that a
runtime was executed or an exploit was demonstrated.

## Approved contract and actual source

| Boundary | Actual evidence and missing link |
| --- | --- |
| Approved bundle intent | Chapter09 common limits say internal signed manifest in bundle at most 1 MiB; chapter25 describes a signed bundle with application files, manifest, SBOM/provenance and canonical gateway signing. This is the only documented in-band bundle intent found, not an implemented encoding for detached original010 proof. |
| Original signed identity | `buildplane/versions.go` verifies `candidate.Manifest`, object digest, key ID and signature, then stores exact bytes/key/signature in migration010 columns. Replay requires exact retained identity. Legacy all-NULL proof stays unknown. JSONB is a projection, not original canonical proof bytes. |
| W10 custody | `custody/assignments.go:artifactManifest` reads bounded original `signed_manifest`, `manifest_key_id`, `manifest_signature`, validates the JSONB/native/object identity, current assigned key policy, signature and complete source/build/runtime binding. It returns only digest and a local key ID. `Resolve` publishes only the digest; the key remains local to currentness checks. |
| W10 wire | Chapter09 W10/OpenAPI Assignment has seven defined top-level properties: job_id, kind, runtime, configuration, input, context and manifest_sha256. Five are required: job_id, kind, runtime, context, manifest_sha256. It has `additionalProperties:false`. `workerengine.Assignment` matches these, with PhysicalResources Go-only. Neither context nor configuration has an approved proof carrier. |
| W07 wire | Chapter09 W07 is GET on the existing job artifact path, with mTLS/assigned pool and the three existing lease headers. `workerapi/objects_http.go` emits application/octet-stream, exact native object size as Content-Length, no-store and exactly the downloaded original artifact bytes, at most 100 MiB. It does not emit a manifest envelope, proof headers, trailers or alternate representation. |
| Guest packaging | `guestbuild/engine.go` writes payload manifest.json containing only entry_point. `guestbuild/output.go:packageOutput` inventories payload plus SBOM/provenance, writes the rich canonical manifest separately to output/manifest.json, and ZIPs only payload inventory. The rich canonical manifest is outside artifact.zip. |
| Native closure | `artifactclosure/inspect.go:inspect` reconstructs the rich canonical manifest from the original assigned build, ZIP inventory and verified SBOM/provenance; it includes every ZIP file in Files. `verify.go` requires the dedicated Sealer's exact manifest and signature to match this reconstruction. Original proof is created after artifact bytes/digest exist. |
| Trusted supervisor | `supervisor/plan.go:Application` requires Digest, KeyID, Manifest and Signature. `supervisor/supervisor.go` verifies the original manifest against artifact digest and the retained public key, parses it, and checks tenant/function/source/build/runtime/image/adapter/architecture before staging. `authority.go` binds its manifest digest into launch authority. No current Core-to-worker decoder constructs that complete Application from W10+W07. |
| Guest assignment | `guestbridge/protocol.go` signs private guest request/binding data and includes application_sha256; its guest-assignment signature is a different domain/purpose. It is not the artifact signer proof and cannot replace the supervisor's pre-launch artifact verification. |

## Why existing bytes cannot silently become a proof bundle

`artifact/store.go:Sign/Verify` signs the exact canonical manifest together with
the complete artifact object digest and key identity. Inserting the retained
proof into the already-digested ZIP changes the object digest, invalidating that
original signature and its existing native/version/readiness identity. Do not
rewrite existing objects, versions or current pointers to make delivery work.

Putting the rich manifest inside the current ZIP inventory also introduces a
self-inventory problem: the rich manifest describes every file, including the
thin manifest.json. Replacing it with the manifest that hashes itself is not a
defined supported format. Including a signature over the digest of the archive
that contains that same signature adds a separate circularity. A detached outer
bundle around unchanged payload/proof could avoid that circularity, but its
outer bytes have another digest and need an explicitly defined format and
separate payload identity. It is not today's W07 original object body.

ZIP comments/trailing bytes are not an escape hatch: current readZIP rejects
comments and trailing/concatenated content. Headers cannot transport a valid
1 MiB manifest under ordinary header bounds, and W07 has no approved such header.
Reconstructing generic JSONB, signing again at download time, weakening Verify,
using guest-assignment signatures or supplying database/wrapping credentials to
the worker would not deliver the original010 identity.

## Smallest incremental implementation proposal

There is no complete zero-contract-change delivery mechanism in the current
source. Reuse the existing private W10 authority/resolver as the narrow producer
of the retained proof; do not add an endpoint, SDK API, signer or authorization
engine. Root must explicitly select and approve the private representation
before implementation. The two existing-route choices have different costs:

| Choice | Required explicit contract decision |
| --- | --- |
| W10 detached proof extension (recommended for existing010 versions) | Extend the closed private Assignment schema with bounded exact retained proof for execution/readiness only. Preserve bytes through a defined byte encoding; do not generic-JSON reserialize. Approve a W10-only response-size exception because base64 of a 1 MiB manifest alone is 1,398,104 bytes, beyond ordinary 320 KiB JSON. Derive a checked full-response bound including configuration/input, use dedicated response memory/transfer accounting, and keep build omission. |
| W07 approved in-bundle intent | Define a versioned detached-proof container/representation and distinguish original artifact payload digest from transport container digest. Preserve every historical object's bytes and original010 proof. Review W07's exact-body/media/length expectations, bounded archive validation, worker cache and supervisor assembly before adopting it. This is a larger format integration, not a silent wrapper on current raw W07. |

The recommendation is a proposed contract delta, not approval to invent fields
or raise limits now. Until root chooses, current consumers must continue denying
missing proof. The common09 in-bundle intent remains an explicit documentation/
format reconciliation item if W10 detached delivery is chosen.

After representation approval, the implementation can be limited to:

1. Factor `custody.Assignments.artifactManifest`'s already-verified retained tuple
   into a detached internal proof value. Keep exact current original job/lease,
   key purpose, native snapshot and post-callback checks; attach it only to the
   approved representation. Never expose a raw lease token in callbacks/proof.
2. Update the corresponding existing private DTO/HTTP encoder and bounded worker
   decoder together, including explicit no-store, size and lifecycle rules.
   W07 remains original bytes if W10 is selected; no tenant/public SDK changes.
3. Construct `supervisor.Application` from that tuple plus the actual assigned
   W07 artifact digest, require exact W10 manifest_sha256 equality, and retain
   the existing cryptographic and current-lease/host checks. Worker code gets
   retained public verification keys only, never signer or Core DB credentials.
4. Independently verify exact-byte roundtrip near the 1 MiB boundary, original
   signature/object binding, all-NULL legacy denial, changed key/signature/
   payload denial, wrong job/lease/epoch and post-IO revocation, response bounds,
   build omission and unchanged W07 payload. These are future trusted byte/SQL/
   crypto checks, not permission to execute a guest or any restricted package.

No nativeassembly source or restricted verification was accessed or retried.
No tests, servers, provider calls, secrets, installations or shared/Production
operations were used. The original restrictions and actual worker/host/runtime
qualification remain open, separately from this software delivery proposal.

## Root engineering decision for concrete review

Root selected the W10 detached direction for design/security review, with no
implementation release yet: `artifact_proof` outside tenant Context carries
strict internal version plus exact original010 manifest bytes, key ID and
64-byte signature. Required for execution/readiness and forbidden for build.
The ordinary assignment/context projection stays at 320 KiB; only the complete
execution/readiness W10 HTTP response gets an explicit 2 MiB cap, checked by
actual JSON marshal before writing. Build stays 320 KiB. Runtime/guest frames,
generic worker responses and W07 bytes/digest do not change. Canonical contracts
and the private consumer must change together before any qualified worker uses
the unreleased private candidate.

There is no inherent security objection to that explicit private exception: it
preserves original010 identity and avoids repackaging/re-signing historical
objects. The following boundaries are necessary for a safe implementation:

- Three existing ordinary-size checks need deliberate separation:
  `custody.Assignments.Resolve` marshal/detach, `workerengine.ValidAssignmentFrame`
  and `workerapi.workerData`. Validate a detached proof-omitted projection under
  the original cap, then validate the proof and complete W10 response (including
  envelope/newline) under 2 MiB. Do not globally enlarge workerData or runtime's
  MaxFrameBytes. Reject before any success header/body or partial plaintext write.
- Decode no more than 2 MiB plus one sentinel byte. Bound base64-decoded manifest
  to 1 MiB, key ID to 1..128 bytes and signature to exactly64; enforce exact
  internal version, schema/duplicate-key/depth/EOF rules and kind requirements.
  Clear raw response/temporary proof buffers and never include them in errors.
- Require SHA256(original manifest)==W10 manifest_sha256. Construct Application
  only with a digest computed from actual W07 bytes and matched to the original
  assigned application identity; verify retained artifact signature and complete
  tenant/source/build/runtime binding. Tenant Context, canonical guest request
  and adapters must never receive artifact_proof or inherit the 2 MiB exception.
- A valid old proof alone does not authorize a launch. Preserve current original
  job/lease/epoch/key/host guards and post-IO checks. Do not supply worker-side DB
  credentials or invent owner/service identities. There is no installed worker
  HTTP daemon/claim-to-supervisor dispatcher in the reviewed current path; a
  bounded pure decoder is a concrete software component, not end-to-end runtime
  assembly or proof that these calls occur on a qualified host.
- Account separately for response JSON/base64, decoded proof, ordinary input and
  temporary detach copies under bounded request concurrency. A 2 MiB wire cap
  by itself does not prove the process's peak memory or host qualification.

Smallest proposed disjoint ownership after explicit source release:

| Owner | Exact files/boundary |
| --- | --- |
| Root contracts/integration | Existing chapter09 and OpenAPI Assignment/common W10 exception; existing workerengine/contracts.go, assignment_scope.go and proof.go; existing workerapi/engine_http.go with a W10-only encoder plus new focused proof HTTP fixtures. Change WIRE_DATABASE_PROJECTIONS.json only if its actual projection requires it; no schema/migration is needed for retained010 proof. |
| Result_delivery | Existing custody/assignments.go and new scoped assignment-proof tests: return detached already-verified original tuple, preserve current key/native callback guards and handle ordinary/full size checks without aliasing. |
| Build_recovery, if assigned | New supervisor/assignment.go and assignment_test.go: bounded strict trusted-worker response decoder/extractor into Application plus ordinary projection. It takes mandatory expected original assignment identity; it does not guess it from untrusted fields, add a daemon/provider or alter supervisor launch/qualification code. Documentation/evidence stays with this task. |

File ownership above is a proposal sent to root, not authorization to edit held
source. No code or verification was performed for this design decision.
