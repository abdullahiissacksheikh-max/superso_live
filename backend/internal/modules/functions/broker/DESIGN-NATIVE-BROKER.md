# Native broker design — root review required before source changes

Status: direction approved by root; implemented candidate awaits independent review. Owner: result_delivery. Existing
`broker/database.go` and shared engine/private-server source remain frozen.
This design does not authorize production, providers, tenant/guest execution or
reproduction of the unidentified prior restricted verification.

## Canonical contract

W12: `POST /internal/v1/functions/jobs/{jobId}/capability`, exact JSON LeaseProof
`lease_token`, `generation`, `lease_id`. Execution-supervisor mTLS only. Response
Capability contains only `token`, `expires_at`, `policy_epoch`.

W09: `POST /internal/v1/functions/broker/call`, execution-supervisor mTLS plus
exactly one `Authorization: Bearer <execution capability>`. BrokerCall has exactly
`execution_id`, `execution_attempt_id`, `lease_generation`, `operation_id`,
`service`, `action`, `resource`, `input`. BrokerResult contains `operation_id` and
`output`. No body/header field is invented for a raw lease token. Initial native
implementation dispatches only the four already guarded database document
get/create/update/delete actions. Storage/realtime and other service adapters
remain unavailable until their actual native guarded contracts are implemented.

Bounds from chapters14/25: capability lifetime <=60seconds and never beyond
current physical lease/execution deadline; broker request frame <=64KiB, output
<=256KiB; max8 outstanding and100 cumulative calls per execution, intersected
with every narrower current grant's max_calls. No privileged JWT/API/provider
credential is issued; the untrusted function sees a local handle, not the token.

## Capability identity and current checks

Use dedicated fixed Ed25519 signing and a distinct non-JWT versioned token domain.
Bind issuer allowlist, audience `superso-functions-broker`, signing key ID,
original worker UUID/pool/certificate, project/environment/function/deployment/
configuration, execution/attempt/job/physical lease/generation/policy epoch,
original actor and real application subject (empty owner subject is preserved),
immutable current grant/policy identity and bounded limits. Bind canonical grant
layer digests rather than an unbounded full grant set in the token. A mandatory
current signer/retained-key policy verifies key authorization on issuance and
verification; unknown/nil/typed-nil/revoked providers fail closed. No W11 release
or log-capture authority is substituted for broker qualification.

Every call derives authority from the signed token and native current SQL/host/
actor/policy qualification. Current config grants are intersected with project,
environment, admitted and current policy ceilings through the existing
`security.Authorize`; missing layers deny. Caller-mode requires the original
real current application subject; manual owner calls never invent one.

**Decision A — native authority seam:** canonical W09 has no LeaseProof. Existing
`WithAuthority` and `WithObjectAuthority` require a random lease token. Preferred
root-owned `WithCapabilityAuthority` accepts an already cryptographically
verified, exact capability binding and re-resolves original current native
worker/job/lease/generation/epoch/attempt/configuration before and after its TX.
Do not copy the raw original lease token into a signed capability and do not
reimplement/decode the private engine replay envelope in broker code. Root may
choose another explicit native seam; broker cannot invent a wire proof field.

## Durable effect admission and lock order

Reuse the engine's ordered project/quota-before-resource/lease native authority.
Use a <=1second child context for W12 issuance and logical W09 admission. Use the
root's <=10second custody authority only for bounded encrypted result settlement,
with the effective operation/lease/deadline context still a hard upper bound.
No native Core transaction/project/quota/job lock remains held while calling
Rules or the domain Documents service through their separate connection pools.

A logical intent TX validates current capability, actor, full grants, stable
resource/action/input shape/hash, exact prior-operation binding, call/outstanding
budgets and durable response hold, then inserts `functions_service_operations`
`pending`. It commits before domain I/O. This commit is the explicit initiation
boundary: cancellation after initiation can leave an already initiated external
operation uncertain. No promise of atomic cancellation across separate domain
transactions is made. The trusted dispatcher checks the live native fence again
immediately before dispatch; failure after intent commit never causes resend.

The frozen `Database.Call` still runs its preflight `security.Authorize` and uses
its OperationGuard callback. Only that callback may invoke Rules.EnsureDefault /
Rules.Evaluate and then native Documents with stable project/collection/doc IDs.
No raw SQL/document repository bypass is introduced. Rule initialization itself
can mutate domain state, so any callback error after initiation is conservative
uncertainty unless the native adapter supplies certified no-effect evidence.

Same `(execution_id, operation_id)` and exact stable configuration/actor/service/
action/normalized resource/input hash replay a known stored safe projection only.
The original attempt remains audit only; fingerprint excludes attempt/generation/capability nonce. Conflicting input/target/actor denies. A pending/crashed/uncertain row never invokes
the callback again, including a crash between intent commit and domain invocation.
Known success is persisted with actual encrypted result custody and logical
accounting in a fenced settlement TX; no plaintext is stored in SQL/cache/audit.
If custody, authority or commit fails after domain I/O, preserve the durable
intent/hold and report uncertainty; trusted reconciliation is a separate gate.
Expired/revoked capabilities never authorize replay data without current rights.

## Durable response budget gap requiring decision

`execution-reservation/1` reserves only256KiB terminal output plus1MiB log bytes
per attempt. It does not reserve up to100 broker outputs of256KiB. Existing
`functions_service_operations` has no hold state/budget metadata. Existing
`Ledger.ReserveDirect` returns a process-local TX handle that cannot safely cross
the required intent-commit/domain-I/O boundary.

**Decision B:** add a root-owned durable per-operation response hold/accounting
primitive (likely an additive private migration/table or explicit operation hold
fields) and actual encrypted result publisher/reader, or explicitly revise and
pin the execution reservation profile with a separate broker response budget.
No stealing terminal/log bytes, plaintext SQL result, fake object placeholder,
second guessed charge or misuse of expiring request-idempotency rows as permanent
quota authority is acceptable. Unknown legacy holds must fail closed. Physical
cipher/orphan holds remain separate from logical response reservation accounting.

A qualified native response-custody seam must reserve its maximum response hold
in intent TX, publish/authenticate exact finite <=256KiB bytes and charge/release
unused hold exactly once in the settlement TX, and read authenticated known
result objects for replay. Pending/uncertain holds require actual reconciliation;
expiry is not evidence of erasure or safe resend.

**Decision C:** current terminal settlement resets attempt side_effect_state
from Finish. Persisted uncertain/pending broker operations must prevent a later
worker success from silently erasing uncertainty; root-owned native terminal/
recovery integration must preserve honest uncertain/dead-letter handling.

## Evidence and ownership

New broker capability/runtime/operations source/tests and private broker HTTP
source/tests only after root design approval. Root supplies/owns shared native
capability authority, accounting/migration/custody and terminal/registry deltas.
Tests use actual dedicated Ed25519/AEAD and owned disposable PostgreSQL where
available, with explicit fake host/current-key/qualification and nonbillable
native-domain adapters. No complete runtime/platform/release claim follows.

## Appendix: native Storage and Realtime binding for the next software wave

DOC-BROKER-FIRST-RELEASE-NATIVE-BINDING: pending → in-progress static contract mapping during the root-owned combined candidate source freeze. This appendix changes documentation only. No Go, SQL, tests, SDK, runtime assembly, provider, credential or operational state was changed or called. It records dependency ownership and remaining implementation requirements; it does not enable either adapter. Canonical14's exact action/projection table, canonical24's integration map and current security.ParseAction/Authorize remain the authority. Independent adapter review and same-candidate verification follow implementation.

### Shared W09/W12 authority and operation boundary

Both actions must reuse the existing original-peer/certificate execution-only capability fence, native current project/environment/function/deployment/configuration/epoch/lease/attempt and real application-subject checks, current dedicated capability/fingerprint key policy, canonical configuration integrity and explicit project/environment/admitted/current grant intersection. A retained service-mode grant is not an application SDK key, owner session or invented end-user. Application callers still reauthorize the real original key/subject even when the allowed domain action uses service mode. Owner callers retain owner identity; no caller subject is synthesized. Storage/Realtime caller-mode grants are rejected by current security.Authorize; current unqualified trigger actors remain rejected by native broker and W11.

The current normalized resource/action parser already allows exactly storage.file.metadata and realtime.channel.publish in addition to the four database actions. It rejects mismatched service/resource shape, unknown actions, wildcards, ambiguous path encodings and reserved Realtime channels. A channel is one normalized URI segment; slash-containing names are outside this approved resource grammar. Normalization must happen before grant matching, stable operation hashing and native dispatch, so encoded reserved prefixes cannot evade restrictions. Storage UUIDs must be nonnil. No SDK route or HTTP handler is invoked from the broker.

Each canonical input and safe projected output must fit effective positive MaxBytes from EVERY authority layer; zero means no allowance. Intersect with operator request64KiB, response256KiB and existing total W09 framing limits, including the output envelope. Enforce cumulative calls<=100/execution, outstanding<=8 and exact durable per-operation response storage hold. No Realtime legacy unlimited setting or empty Storage input can bypass these broker limits. Native service-specific tighter settings must also apply; absent or failed mandatory policy lookup denies.

Reuse the existing stable operation fingerprint over execution/configuration/actor/service/action/normalized resource/canonical UseNumber input. Attempt/generation/capability nonce remain current authorization and initiation audit, not semantic request identity. Commit native pending intent and direct response hold before domain IO, release Core project/quota/physical locks, then recheck the current native fence immediately before dispatch. Native domain services use their own pools; never call them while holding Core locks. Pending/uncertain operations never redispatch. After IO, canonical projection is encrypted and settled only under current authority, then full current actual configuration/actor/policy and immutable scope are rechecked after every fingerprint/key/cipher/receipt callback. The independently reproduced BRH01/BRH02/BR02/BR03 regressions remain mandatory for these new paths.

Known replay returns the original authenticated encrypted safe projection only after current resource/service authorization, not a fresh domain result. Changed resource/input/actor conflicts. Missing known custody or uncertain initiation never causes automatic retry. Even read-only Storage metadata uses this conservative durable state machine; no inference that an unknown operation is safe to reissue is introduced here.

### storage.file.metadata

Approved contract: resource storage/files/{fileUUID}; input exactly {}; output exactly {id:UUID,name:string,size_bytes:integer,mime_type:string}. Extra input fields, nonobjects and nonempty objects deny before a native call. The output ID must equal the normalized requested ID, size must be nonnegative and correctly represented, strings must be valid UTF-8, and the complete projected serialized result must fit the effective byte/envelope bounds. Do not serialize a native response wholesale.

| Dependency / owner | Actual current interface and behavior | Required Functions binding / remaining gap |
|---|---|---|
| Native Storage service owner | backend/internal/modules/storage/service/storage_service.go, storageservice.StorageServices.GetFile(ctx context.Context,id,projectID uuid.UUID) (*storagedto.FileResponse,error) | Reuse the existing native read after exact file grant/current broker authority. It calls repository metadata only; it does not invoke loadProvider, decrypt provider configuration, sign a URL, download file bytes or call Cloudinary/S3/local provider. Those methods are not broker capabilities. |
| Native Storage repository owner | backend/internal/modules/storage/repository/storage_repository.go, StorageRepository.GetFileByID(ctx,id,projectID); implementation filters storage_files by id/project_id and is_deleted=FALSE | Confirms file tenant and current nondeleted status. Service errors collapse to ErrFileNotFound; do not leak database/raw provider messages or claim a failure proves no prior operation. No direct repository/raw SQL read replaces the guarded service action. |
| Native Storage bucket policy owner | StorageServices.GetBucket(ctx,id,projectID) (*storagedto.BucketResponse,error), same service file, backed by GetBucketByID | Required additional project/bucket/file ancestry check. GetFile does NOT join the bucket or enforce active bucket status. storage_files.bucket_id and project_id have independent FKs in migrations/001_storage_schema.sql, so a file row alone is not proof the bucket belongs to that project. A narrow guarded composition must verify returned file ProjectID/BucketID against the actual same-project usable bucket, with current deletion/visibility policy explicit. It is not implemented by the existing GetFile path. |
| Storage DTO/projection owner | backend/internal/modules/storage/dto/dto.go, FileResponse and FileToResponse | Native response additionally contains project/bucket IDs, path, checksum, provider/provider_id/provider_url, CDN/thumbnail URLs, metadata, tags, uploaded_by and sdk_user_id. Broker constructs only the four approved fields and drops all others before output/logging/custody. Current native FileToResponse also decodes Metadata; a bounded native metadata-only projection seam may be needed to avoid materializing unrelated unbounded metadata before the Functions cap. |
| Native SDK read boundary (compatibility evidence only) | backend/internal/modules/storage/sdk/routes/sdk_storage_routes.go mounts GET /v1/storage/files/:fileId with APIKeyMiddleware(read); SDKStorageHandler.GetFile in sdk/handler/sdk_storage_handler.go calls GetFile | Current metadata read has no storage.write/storage.manage or user ownership-rule check. These policies protect writes/management and must not be silently repurposed as metadata-read rules. Canonical14 permits service-mode exact-file grants; caller-mode remains unavailable until equivalent actual user-resource policy is approved. Never forward the app key, fabricate a trusted-server flag or copy sdk_user_id from an owner. |

Storage file/bucket tables are project-scoped and contain no environment column. Functions must bind their existing project to the current native environment before/after IO; it must not invent a Storage environment field, infer one from provider configuration or broaden access across isolated stage databases. Current nondeleted file/current bucket authorization must be rechecked for known replay, even though returned content remains the original stored projection. Native GetFile itself has no provider side effect, but intent-commit/custody/authority failure is still represented conservatively under the shared ledger. Actual upload/delete/signing/token/provider adapters remain unavailable and outside this action.

The next author scope is a new Functions Storage adapter plus exact injected native service interface/composition. Storage service/repository/DTO changes, if needed for atomic ancestry or bounded metadata-only retrieval, require that owner's explicit narrow agreement and unchanged legacy storage read/upload/token regression. Neither the parser allowlist nor this appendix satisfies those guards.

### realtime.channel.publish

Approved contract: resource realtime/channels/{channel}; input exactly {event:string<=100,data:finiteJSON}; output exactly {accepted:true}. Channel comes only from the normalized resource, not from input. Require a nonempty event and the exact finite JSON value for data (explicit null is a value); reject missing/unknown fields, duplicate keys, trailing data and excessive depth before dispatch. Canonical input/output byte caps apply independently. Native aliases and additional BroadcastRequest fields are not exposed.

| Dependency / owner | Actual current interface and behavior | Required Functions binding / remaining gap |
|---|---|---|
| Native Realtime service owner | backend/internal/modules/realtime/service/realtime_service.go, (*RealtimeServices).Broadcast(projectID uuid.UUID,req *dto.BroadcastRequest), no result/context | Reuse the native service dispatch with exactly channel/event/data after explicit service-mode grants and current service/channel/size/rate policy. It fills native ActorType=server in engine.BroadcastRequest. This is a service-originated publish, not an impersonated application subject or subscriber. No database/media publisher method is exposed. |
| Native SDK reserved-channel guard owner | backend/internal/modules/realtime/handler/admin_handler.go, (*AdminHandler).SDKPublish | Existing handler rejects channel prefixes database: and media.; security.ParseAction already enforces the same reserved prefixes after normalization. Retain both rules in the new guarded native composition. SDK routes sdk/routes/sdk_realtime_routes.go use write-key plus optional real user JWT; they do not supply a Functions capability or a generic channel ownership-rule contract. Handler invocation/middleware impersonation is forbidden. |
| Native Realtime DTO owner | backend/internal/modules/realtime/dto/realtime_dto.go, BroadcastRequest {Channel string,Event string,Data interface{}} | Adapter decodes bounded canonical data with UseNumber before constructing the native DTO, preserving finite JSON semantics. No publisher identity, credentials, host address or raw passthrough object is accepted. |
| Native Realtime settings/policy owner | service.RealtimeServices.GetSettings(ctx,projectID) (*model.RealtimeSettings,error); repository.RealtimeRepository.GetSettings(ctx,projectID); model/realtime.go | Enabled, BroadcastEnabled, MaxMessageSizeKB and RateLimitPerSec exist. Broadcast does not itself enforce these settings. Service GetSettings bootstraps defaults with a write when absent, and IsEnabled deliberately returns true on lookup error. Neither convenience behavior is a fail-closed broker policy. A qualified current native policy seam must read explicit settings/current project/channel authority, enforce tighter limits and deny missing/failed mandatory policy; Core-dependent checks must use the caller TX rather than another connection behind Core locks. No general publisher ACL can be inferred from stored channel visibility or a subscriber record. |
| Native Hub queue owner | backend/internal/modules/realtime/engine/hub.go, (*Hub).Broadcast(req BroadcastRequest), no result | Nonblocking send to h.broadcast; on a full queue it logs and silently drops. Therefore current Broadcast return cannot prove queue acceptance, persistence or subscriber delivery. The approved accepted:true needs an explicit narrow native enqueue/acceptance outcome contract, retaining transient semantics and unchanged legacy socket behavior. A zero-subscriber accepted enqueue still does not prove anyone received data. This contract is currently missing. |
| Native usage/audit owner | service.RealtimeServices.TrackBroadcast(projectID uuid.UUID), no result; repository.IncrementUsage | TrackBroadcast uses context.Background, increments total_broadcasts and logs errors without returning them. It is separate from enqueue and cannot be atomically equated with successful delivery. Future guarded composition must retain native usage semantics, bound/cancel its work through an approved native seam and specify whether accepted enqueue plus failed usage is conservatively uncertain. No made-up flush/usage success is permitted. |

The existing memory Hub is not a durable producer/outbox and has no stable downstream operation-ID deduplication. Dispatch is outside the Core metadata transaction. A crash after enqueue but before encrypted result settlement, or unknown enqueue outcome, remains pending/uncertain with NO automatic republish; marking the Functions ledger succeeded would only establish the explicitly known transient acceptance outcome. It would never establish durable delivery. Later durable publish/outbox requires a separate native contract and cannot be inferred from the existing offline-queue setting.

Project/environment authority remains the current Functions native project fence; rt_settings, stored channels and Hub subscriptions are project-scoped rather than independently environment-tagged. Real application subject stays in native broker authorization/audit where present; service-mode Publish does not manufacture a user or inherit broad privileges. Effective positive broker byte/call/storage caps remain mandatory even when native RateLimitPerSec=0 means unlimited in legacy Realtime. Native realtime limits/channel guards and current kill switches must be checked before dispatch and before known-result exposure; missing positive Functions grant bytes never means unlimited.

The next author scope is a new Functions Realtime adapter plus a narrow native guarded dispatch/settings/acceptance seam agreed with the Realtime owner. No edits to Hub, settings defaults, SDK routes, service signatures or source assembly are authorized by this documentation. In particular, the approved action name alone is insufficient to enable a void silent-drop broadcaster as a verified acceptance provider.

### Later-service inventory: no new broker methods approved

Canonical14 explicitly leaves Auth/Media/Notifications/Payment/AI outside the current ParseAction allowlist. The following are static dependency pointers, not approved wire action names or forwarding APIs. Exact request/resource/result schemas, current native guards, budget reservations, idempotency and safe projections must be approved before code or enablement. Unknown service/action strings continue CAPABILITY_UNAVAILABLE.

| Service | Existing native dependency evidence | Approved later intent and missing contract |
|---|---|---|
| Authentication | extauth/service/user_service.go UserService.GetByID(ctx,id,projectID) returns *AuthUser; canonical24 extauth routes/user/JWT policy boundaries | Canonical14 mentions metadata lookup for a bound real subject and separately reviewed invitation administration. No exact Functions action/schema/projection is approved; raw AuthUser must never be serialized (password/session/OTP/provider/signing data excluded). Native user-policy checks and subject→user identity mapping require an explicit guarded adapter. |
| Media | canonical24 points to media/api/routes.go, service/bus.go and main SFU/sweeper integration | Metadata lifecycle only is a later producer direction. No approved Functions operation or raw track/session management forwarding exists. Preserve native session/participant checks; transient/dropping bus is not durable event proof; do not reuse SFU workers for Functions. |
| Notifications | notification/service/notification_service.go NotificationServices.Send(ctx,projectID,SendNotificationRequest), StartQueueWorker and StartScheduleRunner | Names are existing service entry points, not approved broker actions. Later approved template/channel/recipient schema, policy and prepaid/credit/provider guard contract remain absent. Provider submission and delivery differ; uncertain effects never resend. Notification worker/scheduler cannot become Functions workers. No live delivery or paid call is permitted. |
| Payments / Stripe | canonical24 payment/routes/payment_routes.go, payment/service/payment_service.go and existing Stripe wiring | Only a later verified signed-provider event bridge and explicitly gated action are envisaged. No charge/refund/action schema is approved. Preserve gateway scopes, amounts/currency, webhook verification, stable downstream payment keys and manual uncertainty reconciliation; never expose provider credentials or invent a payment forwarding method. |
| AI | ai/service/service.go AIService and existing Chat(ctx,projectID,ChatRequest,ipAddress,appVersion), canonical24 admin/SDK routes | Later model/provider/token/cost policy and metadata-only usage/completion outbox require an exact approved action/projection and native budget contract. Chat is not a broker API. Prompts/output stay excluded from events by default; provider outcome uncertainty and usage failures remain honest, with no automatic paid retry or provider keys in guests. |

Static reading only. The still-unresolved historical terminal restriction was not reproduced or bypassed. Actual real-provider, runtime, stage, independent review and owner promotion gates remain separate from this appendix.
