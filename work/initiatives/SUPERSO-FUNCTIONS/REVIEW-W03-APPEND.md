# W03 native append and private transport independent review

Reviewer: root. Implementation author: sdk specialist. Status: PASSED for the explicit local source scope. Whole W03 and all IMP/stage/runtime gates remain open.

Root reviewed workerlogs model/append/rate/hooks and SDK-authored private workerapi/logs_http handlers/tests. Root-authored shared server registration is excluded from this approval and assigned to database reviewer. No author self-approval.

WLG01 independently reproduced: redactor Scope.Job.BuildID aliased the original local pointer. A real second same-project build/reservation permitted a successful append to redirect index and storage charge under the original physical lease. Failing evidence `.run/functions/w03-independent-alias-regression.jsonl` and unchanged `workerlogs/review_test.go` are retained. SDK corrected all pointer/slice-bearing Scope and accounting.Object metadata and content boundaries with detached per-hook snapshots and mutation rejection. The unchanged root regression now passes.

Root independently executed `go test -race -count=1 ./internal/modules/functions/workerlogs ./internal/modules/functions/workerapi`; both complete packages passed, output `.run/functions/w03-root-independent-final.log`. Author separately captured66 final race test/subtest checks with zero failures/skips and vet; root's package result is not presented as a new independent66-event capture. Snapshot clone field audit and hook mutation cases were inspected. The upcoming fresh combined capture supplies whole-candidate evidence.

Verified local behavior includes actual PostgreSQL Engine.WithLogAuthority, live peer/lease/epoch/deadline/closure fencing, contiguous raw per-lease sequences, native pinned build-v2 reservation charging, current custody verification on replay, durable highwater/1MiB lifetime budget and16KiB/sec refill with64KiB burst, strict private six-field W03 decode and bounded one-second context. No public router registration. Missing redactor, publisher, budget or qualification fails closed; readiness logs remain unavailable without an admitted cap.

Tests simulate redaction/custody/worker qualification; separate TLS transport uses a simulated append implementation. Actual encrypted adapter integration, secret-aware streaming capture/redaction, final drain proof, qualified hosts and five-language execution/Development/Staging acceptance remain mandatory. No production enablement, runtime qualification or full W03 acceptance is approved.

Frozen reviewed source hashes:

- `backend/internal/modules/functions/workerlogs/append.go`: `93ab944c38f8613134c661977548a1120679cb602baea8774a8646245eab88f1`
- `backend/internal/modules/functions/workerlogs/model.go`: `fc69e1b112a5722d567693fa53b44cad7058d421dd324a58567aede0807331f3`
- `backend/internal/modules/functions/workerlogs/rate.go`: `cdf4c535453cb70199361a56acfa30d22f97cff5b2bda24dafea7bfb6998ed90`
- `backend/internal/modules/functions/workerlogs/hooks.go`: `691452308103b8f787234b42a981d0cb303446a7249da5501f2e7a2f4e89edc1`
- `backend/internal/modules/functions/workerlogs/review_test.go`: `1fadabacccdfc4f9d380e3c2facdeec4af282503fd46730913c509cae5e77a46`
- `backend/internal/modules/functions/workerapi/logs_http.go`: `9db3d77110c743247a31cb464e1a3fadc37dfa917d5d886725931c37346dcec8`
- `backend/internal/modules/functions/workerapi/logs_http_test.go`: `bcaf276994bf545ad3114555452ad5f6650235f40360dab84ed1270a5a7f56b7`
