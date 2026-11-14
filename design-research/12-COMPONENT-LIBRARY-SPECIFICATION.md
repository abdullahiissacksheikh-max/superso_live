# Component library specification

Use tokens in [06](06-DESIGN-SYSTEM-SPECIFICATION.md) and [13](13-DARK-LIGHT-THEME-SPECIFICATION.md). Every control uses a 2px focus ring, disabled semantics, understandable accessible name and stable loading geometry. Hover is supplementary. Errors appear near the control and preserve the existing form or retry semantics. Defaults are 14/20 type, 8px internal gaps, 36px controls and 44px touch targets. Responsive layouts keep source order and put overflow inside the relevant component.

| Component | Anatomy, variants and sizing | Mapping and implementation boundary |
|---|---|---|
| Shell, sidebar, top navigation | Section landmarks, 224px nav at wide widths, 56px header, selected trail and icon, menu on narrow widths | ProjectLayout/AdminArea/Dashboard. Preserve providers, outlets, guard ordering, destinations and menus. |
| Breadcrumb and page header | Text link trail with current-page text. Title 28/36, optional description/actions in second line | Existing page headings. Use registered destinations and real project data, collapse intermediate text accessibly. |
| Card | Identity block, text/value region, optional action rail, 16px inset | ProjectCard and existing summary panels. No nested buttons inside links or cards that simulate roles poorly. |
| Table/data grid | Caption, column heads, rows, optional toolbar and pagination. Align numeric right, multiline row auto, focus links within cells | Existing module tables. Use native table semantics unless a verified grid needs keyboard cell navigation. Preserve sort and pagination handlers. |
| Search/filter/select | Label or magnifier plus label, input and existing clear affordance, chip or segmented state with explicit selected value | Existing filters and native selects. Keep value parsing, request cadence, keyboard semantics and disabled options. |
| Button/copy | Primary, secondary, quiet, danger and icon variants. Keep label while pending. Icons 16px | Button.tsx and key copy controls. Preserve outcome, confirm, no duplicate activation, secret clearing and screen-reader feedback. |
| Input/textarea | Label, description, control and error. Hints 12/16. Multiline grows vertically | Input.tsx and existing forms. Keep autocomplete, parsing, constraint messages and action payload. |
| Upload | Native file input with visible label, preview/thumbnail, replace/remove, pending and feedback | Website Settings ImageAsset and project upload components. Keep validation, request type, role and upload/draft lifecycle. |
| Tabs | Selected underline and text state. Overflow localized with visible current tab | Module layouts. Links remain links for routes. Genuine in-page tab panels use standard tab semantics. |
| Dialog/drawer | Title, message, content and actions, modal overlay, column stack on narrow screens | Modal.tsx and shell menus. Validate initial/return focus, Tab trapping, escape policy and in-flight close behavior. |
| Tooltip/menu | Concise tooltip on focus and hover; menu with named trigger and visible selected state | AvatarDropdown and current menus. Keep functionality available via text/accessibility names and support keys consistent with widget role. |
| Badge/status | Text plus optional shape/color, 12/16. Neutral, info, positive, warning, danger | Existing project and entity statuses. No invented status or color-only meaning. |
| Toast/notice | Short status near trigger or stable notice region, inline errors remain persistent | Existing role alerts and status copy. Reuse progress and error state. No global notification layer required. |
| Empty/loading/error | Heading or brief text, contextual next action when available, neutral skeleton matched to shape | Existing Skeleton.tsx and service states. Preserve empty versus unavailable, status announcements, retry and old data policy. |
| Pagination | Count/range and labelled previous/next, allow wrap, pending state follows caller | Existing lists. Keep offsets/cursors/range conversion and navigation placement. |
| Charts/code blocks | Clear title/unit/legend, labels and data alternative. Code uses existing mono, local scroll, existing copy action | Go-derived analytics and code examples. Preserve date ranges, numeric precision, masking and sample behavior. |

Compatibility strategy: update shared primitive styling first and let existing prop shapes stand. Extract reusable presentation when two verified callers need it and module-specific behavior stays at its original boundary.
