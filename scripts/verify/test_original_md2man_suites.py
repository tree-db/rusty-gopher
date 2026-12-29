"""Fail-closed controls for the original command's two independent suites."""
import copy
import json
from pathlib import Path
from runpy import run_path
import tempfile
import unittest
from unittest.mock import patch

m = run_path(str(Path(__file__).with_name("original_md2man_suites.py")))
lib = m["LIB"]
render, dep, command = m["RENDERER"], m["DEP"], m["MODULE"]


def raw(events):
    return b"\n".join(json.dumps(e).encode() for e in events)


def event(action, test=None, package=render):
    row = {"Action": action, "Package": package}
    if test is not None:
        row["Test"] = test
    return row


def complete():
    rows = {}
    for key, pkg in (("renderer", render), ("blackfriday", dep)):
        roots = [{"package": pkg, "source": "x_test.go", "declaration": "TestX", "status": "pass"}]
        profile = {"built": True, "executed": True, "status": "passed", "full_suite": True,
                   "executable_sha256": "a" * 64, "receipt_sha256": "b" * 64, "roots": roots}
        product = {"emitted": True, "status": "passed",
                   "profiles": {k: copy.deepcopy(profile) for k in ("debug", "release")}}
        rows[key] = {"native": {"status": "passed", "roots": roots}, "selection": {"package": pkg},
                     "products": {"typed-ir": product}}
    rows["renderer"]["native"]["command"] = {"package": command, "status": "no-test-files", "roots": []}
    return rows


class OriginalSuites(unittest.TestCase):
    def test_absent_or_incomplete_result(self):
        self.assertFalse(m["accepted"]({}))
        self.assertTrue(m["accepted"](complete()))
        for key in complete():
            rows = complete()
            del rows[key]
            self.assertFalse(m["accepted"](rows))
            rows = complete()
            del rows[key]["products"]["typed-ir"]["profiles"]["release"]
            self.assertFalse(m["accepted"](rows))

    def test_each_profile_executes_the_same_declarations(self):
        for field, value in (("executed", False), ("built", False), ("full_suite", False),
                             ("executable_sha256", None), ("receipt_sha256", None), ("roots", [])):
            rows = complete()
            rows["renderer"]["products"]["typed-ir"]["profiles"]["release"][field] = value
            self.assertFalse(m["accepted"](rows), field)
        rows = complete()
        rows["blackfriday"]["products"]["typed-ir"]["profiles"]["debug"]["roots"][0]["source"] = "other.go"
        self.assertFalse(m["accepted"](rows))

    def test_testless_main_is_observed_only(self):
        seq = [event("start", package=command), dict(event("output", package=command), Output="[no test files]"),
               event("skip", package=command)]
        renderer = [event("start"), event("run", "TestA"), event("pass", "TestA"), event("pass")]
        self.assertEqual(m["package_events"](raw(seq + renderer), render), renderer)
        for wrong in ([], seq[:2], seq * 2, [*seq, event("run", "TestExtra", command)]):
            with self.assertRaises(RuntimeError):
                m["package_events"](raw(wrong + renderer), render)
        rows = complete()
        rows["renderer"]["native"]["command"]["status"] = "passed"
        self.assertFalse(m["accepted"](rows))

    def test_duplicate_moved_and_example(self):
        pin = (1, 0, m["digest"]([("a_test.go", "TestOne")]), "")
        with tempfile.TemporaryDirectory() as folder, patch.dict(m["PINS"], {render: pin}):
            source = Path(folder)
            code = "package p\nfunc TestOne(t *testing.T) {}\n"
            a, b = source / "a_test.go", source / "b_test.go"
            metadata = {"package": render, "files": {a.name: {}, b.name: {}}}
            a.write_text(code)
            b.write_text("package p\n")
            self.assertEqual(m["original_roots"](source, metadata)[a.name], ["TestOne"])
            b.write_text(code)
            with self.assertRaisesRegex(RuntimeError, "duplicate"):
                m["original_roots"](source, metadata)
            a.write_text("package p\n")
            with self.assertRaisesRegex(RuntimeError, "moved"):
                m["original_roots"](source, metadata)
            a.write_text("package p\nfunc Example() {\n// Output: hello\n}\n")
            with self.assertRaisesRegex(RuntimeError, "Example"):
                m["original_roots"](source, metadata)
        with self.assertRaisesRegex(RuntimeError, "Example"):
            m["native_comparison"]([event("run", "Example")], render)

    def test_skipped_child_is_not_a_pass(self):
        with tempfile.TemporaryDirectory() as folder:
            source = Path(folder)
            (source / "a_test.go").write_text("package p\nfunc TestOne(t *testing.T) {}\n")
            meta = {"package": render, "files": {"a_test.go": {"package": render + "_test"}}}
            entry = {"roots": {"a_test.go": ["TestOne"]}}
            events = [event("start"), event("run", "TestOne"), event("run", "TestOne/child"),
                      event("pass", "TestOne/child"), event("pass", "TestOne"), event("pass")]
            _, result = lib["collect_native"](raw(events), source, entry, meta)
            self.assertEqual(result, {(render + "_test", "a_test.go", "TestOne"): "pass"})
            events[3]["Action"] = "skip"
            with self.assertRaisesRegex(RuntimeError, "skipped"):
                lib["collect_native"](raw(events), source, entry, meta)

    def test_actual_parallel_outcomes(self):
        names = [f"Test{i}" for i in range(65)]
        events = [event("start", package=dep)]
        for name in names[:-1]:
            events.extend(event(a, name, dep) for a in ("run", "pause"))
        events.extend(event(a, names[-1], dep) for a in ("run", "pass"))
        for name in reversed(names[:-1]):
            events.extend(event(a, name, dep) for a in ("cont", "pass"))
        events.append(event("pass", package=dep))
        with patch.dict(m["PINS"], {dep: (65, 0, "", m["digest"](names))}):
            observed = m["native_comparison"](events, dep)
            self.assertEqual(m["TYPED"]["native_test_events"](raw(observed), dep)["roots"], names)
            for change in ("skip", "fail", "cont"):
                events[-2]["Action"] = change
                with self.assertRaisesRegex(RuntimeError, "incomplete"):
                    m["native_comparison"](events, dep)

    def test_stale_receipt_and_compiler(self):
        with tempfile.TemporaryDirectory() as folder:
            out = Path(folder).resolve()
            compiler = out / "compiler"
            compiler.write_bytes(b"first")
            compiler.chmod(0o700)
            identities = {"compiler": lib["tool_identity"](compiler)}
            compiler.write_bytes(b"second")
            with self.assertRaisesRegex(RuntimeError, "changed"):
                lib["verify_tools"](identities)
            rows = complete()
            for k, row in rows.items():
                td = out / k / "typed-ir"
                td.mkdir(parents=True)
                native = td.parent / "original.stdout"
                native.write_bytes(b"events")
                row["native"]["raw_sha256"] = lib["sha"](native)
                for mode, profile in row["products"]["typed-ir"]["profiles"].items():
                    receipt = td / f"{mode}-original-tests.json"
                    receipt.write_text(mode)
                    profile["receipt_sha256"] = lib["sha"](receipt)
            m["recheck_receipts"](out, rows)
            receipt.write_text("old")
            with self.assertRaisesRegex(RuntimeError, "receipt changed"):
                m["recheck_receipts"](out, rows)

    def test_archived_dependency_ownership_and_digest(self):
        with tempfile.TemporaryDirectory() as folder:
            crate = Path(folder).resolve()
            name = "@modules/" + dep + "@v2.1.0/html.go"
            output = "src/go/" + name[:-3] + ".rs"
            (crate / output).parent.mkdir(parents=True)
            (crate / output).write_text("fn main() {}\n")
            (crate / "go2rust-typed-ir.json").write_text("{}")
            row = {"go": name, "rust": output, "package": dep, "sha256": "a" * 64, "role": "production"}
            manifest = {"schema": "go2rust-manifest/v1", "backend": "typed-ir", "files": [row]}
            files = {name: {"sha256": row["sha256"]}}
            metadata = {"package": render, "files": {}, "production_packages": {name: dep}}

            def check():
                (crate / "go2rust-manifest.json").write_text(json.dumps(manifest))
                return lib["read_manifest"](crate, files, metadata, "typed-ir")

            self.assertEqual(check(), {name: row})
            row["package"] = render
            with self.assertRaises(RuntimeError):
                check()
            row.update(package=dep, sha256="b" * 64)
            with self.assertRaises(RuntimeError):
                check()


if __name__ == "__main__":
    unittest.main()
