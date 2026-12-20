"""Local Rusty Gopher candidate preflight only; never a hosted or merge verdict."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

COMMANDS = ("go", "parity")
SCOPE = "local-preflight-not-hosted-ci-or-merge-approval"


def check(ok, detail):
    if not ok:
        raise ValueError(detail)


def candidate_env():
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    env["GIT_NO_REPLACE_OBJECTS"] = "1"
    return env


def git(repo, *args, accepted=(0,)):
    result = subprocess.run(
        ["git", "--no-replace-objects", "-C", str(repo), *args],
        env=candidate_env(), capture_output=True, text=True, errors="surrogateescape", check=False,
    )
    check(result.returncode in accepted,
          f"git {' '.join(args)} returned {result.returncode}: {result.stderr.strip()}")
    return result


def identity(repo, candidate, base, batch_head, members):
    check(all(re.fullmatch(r"[0-9a-f]{40}", name) for name in
              [candidate, base, batch_head, *members]), "full lowercase commit SHAs required")
    check(len(set(members)) == len(members), "duplicate member SHA")
    check(Path(git(repo, "rev-parse", "--show-toplevel").stdout.strip()).resolve() == repo,
          "candidate directory must be the checkout root")
    check(git(repo, "rev-parse", "--is-shallow-repository").stdout.strip() == "false",
          "candidate requires complete Git history")
    # In -v output an ordinary cached path has tag H; lowercase denotes
    # assume-unchanged, S denotes skip-worktree, and other tags are unexpected.
    entries = git(repo, "ls-files", "-v", "-z").stdout.split("\0")
    check(entries[-1] == "" and len(entries) > 1 and
          all(entry.startswith("H ") and len(entry) > 2 for entry in entries[:-1]),
          "candidate index contains nonordinary path flags")
    check(not git(repo, "-c", "core.fsmonitor=false", "-c", "core.ignoreStat=false",
                  "status", "--porcelain=v1", "--untracked-files=all",
                  "--ignored=matching").stdout, "candidate checkout is not pristine")
    fields = git(repo, "show", "-s", "--format=%H %T %P", "HEAD").stdout.split()
    check(len(fields) == 4 and fields[0] == candidate and fields[2:] == [base, batch_head],
          "HEAD or ordered candidate parents differ")
    for member in members:
        check(git(repo, "cat-file", "-t", member).stdout.strip() == "commit",
              f"batch member is not a commit: {member}")
        check(git(repo, "merge-base", "--is-ancestor", member, batch_head,
                  accepted=(0, 1)).returncode == 0, f"member absent from batch head: {member}")
        check(git(repo, "merge-base", "--is-ancestor", member, base,
                  accepted=(0, 1)).returncode == 1, f"member already in base: {member}")
    return dict(candidate=candidate, base=base, batch_head=batch_head, tree=fields[1],
                batch_members=list(members))


def run(repo, output, candidate, base, batch_head, members):
    repo, output = repo.resolve(strict=True), output.resolve()
    check(not output.is_relative_to(repo), "report must be outside candidate checkout")
    observed = identity(repo, candidate, base, batch_head, members)
    output.mkdir()
    states = {key: "not-run" for key in COMMANDS}
    receipt = dict(schema="rusty-gopher-local-candidate-preflight/v1", scope=SCOPE,
                   **observed, checks=states, compiler_sha256=None, result="incomplete")
    cli = output / "go2rust"
    try:
        for key in COMMANDS:
            check(identity(repo, candidate, base, batch_head, members) == observed,
                  "candidate identity changed before required command")
            with (output / (key + ".log")).open("wb") as log:
                completed = subprocess.run(
                    [sys.executable, "-IB", str(repo / "tooling/ci/check.py"), key, str(cli)],
                    cwd=repo, env=candidate_env(), stdout=log, stderr=subprocess.STDOUT, check=False,
                )
            states[key] = completed.returncode
            check(completed.returncode == 0, f"{key} failed; see {log.name}")
            if key == "go":
                check(cli.is_file() and not cli.is_symlink(), "required Go check emitted no regular CLI")
                receipt["compiler_sha256"] = hashlib.sha256(cli.read_bytes()).hexdigest()
            check(hashlib.sha256(cli.read_bytes()).hexdigest() == receipt["compiler_sha256"],
                  "compiler binary changed during required checks")
        check(identity(repo, candidate, base, batch_head, members) == observed,
              "candidate identity changed after required commands")
        receipt["result"] = "passed-local-only"
    except (ValueError, OSError) as error:
        receipt["blocker"] = str(error)
        raise
    finally:
        (output / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    return receipt


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--checkout", required=True, type=Path)
    parser.add_argument("--candidate", required=True)
    parser.add_argument("--base", required=True)
    parser.add_argument("--batch-head", required=True)
    parser.add_argument("--member", action="append", default=[])
    parser.add_argument("--out", required=True, type=Path)
    args = parser.parse_args()
    try:
        rc = run(args.checkout, args.out, args.candidate, args.base, args.batch_head, args.member)
    except (ValueError, OSError) as error:
        parser.exit(1, f"local preflight blocked: {error}\n")
    print(f"{rc['result']}: {args.out / 'receipt.json'}")


if __name__ == "__main__":
    main()
