#!/usr/bin/env python3
"""Check the full measured source crates in Git; reconstruct only exact bytes."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

here = Path(__file__).resolve().parent
expected = json.loads((here / "endpoints.json").read_text())
prefix = "generated/go-stock-path/"
ap = argparse.ArgumentParser(description=__doc__)
ap.add_argument("--repo", default=".")
ap.add_argument("--old", default=expected["baseline"]["commit"])
ap.add_argument("--new", default="HEAD")
ap.add_argument("--out", type=Path, required=True)
a = ap.parse_args()

def git(*args):
    return subprocess.check_output(["git", "--no-replace-objects", "-C", a.repo, *args])

def resolve(s):
    return git("rev-parse", "--verify", "--end-of-options", s + "^{commit}").decode().strip()

def verify(ref, name):
    actual = resolve(ref)
    if name == "before":
        tree = git("rev-parse", actual + "^{tree}").decode().strip()
        if tree != expected["baseline"]["tree"]:
            raise SystemExit("Old source does not resolve to the pinned baseline tree")
        if actual != expected["baseline"]["commit"]:
            print("Reading old bytes from local exact-tree equivalent, not the canonical commit")
    result = {}
    for v in git("ls-tree", "-rz", actual, "--", prefix).split(b"\0"):
        if not v:
            continue
        info, fn = v.split(b"\t", 1)
        mode, kind, oid = info.decode().split()
        fn = fn.decode()
        if mode != "100644" or kind != "blob" or not fn.startswith(prefix):
            raise SystemExit("Unexpected non-regular Git input")
        path = fn[len(prefix):]
        pp = Path(path)
        if not pp.parts or pp.as_posix() != path or pp.is_absolute() or ".." in pp.parts:
            raise SystemExit(f"Refused noncanonical crate path {path!r}")
        result[path] = git("cat-file", "blob", oid)
    hashes = {f: hashlib.sha256(b).hexdigest() for f, b in result.items()}
    if hashes != expected["rust"][name]:
        raise SystemExit(f"{name}: incomplete or differing measured Rust source")
    return result

if a.out.exists() or a.out.is_symlink():
    raise SystemExit("Output must be new")
crates = {k: verify(ref, k) for k, ref in (("before", a.old), ("after", a.new))}
a.out.mkdir()
for k, crate in crates.items():
    for f, b in crate.items():
        target = a.out / k / f
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(b)
print("Verified both complete actual-emitter Rust source manifests and active bytes")
