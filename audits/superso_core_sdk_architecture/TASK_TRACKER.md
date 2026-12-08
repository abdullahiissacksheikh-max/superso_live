# Task tracker — AUDIT-01

Registered as [AUDIT-01](../../work/tasks/AUDIT-01.md) in the [task registry](../../work/TASK_REGISTRY.md) before investigation (2026-12-08). Lifecycle: `pending → in-progress → approval → passed → done`. "done" here means the investigation deliverable is complete and independently reviewed; it does not mean any defect is fixed (nothing was implemented).

| ID | Task | Status | Coverage (denominator stated) | Evidence | Blocker |
|---|---|---|---|---|---|
| AUDIT-01-01 | Startup sequence, placement decision, task registration | done | 8/8 startup documents read | task record | — |
| AUDIT-01-02 | Backend route inventory | done | 681/681 registrations in 24 route files + `main.go` (273 `/v1`; corrected after review B) | [BACKEND_ROUTE_INVENTORY](BACKEND_ROUTE_INVENTORY.md) | parser is static (limitation recorded) |
| AUDIT-01-03 | Published artifact provenance (npm + pub.dev) | done | 2/2 artifacts verified against registry digests | [TEST_EVIDENCE](TEST_EVIDENCE.md) E1-E4 | — |
| AUDIT-01-04 | JS SDK full audit | done | 853/853 callables classified via the published-artifact manifest; 171 runtime URL cases | [JAVASCRIPT_SDK_FULL_AUDIT](JAVASCRIPT_SDK_FULL_AUDIT.md) | — |
| AUDIT-01-05 | Flutter SDK full audit | done | 1035/1035 callables via manifest; 114 runtime URL cases | [FLUTTER_SDK_FULL_AUDIT](FLUTTER_SDK_FULL_AUDIT.md) | — |
| AUDIT-01-06 | Unified base URL (both SDKs, edge cases, WS/media/storage, leakage) | done | 10 base variants × traced operations; 19/19 payment routes runtime-verified in both SDKs | [UNIFIED_BASE_URL_AUDIT](UNIFIED_BASE_URL_AUDIT.md) | — |
| AUDIT-01-07 | Payment mapping (WaafiPay + Stripe) | done | 19/19 routes mapped to both SDKs; auth/ownership/idempotency per route | [PAYMENT_ARCHITECTURE_AUDIT](PAYMENT_ARCHITECTURE_AUDIT.md) | real payments forbidden (not needed) |
| AUDIT-01-08 | Miftax `baseUrl` error root cause | done | 1 string origin found (2 SDK copies), wrapper 0 matches | [MIFTAX_ROOT_CAUSE_REPORT](MIFTAX_ROOT_CAUSE_REPORT.md) | Miftax-side link unverified by rule (no access) |
| AUDIT-01-09 | `users:admin` occurrences and 403 explanation | done | 47 files containing the string reviewed | [USERS_ADMIN_AUTHORIZATION_AUDIT](USERS_ADMIN_AUTHORIZATION_AUDIT.md) | — |
| AUDIT-01-10 | User-management endpoint inventory + authorization matrix | done | 6/6 routes × 16 actors = 96 cells + 5 checks, 101/101 as expected | same + `evidence/` | — |
| AUDIT-01-11 | API key security | done | all `/v1` key paths (273 routes) classified by middleware | [API_KEY_SECURITY_AUDIT](API_KEY_SECURITY_AUDIT.md) | Nginx log format needs sudo (not requested) |
| AUDIT-01-12 | Dual-SDK parity matrix | done | 273/273 `/v1` routes; 6 unmatched SDK calls listed | [SDK_FEATURE_PARITY_MATRIX](SDK_FEATURE_PARITY_MATRIX.md) | — |
| AUDIT-01-13 | Read-only Production verification | done | 16 unauthenticated requests; running commit proven by build info | [PRODUCTION_VERIFICATION](PRODUCTION_VERIFICATION.md) | authenticated checks need credentials (owner) |
| AUDIT-01-14 | Authentication regression review | done | 33/33 `/v1/auth` routes compared across SDKs | [AUTHENTICATION_REGRESSION_AUDIT](AUTHENTICATION_REGRESSION_AUDIT.md) | live providers not tested |
| AUDIT-01-15 | Test evidence | done | 15 evidence items | [TEST_EVIDENCE](TEST_EVIDENCE.md) | — |
| AUDIT-01-16 | Defect register | done | 22 findings, each with ID/severity/file:line/commit/reproduction/evidence/root cause/classification/review | [DEFECT_REGISTER](DEFECT_REGISTER.md) | — |
| AUDIT-01-17 | Independent QA | done | 2 AI reviewers, 22/22 findings reviewed (AUD-022 raised by a reviewer) | [INDEPENDENT_QA_REPORT](INDEPENDENT_QA_REPORT.md) | owner (human) review open |
| AUDIT-01-18 | 0.5.3 remediation proposal | done | 16 items mapped to findings | [PROPOSED_IMPLEMENTATION_PLAN](PROPOSED_IMPLEMENTATION_PLAN.md) | owner approval required to implement |
| AUDIT-01-19 | Final report and documentation checker | done | 19/19 owner-listed files delivered | [FINAL_AUDIT_REPORT](FINAL_AUDIT_REPORT.md) | — |

Summary: 19/19 sub-tasks done. AUDIT-01 overall moves to `approval` (decision: owner approves or rejects the remediation plan; reviewer: project owner).
