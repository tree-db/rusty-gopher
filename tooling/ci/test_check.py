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
        self.assertEqual(
            ci.packages(["cli.go", "internal/compiler/main.go",
                         "internal/compiler/test_byte_capacity_test.go", "licenses/go1263.go",
                         "lexer/tokens.go", "tooling/new/tool.go", "fixtures/invalid.go",
                         "oracle/no.go", "tooling/ci/testdata/private-main/main_test.go",
                         "x/vendor/mod/x.go", "README.md"]),
            [".", "./internal/compiler", "./lexer", "./licenses", "./tooling/new"],
        )

    def test_roots(self):
        self.assertEqual(ci.rust_names(b"test a::test_my_value ... ok\n"), {"testmyvalue"})
        self.assertEqual(ci.rust_names(b"test a::g_TestMyValue ... ok\n"), {"testmyvalue"})
        with self.assertRaises(RuntimeError):
            ci.rust_names(b"test a::test_my_value ... ok\ntest b::g_TestMyValue ... ok\n")
        with self.assertRaises(RuntimeError):
            ci.rust_names(b"test a ... ignored\n")


# Keep these in the already-required differential harness step.
root_spec = importlib.util.spec_from_file_location("rg_core_go_root_tests", p.with_name("test_core_go_roots.py"))
root_tests = importlib.util.module_from_spec(root_spec)
root_spec.loader.exec_module(root_tests)
CoreGoRootChecks = root_tests.Check
CoreGoRootIntegrationBoundary = root_tests.IntegrationBoundary


if __name__ == "__main__":
    unittest.main()
