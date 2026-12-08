import re,glob
main=open('cmd/api/main.go').read()
pref={m.group(1):('/api/v1' if m.group(2)=='api' else '') for m in re.finditer(r'\.(Register\w+)\((api|app)\b',main)}
files=[f for f in sorted(set(glob.glob('internal/modules/**/*.go',recursive=True))) if not f.endswith('_test.go') and ('route' in f)]
for f in files:
    lines=open(f).read().splitlines(); groups={}
    for i,line in enumerate(lines,1):
        if re.match(r'func Register\w+\(\s*$',line): line=line+lines[i].strip()
        fm=re.match(r'func (Register\w+)\((\w+) ',line)
        if fm:
            groups={fm.group(2):pref.get(fm.group(1),'?UNMOUNTED')}
            # media has two RegisterAdminRoutes ambig: handled by filename
            if fm.group(1)=='RegisterAdminRoutes' and 'admin/routes' in f: groups={fm.group(2):'/api/v1'}
            continue
        fm=re.match(r'func (\w+)\((\w+) (fiber\.Router|\*fiber\.App)',line)
        if fm and fm.group(2) not in groups: groups[fm.group(2)]='?helper:'+fm.group(1)
        g=re.search(r'(\w+)\s*:?=\s*(\w+)\.Group\("([^"]*)"',line)
        if g: groups[g.group(1)]=groups.get(g.group(2),'?'+g.group(2))+g.group(3); continue
        r=re.search(r'\b(\w+)\.(Get|Post|Put|Patch|Delete|All)\("([^"]*)"\s*(,.*)?',line)
        if r: print('%s:%d\t%s\t%s\t%s'%(f,i,r.group(2).upper(),groups.get(r.group(1),'?'+r.group(1)+':')+r.group(3),(r.group(4) or '').strip(', )')[:160]))
