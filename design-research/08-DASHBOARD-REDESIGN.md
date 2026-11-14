# My Projects redesign

`/dashboard` uses `Dashboard.tsx`, `useProjects.ts`, `ProjectCard.tsx` and project lifecycle modals. Source shows Active, Archived and All segments, search, create, edit, archive/restore and delete controls. Search semantics and local filter behavior must remain baseline-identical.

1. Header with My Projects and existing create action. Keep the same modal trigger and return focus after close.
2. Toolbar places the existing search and status segments together. Maintain current archive count derivation and do not introduce new sort or backend filters.
3. Grid presents a recognizable project mark, name, slug and existing status/metadata. Keep row navigation keyboard-accessible and separate from the action menu. Use one card at narrow widths, two where 280px cards fit, and three or four only when the workspace comfortably fits them.
4. Preserve loading, request error, first-project empty, archived empty and search-empty behavior. Verify the baseline distinguishes those cases before supplying separate visual treatments. Add only presentations supported by existing state.
5. Verify create payload, existing project logo display/fallback, edit, archive, restore and destructive confirmation. A failed delete must retain baseline refresh behavior. Use archived and active fixtures in both themes.
