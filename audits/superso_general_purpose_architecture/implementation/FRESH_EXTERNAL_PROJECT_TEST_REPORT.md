# Fresh external project test report

Brand-new projects outside the repository, installing **only the published packages** from the public registries (no local paths, no workspace links), exercising the real backend over HTTP.

| SDK | Version | Install | Target | Result | Evidence |
|---|---|---|---|---|---|
| JavaScript | `supersosdk@0.5.3` | `npm install` | URL harness (171 cases) | 0 `/v1/v1`, all paths canonical | [published_js_053_url_trace.json](evidence/published_js_053_url_trace.json) |
| Flutter | `superso_flutter_sdk 0.5.3` | `flutter pub add` | mocked HTTP | pass (payment, Stripe, inbox click, invalid base) | [PUB_DEV report](PUB_DEV_PUBLICATION_REPORT.md) |
| JavaScript | 0.5.4 | `npm install` | mocked fetch | pass (order wire shape, replay flag, refund Idempotency-Key, PaymentErrorCodes) | [NPM report](NPM_PUBLICATION_REPORT.md) |
| Flutter | 0.5.4 | `flutter pub add` | mocked HTTP | pass (same) | [PUB_DEV report](PUB_DEV_PUBLICATION_REPORT.md) |
| JavaScript | **0.6.0** | `npm install supersosdk@0.6.0` | **local Staging (real backend `a62c4f7`, real database)** | **9/9** | [result](evidence/external_js060_staging_result.json), [test](evidence/external_js060_test.mjs) |
| Flutter | **0.6.0** | `flutter pub add superso_flutter_sdk:0.6.0` | **local Staging (real HTTP)** | **pass** (first run; a re-run with the default 30 s client timeout timed out on Staging registration (~25 s, remote database); recorded re-run with a 90 s timeout passed) | [result](evidence/external_flutter060_staging_result.json), [test](evidence/external_flutter060_test.dart) |

0.6.0 flows verified end to end in both SDKs: unversioned base rejected (`ConfigurationError`); email registration and sign-in; a deployed `"owner"` rule filters lists to the caller and refuses another user's document (403 `ACCESS_DENIED`); `auth.users.create` without a policy → `PolicyDeniedError` with `policy == "users.create"`; refund with a public key → `TrustedKeyRequiredError`; notification send in a new (enforced) project → `PolicyDeniedError`; `auth.devices.list` for a signed-in user.

Each run created a disposable Staging project and disposable end users with `example.test` addresses. No provider (email/SMS/payment) was called: every policy-gated call was refused before provider work.

Production: see [PRODUCTION_VERIFICATION_REPORT](PRODUCTION_VERIFICATION_REPORT.md) (owner-run check with a disposable Production project key).
