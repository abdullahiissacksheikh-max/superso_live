# PG04 independent static review

Verdict: PASSED within the exact version-guard source delta. No blocking static finding. All twenty manifest-declared current, documentation and preserved-before records match their byte counts and SHA-256 values. The six prior Go inputs other than the intentionally changed cluster integration are byte-identical to the PG02/03 freeze.

Strict mode validates exactly six selected names and absolute canonical paths in the explicitly selected PostgreSQL directory before requesting any version callback. Every selected tool, including postgres, must identify its own expected name and exact 16.13 release. Missing, extra or mismatched selections deny without any version callback. The parser requires exactly one trailing LF, printable ASCII, a bounded total result and either the exact bare version or one bounded nonempty, unnested distribution suffix. Patch drift, version-token continuations, wrong tool names, extra diagnostics/lines and malformed encoding deny. It is version-string validation, not executable provenance or protection against replacement of installed binaries.

The cluster integration invokes strict preflight after prerequisite and private-ledger validation and before cluster-directory allocation, initdb, startup or ledger lifecycle. Each version command uses the already bounded two-second command helper, output limits, stderr denial and static failure text. The first error stops later tools. Legacy non-strict prerequisite selection remains the original five tools with no new version commands or postgres prerequisite. No downloads, configuration fallback or process-observation changes were introduced.

Five additive test methods are authored with synthetic maps and in-memory callbacks only. They cover accepted bare/distribution versions, drift/malformed outputs, all-six ordering, selection failure before callback and first-failure stopping/sanitization. They were inspected, not executed; the prior twenty-five test methods remain source-identical. No tool version command, compiler/linker/CGo/header, PostgreSQL, process provider, test or held verification was invoked by this review.

All module, compiler, actual-tool, platform-provider and owned PostgreSQL lifecycle gates remain open. This source verdict does not authorize or prove any execution.

Frozen inputs:

- `backend/internal/modules/functions/migrations/testutil/cluster.go`: `7b6bd15bfd1b006c3c14fb58f87217be2964b5b40e7ee55b652e06a015a93629`
- `backend/internal/modules/functions/migrations/testutil/tool_versions.go`: `b69be8e2fbff28e75e6cc9ee1db1eab6983e585ac724ce644882208736cfd744`
- `backend/internal/modules/functions/migrations/testutil/tool_versions_test.go`: `966fab95e8913245571dbd449c1bc316cb395374e7eed73de7cb45d72d465293`

Freeze `.run/functions/pg04-author-md57461x/frozen-source.json`: `fef027ea69367690cb7fb1f7eec910c04648a1c1154dc771521a502d8c3c120b`.
