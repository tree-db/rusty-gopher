#!/usr/bin/env python3
"""Build one exact compiler revision, then run a command in a private lane."""
import argparse
import contextlib
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import tempfile


def require(ok, message):
    if not ok:
        raise ValueError(message)


def output(args, **kwargs):
    return subprocess.check_output(args, text=True, **kwargs).strip()


def digest(f):
    return hashlib.sha256(f.read_bytes()).hexdigest()


@contextlib.contextmanager
def lock(filename):
    with filename.open("a") as fd:
        fcntl.flock(fd, fcntl.LOCK_EX)
        yield


def env_for(path):
    env = os.environ.copy()
    for key in ("GOCACHEPROG", "GOEXPERIMENT", "GOROOT", "GOPATH", "GOFLAGS"):
        env.pop(key, None)
    for key, basename in {
        "GOCACHE": "go-cache", "GOTMPDIR": "go-tmp", "TMPDIR": "tmp",
        "CARGO_TARGET_DIR": "cargo-target", "GOMODCACHE": "go-mod-cache",
    }.items():
        p = path / basename
        p.mkdir(parents=True, exist_ok=True)
        env[key] = str(p)
    env.update(GOTOOLCHAIN="local", GOENV="off", GOWORK="off", GOTELEMETRY="off",
               GOPROXY="off", GOSUMDB="off", CGO_ENABLED="0",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1")
    return env


def git_args(repo, *cmd):
    return ["git", "--no-replace-objects", "-c", "core.hooksPath=/dev/null",
            "-C", str(repo), *cmd]


def git_env(*, local_fetch=False):
    # Neither a missing commit preflight nor a missing checkout object may
    # implicitly fetch/promote data from a partial clone's promisor remote.
    return {**os.environ, "GIT_NO_LAZY_FETCH": "1",
            "GIT_ALLOW_PROTOCOL": "file" if local_fetch else ""}


def git(repo, *cmd):
    return output(git_args(repo, *cmd), env=git_env())


def check_files(tree, head):
    # Pipeline one NUL-framed tree listing rather than invoking Git for each
    # path. Hash raw bytes like Git hashes a blob, without clean/EOL filters
    # or index stat shortcuts (which can hide changed materialized files).
    records = subprocess.check_output(git_args(tree, "ls-tree", "-r", "-z", head), env=git_env())
    plain_dirs = {tree}
    require(stat.S_ISDIR(tree.lstat().st_mode), "checkout is not a plain directory")
    for record in records.split(b"\0")[:-1]:
        meta, rel = record.split(b"\t", 1)
        mode, kind, oid = meta.split()
        require(kind == b"blob" and mode in (b"100644", b"100755"),
                f"unsupported tracked mode for {os.fsdecode(rel)}: {mode.decode()}")
        path = Path(os.fsdecode(rel))
        require(not path.is_absolute() and all(part not in (b"", b".", b"..", b".git")
                     for part in rel.split(b"/")), f"unsafe tracked path {path}")
        file = tree / path
        dirs = []
        parent = file.parent
        while parent not in plain_dirs:
            dirs.append(parent)
            parent = parent.parent
        for parent in reversed(dirs):
            require(stat.S_ISDIR(parent.lstat().st_mode),
                    f"tracked ancestor is not a plain directory: {parent.relative_to(tree)}")
            plain_dirs.add(parent)
        actual_mode = file.lstat().st_mode
        require(stat.S_ISREG(actual_mode), f"tracked path is not a regular file: {path}")
        require(bool(actual_mode & stat.S_IXUSR) == (mode == b"100755"),
                f"tracked executable bit differs from commit: {path}")
        raw = file.read_bytes()
        blob = hashlib.sha1(usedforsecurity=False)
        blob.update(f"blob {len(raw)}\0".encode("ascii"))
        blob.update(raw)
        require(blob.hexdigest().encode("ascii") == oid,
                f"tracked raw bytes differ from commit: {path}")


def check(tree, head):
    require(git(tree, "rev-parse", "HEAD") == head, "checkout is not the requested head")
    detached = subprocess.run(git_args(tree, "symbolic-ref", "--quiet", "HEAD"),
                              stdout=subprocess.DEVNULL, check=False, env=git_env()).returncode
    require(detached == 1, "checkout HEAD is not detached")
    require(not git(tree, "status", "--porcelain=v1", "--untracked-files=all", "--ignored=matching"),
            "checkout has changes or build artifacts; create a new lane, or clean it explicitly")
    check_files(tree, head)


def checkout(repo, destination, head):
    if not destination.exists():
        with tempfile.TemporaryDirectory(dir=destination.parent) as tmp:
            p = Path(tmp) / "tree"
            # A shallow clone may omit an object reachable only via
            # FETCH_HEAD or a remote-tracking ref. Fetch the literal local
            # object instead of relying on clone's branch selection.
            p.mkdir()
            git(p, "init", "--quiet", "--object-format=sha1")
            output(git_args(p, "fetch", "--quiet", "--depth=1", "--no-tags",
                            "--no-recurse-submodules", "--", str(repo), head),
                   env=git_env(local_fetch=True))
            require(git(p, "rev-parse", "--verify", "FETCH_HEAD^{commit}") == head,
                    "local fetch did not materialize the exact requested commit")
            git(p, "checkout", "--quiet", "--detach", head)
            check(p, head)
            p.rename(destination)
    check(destination, head)


def compiler(repo, cache, head):
    cache.mkdir(parents=True, exist_ok=True)
    with lock(cache / "build.lock"):
        env = env_for(cache)
        go = shutil.which("go", path=env["PATH"])
        require(go and output([go, "version"], env=env) == "go version go1.26.3 linux/amd64",
                "Go 1.26.3 linux/amd64 is required on PATH")
        binpath, metadata = cache / "go2rust", cache / "receipt.json"
        if metadata.exists() or binpath.exists():
            require(metadata.is_file() and binpath.is_file(), "incomplete compiler publication")
            receipt = json.loads(metadata.read_text())
            require(receipt == {"version": 2, "head": head, "sha256": digest(binpath)},
                    "cached compiler digest/head mismatch")
        else:
            # Build in a pristine detached checkout, not a mutable worker directory.
            tree = cache / "source"
            checkout(repo, tree, head)
            with tempfile.TemporaryDirectory(dir=cache) as tmp:
                new = Path(tmp) / "go2rust"
                subprocess.run([go, "build", "-p", "2", "-trimpath", "-o", new, "."],
                               cwd=tree, env=env, check=True)
                check(tree, head)
                stamp = Path(tmp) / "receipt.json"
                stamp.write_text(json.dumps({"version": 2, "head": head, "sha256": digest(new)}, sort_keys=True) + "\n")
                new.chmod(0o555)
                new.rename(binpath)
                stamp.rename(metadata)
        return binpath, digest(binpath)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--repo", type=Path, required=True, help="source clone containing the integration commit")
    p.add_argument("--state", type=Path, required=True, help="private scratch root on a local filesystem")
    p.add_argument("--head", required=True, help="exact 40-character integration commit (not branch)")
    p.add_argument("--lane", required=True, help="independent scratch/checkout identifier")
    p.add_argument("--min-free-mib", type=int, default=256,
                   help="minimum scratch space at launch (a preflight, not a reservation)")
    p.add_argument("command", nargs=argparse.REMAINDER)
    a = p.parse_args()
    cmd = a.command[1:] if a.command[:1] == ["--"] else a.command
    require(cmd, "provide a verifier command after --")
    require(re.fullmatch(r"[0-9a-f]{40}", a.head), "full lowercase 40-character commit required")
    require(re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}", a.lane), "invalid lane name")
    repo, state = a.repo.resolve(strict=True), a.state.resolve()
    require(not state.is_relative_to(repo), "put --state outside the source checkout")
    require(git(repo, "rev-parse", "--show-object-format") == "sha1", "only SHA-1 Git repositories are supported")
    require(git(repo, "rev-parse", "--verify", a.head + "^{commit}") == a.head,
            "exact commit is not present")
    path = state / a.head / "lanes" / a.lane
    path.mkdir(parents=True, exist_ok=True)
    require(a.min_free_mib >= 0, "--min-free-mib must be nonnegative")
    free = shutil.disk_usage(path).free // (1024 * 1024)
    require(free >= a.min_free_mib,
            f"only {free} MiB free in {path}; need {a.min_free_mib} MiB")
    with lock(path / "lane.lock"):
        tree = path / "worktree"
        checkout(repo, tree, a.head)
        binary, sha = compiler(repo, state / a.head / "compiler", a.head)
        env = env_for(path)
        env.update(RG_COMPILER=str(binary), RG_COMPILER_SHA256=sha,
                   RG_HEAD=a.head, RG_LANE_SCRATCH=str(path))
        result = subprocess.run(cmd, env=env, cwd=tree)
        check(tree, a.head)
        require(digest(binary) == sha, "compiler changed during verification")
        return result.returncode


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        sys.exit("qualify_lane: " + str(error))
