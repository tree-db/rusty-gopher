"""Offline local integration test with a tiny stand-in Go module, no repo writes."""
import concurrent.futures
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

TOOL = Path(__file__).with_name("qualify_lane.py")
PROBE = """import json,os,subprocess
keys=['RG_HEAD','RG_COMPILER','RG_COMPILER_SHA256','GOCACHE','GOTMPDIR','TMPDIR','CARGO_TARGET_DIR','GOMODCACHE']
d={k:os.environ[k] for k in keys}
d.update(cwd=os.getcwd(),executed=subprocess.check_output([d['RG_COMPILER']],text=True).strip(),mtime=os.stat(d['RG_COMPILER']).st_mtime_ns)
print(json.dumps(d))
"""


class TestQualification(unittest.TestCase):
    def test_isolation_locking_identity_and_refusals(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            repo = root / "repo"
            repo.mkdir()
            def git(*args):
                return subprocess.check_output(["git", "-C", repo, *args], text=True).strip()
            git("init", "-q")
            (repo / "go.mod").write_text("module example.invalid/qualification\n\ngo 1.23\n")
            (repo / "main.go").write_text('package main\nimport "fmt"\nfunc main(){fmt.Println("at-pinned-head")}\n')
            git("add", ".")
            git("-c", "user.email=test@example.invalid", "-c", "user.name=test", "-c", "commit.gpgsign=false",
                "commit", "-qm", "pinned")
            head = git("rev-parse", "HEAD")
            # A dirty source repo is not used as the compiler source.
            (repo / "main.go").write_text("INVALID!\n")
            def run(lane, version=head):
                return subprocess.run([sys.executable, TOOL, "--repo", repo, "--state", root / "scratch",
                    "--lane", lane, "--head", version, "--", sys.executable, "-c", PROBE],
                    text=True, capture_output=True)
            with concurrent.futures.ThreadPoolExecutor(2) as pool:
                a, b = [job.result() for job in [pool.submit(run, "ring"), pool.submit(run, "reader")]]
            for r in (a, b):
                self.assertEqual(r.returncode, 0, r.stderr)
            x, y = map(json.loads, (a.stdout, b.stdout))
            for key in ("RG_COMPILER", "RG_COMPILER_SHA256", "mtime", "RG_HEAD"):
                self.assertEqual(x[key], y[key], key)
            self.assertEqual(x["executed"], "at-pinned-head")
            for key in ("cwd", "GOCACHE", "GOMODCACHE", "GOTMPDIR", "TMPDIR", "CARGO_TARGET_DIR"):
                self.assertNotEqual(x[key], y[key], key)
                self.assertTrue(Path(x[key]).is_dir(), key)
            self.assertNotEqual(run("../escape").returncode, 0)
            self.assertNotEqual(run("ring", "HEAD").returncode, 0)
            self.assertNotEqual(run("ring", "0"*40).returncode, 0)
            (Path(x["cwd"]) / "unexpected.go").write_text("package main\n")
            self.assertIn("checkout has changes", run("ring").stderr)
            def lane_git(cwd, *args):
                return subprocess.check_output(["git", "-C", cwd, *args], text=True).strip()
            ring = Path(x["cwd"])
            (ring / "unexpected.go").unlink()
            lane_git(ring, "branch", "same-head", head)
            # Change only checkout metadata; the commit remains identical.
            lane_git(ring, "symbolic-ref", "HEAD", "refs/heads/same-head")
            self.assertEqual(lane_git(ring, "rev-parse", "HEAD"), head)
            self.assertIn("HEAD is not detached", run("ring").stderr)
            lane_git(ring, "checkout", "--quiet", "--detach", head)

            file = ring / "main.go"
            raw = file.read_bytes()
            for flag in ("assume-unchanged", "skip-worktree"):
                with self.subTest(flag=flag):
                    lane_git(ring, "update-index", "--" + flag, "main.go")
                    file.write_bytes(b"latent changed bytes")
                    self.assertEqual(lane_git(ring, "status", "--porcelain"), "")
                    self.assertIn("raw bytes differ", run("ring").stderr)
                    file.write_bytes(raw)
                    lane_git(ring, "update-index", "--no-" + flag, "main.go")
            self.assertEqual(run("ring").returncode, 0)

            # Force a working-tree transformation while preserving the raw
            # object. A normal clone reports spotless status for this checkout.
            (repo / "main.go").write_bytes(raw)
            (repo / ".gitattributes").write_text("*.go text eol=crlf\n")
            git("add", ".gitattributes")
            git("-c", "user.email=test@example.invalid", "-c", "user.name=test", "-c", "commit.gpgsign=false",
                "commit", "-qm", "normalizing filter")
            crlf_head = git("rev-parse", "HEAD")
            standalone = root / "normal"
            subprocess.run(["git", "clone", "--quiet", str(repo), str(standalone)], check=True)
            self.assertIn(b"\r\n", (standalone / "main.go").read_bytes())
            self.assertEqual(lane_git(standalone, "status", "--porcelain"), "")
            self.assertIn("raw bytes differ", run("eol", crlf_head).stderr)
            binary = Path(y["RG_COMPILER"])
            binary.chmod(0o755)
            with binary.open("ab") as f:
                f.write(b"tampering")
            self.assertIn("digest/head mismatch", run("reader").stderr)


if __name__ == "__main__":
    unittest.main()
