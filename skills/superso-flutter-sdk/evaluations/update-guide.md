> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Update to another release

1. Retrieve the new exact pub.dev version with [acquire.py](../scripts/acquire.py). Record archive and manifest changes. Review added entrypoints, dependencies, conditional exports, platform requirements and removals.
2. Run the [Dart AST extractor](../scripts/inventory_tool/bin/extract.dart) against the new archive in a temporary checkout. Diff public namespaces, own member signatures, serialization, dispatch sites and expanded paths. Review any new helper or transport patterns before relying on the version-specific renderer.
3. Compare socket frames, event payloads, credential handling, platform lifecycle and runtime behavior against shipped source. Regenerate references and update examples and regression fixtures.
4. Resolve the new pinned dependency, rerun analyzer, formatting, mocks, link checks and independent installed-skill acceptance from a separate project. Publish the evidence alongside an explicitly versioned skill revision.
5. Retain the 0.5.1 reference until the newer revision has passed verification.
