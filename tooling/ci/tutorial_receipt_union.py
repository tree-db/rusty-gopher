#!/usr/bin/env python3
"""Validate zero-exit default command receipts for one exact compiler identity.

Receipts can come from separate executions; this tool does not attest one run.
Expected nonzero exits, legal output reordering, and tests are separate proof classes.
"""

import argparse
import hashlib
import json
from pathlib import Path
import re

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
PROFILES = frozenset(("go", "debug", "release"))
SCHEMA = "rg-gbe-exact-receipts-v1"
SCOPE = "default-zero-exit-byte-exact-command"
INDEX = Path(__file__).resolve().parents[2] / "audits/go-by-example/source-index.json"
INDEX_BLOB = "1985af0274b2354e143737d695f3ae17cb6a57a2"
MAX_STREAM_BYTES = 1 << 20


def require(ok, msg):
    if not ok:
        raise ValueError(msg)


def hex_identity(value, n):
    return isinstance(value, str) and re.fullmatch(f"[0-9a-f]{{{n}}}", value) is not None


def decode_hex(text, limit):
    require(isinstance(text, str) and len(text) <= 2 * limit
            and len(text) % 2 == 0 and re.fullmatch("[0-9a-f]*", text) is not None,
            "malformed or oversized hex payload")
    return bytes.fromhex(text)


def git_blob_id(raw):
    return hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()


def source_index(rows):
    require(isinstance(rows, list) and len(rows) == 85, "expected the full 85-lesson source index")
    pinned = {}
    for row in rows:
        require(isinstance(row, dict), "malformed source-index row")
        path, blob, size = row.get("path"), row.get("sha"), row.get("size")
        match = re.fullmatch(r"examples/([a-z0-9-]+)/\1\.go", path) if isinstance(path, str) else None
        if path == "examples/testing-and-benchmarking/main_test.go":
            match = re.fullmatch(r"examples/([a-z0-9-]+)/main_test\.go", path)
        require(match is not None and hex_identity(blob, 40) and type(size) is int
                and 0 < size <= MAX_STREAM_BYTES, "malformed source-index identity")
        lesson = match[1]
        require(lesson not in pinned, f"duplicate source-index lesson: {lesson}")
        pinned[lesson] = (path, blob, size)
    return pinned


def checked_stream(row):
    require(isinstance(row, dict), "missing stream metadata")
    payload = decode_hex(row.get("hex"), MAX_STREAM_BYTES)
    require(row.get("sha256") == hashlib.sha256(payload).hexdigest(), "output digest mismatch")
    return payload


def union(rows, bundles, *, commit, tree, compiler_sha256):
    pinned = source_index(rows)
    require(hex_identity(commit, 40) and hex_identity(tree, 40) and hex_identity(compiler_sha256, 64),
            "invalid expected checkout or compiler identity")
    provenance = {"commit": commit, "tree": tree, "compiler_sha256": compiler_sha256,
                  "upstream": PIN, "profile": "default", "go": "go1.26.3 linux/amd64",
                  "rust": "1.93.1 x86_64-unknown-linux-gnu"}
    lessons = set()
    seen = set()
    require(bundles, "no receipts for the expected compiler")
    for bundle in bundles:
        require(isinstance(bundle, dict) and bundle.get("schema") == SCHEMA
                and bundle.get("provenance") == provenance, "stale or mismatched receipt provenance")
        records = bundle.get("records")
        require(isinstance(records, list) and records, "receipt bundle has no records")
        for record in records:
            require(isinstance(record, dict), "malformed workload record")
            lesson, workload = record.get("lesson"), record.get("workload")
            require(isinstance(lesson, str) and lesson in pinned, "unknown lesson in receipt")
            require(isinstance(workload, str) and re.fullmatch("[a-z0-9][a-z0-9._-]{0,79}", workload),
                    f"{lesson}: malformed workload identity")
            key = lesson, workload
            require(key not in seen, f"{lesson}/{workload}: duplicate workload receipt")
            seen.add(key)
            path, blob, size = pinned[lesson]
            # This schema attests only the original Go blob, not embedded files.
            require(lesson != "json", "json requires the opt-in Go experiment")
            require(lesson != "embed-directive", "embed-directive requires pinned auxiliary assets")
            require(not path.endswith("_test.go"), f"{lesson}: test-only source is not a default command")
            require(record.get("source_path") == path and record.get("source_blob") == blob,
                    f"{lesson}: mismatched pinned source identity")
            raw_source = decode_hex(record.get("source_hex"), size)
            require(len(raw_source) == size and
                    git_blob_id(raw_source) == blob,
                    f"{lesson}: source bytes do not match pinned blob")
            outcomes = record.get("outcomes")
            require(isinstance(outcomes, dict) and outcomes.keys() == PROFILES,
                    f"{lesson}/{workload}: expected Go, Rust debug, and Rust release")
            matched = []
            for outcome in outcomes.values():
                require(isinstance(outcome, dict) and type(outcome.get("exit")) is int and outcome["exit"] == 0,
                        f"{lesson}/{workload}: not a successful default runtime receipt")
                matched.append((checked_stream(outcome.get("stdout")), checked_stream(outcome.get("stderr"))))
            require(matched[0] == matched[1] == matched[2], f"{lesson}/{workload}: raw streams differ")
            lessons.add(lesson)
    return {"schema": "rg-gbe-exact-union-v1", "provenance": provenance,
            "scope": SCOPE, "execution_scope": "may-span-executions",
            "cohort": len(pinned), "matched_default_exact_lessons": sorted(lessons),
            "distinct_matched_default_exact_lessons": len(lessons), "matched_workloads": len(seen)}


def no_duplicate_json_keys(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, f"duplicate JSON key: {key}")
        result[key] = value
    return result


def read_json(path):
    return json.loads(path.read_bytes(), object_pairs_hook=no_duplicate_json_keys)


def read_frozen_index(raw):
    require(git_blob_id(raw) == INDEX_BLOB, "the pinned Go by Example source-index bytes changed")
    return json.loads(raw, object_pairs_hook=no_duplicate_json_keys)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--commit", required=True)
    p.add_argument("--tree", required=True)
    p.add_argument("--compiler-sha256", required=True)
    p.add_argument("receipts", type=Path, nargs="+")
    a = p.parse_args()
    try:
        result = union(read_frozen_index(INDEX.read_bytes()), [read_json(path) for path in a.receipts],
                       commit=a.commit, tree=a.tree, compiler_sha256=a.compiler_sha256)
    except (OSError, ValueError) as exc:
        p.exit(2, f"{exc}\n")
    print(json.dumps(result, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
