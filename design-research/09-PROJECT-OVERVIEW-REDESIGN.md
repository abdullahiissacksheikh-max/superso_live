# Project Overview redesign

Actual route `/dashboard/projects/:id/overview`. `ProjectOverview.tsx` reads the project already loaded by `ProjectLayout.tsx`. Source identifies a 640px max-width container, a 64px mark, optional description, and two-column metadata with 40px horizontal inset.

## Proposed composition

| Zone | Fields and behavior |
|---|---|
| Identity | Existing image or project color/initial, name, slug, and explicit environment/status labels near the title. Keep text wrapping and use an accessible fallback image treatment. |
| Summary | Render description only when available. Keep line length around 70 characters without truncating authored text. |
| Project details | Use a semantic definition list for environment, status, region, timezone, Created and Last Activity. On desktop use two or three tracks where the values fit. On mobile use one track and permit long zone names to wrap. |
| Existing destinations | Optional links to API Keys and Settings using the already available project routes and same access context. No new action requests or permissions. |

Keep current field meanings and formatting, especially missing Last Activity, existing timezone and project status. Project status describes the project record. A synthetic health card, uptime, usage meter, latest deploy, timeline or activity feed is future scope.

Acceptance: screenshot the same empty-description, long-name and archived records before and after. Compare every displayed value, request count, deep-link loaded data, Back behavior and keyboard order. Ensure no full-page horizontal scroll at 320px.
