"""Validate real source cohorts and negative controls without executing the weekly workloads."""
import csv
import importlib.util
import json
from pathlib import Path
import shutil
import tempfile
import unittest

p = Path(__file__).with_name("cohort_report.py")
s = importlib.util.spec_from_file_location("cohort_report", p)
m = importlib.util.module_from_spec(s)
s.loader.exec_module(m)


class Reports(unittest.TestCase):
    def test_fixed_frozen_rows_and_missing_root(self):
        base = m.ROOT/"audits/fixed-27/coverage-48c836e"
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            for n in ("admission.tsv", "original-roots.tsv"):
                shutil.copyfile(base/n, out/n)
            self.assertEqual(m.fixed(out)["paired_original_roots"], 34)
            roots = out/"original-roots.tsv"
            roots.write_text("\n".join(roots.read_text().splitlines()[:-1]) + "\n")
            with self.assertRaisesRegex(ValueError, "lost matched"):
                m.fixed(out)

    def test_tutorial_census_and_dropped_or_failed_program(self):
        # Exercise the live reader using actual historical source IDs and
        # dispositions, not a fabricated number of examples.
        baseline = m.tsv(m.ROOT/"audits/go-by-example/coverage-b728bb0/ledger.tsv")
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            a = [{"id":r["lesson"],"status":"admitted" if r["admission"] == "admitted" else "refused"}
                 for r in baseline]
            n = [{"id":r["id"],"status":"both-build-not-run"} for r in a if r["status"] == "admitted"]
            def write(file, rows):
                (out/file).write_text("".join(json.dumps(r)+"\n" for r in rows))
            write("admission.jsonl", a)
            write("native.jsonl", n)
            self.assertEqual(m.tutorial(out)["admission"]["admitted"], 75)
            write("native.jsonl", n[1:])
            with self.assertRaisesRegex(ValueError, "missing native"):
                m.tutorial(out)
            write("native.jsonl", n)
            a[0]["status"]="infrastructure"
            write("admission.jsonl", a)
            with self.assertRaisesRegex(ValueError, "non-compiler"):
                m.tutorial(out)


if __name__ == "__main__":
    unittest.main()
