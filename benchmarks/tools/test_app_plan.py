import csv, importlib.util, json, shutil, subprocess, sys, tempfile, unittest
from pathlib import Path

HERE=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location("check_paired",HERE/"check_paired.py")
c=importlib.util.module_from_spec(spec);spec.loader.exec_module(c)

class TestAppPlan(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.r=Path(self.tmp.name)/"receipt";self.src=HERE.parent/"glob-literal"
        shutil.copytree(self.src/"recorded",self.r)
        self.p=c.load_app_plan(self.src/"verification-plan.json")
    def test_real_independent_grid(self):
        self.assertEqual(c.audit(self.r,plan=self.p),(12,270))
    def test_incompatible_options(self):
        with self.assertRaisesRegex(ValueError,"one plan mode"):c.audit(self.r,initial=True,plan=self.p)
    def test_wrong_source(self):
        self.p["source_manifest"]="0"*64
        with self.assertRaisesRegex(ValueError,"source manifest"):c.audit(self.r,plan=self.p)
    def test_forged_count(self):
        self.p["count_calls"]-=1
        with self.assertRaisesRegex(ValueError,"iterations disagree"):c.audit(self.r,plan=self.p)
    def test_scaled_false_is_fixed(self):
        m={"manifests":{self.p["app"]:self.p["source_manifest"]},"scale":0.5}
        self.p["scaled_time"]=False
        self.assertEqual(c.app_grid(self.p,m)[("glob","mixed","time")],("time",180000))
        self.p["scaled_time"]=True
        self.assertEqual(c.app_grid(self.p,m)[("glob","mixed","time")],("time",90000))
    def test_missing_from_both(self):
        for f in ("raw.csv","summary.csv"):
            path=self.r/f
            with path.open(newline="") as h:
                rd=csv.DictReader(h); cols=rd.fieldnames;rows=[r for r in rd if r["case"]!="mixed"]
            with path.open("w",newline="") as h:
                wr=csv.DictWriter(h,fieldnames=cols);wr.writeheader();wr.writerows(rows)
        with self.assertRaisesRegex(ValueError,"missing entire raw condition"):c.audit(self.r,plan=self.p)
    def test_explicit_non_object_plans_cannot_fall_back_to_legacy(self):
        # A valid legacy receipt would pass if JSON null were confused with
        # the absence of --app-plan; exercise the actual CLI, not just parsing.
        receipt=HERE.parent/"pgio-append"/"recorded"
        cli=[sys.executable,"-IB",str(HERE/"check_paired.py")]
        self.assertEqual(subprocess.run([*cli,str(receipt)],capture_output=True).returncode,0)
        invalid=Path(self.tmp.name)/"invalid.json"
        for value in (None,[],True,False,0,2.5,""):
            with self.subTest(value=value):
                invalid.write_text(json.dumps(value))
                r=subprocess.run([*cli,"--app-plan",str(invalid),str(receipt)],capture_output=True,text=True)
                self.assertNotEqual(r.returncode,0)
                self.assertIn("must be a JSON object",r.stderr)
                self.assertNotIn("verified",r.stdout)
    def test_duplicate_json_key(self):
        p=Path(self.tmp.name)/"bad.json";p.write_text('{"cases":{"x":1,"x":2}}')
        with self.assertRaisesRegex(ValueError,"repeated plan key"):c.load_app_plan(p)
if __name__=="__main__":unittest.main()
