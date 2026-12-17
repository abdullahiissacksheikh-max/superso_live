"""Synthetic filesystem fixtures only; never accesses providers, secrets, or product data."""
import importlib.util
import tempfile
import subprocess
import sys
import json
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location('check_docs', Path(__file__).parents[1] / 'check-docs.py')
checker = importlib.util.module_from_spec(spec)
spec.loader.exec_module(checker)


class DocumentationChecks(unittest.TestCase):
    def setUp(self):
        scratch = checker.ROOT / '.run/ops-readiness/docs-fixtures'
        scratch.mkdir(parents=True, exist_ok=True)
        self.temp = tempfile.TemporaryDirectory(prefix='fixture-', dir=scratch)
        self.root = Path(self.temp.name)
        for name in checker.PROTECTED:
            self.write(name, '# Document\n')
        self.write('PROJECT_INDEX.md', '# Index\n' + '\n'.join(f'[document]({p})' for p in sorted(checker.PROTECTED)))
        self.write('work/TASK_REGISTRY.md', '# Registry\n| FIN-01 | Task | pending | [record](tasks/FIN-01.md) |\n')
        self.write('work/tasks/FIN-01.md', '# FIN-01\n- Status: pending\n')
        self.write('work/initiatives/TEST/STATUS.md', '# Tasks\n| FIN-01 | Task | pending | [record](../../tasks/FIN-01.md) |\n')
    def tearDown(self):
        self.temp.cleanup()
    def write(self, name, text):
        p = self.root / name; p.parent.mkdir(parents=True, exist_ok=True); p.write_text(text)
    def kinds(self):
        return [x['kind'] for x in checker.check(self.root)['errors']]
    def test_valid_layout(self):
        self.assertEqual(self.kinds(), [])
    def test_automation_task_status_is_strict(self):
        with (self.root / 'work/TASK_REGISTRY.md').open('a') as stream:
            stream.write('\n| AUTO-01 | Automation | pending | [record](tasks/AUTO-01.md) |\n')
        self.write('work/tasks/AUTO-01.md', '# Automation\n- Status: done\n')
        self.assertIn('task-status-mismatch', self.kinds())
    def test_automation_initiative_status_is_strict(self):
        with (self.root / 'work/TASK_REGISTRY.md').open('a') as stream:
            stream.write('\n| AUTO-01 | Automation | pending | [record](tasks/AUTO-01.md) |\n')
        self.write('work/tasks/AUTO-01.md', '# Automation\n- Status: pending\n')
        self.write('work/initiatives/TEST/STATUS.md', '| AUTO-01 | Automation | done |')
        self.assertIn('initiative-status-mismatch', self.kinds())
    def test_missing_protected(self):
        (self.root / 'AGENTS.md').unlink()
        self.assertIn('missing-protected', self.kinds())
    def test_unexpected_root_markdown(self):
        self.write('FINAL_FINAL_REPORT.md', '# Surprise\n')
        self.assertIn('unexpected-root-markdown', self.kinds())
    def test_uppercase_markdown_extension_is_also_checked(self):
        self.write('UNEXPECTED.MD', '# Unexpected')
        self.assertIn('unexpected-root-markdown', self.kinds())
    def test_broken_link(self):
        self.write('docs/engineering/test.md', '[broken](missing.md)')
        self.assertIn('broken-link', self.kinds())
    def test_broken_anchor(self):
        self.write('docs/engineering/test.md', '# Existing\n[broken](#missing)')
        self.assertIn('broken-anchor', self.kinds())
    def test_inconsistent_task_record(self):
        self.write('work/tasks/FIN-01.md', '# Task\n- Status: done\n')
        self.assertIn('task-status-mismatch', self.kinds())
    def test_inconsistent_initiative(self):
        self.write('work/initiatives/TEST/STATUS.md', '| FIN-01 | Task | done |')
        self.assertIn('initiative-status-mismatch', self.kinds())
    def test_fenced_examples_are_not_links(self):
        self.write('docs/engineering/test.md', '```md\n[example](missing.md)\n```\n')
        self.assertEqual(self.kinds(), [])
    def test_duplicate_anchors_and_reference_links(self):
        self.write('docs/engineering/test.md', '# Heading\n# Heading\n[a](#heading-1)\n[b][ref]\n[ref]: #heading\n')
        self.assertEqual(self.kinds(), [])
    def test_duplicate_canonical_claim(self):
        for n in ['a', 'b']:
            self.write(f'docs/{n}.md', '# Subject\nCanonical subject: Same thing\n')
        self.assertIn('duplicate-canonical-claim', self.kinds())
    def test_outside_links_are_reported_without_reading(self):
        self.write('docs/test.md', '[outside](../../../external.md)')
        self.assertIn('outside-repository-link', self.kinds())
    def test_symlink_document_is_not_read(self):
        (self.root / 'docs/engineering/linked.md').symlink_to('/definitely-not-read')
        self.assertEqual(self.kinds(), [])
    def test_cli_exit_status_and_read_only_behavior(self):
        script = Path(__file__).parents[1] / 'check-docs.py'
        before = {p.relative_to(self.root): p.read_bytes() for p in self.root.rglob('*.md')}
        result = subprocess.run([sys.executable, '-B', str(script), '--root', str(self.root)], capture_output=True, text=True, timeout=10)
        self.assertEqual(result.returncode, 0, result.stdout)
        self.assertEqual(json.loads(result.stdout)['errors'], [])
        after = {p.relative_to(self.root): p.read_bytes() for p in self.root.rglob('*.md')}
        self.assertEqual(before, after)
        self.write('UNEXPECTED.md', '# Bad root location')
        result = subprocess.run([sys.executable, '-B', str(script), '--root', str(self.root)], capture_output=True, text=True, timeout=10)
        self.assertEqual(result.returncode, 1)
        self.assertTrue(any(x['kind'] == 'unexpected-root-markdown' for x in json.loads(result.stdout)['errors']))
    def test_retired_root_mission_path_is_not_allowed(self):
        self.write('SUPERSO_AUTH_VNEXT_CODEX_MISSION.md', '# Obsolete root location')
        self.assertIn('unexpected-root-markdown', self.kinds())
    def test_archive_discoverability(self):
        self.write('docs/archive/past.md', '# Past\n')
        self.assertIn('undiscoverable-archive', self.kinds())
        with (self.root / 'PROJECT_INDEX.md').open('a') as stream:
            stream.write('\n[Past](docs/archive/past.md)\n')
        self.assertEqual(self.kinds(), [])


if __name__ == '__main__':
    unittest.main()
