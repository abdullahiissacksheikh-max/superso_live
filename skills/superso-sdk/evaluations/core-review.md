> Historical archive evidence for supersosdk 0.5.1. Not verification of 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0; see [current coverage](../references/coverage.md).

# Independent core and type system review

Scope was the verified published `supersosdk@0.5.1` npm extraction and the staged skill. Checks used Node 24.7.0 and the staged TypeScript toolchain. No service requests were made.

| Check | Status | Observed evidence |
|---|---|---|
| Package-root declaration and runtime names | PASS | Independently followed declaration barrel exports and imported the ESM root. Exact sets matched 771 declared names and 279 runtime names, with no runtime-only names. |
| Class member declarations | PASS | Recounted 718 own public class constructor, method, and accessor declarations from the source AST and matched their signatures against the inventory. Every declaration checked had a matching own runtime descriptor. Inherited members and callable interface members are separate from this total. |
| Types and configuration | PASS | Matched 493 names with a type alias, interface, or enum declaration and all six `SupersoConfigOptions` properties. `RealtimeConnectionState` is counted both as a type-bearing name and as a runtime value. |
| Root vs. distribution subpaths | PASS | Imported all 175 enumerated `.js` subpaths by installed package specifier and checked their runtime names. The five names found only through deep subpaths are `captureSession`, `withSessionCapture`, `HttpClient`, `buildQueryString`, and `joinPath`. No export map declares a stability boundary for those paths. |
| HTTP extraction | PASS | Independently scanned method calls and helper dispatches. Matched 202 direct HTTP call sites and all 52 shipped helper dispatches. The final 250 rows comprise 249 resolved entries (245 unique verb/path templates) and one exported `joinAndStore` entry whose path comes from the caller. The two shipped `joinAndStore` callers have resolved paths. |
| Socket constructor coverage | PASS after fix | The initial inventory omitted `new Ctor` in `dist/src/media/events.js:191`. The alias is declared as `const Ctor = globalThis.WebSocket` at line 186. Regenerated inventory resolves that alias and includes the site. |
| Dynamic request traceability | PASS after fix | Expanded media entries now retain wrapper dispatch argument expressions as well as the shared HTTP call. For example, `PermissionsModule.cancelStageRequest` supplies an undefined body at `dist/src/media/permissions.js:49`. `VoiceRoomsModule.raiseHand` supplies participant headers at `dist/src/media/voice-rooms.js:106`, while `promote` at line 114 omits them. |
| Entry points and source artifacts | PASS | Manifest and nested `dist/package.json` agree with the ESM guidance. Node 24.7.0 loaded both the ESM root import and synchronous `require(esm)`. All 350 maps lack embedded original source. |
| Transport and compatibility guidance | PASS | Cross-checked URL joining, versioned payment routes, header precedence, FormData handling, explicit signal behavior, timeout coverage, envelope handling, and error mapping against `dist/src/config/SupersoConfig.js` and `dist/src/client/HttpClient.js`. Browser behavior and other Node versions were not tested. |

This review verified inventory coverage and transport behavior visible in the artifact. The domain mock suites carry the request-level assertions.
