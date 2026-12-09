# Flutter official skill 0.5.2 revision 1

Status: local implementation/verification passed; independent review by parent reviewer pending. Ownership is limited to `skills/superso-flutter-sdk/` and this evidence file. Product SDKs and global skills were not changed. JS SDK impact: no change required. Flutter SDK impact: no change required (skill artifacts only).

Authoritative evidence is the exact published pub.dev archives under ignored `.run/sdk-skills/packages/flutter/{0.5.1,0.5.2}/extracted`. 0.5.2 SHA-256: `e51c86f4320bb56c7046ec370f3e31d8c8eb6f89e1a10cd890bf9e194582c59d`. Both version registry metadata/digests are in shared provenance; skill ships a self-contained file-hash provenance, no private backend requirement.

All 166 prior skill resources were read and classified in `inventories/old-archive-disposition.json`; useful unchanged service contracts, models, platform/lifecycle/error details, fixture examples and extraction tools were retained. Dated old evaluation reports are explicitly historical. API/HTTP/model/serializer inventories and typed adapters were regenerated from 0.5.2. There are 11 changed published Dart library files, concentrated in auth/types/client/errors; no other service/socket source changed. Migration explains PKCE callback code exchange, metadata/role labels, email-change reauthentication, exact users:admin scope/action permission, per-request retry override and typed structured errors. No invented identity-link/role-admin SDK methods.

Coverage denominators: 52 library files, one public entrypoint, 330 exported names. Explicit callables: 560 methods, 27 top-level functions, 355 constructors, 88 getters, five operators (1,035 total); inheritance counted at declaration, implicit field accessors/synthesized constructors excluded. Analyzer preserves signatures/nullability/defaults and now resolves field-formal parameter types. 197 direct service HTTP sites expand to 251 fixed dispatch rows/248 normalized verb-path shapes plus one dynamic CDN row. Four socket surfaces/two upgrade paths are tracked separately from local/delegating/model helpers. Complete bridge is `inventories/coverage-manifest.json`; generated per-service callable shapes document all callables, while typed HTTP adapters compile and selected practical flows have runtime mocks. No all-method runtime claim.

Actual checks, macOS arm64 / Flutter3.38.5 (Dart3.10.4):

- Main examples: strict analyze clean;38/38 tests passed using injected HTTP/loopback sockets.
- Separate acceptance fixture: analyze clean;8/8 passed.
- Exact published package tests in disposable fixture:237/237 passed.
- Analyzer extraction tool: Dart analyze clean; no unresolved parameter type classifications.
- Full portable verifier: package retrieval/digest/file-hash comparison, regeneration/diffs, analyzer/format, main/publisher/acceptance fixtures passed. Final rerun status recorded after completion below.
- Skill creator validator passed; local-link/JSON/route-source reconciliation passed (1,408 Markdown links at checkpoint).

New three tests exercise both OAuth providers, PKCE digest encoding/validation, URL/expiry result, callback exchange bodies/token/state, no retry even with POST policy enabled, error code/delay getter shape, role/metadata decode/encode, optional metadata request paths and omitted password in email change.

Reproduce: `bash skills/superso-flutter-sdk/scripts/verify.sh .run/sdk-skills/NEW_DIRECTORY` from repository root. The script retains scratch evidence and never starts the API, migrates data, logs in, contacts providers, publishes, or installs globally. Dependencies/public package retrieval only. Logs are ignored `.run/sdk-skills/flutter-{examples,acceptance,published,full-verification,final-verification}.log`. Portable current evidence is `skills/superso-flutter-sdk/evaluations/verification-0.5.2.md`.

Unverified: live provider/deep-link setup, real SMS/email/payments, server permission enforcement, web/CORS/native media/device builds, alternate Flutter matrix. Independent review remains mandatory; root owns task/global documentation/packaging integration. Documentation-only runtime promotion/deployment is not applicable.

Final checkpoint: full verifier rerun passed all regeneration/diff/analyze/format checks and38/237/8 fixture counts. Read-only repository documentation checker passed:304documents,1,922relative links,0errors,0warnings at checkpoint. Independent QA feedback addressed: email OTP verification is explicitly not passwordless email session login; private notes require server ownership enforcement, with cross-user direct/query/batch/write/realtime/unauthenticated negative recipes labelled unexecuted.
