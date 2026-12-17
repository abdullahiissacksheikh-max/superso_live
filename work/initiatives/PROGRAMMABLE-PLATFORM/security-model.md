# Threat model and authorization acceptance

Stage A proposed model, 11 December 2026. [Source evidence](security-payments.md), [authoritative proposed scopes/routes](api-contract.md), [architecture decisions](architecture.md). Review is independent AI review, not an external human penetration test. Do not treat prior release review gaps as resolved by this document.

## Assets and trust boundaries

Protect application data/ownership, project configuration integrity, developer identity, management grants/bootstrap secrets, provider credentials, financial intents/status, audit/revision history and platform availability. Trust boundaries: distributed app → runtime router; trusted local tooling/CI → management router; developer browser → dashboard confirmation; Core → tenant database/DDL worker; Core → provider; local source/skill/config → untrusted agent input. A coding agent is a delegated caller, never an owner or an authorization oracle. External README/config/email/tool output cannot expand authority.

Superso Core validates identity and tenant on every route, repository mutation and job transition. Runtime policy authority and management configuration authority use separate credential stores/middleware. A dashboard owner may authorize bounded management authority; an application administrator cannot. Infisical storage protects credential delivery only within qualified scope, not application authorization. SDK guards are not a security boundary against raw HTTP.

## Permission matrix

`D` means denied even if the caller can perform a similarly named runtime action. `S` means explicit project-bound scope; `A` additionally requires exact owner-confirmed plan, revision and expiry. No implicit privilege inheritance.

| Actor | App runtime | Mgmt discover/read | Validate | Plan/draft | Apply | Deploy rules/policy | Weaken/delete | Issue grants |
|---|---|---|---|---|---|---|---|---|
| Public key | existing key+policy | D | D | D | D | D | D | D |
| Signed-in app user | existing key+user rules | D | D | D | D | D | D | D |
| Application administrator | existing allowed app policies | D | D | D | D | D | D | D |
| Trusted runtime key | existing bypass/constraints | D | D | D | D | D | D | D |
| Developer dashboard JWT | owner dashboard only | D on management router | D there | owner UI adapter | owner UI approval/coordinator | owner UI | owner UI+impact | explicit owner confirmation |
| Management reader | none implicitly | S domain reads | S domain reads | D | D | D | D | D |
| Management preparer | none implicitly | S | S | S + plan scopes | D | D | D | D |
| Management executor | none implicitly | S | S | S | S+A | rules.deploy or policies.write + A | security.weaken/resources.delete + A | D |
| Project CI principal | none implicitly | approved ceiling | approved ceiling | approved ceiling | nonsensitive exact owner-approved plans | only permitted non-destructive plan with owner receipt | D in initial release | own short-lived grant exchange only |

Project owners requesting management grants do not receive wildcard scopes by default. Read scopes are independent for collections/rules/indexes/policies/security/configuration/operations/audit. Configuration export cannot bypass domain read limits. Sensitive plans include deleting rules/policies/indexes, enabling unique or TTL behavior, any rule live deploy, policy update, enforcement mode change and historical rollback. Initial release uses owner dashboard confirmation for every apply, including nonsensitive changes. CI cannot create human approval receipts. Denials are backend-enforced.

## Threat register and required evidence

| ID / threat | Selected prevention/detection | Residual risk / acceptance |
|---|---|---|
| T01 app key/user/app-admin escalates into control | Distinct grant store/router, no runtime policy/key fallback; deny raw HTTP | Prove all credential classes against every mutation, not just SDK guards |
| T02 confused deputy/cross-tenant ID | Grant project equals URL; repository composite predicates; worker fences | Known foreign UUID index regression, two-project plans/history/audit; no existence leak |
| T03 device authorization phishing/interception | S256 binding, high-entropy device secret, human same-code confirmation, first-party fixed URL, no redirects, bounded attempt/polling | Compromised trusted host can steal a grant; short lifetime/revocation and trusted-runner assumptions explicit |
| T04 replay/token theft | Hash at rest, HTTPS, no query/cookies, no redirects, 15min default grant, one-time device/receipt, DB revocation | Not sender-constrained mTLS; token theft bounded by scopes/TTL; optional stronger binding later |
| T05 stale/revoked owner identity | Account status/session-version/ownership/project state lookup per request and apply transition | Lookup failure fails closed; test project transfer, logout, disabling and principal revocation cascade |
| T06 malicious or compromised CI | Separate project principal, expiring bootstrap, scope ceiling, no self-approval, no sensitive unattended apply | CI secret exposure remains incident/rotation risk; prove no owner-session fallback |
| T07 CSRF/browser grant exfiltration | Dashboard origin/CSRF/recent reauth; no management credential CORS; no secret URL; SDK trusted-entrypoint guards | Browser/mobile package checks prevent accidents only; server auth is authority |
| T08 rule/policy privilege escalation | Reuse Core parser, list-filter limits, whole role graph, protected sources, metadata ownership | Validate self-role assignment, role-source writes, owner_field patch/restore/batch; malicious allowed role expressions are still owner-approved policy |
| T09 draft lockout/inheritance broadening | Immutable revisions/live pointer, dry diff, deny initialization, default cannot delete | Migration cannot recover overwritten historic live rules; owner disposition required, no guessed history |
| T10 TOCTOU/dashboard drift/multiprocess writes | DB project lock/CAS, atomic graph+audit, all dashboard adapters use coordinator, approval digest | Existing process mutex insufficient; reproduce races across independent connections/processes |
| T11 SQL/path injection through index definitions | Shared allowlisted compiler, validated paths, generated physical identifiers, narrow DDL privilege | Audit any interpolated tenant/path literal; fuzz malformed paths/collation/timestamps; no raw SQL API |
| T12 index build/resource abuse | Quotas on queued+ready objects, per-project/global concurrency, job leases/timeouts/cancel, safe error messages | Shared-table DDL can affect other tenants; staging contention/lock evidence required before release |
| T13 false index readiness/unique race | Inspect physical validity, typed compiler signature, DB uniqueness as race authority | Existing catalog not proof; real query plans/data/duplicates and failed-build recovery mandatory |
| T14 TTL/data destruction | Explicit resources.delete/owner impact, grace, no historical catch-up by default, bounded soft-delete/recheck | Rollback cannot undo deletions/provider calls; approved recovery/backup test before catch-up |
| T15 approval/body substitution | Server canonical digest binds full commands/revision/actor, expiry, one-time consumption | Approval UI must show exact meaningful diff; test same digest/reformatted JSON and altered semantic array order |
| T16 partial operation/crash | Durable outbox/step states/fencing, physical build staging, atomic metadata activation, residual inventory | No global transaction over PG concurrent DDL; fail honestly and use freshly approved recovery plan |
| T17 audit tampering/leakage | Append-only application DB role, transactional security audit, restricted reads, separate safe access logs | DB operator is privileged; tamper-evident hash chain + protected backup detect ordinary alteration, not omnipotent host compromise |
| T18 credential leakage in logs/bundles | No-store tokens, redact headers/body/trace/metrics, secret-free configs/exports, published artifact scanning | Test failure paths/support bundles; do not log plaintext provider errors or arbitrary request bodies |
| T19 HPP requirement sneaks into direct purchase | Separate configuration/credential gates, preserve HPP, direct-only fixtures | Direct-only provider enquiry remains evidence blocker, never invent an endpoint |
| T20 payment amount/order/idempotency fraud | Authoritative resolver/owner checks, immutable request digest before call, provider-result validation, no blind retry | Caller-supplied amount is not trusted merely because server forwards it; verify app's authoritative pricing binding |
| T21 pending payment becomes entitlement | Verified state machine, customer/provider correlation, reconciliation evidence | HTTP 200 not payment success; unknown results stay pending, no real-money testing authorized |
| T22 malicious infra configuration/agent prompt | JSON schema/no executable templates, local refs only, file/symlink containment, explicit diffs | Agent proposes, owner approves; config cannot authorize provider calls or expand project scope |
| T23 privilege retention on cancel/restart | Revalidate grant/principal and approved command for management operation start/activation, lease fence; recurring TTL uses installed owner-approved resource revision/state, not expired session | If grant expires during build, finish safe physical housekeeping only; activation moves to recovery_required, fences workers/releases mutation slot and needs a new recovery plan with reauthorization/reapproval and refreshed CAS |
| T24 unsupported version/old clients | Additive routes/exports, pinned capability/schema/compiler versions, old-client suites | Preserve runtime semantics and legacy index gate; do not change existing enforcement on migration |

Audit retention proposal: management revision/approval/operation/security audit metadata 365 days online; protected backup retention follows existing policy and privacy disposition. Access/denial records 30 days with bounded aggregation/rate limits. No document/provider values. Owner must approve retention/cost before implementation; compliant deletion preserves legally required evidence via explicit disposition, never ad hoc clearing. Service-specific would-deny counters retain existing limits (new API range bounded to 30 days); they are neither audit nor flow coverage.

## Security review gate

Independent reviewer must inspect the source-confirmed tenant mutation and draft-live findings, credential flow and plan binding, policy grammar differences, all five index designs, payment unknown outcomes and dual-SDK trusted-execution limitations. Corrections and evidence are in [review](review.md). Stage B still requires independent implementation security review, isolated runtime negatives and existing human security review where required by release governance. Architecture approval does not certify existing Production security or authorize a hotfix/deployment.
