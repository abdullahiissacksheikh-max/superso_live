# Design system and dashboard UX

Status: current tokens plus linked requirements. No redesign is proposed here. Owner: project owner. Last verified: 2026-12-04 (static reading, base `c167bce` + working tree).

| Topic | Source of truth |
|---|---|
| Tokens (type, 4px spacing, color, radius, motion) | [frontend/src/theme/index.css](../../frontend/src/theme/index.css) — actual values |
| Light/dark | `data-theme` on the root element, stored as `superso-theme`, OS preference on first load: [ThemeContext](../../frontend/src/theme/ThemeContext.tsx) |
| Specification | [design system](../../design-research/06-DESIGN-SYSTEM-SPECIFICATION.md), [themes](../../design-research/13-DARK-LIGHT-THEME-SPECIFICATION.md) (proposed starting values; CSS wins on conflict) |
| Components | [ui/](../../frontend/src/components/ui), [component spec](../../design-research/12-COMPONENT-LIBRARY-SPECIFICATION.md) |
| Information hierarchy | [information architecture](../../design-research/07-INFORMATION-ARCHITECTURE.md) |
| Responsive and accessibility | [standards](../../design-research/14-RESPONSIVE-ACCESSIBILITY-STANDARDS.md): WCAG 2.2 AA target; 320-1440px and 200% zoom |
| Past evidence | [QA evidence](../../design-research/QA-EVIDENCE.md) (historical) |

Rules for UI changes: use tokens; verify both themes and narrow widths; keyboard and focus behaviour; distinct loading, empty, error, disabled and success states; text alongside status colour. WCAG conformance is a target, not a verified claim.
