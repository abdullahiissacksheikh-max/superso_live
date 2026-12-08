# Final acceptance checklist (mission definition of done)

✔ = done and verified · ◐ = done with an open item · ✘ = not done

| # | Criterion | State | Evidence / open item |
|---|---|---|---|
| 1 | Required independent reviews pass | ◐ | all AI reviews PASS / PASS-WITH-CORRECTIONS with corrections applied ([record](INDEPENDENT_SECURITY_REVIEW_FINAL.md), [QA](INDEPENDENT_QA_FINAL_REPORT.md)); **human review not performed** |
| 2 | Superso Live changes committed and pushed | ◐ | all code commits pushed (`main` = `a62c4f7`, [evidence](GITHUB_RELEASE_EVIDENCE.md)); **mission records (`audits/`, `work/tasks/ARCH-*`, parity tool) not yet committed — owner approval requested**; `skills/` sources untracked (owner decision) |
| 3 | Approved backend and frontend releases deployed to the VPS | ✔ | 6 releases, last `a62c4f7` ([VPS](VPS_DEPLOYMENT_REPORT.md)) |
| 4 | Production verification passes | ◐ | release smoke, migrations, black-box checks pass ([report](PRODUCTION_VERIFICATION_REPORT.md)); **key-based check pending owner** (script ready, Staging dry run 14/14) |
| 5 | JavaScript SDK changes committed and pushed | ✔ | `superso_sdk` `03c3b2d` |
| 6 | GitHub Actions publishes the approved npm releases | ✔ | runs `48017170167`, `48024300592`, `48075247406` |
| 7 | Published npm artifacts verified | ✔ | integrity, gitHead, dist = source, secret scan ([npm](NPM_PUBLICATION_REPORT.md)) |
| 8 | Flutter SDK changes committed and pushed | ✔ | `superso_live` `a62c4f7`; release repo `a2f236e` |
| 9 | Approved Flutter releases published to pub.dev | ✔ | 0.5.3, 0.5.4, 0.6.0 |
| 10 | Published Flutter artifacts verified | ✔ | archive = release commit ([pub.dev](PUB_DEV_PUBLICATION_REPORT.md)) |
| 11 | Both SDK skills updated and verified | ✔ | 0.6.0 synced, reviewed, all gates ([skills](SDK_SKILLS_FINAL_VERIFICATION.md)) |
| 12 | Supported external API parity gate passes completely | ✘ | JS = Flutter (0 diffs), 0 phantom routes; **gate fails only on 12 notification routes awaiting the owner's per-route disposition** ([parity](DUAL_SDK_PARITY_FINAL_REPORT.md)) |
| 13 | Fresh external project tests pass | ✔ | JS 9/9 and Flutter pass against Staging with published 0.6.0 ([report](FRESH_EXTERNAL_PROJECT_TEST_REPORT.md)) |
| 14 | All living documentation current | ◐ | status, registry, handover, release registry, index updated; docs checker run; plan-14 skill fresh-project agent acceptance not run |
| 15 | All mandatory child tasks DONE | ✘ | ARCH-02 done; ARCH-03…10, 12, 13 **passed** (not done: they await the open owner items / human review per the lifecycle); ARCH-11 in-progress; ARCH-14 pending |
| 16 | Final end-to-end audit complete | ✔ | [FINAL_END_TO_END_AUDIT](FINAL_END_TO_END_AUDIT.md) |

**Not 100 % complete.** Remaining items need the owner: Production key check, 12 route dispositions, payment transition sign-off, ARCH-14 decision, signed-in dashboard check, human security review, approval to commit the records.
