# Candidate branch checks

`.github/workflows/candidate-ci.yml` checks pushes to `rc/platform-*`.
The same branch restriction applies to manual dispatch. Manual dispatch also
requires the workflow on the default branch.

## Private repositories and skipped jobs

A private repository **skips** the verification job unless the operator
has confirmed included GitHub-hosted Ubuntu minutes and set the nonsecret
repository variable `SUPERSO_RC_INCLUDED_RUNS` to `true`. Leave it unset
when billing is uncertain. The flag cannot measure usage or enforce a cap.
A skipped job can appear green and provides **no qualification evidence**.
Inspect the job status, commit SHA and final PASS line. Use the local command
below when hosted runners are unavailable or skipped.

## Local verification

Run from the repository root with Git, tar, Python 3.10+, Go 1.25.0,
Node 24.7.0 and npm 11.5.1. The default path needs populated Go module and
npm caches, including platform-specific optional packages.

```sh
env -i HOME="$HOME" PATH="$PATH" TMPDIR=/tmp GOPROXY=off python3 -I ci/candidate-results-test.py
env -i HOME="$HOME" PATH="$PATH" TMPDIR=/tmp GOPROXY=off python3 -I ci/candidate-check.py
env -i HOME="$HOME" PATH="$PATH" TMPDIR=/tmp GOPROXY=off actionlint .github/workflows/candidate-ci.yml
```

The verifier exports selected committed files at HEAD to a fresh temporary
directory. Local edits are excluded. The hosted workflow explicitly allows
public dependency installation with `--public-dependencies`. Installation
uses Go modules and lockfile-based npm CI with lifecycle hooks disabled.
The three pinned action commits match the existing `ci/qualification.yml`
template. Checkout credentials are not persisted. The job grants only
contents read access. No environment, release credentials, OIDC grant,
deployment, provider exercise or package publication is involved.

## Evidence boundaries

The verifier checks six pipeline and 70 Flutter source digests, paired
candidate versions and JavaScript entrypoints. It builds all backend
packages, vets and exercises four local-only Go suites, checks and builds
the SDK, runs at least 316 JavaScript contract tests, nine network guard
tests and seven dashboard tests, then builds the dashboard. The parser
rejects skipped tests, missing package results or incomplete summaries.
The Node guard tests use local resources only.

This scoped gate leaves Flutter execution, package archive reconstruction,
database and provider drills, complete backend and browser qualification,
independent review, approval and promotion to their separate release gates.
A CI-only change and test-only Node declarations do not change the SDK
public interfaces, runtime, distributable versions or portable skill content.

## Single-use isolated capacity

To keep hosted usage disabled, an operator may bind SUPERSO_RC_ISOLATED_SHA to the full reviewed push revision and SUPERSO_RC_ISOLATED_LABEL to a new, unguessable superso-ephemeral- prefixed label. Remove both after the job. Only the private platform repository's candidate push is eligible for this lane. Set both before the push. Never set the hosted flag as a fallback.

Use a disposable runner in a dedicated guest without host mounts, forwarded agents, cloud metadata, deployment credentials or access to internal services. Provision only after independent workflow review. A label alone does not isolate a job. Limit job assignment to the trusted repository and single-use worker. Run project code as a separate unprivileged account with no access to the runner account's state or credentials. The operator supplies /usr/local/bin/superso-rc-check. This fixed entrypoint must reject any argument except the approved revision and any mismatch in the independently provisioned, clean, shallow Git checkout. Check the pinned commit and tree with Git before qualification.

Run python3 -I ci/candidate-check.py --public-dependencies with clean HOME and PATH. SUPERSO_ISOLATED_PROXY=1 selects only the guest-local HTTPS dependency proxy 127.0.0.42:3128. Enforce allowlisted HTTPS mirrors and deny direct egress at the guest boundary. Do not pass a runner token, workspace, cloud identity or service credentials. The command must propagate the actual exit code and preserve the revision-specific PASS line. Require the normal eligibility check, logs, job attempt and evidence review. Destroy the ephemeral guest on completion. This lane does not authorize production, publishing or protected staging installation.

The candidate export includes the [protected staging receipt checks](../deploy/staging/README.md#ci-evidence-for-future-protected-switches). The two offline suites exercise GitHub eligibility and switch evidence without credentials. An actual switch still requires separate collection and validation of the controller and host records after execution.
