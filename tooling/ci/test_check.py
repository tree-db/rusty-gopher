"""Exercise the discovery boundary and negative controls for the native test counter."""
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
from runpy import run_path
import tempfile
import subprocess
import sys
import unittest

p = Path(__file__).with_name("check.py")
spec = importlib.util.spec_from_file_location("rg_ci", p)
ci = importlib.util.module_from_spec(spec)
spec.loader.exec_module(ci)


class Harness(unittest.TestCase):
    def test_relative_scorecard_from_another_directory(self):
        with tempfile.TemporaryDirectory() as work:
            result = subprocess.run([sys.executable, "-IB", "-c", """
import runpy, sys
from pathlib import Path
main = runpy.run_path(sys.argv[1])["main"]
def observe(cli, directory):
    assert cli == Path.cwd() / "compiler"
    assert directory == Path.cwd() / "outputs" / "proof"
    print("resolved")
main.__globals__["parity"] = observe
sys.argv = [sys.argv[1], "parity", "compiler", "--scorecard-out", "outputs/proof"]
main()
""", str(p.resolve())], cwd=work, check=True, text=True, capture_output=True)
            self.assertEqual(result.stdout.strip(), "resolved")

    def test_core_preserves_scorecard_and_failure_logs(self):
        top = run_path(str(p.with_name("check_core_shard_topology.py")))
        root = p.parents[2]
        raw = (root / top["INSTALLED_WORKFLOW"]).read_bytes()
        manifest = json.loads((root / top["PLAN_FILE"]).read_text())
        verify = top["verify_installed"]
        profile = dict(paired_custody=True, mirror_custody=True, scorecard_custody=True)
        self.assertTrue(b'--scorecard-out "$evidence/report"' in raw)
        verify(raw, manifest, **profile)
        steps = top["split_installed"](raw)[1]["core_a"][1]
        parity, archive = steps[6:8]
        self.assertIn('check.py parity "$RUNNER_TEMP/go2rust"', parity)
        self.assertIn('tee "$evidence/parity.log"', parity)
        self.assertIn("if: always() && (steps.core_parity.outcome", archive)
        for before, after in (
            (archive, ""),
            (archive, archive + archive),
            (archive, archive.replace("always()", "success()")),
            (parity, parity.replace('--scorecard-out "$evidence/report"', "")),
            (parity, parity.replace("pipefail", "noclobber")),
        ):
            with self.subTest(replacement=after):
                changed = raw.replace(before.encode(), after.encode(), 1)
                ledger = copy.deepcopy(manifest)
                ledger["workflow_sha256"] = hashlib.sha256(changed).hexdigest()
                altered = top["split_installed"](changed)[1]["core_a"][1]
                ledger["jobs_sha256"]["core_a"]["steps"] = [top["digest"](s) for s in altered]
                with self.assertRaisesRegex(ValueError, "scorecard"):
                    verify(changed, ledger, **profile)

    def test_packages(self):
        self.assertEqual(
            ci.packages(["cli.go", "internal/compiler/main.go",
                         "internal/compiler/test_byte_capacity_test.go", "licenses/go1263.go",
                         "lexer/tokens.go", "tooling/new/tool.go", "fixtures/invalid.go",
                         "oracle/no.go", "tooling/ci/testdata/private-main/main_test.go",
                         "x/vendor/mod/x.go", "README.md"]),
            [".", "./internal/compiler", "./lexer", "./licenses", "./tooling/new"],
        )

    def test_roots(self):
        self.assertEqual(ci.rust_names(b"test a::test_my_value ... ok\n"), {"testmyvalue"})
        self.assertEqual(ci.rust_names(b"test a::g_TestMyValue ... ok\n"), {"testmyvalue"})
        with self.assertRaises(RuntimeError):
            ci.rust_names(b"test a::test_my_value ... ok\ntest b::g_TestMyValue ... ok\n")
        with self.assertRaises(RuntimeError):
            ci.rust_names(b"test a ... ignored\n")


class Scorecard(unittest.TestCase):
    def setUp(self):
        self.score = run_path(str(p.with_name("scorecard.py")))
        self.library = run_path(str(p.with_name("library_parity.py")))
        self.identity = {
            "source": {"commit": "a" * 40, "tree": "b" * 40},
            "compiler_sha256": "c" * 64,
            "toolchains": {"go": "go version go1.26.3 linux/amd64", "rustc": "rustc 1.93.1"},
            "run": {"kind": "actions", "repository": "tree-db/rusty-gopher", "id": "123", "attempt": "2"},
        }
        baseline = self.library["load_baseline"]()
        # Keep the negative control meaningful as the real suites improve.
        # Qualify one refusal and three passing typed rows side by side.
        for name in self.library["LIBRARIES"]:
            baseline["rows"][name]["expect"]["typed-ir"] = None
        baseline["rows"]["go-varint"]["expect"]["typed-ir"] = {
            "stage": "translate", "code": "typed-ir-unsupported",
            "source_path": "varint.go", "reason": "synthetic refusal",
        }
        scratch = tempfile.TemporaryDirectory()
        self.addCleanup(scratch.cleanup)
        self.library["BASELINE"] = Path(scratch.name) / "baseline.json"
        self.library["BASELINE"].write_text(json.dumps(baseline))
        rows = {}
        for name, entry in baseline["rows"].items():
            roots = [{"package": entry["package"], "source": source, "declaration": declaration, "status": "pass"}
                     for source, declarations in entry["roots"].items() for declaration in declarations]
            products = {}
            for backend, refusal in entry["expect"].items():
                ran = refusal is None
                profiles = {}
                for profile in self.library["PROFILES"]:
                    profiles[profile] = {
                        "status": "passed" if ran else "unrun", "built": ran, "executed": ran,
                        "full_suite": ran, "roots": copy.deepcopy(roots) if ran else [],
                        "executable_sha256": "d" * 64 if ran else None,
                    }
                products[backend] = {
                    "backend": backend, "status": "passed" if ran else "refused", "emitted": ran,
                    "expect_refusal": refusal, "refusal": copy.deepcopy(refusal),
                    "profiles": profiles, "baseline_match": True,
                }
            rows[name] = {"native": {"status": "passed", "roots": roots},
                          "source": {"sha256": entry["source_sha256"]}, "products": products}
        self.report = {
            "schema": "rusty-gopher-library-parity/v1",
            "compiler_sha256": self.identity["compiler_sha256"],
            "compiler_ref_supplied": self.identity["source"]["commit"], "toolchains": self.identity["toolchains"],
            "baseline_sha256": self.score["digest"](self.library["BASELINE"]),
            "reviewed_compiler_source": baseline["reviewed_compiler_source"], "rows": rows, "baseline_match": True,
            "counts": self.library["report_counts"](rows[name] for name in self.library["LIBRARIES"]),
            "control_counts": self.library["report_counts"]([rows[self.library["CONTROL"]]]),
        }

    def validate(self):
        return self.score["library_rows"](self.report, self.identity, self.library)

    def test_extended_tracks_shared_scorecard_inputs(self):
        path = p.resolve().parents[2] / ".github/workflows/qualification.yml"
        text = path.read_text()
        pr, push = text.split("\n  push:\n")
        events = {"pull_request": pr.split("\n  pull_request:\n")[1],
                  "main push": push.split("\n  schedule:\n")[0]}
        for event, config in events.items():
            paths = config.split("    paths:\n")[1].splitlines()
            for module in ("scorecard.py", "compiler_tree_inputs.py", "cohort_report.py"):
                with self.subTest(event=event, module=module):
                    self.assertIn(f"      - 'tooling/ci/{module}'", paths)

    def test_consumer_separate_profiles_and_custody(self):
        profiles = self.library["PROFILES"]
        selected = {name: self.report["rows"][name] for name in ("strictjson", "go-varint")}
        proof = {
            "roots": {name: sorted(r["declaration"] for r in row["native"]["roots"])
                      for name, row in selected.items()},
            "source_sha256": {k: v["source"]["sha256"] for k, v in selected.items()},
            "lock_sha256": "1" * 64, "private_imports_refused": 4,
            "private_members_refused": {"box_lib::g_Box.g_size": "E0616",
                                        "box_lib::g_Box.g_hidden": "E0624",
                                        "circle_lib::g_Buffer.g_size": "E0616"},
            "profiles": {k: {"matched": 16} for k in profiles},
            "regeneration": {k: [1, 2] for k in profiles},
            "heap_stack": {k: ["42", "hello"] for k in profiles},
        }
        rows = self.score["consumer_rows"](proof, self.report, profiles)
        self.assertEqual([(r["name"], r["profile"]) for r in rows if r["status"] == "executed"],
                         [(n, k) for k in sorted(profiles)
                          for n in ("strictjson + go-varint", "regeneration", "heap stack")])
        self.assertEqual([(row["name"], row["profile"], row["detail"]) for row in rows
                          if row["status"] == "refused"],
                         [("private imports", "debug", "4 expected unresolved imports")] +
                         [(name, "debug", code) for name, code in sorted(proof["private_members_refused"].items())])
        for key in ("private_members_refused", "private_imports_refused"):
            changed = copy.deepcopy(proof)
            del changed[key]
            with self.subTest(missing=key), self.assertRaises(ValueError):
                self.score["consumer_rows"](changed, self.report, profiles)
        for key in proof["private_members_refused"]:
            changed = copy.deepcopy(proof)
            del changed["private_members_refused"][key]
            with self.subTest(missing=key), self.assertRaises(ValueError):
                self.score["consumer_rows"](changed, self.report, profiles)
        for kind, key, value in (("private_members_refused", "box_lib::g_Box.g_size", "E0624"),
                                 ("private_members_refused", "other::g_Box.g_size", "E0616"),
                                 ("regeneration", "debug", [1]), ("heap_stack", "release", ["42"]),
                                 ("source_sha256", "go-varint", "9" * 64),
                                 ("source_sha256", "strictjson", "9" * 64),
                                 ("profiles", "debug", {"matched": 15})):
            changed = copy.deepcopy(proof)
            changed[kind][key] = value
            with self.subTest(kind=kind, key=key), self.assertRaises(ValueError):
                self.score["consumer_rows"](changed, self.report, profiles)
        for kind in ("regeneration", "heap_stack", "profiles"):
            changed = copy.deepcopy(proof)
            del changed[kind]["release"]
            with self.subTest(kind=kind), self.assertRaises(ValueError):
                self.score["consumer_rows"](changed, self.report, profiles)

    def test_preserves_original_roots_and_unrun_refusal_profiles(self):
        rows = self.validate()
        totals = {backend: sum(row["original_roots"] or 0 for row in rows
                               if row["group"] == "staged libraries" and row["backend"] == backend
                               and row["profile"] == "debug")
                  for backend in ("legacy", "typed-ir")}
        self.assertEqual(totals, {"legacy": 17, "typed-ir": 10})
        self.assertEqual(sum(row["status"] == "refused" for row in rows), 1)
        self.assertEqual(sum(row["status"] == "unrun" for row in rows), 2)
        self.assertEqual(sum(row["original_roots"] or 0 for row in rows
                             if row["group"] == "typed control" and row["profile"] == "release"), 2)

    def test_missing_or_stale_compiler_digest(self):
        del self.report["compiler_sha256"]
        with self.assertRaisesRegex(ValueError, "missing or stale library compiler digest"):
            self.validate()
        self.report["compiler_sha256"] = "1" * 64
        with self.assertRaisesRegex(ValueError, "missing or stale library compiler digest"):
            self.validate()

    def test_unexpected_typed_refusal(self):
        self.report["rows"]["go-varint"]["products"]["typed-ir"]["refusal"]["reason"] = "different reason"
        with self.assertRaisesRegex(ValueError, "unexpected compiler refusal"):
            self.validate()

    def test_missing_test_name_and_false_zero(self):
        row = self.report["rows"]["go-varint"]
        roots = row["products"]["legacy"]["profiles"]["debug"]["roots"]
        root = roots.pop()
        with self.assertRaisesRegex(ValueError, "missing or different original roots"):
            self.validate()
        roots.append(root)
        row["native"]["roots"] = []
        row["products"]["legacy"]["profiles"]["debug"]["roots"] = []
        row["products"]["legacy"]["profiles"]["release"]["roots"] = []
        with self.assertRaisesRegex(ValueError, "false zero"):
            self.validate()

    def test_incorrect_aggregate_count(self):
        self.report["counts"]["legacy"]["full_suite_roots"] += 1
        with self.assertRaisesRegex(ValueError, "incorrect library parity counts"):
            self.validate()

    def test_duplicate_profile_rejected_before_counting(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "report.json"
            path.write_text('{"profiles": {"debug": {}, "release": {}, "debug": {}}}')
            with self.assertRaisesRegex(ValueError, "duplicate receipt field or profile"):
                self.score["read_json"](path)

    def test_stale_artifact_and_different_run(self):
        with tempfile.TemporaryDirectory() as temp:
            directory = Path(temp)
            file = directory / "report.json"
            file.write_text(json.dumps(self.report))
            receipt = self.score["stamp"](directory, ("report.json",), self.identity)
            validate = self.score["verify_stamp"]
            validate(directory, receipt, ("report.json",), self.identity)
            for section, key, value in (("run", "attempt", "3"), ("source", "tree", "0" * 40),
                                        ("toolchains", "rustc", "rustc 1.93.2")):
                changed = copy.deepcopy(self.identity)
                changed[section][key] = value
                with self.assertRaisesRegex(ValueError, "stale qualification artifact"):
                    validate(directory, receipt, ("report.json",), changed)
            file.write_text("{}")
            with self.assertRaisesRegex(ValueError, "stale qualification artifact"):
                validate(directory, receipt, ("report.json",), self.identity)


if __name__ == "__main__":
    unittest.main()
