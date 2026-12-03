import tempfile
import unittest
from pathlib import Path

from combine_envrc import combine


class CombineTests(unittest.TestCase):
    def test_merge_deduplicate_and_no_stale_values(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / ".envrc.providers.logingov").write_text('export OBOT_SERVER_PROVIDER_REGISTRIES="/obot-providers/providers"\n')
            (root / ".envrc.providers.encryption").write_text('export OBOT_SERVER_VERSIONS="github.com/example/encryption=123abc,"\n')
            combine(root)
            first = (root / ".envrc.providers").read_text()
            combine(root)
            self.assertEqual(first, (root / ".envrc.providers").read_text())
            self.assertIn('REGISTRIES="/obot-providers/providers"', first)

    def test_reject_untrusted_assignments_before_output(self):
        for content in ('export OTHER="value"', 'export OBOT_SERVER_VERSIONS="$(touch /tmp/never)"',
                        'export OBOT_SERVER_PROVIDER_REGISTRIES="/obot-providers/../escape"',
                        'export OBOT_SERVER_VERSIONS="bad"',
                        'export OBOT_SERVER_VERSIONS="a=b"\nexport OBOT_SERVER_VERSIONS="c=d"'):
            with self.subTest(content=content), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                (root / ".envrc.input").write_text(content)
                with self.assertRaises(ValueError):
                    combine(root)
                self.assertFalse((root / ".envrc.providers").exists())

    def test_reject_missing_and_symlinked_metadata(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            with self.assertRaises(ValueError):
                combine(root)
            (root / ".envrc.input").symlink_to(root / "missing")
            with self.assertRaises(ValueError):
                combine(root)


if __name__ == "__main__":
    unittest.main()
