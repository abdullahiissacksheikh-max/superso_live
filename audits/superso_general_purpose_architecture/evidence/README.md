# ARCH-01 evidence

| File | What |
|---|---|
| `arch01_policy_test.go.txt` | Go integration test run in a **scratch copy** of `backend/` at `69b62a4` against disposable PostgreSQL (same harness as `extauth/tests`). Reproduces the database-rules bypass (ARCH-F01) and the absence of ownership/role expressions |
| `database_policy_boundary_output.txt` | Its output. Lines `ARCH01DEBUG` come from a temporary `fmt.Printf` added to `rules_service.go` **in the scratch copy only**, showing `Evaluate` returned `false` while the HTTP response was 2xx |
| `../../superso_core_sdk_architecture/evidence/` | AUDIT-01 evidence reused: route table, URL harnesses (JS/Flutter), authorization matrix |
| `parity_matrix.json` | machine-readable dual-SDK parity matrix (see 13_DUAL_SDK_PARITY_MATRIX.md) |

Reproduce: copy `backend/` to a scratch directory, add the test as `internal/modules/extauth/tests/arch01_policy_test.go`, start a disposable cluster as in `.run/gate.sh`, set `MEDIA_TEST_DATABASE_URL`, run `go test -count=1 -v -run TestArch01DatabasePolicyBoundary ./internal/modules/extauth/tests/`. Never point it at Neon or Production.
