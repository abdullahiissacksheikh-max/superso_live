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
