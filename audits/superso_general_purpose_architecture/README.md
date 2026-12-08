# General-purpose BaaS architecture, authorization simplification and dual SDK remediation — ARCH-01

> **Implementation (2026-12-08):** this plan was approved and implemented — see [implementation/MASTER_EXECUTION_STATUS.md](implementation/MASTER_EXECUTION_STATUS.md). The planning text below is kept as the historical record.


Task: [ARCH-01](../../work/tasks/ARCH-01.md). Date 2026-12-08. **Planning only — no implementation.** Builds on [AUDIT-01](../superso_core_sdk_architecture/README.md). Placement: the owner's mission names this directory and its 21 files; that is the documented justification under the [documentation policy](../../docs/engineering/documentation-policy.md). `audits/` is not scanned by `check-docs.py`; links here are checked separately.

Start with [01_EXECUTIVE_SUMMARY](01_EXECUTIVE_SUMMARY.md) and [21_FINAL_IMPLEMENTATION_PLAN](21_FINAL_IMPLEMENTATION_PLAN.md). Critical new finding ARCH-F01 (database rules not enforced on SDK routes): [08](08_DATABASE_POLICY_SECURITY.md).

| # | Document |
|---|---|
| 01 | [Executive summary](01_EXECUTIVE_SUMMARY.md) |
| 02 | [Current architecture audit](02_CURRENT_ARCHITECTURE_AUDIT.md) |
| 03 | [General-purpose BaaS principles](03_GENERAL_PURPOSE_BAAS_PRINCIPLES.md) |
| 04 | [Authorization options comparison](04_AUTHORIZATION_OPTIONS_COMPARISON.md) |
| 05 | [API key simplification](05_API_KEY_SIMPLIFICATION_PLAN.md) |
| 06 | [users:admin remediation](06_USERS_ADMIN_REMEDIATION_PLAN.md) |
| 07 | [Application-owned roles](07_APPLICATION_OWNED_ROLES_DESIGN.md) |
| 08 | [Database policy security](08_DATABASE_POLICY_SECURITY.md) |
| 09 | [Payment security remediation](09_PAYMENT_SECURITY_REMEDIATION.md) |
| 10 | [Canonical base URL contract](10_CANONICAL_BASE_URL_CONTRACT.md) |
| 11 | [JavaScript SDK remediation](11_JAVASCRIPT_SDK_REMEDIATION.md) |
| 12 | [Flutter SDK remediation](12_FLUTTER_SDK_REMEDIATION.md) |
| 13 | [Dual SDK parity matrix](13_DUAL_SDK_PARITY_MATRIX.md) |
| 14 | [SDK skills update plan](14_SDK_SKILLS_UPDATE_PLAN.md) |
| 15 | [Dashboard UX plan](15_DASHBOARD_UX_PLAN.md) |
| 16 | [Backward compatibility](16_BACKWARD_COMPATIBILITY_PLAN.md) |
| 17 | [Migration and rollback](17_MIGRATION_AND_ROLLBACK_PLAN.md) |
| 18 | [Testing and acceptance](18_TESTING_AND_ACCEPTANCE_PLAN.md) |
| 19 | [GitHub and release](19_GITHUB_AND_RELEASE_PLAN.md) |
| 20 | [Independent security review](20_INDEPENDENT_SECURITY_REVIEW.md) |
| 21 | [Final implementation plan](21_FINAL_IMPLEMENTATION_PLAN.md) |
| — | [evidence/](evidence/README.md) |
