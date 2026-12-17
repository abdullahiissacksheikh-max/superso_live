import hashlib
import json
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from dart_candidate import freeze


class CandidateFreezeTest(unittest.TestCase):
    def test_consumer_uses_immutable_copy(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            source = root / 'source'
            (source / 'lib').mkdir(parents=True)
            (source / 'pubspec.yaml').write_text('name: fixture')
            model = source / 'lib/model.dart'
            model.write_text('class Before {}')
            target = root / 'package'
            fingerprint = freeze(source, target)
            model.write_text('class After {}')
            data = (target / 'lib/model.dart').read_bytes()
            self.assertEqual(b'class Before {}', data)
            manifest = {'lib/model.dart': hashlib.sha256(data).hexdigest()}
            inventory = json.dumps(manifest, sort_keys=True, separators=(',', ':')).encode()
            self.assertEqual(hashlib.sha256(inventory).hexdigest(), fingerprint['lib_sha256'])
            self.assertEqual(1, fingerprint['lib_files'])
            self.assertEqual(hashlib.sha256((target / 'pubspec.yaml').read_bytes()).hexdigest(),
                             fingerprint['pubspec_sha256'])
