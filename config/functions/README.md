# Functions activation configuration proposals

Status: disabled, unrendered operator plans. These are not parsed by an existing complete worker daemon. The CLI loaders, protected credential resolver and activation validator remain software work. No credential, address, digest, host identity or approval is populated here; `@...@` must be rejected before activation.

| File | Intended future consumer |
|---|---|
| activation.example.json | Operator candidate/qualification evidence manifest; empty evidence and zero slots keep runtime admission disabled |
| worker-control.example.json | Pending `functions-worker-control` command constructing current workerapi.Server/workerengine.Store interfaces |
| pool-worker.example.json | Pending per-pool worker daemon and qualified Supervisor, with mTLS leaf identity and public trust keys only |
| artifact-gateway.example.json | Pending encrypted durable private Gateway and receipt signer, not the local filesystem fixture |
| broker.example.json | Pending W09/W11/W12 online guarded service/vault bridge |
| asset-pins.example.json | Exact reviewed Firecracker/jailer/kernel/rootfs/guest-agent/adapter/toolchain digests for all five languages; every runtime stays disabled |

Deployment stage (`development`, `staging`, later separately authorized `production`) is distinct from immutable project environment (`development` or `production`). An Infisical environment or deployment-stage string does not prove database/host isolation. Select and attest the actual target before using any stage credential or starting a process that can migrate.

Only individual authorized credential references are resolved into protected process credential files. Never place raw URLs with credentials, passwords, private keys, tenant secrets, bearer tokens or environment exports in these manifests, logs, images, receipts or package artifacts. Engineering Infisical and tenant vault custody remain separate. Worker guests receive neither domain. Control replay keys, artifact/gateway signers, qualification signer, tenant envelope/wrapping keys, broker capability signer and worker CA have distinct purposes/custody. Only trusted role-appropriate public verification keys enter worker trust inventory; the external qualification signer private key never resides there.

Current supervisor host receipt is canonical JSON encoded by its Go Qualification type, Ed25519-signed over `superso.functions.host-qualification/1` plus NUL plus canonical payload. SignedQualification's current Go byte fields need an explicitly reviewed file loader; these plans do not invent one. Receipt lifetime is at most24h and includes OP01–OP09 evidence plus exact host/kernel/architecture/pool/runtime and image/adapter digests. Build policy and private-object receipts have separate purposes/key maps and at most1h lifetime in current source. A config flag, copied test signature, preflight exit0 or mutable worker capability JSON cannot issue qualification.

A future renderer/loader must validate shapes, bounds, private addresses, absolute non-symlink owned paths, certificate/key permissions, custody references and every required receipt; reject unknown fields and unresolved placeholders; bind actual assets by digest; enforce online registry/revocation and deployment target. It must not add a host-process/Docker fallback or run migrations implicitly. Static JSON parsing of these examples proves only their syntax and disabled default, not operational readiness.

The activation runbook and systemd review templates describe the remaining interfaces and safe sequence. Current public SDK URLs/methods and execution IDs do not depend on worker placement, and are not changed by future private infrastructure migration.
