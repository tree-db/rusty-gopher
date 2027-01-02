#!/usr/bin/env python3
"""Local-only fixture custody test; does not contact any upstream or build Go."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tarfile
import tempfile
import unittest


HELPER = Path(__file__).resolve().with_name("materialize-pinned-checkout.py")


class MaterializePinnedCheckout(unittest.TestCase):
    def test_exact_selected_bytes_modes_and_missing_file(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name).resolve()
            checkout = root / "repo"
            checkout.mkdir()

            # The fixture writes only to its own newly created repository.
            # Apply the same repository-local environment exclusion before
            # any Git writes; do not modify the process environment.
            env = dict(os.environ)
            names = subprocess.check_output(
                ["git", "rev-parse", "--local-env-vars"]).decode("ascii").splitlines()
            for name in names:
                env.pop(name, None)
            env.update(GIT_ALLOW_PROTOCOL="", GIT_TERMINAL_PROMPT="0", GIT_NO_LAZY_FETCH="1")

            def git(*args):
                return subprocess.check_output(["git", "-C", str(checkout),
                    "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                    "-c", "commit.gpgsign=false", "-c", "core.filemode=true", *args], env=env)

            git("init", "-q")
            self.assertEqual(os.fsdecode(git("rev-parse", "--show-toplevel").rstrip(b"\n")),
                             str(checkout))
            (checkout / "LICENSE").write_bytes(b"Example license\n")
            (checkout / "exp" / "strings" / "nested").mkdir(parents=True)
            (checkout / "exp" / "strings" / "source.go").write_bytes(b"package sample\n")
            script = checkout / "exp" / "strings" / "nested" / "run"
            script.write_bytes(b"#!/bin/sh\nexit 0\n")
            script.chmod(0o755)
            (checkout / "unselected").write_bytes(b"Not part of selected fixture\n")
            git("add", ".")
            git("commit", "-qm", "synthetic fixture")
            pins = [git("rev-parse", item).strip().decode() for item in
                    ("HEAD", "HEAD^{tree}", "HEAD:exp/strings")]

            def invoke(label):
                archive, receipt = root / (label + ".tar"), root / (label + ".json")
                return subprocess.run([sys.executable, "-IB", str(HELPER), str(checkout),
                    pins[0], pins[1], "exp/strings", pins[2], str(archive), str(receipt)],
                    capture_output=True), archive, receipt

            first, archive, receipt = invoke("first")
            self.assertEqual(first.returncode, 0, first.stderr.decode())
            second, archive2, receipt2 = invoke("second")
            self.assertEqual(second.returncode, 0, second.stderr.decode())
            self.assertEqual(archive.read_bytes(), archive2.read_bytes())
            self.assertEqual(receipt.read_bytes(), receipt2.read_bytes())
            report = json.loads(receipt.read_text())
            self.assertEqual(report["archive_sha256"], hashlib.sha256(archive.read_bytes()).hexdigest())
            self.assertEqual(set(report["files"]), {"LICENSE", "exp/strings/source.go",
                                                   "exp/strings/nested/run"})
            with tarfile.open(archive) as tar:
                self.assertEqual(tar.extractfile("LICENSE").read(), b"Example license\n")
                self.assertEqual(tar.extractfile("exp/strings/source.go").read(), b"package sample\n")
                self.assertEqual(tar.extractfile("exp/strings/nested/run").read(), script.read_bytes())
                self.assertEqual(tar.getmember("exp/strings/source.go").mode, 0o644)
                self.assertEqual(tar.getmember("exp/strings/nested/run").mode, 0o755)
            metadata = subprocess.run([sys.executable, "-IB", str(HELPER),
                "--metadata", str(checkout)], capture_output=True)
            self.assertEqual(metadata.returncode, 0, metadata.stderr.decode())
            self.assertEqual(metadata.stdout.decode().split(), pins[:2])
            subdir = subprocess.run([sys.executable, "-IB", str(HELPER),
                "--metadata", str(checkout / "exp")], capture_output=True)
            self.assertNotEqual(subdir.returncode, 0)
            self.assertIn(b"different checkout root", subdir.stderr)
            script.unlink()
            failed, bad_archive, bad_receipt = invoke("missing")
            self.assertNotEqual(failed.returncode, 0)
            self.assertIn(b"physical module roster differs from pinned tree", failed.stderr)
            self.assertFalse(bad_archive.exists())
            self.assertFalse(bad_receipt.exists())


if __name__ == "__main__":
    unittest.main()
