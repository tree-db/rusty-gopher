#!/usr/bin/env python3
"""Fail-closed controls using the frozen replay verifier and real stock sources."""
import argparse
from pathlib import Path
import runpy
import shutil
import tempfile
import unittest

runner = runpy.run_path(str(Path(__file__).with_name("replay.py")))


class ReplayControls(unittest.TestCase):
    def test_loader_diagnostics_are_not_compiler_refusals(self):
        for code in ("go-build", "go-source", "go-types"):
            with self.subTest(code=code):
                status, info = runner["diagnose"](
                    2, '{"code":"' + code + '","detail":"synthetic loader failure"}', False, False
                )
                self.assertEqual(status, "source-load-or-typecheck")
                self.assertEqual(info["code"], code)
        status, _ = runner["diagnose"](
            2, '{"code":"unsupported","detail":"synthetic unsupported source"}', False, False
        )
        self.assertEqual(status, "compiler-refusal")

    def test_reject_modified_go_test_inventory(self):
        verify = runner["verify_stock"]
        packages = [
            line.split("\t")[0]
            for line in (runner["COHORTS"] / "stock.tsv").read_text().splitlines()
        ]
        with tempfile.TemporaryDirectory() as temp:
            source = Path(temp)
            for pkg in sorted(set(packages) | set(runner["STOCK_DEPENDENCIES"].values())):
                shutil.copytree(self.stock_root / pkg, source / pkg)
            self.assertEqual(verify(source, packages), 135)
            original = source / "encoding/ascii85/ascii85_test.go"
            content = original.read_bytes()
            original.write_bytes(content + b"// harmless local change to an original test\n")
            with self.assertRaisesRegex(ValueError, "digest mismatch: encoding/ascii85/ascii85_test.go"):
                verify(source, packages)
            original.unlink()
            with self.assertRaisesRegex(ValueError, "missing frozen stock source: encoding/ascii85/ascii85_test.go"):
                verify(source, packages)
            original.write_bytes(content)
            extra = original.with_name("extra_test.go")
            extra.write_text("package ascii85\n")
            with self.assertRaisesRegex(ValueError, "unexpected stock source: encoding/ascii85/extra_test.go"):
                verify(source, packages)
            extra.unlink()
            original.unlink()
            original.symlink_to(self.stock_root / "encoding/ascii85/ascii85_test.go")
            with self.assertRaisesRegex(ValueError, "non-regular stock source path: encoding/ascii85/ascii85_test.go"):
                verify(source, packages)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--stock-root", type=Path, required=True, help="Go 1.26.3 GOROOT/src")
    args = parser.parse_args()
    ReplayControls.stock_root = args.stock_root.resolve(strict=True)
    unittest.main(argv=[__file__])
