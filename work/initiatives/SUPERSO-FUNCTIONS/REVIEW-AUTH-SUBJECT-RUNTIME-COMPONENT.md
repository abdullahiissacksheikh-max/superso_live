# Auth subject runtime component/source review

Independent reviewer: `qa_recovery`; 2026-12-12. Verdict: **scoped component/source review passed**. This is expressly **not whole Runtime, delivered authorization, original-claim or encrypted-result pipeline approval**. Reviewed the13 frozen files in `.run/functions/auth-subject-runtime-frozen-source.json`; all13 hashes matched before/after. No author source/test correction was needed.

## Core and public-boundary preservation

Read only these five authorized entries from the permitted2223 source ZIP: security/grants.go, accounting/broker_response.go, broker/runtime_configuration.go, broker/operations.go and broker/runtime.go under the exact Functions prefix. Each extracted baseline hash matches the2223 source-before manifest. No other archive entry or blocked source was read.

Direct text comparisons establish:

- Public ParseAction and ValidWireCall bodies are unchanged, retaining six actions; Runtime.Call's complete public predispatch gate is unchanged before delegating to its private shared executor.
- Public Authorize's post-parse body is exactly preserved in a private helper. The native loaded-authority core is unchanged apart from its fixed authorizer parameter. Empty-layer denial, cumulative calls and positive intersected byte caps remain intact.
- Canonical accounting reserve body is unchanged except its private fixed parser parameter. Public ReserveBrokerResponse still supplies canonical ParseAction; the new wrapper supplies only the literal Auth descriptor,512-byte maximum and a coarse native application-row check before the unchanged quota/physical reserve core. That check is not authentication.
- Operations adds explicit candidate branches for authorization, reserve and replay eligibility; non-Auth paths retain existing behavior and full currentCall callback fences.

M21 was not opened or extracted. Root's AUTH_CANDIDATE_M21_PRESERVATION.json records its current digest equal to the2223 source-before digest `9bae25247ea6371e66bc990b419797ff6f34dfda221aa69aa3bb19dfd22e1063`. This is preservation metadata attribution, not a fresh independent M21 source/test run. M21/action registration remains a future gate.

## Candidate security/currentness

The candidate entry is unexported and literal-only: auth.subject.metadata, auth/subjects/self, required empty-object input and application/caller subject. AuthMetadata's native read closure is private; generic Authority alone cannot construct authenticated runtime ownership. Fixed security/accounting engineering helpers are not capability issuers or arbitrary parsed-action APIs. No ordinary public dispatch or global seventh-action registration is introduced.

Runtime scope checks require original Job/Claims application actor, matching actual key/subject/project/environment and caller mode. Optional nil/typed-nil/foreign-DB readers deny. Current native key query checks active/project/environment, finite current expiry, deletion/active-project fence and actual native HasPermission(perms,'read') hierarchy. It selects no raw key/hash/credential. Nonempty or malformed IP/domain constraints deny because true original request network context is unavailable; worker headers cannot replace it. Write/delete may imply read under that native hierarchy, but do not replace the explicit caller action/grant intersection or original invocation authority.

Native current subject and key policy hashes compose the current-call NativePolicySHA fence. The same transaction brackets the native snapshot with current-key checks; fresh reads detach public ID and compare complete current scope/authority/effective bounds afterward. Known replay rechecks current original eligibility, validates the historical encrypted DTO's exact subject/two-field/Unicode/byte shape and deliberately does not compare it to today's alias. Snapshot metadata is not semantic operation identity. Unknown outcomes remain non-resendable; no second ledger, hold refresh or cached result rewrite is added.

Actual output cap is min(effective positive grant/policy bounds,512); the explicit DTO requires canonical bound-user UUID and nullable public_id, UTF-8<=64bytes, no Cc/Cf/Zl/Zp and actual encoded cap. No contacts, full AuthUser, role/provider data or credentials are returned. Identifiers remain linkable personal data.

## Independent component checks

Exact command only:

`go test -vet=off -race -count=1 -json ./internal/modules/functions/security ./internal/modules/functions/broker ./internal/modules/functions/accounting -run '^TestAuthSubjectCandidate'`

Result **82 test/subtest pass events**: security8, broker56, accounting18; zero fail/skip, all three package passes and process exit0. Evidence `.run/functions/auth-subject-runtime-component-independent.jsonl`. This is75 author events plus7 reviewer events; counts overlap prior component/native-reader scopes and are not a platform total. No vet was run or implied.

Reviewer added only broker/auth_subject_candidate_recovery_review_test.go, SHA256 `31a01374318adfb5084fba83baa44bdb881bafe9017a20f8c5d7e6bc5479d520`:

- Actual native reader snapshot callback drops key's implicit read permission in the same owned SQL transaction. The bracket detects it and returns no hash; caller rollback restores policy. Original Scope/lease is explicitly SIMULATED, not a real engine authentication proof.
- Each of the five configuration/project/environment/admitted/current layers independently narrows positive bytes and cumulative calls; a zero-byte layer denies rather than becoming unlimited.

## Limits and remaining gates

Fixtures use actual native SQL/readers and actual SQL quota/physical-row constraints with synthetic physical/original-scope metadata; adapter guard/replay closures are simulated. No actual original sealed claim, native capability issuance/lease bridge, encrypted result custody or full private pipeline was created or executed. Source presence of those calls does not prove delivered authorization. Those tests require a separate permitted scope decision; whole Runtime approval is withheld.

Canonical configuration/action registration, actual current original actor/invoke/key/read/net-policy composition, real fresh/replay/callback/uncertainty cipher pipeline, current schema/SDK compatibility and later same-candidate acceptance remain open. No broad suite, custody/source-bound/affected vet, W10/nativeassembly, blocked read/status-write, provider/guest/host/runtime/shared-stage/Production or publication action was performed. Existing verification restrictions remain unresolved; the historical2223/110 snapshot predates these component changes. Only the new reviewer fixture and this report were written.
