import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { F12Tab } from '../../src/pages/projects/media/MediaSessionDetail';
import type { LiveSession } from '../../src/types/media.types';

const [projectId, id] = location.hash.slice(1).split('/');
createRoot(document.getElementById('root')!).render(<StrictMode>
  <F12Tab projectId={projectId} session={{id, status:'live'} as LiveSession} refreshKey={0} />
</StrictMode>);

const sleep = (n:number) => new Promise(resolve => setTimeout(resolve,n));
let step = 0;
async function button(label:string) {
  step++;
  for (let tries=0; tries<360; tries++) {
    const b=Array.from(document.querySelectorAll('button')).find(x=>x.textContent===label && !x.disabled);
    if (b) return b;
    await sleep(60);
  }
  throw Error();
}
async function test() {
  await button('Start recording');
  const text=document.body.textContent ?? '';
  if (!['qa-source','summary','••••0123','internal'].every(x=>text.includes(x)) || text.includes('2025550123')) throw Error();
  (await button('Refresh status')).click();
  await sleep(200);
  (await button('Start recording')).click();
  const pause=await button('Pause recording');
  await sleep(850);
  pause.click();
  (await button('Resume recording')).click();
  await button('Pause recording');
  await sleep(850);
  (await button('Stop recording')).click();
  await button('Start recording');
  step++;
  if (!document.body.textContent?.includes('record_composite') || !document.body.textContent.includes('Lost acknowledgement')) throw Error();
}
test().then(()=>fetch('/done/0',{method:'POST'})).catch(()=>fetch('/done/'+step,{method:'POST'}));
