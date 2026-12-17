# PROG-10 targeted security slice — independent review

Reviewer: independent AI `/root/independent_review`, 11 December 2026. Implementation author is a different database specialist. **PASS for the five-file targeted security slice and its three regression-test files. Whole PROG-10 remains open.** Duplicate-default disposition/migration, complete request-chain integration, old published-client and same-candidate Development/Staging evidence are not supplied by this review.

Parent conveyed owner Stage B authorization and explicitly scoped this review to existing disposable workspace PostgreSQL, source inspection and local tests. No product files edited, API/server startup, Neon/shared database connection, credential retrieval, provider call, Production operation, publication, commit or push. Reviewer owns this evidence document only. Existing fixture remains running under parent ownership.

## Reviewed behavior

- Index Enable/Disable forwards project identity through the service/interface into repository SQL. The update predicate requires both project UUID and index UUID, and zero affected rows yields existing INDEX_NOT_FOUND. A known foreign UUID cannot be used to mutate another project's catalog. Own-project transitions still succeed. Scoped search confirms both real index call sites use the new signature; unrelated auth-message status APIs remain unchanged.
- Rules deployment reads the same uuid.UUID admin_id local written by authenticated dashboard middleware. Missing/nil/string identities reject with 401 before service deployment; a valid UUID reaches deployedBy as a nonempty canonical string. This validates identity typing, not a complete sign-in/JWT route journey.
- EnsureDefault returns the project-default lookup error before any replacement Upsert/Deploy. Existing collection drafts/live rules and deployed project default remain untouched; legacy genuinely unconfigured initialization still works. The runtime create handler still ignores the returned initialization error and independently evaluates rules afterward; this patch's guarantee is that a failed lookup cannot install weaker auth-only rules, not that every existing caller immediately returns this error.
- Collection metadata deletion now uses exact/literal slash-prefix matching scoped by project. Valid underscores cannot wildcard-match sibling paths, longer sibling names do not match, and another project's identical paths remain intact. This preserves existing metadata-only delete semantics; it is not the later approved management tombstone/access-withdrawal feature.
- Changes remain narrow and preserve existing public SDK contracts. Backend security patch; JS SDK no change required, Flutter SDK no change required, both skill sources no change for this slice. New management contracts/versioning remain separate work.

No blocking correctness/security defect was found in this reviewed slice. Existing dashboard index-handler mapping of INDEX_NOT_FOUND to generic 500 is disclosed by the author and remains a compatibility/adapter issue; the mutation is denied. The future official management adapter must return its specified nonleaking not-found contract.

## Independent reproduction

Selected cached auto toolchain: go1.25.0 darwin/arm64. Tests use GOPROXY=off, GOFLAGS=-mod=readonly, GOTOOLCHAIN=auto, GOTMPDIR inside `.run/p10/tmp`, with DATABASE_URL unset. No dependency or toolchain installation.

Fixture: dedicated `prog10_security` database, Unix socket `/Users/abdullahi/Desktop/superso_live/.run/p10/socket`, port 55510, synthetic role postgres with local fixture trust. No password. Repository tests use connection-local TEMP tables and one connection; application/shared tables are not modified. Test guard rejects non-workspace/nonfixture database targets.

First run omitted the synthetic role and inherited OS username abdullahi; unit tests passed but the two repository tests failed to connect with `role does not exist`. Parent supplied the existing fixture role postgres. Rerun with that explicit role passed every case with zero skips. This was resolved fixture setup, not an application failure or hidden skip.

Actual targeted reproduction from backend/:

```sh
env -u DATABASE_URL GOTOOLCHAIN=auto GOPROXY=off GOFLAGS=-mod=readonly \
  GOTMPDIR=/Users/abdullahi/Desktop/superso_live/.run/p10/tmp \
  PROG10_TEST_DATABASE_URL='postgres:///prog10_security?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable' \
  go test -count=1 -run TestPROG10 -v \
  ./internal/modules/database/service \
  ./internal/modules/database/handler \
  ./internal/modules/database/repository
```

| Independent check | Actual outcome |
|---|---|
| Targeted PROG10 tests, explicit fixture role | PASS, five top-level tests and ten nested cases, zero skips |
| Known foreign index UUID enable and disable through actual service/repository/PG SQL | Both return INDEX_NOT_FOUND; status remains unchanged; own enable/disable succeed; unknown UUID also not found |
| Literal collection prefix through actual repository/PG SQL | Target/descendant metadata deleted; underscore sibling, longer-name sibling and foreign project's exact paths unchanged |
| Rules actor handler cases | Valid UUID preserved; missing/nil/string rejected before service call |
| Default lookup unit cases | Error preserved with zero saves/deploys; existing draft/live/project-deny and unconfigured legacy cases pass |
| `go test -count=1 ./internal/authz ./internal/modules/database/handler ./internal/modules/database/service` under the same offline/temp settings, DATABASE_URL unset | PASS all three packages |
| `go vet ./internal/modules/database/service ./internal/modules/database/handler ./internal/modules/database/repository` under those settings | PASS exit 0 |
| Root `git diff --check --` five reviewed source paths | PASS exit 0 |

Repository checks are actual isolated PostgreSQL behavior. Handler principal and default-error cases use scoped test doubles. Neither category proves complete authenticated HTTP routing, shared Development/Staging, physical index builds, migration or Production compatibility. Broad repository purge fixtures outside the workspace were not executed.

## Reviewed snapshot

Main baseline ceae0d3 plus preserved pre-existing dirty tree and concurrent disjoint management work. These SHA-256 values bind the exact reviewed files; later edits require impact assessment/re-review.

| File under backend/internal/modules/database/ | SHA-256 |
|---|---|
| service/index_service.go | b4624932e30a9c6620c917924d3dfc67602869e2a93fadd97427d0fea4c6ef9e |
| repository/index_repository.go | a99f1b1f3109b8d1ae1aa1df5a579c08c6a4854af8e4cca38c4103b7d8fb3746 |
| handler/rules_handler.go | e9995f6b4f8bc1632240656c577898304cb56a1ff5e7084ead123b9f4f857feb |
| service/rules_service.go | 25419106529401767deae37282de445f70df6c9466d84a1861fe17ff4ba9465b |
| repository/collection_repository.go | 05f4ca954570a1bbd3001b2ae14efcd61f98355985d26cb814dc19a1353866eb |
| service/prog10_defaults_test.go | 33fde5f06971e93b40e67fbcd8b85180b7247e8056ecff417f25f4e4ab918d72 |
| handler/prog10_rules_actor_test.go | 9841d4fe923e7eea4ac5c515ae3c6ccaf61e9fac2c28861a506ff9cca4e5e8d0 |
| repository/prog10_security_test.go | 1cede1bf850c7fd706f457f0e531e87f47d47f70698054aee9785b7f206646c2 |

## Remaining mandatory task evidence

Parent-owned duplicate-default inventory/disposition/migration and its negative/positive fixtures remain outstanding. Do not mark PROG-10 passed/done from this slice alone. Complete request-chain tests should exercise an owning developer on project A with known project-B index UUID through actual dashboard routes; existing not-found HTTP mapping must be documented or adapted consistently. Old 0.7.0 published clients and the exact new backend candidate must pass the applicable Development/Staging gates and independent integration/security acceptance before promotion. No deployment/publishing claim follows this review.

Read-only documentation checker after adding this review: 360 documents / 2,248 references / 130 tasks; exited 1 because nine relative links in the concurrently introduced stage-a-submission/owner-approval.md snapshot were unresolved. No checker error concerns this review. Parent notified; snapshot-link reconciliation is outside reviewer file ownership. This is not recorded as a documentation pass.
