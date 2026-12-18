import csv
import importlib.util
import json
from pathlib import Path
import shutil
import tempfile
import unittest

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("check_paired",HERE / "check_paired.py")
check = importlib.util.module_from_spec(spec)
spec.loader.exec_module(check)


class TestAudit(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.receipt = Path(self.temp.name)
        originals = HERE.parent / "pgio-append/recorded"
        for name in ("environment.json", "summary.csv", "raw.csv"):
            shutil.copyfile(originals/name, self.receipt/name)

    def mutate(self, name, fn):
        path = self.receipt/name
        with path.open(newline="") as f:
            rd = csv.DictReader(f)
            cols, rows = rd.fieldnames, list(rd)
        fn(rows)
        with path.open("w", newline="") as f:
            wr = csv.DictWriter(f,fieldnames=cols,lineterminator="\n")
            wr.writeheader()
            wr.writerows(rows)

    def rejects(self, msg):
        with self.assertRaisesRegex(ValueError, msg):
            check.audit(self.receipt)

    def test_real_receipt(self):
        self.assertEqual(check.audit(self.receipt), (24,360))

    def test_missing_process(self):
        self.mutate("raw.csv", lambda r: r.pop(4))
        self.rejects("missing raw samples")

    def test_repeated_process(self):
        self.mutate("raw.csv", lambda r: r.append(r[0]))
        self.rejects("duplicate")

    def test_wrong_iteration_count(self):
        self.mutate("raw.csv", lambda r: r[0].update(ops="999"))
        self.rejects("iterations disagree")

    def test_divergent_checksum(self):
        self.mutate("raw.csv", lambda r: r[0].update(checksum="0"))
        self.rejects("checksum disagreement")

    def test_wrong_order(self):
        self.mutate("raw.csv", lambda r: r[0].update(position="1"))
        self.rejects("lane order")

    def test_forged_median(self):
        self.mutate("summary.csv",lambda r: r[0].update(before="0.001"))
        self.rejects("raw samples say")

    def test_changed_raw_central_samples(self):
        def change(rows):
            for r in rows:
                if all(r[k]==v for k,v in dict(mode="time",width="2",batch="1",capacity="2",lane="before").items()):
                    r["total"] = str(2*int(r["total"]))
        self.mutate("raw.csv", change)
        self.rejects("raw samples say")

    def test_drop_entire_condition_from_both(self):
        def drop(rows):
            rows[:] = [r for r in rows if not(r["mode"]=="time" and r["width"]=="2" and r["batch"]=="1" and r["capacity"]=="2")]
        self.mutate("raw.csv",drop)
        self.mutate("summary.csv",drop)
        self.rejects("missing entire raw condition")

    def test_forged_metadata(self):
        p=self.receipt/"environment.json"
        m=json.loads(p.read_text())
        m["compiler_sha256"]["after"]="not-a-hash"
        p.write_text(json.dumps(m))
        self.rejects("compiler hashes")


if __name__=="__main__":
    unittest.main()
