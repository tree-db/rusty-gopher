"""Exercise the discovery boundary and negative controls for the native test counter."""
import importlib.util
from pathlib import Path
import unittest

p = Path(__file__).with_name("check.py")
spec = importlib.util.spec_from_file_location("rg_ci", p)
ci = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ci)


class Harness(unittest.TestCase):
    def test_packages(self):
        self.assertEqual(ci.packages(["main.go", "lexer/tokens.go", "internal/ir/x_test.go",
                         "tooling/new/tool.go", "fixtures/invalid.go", "oracle/no.go",
                         "example/testdata/input.go", "x/vendor/mod/x.go", "README.md"]),
                         [".", "./internal/ir", "./lexer", "./tooling/new"])

    def test_roots(self):
        self.assertEqual(ci.rust_names(b"test a::test_my_value ... ok\n"), {"testmyvalue"})
        self.assertEqual(ci.rust_names(b"test a::g_TestMyValue ... ok\n"), {"testmyvalue"})
        with self.assertRaises(RuntimeError):
            ci.rust_names(b"test a::test_my_value ... ok\ntest b::g_TestMyValue ... ok\n")
        with self.assertRaises(RuntimeError):
            ci.rust_names(b"test a ... ignored\n")


if __name__ == "__main__":
    unittest.main()
