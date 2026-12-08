# 21 — Final implementation plan (for owner approval)

> **Implementation (2026-12-08):** this plan was approved and implemented — see [implementation/MASTER_EXECUTION_STATUS.md](implementation/MASTER_EXECUTION_STATUS.md). The planning text below is kept as the historical record.


**Status: plan only — nothing implemented.** Each workstream becomes its own registered task, goes Development → Staging → independent review → owner release approval → Production, and is reviewable on its own.

## Recommended architecture

Project key identifies the project (read/write/delete ceilings, domains, IPs, expiry — unchanged); the SDK-managed user token identifies the person; **project policies** (the existing database rules, extended with `owner`, `owner_field`, `role`-in-collection and `any`/`all`) authorize, using roles stored in the developer's own protected collections; an **optional trusted server key** (one toggle) serves machines; legacy `users:admin` keys keep only `/v1/users/*` and become trusted only by deliberate, audited owner opt-in. Details: [04](04_AUTHORIZATION_OPTIONS_COMPARISON.md), [07](07_APPLICATION_OWNED_ROLES_DESIGN.md).

Alternatives considered and rejected as the general model: unrestricted project key (A — public key = whole project), read/write/delete alone (B — no ownership or roles), server credentials for everything (D alone — forces a custom backend on every app).

## Workstreams

| WS | Scope | Repos / main files | Depends on | Migrations | Acceptance | Risk | Rollback |
|---|---|---|---|---|---|---|---|
| **A0 (emergency)** | make `checkRule` denials stop the request with the `(ok, err)` pattern (ARCH-F01); same fix for `parseProjectAndID` (ARCH-F12) | `backend/internal/modules/database/sdk/handler/sdk_collection_handler.go`, the 3 handler files with call sites, `database/handler/saved_query_handler.go`, new tests | owner approval (immediate enforcement recommended) | none | 11 call sites × deny/allow/no-token, no side effects; full gate | apps relying on the bypass get 403 | binary swap |
| A0b | realtime `database:<collection>` subscriptions evaluate the collection read rule (ARCH-F10); collection rename/delete require a trusted key until C adds `database.manage` (ARCH-F11) | `backend/internal/modules/realtime/engine/dispatcher.go`, `realtime/service/realtime_service.go`, `database/sdk/routes/sdk_routes.go` | A0 | none | key-only subscribe to a `false`/`auth` collection refused; rename by client key refused | apps subscribing without sign-in | binary swap |
| A | SDK defects + canonical base URL (0.5.3; includes JS database id encoding, origin-base payment compatibility, `invoiceId` rule, `backendCode` fix) | `supersosdk/src/{config,client,payment,auth/user.ts,notification,errors}`; `superso_flutter_sdk/lib/src/{config,client,notification,payment,errors}` | — | none | [10](10_CANONICAL_BASE_URL_CONTRACT.md), [11](11_JAVASCRIPT_SDK_REMEDIATION.md), [12](12_FLUTTER_SDK_REMEDIATION.md) | low | unpublish not possible → next patch |
| A-compat (owner decision 4) | backend alias `/v1/v1/{payment,stripe}/*` | `backend/cmd/api/main.go` (middleware) | — | none | 0.5.2 JS payment calls succeed on Staging | masks future double-prefix bugs (time-boxed) | binary swap |
| B | payment security: user-bound purchases, own-transaction reads, local lookup (WaafiPay and Stripe) + state rules + refund ceiling + currency check, policy/trusted key for refunds/reversals/captures/cancels, reserve-then-call idempotency with unknown-outcome handling, Stripe webhook receiver, reuse of WaafiPay webhook tables, rate limits, HPP callback allowlist, log redaction, enforcement modes; SDK follow-up 0.5.4 | `backend/internal/modules/payment/{routes,sdk,handler,service,migrations}`, `backend/internal/modules/stripe/...` | C1 (trusted key) **or** interim: a new dedicated exact scope (not granted by `users:admin`) until C1 lands | B1-B4 ([17](17_MIGRATION_AND_ROLLBACK_PLAN.md)) | [09](09_PAYMENT_SECURITY_REMEDIATION.md), tests in [18](18_TESTING_AND_ACCEPTANCE_PLAN.md) | client apps that pay with the key alone | swap binary; index stays (old binary never writes `idempotency_key`; a manual drop would desync `schema_migrations`) |
| C | policy evaluator + role lookup + ownership filters + protected role sources; trusted server key; `users.*` policies and `POST /v1/users`; notifications/storage/AI policies; inbox from token; AUD-019 | `backend/internal/modules/database/{service/rules_service.go,model/rules.go,repository}`, new `backend/internal/policy/`, `extauth/{middleware/apikey.go,routes,handler/user_handler.go}`, `apikey/{validator,model,repository}`, `notification/sdk`, `storage/sdk` | A0 | C1, C2 | security criteria 1-11 ([18](18_TESTING_AND_ACCEPTANCE_PLAN.md)) | medium (evaluator correctness, list filtering) | binary swap; rules export |
| D | dashboard: trusted key toggle, rule picker, User management access, service policy settings, Security overview | `frontend/src/components/api-keys/*`, `frontend/src/pages/projects/database/DatabaseRules.tsx`, auth/notification/payment/storage settings pages | C (APIs) | none | [15](15_DASHBOARD_UX_PLAN.md) + frontend tests | low | redeploy previous dist |
| E | parity generator, contract tests, 0.6.0 SDKs, skills revisions | both SDK repos, `skills/` | A, C in Production | none | [13](13_DUAL_SDK_PARITY_MATRIX.md), [14](14_SDK_SKILLS_UPDATE_PLAN.md) | low | next patch |
| F | independent QA, compatibility, releases, deployment verification | all | each WS | — | [19](19_GITHUB_AND_RELEASE_PLAN.md) | — | per Runbook |

Order: **A0 → A0b → A (+A-compat) → B (+0.5.4) → C → D → E(0.6.0) → F throughout.** B is not postponed behind C: its refund/reversal gate can ship first using a new dedicated exact key scope (same mechanism as `users:admin`; `users:admin` never satisfies it), then switch to the trusted-key flag in C.

## Exact SDK release strategy

- 0.5.3 (both): Workstream A; backward compatible; GitHub push before npm/pub.dev; skills revision after verified publication.
- 0.5.4 (both): B-dependent client features, after B is in Production.
- 0.6.0 (both): after C is in Production; strict base URL, phantom removal, `users.create`, typed policy errors.

## Owner decisions

1. **A0 enforcement mode**: decided — immediate enforcement (owner decisions 1 and 7); read-only impact assessment required before release.
2. Adopt the recommended architecture (B + C + optional D) and reject Option A as the general model.
3. Add the one "Trusted server key" toggle; keep legacy `users:admin` keys at their current scope (opt-in conversion only).
4. Implement the `/v1/v1` alias (payment/stripe only, same handlers and authorization) with its removal condition and deadline.
5. Base URL policy: warning in 0.5.3, error in 0.6.0.
6. Payment trusted amounts: T1 (amount from a protected order document) vs T2 (price catalogue) vs T3 (status quo).
7. Transition windows (report-only → enforced) per service for existing projects.
8. Verify Production `TRUSTED_PROXIES` (needs `api.env`, your sudo) before the trusted key ships.
9. Approval to start A0 implementation now.

## Explicitly out of scope

Modifying Miftax or any external application; application-specific roles or permission catalogues; removing existing features; Production changes during planning.

## Owner decisions recorded (2026-12-08, master implementation mission)

| # | Decision |
|---|---|
| 1 | A0: **immediate enforcement**, no warning-only period; before release: independent review, read-only Production impact assessment, compatibility guidance, Staging verification, owner release approval. A0/A0b urgent. |
| 2 | Architecture B + C + optional D adopted; unrestricted public-key authority rejected; no application-specific roles. |
| 3 | Trusted server key toggle approved; legacy `users:admin` keys are **not** upgraded automatically; conversion deliberate, audited, opt-in. |
| 4 | `/v1/v1` alias: implement where safe — payment/stripe routes only, same handlers and authorization, deprecation telemetry without sensitive data, documented removal condition and deadline. |
| 5 | Base URL: warning in 0.5.3, strict in 0.6.0; canonical `SUPERSO_BASE_URL=https://api.superso.live/v1`, `SUPERSO_API_KEY`. |
| 6 | Payment amounts: protected, server-validated order documents (T1), generic. |
| 7 | Immediate enforcement for critical vulnerabilities; shortest evidence-based window otherwise; material breaking changes presented at approval gates. |
| 8 | Verify Production `TRUSTED_PROXIES` before releasing the trusted server key. |

Implementation tasks: ARCH-02 (Phase 0 review) … ARCH-11 (QA/release) in the [task registry](../../work/TASK_REGISTRY.md).
