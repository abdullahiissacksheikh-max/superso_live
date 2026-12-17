"""Only the inert argument parser is exercised, never guest init or a mount."""
from pathlib import Path
import subprocess
import unittest


class GuestKernelArguments(unittest.TestCase):
    def test_parser(self):
        source = Path(__file__).with_name("init.sh").read_text()
        parser = source.split("mount -t proc proc /proc\n")[1].split("mount -t devtmpfs")[0]
        self.assertIn("for arg in $(cat /proc/cmdline); do", parser)
        self.assertNotIn("mount ", parser)
        script = "set -efu\n" + parser.replace("$(cat /proc/cmdline)", '"$@"') + "\nexit 0\n"

        def run(args, accept):
            result = subprocess.run(["/bin/sh", "-c", script, "check", "ro", *args], env={})
            self.assertEqual(result.returncode == 0, accept, args)

        for role in ("execution", "readiness", "build"):
            args = ["superso.pool="+role, "superso.tmp_mib=64",
                    "superso.pids="+("128" if role == "build" else "64"),
                    "superso.scratch_mib="+("1024" if role == "build" else "0")]
            run(args, True)
            for i, value in enumerate(args):
                name = value.split("=")[0]
                run(args[:i] + args[i+1:], False)
                for bad in (name, name+"=", value):
                    run([bad]+args, False)
                    run(args+[bad], False)
                run(args[:i]+[name+"=invalid"]+args[i+1:], False)


if __name__ == "__main__":
    unittest.main()
