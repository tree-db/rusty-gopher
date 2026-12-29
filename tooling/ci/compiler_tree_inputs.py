"""Verify selected local Go compiler inputs against the recorded Git tree."""

import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat
import subprocess
import sys

BUILD_ENV = {"GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
             "GOTOOLCHAIN": "local", "GOOS": "linux", "GOARCH": "amd64",
             "GOAMD64": "v1", "CGO_ENABLED": "0"}
SOURCE_FIELDS = ("GoFiles", "CgoFiles", "CFiles", "CXXFiles", "MFiles", "HFiles",
                 "FFiles", "SFiles", "SwigFiles", "SwigCXXFiles", "SysoFiles", "EmbedFiles")
MODULE_PATH = "example.invalid/go2rust"


def demand(ok, detail):
    if not ok:
        raise ValueError(detail)


def decode_packages(raw):
    decoder = json.JSONDecoder()
    entries = []
    i = 0
    while i < len(raw):
        i += len(raw[i:]) - len(raw[i:].lstrip())
        if i < len(raw):
            entry, i = decoder.raw_decode(raw, i)
            entries.append(entry)
    return entries


def tracked_regular_blobs(raw):
    blobs = {}
    for line in raw.split(b"\0"):
        if not line:
            continue
        attrs, name = line.split(b"\t", 1)
        mode, kind, blob = attrs.split()
        if kind == b"blob" and mode in {b"100644", b"100755"}:
            blobs[os.fsdecode(name)] = blob.decode("ascii")
    return blobs


def git_blob(raw):
    return hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()


def verify_tracked_tree(root, commit):
    """Verify physical checkout bytes independently of index and worktree flags."""
    demand(re.fullmatch("[0-9a-f]{40}", commit), "invalid recorded compiler commit")
    raw = subprocess.check_output(
        ["git", "--no-replace-objects", "ls-tree", "-rlz", "--full-tree", commit], cwd=root)
    physical_parents = set()
    for entry in raw.split(b"\0"):
        if not entry:
            continue
        fields, name = entry.split(b"\t", 1)
        mode, kind, blob, size = fields.split()
        rel = os.fsdecode(name)
        path = root / rel
        demand(kind == b"blob" and mode in {b"100644", b"100755"},
               f"unexpected tracked qualification entry: {rel}")
        expected_size = int(size)
        if path.parent not in physical_parents:
            demand(path.parent.resolve() == path.parent, f"symlinked tracked qualification path: {rel}")
            physical_parents.add(path.parent)
        try:
            fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
            with os.fdopen(fd, "rb") as stream:
                info = os.fstat(fd)
                demand(stat.S_ISREG(info.st_mode) and bool(info.st_mode & stat.S_IXUSR) == (mode == b"100755"),
                       f"tracked qualification file type or mode differs: {rel}")
                demand(info.st_size == expected_size, f"tracked qualification size differs: {rel}")
                data = stream.read(expected_size + 1)
                after = path.lstat()
                demand(os.path.samestat(info, after) and info.st_mtime_ns == after.st_mtime_ns,
                       f"tracked qualification input changed during read: {rel}")
        except OSError as exc:
            raise ValueError(f"unreadable tracked qualification input: {rel}") from exc
        demand(git_blob(data).encode("ascii") == blob, f"tracked qualification bytes differ: {rel}")


def verify_inputs(root, goroot, gomod, env, packages, tracked, read, present):
    for key, expect in BUILD_ENV.items():
        demand(env.get(key) == expect, f"build environment differs at {key}")
    demand(gomod == str(root / "go.mod"), "unexpected active Go module descriptor")
    selected = {"go.mod"}
    # Go build may consume the main package's default.pgo under -pgo=auto.
    for name in ("go.sum", "default.pgo"):
        if name in tracked or present(name):
            selected.add(name)
    have_main = False
    for pkg in packages:
        demand(isinstance(pkg, dict) and not any(pkg.get(x) for x in ("Error", "DepsErrors", "Incomplete", "BinaryOnly")),
               "incomplete Go package inventory")
        if pkg.get("Standard") and pkg.get("Goroot"):
            demand(isinstance(pkg.get("Dir"), str) and Path(pkg["Dir"]).is_relative_to(goroot / "src"),
                   "standard package is outside the active toolchain")
            continue
        directory = pkg.get("Dir")
        mod = pkg.get("Module")
        demand(isinstance(directory, str) and isinstance(mod, dict) and mod.get("Main") is True
               and mod.get("Path") == MODULE_PATH and mod.get("Dir") == str(root) and not mod.get("Replace"),
               "nonstandard package is outside the compiler main module")
        directory = Path(directory)
        demand(directory.is_relative_to(root), "compiler package is outside the tested checkout")
        relative = directory.relative_to(root)
        if pkg.get("ImportPath") == MODULE_PATH and not pkg.get("DepOnly"):
            demand(relative == Path(".") and pkg.get("Name") == "main", "unexpected compiler root package")
            have_main = True
        for field in SOURCE_FIELDS:
            names = pkg.get(field, [])
            demand(isinstance(names, list), f"malformed Go input list: {field}")
            for name in names:
                demand(isinstance(name, str) and name and not PurePosixPath(name).is_absolute()
                       and ".." not in PurePosixPath(name).parts, f"unsafe Go input path: {name}")
                selected.add((relative / name).as_posix())
    demand(have_main, "Go list never identified the compiler root")
    for relative in sorted(selected):
        demand(relative in tracked, f"selected Go build input not tracked in tested tree: {relative}")
        demand(git_blob(read(relative)) == tracked[relative], f"selected Go build bytes differ: {relative}")
    return selected


def inspect_checkout(commit):
    root = Path.cwd()
    demand(re.fullmatch("[0-9a-f]{40}", commit), "invalid recorded compiler commit")
    env = dict(os.environ)
    # Reject before asking Go to inspect packages using a different resolver.
    for key, expect in BUILD_ENV.items():
        demand(env.get(key) == expect, f"build environment differs at {key}")
    goroot = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
    gomod = subprocess.check_output(["go", "env", "GOMOD"], text=True).strip()
    packages = decode_packages(subprocess.check_output(
        ["go", "list", "-deps", "-json", "-trimpath", "-buildvcs=false", "."], text=True))
    tracked = tracked_regular_blobs(subprocess.check_output(
        ["git", "--no-replace-objects", "ls-tree", "-rz", "--full-tree", commit]))

    def read(rel):
        path = root / rel
        demand(path.resolve() == path and path.is_file(), f"symlinked or missing Go build input: {rel}")
        return path.read_bytes()

    def present(rel):
        path = root / rel
        return path.exists() or path.is_symlink()

    return verify_inputs(root, goroot, gomod, env, packages, tracked, read, present)


def main():
    if len(sys.argv) != 2:
        raise SystemExit("usage: compiler_tree_inputs.py COMPILER_COMMIT")
    try:
        inspect_checkout(sys.argv[1])
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        raise SystemExit(f"compiler-tree linkage unavailable: {exc}") from None


if __name__ == "__main__":
    main()
