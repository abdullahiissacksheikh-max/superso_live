# Independent shared API-key lookup context review

Status: scoped passed, 2026-12-12. Author: root. Reviewer: independent
recovery QA. Scope: seven-line change in extauth/middleware/apikey.go replacing
repo.FindByKeyHash(c.Context(),hash) with an immediately canceled three-second
standard context.WithTimeout(c.UserContext()). All auth/hash/policy/scope/response
logic and background last-used path unchanged. Root confirmed source frozen.
Reviewer owns only new context regression file and this report/manifest.

Root historical SDK/native fixture exposed SQL.awaitDone retaining reusable
fasthttp RequestCtx while server shutdown races Err; that author reproduction is
not independent evidence. SDKpipeline fixture remains author-active and excluded
from this review. Narrow context lifetime/cancellation plus existing tenant and
API-key policy regression checks are independently required. No shared API or
production startup/secret retrieval/guest or tenant code. Unknown terminal
restriction "This content can't be shown" remains UNRESOLVED without bypass.

## Independent source and behavior verification

The tracked diff changes exactly the lookup context and adds its rationale;
hashing, current key/project policy, permissions, error envelope and background
last-used behavior are byte-for-byte unchanged by this delta. No production
source or original tests were edited by reviewer. Source hash832adc57... stayed
unchanged before/after. Exact source/reviewer/SDK-policy fixture fingerprints:
[APIKEY_LOOKUP_CONTEXT_RECOVERY_SOURCE.json](APIKEY_LOOKUP_CONTEXT_RECOVERY_SOURCE.json).

`.run/functions/apikey-context-independent-recovery.jsonl` passed6focused race
test/subtest cases (parent plus5scenarios), zero failures/skips; middleware vet
passed. A mocked repository captures the actual context supplied by the real
middleware. It is a bounded standard context, never *fasthttp.RequestCtx, retains
UserContext values, honors an earlier deadline, propagates already-canceled
parents, and is canceled with Done closed immediately after lookup on success,
lookup error and policy denial. Existing last-used goroutine retains its separate
standard background context. Expected204/401 auth outcomes and input hash remain
unchanged. No three-second wall sleep is needed to prove the deadline contract.

`.run/functions/apikey-policy-independent-context-regression.jsonl` passed three
existing cmd/api race tests: SDK authorization matrix, tenant/project isolation
and immediate allowed-domain policy changes. These are trusted in-memory API-key
repository fixtures, not actual SQL or deployed authentication proof.

The preserved author native npm race log shows fasthttp.Server.ShutdownWithContext
and database/sql.Rows.awaitDone in the failing stack; this motivated the fix.
The independent deterministic test proves context ownership/lifetime instead of
recreating a timing-dependent SQL race. It does not independently approve the
still-active npm/native cipher pipeline or claim a full backend capture.

No unresolved finding in this context-only correction. No auth scope/tenant
policy or credential source changed. Real native SDK/SQL capture, release/shared
stages and full feature acceptance are separate; no shared API process, actual
sign-in/provider/guest/tenant code or production operation occurred. Unknown
terminal-restricted verification stays UNRESOLVED without reproduction/bypass.
