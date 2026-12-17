"""Offline candidate gates. Never connects to a deployment target."""
import fcntl
import hashlib
import time
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile


def require(ok, reason):
    if not ok:
        raise SystemExit(reason)


def fixture_statement(revision, skipped):
    require(re.fullmatch('[0-9a-f]{40}', revision), 'invalid revision')
    names = json.dumps(sorted(skipped), separators=(',', ':'))
    return f'superso-required-fixtures-passed-v1\n{revision}\n{names}\n'.encode()


def signed(message, public, signature):
    subprocess.run(['openssl', 'dgst', '-sha256', '-verify', public, '-signature', signature],
                   input=message, check=True, capture_output=True)


def tests(log, revision=None, public=None, signature=None):
    cases, packages = {}, {}
    for line in Path(log).read_text().splitlines():
        event = json.loads(line)
        action = event['Action']
        package = event.get('Package')
        name = event.get('Test')
        if action in ('build-fail', 'fail'):
            raise SystemExit(f'failed or skipped required check {package} {name}')
        if action in ('run', 'start', 'pass', 'skip'):
            key = (package, name)
            (cases if name else packages)[key] = action
    require(cases and packages and 'pass' in cases.values() and set(cases.values()) <= {'pass','skip'},
            'absent or unfinished tests')
    skipped = [key for key, result in cases.items() if result == 'skip']
    if skipped or any((revision, public, signature)):
        require(revision and public and signature, 'required fixture evidence missing')
        signed(fixture_statement(revision, skipped), public, signature)
    require(all(packages.get((p, None)) == 'pass' for p, _ in cases), 'unfinished package')
    require(set(packages.values()) <= {'pass', 'skip'}, 'truncated package stream')


def layout(root, revision, *, staged=False):
    ui = "frontend" if staged else "dashboard"
    require(re.fullmatch('[0-9a-f]{40}', revision), 'bad revision')
    require((root / 'REVISION').read_text() == revision + '\n', 'revision mismatch')
    require((root / ui / 'index.html').stat().st_size, 'empty dashboard')
    require(not any(p.is_symlink() or not (p.is_file() or p.is_dir()) for p in root.rglob('*')), 'special file')
    commands = {'api', 'migrate', 'index-worker', 'media-worker', 'functions-worker', 'functions-guest-agent',
                'functions-guest-builder', 'functions-guest-unpack', 'functions-launcher', 'functions-authority',
                'functions-gateway'}
    require({p.name for p in root.iterdir()} <= commands | {'units', 'REVISION', ui},
            'unexpected bundle entry')
    for cmd in commands:
        binary = root / cmd
        with binary.open('rb') as f:
            header = f.read(20)
        require(header[:6] == b'\x7fELF\x02\x01' and header[18:] == b'\x3e\x00'
                and binary.stat().st_mode & 0o111, f'expected executable Linux amd64 {cmd}')
    services = {
        'superso-api': '/opt/superso/current/api',
        'superso-media-worker': '/opt/superso/current/media-worker',
        'superso-functions-authority@': '/usr/libexec/superso/functions-authority',
        'superso-functions-worker@': '/usr/libexec/superso/functions-worker',
        'superso-functions-launcher@': '/usr/libexec/superso/functions-launcher',
        'superso-functions-artifact-gateway': '/usr/libexec/superso/functions-gateway',
    }
    expected_units = {s + '.service' for s in services} | {
        'superso-functions-maintenance.service', 'superso-functions-maintenance.timer'}
    unit_names = {p.name for p in (root / 'units').iterdir()}
    reader = 'superso-functions-authority@stg-physical.service.d'
    require(unit_names in (expected_units, expected_units | {reader}), 'service inventory mismatch')
    stages = {'development', 'staging'}
    for service, executable in services.items():
        text = (root / 'units' / (service + '.service')).read_text()
        require(not re.search(r'@[A-Z][A-Z0-9_]*@|@PENDING', text), 'unrendered service unit')
        starts = re.findall(r'^[ \t]*ExecStart(Pre)?[ \t]*=[ \t]*(.*)$', text, re.M)
        suffix = {'superso-functions-authority@': 'authority/%i.profile ${PROFILE_SHA256}',
                  'superso-functions-worker@': 'workers/%i',
                  'superso-functions-artifact-gateway': 'gateway'}.get(service)
        if suffix:
            def expected(stage):
                config = f'/etc/superso-functions/{stage}/{suffix}'
                return [('Pre', f'{executable} check {config}'), ('', f'{executable} run {config}')]
            stages = {stage for stage in stages if starts == expected(stage)}
            if service == 'superso-functions-authority@':
                pins = re.findall(r'^EnvironmentFile=(.*)$', text, re.M)
                stages = {stage for stage in stages if pins == [f'/etc/superso-functions/{stage}/authority/%i.pin']}
            require(stages, 'missing precheck, role argument or inconsistent stage')
        elif service == 'superso-media-worker':
            require(starts == [('Pre', executable + ' --check'), ('', executable)],
                    'missing or incorrect Media worker preflight')
        else:
            argument = ' %i' if service == 'superso-functions-launcher@' else ''
            require(starts == [('', executable + argument)], 'incorrect service command')


    timer = (root/'units/superso-functions-maintenance.timer').read_text()
    unit = (root/'units/superso-functions-maintenance.service').read_text()
    require(len(stages)==1 and not re.search(r'@[A-Z][A-Z0-9_]*@', unit+timer), 'maintenance stage')
    stage = next(iter(stages))
    require((reader in unit_names) == (stage == 'staging'), 'wrong observer scope')
    if stage == 'staging':
        directory = root / 'units' / reader
        require(directory.is_dir() and {p.name for p in directory.iterdir()} == {'20-observer.conf'}
                and (directory / '20-observer.conf').is_file()
                and (directory / '20-observer.conf').read_bytes() ==
                b'[Service]\nSupplementaryGroups=sfn-stg-observers\n',
                'invalid physical observer group')
        require(all(b'sfn-stg-observers' not in (root/'units'/name).read_bytes()
                    for name in expected_units), 'observer group outside physical instance')
    gateway = (root/'units/superso-functions-artifact-gateway.service').read_text()
    require(re.findall(r'^TemporaryFileSystem=(.*)$',gateway,re.M)==[
        f'/run/superso-functions-approval-{stage}:ro',
        f'/var/lib/superso-functions-maintenance-{stage}:ro'] and
        re.findall(r'^InaccessiblePaths=(.*)$',unit,re.M)==[f'/etc/superso-functions/{stage}/gateway'],
        'maintenance namespace isolation')
    expected = f'/usr/libexec/superso/functions-gateway tick {stage} /run/superso-functions-approval-{stage}/profile %d/approval /var/lib/superso-functions-maintenance-{stage}'
    require(re.findall(r'^\s*Exec\w+\s*=(.*)$', unit, re.M)==[expected] and
            re.findall(r'^LoadCredential=(.*)$',unit,re.M)==[f'approval:/etc/superso-functions/{stage}/maintenance.pin'] and
            re.findall(r'^RestrictAddressFamilies=(.*)$',unit,re.M)==['AF_UNIX'] and
            re.findall(r'^Unit=(.*)$',timer,re.M)==['superso-functions-maintenance.service'] and
            re.findall(r'^OnCalendar=(.*)$',timer,re.M)==['*-*-* *:*:00/10'], 'maintenance wiring')
    return stage


def pack(directory, revision):
    root = Path(directory)
    layout(root, revision)
    with tarfile.open('release.tar.gz', 'x:gz') as archive:
        for file in sorted(root.rglob('*')):
            if file.is_file():
                archive.add(file, arcname=str(file.relative_to(root)), recursive=False)
    Path('provenance.txt').write_text(statement('release.tar.gz', revision))


def statement(archive, revision):
    require(re.fullmatch('[0-9a-f]{40}', revision), 'invalid revision')
    with open(archive, 'rb') as f:
        digest = hashlib.file_digest(f, 'sha256').hexdigest()
    return f'superso-linux-amd64-v1\n{revision}\n{digest}\n'


def verify(archive, revision, public, signature):
    signed(statement(archive, revision).encode(), public, signature)


def switch(root, version, healthy):
    """Atomic staged switch, called only after signature and backup verification."""
    current = root / 'current'
    require(re.fullmatch('[a-f0-9]{40}', version), 'invalid version')
    target = root / version
    require(target.is_dir() and not target.is_symlink(), 'missing release')
    prior = os.readlink(current)
    require(re.fullmatch('[a-f0-9]{40}',prior) and (root/prior).is_dir()
            and not (root/prior).is_symlink(), 'invalid rollback release')
    stage = root / '.switch'
    stage.symlink_to(version)
    os.replace(stage, current)
    success = False
    try:
        success = healthy(version) is True
        return success
    finally:
        if not success:
            stage.symlink_to(prior)
            os.replace(stage, current)
            require(healthy(prior) is True, 'rollback health failed')


def digest(path):
    with path.open('rb') as f:
        return hashlib.file_digest(f, 'sha256').hexdigest()


def inventory(directory):
    require(directory.is_dir() and not directory.is_symlink(), 'invalid staged release')
    files = {}
    for path in sorted(directory.rglob('*')):
        require(not path.is_symlink(), 'linked release entry')
        if path.is_dir():
            continue
        require(path.is_file() and path.stat().st_nlink == 1, 'invalid release file')
        files[path.relative_to(directory).as_posix()] = (digest(path), path.stat().st_mode & 0o7777)
    return files


def staged_statement(root, stage, prior, version, expires, archive, log):
    require(stage in ('development', 'staging') and type(expires) is int, 'invalid rehearsal scope')
    require(prior != version and all(re.fullmatch('[a-f0-9]{40}', v) for v in (prior, version)),
            'invalid rehearsal revision')
    require(os.readlink(root/'current') == prior, 'unexpected current release')
    history = inventory(root/prior)
    require((root/prior/'REVISION').read_text() == prior + '\n', 'unexpected rollback revision')
    require('api' in history and history['api'][1] & 0o111 and 'frontend/index.html' in history,
            'incomplete rollback layout')
    target = root/version
    files = inventory(target)
    require(layout(target, version, staged=True) == stage, 'wrong candidate stage')
    with tarfile.open(archive, 'r:gz') as bundle:
        for entry in bundle:
            path = entry.name
            require(not path.startswith('frontend/'), 'unexpected archive UI path')
            if path.startswith('dashboard/'):
                path = 'frontend/' + path.removeprefix('dashboard/')
            require(entry.isfile() and path in files, 'unexpected archive member')
            with bundle.extractfile(entry) as f:
                actual = hashlib.file_digest(f, 'sha256').hexdigest()
            require(files.pop(path) == (actual, entry.mode), 'staged bytes or mode differ')
    require(not files, 'unsigned staged content')
    record = [stage, prior, version, expires, history, digest(archive), digest(log)]
    return b'superso-isolated-switch-v1\n' + json.dumps(record, separators=(',', ':')).encode()


def rehearse(root, stage, prior, version, expires, archive, log, public, signatures, *,
              compatible, backup, restore_probe, migrate, healthy):
    """Offline only. Caller supplies trusted local probes on a disposable fixture."""
    require(root.is_dir() and not root.is_symlink() and root.stat().st_uid == os.getuid()
            and root.stat().st_mode & 0o077 == 0, 'private rehearsal root required')
    with (root/'.rehearsal.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        require(not (root/'.switch').is_symlink() and not (root/'.switch').exists(), 'unfinished switch')
        def validate():
            require(time.time() < expires <= time.time() + 3600, 'stale rehearsal')
            verify(archive, version, public, signatures/'archive.sig')
            tests(log, version, public, signatures/'fixtures.sig')
            for kind in ('flutter','migrations'):
                subprocess.run(['bash', Path(__file__).with_name('verify-receipt'), kind, version],
                               env={'PATH': os.environ['PATH'], 'RECEIPTS': str(signatures),
                                    'REVIEWER_PUBLIC_KEY': str(public)}, check=True, capture_output=True)
            record = staged_statement(root, stage, prior, version, expires, archive, log)
            signed(record, public, signatures/'rehearsal.sig')
            return record

        plan = validate()
        marker = root / ('.consumed-' + hashlib.sha256(plan).hexdigest())
        if marker.exists() or marker.is_symlink():
            raise FileExistsError('rehearsal already consumed')
        scope = (stage, prior, version)
        require(healthy(prior) is True and compatible(*scope, 'before') is True, 'unsafe baseline')
        snapshot = backup(*scope)
        def backup_hash():
            require(isinstance(snapshot, Path) and not snapshot.is_symlink() and snapshot.is_file()
                    and snapshot.stat().st_size > 0 and snapshot.stat().st_nlink == 1
                    and snapshot.stat().st_uid == os.getuid() and snapshot.stat().st_mode & 0o077 == 0,
                    'private backup missing')
            return digest(snapshot)
        pin = backup_hash()
        require(restore_probe(*scope, snapshot) is True and backup_hash() == pin, 'restore failed')
        require(validate() == plan, 'inputs changed')
        # Never automatically retry a partially applied migration.
        marker.touch(mode=0o600, exist_ok=False)
        require(migrate(*scope, root/version/'migrate') is True, 'migration failed')
        require(compatible(*scope, 'after') is True and healthy(prior) is True,
                'rollback incompatible after migration')
        require(validate() == plan and backup_hash() == pin, 'rehearsal changed')
        def ready(revision):
            return (os.readlink(root/'current') == revision and healthy(revision) is True
                    and os.readlink(root/'current') == revision)
        require(switch(root, version, ready), 'failed readiness, prior release restored')
        return True


if __name__ == '__main__':
    {'tests': tests, 'pack': pack, 'verify': verify}[sys.argv[1]](*sys.argv[2:])
