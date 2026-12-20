"""Policy and receipt tests using disposable Git graphs and a command double."""
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

module = Path(__file__).with_name("pr_preflight.py")
spec = importlib.util.spec_from_file_location("pr_preflight", module)
preflight = importlib.util.module_from_spec(spec)
spec.loader.exec_module(preflight)


class Tests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory(prefix="rg-local-preflight-")
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.repo = self.root / "repo"
        self.repo.mkdir()
        self.git("init", "-q", "-b", "base")
        self.git("config", "user.name", "Test")
        self.git("config", "user.email", "test@example.invalid")
        check = self.repo / "tooling/ci/check.py"
        check.parent.mkdir(parents=True)
        check.write_text(
            "from pathlib import Path\nimport sys\n"
            "if sys.argv[1] == 'go':\n Path(sys.argv[2]).write_bytes(b'fixture compiler')\n"
            "if sys.argv[1] == 'parity':\n assert Path(sys.argv[2]).read_bytes() == b'fixture compiler'\n"
        )
        self.git("add", ".")
        self.git("commit", "-qm", "base")
        self.base = self.git("rev-parse", "HEAD")
        self.git("branch", "batch")
        self.git("commit", "--allow-empty", "-qm", "base advancement")
        self.base = self.git("rev-parse", "HEAD")
        self.git("checkout", "-q", "batch")
        self.git("commit", "--allow-empty", "-qm", "member")
        self.member = self.git("rev-parse", "HEAD")
        self.git("commit", "--allow-empty", "-qm", "batch tip")
        self.batch = self.git("rev-parse", "HEAD")
        self.git("checkout", "-q", "base")
        self.git("merge", "--no-ff", "-qm", "candidate", "batch")
        self.candidate = self.git("rev-parse", "HEAD")
        self.report = self.root / "report"

    def git(self, *args):
        return subprocess.check_output(
            ["git", "-C", str(self.repo), *args], text=True, stderr=subprocess.PIPE
        ).strip()

    def observe(self, members=None):
        return preflight.identity(self.repo, self.candidate, self.base, self.batch,
                                  [self.member] if members is None else members)

    def run_preflight(self):
        return preflight.run(self.repo, self.report, self.candidate, self.base,
                             self.batch, [self.member])

    def test_candidate_and_members(self):
        observed = self.observe()
        self.assertEqual(observed["tree"], self.git("rev-parse", "HEAD^{tree}"))
        with self.assertRaisesRegex(ValueError, "duplicate"):
            self.observe([self.member, self.member])
        with self.assertRaisesRegex(ValueError, "absent from batch head"):
            self.observe([self.base])
        shared = self.git("rev-parse", f"{self.base}^")
        with self.assertRaisesRegex(ValueError, "already in base"):
            self.observe([shared])
        with self.assertRaisesRegex(ValueError, "ordered candidate parents"):
            preflight.identity(self.repo, self.candidate, self.batch, self.base, [])

    def test_checkout_contamination(self):
        (self.repo / "extra").write_text("unexpected")
        with self.assertRaisesRegex(ValueError, "not pristine"):
            self.observe()

    def test_requires_full_shas_and_external_report(self):
        with self.assertRaisesRegex(ValueError, "full lowercase"):
            preflight.identity(self.repo, self.candidate[:12], self.base, self.batch, [])
        self.report = self.repo / "untracked-report"
        with self.assertRaisesRegex(ValueError, "outside candidate"):
            self.run_preflight()
        self.assertFalse(self.report.exists())

    def test_reports_local_only(self):
        receipt = self.run_preflight()
        self.assertEqual(receipt["result"], "passed-local-only")
        self.assertIn("not-hosted-ci-or-merge-approval", receipt["scope"])
        self.assertEqual(receipt["checks"], {"go": 0, "parity": 0})
        self.assertRegex(receipt["compiler_sha256"], r"^[0-9a-f]{64}$")
        self.assertTrue((self.report / "go.log").is_file())
        self.assertTrue((self.report / "parity.log").is_file())

    def test_untrusted_inventory_observations_refuse_before_execution(self):
        ordinary = preflight.git
        cases = (
            (("rev-parse", "--is-shallow-repository"), "true\n", "complete Git history"),
            (("ls-files", "-v", "-z"), "h tooling/ci/check.py\0", "nonordinary path flags"),
            (("ls-files", "-v", "-z"), "S tooling/ci/check.py\0", "nonordinary path flags"),
            (("ls-files", "-v", "-z"), "H tooling/ci/check.py", "nonordinary path flags"),
        )
        for observation, data, diagnostic in cases:
            with self.subTest(observation=observation, data=data):
                def observed(repo, *args, **kwargs):
                    if args == observation:
                        return subprocess.CompletedProcess(args, 0, data, "")
                    return ordinary(repo, *args, **kwargs)
                with patch.object(preflight, "git", side_effect=observed):
                    with self.assertRaisesRegex(ValueError, diagnostic):
                        self.run_preflight()
                self.assertFalse(self.report.exists())

    def test_scrubbed_git_environment_for_every_command(self):
        original = subprocess.run
        commands = []
        def observe(cmd, *args, **kwargs):
            env = kwargs["env"]
            self.assertEqual({k: v for k, v in env.items() if k.startswith("GIT_")},
                             {"GIT_NO_REPLACE_OBJECTS": "1"})
            if cmd[0] != "git":
                commands.append(cmd[-2])
            return original(cmd, *args, **kwargs)
        with patch.dict(os.environ, {"GIT_TRACE": "0"}):
            with patch.object(preflight.subprocess, "run", side_effect=observe):
                self.assertEqual(self.run_preflight()["result"], "passed-local-only")
        self.assertEqual(commands, ["go", "parity"])

    def test_failure_cannot_pass_or_skip_into_parity(self):
        original = subprocess.run
        def fail_go(cmd, *args, **kwargs):
            if cmd[0] != "git":
                return subprocess.CompletedProcess(cmd, 17)
            return original(cmd, *args, **kwargs)
        with patch.object(preflight.subprocess, "run", side_effect=fail_go):
            with self.assertRaisesRegex(ValueError, "go failed"):
                self.run_preflight()
        receipt = json.loads((self.report / "receipt.json").read_text())
        self.assertEqual(receipt["result"], "incomplete")
        self.assertEqual(receipt["checks"], {"go": 17, "parity": "not-run"})
        self.assertFalse((self.report / "parity.log").exists())


if __name__ == "__main__":
    unittest.main()
