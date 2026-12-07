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

## Enforcement gaps today
No required checks or branch protection were remotely verified. Historical operator builds occurred on the VPS; this is reported history, not current live evidence. Local candidate manifests may record digests, but no verified production deployment trail is established. Adopting the platform pipeline needs a separate approved mission.

The worktree contains [SDK publish workflow](../../supersosdk/.github/workflows/publish-npm.yml): manual `workflow_dispatch`, main-only guard, `npm-release` environment, typecheck/build/test/pack checks, then publish. Its placement under the SDK tree is source presence only; whether it is committed, installed in the publishing repository, configured with trusted publishing or protected environment reviewers is unverified. No workflow was run or changed here. Do not describe this as a functioning platform CI/CD pipeline.

## Evidence and tool gate

Use [terminal toolkit](../engineering/tools/terminal-toolkit.md) to select lint/security tools in a separately authorized implementation task. Rule downloads, provider calls and publication are not authorized by tool installation. An artifact is releasable only after the exact candidate and environment checks in the [release manifest](../../releases/RELEASE_TEMPLATE.md) pass. Documentation is not automated enforcement.
