"""Paired outcomes are descriptive; data must pass full receipt verification."""
import csv
import importlib.util
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

here=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location("checker",here/"check_paired.py")
checker=importlib.util.module_from_spec(spec);spec.loader.exec_module(checker)


class Effects(unittest.TestCase):
    def test_not_ratio_of_medians(self):
        q=checker.pair_effects("time",2,[(1,2),(100,150),(101,10)])
        self.assertEqual(q,dict(rounds=3,lower_after=1,tied=0,higher_after=2,
                                median_delta_per_iteration=0.5,median_after_over_before=1.5))

    def test_even_count(self):
        q=checker.pair_effects("time",1,[(1,2),(4,2)])
        self.assertEqual((q["median_after_over_before"],q["median_delta_per_iteration"]),(1.25,-0.5))

    def test_allocations_may_be_zero(self):
        q=checker.pair_effects("alloc",4,[(0,0),(4,0),(3,1)])
        self.assertEqual(q,dict(rounds=3,lower_after=2,tied=1,higher_after=0,median_delta_per_iteration=-0.5))

    def test_no_rounded_ties(self):
        n=2**59
        q=checker.pair_effects("time",1,[(n,n+1),(n+1,n),(n,n)])
        self.assertEqual((q["lower_after"],q["tied"],q["higher_after"]),(1,1,1))

    def cmd(self,*args):
        return subprocess.run([sys.executable,"-IB",str(here/"check_paired.py"),*map(str,args)],
                              text=True,stdout=subprocess.PIPE,stderr=subprocess.PIPE)

    def test_cli_legacy_four_lanes_and_json(self):
        d=here.parent/"string-range/recorded"
        p=self.cmd("--paired-effects",d)
        self.assertEqual(p.returncode,0,p.stderr)
        q=json.loads(p.stdout)
        self.assertEqual((q["schema"],q["baseline"],q["candidate"]),("paired-effects/v1","before","after"))
        r=q["receipts"][0]
        self.assertTrue(r["effects"]);self.assertEqual(r["conditions"],len(r["effects"]))
        for v in r["effects"]:self.assertEqual(v["rounds"],v["lower_after"]+v["tied"]+v["higher_after"])

    def test_no_partial_json_after_later_corruption(self):
        src=here.parent/"glob-literal"
        with tempfile.TemporaryDirectory() as t:
            bad=Path(t)/"bad";shutil.copytree(src/"recorded",bad)
            raw=bad/"raw.csv";raw.write_text(raw.read_text().splitlines()[0]+"\n")
            r=self.cmd("--paired-effects","--app-plan",src/"verification-plan.json",src/"recorded",bad)
            self.assertNotEqual(r.returncode,0);self.assertEqual(r.stdout,"")
            self.assertIn("empty or malformed CSV row",r.stderr)

    def test_numeric_result_matches_real_raw_rounds(self):
        d=here.parent/"glob-literal"
        p=self.cmd("--paired-effects","--app-plan",d/"verification-plan.json",d/"recorded")
        self.assertEqual(p.returncode,0,p.stderr)
        with (d/"recorded/raw.csv").open() as f:rows=list(csv.DictReader(f))
        out=json.loads(p.stdout)["receipts"][0]
        for effect in out["effects"]:
            key=effect["condition"];selected=[r for r in rows if all(r[a]==b for a,b in key.items())]
            values={(int(r["round"]),r["lane"]):int(r["total"]) for r in selected}
            expected=sum(values[i,"after"]<values[i,"before"] for i in range(effect["rounds"]))
            self.assertEqual(effect["lower_after"],expected)


if __name__=="__main__": unittest.main()
