# Testing architecture and inventory

Status: current inventory and proposed future suites. Owner: project owner. Original evidence: 2026-12-04; documentation reconciled 2026-12-06 (static only).

Owner: project owner. Original evidence: 2026-12-04; documentation reconciled 2026-12-06 (static only). No application tests were executed by ENG-GOV-NEXT; prior compile/vet results belong to historical missions.

## Existing commands
| Command | Needs | Caution |
|---|---|---|
| `cd backend && go test ./... -count=1` | Go 1.25 | DB tests skip without `*_TEST_DATABASE_URL`; point them only at disposable databases |
| `cd backend && go build ./...`, `go vet ./...` | Go 1.25 | — |
| `cd frontend && npm run build` | locked deps | writes `dist/` |
| `cd frontend && node --test tests/api-client/api.test.mjs tests/database/query-export.test.mjs`; `node tests/accessibility/run_ui_tests.mjs` (other suites have own runners) | test tooling | read the runner first |
| `cd supersosdk && npm run typecheck && npm test` | Node | writes `.test-build/` |
| `cd superso_flutter_sdk && flutter analyze && flutter test` | Flutter | baseline info lints make analyze exit 1 |
| `superso_flutter_sdk/verify.sh`, `flutter_media_verify.command` | Flutter | `verify.sh` **reformats sources** |
| `acceptance/*/run*.sh` | disposable Go, Chrome, PostgreSQL | read arguments and safety checks first |
| `deploy/production/rehearse-restore.sh` | local PostgreSQL tools | synthetic database only |

## Evidence chronology (no application tests run by ENG-GOV-NEXT)

- 2026-12-04 original governance compile failure was repaired in later AUTH work; it is historical, not a current build assertion.
- Historical local readiness: 30/30 authentication checks in separate Development/Staging runtimes; later dashboard116/116, JS180, Flutter230, Go288 pass/0 fail/1 skip. Evidence remains in the root audit and ENG records.
- 2026-12-06 AUTH continuation records full disposable Go gate passing, subsequent targeted reset checks and vet passing, JS187, Flutter237, auth UI11 and frontend build passing. Source: [AUTH test report](../../AUTH_VNEXT_TEST_REPORT.md), [canonical status](../../AUTH_VNEXT_STATUS.md). These checks were not rerun for this documentation mission and do not prove current deployment or live providers.
- Redesign [QA evidence](../../design-research/QA-EVIDENCE.md) and Media [acceptance audit](../../acceptance/media/FINAL_ACCEPTANCE_AUDIT.md) are historical feature records.

## Coverage gaps
No Go tests: ai, payment, stripe, project. Thin: database, realtime, storage, notification. No load test, no CI.

## Mandatory suites (future)
| Suite | Environment | Prerequisite | Expected | Evidence | Owner | On failure |
|---|---|---|---|---|---|---|
| Unit, static | dev | clean checkout | all pass | command, commit, output summary | implementer | fix before review |
| Integration | dev/staging | disposable DB | pass, skips listed | log summary | implementer | return to in-progress |
| API contract | staging | route/DTO list | no unapproved change | diff | architect | block |
| SDK (JS, Flutter) and old-version compatibility | staging | candidate API | pass | counts, versions | SDK owner | block |
| E2E | staging | synthetic data | journeys pass | report | QA | block |
| Regression | staging | prior baseline | no new failures | comparison | QA | block |
| Security, tenant isolation | staging | two projects | all denials | matrix | security | block; incident if live |
| Load | staging | approved targets | within targets (none set yet) | numbers | operator | owner decision |
| Migration, recovery | staging | representative synthetic data, backup | upgrade and restore verified | ledger, counts | operator | block |
| Smoke | each deploy | test accounts | health, ready, key flows | checklist | operator | rollback criteria |

Tests reduce risk; they do not prove the absence of defects. Evidence format: command, environment, commit, date, result, skipped items, operator.

## Backend toolchain and full regression

Run Go through `local/go.sh` (or the backend `make` targets). It ignores `CGO_*`
flags that other projects export globally; stale ones break linking here even
though Superso links no system libraries.

`local/qualify-backend.sh` runs every backend test with its database gates and
opt-in cases enabled; its header lists the disposable fixtures it needs.
`go test ./...` alone skips database-backed tests and is not a full result.

### Provider isolation for ENG-047

Agents, CI, and local regression operators must launch with an empty inherited environment. Supply only the toolchain paths and disposable fixture settings needed by that process. Use loopback-only network policy. Keep real provider settings out of the shell, persisted Go configuration, subprocesses and SDK builds. The Core regression entrypoint drops historical provider variables before fixture builds. Its backend runner ignores LIVE_PROVIDERS. The Go wrapper removes those settings from ordinary tests including nested test commands. Run the inert child and grandchild check with `python3 -B -m unittest discover -s local/engineering-tools/tests -p test_provider_containment.py`.

The two synthetic DeepSeek cases and AT sandbox dial are separate owner decisions. Never run them as regression prerequisites. A separately authorized operator must scope the account, outbound policy, budget and time window to a single child. Use the exact package, anchored selector, explicit count of one and test binary approval flag specified in the respective integration test and local/go.sh. A missing approval produces a visible skip. An approved case with invalid selection or missing configuration fails. A CLI switch cannot verify owner consent. Test this boundary with inert substitutes only. S3 regression fixtures require an explicit IPv4 loopback port.
