import unittest

from build_version import derive


class BuildVersionTests(unittest.TestCase):
    def test_exact_release(self):
        self.assertEqual(derive("v0.28.0-0-g123abc"), "v0.28.0")

    def test_fork_revision(self):
        self.assertEqual(derive("v0.28.0-67-g123abc"), "v0.28.0+gsa.67.g123abc")

    def test_invalid_or_missing_ancestry(self):
        for description in ("", "123abc", "v0.28.0-rc1-2-g123abc", "v0.28.0-1-ginvalid"):
            with self.subTest(description=description), self.assertRaises(ValueError):
                derive(description)


if __name__ == "__main__":
    unittest.main()
