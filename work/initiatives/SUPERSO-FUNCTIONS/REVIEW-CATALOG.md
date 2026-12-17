# Independent catalog and owner HTTP review

Status: **PASSED — scoped local catalog/control-plane candidate**, not a complete IMP02/IMP08/platform approval. Reviewer: `sdk` specialist acting independently of the root author of catalog, cursor and owner-control implementation. Reviewer wrote only `catalog/catalog_test.go` and this record; no implementation source changed by reviewer. Updated UTC: 2026-12-11T16:59:19.307160+00:00.

Branch `feature/superso-functions`; base `ceae0d359e3d7c0721fc16dd54b6307204ed96dd`; uncommitted candidate identified by SHA-256 below. No other worktree, shared database, credential store, production configuration, provider or deployed API was accessed by this review.

## Scope and findings

Reviewed explicit SQL owner projections and native authenticated list/get assembly for Sources (M10/M11), Builds (M14/M15), Versions (M19/M20), Deployments (M25/M26) and Executions (M33/M34). Canonical `openapi.functions.proposed.json`, chapter09 semantics and actual native auth/migration conventions establish expected behavior.

1. **Signed cursor integrity — resolved.** Initial source used unsigned base64 JSON, contradicting chapter09 signed-cursor semantics. Root added a shared purpose-separated HKDF/HMAC signer and trusted API assembly wiring. Independent persisted tests reject forged unsigned documents and altered MACs; missing signing dependency fails closed instead of emitting an unsigned next cursor. Per-page current owner/project/function/environment checks remain required and pass.
2. **Pagination boundary — resolved for documented logical timestamp scope.** Initial cursor omitted a first-page boundary; ascending walks could admit later-created records. Root now binds the database clock timestamp in the signed cursor and applies it to all pages. An inserted later-timestamp chain is excluded by the independent pagination test. This is a logical creation-time boundary, **not** a retained PostgreSQL MVCC snapshot: later commits with backdated creation timestamps or mutable status changes are not proven frozen.
3. **Unsupported list filters — resolved.** A real disposable native HTTP test observed `?unknown_filter=1` returning200 on all five list endpoints. Root added an allowlist and duplicate/empty limit checks. Final tests require400 for unknown filters, duplicate/empty/out-of-range/noninteger limits, unknown sort/environment, malformed cursors and NUL search.
4. **Response caching and named parameters — resolved.** Initial static review found no required no-store protection; the author corrected shared owner route assembly. Final native HTTP requests verify `Cache-Control:no-store` for successful owner responses,401 unauthenticated and404 wrong-owner denials. Registered paths use canonical `sourceId/buildId/versionId/deploymentId/executionId`, rather than generic `resourceId` placeholders.

Initial reviewer-fixture HTTP503 errors came from failing to pass the newly required signer through fixture control/management stores; the fixture was corrected. Those are not attributed to product behavior. No test was skipped or changed into a success to conceal a product failure.

## Independently reproduced evidence

Environment: Go1.25.0 on darwin/arm64; `testutil.New` creates private self-owned PostgreSQL clusters through Unix sockets only, strips inherited PG connection configuration, runs native admin/project/Functions migrations, and cleans up only its own cluster. Trusted synthetic metadata chains satisfy actual ancestor foreign keys. Source manifests contain the canonical five fields. No source archive, dependency script, guest, language adapter or function code executes.

Final command, from `backend/`:

```sh
go test -race -count=1 -json ./internal/modules/functions/catalog ./internal/modules/functions/cursor ./internal/modules/functions/control ./internal/modules/functions/management
```

**PASS:56 test/subtest results, zero failures and zero skips:** catalog26, cursor1, control15, management14. Package-level summary records are excluded from those counts. Log: `.run/functions/catalog-review-integrated.jsonl`.

```sh
go vet ./internal/modules/functions/catalog ./internal/modules/functions/cursor ./internal/modules/functions/control ./internal/modules/functions/management
```

**PASS.** Earlier focused final catalog+cursor race run also passed27 test/subtest results. Log: `.run/functions/catalog-review-tests.jsonl`.

The independent test suite checks:

- Required keys, exact allowed properties, recursive source manifest, type/enum/pattern/UUID/RFC3339/integer-minimum projection assertions using the actual canonical schemas. The local verifier supports these constructs only; it is not represented as a complete general JSON-schema validator.
- Public runtime keys in Version rather than registry UUIDs; source digest/size from the correct private object; no actor, storage key, signing key, private object pointers, internal provenance, retry/rollback or diagnostic columns in owner projections.
- Optional database NULL fields omitted where schemas disallow null; explicit false booleans, zero activation generation, non-NULL optional error/cancel/incomplete-log values retained.
- Ascending/descending created-time plus UUID tie-breaking, first/next/terminal pages, real SQL status filtering, literal parameterized ID search, non-NULL empty arrays and signed cursor scope binding across function/project/owner/kind/filter/sort/environment.
- Valid wrong-ancestor fixture resources, wrong owner, project, sibling function, production environment, nonexistent ID and out-of-band project relabel denial. These are valid independent parents, rather than tests that merely fail on random nonexistent foreign keys.
- Existing native dashboard JWT/current-account lookup and owner SQL enforcement, envelope data projections, query rejection, no-store headers and canonical route parameter names.

## Acceptance limits

This approves the reviewed local metadata catalog/source snapshot and focused integration regressions only. No shared Development or Staging API was started; startup migrations, remote resources and real secrets remain outside this review. No complete79-operation endpoint implementation, all31entities/290constraints qualification, source/build/version/deploy/invoke lifecycle, private artifact delivery, sandbox, five-language runtime, broker, rates/capacity, browser workflow, backup/restore, release or production acceptance is inferred. A database row whose fixture runtime status is `qualified` is trusted test metadata, not evidence that an actual host/runtime is qualified.

Snapshot semantics are explicitly logical timestamp boundaries, not full cross-request transaction snapshots. Owner read120/min/project enforcement and end-to-end ingress/proxy/cache behavior were not qualified here. Canonical service regression/Development/Staging gates remain mandatory. Further source changes invalidate this exact scoped approval until their affected checks are rerun.

## Reviewed candidate hashes

| File | SHA-256 |
|---|---|
| `backend/internal/modules/functions/catalog/catalog.go` | `89e47f1f82fe4e60ef47fe8213bb0840a24e0b755692f7a1723d15efeb618ac2` |
| `backend/internal/modules/functions/catalog/catalog_test.go` | `efb726858ad20685b8b9a626764750a3e93e9a9851f997852680996d941a0516` |
| `backend/internal/modules/functions/cursor/cursor.go` | `b6dc9e8c8ce274aabfd5f3d0920aa347e0dac9f9732c9cc7e9738f1bcbe05aa0` |
| `backend/internal/modules/functions/cursor/cursor_test.go` | `fac88eed90033ae9a6bc0c2d6ce9002eb9bbbab39c00451d407420d705dc5594` |
| `backend/internal/modules/functions/control/catalog_http.go` | `6c56a3fba1720bda9e38fee9aa350de05ca4ae7c416db33050457cb698abd18f` |
| `backend/internal/modules/functions/control/http.go` | `a53242fb113151aabb7d0fd4840b45bf8ee7b1e761ecc3d61c68c12f60c21c90` |
| `backend/internal/modules/functions/control/management_http.go` | `00deb743a1bad4ce23b7d1429555b7ab179cf75e4b04006968afd943ad6a67bf` |
| `backend/internal/modules/functions/control/store.go` | `4c3650239f6889d731bd5b9aef489b858b9e6da5d8d95c4f68b2618b288256df` |
| `backend/internal/modules/functions/management/store.go` | `34c7bb8a919afdeaeb95caa12c93a4cd5218f6a1a4a29c8a2849b6897ca17cb6` |
| `backend/internal/modules/functions/management/lists.go` | `5ddc5e6e920df81e573fd64a0edc4dd8b353ecee869e2504775d6238f8ad06ba` |
| `backend/cmd/api/main.go` | `3e270faf5c89ab6ca65722f356e9e76fac3699cf8c151c5cb38aa16d616b6083` |
