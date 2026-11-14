# Master research report

## Decision

Build a compact, project-oriented interface for developers operating real infrastructure. Distinguish project identity, operational controls, and technical data by typography, alignment, and surface level. Use an indigo accent for selected controls and sparse primary actions, reserve status colors for actual state, and keep identity assets and project colors intact.

## Evidence and priorities

| Evidence at baseline | Design decision | Verification |
|---|---|---|
| Project Overview renders a 640px container and two-column metadata grid with large outer padding | Use the available workspace for identity, description, structured metadata, and existing destination links | Every field and null fallback stays visible at 320px and at desktop width |
| My Projects owns active/archived/all state separately from search | Put existing search and segments on one toolbar, with distinct empty results and empty account presentation | Search, clear, archive, restore and list refresh yield the same outcomes |
| Layouts combine inline style, local CSS and global tokens | Establish one token owner and migrate vertical slices | Shared controls pass both themes while unconverted pages continue to render |
| Website Settings dates its state by revision and stages local image selections separately from server publication | Give toolbar state and preview a consistent spatial relationship | All upload, replace, remove, draft, publish, discard, restore tests pass |

The redesign starts with [design foundations](06-DESIGN-SYSTEM-SPECIFICATION.md), then [shell and IA](07-INFORMATION-ARCHITECTURE.md), [My Projects](08-DASHBOARD-REDESIGN.md), and [Overview](09-PROJECT-OVERVIEW-REDESIGN.md). Service and Admin slices then share the same primitives. Any unresolved behavior is an investigation task for Phase 0. See [verification](20-TESTING-AND-VISUAL-REGRESSION.md).

## Evidence boundaries

Route and composition findings come from source inspection. Observed issues in this package refer to inspectable layout and control construction unless stated otherwise. No authenticated product usability study, production write, or visual benchmark session occurred. Persona needs are hypotheses. Preserve evidence of pre-existing gaps rather than substituting invented UI or simulated metrics.
