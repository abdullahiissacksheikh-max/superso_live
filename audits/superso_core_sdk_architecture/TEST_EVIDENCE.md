# Test evidence — AUDIT-01

All runs on 2026-12-08 on the owner's Mac, repository `~/Desktop/superso_live` at `main` `69b62a4` (working tree contains other people's uncommitted edits; none of them were changed). No Neon database, no Production database, no paid provider, no real payment. Dummy credentials only (`sk_test_HARNESS`, `jwt_HARNESS`, generated per-test keys in disposable PostgreSQL).

| # | What | Command / method | Environment | Result |
|---|---|---|---|---|
| E1 | Published artifact provenance (JS) | `npm view supersosdk@0.5.2 dist.integrity gitHead`; base64→hex of integrity vs `shasum -a 512` of the pinned tarball | public npm registry (read) | match; gitHead `d2ef19d`; latest = 0.5.2 |
| E2 | Published artifact provenance (Flutter) | pub.dev API `archive_sha256` vs `shasum -a 256` of the pinned archive | public pub.dev (read) | match `e51c86f4…582c59d`; latest = 0.5.2 |
| E3 | JS local source = published | `tsc -p tsconfig.json --outDir <scratch>`; `diff -rq` vs published `dist` excluding maps | local | 0 differences |
| E4 | Flutter local source = published | `diff -rq` published `lib` vs `superso_flutter_sdk/lib` | local | identical |
| E5 | JS URL trace | `node evidence/js_url_harness.mjs <published package>` (fetch + WebSocket intercepted) | Node 24.7.0, no network | 171 cases; 65 produced `/v1/v1` (all payment/Stripe with a `/v1` base); output [`evidence/js_url_trace.json`](evidence/js_url_trace.json) |
| E6 | Flutter URL trace | scratch Flutter package depending on the published archive by path; `flutter test` of [`evidence/flutter_url_harness_test.dart`](evidence/flutter_url_harness_test.dart) with injected `MockClient` | Flutter (Dart 3.10.4), no network | 114 cases; 0 `/v1/v1`; covers 13 of the 19 payment routes (10 WaafiPay + 3 Stripe), the other 6 Stripe routes are static from source; output [`evidence/flutter_url_trace.json`](evidence/flutter_url_trace.json) |
| E7 | Full Go suite | `bash .run/gate.sh` | disposable local PostgreSQL (port 55499) | 33 packages `ok`, exit 0 |
| E8 | Authorization matrix | [`evidence/audit01_matrix_test.go.txt`](evidence/audit01_matrix_test.go.txt) added to a **scratch copy** of `backend/` (rsync, not the repository), run with `-run 'TestAudit01AuthorizationMatrix|TestUserAdministrationRequiresExplicitServerScope'` | disposable local PostgreSQL (port 55488) | both PASS; 96 cells + 5 checks as expected; output [`evidence/authorization_matrix_output.txt`](evidence/authorization_matrix_output.txt) |
| E9 | JS SDK suite | `cd supersosdk && npm test` | Node 24.7.0 | 187/187 pass |
| E10 | Flutter SDK suite | `cd superso_flutter_sdk && flutter test` | Flutter stable | 237/237 pass |
| E11 | Backend route inventory | `python3 evidence/route_inventory.py` (from `backend/`) + documented hand expansion of loop routes | static | 681 registrations (273 `/v1`, 406 `/api/v1`, 2 public) after review-B correction of the media `admin` flag — [`evidence/routes.tsv`](evidence/routes.tsv) |
| E12 | Parity join | `AUDIT_DIR=… python3 evidence/parity_matrix.py` (repo root) | static, published-artifact manifests | 273 rows: 226 parity, 19 JS defect, 1 JS only, 4 navigation, 23 gap; rendered by `evidence/render_docs.py` |
| E13 | Production read-only | `curl` (unauthenticated) and `ssh deploy@… ` read-only commands | Production | see [PRODUCTION_VERIFICATION](PRODUCTION_VERIFICATION.md) |
| E14 | String origin searches | `rg` for "baseUrl` is required", "Payment gateway status unavailable", "not permitted" across backend, both SDKs (local + published), dashboard, docs, skills | static | first string: SDK configs only; second and third: 0 matches |
| E15 | Documentation checker | `python3 local/engineering-tools/check-docs.py` | local | see [INDEPENDENT_QA_REPORT](INDEPENDENT_QA_REPORT.md#documentation-checker) |

## Reproduction notes

- E5: extract the published tarball into an empty directory (`.run/sdk-skills/packages/js/0.5.2/extracted/package` already holds the pinned copy) and pass that directory as the argument.
- E6: the harness needs a `pubspec.yaml` with `superso_flutter_sdk: path: <extracted published archive>` and `flutter_test`, `http` dev dependencies.
- E8: copy `backend/` to a scratch directory, add the test file as `internal/modules/extauth/tests/audit01_matrix_test.go`, create a disposable cluster as in `.run/gate.sh`, set `MEDIA_TEST_DATABASE_URL` to a database on it, and run `go test -count=1 -v -run TestAudit01AuthorizationMatrix ./internal/modules/extauth/tests/`.

## Limits

Mock transports prove request construction, not server acceptance. Live provider delivery, real payments, real browsers/devices, Production authenticated routes and Miftax behaviour were not tested.
