# Dual SDK public parity — software2/405

CHANGES REQUIRED for response-validation parity: SP01 (medium). Endpoint/body and
idempotency parity otherwise align in the reviewed source. This is independent
static source reasoning only, not executed SDK/transport/test/compiler evidence.
Only manifest-named SDK production source and the specified manifest were inspected;
all11 selected production-file hashes match software2. No Git/patch/tree/status
operation, credential access, network or held check was performed. Named SDK test
files were not executed or read for this review.

## Four application operations

| Operation | JavaScript and Flutter public behavior |
|---|---|
| A01 invoke | POST /functions/{functionId}/invoke, body input plus mode sync/async. Sync exposes accepted or completed outcome; async requires accepted. One operation has two public convenience methods. |
| A02 metadata | GET /functions/executions/{executionId}; execution metadata, including cancel_requested distinct from terminal canceled. |
| A03 result | GET /functions/executions/{executionId}/result; terminal succeeded/output versus failed/timed_out/canceled/dead_letter/error. Explicit null is preserved. |
| A04 cancellation | POST /functions/executions/{executionId}/cancel with reason and required idempotency key; no fabricated terminal completion. |

Both shared transports accept200/202 as successful2xx, then Functions dispatches
by the response body's kind/state; neither exposes HTTP status as an extra outcome
discriminant or enforces exact status-kind pairing. Thus sync's accepted bounded-wait
response remains representable. Async rejects completed outcomes. Non2xx errors
follow shared error mapping rather than becoming FunctionFailure output.

Both mutations validate a UUID-shaped explicit key, remove case-insensitive caller
Idempotency-Key variants and install the canonical key. Retries preserve the caller's
intent identity: JavaScript shared send has one fetch path/no automatic retry loop;
Flutter mutation options force disableRetry true. Local AbortSignal/CancelToken wait
cancellation is separate from explicit server A04. Reads use ordinary request options.
No automatic polling or mutation idempotency-key generation is introduced.

Input guards align on finite JSON, cycle/depth32 and256KiB encoded input bounds,
string-keyed objects and safe integer range. JavaScript additionally rejects exotic
prototypes/accessors/sparse/custom arrays; Dart's different object system uses
List/Map traversal. Cancellation counts at most200 Unicode code points/runes.
These language-specific guards do not imply exact arbitrary-wire Unicode or numeric
qualification. Both UUID checks accept case and are format checks, not authority.

## SP01 — JavaScript can promote malformed responses to public typed success

In supersosdk/src/functions/functions.ts, accepted outcome checks only truthiness
of data.execution; getExecution and cancelExecution forward generic HTTP data with
no execution decoder. For example an accepted envelope containing execution:{} is
returned as AcceptedInvocation in JavaScript. Flutter invokes FunctionExecution
.fromJson and rejects missing required string/time/int/bool fields.

JavaScript result() validates terminal state and output/error exclusivity but never
checks execution_id or expires_at. A completed envelope with execution:{state:
'succeeded'} and result:{state:'succeeded',output:null} passes its result check and
both equality comparisons (missing IDs compare undefined===undefined), then returns
as a fully typed CompletedInvocation. Flutter requires those result/execution fields
and timestamps during decoding and rejects the same incomplete wire data. Standalone
getResult similarly accepts the incomplete result in JavaScript. These are concrete
source-visible acceptance paths, not executed test results or a demonstrated server
or tenant-authority bypass. Flutter is not claimed to validate all UUID/ancestry
semantics either; applications still need current-handle identity fences.

Require a bounded shared JavaScript execution/result decoder covering required wire
fields and valid timestamps/types before public return, reused by accepted/completed,
metadata and cancellation paths. Add matched malformed-envelope and explicit-null
cases in a separately authorized SDK implementation/test task. Preserve ordinary
200/202 flows, idempotency and forward-state policy deliberately; this review does
not authorize source edits or tests. Generic T in JavaScript is compile-time only;
Flutter's explicit output decoder is intentional language API variation, distinct
from missing required metadata validation.

## Typing and qualification limits

JavaScript exposes snake_case wire interfaces and generic output T; Flutter exposes
immutable camelCase fields, UTC DateTimes, sealed outcomes/results and explicit output
decoding. Flutter preserves unknown metadata state via unknown/rawState; JavaScript
has a closed declared union but generic HTTP casts do not enforce it at runtime.
This difference should be documented with the decoder decision, not silently treated
as equal runtime validation. Both root SDKs expose the Functions module through
shared authenticated clients, without application access to owner management APIs.

No canonical/backend implementation was reread; four-operation baseline here is the
assigned application contract and named source paths. All historical/current holds,
full candidate integration, SDK artifact rebuilding/consumer/device/browser/live API/
shared-stage and coordinated release gates remain open. Manifest hash:
a072df450459c0bd216fc7f391819f92b3c4c483d6b027b5166e493bda2e2454.

## Exact manifest-matched SDK source hashes

- `superso_flutter_sdk/lib/src/client/superso_http_client.dart`: `6a4a0719c2c665cdd94d21a481cc0ae84efde93d82281b0ff3d23eb804776c38`
- `superso_flutter_sdk/lib/src/functions/functions.dart`: `686f06aafcdd41b3117a72fe954d7b93f65ef01f51d53c1d52795fce6071aaa8`
- `superso_flutter_sdk/lib/src/functions/functions_module.dart`: `54283c8771089b9b9dfc810d0e58ea377b12ce933e64381dd60a8cafb55643f6`
- `superso_flutter_sdk/lib/src/functions/functions_types.dart`: `04cb420b082897538d5a1f616f395af0dfdb864403052b63a5bae52ef51353ef`
- `superso_flutter_sdk/lib/superso_flutter_sdk.dart`: `fdb2cab7b7f98551adc2aa810155430e05bc28f3b3731690f5dffdc83a782b25`
- `supersosdk/index.ts`: `2edc89b20e204fdbd46f8e5434d793c84dc245c2557119119c3190557a6ef989`
- `supersosdk/src/client/HttpClient.ts`: `b2a7b445f55c4a922c6683747365600e6ef8cab5d6264cb285d8bd9280be5daa`
- `supersosdk/src/errors/SupersoError.ts`: `44220d41d2eeb4959b61f141973e4b0c86e660059bc391b8a36b6df7c38f1f34`
- `supersosdk/src/functions/functions.ts`: `164b755363a7073f430b656ae32e1e61855a8e1065f7f236d63e741101cac6bc`
- `supersosdk/src/functions/index.ts`: `ea84d20c8a9f703ce7c88b2b3f23827d79008edb0c9b1eb493fc4b7f87d39d53`
- `supersosdk/src/functions/types.ts`: `4c72adfacb09681e0e3174cf391dc22237094f009b126d6b1b7bccc06569507a`
