"""Regenerates the route tables and the parity rows of AUDIT-01 from evidence/routes.tsv and parity.json.
Run from the repository root after parity_matrix.py: AUDIT_DIR=<evidence dir> python3 <evidence>/render_docs.py"""
import collections,json,os
E=os.environ.get('AUDIT_DIR','audits/superso_core_sdk_architecture/evidence')
rows=[l.rstrip('\n').split('\t') for l in open(E+'/routes.tsv')]
def cls(p,mw):
    if 'public' in mw: return mw
    if p.startswith('/v1'):
        a=[]
        for k,v in (('readKey','key:read'),('writeKey','key:write'),('deleteKey','key:delete'),('R(','key:read (R)'),('W(','key:write (W)'),('D(','key:delete (D)')):
            if k in mw: a.append(v)
        if 'privilegedUsers' in mw: a.append('+users:admin')
        if 'userJWT' in mw and 'optUserJWT' not in mw: a.append('+user JWT')
        if 'optUserJWT' in mw or 'optJWT' in mw: a.append('+optional user JWT')
        if ' U,' in mw or ' U)' in mw: a.append('+user JWT (U)')
        if ' H,' in mw or ' H)' in mw: a.append('+host (H)')
        if 'Policy(' in mw or 'policy' in mw: a.append('+provider policy')
        return ' '.join(a) or mw[:60]
    return 'owner/developer JWT (dashboard)'
by=collections.defaultdict(list)
for f,m,p,mw in rows:
    area='SDK `/v1`' if p.startswith('/v1') else 'Owner `/api/v1`' if p.startswith('/api/v1') else 'Public'
    mod=p.split('/')[2] if p.startswith('/v1') else (p.split('/')[3] if p.startswith('/api/v1') and len(p.split('/'))>3 else p)
    if p.startswith('/api/v1/projects'): mod='projects/'+(p.split('/')[5] if len(p.split('/'))>5 else '(root)')
    by[(area,mod)].append((m,p,cls(p,mw),f))
n=lambda pre:sum(1 for r in rows if r[2].startswith(pre))
out=['## Summary','',f'Total registrations: **{len(rows)}** (SDK `/v1`: {n("/v1")}; owner `/api/v1`: {n("/api/v1")}; public: {len(rows)-n("/v1")-n("/api/v1")}).','','| Area | Module | Routes |','|---|---|---:|']
for (a,m),v in sorted(by.items()): out.append(f'| {a} | {m} | {len(v)} |')
out+=['','## Full inventory','']
for (a,m),v in sorted(by.items()):
    out+=[f'### {a} — {m}','','| Verb | Path | Auth (from middleware chain) | Source |','|---|---|---|---|']
    out+=[f'| {mm} | `{p}` | {c} | `backend/{f}` |' for mm,p,c,f in v]+['']
open(E+'/_route_tables.md','w').write('\n'.join(out))
d=json.load(open(E+'/parity.json'))
for r in d['rows']:
    if r['method']=='GET' and r['path'].rstrip('/')=='/v1/realtime': r['fl']=['RealtimeSocket.connect (WS, lib/src/realtime/realtime_socket.dart:102; not in skill manifest)']; r['status']='parity'
    if r['method']=='GET' and r['path']=='/v1/media/signal': r['fl']=['MediaSignaling.connect (WS, lib/src/media/media_signaling.dart:716; not in skill manifest)']; r['status']='parity'
fixes={('GET','/v1/auth/google'):'browser navigation URL helper (deprecated)',('GET','/v1/auth/facebook'):'browser navigation URL helper (deprecated)',('GET','/v1/auth/google/callback'):'provider redirect target, not an SDK call',('GET','/v1/auth/facebook/callback'):'provider redirect target, not an SDK call'}
svc=lambda p:p.split('/')[2]
test={'auth':'JS 187 / Flutter 237 suites; AUDIT-01 URL harness (login, users)','payment':'AUDIT-01 URL harness, both published SDKs','stripe':'URL harness: JS 9/9, Flutter 3/9 (rest static)','users':'AUDIT-01 URL harness + Go authorization matrix'}
L=['| # | Service | Backend route | Auth contract | JS 0.5.2 method(s) | Flutter 0.5.2 method(s) | URL contract (base `…/v1`) | Test evidence | Status |','|---|---|---|---|---|---|---|---|---|']
cnt=collections.Counter()
for i,r in enumerate(sorted(d['rows'],key=lambda r:(svc(r['path']),r['path'],r['method'])),1):
    k=(r['method'],r['path'].rstrip('/')); st=r['status']
    if k in fixes: st='navigation/redirect only ('+fixes[k]+')'
    if r['path'].endswith('/click') and svc(r['path'])=='notifications': st='JS only — Flutter sends PATCH (AUD-009)'
    if st.startswith('no SDK'): st='parity gap — no SDK method in either SDK'
    if r['jsdup']: st='JS defect AUD-001 (Flutter correct)'
    cnt[st.split(' (')[0].split(' —')[0]]+=1
    url='JS `/v1/v1/…` (404); Flutter single `/v1`' if r['jsdup'] else ('n/a' if not (r['js'] or r['fl']) else 'single `/v1` (correct)')
    js=', '.join('`'+x+'`' for x in r['js'][:3])+(' …' if len(r['js'])>3 else '') or '—'
    fl=', '.join('`'+x+'`' for x in r['fl'][:3])+(' …' if len(r['fl'])>3 else '') or '—'
    L.append(f"| {i} | {svc(r['path'])} | `{r['method']} {r['path']}` | {cls(r['path'],next((x[3] for x in rows if x[1]==r['method'] and x[2]==r['path']),''))} | {js} | {fl} | {url} | {test.get(svc(r['path']),'static trace of published manifests; SDK suites')} | {st} |")
X=['| SDK | Method / path called | Backend reality | Status |','|---|---|---|---|']
for p in ('/notifications/queue/history','/notifications/queue/statistics','/notifications/queue/worker','/notifications/queue/:id'):
    X.append(f'| JS + Flutter | `GET /v1{p}` | not on the SDK router; only on the owner router `/api/v1/projects/:projectId{p}` (dashboard JWT). Production: 405 | phantom (AUD-008){" — also called by `notification.logs()` in both SDKs" if p.endswith("history") else ""} |')
X.append('| Flutter | `PATCH /v1/notifications/inbox/:id/click` | backend registers `POST` only; Production 405 | defect (AUD-009) |')
X.append('| Flutter | `GET <file.cdnUrl>` | dynamic CDN URL fetched with a bare `http.get`; no Superso credential | correct |')
open(E+'/_parity_rows.md','w').write('\n'.join(L)+'\n\n### SDK calls with no matching SDK route\n\n'+'\n'.join(X)+'\n')
json.dump(cnt,open(E+'/parity_counts.json','w'))
print(cnt,len(d['rows']))
