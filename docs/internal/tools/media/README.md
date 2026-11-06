# Media documentation & parity tools

Run from the repository root. They read the backend route inventory
`docs/internal/media-routes.txt`, which the Go suite writes and enforces
(`MEDIA_ROUTES_UPDATE=1 go test ./internal/modules/media/tests -run TestRouteInventory`).

| Script | Purpose |
|---|---|
| `gen_media_doc.py . spec.json` | regenerates `docs/media.md` (from `media_doc_head.md`, the endpoint spec in the script, and `media_doc_tail.md`); fails if any registered route is undocumented or any documented route is not registered; writes the spec to `spec.json` |
| `dart_route_parity.py . dart_owners.json` | static Flutter SDK ↔ backend route parity (every Dart call resolves to a registered route; every SDK route has a Dart method) |
| `frontend_route_parity.py .` | every dashboard call in `frontend/src/services/media.service.ts` resolves to a registered Admin route |
| `dart_balance.py <files>` | bracket/string balance check for Dart sources (used when no Dart toolchain is available) |
| `gen_matrices.py . spec.json` | regenerates `docs/internal/media-api-matrix.md` and `media-event-matrix.md`; needs `spec.json`, `dart_owners.json` and `js_cases.json` next to the script |

`js_cases.json` is produced from the compiled JS SDK tests:

```sh
(cd supersosdk && npm run pretest && node -e "const {CASES}=require('./.test-build/tests/media-contract.test.js');require('fs').writeFileSync('../docs/internal/tools/media/js_cases.json',JSON.stringify(CASES.map(c=>({id:c.id,method:c.method,path:c.path}))))")
```
