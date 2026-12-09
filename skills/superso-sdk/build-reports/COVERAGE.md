> Historical archive evidence for supersosdk 0.5.1. Not verification of 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0; see [current coverage](../references/coverage.md).

# Coverage and verification units

Counts are generated from the TypeScript symbol graph, runtime module namespace, HTTP AST call sites and reviewed event inventories. Reproduce the inventory and offline checks with [verify.sh](../scripts/verify.sh); [coverage-audit.mjs](../scripts/coverage-audit.mjs) verifies catalog reconciliation. “Verified” below means matched to the shipped npm package or checked in a mock as described, not tested against a deployed service.

| Category | Discovered | Documented | Verified | Missing from catalog |
|---|---:|---:|---:|---:|
| Package-root export names | 771 | 771 | 771 | 0 |
| Runtime subset of root exports | 279 | 279 | 279 | 0 |
| Shipped deep-only symbols (unique declarations) | 5 | 5 | 5 | 0 |
| Own public class constructors, methods and accessors | 718 | 718 | 718 | 0 |
| HTTP verb and route shapes | 244 | 244 | 244 | 0 |
| Concrete HTTP dispatch rows (includes shared paths and payload variants) | 249 | 249 | 249 | 0 |
| General realtime named callbacks | 8 | 8 | 8 | 0 |
| Realtime filtered database callbacks | 7 | 7 | 7 | 0 |
| Media REST operations | 105 | 105 | 105 | 0 |
| Media room event payload names | 77 | 77 | 77 | 0 |
| Media signaling callback names | 13 | 13 | 13 | 0 |
| Storage event payload names | 2 | 2 | 2 | 0 |
| Root interface, alias and enum names | 493 | 493 | 493 | 0 |
| Request-named root types | 70 | 70 | 70 | 0 |
| Response/result-named root types | 49 | 49 | 49 | 0 |
| Error-named root classes and types | 74 | 74 | 74 | 0 |
| Root configuration options | 6 | 6 | 6 | 0 |
| TypeScript example files delivered | 10 | 10 | 10 compiled | 0 |

- Public class members: 555 methods, 155 declared constructors and 8 accessors. Own members are counted once where declared; inherited methods and callable interface members are represented in the exact [API declarations](../references/api/index.md). Public properties appear in the corresponding owner catalog.
- Types: 493 includes a merged type/value name, so it is one greater than the count of type-only root names. Request/response counts use the suffixes `Request` and `Response|Result`; the wider catalog also includes options, parameters, payloads, envelope types and entities used in those positions. Error count uses `Error|ErrorCode|ErrorContext|ErrorOptions|ErrorEnvelope` on declarations. These named subsets are not a claim that all contract types follow a naming convention.
- HTTP: 202 shared-client call sites expand to 249 concrete dispatch rows. Normalizing path parameter names and deduplicating method and path yields 244 route shapes. The exported advanced helper `joinAndStore` also has one caller-supplied path row with no fixed route; its two shipped call paths are verified. The OAuth URL helpers and socket upgrades are catalogued separately.
- Events: Counts above exclude raw message wildcards, acknowledgments, internal hooks and declaration-only names. These have distinct labels in [the socket inventory](../inventories/websocket-events.json). All 77 declared media event names were dispatched through mock sockets. Selected signal frames and general realtime behavior have runtime mocks; see the [final audit](FINAL_AUDIT.md).
- Examples: Each concrete HTTP route is exercised via a typed operation recipe or an isolated mock. There is no meaningful discovered denominator for example files. Browser capture and live media are excluded from the runtime mock result; see [limitations](../evaluations/limitations.md).
