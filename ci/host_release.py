"""Trusted host controller. Never import release code or accept a hook from an artifact."""
import base64
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import tempfile
import sys
import time
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec

REPO = 'abdullahiissacksheikh-max/superso_live'
WORKFLOW = '38a2ed6a96c8abf742a19988cc0174fe004f0e8289b7e6601ddb850e6ac8eec3'
OWNER = 'f0b2adb9d335cec47601aefbbe4f8fcbf40d314fe646b1a9fe458e9433dd5b01'
DOMAIN = b'superso.host-release/1\0'
PINS = {'ci_record': '3dcac7d20d51a1743a66f356cc882017d995addfa4e7385edd318ae29f76e54a',
        'eligibility': '900ab1e87c29540edc22b80f1ad43ef97d0b144765b27e99dff95211283e3049'}


def require(ok):
    if not ok:
        raise ValueError('release held')


def digest(data):
    return hashlib.sha256(data).hexdigest()


def canonical(obj):
    return json.dumps(obj, sort_keys=True, separators=(',', ':'), allow_nan=False).encode()


def verifier(source):
    # Load only hash-pinned controller code, even when source is an untrusted export.
    import types
    for name, pin in PINS.items():
        path = source / 'deploy/staging' / (name + '.py')
        raw = path.read_bytes()
        require(digest(raw) == pin)
        module = types.ModuleType(name)
        module.__file__ = str(path)
        sys.modules[name] = module
        saved = sys.path[:]
        try:
            exec(compile(raw, str(path), 'exec'), module.__dict__)
        finally:
            sys.path[:] = saved
    return module


def observe(v, sha, run):
    require(re.fullmatch('[a-f0-9]{40}', sha))
    branch = 'rc/platform-' + sha[:12]
    receipt = v.evidence(branch, sha, str(run), v.api, switch=True)
    workflow = v.api('contents/.github/workflows/candidate-ci.yml?ref=' + sha)
    require(workflow['type'] == 'file' and workflow['encoding'] == 'base64')
    require(digest(base64.b64decode(workflow['content'].replace('\n',''), validate=True)) == WORKFLOW)
    return receipt


def validate(raw, signature, public, stage, artifact, prior, now, pin):
    require(digest(public) == pin)
    key = serialization.load_der_public_key(public)
    require(isinstance(key, ec.EllipticCurvePublicKey) and isinstance(key.curve, ec.SECP256R1))
    key.verify(signature, DOMAIN + raw, ec.ECDSA(hashes.SHA256()))
    a = json.loads(raw)
    require(raw == canonical(a) and set(a) == set(
        'repository stage revision prior artifact workflow run attempt job issued expires nonce evidence'.split()))
    require(a['repository'] == REPO and a['stage'] == stage and stage in ('staging','production'))
    require(all(re.fullmatch('[0-9a-f]{40}', a[k]) for k in ('prior','revision')))
    require(prior == a['prior'] and prior != a['revision'] and a['workflow'] == WORKFLOW)
    require(all(re.fullmatch('[0-9a-f]{64}', a[k]) for k in ('nonce','artifact','evidence')))
    require(a['artifact'] == artifact)
    require(all(type(a[k]) is int and a[k] > 0 for k in ('issued','expires','run','attempt','job')))
    require(a['issued'] <= now < a['expires'] <= a['issued'] + 900)
    return a


def sync_directory(root):
    fd = os.open(root, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def record(root, name, obj):
    # Publish only durable, complete records. Link fails if already reserved.
    with tempfile.NamedTemporaryFile(dir=root, prefix='.record-', delete=False) as f:
        tmp = Path(f.name)
        try:
            f.write(canonical(obj) + b'\n')
            f.flush()
            os.fsync(f.fileno())
            os.link(tmp, root/name)
            sync_directory(root)
        finally:
            tmp.unlink(missing_ok=True)
            sync_directory(root)


def evidence_digest(acceptance, candidate_tree, prior_tree):
    for value in (acceptance, candidate_tree, prior_tree):
        require(re.fullmatch('[a-f0-9]{64}', value))
    return digest(canonical(dict(acceptance=acceptance, candidate_tree=candidate_tree,
                                 prior_tree=prior_tree)))


def protected_directory(path, forbidden_modes):
    require(path.is_absolute() and path.resolve(strict=True) == path)
    stat = path.stat()
    require(path.is_dir() and stat.st_uid == os.geteuid()
            and not stat.st_mode & forbidden_modes)


def installed_inventory():
    """Load the reviewed sibling from the controller directory in isolated mode."""
    path = Path(__file__).resolve().with_name('release_tree.py')
    raw = path.read_bytes()
    require(digest(raw) == 'a40f62f3574c7d8b195ae82a0e430f583256596a78140fcef28075cdaa09357c')
    namespace = {'__name__': 'release_tree', '__file__': str(path)}
    exec(compile(raw, str(path), 'exec'), namespace)
    return namespace['inventory']


def promote(root, stage, raw, signature, public, hooks, v, *,
            releases, current_link, manifests):
    """Run under the stage's release lock with controller-owned manifests."""
    inventory = installed_inventory()

    protected_directory(root, 0o077)
    protected_directory(releases, 0o022)
    protected_directory(current_link.parent, 0o022)
    with (root/'lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        pending = root/'pending'
        require(not os.path.lexists(pending))
        prior = hooks.current()
        a = validate(raw, signature, public, stage, hooks.artifact_digest(), prior, int(time.time()), OWNER)
        rev = a['revision']
        nonce = a['nonce']
        if os.path.lexists(root/(nonce+'.reserved')) or os.path.lexists(root/(nonce+'.result')):
            raise FileExistsError('authorization consumed')

        def require_current(revision):
            require(current_link.is_symlink()
                    and current_link.resolve(strict=True) == releases/revision
                    and hooks.current() == revision)

        def measure(revision):
            files, executables = manifests[revision]
            return inventory(releases/revision, files, executables)

        def check_selected(revision, expected):
            require_current(revision)
            require(measure(revision) == expected)

        require(set(manifests) == {rev, prior})
        require_current(prior)
        candidate_tree, prior_tree = measure(rev), measure(prior)
        acceptance = hooks.acceptance_digest(stage, rev, prior)
        require(evidence_digest(acceptance, candidate_tree, prior_tree) == a['evidence'])
        require(hooks.restore_verified_and_writes_fenced(prior, rev) is True)
        ci = observe(v, rev, a['run'])
        require(all(ci[k] == a[k] for k in ('revision','run','job','attempt')))
        if stage == 'production':
            obj = v.api('git/ref/heads/main')['object']
            require(obj['type'] == 'commit' and obj['sha'] == rev)
        require(hooks.artifact_digest() == a['artifact'])
        require(hooks.acceptance_digest(stage, rev, prior) == acceptance)
        require(hooks.restore_verified_and_writes_fenced(prior, rev) is True)
        check_selected(prior, prior_tree)
        require(measure(rev) == candidate_tree)
        now = int(time.time())
        require(a['issued'] <= now < a['expires'] and 0 <= now-ci['checked'] < 180)
        receipt = dict(authorization=digest(raw), ci=ci, stage=stage, prior=prior,
                       artifact=a['artifact'], evidence=a['evidence'], acceptance=acceptance,
                       candidate_tree=candidate_tree, prior_tree=prior_tree, started=now)
        record(root, nonce+'.reserved', receipt)
        record(root, 'pending', dict(nonce=nonce))
        outcome = 'held'
        try:
            require(hooks.restore_verified_and_writes_fenced(prior, rev) is True)
            check_selected(prior, prior_tree)
            require(measure(rev) == candidate_tree)
            now = int(time.time())
            require(a['issued'] <= now < a['expires'] and 0 <= now-ci['checked'] < 180)
            try:
                hooks.switch(rev)
                check_selected(rev, candidate_tree)
                require(hooks.healthy(rev) is True)
                require_current(rev)
                require(hooks.monitor(rev) is True)
                require(hooks.restore_verified_and_writes_fenced(prior, rev) is True)
                require(hooks.artifact_digest() == a['artifact'])
                check_selected(rev, candidate_tree)
                require(measure(prior) == prior_tree)
                outcome = 'healthy'
            except Exception:
                require(hooks.safe_to_restore(prior, rev) is True)
                require(hooks.restore_verified_and_writes_fenced(prior, rev) is True)
                require(measure(prior) == prior_tree)
                hooks.switch(prior)
                check_selected(prior, prior_tree)
                require(hooks.healthy(prior) is True)
                require_current(prior)
                require(hooks.monitor(prior) is True)
                require(hooks.restore_verified_and_writes_fenced(prior, rev) is True)
                check_selected(prior, prior_tree)
                outcome = 'restored'
        finally:
            record(root, nonce+'.result', dict(receipt, outcome=outcome, finished=int(time.time())))
        if outcome != 'held':
            pending.unlink()
            sync_directory(root)
        return outcome == 'healthy'


def recover(root, stage, hooks, *, releases, current_link, manifests):
    """Resume a killed switch under the release lock. Never promote on recovery.

    The root-only reservation follows successful owner signature verification
    and a fresh CI check. Explicit holds are never cleared automatically.
    """
    inventory = installed_inventory()
    protected_directory(root, 0o077)
    protected_directory(releases, 0o022)
    protected_directory(current_link.parent, 0o022)

    def read(file):
        fd = os.open(file, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
        with os.fdopen(fd, 'rb') as stream:
            st = os.fstat(fd)
            # A kill after link can leave the protected temporary name.
            links = st.st_nlink == 1 or (st.st_nlink == 2 and any(
                os.path.samestat(st, p.lstat()) for p in root.glob('.record-*')))
            require(stat.S_ISREG(st.st_mode) and links and st.st_uid == os.geteuid()
                    and not st.st_mode & 0o022 and 0 < st.st_size <= 65536)
            data = stream.read(65537)
        obj = json.loads(data)
        require(data == canonical(obj) + b'\n')
        return obj

    with (root/'lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        pending = root/'pending'
        if not os.path.lexists(pending):
            return 'idle'
        entry = read(pending)
        nonce = entry['nonce']
        require(set(entry) == {'nonce'} and re.fullmatch('[a-f0-9]{64}', nonce))
        reserved = read(root/(nonce+'.reserved'))
        require(stage in ('staging','production') and reserved['stage'] == stage)
        prior, rev = reserved['prior'], reserved['ci']['revision']
        require(prior != rev and set(manifests) == {prior, rev})
        require(all(re.fullmatch('[a-f0-9]{40}', value) for value in (prior, rev)))
        require(reserved['ci']['result'] == 'eligible')
        require(reserved['evidence'] == evidence_digest(reserved['acceptance'],
                reserved['candidate_tree'], reserved['prior_tree']))
        result = root/(nonce+'.result')
        finished = None
        if os.path.lexists(result):
            outcome = read(result)
            finished = outcome['outcome']
            require(finished in ('healthy','restored'))
            require(all(outcome[k] == v for k, v in reserved.items()))

        def selected():
            target = hooks.current()
            require(target in (prior, rev) and current_link.is_symlink()
                    and current_link.resolve(strict=True) == releases/target)
            return target

        def verify(target):
            expected = reserved['prior_tree' if target == prior else 'candidate_tree']
            require(inventory(releases/target, *manifests[target]) == expected)

        current = selected()
        # No health result survived. Even if the symlink still selects the old
        # revision, its services may already have stopped. Restore idempotently.
        if finished is None:
            require(hooks.safe_to_restore(prior, rev) is True)
            verify(prior)
            require(selected() == current)
            require(hooks.restore_verified_and_writes_fenced(prior, rev) is True)
            hooks.switch(prior)
        target = rev if finished == 'healthy' else prior
        require(selected() == target)
        verify(target)
        require(hooks.healthy(target) is True and hooks.monitor(target) is True)
        require(hooks.restore_verified_and_writes_fenced(prior, rev) is True)
        require(selected() == target)
        verify(target)
        if finished is None:
            record(root, nonce+'.result', dict(reserved, outcome='restored',
                   finished=int(time.time()), interrupted=True))
        pending.unlink()
        sync_directory(root)
        return finished or 'restored'


if __name__ == '__main__':
    # Read-only entry point. No shell commands or release hooks supplied by GitHub.
    require(len(sys.argv)==4)
    v = verifier(Path(sys.argv[1]))
    print(json.dumps(dict(ci=observe(v, sys.argv[2], sys.argv[3]), workflow=WORKFLOW,
                          authorized=False)))
