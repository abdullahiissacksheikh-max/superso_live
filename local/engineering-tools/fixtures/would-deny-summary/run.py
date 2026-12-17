"""Run both candidate clients and the owner route on one disposable PostgreSQL fixture."""
import hashlib
import json
import os
from pathlib import Path
import sys
import tarfile

from fixture import ROOT, compare

RUN = ROOT / '.run/prog22-summary-typed'
SOURCE = ROOT / 'local/engineering-tools/qualify-stages.py'
BINARY = ROOT / '.run/programmable-platform/continuation-006/build-final-AXb3FQCM/api'
def sha(data):
    return hashlib.sha256(data).hexdigest()

def require(condition):
    if not condition:
        raise RuntimeError('Qualification input differs from its reviewed identity')

def run():
    require(ROOT == Path.cwd() and __debug__)
    source = SOURCE.read_bytes()
    require(sha(source) == 'fc499ceb6908aee196987855f4adbcd4e3cb66b53652b058d55dd768412416cd')
    require(sha(BINARY.read_bytes()) == '64e133616d90ad036d92ea97998e6795d4fa897f7cc2f8b02903b9525e8e2cbc')
    archive = RUN / 'artifacts/supersosdk-0.7.0.tgz'
    require(sha(archive.read_bytes()) == '7b0d8828461400ea7013c19872c4f4ea1e36644be76b8264425f157d69fb7ed1')
    with tarfile.open(archive) as package:
        expected = {m.name.removeprefix('package/'): sha(package.extractfile(m).read()) for m in package if m.isfile()}
    js = RUN / 'consumer/node_modules/supersosdk'
    require(expected == {str(p.relative_to(js)):sha(p.read_bytes()) for p in js.rglob('*') if p.is_file()})
    dart = RUN / 'dart'
    packages = json.loads((RUN / 'consumer/package_config.json').read_text())['packages']
    require([p['rootUri'] for p in packages if p['name']=='superso_flutter_sdk'] == [dart.as_uri()+'/'])
    hashes = {str(p.relative_to(dart)):sha(p.read_bytes()) for p in (dart/'lib').rglob('*') if p.is_file()}
    require(sha(json.dumps(hashes,sort_keys=True,separators=(',',':')).encode()) == 'd6fc47d226b993e7988c94e090951255bcc172b99534dd2b38278439f59fb8a1')
    require(sha((dart/'pubspec.yaml').read_bytes())=='48c7f996a04c4915d6b4e056a4db229bc933f69e8a5a8fd69838958e5fb0e391')
    # Reuse the pinned qualifier's complete guarded startup and finally-cleanup.
    # Run one development profile and the targeted comparison before cleanup.
    text = source.decode().replace("cmd(['go','build','-o',str(binary),'./cmd/api'], cwd=ROOT/'backend')",
                                 "shutil.copy2(pinned_binary, binary)")
    text = text.replace("for stage in ('development','staging'):","for stage in ('development',):")
    begin = text.index('            if sdk_applications:',text.index('restore_fixtures.append('))
    end = text.index('    except Exception as error:',begin)
    text = text[:begin] + """            compare(work,stage,base,token,request,check,clean,cmd,dbport,sdk_child_environment)
        print(json.dumps({'checks':results,'binary_sha256':digest}))
""" + text[end:]
    env = {'__file__':str(SOURCE),'__name__':'disposable_summary','compare':compare,'pinned_binary':BINARY}
    exec(compile(text,str(SOURCE),'exec'),env)
    env['qualify']()

if __name__ == '__main__':
    os.umask(0o077)
    run()
