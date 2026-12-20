import hashlib
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parent))
from release_tree import inventory


class Tree(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()/'release'
        self.folder = self.root/'public'
        self.folder.mkdir(parents=True)
        self.addCleanup(self.unlock)
        self.files = {'api': hashlib.sha256(b'api').hexdigest(),
                      'public/index.html': hashlib.sha256(b'html').hexdigest()}
        self.api = self.root/'api'
        self.page = self.folder/'index.html'
        self.api.write_bytes(b'api')
        self.page.write_bytes(b'html')
        self.api.chmod(0o555)
        self.page.chmod(0o444)

    def unlock(self):
        for p in [self.root, self.folder]:
            if p.exists() and not p.is_symlink():
                p.chmod(0o700)

    def measure(self):
        for p in [self.root, self.folder]:
            if p.exists() and not p.is_symlink():
                p.chmod(0o555)
        return inventory(self.root, self.files, {'api'})

    def test_stable(self):
        self.assertEqual(self.measure(), self.measure())

    def test_modify(self):
        self.page.chmod(0o600)
        self.page.write_bytes(b'edit')
        self.page.chmod(0o444)
        self.assertRaises(ValueError, self.measure)

    def test_writable(self):
        self.api.chmod(0o755)
        self.assertRaises(ValueError, self.measure)

    def test_missing(self):
        self.page.unlink()
        self.assertRaises(ValueError, self.measure)

    def test_extra(self):
        (self.folder/'.hidden').touch()
        self.assertRaises(ValueError, self.measure)

    def test_alias(self):
        self.page.unlink()
        self.page.symlink_to(self.api)
        self.assertRaises(ValueError, self.measure)

    def test_external_link(self):
        (self.root.parent/'other').hardlink_to(self.api)
        self.assertRaises(ValueError, self.measure)

    def test_unsafe_manifest(self):
        self.files['../other'] = 'a'*64
        self.assertRaises(ValueError, self.measure)


if __name__ == '__main__':
    unittest.main()
