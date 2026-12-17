# Independent build-plane source review

Reviewer: sdk agent, independent of root-authored buildplane implementation. Updated: 2026-12-11T17:42:47.906128+00:00

Scope: backend/internal/modules/functions/buildplane/** service SQL, owner scope, source/build/version state, receipt verification and reviewer-only regressions. Root control/build_http.go integration is excluded. No author production files edited by reviewer. All external gateway/policy/artifact verifiers are explicitly simulated fixtures; tests create private disposable PostgreSQL with native admin/project/Functions migrations and synthetic metadata. No function source, dependency tools, real guest, provider or stage runtime executes.

## Findings

- **BP-01 corrected; independent regression passed:** quota() treats historical functions_quotas.environment as current ancestry and rejects valid current project work. Quotas are project-wide; historical labels must not reset or strand retained storage/reservation budgets. Reviewer test TestReviewHistoricalQuotaLabelPreservesProjectBudget reproduces ErrConflict rather than preserving17storage/19reserved and charging only new source bytes. Current function/project/source ancestry remains environment-bound.
- **BP-02 corrected; independent regression passed:** lock() checks current project active/archive and function state but omits durable internal_project_delete fence. A retained deletion fence must survive active project metadata (for example unarchive). Reviewer TestReviewDurableDeleteFenceSurvivesActiveProjectMetadata reproduced successful upload and gateway Put despite draining fence. Enforce fence before new mutations; CommitVersion requires corresponding defense under its existing trusted worker transaction. Do not substitute a mutable status flag for durable deletion authority.
- **BP-03 corrected; independent regression passed:** decodeManifest DisallowUnknownFields accepts case-insensitive Go field aliases. Canonical5fields plus extra Protocol alias currently pass. Reviewer TestReviewManifestRejectsCaseAlias reproduced nil error. Enforce exact5field map before typed decoding; required/missing/null diagnostics should follow the same canonical source contract.
- **BP-04 corrected at service boundary; transport common acceptance separate:** durable5builds/min/project rolling admissions now use one private internal_build_rate idempotency row under global→project locks, no function FK, preserving budget across environment labels and owner transfer. Owner30mutations/min is a separate budget; project/global pending ceilings and worker1running/project do not replace rate. Canonical09 Retry-After429 semantics also require transport integration. Keep complete build endpoint acceptance pending until implemented/reviewed.

Author corrections independently read and verified: quotas retag without resetting counters; mutations and CommitVersion reject durable delete fence; manifest requires exact5non-nullstring fields. Rate counter corrupt null/empty/future/unsorted/schema/status/function metadata fail closed; replay costs once and cancellation never refunds. Final independent race run26buildplane tests/subtests passed,0fail/skip; matching vet exit0. Log .run/functions/buildplane-http-independent-final.jsonl. Scoped source review PASSED with no remaining blocking defect found in this snapshot; complete HTTP/runtime/stage acceptance remains pending. HTTP quota429 Retry-After gap is recorded separately in REVIEW-BUILD-HTTP.md.

## Existing verified boundaries

Baseline independent go test -race -count=1 -json ./internal/modules/functions/buildplane:12test/subtest passes,0fail/skip. Log .run/functions/buildplane-independent.jsonl. Reviewer focused run:3failures above,0skips; .run/functions/buildplane-review-regressions.jsonl. The positive artifact test is synthetic transaction/receipt proof, not supply-chain, custody, encryption, host or language qualification.

Source reads verify native owner/project/function ancestry before ZIP expansion; one process-wide bounded expansion slot; content digest/size verification; exact receipt purpose/signature/canonical payload and runtime/image/adapter/profile/admission binding; source storage and build100MiB reservation accounting in SQL; global admission serialization before project locks; explicit retry acknowledgment; cancellation retains live physical reservations; version callback depends on trusted fenced transaction and verified signed manifests/physical lease/source/files evidence and never activates deployment pointers. Actual Gateway/Policies/ArtifactVerifier implementations, runtime qualification, orphan reconciliation, encrypted durability/backup/restore, dependency integrity/scanning, all five real language lifecycles, Development/Staging and HTTP common contracts remain outside this local source proof.

## Initial snapshot SHA-256 before corrections

- backend/internal/modules/functions/buildplane/README.md: 203b9d4745b1146642abf654fc0fca5f2666bd596af8774d84211ec5b29dfdf3
- backend/internal/modules/functions/buildplane/buildplane_test.go: 1fdc6b92b83f0d599f053bd7a55a455954f4811bbe600207995499e829502733
- backend/internal/modules/functions/buildplane/builds.go: f82ac7818d9114980874ee65ef285b4fc3656b0a88b23e6e149456da17b6e206
- backend/internal/modules/functions/buildplane/contracts.go: 1475bec87c62d6f45b8064f630f663c91728ef328bb7c781bb65738f0e409fe2
- backend/internal/modules/functions/buildplane/receipts.go: a247325d40550e926de12d34296d4926c505747642aa5a8020e1665f4c32b58b
- backend/internal/modules/functions/buildplane/review_test.go: ddf64b8bb9cc3720aa7ac8df1de086e3a32a20f9be1652465b7b682e1a766768
- backend/internal/modules/functions/buildplane/sources.go: 8132d7dbd262de2f1b5caa986623f656ef7dc1cd2c5771d5ddbcdc3e4706e23c
- backend/internal/modules/functions/buildplane/store.go: d1d3a072765e7add4f5b40aa8f475cd469a4cbe59f29c8f1f3ed853662e8d912
- backend/internal/modules/functions/buildplane/versions.go: dc401fde82554c1653b3894d13f1920e54f23eac5ccbab65106132c66710ce08

## Final independently checked correction snapshot

Updated: 2026-12-11T17:48:52.588568+00:00

- backend/internal/modules/functions/buildplane/README.md: 80995d42cd656e83dbfc48679d962a6653215d67de0bd6b1e6bfb4b177a5def3
- backend/internal/modules/functions/buildplane/buildplane_test.go: 0e024c2e151911d8dea7fc6fa7a34976ec7d4ab108602d54640925784312464a
- backend/internal/modules/functions/buildplane/builds.go: 036df37661982ef8b13bad4b4f26d00baf607279c0f1fd70f5098ee45e2f3740
- backend/internal/modules/functions/buildplane/contracts.go: 1475bec87c62d6f45b8064f630f663c91728ef328bb7c781bb65738f0e409fe2
- backend/internal/modules/functions/buildplane/rate.go: 03faf28bd57c798b44f60d10eaa01853f99f36c5fe06b84e89d5e4b09d161a89
- backend/internal/modules/functions/buildplane/receipts.go: a247325d40550e926de12d34296d4926c505747642aa5a8020e1665f4c32b58b
- backend/internal/modules/functions/buildplane/review_test.go: ddf64b8bb9cc3720aa7ac8df1de086e3a32a20f9be1652465b7b682e1a766768
- backend/internal/modules/functions/buildplane/sources.go: a0057ee29b4ca69be6edd60cf57121782f818a060b7afd2725162f287a5d32eb
- backend/internal/modules/functions/buildplane/store.go: d64c5a0197a17c44364574e53356cfe9baaae8987090ea7923693d1ed5c2288b
- backend/internal/modules/functions/buildplane/versions.go: ec51d7f0339d26afa9f4be7002611ba3e3d4be85c77b37f6001aee7a45f23fca
