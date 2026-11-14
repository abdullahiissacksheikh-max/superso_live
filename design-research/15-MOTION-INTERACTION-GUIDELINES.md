# Motion and interaction

Use motion for control feedback and spatial orientation. Prefer opacity and transform transitions when they improve clarity. Suggested durations are 100ms for control state, 160ms for overlays and 220ms maximum for intentional layout transitions. Keep scroll position and focus stable during filtering and updates.

| State | Presentation | Preservation check |
|---|---|---|
| Hover/focus/press | Subtle fill and border changes, visible focus ring, no content shift | Keyboard and pointer activate the same action |
| Pending | Freeze submit availability, show existing progress or text, keep button width | Existing in-flight logic remains authoritative |
| Success/error | Inline feedback near action or stable status region, persistent errors where actionable | No synthetic success, no rerouting expired sessions |
| Navigation/overlay | Avoid page-wide entrance animation; local overlay motion only | Back, dismissal and focus return work with motion disabled |
| Reduced motion | Remove decorative transforms, eliminate skeleton shimmer, preserve status visibility | Simulate reduced motion and test live preview and route changes |

For Website Settings preserve configured public-login motion and existing reduced-motion handling. For realtime and Media avoid moving or flashing controls during updates, and retain pending/error semantics.
