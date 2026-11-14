# Product understanding

Superso Live is a project-scoped developer platform. A developer selects a project and uses the workspace to manage infrastructure for an application. An owner uses the separate Admin shell to manage platform access and public login design. Application end users belong to a project and differ from developers who sign into the platform.

| Evidence | Product boundary |
|---|---|
| `backend/cmd/api/main.go` registers dashboard `/api/v1` and SDK `/v1` | Dashboard presentation consumes administration contracts. Preserve the public SDK separately. |
| `frontend/src/routes/AppRoutes.tsx` has developer and Super Admin route branches | Maintain role landing and route guards. Registration is a redirect. Owner setup has its own entry. |
| `docs/internal/SDK_ROUTE_COMPATIBILITY.md` records pre-existing wire gaps | Avoid promises that every provider or SDK action is available merely because a UI exists. |
| `frontend/src/pages/projects/ProjectOverview.tsx` reads outlet project fields | Operational health, billing totals, and an activity stream would need separate evidence and scope. |
| `backend/internal/modules/storage/provider` contains provider stubs | Keep existing configuration status and disabled behavior. |
| `docs/internal/WEBSITE_LOGIN_SETTINGS_REPORT.md` documents draft and public revision semantics | Preserve differing editor, draft, published, and previous states. |

Design first for project owners, operational developers, and platform administrators. Shared data vocabulary should distinguish configured state from runtime state, archived projects from empty results, provider errors from empty reports, and connection presence from health.
