"""Validate default zero-exit byte-exact GBE pure-batch receipts."""

import argparse
import hashlib
from importlib.util import module_from_spec, spec_from_file_location
import json
from pathlib import Path
import re
import sys

# Keep -I; load the named repository sibling without widening sys.path.
_sibling_spec = spec_from_file_location("tutorial_receipt_union", Path(__file__).with_name("tutorial_receipt_union.py"))
assert _sibling_spec is not None and _sibling_spec.loader is not None
_sibling = module_from_spec(_sibling_spec)
_sibling_spec.loader.exec_module(_sibling)
sys.modules[_sibling_spec.name] = _sibling

from tutorial_receipt_union import (
    INDEX, MAX_STREAM_BYTES, PIN, PROFILES, SCHEMA, SCOPE, git_blob_id, hex_identity,
    no_duplicate_json_keys, read_frozen_index, require, source_index, union,
)

UPSTREAM_TREE = "b2e29374077e9a7dd44729af89f35cfa415b945f"
ALLOWLIST = INDEX.with_name("batch-safe-run.txt")
BATCH_SCHEMA = "rusty-gopher-gbe-pure-batch-v1"
LINK_FIELDS = {"compiler-commit": "commit", "compiler-tree": "tree",
               "compiler-sha256": "compiler_sha256"}


CHECKOUT_FIELDS = {"compiler-commit": "compiler_commit", "compiler-tree": "compiler_tree"}


def default_batch_ids(raw):
    rows = [tuple(line.split()) for line in raw.splitlines()
            if line.strip() and not line.lstrip().startswith("#")]
    require(all(len(row) == 2 and row[0] in ("default", "heap") for row in rows)
            and len(rows) == len(set(rows)), "invalid checked-in pure-batch allowlist")
    return {name for profile, name in rows if profile == "default"}


def inspect_batch(index, summary, ledger, load_source, load_stream, linkage, *, expected, allowlist):
    require(isinstance(ledger, bytes), "expected exact pure-batch ledger bytes")
    rows = [json.loads(line, object_pairs_hook=no_duplicate_json_keys) for line in ledger.splitlines()]
    pinned = source_index(index)
    require(isinstance(summary, dict) and summary.get("schema") == BATCH_SCHEMA,
            "unsupported pure-batch receipt format")
    require(summary.get("upstream_commit") == PIN and summary.get("upstream_tree") == UPSTREAM_TREE,
            "stale pure-batch upstream")
    actual_sha = summary.get("compiler_sha256")
    require(hex_identity(actual_sha, 64) and summary.get("compiler_unchanged") is True,
            "invalid or changed pure-batch compiler")
    if expected.get("compiler_sha256") is not None:
        require(actual_sha == expected["compiler_sha256"], "stale pure-batch compiler SHA256")
    bound = "results_sha256" in summary
    if bound:
        digest = summary["results_sha256"]
        require(hex_identity(digest, 64) and hashlib.sha256(ledger).hexdigest() == digest,
                "pure-batch results ledger digest mismatch")
    rust = summary.get("rust")
    require(summary.get("profile") == "default" and summary.get("go") == "go version go1.26.3 linux/amd64"
            and isinstance(rust, str) and re.match(r"rustc 1\.93\.1 \(", rust)
            and re.findall(r"^host: (.+)$", rust, re.M) == ["x86_64-unknown-linux-gnu"],
            "wrong pure-batch profile or toolchain")
    selected = summary.get("selected")
    require(isinstance(selected, list) and selected and all(isinstance(x, str) and x in pinned for x in selected)
            and len(set(selected)) == len(selected) and len(rows) == len(selected)
            and summary.get("counts") == {"verified": len(selected)}, "incomplete pure-batch inventory")
    require(set(selected) <= default_batch_ids(allowlist), "selection outside default pure-batch allowlist")
    for field, key in LINK_FIELDS.items():
        if field in linkage:
            require(hex_identity(linkage[field], 64 if key == "compiler_sha256" else 40),
                    f"malformed producer field: {field}")
            if expected.get(key) is not None:
                require(linkage[field] == expected[key], f"mismatched producer field: {field}")
    checkout = {field: summary[key] for field, key in CHECKOUT_FIELDS.items() if key in summary}
    require(not checkout or (checkout.keys() == CHECKOUT_FIELDS.keys()
            and all(hex_identity(value, 40) for value in checkout.values())),
            "incomplete or malformed batch compiler checkout")
    for field, value in checkout.items():
        if field in linkage:
            require(value == linkage[field], f"batch receipt disagrees with {field}")
        if expected.get(LINK_FIELDS[field]) is not None:
            require(value == expected[LINK_FIELDS[field]], f"stale batch checkout: {field}")
    if "compiler-sha256" in linkage:
        require(linkage["compiler-sha256"] == actual_sha, "producer binary SHA disagrees with batch")

    records = []
    seen = set()
    for row in rows:
        name = row.get("id") if isinstance(row, dict) else None
        require(name in selected and name not in seen and row.get("profile") == "default"
                and row.get("status") == "verified", "missing or duplicate verified lesson")
        if bound:
            require(row.get("compiler_sha256") == actual_sha, f"{name}: stale ledger compiler SHA256")
        for field, value in checkout.items():
            require(row.get(CHECKOUT_FIELDS[field]) == value, f"{name}: stale ledger checkout: {field}")
        seen.add(name)
        path, blob, size = pinned[name]
        require(not path.endswith("_test.go"), "test-only source is not a default command")
        source = load_source(path)
        require(isinstance(source, bytes) and len(source) == size and git_blob_id(source) == blob,
                f"{name}: changed original source bytes")
        src_hash = hashlib.sha256(source).hexdigest()
        admission, native = row.get("admission"), row.get("native")
        for stage in (admission, native):
            require(isinstance(stage, dict) and stage.get("go_path") == path and stage.get("git_blob") == blob
                    and stage.get("go_sha256") == src_hash and stage.get("id") == name
                    and stage.get("profile") == "default", f"{name}: changed source receipt")
        require(admission.get("status") == "admitted" and type(admission.get("exit")) is int
                and admission["exit"] == 0 and native.get("stage") == "runtime"
                and native.get("status") == "verified", f"{name}: missing admission/runtime evidence")
        outcomes = native.get("outcomes")
        require(isinstance(outcomes, dict) and outcomes.keys() == PROFILES,
                f"{name}: missing Go, Rust debug or Rust release")
        normalized = {}
        raw = []
        for profile in sorted(PROFILES):
            receipt = outcomes[profile]
            require(isinstance(receipt, dict) and type(receipt.get("exit")) is int and receipt["exit"] == 0,
                    f"{name}/{profile}: missing successful exit")
            streams = {}
            for stream in ("stdout", "stderr"):
                data = load_stream(name, profile, stream)
                require(isinstance(data, bytes) and len(data) <= MAX_STREAM_BYTES,
                        f"{name}/{profile}: missing or oversized raw {stream}")
                digest = hashlib.sha256(data).hexdigest()
                require(digest == receipt.get(stream + "_sha256"),
                        f"{name}/{profile}: {stream} differs from emitted digest")
                streams[stream] = {"hex": data.hex(), "sha256": digest}
            raw.append(tuple(streams[s]["hex"] for s in ("stdout", "stderr")))
            normalized[profile] = dict(exit=0, **streams)
        require(raw[0] == raw[1] == raw[2], f"{name}: raw streams differ across profiles")
        records.append(dict(lesson=name, workload="pure-batch-no-input", source_path=path, source_blob=blob,
                            source_hex=source.hex(), outcomes=normalized))
    require(seen == set(selected), "pure-batch result IDs differ from selection")
    missing = [f"missing producer field: {k}" for k in LINK_FIELDS if k not in linkage]
    missing += [f"missing trusted expected {k}" for k in LINK_FIELDS.values() if expected.get(k) is None]
    missing += [f"missing batch checkout field: {field}" for field in CHECKOUT_FIELDS if field not in checkout]
    if not bound:
        missing.append("missing producer field: results_sha256")
    validation = {"schema": "rg-gbe-pure-batch-inspection-v1", "scope": SCOPE, "cohort": len(pinned),
                  "inspected_exact_source_and_streams": sorted(seen), "count_blockers": missing}
    if missing:
        return validation, None
    p = dict(expected, upstream=PIN, profile="default", go="go1.26.3 linux/amd64",
             rust="1.93.1 x86_64-unknown-linux-gnu")
    bundle = dict(schema=SCHEMA, provenance=p, records=records)
    validation["same_run_union"] = union(index, [bundle], **expected)
    return validation, bundle


def contained_bytes(root, name, limit=MAX_STREAM_BYTES):
    p = root / name
    require(p.resolve() == p and p.is_file() and p.stat().st_size <= limit,
            f"missing, symlinked or oversized artifact member: {name}")
    return p.read_bytes()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("artifact_root", type=Path)
    parser.add_argument("original_source_root", type=Path)
    parser.add_argument("--emit-bundle", action="store_true",
                        help="print a countable union input JSON instead of the inspection report")
    for field in ("commit", "tree", "compiler-sha256"):
        parser.add_argument("--" + field)
    args = parser.parse_args()
    expected = {k: getattr(args, k) for k in LINK_FIELDS.values()}
    try:
        root = args.artifact_root.resolve(strict=True)
        source = args.original_source_root.resolve(strict=True)
        # Current extended shards live under default/, but older developer
        # archives have the v1 summary and streams at the artifact root.
        batch = root / "default" if (root / "default").is_dir() else root
        index = read_frozen_index(INDEX.read_bytes())
        summary = json.loads(contained_bytes(batch, "summary.json"), object_pairs_hook=no_duplicate_json_keys)
        ledger = contained_bytes(batch, "results.jsonl", 8 * MAX_STREAM_BYTES)
        linkage = {k: contained_bytes(root, k, 200).decode("ascii").strip()
                   for k in LINK_FIELDS if (root / k).exists() or (root / k).is_symlink()}
        result, bundle = inspect_batch(index, summary, ledger, lambda p: contained_bytes(source, p),
                                  lambda n, p, s: contained_bytes(batch, f"transcripts/{n}/{p}.{s}"),
                                  linkage, expected=expected, allowlist=ALLOWLIST.read_text())
    except (OSError, ValueError) as exc:
        parser.exit(2, f"{exc}\n")
    if args.emit_bundle:
        if bundle is None:
            parser.exit(2, "; ".join(result["count_blockers"]) + "\n")
        print(json.dumps(bundle, indent=2, sort_keys=True))
    else:
        print(json.dumps(result, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
