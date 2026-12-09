> Historical archive evidence for supersosdk 0.5.1. Not verification of 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0; see [current coverage](../references/coverage.md).

# Final audit

**COMPLETE WITH LIMITATIONS.** The standalone skill was installed at the user level and discovered by a fresh Codex app-server launched from an unrelated temporary directory. All executed package, catalog, compiler, documentation and mock checks passed. Model-backed implicit activation, browser capture and live service integrations were not run.

| Check | Status | Evidence |
|---|---|---|
| npm identity, exact version, and integrity | PASS | Official registry metadata, SHA-512 SRI, SHA-1, 705 per-file SHA-256 hashes; [inventory](PACKAGE_INVENTORY.md) |
| Entry points, declarations and runtime | PASS | All 771 root declarations, 279 runtime names, 718 own class callable/accessor entries, and 175 shipped JS subpaths reconciled; Node 24.7.0 import and require tested |
| HTTP extraction and dispatch | PASS | 202 direct transport sites and 52 helper dispatch sites; 249 concrete entries yield 244 normalized verb and path shapes, plus one caller-supplied helper path. Mock requests exercised all 244 fixed shapes |
| Event and signaling extraction | PASS | Four WebSocket transports catalogued; media names matched both declarations and runtime exports; general realtime, storage, signaling and all 77 media room names exercised in mocks |
| Strict TypeScript and imports | PASS | Ten example files and typed fixtures compiled in TypeScript 5.9.3 with strict NodeNext, ES2022 and DOM libraries, with declaration checking enabled |
| Offline runtime verification | PASS | 18 passing tests across auth, database, realtime, media, storage, notification, payment, AI, core and cross-module integration; isolated mock fetch and WebSocket |
| Documentation and coverage | PASS | Local Markdown link and fragment checker; generated API and HTTP references reproducible from source inventories; [coverage units](COVERAGE.md) |
| Skill structure and fixture scan | PASS | Skill Creator validator passed; no common credential signatures or machine-local paths found in the artifact |
| Independent verification | PASS | [Core review](../evaluations/core-review.md) independently reconciled package and transport extraction; [QA](../evaluations/independent-qa.md) audited the staged skill and tested mixed auth, Stripe and media use |
| User-level installation and discovery | PASS | [Official Codex skill location](https://learn.chatgpt.com/docs/build-skills#where-codex-loads-local-skills); a fresh Codex CLI app-server `skills/list` returned one enabled `superso-sdk` with the installed entry point and v0.5.1 description |
| Activation prompt routing | PASS | Independent static review of [seven scenarios](../evaluations/test-cases.md); checks scope, exact-version routing and domain navigation |
| Model-backed implicit activation | NOT RUN | Local app-server discovery was tested without starting a model turn |
| Browser capture, live transport, payments and deployed behavior | NOT RUN | No credentials, SDK service requests, payment attempts or production access; [verification boundaries](../evaluations/limitations.md) |

To reproduce the offline audit, run [verify.sh](../scripts/verify.sh) with Node 24, npm and Python with tar extraction filters available. It creates an isolated temporary directory, uses the npm registry for pinned downloads, and runs SDK requests through mocks. Use [discover-skill.py](../scripts/discover-skill.py) with the installed `SKILL.md` path for a fresh local Codex discovery check.
