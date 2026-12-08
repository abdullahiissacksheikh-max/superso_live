# JavaScript SDK final report — `supersosdk`

**Final published version: 0.6.0** (`latest`, gitHead `03c3b2d`, integrity `sha512-BqHsHNe/WuAJuB52WP6I…`).

| Version | Content | Tests | Review | Publication |
|---|---|---|---|---|
| 0.5.3 | canonical versioned base URL (no `/v1/v1`), base validation, id encoding, phantom queue/logs deprecated, payment reference rules, error envelope (`backendCode`, `retryAfterSeconds`, `requiredPermission`), timeout fix | 201 | AI review, corrections applied | run `48017170167` |
| 0.5.4 | trusted order amounts (`order`), `idempotencyKey`, per-call Stripe refund key, `idempotentReplay`, `PaymentErrorCodes`, PurchaseError keeps real status | 201 | PASS-WITH-CORRECTIONS (applied) | run `48024300592` |
| 0.6.0 | **breaking:** strict base URL (opt-out `allowUnversionedBaseUrl`), queue/logs methods removed, typed policy errors not re-wrapped; **new:** `auth.users.create`, `auth.devices`, `PolicyDeniedError(policy)`, `TrustedKeyRequiredError`, `UserTokenRequiredError`, `AuthorizationErrorCodes`, `isAuthorizationPolicyError`, token-scoped inbox | 211 | PASS-WITH-CORRECTIONS (applied) | run `48075247406` |

Every publication: artifact = source (dist identical to a local build of the tagged commit), contents limited to `dist`, README, CHANGELOG, LICENSE, package.json; secret scan clean; fresh external project passes ([report](FRESH_EXTERNAL_PROJECT_TEST_REPORT.md)). Details: [NPM_PUBLICATION_REPORT](NPM_PUBLICATION_REPORT.md).

Known intentional difference from Flutter: plain 403s (e.g. `FORBIDDEN_USER`) stay wrapped in the module error (`InboxError`) in JS; Flutter rethrows `PermissionError`.
