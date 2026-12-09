# Project status — 7 December 2026

Owner: project owner. Evidence: current repository static reading at `c167bce` plus uncommitted work. ENG-GOV-NEXT documentation mission executed no application tests. The later OPS mission executed authorized disposable local fixtures and SDK mocks only; no shared-stage or provider/production request.

## Release 34d0d57 — 7 December 2026 (current; supersedes the rows below where they differ)
- **Production:** 34d0d57 deployed 08:24 UTC (previous c167bce); migrations auth_015-023 applied; health and readiness 200; backup `/home/deploy/backups/superso-pre-34d0d57-20261207T082406Z`; [manifest and rollback](releases/reports/AUTHVNEXT-candidate-7.md).
- **ENG-013:** Production isolation verified (distinct secrets, local VPS database).
- **SDKs:** both 0.5.2 published and verified by fresh install: npm `supersosdk` (latest) and pub.dev `superso_flutter_sdk`.
- **Unverified:** real SMS, email and Google/Facebook sign-in; authenticated Production checks.
- **Breaking for API consumers:** `/v1/users/*` needs a key with the `users:admin` scope.

| Area | Current record | Evidence boundary |
|---|---|---|
| Operational readiness | [OPS status](work/initiatives/OPS-READINESS/STATUS.md), [evidence](work/initiatives/OPS-READINESS/verification.md) | local qualification actual; external identities/stage/live gates remain approval |
| Engineering operating system | [ENG-GOV-NEXT](work/initiatives/ENG-GOV-NEXT/STATUS.md) | documentation reconciliation and independent review |
| AUTH VNEXT | [canonical status](AUTH_VNEXT_STATUS.md), [task](work/tasks/TASK-AUTH-001.md) | released in 34d0d57; live provider delivery unverified |
| Environments | [matrix](docs/environments/environments.md) | separate Neon Development/Staging and local auth checks recorded historically; not rechecked now |
| Release | [registry](releases/RELEASE_REGISTRY.md) | 34d0d57 deployed to Production 2026-12-07 under owner authorization |
| Tool integrations | [toolkit](docs/engineering/tools/README.md) | discovery/version evidence separated from functional and permission checks |

Historical results: local authentication30/30 and later dashboard116/116, JS180, Flutter230, Go288/0/1 were reported on 4 December. The AUTH6 December continuation reports disposable Go gate and later targeted reset checks/vet passing, JS187, Flutter237, auth UI11 and frontend build passing. These are linked historical records, not tests performed by ENG-GOV-NEXT.

The accepted Development JWT risk remains unchanged. Production isolation, backups, live provider billing/delivery, CI/branch protection and release readiness remain separate owner/implementation gates. Neither tool installation nor completed governance documents passes these gates. Superso remains its own BaaS with official JS/Flutter SDKs; Functions documentation is not an implemented service.

OPS7December:114backend test/subtest passes over7packages, JS187, Flutter237; synthetic testmail5cases and clipboard5policy groups; disposable Beads/jj and RTK output/error tests passed. These qualify synthetic/local scopes only. Development → Staging → Owner Release Approval → Production is mandatory, with implementation/verification/deployment separately tracked.

## ARCH-01 implementation — 8 December 2026
Production `b101644` (backend + dashboard) since 2026-12-08 19:43 UTC; SDKs 0.7.0 (npm, pub.dev); skills 0.7.0 (revision 2). Authorization model: project policies (owner/owner_field/role/any/all) with roles in the application's own collections, trusted server keys, report-only transition for existing projects; closure release added user-scoped notification preferences/devices, owner-only payment reads, token audience/type separation (ARCH-14), realtime ownership filtering, peer-admin protection and would-deny counts. Status and tracked open items (human security review, TRUSTED_PROXIES value, report-only enforcement, legacy-token deadline, expired-token payment behaviour): [MASTER_EXECUTION_STATUS](audits/superso_general_purpose_architecture/implementation/MASTER_EXECUTION_STATUS.md), [FINAL_ACCEPTANCE_CHECKLIST](audits/superso_general_purpose_architecture/implementation/FINAL_ACCEPTANCE_CHECKLIST.md).
