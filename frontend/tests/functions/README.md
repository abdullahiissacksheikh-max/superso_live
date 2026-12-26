# Functions dashboard candidate verification

The Functions UI uses the existing dashboard Axios client, session handling, components and theme tokens. All lifecycle controls call canonical owner endpoints. Admission/preparation/cancellation/deletion acceptance is displayed as pending, without fabricating execution or deployment completion. The source editor creates a store-only ZIP with manifest and immutable upload digest; it never executes source or dependency scripts.

Local checks from `frontend/`:

```sh
# One-time scratch install of the test tools. They are not project dependencies, so keep them outside the repository.
mkdir -p "$TMPDIR/superso-ui-tools" && npm --prefix "$TMPDIR/superso-ui-tools" install jsdom@25 esbuild@0.25 axe-core@4
export UI_TOOLS="$TMPDIR/superso-ui-tools/node_modules"
node tests/api-keys/ui/run_ui_tests.mjs tests/functions/ui.test.tsx
VITE_API_URL=http://127.0.0.1:18241/api/v1 VITE_FUNCTIONS_ENABLED=true VITE_FUNCTIONS_TRIGGER_MUTATIONS=false npm run build -- --outDir ../.run/functions/frontend-ui-enabled-dist
```

The existing shared API-key harness accepts an optional test entry argument. It is reused rather than duplicated. The UI tests use real React/router/jsdom with mocked service responses or a recorded Axios adapter. ZIP bytes are independently decoded/CRC-checked using Python zipfile. They verify local component/transport behavior, not a running Functions backend, runtime isolation or stage acceptance.

`IMPLEMENTATION_EVIDENCE.json` records candidate coverage, test results, hashes and current limitations. Backend routes remain separately gated. `VITE_FUNCTIONS_ENABLED=true` includes this candidate in a local build; it does not qualify infrastructure or enable backend endpoints. `VITE_FUNCTIONS_TRIGGER_MUTATIONS` defaults to false and must stay false until durable producer, ingress and scheduling qualification passes.

Required remaining acceptance includes real Development/Staging lifecycle and tenant-denial tests, all 20 screens × seven states, light/dark/320px–1440px/200% zoom, keyboard/modal focus, disconnection and bounded polling behavior. Current UI11 additionally offers explicit bounded first-page refresh, with independent175 mocked checks and app TypeScript for its archived shared cd255/Operations72392 source snapshot. Later source changes are outside that capture; current whole-dashboard TypeScript is held. It does not append or follow a stream; five-second refresh stops after twelve requests or on completion, error, hidden page, navigation, or explicit Stop. Actual browser/backend log acceptance is open. The candidate shared ApiError now carries only validated response request IDs; scoped resource/action displays use that diagnostic without generating IDs locally. UI09 deployment/admission-time filters use the independently reviewed candidate M33 contract amendment. Their 78 mocked checks and app TypeScript are local evidence, not actual browser or stage acceptance. See work/initiatives/SUPERSO-FUNCTIONS/REVIEW-M33-HISTORY-FILTER-FRONTEND.md from the repository root. Overview and audit filters passed separate independent reviews with one frozen 89-case mocked capture and app TypeScript. Later configuration edits are outside that snapshot; no full UI acceptance follows.

No production environment, shared migration, provider delivery, paid operation or publication is exercised by these commands. A mock is not live proof.

Source-download visit guards passed a separate independent 162-case mocked capture and app type check for the archived Stage B snapshot (Lifecycle b773f002, shared07bb7642). Later diagnostic changes and Stage C are outside that type-check capture. Current whole-dashboard TypeScript remains held. The download path preserves existing editing, hashing, upload and version handoff logic; actual browser/OS download acceptance remains open. New trigger/schedule removal controls remain disabled by the existing default qualification flag and have an unresolved independent finding DG10-R01: acceptance feedback disappeared during parent refresh. The parent-state correction is retained unverified because correction-test/appTS result collection55076 was aborted; no retry or alternate collection is permitted. No producer or scheduler is activated.

### Current candidate rerun

From frontend with UI_TOOLS exported to the isolated jsdom and esbuild node_modules, use the existing harness once per Functions test entry except project-layout-identity.test.tsx. For that entry run `node tests/functions/run-layout.mjs`. This adds localStorage, matchMedia, the disabled Functions menu flag and an inert account dropdown. It leaves real project navigation, theme and routing effects in the test. Project switching in the overview tests uses matching UUIDs and project outlet context.

### Single command (ENG-048-FD, 24 December 2026)

From `frontend/`, with `UI_TOOLS` pointing at a node_modules directory that contains jsdom 25, esbuild 0.25 and axe-core 4, run `npm run test:functions`. The script `tests/functions/run-all.mjs` runs every Functions entry (`project-layout-identity` goes through `run-layout.mjs`) and every `tests/api-client` suite. It exits non-zero on any failure. `accessibility.test.tsx` runs axe on all 24 Functions screens with mocked services. Contrast and layout are not checked under jsdom. `error-guidance.test.tsx` covers the backend error-code guidance, the readiness-pending note and the Functions API key scopes being hidden while the flag is off. The local result on 24 December 2026 was 36 entries, 300 pass, 0 fail. These are mocked results only.

## Browser acceptance against a local mock (25 December 2026)

Real headless Chromium against `vite preview` of the production builds, with `/api/v1` proxied to a local contract-shaped mock (`mock-api.mjs`). No real backend, no credentials (fake token only), no provider calls. Not a substitute for live/stage acceptance.

From `frontend/`, after building the flag-on build into `$ON_DIST` and the flag-off build into `$OFF_DIST` (recipe in `work/tasks/ENG-048-FD.md`):

```sh
node tests/functions/browser-acceptance/mock-api.mjs &            # :4599
npx vite preview --config tests/functions/browser-acceptance/preview.config.mjs --outDir "$ON_DIST"  --port 4173 --strictPort --host 127.0.0.1 &
npx vite preview --config tests/functions/browser-acceptance/preview.config.mjs --outDir "$OFF_DIST" --port 4174 --strictPort --host 127.0.0.1 &
mkdir -p functions-acceptance.local/shots                         # *.local is git-ignored
PLAYWRIGHT_BROWSERS_PATH=<scratch browsers> PW_TOOLS=<scratch node_modules with playwright> \
  node tests/functions/browser-acceptance/run.mjs "$PWD/functions-acceptance.local/shots"
```

Install Playwright and its Chromium into a scratch directory (`npm i playwright@1` there, then `PLAYWRIGHT_BROWSERS_PATH=<dir> npx playwright install chromium --only-shell`); they are not project dependencies. Restart `vite preview` after rebuilding a dist (it caches the file list). The mock switches the Functions routes to 401/403/503/router-404 through `GET /__mock/mode/<mode>`; `run.mjs` does this itself.
