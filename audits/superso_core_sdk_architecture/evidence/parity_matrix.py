import json,re,collections
import os; S=os.environ.get('AUDIT_DIR','audits/superso_core_sdk_architecture/evidence')
def norm(p):
    p=p.split('?')[0]
    p=re.sub(r'\$\{[^}]*\}|\{[^}]*\}|\$[A-Za-z_]\w*|:[A-Za-z_]\w*|<[^>]*>','{p}',p)
    p=re.sub(r'/+','/',p).rstrip('/') or '/'
    return p
be=[]
for line in open(S+'/routes.tsv'):
    f,m,p,mw=(line.rstrip('\n').split('\t')+[''])[:4]
    if p.startswith('/v1'):
        auth=[]
        for k in ('readKey','writeKey','deleteKey'):
            if k in mw: auth.append(k.replace('Key',''))
        if 'privilegedUsers' in mw: auth.append('users:admin')
        if 'userJWT' in mw and 'optUserJWT' not in mw: auth.append('user JWT')
        if 'optUserJWT' in mw or 'optJWT' in mw: auth.append('optional JWT')
        be.append(dict(src=f,method=m,path=p,n=norm(p[3:]),auth='+'.join(auth) or mw[:40]))
def load(fn):
    d=json.load(open(fn)); out=collections.defaultdict(list); raw=[]
    for e in d['endpoints']:
        path=e['path']; dup=path.startswith('/v1/')
        n=norm(path[3:] if dup else path)
        out[(('GET' if e['method'].upper()=='WS' else e['method'].upper()),n)].append(dict(ids=e['methodIds'],dup=dup,path=path,cls=e.get('classification','')))
        raw.append((('GET' if e['method'].upper()=='WS' else e['method'].upper()),n,path,e.get('classification','')))
    return out,raw
js,jsraw=load('skills/superso-sdk/inventories/coverage-manifest.json')
fl,flraw=load('skills/superso-flutter-sdk/inventories/coverage-manifest.json')
rows=[]; seen=set()
for r in be:
    k=(r['method'],r['n']); seen.add(k)
    j=js.get(k,[]); f=fl.get(k,[])
    jm=sorted({i for x in j for i in x['ids']}); fm=sorted({i for x in f for i in x['ids']})
    dup=any(x['dup'] for x in j)
    if j and f: st='parity'+(' — JS URL defect (/v1/v1)' if dup else '')
    elif j: st='JS only'+(' — JS URL defect' if dup else '')
    elif f: st='Flutter only'
    else: st='no SDK method (backend only)'
    rows.append(dict(r,js=jm,fl=fm,status=st,jsdup=dup))
extra_js=sorted({(m,n,p,c) for (m,n,p,c) in jsraw if (m,n) not in seen})
extra_fl=sorted({(m,n,p,c) for (m,n,p,c) in flraw if (m,n) not in seen})
json.dump(dict(rows=rows,extra_js=extra_js,extra_fl=extra_fl),open(S+'/parity.json','w'),indent=1)
c=collections.Counter(r['status'] for r in rows); print(len(rows),c)
print('JS endpoints not matching a backend /v1 route:',len(extra_js)); [print(' ',x) for x in extra_js[:40]]
print('Flutter endpoints not matching:',len(extra_fl)); [print(' ',x) for x in extra_fl[:40]]
