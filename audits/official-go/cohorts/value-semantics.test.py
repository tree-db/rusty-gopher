#!/usr/bin/env python3
"""An otherwise green report cannot pass with missing or false output parity."""
from copy import deepcopy
import json
from pathlib import Path
from runpy import run_path
import unittest

HERE = Path(__file__).resolve().parent
check = run_path(str(HERE / "value-semantics.check.py"))["check"]


class ValueSemanticsReceiptTests(unittest.TestCase):
    def test_missing_or_false_parity(self):
        original = json.loads((HERE / "value-semantics.function-values.recorded.json").read_bytes())
        def verify(report):
            check("function-values", report, original["compiler_sha256"], original["compiler_source_revision"])
        verify(original)
        for profile in ("debug", "release"):
            for key in ("combined_output_equal", "streams_also_equal"):
                for remove in (False, True):
                    with self.subTest(profile=profile, key=key, removed=remove):
                        report = deepcopy(original)
                        row = next(r for r in report["results"] if r["name"] == "func6.go")
                        if remove:
                            del row["profiles"][profile][key]
                        else:
                            row["profiles"][profile][key] = False
                        with self.assertRaisesRegex(ValueError, "native Rust execution or output parity"):
                            verify(report)


if __name__ == "__main__":
    unittest.main()
