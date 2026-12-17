# Bound-subject Auth metadata candidate

Proposed engineering contract, 2026-12-12; build_recovery. Not approved or
implemented. Canonical v1 still has six actions. Root can accept/refine this
candidate subject to independent security review and coordinated source release;
this document claims no owner approval, public endpoint or SDK addition.

## Exact proposed contract

| Item | Candidate |
| --- | --- |
| Service / action | `auth` / `auth.subject.metadata` |
| Resource | Exactly `auth/subjects/self`, a fixed literal referring only to the original bound application subject in the current project/environment. No UUID path, arbitrary user selector, wildcard or project field. This is a proposed new resource grammar, not an existing canonical alias. |
| Mode / actor | Caller-only grant; original execution actor must be application with its actual admitted API-key ID and nonempty valid Auth-user UUID subject. Owner/manual, trigger, service mode and key-only/trusted-server NULL subject deny ACTOR_CONTEXT_REQUIRED. A supplied user/header/body ID cannot create a subject. |
| Input | Required finite JSON object `{}`; no fields. Reject absent/null, arrays/scalars, duplicate/unknown keys and aliases. Ordinary JSON whitespace can be accepted; no body parameter chooses the subject. |
| Output | Exactly `{"id":"<bound-user-UUID>","public_id":"<native-opaque-public-id>"}`; public_id is required nullable for genuine legacy NULL/empty absence. No additional properties. id is the actual native AuthUser.ID and must equal the bound subject. |
| public_id bound | Existing AuthUser.PublicID only, not generated/repaired on read. For a present value require valid UTF-8, 1..64 encoded bytes and no control bytes; malformed/oversized present data denies rather than truncating or replacing it. No guessed prefix/hex rule: legacy values and GeneratePublicID's fallback are not all constrained by a native DB regex. NULL/empty absence maps explicitly to null, never a guessed new identifier. |
| Byte limits | Input's approved empty shape within existing broker input cap. Actual serialized output at most 512 bytes, checked before exposure; this accommodates bounded JSON escaping. Require positive effective grant max_calls and response-byte capacity, bounded above by existing broker limits; never widen the 320 KiB guest frame. |
| Side effect / billing | Read-only native metadata; no login, invite, verification, contact update, device/session write, message, provider or billable action. Existing Functions broker operation/count/response-hold accounting still applies once. |

The UUID and existing public identifier are already returned by native `/v1/auth/me`.
The fixed self resource avoids a per-user configured grant or wildcard and cannot
enumerate another user. Both identifiers are personal linkable data; the explicit
caller grant authorizes this narrow disclosure. Do not call the output anonymous.
No name/username, email/phone, IP, timestamps, role, provider/provider UID, token,
password/verification material or public/internal metadata map is needed. Role is
also excluded because the native model labels it as non-authorizing display data.

## Actual native evidence and current authority

`extauth/routes/extauth_routes.go` registers `/me` behind readKey and userJWT.
`extauth/handler/common_handler.go:Me` derives project/user from trusted locals
and calls `extauth/service.UserService.GetByID`; that path calls the same-project
Auth repository and publicIdentity projection. It is source evidence for the
fields, not permission to invoke an HTTP handler from a broker.

`auth/model/user.go:AuthUser` contains ID and PublicID. Its PasswordHash,
VerificationToken and internal Metadata are excluded from JSON, but the full
model still contains many unnecessary fields; marshal an explicit two-field DTO
instead. The native owner UserService.GetUser requires developer ownership and
must not be used with a fabricated owner. Native repository FindByID excludes
deleted users but by itself is not the complete caller/active-account guard.

Proposed current checks, all fail closed:

1. Existing Runtime authority validates the actual worker/lease/execution/
   attempt, project/environment/deletion fence, deployment/configuration/epoch,
   admitted actor, current API key and grant intersections. Current native key
   must be active, unexpired and project-bound. Preserve its existing Functions
   invocation/current policy conditions; do not grant new power from key read
   alone. Additionally require existing native key read permission, matching
   `/me` semantics; users:admin or general write does not substitute for the
   explicit caller-mode Auth grant (use existing hierarchical read semantics).
2. The current project and owner account must remain active, not archived/deleting,
   and environment must still match the original execution. Unknown policy or
   lookup errors deny. Never read a different environment after relabel.
3. Resolve exactly the current native subject row under this project. Require
   not disabled, not deleted and native AccountStatus active. That means the
   actual provider-sensitive IdentityVerifiedSQL predicate, not `verified` alone:
   phone and completed Google/Facebook identities have distinct native rules.
   This intentionally denies unverified accounts for this candidate; it does not
   change native `/me` or existing invocation behavior.
4. Compute the explicit DTO and a bounded SQL current-policy fingerprint from
   only relevant project/key/subject identity/status/verification fields and
   the actual returned ID/public ID. Do not load password hashes, tokens,
   provider credentials, contact fields or metadata blobs just to serialize or
   hash the entire user row. Recheck current policy before/after callback IO and
   before returning both fresh and cached broker output.

Verification/provider fields may be read only to evaluate the native active
predicate inside SQL; provider UID is never returned in the DTO/fingerprint.
Use a predicate/boolean authority result, not a copied full Auth model. The
service grant cannot turn into an owner/service caller by supplying a subject.

## Native API and smallest implementation boundary

Proposed NEW `auth/service/functions_subject_metadata.go` defines value-only
`BoundSubjectScope{ProjectID, Environment, KeyID, SubjectID}` and
`SubjectMetadata{ID, PublicID}` plus a narrow read method such as
`ReadFunctionsSubject(ctx, tx, scope) (metadata, policyFingerprint, error)`.
It requires a nonnil transaction from the actual current native Runtime owner,
uses native key/project/subject guards and an explicit two-column projection,
and performs no Commit/Begin, management impersonation or HTTP calls. It has a
Database method for composition identity checks. A raw caller-supplied sql.Tx
does not prove DB ownership: the actual Runtime-owned same-DB/current-authority
callback supplies that guarantee; do not advertise this helper as an independent
authority or add an arbitrary-Tx adoption API. If extraction needs repository
support, request only NEW auth/repository/functions_subject_metadata.go/tests.

Proposed NEW `functions/broker/auth_metadata.go` handles only this exact action,
resource, required input and caller mode, validates authoritative subject scope,
uses the native read interface and existing OperationGuard, and returns the
explicit bounded DTO. No guest-supplied actor/project/key/policy fields are added.
Root owns any shared Runtime service-policy branch, canonical14 action row,
security/grant inventory and dispatch change after author/reviewer approval.
No new route, SDK method, schema entity or migration is needed for these fields.

The existing broker Authority DTO alone is insufficient proof of the original
API key, actor type and same-TX owner; the adapter must obtain those from the
actual Runtime's current native callback. Root must release an exact narrow
scope/policy seam if existing interfaces do not carry them. Do not synthesize
this context from a user UUID or expose an arbitrary trusted Authority constructor.

The actual existing anchors are `broker.Scope` (current original Job/Lease/Claims)
and `runtime_configuration.go:brokerCurrentActor`, which constructs the native
application principal from the original Job and uses current nativeauth checks.
That generic helper also allows owners, so the new action needs its explicit
application/caller-only restriction in addition. Existing
`Engine.WithCapabilityAuthority` callbacks in the broker receive the owned
transaction and original job/lease/claims; root can reuse that current-authority
entry for the metadata read/policy snapshot without exporting an arbitrary Tx
binder. The native Auth service never opens a second transaction behind it.
Existing OperationGuard's no-Tx callback alone is not a substitute for this seam;
root must define its exact dispatch/current-policy integration before release.

## Idempotency and nonbillable acceptance

Use the current shared broker operation UUID/request hash and response holds;
do not create another replay ledger. Same UUID with changed input/action/resource
conflicts. Known cached metadata can be returned only after current key, project,
subject/active-account and grant checks. Changed public ID or verification/status
must not silently expose stale data under an unchanged stored policy hash; include
actual returned/current authority in policy comparison. Unknown prior outcome
is not permission for a blind second dispatch, even though this action is read-only.
No Auth session/deviceActivity middleware is invoked and no downstream billing
or independent provider idempotency is necessary.

Future isolated tests, only after source approval: owned disposable PG synthetic
subjects and an injected native read/OperationGuard; valid email/phone/OAuth
active predicates, unverified/disabled/deleted/cross-project user denial, missing
subject/owner/trigger/service-mode denial, current API-key revoke/expiry/read
permission and project archive/relabel/deletion fences, missing grants and policy
errors before read, exact `{}`/resource/schema bounds, NULL versus malformed
public ID and encoded output boundary, no sensitive fields read/returned,
late/cached-read public ID/status/key mutation, replay/conflict/no double holds
and bounded same-TX metadata checks. Every fixture uses static generated data;
no sign-in, email/SMS/OTP, provider request, private account or tenant code.

No tests or implementation changes were made for this proposal. Root's exact
contract decision, independent review and coordinated file ownership/source
release remain pending; the existing six-action allowlist is unchanged. All
unrelated restricted verification/source holds remain in effect.
