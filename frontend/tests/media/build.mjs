import {build} from 'vite';
import react from '@vitejs/plugin-react';
await build({configFile:false,envFile:false,publicDir:false,plugins:[react()],
  define:{'process.env.NODE_ENV':JSON.stringify('development'),'import.meta.env.VITE_API_URL':JSON.stringify('/api/v1')},
  build:{outDir:process.argv[2],lib:{entry:'tests/media/runtime.tsx',formats:['iife'],name:'MediaQA',fileName:()=> 'qa.js'}}});
