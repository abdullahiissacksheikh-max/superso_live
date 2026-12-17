import {SupersoManagement} from 'supersosdk/management';
import {readFileSync} from 'node:fs';
const p=JSON.parse(readFileSync(0,'utf8'));
const view=(await new SupersoManagement({baseUrl:p.base,projectId:p.project,credentialProvider:()=>({accessToken:p.grant,projectId:p.project})}).security.wouldDeny.summary()).data;
process.stdout.write(JSON.stringify(view.totals.map(({policy,count})=>({policy,count}))));
