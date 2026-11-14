# Information architecture

Keep dashboard, project, admin and public login as distinct contexts. Project shell order follows current user expectations and routing. Group navigation visually into project, services and management if the baseline label order and all links remain discoverable. Secondary module tabs belong under the module header. A breadcrumb may link to the dashboard and existing project overview, then display the current section. Avoid making a dynamic entity crumb link to an unregistered route.

| Context | Desktop | Compact |
|---|---|---|
| My Projects | Main header, toolbar, card area | Same reading order, compact controls wrap above cards |
| Project | Persistent sidebar, contextual header, module tab row | Menu trigger with current route label, drawer restores focus on close, module tabs scroll locally |
| Admin | Separate shell, owner controls, visible exit to developer dashboard | Reach all same destinations through one menu, preserve deep links |
| Login and setup | Existing branded layout and separate owner setup | Preserve layout variants and role landing, keep form reachable at keyboard zoom |

Use real anchors for navigation, `aria-current="page"` on current links, and buttons for state changes. Route aliases, index redirects, history/back, project params and guard ordering are protected by [19](19-FUNCTIONALITY-PRESERVATION-CONTRACT.md). No new universal search, switcher behavior, URL migrations, or alternate route destinations.
