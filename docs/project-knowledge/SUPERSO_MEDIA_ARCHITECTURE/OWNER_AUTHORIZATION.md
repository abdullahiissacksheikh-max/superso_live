# Owner authorization — Universal Media Platform implementation

**Authorization source:** Master Implementation Mission prompt, 14 December 2026, submitted by project owner via Claude Code CLI.

**Authorized scope:** F01 baseline qualification through F12 optional capabilities, in dependency order, local implementation and permitted isolated testing only. No GitHub push, merge, SDK publication, production deployment, paid provider call or infrastructure purchase without separate owner approval.

**Paused and excluded:** Fully Programmable Backend Platform and Superso Functions Platform retain their independent worktrees and approvals. No cross-initiative edits.

---

## Decision record (D1–D8)

| ID | Decision | Authorized choice | Constraints and open items |
|---|---|---|---|
| D1 | ADR-001–008 | Accept all eight ADRs as recommended. ADR-001 shared engine + profiles; ADR-002 WebRTC + optional passive broadcast; ADR-003 room affinity before multi-node; ADR-004 extend existing authorization; ADR-005 transport encryption default, E2EE optional; ADR-006 separate processing workers; ADR-007 backward-compatible profiles; ADR-008 expand-contract migration. | Record any exception during implementation; each exception requires a corrective review before the affected package closes. |
| D2 | Release base | Main `ceae0d3` (feature/universal-media HEAD) is the authorized research reference. F01 must record the exact compatible Core/dashboard/migration lineage and published SDK artifacts by immutable digest before any shared-source edit. | Do not guess or infer production commit. Do not reset dirty tree. |
| D3 | Pilot scope | First authorized application scope: F01–F04 foundation, selected F05 (meeting/classroom/audio), F07 metering for that release. F06 calling is a separate subsequent increment. Pilot bounds: two parent sessions, ten participants, four publishers each, single screen-share per parent. | Do not claim capacity guarantees. Extend only on measured evidence. |
| D4 | Private access | Require private reads, trusted creators, recipient checks and expiring relay grants before any private-call or private-room exposure. | Guest policy, revocation timing and affected-client migration must be recorded before F02 completes. Privacy review by owner counsel remains pending for E2EE and recording. |
| D5 | Calling | F06 is authorized as a separate increment after F04. Use existing OS frameworks, one-device-winner arbitration. | Physical iOS/Android, push entitlement and native test evidence are required before F06 passes. |
| D6 | Infrastructure | Develop on existing topology; expand only after measured contention or failure risk. No infrastructure purchase authorized. | Dedicated Media node authorized only when F07 measurement gate passes. Owner approves provider quotes and DR objectives separately. |
| D7 | Optional capabilities | Record/distribution/regional/E2EE/AI/gateway capabilities each require separate business case, consent gate and spend approval before their F09–F12 package opens. First release excludes all optional capabilities. | Optional packages remain pending until individually authorized. |
| D8 | Release gates | Development → same-candidate Staging → owner release approval → separately authorized Production. SDK publication (npm/pub.dev) and release tags require separate owner action. | No implicit authorization passes from one stage to the next. |

---

## Authorized actions

- Local Go backend implementation and unit/integration tests
- Local database migrations (Development Neon only, with owner pre-approval for each migration batch)
- Local JavaScript and Flutter SDK changes (no publish, no version bump)
- Local dashboard implementation and static verification
- Disposable local fixture execution within approved test boundary
- Readonly inspection of published SDK artifacts

## Explicitly not authorized

- GitHub push, merge to main, release tags
- SDK version bumps, npm publish, pub.dev publish
- Production access, production deployment, production migrations
- Paid provider calls (TURN/relay/CDN/AI/telephony/notifications)
- Infrastructure purchases or provisioning
- Modifications to Fully Programmable Backend or Functions worktrees
