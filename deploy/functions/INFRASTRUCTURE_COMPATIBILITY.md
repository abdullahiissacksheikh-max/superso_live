# Existing VPS compatibility and safe preparation

Status: BLOCKED for runtime qualification. Checked 2026-12-11 via owner-authorized read-only SSH, using existing key authentication and a multiplexed connection. No password was requested or exposed. No sudo, package install, module load, network changes, guest execution, service restart or reboot occurred. Raw sanitized observations are normalized in `work/initiatives/SUPERSO-FUNCTIONS/INFRASTRUCTURE.json`.

## Confirmed Contabo decision —2026-12-11

Owner verified Cloud VPS8 NVMe (2026), instance203726906/host32359, EU, hostname vmi3726906,150GBNVMe and EUR15.50/month. Contabo’s [official nested virtualization guidance](https://contabo.com/blog/kb/103000271595-can-i-setup-nested-virtualization-on-my-server/) excludes VPS and permits VDS/dedicated products. This reconciles the observed VMX/SVM0 and absent /dev/kvm. No supported same-plan toggle is documented; package installation or device permissions cannot fix provider-hidden extensions. Account-specific exceptions are unverified; none was requested.

The [VPS documentation](https://docs.contabo.com/docs/servers-hosting/vps/) also states no direct conversion to Max Performance VPS. Preserve the existing Core/API/database host and qualify workers separately rather than assume a nondisruptive in-place conversion. [Max Performance VPS/VDS documentation](https://docs.contabo.com/docs/servers-hosting/max-performance-vps/) documents nested KVM support, but actual device access, Firecracker/jailer, network/cgroups, image and hostile corpus checks remain mandatory.

The [official pricing table](https://help.contabo.com/en/support/solutions/articles/103000428079-contabo-cloud-server-pricing-overview) lists VDS S at EUR54/month on a monthly contract, EUR45.90/month with12months or EUR43.20/month with24months, excluding VAT. A separate VDS S is an evaluation option, not an approved purchase or capacity promise. Setup/location/backup/storage/network charges and availability need a current quote. No longterm contract is selected. Keep the existing EUR15.50 server unchanged; one additional qualification target does not establish final build/run pool topology or production SLA.

## Verified observations and diagnosis

| Requirement | Current evidence | Meaning |
|---|---|---|
| Linux/architecture | Ubuntu24.04, kernel6.8.0-147-generic, x86_64 | Suitable architecture family; exact runtime/image qualification pending |
| Hardware virtualization exposure | 8 CPU flag rows, VMX0/SVM0 | Current guest cannot meet hardware KVM prerequisite |
| Kernel software | CONFIG_KVM/INTEL/AMD=m; corresponding .ko.zst files installed; dry-run resolves dependencies | Kernel support exists; no need to guess that missing packages explain everything |
| Loaded KVM/device | No loaded kvm module; /dev/kvm absent | KVM device access cannot be qualified; this is not merely kvm-group permission |
| Virtualization/provider | KVM guest, QEMU i440FX/SeaBIOS, cloud-id nocloud | Nested exposure absent; owner now confirms Contabo Cloud VPS; official nested policy excludes VPS |
| Firecracker/jailer | Both absent | Installation alone would not expose VMX/SVM |
| Isolation interfaces | cgroupv2 CPU/memory/IO/PIDs/cpuset; namespaces, seccomp, TUN/vsock kernel support; ip/nft/unshare present | Prerequisite interfaces only, not tested hostile-code isolation or delegated worker access |
| Resource sample | 8vCPUs;24031MiB RAM,1111MiB used; root~122GiB free; CPU idle in three1s samples | Point-in-time headroom only; no capacity/SLA/load qualification |

Firecracker requires working KVM and processor virtualization extensions; jailed operation and patched host/guest components remain required. Its upstream guidance warns that nested hosting is not as well tested as bare metal. See [Firecracker host guidance](https://github.com/firecracker-microvm/firecracker/blob/main/docs/prod-host-setup.md) and [getting started](https://github.com/firecracker-microvm/firecracker/blob/main/docs/getting-started.md).

The original technical observations establish missing guest exposure. Owner-confirmed Contabo identity now links it to the documented VPS restriction. Nested KVM requires support from the outer host and a CPU model exposing the extensions to the guest. Guest package installation, chmod or mknod cannot supply those extensions. See [Linux nested KVM documentation](https://www.kernel.org/doc/html/latest/virt/kvm/x86/running-nested-guests.html).

Provider identity was initially unknown from DMI and was supplied by the owner. No provider account or support message was accessed/sent. A provider-specific exception or migration could require interruption; none is approved or attempted.

## Reuse and alternatives

1. Current Contabo VPS nesting is unsupported. Any provider exception would require explicit written capability/cost/interruption confirmation; no supported enablement or Production change is assumed.
2. If available, use a separately authorized nonproduction VM with nested virtualization for OP01–OP10. Nested availability is not automatic Firecracker qualification. Existing Production stays control-plane-only until a separately reviewed release decision.
3. If nested exposure is unavailable, retain the existing Core/API/database/dashboard host and add a dedicated Linux bare-metal execution target, or a cloud instance explicitly supporting nested virtualization. This preserves the approved private build/run architecture. It does not require moving Production PostgreSQL.
4. Ordinary Docker or host subprocess execution is not an alternative hostile-code security boundary. The existing blueprint's gVisor trusted-private pilot remains a separate material-risk acceptance, not automatically enabled.

An example of an explicit provider control is [AWS nested virtualization](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/amazon-ec2-nested-virtualization.html), which lists supported instance families and states no additional charge for the nested feature itself; instance, storage and network costs remain separate. This is an alternative reference, not identification of the current provider or a purchase recommendation.

## Reviewable preparation workflow; do not execute on Production

- Confirm authorized isolated target, ownership, provider permission, hardware exposure and writable real /dev/kvm. Run KVM API/guest boot/teardown qualification there, then the isolated hostile corpus. Keep images and results bound to exact candidate hashes.
- Select a compatible upstream Firecracker release, verify its official release checksum/signature/provenance and matching jailer; pin executable, kernel, rootfs and all five adapter/toolchain digests. No floating version or prequalified runtime seed is supplied here.
- Provision separate build/run Unix identities, cgroupv2 delegated subtrees and network namespaces. Restrict supervisor capabilities; drop guest-side host privileges. Use fresh guests, read-only roots, bounded tmpfs and absolute deadlines; no host mounts/sockets/engineering credentials.
- Permit build registry traffic only through the integrity-checking proxy. Default deny guest egress, metadata, API/DB and private networks. Broker communication uses authenticated private channels and policy/lease fences.
- Issue pool-specific mTLS certificates with dedicated custody and revocation. Bind worker/artifact/broker listeners to private network only; public proxy must deny /internal. Runtime code receives only local scoped handles and approved secret files.
- Reserve CPU/memory/disk/queue limits separately for builder and runner pools. Measure slots/latency/teardown and legacy-service contention before owner approval; available RAM is not a concurrency allowance.
- Prepare signed private artifacts, encrypted storage and keys, restore/revocation journal, health/heartbeat, bounded redacted logs, metrics, alarms and assigned operator. Complete OP01–OP10 and independent review before runtime enablement.

Rollback: do not enable admission until qualification passes. For later approved installation, preserve existing services, disable new worker units/admission, revoke worker authority, destroy only owned guests, remove only owned network/cgroup resources, and retain additive DB/immutable artifacts. A Production deployment still requires same-candidate Development+Staging acceptance, restore evidence and owner release approval. No current rollback action is needed because no remote changes were made.

## Provisional cost and operational model

No purchase or quote is approved. The owner-confirmed Contabo VPS has no documented supported nested enablement; the lower-cost VDS alternative above supersedes generic worker budgeting for initial evaluation. An isolated eligible cloud VM can be time-limited for qualification; nested-feature availability does not include instance, volume, traffic, artifact storage or operator costs. Bare-metal worker capacity adds a separately managed kernel, patching, certificates, backups, alerts and OP01–OP10 maintenance while leaving the Core/API host unchanged.

For budgeting only, reserve approximately EUR150–250/month per small dedicated qualification/worker host plus EUR60–100 initial setup, before VAT, backups, storage and traffic. This is an engineering allowance, not a verified checkout quote or a measured Superso capacity recommendation. The official [Hetzner price adjustment table](https://docs.hetzner.com/general/infrastructure-and-availability/price-adjustment/) lists AX42-1 at EUR97.30/month plus EUR49 setup, excluding IPv4 and VAT, for its listed locations; the live [AX42 specification page](https://www.hetzner.com/dedicated-rootserver/ax42/) describes an8-core CPU,64GB RAM and2×512GB NVMe but its extracted page does not expose a checkout price. Obtain a fresh provider quote and actual permitted virtualization configuration before selecting capacity. Separate physical build/run hosts would multiply host costs; logically separated pools on one otherwise dedicated target still require explicit qualification and operator approval.

The upstream [Firecracker releases page](https://github.com/firecracker-microvm/firecracker/releases) currently identifies v1.18.0 and a Nitro Sandbox execution mode. That is a possible further architecture review, not a fallback enabled here: it requires a compatible AWS Nitro driver/instance, distinct qualification and any material-risk decision. The current QEMU/nocloud evidence establishes neither AWS Nitro eligibility nor such a device. The approved KVM target remains blocked.
