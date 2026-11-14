# Testing and visual regression

Run baseline and candidate on the same disposable fixtures. Record commit, browser/device, theme, viewport, fixture, workflow, expected result and actual evidence. Sanitize traces and mask fixture keys/customer-like identifiers. Avoid production credentials, writes or provider calls.

- Run `npm --prefix frontend run build` and `cd frontend && ./node_modules/.bin/tsc -b`. Record new errors and build-size changes. Do not add packages merely to satisfy a test harness.
- Review frontend runners under `frontend/tests`. Current suites include API client, database, API keys, analytics, admin access, Auth, and Media. Run existing `ui/run_ui_tests.mjs` entry points using the documented `UI_TOOLS` fixture when applicable.
- Execute relevant existing `acceptance/{focused-tasks,admin-access,website-settings,api-key-copy}/run.sh` using existing prerequisites and disposable data. Read each harness for assumptions before launching. Media physical acceptance and external provider tests require appropriate fixtures and record unmet prerequisites.
- Smoke every route in [03](03-COMPLETE-PAGE-INVENTORY.md). Capture route, navigation history outcome, ready heading/control, loading/empty/error and eligible actions. Compare request method/path/payload shape and expected change count. Include out-of-scope denied entry and unchanged guard behavior.
- Capture before/after in both themes at 390, 768 and 1440px for Dashboard, Overview, API Keys, Database browser, media session, Admin Developer Detail, Website Settings and login variants. Check 320px and 200% zoom for reflow. Add stable fixture screenshots for other modules as their slices change.
- Manually assess keyboard, focus, reading order, screen reader announcements, touch control reachability and reduced motion. Automated contrast or accessibility tooling supplements these checks.

Block on a functional mismatch, missing route, accessibility failure in a critical flow, data/secret exposure or unexplained visual delta. Compare duration and requests using the same fixture and budget. Preserve a baseline failure as a labeled limitation only with independent verification.
