# Independent guest bridge software review

Reviewer artifact_runtime; author database specialist. Status: scoped local
software review passed after corrections; full runtime/host acceptance pending.
Updated 2026-12-11T20:38:57.829454+00:00. Candidate feature/superso-functions at base
ceae0d359e3d7c0721fc16dd54b6307204ed96dd plus exact working-tree hashes below.
Ownership reviewed ONLY new guestbridge/** and cmd/functions-guest-agent/**.
Reviewer changed only guestbridge/review_test.go and this record. Existing
supervisor, artifact, runtime and guest wrappers are reviewer-authored historical
modules and are NOT independently reapproved by this review.

## Findings and corrections

GB01: original trusted launch Binding did not bind the adapter request bytes.
A valid new signature could retain launch IDs while changing input, optional
subject or attempt, and CurrentLeaseGuard only received Binding. Author confirmed
the source-level counterexample. RequestSHA256 was added before the first
reviewer test binary compiled, so there is no claim of executing a failing
old-code regression. The new mandatory digest is checked against exact request
bytes; Host then compares the entire signed binding against its trusted launch
binding. Three independently authored substitution cases obtain a fresh signed
request digest under an old trusted launch and deny. A fourth case changes the
request under the original digest and denies. Signer authority alone is not
original admission authority: the native guard/launch provider must resolve this
digest from trusted admitted input/subject/attempt custody.

GB02: validateResult accepted USER_ERROR with missing or JSON-null required
message. Independently executed TestReviewAdapterErrorsRequireTypedMessage failed
on the missing-message case, recorded findings.jsonl. Author corrected nested
error validation to require exactly code/message with a string message. Separate
missing/null reviewer cases now pass, and explicit empty string remains valid.

No remaining blocking defect found for the explicitly scoped source/transport
foundation and mandatory external authority contracts. This is not approval of
those absent native implementations.

## Independent reproduction

- Before reviewer fixtures,36 existing race cases passed (baseline.jsonl).
- Final `go test -race -count=1 -json ./internal/modules/functions/guestbridge
  ./cmd/functions-guest-agent`:43 reported test/subtest passes,0 failures/skips
  (final-tests.jsonl). These counts describe distinct snapshots, not79 tests.
- Native `go vet` and Linuxamd64 `go vet` for both packages passed.
- Linuxamd64 and Linuxarm64 guest-agent cross-builds passed, explicit outputs
  under .run/functions/guestbridge-review/. No binary was executed.
- Final author source hashes match its IMPLEMENTATION_EVIDENCE.json exactly.

Source checks: signed dedicated assignment/boot domains and bounded frames;
exact current launch identity/digest/nonce/lease and request/context mapping;
input/output JSON bounds, duplicate/case-alias/trailing-data rejection; bounded
log stream and current authority before each effect and after terminal EOF;
Stopper invoked with trusted launch binding even for invalid signatures and
caller cancellation, cleanup context bounded separately, result cleared when
physical stop proof is absent. Missing guard/connector/log sink denies.

Native Linux connector was READ/SOURCE-REVIEWED only: anchored no-symlink private
directory traversal, UDS ownership/type/mode/inode checks, SO_PEERCRED PID/UID/GID,
process start-time checks around executable hash/cgroup inspection and after
connect, launch-binding digest, bounded exact Firecracker CONNECT acknowledgment.
Guest source requires actual AF_VSOCK CID3/hostCID2, UID10000, no_new_privs,
read-only root/app, root-owned non-writable fixed profile/public key/adapter and
adapter hash. It accepts one assignment and runs only fixed /superso/adapter with
minimal environment and fixed descriptor protocol; process-group/deadline cleanup
is coded. Build/readiness invocation rejects instead of manufacturing execution
IDs. Signed guest profile does not pretend to attest its own rootfs; external
host qualification must bind actual rootfs/application and real resource limits.

Object helper checks assigned tenant/kind/size/digest before quarantining, bounded
chunks plus current guard, exact full length and EOF/SHA256 before seal, abort on
uncertain failure with separate cleanup context. It cannot verify provenance,
create a version, charge a tenant, publish verified artifacts or execute bytes.
Its required encrypted QuarantineSink/ObjectGuard remain unwired.

## Limits and integration gates

Tests use trusted fake lease/current guards, signing keys, stop/log/quarantine
sinks and local loopback byte streams. They do not call RunGuest, fixedRunner,
adapters, handlers, Firecracker, KVM or any provider. No real UDS/SO_PEERCRED,
Linux cgroup/process-incarnation or read-only guest mount was exercised on this
Darwin host; cross-build/vet are source checks only. No secret/remote/API process
or shared database was used. There is no native current guard, launch adapter,
physical Stopper, redacting fenced log store, artifact custody implementation,
signing custody or supervisor wiring supplied by this package.

The eventual native log sink must perform original physical lease/epoch fencing
inside its durable write transaction; a preceding CheckCurrent does not replace
that atomic authority. Actual CPU/memory/tmp/PID enforcement comes from qualified
supervisor launch and guard evidence, not this frame parser. Readiness/build
adapter bridges, hardware metering, broker channels, operational cleanup and all
five real language lifecycles remain open. No OP/SEC/T-LANG/IMP or Development/
Staging/Production acceptance follows from these43 checks. Future source changes
require impact review.

## Candidate SHA256

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/guestbridge/agent.go` | `708a2b95d6c8222515f02fa0e9a7654905697553421ded49e624ce571c2eb91d` |
| `backend/internal/modules/functions/guestbridge/agent_linux.go` | `77da05fbc5c4c38756b2fd38efa5c23d9c4d581d0583b0dff1c7d307541248ef` |
| `backend/internal/modules/functions/guestbridge/agent_other.go` | `18720d84f2afffd4fd2de31b184fc809b2ffc796f6784fcbf8aaaf0bba3e393c` |
| `backend/internal/modules/functions/guestbridge/artifact.go` | `45f20a3cb558d13b9cf21761a344ce2557912af7cbb287880b141d51c706014b` |
| `backend/internal/modules/functions/guestbridge/artifact_test.go` | `d332d108e5ecf9d40b5e34a8976d030dcb2ba9b5af0abe6eed8d8fad26d3cdd9` |
| `backend/internal/modules/functions/guestbridge/boot.go` | `76354cbd8811308b2db4ae79eb57c403b5e9c43d22cca1e28d71d8e463325b66` |
| `backend/internal/modules/functions/guestbridge/bridge_test.go` | `f2047865be5865a5c7d3f76a836577420a88b317a01ace1de28a09988f9a18e3` |
| `backend/internal/modules/functions/guestbridge/host.go` | `9668c1c515c4bd481a716938bb55fa244708c7dd76fd6dc11d3cd78f8d87e812` |
| `backend/internal/modules/functions/guestbridge/host_linux.go` | `8e3d69492aa9aa06c3e645242cb8b37cf6f24e95a320a1b5b9a4abf11af28688` |
| `backend/internal/modules/functions/guestbridge/host_other.go` | `6250a9fb7116fd1c5f83e0baedcee2988aeacc2f71d6853eb155a00ac56edbb2` |
| `backend/internal/modules/functions/guestbridge/native.go` | `39df0205a5c1135fe908bbf84129f56e19bea9051b64e5fbb6c1d52f7e76a297` |
| `backend/internal/modules/functions/guestbridge/protocol.go` | `bfaa280fc73a16ed781dbea07801c626629596d1d11c37eef86fe1204dba2c47` |
| `backend/internal/modules/functions/guestbridge/review_test.go` | `384face10a4e5e9a4c79573f5d7de59170b1c6dc50af195764781452bc8b6cfa` |
| `backend/cmd/functions-guest-agent/main.go` | `7c53e396a039470c5bb0408ed54db5437341d277de986f8739c3e8f024c8dcd5` |
