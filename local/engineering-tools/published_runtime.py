"""Run published application SDKs in the disposable stage qualifier."""
import hashlib
import io
import json
import pathlib
import shutil
import subprocess
import tarfile

FIXTURES = pathlib.Path(__file__).parent / 'fixtures' / 'published-runtime'
ARCHIVES = {
    'node': ('js.tgz', 'e3b6ab33d88fcbbcbee96b85a4b874fe4fd99f506508ce35ac50db105e7e843e'),
    'dart': ('fl.tgz', '0bacc4c459e5fc927b75804777918f975b4e19a4e8e88340c2e447aaee7a52ae'),
}
CHECKS = ['owner-login', 'document-read', 'query', 'owner-policy', 'other-login',
          'other-policy-denial', 'guest-document-denial']


def prepare(root, directory, language, tool):
    filename, digest = ARCHIVES[language]
    # Existing official release cache. Validate the bytes used for extraction or
    # install. Published 0.7.0 stays pinned independently of the candidate.
    data = (root / '.run/sdk-skills/meta070' / filename).read_bytes()
    if hashlib.sha256(data).hexdigest() != digest:
        raise RuntimeError('Published runtime archive differs from the pinned release')
    directory.mkdir(mode=0o700)
    if language == 'node':
        package = directory / 'published.tgz'
        package.write_bytes(data)
        (directory / 'package.json').write_text('{"private":true,"type":"module"}')
        config = directory / 'empty.npmrc'
        config.touch()
        global_config = directory / 'global.npmrc'
        global_config.touch()
        tool(['npm', 'install', '--offline', '--ignore-scripts', '--no-audit', '--no-fund',
              '--userconfig', str(config), '--globalconfig', str(global_config), str(package)], directory, 'published JS install')
        shutil.copyfile(FIXTURES / 'consumer.mjs', directory / 'consumer.mjs')
        return ['node', 'consumer.mjs']
    package = directory / 'package'
    with tarfile.open(fileobj=io.BytesIO(data)) as archive:
        if any(not (item.isdir() or item.isfile()) for item in archive):
            raise RuntimeError('Unexpected published Dart archive entry')
        archive.extractall(package, filter='data')
    (directory / 'pubspec.yaml').write_text(
        "name: published_runtime_consumer\nenvironment:\n  sdk: '>=3.8.0 <4.0.0'\n"
        "dependencies:\n  flutter:\n    sdk: flutter\n  superso_flutter_sdk:\n    path: package\n")
    shutil.copyfile(FIXTURES / 'consumer.dart', directory / 'consumer.dart')
    tool(['flutter', 'pub', 'get', '--offline'], directory, 'published Dart install')
    tool(['dart', 'analyze', 'consumer.dart'], directory, 'published Dart analysis')
    return ['dart', 'consumer.dart']


def verify(root, work, fixture, account, document_id, tool, env):
    language = account['label']
    directory = fixture / ('published-' + language)
    command = prepare(root, directory, language, tool)
    owner, other = ({k: user[k] for k in ('email', 'password')} for user in account['users'][:2])
    payload = {'collection': language + '_shared', 'id': document_id, 'owner': owner, 'other': other}
    # Only the runtime key/base and synthetic user logins enter this process.
    # Keep SDK diagnostics private; accept only the exact expected success report.
    try:
        result = subprocess.run(['sandbox-exec', '-f', str(work / 'network.sb'), *command],
                                cwd=directory, env=env, input=json.dumps(payload).encode(),
                                capture_output=True, timeout=45, check=True)
        if json.loads(result.stdout) != CHECKS:
            raise ValueError('incomplete')
    except (ValueError, subprocess.SubprocessError):
        raise RuntimeError('Published 0.7.0 ' + language + ' consumer verification failed') from None
    return {'archive_sha256': ARCHIVES[language][1], 'checks': list(CHECKS)}
