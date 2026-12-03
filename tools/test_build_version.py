import os
from pathlib import Path
import subprocess
import tempfile
import unittest


def derive(description):
    # Stub only git describe; execute the actual shell helper without Python in PATH.
    with tempfile.TemporaryDirectory() as directory:
        git = Path(directory) / 'git'
        git.write_text('#!/bin/sh\nprintf "%s\\n" "$TEST_DESCRIPTION"\n')
        git.chmod(0o755)
        env = {**os.environ, 'PATH': directory + ':/usr/bin:/bin', 'TEST_DESCRIPTION': description}
        result = subprocess.run(['sh', str(Path(__file__).with_name('build-version.sh'))], env=env, text=True, capture_output=True)
        if result.returncode:
            raise ValueError(result.stderr)
        return result.stdout.strip()


class BuildVersionTests(unittest.TestCase):
    def test_repository_without_tags_fails(self):
        with tempfile.TemporaryDirectory() as directory:
            subprocess.run(['git', 'init', '--quiet', directory], check=True)
            result = subprocess.run(
                ['sh', str(Path(__file__).with_name('build-version.sh').resolve())],
                cwd=directory, capture_output=True, text=True,
            )
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(result.stdout, '')

    def test_exact_release(self):
        self.assertEqual(derive("v0.28.0-0-g123abc"), "v0.28.0")

    def test_fork_revision(self):
        self.assertEqual(derive("v0.28.0-67-g123abc"), "v0.28.0+gsa.67.g123abc")

    def test_gsa_prerelease(self):
        self.assertEqual(derive("v0.28.0-gsa.1-0-g123abc"), "v0.28.0-gsa.1")
        self.assertEqual(derive("v0.28.0-gsa.1-2-g123abc"), "v0.28.0-gsa.1+gsa.2.g123abc")

    def test_invalid_or_missing_ancestry(self):
        for description in ("", "123abc", "v0.28.0-rc1-2-g123abc", "v0.28.0-1-ginvalid"):
            with self.subTest(description=description), self.assertRaises(ValueError):
                derive(description)


if __name__ == "__main__":
    unittest.main()
