# Private guest bridge

Current software candidate: execution transport, readiness import/probe transport and a build source-transfer boundary. Status: approval pending independent review of this extension. Author owns only this package and cmd/functions-guest-agent. Root owns native integration; artifact/runtime specialist owns shared private DTOs, existing guest wrappers, supervisor and actual builder implementation. No adapter, handler, builder, VMM or tenant code ran in these tests.

## Protocol and authority

The public adapter protocol remains `superso.functions/1`, one4-byte big-endian bounded JSON request/result on descriptors3/4. A private signed assignment binds the original request bytes through RequestSHA256 to its actual job/lease/generation/nonce, project/environment/function, source/build, runtime/digests and absolute deadline. Host.Binding comes from the trusted launch result; another signed payload cannot substitute input/subject/attempt. Dedicated assignment/boot keys are injected; no private signing key, worker token, Core/provider credential or engineering secret enters a frame.

Host requires current original-authority/host qualification, an anchored native connector, a redacting log sink and actual physical Stopper. Its bounded cleanup runs even on bad/expired signatures for a trusted launched binding. Guard checks precede connection, every log/result/source chunk and terminal acceptance. Peer EOF after the only result is mandatory. stdout/stderr are bounded logs, never worker authority. Missing keys/guards/stop/qualification deny. A guest result never creates an execution completion, immutable version, usage or trusted worker proof.

Native Linux connector opens private directories without symlink components; verifies socket owner/mode/inode and actual SO_PEERCRED PID/UID/GID; pins process start time, executable hash and exact cgroup around dialing. Endpoint.BindingSHA256 binds the actual launch. Source uses the same endpoint/peer verification. The [official Firecracker hybrid handshake](https://github.com/firecracker-microvm/firecracker/blob/main/docs/vsock.md) returns an allocated host-side port; its bounded parser consumes only the acknowledgment line.

## Trusted modes

- Execution keeps its existing frame/argv and actual execution/attempt IDs.
- Readiness uses the separately reviewed runtime.ReadinessRequest exact decoder, real job/lease/deployment, input:null and no execution/attempt/subject/secret/grant identity. Signed Boot.Kind and Binding.Kind must agree before the only fixed argv `--readiness` is selected. Successful output must be exactly the shared ready:true acknowledgment; safe protocol/import errors remain failures. The existing wrappers import/validate handler availability without calling the handler. Module/package initialization remains untrusted guest code and requires full sandbox qualification.
- Build uses the strict private BuildRequest and fixed `/superso/builder` with no caller arguments. It never falls back to the invocation adapter. A missing actual pinned builder binary is unavailable. Successful build output remains unavailable until artifact transfer, signed manifest/file/provenance verification and native version settlement are connected; compiler/DTO success cannot qualify an artifact. Typed failure transport is supported.

| Field in build mode | Meaning |
|---|---|
| Binding.ImageSHA256 | Actual independently qualified BUILD root/image |
| Binding.BuilderSHA256 / Boot.BuilderSHA256 | Actual fixed `/superso/builder` file digest |
| BuildRequest.ImageSHA256 | TARGET execution runtime image for artifact metadata |
| BuildRequest.AdapterSHA256 / Binding.AdapterSHA256 / Boot.AdapterSHA256 | TARGET runtime adapter/template metadata; no invocation adapter file is required in the build root |
| RequestSHA256 / BuildProfileSHA256 | Exact original frame and admitted immutable build profile; digest syntax alone is not approval |

CurrentLeaseGuard must independently compare the target frame/image/profile to original native admission AND actual build root/builder to a qualified immutable profile. Those images need not match. Execution/readiness keep their existing actual application/adapter/image checks. The root image does not embed a self-referential rootfs hash; outer qualification verifies it independently.

The builder transport now preserves the exact original signed assignment bytes
through a private runner method and a separate bounded fd5 pipe. The builder
reverifies them against immutable BootProfile assignment keys and exact fd3 bytes
before using the physical BUILD image digest. Original signatures are never
recreated from decoded guest metadata. fd5 closes on exec and cancellation; its
64KiB limit is checked before allocation and trailing bytes are rejected.
This changes only private builder control; execution/readiness DTOs stay intact.

## Source and artifact bytes

Build source port5001 is opened before the control listener, avoiding a source-listen race. Both accept only actual hostCID2 into guestCID3. Source carries a bounded SignedAssignment frame followed by exact assigned bytes<=10MiB and EOF. It must match the verified control binding/request, nonce, source/build/job/lease IDs and digest. SourceProvider must verify current private encrypted custody and return a context-aware reader whose Close interrupts Read. No host extraction or dependency execution occurs.

Native source staging is Linux-guest-only: actual uid10000/no_new_privs/CID3, read-only root, fresh bounded ext4 scratch on `/dev/vdb` at `/workspace`, exclusive nofollow0600 fixed `/workspace/source.zip`, exact size/digest/EOF, fsync file+directory before the fixed builder. Failed staging aborts only its own recorded inode; the mandatory outer stop proof destroys the VM/scratch. Build has no application drive; execution/readiness require read-only /app. All fixed executables/boot keys/profile files are root-owned immutable image files and independently pinned; no caller path or host execution fallback exists.

ReceiveObject remains a separate bounded authenticated source/artifact quarantine primitive with mandatory current ObjectGuard and QuarantineSink. It cannot extract or publish executable artifacts. No native encrypted quarantine/source provider/guard or artifact-result transfer adapter is wired by this package.

## Evidence and open gates

This extension passed74 race test/subtest cases,0 failures/skips; native and Linuxamd64 vet; Linuxamd64/arm64 guest-agent command cross-builds. Evidence: `.run/functions/guestbridge-private-modes-author.jsonl` and PRIVATE_MODES_EVIDENCE.json. Tests use real loopback byte streams with explicitly fake authority, stop/log hooks and in-memory staging/quarantine of trusted synthetic bytes. They never call fixedRunner, RunGuest, guest filesystem staging, import handlers, compile tenant source or start a VM. Original GB01 request-binding and GB02 typed-error fixes remain tested; their earlier review is a historical snapshot, not approval of this extension.

Actual launch/image/profile provisioning, native original-current guard, physical stop/meters, encrypted custody adapters, guest source filesystem qualification, actual builder/dependency driver, verified artifact/provenance transfer, broker service channel, log durability/accounting and full five-language Development/Staging lifecycle remain open. No host/KVM, public multi-tenant isolation, runtime language, stage, OP/SEC or complete IMP gate is passed by these software checks. Next: independent review at this exact source snapshot, then coordinated actual builder/artifact/native integration.

PM01 independent correction: source acceptance rechecks context and absolute deadline after stage.Seal returns. Native fsync sealing retains its directory/inode abort authority until the receiver's final guard and release; failed/late sealing remains removable through Abort rather than claiming accepted source. The unchanged reviewer delayed-Seal fixture now passes. Refrozen author capture75 race cases,0fail/skip, native/Linux vet and both Linux command cross-builds passed; hashes refreshed in PRIVATE_MODES_EVIDENCE.json. This is source-transfer software evidence only; no actual guest filesystem, adapter, builder or VM was executed.

## Candidate execution bootstrap

The launch issuer signs SettingsSHA256 over immutable variables and the alias to version-ID mapping. An execution launch without this commitment is refused. Before starting an adapter the verified agent on vsock 5002 sends the assignment nonce in one framed JSON string. The worker refreshes the lease, matches the scoped assignment, obtains W11 authorization even for zero bindings, checks exact versions and rechecks its guard before writing the response. Deadline and cancellation apply to this exchange. One-use guest tmpfs holds /run/superso/variables.json and /run/superso/secrets/<alias> with exclusive creation and mode 0400. No loader environment mutation or build/readiness access. A guest process with that identity can read its assigned files. Teardown is the lifetime boundary. Never include values in logs, exceptions or fixture receipts.

After bootstrap Node, Python and Go use duplex fd 5. Only the signed Dart execution profile selects broker_pipes=true for separate reply fd 5 and request fd 6. See deploy/functions/guest/README.md for the fixed image entries. Ports 5000, 5001 and 5003 are reserved for control, build source and quarantine upload respectively. Use matching agent and worker builds. Previous transport-only fixtures are historical and cannot qualify this protocol.

### Firecracker control transport

Use a matched launcher and guest agent. On host EOF Firecracker shuts down both directions of a hybrid connection. The launcher opens 5000 for the single signed request and 5004 for the reply before writing the assignment. Both lanes require the same measured VM endpoint and host CID 2. The guest checks the request through EOF before execution. Existing nonce, lease, sequence and terminal EOF checks still apply on the response lane. The launcher relays to one private worker descriptor even without an observation store. No fallback to a legacy single socket. These are guest vsock ports only. Do not expose TCP listeners or open firewall ports. Rebuild and requalify both roots and update signed disk measurements before use.
