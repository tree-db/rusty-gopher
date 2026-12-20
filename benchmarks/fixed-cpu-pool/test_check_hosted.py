#!/usr/bin/env python3
"""Regression controls for verifying recorded hosted timing summaries."""
import json
from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent
ARCHIVE = HERE/"recorded/hosted-50555367240"
CHECKER = runpy.run_path(str(HERE/"check_hosted.py"))


class TimingSummary(unittest.TestCase):
    def setUp(self):
        self.data = json.loads((ARCHIVE/"inputs.json").read_text())
        self.summary = json.loads((ARCHIVE/"summary.json").read_text())
        key = CHECKER["IDENTITY"]
        self.raw = list(CHECKER["rows"](ARCHIVE/"raw.tsv", key+["sample", "ns"]))
        self.equality = list(CHECKER["rows"](
            ARCHIVE/"equality.tsv", key+["matched_iterations", "observed_indexed_values_sha256"]))

    def verify(self):
        return CHECKER["check"](self.data, self.raw, self.equality, self.summary)

    def test_published_one_core_receipt(self):
        self.assertEqual(self.verify(), (48, 144))

    def test_plausible_positive_ratio_is_not_enough(self):
        self.summary["fine/one"]["reused_rust_over_go_paired"] *= 1.001
        with self.assertRaisesRegex(RuntimeError, "summary does not match raw timings"):
            self.verify()

    def test_ratio_of_aggregate_medians_is_not_paired(self):
        row = self.summary["fine/one"]
        wrong = row["rust_fresh_ns"] / row["go_fresh_ns"]
        self.assertNotEqual(wrong, row["fresh_rust_over_go_paired"])
        row["fresh_rust_over_go_paired"] = wrong
        with self.assertRaisesRegex(RuntimeError, "summary does not match raw timings"):
            self.verify()

    def test_swapped_language_arm_rejected(self):
        row = self.summary["idle/one"]
        self.assertNotEqual(row["go_fresh_ns"], row["rust_fresh_ns"])
        row["go_fresh_ns"], row["rust_fresh_ns"] = row["rust_fresh_ns"], row["go_fresh_ns"]
        with self.assertRaisesRegex(RuntimeError, "summary does not match raw timings"):
            self.verify()

    def test_complete_rounds_can_still_lack_cross_round_counterbalance(self):
        first = { (row["language"], row["protocol"]): row["order"] for row in self.raw
                  if row["case"] == "fine" and row["round"] == "0" }
        self.assertEqual(len(set(first.values())), 4)
        # Keep the exact round/arm/sample matrix and equality receipts, but
        # repeat the complete first-round permutation every time.
        for row in self.raw+self.equality:
            if row["case"] == "fine":
                row["order"] = first[row["language"],row["protocol"]]
        with self.assertRaisesRegex(RuntimeError, "not counterbalanced across rounds"):
            self.verify()

    def test_idle_workload_cannot_claim_the_fine_label(self):
        self.data["expected_indexed_values"]["fine"] = []
        for mode in ("fresh", "reused"):
            self.data["builds"][f"fine-{mode}"] = self.data["builds"][f"idle-{mode}"].copy()
        zero_digest = self.data["builds"]["idle-fresh"]["indexed_values_sha256"]
        for row in self.equality:
            if row["case"] == "fine":
                row["observed_indexed_values_sha256"] = zero_digest
        with self.assertRaisesRegex(RuntimeError, "unexpected indexed workload length"):
            self.verify()
        self.data["cases_jobs_per_epoch_and_recurrence_steps"]["fine"] = [0,0]
        with self.assertRaisesRegex(RuntimeError, "wrong hosted workload dimensions"):
            self.verify()

    def test_both_lifetime_builds_require_the_correct_dimensions_and_digest(self):
        self.data["builds"]["fine-reused"]["indexed_values_sha256"] = self.data["builds"]["idle-reused"]["indexed_values_sha256"]
        with self.assertRaisesRegex(RuntimeError, "bad build lifetime dimensions or indexed workload digest"):
            self.verify()
        self.data["builds"]["fine-reused"]["indexed_values_sha256"] = self.data["builds"]["fine-fresh"]["indexed_values_sha256"]
        self.data["builds"]["fine-fresh"]["worker_pool_starts_per_sample"] = 1
        with self.assertRaisesRegex(RuntimeError, "bad build lifetime dimensions or indexed workload digest"):
            self.verify()

    def test_four_core_results_are_recomputed_separately(self):
        self.data["cpu_masks"] = {"one":"1", "four":"1,2,3,4"}
        self.data["four_core_skip_reason"] = None
        self.data["topology"] = [dict(cpu=i, socket=0, core_id=i) for i in range(1,5)]
        self.data["cpu_quota"] = dict(status="verified-unlimited",
                                     cpu_max_levels=[], visible_levels_expected=1,
                                     root_cpu_max_not_applicable=True,
                                     effective_visible_cores=None)
        self.raw += [dict(row, cores="four", ns=str(2*int(row["ns"]))) for row in self.raw]
        self.equality += [dict(row, cores="four") for row in self.equality]
        for case, row in tuple(self.summary.items()):
            self.summary[case.replace("/one", "/four")] = {
                metric:2*value if metric.endswith("_ns") else value
                for metric,value in row.items()
            }
        self.assertEqual(self.verify(), (96, 288))

        # Both scopes continue to have the expected keys and positive values.
        one, four = self.summary["coarse/one"], self.summary["coarse/four"]
        self.summary["coarse/one"], self.summary["coarse/four"] = four, one
        with self.assertRaisesRegex(RuntimeError, "summary does not match raw timings"):
            self.verify()


if __name__ == "__main__":
    unittest.main()
