"""Pure controls for authenticated stale-base PR checkout custody.

No live API, historical workload, compiler or credential is used here.
"""
import copy
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
import urllib.parse
from unittest import mock

path = Path(__file__).with_name("verify_pr_checkout.py")
spec = importlib.util.spec_from_file_location("rg_pr_checkout", path)
custody = importlib.util.module_from_spec(spec)
spec.loader.exec_module(custody)

REPO = "tree-db/rusty-gopher"
REPO_ID = 123
PR = 2303
OLD, BASE, HEAD, TREE, CHECKOUT, MERGE, OTHER = [c * 40 for c in "abcdef0"]


def branch(sha, ref, repo=REPO, repo_id=REPO_ID):
    return {"sha": sha, "ref": ref, "repo": {"full_name": repo, "id": repo_id}}


def fixture():
    event = {"number": PR, "repository": {"full_name": REPO, "id": REPO_ID},
             "pull_request": {"number": PR, "base": branch(OLD, "main"), "head": branch(HEAD, "feature/case")}}
    env = {"GITHUB_ACTIONS": "true", "GITHUB_EVENT_NAME": "pull_request",
           "GITHUB_REPOSITORY": REPO, "GITHUB_REPOSITORY_ID": str(REPO_ID),
           "GITHUB_SERVER_URL": "https://github.com", "GITHUB_API_URL": "https://api.github.com",
           "GITHUB_REF": f"refs/pull/{PR}/merge", "GITHUB_SHA": CHECKOUT}
    live = {"number": PR, "state": "open", "merged": False,
            "base": branch(BASE, "main"), "head": branch(HEAD, "feature/case"), "merge_commit_sha": MERGE}
    refs = {"main": BASE, "feature/case": HEAD}
    candidate = {"sha": MERGE, "tree": {"sha": TREE}, "parents": [{"sha": BASE}, {"sha": HEAD}]}
    return event, env, live, refs, candidate


class API:
    def __init__(self, live, refs, candidate):
        self.live, self.refs, self.candidate = live, refs, candidate
        self.calls = []
        self.mutate = None

    def get(self, path):
        self.calls.append(path)
        if self.mutate:
            self.mutate(self, path)
        if path == f"/repos/{REPO}/pulls/{PR}":
            return copy.deepcopy(self.live)
        if path == f"/repos/{REPO}/git/commits/{self.live['merge_commit_sha']}":
            return copy.deepcopy(self.candidate)
        prefix = f"/repos/{REPO}/git/ref/heads/"
        if path.startswith(prefix):
            ref = "/".join(urllib.parse.unquote(part) for part in path[len(prefix):].split("/"))
            return {"ref": "refs/heads/" + ref, "object": {"type": "commit", "sha": self.refs[ref]}}
        raise AssertionError("unexpected API resource")


class CheckoutCustody(unittest.TestCase):
    def validate(self, event=None, env=None, api=None, parents=None, tree=TREE, commit=CHECKOUT,
                 old=OLD, head=HEAD, head_ref="feature/case"):
        e, v, live, refs, candidate = fixture()
        if event is None:
            event = e
        if env is None:
            env = v
        if api is None:
            api = API(live, refs, candidate)
        if parents is None:
            parents = [BASE, HEAD]
        return custody.validate_stale_event(event, env, old, head, head_ref,
                                             commit, tree, parents, api)

    def test_authenticated_stale_base(self):
        e, v, live, refs, candidate = fixture()
        api = API(live, refs, candidate)
        result = self.validate(e, v, api)
        self.assertEqual(result["event_base"], OLD)
        self.assertEqual(result["effective_base"], BASE)
        self.assertEqual(result["event_head"], HEAD)
        self.assertEqual(result["actual_commit"], CHECKOUT)
        self.assertEqual(result["actual_tree"], TREE)
        self.assertEqual(result["live_merge"], MERGE)
        self.assertEqual(result["mode"], "authenticated-stale-event-base")
        p = f"/repos/{REPO}/pulls/{PR}"
        b = f"/repos/{REPO}/git/ref/heads/main"
        h = f"/repos/{REPO}/git/ref/heads/feature/case"
        self.assertEqual(api.calls, [p, b, h, f"/repos/{REPO}/git/commits/{MERGE}", p, b, h])

    def test_wrong_checkout_or_non_stale_event_never_queries(self):
        for name, kwargs in (
            ("exact-event", {"parents": [OLD, HEAD]}),
            ("wrong-head", {"parents": [BASE, OTHER]}),
            ("reordered", {"parents": [HEAD, BASE]}),
            ("three-parents", {"parents": [BASE, HEAD, OTHER]}),
            ("wrong-commit", {"commit": OTHER}),
            ("bad-tree", {"tree": "invalid"}),
            ("wrong-event-base", {"old": OTHER}),
            ("wrong-event-head", {"head": OTHER}),
            ("wrong-event-head-ref", {"head_ref": "other"}),
        ):
            with self.subTest(name=name):
                e, v, live, refs, candidate = fixture()
                api = API(live, refs, candidate)
                with self.assertRaises(custody.CustodyError):
                    self.validate(e, v, api, **kwargs)
                self.assertEqual(api.calls, [])

    def test_wrong_event_identity_never_queries(self):
        for name, mutate in (
            ("manual", lambda e, v: v.update(GITHUB_EVENT_NAME="workflow_dispatch")),
            ("local", lambda e, v: v.update(GITHUB_ACTIONS="false")),
            ("wrong-ref", lambda e, v: v.update(GITHUB_REF="refs/pull/999/merge")),
            ("wrong-endpoint", lambda e, v: v.update(GITHUB_API_URL="https://other.invalid")),
            ("wrong-repository-id", lambda e, v: v.update(GITHUB_REPOSITORY_ID="456")),
            ("wrong-event-number", lambda e, v: e.update(number=999)),
            ("fork", lambda e, v: e["pull_request"]["head"].update(repo={"full_name": "fork/repo", "id": 456})),
            ("wrong-base-repo", lambda e, v: e["pull_request"]["base"].update(repo={"full_name": REPO, "id": 456})),
        ):
            with self.subTest(name=name):
                e, v, live, refs, candidate = fixture()
                api = API(live, refs, candidate)
                mutate(e, v)
                with self.assertRaises(custody.CustodyError):
                    self.validate(e, v, api)
                self.assertEqual(api.calls, [])

    def test_valid_literal_refs_are_percent_encoded(self):
        for ref, url_part in (
            ("feature/c++", "feature/c%2B%2B"),
            ("feature/π", "feature/%CF%80"),
            ("feature/%2F", "feature/%252F"),
        ):
            with self.subTest(ref=ref):
                e, v, live, refs, candidate = fixture()
                e["pull_request"]["head"]["ref"] = ref
                live["head"]["ref"] = ref
                refs[ref] = refs.pop("feature/case")
                api = API(live, refs, candidate)
                receipt = self.validate(e, v, api, head_ref=ref)
                self.assertEqual(receipt["head_ref"], ref)
                self.assertEqual(api.calls.count(f"/repos/{REPO}/git/ref/heads/{url_part}"), 2)

    def test_malformed_literal_refs_refuse_before_network(self):
        for ref in ("../main", "feature/../main", "feature//name", "feature/.hidden",
                    "feature/x.lock", "feature/@{x", "feature/a?b", "feature/a:b",
                    "feature/a\\b", "feature/line\n", "feature/", "/feature", "x"*181):
            with self.subTest(ref=ref):
                e, v, live, refs, candidate = fixture()
                e["pull_request"]["head"]["ref"] = ref
                live["head"]["ref"] = ref
                api = API(live, refs, candidate)
                with self.assertRaises(custody.CustodyError):
                    self.validate(e, v, api, head_ref=ref)
                self.assertEqual(api.calls, [])
        e, v, live, refs, candidate = fixture()
        e["repository"]["full_name"] = "../repo"
        e["pull_request"]["base"]["repo"]["full_name"] = "../repo"
        e["pull_request"]["head"]["repo"]["full_name"] = "../repo"
        v["GITHUB_REPOSITORY"] = "../repo"
        api = API(live, refs, candidate)
        with self.assertRaises(custody.CustodyError):
            self.validate(e, v, api)
        self.assertEqual(api.calls, [])

    def test_literal_ref_validation_never_inherits_token(self):
        def run(args, **kwargs):
            self.assertEqual(args, ["git", "check-ref-format", "refs/heads/feature/c++"])
            self.assertNotIn(custody.TOKEN_NAME, kwargs["env"])
            self.assertEqual(kwargs["stdin"], subprocess.DEVNULL)
            self.assertEqual(kwargs["stdout"], subprocess.DEVNULL)
            self.assertEqual(kwargs["stderr"], subprocess.DEVNULL)
            self.assertFalse(kwargs.get("shell", False))
            return subprocess.CompletedProcess(args, 0)
        with mock.patch.dict(os.environ, {custody.TOKEN_NAME: "fake-only"}):
            with mock.patch.object(custody.subprocess, "run", side_effect=run):
                self.assertEqual(custody.ref_name("feature/c++"), "feature/c++")
            with mock.patch.object(custody.subprocess, "run", return_value=subprocess.CompletedProcess([], 1)):
                with self.assertRaises(custody.CustodyError):
                    custody.ref_name("feature/c++")

    def test_equivalent_live_merge_regeneration_between_jobs(self):
        e, v, live, refs, candidate = fixture()
        scope = self.validate(e, v, API(live, refs, candidate))
        e, v, live, refs, candidate = fixture()
        live["merge_commit_sha"] = OTHER
        candidate["sha"] = OTHER
        proof = self.validate(e, v, API(live, refs, candidate))
        self.assertNotEqual(scope["live_merge"], proof["live_merge"])
        self.assertEqual({k: val for k, val in scope.items() if k != "live_merge"},
                         {k: val for k, val in proof.items() if k != "live_merge"})
        # The live candidate was refreshed between these independent
        # checks, not during either double-read. Changed content is not
        # equivalent and still refuses.
        candidate["tree"]["sha"] = OTHER
        with self.assertRaises(custody.CustodyError):
            self.validate(e, v, API(live, refs, candidate))
        candidate["tree"]["sha"] = TREE
        candidate["parents"].reverse()
        with self.assertRaises(custody.CustodyError):
            self.validate(e, v, API(live, refs, candidate))
        candidate["parents"].reverse()
        live["head"]["sha"] = OTHER
        with self.assertRaises(custody.CustodyError):
            self.validate(e, v, API(live, refs, candidate))

    def test_wrong_live_metadata_ref_candidate(self):
        for name, mutate in (
            ("closed", lambda a: a.live.update(state="closed")),
            ("merged", lambda a: a.live.update(merged=True)),
            ("number", lambda a: a.live.update(number=999)),
            ("live-base", lambda a: a.live["base"].update(sha=OTHER)),
            ("live-head", lambda a: a.live["head"].update(sha=OTHER)),
            ("live-head-ref", lambda a: a.live["head"].update(ref="other")),
            ("live-fork", lambda a: a.live["head"].update(repo={"full_name": "fork/repo", "id": 456})),
            ("base-ref", lambda a: a.refs.update(main=OTHER)),
            ("head-ref", lambda a: a.refs.update({"feature/case": OTHER})),
            ("no-merge-candidate", lambda a: a.live.update(merge_commit_sha=None)),
            ("wrong-merge-sha", lambda a: a.candidate.update(sha=OTHER)),
            ("wrong-merge-tree", lambda a: a.candidate.update(tree={"sha": OTHER})),
            ("wrong-parent-order", lambda a: a.candidate["parents"].reverse()),
            ("more-parents", lambda a: a.candidate["parents"].append({"sha": OTHER})),
        ):
            with self.subTest(name=name):
                e, v, live, refs, candidate = fixture()
                api = API(live, refs, candidate)
                mutate(api)
                with self.assertRaises(custody.CustodyError):
                    self.validate(e, v, api)

    def test_repeat_reads_detect_pr_and_ref_races(self):
        for name, path, mutate in (
            ("pr-base", f"/repos/{REPO}/pulls/{PR}", lambda a: a.live["base"].update(sha=OTHER)),
            ("pr-head", f"/repos/{REPO}/pulls/{PR}", lambda a: a.live["head"].update(sha=OTHER)),
            ("merge-regeneration", f"/repos/{REPO}/pulls/{PR}", lambda a: a.live.update(merge_commit_sha=OTHER)),
            ("base-ref", f"/repos/{REPO}/git/ref/heads/main", lambda a: a.refs.update(main=OTHER)),
            ("head-ref", f"/repos/{REPO}/git/ref/heads/feature/case", lambda a: a.refs.update({"feature/case": OTHER})),
        ):
            with self.subTest(name=name):
                e, v, live, refs, candidate = fixture()
                api = API(live, refs, candidate)
                api.mutate = lambda a, p: mutate(a) if p == path and a.calls.count(path) == 2 else None
                with self.assertRaises(custody.CustodyError):
                    self.validate(e, v, api)

    def test_unavailable_api_and_authentication(self):
        e, v, live, refs, candidate = fixture()
        api = API(live, refs, candidate)
        def unavailable(a, p):
            raise custody.CustodyError("unavailable fake API")
        api.mutate = unavailable
        with self.assertRaises(custody.CustodyError):
            self.validate(e, v, api)
        for token in (None, "", "bad\nsecret"):
            with self.assertRaises(custody.CustodyError):
                custody.ReadOnlyGitHub(token)
        client = custody.ReadOnlyGitHub("fake-secret-only")
        with mock.patch.object(client._opener, "open", side_effect=OSError("fake-secret-only")):
            with self.assertRaises(custody.CustodyError) as err:
                client.get(f"/repos/{REPO}/pulls/{PR}")
            self.assertNotIn("fake-secret-only", str(err.exception))
        with self.assertRaises(custody.CustodyError):
            custody._NoRedirect().redirect_request(None, None, 302, "", None, "https://other.invalid")

    def test_local_checkout_strips_token_from_git(self):
        completed = [f"{CHECKOUT}\n{TREE}\n".encode(),
                     f"tree {TREE}\nparent {BASE}\nparent {HEAD}\n\nmessage".encode(), b""]
        def run(*args, **kwargs):
            self.assertNotIn(custody.TOKEN_NAME, kwargs["env"])
            self.assertEqual(args[0][0:2], ["git", "--no-replace-objects"])
            return subprocess.CompletedProcess(args[0], 0, stdout=completed.pop(0))
        with mock.patch.object(custody.subprocess, "run", side_effect=run):
            self.assertEqual(custody.local_checkout(Path("."), {custody.TOKEN_NAME: "fake"}),
                             (CHECKOUT, TREE, [BASE, HEAD]))
        self.assertEqual(completed, [])

    def test_actual_wrapper_rejoins_event_and_git_without_network(self):
        e, v, live, refs, candidate = fixture()
        api = API(live, refs, candidate)
        with tempfile.TemporaryDirectory() as directory:
            p = Path(directory) / "event.json"
            p.write_text(json.dumps(e))
            v["GITHUB_EVENT_PATH"] = str(p)
            with mock.patch.object(custody, "ReadOnlyGitHub", return_value=api) as client, \
                 mock.patch.object(custody, "local_checkout", return_value=(CHECKOUT, TREE, [BASE, HEAD])):
                receipt = custody.verify_stale_checkout(Path(directory), v, OLD, HEAD, "feature/case", "fake")
                self.assertEqual(receipt["actual_tree"], TREE)
                client.assert_called_once_with("fake")
            p.write_text("malformed")
            with self.assertRaises(custody.CustodyError):
                custody.verify_stale_checkout(Path(directory), v, OLD, HEAD, "feature/case", "fake")

    def test_mds_scope_routing_and_ordinary_gates_preserved(self):
        workflow = (path.parents[2] / ".github/workflows/mds-original-maybe.yml").read_text()
        semver_workflow = (path.parents[2] / ".github/workflows/original-semver-shuffle.yml").read_text()
        self.assertIn("      - '.github/workflows/mds-original-maybe.yml'", semver_workflow.split("  workflow_dispatch:", 1)[0])
        self.assertIn('coverage/mds-original-testmaybe|coverage/mds-semver-and-stock-io|coverage/qualify-mds-testmaybe-dependencies)', workflow)
        self.assertIn('diff --no-ext-diff --quiet "$effective_base" "$commit" --', workflow)
        self.assertIn('.github/workflows/mds-original-maybe.yml scripts/verify/verify-mds-original-maybe.py || rc=$?', workflow)
        self.assertIn("0) replay=false ;;", workflow)
        self.assertIn('test "$commit" = "$SCOPE_COMMIT"', workflow)
        self.assertIn('test "$tree" = "$SCOPE_TREE"', workflow)
        self.assertIn('test "$effective_base" = "$SCOPE_BASE"', workflow)
        self.assertNotIn('test "$live_merge" = "$SCOPE_LIVE_MERGE"', workflow)
        self.assertEqual(workflow.count("unset RG_PR_CUSTODY_TOKEN"), 2)
        # Exercise the exact three final scope-rebind predicates in the
        # actual workflow. The checkout/tree and fresh per-job parent
        # proof are separate earlier gates and covered by helper tests.
        lines = [line.strip() for line in workflow.splitlines()]
        fragment = [
            'test "$effective_base" = "$SCOPE_BASE"',
            '[[ "$SCOPE_LIVE_MERGE" == none || "$SCOPE_LIVE_MERGE" =~ ^[0-9a-f]{40}$ ]]',
            '[[ "$live_merge" == none || "$live_merge" =~ ^[0-9a-f]{40}$ ]]',
        ]
        for line in fragment:
            self.assertEqual(lines.count(line), 1)
        for effective, first, second, accepted in (
            (BASE, MERGE, OTHER, True),
            (BASE, "none", MERGE, True),
            (OTHER, MERGE, OTHER, False),
            (BASE, "bad", OTHER, False),
            (BASE, MERGE, "bad", False),
        ):
            with self.subTest(effective=effective, scope=first, proof=second):
                env = dict(os.environ, effective_base=effective, SCOPE_BASE=BASE,
                           SCOPE_LIVE_MERGE=first, live_merge=second)
                env.pop(custody.TOKEN_NAME, None)
                status = subprocess.run(["bash", "-eu", "-c", "\n".join(fragment)],
                                        env=env, check=False, timeout=2,
                                        stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                                        stderr=subprocess.DEVNULL)
                self.assertEqual(status.returncode == 0, accepted)


if __name__ == "__main__":
    unittest.main()
