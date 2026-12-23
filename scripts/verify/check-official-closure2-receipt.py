#!/usr/bin/env python3
"""Authenticate the existing fixed-cohort closure2 receipt, without running it twice."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import stat

SOURCE = "1d2ecdbb24c896cebf3e066c3fec79bc8cd84b3d44a6ef5636b8e18ba52f89bb"
HARNESS = "a51e70082b44e158392dc4d99dfbd73b2abf2eb75caf17c8c99cd5f2035c781b"
ROOT = "Test/closure2.go"
MODULE = "example.invalid/official-go-run-case"

if not __debug__:
    raise SystemExit("closure2 qualification requires assertions")


def sha(b):
    return hashlib.sha256(b).hexdigest()


def read(path, cap=1024 * 1024):
    flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
    with os.fdopen(os.open(path, flags), "rb") as f:
        first = os.fstat(f.fileno())
        assert stat.S_ISREG(first.st_mode) and 0 <= first.st_size <= cap, path
        data = f.read(cap + 1)
        last = os.fstat(f.fileno())
        key = lambda s: (s.st_dev, s.st_ino, s.st_mode, s.st_nlink, s.st_size, s.st_mtime_ns, s.st_ctime_ns)
        assert len(data) == first.st_size and key(first) == key(last), path
    return data


def verify(work, compiler, revision, tree):
    work = work.resolve(strict=True)
    assert re.fullmatch(r"[0-9a-f]{40}", revision) and re.fullmatch(r"[0-9a-f]{40}", tree)
    with compiler.open("rb") as f:
        compiler_digest = hashlib.file_digest(f, "sha256").hexdigest()
    manifest = read(work / "cohort.json")
    spec = json.loads(manifest)
    selected = [r for r in spec["cases"] if r["role"] == "selected"]
    assert len(selected) == 26 and spec["version"] == "go1.26.3" and spec["target"] == "linux/amd64"
    assert spec["testdir_harness_sha256"] == HARNESS
    assert [r for r in selected if r["name"] == "closure2.go"] == [
        {"name": "closure2.go", "role": "selected", "directive": "run", "sha256": SOURCE, "output_sha256": None},
    ]

    log = read(work / "official.jsonl")
    events = [json.loads(line) for line in log.splitlines()]
    assert [(r["Package"], r["Action"]) for r in events if r.get("Test") == ROOT and
            r["Action"] in ("run", "pass", "fail", "skip")] == [
        ("cmd/internal/testdir", "run"), ("cmd/internal/testdir", "pass"),
    ]
    report = json.loads(read(work / "summary.json"))
    assert report["compiler_source_revision"] == revision and report["compiler_sha256"] == compiler_digest
    assert report["manifest_sha256"] == sha(manifest) and report["official_log_sha256"] == sha(log)
    assert report["go"] == "go version go1.26.3 linux/amd64" and report["rustc"].split()[:2] == ["rustc", "1.93.1"]
    assert report["selected"] == 26
    [row] = [r for r in report["results"] if r["name"] == "closure2.go"]
    if row.get("status") != "pass":
        raise SystemExit("unchanged closure2 did not pass the fixed runner: " + json.dumps(
            {"status": row.get("status"), "first_diagnostic": str(row.get("first_diagnostic"))[:500]}, sort_keys=True))
    assert row["source_mapping"] == row["official"] == "pass" and row["role"] == "selected"
    assert row["source_sha256"] == SOURCE and row["official_output_sha256"] == sha(b"")
    assert re.fullmatch(r"[0-9a-f]{64}", row["rust_source_sha256"])

    case = work / "closure2"
    assert case.resolve(strict=True) == case and read(case / "official.out", 32) == b""
    def raw_exit(label, combined=False):
        assert read(case / (label + ".status"), 32) == b"0\n"
        assert read(case / (label + ".stdout"), 32) == b""
        if not combined:
            assert read(case / (label + ".stderr"), 32) == b""

    raw_exit("go-combined", True)
    raw_exit("go-split")
    mapping = read(case / "go2rust-manifest.json")
    table = json.loads(mapping)
    assert table["schema"] == "go2rust-manifest/v1" and not table.get("test_only_packages")
    assert table["files"] == [{"go": "closure2.go", "rust": "src/ported/closure2.rs",
                               "role": "production", "package": MODULE, "sha256": SOURCE}]
    dep_alias = "src/groups/p_" + sha(MODULE.encode())[:16] + "/../../ported/closure2.rs"

    profiles = row["profiles"]
    assert set(profiles) == {"debug", "release"}
    receipts = {}
    for mode in sorted(profiles):
        p = profiles[mode]
        assert p["status"] == "pass" and p["compiled_as_rust"] == "proved"
        assert p["combined_output_equal"] is True and p["streams_also_equal"] is True
        assert all(type(p[k]) is int and p[k] == 0 for k in ("build_returncode", "combined_returncode", "split_returncode"))
        raw_exit(mode + "-combined", True)
        raw_exit(mode + "-split")
        dep = read(case / (mode + ".rustc-dep-info"), 64 * 1024)
        assert sha(dep) == p["rustc_dep_info_sha256"]
        [inputs] = [r.split(": ", 1)[1] for r in dep.decode().splitlines()
                    if re.match(r"^/.*/deps/go2rust_output-[0-9a-f]+: ", r)]
        tokens = [re.sub(r"\\(.)", r"\1", t) for t in re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)]
        assert any(z == "src/ported/closure2.rs" or z == dep_alias or
                   z.endswith("/src/ported/closure2.rs") or z.endswith("/" + dep_alias) for z in tokens)
        assert re.fullmatch(r"[0-9a-f]{64}", p["rustc_code_probe_sha256"])
        receipts[mode] = {"status": "pass", "stdout_bytes": 0, "stderr_bytes": 0,
                          "rustc_dep_info_sha256": sha(dep), "rustc_code_probe_sha256": p["rustc_code_probe_sha256"]}

    return {"revision": revision, "tree": tree, "compiler_sha256": compiler_digest, "original_go_source_sha256": SOURCE,
            "original_go_root": ROOT, "native_go_stdout_bytes": 0, "native_go_stderr_bytes": 0,
            "frozen_rust_source_sha256": row["rust_source_sha256"], "source_mapping_sha256": sha(mapping),
            "existing_fixed_selected": 26, "profiles": receipts, "second_replay": False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("cohort", type=Path)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("revision")
    parser.add_argument("tree")
    a = parser.parse_args()
    print(json.dumps(verify(a.cohort, a.compiler, a.revision, a.tree), indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
