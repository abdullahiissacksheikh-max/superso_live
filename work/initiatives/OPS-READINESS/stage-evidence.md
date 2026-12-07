# OPS-08/09/10 stage qualification evidence

Executor: `/root/ops_stage_qualification`; date: 7 December 2026, Africa/Nairobi. Scope: existing synthetic local fixtures and static safety review only. No application, SDK source, schema, env, runtime script or credentials changed. This record is evidence for parent independent review, not a release approval.

## Authorization and startup review

Read the complete 50-line operational mission, current AGENTS/CLAUDE, assigned OPS-08/09/10 records, stage matrix, local runner and operations runbooks. The actual Development/Staging runner sources stage env files, builds an API, and starts it; API startup runs pending migrations. That path was **not executed**. No local stage sign-in, actual env contents, credentials, Neon identity query, shared database or production service was accessed.

The configured local runner intent remains Development5173/8080 and Staging5174/8081; it supplies explicit dashboard API origins, APP_ENV/PORT/expected host and loopback binding. These are static observations, not current runtime evidence. Config loader has staging expected-host and known-production-identity denials; tests below exercise synthetic URLs without calling those hosts. These safeguards do not prove live secret or database isolation, or detect every alternate production alias/tunnel. Frontend production-build fallback still selects the production API when VITE_API_URL is absent; no build or request using that fallback was made.

## Actual operational qualification

Inspected `.run/gate.sh` before execution: it creates disposable PostgreSQL on a Unix socket at port55503 (override), supplies per-suite isolated fixture DB URLs, unsets inherited DATABASE_URL for Go tests, disables Go dependency proxy access, runs the requested packages serially, and stops/deletes the temporary cluster afterward. It uses no shared stage env file. Its temporary cluster is under `/tmp/superso-gate.*`; this is the existing runner's disposable-target design, not a new project copy or production backup location. No application server was started by the local stage runner. Test HTTP servers are ephemeral loopback mocks.

Executed from repository root:

```sh
GATE_PORT=55503 PKGS='./internal/config ./internal/modules/extauth/tests ./internal/modules/extauth/repository ./internal/modules/auth/credit ./internal/modules/auth/service ./internal/modules/apikey/tests ./pkg/event' .run/gate.sh -json > .run/ops-stage-qualification.jsonl 2>&1
```

Result: **exit0; 114 test/subtest passes, 0 failures, 0 skips**, across seven requested packages. Count includes subtests, not114 distinct feature requirements. JSON summaries were parsed locally; output counts only were surfaced. All DB-gated fixtures in these packages received dedicated disposable URLs. The initial plain-output run also reported all seven packages passed, but its enclosing zsh wrapper used reserved variable `status`, causing wrapper exit1 after completion; corrected JSON rerun above is the authoritative result. No code changed to obtain a pass.

Selected acceptance evidence from the successful JSON log:

| Test | Actual result |
|---|---|
| `TestAuthVNextUpgradeFromPre015Postgres` | pass |
| `TestOAuthHandoffPostgres` | pass |
| `TestProjectKeyNegativeMatrixPostgres` | pass |
| `TestSettingsAuthorizationAndProjectIsolation` | pass |
| `TestPasswordlessReauthIsBoundToSessionPostgres` | pass |
| `TestVerifiedContactLinkingPostgres` | pass |
| `TestPasswordResetCommitsWithSessionRevocationPostgres` | pass |
| `TestOTPAdmissionPostgres` | pass |
| `TestDispatchGatePostgres` | pass |

The upgrade fixture applies all pre-015 platform migrations to a synthetic database, seeds verified identity and prior OTP policy, takes a `pg_dump -Fc` archive in memory, restores into a separate disposable database, applies current vNext migrations and checks unchanged identity/verification/policy plus runner idempotence. That is actual local restore/forward-migration evidence; it does **not** prove production backup freshness, off-host key custody or RPO/RTO.

Cross-project key/JWT/owner denial, disabled-provider rejection, session expiration/revocation and reauthentication are verified by these local fixtures. They are not a live cross-Development/Staging credential-denial test. Google/Facebook exchanges use fake local provider servers; SMS/email guards and credit tests use local mocks/fixture counters. This is not proof of carrier billing, real delivery, or deployed provider sandbox configuration. No deliberate external service call was made; an independent OS egress capture was not taken, so no network-isolation proof is claimed.

Both official SDK source candidates declare0.5.2. With existing dependencies, inspected scripts/mock transports first, then executed:

```sh
cd supersosdk && npm run typecheck && npm test
cd superso_flutter_sdk && flutter test --no-pub --reporter compact
```

JS: typecheck exit0, **187/187 pass**, 0 failed/skipped. Flutter: **237/237 pass**, exit0, no dependency retrieval requested (`--no-pub`). These existing contract/unit suites qualify local candidate decoding/dispatch/lifecycle behavior against mocks. They do not qualify published packages, a deployed backend, real mobile/browser UI, or the entire stage E2E journey. Npm regenerated only its ignored `.test-build`; Flutter generated test caches only. No package source or lockfile was edited by this subtask.

Sanitized local logs: `.run/ops-stage-qualification.jsonl`, `.run/ops-stage-qualification.log`, `.run/ops-js-sdk.log`, `.run/ops-flutter-sdk.log`. They are ignored local execution artifacts, not a permanent evidence archive or release manifest. Commands and result summaries above are durable. No secret/OTP/message-body values are copied into this evidence.

## Exact candidate/source identity

Git main at `c167bcec7dc8513112422670799d89e9ddd05414` plus pre-existing uncommitted work. The hashes below identify the reviewed nonsecret files at execution time; they are **source/runner fingerprints**, not a built release-artifact identity or proof of deployed equality. Parent protected baseline is the scope-preservation authority.

| Nonsecret file | SHA256 |
|---|---|
| `.run/gate.sh` | `6775935ff5c5f7d90d18dd61833949100ddb144974df6fe3ab44114ef633a2a5` |
| `local/superso-local.sh` | `26937d4985903579e53657f1ad1164070cd0971a18ccb957f8a8654345decebc` |
| `backend/internal/config/config.go` | `b3540d343923fd641fca2385f8ad26a5cd6ee446374987c18cd63bfe09a21dc9` |
| `frontend/src/services/api.ts` | `7ecd0289010fd3dc3b42e4abc70991794a112073e1c1123e936af49b9452f167` |
| `backend/internal/modules/extauth/tests/auth_upgrade_test.go` | `e57bad2cd3128175f66671a257b04f2ced11ab000fc3782880fa58614afa24ed` |
| `backend/internal/modules/extauth/tests/oauth_handoff_test.go` | `0b6eeb51bf37bca05f1b96aecb4c847bb2a454b8c31a2bb36abc40bf56f57522` |
| `supersosdk/package.json` | `72f88d42bc36a2c0a00950da9c4447927f16d5816be15291d595b29680a3ef6c` |
| `superso_flutter_sdk/pubspec.yaml` | `9102a1cb826a81f637ef6efeaefae7fa4d8d27f50b730658750208f3e35db134` |

## Stage acceptance still gated

| Workstream | Locally achieved | Mandatory remaining gate |
|---|---|---|
| OPS-08 Development | Startup/side-effect audit, synthetic config/auth/regression fixtures | Current actual DB identity, provider sandbox/capture configuration and designated-account health/auth journey require scoped nonproduction access and any needed shared-migration approval |
| OPS-09 Staging | Synthetic tenant/session denial, both SDK mock suites, current migration/restore fixture | Actual distinct credentials/origins/storage/queues/providers, exact built artifact promotion, stage UI/E2E and rollback acceptance remain unverified; no source/config fix is authorized here |
| OPS-10 Production safety | Static operator checklist below prepared from canonical runbooks | Actual production isolation, live versions and backup/restore evidence remain owner-only and unverified |

Keep OPS-08/09 in approval (owner-authorized environment verification), not done based on fixture passes. OPS-10's static checklist can close only its local preparation criterion after independent review; production checks remain open owner gates. AUTH VNEXT and Functions are separate incomplete product tracks and were not implemented or closed.

## Owner-operated production checklist (not executed)

1. Identify intended release/operator and explicit approval for the exact production operation. Confirm manifest matches verified source and built artifact digests; record current live backend/frontend versions privately. No secret values or production credential fingerprints in agent evidence.
2. Confirm nonproduction credentials and signing/encryption/storage/provider access are isolated from Production under approved private procedures. Accepted Development JWT risk is not an isolation pass. Do not retrieve production secrets merely to prove denial.
3. Verify backup timestamp, protected storage, off-host copy, encryption/key custody and restoration into a separately approved isolated target. Record safe reference, size/duration, integrity and result—not backup contents. Confirm role/grant and ciphertext-key recovery.
4. Review exact pending migration IDs, duplicate preflights, lock/backfill risk, expand/contract compatibility, source data backup and forward recovery. API startup applies migrations; no automatic start before that decision.
5. Review admission/draining or owner-approved downtime for WebSocket/SFU sessions. In-process state cannot be assumed preserved by rolling or blue-green deployment. Keep prior compatible binary/frontend plus digests and rollback trigger.
6. Require Development unit/integration/security, Staging same-candidate E2E/SDK/tenant/migration/restore and independent review before owner release approval. Document any fail-closed-routing gap rather than experimenting against production.
7. After a separately authorized deployment only, operator verifies health/readiness, designated synthetic smoke paths, tenant denials, reconnect/media and cost/error/latency signals during an agreed watch window. Failed readiness or safety criteria trigger reviewed rollback/forward-fix procedure; preserve logs and incident evidence.

No production command, endpoint probe, deployment, credential change, migration against shared data, inbox/SMS/payment call or live provider test was performed by this qualification.
