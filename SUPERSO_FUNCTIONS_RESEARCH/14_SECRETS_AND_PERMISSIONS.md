# Secrets and service permissions

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Existing versus required
E09 only supports general hierarchy and special users:admin; E11 is a useful dedicated-key AEAD pattern. E20/E21 JWT-derived provider credential encryption must not be copied into new Functions secrets. No generic execution identity or service-wide Functions capability validator is verified.

Create a new execution principal signed with a dedicated rotating issuer, audience `superso-functions-broker`, issuer allowlist, project/function/deployment/execution/attempt/lease fence/environment/config revision/policy epoch/allowed actions and resources; <=60s lifetime, never past lease/deadline. Broker online-validates current lease, policy epoch, project active state and cancellation before every action. Token stays in supervisor/broker channel; untrusted function sees only a local capability handle, whose requests are bound by supervisor identity. It can exercise granted actions but cannot widen them. Never impersonate a dashboard admin or reuse a tenant's API key/JWT.

## Permission intersection
Effective grant = owner-approved function config ∩ project ceiling ∩ environment ceiling ∩ admitted deployment snapshot ∩ current policy. Optional caller delegation further intersects caller privileges; never default to caller's entire authority. Manual dashboard execution records an owner actor and never invents an end-user subject. It may use explicitly approved service-mode grants; caller-mode actions without a real application subject are denied ACTOR_CONTEXT_REQUIRED. Test delegated-user behavior through the application invoke API with an actual subject token. M21 drafts do not change live authority. At M27 activation, grant reductions increment the policy epoch and cancel affected old executions; additions apply to new admissions only. Emergency M04 disable or M53 secret revoke immediately fences running authority. There is no hidden immediate-edit grant endpoint. First release supports narrow database/storage/realtime actions only after broker adapters prove equivalent service-level policy; other adapters are later and disabled by default.

| Service | Proposed scoped broker operations | Mandatory limits / release condition |
|---|---|---|
| Authentication | metadata lookup for bound subject; later invite administration | Never passwords, sessions, OTP or signing keys; no users:admin by inheritance; owner-only elevated review |
| Database | named collection/document read/write with row/rule context | Apply existing rules plus broker ceilings; distinguish caller-delegated from explicit service principal; no SQL or DB connection |
| Realtime | publish to approved project channels | Message size/rate caps; no durable-event guarantee without outbox |
| Media | approved session metadata; later narrowly scoped actions | No raw track/network or unrestricted participant moderation |
| Storage | named bucket/prefix read/write via gateway | Object size/type caps; scoped expiring handles; no provider key or arbitrary path |
| Notifications | approved template/channel recipients | Daily/send caps; prepaid credit admission and provider gates retained; no bypass via worker |
| Payment | later specific operation on approved gateway | Paid action disabled in v1; explicit owner enablement, amount/currency cap, stable downstream idempotency |
| AI | later approved model request | Token/cost/time budget, provider policy retained; prompt logging opt-in; no API provider key |

Permission schema: array `{service,actions:[string],resources:[string],mode:"service"|"caller",max_calls:100}`, deny unknown services/actions/wildcard resources in initial release. `functions:invoke` is proposed exact key scope; `functions:read-execution` allows only subject/key-owned execution access, not owner logs. Require legacy write/read alongside exact scopes; legacy users:admin does not imply either. Internal broker actions do not use external key hierarchy. API key validator/UI/types/policy must all be extended in a later mission with backward compatibility tests.

## Secret lifecycle
Propose project-owned encrypted secret vault rows and separately mapped function secret references. Owner uploads value over TLS to write-only secret version API; response metadata never plaintext/ciphertext. Encrypt with dedicated data key and AAD(project,environment,secret_id,version), wrapped by separately managed master key with key_id. Existing API-key AEAD implementation informs approach, but key storage/rotation/backup need an explicit owner decision Q04. Never read repository .env values to populate this design.

Secrets have immutable versions; function config maps reserved-safe name to secret_id+version, not `latest`. Build receives no execution secrets. Runner fetches assigned secret version through trusted resolver after lease and policy checks, writes only named tmpfs 0400 files, injects path references, and zeroes best-effort memory/removes files on kill. No plaintext persisted in builds, artifacts, job payloads, DB audit or logs. Secret redaction is best effort: transformations/encoding may escape it.

Rotation creates new encrypted version, config revision/deployment and validated activation; old version remains only while referenced and not revoked. Emergency revoke immediately increments secret/policy epoch, rejects resolution and broker calls, cancels affected running executions, retires guests; cannot retract bytes already read or external calls already committed. Delete requires no active config references or force-revoke-and-drain, metadata tombstone90d, plaintext/ciphertext purge7d under approved backup policy. Secret value retrieval API deliberately absent. Backups need encryption, access audit, and restore/revocation reconciliation.


## Exact v1 broker action contract
Guest framing/identity injection is in25 and OpenAPI GuestBrokerRequest/BrokerCall. W09 validates current worker pool+lease/fence/project/environment/epoch, action service prefix, resource path and schema, configured grant and caller delegation BEFORE calling any existing service. Resource segments are percent-decoded once, normalized, then reject slash/traversal/control bytes; no wildcard service URLs/SQL.

| Action | Resource | Exact input / output projection | Existing call and required guard |
|---|---|---|---|
| database.document.get | database/collections/{collection}/documents/{docId} | input{};output{id:UUID,doc_id:string,data:finiteJSONobject};no extra owner metadata | Rules.Evaluate(ctx,project,collection,"read",realCallerUID-or-nil) must allow before Document.Get(ctx,project,collection,docId) |
| database.document.create | same | input{data:object};same document projection | Mutating guarded sequence: EnsureDefault only under existing semantics, then Rules.Evaluate("create") fail-closed, then Document.Create with stable docId and caller audit identity; duplicate-risk via broker operation ledger |
| database.document.update | same | input{data:object};same document projection | Rules.Evaluate("update") before Document.Update; existing schema/validation retained |
| database.document.delete | same | input{};output{deleted:true};no hard delete | Rules.Evaluate("delete") before Document.Delete; no Restore/HardDelete exposure |
| storage.file.metadata | storage/files/{fileUUID} | input{};output{id:UUID,name:string,size_bytes:integer,mime_type:string};omit provider URL/tokens/config | StorageServices.GetFile(ctx,fileID,projectID) plus exact file grant; service-mode only initially; caller mode unavailable until equivalent user-resource policy is qualified |
| realtime.channel.publish | realtime/channels/{channel} | input{event:string<=100,data:finiteJSON};output{accepted:true};transient only | Enforce same reserved-channel restrictions as AdminHandler.SDKPublish (database:* and media.* denied), grant+byte/rate bounds; then RealtimeServices.Broadcast+TrackBroadcast; service-mode only initially |

Database source evidence: SDK checkRule in database/sdk/handler/sdk_collection_handler.go calls Rules.Evaluate; DocumentService in service/document_service.go does not enforce that handler rule. Calling domain CRUD directly without the guard is forbidden. Service-mode passes nil subject to existing rule evaluation (not a fake user/admin), still requires explicit service grant and project ceiling; if policy requires a real user it denies. Caller-mode uses actual bound subject and rejects owner-manual/no-subject ACTOR_CONTEXT_REQUIRED. Rule-service errors deny before mutation. Do not invoke HTTP handlers from broker; extract/reuse guarded service sequence with identical legacy fixtures.

All other service/action strings reject CAPABILITY_UNAVAILABLE even if a future grant schema names the service. Auth/media/notification/payment/AI broker actions require separately approved exact schema/action/policy adapters; no user-controlled arbitrary action forwarding. For database mutations, broker operation UUID is stable across retries; service operation record stores request hash and outcome. If domain mutation and broker ledger cannot commit in one shared transaction, mark uncertain after crash and default to no automatic replay rather than claim exactly-once. Realtime publish cannot guarantee subscriber delivery and is not automatically replayed after uncertain outcome.

Successful W09 output must match the action projection above; action error becomes shared sanitized error code. Oversize result fails safely; no provider/internal metadata leaks. Every allowed/denied action has T-REG-service, T-AUTH,T-TENANT,T-RETRY fixtures; denied Rules must prove domain method call count0.

Grant resource matching is exact normalized resource URI, or an explicitly typed database collection prefix `database/collections/{collection}` matching only the `/documents/` boundary of that collection. No regex/glob/unbounded string prefix. Storage metadata and realtime channel grants use exact identifiers in v1. Enforce allowlisted action prefix+service+resource kind together; a valid storage URI cannot be used with database action. Scoped collection write still runs existing database Rules and validation.
