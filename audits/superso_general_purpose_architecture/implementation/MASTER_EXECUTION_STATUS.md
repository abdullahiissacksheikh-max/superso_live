# Master execution status — ARCH-01 implementation

Updated 2026-12-08 (end of mission day). Parent: [ARCH-01](../../../work/tasks/ARCH-01.md) — **in-progress, open items need the owner** (see bottom). Only verified results are marked passed; nothing is marked done while an owner item, a human review or a Production key check is open.

| Task | Workstream | Status | Evidence |
|---|---|---|---|
| ARCH-02 | Phase 0 second plan review | done | reviewer R2 PASS-WITH-CORRECTIONS; corrections applied ([20](../20_INDEPENDENT_SECURITY_REVIEW.md)) |
| ARCH-03 | A0 database rules enforcement | passed — deployed `2438cdd` 04:28 UTC | [A0 report](A0_DATABASE_SECURITY_REPORT.md), [VPS](VPS_DEPLOYMENT_REPORT.md) |
| ARCH-04 | A0b realtime + collection security | passed — deployed `2438cdd` | [A0b report](A0B_REALTIME_SECURITY_REPORT.md) |
| ARCH-05 | A — SDK 0.5.3 fixes | passed — npm + pub.dev 0.5.3 published and verified; skills 0.5.3 synced and reviewed | [npm](NPM_PUBLICATION_REPORT.md), [pub.dev](PUB_DEV_PUBLICATION_REPORT.md), [skills](SDK_SKILLS_FINAL_VERIFICATION.md) |
| ARCH-06 | A-compat `/v1/v1` alias | passed — deployed `f8c71de`; removal due by 2027-03-31 | [VPS](VPS_DEPLOYMENT_REPORT.md) |
| ARCH-07 | B — payment security (+0.5.4) | passed — deployed `1e8d068`; SDK 0.5.4 published + verified; skills 0.5.4 reviewed; **transition read sign-off open** | [report](PAYMENT_SECURITY_IMPLEMENTATION_REPORT.md) |
| ARCH-08 | C — generic authorization | passed — deployed `20b7625` 13:38 UTC; existing projects report-only | [report](AUTHORIZATION_IMPLEMENTATION_REPORT.md) |
| ARCH-09 | D — dashboard | passed — deployed (build `a62c4f7`, code `7b48b2b`) 13:55 UTC; signed-in browser check pending owner | [report](FRONTEND_IMPLEMENTATION_REPORT.md) |
| ARCH-10 | E — parity gate, 0.6.0, skills | passed — SDK 0.6.0 published + verified (npm run `48075247406`, pub.dev `a2f236e`); skills 0.6.0 synced + reviewed; fresh external tests pass; **parity gate FAIL pending owner decision on 12 notification routes** | [JS](JAVASCRIPT_SDK_FINAL_REPORT.md), [Flutter](FLUTTER_SDK_FINAL_REPORT.md), [parity](DUAL_SDK_PARITY_FINAL_REPORT.md), [fresh](FRESH_EXTERNAL_PROJECT_TEST_REPORT.md) |
| ARCH-11 | F — QA, releases, final audit | in-progress — independent QA PASS-WITH-OPEN-ITEMS; final reports written; Production key check pending owner | [QA](INDEPENDENT_QA_FINAL_REPORT.md), [final audit](FINAL_END_TO_END_AUDIT.md), [checklist](FINAL_ACCEPTANCE_CHECKLIST.md) |
| ARCH-12 | pre-existing email_service data race | passed — deployed with `1e8d068` | [payments report](PAYMENT_SECURITY_IMPLEMENTATION_REPORT.md) |
| ARCH-13 | dashboard tenant isolation (critical, found during C) | passed — deployed `790d099` 13:14 UTC; Production had 1 developer account (no exposure) | [task](../../../work/tasks/ARCH-13.md) |
| ARCH-14 | token aud/typ + HKDF keys | pending — owner decision | [task](../../../work/tasks/ARCH-14.md) |

**Production:** backend and dashboard `a62c4f7` since 2026-12-08 13:55 UTC ([VPS](VPS_DEPLOYMENT_REPORT.md), [migrations/rollback](MIGRATION_AND_ROLLBACK_EVIDENCE.md), [verification](PRODUCTION_VERIFICATION_REPORT.md)). **SDKs:** npm `supersosdk` 0.6.0 and pub.dev `superso_flutter_sdk` 0.6.0. **Skills:** 0.6.0 (ZIPs in `skills/dist`). GitHub evidence: [GITHUB_RELEASE_EVIDENCE](GITHUB_RELEASE_EVIDENCE.md). Traceability: [REQUIREMENTS_TRACEABILITY_MATRIX](REQUIREMENTS_TRACEABILITY_MATRIX.md). Security: [INDEPENDENT_SECURITY_REVIEW_FINAL](INDEPENDENT_SECURITY_REVIEW_FINAL.md). API: [API_CONTRACT_FINAL_INVENTORY](API_CONTRACT_FINAL_INVENTORY.md).

**Open owner items:** (1) Production key-based check (script ready, Staging dry run 14/14); (2) dispositions for 12 notification routes (parity gate); (3) sign-off on payment key-only transition reads; (4) ARCH-14 decision; (5) signed-in dashboard check; (6) human security review; (7) approval to commit the mission records (`audits/`, `work/tasks/ARCH-*`, parity tool; `skills/` sources need an owner decision because `skills/dist` is git-ignored).
