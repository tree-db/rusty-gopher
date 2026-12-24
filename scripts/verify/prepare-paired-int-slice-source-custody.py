#!/usr/bin/env python3
"""Exact reusable source-only custody for the unchanged paired row CI replay.

A cache miss is provisioned only by the workflow's two authenticated
commit-pinned sparse checkouts. The helper never acquires source from
the network, executes a checked-out program or changes replay inputs.
Every restore independently checks the complete regular-file byte
census and original Git blob/SHA256 identities before use.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import sys

SOURCES = (
    {
        "label": "pascal", "repository": "TheAlgorithms/Go",
        "commit": "5ba447ec5ff3d1213de65b92e726ee74c5d5cc19",
        "tree": "1a7ced1fa12ae31e2771a8f870395d818b70e815",
        "files": [
            {"path": "LICENSE", "git_blob": "71b9656b7a203eb1a87bc0fb403488e26b60b4a5",
             "sha256": "77d6707839a16c78953ce11b9ce9be3ca8ffe4bb43fbef2cc47cbe713fee3bfe", "bytes": 1088,
             "role": "original license custody; not a workload input"},
            {"path": "go.mod", "git_blob": "5a3e15ba44530e0d23a3ecebf5d4df177da3c7b0",
             "sha256": "7e371862c2309929d7917464badc04283e53e8b9c426ca07883207d8c52f9515", "bytes": 44,
             "role": "unchanged replay module"},
            {"path": "math/pascal/pascaltriangle.go", "git_blob": "742b735d76af9e9d0678bcc63cde610671850847",
             "sha256": "9bb2e62523b4c01b0ae06f1e0d5e4723aee06af9c61c9a375dad5242f7185f50", "bytes": 996,
             "role": "unchanged replay source"},
        ],
    },
    {
        "label": "arithmetic", "repository": "NOMADxzy/tryHard",
        "commit": "91935af27becf30e3e9d7c434d16c82ad7ed9af9",
        "tree": "d375c548ba62c06a74cd0fcf68b0011b87f9fa0d",
        "files": [
            {"path": "动态规划/1218/main.go", "git_blob": "e100a30d0ad35b355a7bdecfb6757c3e30bbcf68",
             "sha256": "8db717bf9921b825201794460483418e118205e9cd892c3795103faa1e534580", "bytes": 681,
             "role": "unchanged replay source"},
        ],
    },
)
MANIFEST_NAME = "SOURCE-PROVENANCE.json"
MANIFEST = (json.dumps({"schema": "paired-int-slice-original-source-custody/v1",
                        "sources": SOURCES}, sort_keys=True, indent=2, ensure_ascii=True) + "\n").encode()
MANIFEST_SHA = hashlib.sha256(MANIFEST).hexdigest()
CACHE_KEY = "paired-int-slice-original-source-v1-" + MANIFEST_SHA
_RECEIPT = None


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def canonical(p, directory):
    require(p.is_absolute() and p == p.resolve(strict=True), "noncanonical source custody path")
    mode = p.lstat().st_mode
    require(stat.S_ISDIR(mode) if directory else stat.S_ISREG(mode),
            "nonregular source custody path")
    return p


def git_blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()


def validate_bytes(raw, row):
    require(len(raw) == row["bytes"] and hashlib.sha256(raw).hexdigest() == row["sha256"]
            and git_blob(raw) == row["git_blob"],
            "different exact pinned original source: " + row["path"])


def emit(path, raw):
    with path.open("xb") as file:
        file.write(raw)
    require(path.read_bytes() == raw, "different retained source custody output")


def emit_json(path, value):
    emit(path, (json.dumps(value, sort_keys=True, indent=2, ensure_ascii=True) + "\n").encode())


def git_read(git, root, argv):
    # All arguments are fixed read-only local Git queries against the
    # exact sparse checkout prepared by the normal pinned checkout action.
    env = {"PATH": "/usr/bin:/bin", "HOME": os.environ.get("HOME", "/nonexistent"),
           "TMPDIR": os.environ.get("RUNNER_TEMP", "/tmp")}
    env.update(GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL="/dev/null",
               GIT_OPTIONAL_LOCKS="0", GIT_NO_REPLACE_OBJECTS="1",
               GIT_NO_LAZY_FETCH="1", GIT_TERMINAL_PROMPT="0", LC_ALL="C")
    result = subprocess.run([str(git), "--no-replace-objects",
                             "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false",
                             "-c", "core.hooksPath=/dev/null", "-C", str(root), *argv],
                            env=env, stdin=subprocess.DEVNULL,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                            timeout=30, check=False)
    require(result.returncode == 0 and not result.stderr, "actual pinned sparse Git custody query failed")
    return result.stdout


def seed(cache, git, checkouts):
    require(not cache.exists() and not cache.is_symlink(), "nonexclusive new original source cache")
    require(cache.is_absolute() and cache.parent == cache.parent.resolve(strict=True),
            "noncanonical new source cache root")
    cache.mkdir(mode=0o700)
    observed = []
    for spec, checkout in zip(SOURCES, checkouts, strict=True):
        checkout = canonical(checkout, True)
        actual_commit = git_read(git, checkout, ["rev-parse", "HEAD"])
        actual_tree = git_read(git, checkout, ["rev-parse", "HEAD^{tree}"])
        require(actual_commit == (spec["commit"] + "\n").encode()
                and actual_tree == (spec["tree"] + "\n").encode(),
                "different actual pinned sparse checkout commit/tree")
        require(git_read(git, checkout, ["status", "--porcelain=v1", "-z", "--untracked-files=all"]) == b"",
                "changed or untracked actual sparse checkout source")
        for row in spec["files"]:
            name = row["path"]
            record = git_read(git, checkout, ["ls-tree", "-z", "HEAD", "--", name])
            want = ("100644 blob " + row["git_blob"] + "\t" + name).encode("utf-8") + b"\0"
            require(record == want, "different actual pinned Git source blob")
            source = canonical(checkout / name, False)
            require(checkout in source.parents, "pinned source escapes exact checkout")
            require(source.stat().st_size == row["bytes"], "different pinned original source byte size")
            raw = source.read_bytes()
            validate_bytes(raw, row)
            dest = cache / spec["label"] / name
            dest.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
            emit(dest, raw)
        observed.append({"repository": spec["repository"], "actual_commit": actual_commit.decode().strip(),
                         "actual_tree": actual_tree.decode().strip(), "files": spec["files"]})
    emit(cache / MANIFEST_NAME, MANIFEST)
    return observed


def verify(cache):
    canonical(cache, True)
    expected = {MANIFEST_NAME}
    for spec in SOURCES:
        for row in spec["files"]:
            name = spec["label"] + "/" + row["path"]
            expected.add(name)
            path = canonical(cache / name, False)
            require(cache in path.parents and path.stat().st_size == row["bytes"],
                    "different actual cached original source file")
            validate_bytes(path.read_bytes(), row)
    manifest = canonical(cache / MANIFEST_NAME, False)
    require(manifest.stat().st_size == len(MANIFEST) and manifest.read_bytes() == MANIFEST,
            "different exact pinned original source provenance")
    files = set()
    directories = set()
    for folder, dirs, names in os.walk(cache, followlinks=False):
        folder = canonical(Path(folder), True)
        for entry in dirs:
            item = canonical(folder / entry, True)
            directories.add(item.relative_to(cache).as_posix())
        for entry in names:
            item = canonical(folder / entry, False)
            files.add(item.relative_to(cache).as_posix())
    expected_dirs = set()
    for name in expected:
        p = Path(name)
        for parent in p.parents:
            if parent != Path("."):
                expected_dirs.add(parent.as_posix())
    require(files == expected and directories == expected_dirs,
            "different complete original source cache path census")


def main():
    global _RECEIPT
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--cache", required=True, type=Path)
    p.add_argument("--receipt", required=True, type=Path)
    p.add_argument("--git", required=True, type=Path)
    p.add_argument("--expected-key", required=True)
    p.add_argument("--pascal-checkout", type=Path)
    p.add_argument("--arithmetic-checkout", type=Path)
    a = p.parse_args()
    require(a.expected_key == CACHE_KEY, "different exact pinned source custody cache key")
    require(a.receipt.is_absolute() and a.receipt.parent == a.receipt.parent.resolve(strict=True)
            and not a.receipt.exists() and not a.receipt.is_symlink(), "nonexclusive custody receipt")
    _RECEIPT = a.receipt
    cached = a.pascal_checkout is None and a.arithmetic_checkout is None
    require(cached or a.pascal_checkout is not None and a.arithmetic_checkout is not None,
            "incomplete actual pinned sparse checkout pair")
    observed = []
    if not cached:
        git = canonical(a.git, False)
        observed = seed(a.cache, git, (a.pascal_checkout, a.arithmetic_checkout))
    verify(a.cache)
    emit_json(a.receipt, {
        "schema": "paired-int-slice-original-source-custody/result-v1",
        "cache_key": CACHE_KEY, "source_manifest_sha256": MANIFEST_SHA,
        "mode": "restore" if cached else "seed_from_exact_sparse_checkouts",
        "observed_checkout_identities": observed,
        "sources": SOURCES, "source_acquisition_by_this_helper": False,
        "original_program_execution": False,
    })


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.TimeoutExpired) as exc:
        stop = {"schema": "paired-int-slice-original-source-custody/stop-v1",
                "reason": str(exc), "original_program_execution": False}
        if _RECEIPT is not None:
            path = _RECEIPT.with_name("source-custody-stop.json")
            if not path.exists() and not path.is_symlink():
                emit_json(path, stop)
        print(json.dumps(stop, ensure_ascii=True, sort_keys=True), file=sys.stderr)
        raise SystemExit(1)
