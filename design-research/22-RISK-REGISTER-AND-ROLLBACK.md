# Risk register and rollback

| Risk | Trigger or detection | Mitigation and owner |
|---|---|---|
| Global style blast radius | Untouched pages change visibly | Compatibility aliases, primitive theme snapshots, role 3 |
| Route/role drift | Redirect, deep link or account behavior differs | Keep route registrations, verify direct entry and Back, roles 2 and 9 |
| Async remount or duplicate call | Trace shows additional fetch, SSE or submit | Preserve keys/effect dependencies and outlets, role 7 |
| Upload or publication state loss | Preview changes after failed replacement or public config changes before Publish | Preserve handlers/revisions and test recorded lifecycle, roles 6 and 9 |
| Secret exposure | Key appears in screenshot, DOM after dismissal or trace | Fixture secrets only, mask evidence, verify clearing, role 9 |
| Mobile keyboard obstruction | Sticky UI or table hides focus/actions | Reflow and 200% zoom checks, role 8 |
| Conflicting agent edits | Two workers own same file | Coordinator lock, stop both conflicting edits and assign one owner, role 11 |
| Baseline dependency failure | Fixture unavailable or existing failure | Record separately, obtain equivalent authorized fixture, keep gate open, role 11 |

Phase changes stay independently reviewable. If an isolated slice regresses, remove it from integration or restore that slice to the baseline in the review worktree while preserving unrelated work. Reapply required shared-token compatibility before rerunning prior slices. Avoid destructive reset and protect the user's primary checkout. No production rollback is needed for this non-deployment workflow.
