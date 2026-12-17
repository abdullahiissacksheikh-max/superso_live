# Independent supervisor and guest-source review

Reviewer: `/root/database`, independent of `artifact_runtime`, the supervisor/guest-source author. Date: 2026-12-11. Base branch `feature/superso-functions`; uncommitted candidate fingerprints below. No other worktree, production host, credential, paid provider or tenant workload accessed.

**Outcome: PASS for the explicitly limited local source/cryptographic gate/process-plan foundation.** No qualified execution infrastructure or language acceptance is approved. No entire IMP04/IMP05/IMP15/IMP17 or OP01–OP10 gate is passed by this review.

## Reviewed boundary

Read `supervisor/{qualification,plan,supervisor,process,supervisor_test}.go`, the read-only `deploy/functions/qualify-host.sh`, and `deploy/functions/guest/` authored Node/Python/Go/Dart wrappers, guest init and checkpoint documentation. The supervisor is currently a guarded microVM process-lifecycle primitive; it does not exchange vsock input/output or persist a function result. The tests substitute a fake host and fake process launcher with synthetic signed receipts and synthetic non-executable asset bytes.

No blocking defect was found within that stated foundation scope. It must remain unavailable for actual tenant execution until the separate infrastructure/runtime gates below are satisfied.

## Source findings

- Qualification uses an externally configured Ed25519 public trust anchor; the production API accepts no worker boolean as qualification and ships no receipt/signing helper. Signed canonical payload bytes bind host identity/kernel/architecture, pool, runtime key, evidence and pinned Firecracker/jailer/kernel/rootfs/adapter digests. Unknown fields, altered/noncanonical encodings, expired/future or overly long receipts, mismatched host/runtime and missing OP01–OP09 attestations fail closed. The public key's independent provisioning/custody remains an operational trust requirement, not something this library can self-certify. OP10 is final platform scope rather than a host receipt substitute.
- Artifact signature and parsed canonical manifest ancestry/runtime/image/adapter bindings are checked before staging. Trusted digest-only assets are opened beneath a private operator root, copied into a fresh private tree and hashed; tenant path, executable, shell and ambient child environment inputs are absent. Failed preparation and return paths remove that call's owned directory. This does not independently establish the sealed disk production format or root-image contents.
- Requests reject invalid IDs, pool/runtime mismatch, expired/excessive deadlines and out-of-profile CPU/memory/PID bounds. Receipt expiry and absolute deadline are checked again after copying, before launch; the run context retains the absolute deadline. Copy operations themselves are bounded but not cancellation-aware; measured staging I/O/cancellation latency remains an operational qualification concern.
- Plans contain read-only root/application block devices, no guest network interface, a private vsock endpoint and pinned jailer/Firecracker arguments/cgroups. Exact jailer flag compatibility, directory ownership behavior, cgroup accounting including VMM overhead, seccomp/network/isolation corpus and host capacity have not been demonstrated by source checks.
- Native launch uses an argument vector, empty environment and a foreground process, with deadline/cancel kill and a1MiB bounded log collector. No real foreground exec behavior, descendant/cgroup/socket cleanup, resource kill behavior,16KiB/s log rate limit or secret redaction is verified by the fake launcher. Those remain mandatory qualification/integration work.
- Guest wrappers frame bounded JSON, keep user output separate from the control descriptors and return sanitized errors. Their handlers are authored compilation fixtures; no handler was executed by this review. Node/Python/Dart/Go validation details differ, and the documented strict trusted supervisor input/output validator remains mandatory. The language timers/context are cooperative; only a separately qualified outer VM can enforce termination against hostile code.

## Independent executed checks

- `cd backend && go test ./internal/modules/functions/supervisor -count=1 -race` — PASS,15 test/subtest passes reported. This includes synthetic receipt/signature/host/gate/ancestry/digest/limit failures, fake cancellation/deadline teardown and bounded logs. No real VMM or handler runs.
- `cd backend && go vet ./internal/modules/functions/supervisor` — PASS.
- `node --check deploy/functions/guest/node/adapter.mjs` — PASS; syntax only, no import or handler execution. The Node wrapper is shared by JavaScript and compiled TypeScript.
- `python3 -I -c "import ast,pathlib; ast.parse(pathlib.Path('deploy/functions/guest/python/adapter.py').read_text())"` — PASS; AST only, no tenant imports/execution.
- `sh -n deploy/functions/guest/init.sh` — PASS; shell syntax only, no mounts or guest agent executed.
- `sh deploy/functions/qualify-host.sh` — expected exit3, explicit `NOT_QUALIFIED`; Darwin arm64/kernel25.4.0, no KVM character device, no Firecracker/jailer detected, `guest_started: false`. It issued no receipt and started no process/guest.

Go Linux cross-build and Dart analyzer/kernel compilation are recorded in the author's guest checkpoint. I read that evidence but did not rerun or relabel those author checks as fresh independent language verification. Successful wrapper compilation is not runtime support.

## Mandatory remaining gates

No real Linux/KVM host or independently signed qualification receipt is provided. Image production/provenance, guest agent and private vsock/result exchange, broker routing, worker authentication/lease integration, artifact disk verification, key custody/revocation, cancellation/teardown, measured limits, backup/restore, actual five-language lifecycle and hostile-code corpus remain incomplete or unverified. Development/Staging execution, all runtime lifecycle tests and final platform acceptance remain blocked. Root API/DB hosts and the Mac must never be selected as an unqualified fallback.

## Candidate fingerprints

| File | SHA256 |
|---|---|
| `supervisor/qualification.go` | `0f71813690a8ab80b8503d6a7a4a611a8678237c9a0220c42ac6ec33c195b1ea` |
| `supervisor/plan.go` | `c4e60219b0b0dc64dc135a61c95c8bb8cb20ac6c1043fd0c8d73d3afd9ff40dd` |
| `supervisor/supervisor.go` | `627fa00988f8ea60923a5fc7fcd509996018daae256e12943d1cce5e396b135e` |
| `supervisor/process.go` | `d1ed3e184517affcfdf9ea1e68866bca8afede11b9a598191601ec9c3ffecaed` |
| `supervisor/supervisor_test.go` | `a276b41181de2ecb2fcd602bbce5110843154bd6feae74b1c9466d3e445e8707` |
| `deploy/functions/qualify-host.sh` | `957218501105ba0d3d668e965e9e0f563fbb94dce6c3000e6d4882fe33e7cc98` |
| `guest/node/adapter.mjs` | `0bcd81b2520f6d12b6aa58128afbd8efb5ceae5d242e526f2d063feae7944050` |
| `guest/python/adapter.py` | `9ad293c5c510406c9ed265fef3041ef9537db98d186fd5fb30ed4630d030fe66` |
| `guest/go/main.go` | `50c7901faede19c81b64d5c5b2a429442fa49eedb440ede1cf9128c447f8afd9` |
| `guest/dart/bin/runner.dart` | `d65eab2ebf65e3d9c0178401c2758d45e7f8b27b8b868213c1a7ac4be2a7d99c` |
| `guest/init.sh` | `659d34159936ff7e84f72c403b5ed166235586aa3ff0d56a47b418a67c96b2d5` |

Paths abbreviated to the reviewed `backend/internal/modules/functions/supervisor/` and `deploy/functions/guest/` directories where indicated. Approval applies only to these scoped source foundations and their exact fingerprints, with every unverified runtime/operational gate retained above.
