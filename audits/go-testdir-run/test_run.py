#!/usr/bin/env python3
"""Negative and positive audit-contract controls, independent of Go/Rust availability."""
from pathlib import Path
from subprocess import CompletedProcess
import json
import runpy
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
    def replay(self, go_build=0, translator=None, rust_streams=(b"", b"hello\n")):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            log = root / "log"
            log.mkdir()
            source = b"// run\npackage main\nfunc main() {}\n"
            src_sha = audit["sha"](source)

            def fake_run(cmd, cwd, env, combine=False, timeout=90):
                if cmd[0] == "go":
                    return proc(go_build)
                if cmd[0] == "audit-compiler":
                    if translator is not None:
                        return translator
                    output = Path(cmd[-1])
                    output.mkdir()
                    (output / "main.rs").write_text("fn main() {}\n")
                    (output / "go2rust-manifest.json").write_text(json.dumps({"files": [
                        {"go": "case.go", "rust": "main.rs", "sha256": src_sha}]}))
                    return proc()
                if cmd[0] == "cargo":
                    return proc(stdout=b'{"reason":"compiler-artifact","executable":"generated","target":{"kind":["bin"]}}\n')
                if combine:
                    return proc(stdout=b"hello\n", stderr=None)
                if Path(cmd[0]).name == "native-go":
                    return proc(stderr=b"hello\n")
                return proc(stdout=rust_streams[0], stderr=rust_streams[1])

            with patch.dict(replay.__globals__, {"run": fake_run}):
                return replay({"name": "case.go", "role": "selected", "sha256": src_sha},
                              source, b"hello\n", root, "audit-compiler", {}, {}, log)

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


if __name__ == "__main__":
    unittest.main()
