# Final acceptance checklist (mission definition of done)

Updated 2026-12-09 after the closure release. ✔ = done and verified · ◐ = done with an open item · ✘ = not done. Nothing is marked done while an owner item, a human review or an unverified claim is open.

| # | Criterion | State | Evidence / open item |
|---|---|---|---|
| 1 | Required independent reviews pass | ◐ | AI reviews: ARCH reviews PASS / PASS-WITH-CORRECTIONS; closure review round 1 FAIL → fixed → round 2 PASS-WITH-CORRECTIONS ([CLOSURE_SECURITY_REVIEW](CLOSURE_SECURITY_REVIEW.md)); skills 0.7.0 review PASS-WITH-CORRECTIONS ([review](../../../work/initiatives/SDK-SKILLS/review-0.7.0.md)). **A human security review has not been performed: external acceptance requirement.** |
| 2 | Superso Live changes committed and pushed | ✔ | code `b101644`; mission records, evidence, canonical files and skills 0.7.0 r2 sources `85f4354`, all on `main` and pushed ([evidence](GITHUB_RELEASE_EVIDENCE.md)); skills ZIPs and the `backend/api` binary are intentionally not in Git |
| 3 | Approved backend and frontend releases deployed to the VPS | ✔ | 7 releases, last `b101644` 2026-12-08 19:43 UTC ([VPS](VPS_DEPLOYMENT_REPORT.md)) |
| 4 | Production verification passes | ✔ | release smoke, migrations, key-based check 14/14 + closure checks 6/6 with a disposable project (deleted) ([report](PRODUCTION_VERIFICATION_REPORT.md)) |
| 5 | JavaScript SDK changes committed and pushed | ✔ | `superso_sdk` `395ee80` |
| 6 | GitHub Actions publishes the approved npm releases | ✔ | runs `48017170167`, `48024300592`, `48075247406`, `48145681478` (0.7.0) |
| 7 | Published npm artifacts verified | ✔ | 0.7.0 integrity/shasum, fresh external project 27/27 ([npm](NPM_PUBLICATION_REPORT.md)). Erratum: the published 0.7.0 README/JSDoc say `preferences.list()` is trusted-key-only; only `listAll()` is (the skills carry the correct statement; fix in the next SDK release, tracked). |
| 8 | Flutter SDK changes committed and pushed | ✔ | `superso_live` `b101644`; release repo `8b5cd29` |
| 9 | Approved Flutter releases published to pub.dev | ✔ | 0.5.3, 0.5.4, 0.6.0, 0.7.0 |
| 10 | Published Flutter artifacts verified | ✔ | 0.7.0 archive hash recorded; fresh package resolved it from pub.dev ([pub.dev](PUB_DEV_PUBLICATION_REPORT.md)) |
| 11 | Both SDK skills updated and verified | ✔ | 0.7.0 **revision 3** packed with the owner-mandated `MANDATORY_INTEGRATION_POLICY.md` as first read (superso-sdk `ed2e4a80…`, superso-flutter-sdk `171ac43f…`; r2 `b6e95dd6…`/`5926ba7f…` superseded; the r3 policy change itself was spot-checked by the lead and was not independently re-reviewed): validate 0 errors, unittests 22, verify-dist 0 errors, both verify.sh pass; revision 1 independent review PASS-WITH-CORRECTIONS, revision 2 independent re-review (AI) **PASS-WITH-CORRECTIONS**, round-1 findings confirmed fixed ([review](../../../work/initiatives/SDK-SKILLS/review-0.7.0.md)). Four low items deferred to the next skill revision (a sentence fragment, stale line numbers in 8 table rows, a confusingly named manifest field, a stale `skillReleaseStatus` string). Live backend behaviour is labelled unverified by the skill tests; actual AI-client skill discovery not tested. |
| 12 | Supported external API parity gate passes completely | ✔ | PASS: backend 275, JS 260, Flutter 260, 0 unexplained, 30 explained (4 owner-approved compatibility aliases) ([parity_gate_070](evidence/parity_gate_070.md), [classification](NOTIFICATION_ROUTE_CLASSIFICATION.md)) |
| 13 | Fresh external project tests pass | ✔ | JS 0.7.0 27/27; Flutter 0.7.0 passed; 0.6.0 backward compatibility 9/9 (Staging) ([report](FRESH_EXTERNAL_PROJECT_TEST_REPORT.md)). The Staging tests ran on the local API with a separate database, not Production. |
| 14 | All living documentation current | ◐ | status, registry, handover, project status updated; docs checker run; plan-14 fresh-project *agent* skill acceptance not run |
| 15 | All mandatory child tasks DONE | ✘ | ARCH-02 done; ARCH-03…10, 12, 13, 14 and the closure work are **passed** (deployed and verified) but not **done** per the lifecycle: they await the human security review and the open owner items below |
| 16 | Final end-to-end audit complete | ◐ | [FINAL_END_TO_END_AUDIT](FINAL_END_TO_END_AUDIT.md) covers up to `a62c4f7`; the closure addendum is [CLOSURE_LIMITATIONS_ASSESSMENT](CLOSURE_LIMITATIONS_ASSESSMENT.md) |

## Explicitly tracked, not closed

| Item | Owner / state |
|---|---|
| Human security review | external acceptance requirement; not performed |
| `TRUSTED_PROXIES` | Production reports it configured (capabilities endpoint, signed-in dashboard); the value matching the real proxy chain is owner-verified, not read by this mission |
| Report-only enforcement | existing Production projects (2 projects, 3 services each) still report-only; would-deny counts now visible in the dashboard; switching is the owner's decision per project |
| Expired-token payment behaviour | an invalid/expired bearer on a purchase is ignored and the payment is recorded unowned (accepted compatibility risk for 0.5.x SDKs); key-only reads of unowned payments are masked |
| ARCH-14 legacy-token deadline | `TOKEN_LEGACY_UNTIL` unset: pre-release tokens live until natural expiry (unlimited end-user sessions until the session ends). Owner to set after ≥24 h and one refresh window |
| `/v1/v1` alias | removal due on or after 2027-03-31 (ARCH-06) |
| Deploy-account sudo password | exposed on screen during the deploy; owner asked to change it; not in any file or log |
| Minor dashboard defects | "Created -1d ago"; stale trusted-key IP error after toggling; refused document create leaves a default rules row; not fixed |
| Published 0.7.0 docs erratum | `preferences.list()` wording; correct in the skills; fix in the next SDK release |
| Race detector | clean on touched packages after the request-context fixes; one earlier teardown race inside fasthttp's test server shutdown no longer reproduces |
| Unrelated uncommitted work | `supersosdk/` mirror, `docs/*`, `work/*` files of other sessions in this tree were not touched or committed |

**Not 100 % complete.** Open: human security review (external) and the owner items above; deferred low skill items (next skill revision) and the published-0.7.0-docs erratum (next SDK release).
