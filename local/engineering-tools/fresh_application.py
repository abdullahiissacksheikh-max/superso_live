"""Private disposable runner for the two independently authored portable-skill apps."""
import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess
import uuid

FIXTURES = Path(__file__).resolve().parent / 'fixtures' / 'fresh-application'
AUTHORED_HASHES = {
    'provision.mjs': 'b440f00d0d64c0966156d34e2d7e5cb78e6a72bf1edd11f5a7add596f294d621',
    'app.mjs': '97e292c3d07ff8d740800f1ef35436f292ca8451709a46e2e1a5c9640478423c',
    'provision.dart': '5144155e3c6df3453843cc54d850987304cb69e2439c584574b26ee1ee49f972',
    'runtime.dart': 'db8940cd4efa53cc3a804a27a48c55388ebb6142e8490057fd064c18387a95c5',
}
RULE = {'create': 'auth', 'read': 'owner', 'write': 'auth', 'list': False, 'update': 'owner', 'delete': 'owner'}


def approved_shape(plan, project, path):
    if path not in ('fresh_node_notes', 'fresh_dart_notes'):
        return False
    ident = str(uuid.uuid5(uuid.UUID(project), 'superso:managed-collection:v1:' + path))
    coll, save, deploy = ('collection-' + ident, 'rule-save-' + ident, 'rule-deploy-' + ident)
    expected = [
        (coll, 'POST', '/database/collections', {'path': path, 'name': path}, [], '0'),
        (save, 'PUT', '/database/rules/' + ident + '/draft', {'rules': RULE}, [coll], '2'),
        (deploy, 'POST', '/database/rules/' + ident + '/deploy', {'draft_revision': '2'}, [save], '3'),
    ]
    if (plan.get('project_id') != project or plan.get('status') != 'prepared' or
            plan.get('impact', {}).get('destructive') is not False or
            plan['impact'].get('confirmation_names') != []):
        return False
    commands = plan.get('commands')
    if not isinstance(commands, list) or len(commands) != len(expected):
        return False
    for cmd, target in zip(commands, expected):
        if not isinstance(cmd, dict):
            return False
        received = (cmd.get('id'), cmd.get('method'), cmd.get('route'), cmd.get('spec'),
                    cmd.get('dependencies') or [], cmd.get('expected_revision', '0'))
        if json.dumps(received, sort_keys=True) != json.dumps(target, sort_keys=True):
            return False
    return True


def verify(work, js, dart, accounts, base, call, env_for, stage, check):
    if not re.fullmatch(r'http://127\.0\.0\.1:[0-9]{1,5}', base):
        raise RuntimeError('fresh application requires local fixture')
    for name, digest in AUTHORED_HASHES.items():
        source = FIXTURES / name
        if hashlib.sha256(source.read_bytes()).hexdigest() != digest:
            raise RuntimeError('fresh application authored source mismatch')
        shutil.copyfile(source, (js if name.endswith('.mjs') else dart / 'bin') / name)
    shutil.copyfile(FIXTURES / 'driver.mjs', js / 'driver.mjs')
    shutil.copyfile(FIXTURES / 'driver.dart', dart / 'bin' / 'driver.dart')

    for account in accounts:
        label = account['label']
        path = 'fresh_' + label + '_notes'
        args = ['node', str(js / 'driver.mjs')] if label == 'node' else [
            'dart', '--packages=' + str(dart / '.dart_tool/package_config.json'), str(dart / 'bin/driver.dart')]
        def run(mode, fields, env):
            try:
                result = subprocess.run(['sandbox-exec', '-f', str(work / 'network.sb'), *args],
                                        cwd=js if label == 'node' else dart, env=env,
                                        input=json.dumps(dict(fields, mode=mode)).encode(),
                                        stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
                                        check=True, timeout=140)
                return json.loads(result.stdout)
            except (ValueError, subprocess.SubprocessError):
                raise RuntimeError('fresh ' + label + ' ' + mode + ' failed; output suppressed') from None

        private = {key: account[key] for key in ('project', 'grant', 'expires')}
        private.update(base=base + '/v1', path=path)
        proposal = run('plan', private, env_for())
        pid = proposal.get('id')
        if (not isinstance(pid, str) or str(uuid.UUID(pid)) != pid or
                not re.fullmatch('[a-f0-9]{64}', proposal.get('digest', ''))):
            raise RuntimeError('fresh application invalid plan identity')
        prefix = '/api/v1/projects/' + account['project'] + '/management/plans/' + pid
        plan = call(prefix, 'fresh owner review', token=account['owner_token'])
        if (plan.get('id') != pid or plan.get('digest') != proposal['digest'] or
                not approved_shape(plan, account['project'], path)):
            raise RuntimeError('fresh owner refused unrecognized commands')
        call(prefix + '/confirm', 'fresh known-plan confirmation', 'POST',
             {'digest': plan['digest'], 'expected_revision': plan['base_revision'],
              'decision': 'approve', 'confirmation_names': []}, account['owner_token'])
        applied = run('apply', dict(private, id=pid, key=str(uuid.uuid4())), env_for())
        if applied != {'verified': True}:
            raise RuntimeError('fresh application operation incomplete')
        runtime = run('runtime', {'path': path, 'users': account['users']},
                      env_for(base + '/v1', account['key']))
        if runtime != {'verified': True}:
            raise RuntimeError('fresh application runtime incomplete')
        check(stage + ' fresh ' + label + ' separate plan approval, apply and runtime', True)
    return {'authored_sha256': AUTHORED_HASHES, 'languages': [a['label'] for a in accounts],
            'scope': 'candidate SDKs; independent authoring; disposable owner-approved plan, apply, two-user and guest notes verification'}
