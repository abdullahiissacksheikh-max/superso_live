# Independent original builder assignment review

Status: pending → in-progress → scoped passed, 2026-12-12. Author: build_recovery. Reviewer:
independent recovery QA. Author confirmed all 11 source/doc files frozen before
checks; all hashes match BUILDER_ASSIGNMENT_TASK.json. Ownership: this report,
source manifest and reviewer-only builder_recovery_review_test.go files.

Scope: original signed assignment transport to builder fd5, strict bound/EOF,
verified operator BootProfile keys, fd3 exact byte equality, signed physical lease
ancestry and BUILD root/builder versus TARGET runtime image/adapter, /2 profile
and /3 fixed resources. Read-only Linux descriptor/process/cancellation review.
No fixedRunner, guestbuilder, adapter, tenant code, compiler or VM is executed.

Owner terminal restriction "This content can't be shown": affected verification
UNKNOWN/UNRESOLVED. No reproduction, bypass or hidden-content reconstruction.

## Recovery evidence and independent checks

Saved `.run/functions/offline-builder-assignment-author/packages.jsonl` completed
137 author race test/subtest passes, zero failures/skips (guestbridge76,
guestbuild61). Author vet and Linux amd64/arm64 CLI compilation are historical
compile-only evidence; binaries were never executed. No redundant full-package or
cross-build run was performed by this reviewer. All 11 author source/doc hashes
matched before and after review. Exact author and new reviewer fixture hashes:
[BUILDER_ASSIGNMENT_RECOVERY_SOURCE.json](BUILDER_ASSIGNMENT_RECOVERY_SOURCE.json).

Independent targeted race checks in
`.run/functions/builder-assignment-independent-recovery-corrected.jsonl` passed
24 cases, zero failures/skips; vet passed both packages. Checks include original
signed envelope byte preservation through memory-only serve, exact fd3-request
comparison, unknown keys, nonce/lease/expiry failures, distinct physical BUILD
root versus TARGET image, builder/profile/resources/adapter binding, frame
truncation/zero/oversize/trailing/second-frame denial, and no implicit self-trust.
New reviewer tests additionally verify future/equal-expiry boot denial, a foreign
key with the same ID, unchanged input buffers, actual nested signed-payload
whitespace tampering denial, exact64KiB byte-by-byte fragmented frame acceptance,
no alias to caller frame bytes, and rejection of an oversized declared length
before any body read or allocation.

The initial new reviewer whitespace test failed because json.Marshal compacted
away its intended RawMessage tampering before verification. Reviewer changed
only that fixture to alter the transmitted nested payload after serialization;
this correctly exercises signature byte integrity. Initial failed evidence is
preserved in `.run/functions/builder-assignment-independent-recovery.jsonl`.
This was a reviewer fixture error, not an implementation finding. The author's
separate earlier fixture correction remains preserved in its task evidence.

## Read-only private process boundary review

Agent native launch adds only the dedicated assignment reader as ExtraFiles[2]
(fd5), alongside fd3 request input and fd4 result output. It sends a detached copy
of the original signed envelope without reserializing its signed payload, closes
parent reader copies, writes fd3 then fd5 with EOF, and closes writers. Context
cancellation closes private pipes and kills the process group; WaitDelay bounds
inherited-output waits, and final group kill prevents reuse of descendants.
No launch path or guestBoot was executed during this review.

Builder native guard requires fd5 to be a pipe, enables nonblocking polling,
sets close-on-exec before any dependency process, applies a five-second read
deadline and context-triggered close, reads the four-byte bounded length before
allocation, requires EOF after exactly one frame and closes fd5 before source
access. Fd3/fd4 are likewise private pipes with close-on-exec. This is source
verification only; Linux kernel descriptor behavior and real child termination
are not operationally qualified by memory fixtures.

Native guard reloads the immutable root-owned/no-follow bounded boot authority
key and signed BootProfile, verifies its signature and freshness, then verifies
original assignment against those anchored public keys. The signed physical
binding is compared with offline /2 BUILD-root/builder and TARGET image/adapter
and exact composite profile/fixed resources. Source is opened only after this
verification. Public helper assumes its supplied BootProfile was already verified;
it does not independently qualify an arbitrary supplied boot object.

No unresolved finding in this scoped bridge review. Original assignment signature
and expiry prove supplied original authority bytes; current native lease/host
qualification still requires the separately approved host/worker guard. Actual
image/cache provisioning, host identity/isolation, source transport on real vsock,
EOF/stop evidence, artifact/provenance custody and shared Development/Staging
remain open. No fixedRunner, builder executable, dependency tool, adapter, tenant
handler, guest or VM ran. Full platform/IMP/release approval is not implied.
Unknown restricted terminal verification remains UNRESOLVED without bypass.
