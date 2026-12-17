# Owner review and separate implementation authority

Architecture approval is **pending**. Completing research does not authorize product changes or deployment. The recommended direction preserves the current Go/Pion/session engine, qualifies its existing interactive path, adds explicit policy profiles and adopts passive distribution only after a cost/latency comparison.

| Decision | Concrete recommendation to review | Required owner choice / external evidence |
|---|---|---|
| First release scope | F01–F05 foundation plus small meetings/classrooms/audio rooms; F07 telemetry for that release | Approve bounded feature set, supported device/browser versions and initial participant/publisher/room caps. Calling is a separate F06 increment. |
| Private access | Room-aware reads/events, safe settings projection and expiring relay grants before private calls | Approve roster/history visibility, guest rights, credential/revocation timing and affected-client migration policy. Security assessment remains static until approved fixture tests. |
| Lifecycle | Preserve existing replacement, end and grace semantics; explicit opt-in succession by profile | Choose host timeout/succession rules, ring expiry and eligible accepting-device behavior. |
| UX and load gates | Proposed qualification targets in future acceptance; measured admission envelope before promises | Approve reference networks, acceptable call setup/rejoin delay, loss strata, recording delay and safe load/spend budget. |
| Privacy/processing | Encrypted transport first; optional recorder/AI as disclosed subscriber | Decide consent, retention/deletion, operator access, residency and whether E2EE is a separately funded requirement. Counsel review needed for tenant/jurisdiction obligations. |
| Infrastructure | Limited pilot on existing topology only after qualification; dedicated Media node when measured contention/failure risk justifies it | Approve a dated provider/region quote, UDP/fair-use/egress policy, node-loss reserve, RPO/RTO and separately scoped infrastructure actions. No purchase/provisioning assumed. |
| Passive events | WebRTC stage plus optional LL-HLS/CDN audience | Choose acceptable delay and target audience. Approve packaging/CDN budget and entitlement/cache policy after comparison. |
| Optional future work | Defer regional cascading, bots, AI media, gateways and telephony | Require a business case and explicit scope, cost, consent and interoperability gates per capability. |
| Release | Development → same-candidate Staging → owner approval → separately authorized Production | Name approved tasks, environments, shared migration authority, provider calls and release actions in the next mission. Existing paused initiatives retain their own approvals. |

External evidence remains pending for actual current Production media traversal/capacity, supported physical/browser/native interoperability, relayed network recovery, provider quotes and live processing behavior. Historical tests and published package identities are recorded with their boundaries. Research can finish while these future implementation/release gates remain pending.

Owner approval should record decision IDs, modifications, authorized phase/task IDs, date, environment, exact permissions, expected spend, side effects and rollback. Until that record exists, all [implementation tasks](implementation/IMPLEMENTATION_BLUEPRINT.md) retain pending status.
