# M04 disposable fixture preflight

Read only the known `New`/`Command` code in `functions/migrations/testutil/cluster.go` (SHA `4ae2faeba6c9da08e0c011e14accafcd95ff12acbe97205c813e53bae31312cf`). No Go, PostgreSQL, test or API was started. Public executable paths were resolved as metadata only.

The helper creates its own initialized cluster and private Unix socket, disables TCP listening, clears PG selectors, and constructs an explicit synthetic local DSN. There is no ambient DSN/credential fallback in this helper. `Command` strips PG variables, pins child locale C, disables default passfile lookup, and disables psql startup files. LIFO cleanup closes the DB, stops that cluster, then removes its directory. Generic database/Runner internals were not inspected.

Important: `os.MkdirTemp("/tmp", "sfn-pg-")` is hardcoded. A fresh owned `.run` control/TMP can contain Go work/logs but **does not move the cluster**. A later release must acknowledge that extra newly owned private directory. Timeout/panic may bypass test cleanup; an outer harness must identify and stop only that newly owned cluster, preserve logs and avoid assuming daemonized postmaster shares Go’s process group. No unrelated PostgreSQL cleanup is authorized.

Observed binaries: Go `/usr/local/go/bin/go`; all five required PostgreSQL tools resolve to `/opt/homebrew/Cellar/postgresql@16/16.13/bin`. Pin that PATH, clear database/provider/auth/proxy variables, retain actual HOME, set locale C, and use fresh owned TMP/GOCACHE. Disable GOENV/toolchain downloads/proxies/VCS and name an already-approved offline module cache in the actual release. No cache search or dependency command was run here. Missing tools cause a fixture skip, which must not be counted as pass.

Only proposed test argv, not executed:

```text
/usr/local/go/bin/go test -vet=off -race -count=1 -p=1 -parallel=1 -timeout=120s -json -run ^TestReviewDisableCancelsOnlyLiveTargetAndFencesOnce$ ./internal/modules/functions/control
```

Working directory: the Functions `backend`. Require exactly one selected test pass, no skip/fail, package pass, stable source identities and owned-cluster teardown. Freeze concurrent control adapter authoring first; root must separately release the finite execution and bounded ownership-aware harness. No broad suite, held check, shared DB/API startup or qualification claim follows from this preflight.
