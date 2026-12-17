"""Verify a protected copy with a separately enrolled staging reviewer key. No extraction."""
import hashlib,json,os,re,stat,subprocess,sys,tarfile
from pathlib import Path

def require(ok):
    if not ok:raise ValueError('staging approval or content mismatch')

def digest(p):
    with p.open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()

def message(rev,archive,inventory):
    require(re.fullmatch('[a-f0-9]{40}',rev))
    require(digest(archive)!='9bc75741eb987b6e6539ce0d9418b32743d6c26f2a830ec137a2e7049fec046f')
    return f'superso-protected-staging-smoke-v1\n{rev}\n{digest(archive)}\n{digest(inventory)}\n'.encode()

def verify(rev,archive,inventory,key,signature):
    for p in (archive,inventory,key,signature):
        st=p.lstat()
        require(stat.S_ISREG(st.st_mode) and st.st_nlink==1 and st.st_size>0 and not st.st_mode&0o022)
    require(archive.stat().st_size<=536870912 and inventory.stat().st_size<65536)
    statement=message(rev,archive,inventory)
    result=subprocess.run(['openssl','dgst','-sha256','-verify',key,'-signature',signature],
        input=statement,env={'PATH':'/usr/bin:/bin','OPENSSL_CONF':'/dev/null'},capture_output=True,timeout=8)
    require(result.returncode==0)
    expected={}
    for line in inventory.read_text('ascii').splitlines():
        match=re.fullmatch(r'([a-f0-9]{64})  [.]\/([A-Za-z0-9_/-]+[A-Za-z0-9_.-]*)',line)
        require(match)
        name=match[2]
        require(name not in expected and all(c and not c.startswith('.') for c in name.split('/')))
        expected[name]=match[1]
    commands=set('api migrate media-worker index-worker functions-authority functions-worker functions-guest-agent functions-guest-builder functions-guest-unpack functions-gateway functions-launcher'.split())
    units={'units/superso-stg-'+s+'.service' for s in 'api media index plan migrate edge probe'.split()}
    required=commands|units|{'units/superso-stg-probe.timer','REVISION','stage.conf','health.py','dashboard/index.html','dashboard/favicon.svg','dashboard/icons.svg'}
    require(required<=set(expected) and len(expected)==28)
    for name in set(expected)-required:
        require(re.fullmatch(r'dashboard/assets/[A-Za-z0-9_-]+\.(css|js)',name))
    total=0
    seen=set()
    with tarfile.open(archive,'r|gz') as tar:
        for entry in tar:
            require(entry.name not in seen and entry.uid==entry.gid==0 and entry.mtime==0)
            seen.add(entry.name)
            if entry.isdir():
                require(entry.name in {'.','./dashboard','./dashboard/assets','./units'} and entry.mode==0o755)
                continue
            name=entry.name.removeprefix('./')
            total+=entry.size
            require(entry.name=='./'+name and entry.isreg() and entry.size>0 and not entry.issparse() and total<=536870912 and name in expected)
            require(entry.mode==(0o755 if name in commands else 0o644))
            with tar.extractfile(entry) as f:
                require(hashlib.file_digest(f,'sha256').hexdigest()==expected.pop(name))
    require(not expected and message(rev,archive,inventory)==statement)
    require(hashlib.sha256((rev+'\n').encode()).hexdigest()==dict((l[66:].removeprefix('./'),l[:64]) for l in inventory.read_text().splitlines())['REVISION'])
    return {'stage':'staging','revision':rev,'files':28,'verified':True}

if __name__=='__main__':
    if len(sys.argv)!=6:raise SystemExit('usage: verify.py revision archive inventory reviewer-public-key signature')
    print(json.dumps(verify(sys.argv[1],*map(Path,sys.argv[2:]))))
