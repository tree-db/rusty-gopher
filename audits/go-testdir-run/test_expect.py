#!/usr/bin/env python3
"""A clean refusal or incomplete Rust profile must never satisfy a requirement."""
import copy
from hashlib import sha256
import json
from pathlib import Path
import runpy
import unittest

here = Path(__file__).parent
checker = runpy.run_path(str(here / "expect.py"))
unmet = checker["unmet_requirements"]
expected = json.loads((here / "required-passes.json").read_bytes())

class ContractTest(unittest.TestCase):
    def setUp(self):
        names = expected["cohorts"]["cohort"]
        self.assertTrue(names, "official contract must require at least one case")
        proof = {"status": "pass", "compiled_as_rust": "proved",
                 "combined_output_equal": True, "streams_also_equal": True}
        self.report = {"selected": len(names), "results": [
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
            lambda row: row["profiles"]["release"].update(combined_output_equal=False),
            lambda row: row["profiles"]["debug"].pop("streams_also_equal"),
            lambda row: row.update(name="other.go"),
        ]
        for i, row in enumerate(self.report["results"]):
            for change in changes:
                with self.subTest(case=row["name"], change=change):
                    altered = copy.deepcopy(self.report)
                    change(altered["results"][i])
                    self.assertEqual(unmet(expected, "cohort", altered), [row["name"]])

    def test_frozen_membership_and_original_bytes(self):
        # Include switch.go even though the compiler currently declines it.
        manifest = (here / "cohort.json").read_bytes()
        cases = json.loads(manifest)["cases"]
        rows = [{"name": c["name"], "role": "selected", "official": "pass",
                 "source_sha256": c["sha256"], "status": "translator_refused",
                 "official_output_sha256": c["output_sha256"] or sha256(b"").hexdigest()}
                for c in cases if c["role"] == "selected"]
        report = {"results": rows, "selected": len(rows), "counts": {"translator_refused": len(rows)},
                  "manifest_sha256": sha256(manifest).hexdigest(),
                  "unexecuted_holdout": [c["name"] for c in cases if c["role"] == "holdout"]}
        check = checker["check_manifest"]
        check(manifest, report)
        def omit(r):
            r["results"] = [row for row in r["results"] if row["name"] != "switch.go"]
            r["selected"] -= 1
            r["counts"]["translator_refused"] -= 1
        for change in (omit,
                       lambda r: r["results"][0].update(name=r["unexecuted_holdout"][0]),
                       lambda r: r["results"][0].update(name=r["results"][1]["name"]),
                       lambda r: r["unexecuted_holdout"].pop(),
                       lambda r: r["results"][0].update(source_sha256="wrong"),
                       lambda r: r["results"][0].update(official_output_sha256="wrong"),
                       lambda r: r["counts"].update(translator_refused=0),
                       lambda r: r.update(manifest_sha256="wrong")):
            with self.subTest(change=change):
                altered = copy.deepcopy(report)
                change(altered)
                with self.assertRaises(ValueError):
                    check(manifest, altered)

    def test_nonempty_official_control_is_required(self):
        name = "helloworld.go"
        self.assertIn(name, expected["cohorts"]["supplement"])
        manifest = json.loads((here / "supplement.json").read_bytes())
        case, = (c for c in manifest["cases"] if c["name"] == name)
        self.assertEqual(case["role"], "selected")
        self.assertTrue(case["output_sha256"])
        self.assertNotEqual(case["output_sha256"], sha256(b"").hexdigest())

    def test_malformed_report_or_expectation_refuses(self):
        self.report["selected"] += 1
        with self.assertRaises(ValueError):
            unmet(expected, "cohort", self.report)
        with self.assertRaises(ValueError):
            unmet({"schema": "unsupported"}, "cohort", self.report)

if __name__ == "__main__":
    unittest.main()
