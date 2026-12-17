# Independent guest builder source review

Task: guest-offline-builder. Reviewer: database. Author: artifact_runtime.
Status: PASSED for the explicit local software scope, 2026-12-12. Ownership: this review record and
`backend/internal/modules/functions/guestbuild/review_test.go` only.

Scope: guestbuild package and functions-guest-builder CLI source, including
signed boot/policy/self checks, fixed offline commands and environment, bounded
source/cache handling, source immutability, target/build digest separation,
TypeScript emitted entry, dependency inventory, provenance and unsigned
quarantine output. No production implementation edits by reviewer.

## Findings

GBU01: independently reproduced. `requirements()` accepted multiple permitted
Python wheel hashes but its repeated regex capture retained only the final hash
in dependency/SBOM integrity. The unchanged reviewer regression accepts either
conservative rejection or preservation of the complete allowed set. It failed
on the original candidate. Author corrected this to a sorted unique full
allowed set, without claiming which wheel was selected. The unchanged reviewer
regression now passes. No remaining blocking finding for this scoped source
candidate.

## Executed evidence so far

- Original author suite: 37 race test/subtest passes, no failures/skips.
- Initial independent regressions: one pass and one failure (GBU01), preserved in
  `.run/functions/guestbuild-independent-regressions.jsonl`.
- Native and Linux amd64 vet passed for the package and CLI.
- Linux amd64/arm64 CLI cross-builds passed; binaries were never launched.
- The descriptor-budget reviewer fixture copied 90 trusted cache files under a
  lowered soft limit of 64 for its own test process, restored afterward. It
  passed; there is no descriptor-retention finding.

Tests use trusted ZIP/text/cache fixtures and a private FAKE executor. The native
suite also checks the one-line non-Linux `RunGuest` denial stub, which returns
unavailable without touching files/descriptors/processes. The actual Linux guest
entry, dependency managers, compilers, handlers, CLI binaries, adapters and VMs
were not run.

## Acceptance limits

This is a software/source review, not qualification of the signed operator keys,
guest image/tool/cache supply chain, Linux guest checks, KVM isolation, or an
actual language build. The new composite profile still requires native admission
and worker/current-guard integration. Guest output remains unsigned quarantine;
private artifact/provenance transfer, independent native verification/signing,
version promotion, scanner/license acceptance, full five-language lifecycle and
Development/Staging acceptance remain open.

## Frozen correction verification

Author explicitly froze the corrected source before final capture. Independently
executed `go test -race -count=1 -json ./internal/modules/functions/guestbuild`:
40 test/subtest passes (38 author and two reviewer), zero failures/skips; exit 0.
Evidence: `.run/functions/guestbuild-independent-final.jsonl`. Native and Linux
amd64 `go vet` for guestbuild and its CLI passed. Linux amd64 and arm64 CLI
cross-builds passed again to uniquely named `.run/functions/guest-builder-review-*`
files; neither executable was launched.

All 12 author source fingerprints matched `IMPLEMENTATION_EVIDENCE.json` and
remained unchanged after the final test run. Full capture:
`.run/functions/guestbuild-independent-final-hashes.json`. Corrected parser:
`dependencies.go` SHA256
`26e4fa953ddabc7bd153032c667b396bfc5eb80d109aaf87fc619fc31b4b8a0a`;
author tests SHA256
`4ec07237827058ac69e685527c8f5c3525460a52ad0f4eecd97d9dc064e97d82`;
unchanged reviewer fixture SHA256
`40ee54232da9199a6f62f406685495c2ad6f412be4e8980a826e2d5758b1be68`.

Review confirms fixed offline argv/environment and digest-pinned tools/templates/
cache, source rechecks after steps, separate target runtime versus build image
domains, emitted TypeScript entry, strict unsigned quarantine output and no
version/signing authority. Actual provisioning, tool behavior and every open
acceptance limit above remain unverified. This review does not close an IMP gate
or approve live execution.
