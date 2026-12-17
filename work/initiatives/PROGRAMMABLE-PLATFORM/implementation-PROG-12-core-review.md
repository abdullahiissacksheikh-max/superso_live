# PROG-12 Core adapter — independent review

Reviewer: `/root/sdk_dx` (AI), 11 December 2026. The reviewer did **not** author the Core adapter/coordinator under review; the reviewer authored management SDK work and does not independently approve that SDK work here. Product and tracked test files were not edited. Independent probe source/overlay and hashes are confined to ignored `.run/programmable-core-review/`; this report is the only review-owned durable document.

**Verdict: corrected implementation slice passes independent source and disposable-PG verification; canonical contract documentation correction pending confirmation.** This is not a pass for the entire management platform, staging, production wiring, actual published SDK integration or release. Initial findings and failing probes below are preserved rather than rewritten as historical success.

## Scope and candidate

Reviewed [adapter](../../../backend/internal/managementcore/adapter.go), [declarative compiler](../../../backend/internal/managementcore/configuration.go), [resource reads/validation](../../../backend/internal/managementcore/read.go), [impact preview](../../../backend/internal/managementcore/impact.go), author PG tests and the relevant coordinator normalization/plan, HTTP export/context, worker/no-op and resource-handler paths. Existing authoritative rule/policy transaction services and draft/live behavior were traced as dependencies. Prior independent management identity/commit-fence review is separate; this review does not recertify every auth/worker path.

The lead froze the corrected slice before final execution. Nine source hashes are recorded in `.run/programmable-core-review/frozen-source-manifest.json`; aggregate SHA-256 over canonical sorted-key JSON is `be5cba2c8b8b5646350ac3cd7a43d945bf8a752bfdd192b38817e14d861f10de`. All nine hashes remained unchanged during final execution. This frozen manifest describes corrected source, **not** the earlier source on which failures were first reproduced.

| File | Frozen SHA-256 |
|---|---|
| managementcore/adapter.go | a235bb17885a384edb208de4c110f0b4344d2a2ceb5fd6b832997fca65b260bf |
| managementcore/adapter_test.go | a313bb988ea05c2dfb7ef11b1ab16164338a8838047b761bbe207df22029efb3 |
| managementcore/configuration.go | 6e0d7104eb05f45d09645419ee64a3aa5a14c14db383cf55dc17c372846c8e32 |
| managementcore/impact.go | 4db4416681207604c41226e153d8dabf5804b7edabfdb1d9d5ecf30c597cb208 |
| managementcore/read.go | 74e2ce1555485351f77d1459a612c26f73f460f89e0a73e796679416054f80c1 |
| management/store.go | 1a540093646d079691c3524dd0baf1e6983e3655d300e981cf1df2abd7ad038d |
| management/http.go | ea1458a66563c1eecba2479cef63bb5983537ee577c36d48454588afe44f6d1d |
| management/worker.go | d16318c323e59c5af5ee78a182bc8c99a2ce5397acec306574a8f74a0573ef96 |
| management/resources_http.go | 5f5547deb75725f4f4ea76547fbb2308b0984a3ec24abd47825103c06b41b4a7 |

Paths in the table are relative to `backend/internal/`.

## Findings, corrections and evidence

| ID | Initial finding / consequence | Corrected state and independent disposition |
|---|---|---|
| CORE-IR-01 — high | New rule create internally deployed deny-live before saving the desired draft, but normalization required only rules.write. This changes effective inherited live access and was not accurately represented by draft-only authority. | Source now derives rules.write **and rules.deploy** for create. Tombstoned scope recovery uses the same explicit POST deny initialization and preserves monotonic history; draft PUT rejects tombstones. Lead added a write-only denial test; independent deleted-rule-recovery probe passes. Canonical API contract must explicitly record this unreleased permission correction; no existing runtime SDK authorization changed. |
| CORE-IR-02 — medium | Empty enforcement services and unknown service with empty mode could skip comparison and become accepted zero-command plans. Validation was inconsistent with the resource endpoint. | Compiler validates every declared service/mode before no-op comparison. Independent probes for empty services, unknown/empty service and invalid ai mode now reject; all three cases pass. Valid unchanged configuration still produces a true no-op. |
| CORE-IR-03 — high | Deleting a deny override to expose a public default, or resetting explicit policy false to default auth, reported weakening:false. Owner plan preview could hide actual access broadening. | Preview now records effective before/after expressions, access_broadening and conservative may_broaden_access, while distinguishing enforcement_weakening. Two actual-PG independent probes pass. Security.weaken remains the enforcement-specific scope; policy/rule changes retain their own scopes and owner approval. This is conservative possible-broadening classification, not a proof of arbitrary role-expression implication. |
| CORE-IR-04 — medium | Rule reads omitted required digest. Successful resource validation returned empty digest/project_revision and normalized:nil, violating the typed contract. | Rule digest and validation normalized/digest/snapshot revision are now populated. Independent actual-PG metadata probe passes; revision 0 is explicitly represented as string "0". |
| CORE-IR-05 — medium | Approved optional configuration input to rules/policies validation was rejected as an unknown field. | Core accepts the option and validates a merged proposal through its authoritative compiler/transaction services. Independent actual Fiber route probe passes for rules validation with configuration. The route uses an intentionally synthetic auth adapter solely to exercise DTO/context wiring; it is not management authentication certification. More complex role-graph/dependency permutations remain full acceptance work. |

Initial independent probes executed before the fixes failed with concrete outcomes: invalid enforcement accepted as zero commands; rule-delete and policy-reset impacts had weakening:false; read lacked digest; validation had Valid:true with empty metadata; optional configuration returned VALIDATION_FAILED. The lead corrected source during the review. The unchanged test intentions were then rerun against the frozen corrected candidate. The optional-configuration probe was improved from a direct adapter call to the actual Fiber route so authenticated actor context is supplied by the real coordinator wrapper; a direct call without that context is not representative of the route.

### Required documentation correction

At the last pre-report check, [API contract](api-contract.md), resource row `POST /database/rules`, still listed only rules.write. Correct it to rules.write + rules.deploy and explain deny-live initialization/recovery before declaring the documentation condition closed. This is an unreleased management contract correction; it neither grants ordinary application clients management access nor changes an existing published runtime method. Future management skills/credential examples must request the actual scope set. The lead accepted the correction; reviewer does not edit lead-owned canonical contracts.

## Independent executed checks

Existing two author PG tests first independently passed (race, 1.848s). They establish atomic existing-Core rule/policy calls, owner/anonymous denial behavior, draft isolation, declarative explicit deployment, no-op convergence and stale baseline detection, but did not cover the initial findings.

Final corrected-candidate run used the four current author tests plus six independent overlay tests, including three invalid-enforcement subcases. **All passed; package race result 2.431s, no skips, no race reported.** The tests create isolated random schemas within the explicitly designated disposable database and clean up those schemas; no shared Development/Staging database is involved.

From `backend/`:

```sh
env -u DATABASE_URL GOPROXY=off GOTOOLCHAIN=auto GOFLAGS=-mod=readonly \
  GOTMPDIR=/Users/abdullahi/Desktop/superso_live/.run/p10/tmp \
  MGMT_CORE_TEST_DSN='postgres:///prog12_core?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable' \
  go test -overlay /Users/abdullahi/Desktop/superso_live/.run/programmable-core-review/overlay.json \
  ./internal/managementcore -run 'TestReview|TestPG' -count=1 -race -v
```

Independent tests: TestReviewRejectInvalidEnforcementNoop, TestReviewRuleDeletePreviewFlagsInheritedWeakening, TestReviewPolicyResetPreviewFlagsDefaultBroadening, TestReviewRuleReadAndValidationMetadata, TestReviewOptionalConfigurationValidation and TestReviewDeletedRuleDraftCannotChangeInheritanceWithoutDeployScope. Overlay source is `.run/programmable-core-review/review_probe_test.go`. It is compiled through Go's virtual source overlay; no tracked/product test file was added or replaced. The fixture's database guard and explicit DSN were inspected before execution. Cached Go 1.25 was reused; no installation, provider call, secret retrieval or API startup occurred.

## Positive source assessment

- Reuses existing Core rule/policy evaluators and transaction services rather than a duplicate authorization engine. Preview runs in a savepoint and rolls back; application uses the coordinator's project transaction/audit and CAS machinery.
- Exact project IDs/scopes, collection UUID-to-path lookup and policy allowlist prevent cross-project body substitution in the reviewed resource paths. Unknown configuration fields and unsupported collection/index inputs reject explicitly.
- Rule deployment is explicit, revision-bound and owner-approved. New draft updates preserve live snapshots; default deletion rejects; rollback creates/deploys a new revision through existing services.
- Export now returns configuration plus baseline digest/revision; discovery remains a Snapshot. Read-only observed metadata captures rule/live heads and effective policy/mode versions so baseline comparisons detect unhooked changes during planning. Client-supplied observed bytes are not used as authority.
- Serializable reads and project locking support coherent snapshots. Declarative plans capture current revisions and dependencies; no-op worker completion preserves project revision instead of invalidating unchanged state. Missing remote resources are not inferred as deletions from local omission.
- New collection references/physical indexes are explicitly unsupported in this slice, not falsely marked provisioned. Capability metadata distinguishes that boundary.

## Explicit remaining scope and release gates

This review does not mark PROG-12, PROG-13, PROG-15 or the mission done. Resource list/history/pagination, collection provisioning/tombstones, all physical index/TTL lifecycle, complete role graph/dependency permutations, full main/dashboard wiring and current-owner/credential integration remain open. Snapshot/plan/worker correctness assumes the mandatory shared hooks are installed on every legacy dashboard mutation path; this review is not evidence those routes are wired or that dashboard drift is fully fenced in a running environment.

No actual JS/Dart SDK HTTP call against a running Core was independently executed here. The Fiber validation probe qualifies one real route/DTO path with synthetic identity, not a full management authorization or end-to-end application journey. SDK tests authored by this reviewer require a different independent reviewer. Same-candidate Development/Staging, raw HTTP credential/tenant denial suites, actual browser/mobile bundle checks, fresh-agent applications, release approval, backup/restore, backend deployment, coordinated package/skill publication and post-release verification remain separate mandatory gates. Direct-only WaafiPay recovery remains provider-dependent.

## Canonical contract condition closed — 11 December 2026

Reviewer subsequently read the corrected `POST /database/rules` canonical row: it now explicitly requires `rules.write + rules.deploy`. The lead preserved original submitted bytes in the Stage A archive. The prior documentation condition is closed; verdict for the frozen corrected Core implementation slice is **PASS** within the limits above. No full task/platform/release approval is implied.
