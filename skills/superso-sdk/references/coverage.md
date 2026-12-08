# Coverage and verification: supersosdk 0.6.0, revision 1

The exact published npm artifact is authoritative: `supersosdk-0.6.0.tgz`, SHA-256 `0c5163646480f2b75f174717fe78b8377d2b79592dd8570336b4c7e5510b2db6`, integrity equal to the registry `sha512-BqHsHNe/…` value, gitHead `03c3b2d`. See [package inventory](../inventories/package.json), [version delta](version-delta.md), and [machine coverage](../inventories/coverage-manifest.json).

## Denominators

| Surface | Inventory denominator | Documentation |
|---|---:|---|
| Package-root declaration names | 789 | All 789 generated in API reference |
| Runtime root names | 289 | Includes classes, functions and constants, not 289 methods |
| Type declaration names | 501 | Classified as types; excluded from runtime callable denominator |
| Own public class callable/accessor declarations | 730 | 557 methods, 160 constructors, 13 accessors |
| Root exported functions | 102 | Includes advanced validators, serializers and helpers |
| Factory/property-backed interface callables | 29 | AI callable objects, realtime database handles (including nested listeners), and socket factory return send/close methods; not arbitrary type-only interfaces |
| Public callable entries | 861 | 861/861 carry signatures, parameters, source locations, request/response evidence, auth/permissions/errors/platform references and usage recipes |
| Deep-only declarations | 8 | Separately inventoried; excluded from package-root callable denominator |
| Direct HTTP call sites | 205 | Published runtime extraction |
| Expanded HTTP dispatch rows | 253 | 252 concrete rows plus one caller-supplied joinAndStore path |
| Unique normalized HTTP verb/path templates | 248 | Parameter names normalized; aliases are not new endpoints |
| WebSocket transport interfaces | 4 | Two upgrade path templates; distinct socket lifecycles |
| Hand-written integration examples | 10 | All strict TypeScript checked against exact package |

The callable denominator counts own declarations once, including overload declarations if present. Inherited methods remain available through the documented base class; they do not create new callable declarations. Factory-backed AI, realtime and socket interface methods are included because the shipped implementation constructs those callable objects; interfaces used solely as types are excluded. Accessor and constructor counts are separate from ordinary methods. Request and response types link to exact API declarations rather than inventing server schemas. HTTP method records identify direct implementation routes and explicit auth/AI aliases; local and delegated helpers link their domain guide rather than inventing extra endpoints.

## Local verification

Run the portable [offline verifier](../scripts/verify.sh) with an extracted exact published package, an existing TypeScript package directory, and a fresh disposable output path:

```sh
bash scripts/verify.sh /path/to/extracted/package /path/to/typescript /path/to/fresh-output
```

It performs no package install or service request. It regenerates exact declaration/HTTP inventories, checks catalogs and event inventories, validates local links and credential/path patterns, strictly typechecks all examples/typed fixtures, and runs fetch/WebSocket mocks for all services. See [domain examples](INDEX.md). The auth mock adds Google/Facebook start/complete, S256 PKCE consistency, token capture, project metadata, phone-only email change, backend policy metadata and absence of OAuth completion retries.

**Executed 2026-12-08 against 0.6.0:** exact 713-file published package hash check, inventory regeneration/reconciliation, local Markdown link check, credential/path scan, all 10 example files plus typed fixtures under strict TypeScript, and 21/21 local mock tests passed. New for 0.6.0: the auth mock covers `users.create` (contact validation before any request, `full_name` wire), `auth.devices` list/trust/untrust with encoded ids and `PolicyDeniedError.policy`; the notifications mock asserts the removed queue/logs methods are absent, token-bound inbox batch bodies without `user_id`, `PolicyDeniedError`/`UserTokenRequiredError` pass-through and `FORBIDDEN_USER` staying an `InboxError`; the payments mock asserts `TrustedKeyRequiredError` pass-through and that an unversioned base throws (`allowUnversionedBaseUrl` proxy opt-out accepted). Mocks prove SDK wire/error mapping only, not live backend policy enforcement.

Previous (historical) run against 0.5.4: exact 713-file published package hash check, inventory regeneration/reconciliation, local Markdown link check, credential/path scan, all 10 example files plus typed fixtures under strict TypeScript, and 21/21 local mock tests passed. New for 0.5.4 in the payments mock: `order` → `order: { collection, doc_id }` with no client amount, `idempotentReplay`, an explicit `Idempotency-Key` on refund and Stripe refund, an automatic per-call key on Stripe refund, `PurchaseError` keeping status 503 with `backendCode` `PAYMENT_NOT_RECORDED`, `TRUSTED_KEY_REQUIRED` (403) and `ORDER_NOT_PAYABLE` (422) read through `backendCode`/`PaymentErrorCodes`, and amount-or-order validation. Earlier checks retained: one versioned client for payment routes, base URL `ConfigurationError` cases, unversioned-base warning, payment reference validation, id `..` rejection, and deprecated queue/logs rejecting without HTTP. The six deprecated dashboard-only methods are classified `deprecated dashboard-only` in the machine coverage with no endpoint. The portable verifier reproduces these checks; link count can increase with knowledge-only changes. Mocks prove SDK request construction, parsing and local state under fixtures. They do not prove server authorization (including `payments:server` enforcement and order ownership), OAuth provider delivery, browser callback handling, physical device permissions, live WebRTC/media negotiation, live storage, payments, AI provider output, or Production behavior. There is no aggregate runtime-method percentage: the mock suite does not individually execute every constructor, accessor and helper. Generated callable recipes are source-derived usage illustrations, not 858 separately runtime-executed examples.

The dated reports under build-reports/ and evaluations/ are preserved 0.5.1 archive evidence, prominently labeled historical. They do not establish current 0.6.0 installation/discovery or live behavior. This mission does not install the skill globally.
