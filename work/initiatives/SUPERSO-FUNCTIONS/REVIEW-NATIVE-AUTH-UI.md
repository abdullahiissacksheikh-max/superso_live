# Independent native authentication and UI guard review

Reviewer: artifact_runtime; authors: root (native adapter/environment guard),
sdk (earlier UI). Updated: 2026-12-11T18:12:55.703028+00:00. Candidate: feature/superso-functions on
ceae0d359e3d7c0721fc16dd54b6307204ed96dd with the working-tree hashes below.
The reviewer authored only the independent nativeauth/review_test.go fixture and
this review record; no production source correction or self-approval occurred.

Scope: nativeauth Resolver/Authority/Qualifier trust boundaries, their existing
execution.Store.authorize and native API-key policy/middleware context, and the
new FunctionsWorkspace immutable project/function environment guard. This is a
local source/test review, not whole-task or platform approval.

No blocking scoped production-source defect found in this candidate. Two author
fixture defects were observed and corrected by root: initial migration ordering
omitted extauth before dependent auth migrations, then seeded exact Functions
scopes omitted the required legacy read/write permission. Both failures are
historical failed runs, not passed evidence. The reviewer's initial positive
fixture also required the canonical write permission; only its own fixture was
corrected. Production native.go did not change for these fixture corrections.

Independently reproduced checks after correction:

- `go test -race -count=1 ./internal/modules/functions/nativeauth`: PASS, three
  cases (two author cases and one reviewer-owned fixture), zero skips.
- `go vet ./internal/modules/functions/nativeauth`: PASS.
- From frontend, `UI_TOOLS=/Users/abdullahi/Desktop/superso_functions/.run/functions/ui-tools/node_modules node tests/api-keys/ui/run_ui_tests.mjs tests/functions/ui.test.tsx`:
  PASS, 21 cases, zero skips, including environment mismatch blocks RunPanel/form
  mounting and dispatch.
- Frontend `npx tsc -p tsconfig.app.json --noEmit` and
  `npx tsc -p tsconfig.node.json --noEmit`: PASS.

The real native middleware fixture uses generated synthetic user JWTs and a
synthetic API key against self-owned disposable PostgreSQL; no shared API server
or environment credential was used. It verifies key-only trusted-server access,
valid user token access, cross-project JWT rejection, nontrusted missing-user
rejection, disabled/deleted current user rejection and exact read scope removal.
The independent SQL fixture additionally checks current disabled/expired keys,
foreign-project users, mixed dashboard/application principals, exact scope and
legacy permission requirements, inactive/wrong-environment owner rejection,
SQL failure denial, and that request headers/query parameters cannot create an
owner or application subject in the resolver. Its locally injected Fiber locals
are explicitly trusted harness state, not proof that arbitrary callers may set
locals. Real middleware token handling is proved only by the separate author
fixture reproduced above.

Authority is a layered adapter: execution.Store.authorize first locks/rechecks
current project environment, archive/status, ownership and applicable deletion
fence. Authority then rechecks current native key and user (or current dashboard
owner) in the same transaction. Resolver never manufactures dashboard ownership
from application input. It must remain registered after native APIKeyMiddleware
with the exact operation scope and OptionalUserAuthMiddleware; calling it before
those middleware is outside the verified assembly. No default Qualifier exists;
missing runtime qualification returns unavailable, with no simulated execution.

The UI guard compares the canonical function environment with the nonnull
ProjectLayout outlet context before mounting any workflow panel. A mismatch
renders an alert/reload control. Existing ProjectLayout loading/error gates keep
the production outlet from rendering with an absent project; standalone test
mounts without outlet context do not prove that production assembly. The guard
supplements backend ancestry checks and is not an authorization boundary itself.
The earlier project-switch/resource/action fences remain covered by the 21-case
mocked React/wire suite. This run did not perform a live browser workflow.

Limits: no real runtime, artifact, broker/provider, hostile-code, private worker
qualification, Development/Staging, external SDK app, public package, device or
Production acceptance follows from these checks. Frontend production build was
reported by the author and was not independently rerun here; both TypeScript
compilers were independently rerun. Approval applies only to the exact scoped
local source/test boundaries reviewed; later source changes need impact review.
No IMP task is marked done by this record.

Candidate SHA256:

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/nativeauth/native.go` | `5b9e19d20a6e15c093ede35b85ceb75eeea1d3b43c8795fb278af981cc87a05b` |
| `backend/internal/modules/functions/nativeauth/native_test.go` | `3797c2a2595fa37a8f7f84f9476896b54ab88c3fac24ef6c704581fac0cfee26` |
| `backend/internal/modules/functions/nativeauth/review_test.go` | `35c6ac110304dd94f829c574f1d52cb2b657c53f9293e1aa1a824bf451724549` |
| `frontend/src/pages/projects/functions/FunctionsWorkspace.tsx` | `cfb580a1e452c43c509563733402a2a1317a5f35fe97760efea613b2fa4753e2` |
| `frontend/tests/functions/ui.test.tsx` | `6c84e32b02ed89a584de75e9deb7dd9127c079b601df2bcabdfb1d8def4df5c2` |
| `backend/internal/modules/functions/execution/store.go` | `b45bbecfc702415a406316b47b2c3f1c019a5a7f28f05056d90f488a80ecf4bd` |
| `backend/internal/modules/apikey/policy/policy.go` | `a691217fba504222ffa71b3b2f446573b74b5bbab03df01e07658b8746310e9a` |
