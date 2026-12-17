# Universal Media architecture index

Start at the [master](MASTER_ARCHITECTURE.md). This layer is the canonical **target design**. The [original research index](RESEARCH_INDEX.md) retains the 31 documents and owner briefing as evidence, including failed qualifications. Current behavior is defined by the inspected source and retained artifacts. Future operations use U2, persistence and authorization U3, execution U4, applications U5, architectural choices U6 and task ordering U7. A narrower security limit wins. Incompatible changes require new review. No proposed method is a published API.

## Traceability by master mission section and deliverable number

| ID and authority | Mission sections | Deliverables (§28) | Future owner and evidence |
|---|---|---|---|
| [U1 · source and capability delta](BASELINE.md), [gap matrix](CAPABILITY_AND_GAP_MATRIX.md) | 3–4, 27 | 2, 3 | F01 baseline lead, AT-01 and package hashes |
| [U2 · API, SDK, signaling, events and worker operations](CONTRACTS.md) | 7–9, 11–17 | 6, 7 | F02–12 per operation, SDK and Core leads, U2 test oracle plus AT-01, 09, 20 |
| [U3 · state, service boundaries, threats and recovery](DATA_AND_TRUST.md) | 9–16, 18 | 5, 6, 10, 18 | F02 security, F04 database, F06–12 domain owners, AT-02–05, 09–19 |
| [U4 · runtime, placement, capacity and operations](MEDIA_RUNTIME.md) | 6, 8, 11–12, 18–20 | 11, 12, 13 | F03 RTC, F07–12 operations and processing, AT-06–09, 14–19 |
| [U5 · experiences, native and dashboard](EXPERIENCES.md) | 5, 7, 9, 12, 16–17, 22 | 4, 8, 9 | F04–07, F09–10, F12 product owners, application matrix plus AT-06–16, 20 |
| [U6 · master and decision resolution](MASTER_ARCHITECTURE.md), [ADR evidence](decisions/ARCHITECTURE_DECISIONS.md) | 1–3, 5–8, 18, 23 | 1, 14 | F01–12 per ADR owner mapping, original ADR acceptance rows |
| [U7 · graph, registry and migration gates](DELIVERY.md), [future cases](verification/FUTURE_ACCEPTANCE_SPECIFICATIONS.md) | 21–22, 24, 26 | 15, 16, 17, 18 | All package leads, independent QA, AT-01–20 and supplemental U7 gates |
| [U8 · implementation prompt](FINAL_IMPLEMENTATION_MASTER_PROMPT.md) | 21–22, 24, 26–31 | 22 | Future authorized lead, release gates |
| U9 · this index and [report with owner register](FINAL_ARCHITECTURE_REPORT.md) | 1–3, 23–24, 26–31 | 20, 21 | Owner and release lead, no automatic approval |
| [U10 · ledger and independent review](ARCHITECTURE_STATUS.md) | 23–31 | 19 | Independent reviewer and lead, semantic review and local validation |

## Coverage rules

For each F task use the same-ID briefing card and original work package plus U7. For v1 method details follow the U1 HTTP appendix and dual SDK parity. For proposed bodies use U2 and its linked draft schema only where U2 incorporates it. For control and signaling see U6 plane table, U2 frames and U4 negotiation. For model arithmetic apply U4 to the earlier capacity tables. For owner choices use U9. The 2026 research report, pilot estimates, old prompt and original validation remain historical. The ledger records the reviewed edition and any corrections.
