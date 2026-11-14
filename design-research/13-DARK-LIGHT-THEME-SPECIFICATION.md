# Dark and light themes

Keep current `data-theme` and `superso-theme` storage. Apply foundation tokens to the console. Website Settings previews must use the website appearance state independently of the operator console. Proposed colors below are implementation starting values. Verify each rendered pairing, including semi-transparent overlays and disabled/read-only controls.

| Semantic role | Light | Dark | Usage |
|---|---|---|---|
| Canvas | #F4F6FA | #10131B | Page background |
| Surface | #FFFFFF | #181D28 | Forms, data panels |
| Raised | #EDF0F7 | #222939 | Active panels, menus |
| Divider | #D4DAE6 | #384255 | Nonessential separators |
| Control border | #737F95 | #74829B | Identifiable input and action edges |
| Primary text | #182135 | #EAF0FA | Titles and key values |
| Secondary text | #46536C | #B5C1D7 | Body and meta |
| Muted text | #536079 | #A1AFC8 | Secondary labels |
| Accent text/focus | #4546AF | #B5B5FF | Link and focus |
| Primary action | #4546AF | #B5B5FF | White text in light, #171738 in dark |
| Success text / fill | #136145 / #E3F6EC | #9CE7C3 / #16382D | Real positive state |
| Warning text / fill | #754409 / #FFF2D5 | #FFD38A / #3D2D17 | Warning and pending caution |
| Error text / fill | #9B293C / #FDE9ED | #FFA7B4 / #48232C | Denial, validation, dangerous state |
| Chart series | #4849B3, #00736E, #9B4D15 | #B3ADFF, #63D5C8, #FFAF73 | Pair color with labels, pattern or point style |

Map old `--bg-primary`, `--text-primary`, `--border-default` and status variables incrementally. Test contrast over actual painted surfaces, surface hierarchy in both themes, OS preference at first load, theme persistence, overlays and reduced-motion styling. Avoid bright black/white inversion and arbitrary per-module palettes.
