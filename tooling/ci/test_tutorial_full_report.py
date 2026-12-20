import copy
import importlib.util
from pathlib import Path
import hashlib
import subprocess
import sys
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("tutorial_full_report", Path(__file__).with_name("tutorial_full_report.py"))
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)

class Report(unittest.TestCase):
    def setUp(self):
        self.index = mod.U.read_frozen_index(mod.U.INDEX.read_bytes())
        name, _, _ = mod.U.source_index(self.index)["hello-world"]
        # Synthetic protocol control; never turn validation fixtures into a receipt.
        raw = b"hello-world synthetic source fixture"
        blob = mod.U.git_blob_id(raw)
        self.index = [
            {"path": name, "sha": blob, "size": len(raw)} if row["path"] == name else row
            for row in self.index
        ]
        self.old = {"commit":"a"*40,"tree":"b"*40,"compiler_sha256":"c"*64}
        self.now = {"commit":"d"*40,"tree":"e"*40,"compiler_sha256":"f"*64}
        def stream(data):
            return {"hex":data.hex(),"sha256":hashlib.sha256(data).hexdigest()}
        self.bundle = {"schema":mod.U.SCHEMA,
                       "provenance":{**self.old,"upstream":mod.U.PIN,"profile":"default",
                                     "go":"go1.26.3 linux/amd64","rust":"1.93.1 x86_64-unknown-linux-gnu"},
                       "records":[{"lesson":"hello-world","workload":"original",
                                   "source_path":name,"source_blob":blob,"source_hex":raw.hex(),
                                   "outcomes":{p:{"exit":0,"stdout":stream(b"hello world\n"),"stderr":stream(b"")}
                                               for p in mod.U.PROFILES}}]}

    def test_old_never_counts(self):
        result = mod.build(self.index,[],[self.bundle],[],identity=self.now)
        self.assertEqual(len(result["lessons"]),85)
        self.assertIsNone(result["current_zero_exit_byte_exact"])
        row = next(r for r in result["lessons"] if r["lesson"]=="hello-world")
        self.assertFalse(row["current_default_zero_exit_byte_exact"])
        self.assertEqual(row["archived_evidence"][0]["scope"],"zero-exit-byte-exact")

    def test_current_must_match_build(self):
        with self.assertRaisesRegex(ValueError,"mismatched"):
            mod.build(self.index,[self.bundle],[],[],identity=self.now)
        result = mod.build(self.index,[self.bundle],[],[],identity=self.old)
        self.assertEqual(result["current_zero_exit_byte_exact"]["distinct_matched_default_exact_lessons"],1)
        self.assertEqual(sum(r["current_default_zero_exit_byte_exact"] for r in result["lessons"]),1)

    def test_references_never_count_and_pin_is_checked(self):
        refs = mod.U.read_json(mod.U.INDEX.with_name("executed-evidence.json"))
        r = mod.build(self.index,[],[],[refs],identity=self.now)
        self.assertIsNone(r["current_zero_exit_byte_exact"])
        self.assertFalse(any(x["current_default_zero_exit_byte_exact"] for x in r["lessons"]))
        refs["references"][0]["blob"]="0"*40
        with self.assertRaisesRegex(ValueError,"wrong reference source"):
            mod.build(self.index,[],[],[refs],identity=self.now)
    def test_cli_explicit_nonobject_exit_receipt_refuses(self):
        with tempfile.TemporaryDirectory() as tmp:
            receipt = Path(tmp) / "exit.json"
            run = [sys.executable, "-IB", mod.__file__, "--expected-exit", str(receipt)]
            for value in ("null", "[]", '"text"'):
                receipt.write_text(value)
                for identity in ([], ["--commit","a"*40,"--tree","b"*40,
                                      "--compiler-sha256","c"*64]):
                    with self.subTest(value=value, identity=bool(identity)):
                        checked = subprocess.run(run+identity, capture_output=True, timeout=15)
                        self.assertEqual(checked.returncode, 2, checked)
                        self.assertEqual(checked.stdout, b"")
                        self.assertIn(b"expected-exit receipt must be a JSON object", checked.stderr)


if __name__=="__main__":
    unittest.main()
