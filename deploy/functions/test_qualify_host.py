"""Deterministic host preflight matrix. No actual device, guest or credential access."""
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import json
import stat
from types import SimpleNamespace
import unittest
from unittest.mock import patch


class HostGate(unittest.TestCase):
    def evaluate(self, machine, api=12):
        program = Path(__file__).with_name('qualify-host.sh').read_text().split("<<'PY'\n", 1)[1].rsplit('\nPY', 1)[0]
        records = {
            '/etc/machine-id': b'synthetic',
            '/proc/cpuinfo': 'flags : vmx',
            '/sys/fs/cgroup/cgroup.controllers': 'cpu memory pids',
        }

        def read(path, *args, **kwargs):
            from io import BytesIO
            value = records[path]
            return BytesIO(value) if isinstance(value, bytes) else StringIO(value)

        out = StringIO()
        with (patch('platform.system', return_value='Linux'),
              patch('platform.machine', return_value=machine),
              patch('builtins.open', side_effect=read),
              patch('os.open', return_value=17),
              patch('os.fstat', return_value=SimpleNamespace(st_mode=stat.S_IFCHR)),
              patch('os.close'),
              patch('fcntl.ioctl', return_value=api),
              patch('shutil.which', return_value='/fixture'),
              redirect_stdout(out), self.assertRaises(SystemExit) as exit):
            exec(program, {})
        report = json.loads(out.getvalue())
        self.assertFalse(report['guest_started'])
        self.assertEqual(report['qualification'], 'NOT_QUALIFIED')
        return exit.exception.code

    def test_target(self):
        self.assertEqual(self.evaluate('x86_64'), 0)
        self.assertEqual(self.evaluate('x86_64', 11), 3)

    def test_non_target(self):
        self.assertEqual(self.evaluate('aarch64'), 3)
        self.assertEqual(self.evaluate('unknown'), 3)


if __name__ == '__main__':
    unittest.main()
