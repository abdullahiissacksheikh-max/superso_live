# D40501 independent source review

2026-12-14 · feature/superso-functions · pending → in-progress → passed for the route-transition fix only. Reviewer owns this report. No blocking source finding.

Compared frontend/src/pages/projects/ProjectLayout.tsx (SHA-256 262e30e0b7b1ba9aa1a38a499e9b5702a4c5c72237bcd8b637a3073939a01ece) with .run/functions/d40501-author-92if51jx/ProjectLayout.before.tsx (b40061ca849bb8fb778efc6c307c2ae64ca0c157ed4e858204273d3113aac5a1).

* Lines 20–35 key the stateful layout by the route project ID. A committed A → B → A transition creates three separate state lifetimes. Each starts loading with null project and error, so a prior project's outlet cannot appear during the first render of a new visit. Same-project child navigation preserves the layout.
* Lines 56–71 guard success, rejection and loading completion with a flag local to each effect. Cleanup also retires a superseded effect on the same mount. The previous request may finish but cannot update the new visit. Missing IDs skip the service and exit loading. Lines 164–165 retain the error or missing-project screen and dashboard return action.
* The remaining layout is unchanged. The ID still determines the navigation base, the Functions flag still gates its item, and the outlet still receives project and setProject (line 432). A retained old setter belongs to the retired mount. Local mobile menu state resets on project changes. Path-based menu closing remains in place.

Assumes projectService.getById resolves the requested project. This change does not verify response identity or cancel transport requests. Source comparison only. No fixture review, test execution, browser behavior, accessibility or stage verification claimed.
