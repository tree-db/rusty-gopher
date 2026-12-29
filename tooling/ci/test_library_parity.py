"""Negative controls for staged library proof collection. Run with python3 -IB."""
import json
import os
from pathlib import Path
import runpy
import tempfile
import unittest
from unittest import mock


m = runpy.run_path(str(Path(__file__).with_name("library_parity.py")))
Failure = m["Failure"]
ROOTS = {"p_package::f_file::g_TestOne": ("example.test/lib", "lib_test.go", "TestOne"),
         "p_package::f_file::g_TestTwo": ("example.test/lib", "lib_test.go", "TestTwo")}


def libtest(names):
    return (f"\nrunning {len(names)} tests\n" +
            "".join(f"test {name} ... ok\n" for name in names) +
            f"\ntest result: ok. {len(names)} passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s\n").encode()


class NegativeChecks(unittest.TestCase):
    def failure(self, kind, collect, *args):
        with self.assertRaises(Failure) as ctx:
            collect(*args)
        self.assertEqual(ctx.exception.kind, kind)


class BuildEvidence(NegativeChecks):
    def test_source_change_revokes_all_suite_credit(self):
        product = {"backend": "legacy", "status": "passed", "baseline_match": True, "emitted": True,
                   "profiles": {mode: {"status": "passed", "full_suite": True, "built": True,
                                       "executed": True, "roots": ["observed"]}
                                for mode in m["PROFILES"]}}
        refusal = {"backend": "typed-ir", "status": "refused", "baseline_match": True, "emitted": False,
                   "profiles": {mode: {"status": "unrun", "full_suite": False, "built": False,
                                       "executed": False, "roots": []} for mode in m["PROFILES"]}}
        row = {"native": {"status": "passed"}, "products": {"legacy": product, "typed-ir": refusal}}
        with mock.patch.dict(m["collect_row"].__globals__,
                             qualify_row=mock.Mock(side_effect=Failure("source-mutated", "changed"))):
            m["collect_row"](row)
        self.assertEqual(row["error"]["kind"], "source-mutated")
        self.assertEqual(row["native"]["status"], "failed")
        self.assertFalse(product["baseline_match"] or refusal["baseline_match"])
        counts = m["report_counts"]([row])["legacy"]
        self.assertEqual((counts["full_suite"], counts["full_suite_roots"]), (0, 0))
        for mode in m["PROFILES"]:
            self.assertEqual(counts["profiles"][mode], {"built": 1, "executed": 1, "full_suite": 0})
            self.assertEqual(product["profiles"][mode]["roots"], ["observed"])

    def test_isolated_go_profile(self):
        inherited = {"GOROOT": "/bad/root", "GOCACHEPROG": "unexpected",
                     "GOFLAGS": "-race", "GO111MODULE": "off", "GOCACHE": "/shared/cache"}
        with mock.patch.dict(os.environ, inherited):
            env = m["go_environment"](Path("/tmp/runner"))
        self.assertNotIn("GOROOT", env)
        self.assertNotIn("GOCACHEPROG", env)
        self.assertEqual(env["GOFLAGS"], "")
        self.assertEqual(env["GO111MODULE"], "on")
        self.assertEqual(env["GOCACHE"], "/shared/cache")

    def test_inherited_config(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp).resolve()
            crate, home = out / "row/crate", out / "home"
            crate.mkdir(parents=True)
            home.mkdir()
            env = {"CARGO_HOME": str(home)}
            m["check_cargo_config"](crate, env)
            for base in (crate / ".cargo", out / ".cargo", home):
                base.mkdir(exist_ok=True)
                for name in ("config", "config.toml"):
                    config = base / name
                    config.touch()
                    self.failure("cargo-config", m["check_cargo_config"], crate, env)
                    config.unlink()
                    config.symlink_to("missing")
                    self.failure("cargo-config", m["check_cargo_config"], crate, env)
                    config.unlink()

    def test_verified_sysroot_tools(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp).resolve()
            calls = []

            def probe(cmd, cwd, env, *_):
                calls.append((cmd, env))
                if cmd[0] == "go":
                    return b"go version go1.26.3 linux/amd64"
                if "--print" in cmd:
                    return str(out).encode()
                return (Path(cmd[0]).name + " 1.93.1 (test)").encode()

            with mock.patch.dict(m["native_tools"].__globals__, successful=probe):
                rust = m["native_tools"](out, {"PATH": "", "TMPDIR": tmp}, {})
            self.assertEqual(len(calls), 4)
            for (cmd, env), name in zip(calls[-2:], ("cargo", "rustc")):
                self.assertEqual(cmd, [str(out / "rust-tools" / name), "--version"])
                self.assertEqual(env, rust)

    def test_cleanup_failure_revokes_success(self):
        result = {"baseline_match": False}

        def late_error(*args):
            result.update(status="passed", baseline_match=True)
            raise OSError("target cleanup failed")

        with mock.patch.dict(m["collect_product"].__globals__, qualify_product=late_error):
            m["collect_product"](result)
        self.assertEqual(result["status"], "failed")
        self.assertFalse(result["baseline_match"])


class Collectors(NegativeChecks):
    def test_zero_test_success(self):
        self.failure("zero-tests", m["collect_legacy"], libtest([]), ROOTS)

    def test_missing_original_root(self):
        self.failure("root-mismatch", m["collect_legacy"], libtest(list(ROOTS)[:1]), ROOTS)

    def test_duplicate_root(self):
        name = next(iter(ROOTS))
        self.failure("duplicate-root", m["collect_legacy"], libtest([name, name]), ROOTS)

    def test_exact_roots(self):
        self.assertEqual(m["collect_legacy"](libtest(list(ROOTS)), ROOTS),
                         {root: "pass" for root in ROOTS.values()})

    def test_ignored_libtest_root(self):
        original = libtest(list(ROOTS))
        ignored = original.replace(b"g_TestTwo ... ok", b"g_TestTwo ... ignored")
        ignored = ignored.replace(b"2 passed; 0 failed; 0 ignored", b"1 passed; 0 failed; 1 ignored")
        self.failure("test-not-passed", m["collect_legacy"], ignored, ROOTS)

    def test_failed_child_process(self):
        self.failure("child-failed", m["require_success"], {"exit": 1, "timed_out": False})

    def test_timeout(self):
        self.failure("timeout", m["require_success"], {"exit": None, "timed_out": True})

    def test_compiler_refusal_with_partial_output(self):
        with tempfile.TemporaryDirectory() as tmp:
            source = Path(tmp).resolve()
            crate = source / "crate"
            crate.mkdir()
            (crate / "Cargo.toml").touch()
            step = {"exit": 2, "timed_out": False}
            diagnostic = b'{"code":"typed-ir-unsupported","path":"x.go","detail":"unsupported original"}'
            collect = m["translation_refusal"]
            self.failure("partial-output", collect, step, diagnostic, crate, source, "typed-ir")
            baseline = collect(step, diagnostic, source / "fresh", source, "typed-ir")
            self.assertEqual(baseline, {"stage": "translate", "code": "typed-ir-unsupported",
                                       "source_path": "x.go", "reason": "unsupported original"})


class TypedReceipt(NegativeChecks):
    def test_missing_receipt(self):
        with tempfile.TemporaryDirectory() as tmp:
            self.failure("missing-receipt", m["collect_typed"],
                         Path(tmp).resolve() / "receipt.json", [], {})

    def test_root_pass_requires_executed_children(self):
        for status, expected_kind in (("pass", None), ("fail", "test-not-passed"),
                                      ("skip", "test-not-passed"), ("missing", "invalid-receipt")):
            with self.subTest(status=status), tempfile.TemporaryDirectory() as tmp:
                self.check_receipt(Path(tmp).resolve() / "receipt.json", status, expected_kind)

    def check_receipt(self, path, status, error):
        root_name = "TestOne"
        child_name = "TestOne/child"
        package = "example.test/lib"
        source = "lib_test.go"
        root_status = "fail" if status == "fail" else "pass"
        declared = [{"name": root_name, "go": source, "package": package, "symbol": 1}]
        completions = [[child_name, "pass"], [root_name, "pass"]]
        native = {"runs": [root_name, child_name], "completions": completions,
                  "roots": [root_name],
                  "timeline": [[root_name, "run"], [child_name, "run"],
                               [child_name, "pass"], [root_name, "pass"]]}

        def report(name, result, children):
            return {"name_hex": name.encode().hex(), "failed": result == "fail",
                    "skipped": result == "skip", "finished": True,
                    "logs": [], "children": children}

        roots = [{"declared_name_hex": root_name.encode().hex(), "package_hex": package.encode().hex(),
                  "source_hex": source.encode().hex(), "symbol": 1,
                  "report": report(root_name, root_status, [report(child_name, status, [])])}]
        events = [[root_name, "run"], [child_name, "run"], [child_name, status], [root_name, root_status]]
        if status == "missing":
            events.pop(2)
        path.write_text(json.dumps({"schema": "go2rust-generic-tests/v1", "roots": roots,
                                    "events": [{"name_hex": name.encode().hex(), "action": action}
                                               for name, action in events]}))
        if error:
            self.failure(error, m["collect_typed"], path, declared, native)
        else:
            self.assertEqual(m["collect_typed"](path, declared, native),
                             {(package, source, root_name): "pass"})


if __name__ == "__main__":
    unittest.main()
