# npm publication report

## supersosdk 0.5.3 (ARCH-05) — 2026-12-08

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve 0.5.3 release") |
| Source | `superso_sdk` `7bcd397` (parent `d2ef19d` = published 0.5.2 gitHead; AUD-021 resolved by fast-forward) |
| GitHub push | `d2ef19d..7bcd397`, verified `origin/main` |
| Workflow | existing `publish-npm.yml` (manual dispatch, `release_version=0.5.3`), run `48017170167`, head `7bcd397`: checkout, `npm ci`, version check, typecheck, build, test, `npm pack --dry-run`, `npm publish` — all ✓; log `+ supersosdk@0.5.3`. First genuine release through the configured npm OIDC trusted publisher |
| Registry | `dist-tags.latest = 0.5.3`; `gitHead 7bcd397ff01a…`; 709 files; integrity `sha512-tbdCEdhMeUwHukrZi8qo4rJ…` |
| Artifact = source | clean install (`npm install supersosdk@0.5.3`): `dist` identical to a local build of `7bcd397` (0 differing files excluding source maps); contents `dist`, `CHANGELOG.md`, `LICENSE`, `README.md`, `package.json` only; secret scan 0 hits |
| Contract | URL harness on the installed package: 171 cases, **0** with `/v1/v1` (0.5.2: 65); unversioned origin keeps `…/v1/payment/gateway` and warns ([trace](evidence/published_js_053_url_trace.json)) |
| Staging | built 0.5.3 against local Staging: payment/Stripe requests reach the real handlers (gateway-not-configured responses), no `/v1/v1` ([output](evidence/staging_053_js_output.json)) |

## supersosdk 0.5.4 (ARCH-07) — 2026-12-08

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve ARCH-07 release": deploy, then SDK 0.5.4) |
| Review | independent AI review PASS-WITH-CORRECTIONS (5 Low/Info items) — all applied before release |
| Source | `supersosdk` `01c3c63`, pushed before publication |
| Workflow | `publish-npm.yml` (manual dispatch, `release_version=0.5.4`), run `48024300592`: tests 201 (199 pass, 2 monorepo-only skips, 0 fail), `+ supersosdk@0.5.4` |
| Registry | `dist-tags.latest = 0.5.4`; `gitHead 01c3c63a7671…`; 713 files; integrity `sha512-c5eJM+xYAN+vT7QB…` (verified against the downloaded tarball, SHA-256 `789d6fd3453b4356…`) |
| Artifact = source | `dist` identical to a local build of `01c3c63` (0 differing files excluding source maps); contents `dist`, `CHANGELOG.md`, `LICENSE`, `README.md`, `package.json`; secret scan 0 hits |
| Clean install | fresh project `npm i supersosdk@0.5.4`: purchase → `https://api.superso.live/v1/payment/purchase` with `order {collection, doc_id}`; `idempotentReplay` decoded; Stripe refund carries `Idempotency-Key`; `PaymentErrorCodes` exported |

## supersosdk 0.6.0 (ARCH-10) — 2026-12-08

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve D and 0.6.0") |
| Review | independent AI review PASS-WITH-CORRECTIONS (parity, docs) — applied before release |
| Source | `supersosdk` `03c3b2d`, pushed before publication |
| Workflow | `publish-npm.yml` dispatch `release_version=0.6.0`, run `48075247406`: tests 209 pass / 2 monorepo-only skips / 0 fail, `+ supersosdk@0.6.0` |
| Registry | `dist-tags.latest = 0.6.0`; `gitHead 03c3b2d16c2a…`; 713 files; integrity `sha512-BqHsHNe/WuAJuB52WP6I…` verified against the tarball (SHA-256 `0c5163646480f2b7…`; CDN served the tarball ~10 min after publication) |
| Artifact = source | `dist` identical to a local build of `03c3b2d` (0 differing files excluding maps); contents `dist`, `CHANGELOG.md`, `LICENSE`, `README.md`, `package.json`; secret scan 0 hits |
| Fresh external project | new npm project with only `supersosdk@0.6.0` against local Staging: [9/9](evidence/external_js060_staging_result.json) ([test](evidence/external_js060_test.mjs)) — unversioned base rejected, register/login, owner-rule filtering, 403 on another user's document, `PolicyDeniedError(users.create)`, `TrustedKeyRequiredError` on refund, notification send `POLICY_DENIED` (new project enforced), `auth.devices.list` |

## supersosdk 0.7.0 (2026-12-08)

Source `395ee80` pushed to `abdullahiissacksheikh-max/superso_sdk` before publication. Published by the GitHub Actions workflow `publish-npm.yml` (run 48145681478, success). npm: `supersosdk@0.7.0`, published 2026-12-08T19:47:55Z, shasum `cbfc4d428cf62825897d03ff8aa6c859c0b9d978`. First registry lookup returned 404 for a few minutes (CDN delay, as with 0.6.0). No existing version was overwritten (0.5.3, 0.5.4, 0.6.0 unchanged). Independent verification: fresh external project installed `supersosdk@0.7.0` and passed 27/27 against Staging ([result](evidence/external_js070_staging_result.json)).
