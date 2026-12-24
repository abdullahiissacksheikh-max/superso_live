# Package and runtime compatibility

- Package identity: `supersosdk@0.8.0`, MIT; `main` and `module` both `dist/index.js`, types `dist/index.d.ts`. New in 0.8.0: an `exports` map with `.`, `./management` and wildcard `dist/...` deep paths (existing deep imports keep resolving). No `browser`, `engines`, runtime dependencies or peer dependencies in the manifest.
- The nested `dist/package.json` declares `"type":"module"`. Use ESM imports. Node 24.7.0 also loaded this ESM through its synchronous `require(esm)` support; there is no separate CJS build. Do not infer compatibility with older require loaders.
- HTTP needs global `fetch`, `AbortController`, and URL APIs (`AbortSignal.any` is used when present to combine a caller signal with the timeout); multipart adds `FormData` and `Blob`, with `File` support where available. TypeScript examples include DOM declarations even for non-browser consumers. Realtime, media and storage require a WHATWG-compatible global WebSocket; the package bundles no WebSocket dependency.
- WebRTC and device capture flows require compatible browser media primitives and permissions; Node HTTP or socket support does not imply media capture support. Use a secure browser context for capture. The audit uses mocks; it is not a browser or Node-version compatibility matrix.
- `README.md`, `CHANGELOG.md`, and `LICENSE` ship with 175 JS files, 175 declarations, and 350 maps. No standalone sources, test suite or example directory is included; bundled documentation and comments contain snippets. Declarations and actual shipped runtime behavior take precedence over prose snippets.

See [package evidence](../build-reports/PACKAGE_INVENTORY.md) and [troubleshooting](troubleshooting.md).
