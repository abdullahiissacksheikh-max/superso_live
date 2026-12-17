# AUTH VNEXT status — 4 December 2026

> Current navigation (7 December 2026): the [release registry](releases/RELEASE_REGISTRY.md) and [post-release provider handover](AUTH_VNEXT_RELEASE_HANDOVER.md#live-provider-verification-still-open-after-release-34d0d57) supersede dated unpublished/stub/disabled statements below, including earlier 7 December snapshots. The [latest chronological table](#status-2026-12-07-current-supersedes-earlier-tables) preserves its acceptance history; it is not fresh release/provider proof. Live-provider acceptance remains open. Navigation updates do not rewrite AUTH outcomes.

Baseline commit: `c167bcec7dc8513112422670799d89e9ddd05414`. All work is local and uncommitted. The owner approved tightening privileged user administration after the existing API key architecture audit. No production access, paid provider calls, push, deployment, or publication occurred.

Allowed lifecycle: `pending` → `in-progress` → `approval` (external release decision or unavailable live proof) / `passed` (evidenced local acceptance) → `done` (integrated and independently reviewed). `approval` does not mean released. See AUTH_VNEXT_TEST_REPORT.md and AUTH_VNEXT_RELEASE_HANDOVER.md for commands and limits.

| ID | Workstream | Status | Implementation evidence | Verification and remaining limit |
| --- | --- | --- | --- | --- |
| A01 | Baseline, API keys, both SDK archives | done | Existing key hashing, lifecycle, read/write/delete hierarchy, project and environment policy audited; supplied archive hashes in SDK report | Baseline SDK tests 175 JS and 225 Flutter; API key tests pass. Existing keys already authenticate requests; issue was excess authority of valid client keys. |
| A02 | Provider policy and OAuth | in-progress | Persisted provider middleware gates email aliases, phone, Google/Facebook initiation and callbacks; phone auto-registration separate | Eleven disabled direct HTTP paths return 403 before side effects. OAuth handler and SDK initiation work is underway; no live provider proof. |
| A03 | OTP lifecycle and abuse admission | in-progress | Transactional PostgreSQL admission and row-locked verification, project lock, purpose binding, cooldown/target/IP/device counters, hashed challenge | Disposable DB concurrent admission: 1 accepted/9 rejected; concurrent guessing capped at 3 attempts and correct-code race consumes once. Complete non-OTP dispatch-path accounting still needs proof. |
| A04 | Hormuud prepaid protection | approval | Additive account/package/tariff/credit ledger and mock-only Dispatcher reserve→recheck→finalize; both unsafe real adapters fail closed; explicit SMS selection | Disposable DB tests cover shared account, 142 seven-credit reservations/1,000 credits, duplicate/no resend, confirmed/released/uncertain outcomes, crash retry, expiry and caps. Real account mapping, tariff, segmentation, balance and billing proof remain external; no live sender is wired. |
| A05 | Independent email OTP policy | passed | Migration 018 nullable email override; channel-specific send and verification limits; dashboard controls | Backend policy/unit and disposable PostgreSQL admission tests pass; legacy NULL override retains prior behavior. No real email sent. |
| A06 | Identity, profile, metadata and role label | in-progress | Migration 017; project field schema/defaults; registration and profile validation; owner metadata/role controls; user-visible projection | Validator, migration uniqueness, public-redaction tests pass. Role is an admin-managed label, not a new RBAC grant. Phone identity lacks unified E.164 normalization across old/new routes; full public/admin matrix remains untested. |
| A07 | Verified contact linking | done | Email/phone confirmation now verifies and updates contact in one PostgreSQL transaction with actor, target and purpose binding; duplicate contact errors map to 409 | Independent QA fixture and lead rerun pass both directions, stable identity/session, wrong-code, replay, cross-user/project and conflicts. A conflict leaves original contact and challenge intact. No provider called. |
| A08 | Dashboard Auth and API Keys | done | Users, Providers, Integrations, Usage, Settings, custom fields, metadata and privileged key confirmation wired to backend | Frontend specialist UI tests and independent lead build/rerun pass 10 auth + 21 API key tests. Deployed browser remains A11 release gate. |
| A09 | Migrations and compatibility | in-progress | Additive migrations 015–018 and duplicate-identity preflight; nullable email policy preserves legacy rows | Fresh full-platform DB, auth_001-era upgrade and full pre-015 platform pg_dump/pg_restore→015–018 forward migration pass, preserving identity and legacy policy. Recheck after pending migrations. |
| A10 | Official SDK candidates | passed | Unpublished JS and Flutter 0.5.2 source candidates add typed metadata, role, optional passwordless email change, typed backend error fields | JS 180/180, Flutter 230/230, JS pack dry run pass. Flutter analyzer has baseline info lints only. OAuth remains unusable. |
| A11 | Independent security and E2E QA | approval | Negative API-key/admin, project isolation, provider, OTP, ledger, identity and UI checks in local fixtures | Local acceptance matrix documented. Real Hormuud billing, OAuth, live email/SMS, deployed browser and real-client end to end cannot be proven safely here. |
| A12 | Final handover | approval | Architecture, contract, SDK, cost and release reports | Local documentation integrated; owner release review and external gates remain. |

## Task owners, acceptance criteria and next actions

| ID | Owner | Dependencies | Acceptance criterion | Next action |
| --- | --- | --- | --- | --- |
| A01 | lead + SDK specialist | none | Accurate repository, key and archive baseline | Retain audit evidence for owner review. |
| A02 | backend/security | A01 | Every provider route follows persisted policy and supported methods function | Implement real OAuth initiation/callback and browser-compatible SDK contract, then test. |
| A03 | backend/security + persistence | A01–A02 | Atomic send and verification limits across processes and every dispatch path | Test and close concurrent verification-attempt and non-OTP dispatch gaps. |
| A04 | persistence + backend | A01, A03 | Live billable SMS reserved before dispatch and reconciled safely | Obtain account-specific provider evidence, wire gated adapter and rerun mock and approved live checks. |
| A05 | backend + frontend | A02–A03 | Email controls persist and govern sends independently | Keep local evidence; verify deployed provider delivery only after operator release. |
| A06 | backend + frontend | A01 | Server validates fields, redacts private metadata and owner controls role label | Define migration-safe phone canonicalization and complete public/admin negative matrix. |
| A07 | backend/security + QA | A03, A06 | Both contact directions preserve ID and reject replay/conflict/cross-user with atomic completion | Preserve local evidence; operator verifies live delivery only after provider release. |
| A08 | frontend | A02–A07 | Controls persist and match backend behavior across views/themes | Add deployed browser, narrow-view and theme checks during release. |
| A09 | persistence | A02–A07 | Fresh/upgrade migrations and forward recovery safe | Run representative old-schema migration and backup restoration rehearsal. |
| A10 | SDK specialist | A01–A07 | Both candidate contracts build, test and remain backward compatible | Owner reviews unpublished 0.5.2 packages and skill addendum. |
| A11 | independent QA | A02–A10 | Reproduce full positive/negative API, SDK, dashboard and provider matrix | Run missing live-safe fixtures; operator owns provider and deployed verification. |
| A12 | lead | A01–A11 | Complete evidence and release/rollback handover | Owner reviews blockers before any publication or deployment. |

## Release gates

1. Keep Hormuud send disabled until account-specific tariff, segmentation, package expiry, provider balance and billing outcomes are verified and a reservation-aware adapter is independently tested. The local ledger does not prove live balance.
2. Keep Google/Facebook marked unavailable until real OAuth handlers and SDK initiation contract are implemented and tested. Current routes are stubs.
3. Do not put `users:admin` keys in browser/mobile builds. Existing server integrations using `/v1/users/*` need an owner-issued scoped key and migration before backend rollout.
4. Existing unlimited token/session policies are not changed by this work. Run the duplicate-identity preflight against a safe production snapshot before migration 017.

## Continuation status, 2026-12-04 (current; supersedes the table above)
| ID | Status | Remaining |
|---|---|---|
| A01 | done | — |
| A02 | in-progress | OAuth (approval needed, ADR-0003), dispatch-time recheck, Retry-After header |
| A03 | in-progress | login throttling, aggregate limits, unblock |
| A04 | approval | provider evidence; sender; package and tariff management |
| A05 | in-progress | email quota and usage metrics, explicit routing |
| A06 | in-progress | uniqueness, email normalization |
| A07 | in-progress | session-bound reauthentication (was marked passed) |
| A08 | in-progress | usage metrics, block management, Hormuud budget configuration |
| A09 | passed | 015-019 and 021 applied to Development and Staging; 020 deliberately unregistered |
| A10 | passed | candidates tested; not published |
| A11 | in-progress | open security findings; no live providers |
| A12 | in-progress | final handover after the above |

## Continuation checkpoint — 6 December 2026 (current)
The 4 December continuation table remains authoritative for unfinished acceptance; the older top table is historical. ADR-0003 is **approved**. Current repository already contains OAuth redirect/PKCE handoff and migrations 020, 022 and 023; do not repeat the earlier stub implementation or edit migrations 015–019/021 already applied to shared stages.

- A02 `in-progress`: completed missing Google/Facebook owner redirect allowlist and registration controls; expanded mock handoff test to both providers. Final independent fixture rerun pending.
- A03/A05 `in-progress`: added optional independent email project hour/day/rolling-30-day quotas in existing email JSON policy, enforced inside serialized OTP admission before dispatch. Zero preserves existing aggregate behavior; frontend controls connected. Different-target/IP bypass test added, rerun pending.
- A04 `approval`: real Hormuud remains disabled pending verified billing/segmentation/account evidence. Existing shared SMS gate is wired into auth messaging and notifications; this continuation removes its no-cap accounting failure bypass and refuses invalid pinned integrations instead of fallback. Focused mock/local test evidence being consolidated.
- A07 `in-progress`: fresh-session acceptance exposed nullable password-hash decoding failure; repository now coalesces NULL hashes for passwordless accounts. Targeted rerun pending.
- A09/A11 `in-progress`: full disposable local Go gate failed two checks (passwordless reauth and retained SMS audit table classification). Both fixes are in the tree; focused disposable gate now running. No shared database or API startup used.
- SDK JavaScript full suite/typecheck: **187 passed**, 0 failed (6 December local run). SDKs remain unpublished.
- `git diff --check` detects two pre-existing Markdown hard-break trailing spaces in docs/auth.md; unrelated documentation was preserved.

### 6 December verification update
Focused disposable gate: all six affected packages passed after the two fixes. Frontend build passed; auth UI 11/11; JS SDK 187/187. Email aggregate quota implementation is `passed` locally, pending independent review. The final full Go and Flutter regressions are running. A02 owner OAuth allowlist/registration UI is implemented; both mock-provider handoffs are covered in the focused backend gate. These results do not authorize shared-stage migrations or live provider delivery.
Flutter SDK regression on 6 December: **237 passed**, 0 failed. Both candidates remain 0.5.2 unpublished.

### 6 December review and final regression evidence
- Full `.run/gate.sh` passed after the first two repairs, with disposable database fixtures enabled. JS187, Flutter237, frontend build and auth UI11 passed.
- Independent reviewer `/root/independent_final_review` found no new blocker in email project quotas, fail-closed SMS gate/pinned routing, nullable password-hash lookup, or OAuth owner allowlist controls. These scoped implementations are independently reviewed locally. A05 aggregate email quota criterion is `done`; overall A05 routing/delivery criteria remain subject to the existing acceptance matrix.
- Review additionally identified password-reset policy downgrade and non-atomic password/session/OTP effects. Reset now enforces persisted minimum/strong policy and bcrypt byte bound before hashing; password update, session revocation and challenge consumption share one transaction with destination/project/purpose binding. Legacy actorless reset challenges remain valid only for the matching email and project. Focused disposable extauth tests/repository passed; explicit weak-password test rerun underway. Reset criterion remains `passed` pending follow-up independent review of the policy adjustment.
The final explicit weak-password reset fixture passed, and `go vet ./internal/modules/extauth/... ./internal/modules/auth/... ./pkg/event/...` passed. Independent follow-up review found no scoped reset defect; password-reset policy and transactional completion criterion is now `done` locally. Remaining broader A07/session and release criteria are not implied complete.

## Status 2026-12-07 (current; supersedes earlier tables)
| ID | Status | Remaining |
|---|---|---|
| A01 | done | — |
| A02 | passed | OAuth handoff (ADR-0003) implemented; live provider test pending owner |
| A03 | passed | login throttling, session-bound reauth, enumeration fixes |
| A04 | approval | Hormuud sending stays disabled pending provider contract evidence; ledger, limits, credit management built |
| A05 | passed | dispatch-time gate, email channel policy |
| A06 | passed | — |
| A07 | passed | session-bound reauthentication |
| A08 | passed | usage metrics, SMS limits, credit management, OAuth settings |
| A09 | passed | 015-023 applied to Development (after backup) and Staging |
| A10 | passed | SDK 0.5.2 candidates with OAuth start/complete; not published |
| A11 | passed | independent reviews; live providers outstanding |
| A12 | approval | owner live checks and release confirmation |
