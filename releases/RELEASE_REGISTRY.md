# Release registry

No releases are recorded. No tags exist at 2026-12-04; earlier deployments are described in historical reports and are not reconstructed.

| Release | Component | Commit | Manifest | State |
|---|---|---|---|---|
| AUTH VNEXT candidate 7 | platform | uncommitted on `c167bce` | [manifest](reports/AUTHVNEXT-candidate-7.md) | superseded by the 34d0d57 release row |
| Superso Live 34d0d57 | platform (API, dashboard, migrations auth 015-023) | 34d0d57 | [manifest](reports/AUTHVNEXT-candidate-7.md) | **deployed to Production 2026-12-07 08:24 UTC**; previous c167bce |
| superso_flutter_sdk 0.5.2 | Flutter SDK | superso_flutter_sdk a903523 | pub.dev | published 2026-12-07 |
| supersosdk 0.5.2 | JavaScript SDK | superso_sdk d2ef19d | npm | published 2026-12-07; latest tag; fresh install verified |

## ARCH-01 implementation releases — 8 December 2026

Evidence: [VPS deployment report](../audits/superso_general_purpose_architecture/implementation/VPS_DEPLOYMENT_REPORT.md), [npm](../audits/superso_general_purpose_architecture/implementation/NPM_PUBLICATION_REPORT.md), [pub.dev](../audits/superso_general_purpose_architecture/implementation/PUB_DEV_PUBLICATION_REPORT.md), [skills](../audits/superso_general_purpose_architecture/implementation/SDK_SKILLS_FINAL_VERIFICATION.md), [GitHub evidence](../audits/superso_general_purpose_architecture/implementation/GITHUB_RELEASE_EVIDENCE.md).

| Release | Component | Commit | State |
|---|---|---|---|
| Superso Live 2438cdd | API (A0/A0b security) | 2438cdd | **deployed to Production 2026-12-08 04:28 UTC**; previous 69b62a4 |
| Superso Live f8c71de | API (/v1/v1 compatibility alias) | f8c71de | deployed 08:14 UTC |
| Superso Live 1e8d068 | API + migrations payment_003, stripe_009, stripe_010 | 1e8d068 | deployed 08:51 UTC |
| Superso Live 790d099 | API (dashboard tenant isolation hotfix) | 01e2da9, 790d099 | deployed 13:14 UTC |
| Superso Live 20b7625 | API + migrations apikey_003, authz_001 | 20b7625 | deployed 13:38 UTC |
| Superso Live a62c4f7 | API + dashboard (security settings) | 7b48b2b, a62c4f7 | deployed 2026-12-08 13:55 UTC (superseded by b101644) |
| Superso Live b101644 | API + migration authz_002 + dashboard (closure release, ARCH-14) | b101644 | **deployed 2026-12-08 19:43 UTC (current Production)**; backup superso-pre-b101644-20261208T194207Z |
| supersosdk 0.5.3 / 0.5.4 / 0.6.0 / 0.7.0 | JavaScript SDK | superso_sdk 7bcd397 / 01c3c63 / 03c3b2d / 395ee80 | published via GitHub Actions runs 48017170167 / 48024300592 / 48075247406 / 48145681478; 0.7.0 = latest; artifacts verified |
| superso_flutter_sdk 0.5.3 / 0.5.4 / 0.6.0 / 0.7.0 | Flutter SDK | release repo 97b0174 / d807fc4 / a2f236e / 8b5cd29 | published to pub.dev; 0.7.0 = latest; artifacts verified |
| skills 0.5.3 / 0.5.4 / 0.6.0 / 0.7.0 (r3) | official AI skills (both) | skills/ sources committed; ZIPs in skills/dist (git-ignored) | packed and independently reviewed (AI); 0.7.0 r3 ZIPs (mandatory integration policy) superso-sdk ed2e4a80…, superso-flutter-sdk 171ac43f…; r1 and r2 superseded |
