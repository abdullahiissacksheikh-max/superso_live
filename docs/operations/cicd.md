# CI/CD design and access controls

Status: platform pipeline proposed; SDK publication workflow exists in the current worktree but remote activation is unverified. Owner: project owner. Static review: 2026-12-06.

## Current mechanism (repository and reported evidence)
Operator-run: push → VPS fast-forward pull → `go build` / Vite build on the VPS → staged activation → systemd restart → health checks. See [deployment](deployment.md).

## Proposed pipeline (GitHub, the existing host)
PR → static analysis → tests → security checks (dependency, secret scan) → build artifacts → isolated staging → acceptance → manual owner approval → production → health verification. Any failed or missing step stops the pipeline.

| Control | Proposal |
|---|---|
| Jobs on PR | `go vet`, `go test` (service PostgreSQL), frontend build and tests, JS and Flutter SDK tests |
| Secrets | per protected environment; PR jobs get none |
| Permissions | read-only token by default; deploy credential only in production environment |
| Approval | production environment requires the owner |
| Artifacts | API binary built once with digest and `go version -m`; retain current and previous releases at minimum |
| Frontend | API URL is compiled in, so build one artifact per environment from the same commit and record each digest |
| Roles | author, reviewer, release operator, approver |

## Historical platform-pipeline assessment — 6 December 2026 (superseded where noted)
No required checks or branch protection were remotely verified. Historical operator builds occurred on the VPS; this is reported history, not current live evidence. Local candidate manifests may record digests, but no verified production deployment trail is established. Adopting the platform pipeline needs a separate approved mission.

The worktree contains [SDK publish workflow](../../supersosdk/.github/workflows/publish-npm.yml): manual `workflow_dispatch`, main-only guard, `npm-release` environment, typecheck/build/test/pack checks, then publish. Its placement under the SDK tree is source presence only; whether it is committed, installed in the publishing repository, configured with trusted publishing or protected environment reviewers is unverified. No workflow was run or changed here. Do not describe this as a functioning platform CI/CD pipeline.

## Evidence and tool gate

Use [terminal toolkit](../engineering/tools/terminal-toolkit.md) to select lint/security tools in a separately authorized implementation task. Rule downloads, provider calls and publication are not authorized by tool installation. An artifact is releasable only after the exact candidate and environment checks in the [release manifest](../../releases/RELEASE_TEMPLATE.md) pass. Documentation is not automated enforcement.

## Fresh read-only automation qualification — 7 December 2026

[Actual publisher/auth evidence](../../work/initiatives/OPS-READINESS/release-automation-evidence.md) supersedes the earlier remote-activation unknowns above: existing GitHub CLI and SSH authenticate the expected owner; canonical SDK source scopes match existing dedicated release repository main commits. JS manual publish workflow exists remotely with id-token permission and npm-release, but0runs; environment metadata has no protection rules/branch policy. Owner approval remains a documented requirement, not a technically enforced environment gate. No npm OIDC success is established. Flutter's inspected release tree/API has no workflows; owner-reported prepared publishing needs exact workflow location or separately authorized implementation. Both registries report0.5.2; publication existence does not identify its authentication mechanism.

No platform pipeline was created, workflow dispatched, package published or environment protection changed. SDK workflow presence/configuration is not an operational platform deployment pipeline. Future approved releases must verify actual run head_sha against candidate and record OIDC/job/publication evidence.

## Final continuity classification — owner clarification

The [authoritative Master Runbook](SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) establishes the existing operator-driven release workflow and historical successful deployment/restore evidence. Unattended VPS CI/CD is a separate unverified/deferred capability, not a reason to reinvestigate/rebuild the established VPS. Prior statements about missing automated deployment evidence do not mean operator deployment is unavailable.

Flutter pub.dev publication is owner-confirmed and recorded0.5.2; absent GitHub Actions limits only optional automatic publishing. npm OIDC is configured and awaiting its first genuinely needed release, without a test-only version/dispatch. These automation enhancements do not block unrelated features. Keep genuine candidate, Staging, migration/backup, scoped-security and owner release gates. [Release management](release.md) documents each SDK independently.

## Permanent pull-request CI — prepared 24 December 2026 (ENG-049)

`.github/workflows/ci.yml` is prepared on local branch `prep/permanent-ci`; it is **not pushed or active**. It runs on pull requests to `main`, `feature/coordinated-integration` and `integration/**`, on pushes to the first two, and by manual dispatch. Five jobs: backend (`go mod verify`, build, `go vet ./...`, offline `go test ./...`), docs (read-only checker, its self-tests, engineering-tool node tests), JS SDK (typecheck, build, tests, network guard, `npm pack --dry-run`), Flutter SDK (analyze, tests) and dashboard (offline tests, build). It reuses the `candidate-ci.yml` controls: pinned action SHAs, `contents: read`, no persisted checkout credentials, no secrets, environments or OIDC, and the private-repository billing guard (`SUPERSO_CI_INCLUDED_RUNS`; a skipped job is not a pass). It never publishes, deploys or migrates. `candidate-ci.yml` remains the rc/platform-* candidate gate; SDK publication stays with the existing manual workflows.

Every step was run locally and `actionlint` is clean; exact results, the one explicit Go test exclusion, known flaky/red items and the owner decisions (activation, billing variable, required checks) are in [ENG-049](../../work/tasks/ENG-049.md). Required-check branch protection remains a proposed remote setting, not enforcement.

## CI activation readiness — 25 December 2026 (ENG-049, branch `prep/ci-activation`)

Prepared locally from `integration/final-completion`; not pushed, no variable, secret or protection changed, no workflow triggered. Read-only `gh` evidence of 25 December 2026: repository private; only `SUPERSO_RC_INCLUDED_RUNS=true` is set; every `ci.yml` run for PR #17 (`integration/final-completion` → `main`) concluded `skipped`; `GET …/branches/main/protection` and `GET …/rulesets` both return HTTP 403 "Upgrade to GitHub Pro or make this repository public".

### Skipped-is-green hole closed
GitHub counts a job skipped by a job-level `if` as passing for a required check, so the five heavy jobs must never be the required checks. `ci.yml` now ends with the aggregate job **`CI required gate`** (`needs` all five, `if: always()`, ubuntu, seconds). It fails unless every heavy job's result is `success`; when the billing variable is unset it fails with the error "CI not activated" and points here. It is the only check to require. Validated with `actionlint` and a local simulation of the gate script (all-skipped → exit 1, all-success → 0, one failure → 1). Until activation every CI run shows red; that is intended.

### Gaps covered in the same gate
- Functions dashboard and api-client UI suites (`npm run test:functions`, `frontend/tests/functions/run-all.mjs`): added to the dashboard job. Harness tools are installed without lifecycle scripts at exact versions jsdom 25.0.1, esbuild 0.25.12, axe-core 4.14.1 (transitive versions are not locked). Local: 36 entries, 300 pass, 0 fail; install 13 s plus 19 s of tests.
- Deploy-script Python tests (`deploy/functions/systemd/test_render.py`, `deploy/functions/test_qualify_host.py`, `deploy/functions/guest/test_init_args.py`, `deploy/staging/test_stage.py`, `deploy/staging/test_receipt.py`): added to the docs job; stdlib only, all pass locally in seconds.
- r2b Linux-only Go files: the backend job already runs `go vet ./...` and `go test ./...` on `ubuntu-24.04` as the non-root `runner` user, so `*_linux.go` files and `//go:build linux` tests are compiled and run there once r2b (`4d949dd`) is merged. r2b is not yet an ancestor of `integration/final-completion`. A local Linux non-root container run of r2b's full backend suite was attempted and did **not** complete: the host disk was 99% full and the VM returned I/O errors. No local Linux result exists. The first hosted run after activation is the evidence. If a Linux-only test needs root or KVM and fails as `runner`, fix or skip that test in code; do not exclude it in the workflow.

### Billing requirement
| Item | Value |
|---|---|
| Plan | Not exposed by `gh api users/…` (`plan: null`). The 403 on branch protection implies **GitHub Free**: 2,000 included Linux minutes a month for private repositories. GitHub Pro includes 3,000. |
| Runner | `ubuntu-24.04` standard runner, multiplier 1×. Each job is billed separately, rounded up to whole minutes. |
| Calibration | Hosted candidate `verify` job (subset: Go build, four packages, SDK tests, dashboard build): 2–4 min, 7 runs on 20–23 December 2026. |
| Estimated billed minutes per run | backend about 12 (estimate, not measured: uncached module download, `go build`, `go vet` and `go test` of about 121 packages on a 2-vCPU runner), docs 1, js-sdk 2, flutter-sdk 5, dashboard 2, gate 1 → about 23 billed minutes |
| Gate-only run (variable unset) | 1 min |
| Volume, last 30 days | 28 pushes to `main` (repository activity API); 16 PRs opened; PR #17 alone produced 18 `pull_request` runs in about 14 hours. Estimate about 130 runs a month (about 100 PR updates plus 28 pushes). `feature/coordinated-integration` has no remote branch. |
| Monthly estimate | about 3,000 (range 1,600–4,000 for 80–160 runs at 20–25 min) minutes at 130 runs. With `candidate-ci` (about 3 min × 15–30 runs) the total is about 3,050–3,100. |

Conclusion: the expected volume exceeds Free's 2,000 included minutes and is at Pro's 3,000. Before activating, budget for up to about 1,000 overage minutes a month (Linux per-minute rate on GitHub's current pricing page), or cut usage. The cheapest cut is enabling the setup-go module/build cache, which is currently `cache: false`; that is a separate change. The gate alone, while the variable is unset, costs about 130 minutes a month. Cancelled superseded PR runs still bill the minutes already used. Required checks need branch protection or a ruleset, and on a private repository both require **GitHub Pro** or above. That is a paid plan change. Making the repository public is the other route, and it is not recommended. Minute overage on a paid plan is billed at GitHub's current per-minute Linux rate; check the owner's Actions spending limit before activation.

### Owner activation steps (owner-authorized actions only; no agent runs these)
Repository `abdullahiissacksheikh-max/superso_live`. Run them in order. Each one needs the owner's explicit authorization.

1. Plan (paid; GitHub web only): upgrade the account to GitHub Pro at `https://github.com/settings/billing/plans`. Then confirm the plan and set the Actions spending limit at `https://github.com/settings/billing`.
2. Integrate this change. Review `prep/ci-activation`, merge it into `integration/final-completion` and push so PR #17 carries the gate. The first run is expected to show `CI required gate` failing with "CI not activated".
3. Activate the heavy jobs:
   ```sh
   gh variable set SUPERSO_CI_INCLUDED_RUNS --body true -R abdullahiissacksheikh-max/superso_live
   gh variable list -R abdullahiissacksheikh-max/superso_live
   ```
4. Produce a hosted run on the PR head. Push the next commit, or re-run the latest PR run so the variable is read again:
   ```sh
   RUN=$(gh run list -R abdullahiissacksheikh-max/superso_live --workflow ci.yml --branch integration/final-completion --limit 1 --json databaseId --jq '.[0].databaseId')
   gh run rerun "$RUN" -R abdullahiissacksheikh-max/superso_live
   gh run watch "$RUN" -R abdullahiissacksheikh-max/superso_live --exit-status
   ```
5. Verify the hosted run went green on the exact head: all six jobs `success`, none `skipped`, and `headSha` equal to the PR head.
   ```sh
   gh run view "$RUN" -R abdullahiissacksheikh-max/superso_live --json headSha,conclusion,jobs --jq '{headSha,conclusion,jobs:[.jobs[]|{name,conclusion}]}'
   gh pr view 17 -R abdullahiissacksheikh-max/superso_live --json headRefOid --jq .headRefOid
   gh pr checks 17 -R abdullahiissacksheikh-max/superso_live
   ```
6. Require the gate on `main`. The only required context is `CI required gate`. `app_id` 15368 is GitHub Actions, so no other app can satisfy it. `enforce_admins: true` makes the rule bind the owner too. `strict: false` avoids extra re-runs; set it to `true` to require up-to-date branches at the cost of more minutes.
   ```sh
   gh api -X PUT repos/abdullahiissacksheikh-max/superso_live/branches/main/protection --input - <<'JSON'
   {"required_status_checks":{"strict":false,"checks":[{"context":"CI required gate","app_id":15368}]},
    "enforce_admins":true,"required_pull_request_reviews":null,"restrictions":null}
   JSON
   gh api repos/abdullahiissacksheikh-max/superso_live/branches/main/protection/required_status_checks --jq '{strict,checks}'
   gh pr checks 17 -R abdullahiissacksheikh-max/superso_live --required
   ```
7. Record the run id, head SHA, job conclusions and protection read-back in ENG-049. Until step 6 read-back succeeds, required checks are not enforced.

Never mark the five heavy job names (`Backend build, vet and offline tests`, `Documentation checker and engineering tools`, `JavaScript SDK typecheck, build, tests and pack`, `Flutter SDK analyze and tests`, `Dashboard offline tests and build`) as required. A skip would pass them.
