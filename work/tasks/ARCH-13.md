# ARCH-13: Dashboard tenant isolation (cross-developer project access)
Hierarchy: Product → Platform → ARCH-01 → ARCH-13
- Status: passed (deployed to Production 790d099, 2026-12-08 13:14 UTC; independent review PASS after correction)
- Owner: project owner
- Responsible agent: Claude (implementation); independent AI reviewer (verification)
- Found: 2026-12-08 by Claude during ARCH-08 (owner API work); outside the 21-document plan; classified **critical** (owner decision 7: immediate enforcement)
- Affected files: backend/internal/middleware/project_owner.go (new), backend/cmd/api/main.go (guard mount), backend/internal/modules/extauth/tests/arch13_tenant_isolation_test.go
- Commits: `01e2da9` + `790d099` (review correction); contain only this fix; ARCH-08 work stays uncommitted
- Backend/JS SDK/Flutter SDK/JS skill/Flutter skill impact: backend patch; SDKs none (dashboard API only); skills none

## Finding
Several dashboard module routers under `/api/v1/projects/:projectId` (payment, database, Stripe, AI, storage, notifications, API keys, …) checked only that a dashboard session existed. A temporary test proved developer B received 200 for developer A's payment gateway, transactions, database rules and collections, and could write A's gateway. Media and the auth settings services already checked ownership.

## Fix
One guard for every `/api/v1/projects/:projectId/...` route, mounted before all module routers: dashboard session (JWTProtected) + `projects.FindByID(pid, developerID)` (refuses another developer's project). Unknown and foreign projects answer the same 404 `PROJECT_NOT_FOUND`. Super admins are owner-checked too (their documented scope is developer management, login policy and website settings).

## Evidence
- Integration test `TestARCH13DashboardTenantIsolation` (payment, database, Stripe, AI routers): non-owner 404 on reads and writes, gateway unchanged, owner unaffected, unknown project 404, no session 401.
- Committed tree (export of `01e2da9`): build/vet OK; full suite green except the media route-inventory test that needs `docs/` (absent from the export, unrelated).
- Staging (binary built from `01e2da9`, no migrations): [23/23](../../audits/superso_general_purpose_architecture/implementation/evidence/staging_arch13_result.json) — non-owner (Staging super admin) 404 on 9 module routes and on a write; owner unaffected; no session 401.
- Release script: [release-deploy-790d099.sh](../../audits/superso_general_purpose_architecture/implementation/evidence/release-deploy-790d099.sh) — read-only exposure counts (developer accounts, distinct project owners) before activation.
- Independent review (AI): **PASS-WITH-CORRECTIONS** — route coverage complete, path variations fail closed, FindByID semantics and super-admin denial correct, double JWT check harmless; one bypass: the guard re-parsed the id from the raw path case-sensitively while routing is case-insensitive (`/api/v1/PROJECTS/<A>/database/collections/x/projects/<B>` passed the guard as B and reached A's handler; practically infeasible today). Fixed in `790d099` (guard reads the route param), regression test added; Staging re-run on a `790d099` binary: 23/23.
- Release script: `release-deploy-790d099.sh` (replaces the 01e2da9 draft).

## Production
Deployed 2026-12-08 13:14:58 UTC (`790d099`, sha `8507966f…`); read-only exposure counts at release: 1 developer account, 1 distinct project owner, 2 projects — no cross-developer access was possible in Production before the fix. See [VPS report](../../audits/superso_general_purpose_architecture/implementation/VPS_DEPLOYMENT_REPORT.md).

## Session history
- 2026-12-08 Claude: found, fixed, Staging-verified; awaiting review and owner release approval.
- 2026-12-08 Claude: owner approved; pushed and deployed 790d099; smoke OK.
