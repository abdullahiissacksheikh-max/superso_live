# H01 native ingestion implementation contract

Task: IMP16-NATIVE-HTTP-INGRESS. Status: in-progress, documentation preparation
only. Root approved the five decisions below on 2026-12-12. All Go, SQL, SDK,
harness and public registration changes remain held during the current candidate
freeze. This document is an implementation boundary, not independent approval or
evidence that H01 is available.

## Approved contract

The only public route is `POST /v1/functions/triggers/{triggerId}/events` from
chapter09 H01 and its OpenAPI. Authentication uses exactly one of each
`X-Superso-Event-Id` (non-nil UUID), `X-Superso-Timestamp` (nonnegative integer
Unix seconds) and `X-Superso-Signature` (lowercase 64-hex HMAC-SHA256). The signed
message is the exact timestamp header, dot, exact event-ID header, dot, and exact
raw body. The inclusive 300-second window uses current SQL time, including on
replay. No owner, JWT or API-key fallback is allowed.

1. Strict SignedEvent is exactly `{event_type,data}`. Preserve `event_type` in
   handler input: the full canonical envelope is the function input, at most
   256 KiB and depth 32. Enforce finite JSON, UTF-8, duplicate-key and schema
   rules. The event name is at most 100 characters; data also retains its own
   256 KiB/depth limit. Individually valid maxima need not fit simultaneously.
   Reject unsupported non-null `input_template` or `resource_filter`; no merge,
   interpolation, service-event mapping or inferred trigger event subscription.
2. Raw JSON HTTP envelope is at most 320 KiB, including whitespace. HMAC covers
   those original bytes. After source release, narrowly change the existing
   `MaxBodyBytes` from 256 to 320 KiB and adjust boundary tests; canonical mapped
   input remains at most 256 KiB. Reject unsupported encoding/media type.
3. Use native `security.SecretBinding`/`OpenSecret`, existing envelope/AAD and
   current dedicated wrapping keys with explicit HTTP-use policy. The earlier
   name “tenantSecretCodec” described this existing codec, not a missing type.
   Plaintext tenant HMAC keys stay inside custody, are cleared after use and
   never return to handlers, diagnostics, audit or logs. Engineering Infisical,
   owner sessions and platform credentials are not inputs.
4. An authenticated same-raw-body replay of an already admitted delivery returns
   `202` with envelope data `{accepted:true}`: durable acceptance is known.
   Changed raw-body digest for the same trigger/event is a conflict. The sample
   Ack containing false does not define replay semantics. No execution details
   or guest/delivery-success claim appear in the Ack.
5. Mandatory positive pre-auth body/inflight budget, committed attempt rate,
   current key policy, and actual producer/worker qualification deny when absent.
   Initial read-only HMAC precedes parsing; admission reauthenticates under the
   ordered native transaction. Failed authentication consumes its attempt.

Responses retain the documented 400/401/403/404/409/413/415/422/429/503 semantics,
no-store behavior and bounded Retry-After for a known rate decision. Do not add
an endpoint, signature header or public schema. Error mapping must use canonical
error codes rather than expose SQL, secret, callback or input content.

## Proposed new-file interfaces

Names below are implementation proposals for review, not existing exported APIs.
Keep interface DTOs in `httpingress/native*.go` so custody and triggers can both
depend on them without an import cycle. No package receives a fabricated actor.

| Boundary | Proposed contract and restrictions |
| --- | --- |
| Public adapter | `NativeService.Database() *sql.DB` and `Accept(ctx, Request) (Ack,error)`. Request contains trigger UUID, detached headers and bounded exact raw bytes; it contains no tenant-supplied project/owner identity. Handler owns/clears body copies after completion. |
| Attempt gate | `ConsumeHTTPAttempt(ctx, triggerID) (RateDecision,error)` owns one short transaction before either secret open or admission locks. It resolves native project/environment and commits a conservative token. It returns no secret or owner principal. |
| Custody authentication | `VerifyHTTP(ctx, tx, triggerID, headers, raw) (Authenticated,error)` uses the supplied read-only or admission transaction. It resolves current trigger/project/function/secret-version ancestry, SQL time and HTTP-use key policy, opens the native key and calls existing `Verify`. Return detached IDs/revision/secret-version/signed-time/raw digest and a bounded native authority fingerprint, never plaintext. |
| Explicit key policy | `AllowHTTPSecretUse(ctx, tx, SecretScope) error`, with current trigger/project/environment/function/revision/secret/version/wrapping-key identity. Mandatory before and after retained-key and decrypt callbacks, with exact native snapshot equality. Retained key retrieval follows the actual current dedicated-key provider contract, clones supplied bytes and rechecks the same key after use. |
| Native HTTP admission | Separate `execution/trigger_http_*.go` request/identity/authority/input contracts. Bind canonical input SHA, raw-body SHA, authenticated current trigger revision/secret reference, delivery/event UUIDs, deployment/config/epoch/deadline and producer kind `signed_http`. Reuse neutral deployment/reservation/capacity/rate/graph helpers; do not relax schedule-only validators. |
| Encrypted input | New `custody/http_ingress*.go` implements planning/publication using actual Objects gateway, native ledger and dedicated input-MAC policy, all on the caller transaction. No plaintext input column, nested public admission or nested Core transaction. |

Typed-nil dependencies, mismatched DB pointers, unsupported producer kind,
caller mutation of copied configuration/headers and missing qualification deny.
Core-dependent callbacks use the same transaction. Domain IO does not acquire
another Core transaction behind held native locks.

## Attempt budget and transport composition

Reuse the internal SQL idempotency-counter pattern, not `ownerrate.Principal`.
Proposed fixed operation is `internal_http_ingress_attempt_rate`, a dedicated
server-domain actor hash and fixed internal UUID key, with one row per native
project. These hashes identify a counter namespace, not an authenticated actor.
Query across environment labels before updating so a relabel cannot reset the
window. Do not collide with public idempotency keys or assign a fake user/key.

Proposed operator configuration is a mandatory positive cap of at most 1000
attempts per rolling 60 seconds, with no default; this is an implementation
resource bound, not a new product quota. Store bounded strict typed metadata
(schema, configured cap, sorted SQL-microsecond attempt times), at most 1000
times/32 KiB, exact newest-time-plus-window expiry, no public response/function
metadata. Validate current project/deletion fence, provenance, one-row identity,
SQL clock and nonfuture ordered timestamps under project UPDATE lock. Commit
before key use, including attempts later rejected for HMAC/schema/replay/full
queue/cancellation. Never refund on those outcomes. A repeated HTTP admission
transaction does not consume another attempt for the same request internally.
429 has a bounded exact wait to the oldest retained timestamp. Corrupt/unknown
state is unavailable, never a fresh empty allowance. Expired times are pruned
on use; one bounded row per project is retained or updated, so correctness does
not assume a generic background TTL sweeper exists. No new table/map is needed.

Malformed route IDs can fail without a secret lookup. Unknown native trigger
IDs consume only the mandatory process-wide ingress budget and cannot open a
tenant key; do not create arbitrary counter rows for supplied IDs. The attempt
transaction closes before the initial read-only authentication transaction and
before global admission fencing; it never nests behind admission locks.

Fiber buffers `c.Body()` before the handler: a handler length check alone is not
a preallocation bound. Root must compose a new exact-H01 HeaderReceived body
budget with `control.SourceRequestBudget`, currently installed directly in
`backend/cmd/api/main.go`. Proposed `HTTPEventRequestBudget` returns a 320 KiB
fasthttp body limit and bounded read timeout only for the exact H01 route; it
must not overwrite the larger source-upload exception or other route defaults.
HeaderReceived alone has no request-completion release hook: it cannot prove a
global inflight memory bound. Root must separately qualify the server's actual
bounded request/concurrency admission before enabling this public path. A
   positive process slot held during HMAC/admission bounds key work, but is not a
claim that already-buffered request memory was bounded. No unsupported hook or
currently installed global limiter is assumed. Main/server edits need release.

## Installed transport APIs and proposed bounded materialization

Documentation-only refinement while the source freeze remains active. Inspected
installed dependencies from backend `go.mod`: Fiber v2.52.5 and fasthttp v1.52.0.
No dependency installation, server launch or transport test was performed.

Actual source behavior matters here:

- Fiber `Config.StreamRequestBody` is global and forwarded to fasthttp, not a
  per-request setting. `RequestConfig` has timeouts/body threshold but no context,
  slot ownership or completion callback. `ContinueHandler` applies only to
  Expect:100-continue and cannot protect ordinary requests.
- fasthttp `ContinueReadBodyStream` converts `ErrBodyTooLarge` into an available
  body stream rather than rejecting it. `Request.Body()` drains that stream
  through an unbounded copy; Fiber `Ctx.Body()` calls it and may decompress a
  content encoding. Neither belongs before the explicit bounded materializer.
- Known positive Content-Length normally prefills at most
  `min(Content-Length, threshold, 8192)` bytes before the handler. Chunked mode
  defers body reads to the stream, apart from socket/bufio read-ahead. However,
  Content-Length greater than the streaming threshold selects
  `readBodyIdentity`, which reads into the retained buffer capacity before its
  size check. Thus an unconditional “at most 8 KiB” prefetch claim is false for
  reused buffers on that branch.
- The normal stream includes its prefetched prefix. Read the BodyStream once;
  do not concatenate `Body()` or a second prefix. `CloseBodyStream` releases the
  internal stream and does not drain an unread request. `SetBodyRaw` attaches a
  buffer without copying; its argument must remain unchanged until detached.
- fasthttp `Server.Concurrency` bounds connection workers before request-body
  processing in the production Serve path. Fiber's default is 256*1024, not a
  suitable claimed positive deployment budget. `RequestCtx.Done()` signals
  server shutdown, not ordinary client disconnect; do not wait on it to release
  a slot after a broken client.

Proposed feature-gated root integration, requiring independent transport review:

1. When the separately configured H01 transport feature is enabled, require
   explicit positive bounded server connection concurrency, materializer request
   slots and aggregate materialized-byte capacity. Enable global request
   streaming and preserve `DisablePreParseMultipartForm` so source bytes cannot
   spill to a multipart tempfile. Feature off keeps the existing server path.
   Invalid or missing budgets keep H01 unavailable, never silently enable it.
   No mass global byte-budget default or guessed capacity is installed. Optional
   Fiber `ReduceMemoryUsage` forwards to fasthttp and changes buffer retention;
   it can reduce idle overhead but is not a byte-budget or concurrency substitute.
2. Centralize one per-request route budget classifier shared by HeaderReceived
   and the materializer. Exact H01 remains 320 KiB, exact source upload remains
   `artifact.MaxSourceBytes + 128 KiB` with its existing timeout, and all other
   paths keep their configured server body maximum (currently Fiber's default
   4 MiB). Preserve SourceRequestBudget path/UUID/query classification and any
   future reviewed exceptions; do not give malformed or similar paths the source
   allowance. Do not reduce unrelated paths to H01's limit. All streamed paths,
   including unknown routes, must pass the first materializer.
3. In streaming mode HeaderReceived's MaxRequestBodySize must be treated only as
   a prefetch threshold, not the semantic route cap. Proposed threshold is
   `max(routeLimit, parsedPositiveContentLength)` so the known-length initial
   reader takes the bounded fixed-size branch even for an oversized declared
   body. Use fasthttp's parsed integer length and checked arithmetic; malformed
   framing stays with its parser. The materializer must immediately reject
   declared length above the semantic route cap without reading the rest. For
   chunked/zero/absent length, retain the positive route threshold. This proposal
   prevents the oversized-length retained-capacity branch; it does not permit a
   larger application body. It needs direct owned transport proof before use.
4. Install the bounded materializer before every body-reading middleware,
   logger, binder, authentication helper, multipart parser or route handler.
   An outer recovery boundary may precede it if that boundary never reads body.
   It first derives the exact route policy, rejects known oversize length and
   unsupported H01 encoding/media/framing, then atomically/nonblockingly reserves
   one request slot plus a conservative byte weight. Known lengths reserve
   length+1; chunked/unknown length reserves routeLimit+1. Reject overload without
   allocating a complete body or opening a tenant key. No request-ID map or
   unbounded waiter list is required. HeaderReceived acquires no unreleaseable
   request token.
5. Only after both reservations, allocate one fixed-capacity owned buffer and
   read the actual BodyStream with a limit of routeLimit+1 (and the reserved
   capacity), not unrestricted ReadAll/Body. Validate final size and actual EOF,
   propagate short known-length and malformed chunk/trailer errors, and check
   read errors even when bytes were returned. Limit-reader EOF alone must not
   be mistaken for true stream EOF when the sentinel was filled. No automatic
   decompression before HMAC. For absent streams the equivalent bounded path
   must avoid a potentially draining Body accessor. A checked empty body can
   be represented directly without borrowing a hidden buffer.
6. Close the exhausted stream, attach the exact received bytes using SetBodyRaw
   without copying, and run the existing middleware/routes synchronously. H01
   authenticates these bytes before canonical parsing; source upload continues
   its existing authorized in-memory multipart parsing and part limits.
   Do not create a second raw-body copy outside the byte budget. Any H01
   canonical/mapped-input copies need explicit additional memory reservation or
   a conservatively enlarged request weight; raw-buffer accounting alone is
   not a total parser/custody memory claim.
7. Install a defer immediately after acquisition: on success, downstream error,
   panic, malformed body, timeout or read disconnect, detach the raw request
   body, clear the owned buffer, close/release any stream, and release the exact
   owned byte weight and slot once. Reject/overflow/partial-read paths mark
   connection-close and never unboundedly drain to salvage keepalive. Overlimit
   returns 413; process-budget exhaustion returns unavailable (503), distinct
   from known tenant attempt-rate 429. Framing/read failures use bounded sanitized
   errors. The read timeout applies through stream reads; a fixed deadline bounds clients that
   stop sending without closing. Preserve valid downstream connection behavior
   only after complete body/trailer consumption. No goroutine may retain Fiber
   context/body beyond synchronous Next; detached timeout work would need a
   separate explicit lifetime and cannot release this reservation prematurely.

This bounds full-body materialization before its allocation, not every byte
before the middleware. Initial socket/read/header/prefetch buffers still exist;
the explicit server connection cap bounds their concurrent count. With the
fixed-size initial branch, nominal unread body prefix is at most 8192 per
connection plus bounded bufio/read/header overhead. Pooled retained capacities,
TLS/response/parser buffers, downstream multipart copies and allocator overhead
are separate from the live weighted raw-body bound and need honest capacity
qualification. No total-process-RSS formula or hard bound on pooled idle
capacity has been proven. Source compatibility and error-path cleanup remain
unverified until the separately released transport implementation and tests.

Exact follow-up functional transport proof should cover content lengths below,
equal and above each route limit, chunked limits/trailers and malformed framing,
8 KiB threshold crossing, source-to-H01 keepalive buffer reuse, compressed H01,
Expect:100-continue, partial disconnect/read deadline, byte/slot saturation and
release on all error/panic paths. Verify original source/default route body
limits, real socket Serve concurrency and no key use before bounded admission.
No such checks were run during this documentation task.

Installed source locations: Fiber `app.go` Config and server initialization,
`ctx.go` Body; fasthttp `server.go` HeaderReceived/ContinueHandler, Serve,
serveConn and Done; `http.go` ContinueReadBodyStream, readBodyWithStreaming,
readBodyIdentity, bodyBytes, SetBodyRaw and closeBodyStream; `streaming.go`
requestStream.Read/releaseRequestStream. These are the pinned module-cache
sources, not proposed framework API additions.

## Native transaction and currentness

1. Transport caps body and concurrency before buffering; bounded handler slot
   protects lookup/key work. Commit the native attempt token before key use.
2. Read-only native authentication checks active project/environment/deletion,
   enabled function and enabled nondeleted signed_http trigger, exact pinned
   secret reference/version and current revocation/purge/key policy. Verify raw
   HMAC using SQL clock; only then parse/validate/canonicalize SignedEvent.
3. Start admission and acquire the existing nonwaiting global fence before
   project, function and trigger locks. Recheck the exact current native scope,
   key/window and raw signature even on a known replay; close the readonly
   transaction beforehand. No retained read transaction is upgraded to writes.
4. Unique `(trigger_id,event_id)` and exact raw SHA bind delivery deduplication.
   The HTTP-only `payload_hash` meaning is raw SHA; schedule occurrence digests
   keep their existing meaning. No outbox event UUID is invented: its global
   uniqueness is different from H01's per-trigger/event identity.
5. An already admitted matching delivery returns accepted only after its native
   ancestry and current authentication/qualification are valid. A conflict or
   incomplete/unknown prior state never creates a second execution blindly.
6. For a new delivery, reuse actual deployment/configuration, expected
   reservation, native project/function/trigger rate and capacity helpers.
   Mandatory current producer, readiness/runtime/host, grants and secret policy
   must qualify. Check capacity before physical encrypted input IO. Publish and
   verify the actual bounded canonical input through native custody/ledger.
7. Capture bounded full native authority/provenance before callbacks and compare
   afterward: trigger/secret envelopes as SQL-only hashes, current configuration,
   project/function/deletion/epoch/deployment/artifact/runtime, object/charge,
   quota and unsettled reservations. Permit only the specified native input-byte
   ledger delta. Recheck current qualification/deadline after external IO.
8. Commit delivery, encrypted input charge, execution/job/reservation, rates and
   sanitized IDs/digests audit atomically. A late failure rolls back logical
   changes; physical orphan accounting remains honest and separately qualified.
   Only successful commit produces accepted:true. This is durable queue
   acceptance, not execution success or exactly-once external effects.

## Immutable HTTP producer proof and replay matrix

QA's documentation findings D01-D03 are implementation dependencies, not waived
checks. The schedule-only v1 delivery proof cannot authorize signed_http. H01
needs a distinct producer schema, explicit native proof writer and corresponding
consumer dispatch. The schema/SQL storage release must be coordinated with root
and result_delivery; this document does not assign a migration namespace or
declare an existing schedule proof to have new semantics.

The immutable HTTP proof must bind producer kind/schema, project/environment/
function, trigger ID/revision and complete pinned trigger snapshot, event and
delivery IDs, exact raw-body SHA, and separately the canonical full SignedEvent
input SHA/length plus verified dedicated input MAC/key ID and actual encrypted
input object/charge identity. Raw SHA is the authenticated deduplication digest;
canonical SHA is the worker's plaintext input-integrity digest. Neither can
replace the other. Bind original HMAC-secret ID/version/reference revision,
wrapping-key and HTTP-use-policy identity, deployment/configuration/epoch and
deadline, execution/job/reservation identity and current qualified producer
authority. No plaintext secret, input or encrypted envelope is copied into proof
metadata; use bounded identities and SQL-only envelope hashes where necessary.

Only the actual new admission writer may create the proof in the SAME transaction
that creates the new delivery, input custody charge and execution graph. A recent
timestamp, zero attempts or absence of a lease does not prove fresh creation.
Never adopt a legacy pristine queued/admitted execution or fill in its missing
proof retrospectively. A proofless admitted link remains unknown and unavailable,
not accepted or republished. Native proof immutability/ancestry and qualified
consumer checks need explicit implementation and independent verification.

Conservative proposed replay decisions for implementation review:

| Current request and retained delivery | Decision |
| --- | --- |
| Current HMAC/window/key policy valid, exact same raw SHA, matching immutable proof and current qualified revision/secret/reference/epoch | Ack accepted:true, no new input/execution/rate-admission debit. The separate pre-auth attempt token is still consumed. |
| Different raw SHA under same trigger/event | Conflict, no second execution, even if canonical JSON happens to be equal. |
| Stale/invalid signature or timestamp, revoked/purged secret, missing current HTTP-use key policy | Deny current authentication/authority; historical acceptance cannot bypass it. |
| Trigger disabled/deleted, project/function unavailable or native deletion fence | Deny; no replay can reactivate the function or trigger. |
| Secret rotation/reference, trigger revision or policy epoch differs from retained proof | No automatic proof rewrite or new execution. Require exact current-scope qualification; mismatch fails closed. A newly signed raw body alone does not adopt an old proof. |
| Missing/inconsistent proof, incomplete admission or unknown prior ancestry | Unavailable; no false accepted:true, guessed repair or blind resend. |

This matrix preserves approved authenticated duplicate Ack semantics without
turning key rotation, revision or epoch changes into implicit authorization.
Exact canonical error-code mapping follows the approved H01 errors; any intended
legitimate cross-revision replay relaxation needs an explicit reviewed contract,
not an implementation guess. Result_delivery and QA were notified of this
separate producer-proof dependency during the documentation freeze.

## Ownership, release dependencies and verification

Own new `httpingress/native*.go`, `custody/http_ingress*.go`,
`triggers/http_*.go`, `execution/trigger_http_*.go`, their new tests and this
document/evidence after root releases the freeze. The narrowly approved existing
signature limit/boundary tests need explicit source release. Frozen nine
schedule files, root main/control route composition and worker API stay held.
`triggers.Store.qualified` currently always denies signed_http enablement; root
must later release an exact branch with explicit HTTP qualification/composite
admission, never replace that deny with constructor presence. Actual providers,
transport budgets and public route registration are activation prerequisites.

After release, scoped functional tests will cover exact raw HMAC/320 KiB and
canonical256 KiB/depth boundaries, native encrypted tenant-secret policy and
rotation/revocation, attempt concurrency/expiry/relabel/failed-auth consumption,
same-body replay versus changed-body conflict, concurrent single admission,
complete AES/input/ledger/graph atomicity, late callback mutation rollback,
missing qualification/budgets and unchanged schedule/application behavior.
Use owned disposable PG, trusted static bytes and explicit simulated host/
producer qualifiers. No tests, servers or runtime/provider calls were run for
this preparation. Independent review and actual activation remain open.

Unknown historical verification restrictions remain unresolved. Nativeassembly
verification is separately blocked and is neither inspected nor retried by this
work; no whole-backend test invocation is part of this plan.

Source references: `SUPERSO_FUNCTIONS_RESEARCH/09_API_ENDPOINTS_CONTRACT.md`
H01/common limits and `SUPERSO_FUNCTIONS_RESEARCH/openapi.functions.proposed.json`;
`httpingress/signature.go`; `security/vault.go` codec; `logpolicy/authority.go` and
`workersecrets/store.go` native unwrap pattern; `broker/realtime_rate.go` and
`ownerrate/ownerrate.go` internal-counter patterns; `triggers/native_admission.go`,
`triggers/NATIVE_ADMISSION_DESIGN.md`, `execution/trigger_contract.go`,
`execution/trigger_native.go`, `custody/trigger_input.go`; and
`control/build_http.go`/`backend/cmd/api/main.go` transport composition.
