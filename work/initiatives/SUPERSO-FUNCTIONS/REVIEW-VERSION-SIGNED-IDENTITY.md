# Version signed identity persistence review

Independent reviewer: root. Scope: the five frozen files in buildplane/VERSION_SIGNED_IDENTITY_EVIDENCE.json, separate from the blocked nativeassembly review. Verdict: **scoped functional persistence review passed**.

Real disposable PostgreSQL and actual Ed25519 tests independently passed15 race test/subtest events, zero failures/skips. Reviewer added one actual caller-rollback test: version, new artifact object and version audit all roll back together even after CommitVersion succeeds. Both packages passed vet. Frozen five hashes matched before/after; raw events retained under `.run/functions/version-identity-review/{functional,rollback}.jsonl`.

Reviewed the exact already-verified bytes/key/signature INSERT, JSONB projection guard, explicit legacy NULL unknown identity, no UPDATE adoption, immutable retained proof/known manifest/object, and replay comparison against retained proof and current object. Existing public Version shape and31/290 canonical baseline are unchanged. Direct SQL shape checks do not verify cryptography; native CommitVersion does. Legacy unknown rows are not guessed/backfilled. No signer key or tenant source is persisted here.

Root registration of010, fixture compatibility, private signed proof delivery, native assignment consumer, actual worker/providers, shared Development/Staging and runtime acceptance remain separate gates. The historical1988/110 snapshot predates these changes. No production/shared migration or runtime execution occurred. Nativeassembly verification remains separately BLOCKED/UNRESOLVED and was not retried, rephrased, reassigned or reconstructed.
