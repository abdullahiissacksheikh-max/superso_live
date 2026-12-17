# PROG-22: Skills and fresh-agent acceptance
Hierarchy: Product → Programmable Platform → Stage B → PROG-22
- Initiative / feature: [PROGRAMMABLE-PLATFORM](../initiatives/PROGRAMMABLE-PLATFORM/STATUS.md)
- Status: in-progress
- Priority: high
- Owner: Skills specialist and independent fresh agents (assignment proposed)
- Reviewer: independent security/QA reviewer other than implementation author; not assigned until Stage B
- Branch: main ceae0d3 plus preserved dirty worktree; mission changes uncommitted
- Target environment: Development then Staging; Production only separately authorized
- Credential reference/purpose: none retrieved; exact stage authority required before runtime actions
- Backend/API impact: proposed additive management architecture; no code implemented
- JS SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- Flutter SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- JavaScript skill impact: future targeted version sync, no Stage A source change
- Flutter skill impact: future targeted version sync, no Stage A source change
- Dependencies: PROG-19, PROG-20, PROG-21
## Objective
Skills and fresh-agent acceptance, following [approved design when authorized](../initiatives/PROGRAMMABLE-PLATFORM/architecture.md).
## Scope / out of scope
See [measurable acceptance and dependency graph](../initiatives/PROGRAMMABLE-PLATFORM/verification-roadmap.md). Implementation authorized by explicit owner O1–O9 approval on 2026-12-11. No secret retrieval, startup/migration, provider call, publication, push or production action without its exact scope authorization.
## Acceptance checklist
- [ ] Canonical skills aligned to exact RC/published contracts; real A/B/C/D acceptance, manual intervention log; immutable archives/hashes
- [ ] Full corresponding acceptance row and domain/common suites pass with evidence
- [ ] Independent review and applicable owner gates recorded
## Completed / current / remaining
Identified only; all implementation and runtime verification remaining.
## Modified paths
None. Lead assigns disjoint file ownership before work; stop on concurrent ownership conflict.
## Decisions
Architecture/API contract snapshot approved by owner O1–O9; implementation must satisfy it. No mandatory criterion deferred to claim done.
## Test evidence
None; future command/stage/candidate/hash/result/reviewer required.
## Blockers
Stage A O1–O9 approved 2026-12-11; remaining implementation/review/test dependencies and mandatory technical gates outstanding.
## Next action
Continue approved scope after checking current checkpoint, ownership and dependency acceptance; routine owner reconfirmation is not required.
## Verification status
Not started.
## Deployment status
Not started; tracked independently from task state.
## Session history
- 2026-12-11: registered pending as proposed Stage B task; no implementation.

## Input qualification finding — 12December2026

Dependency preparation only; whole task remains **pending**. Generic installed superso-sdk alias at the declared .agents skill location reports0.5.1; current approved baseline skill is the declared versioned0.7.0revision3 source. Root used versioned source/full MANDATORY_INTEGRATION_POLICY for media verification design; no global install/edit and no claim canonical0.7r3 ZIPs failed. At proper skills/fresh-agent gate, verify intended external client selects correct version/distribution and record intervention. Source-only management candidates remain unreleased; do not teach them as published APIs until actual release. No SDK version change is required merely to correct a skill alias; follow canonical distribution and skill-revision policy.

## Local management client callable inventory

PROG-22.JS-CALLABLE-INVENTORY pending → in-progress. Dependency preparation for the existing skills task. The compatibility specialist will verify declarations resolved through the trusted-tooling package entry and callable descriptors on an inert client constructed from the retained c0179f2e candidate. Acceptance requires exact package-byte provenance, zero method/provider/network calls, an auditable full client graph and distinct review. The parent remains pending. Scope includes only this record and private qualification artifacts.

Local callable inventory reached approval for independent review. Exact retained source-candidate npm archive c0179f2e04f4c0c8a078658800eed44575689240b68b40002f85cd4c1251f397 matched all 741 installed package files individually before and after introspection. TypeScript 5.9.3 resolved supersosdk/management through the package exports, checked declarations with zero diagnostics and traversed the instance type of its exported SupersoManagement class. Each public callable declaration matched a function-valued property descriptor on one inert client. There are 51 public callable paths across 12 namespace paths, including collections (7), rules (10), indexes (8), policies (5), enforcement (2), would-deny (2), configuration (11), authorization (3), operations (2) and audit (1). The emitted private configuration.project helper was excluded according to its private declaration. An initial stricter runtime-only check correctly stopped on that helper; the final classifier distinguishes declared-private implementation functions from unknown functions. All 69 input declarations and the compiler bundle were fingerprinted. Kernel network access was disabled for the Node child, the credential provider and transports remained unused and no management method was invoked. The origin of these controls and the exact member signatures are in .run/sdk-skills/management-callable-inventory-4vrq85yi/run-36b5da97002947cc/report.json, SHA256 b0a4615b604459b4597bb5b8b228b750fbef7351a68e9fe7bc4ff1e38fc90d8d. Rerun via python3 -B .run/sdk-skills/management-callable-inventory-4vrq85yi/qualify.py to generate fresh evidence.

This covers the candidate management-client graph only. Utility exports, method behavior, live route/authorization evidence, full cross-SDK parity, registry artifacts and future released-skill synchronization remain in their respective verification gates. The published 0.7.0 skill and its archives were preserved. Parent task remains pending.

Independent lead reran the candidate tool in run-6a4582f6841480f1. Its typed and real descriptor inventory reproduced the same report SHA256 b0a4615b604459b4597bb5b8b228b750fbef7351a68e9fe7bc4ff1e38fc90d8d, 51 callable paths across 12 groups and byte equality of all 741 installed entries with the tested c0179f2e archive. PROG-22.JS-CALLABLE-INVENTORY approval → passed → done for this candidate-only check. Wire behavior, distribution and independent fresh-agent application acceptance remain separate.

PROG-22.PORTABLE-CANDIDATE-SKILLS pending → in-progress. The skills specialist owns an additive candidate preparation command, the portable provisioning reference and this card. Acceptance requires binding the exact retained RC inputs and verified r3 archives, producing fresh job-local skill directories, preserving mandatory policies and released files, checking the copied trusted-tool examples with the exact packages, and distinct review. Real fresh-agent use and coordinated publication are tracked separately.

PROG-22.PORTABLE-CANDIDATE-SKILLS is at approval for distinct review. The [canonical preparation instructions](../../skills/README.md#prepare-paired-skills-for-a-candidate-trial) bind the exact retained JS tarball c0179f2e and Dart 61-library fingerprint 85c9fa49/pubspec 48c7f996. The job-local builder combines each pinned r3 archive with its pinned tool example and shared provisioning reference, preserves each complete mandatory policy as a prefix, and labels the generated skill as an unpublished candidate. All released ZIPs passed verify-dist. Examples are identical to the helpers previously used by both SDKs in real disposable run-ltrjb26m. In this continuation they compiled independently from the generated skill directories, with TypeScript strict NodeNext and a Dart consumer using the retained package config, under a deny-network profile. Candidate directories are .run/sdk-skills/portable-management-64df1e8k. JS 271 files (tree a641d372…) and Flutter 207 (tree 2886c381…). Only SKILL.md and the policy gain candidate notices compared to their extracted baseline. Three candidate files per skill carry identities, guidance and a typed example. A reviewer can rerun the producer in the README, then run python3 -B .run/sdk-skills/verify-management-previews-local.py with the new output directory. These checks leave fresh external A/B/C/D implementation, live shared stages and the coordinated package/skill releases open. No runtime SDK, public version, canonical released skill archive or registry action changed.

PROG-22 moved from pending to in-progress for portable RC skills and fresh consumer acceptance. PROG-22.FRESH-AB pending → in-progress. Two separate external-consumer agents authored applications using the candidate skills and supplied package interfaces. Offline JS import and Dart analysis passed. Record runtime access checks, actual approval handling and independent verification before closing this scope.

Portable preview review returned two findings: make the UUID apply key explicit and identify the pinned RC contract for candidate-only methods. The template and builder now supply both. The lead compared both regenerated file trees with the independently rebuilt original; only the policy and provisioning reference changed in each. The rebuilt examples passed strict NodeNext TypeScript and Dart compilation under deny-network in .run/sdk-skills/preview-compile-atx_6tht. Final .run/sdk-skills/portable-management-tvbjoeo8 trees have 271 JS files (4afe919a12126e0bc097c11be94df84b57bc9525e7f5de370e8be695658cd858) and 207 Flutter files (0d530fdf0126170afb3318f5e71a3fa8e780f45b72e5c70a396508afdf1f87b5). PROG-22.PORTABLE-CANDIDATE-SKILLS review findings returned to in-progress, then approval → passed → done within this candidate-only scope. The fresh authors used the earlier verified preview, as recorded above.

PROG-22.FRESH-AB in-progress → approval. Run-5khs2kf7 passed 62/62 checks on backend 19d2838983f63e43c6a6ddf7dd27622ce67fb1a3eb4e682376dea23164dad34b, result SHA256 6b83ce4ab57c22530e6782a3123ea294cb7df71bebebdd7cacc8bdad234d8145. Both blind-authored apps provisioned from approved plans, then checked owner/other/guest access across two disposable stage profiles. Parent supplied isolated project identities, login maps, precise approved plan confirmation and package installation. Author-produced sources were copied without edits. Independent review found all 741 package files equal to c0179f2e, despite tarball mode differences in 737 files. Exact byte-level evidence and failed scope2 cleanup triage are in .run/programmable-platform/continuation-005/fresh-apps-evidence-1kgq2qt0/comparison.json. Historical RC Dart library is frozen at .run/fresh-application-dart/rc-85c9fa49. These runs did not use shared accounts.

PROG-22.FRESH-AB approval → passed → done for paired disposable application integration. Independent coordinator ran both language applications against d660783a using the fixed reviewed sources, exact known synthetic project plans and a distinct approval boundary. Run-wqgf35zg 62/62; result SHA256 662e7eb44c0a921ef62506622cdc1110cbbf0a2e1f5200b672fc438ea1c4bd63. Each stage froze the same 61-file Dart library (89110a46) and manifest (48c7f996). The qualifier JS tarball 4c02428f contains the same 741 files as the reviewed 3592f0df preview candidate. Fresh authoring used the earlier candidate guidance. Current typed consumer compilation and paired integration are separate results. Final schema and SDK read guidance are in .run/sdk-skills/portable-management-8n7a8dx2, independently rebuilt with 272 JS and 208 Dart files. The published archives remain 0.7.0 revision 3. Parent in-progress.

PROG-22.SUMMARY-PREVIEW pending → in-progress. Bind the two verified summary candidates to the existing preview builder, document typed totals, revision and explicit coverage limits, reproduce the predecessor and reject mixed inputs. Distinct review required before acceptance.

PROG-22.SUMMARY-PREVIEW in-progress → approval → passed → done for the paired candidate previews. Independently regenerated .run/sdk-skills/portable-management-c1vjpjnu equals .run/sdk-skills/portable-management-8gj9x9o_. JS 272 files 4e1312e187d098196c9f2c9b74cbafba9153450ab222010154bc1a7dbfe2af7e; Flutter 208 files 32f53f26fd8f450a50eb976ffafa4fb909e3bcd54776dc3ac2907c26c17f4fdd. Only candidate-input.json and the candidate management guide changed for each skill. The previous timestamp preview reproduced exactly, and both mixed pairs were refused. No published skill or registry change.

PROG-22.SUCCESSOR-APPS pending → in-progress. Lead owns disposable rerun of unchanged independently authored apps against successor SDK snapshots. Require 62 checks, exact Core, paired artifact verification, isolated restores and distinct review.

PROG-22.SUCCESSOR-APPS in-progress → approval → passed → done within disposable scope. .run/programmable-platform/continuation-008/fresh-RB4Bie2U exited zero. Distinct QA review of .run/ops-readiness/stages/run-jw8c86z5/result.json (a1ca58a61a22ea9f9fdf7c5e6da7f23074a853032d351a30f3719d586511f095) verified all four authored pins against both copies, plan approval, apply, runtime and two restores (62 checks). Exact run-ch3tqqp8 binary, package and library hashes. This verifies retained applications with the successor packages. The agents originally authored them with earlier previews.
