# Verification procedure (INIT-ENG-GOV-001)

Run from the repository root. All checks are read-only. Scope: files absent from `baseline.status` (the mission's additions) for links, secrets and indexing; `config/*/.env.example` for placeholders; ENG-001 to ENG-012 for status consistency.

## Preservation
```bash
shasum -a 256 -c work/initiatives/INIT-ENG-GOV-001/baseline.sha256 | grep -v ': OK$'
```
```bash
shasum -a 256 -c work/initiatives/INIT-ENG-GOV-001/baseline-env.sha256
```

## Examples not ignored by Git (no output expected)
```bash
git check-ignore config/development/.env.example config/staging/.env.example config/production/.env.example
```

## Compile
```bash
(cd backend && GOFLAGS=-mod=readonly GOPROXY=off go build ./...)
```

## Links, secret patterns, placeholders, indexing, IDs and statuses
Save the block below outside the repository and run it with `python3 -I`.
```python
import re,os,subprocess,glob
new=[l[3:] for l in subprocess.check_output(['git','status','--porcelain','-uall'],text=True).splitlines()]
base={l[3:] for l in open('work/initiatives/INIT-ENG-GOV-001/baseline.status').read().splitlines()}
new=[p for p in new if p not in base]
print('NEW FILES',len(new))
links=0;bad=[]
for f in new:
    if not f.endswith('.md'): continue
    for t in re.findall(r'\]\(([^)\s]+)\)',open(f).read()):
        if re.match(r'(https?:|mailto:|#)',t): continue
        links+=1
        if not os.path.exists(os.path.normpath(os.path.join(os.path.dirname(f),t.split('#')[0]))): bad.append((f,t))
print('LINKS',links,'BROKEN',bad)
# secrets
pat=re.compile(r'(postgres(ql)?://[^<\s]*:[^<\s@]+@|sk_(live|test)_[A-Za-z0-9]{8}|AKIA[0-9A-Z]{16}|-----BEGIN|eyJ[A-Za-z0-9_-]{20}|npg_[A-Za-z0-9]{6}|whsec_[A-Za-z0-9]{8}|[a-z0-9-]+\.neon\.tech)')
print('SECRET HITS',[(f,i) for f in new for i,l in enumerate(open(f),1) if pat.search(l)])
for f in glob.glob('config/*/.env.example'):
    for l in open(f):
        l=l.strip()
        if l and not l.startswith('#'):
            k,v=l.split('=',1)
            if k not in('APP_ENV','PORT','TRUSTED_PROXIES','TRUSTED_PROXY_HEADER') and not re.fullmatch(r'<[A-Z0-9_]+>',v): print('NOT PLACEHOLDER',f,k)
# index coverage
idx=open('PROJECT_INDEX.md').read()+open('docs/services/README.md').read()+open('docs/decisions/README.md').read()+open('work/TASK_REGISTRY.md').read()
miss=[f for f in new if f.endswith(('.md','.example')) and os.path.basename(f) not in idx]
print('NOT INDEXED',miss)
# status consistency
reg=dict(re.findall(r'^\| (ENG-\d+) \|[^|]*\| ([\w-]+) \|',open('work/TASK_REGISTRY.md').read(),re.M))
for k,v in reg.items():
    r=re.search(r'^- Status: (\S+)',open(f'work/tasks/{k}.md').read(),re.M).group(1)
    if r!=v: print('MISMATCH',k,v,r)
from collections import Counter
print('COUNTS',len(reg),Counter(reg.values()))
```
