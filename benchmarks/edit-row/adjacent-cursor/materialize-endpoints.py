#!/usr/bin/env python3
"""Materialize both complete measured or qualified source endpoints from Git."""
from pathlib import Path, PurePosixPath
import argparse
import hashlib
import json
import re
import subprocess

HERE = Path(__file__).resolve().parent
EXPECTED = json.loads((HERE / "endpoints.json").read_text())
RUST = "generated/levenshtein-v102"
GO = "upstream/levenshtein-v102"


def sha(b):
    return hashlib.sha256(b).hexdigest()


def verify(name, payload, manifest):
    if set(payload) != set(manifest):
        raise SystemExit(f"{name}: different file set")
    for file, raw in payload.items():
        if sha(raw) != manifest[file]:
            raise SystemExit(f"{name}: wrong bytes for {file}")


def path_parts(file):
    path = PurePosixPath(file)
    if path.is_absolute() or not path.parts or ".." in path.parts or str(path) != file:
        raise SystemExit(f"Rejected non-relative manifest entry: {file}")
    return path.parts


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--repo", default=".")
    p.add_argument("--out", required=True, type=Path)
    p.add_argument("--abi", choices=("default", "heap"), default="default")
    p.add_argument("--old-ref", help="Optional local commit with the exact old tree")
    p.add_argument("--new-ref", help="Optional local commit with the exact new tree")
    f = p.parse_args()
    if f.out.exists() or f.out.is_symlink():
        raise SystemExit("Output must be a new directory")

    def git(*args):
        return subprocess.check_output(
            ["git", "--no-replace-objects", "-C", f.repo, *args]
        )

    def ref(arm, requested):
        want = EXPECTED[arm]
        selector = requested or want["commit"]
        try:
            oid = git("rev-parse", "--verify", "--end-of-options", selector + "^{commit}").decode().strip()
        except subprocess.CalledProcessError as e:
            raise SystemExit(f"{arm}: pinned commit unavailable; use a non-shallow checkout") from e
        if not re.fullmatch(r"[0-9a-f]{40}", oid) or git("rev-parse", oid + "^{tree}").decode().strip() != want["tree"]:
            raise SystemExit(f"{arm}: commit does not have the pinned tree")
        if oid != want["commit"]:
            print(f"{arm}: local commit with the identical pinned tree, not canonical commit")
        return oid

    def read(oid, prefix, manifest):
        seen = set()
        for item in git("ls-tree", "-rz", oid, "--", prefix).split(b"\0"):
            if not item:
                continue
            hdr, full = item.split(b"\t", 1)
            mode, kind, _ = hdr.split()
            if mode != b"100644" or kind != b"blob":
                raise SystemExit(f"{prefix}: non-regular Git file")
            tag = full.decode()
            if not tag.startswith(prefix + "/"):
                raise SystemExit("Unexpected tree path")
            file = tag[len(prefix) + 1 :]
            path_parts(file)
            seen.add(file)
        if seen != set(manifest):
            raise SystemExit(f"{prefix}: incomplete or extra tracked files")
        payload = {file: git("show", f"{oid}:{prefix}/{file}") for file in sorted(seen)}
        verify(prefix, payload, manifest)
        return payload

    trees = {}
    for arm, requested in (("old", f.old_ref), ("new", f.new_ref)):
        oid = ref(arm, requested)
        spec = EXPECTED[arm]
        crate = read(oid, RUST, spec["tracked_default"])
        # Build from the tracked default Rust. The common optional audit
        # sidecar records the #180/#181 requalification, not a timing input.
        ledger = "go2rust-stdlib-call-sites.json"
        crate[ledger] = (HERE / "scope" / ledger).read_bytes()
        if f.abi == "heap":
            for name in ("go2rust-append-profile.json", "src/go_slice.rs"):
                crate[name] = (HERE / "heap-overlay" / name).read_bytes()
        verify(arm + " " + f.abi, crate, spec["qualified_" + f.abi])
        trees[arm] = crate
        go = read(oid, GO, EXPECTED["upstream_go"])
        if "go" in trees and trees["go"] != go:
            raise SystemExit("Native Go input drift")
        trees["go"] = go
    f.out.mkdir()
    for tree, payload in trees.items():
        for name, raw in payload.items():
            path = (f.out / tree).joinpath(*path_parts(name))
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(raw)
    print(f"Verified complete {f.abi} old/new Rust crates and pinned original Go source")


if __name__ == "__main__":
    main()
