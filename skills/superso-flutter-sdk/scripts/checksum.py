"""Update skill payload checksum; VERSION.json and generated caches are excluded."""
from pathlib import Path
import hashlib,json
root=Path(__file__).resolve().parents[1]
ignore={'.git','.dart_tool','build','__pycache__','.DS_Store','.flutter-plugins-dependencies'}
records=[]
for p in sorted(root.rglob('*')):
 rel=p.relative_to(root)
 if not p.is_file() or p.name=='VERSION.json' or ignore.intersection(rel.parts):continue
 records.append(f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {rel.as_posix()}\n')
digest=hashlib.sha256(''.join(records).encode()).hexdigest()
p=root/'VERSION.json';v=json.loads(p.read_text());v['checksum']={'algorithm':'sha256','value':digest,'scope':'SHA-256 of sorted lines <file-sha256> two spaces <relative-path> newline; excludes VERSION.json and generated caches'};p.write_text(json.dumps(v,indent=2)+'\n');print(digest,len(records),'payload files')
