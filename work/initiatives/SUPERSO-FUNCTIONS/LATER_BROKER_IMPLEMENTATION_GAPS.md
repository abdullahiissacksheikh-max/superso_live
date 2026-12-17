# Later broker adapter implementation gaps

2026-12-12; build_recovery; documentation-only source assessment. No product source was changed. No provider/network call, test, server, private
index or external toolkit was used.
The parallel management checkpoint was not supplied and is not reconstructed.

## Exact approved inventory

Canonical14's “Exact v1 broker action contract” approves six actions:

| Action | Current native Functions adapter |
| --- | --- |
| database.document.get | broker/database.go: explicit native Rules read guard then Document.Get |
| database.document.create | broker/database.go: native rules/schema sequence then Document.Create |
| database.document.update | broker/database.go: native rules/schema sequence then Document.Update |
| database.document.delete | broker/database.go: native rules guard then soft Document.Delete |
| storage.file.metadata | broker/storage.go: scoped native metadata, provider URLs/config omitted |
| realtime.channel.publish | broker/realtime.go and realtime_rate.go: native policy, bounded transient queue acceptance and Functions-project rate ceiling |

The first four share one adapter; these are six actions, not six services.
Current source presence/scoped evidence is not actual qualified-worker or full
platform acceptance. Existing grant intersection, current actor/policy and shared
operation/response-hold ledger remain mandatory for all dispatch.

Canonical14 explicitly says ALL other service/action strings reject
CAPABILITY_UNAVAILABLE until exact schema/action/policy adapters are separately
approved. Canonical24 and its broad family table identify later scope, not exact
new action names, resource grammar, input/output DTOs or caller/service semantics.
Therefore no additional *already approved exact action* was found missing from
the six-action implementation inventory. Auth, Media, Notifications, Payment
and AI families remain unimplemented broker capabilities and disabled. This
report does not invent their contracts or relax security.ParseAction.

## Actual reusable native seams and blockers

| Family / later intent | Existing guarded APIs and evidence | Concrete blocker before Functions dispatch |
| --- | --- | --- |
| Auth: bound-subject metadata | auth/service/user_service.go UserService.GetUser(ctx,projectID,developerID,userID) checks project ownership then UserRepository.FindByID. nativeauth/native.go checks the actual application subject's same-project live/non-disabled auth_users row in the supplied transaction. Media's existing UserDirectory.LookupUser projects Auth-owned identity, but is not broker authorization. | GetUser is an owner-management API: supplying the project's owner ID on a function's behalf would impersonate an owner. FindByID itself scopes project/deleted state but is not an actor/grant guard and does not filter disabled users. AuthUserResponse includes contact/provider UID/last IP/arbitrary metadata, so forwarding it wholesale is not approved. Need exact whitelist, real-bound-subject-only rule, resource/action and current-session/subject policy first. Never return passwords/OTP/session/signing material or inherit users:admin. |
| Media: approved session metadata | MediaServices.SessionInProject(ctx,projectID,sessionID) and ParticipantInSession enforce native ancestry. api/middleware.go sessionScope, SDK actor/user and requireHost/self paths supply transport authority; api/handlers_sessions.go sessionDTO selectively reveals join token only to privileged identities. | SessionInProject alone does not authorize disclosure. Whole session/DTO may contain join/invite secrets; caller visibility/membership/removed/disabled semantics and explicit service-mode authority are undefined for Functions. Do not construct AdminActor/SystemActor or use SFU/track/moderation powers. Need exact safe projection and reuse/extract the relevant native guard, not HTTP handler calls. |
| Notifications: approved template/channel recipients | NotificationServices.Send(ctx,projectID,SendNotificationRequest) checks channel/settings, resolves project template/recipients, queues every send, and may immediately process the queue synchronously. smsGate/smsLedger and explicit provider selection protect supported prepaid SMS dispatch. Existing sms_routing_test.go exercises missing-provider/credit refusal without real sends. | Send is potentially billable, not merely queue acceptance. No Functions operation-ID parameter/dedup contract is defined for this generic request. Need approved template/recipient/resource grammar, positive daily/send/bytes caps, current template/channel/provider/credit policy and durable correlation to the native queue before dispatch. Preserve native credit reservation/reconciliation; uncertain submit cannot be sent again automatically. Do not repurpose the notification worker as a Functions engine or bypass guards by calling a provider directly. |
| Payment: specific approved-gateway operation | PaymentService.Purchase/Preauthorize/HPPPurchase etc. load scoped gateway, validate amount/currency and reserveOriginal before provider calls. payment_security.go preserves pending/timeout/unknown reference outcomes and reconciliation; NewWithURLValidator and existing httptest fixtures offer a controlled local-only client seam. GetTransaction/LocalTransaction are project-scoped local history APIs. | Paid actions explicitly disabled in v1. Need separately approved exact operation, explicit owner enablement, gateway/environment, integer/decimal amount and currency limits, stable downstream reference and request-hash relation to Functions operation UUID. Existing native reservation must be reused; no second charge reservation or silent key reuse after uncertainty. Local read methods are also not automatically approved broker actions. No live health probe/provider endpoint or credential lookup is needed for planning/tests. |
| AI: approved model request | AIService.Chat validates messages, scopes/selects enabled provider, decrypts provider credentials internally, calls enforceLimits and constructs aiclient.Provider (Chat/TestConnection interface). It logs usage after response. | Not safe to qualify as a cost-limited Functions adapter as-is: enforceLimits returns nil on GetLimits error/missing settings, and ignores individual count errors. It is usage-count admission, not a durable concurrent token/cost reservation; requests may override model/max_tokens. Need fail-closed explicit model/provider/positive token-cost-time ceilings, stable operation identity, reserve-before-call and actual-usage/unknown reconciliation. buildClient constructs the concrete provider internally; a provider factory/transport seam must be explicitly injected/reviewed before isolated nonbillable service-level tests. Do not enable an arbitrary provider URL or use a health check as a free test. |

These are source-level gaps, not findings that existing unrelated HTTP products
violate their own contracts. Existing services retain their native behavior;
Functions' stricter future authority/budget requirements must be proven before
they are wrapped.

## Smallest next candidate and disjoint ownership proposal

Recommend **read-only Auth metadata for the actual bound subject** as the first
later family, ahead of billable operations. It requires no provider, queue, media
session effects, invitation, notification or payment change. However it is not
yet a dependency-ready *action contract*: canonical14 explicitly leaves the exact
action/resource/input/output and actor policy for separate approval. Root can
resolve that engineering contract from an authoritative approved source or record
a new reviewed canonical row; this report cannot substitute a guessed action or
management feature for it. No owner intervention is requested by this document.

After that prerequisite, the smallest code boundary is:

| Proposed owner | Exact narrow files/change |
| --- | --- |
| Root contract/security owner | Add one approved canonical14 action row and corresponding broker schema/grant inventory. Release exact security/grant parsing and Runtime dispatcher branch only after adapter review. No arbitrary service/action forwarding, no new public endpoint or SDK method. |
| Adapter author, separately assigned | NEW auth/service/functions_subject_metadata.go and _test.go: explicit current bound-subject guard and bounded approved projection with same-project/current status checks; no developerID owner substitute. Reuse actual repository/schema/native policy rather than reimplementing user management. If same-TX reads require a new repository entry, request only NEW auth/repository/functions_subject_metadata.go and _test.go, not broad repository edits. |
| Same author | NEW functions/broker/auth_metadata.go and _test.go plus scoped evidence: strict exact approved resource/input shape, injected native service and existing OperationGuard, effective permission intersection/max_calls/max_bytes, current subject before/after IO and sanitized result. No broker/runtime.go or operations.go ownership implied. |
| Independent reviewer | New reviewer-only fixture/report after author freeze; no self-approval or provider/runtime proof claim. |

Do not start those source files until root approves the exact action contract,
repository/service boundary and ownership. If the missing parallel checkpoint
already defines different semantics, reconcile it first; do not mint a competing
contract. If root prefers Media, its visibility/participant policy and safe DTO
need an equally explicit decision and a larger native service guard extraction.

## Shared security, idempotency and accounting boundaries

Every later adapter must preserve original W09 lease/worker/pool/project/env/
epoch/deadline/current actor checks and approved grant intersection. The guest
selects neither project/subject nor mode, credentials, key-policy or provider.
Guest input never becomes a URL/SQL query/admin identity. Missing current service
policy, repository lookup, budget or required actor denies before native IO.

Use existing OperationGuard/operations ledger and the exact original request
hash: same operation UUID with different bytes conflicts; known replay rechecks
current authority; pending/unknown effects never blindly invoke native services.
The adapter must expose enough immutable current native policy for the Runtime's
before/after callback guards, including cached-result reads. Same-TX Core
metadata checks do not mean hold Core locks across provider/domain network IO.
Preserve response-byte holds, actual response size and existing settlement once;
do not precharge/double-count Functions broker calls or claim provider billing
is Functions CPU/storage accounting.

For billable families, the native downstream reference and debit/credit record
must correlate durably to the Functions operation before any request is sent.
Unknown provider outcomes retain holds/uncertainty and require approved native
reconciliation. An HTTP success or queue submission is not delivery/payment/model
completion proof. Positive operator/project/grant caps are mandatory; native
legacy unlimited/fail-open defaults cannot silently become Functions authority.

## Isolated nonbillable acceptance plan

No checks were run for this gap mapping. A released Auth slice can use owned
disposable PG with synthetic users and injected service/OperationGuard fixtures:
exact bound subject, cross-project/subject, missing/disabled/deleted user,
owner-manual/no subject, absent/typed-nil provider, permission intersection,
resource normalization, exact projection/no secrets/contact extras, max bytes,
concurrent revoke/late callback mutation and cached-read current-policy denial.
Use real broker ledger fixtures for known replay/conflict/pending denial and no
duplicate hold/count; no login, email, OTP or private account is necessary.

Later Media tests need synthetic session/member/visibility data with an injected
repository and no SFU. Notification/Payment/AI require explicit fake provider
seams, synthetic balances/gateways/models, durably counted zero real requests,
bounded denial before dispatch, and timeout/unknown/no-resend cases. Existing
loopback httptest seams are evidence that a nonbillable approach is possible,
not authorization to launch even a local provider fixture in this docs task.
No paid or public network fallback is permitted. Exact approved tests must also
exclude all currently restricted verification scopes.

H01 auth and its independent/vet outcome remain frozen/unresolved as separately
recorded. Private W10 source reads/implementation, nativeassembly and affected
source-bound custody tests/vet remain held; none were accessed or retried here.
No full product, staging, runtime, deployment or DONE claim follows this report.
