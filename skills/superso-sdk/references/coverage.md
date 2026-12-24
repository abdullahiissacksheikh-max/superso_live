# Coverage and verification: supersosdk 0.8.0, revision 2

The exact published npm artifact is authoritative: `supersosdk-0.8.0.tgz`, SHA-256 `14d76620affbbdcfd5c8352b3634d6a5a11d232d7b7d43ad286c29c947208e9d`, SHA-1 equal to the registry shasum `d01b2340…`, integrity `sha512-swYUij7F…`, gitHead `9f61733808f331c2e43834ba09947dfca502cb3d`. See [package inventory](../inventories/package.json), [version delta](version-delta.md), and [machine coverage](../inventories/coverage-manifest.json).

## Denominators

| Surface | Inventory denominator | Documentation |
|---|---:|---|
| Package-root declaration names | 852 | All 852 generated in API reference |
| Runtime root names | 299 | Includes classes, functions and constants, not 299 methods |
| Type declaration names | 554 | Classified as types; excluded from runtime callable denominator |
| Own public class callable/accessor declarations | 835 | 655 methods, 167 constructors, 13 accessors |
| Root exported functions | 104 | Includes advanced validators, serializers and helpers |
| Factory/property-backed interface callables | 29 | AI callable objects, realtime database handles (including nested listeners), and socket factory return send/close methods; not arbitrary type-only interfaces |
| Public callable entries | 968 | 968/968 carry signatures, parameters, source locations, request/response evidence, auth/permissions/errors/platform references and usage recipes |
| Deep-only declarations | 87 | Separately inventoried (mostly the `supersosdk/management` subpath); excluded from package-root callable denominator |
| Direct HTTP call sites | 255 | Published runtime extraction |
| Expanded HTTP dispatch rows | 307 | 306 concrete rows plus one caller-supplied joinAndStore path |
| Unique normalized HTTP verb/path templates | 301 | Parameter names normalized; aliases are not new endpoints |
| WebSocket transport interfaces | 4 | Two upgrade path templates; distinct socket lifecycles |
| Hand-written integration examples | 10 | All strict TypeScript checked against exact package |

The callable denominator counts own declarations once, including overload declarations if present. Inherited methods remain available through the documented base class; they do not create new callable declarations. Factory-backed AI, realtime and socket interface methods are included because the shipped implementation constructs those callable objects; interfaces used solely as types are excluded. Accessor and constructor counts are separate from ordinary methods. Request and response types link to exact API declarations rather than inventing server schemas. HTTP method records identify direct implementation routes and explicit auth/AI aliases; local and delegated helpers link their domain guide rather than inventing extra endpoints.

## Local verification

Run the portable [offline verifier](../scripts/verify.sh) with an extracted exact published package, an existing TypeScript package directory, and a fresh disposable output path:

```sh
bash scripts/verify.sh /path/to/extracted/package /path/to/typescript /path/to/fresh-output
```

It performs no package install or service request. It regenerates exact declaration/HTTP inventories, checks catalogs and event inventories, validates local links and credential/path patterns, strictly typechecks all examples/typed fixtures, and runs fetch/WebSocket mocks for all services. See [domain examples](INDEX.md). The auth mock adds Google/Facebook start/complete, S256 PKCE consistency, token capture, project metadata, phone-only email change, backend policy metadata and absence of OAuth completion retries.

**Executed 2026-12-24 against published 0.8.0 (revision 2; revision 1 had identical SDK evidence):** exact 773-file published package hash check, inventory regeneration/reconciliation (0 declaration diagnostics), websocket aggregate and 105 media room event names reconciled, local Markdown link check (2571 links), credential/path scan, all 10 example files plus typed fixtures under strict TypeScript, and 22/22 local mock tests passed (media REST: 142 dispatches; the media WebSocket mock dispatches all 105 `MEDIA_EVENT_NAMES` (revision 1 wrongly said 77; its log line was hard-coded) and the [room event guide](media-events.md) is regenerated from the published declarations by `scripts/render-media-events.mjs` (all 105 names, 0.8.0 declaration and helper lines); the storage mock does not yet exercise `putPart`/`complete`/`abort`/`createToken`, which passed production acceptance run `20261224t183435z-12c34c`). Functions and Media are not available on superso.live; mocks verify dispatch only.

**Historical run, 2026-12-09 against 0.7.0 (revision 2 re-run after the `preferences.list` wording correction; revision 1 had identical SDK evidence and is historical):** exact 717-file published package hash check, inventory regeneration/reconciliation (0 declaration diagnostics), local Markdown link check (2325 links at the final run), credential/path scan, all 10 example files plus typed fixtures under strict TypeScript, and 22/22 local mock tests passed. New for 0.7.0: the notifications mock reaches all 67 notification HTTP call sites including the eight new routes (channels list/get, event templates/test, queue retry, preferences categories/languages/preview), asserts `user_id` is omitted unless given for preferences/devices, `testEvent` with `dry_run: true`, local `ValidationError` for empty ids with no request, and `FORBIDDEN_USER`/415/`TRUSTED_KEY_REQUIRED`/`MISSING_ACCESS_TOKEN` mapping. These prove SDK wire/error mapping only; real `testEvent` delivery and backend user-scoping are not verified. Previous run, 2026-12-08 against 0.6.0: 713-file hash check, 21/21 mocks.

**Historical run, 2026-12-08 against 0.6.0:** New for 0.6.0: the auth mock covers `users.create` (contact validation before any request, `full_name` wire), `auth.devices` list/trust/untrust with encoded ids and `PolicyDeniedError.policy`; the notifications mock asserts the removed queue/logs methods are absent, token-bound inbox batch bodies without `user_id`, `PolicyDeniedError`/`UserTokenRequiredError` pass-through and `FORBIDDEN_USER` staying an `InboxError`; the payments mock asserts `TrustedKeyRequiredError` pass-through and that an unversioned base throws (`allowUnversionedBaseUrl` proxy opt-out accepted). Mocks prove SDK wire/error mapping only, not live backend policy enforcement.

Previous (historical) run against 0.5.4: exact 713-file published package hash check, inventory regeneration/reconciliation, local Markdown link check, credential/path scan, all 10 example files plus typed fixtures under strict TypeScript, and 21/21 local mock tests passed. New for 0.5.4 in the payments mock: `order` → `order: { collection, doc_id }` with no client amount, `idempotentReplay`, an explicit `Idempotency-Key` on refund and Stripe refund, an automatic per-call key on Stripe refund, `PurchaseError` keeping status 503 with `backendCode` `PAYMENT_NOT_RECORDED`, `TRUSTED_KEY_REQUIRED` (403) and `ORDER_NOT_PAYABLE` (422) read through `backendCode`/`PaymentErrorCodes`, and amount-or-order validation. Earlier checks retained: one versioned client for payment routes, base URL `ConfigurationError` cases, unversioned-base warning, payment reference validation, id `..` rejection, and deprecated queue/logs rejecting without HTTP. The six deprecated dashboard-only methods are classified `deprecated dashboard-only` in the machine coverage with no endpoint. The portable verifier reproduces these checks; link count can increase with knowledge-only changes. Mocks prove SDK request construction, parsing and local state under fixtures. They do not prove server authorization (including `payments:server` enforcement and order ownership), OAuth provider delivery, browser callback handling, physical device permissions, live WebRTC/media negotiation, live storage, payments, AI provider output, or Production behavior. There is no aggregate runtime-method percentage: the mock suite does not individually execute every constructor, accessor and helper. Generated callable recipes are source-derived usage illustrations, not 858 separately runtime-executed examples.

The dated reports under build-reports/ and evaluations/ are preserved 0.5.1 archive evidence, prominently labeled historical. They do not establish current 0.8.0 installation/discovery or live behavior. This mission does not install the skill globally.
