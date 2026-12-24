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
