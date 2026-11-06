// Standalone Vite config for the acceptance participant. Run with the Vite
// binary already installed for the admin frontend (no extra dependencies):
//   node frontend/node_modules/vite/bin/vite.js --config acceptance/media/web-participant/vite.config.mjs
import { fileURLToPath } from 'node:url';
import { dirname, resolve } from 'node:path';

const here = dirname(fileURLToPath(import.meta.url));
const repo = resolve(here, '../../..');

export default {
  root: here,
  resolve: {
    // The SDK is consumed from this repository's source, so the test exercises
    // exactly the code that will be published as supersosdk 0.5.0.
    alias: { supersosdk: resolve(repo, 'supersosdk/index.ts') },
  },
  server: {
    // 5174 is in the backend's CORS allow-list (backend/cmd/api/main.go).
    port: 5174,
    strictPort: true,
    fs: { allow: [repo] },
  },
  build: { outDir: resolve(here, 'dist'), emptyOutDir: true },
};
