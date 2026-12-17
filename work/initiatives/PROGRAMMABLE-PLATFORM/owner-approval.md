# Stage A architecture approval report and decision register

11 December 2026. **Stage A design is submitted for owner review. Stage B is not started.** [Status and evidence](STATUS.md), [current-state matrix](current-state.md), [target architecture](architecture.md), [exact proposed contracts](api-contract.md), [security model](security-model.md), [implementation graph and acceptance](verification-roadmap.md), [independent AI review](review.md).

## What exists, what is missing and what will be reused

Superso already supplies eight official runtime SDK modules, explicit/implicit collections, document/query/realtime authorization, a shared expression engine, protected application role sources, eleven service policies, three configurable enforcement services, would-deny aggregates, dashboard management, trusted runtime keys and WaafiPay Direct Purchase execution. Both public SDK registries currently publish 0.7.0. Local official skills are 0.7.0 revision 3. The downloaded JS distribution and Flutter lib source match their published archives; skill archives match canonical sources. Production b101644 compatibility is historical 8 December evidence, not a fresh live check.

Missing supported capabilities: external management authorization/API/SDK clients, declarative discovery/planning/approval/application, genuine draft/live rule history and safe concurrency, real physical index lifecycle across all five advertised types, unified versioned/audited policy/enforcement management and complete Direct-only reconciliation. Existing index catalog `ready` is not a physical build. Existing rule draft save disables the live row. Index enable/disable omits project scope at the repository boundary. These source-confirmed findings are documented blockers, not fixed behavior.

Reuse Core, stores/repositories, parser/evaluator, identity/project ownership, response/error conventions, dashboard, official dual SDKs, canonical skills tooling, Infisical boundaries, existing GitHub/npm OIDC/pub.dev and operator-driven VPS procedures. Preserve existing runtime methods, keys/user sessions, defaults, unrelated services, HPP integrations and dashboard design. No replacement BaaS, duplicate authorization engine, extra application backend or new Engineering Operating System.

## Proposed developer experience and security

An ordinary app keeps only `SUPERSO_BASE_URL=https://api.superso.live/v1` and `SUPERSO_API_KEY=<public-project-key>`. Trusted Node/Dart provisioning tooling separately obtains a short-lived project-scoped management grant through existing developer sign-in plus explicit dashboard confirmation. No management secret goes into browser/mobile/desktop app code or application `.env`.

Tooling pulls versioned infrastructure config, validates the complete dependency graph, prepares an immutable diff/plan, obtains owner confirmation of that exact plan, applies it and verifies convergence plus actual app runtime behavior. Manual dashboard rule/index creation is unnecessary once the official management features are implemented and released. Routine approval remains an intentional owner authorization gate, not repetitive resource configuration. Dashboard and management operations share one coordinator/revision and fail on drift.

Separate `SupersoManagement` clients in `supersosdk/management` and `superso_management.dart` expose collections/rules/indexes/policies/enforcement/wouldDeny/configuration/operations/audit and authorization tooling. The [method/endpoint matrix](api-contract.md) is the exact proposal, including safe TTL updates, collection tombstone restore, approval retrieval and typed errors. Current 0.7.0 has none of these management methods. CI uses a separately issued scoped principal, cannot self-approve sensitive changes and cannot impersonate developer identity.

## Implementation and release implications

Proposed tasks PROG-10…24 are all pending. Sequence: security prerequisites → grants/audit → coordinator → rules/collections, indexes and policies → payment qualification/reliability and dashboard convergence → separate SDK clients → independent same-candidate Development/Staging security and app acceptance → dual-skill/fresh-agent proof → owner release approval → separately authorized backend/SDK/skill release and production verification.

JS and Flutter are independently assessed: no package change in Stage A; additive Stage B management capabilities likely require minor releases, with 0.8.0 proposed for each if compatibility remains additive. Version selection is not final authorization. Backend capability availability precedes publication. Rollback uses installed config revisions/new approved recovery plans; physical build failures retain truthful residual state. TTL rollback stops future deletions, not data restoration. New consumers prevent careless rollback to a backend lacking their methods.

## Owner decisions

All decisions remain **pending**. Approval should cite this dossier revision/candidate; no conversational inference will mark these approved.

| ID | Decision requested | Selected recommendation and consequences |
|---|---|---|
| O1 | Approve Stage A architecture and authorize Stage B implementation scope | One Core/control router, shared hardened services and explicit management grants; preserve runtime and HPP. Approves code/design work only, not Production, publication, shared migrations or provider cost. |
| O2 | Approve authorization/approval model | Opaque project grants default 15min/max60, device S256, owner dashboard confirmation of every apply, CI expiring principal max30days with no sensitive self-approval. Increases authorization clarity while keeping app env minimal. |
| O3 | Approve compatibility corrections and data-safe migrations | True rule drafts/live pointers; atomic deny management collections; managed tombstones/explicit deny restore; fix tenant/default/audit/initialization findings. Preserve deployed rules/defaults, old SDKs and legacy catalog metadata; no silent unique/TTL activation or enforcement strengthening. |
| O4 | Approve all-five index implementation scope and quotas | single/composite/unique/text/TTL all mandatory; four typed fields, existing query semantics, actual physical evidence; max50/project, 2 builds/project, 4 global, max8 fields. TTL initially paused, grace>=24h, no historical catch-up without explicit approval/backup. |
| O5 | Approve declarative and SDK packaging choices | Versioned JSON/no executable templates, no omission deletion, plan/digest/CAS/recovery, separate clients within existing packages, no standalone CLI initially. Real fresh-agent acceptance can identify a later CLI need; no extra backend. |
| O6 | Confirm Direct-only provider qualification gate | Preserve HPP and existing direct execution, simplify UI; complete Direct-only uncertain-result recovery must have authoritative provider evidence before release. If provider enquiry is unavailable, return to owner with exact gap; do not silently waive the mandatory payment requirement or invent an endpoint. No real-money tests authorized. |
| O7 | Approve proposed audit retention and limits | 365-day management audit/revision metadata online; 30-day access/denial logs, best-effort counts labelled; explicit privacy/cost review, quotas/rate limits per contract. No credentials/customer document values. |
| O8 | Accept independent AI review scope and identify human security reviewer for release if required | Independent AI architecture review is actual, source/static only; existing external human security review remains open. Stage B independent implementation/runtime review is still mandatory. |
| O9 | Endorse provisional release direction | Separate additive minor impact suggests 0.8.0 both SDKs; decide exact versions and release actions only at concrete release gate after acceptance. No push/publish/deploy authorization now. |

## Remaining blockers and limits

Owner architecture decision is outstanding. Direct-only provider enquiry/recovery is an explicit external evidence dependency. Development/Staging startup/migrations, scoped credentials, live sandbox/provider use and Production/release actions need their exact authorization when a concrete task requires them. No request for Production access or fingerprint comparisons is made. Existing human security/proxy/enforcement/token deadline/payment expiry items remain tracked in the prior release checklist and must receive relevant release disposition, not be silently cleared here.

Independent architecture review addresses design and source claims; it cannot certify runtime behavior, installed Production state, provider settlement or full application completion. Stage A completion does not mean the platform mission is complete. Nothing was implemented, published or deployed in this stage.

## Approval record

- Owner decision: pending.
- Proposed snapshot: `stage-a-2026-12-11-r1`; exact file hashes and aggregate digest in [design manifest](design-manifest.json). Owner approval of that snapshot: pending.
- Authorized implementation scope/exclusions: pending.
- Separately authorized runtime/credential/provider/release actions: none in Stage A.

## Owner authorization — 11 December 2026 (supersedes pending entries above)

The project owner explicitly approved decisions **O1–O9** and the independently reviewed Stage A architecture in the subsequent “OWNER APPROVAL & FULL ENGINEERING EXECUTION” instruction. Approved snapshot: stage-a-2026-12-11-r1, aggregate SHA-256 a6403048bacc05ace44d4d593dcb03072f8408fde7afec40cec7346decf0b4b0. Original submitted decision register preserved byte-for-byte at stage-a-submission/owner-approval.md.txt; design-manifest.json hashes refer to the submitted snapshot, not this appended approval record.

Stage B implementation, mission-scoped database migrations, Development/Staging verification, SDK/skills integration and independent reviews are authorized. Mission GitHub pushes, existing SDK publication workflows, Production deployment and controlled Production Developer verification are **conditionally authorized after all applicable technical/review/release gates pass**. Routine reconfirmation is unnecessary. This authorization is not evidence that any technical gate has passed. Record the concrete candidate and gate evidence in the release manifest before action.

Scope remains exclusively superso_live, preserves unrelated projects/functionality, forbids unauthorized real-money/destructive tests and credential disclosure/password changes. Reuse secure scoped credentials/authentication; interactive authentication requires owner entry without capture. Genuine security/provider blockers or material architecture changes must be escalated. Production is neither a development environment nor permission to inspect unrelated infrastructure.

O1 approved; O2 approved; O3 approved; O4 approved; O5 approved; O6 approved with provider evidence gate retained; O7 approved; O8 approved with independent implementation review still mandatory; O9 approved as provisional impact/version direction pending actual implementation assessment. Owner approval identity: project owner, explicit conversation instruction dated 2026-12-11.

## Continued Stage B execution authorization — 12 December 2026

Owner explicitly reaffirmed authorization to complete remaining implementation, integration, testing, documentation and independent verification within the already approved architecture, make routine engineering decisions independently, complete achievable Development/Staging acceptance and prepare coordinated Functions integration/SDK publication/Production release. This continues O1–O9 and the previously recorded conditional release authorization; it does not supersede technical/security/owner release gates or qualify incomplete evidence.

Owner explicitly requires the rejected independent authorization/preflight timing verification remain blocked and unexecuted, with permitted defensive tests, transaction invariants, code review and separate verification used honestly. No bypass or rephrasing authorized. Preserve Functions worktree isolation, backward compatibility, unrelated changes and evidence-supported lifecycle. Document genuine dependencies and continue independent work. Authentication, consequential owner decisions, infrastructure dependencies and mandatory release approval remain valid escalation points. The pending protected backup destination/recovery-key reference and Direct-only provider reconciliation evidence are not supplied or waived by this continuation message. No Production action, provider payment, credential change, publication or new architectural decision was performed to record it.
