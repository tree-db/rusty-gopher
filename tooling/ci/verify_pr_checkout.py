#!/usr/bin/env python3
"""Authenticate the narrow stale-embedded-base case of a same-repository PR checkout.

The existing exact-event parent comparison remains the normal gate. This
helper is only used when that gate's base SHA is stale, not for changed
heads, manual events, forks, conflicts, or alternative checkouts.
"""

import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import urllib.error
import urllib.parse
import urllib.request


TOKEN_NAME = "RG_PR_CUSTODY_TOKEN"
SHA = re.compile(r"[0-9a-f]{40}\Z")
REPO = re.compile(r"[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}\Z")
API_ROOT = "https://api.github.com"
MAX_REPLY = 1024 * 1024


class CustodyError(RuntimeError):
    pass


def require(condition, reason):
    if not condition:
        raise CustodyError(reason)


def sha(value):
    require(isinstance(value, str) and SHA.fullmatch(value), "invalid PR custody SHA")
    return value


def positive_number(value):
    require(type(value) is int and 0 < value < 2**63, "invalid PR custody integer identity")
    return value


def object_id(obj):
    require(isinstance(obj, dict), "missing PR custody repository object")
    return positive_number(obj.get("id"))


def ref_name(value):
    require(isinstance(value, str), "invalid PR custody branch ref")
    try:
        raw = value.encode("utf-8")
        require(0 < len(raw) <= 180 and not any(byte < 32 or byte == 127 for byte in raw),
                "unbounded or nonliteral PR custody branch ref")
        # Validate the literal full Git ref, never --branch (which may
        # expand the previous-checkout syntax). No credential, shell,
        # repository revision resolution or network is involved.
        clean_env = dict(os.environ)
        clean_env.pop(TOKEN_NAME, None)
        check = subprocess.run(
            ["git", "check-ref-format", "refs/heads/" + value], env=clean_env,
            stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
            check=False, timeout=2,
        )
        require(check.returncode == 0, "noncanonical PR custody branch ref")
    except (OSError, ValueError, subprocess.SubprocessError):
        raise CustodyError("unable to validate literal PR custody branch ref") from None
    return value


def repo_identity(obj, repo, repo_id):
    require(isinstance(obj, dict) and obj.get("full_name") == repo and object_id(obj) == repo_id,
            "different PR custody repository")


def event_identity(event, env, event_base, event_head, event_head_ref):
    require(env.get("GITHUB_ACTIONS") == "true" and env.get("GITHUB_EVENT_NAME") == "pull_request",
            "stale PR custody requires an actual hosted pull_request event")
    require(env.get("GITHUB_SERVER_URL") == "https://github.com" and env.get("GITHUB_API_URL") == API_ROOT,
            "different PR custody GitHub endpoint")
    repo = env.get("GITHUB_REPOSITORY")
    require(isinstance(repo, str) and REPO.fullmatch(repo) and all(part not in (".", "..") for part in repo.split("/")),
            "invalid PR custody repository")
    repo_id = object_id(event.get("repository"))
    repo_identity(event.get("repository"), repo, repo_id)
    if env.get("GITHUB_REPOSITORY_ID"):
        require(env["GITHUB_REPOSITORY_ID"] == str(repo_id), "different runtime PR repository id")
    number = positive_number(event.get("number"))
    require(env.get("GITHUB_REF") == f"refs/pull/{number}/merge", "different hosted PR merge ref")
    pr = event.get("pull_request")
    require(isinstance(pr, dict) and positive_number(pr.get("number")) == number,
            "different event PR number")
    base, head = pr.get("base"), pr.get("head")
    require(isinstance(base, dict) and isinstance(head, dict), "missing event PR base/head")
    repo_identity(base.get("repo"), repo, repo_id)
    repo_identity(head.get("repo"), repo, repo_id)
    base_ref, head_ref = ref_name(base.get("ref")), ref_name(head.get("ref"))
    require(sha(base.get("sha")) == sha(event_base) and sha(head.get("sha")) == sha(event_head)
            and head_ref == ref_name(event_head_ref), "different embedded PR event identities")
    return repo, repo_id, number, base_ref, head_ref


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise CustodyError("redirected PR custody metadata request")


class ReadOnlyGitHub:
    """Fixed-host authenticated GET; no credentials in arguments, output or subprocesses."""

    def __init__(self, token):
        require(isinstance(token, str) and token and len(token) <= 4096
                and not any(ord(ch) <= 32 or ord(ch) >= 127 for ch in token),
                "missing or invalid read-only PR custody authentication")
        self._token = token
        self._opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), _NoRedirect())

    def get(self, path):
        require(isinstance(path, str) and path.startswith("/repos/") and not any(c in path for c in "?#\r\n"),
                "noncanonical PR custody API resource")
        req = urllib.request.Request(
            API_ROOT + path, method="GET",
            headers={"Authorization": "Bearer " + self._token,
                     "Accept": "application/vnd.github+json",
                     "X-GitHub-Api-Version": "2022-11-28",
                     "User-Agent": "rusty-gopher-pr-checkout-custody"},
        )
        try:
            with self._opener.open(req, timeout=5) as response:
                require(response.status == 200 and response.geturl() == API_ROOT + path,
                        "different authenticated PR custody response")
                body = response.read(MAX_REPLY + 1)
            require(len(body) <= MAX_REPLY, "oversize PR custody response")
            result = json.loads(body)
            require(isinstance(result, dict), "invalid PR custody response object")
            return result
        except (OSError, ValueError, urllib.error.URLError):
            # Never emit response bodies, request headers, or credential material.
            raise CustodyError("authenticated PR custody metadata unavailable") from None


def live_pr(api, repo, repo_id, number, base_ref, head_ref):
    pr = api.get(f"/repos/{repo}/pulls/{number}")
    require(isinstance(pr, dict) and positive_number(pr.get("number")) == number
            and pr.get("state") == "open" and pr.get("merged") is False,
            "different live open PR identity")
    base, head = pr.get("base"), pr.get("head")
    require(isinstance(base, dict) and isinstance(head, dict), "missing live PR base/head")
    repo_identity(base.get("repo"), repo, repo_id)
    repo_identity(head.get("repo"), repo, repo_id)
    require(ref_name(base.get("ref")) == base_ref and ref_name(head.get("ref")) == head_ref,
            "changed live PR base/head ref")
    return sha(base.get("sha")), sha(head.get("sha")), sha(pr.get("merge_commit_sha"))


def live_ref(api, repo, ref, expected):
    # Quote path segments individually; slash remains a branch separator.
    path = "/repos/" + repo + "/git/ref/heads/" + "/".join(
        urllib.parse.quote(part, safe="") for part in ref.split("/"))
    obj = api.get(path)
    require(isinstance(obj, dict) and obj.get("ref") == "refs/heads/" + ref
            and isinstance(obj.get("object"), dict) and obj["object"].get("type") == "commit"
            and sha(obj["object"].get("sha")) == expected, "changed live PR branch SHA")


def validate_stale_event(event, env, event_base, event_head, event_head_ref, commit, tree, parents, api):
    """Pure, dependency-injected proof over the actual checkout and authenticated read API."""

    repo, repo_id, number, base_ref, head_ref = event_identity(
        event, env, event_base, event_head, event_head_ref)
    require(sha(commit) == sha(env.get("GITHUB_SHA")), "different checked-out hosted commit")
    sha(tree)
    require(len(parents) == 2, "actual PR checkout is not a two-parent candidate")
    actual_base, actual_head = map(sha, parents)
    require(actual_base != event_base and actual_head == event_head,
            "not the narrow stale-embedded-base case")
    first = live_pr(api, repo, repo_id, number, base_ref, head_ref)
    live_base, live_head, live_merge = first
    require(live_base == actual_base and live_head == event_head,
            "live PR does not own actual candidate parents")
    live_ref(api, repo, base_ref, live_base)
    live_ref(api, repo, head_ref, live_head)

    candidate = api.get(f"/repos/{repo}/git/commits/{live_merge}")
    require(isinstance(candidate, dict) and sha(candidate.get("sha")) == live_merge
            and isinstance(candidate.get("tree"), dict)
            and sha(candidate["tree"].get("sha")) == tree,
            "changed live PR merge candidate tree")
    ordered = candidate.get("parents")
    require(isinstance(ordered, list) and len(ordered) == 2
            and all(isinstance(parent, dict) for parent in ordered)
            and [sha(parent.get("sha")) for parent in ordered] == [actual_base, actual_head],
            "changed live PR merge candidate ordered parents")
    # GitHub may regenerate a synthetic merge commit with different
    # message/time but exactly these parents and tree. GITHUB_SHA still
    # binds the actual checkout; the live merge candidate must bind the
    # exact same tree and ordered parents, not merely a related commit.
    require(live_pr(api, repo, repo_id, number, base_ref, head_ref) == first,
            "live PR metadata advanced during custody check")
    live_ref(api, repo, base_ref, live_base)
    live_ref(api, repo, head_ref, live_head)
    return {
        "mode": "authenticated-stale-event-base",
        "repository": repo, "repository_id": repo_id, "pr_number": number,
        "base_ref": base_ref, "head_ref": head_ref,
        "event_base": event_base, "effective_base": live_base, "event_head": event_head,
        "actual_commit": commit, "actual_tree": tree, "live_merge": live_merge,
    }


def local_checkout(repo, env):
    clean_env = dict(env)
    clean_env.pop(TOKEN_NAME, None)
    def git(*args):
        out = subprocess.run(
            ["git", "--no-replace-objects", *args], cwd=repo, env=clean_env,
            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, check=True, timeout=8,
        )
        return out.stdout
    try:
        commit, tree = git("show", "-s", "--format=%H%n%T", "HEAD").decode("ascii").splitlines()
        raw = git("cat-file", "commit", commit).split(b"\n\n", 1)[0]
        parents = [v.decode("ascii") for v in re.findall(rb"(?m)^parent ([0-9a-f]{40})$", raw)]
        require(not git("status", "--porcelain", "--untracked-files=normal"), "dirty actual PR checkout")
        return commit, tree, parents
    except (OSError, ValueError, subprocess.SubprocessError):
        raise CustodyError("unable to verify actual PR checkout") from None


def verify_stale_checkout(repo, env, event_base, event_head, event_head_ref, token):
    try:
        event_path = Path(env["GITHUB_EVENT_PATH"])
        with event_path.open("rb") as source:
            raw = source.read(MAX_REPLY + 1)
        require(len(raw) <= MAX_REPLY, "oversize hosted PR event")
        event = json.loads(raw)
        require(isinstance(event, dict), "invalid hosted PR event")
    except (OSError, ValueError, KeyError):
        raise CustodyError("unavailable hosted PR event") from None
    commit, tree, parents = local_checkout(repo, env)
    return validate_stale_event(event, env, event_base, event_head, event_head_ref,
                                commit, tree, parents, ReadOnlyGitHub(token))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, required=True)
    parser.add_argument("--event-base", required=True)
    parser.add_argument("--event-head", required=True)
    parser.add_argument("--event-head-ref", required=True)
    parser.add_argument("--receipt", type=Path, required=True)
    args = parser.parse_args()
    token = os.environ.pop(TOKEN_NAME, None)
    try:
        proof = verify_stale_checkout(args.repo, os.environ, args.event_base,
                                      args.event_head, args.event_head_ref, token)
        record = "".join(f"{k}\t{v}\n" for k, v in proof.items())
        require(len(record.encode()) <= 1024, "oversize PR custody receipt")
        with args.receipt.open("x", encoding="utf-8") as out:
            out.write(record)
        print(f"{proof['effective_base']}\t{proof['live_merge']}")
    except CustodyError as error:
        # All CustodyError reasons are fixed text, not response content.
        raise SystemExit("stale PR checkout custody refused: " + str(error)) from None
    except OSError:
        raise SystemExit("stale PR checkout custody receipt unavailable") from None


if __name__ == "__main__":
    main()
