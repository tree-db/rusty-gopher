#!/usr/bin/env python3
"""Negative and positive audit-contract controls, independent of Go/Rust availability."""
from pathlib import Path
from subprocess import CompletedProcess, TimeoutExpired
import json
import os
import re
import runpy
import shutil
import tempfile
import unittest
from unittest.mock import patch

audit = runpy.run_path(str(Path(__file__).with_name("run.py")))
replay = audit["replay_case"]
failed = audit["qualification_failed"]
good = {"code": "unsupported", "path": "case.go", "line": 1, "column": 1, "detail": "unlowered construct"}


def proc(status=0, stdout=b"", stderr=b""):
    return CompletedProcess([], status, stdout, stderr)


class ContractTest(unittest.TestCase):
    def replay(self, go_build=0, translator=None, rust_streams=(b"", b"hello\n"), mapping=None, dep_mode=None, timeout_stage=None):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            log = root / "log"
            log.mkdir()
            source = b"// run\npackage main\nfunc main() {}\n"
            src_sha = audit["sha"](source)

            def fake_run(cmd, cwd, env, combine=False, timeout=90):
                if cmd[0] == "go":
                    if not go_build:
                        Path(cmd[cmd.index("-o") + 1]).write_bytes(b"native Go oracle")
                    return proc(go_build)
                if cmd[0] == "audit-compiler":
                    self.assertFalse((cwd.parent / "native-go").exists())
                    if translator is not None:
                        return translator
                    output = Path(cmd[-1])
                    (output / "src/ported").mkdir(parents=True)
                    (output / "src/main.rs").write_text("fn main() {}\n")
                    (output / "Cargo.toml").write_text("[package]\n")
                    path = output / "src/ported/case.rs"
                    path.write_text("fn original() {}\n")
                    receipt = {"schema": "go2rust-manifest/v1", "files": [
                        {"go": "case.go", "rust": "src/ported/case.rs", "sha256": src_sha,
                         "role": "production", "package": "example.invalid/official-go-run-case"}]}
                    if mapping:
                        mapping(receipt, output, path)
                    (output / "go2rust-manifest.json").write_text(json.dumps(receipt))
                    return proc()
                if Path(cmd[0]).name == "native-go":
                    self.assertTrue(Path(cmd[0]).is_file())
                    return proc(stdout=b"hello\n", stderr=None) if combine else proc(stderr=b"hello\n")
                self.assertFalse((cwd.parent / "native-go").exists())
                self.assertFalse((cwd.parent / "source").exists())
                if cmd[0] == "cargo":
                    target = Path(cmd[cmd.index("--target-dir") + 1])
                    self.assertEqual(list(target.iterdir()), [])
                    profile = "release" if "--release" in cmd else "debug"
                    stage = "code-probe" if target.name.startswith("probe-target-") else "build"
                    if timeout_stage == profile + "-" + stage:
                        raise TimeoutExpired(cmd, timeout, output=b"partial out", stderr=b"partial err")
                    if stage == "code-probe":
                        leaf = cwd / "src/ported/case.rs"
                        body = leaf.read_bytes()
                        nonce, = re.findall(rb'compile_error!\("([^"]+)"\);', body)
                        message = {"reason": "compiler-message", "manifest_path": str(cwd / "Cargo.toml"),
                                   "target": {"kind": ["bin"], "name": "generated"},
                                   "message": {"level": "error", "message": nonce.decode(), "spans": [
                                       {"is_primary": True, "file_name": "src/ported/case.rs",
                                        "line_start": 3, "line_end": 3}]}}
                        return proc(101, stdout=json.dumps(message).encode() + b"\n")
                    binary = target / profile / "generated"
                    deps = binary.parent / "deps"
                    deps.mkdir(parents=True)
                    linked = deps / "generated-012abc"
                    linked.write_bytes(b"generated executable")
                    binary.hardlink_to(linked)
                    mapped = ("src/main.rs" if dep_mode == "unmapped" else
                              "src/ported/./case.rs")
                    if dep_mode != "missing":
                        rule = (linked.with_name("generated-999") if dep_mode == "wrong-rule" else linked)
                        linked.with_suffix(".d").write_text(f"{rule}: src/main.rs {mapped}\n")
                    artifact = {"reason": "compiler-artifact", "executable": str(binary),
                                "manifest_path": str(cwd / "Cargo.toml"),
                                "fresh": dep_mode == "stale",
                                "target": {"kind": ["bin"], "name": "generated"}}
                    return proc(stdout=json.dumps(artifact).encode() + b"\n")
                stage = Path(cmd[0]).parent.name + ("-combined" if combine else "-split")
                self.assertEqual((cwd / "src/ported/case.rs").read_bytes(), b"fn original() {}\n")
                if timeout_stage == stage:
                    raise TimeoutExpired(cmd, timeout, output=b"partial out", stderr=b"partial err")
                if combine:
                    return proc(stdout=b"hello\n", stderr=None)
                return proc(stdout=rust_streams[0], stderr=rust_streams[1])

            with patch.dict(replay.__globals__, {"run": fake_run}):
                result = replay({"name": "case.go", "role": "selected", "sha256": src_sha},
                                source, b"hello\n", root, "audit-compiler", {}, {}, log)
            if timeout_stage:
                for suffix, data in (("stdout", b"partial out"), ("stderr", b"partial err"), ("status", b"timeout\n")):
                    self.assertEqual((log / "case" / (timeout_stage + "." + suffix)).read_bytes(), data)
            return result

    def test_native_oracle_failure_fails_qualification(self):
        row = self.replay(go_build=1)
        self.assertEqual(row["status"], "native_go_build_failed")
        self.assertTrue(failed([row]))

    def test_split_stream_mismatch_fails_even_if_combined_matches(self):
        for streams in [(b"hello\n", b""), (b"", b"different\n")]:
            with self.subTest(streams=streams):
                row = self.replay(rust_streams=streams)
                self.assertEqual(row["status"], "rust_profile_failed")
                self.assertTrue(failed([row]))
                for result in row["profiles"].values():
                    self.assertEqual(result["status"], "rust_split_output_mismatch")
                    self.assertFalse(result["streams_also_equal"])
        self.assertEqual(self.replay()["status"], "pass")

    def test_timeout_retains_earlier_proofs_and_profile_state(self):
        for phase in ("build", "code-probe", "combined", "split"):
            stage = "release-" + phase
            with self.subTest(stage=stage):
                row = self.replay(timeout_stage=stage)
                self.assertEqual(row["status"], "rust_profile_failed")
                self.assertTrue(failed([row]))
                self.assertEqual(row["official"], "pass")
                self.assertEqual(row["source_mapping"], "pass")
                self.assertTrue(row["rust_source_sha256"])
                debug, release = row["profiles"]["debug"], row["profiles"]["release"]
                self.assertEqual(debug["status"], "pass")
                self.assertEqual(debug["compiled_as_rust"], "proved")
                self.assertTrue(debug["streams_also_equal"])
                self.assertEqual(release["status"], "timeout")
                self.assertEqual(release["timed_out_stage"], stage)
                if phase != "build":
                    self.assertEqual(release["build_returncode"], 0)
                    self.assertTrue(release["rustc_dep_info_sha256"])
                if phase in ("combined", "split"):
                    self.assertEqual(release["compiled_as_rust"], "proved")
                if phase == "split":
                    self.assertTrue(release["combined_output_equal"])
                self.assertNotIn("streams_also_equal", release)

    def test_only_structured_unsupported_is_a_clean_refusal(self):
        good_bytes = json.dumps(good).encode()
        row = self.replay(translator=proc(2, stderr=good_bytes))
        self.assertEqual(row["status"], "translator_refused")
        self.assertFalse(failed([row]))
        for bad in [
            proc(2, stderr=b"mkdir staging: permission denied\n"),
            proc(2), proc(2, stderr=b"[]"), proc(2, stdout=b"unexpected", stderr=good_bytes),
            proc(2, stderr=good_bytes + b"\nunexpected second diagnostic\n"),
            proc(2, stderr=json.dumps(good | {"code": "go-type-error"}).encode()),
            proc(2, stderr=json.dumps(good | {"line": True}).encode()),
            proc(2, stderr=json.dumps(good | {"path": "../bad.go"}).encode()),
            proc(3, stderr=good_bytes),
        ]:
            with self.subTest(bad=bad):
                row = self.replay(translator=bad)
                self.assertEqual(row["status"], "translator_failure")
                self.assertTrue(failed([row]))

    def test_manifest_partition_uses_every_row_and_preserves_frozen_sizes(self):
        parse = audit["partition_manifest"]
        path = Path(__file__).with_name("cohort.json")
        for filename, sizes in [("cohort.json", (26, 5)), ("supplement.json", (6, 0))]:
            actual = json.loads(path.with_name(filename).read_text())
            self.assertEqual(tuple(map(len, parse(actual, filename))), sizes)
            rows = actual["cases"]
            for bad in [rows[1:], rows + rows[:1], [rows[0] | {"role": "selectd"}] + rows[1:],
                        [rows[0] | {"role": "holdout"}] + rows[1:]]:
                with self.subTest(filename=filename, count=len(bad), role=bad[0]["role"]):
                    with self.assertRaises(ValueError):
                        parse(actual | {"cases": bad}, filename)

    def test_official_admission_rejects_mixed_or_concatenated_attempts(self):
        validate = audit["assert_official_admission"]

        def row(action, test=None, package="cmd/internal/testdir"):
            e = {"Action": action, "Package": package}
            return e if test is None else e | {"Test": test}

        def logs(rows):
            return b"\n".join(json.dumps(r).encode() for r in rows)

        main, case = "Test", "Test/case.go"
        good = [row("start"), row("run", main), row("run", case),
                row("pause", case), row("cont", case), row("pass", case),
                row("pass", main), row("pass")]
        validate(logs(good), ["case.go"])
        for bad in [
            good[:-1], good + good,
            good[:3] + [row("fail", case), row("fail", main), row("fail")] + good,
            good[:5] + [row("pass", case, "foreign/testdir")] + good[6:],
            good[:5] + [row("pass", case)] + good[5:],
            good[:5] + [row("skip", case)] + good[6:],
            good[:3] + [row("run", "Test/other.go")] + good[3:],
            good[:1] + good[2:],
        ]:
            with self.subTest(bad=bad):
                with self.assertRaises(ValueError):
                    validate(logs(bad), ["case.go"])

    def test_mapping_requires_canonical_regular_rust_source_and_receipt(self):
        def link_file(receipt, output, source):
            source.unlink()
            outside = output.parent / "outside.rs"
            outside.write_text("fn unrelated() {}\n")
            source.symlink_to(outside)

        def link_parent(receipt, output, source):
            outside = output.parent / "outside-dir"
            source.parent.rename(outside)
            source.parent.symlink_to(outside, target_is_directory=True)

        for mutation in [
            lambda r, o, p: r.pop("schema"),
            lambda r, o, p: r.update(schema="unrelated/v3"),
            lambda r, o, p: r["files"][0].update(rust="Cargo.toml"),
            lambda r, o, p: r["files"][0].update(rust="src/main.rs"),
            lambda r, o, p: r["files"][0].update(rust="../outside.rs"),
            lambda r, o, p: r["files"][0].update(rust=str(p)),
            link_file, link_parent,
            lambda r, o, p: (o / "unexpected.go").write_bytes(b"package main\n"),
        ]:
            with self.subTest(mutation=mutation):
                row = self.replay(mapping=mutation)
                self.assertEqual(row["status"], "source_mapping_or_purity_failed")
                self.assertTrue(failed([row]))

    def test_oracle_absent_even_during_translation_and_rust_build(self):
        # fake_run's assertions verify absence at both boundaries, including
        # the default Rust working directory from which ../native-go resolves.
        self.assertEqual(self.replay()["status"], "pass")

    def test_dep_info_refuses_missing_wrong_unmapped_or_stale_receipts(self):
        for mutation in ("missing", "wrong-rule", "unmapped", "stale"):
            with self.subTest(mutation=mutation):
                row = self.replay(dep_mode=mutation)
                self.assertTrue(failed([row]))
                self.assertEqual(
                    {v["status"] for v in row["profiles"].values()},
                    {"rust_compiled_source_unproven"})


@unittest.skipUnless(os.environ.get("RG_TEST_NATIVE_DEP_INFO") == "1", "optional pinned native toolchains")
class NativeDepInfoTest(unittest.TestCase):
    def test_silent_decl_requires_compiled_mapped_leaf(self):
        # Exercise actual stock decl.go and real Cargo/rustc. Only translation
        # is replaced, to publish a valid receipt with a disconnected Rust leaf.
        native_go = dict(os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="",
                         GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0",
                         GOPROXY="off", GOSUMDB="off", GOTOOLCHAIN="local")
        for key in ("GODEBUG", "GOCOMPILEDEBUG"):
            native_go.pop(key, None)
        checked, real_run = audit["checked"], audit["run"]
        goroot = Path(checked(["go", "env", "GOROOT"], Path.cwd(), native_go).decode().strip())
        manifests = Path(__file__).with_name("supplement.json")
        decl, = (r for r in json.loads(manifests.read_bytes())["cases"] if r["name"] == "decl.go")
        source, reference = audit["verify_source"](goroot, decl)
        self.assertEqual(reference, b"")
        version = checked(["rustc", "--version"], Path.cwd(), native_go).decode().split()
        self.assertEqual(version[1], "1.93.1")
        sysroot = Path(checked(["rustc", "--print", "sysroot"], Path.cwd(), native_go).decode().strip())
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            tools, home = root / "tools", root / "home"
            tools.mkdir()
            home.mkdir()
            for tool in ("cargo", "rustc", "rustdoc"):
                (tools / tool).symlink_to(sysroot / "bin" / tool)
            for tool in ("cc", "gcc", "as", "ar", "ld"):
                (tools / tool).symlink_to(shutil.which(tool))
            rustenv = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home / "cargo"),
                       "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0"}
            self.assertIsNone(shutil.which("go", path=rustenv["PATH"]))
            for mode in ("positive", "unreferenced", "include-str", "include-bytes", "include-both"):
                use_mapped = mode == "positive"
                out = root / mode
                out.mkdir()

                def translate_or_run(cmd, cwd, env, combine=False, timeout=90):
                    if cmd[0] != "audit-decl-translator":
                        return real_run(cmd, cwd, env, combine, timeout)
                    self.assertFalse((cwd.parent / "native-go").exists())
                    generated = Path(cmd[-1])
                    (generated / "src/ported").mkdir(parents=True)
                    (generated / "Cargo.toml").write_text(
                        '[package]\nname = "audit-decl"\nversion = "0.0.0"\nedition = "2021"\n')
                    (generated / "Cargo.lock").write_text(
                        'version = 4\n\n[[package]]\nname = "audit-decl"\nversion = "0.0.0"\n')
                    entries = {
                        "positive": '#[path = "ported/decl.rs"] mod decl;\nfn main() { decl::run(); }\n',
                        "unreferenced": "fn main() {}\n",
                        "include-str": 'fn main() { assert!(!include_str!("ported/decl.rs").is_empty()); }\n',
                        "include-bytes": 'fn main() { assert!(!include_bytes!("ported/decl.rs").is_empty()); }\n',
                        "include-both": 'fn main() { assert_eq!(include_str!("ported/decl.rs").as_bytes(), include_bytes!("ported/decl.rs")); }\n',
                    }
                    (generated / "src/main.rs").write_text(entries[mode])
                    (generated / "src/ported/decl.rs").write_text(
                        "pub fn run() {}\n" if use_mapped else "fn this is deliberately not valid Rust\n")
                    receipt = {"schema": "go2rust-manifest/v1", "files": [
                        {"go": "decl.go", "rust": "src/ported/decl.rs", "sha256": decl["sha256"],
                         "role": "production", "package": "example.invalid/official-go-run-case"}]}
                    (generated / "go2rust-manifest.json").write_text(json.dumps(receipt))
                    return proc()

                with patch.dict(replay.__globals__, {"run": translate_or_run}):
                    result = replay(decl, source, reference, root, "audit-decl-translator",
                                    native_go, rustenv, out)
                for profile in ("debug", "release"):
                    evidence = out / "decl"
                    self.assertEqual((evidence / (profile + "-build.status")).read_text(), "0\n")
                    if use_mapped:
                        self.assertEqual(result["status"], "pass")
                        self.assertEqual(result["profiles"][profile]["status"], "pass")
                        self.assertEqual(result["profiles"][profile]["compiled_as_rust"], "proved")
                        self.assertEqual((evidence / (profile + "-code-probe.status")).read_text(), "101\n")
                        self.assertIn(b"src/ported/decl.rs", (evidence / (profile + ".rustc-dep-info")).read_bytes())
                    else:
                        self.assertTrue(failed([result]))
                        self.assertEqual(result["profiles"][profile]["status"], "rust_compiled_source_unproven")
                        self.assertFalse((evidence / (profile + "-combined.status")).exists())
                        if mode.startswith("include-"):
                            self.assertEqual(result["profiles"][profile]["compiled_as_rust"], "unproven")
                            self.assertIn(b"src/ported/decl.rs", (evidence / (profile + ".rustc-dep-info")).read_bytes())
                            self.assertEqual((evidence / (profile + "-code-probe.status")).read_text(), "0\n")


if __name__ == "__main__":
    unittest.main()
