# Independent private transport and disposable PostgreSQL review

Reviewer: sdk agent, independent of root-authored workerapi/testutil. Updated: 2026-12-11T17:39:04.713766+00:00

Scope: W01/W02/W04/W10 private TLS transport, strict request projections and identity dispatch; testutil PostgreSQL selector isolation. This is not review of this reviewer's SDK/UI/owner-rate/infrastructure implementation. No production edits, external infrastructure probes, credentials, provider calls, shared migrations or guest execution occurred.

## Findings and disposition

- **PT-01, corrected; focused re-review passed:** Go encoding/json DisallowUnknownFields accepts case-insensitive field matches. Required canonical keys plus an extra case alias (for example generation:1 and Generation:2) can override the parsed value despite additionalProperties:false. Both decodeWorker and heartbeat need exact top-level key allowlists before typed decoding, with alias negative tests. Duplicate exact keys already fail runtime.ValidateJSON. Root added exact top-level allowlists for Claim/Finish/Heartbeat. Independent source re-review and final21test/subtest workerapi+testutil race run passed; claim/completion alias regression passed. Reviewer-only heartbeat regression rejects four case aliases before dispatch; direct synthetic TLS state is explicitly parser-only evidence.
- **PT-02, pending common acceptance:** canonical09 requires600 worker controls/min/worker, idle claims<=1/s, and Retry-After for429. No limiter exists in this snapshot; quota429 has no Retry-After. This blocks complete common worker endpoint acceptance; local dispatch tests do not satisfy it. Implementation/root disposition pending.
- **PG-01, corrected; scoped target/default-profile isolation passed:** New clears process PG* selectors before pgx parses any service profile, while child commands remove inherited PG* entries. The helper explicitly selects its new0700 private Unix socket/postgres/user/port5432, listens on no TCP address, and closes its connection/stops its own exact cluster before restoring environment. t.Setenv intentionally rejects t.Parallel; goroutine SQL concurrency remains available. No shared stage database is selected. However installed pgconn.ParseConfig documentation states an absent password attempts default .pgpass. Clearing PGPASSFILE alone does not prevent this fallback; the private DSN needs an explicit synthetic nonsecret password or private passfile path. No real profile was deliberately inspected or values exposed. Root corrected the private trust DSN with an explicit synthetic nonsecret fixture password, preventing pgpass fallback per installed pgconn.ParseConfig behavior. Independent final race and synthetic-selector follow-up passed; no real profile was inspected.

Review disposition: scoped TLS dispatch and PG isolation corrections verified. PT-02 common rate gate remains pending. No full private API acceptance.

## Independent checks

From backend:

- go test -race -count=1 -json ./internal/modules/functions/workerapi ./internal/modules/functions/migrations/testutil — {'pass': 19}, zero skipped. Log .run/functions/private-transport-independent.jsonl.
- go vet ./internal/modules/functions/workerapi ./internal/modules/functions/migrations/testutil — exit0.
- Repeated testutil race test with synthetic PGSERVICE, nonexistent PGSERVICEFILE/PGPASSFILE, PGSSLMODE=require and PGOPTIONS forcing read-only —1pass,0fail/skip. Log .run/functions/pg-selector-independent.jsonl. Synthetic values select no real profile or credential.

The actual local TLS tests prove verified client-certificate rejection, active SQL fingerprint lookup and revocation on reused TLS connections, private/public listener validation, no-store, bounded/duplicate/null request rejection and sanitized backend errors. Engine fixture tests exercise claim204, completion discriminants, assignment proof headers and dispatch only. They simulate the workerengine service; even the SQL registry test uses a simulated heartbeat backend. They do not prove live DB orchestration→guest execution→durable artifact/result completion.

Final correction run: {'pass': 26}, zero failures/skips; .run/functions/private-transport-independent-final.jsonl. Matching vet exit0. Synthetic selectors repeated against final correction:1pass,0fail/skip; .run/functions/pg-selector-independent-final.jsonl.

## Scope limits

No runnable production worker command, all12private operations, actual guest/vsock/result/artifact bridge, real host qualification, hostile-code isolation, measured capacity, certificate enrollment/custody recovery, Development/Staging or five-language cross-SDK lifecycle is approved by these tests. No production/public router or infrastructure activation took place. Infra author templates were self-checked for consistency only and require root's independent review. Current owner decision retains the existing VPS without purchase/upgrade/repeated probing.

## Original transport snapshot SHA-256

- backend/internal/modules/functions/workerapi/server.go: cf6a14c3fd1e82b5f1a3941f56d07a3f7523adeced965821f9bdcd3f98fa62fc
- backend/internal/modules/functions/workerapi/engine_http.go: 0cfe8d41f2dea657880d8f791b44cfe701bc3e69f547e59c6aeb3e6d3e16ecfb
- backend/internal/modules/functions/workerapi/server_test.go: 3cb1db9ddee6f9de470dbf23e99447a5cc48bbf1c5dfc6f8e0d7ea05935f5895
- backend/internal/modules/functions/workerapi/engine_http_test.go: 28a211d39576621d8f95cea927845567ee317a91b6a5d2e630d2e11c204094a8
- backend/internal/modules/functions/workerapi/review_test.go: 088fd17d28e5cb1b9d19ad78d6fccef04b6b34b2e5a097207a390a13f43770e6
- backend/internal/modules/functions/migrations/testutil/cluster.go: 79ac9c3797957fbeadb6aef5c0b842385c5789b47f30f50f1ab85561229c2727
- backend/internal/modules/functions/migrations/testutil/cluster_test.go: e712676c9a74f34556601c5774bfd7b78fd3a7bff8f72116254a5b2d49a7a264

## Worker-rate integration follow-up pending stable engine compilation

Root added mandatory Options.Limiter, SQLRequestLimiter, registered migration002, and central verified identity→durable rate accounting→query rejection→dispatch. Unknown/malformed authenticated requests cannot skip accounting by using query fields; request-local identity cache is an unexported context key, not a caller-supplied claim. Missing limiter prevents Server construction. Rate429 carries exact ceiling Retry-After; worker capacity429 now carries1s advisory hint. workerrate independent source/native migration review passed9cases and vet (REVIEW-WORKER-RATE.md); this closes absence of the counter implementation, while PT-02 integrated HTTP correction acceptance remains pending.

A combined independent attempt on .run/functions/admission-transport-independent-final.jsonl could not compile workerapi because active workerengine completion referenced undefined settle. No new private transport pass is claimed from that attempt. Root-author realTLS/SQL600window and1sclaim tests require independent rerun after workerengine freeze. Prior26pass transport/helper result above applies to the earlier snapshot only. Complete12private operations/runtime/stage/infrastructure acceptance remains pending.

## PostgreSQL client CLI passfile follow-up

Before the requested migration/restore repeat, reviewer found the restored private database pgx URI still lacked explicit synthetic password; root corrected it in migrations_test.go. Separately testutil.Command filtered inherited PG* but supplied no password/passfile override to libpq psql/pg_dump/createdb, permitting default.passfile lookup despite private trust authentication. Root notified; explicit nonsecret synthetic PGPASSWORD for those isolated child processes is requested before CLI rerun. No actual credential profile was deliberately opened or values exposed. Prior PG review proves private target selection and corrected primary pgx URI; it must not be read as proof of every manual DSN/client fallback. Final correction/test/hash follow-up pending.

## Final independent integration correction review

Updated: 2026-12-11T17:59:35.613577+00:00

PT-02 integrated correction PASSED within local scope: independent go test -race -count=1 -json ./internal/modules/functions/workerapi ./internal/modules/functions/workerrate ./internal/modules/functions/migrations ./internal/modules/functions/migrations/testutil returned workerapi25/workerrate9/migrations10/testutil2pass,0fail/skip. Matching vet all4packages exit0. Log .run/functions/private-rate-migration-reviewed.jsonl. These final results supersede the blocked compile attempt and earlier open PT-02 integration disposition.

The real localTLS+SQL fixture verifies current online worker identity,600window429 and Retry-After,1sclaim429 and Retry-After, revocation on reusedTLS connection, request validation/redaction. Central verified identity→mandatory limiter→query rejection→dispatch applies across routes, including malformed authenticated query requests. Request-local unexported context identity cache is not remote authority. Counter completes before engine/domain locks; unavailable DB/schema/limiter fail closed. Capacity4291s is an advisory backoff, not an availability promise.

PG client follow-up PASSED: primary and restore pgx URIs include explicit synthetic nonsecret trust-fixture password. Command strips inherited PG* and supplies only fixed synthetic PGPASSWORD and PGPASSFILE=/dev/null. Reviewer-only child-env inspection test verifies overrides without executing a client or opening a profile; private cluster/backup/restore migration tests passed. No real credential profile was deliberately read or values exposed. Scope target isolation/config-default safeguards verified; no shared stage infrastructure selected.

No remaining blocking finding found in reviewed local W01/W02/W04/W10 transport/accounting/helper snapshot. All12private operations, actual workerengine→guest/result/artifact lifecycle, private service CLI assembly, hostile-code isolation, real infrastructure qualification, native stage workflows and public production/release acceptance remain pending. Synthetic backend tests do not become language support proof.

### Final SHA-256 snapshot

- backend/internal/modules/functions/workerapi/engine_http.go: 86510f1b90b0a22510166a8a9105ae9a344c0cbb026810018fcf8246bdf863b6
- backend/internal/modules/functions/workerapi/engine_http_test.go: 656afdbfedf608042be0eea04160a856b7423c5f7c0d4917bb28a723c60cdd12
- backend/internal/modules/functions/workerapi/rate.go: 550cde48642bf6ed4d70326d56c6a50387b7a1ac4d96228b80015eced0585861
- backend/internal/modules/functions/workerapi/review_test.go: 088fd17d28e5cb1b9d19ad78d6fccef04b6b34b2e5a097207a390a13f43770e6
- backend/internal/modules/functions/workerapi/server.go: c235bfe77c60193c51f287742a2105b4685687e132afaa486f6fa8cdbe878c72
- backend/internal/modules/functions/workerapi/server_test.go: 5c4de4cbe1a36fa14995054db9742cfb325c93dc9c649b32bef29c8149bb3c70
- backend/internal/modules/functions/migrations/testutil/cluster.go: 515eddc6658bb88d5b465e1f9efb61b5323cea2dbcff2c170126295ff9ffcecb
- backend/internal/modules/functions/migrations/testutil/cluster_test.go: e712676c9a74f34556601c5774bfd7b78fd3a7bff8f72116254a5b2d49a7a264
- backend/internal/modules/functions/migrations/testutil/isolation_review_test.go: eddeee750bd41b66b5ec708966550b3cbd2c5e8a8e3f9a55447313c81b17eccd
- backend/internal/modules/functions/migrations/migrations.go: 90da649b3826aedc7bdd18933c9898851295651a5fad8dc8ffc4843105a55517
- backend/internal/modules/functions/migrations/migrations_test.go: 97f464381c733747b4ec97c8cdf197d62d9d1999eb0d44792ffe020178809598
- backend/internal/modules/functions/migrations/002_worker_request_rate.sql: 8d392ff84dcfce362f65f8886288a8f5aafca708cd90181b8ae0e7421a7ddc44

## Final isolated psql startup-profile guard

Root additionally forces -X and --no-password for psql children selected by filepath.Base, retaining explicit synthetic password and /dev/null passfile. This prevents user/system psql startup.rc execution or prompting without reading any actual rc file. Reviewer-only child argument inspection covers plain and absolute fixture command names, launching no process. Independent final testutil3/migrations10cases passed alongside application20/execution22/nativeauth3; vet5packages exit0. Log .run/functions/application-native-final-reviewed.jsonl. Scoped safeguards now cover both primary/restore pgx URIs and libpq/psql child defaults; unrelated legacy helpers are not implicitly approved.

Current helper guard hashes:

- backend/internal/modules/functions/migrations/testutil/cluster.go: dba2032e62c1c49b6ca00f91049efe3170e371d4504d70d0245cfc5a1a769cb8
- backend/internal/modules/functions/migrations/testutil/isolation_review_test.go: 2f68e2b61ba18e4b971cbb80c3790dd6b7c23ad882f6d42c6fd0632e56eed37a
- backend/internal/modules/functions/migrations/migrations_test.go: 97f464381c733747b4ec97c8cdf197d62d9d1999eb0d44792ffe020178809598
