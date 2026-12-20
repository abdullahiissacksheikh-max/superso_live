# React + TypeScript + Vite

This template provides a minimal setup to get React working in Vite with HMR and some Oxlint rules.

Currently, two official plugins are available:

- [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react) uses [Oxc](https://oxc.rs)
- [@vitejs/plugin-react-swc](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react-swc) uses [SWC](https://swc.rs/)

## React Compiler

The React Compiler is not enabled on this template because of its impact on dev & build performances. To add it, see [this documentation](https://react.dev/learn/react-compiler/installation).

## Expanding the Oxlint configuration

If you are developing a production application, we recommend enabling type-aware lint rules by installing `oxlint-tsgolint` and editing `.oxlintrc.json`:

```json
{
  "$schema": "./node_modules/oxlint/configuration_schema.json",
  "plugins": ["react", "typescript", "oxc"],
  "options": {
    "typeAware": true
  },
  "rules": {
    "react/rules-of-hooks": "error",
    "react/only-export-components": ["warn", { "allowConstantExport": true }]
  }
}
```

See the [Oxlint rules documentation](https://oxc.rs/docs/guide/usage/linter/rules) for the full list of rules and categories.

## Website developer access

Developers sign in at `/login`. Public signup is closed, and `/register`
redirects to login. Super Admins use the protected `/admin` area to manage
website developer accounts. Both experiences use the existing website API
and the same PostgreSQL `admins` accounts.

See the [implementation and rollout report](../docs/internal/ADMIN_CONTROLLED_DEVELOPER_ACCESS_REPORT.md)
for secure first-owner setup at `/admin/setup`, session behavior, and verification.

## Disposable dashboard and SDK qualification

Run the following command from the integration checkout root on macOS. The [stage fixture](../local/engineering-tools/qualify-stages.py) requires Go, local PostgreSQL tools, Node 20 or later, Dart, Chrome, sandbox-exec, installed frontend and SDK build dependencies, and locally cached npm and Dart dependencies. The [browser test](tests/dashboard-roles/verify.mjs) uses the locked Playwright Core package, installed offline in a fresh private directory.

```sh
env -i HOME="$HOME" PATH="$PATH" LC_ALL=C GOPROXY=off python3 -B local/engineering-tools/qualify-stages.py --sdk-applications --dashboard-roles
```

The opt-in runs the same backend binary with isolated development and staging databases. Both use synthetic projects with the development project environment. The frontend is built from the checked-out source with a relative API URL and the Functions UI enabled. The browser uses separate contexts for an anonymous visitor, a platform administrator, and two developers. Browser logins travel through a private pipe. The runner blocks external network traffic and retains fixed check labels and hashes in the JSON report.

- The visitor is redirected to sign in. The administrator sees the fixture developers. Developers cannot open the administration UI, list developers through the API, or read the other developer's project. A cross-project rule write must fail and leave the target unchanged.
- Each SDK first prepares its own management plan. The parent checks its project, digest, scope and command set. The developer leaves without approving, returns, acknowledges by keyboard, and confirms the exact plan. The SDK applies it separately. The existing owner checks for deletion, restoration and reopening remain in place.
- Both developers change their own shared collection's update permission from authenticated to denied, save and reload the draft, activate it, and verify it after reload. They create and reload a legacy index definition. The Functions screen must report no qualified runtime and disable creation.
- The JavaScript and Dart clients independently verify that a signed-in reader can still read, both an authenticated update and a guest read receive HTTP 403, and the original document is unchanged. The normal cross-stage session and restore checks run afterward.

The expected successful run reports 132 checks. Desktop light and narrow dark browser contexts cover these workflows. Leaving the confirmation page tests non-approval. It does not cancel an applied operation. The index check covers saved metadata. Physical index creation, real devices, live provider calls, worker execution and shared-stage qualification require separate evidence.

## Limited owner build

From this directory with the locked dependencies cached, run `npm ci --offline --ignore-scripts --no-audit --no-fund` and `npm run build:limited`. Serve only the generated `dist-limited/index.html` and hashed `dist-limited/assets/` files. The normal dashboard build remains separate. This build ignores environment files and the shared public directory.

Serve the HTML at `/`, `/login`, `/admin/setup` and `/admin`. Keep owner access protected at the edge and restrict setup to the approved enrollment window. Require HTTPS, exact same-origin API routes, no-store responses, the `X-Superso-Profile: owner-access` response header and the server's secure HttpOnly cookie. Preserve the browser Origin on writes. Permit only GET and POST on `/api/v1/admin/setup`, POST on `/api/v1/admin/login` and `/api/v1/admin/logout`, and GET on `/api/v1/session` and `/api/v1/admin/me`. Session and profile must agree on an active super admin. The home view has no management controls.

The dedicated Vite config resolves the existing setup and auth service to a restricted same-origin transport. The build rejects unexpected dashboard imports. The API and edge must independently enforce the same access limits.

## Dashboard service availability

For deployments withholding Storage and Functions, build the full dashboard with
`VITE_API_URL=/api/v1 VITE_STORAGE_ENABLED=false VITE_FUNCTIONS_ENABLED=false npm run build`.
Set the API's `SUPERSO_STORAGE_ENABLED=false` and disable both Functions control and native runtimes separately. Enforce access at ingress and API boundaries. The browser flags only control the interface. Changing them requires a fresh dashboard build.

The dashboard retains Storage by default for existing builds. With Storage disabled, project navigation and direct Storage routes are removed. Branding, profile and project image uploads, recording and processing controls are unavailable. To verify with a disposable owner, open website settings, check that no file picker appears, create a project, check its sidebar, then open its Storage overview and files paths directly. Both paths must redirect away without a Storage request. Confirm the API rejects management and SDK file operations independently. With Storage enabled, verify that the file pickers and overview return. Use local fixtures only for these checks.
