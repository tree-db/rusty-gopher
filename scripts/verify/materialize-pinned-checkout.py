#!/usr/bin/env python3
"""Archive only physically materialized, Git-pinned selected checkout files."""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import stat
import subprocess
import sys
import tarfile


def require(condition, message):
    if not condition:
        raise ValueError(message)


def selected_path(value):
    p = PurePosixPath(value)
    require(not p.is_absolute() and str(p) == value and
            all(part not in ("", ".", "..", ".git") for part in p.parts),
            "invalid selected path")
    return p


def blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode("ascii") + b"\0" + raw).hexdigest()


def checkout_git(checkout):
    checkout = Path(checkout)
    require(checkout.is_absolute() and checkout.resolve(strict=True) == checkout
            and checkout.is_dir(), "checkout is not a canonical directory")
    # Metadata commands only. Ignore inherited repository-local selection
    # variables; never change the caller's environment or contact a remote.
    env = dict(os.environ)
    names = subprocess.check_output(
        ["git", "rev-parse", "--local-env-vars"]).decode("ascii").splitlines()
    for name in names:
        env.pop(name, None)
    env.update(GIT_NO_LAZY_FETCH="1", GIT_TERMINAL_PROMPT="0", GIT_ALLOW_PROTOCOL="")
    def git(*args):
        return subprocess.check_output(
            ["git", "--no-replace-objects", "-c", "protocol.allow=never",
             "-C", str(checkout), *args], env=env)
    require(os.fsdecode(git("rev-parse", "--show-toplevel").rstrip(b"\n"))
            == str(checkout), "different checkout root")
    return git


def materialize(checkout, commit, root_tree, module, module_tree, archive, receipt):
    checkout = Path(checkout)
    require(checkout.is_absolute() and checkout.resolve(strict=True) == checkout
            and checkout.is_dir(), "checkout is not a canonical directory")
    mod = selected_path(module)
    require(mod.parts and mod != PurePosixPath("LICENSE"), "invalid module")
    for oid in (commit, root_tree, module_tree):
        require(re.fullmatch(r"[0-9a-f]{40}", oid), "invalid Git object pin")

    git = checkout_git(checkout)
    require(git("rev-parse", "HEAD").strip().decode("ascii") == commit, "different HEAD")
    require(git("rev-parse", "HEAD^{tree}").strip().decode("ascii") == root_tree,
            "different checkout tree")
    require(git("rev-parse", commit + ":" + module).strip().decode("ascii") == module_tree,
            "different module tree")
    listing = git("ls-tree", "-r", "-z", commit, "--", "LICENSE", module)
    require(listing.endswith(b"\0"), "no selected tree listing")
    rows = {}
    for item in listing[:-1].split(b"\0"):
        meta, name = item.split(b"\t", 1)
        mode, kind, oid = meta.decode("ascii").split(" ")
        rel = selected_path(name.decode("utf-8"))
        require(rel == PurePosixPath("LICENSE") or mod in rel.parents,
                "unexpected selected tree entry")
        require(kind == "blob" and mode in ("100644", "100755")
                and re.fullmatch(r"[0-9a-f]{40}", oid), "nonregular selected tree entry")
        require(rel not in rows, "duplicate selected tree entry")
        rows[rel] = (mode, oid)
    require(PurePosixPath("LICENSE") in rows and len(rows) > 1,
            "missing selected license or module files")
    dirs = {d for p in rows for d in p.parents if str(d) != "."}
    for d in dirs:
        p = checkout.joinpath(*d.parts)
        require(stat.S_ISDIR(p.lstat().st_mode) and p.resolve(strict=True) == p,
                "nonregular selected directory")
    actual_files, actual_dirs = set(), {mod}
    for parent, children, files in os.walk(checkout.joinpath(*mod.parts), followlinks=False):
        parent = Path(parent)
        for name in children:
            p = parent / name
            require(stat.S_ISDIR(p.lstat().st_mode) and p.resolve(strict=True) == p,
                    "nonregular physical module directory")
            actual_dirs.add(PurePosixPath(p.relative_to(checkout).as_posix()))
        for name in files:
            p = parent / name
            require(stat.S_ISREG(p.lstat().st_mode) and p.resolve(strict=True) == p,
                    "nonregular physical module file")
            actual_files.add(PurePosixPath(p.relative_to(checkout).as_posix()))
    require(actual_files == set(rows) - {PurePosixPath("LICENSE")} and
            actual_dirs == {d for d in dirs if d == mod or mod in d.parents},
            "physical module roster differs from pinned tree")

    checked = {}
    physical_modes = {}
    for rel, (mode, oid) in sorted(rows.items()):
        p = checkout.joinpath(*rel.parts)
        require(p.resolve(strict=True) == p, "noncanonical selected file")
        # Read inode and bytes from one non-followed regular file descriptor.
        fd = os.open(p, os.O_RDONLY | os.O_NOFOLLOW)
        with os.fdopen(fd, "rb") as f:
            before = os.fstat(f.fileno())
            require(stat.S_ISREG(before.st_mode), "nonregular selected file")
            pmode = stat.S_IMODE(before.st_mode)
            require(pmode & 0o7000 == 0 and bool(pmode & 0o111) == (mode == "100755"),
                    "physical executable mode differs from Git tree")
            raw = f.read()
            after = os.fstat(f.fileno())
            require((before.st_dev, before.st_ino, before.st_mode, before.st_size,
                     before.st_mtime_ns, before.st_ctime_ns) ==
                    (after.st_dev, after.st_ino, after.st_mode, after.st_size,
                     after.st_mtime_ns, after.st_ctime_ns) and len(raw) == before.st_size,
                    "selected file changed while reading")
        require(blob(raw) == oid, "physical selected blob differs from Git tree")
        checked[rel] = raw
        physical_modes[rel] = pmode

    # Fixed metadata and sorted names make the archive independent of checkout
    # timestamps, ownership and umask. Git's executable bit is preserved.
    archive = Path(archive)
    receipt = Path(receipt)
    with archive.open("xb") as f, tarfile.open(fileobj=f, mode="w", format=tarfile.PAX_FORMAT) as tar:
        for rel in sorted(dirs):
            info = tarfile.TarInfo(str(rel))
            info.type = tarfile.DIRTYPE
            info.mode = 0o755
            tar.addfile(info)
        for rel, raw in checked.items():
            info = tarfile.TarInfo(str(rel))
            info.mode = 0o755 if rows[rel][0] == "100755" else 0o644
            info.size = len(raw)
            tar.addfile(info, io.BytesIO(raw))
    with tarfile.open(archive, "r:") as tar:
        members = tar.getmembers()
        require(len(members) == len(rows) + len(dirs) and
                len({m.name for m in members}) == len(members), "archive roster differs")
        require({PurePosixPath(m.name) for m in members if m.isdir()} == dirs and
                {PurePosixPath(m.name) for m in members if m.isfile()} == set(rows),
                "archive selected roster differs")
        for m in members:
            rel = PurePosixPath(m.name)
            if m.isdir():
                require(m.mode == 0o755 and m.size == 0, "archive directory mode differs")
            else:
                require(m.mode == (0o755 if rows[rel][0] == "100755" else 0o644)
                        and tar.extractfile(m).read() == checked[rel], "archive file differs")
    with receipt.open("x", encoding="utf-8") as f:
        json.dump({"method": "pinned-physical-checkout-v1", "commit": commit,
                   "tree": root_tree, "module": module, "module_tree": module_tree,
                   "archive_sha256": hashlib.sha256(archive.read_bytes()).hexdigest(),
                   "files": {str(rel): {"git": oid, "mode": mode,
                       "physical_mode": f"{physical_modes[rel]:04o}",
                       "bytes": len(checked[rel]), "sha256": hashlib.sha256(checked[rel]).hexdigest()}
                       for rel, (mode, oid) in sorted(rows.items())}}, f, sort_keys=True, indent=2)
        f.write("\n")


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "--metadata":
        git = checkout_git(sys.argv[2])
        pins = [git("rev-parse", item).strip().decode("ascii") for item in ("HEAD", "HEAD^{tree}")]
        require(all(re.fullmatch(r"[0-9a-f]{40}", pin) for pin in pins), "invalid checkout metadata")
        print(*pins)
        raise SystemExit(0)
    parser = argparse.ArgumentParser(description=__doc__)
    for field in ("checkout", "commit", "root_tree", "module", "module_tree", "archive", "receipt"):
        parser.add_argument(field)
    opts = parser.parse_args()
    materialize(**vars(opts))
