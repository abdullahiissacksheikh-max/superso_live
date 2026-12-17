import {build} from '../../../../../../frontend/node_modules/vite/dist/node/index.js';
await build({configFile:false, envDir:false, publicDir:false,
 build:{outDir:process.argv[2],lib:{entry:'../backend/internal/modules/media/tests/browser/client.ts',formats:['iife'],name:'SDKInterop',fileName:()=> 'qa.js'}}});
