#!/usr/bin/env python3
"""A clean refusal or incomplete Rust profile must never satisfy a requirement."""
import copy
import json
from pathlib import Path
import runpy
import unittest

here = Path(__file__).parent
unmet = runpy.run_path(str(here / "expect.py"))["unmet_requirements"]
expected = json.loads((here / "required-passes.json").read_bytes())

class ContractTest(unittest.TestCase):
    def setUp(self):
        names = ["for.go", "if.go", "func.go"]
        proof = {"status": "pass", "compiled_as_rust": "proved"}
        self.report = {"selected": 3, "results": [
            {"name": name, "role": "selected", "status": "pass",
             "profiles": {"debug": dict(proof), "release": dict(proof)}} for name in names]}

    def test_both_profiles_must_prove_every_pinned_case(self):
        self.assertEqual(unmet(expected, "cohort", self.report), [])
        changes = [
            lambda row: row.update(status="translator_refused"),
            lambda row: row.update(role="holdout"),
            lambda row: row["profiles"].pop("release"),
            lambda row: row["profiles"]["debug"].update(status="rust_split_output_mismatch"),
            lambda row: row["profiles"]["release"].update(compiled_as_rust="unproven"),
            lambda row: row.update(name="other.go"),
        ]
        for change in changes:
            with self.subTest(change=change):
                altered = copy.deepcopy(self.report)
                change(altered["results"][0])
                self.assertEqual(unmet(expected, "cohort", altered), ["for.go"])

    def test_malformed_report_or_expectation_refuses(self):
        self.report["selected"] += 1
        with self.assertRaises(ValueError):
            unmet(expected, "cohort", self.report)
        with self.assertRaises(ValueError):
            unmet({"schema": "unsupported"}, "cohort", self.report)

if __name__ == "__main__":
    unittest.main()
