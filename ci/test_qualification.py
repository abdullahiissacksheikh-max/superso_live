"""Offline tests with disposable signatures, synthetic bundle and loopback health."""
import http.server
import json
import fcntl
import sqlite3
import time
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile
import threading
import unittest
from urllib.request import urlopen

import qualification as gate


class Qualification(unittest.TestCase):
    def setUp(self):
        cwd = Path.cwd()
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.addCleanup(os.chdir, cwd)
        os.chdir(tmp.name)

    def test_results(self):
        def evaluate(actions):
            rows = [json.dumps(dict(Package='p', Action=a, Test=t)) for a,t in actions]
            Path('results').write_text('\n'.join(rows))
            gate.tests('results')
        valid = [('run','x'),('pass','x'),('pass',None)]
        evaluate(valid)
        for bad in [[], valid[:-1], valid+[('skip','y')],valid+[('fail','x')],valid+[('run','y')]]:
            with self.assertRaises(SystemExit):
                evaluate(bad)

    def test_bundle_and_signatures(self):
        rev = 'a'*40
        root = Path('bundle')
        (root/'dashboard').mkdir(parents=True)
        (root/'dashboard/index.html').write_text('fixture')
        (root/'REVISION').write_text(rev+'\n')
        (root/'units').mkdir()
        observer = root/'units/superso-functions-authority@stg-physical.service.d/20-observer.conf'
        observer.parent.mkdir()
        observer.write_bytes(b'[Service]\nSupplementaryGroups=sfn-stg-observers\n')
        for name in ['api','media-worker','functions-authority@','functions-worker@','functions-launcher@','functions-artifact-gateway']:
            prefix = '/usr/libexec/superso/' if name.startswith('functions-') else '/opt/superso/current/'
            executable = prefix + name.rstrip('@').replace('artifact-', '')
            suffix = {'functions-authority@': 'authority/%i.profile ${PROFILE_SHA256}', 'functions-worker@': 'workers/%i', 'functions-artifact-gateway': 'gateway'}.get(name)
            if suffix:
                config = '/etc/superso-functions/staging/' + suffix
                lines = f'ExecStartPre={executable} check {config}\nExecStart={executable} run {config}'
                if name == 'functions-artifact-gateway':
                    lines += '\nTemporaryFileSystem=/run/superso-functions-approval-staging:ro\nTemporaryFileSystem=/var/lib/superso-functions-maintenance-staging:ro'
                if name == 'functions-authority@':
                    lines += '\nEnvironmentFile=/etc/superso-functions/staging/authority/%i.pin'
            elif name == 'media-worker':
                lines = (Path(__file__).resolve().parents[1] /
                         'deploy/production/superso-media-worker.service').read_text()
                (root/'units'/f'superso-{name}.service').write_text(lines)
                continue
            else:
                lines = 'ExecStart=' + executable + (' %i' if name == 'functions-launcher@' else '')
            (root/'units'/f'superso-{name}.service').write_text('[Service]\n' + lines)
        import runpy
        here = Path(__file__).resolve().parents[1]/'deploy/functions/systemd'
        render = runpy.run_path(str(here/'test_render.py'))
        for name in render['module']['MAINTENANCE']:
            text = (here/(name+'.in')).read_text()
            values = {'DEPLOYMENT_STAGE':'staging'}
            text = render['module']['TOKEN'].sub(lambda m:values.get(m[1],'fixture'),text)
            (root/'units'/name).write_text(text)
        for name in ['api','migrate', 'index-worker','media-worker','functions-guest-agent' ,'functions-guest-builder','functions-guest-unpack','functions-gateway','functions-launcher','functions-authority','functions-worker']:
            if name == 'functions-worker':
                with self.assertRaises(FileNotFoundError):
                    gate.pack(root, rev)
            p=root/name
            p.write_bytes(b'\x7fELF\x02\x01'+bytes(12)+b'\x3e\x00')
            p.chmod(0o700)
        for role in ['migrate', 'index-worker', 'functions-launcher', 'functions-gateway', 'functions-guest-unpack', 'functions-authority']:
            binary = root/role
            binary.rename(role)
            with self.assertRaises(FileNotFoundError):
                gate.layout(root, rev)
            Path(role).rename(binary)
        for name, before, after in [('service','tick staging','tick development'),('timer','00/10','00/30'),('service','AF_UNIX','AF_INET')]:
            unit=root/'units'/('superso-functions-maintenance.'+name)
            original=unit.read_text()
            unit.write_text(original.replace(before,after))
            with self.assertRaises(SystemExit):
                gate.layout(root,rev)
            unit.write_text(original)
        original_reader = observer.read_bytes()
        observer.write_bytes(original_reader+b'User=root\n')
        with self.assertRaises(SystemExit):
            gate.layout(root, rev)
        observer.write_bytes(original_reader)
        policy = root/'units/superso-functions-authority@stg-policy.service.d'
        observer.parent.rename(policy)
        with self.assertRaises(SystemExit):
            gate.layout(root, rev)
        policy.rename(observer.parent)
        authority = root/'units/superso-functions-authority@.service'
        initial = authority.read_bytes()
        authority.write_bytes(initial+b'\nSupplementaryGroups=sfn-stg-observers\n')
        with self.assertRaises(SystemExit):
            gate.layout(root, rev)
        authority.write_bytes(initial)
        fixture = root/'functions-fixture'
        fixture.touch()
        with self.assertRaises(SystemExit):
            gate.layout(root, rev)
        fixture.unlink()
        unit = root/'units/superso-media-worker.service'
        original = unit.read_text()
        for bad in [original.replace('ExecStartPre=', '#'), original.replace(' --check', ''),
                    original + '\nExecStartPre=/other', original.replace(' --check', ' --other')]:
            unit.write_text(bad)
            with self.assertRaises(SystemExit):
                gate.layout(root, rev)
        unit.write_text(original)
        unit = root/'units/superso-functions-launcher@.service'
        original = unit.read_text()
        unit.unlink()
        with self.assertRaises(SystemExit):
            gate.layout(root, rev)
        for bad in [original.removesuffix(' %i'), original+' @DEPLOYMENT_STAGE@', original+'-wrong', original+'\nExecStart=/other']:
            unit.write_text(bad)
            with self.assertRaises(SystemExit):
                gate.layout(root, rev)
        unit.write_text(original)
        for name in ['worker@', 'artifact-gateway', 'authority@']:
            unit = root/f'units/superso-functions-{name}.service'
            original = unit.read_text()
            for bad in [original.replace('staging', 'development'), original.replace(' run ', ' '),
                        original.replace('ExecStartPre=', '#'), original.replace(' check ', ' run ')]:
                unit.write_text(bad)
                with self.assertRaises(SystemExit):
                    gate.layout(root, rev)
            unit.write_text(original)
        gate.pack(root, rev)
        with tarfile.open('release.tar.gz') as bundle:
            self.assertIn('dashboard/index.html',bundle.getnames())
        def command(*args):
            subprocess.run(args,capture_output=True,check=True)
        command('openssl','genrsa','-out','test.pem','2048')
        command('openssl','rsa','-in','test.pem','-pubout','-out','public.pem')
        command('openssl','dgst','-sha256','-sign','test.pem','-out','sig','provenance.txt')
        gate.verify('release.tar.gz',rev,'public.pem','sig')
        Path('fixtures').write_bytes(gate.fixture_statement(rev,[('p','integration')]))
        command('openssl','dgst','-sha256','-sign','test.pem','-out','receipt','fixtures')
        rows = [dict(Package='p',Action=a,Test=t) for a,t in [('pass','unit'),('skip','integration'),('pass',None)]]
        Path('log').write_text('\n'.join(map(json.dumps, rows)))
        gate.tests('log',rev,'public.pem','receipt')
        with self.assertRaises(subprocess.CalledProcessError):
            gate.tests('log','c'*40,'public.pem','receipt')
        with self.assertRaises(subprocess.CalledProcessError):
            gate.verify('release.tar.gz','b'*40,'public.pem','sig')
        self.rehearsal_controls(root, rev, command)
        Path('release.tar.gz').write_bytes(b'corrupt')
        with self.assertRaises(subprocess.CalledProcessError):
            gate.verify('release.tar.gz',rev,'public.pem','sig')
        for changed in [[rows[0],dict(rows[1],Test='other'),rows[2]], [rows[0],rows[2]]]:
            Path('log').write_text('\n'.join(map(json.dumps, changed)))
            with self.assertRaises(subprocess.CalledProcessError):
                gate.tests('log',rev,'public.pem','receipt')

    def rehearsal_controls(self, candidate, rev, command):
        root, prior = Path('private'), 'd'*40
        root.mkdir(mode=0o700)
        candidate.rename(root/rev)
        (root/prior/'frontend').mkdir(parents=True)
        (root/prior/'frontend/index.html').write_text('old')
        (root/prior/'api').write_text('old')
        (root/prior/'api').chmod(0o700)
        (root/prior/'REVISION').write_text(prior+'\n')
        (root/'current').symlink_to(prior)
        archive, log = Path('release.tar.gz'), Path('log')
        Path('archive.sig').write_bytes(Path('sig').read_bytes())
        Path('fixtures.sig').write_bytes(Path('receipt').read_bytes())
        def sign(name, data):
            Path('statement').write_bytes(data)
            command('openssl','dgst','-sha256','-sign','test.pem','-out',name,'statement')
        for kind, checks in [('flutter','flutter-analyze flutter-tests sdk-parity'),
                             ('migrations','pg18-disposable restore apply-twice schema-ledger rollback functions-011-excluded')]:
            sign(rev+'.'+kind+'.sig', f'{kind}\n{rev}\n{checks}\n'.encode())
        deadline = int(time.time())+600
        def approve():
            sign('rehearsal.sig', gate.staged_statement(root,'staging',prior,rev,deadline,archive,log))
        db = sqlite3.connect(':memory:')
        self.addCleanup(db.close)
        db.execute('CREATE TABLE records(id INTEGER)')
        db.execute('INSERT INTO records VALUES (1)')
        db.commit()
        def backup(*scope):
            with (root/'copy').open('w') as stream:
                stream.write('\n'.join(db.iterdump()))
            (root/'copy').chmod(0o600)
            return root/'copy'
        def restore(stage, old, new, snapshot):
            probe = sqlite3.connect(':memory:')
            try:
                probe.executescript(snapshot.read_text())
                return probe.execute('SELECT id FROM records').fetchall() == [(1,)]
            finally:
                probe.close()
        def migrate(stage, old, new, binary):
            self.assertEqual((stage,old,new,binary), ('staging',prior,rev,root/rev/'migrate'))
            db.execute('CREATE TABLE IF NOT EXISTS added(id INTEGER)')
            return True
        def compatible(stage, old, new, phase):
            if phase == 'after':
                db.execute('SELECT id FROM added')
            return db.execute('SELECT id FROM records').fetchall() == [(1,)]
        def ready(v):
            return (root/'current/REVISION').read_text().strip()==v
        def attempt(stage='staging', **changes):
            hooks = dict(backup=backup,restore_probe=restore,migrate=migrate,
                         compatible=compatible,healthy=ready)
            return gate.rehearse(root,stage,prior,rev,deadline,archive,log,Path('public.pem'),
                                  Path.cwd(), **{**hooks,**changes})
        with self.assertRaises(FileNotFoundError):
            approve()
        (root/rev/"dashboard").rename(root/rev/"frontend")
        approve()
        with (root/'.rehearsal.lock').open('a') as lock:
            fcntl.flock(lock,fcntl.LOCK_EX)
            with self.assertRaises(BlockingIOError):
                attempt()
        deadline -= 601
        with self.assertRaises(SystemExit):
            attempt()
        deadline += 601
        for kind in ('flutter','migrations'):
            receipt = Path(rev+'.'+kind+'.sig')
            receipt.rename('missing')
            with self.assertRaises(subprocess.CalledProcessError):
                attempt()
            Path('missing').rename(receipt)
        for stage in ('production','development'):
            with self.assertRaises(SystemExit):
                attempt(stage)
        for hook in ('backup','restore_probe','compatible','healthy'):
            with self.assertRaises(SystemExit):
                attempt(**{hook:lambda *args:False})
        original = log.read_bytes()
        log.write_bytes(original+b'\n')
        with self.assertRaises(subprocess.CalledProcessError):
            attempt()
        log.write_bytes(original)
        binary = root/rev/'migrate'
        raw = binary.read_bytes()
        binary.write_bytes(raw+b'drift')
        with self.assertRaises(SystemExit):
            attempt()
        binary.write_bytes(raw)
        self.assertFalse(list(root.glob('.consumed-*')))
        for hook in (dict(migrate=lambda *args:False),
                     dict(compatible=lambda *args:args[-1]=='before'),
                     dict(healthy=lambda v:ready(v) and v==prior)):
            with self.assertRaises(SystemExit):
                attempt(**hook)
            self.assertTrue(ready(prior))
            with self.assertRaises(FileExistsError):
                attempt()
            deadline += 1
            approve()
        self.assertTrue(attempt())
        self.assertTrue(ready(rev))

    def test_staged_switch(self):
        old, new, bad = 'a'*40, 'b'*40, 'c'*40
        for version,status in [(old,old),(new,new),(bad,'degraded')]:
            Path(version).mkdir()
            Path(version,'health').write_text(status)
        Path('current').symlink_to(old)
        with http.server.HTTPServer(('127.0.0.1',0), http.server.SimpleHTTPRequestHandler) as server:
            thread = threading.Thread(target=server.serve_forever,daemon=True)
            thread.start()
            try:
                def healthy(version):
                    with urlopen(f'http://127.0.0.1:{server.server_port}/current/health',timeout=2) as r:
                        return r.status == 200 and r.read() == version.encode()
                self.assertTrue(gate.switch(Path.cwd(),new,healthy))
                self.assertFalse(gate.switch(Path.cwd(),bad,healthy))
                self.assertEqual(os.readlink('current'),new)
                with self.assertRaises(TimeoutError):
                    gate.switch(Path.cwd(),bad,lambda v: healthy(v) if v==new else (_ for _ in ()).throw(TimeoutError()))
                self.assertEqual(os.readlink('current'),new)
            finally:
                server.shutdown()
                thread.join()


if __name__ == '__main__':
    unittest.main()
