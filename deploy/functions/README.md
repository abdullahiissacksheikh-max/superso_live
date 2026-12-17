# Functions worker qualification checkpoint

> 2026-12-17. See [current candidate and qualification gates](QUALIFY_CANDIDATE.md) for the Linux worker, launcher, gateway, guest programs and integration boundary. Earlier status and availability statements below are historical. Activation remains closed.

This directory is the isolated Functions workstream's infrastructure entry point.
No worker deployment, live builder, executable language adapter or public isolation
qualification is represented by the current code.

Verified locally on 2026-12-11: Darwin 25.4.0 arm64; Go 1.25 through the backend
module; Node, Python, Dart, Flutter and Docker executable paths are present.
`/dev/kvm`, `firecracker` and `jailer` are absent. Tool discovery does not prove
Docker daemon availability or qualify container isolation. OP01 is blocked locally.

The `artifact` package validates bounded ZIP source, checks canonical manifests,
checks extracted file digests, signs/verifies with caller-supplied Ed25519 keys,
and offers a private local content-addressed object store. The store is a local
fixture implementation, without encryption, backup, key custody or durable remote
storage. No tenant source is executed by these primitives. `ExtractSource` must
be called within the qualified sandbox filesystem; its tests extract only trusted
synthetic archive fixtures in disposable directories.

The `runtime` package validates bounded length-prefixed JSON and source manifest
profiles for all five languages. Fixed argument arrays describe approved build
steps but do not run them. `DisabledSupervisor` rejects build and execution.
The profiles are preparation for image qualification, not runtime availability.

Before a supervisor can replace the disabled implementation, record an explicitly
authorized nonproduction Linux/KVM host and complete OP01–OP10 in
`SUPERSO_FUNCTIONS_RESEARCH/26_INFRASTRUCTURE_OPERATIONS_QUALIFICATION.md`.
The candidate must bind host/kernel/architecture, Firecracker/jailer/kernel/rootfs
digests, immutable runtime and adapter digests, pool-specific mTLS identities,
private worker listener, and exact artifact/key custody references without values.
Use distinct build/run pools, fresh guests, read-only roots, bounded tmpfs/cgroups,
default-deny guest networking, registry proxy for build only, no host mounts, and
externally enforced deadlines/teardown. Collect the hostile-code corpus only on
that approved isolated target; never on this Mac or the API host.

Remaining implementation: real microVM supervisor and guest adapters, worker mTLS
and fenced job control, image qualification and dependency/SBOM scanner, encrypted
durable gateway, key rotation/revocation, quarantine reconciliation, backup/restore,
host limits/egress enforcement and independent security acceptance. No Docker or
host-process fallback is authorized by these code paths.

Local fixture checks (run from `backend/`):

```sh
go test -race ./internal/modules/functions/artifact ./internal/modules/functions/runtime
go vet ./internal/modules/functions/artifact ./internal/modules/functions/runtime
```

These checks establish local primitive behavior only, not Development/Staging
runtime acceptance or public hostile-code isolation.
