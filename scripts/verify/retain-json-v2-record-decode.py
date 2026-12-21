#!/usr/bin/env python3
"""Retain only the bounded JSON v2 record projection's named evidence."""

from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import runpy
import stat
import sys


MAX_FILE = 1024 * 1024
MAX_TOTAL = 4 * 1024 * 1024
MAX_COUNT = 100
DIR = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
FILE = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
SOURCE = {
    "projection": "2480b48ab54b3de321a261b2d75aff253a440faff202dd301559bc2c87c6c42e",
    "authored": "43d19011b0678fb0cd792b35e608c100b6168dfdd5f076ad229fdbd37bbcff97",
}


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


@contextmanager
def directory(path, parent=None):
    fd = os.open(path, DIR, dir_fd=parent)
    try:
        yield fd
    finally:
        os.close(fd)


def identity(info):
    return (info.st_dev, info.st_ino, info.st_mode, info.st_nlink,
            info.st_size, info.st_mtime_ns, info.st_ctime_ns)


def read_named(root, name, limit=MAX_FILE):
    """Only a bounded single-link regular file directly in an owned directory."""
    with directory(root) as fd:
        before = os.stat(name, dir_fd=fd, follow_symlinks=False)
        if not stat.S_ISREG(before.st_mode) or before.st_nlink != 1 or not 0 <= before.st_size <= limit:
            raise ValueError("not a bounded single-link regular file")
        with os.fdopen(os.open(name, FILE, dir_fd=fd), "rb") as stream:
            opened = os.fstat(stream.fileno())
            if identity(opened) != identity(before):
                raise ValueError("file changed before read")
            result = stream.read(limit + 1)
            if len(result) != opened.st_size or identity(os.fstat(stream.fileno())) != identity(opened):
                raise ValueError("file changed during read")
        return result


def main(proof, driver, target):
    here = Path(__file__).resolve().parent
    generated = runpy.run_path(str(here / "verify-gbe-original-builtins.py"))["readable_project_files"]
    decoder = runpy.run_path(str(here / "verify-json-v2-record-decode.py"))
    files, problems, total = [], [], 0

    def keep(rel, contents):
        nonlocal total
        if len(files) >= MAX_COUNT or len(contents) > MAX_FILE or total + len(contents) > MAX_TOTAL:
            raise ValueError("named artifact exceeds retention bound")
        if any(r["path"] == rel.as_posix() for r in files):
            raise ValueError("duplicate artifact entry")
        out = target / rel
        out.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with out.open("xb") as stream:
            if stream.write(contents) != len(contents):
                raise ValueError("short artifact write")
        total += len(contents)
        files.append({"path": rel.as_posix(), "bytes": len(contents), "sha256": sha(contents)})

    def take(root, name, destination, *, required=False, expected=None):
        try:
            payload = read_named(root, name)
            if expected is not None and sha(payload) != expected:
                raise ValueError("named upstream or input digest differs")
            keep(destination / name, payload)
            return payload
        except FileNotFoundError:
            if required:
                problems.append(f"missing {destination / name}")
        except (OSError, ValueError) as exc:
            problems.append(f"{destination / name}: {exc}")
        return None

    status = take(driver, "verifier.status", Path("driver"), required=True)
    success = status == b"0\n"
    for name in ("verifier.stdout", "verifier.stderr", "compiler.commit", "compiler.tree", "compiler.sha256"):
        take(driver, name, Path("driver"), required=True)

    take(proof, "ATTRIBUTION.txt", Path("."), required=success)
    take(proof, "gobyexample-upstream-README.md", Path("."), required=success, expected=decoder["NOTICE_HASH"])
    provenance = take(proof, "provenance.json", Path("."), required=success)
    if provenance is not None:
        try:
            doc = json.loads(provenance)
            names = {"compiler_commit": "compiler.commit", "compiler_tree": "compiler.tree", "compiler_sha256": "compiler.sha256"}
            if any(doc[key] != read_named(driver, file, 256).decode().strip() for key, file in names.items()):
                raise ValueError("compiler SHA, tree or binary hash differs from the invoked candidate")
            if (doc["upstream_commit"], doc["upstream_json_sha256"], doc["projection_sha256"], doc["authored_sha256"]) != (
                    decoder["PIN"], decoder["JSON_HASH"], SOURCE["projection"], SOURCE["authored"]):
                raise ValueError("qualified input identity disagrees with the projected and authored cases")
        except (KeyError, TypeError, OSError, ValueError) as exc:
            problems.append(f"invalid proof provenance: {exc}")

    labels = ("go-build", "go", "translate", "debug-build", "debug", "release-build", "release")
    for sample, pin in SOURCE.items():
        sample_root = proof / sample
        destination = Path(sample)
        # Confirm the proof root and case are physical before their bounded
        # named-file and descriptor-snapshot readers look below them.
        try:
            with directory(proof) as outer, directory(sample, outer):
                pass
        except FileNotFoundError:
            if success:
                problems.append(f"missing {sample} evidence")
            continue
        except OSError as exc:
            problems.append(f"invalid {sample} evidence directory: {exc}")
            continue
        source = take(sample_root, "input.go.source", destination, required=success, expected=pin)
        for tag in labels:
            for suffix in ("stdout", "stderr", "status"):
                take(sample_root, f"{tag}.{suffix}", destination, required=success)
        for profile in ("debug", "release"):
            take(sample_root, f"{profile}.rustc-dep-info", destination, required=success)
        index = take(sample_root, "snapshot.json", destination, required=success)
        if source is not None and index is not None:
            try:
                frozen = generated(sample_root / "snapshot")
                chain = decoder["frozen_chain"](frozen, sample, source)
                expected = [{"path": "/".join(parts), "bytes": len(raw), "sha256": sha(raw)}
                            for parts, raw in sorted(frozen.items())]
                if json.loads(index) != {"chain": [p.as_posix() for p in chain], "files": expected}:
                    raise ValueError("retained frozen snapshot or active entry chain differs")
                for parts, raw in sorted(frozen.items()):
                    keep(destination / "snapshot" / Path(*parts), raw)
            except (KeyError, TypeError, OSError, ValueError, SystemExit) as exc:
                problems.append(f"invalid {sample} snapshot: {exc}")

    (target / "RETENTION.json").write_text(json.dumps({
        "files": files, "bytes": total, "problems": problems,
        "limits": {"count": MAX_COUNT, "file_bytes": MAX_FILE, "total_bytes": MAX_TOTAL},
        "scope": "two projected Go by Example record decode blocks and one separate authored control, not the whole lesson",
    }, sort_keys=True, indent=2) + "\n")
    return int(bool(problems))


if __name__ == "__main__":
    if len(sys.argv) != 4:
        raise SystemExit("usage: retain-json-v2-record-decode.py PROOF DRIVER FRESH_EVIDENCE")
    raise SystemExit(main(*(Path(p) for p in sys.argv[1:])))
