# Independent supervisor resource-profile review

Reviewer: sdk agent, independent of artifact_runtime-authored resource corrections. Updated: 2026-12-11T17:44:21.271390+00:00

Scope: supervisor/** request/profile, signed qualification, plan generation and process boundary; deploy/functions/guest/init.sh and its README. No production source edits by reviewer. This is scoped local source approval of resource propagation, not operational isolation or complete runtime approval.

Independent checks from backend: go test -race -count=1 -json ./internal/modules/functions/supervisor — 17test/subtest passes,0fail/skip; go vet ./internal/modules/functions/supervisor exit0. From worktree: sh -n deploy/functions/guest/init.sh exit0. Log .run/functions/supervisor-resource-independent.jsonl. Tests inject synthetic signed receipts/assets/host/process behavior; no microVM, tenant handler or KVM host probe ran in this review. Darwin fail-closed test observes unsupported host only, not existing VPS qualification.

## Findings and disposition

No blocking defect found in the scoped resource-profile correction. Execution/readiness require TmpMiB1..64, PIDs64 and no scratch drive; build requires TmpMiB64, PIDs128, ScratchMiB1024 plus fixed1024MiB/1000millicore ceiling. Unset/out-of-profile values reject. Signed canonical host qualification requires build scratch digest and forbids scratch receipt field for other pools. prepare checks exact1GiB source length and digest when making a fresh private scratch copy; its writable drive is build-only. Kernel resource arguments derive from validated integers/fixed pool, never manifest text. Guest init rejects missing/duplicate/profile-mismatched arguments before adapter launch, uses requested tmpfs, fixed /tmp symlink into the same bounded mount, verifies build block size and mounts only that workspace writable nosuid/nodev. Tests verify execution7MiB boot args and all execution drives readonly; positive real1GiB filesystem staging/mount is not exercised.

## Mandatory unverified boundaries

- The installed qualified guest image must prove shell/tool behavior (including ulimit -u, setpriv, blockdev, mount), ext4 emptiness/size, mountpoints/symlink and actual UID/process/tmp limits. sh -n is syntax only; it never executes guest init on the host.
- Real private guest-agent/vsock framed request/result and artifact bridge remains absent. Supervisor returns process observation, not execution result or build artifact.
- Narrow privilege/cgroup helper, actual jailer flags/namespace/device setup, cgroup teardown and end-to-end cancellation remain unqualified. Hardened nonroot daemon cannot simply run current privileged jailer setup; do not weaken template or claim runnable worker.
- Whole-VMM memory.max equals requested guest memory and includes VMM overhead; actual usable guest/host reserve and capacity require measurement under OP01/OP02. No hardware capacity/SLO is inferred.
- No signed real qualification receipt, runtime/image build/provenance, operational key enrollment/revocation, encrypted durable custody, backup/restore, all five language lifecycles, hostile-code corpus, Development/Staging or OP01–OP10 acceptance passed.

Reviewer disposition: resource-source correction LOCALLY VERIFIED / independently reviewed within scope. Runtime/platform acceptance remains pending. Existing owner decision retains current VPS without purchase/upgrade or repeated host probes.

## SHA-256 snapshot

- backend/internal/modules/functions/supervisor/plan.go: 5307a059733874572227db36466d6fdf041dbf322bd4e02978963c1702f39126
- backend/internal/modules/functions/supervisor/process.go: d1ed3e184517affcfdf9ea1e68866bca8afede11b9a598191601ec9c3ffecaed
- backend/internal/modules/functions/supervisor/qualification.go: cb899af1469a32809b21c07a3c5d53f06a7118208e1a908b8ca763baa37b1876
- backend/internal/modules/functions/supervisor/supervisor.go: 627fa00988f8ea60923a5fc7fcd509996018daae256e12943d1cce5e396b135e
- backend/internal/modules/functions/supervisor/supervisor_test.go: 0eea83dbce5f1d947499667d8ce9dd7427305726d219482f8a0bbace9b38914a
- deploy/functions/guest/init.sh: e426ed173155fb25b312e9b0937a8c48c48cb38106f3e453ccd5e89668d4014f
- deploy/functions/guest/README.md: 2f78265e21149daa168744e94059ddd41aa1a1357f002fb991b76a3806cd9bdc
