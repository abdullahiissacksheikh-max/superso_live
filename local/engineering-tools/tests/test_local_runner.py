"""Runner fixtures only: no env sourcing, API/migrations/providers or real pid paths."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest

ROOT = Path(__file__).resolve().parents[3]
RUNNER = ROOT / 'local/superso-local.sh'


class LocalRunnerTests(unittest.TestCase):
    def setUp(self):
        scratch = ROOT / '.run/local-runner-tests'
        scratch.mkdir(parents=True, exist_ok=True)
        self.temp = tempfile.TemporaryDirectory(prefix='fixture-', dir=scratch)
        self.root = Path(self.temp.name)
        self.tools = self.root / 'tools'
        for directory in ['local', 'backend', 'frontend', '.run', 'tools']:
            (self.root / directory).mkdir()
        self.runner = self.root / 'local/superso-local.sh'
        self.runner.write_bytes(RUNNER.read_bytes())
        wrapper = self.root / "local/go.sh"
        wrapper.write_bytes((ROOT / "local/go.sh").read_bytes())
        wrapper.chmod(0o700)
        self.capture = self.root / 'calls.jsonl'
        self.builds = self.root / 'builds.jsonl'
        # Never source these files. Inner bash is intercepted with a Python
        # executable before the runner can execute its env-loading script.
        for name in ['.env', '.env.staging']:
            (self.root / 'backend' / name).write_text('THIS_FILE_MUST_NOT_BE_SOURCED\n')
        self.tool('bash', f'''
args = sys.argv[1:]
# The tracked go wrapper uses env bash. Run only this fixture wrapper
# through the actual shell, with go still intercepted by the test.
if args[0] == {str(wrapper)!r}:
    os.execv('/bin/bash', ['/bin/bash', *args])
assert args[0] == '-c'
script = args[1]
assert script.index('. "./$1"') < script.index('export SUPERSO_BACKGROUND_WORKERS="$5"')
assert 'BIND_ADDRESS' in script and '127.0.0.1|::1|localhost' in script
assert '[ "$APP_ENV" = "$2" ]' in script and '[ "$PORT" = "$3" ]' in script
assert 'binary=$4; shift 6' in script and 'exec "$binary" "$@"' in script
record = {{'args': args[3:], 'parent_worker_present': 'SUPERSO_BACKGROUND_WORKERS' in os.environ, 'parent_database_present': 'DATABASE_URL' in os.environ}}
with open({str(self.capture)!r},'a') as stream: stream.write(json.dumps(record)+'\\n')
''')
        self.tool('go', f'''
with open({str(self.builds)!r},'a') as stream: stream.write(json.dumps(sys.argv[1:])+'\\n')
output=Path(sys.argv[sys.argv.index('-o')+1]);output.write_text('synthetic build only SUPERSO_STAGE_PREFLIGHT_READONLY_V1');output.chmod(0o700)
''')
        self.tool('npm', 'sys.exit(0)')
        self.tool('lsof', 'sys.exit(1)')
        self.tool('curl', 'sys.exit(0)')
        self.env = {**os.environ, 'PATH': str(self.tools) + os.pathsep + os.environ['PATH'],
                    'SUPERSO_BACKGROUND_WORKERS': 'parent-selection-not-forwarded',
                    'DATABASE_URL': 'synthetic-parent-value-must-not-forward'}

    def tearDown(self):
        self.temp.cleanup()

    def tool(self, name, body):
        path = self.tools / name
        path.write_text(f'#!{sys.executable}\nimport sys,os,json\nfrom pathlib import Path\n' + body + '\n')
        path.chmod(0o700)

    def invoke(self, *args):
        return subprocess.run(['/bin/bash', str(self.runner), *args], env=self.env,
                              text=True, capture_output=True, timeout=10)

    def records(self, count):
        for _ in range(100):
            rows = self.capture.read_text().splitlines() if self.capture.exists() else []
            if len(rows) >= count:
                return [json.loads(row) for row in rows]
            time.sleep(.01)
        self.fail('synthetic child capture missing')

    def candidate(self, name='same candidate', executable=True):
        path = self.root / '.run' / name
        path.write_text('synthetic executable fixture SUPERSO_STAGE_PREFLIGHT_READONLY_V1; never executed\n')
        path.chmod(0o700 if executable else 0o600)
        return path

    def assert_no_start(self, *args):
        result = self.invoke(*args)
        self.assertEqual(result.returncode, 2, result.stdout + result.stderr)
        self.assertFalse(self.builds.exists())
        self.assertFalse(self.capture.exists())
        self.assertFalse((self.root / '.run/local').exists())
        return result

    def test_default_build_preserves_isolation_stage_arguments_and_user_files(self):
        result = self.invoke('start', 'development')
        self.assertEqual(result.returncode, 0, result.stderr)
        record = self.records(1)[0]
        self.assertEqual(record['args'], ['.env', 'development', '8080',
                         str(self.root / '.run/local/api-development'), '', 'no'])
        self.assertFalse(record['parent_worker_present'])
        self.assertFalse(record['parent_database_present'])
        self.assertEqual(len(self.builds.read_text().splitlines()), 1)
        self.assertIn('development: building backend', result.stdout)
        self.assertEqual((self.root / 'backend/.env').read_text(), 'THIS_FILE_MUST_NOT_BE_SOURCED\n')
        self.assertTrue((self.root / '.run/local/development-api.pid').is_file())

    def test_explicit_workers_are_positional_after_env_loading(self):
        for selection in ['none', 'management,infrastructure', 'notification_queue,notification_schedule,media_sweeper']:
            with self.subTest(selection=selection):
                result = self.invoke('start', 'staging', '--workers', selection)
                self.assertEqual(result.returncode, 0, result.stderr)
        records = self.records(3)
        for record, selection in zip(records, ['none', 'management,infrastructure', 'notification_queue,notification_schedule,media_sweeper']):
            self.assertEqual(record['args'][:3], ['.env.staging', 'staging', '8081'])
            self.assertEqual(record['args'][4:], [selection, 'yes'])
            self.assertFalse(record['parent_worker_present'])

    def test_candidate_all_promotes_same_resolved_executable_without_build(self):
        candidate = self.candidate()
        alias = self.root / '.run/alias'
        alias.symlink_to(candidate)
        result = self.invoke('start', 'all', '--workers', 'none', '--candidate', str(alias))
        self.assertEqual(result.returncode, 0, result.stderr)
        records = self.records(2)
        # The runner launches two background children. Their writes may arrive in either order.
        self.assertCountEqual([row['args'][1] for row in records], ['development', 'staging'])
        self.assertTrue(all(row['args'][3] == str(candidate.resolve()) for row in records))
        self.assertFalse(self.builds.exists())
        expected = hashlib.sha256(candidate.read_bytes()).hexdigest()
        self.assertEqual(result.stdout.count('candidate sha256 ' + expected), 2)
        self.assertNotIn(str(candidate), result.stdout)
        self.assertNotIn('synthetic-parent-value', result.stdout + result.stderr)

    def test_invalid_workers_flags_actions_and_stages_fail_before_start(self):
        cases = [('start', 'production'), ('start', 'unknown'), ('unknown', 'development'),
                 ('start', 'development', '--unknown'), ('start', 'development', 'extra'),
                 ('stop', 'development', '--workers', 'none'), ('status', 'all', '--candidate', '/invalid'),
                 ('start', 'development', '--workers'),
                 ('start', 'development', '--workers', 'none', '--workers', 'management')]
        cases += [('start', 'development', '--workers', value) for value in
                  ['', 'all', 'none,management', 'management,management', ',management', 'management,',
                   'management,,infrastructure', 'unknown', ' management', 'management,infrastructure\n']]
        for case in cases:
            with self.subTest(args=case):
                self.assert_no_start(*case)

    def test_invalid_candidates_never_fall_back_to_build(self):
        outside = self.root / 'backend/outside'
        outside.write_text('synthetic outside .run')
        outside.chmod(0o700)
        escape = self.root / '.run/escape'
        escape.symlink_to(outside)
        noexec = self.candidate('nonexecutable', executable=False)
        for value in ['relative', str(self.root / '.run/missing'), str(outside), str(escape), str(noexec), str(self.root / '.run')]:
            with self.subTest(value=value):
                self.assert_no_start('start', 'development', '--candidate', value)
        candidate = self.candidate()
        self.assert_no_start('start', 'development', '--candidate', str(candidate), '--candidate', str(candidate))

    def test_candidate_mutation_between_stages_fails_without_rebuild(self):
        candidate = self.candidate()
        # Readiness is mocked; mutate only the fixture executable after the
        # first stage, so the second stage must fail its checksum recheck.
        self.tool('curl', f'''
if 'http://localhost:5173/' in sys.argv:
    Path({str(candidate)!r}).write_text('changed synthetic candidate')
sys.exit(0)
''')
        result = self.invoke('start', 'all', '--candidate', str(candidate))
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertEqual(len(self.records(1)), 1)
        self.assertIn('candidate changed after validation', result.stderr)
        self.assertFalse(self.builds.exists())


    def test_candidate_parent_symlink_retarget_cannot_escape_run(self):
        parent = self.root / '.run/original'
        parent.mkdir()
        candidate = parent / 'candidate'
        candidate.write_text('same synthetic contents')
        candidate.chmod(0o700)
        outside = self.root / 'backend/replacement'
        outside.mkdir()
        (outside / 'candidate').write_bytes(candidate.read_bytes())
        (outside / 'candidate').chmod(0o700)
        self.tool('curl', f'''
if 'http://localhost:5173/' in sys.argv and not Path({str(parent)!r}).is_symlink():
    Path({str(parent)!r}).rename({str(self.root / '.run/kept')!r})
    Path({str(parent)!r}).symlink_to({str(outside)!r}, target_is_directory=True)
sys.exit(0)
''')
        result = self.invoke('start', 'all', '--candidate', str(candidate))
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertEqual(len(self.records(1)), 1)
        self.assertIn('candidate changed after validation', result.stderr)
        self.assertFalse(self.builds.exists())


    def test_invalid_restart_preserves_existing_pid_records(self):
        run = self.root / '.run/local'
        run.mkdir()
        pid = run / 'development-api.pid'
        pid.write_text('synthetic-owned-record-not-a-process')
        result = self.invoke('restart', 'development', '--candidate', '/invalid-candidate')
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertEqual(pid.read_text(), 'synthetic-owned-record-not-a-process')
        self.assertFalse(self.builds.exists())
        self.assertFalse(self.capture.exists())


    def test_preflight_candidate_all_is_foreground_only_without_service_files(self):
        candidate = self.candidate()
        for tool in ['npm', 'lsof', 'curl']:
            self.tool(tool, "raise RuntimeError('preflight must not call service/probe tools')")
        result = self.invoke('preflight', 'all', '--candidate', str(candidate))
        self.assertEqual(result.returncode, 0, result.stderr)
        records = self.records(2)
        self.assertEqual([row['args'][1] for row in records], ['development', 'staging'])
        self.assertTrue(all(row['args'][3] == str(candidate) and row['args'][4:] == ['', 'no', '--preflight'] for row in records))
        self.assertTrue(all(not row['parent_worker_present'] and not row['parent_database_present'] for row in records))
        self.assertFalse(self.builds.exists())
        self.assertFalse((self.root / '.run/local').exists())
        self.assertNotIn('ready', result.stdout)

    def test_preflight_default_build_has_no_pid_or_logs(self):
        result = self.invoke('preflight', 'development')
        self.assertEqual(result.returncode, 0, result.stderr)
        record = self.records(1)[0]
        self.assertEqual(record['args'][3:], [str(self.root / '.run/local/api-development'), '', 'no', '--preflight'])
        self.assertEqual(len(self.builds.read_text().splitlines()), 1)
        self.assertEqual([path.name for path in (self.root / '.run/local').iterdir()], ['api-development'])

    def test_preflight_rejects_workers_before_any_execution(self):
        self.assert_no_start('preflight', 'development', '--workers', 'none')
        self.assert_no_start('preflight', 'all', '--workers', 'management')

    def test_preflight_failure_propagates_without_starting_next_stage(self):
        candidate = self.candidate()
        bash = self.tools / 'bash'
        bash.write_text(bash.read_text() + '\nsys.exit(7)\n')
        result = self.invoke('preflight', 'all', '--candidate', str(candidate))
        self.assertEqual(result.returncode, 7, result.stderr)
        self.assertEqual(len(self.records(1)), 1)
        self.assertFalse((self.root / '.run/local').exists())
        self.assertFalse(self.builds.exists())


    def test_preflight_old_executable_cannot_execute_or_build_fallback(self):
        candidate = self.root / '.run/old-executable'
        sentinel = self.root / 'must-not-exist'
        candidate.write_text('#!/bin/sh\ntouch "' + str(sentinel) + '"\n')
        candidate.chmod(0o700)
        result = self.invoke('preflight', 'development', '--candidate', str(candidate))
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertIn('lacks read-only preflight capability', result.stderr)
        self.assertFalse(sentinel.exists())
        self.assertFalse(self.capture.exists())
        self.assertFalse(self.builds.exists())
        self.assertFalse((self.root / '.run/local').exists())

    def test_preflight_default_old_build_cannot_execute(self):
        self.tool('go', f'''
with open({str(self.builds)!r},'a') as stream: stream.write('synthetic old build\\n')
output=Path(sys.argv[sys.argv.index('-o')+1]);output.write_text('old executable without capability');output.chmod(0o700)
''')
        result = self.invoke('preflight', 'development')
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertIn('lacks read-only preflight capability', result.stderr)
        self.assertEqual(len(self.builds.read_text().splitlines()), 1)
        self.assertFalse(self.capture.exists())
        self.assertFalse(list((self.root / '.run/local').glob('*.pid')))
        self.assertFalse(list((self.root / '.run/local').glob('*.log')))

    def test_preflight_rejects_oversized_static_scan_before_execution(self):
        candidate = self.candidate()
        # Sparse fixture contains a marker, but the scan budget must still gate it.
        with candidate.open('r+b') as stream:
            stream.truncate(536870913)
        result = self.invoke('preflight', 'development', '--candidate', str(candidate))
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertIn('exceeds static scan limit', result.stderr)
        self.assertFalse(self.capture.exists())
        self.assertFalse(self.builds.exists())


if __name__ == '__main__':
    unittest.main()
