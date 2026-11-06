# Independent admin-controlled access acceptance

Date: 4 November 2026 (Africa/Nairobi). Independent QA agent; no production implementation edits.

## Actual test execution

```sh
UI_TOOLS=/tmp/superso-focused-tools/node_modules acceptance/admin-access/run.sh
```

Final run: **exit 0; 23 acceptance groups PASS**. The runner builds the real Go API, creates a new disposable PostgreSQL database named `superso_admin_acceptance_<timestamp>_<pid>` pinned to `/tmp:5432`, starts API port 18083 and Vite port 5176, and launches installed Chrome headlessly through Playwright. Tests use real backend responses and database state, without network mocks. The EXIT trap stops both test servers, drops only the unique disposable database and removes its temporary working directory. The API starts from an empty temporary directory with explicit disposable configuration. The runner never changes application `.env` files or real users; Vite receives an explicit disposable API URL overriding its normal URL.

1. React setup provisions a trusted Super Admin. Status closes, replay is rejected, and the existing login authenticates the new owner.
2. Public `/api/v1/admin/register` returns 403; alternate platform registration candidates return errors; no identities are created.
3. Protected Super Admin creation produces an active `developer`; response contains no password/hash.
4. A disposable legacy `admin` fixture retains successful login and dashboard API access. Setup cannot promote that identity.
5. Duplicate email and duplicate username each return 409. Invalid email/phone, password mismatch and role mass assignment fail.
6. Anonymous Admin calls return 401. Developer calls to list/stats/create/details/edit/status/deactivate/audit/reset return 403. Self-profile payload cannot promote role/status.
7. Permitted profile fields persist, and a developer creates a real owned project through the existing dashboard API.
8. An already-established Media SSE connection closes within 19 seconds after disabling its owner.
9. Disable rejects login and previously issued JWTs; self re-enable is denied. Super Admin re-enable permits a new login while old tokens remain invalid.
10. Password reset invalidates old password and JWT; temporary login requires password change and project API remains gated.
11. Real Chrome Login has no signup link; `/register` and anonymous `/admin` redirect to `/login`.
12. Real Chrome Super Admin login survives reload through an HttpOnly SameSiteStrict cookie; JWT absent from local/session storage.
13. Foreign-Origin and missing-Origin cookie writes, foreign-Origin Login and foreign-Origin Logout all return 403. No CSRF identity is created and denied Logout does not revoke the legitimate session.
14. Real Chrome creates and edits another disposable developer, cancels and confirms disable, reloads disabled state, enables, resets password, and confirms deactivation. Every resulting state is checked against the server.
15. Real Chrome persisted list/details and Admin overview/list/detail at desktop 1440px and mobile 390px have no document viewport overflow. Screenshots of details/audit were visually inspected.
16. Real Chrome temporary-password login is routed to the existing password-change page; changing it completes and opens the existing Developer dashboard. Owned project displays after reload; developer `/admin` navigation is denied.
17. Current/last Super Admin delete and disable operations are denied. Deactivation preserves the owned project and total project row count, blocks login and cannot be undone with enable.
18. Required creation/profile/status/reset/deactivation audit events include correct actor/target/timestamp. Developer audit deletion is rejected.
19. Database dumps of identity/audit rows, backend logs and browser console contain none of the generated plaintext passwords.
20. Real Chrome sign out clears the HttpOnly session cookie, advances session version, invalidates the pre-existing bearer JWT and prevents Admin access.

## Findings and retesting

Initial live QA found a real origin-check bypass: `CheckBrowserOrigin` wrote an error response and returned `nil`, causing callers to continue privileged operations. Root cause and exact call sites were sent to the integration manager. The manager changed the helper to a pure boolean authorization decision and callers to return their 403 directly. All four origin regression cases above passed against the rebuilt backend.

An early browser test used the exact accessible name `New Password`, while the existing field's label also includes its password-policy hint. The test selector was corrected. A subsequent test navigated before the async password-change response/state update completed; waiting for the actual dashboard transition corrected this test race. These were QA harness corrections, not product failures. The final complete run includes both corrections and all security changes.

## Evidence and limits

- Sanitized real screenshots: `/tmp/superso-admin-access-1440.png` and `/tmp/superso-admin-access-390.png`. These contain disposable profile/audit details, no credentials.
- This suite is integration acceptance, not a load test or exhaustive concurrency audit.
- No real users, production deployment, production TLS/cookie configuration, email delivery or external provider credentials were exercised. The password reset is a Super Admin assigned temporary password plus forced existing password change; it sends no email.
- No independent assertion is made here about external SDK end-user authentication; platform management access and its shared dashboard authentication were the tested scope.

## Website setup rework

The revised run includes the real React setup form, denied missing/wrong proof and injected role, closed-form/replay checks, and the existing New Project form exercised by an Admin-created developer. A separate disposable database run (`ADMIN_ACCESS_RACE=1`) verifies an existing developer cannot be promoted, two valid concurrent requests produce one owner and one audit entry, and the audit marker keeps setup closed even after fixture-only owner demotion.
