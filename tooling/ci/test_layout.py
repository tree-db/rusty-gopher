"""Guard the verifier layout, checkout compatibility, and public dispatcher."""
import ast
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import unittest
from urllib.parse import unquote, urlsplit

ROOT = Path(__file__).resolve().parents[2]
TOOLS = ROOT/"scripts/verify"
COMPAT = {s for s in (TOOLS/"compatibility.txt").read_text().splitlines() if s and not s.startswith("#")}
CANON = {p.name for p in TOOLS.iterdir() if p.suffix in (".sh", ".py")}


class Layout(unittest.TestCase):
    def test_tracked_root_has_only_public_verifier_shims(self):
        tracked = subprocess.check_output(["git", "-C", str(ROOT), "ls-files", "-z"], text=True).split("\0")
        self.assertEqual({p for p in tracked if "/" not in p and p.startswith(("verify", "replay")) and p.endswith((".sh",".py"))}, COMPAT)
        for name in COMPAT:
            with self.subTest(name=name):
                self.assertIn(name, CANON)
                self.assertIn("scripts/verify/"+name, (ROOT/name).read_text())
        self.assertTrue(CANON)

    def test_script_syntax(self):
        bash = shutil.which("bash")
        self.assertIsNotNone(bash)
        for name in sorted(CANON):
            with self.subTest(name=name):
                p = TOOLS/name
                if p.suffix == ".sh":
                    subprocess.run([bash, "-n", p], check=True)
                else:
                    ast.parse(p.read_bytes(), filename=str(p))

    def test_dispatcher_from_unrelated_directory(self):
        with tempfile.TemporaryDirectory() as outside:
            def call(*args):
                return subprocess.run([ROOT/"verify", *args], cwd=outside, text=True, capture_output=True)
            result = call("--list")
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(result.stdout.splitlines(), sorted(CANON))
            for name in ("verify-readable-private-bridge.sh","readable-private-bridge"):
                result = call("--path", name)
                self.assertEqual((result.returncode, result.stdout.strip()), (0,str(TOOLS/"verify-readable-private-bridge.sh")))
            result = call("replay-output.sh")
            self.assertEqual(result.returncode, 2)
            self.assertIn("source-only", result.stderr)
            for bad in ("../README.md","does-not-exist.sh","/etc/passwd"):
                self.assertEqual(call("--path",bad).returncode, 2)
            self.assertEqual(list(Path(outside).iterdir()), [])

    def test_real_relocated_shell_replay_and_old_shortcut(self):
        # This actually checks output, atomic replacement and no-clobber, not
        # just that the path exists. It is fast and needs no Go/Rust install.
        with tempfile.TemporaryDirectory() as outside:
            p = subprocess.run([ROOT/"verify", "verify-replay-output.sh"], cwd=outside,
                               text=True, capture_output=True)
            self.assertEqual(p.returncode, 0, p.stderr + p.stdout)
            self.assertIn("concurrent destination no-clobber", p.stdout)
            old = subprocess.run(["bash", ROOT/"verify-test-only-command.sh"], cwd=outside,
                                 text=True, capture_output=True)
            self.assertEqual(old.returncode, 2)
            self.assertIn("EXISTING_GO2RUST", old.stderr)
            self.assertEqual(list(Path(outside).iterdir()), [])

    def test_live_relative_document_links(self):
        guides = [ROOT/name for name in ("README.md", "FEATURES.md", "FEATURE-HISTORY.md",
                                           "START-HERE.md", "THIRD_PARTY_NOTICES.md")]
        guides += sorted((ROOT/"docs").rglob("*.md"))
        # Deliberately do not rewrite historical benchmark/proof documents.
        for guide in guides:
            for raw in re.findall(r"\]\(([^ )\s]+)\)", guide.read_text()):
                target = urlsplit(raw)
                if target.scheme or target.netloc or not target.path or target.path.startswith("/"):
                    continue
                with self.subTest(guide=guide.relative_to(ROOT), target=raw):
                    self.assertTrue((guide.parent/unquote(target.path)).exists())


if __name__ == "__main__":
    unittest.main()
