#!/usr/bin/env python3
"""Restore only the exact existing pinned Go toolchain for current compiler tests.

The same individually authenticated preseed is later reused by the full
historical source/cache custody transaction. No other ZIP member is
materialized here. No executable, original native program or Rust is run
by this helper; the exact Go binary is verified for the current compiler
build/focused tests before any remaining large historical archive fetch.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import stat
import tarfile
import zipfile

ARTIFACT_ID = 17777774358
ARTIFACT_BYTES = 89017249
ARTIFACT_SHA = "a8a51576fb2b7d9991801fb9d03103ec2cf2663c3d79b595ef449c0125a7f7e1"
GO_TAR = "toolchain/go1.26.3.linux-amd64.tar.gz"
GO_TAR_BYTES = 66862230
GO_TAR_SHA = "2b2cfc7148493da5e73981bffbf3353af381d5f93e789c82c79aff64962eb556"
GO_BIN_BYTES = 15434598
GO_BIN_SHA = "d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65"

def require(ok, reason):
    if not ok:
        raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def raw(path, size, digest):
    require(path.is_absolute() and path.resolve(strict=True) == path
            and stat.S_ISREG(path.lstat().st_mode), "different physical pinned toolchain input")
    data = path.read_bytes()
    require(len(data) == size and sha(data) == digest, "different exact pinned toolchain input bytes")
    return data

def restore(artifact, output):
    outer = raw(artifact, ARTIFACT_BYTES, ARTIFACT_SHA)
    with zipfile.ZipFile(io.BytesIO(outer)) as z:
        matches = [item for item in z.infolist() if item.filename == GO_TAR]
        require(len(matches) == 1, "different exact preseed toolchain member roster")
        item = matches[0]
        require(item.orig_filename == GO_TAR and not item.is_dir()
                and stat.S_IFMT(item.external_attr >> 16) == stat.S_IFREG
                and not (item.flag_bits & 1) and item.file_size == GO_TAR_BYTES,
                "different exact regular preseed toolchain member")
        stored = z.read(item)
    require(len(stored) == GO_TAR_BYTES and sha(stored) == GO_TAR_SHA,
            "different exact original Go toolchain archive")
    require(output.is_absolute() and output.parent.resolve(strict=True) == output.parent
            and not os.path.lexists(output), "expected fresh current compiler-only toolchain directory")
    output.mkdir(mode=0o700)
    # Exact same safe data-filter extraction as the authenticated original
    # preseed restoration. Bound the tar census before writing any member.
    with tarfile.open(fileobj=io.BytesIO(stored), mode="r:gz") as t:
        items = t.getmembers()
        require(0 < len(items) <= 100000 and sum(m.size for m in items) <= 1024 * 1024 * 1024,
                "different bounded exact Go toolchain tar census")
        for member in items:
            name = PurePosixPath(member.name)
            require(not name.is_absolute() and name.parts and name.parts[0] == "go"
                    and ".." not in name.parts and member.size >= 0,
                    "different original toolchain member path")
        t.extractall(path=output, members=items, filter="data")
    go = output / "go/bin/go"
    require(os.access(go, os.X_OK), "different pinned executable Go compiler")
    raw(go, GO_BIN_BYTES, GO_BIN_SHA)
    raw(artifact, ARTIFACT_BYTES, ARTIFACT_SHA)
    with (output / "TOOLCHAIN-CUSTODY.json").open("x", encoding="utf-8") as out:
        json.dump({"schema": "go2rust-v1-current-compiler-retained-go-toolchain/v1",
            "artifact_id": ARTIFACT_ID, "artifact_bytes": ARTIFACT_BYTES,
            "artifact_sha256": ARTIFACT_SHA, "tar_member": GO_TAR,
            "tar_bytes": GO_TAR_BYTES, "tar_sha256": GO_TAR_SHA,
            "actual_go_binary": str(go), "actual_go_bytes": GO_BIN_BYTES,
            "actual_go_sha256": GO_BIN_SHA, "toolchain_acquired": False,
            "old_native_execution": False, "rust_execution": False,
            "executable_invoked_by_restore": False}, out, sort_keys=True, indent=2)
        out.write("\n")

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--artifact", required=True, type=Path)
    p.add_argument("--out", required=True, type=Path)
    a = p.parse_args()
    restore(a.artifact, a.out)

if __name__ == "__main__":
    main()
