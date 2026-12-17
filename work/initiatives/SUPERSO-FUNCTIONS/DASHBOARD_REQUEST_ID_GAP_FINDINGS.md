# Dashboard request-ID contract investigation

Source-only candidate findings, 2026-12-12; build_recovery. No implementation,
test, browser retry, SDK edit, provider/API process, shared DB or Production action.
No undelivered Media proposal was reconstructed. Frozen dashboard source remains
unchanged. Root's exact source/test release is required before implementation.

## Supported current sources

| Source | Verified behavior |
| --- | --- |
| frontend/src/services/api.ts | ApiError currently has message/code/status only; the Axios error interceptor converts structured error, string error and validation failures into it. It discards optional error.details. Unknown/non-Axios/network failures remain their original error. Existing401/403 events clear/expire session or request password change as appropriate. |
| frontend/src/types/admin.types.ts | ErrorDetail currently models code, message and retry_after; no details/request-ID type. ApiResponse mirrors the shared envelope. |
| backend/pkg/response/response.go | ErrorDetail has optional details map. CodedErrorWithDetails/AuthErrorWithDetails may emit it. No top-level response.request_id or error.request_id field exists in this standard envelope. Ordinary CodedError emits only code/message. |
| backend/internal/modules/database/errcontext/errcontext.go | WithRequestID reuses inbound X-Request-Id if present, otherwise generates a backend UUID; stores db_request_id in locals and echoes X-Request-Id. Build copies that actual value into error.details.request_id. Because inbound IDs are reused without a UUID check, the existing general Database producer does not guarantee UUID-only identifiers. |
| Database admin and SDK route registration | WithRequestID is installed on the Database groups only. The comments explicitly state other modules do not receive it from that installation. This is existing wire behavior, not a new header proposal. |
| Functions control/http.go | Inspected httpError calls response.CodedError; it does not create details/request IDs. The inspected Functions route registration does not install the Database middleware. Main/middleware targeted inspection found no global request-ID middleware. This is a scoped source finding; no proxy/Production configuration was inspected or assumed. |
| Canonical Functions ErrorEnvelope | Optional error.details.request_id exists with UUID format, alongside optional field/reason. It is an allowed optional field, not proof current Functions handlers populate it. Audit records' request_id and worker claim_request_id have different semantics and are not error correlation fallbacks. |
| backend/cmd/api/cors.go | Current dashboard/SDK cors.Config has no ExposeHeaders entry. X-Request-Id is not a browser-safelisted response header, so cross-origin browser JavaScript cannot assume it is readable. Same-origin or an independently configured proxy may differ; neither was tested. Body error.details is independent of response-header exposure. |

The accepted dashboard review records a shared request-ID gap and deliberately
leaves it outside its six-file frozen closure. Its mocked DOM checks are not
evidence that an HTTP correlation ID exists or is exposed to an actual browser.

## Smallest supported frontend change, proposed for release

Add optional preservation of the EXISTING diagnostic source:
`error.details.request_id`, with an optional actually visible X-Request-Id
response-header fallback. A proposed `ApiError.requestId?: string` is an in-memory
typed projection of that existing wire value, not a new wire field or generated
identifier. Existing three-argument constructor calls remain valid; message,
code, status, error class and auth/session events retain their behavior.

Do not read response.request_id, error.request_id, audit rows, operation IDs,
request config/header values, URL IDs or browser-generated UUIDs as substitutes.
No ID is available when no supported actual response source is present. Do not
append a fabricated “unknown” ID to an error or automatically alter its message.

Root decisions requested before code:

1. Approve the optional local ApiError property and additive ErrorDetail.details
   type, preserving only request-ID metadata rather than copying/dumping the
   entire details map (which can contain user/project/document context).
2. Approve a defensive display/extraction bound distinct from the existing wire:
   nonempty string, at most128 UTF-8 bytes, no Cc/Cf/Zl/Zp; preserve accepted bytes
   exactly, otherwise omit. Do not require all existing Database IDs to be UUIDs,
   trim/truncate, normalize, parse credentials or invent a new identifier alphabet.
   Treat the ID as a diagnostic label, never authentication/authorization proof.
3. Suggested source rule: use a valid body details ID; use a valid actual response
   header when body ID is absent/invalid; omit on two different valid sources
   rather than guessing a correlation. Reject arrays/ambiguous multi-values and
   malformed objects. Handle AxiosHeaders and case-insensitive plain header maps
   without reading outgoing headers. Precedence/mismatch behavior is a new local
   extraction decision and must be recorded, not claimed as existing backend law.

For recognized string/validation envelope branches, only a valid visible header
can supply an ID. For unrecognized envelopes or no response, preserve the original
Axios/network/timeout/cancellation error path; do not wrap it just to manufacture
metadata. Success responses and existing sdkEndpoint/base/auth configuration
stay compatible.

## Exact proposed disjoint ownership

| Proposed scope after root release | Files |
| --- | --- |
| Shared frontend transport author | frontend/src/services/api.ts: optional ApiError property/constructor argument plus bounded extraction at existing recognized-error creation sites. No request mutation or outgoing correlation generation. |
| Same author, shared type release | frontend/src/types/admin.types.ts: optional details shape mirroring the EXISTING backend map. No changed response data/business DTO or new server field. |
| Same author, new isolated tests | NEW frontend/tests/api-client/request-id.test.mjs: in-memory Axios adapter errors, existing local bundler/dependencies, no server/listener/browser/network/install. Reuse existing token/event fixture conventions without editing frozen Functions UI tests. |
| Root later decision, not this release | Any generic/Functions backend correlation producer, CORS header exposure and actual UI rendering require separately named files/contract review. No edits to backend/pkg/response, Database middleware, main/CORS or six frozen dashboard files are requested as part of the minimal transport slice. |

The local compatibility register records these shared transport/type surfaces as
overlapping the parallel workstream. The other session checkpoint is not supplied;
no other worktree, source, process, credentials or database was accessed. Root
must coordinate its verified checkpoint and exact ownership before merging the
shared delta. A clean local Git status for these inspected shared files is not
proof that another workstream has no changes.

## Proposed permitted tests after exact source release

Use synthetic in-memory responses through a public Axios adapter seam; do not
run the current loopback-server api-client fixture unless root separately includes
it. Cover body-only/header-only/same ID/mismatched ID, case variants/AxiosHeaders,
missing/empty/oversize/control/bidi/non-string/array metadata, no source fallback
from outgoing request, string-error/array-validation/map-validation compatibility,
unchanged message/code/status/instance, success passthrough, unknown envelope and
network/timeout/cancel identity, and unchanged401/login/403/password-change event
semantics. Include old three-argument ApiError calls. No raw body/header/details
logging; test IDs are static synthetic labels. Root can separately release the
shared typecheck using existing dependencies and owned build-info/output paths.

An optional frontend transport property does not make request IDs universal or
visible in Functions UI. Current Functions errors have no emitted correlation
source, cross-origin header access is unqualified and the frozen error component
does not gain a rendering change from this investigation. Closing that full
workflow needs a separately approved backend producer/header/body policy and UI
release, plus independently permitted tests. Actual browser acceptance remains
blocked/unverified and is not retried.
