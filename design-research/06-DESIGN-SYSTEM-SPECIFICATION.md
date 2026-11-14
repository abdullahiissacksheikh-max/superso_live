# Design system specification

Use `frontend/src/theme/index.css` as the integration point. One owner adds semantic aliases first. Ship page-level overrides only where a documented component variant cannot express the intent. Keep published login branding variables scoped to its presentation.

| Category | Values and use |
|---|---|
| Typography | Inter/system sans and existing JetBrains Mono/system mono. 12/16 metadata, 14/20 controls and body, 16/24 section labels, 20/28 section titles, 28/36 page titles. Weights 400, 500, 600. Technical identifiers use mono; tables use tabular numerals for amounts and counts. |
| Spacing | 4px base. 4, 8, 12 for control internals; 16, 24 for group spacing; 32, 40 for page sections. Compact pages use 16px side gutters, desktop starts at 24px. |
| Shape | 6px control, 10px panel, 14px modal, pill for status marker only where a compact badge helps. |
| Border and elevation | 1px neutral separators, elevated contrast for active controls, shadow on overlays only. Use a 2px focus ring with 2px offset. |
| Iconography | Reuse existing icons; 16px default, 20px for nav and identity accompaniment. Decorative icons hidden from assistive tech. |
| Density | Standard control height 36px, touch 44px; table rows 40px default, multiline auto. Form labels align at 14px with 8px gap to control. |
| Motion | 100ms feedback, 160ms overlay, up to 220ms layout transition. Preserve reduced-motion behavior. |

Theme values live in [13](13-DARK-LIGHT-THEME-SPECIFICATION.md). Component variants and lifecycle rules live in [12](12-COMPONENT-LIBRARY-SPECIFICATION.md). Validate both old and new components before removing any alias.
