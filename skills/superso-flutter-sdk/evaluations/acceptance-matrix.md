> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Acceptance matrix

| Requirement | Evidence | Status |
|---|---|---|
| Exact 0.5.1 archive and publisher integrity | [Provenance](../inventories/provenance.json), [acquisition script](../scripts/acquire.py) | PASS |
| Root exports, signatures, serialization and HTTP reconciliation | [API](../references/api/index.md), [coverage](coverage-report.md), [Core review](09-core.md) | PASS |
| All eight domain guides, typed route adapters and practical workflows | [Skill entrypoint](../SKILL.md), [examples](../examples/README.md) | PASS |
| Strict Dart and Flutter analysis, formatting and local mocks | [Verification script](../scripts/verify.sh), [final audit](FINAL_AUDIT.md) | PASS |
| Independent SDK and example review with corrections | [Task board](task-board.md), [QA](10-independent-qa.md), [specialist reviews](specialist-reviews.md) | PASS |
| Global discovery and model-backed use from unrelated Flutter project | [Fresh acceptance](fresh-acceptance.md) | PASS |
| Device capture, live services and alternate platform matrix | [Limitations](limitations.md) | NOT RUN |
