# 14 — SDK skills update plan

Policy: [living skill policy](../../docs/engineering/sdk-skills.md) — skills follow the **published** artifacts; a skill revision is produced after each publication; skill-only corrections bump the skill revision, never the SDK version.

## Content to remove or correct (both skills, after 0.5.3 publication → revision for 0.5.3)

| Item | Location | Action |
|---|---|---|
| `/v1/v1` two-client payment workaround | `skills/superso-sdk/references/payment-gateways.md:7`, `references/troubleshooting.md:4`, `scripts/payments-mock.mjs:57` | remove; one versioned client; mock asserts `/v1/payment/gateway` |
| Flutter `PATCH` inbox click | `skills/superso-flutter-sdk/references/http/notification.md:25`, `references/notifications.md:29`, manifest `http-176` | `POST` |
| Queue/logs presented as working | `skills/superso-flutter-sdk/references/notifications.md:35-36`, `skills/superso-sdk/references/notifications.md:13` | mark deprecated/owner-only |
| Raw-HTTP base convention | `docs/payment-gateways/stripe.md:283,351` | `$baseUrl/payment/...` with versioned base |
| Error handling | both `references/errors*` | document `backendCode`, `details.required_permission` |

## After 0.6.0 (authorization contract)

| Topic | New guidance (identical in both skills) |
|---|---|
| Configuration | two variables: `SUPERSO_BASE_URL` (with `/v1`) and `SUPERSO_API_KEY`; one client |
| Users administration | app-admin users act with their own token once the owner sets `users.*` policies; trusted server key only for machine jobs; replace "server-only users:admin key" text |
| Roles | how to design a protected role collection; examples for two unrelated domains (e.g. learning app, delivery app) to show no names are built in |
| Data rules | `auth`, `owner`, `owner_field`, `role`, `any/all`; never rely on client checks |
| Payments | user token required; own transactions only; `order` reference for trusted amounts; refunds via policy or trusted key; idempotency key |
| Security | public key ≠ authority; Allowed Domains ≠ authentication; never ship a trusted key |

## Verification

`python3 -B skills/scripts/manage_skills.py fetch|validate|pack|verify-dist` against the exact published archives; regenerate coverage manifests; both skills' example suites (`skills/*/scripts/verify.sh`). Fresh-project acceptance: two disposable external projects (one Node/React, one Flutter) outside the repository, each given only the distributed skill ZIP and the published package; an AI agent builds sign-in + a role-protected collection + a payment status call; pass = compiles, uses no undocumented method or endpoint, URL harness shows only canonical URLs. Labelled "simulated agent" unless run in a real client.

## Additional locations found by independent review K (must be included)

- Two-client/origin base: `skills/superso-sdk/references/initialization.md:13`. (`references/troubleshooting.md:4` is generic and stays.)
- `users:admin` (0.6.0): `superso-sdk/SKILL.md:12`, `superso-flutter-sdk/SKILL.md:26`, `superso-sdk/references/{authentication.md:70,security.md:12,version-delta.md:14}`, `superso-sdk/examples/authentication.ts:160`, `superso-flutter-sdk/references/{authentication.md:86,migration-0.5.2.md:8}`, and the generator `superso-sdk/scripts/render-coverage.mjs:35` (otherwise regeneration restores the text).
- Queue/logs: `superso-sdk/references/notifications.md:59,126-129`, `callable-examples.md:6353-6437`, `references/api/notification/{queue,logs}.md`, `examples/notifications.ts:58`; `superso-flutter-sdk/references/http/notification.md:44-49`, `callable-examples/notification.md:696`, `examples/lib/routes/notification.dart:457,462,522,527`.
- PATCH click: `superso-flutter-sdk/examples/test/notifications_test.dart:115`, `examples/lib/routes/notification.dart:142`, `evaluations/06-notification.md:12`, `evaluations/10-independent-qa.md:27`, coverage-manifest entries.
