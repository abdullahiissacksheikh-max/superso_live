# Existing release authentication and publisher qualification

AUTO-01; executor: separate AI specialist `publisher_qualification`; checked 2026-12-07T11:59:57.844132+00:00. Repository main16004f3 with pre-existing uncommitted work preserved. Scope: nonsecret local authentication status, read-only GitHub API/SSH, public package metadata and exact canonical SDK source comparison. No remote writes, dispatch, push, login, key creation, installation, publication, Production access or secret value output. Existing credential managers were used internally by their tools; credential values were never read out or recorded.

## GitHub authentication — freshly verified

- Installed GitHub CLI:2.92.0. `gh auth status` exit0; captured output was projected to booleans only, never token/scopes/config dumps.
- `gh api user --jq .login` exit0 confirms `abdullahiissacksheikh-max`.
- `ssh -T -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=10 git@github.com` returned the expected account's successful-authentication greeting. Exit1 is GitHub's normal no-shell response; it is not a failed authentication. Output was projected to account-match boolean, no key details.
- No interactive login, credential reset, SSH key creation, known-host write or global configuration change. Functional authentication does not approve push, workflow dispatch, publication or deployment. Do not ask this owner to authenticate again while these existing mechanisms remain functional.

## Canonical source and existing release repositories

Read-only GitHub repository metadata, commit and complete recursive tree responses were inspected. Both repositories are private and default to main; tree responses were not truncated. Git blob hashes were calculated from nonsecret canonical source bytes and compared to remote tree blob IDs; no other local checkout was searched or used.

| Canonical source | Existing release repository / main | Compared scope | Actual result |
|---|---|---|---|
| `supersosdk/` | `abdullahiissacksheikh-max/superso_sdk`, `d2ef19d816ddab63184ab5bbf057daf19c50c47f` |175`.ts`files under src plus package.json, package-lock.json, tsconfig.json, CHANGELOG.md | All match exactly |
| `superso_flutter_sdk/` | `abdullahiissacksheikh-max/superso_flutter_sdk`, `a9035239f9b7d49773d1c9d4c04387fb825f98df` |52`.dart`files under lib plus pubspec.yaml and CHANGELOG.md | All match exactly |

This is source/selected metadata synchronization evidence, not a claim that every repository file, test, build artifact or deployment is identical. No source synchronization was performed because the compared scopes already match.

## JavaScript publishing configuration — present, OIDC execution unverified

Existing workflow: [publish-npm.yml](https://github.com/abdullahiissacksheikh-max/superso_sdk/blob/d2ef19d816ddab63184ab5bbf057daf19c50c47f/.github/workflows/publish-npm.yml). GitHub workflow ID440911096, active. Workflow blob SHA553c8d63f392030f2ddc571a781373aeadee9748; content SHA2560928d2f1bd1ed4166b872ce1d9479bc9e78a44a5bf697ec962f78b01eaa5aecd.

Actual configuration:

- Trigger is **manual `workflow_dispatch`**, with required string input `release_version`; pushing code does not automatically publish.
- Top-level contents read; publish job contents read and `id-token: write`. Runner ubuntu-latest; checkout@v6 and setup-node@v6 use Node24 and `https://registry.npmjs.org`.
- Publish job targets existing **npm-release** GitHub environment. Read-only environment metadata confirms it exists; `protection_rules` is empty and `deployment_branch_policy` is null. No technical required-reviewer or branch restriction was evidenced there. This must not be described as a technically enforced owner release approval.
- Workflow runs npm ci, validates package name equals supersosdk and package version equals APPROVED_VERSION bound to the required release_version input, then typecheck, build, test and npm pack --dry-run before npm publish.
- No NODE_AUTH_TOKEN environment was declared in those steps. Publish step explicitly sets **NPM_CONFIG_PROVENANCE=false**. OIDC permission configuration alone does not verify npm's provider-side Trusted Publisher binding or successful token exchange.
- GitHub Actions API reports **total workflow runs0**. No successful OIDC publication run, run identity or package attestation can be cited. The owner-reported Trusted Publisher mapping remains pending actual validation; it was neither recreated nor changed.

Do not dispatch this workflow or manufacture a new version just to obtain a green status. At the next genuinely approved release, the release operator must bind the approved version to the exact qualified ref/commit, obey existing owner approval rules, then record the workflow run and npm result. Manual dispatch and an unprotected environment are not independent release authorization. Enabling required-reviewer/branch protection or changing workflow/provenance is a separately authorized remote configuration decision, not performed here.

## Flutter publishing configuration — missing in inspected repository

The owner-reported GitHub-based pub.dev publishing could not be corroborated for the actual package repository. `GET repos/abdullahiissacksheikh-max/superso_flutter_sdk/actions/workflows` returned no workflows; the complete current main tree contains **no `.github/workflows/` files**. Therefore no actual publishing trigger, GitHub job environment, id-token permission or successful GitHub publish run was available to verify. No replacement workflow was created and no credentials were reset.

A pub.dev package being published does not prove its GitHub automatic publishing path works. Owner must either identify a different exact approved repository/ref hosting the pre-existing workflow or authorize adding the absent workflow/configuration in this release repository. Provider-side binding and actual approved publication would then need evidence; do not claim prepared means operational.

## Fresh public registry metadata — publication exists, mechanism not proven

Read-only HTTPS metadata requests, no npm/pub login, package install or publish:

| Registry | Actual current metadata | Evidence limit |
|---|---|---|
| [npm supersosdk metadata](https://registry.npmjs.org/supersosdk) | latest0.5.2; version0.5.2 present; published2026-12-07T08:50:26.410Z; shasum61cf946416c1ef529a711a64fd61d8e5368dd641; no dist attestations entry | Confirms registry publication; not OIDC or fresh installation proof |
| [pub.dev package metadata](https://pub.dev/api/packages/superso_flutter_sdk) | latest0.5.2; version0.5.2 present; published2026-12-07T08:28:42.467258Z | Confirms registry publication; not GitHub publishing authentication proof |

Prior owner release records already describe installation verification; it was not repeated here. No unnecessary SDK release or version bump is justified by this operational/documentation mission. Supported release ordering remains backend availability and compatibility qualification before dependent SDK publication, with each SDK's independent impact assessment.

## Reproducible bounded read-only inspection

Use existing authenticated gh/SSH, capturing output through a trusted nonsecret projection rather than printing raw auth status:

- `gh --version`; captured `gh auth status`; captured `gh api user --jq .login`.
- Strict-host-key/noninteractive GitHub SSH command above; match expected account greeting.
- `gh api repos/<approved-owner>/<approved-repository>`; `/commits/main`; `/git/trees/main?recursive=1`.
- `/actions/workflows`; JS workflow `/contents/.github/workflows/publish-npm.yml`; `/actions/workflows/440911096/runs?per_page=5`; `/environments/npm-release`.
- Public registry metadata URLs above. Do not print credentials, arbitrary environment variables, provider tokens, raw settings or remote Production configuration.

Remaining external decisions belong in the existing consolidated OPS owner checklist, not a second release checklist: actual npm binding/approved first OIDC execution; missing Flutter workflow location or authorized implementation; any GitHub environment protection changes. This specialist evidence awaits lead independent review and does not self-promote AUTO-01 or OPS gates.
