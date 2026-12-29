#!/usr/bin/env python3
"""Fail-closed controls using the frozen replay verifier and real stock sources."""
import argparse
import csv
import json
import os
import sys
from unittest import mock
from pathlib import Path
import runpy
import shutil
import subprocess
import tempfile
import unittest

runner = runpy.run_path(str(Path(__file__).with_name("replay.py")))


class ReplayControls(unittest.TestCase):
    def test_loader_diagnostics_are_not_compiler_refusals(self):
        for code in ("go-build", "go-source", "go-types"):
            with self.subTest(code=code):
                status, info = runner["diagnose"](
                    2, '{"code":"' + code + '","detail":"synthetic loader failure"}', False, False
                )
                self.assertEqual(status, "source-load-or-typecheck")
                self.assertEqual(info["code"], code)
        status, _ = runner["diagnose"](
            2, '{"code":"unsupported","detail":"synthetic unsupported source"}', False, False
        )
        self.assertEqual(status, "compiler-refusal")


    def test_engine_db_prewarm_does_not_excuse_unhealthy_rows_or_intermediate_errors(self):
        main = runner["main"]
        with tempfile.TemporaryDirectory() as temp:
            w = Path(temp).resolve()
            compiler = w/"go2rust"
            compiler.write_bytes(b"stand-in for the tested compiler; never executed\n")
            compiler.chmod(0o700)
            expected_sha = runner["sha"](compiler)
            cached_go, source = w/"cache", w/"treedb"
            cached_go.mkdir()
            source.mkdir()
            # Exercise the real Git inventory at both ends of the replay.
            # Only the toolchain, stock inventory and translation are simulated.
            git = ["git", "-C", str(source)]
            subprocess.run([*git, "init", "-q"], check=True)
            (source/"source.go").write_text("package source\n")
            subprocess.run([*git, "add", "-f", "source.go"], check=True)
            subprocess.run([*git, "-c", "user.name=Replay Test", "-c", "user.email=test@example.invalid",
                            "commit", "-qm", "fixture", "--no-gpg-sign"], check=True)
            pin = subprocess.check_output([*git, "rev-parse", "HEAD"], text=True).strip()
            real_checked = main.__globals__["checked"]
            real_process = main.__globals__["process"]

            def checked(argv, *, env):
                if argv[0] == "git":
                    return real_checked(argv, env=env)
                answers = {
                    ("go", "version"): "go version go1.26.3 linux/amd64",
                    ("rustc", "--version"): "rustc 1.93.1 test",
                    ("go", "env", "GOROOT"): str(w),
                }
                return answers[tuple(argv)]
            for warm_exit, translated_exit, expected_result, expected_row in (
                (0, 124, 2, "runner-timeout"),
                (125, 2, 2, "compiler-refusal"),
                (0, 2, 0, "compiler-refusal"),
            ):
                with self.subTest(warm_exit=warm_exit, translated_exit=translated_exit):
                    out = w/f"run-{warm_exit}-{translated_exit}"
                    seen = []
                    def warmed(root, env, report):
                        self.assertEqual(root, source)
                        self.assertEqual(env["GOMAXPROCS"], "1")
                        self.assertEqual(env["GOPROXY"], "off")
                        self.assertEqual(Path(env["GOCACHE"]), cached_go)
                        seen.append(("warm",))
                        return {"exit": warm_exit, "seconds": 7, "timeout_seconds": 300}
                    def process(argv, *, env, timeout=None):
                        if argv[0] == "git":
                            return real_process(argv, env=env, timeout=timeout)
                        pkg = argv[argv.index("--package") + 1]
                        mode = argv[argv.index("--tests") + 1]
                        seen.append((pkg, mode))
                        self.assertEqual(timeout, 140)
                        is_focus = (pkg, mode) == ("./engine/db", "unit-examples")
                        if is_focus and translated_exit == 124:
                            return 124, b"\n[runner timeout]\n"
                        return 2, b'{"code":"package-surface","detail":"bounded fixture"}\n'
                    argv = ["replay.py", "--compiler", str(compiler), "--compiler-ref", "fixture",
                            "--expected-compiler-sha", expected_sha, "--treedb", str(source),
                            "--go-cache", str(cached_go), "--translate-timeout", "140",
                            "--warm-engine-db-test-exports", "--out", str(out)]
                    with mock.patch.object(sys, "argv", argv), mock.patch.dict(
                        os.environ, {"GOMODCACHE": str(cached_go)}
                    ), mock.patch.dict(main.__globals__, {
                        "SOURCE_PIN": pin, "checked": checked, "verify_stock": lambda *_: 135, "process": process,
                        "warm_engine_db_test_exports": warmed,
                    }):
                        self.assertEqual(main(), expected_result)
                    self.assertEqual(len(seen), 55)
                    self.assertEqual((out/"completion.json").exists(), expected_result == 0)
                    self.assertEqual(seen[-2:], [("warm",), ("./engine/db", "unit-examples")])
                    with (out/"admission.tsv").open() as f:
                        rows = list(csv.DictReader(f, delimiter="\t"))
                    self.assertEqual(len(rows), 54)
                    self.assertEqual(len({(r["cohort"], r["package"], r["mode"]) for r in rows}), 54)
                    self.assertEqual((rows[-1]["admission"], rows[-1]["exit"]),
                                     (expected_row, str(translated_exit)))
                    timings = json.loads((out/"engine-db-timings.json").read_text())
                    self.assertEqual(timings["go_export_prewarm"]["exit"], warm_exit)
                    self.assertEqual(timings["translation_after_prewarm"]["timeout_seconds"], 140)

    def test_reject_modified_go_test_inventory(self):
        verify = runner["verify_stock"]
        packages = [
            line.split("\t")[0]
            for line in (runner["COHORTS"] / "stock.tsv").read_text().splitlines()
        ]
        with tempfile.TemporaryDirectory() as temp:
            source = Path(temp)
            for pkg in sorted(set(packages) | set(runner["STOCK_DEPENDENCIES"].values())):
                shutil.copytree(self.stock_root / pkg, source / pkg)
            self.assertEqual(verify(source, packages), 135)
            original = source / "encoding/ascii85/ascii85_test.go"
            content = original.read_bytes()
            original.write_bytes(content + b"// harmless local change to an original test\n")
            with self.assertRaisesRegex(ValueError, "digest mismatch: encoding/ascii85/ascii85_test.go"):
                verify(source, packages)
            original.unlink()
            with self.assertRaisesRegex(ValueError, "missing frozen stock source: encoding/ascii85/ascii85_test.go"):
                verify(source, packages)
            original.write_bytes(content)
            extra = original.with_name("extra_test.go")
            extra.write_text("package ascii85\n")
            with self.assertRaisesRegex(ValueError, "unexpected stock source: encoding/ascii85/extra_test.go"):
                verify(source, packages)
            extra.unlink()
            original.unlink()
            original.symlink_to(self.stock_root / "encoding/ascii85/ascii85_test.go")
            with self.assertRaisesRegex(ValueError, "non-regular stock source path: encoding/ascii85/ascii85_test.go"):
                verify(source, packages)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--stock-root", type=Path, required=True, help="Go 1.26.3 GOROOT/src")
    args = parser.parse_args()
    ReplayControls.stock_root = args.stock_root.resolve(strict=True)
    unittest.main(argv=[__file__])
