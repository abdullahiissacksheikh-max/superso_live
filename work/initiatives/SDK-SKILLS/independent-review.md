# Independent SDK skill review — 7 December 2026

Reviewer: independent AI sub-agent. Scope: `skills/superso-sdk`, `skills/superso-flutter-sdk`, their exact published 0.5.2 package fixtures, and release archive verification when supplied. Source authors and reviewer are separate. Reviewer edits are limited to this report and disposable `.run/sdk-skills/qa` fixtures. No product/backend source, shared data, credentials, global installation, provider calls, publication or production operation.

## Another-AI document-based simulated fresh-agent exercise

This is not a true fresh client or actual Codex/Claude client invocation. Repository startup/policy metadata was visible. To simulate an external app, the reviewer used only the skill trees and exact published package contents for implementation guidance; no private backend/API documentation was consulted. Full request/derived response and initial findings are recorded in disposable `.run/sdk-skills/qa/forward-exercise.md`.

The request combined secure email/password and phone OTP sign-in, private notes CRUD, realtime updates, unsupported passwordless email OTP, TypeScript/Dart initialization, errors, credential/lifecycle limits and minimum verification. The guides support correct imports, JS sendOTP versus Dart sendOtp, correct phone purpose constants, distinct realtime handle names, versioned bases, envelope and exception handling, token memory ownership, explicit refresh and socket cleanup. No SDK ownership-policy provisioning method or passwordless email session method was invented. Private data acceptance is explicitly conditional on separately verified server authorization.

## Findings and corrections

1. JS entrypoint step 1 named 0.5.1 below 0.5.2 metadata. Source author corrected to 0.5.2; independently reread.
2. Both auth guides omitted an explicit unsupported passwordless email OTP session-login warning. Authors added the distinction: generic code verification yields null/void, does not capture a session, and must not be treated as login. Independently reread against published email/phone implementations.
3. Private-notes ownership and cross-user realtime denial were insufficiently explicit. Both authors added server-enforced ownership boundaries and negative acceptance checks. A filter, owner field, role label or metadata is not an authorization mechanism; unrestricted/admin keys must not be embedded in apps. These checks are required application acceptance, not claimed mock results.
4. JS cross-module integration consumed database data without checking its success envelope. Author added the check; independently reread. Final archive example compile remains to be checked after freeze.

No open blocking issue in the inspected source contracts. Exact prospective-final archives independently passed the gate below; final canonical seal must reproduce the same archive hashes.

## Independent checks executed

- Independently hashed every extracted exact artifact file against shipped provenance: JS 709/709 and Flutter 66/66 match. Registry-digest retrieval was performed by the lead; this review establishes extracted file identity against those manifests, not a new online registry observation.
- JS offline verifier in `.run/sdk-skills/qa/js-independent-1`: exact file identity, fresh source extraction/parity, regenerated coverage manifest, catalogs, links, credential/path scans, strict TypeScript example compilation and 20/20 HTTP/socket mock tests passed. Log `.run/sdk-skills/qa/js-independent-1.log`.
- Dart analyzer extraction in `.run/sdk-skills/qa/flutter-independent-1`: 52 libraries, 330 root names and 197 direct service HTTP sites; all regenerated JSON inventories equal canonical inventories.
- Isolated Flutter examples: `flutter analyze --no-pub` clean; 38/38 fixture tests passed. Logs `.run/sdk-skills/qa/flutter-{extract,analyze,test}.log`. Existing resolved dependency tooling was reused; no SDK implementation changed.
- JS coverage audit and Flutter audit independently rerun successfully. Every manifest callable references an existing API/example file, and every HTTP dispatch has a callable mapping.

## Coverage interpretation

JS: 776 root declaration names, 280 runtime names, 724 own class callable/accessor declarations, 100 functions and 29 reachable factory-backed interface callables yield 853 callable entries. Flutter: 330 root names and 1,035 explicit callable declarations. Constructors/getters/operators are not conflated with ordinary methods, and inherited declarations count where defined. Type-only names are not described as runtime methods. Deep/internal-only declarations remain separate.

Both languages distinguish 248 normalized fixed HTTP verb/path shapes from dispatch counts and dynamic caller/CDN paths. WebSocket upgrade/frame inventories are separately classified. Source/extractor review and regeneration agree with catalogs. Generated usage shapes reference actual declarations; they are parameterized documentation, not hundreds of individually executed runtime tests. Per-method entries link declared types, concrete wire evidence where HTTP-linked, domain errors/permissions and platform boundaries; generic domain pointers do not assert universal authorization or fabricated server schemas. Selected mocks cannot establish provider delivery, deployment authorization, browser/mobile runtime compatibility or production behavior. Historical 0.5.1 reports remain labeled historical.

## Additional denominator and tooling review

The JS author found 15 additional factory/property-backed interface callables during final surface review. Reviewer independently checked the shipped `realtime/channels` and native socket factories: two database handle factories, two subscription methods, seven nested document/collection event handlers and four returned native socket send/close methods are real callable surfaces. Adding them yields 29 interface callables and 853 total entries. Class-backed interfaces are not separately counted again, and caller-supplied dependency callbacks are not fabricated as SDK implementations. `createChatModule` correctly creates a callable object without dispatching HTTP itself.

Root release helper code independently reviewed for immutable deterministic archives, exact archive/source file comparison, source symlink exclusions, traversal rejection and package extraction limits. The initial 17/17 release-tool fixtures passed independently with a QA-local redirected temporary root. Reviewer requested two improvements: validate VERSION's embedded content checksum/identity and reject stale populated extraction destinations. Lead implemented both; reviewer reread the changes and independently reran all updated 21/21 fixtures successfully. New extraction validation also reruns portable checks on fresh extracted trees. An intermediate run during fixture updates failed two old baseline fixtures; corrected fixtures now pass.

## Prospective final ZIP gate — passed

Independently extracted both ZIPs from `.run/sdk-skills/candidate-50c2_aev/skills/dist` to `.run/sdk-skills/qa/candidate-extracted`. Independently checked full archive SHA-256, CRC, unique entries, single correct root, regular-file mode and absence of absolute/traversal paths. Every source file matches canonical bytes except the deliberately prospective verified `VERSION.json`; metadata scopes verification to exact package/static/selected offline mocks and excludes live/device/Production verification. Full extracted VERSION content checksums, identity/version/revision, frontmatter, paths/anchors and privacy scans pass.

| Skill | Files | Callable declarations | Manifest interface/dispatch rows | ZIP SHA-256 |
|---|---:|---:|---:|---|
| JS | 263 | 853 | 258 (254 HTTP + 4 WS) | `2a9d62512df54793cff1c45772e22af15f6bfe9c04a9d5a66a1a92b4cadc341b` |
| Flutter | 193 | 1,035 | 252 HTTP (251 fixed + 1 dynamic) | `bdbc0caf3d5def746d4068810a02b387062c26365553acc2c4f979590e9c3d5c` |

All four initial corrections are present in extracted archives. Reviewer reran the JS complete offline verifier from the extracted skill: exact published package hashes, extractor/coverage regeneration, strict typed examples and 20/20 mocks passed (`.run/sdk-skills/qa/js-zip-verify.log`). Reviewer ran extracted Flutter examples with reused resolved dependency metadata: analyzer clean and 38/38 mocks passed (`flutter-zip-analyze.log`, `flutter-zip-tests.log`). Exact package source extraction parity had already independently passed; these later tests verify archived recipes.

Independent review verdict: **passed for these exact prospective archive hashes and stated static/local-mock scope**. Lead may seal identical VERSION metadata into canonical source and generate byte-identical final ZIPs, then record final hash equality. Any content change requires renewed affected verification/review and immutable archive handling. This verdict does not claim true fresh-client discovery, live providers, full individual-method runtime coverage, private-note server authorization, browser/device platform execution, global installation or deployment.


## Final canonical acceptance — passed

Lead sealed reviewed VERSION bytes into canonical sources. Reviewer independently recomputed both final `skills/dist` archive hashes and compared every ZIP file directly with its canonical source: exact equality and the same previously reviewed hashes above. Reviewer reran final `verify-dist`: no errors; its actual fresh extraction and extracted portable validation passed. Child skill bytes are unchanged from reviewed candidates.

Reviewer inspected the parent helper's release-history addition: entries are keyed by skill ID, SDK version and skill revision, an existing differing entry is rejected, later revisions preserve earlier ZIPs, and SHA256SUMS retains all recorded releases. Independently reran the expanded **22/22** tooling fixture suite, including r2 preservation of old archive bytes and checksum history; all passed. This supersedes the intermediate 17/20/21 fixture totals above for final parent-tool acceptance.

**Final independent acceptance: passed** for canonical sources, the two exact final ZIPs and the evidence boundaries recorded here. No remaining reviewer blocker. SDK-DOC01 is a separately registered artifact prose cleanup; no runtime SDK change or version bump is implied by this skill acceptance.

## Living policy and integration acceptance — passed

Reviewer independently read `docs/engineering/sdk-skills.md`, `skills/README.md`, and the skill-gate additions in AGENTS, SDLC, release policy, task template and release template. These establish five independent backend/JS SDK/Flutter SDK/JS skill/Flutter skill impact decisions with contract evidence. The five release scenarios cover backend/dashboard-only, JS-only, Flutter-only, both SDKs and skill-only correction; unaffected artifacts remain unchanged, dependent SDK publication follows backend availability, and incomplete required skill synchronization prevents full release closure.

SDK version and skill revision are explicitly separate. A skill-only correction increments only the affected skill revision and generates a new immutable archive without manufacturing an SDK/npm/pub.dev release. Canonical source is singular; extracted copies are not independent editable authorities. Revision2+ naming, retained old ZIPs/checksums and append-only release history agree with the reviewed tooling. Published package support cannot be inferred from unreleased private source.

The skill index accurately reports 853/1,035 static callable entries, separates methods/constructors/functions/getters/HTTP/WS/runtime evidence, and routes users to self-contained artifacts requiring no private backend access. Scope disclaimers explicitly avoid claiming newly activated CI, actual model-client discovery, live provider/device execution or mock proof of server authorization. Parent policy/index changes do not alter the already accepted frozen child skill bytes. Existing owner release/publication/production authority remains separately gated.

**Policy/integration independent acceptance: passed; no additional reviewer issue found.** This is a document/workflow consistency review, not execution of a future release or remote enforcement qualification.
