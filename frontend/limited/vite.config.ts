import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

const root = fileURLToPath(new URL('.', import.meta.url));
const src = fileURLToPath(new URL('../src/', import.meta.url));
const transport = root + 'api.ts';

export default defineConfig(({ command }) => {
  if (command !== 'build') throw new Error('The owner entry is build-only.');
  return {
    root,
    publicDir: false,
    envDir: false,
    build: { outDir: '../dist-limited', emptyOutDir: true, sourcemap: false },
    plugins: [
      {
        name: 'owner-only',
        enforce: 'pre',
        resolveId(id, importer) {
          if ((importer === src + 'pages/auth/OwnerSetup.tsx' && id === '../../services/api') ||
              (importer === src + 'services/auth.service.ts' && id === './api')) return transport;
        },
        generateBundle() {
          const shared = new Set([
            'components/ui/Button.tsx', 'components/ui/Input.tsx', 'services/auth.service.ts',
            'pages/auth/OwnerSetup.tsx', 'theme/index.css',
          ]);
          const modules = new Set(this.getModuleIds());
          if (!modules.has(transport)) this.error('Missing owner transport');
          for (const id of modules) {
            if (id.startsWith(src) && !shared.has(id.slice(src.length))) this.error('Unexpected dashboard dependency');
          }
        },
      },
      react(),
    ],
  };
});
