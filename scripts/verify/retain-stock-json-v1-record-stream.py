#!/usr/bin/env python3
"""Retain bounded named v1 record-decode results, never compiler or test binaries."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy

BASE = runpy.run_path(str(Path(__file__).resolve().with_name("retain-stock-io-string-reader-seek.py")))
directory, names, exact_read, need, digest, read_project = (
    BASE[k] for k in ("directory", "names", "exact_read", "need", "digest", "read_project"))
NOTICE = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
SCOPES = {
    "stock": ("ExampleDecoder", 6231, "2745c3eac5bf5aac2d0913f65cb1535edd6358530d72ce99bd8df206c559e54e", "989d5a3cc8a12474f8a220d63c748eaa1eb56981ac0ff8dfcfcb530e4839c9e1"),
    "control": ("Example_jsonV1RecordRefill", 1092, "bf5d435f4fdfe17c2201af65f2a957e31d046d628186e41b277dff17945fb590", "35aab62e44b0bdab3e8c3429bce06fd0eb017de180f92a9aa484d4b17b7fa4b4"),
}
RAW = ("stdout", "stderr", "exit-status")
PROFILES = ("debug", "release")
MAX_MEMBERS, MAX_ONE, MAX_TOTAL = 150, 1024 * 1024, 6 * 1024 * 1024


def streams(tags):
    return {f"{t}.{k}" for t in tags for k in RAW}


def store_directory(path, allowed, children, complete, prefix, gather):
    with directory(path) as fd:
        scoped = names(fd)
        need(scoped <= allowed | children, "unknown output (not a bounded proof/member)")
        if complete:
            need(scoped == allowed | children, "completed replay lacks named raw proof")
        for name in sorted(scoped & allowed):
            gather((*prefix, name), exact_read(fd, name))
    return scoped & children


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    for name in ("proof", "driver", "destination"):
        arg.add_argument(name, type=Path)
    arg.add_argument("compiler_sha256")
    args = arg.parse_args()
    need(bool(re.fullmatch(r"[a-f0-9]{64}", args.compiler_sha256)), "bad compiler SHA")
    kept, skipped, total = {}, [], 0

    def take(parts, raw):
        nonlocal total
        total += len(raw)
        need(parts not in kept and len(raw) <= MAX_ONE and len(kept) < MAX_MEMBERS and total <= MAX_TOTAL,
             "JSON v1 archive bounds exceeded")
        kept[parts] = raw

    store_directory(args.driver, streams({"verifier"}), set(), True, ("driver",), take)
    status = kept["driver", "verifier.exit-status"]
    need(bool(re.fullmatch(rb"[0-9]{1,3}\n", status)), "bad verifier exit record")
    complete = status == b"0\n"

    def select(*parts):
        return kept[("replay", *parts)]

    if os.path.lexists(args.proof):
        canonical = {"LICENSE-Go-Website", "receipt.json"} | streams({"go-stock-canonical", "go-stock-canonical-compile"})
        found = store_directory(args.proof, canonical, set(SCOPES), complete, ("replay",), take)
    else:
        need(not complete, "completed proof missing")
        found = set()

    if ("replay", "LICENSE-Go-Website") in kept:
        need(digest(select("LICENSE-Go-Website")) == NOTICE and
             len(select("LICENSE-Go-Website")) == 1453, "wrong Go BSD notice")
    for label in sorted(found):
        picked = {"example_test.go.source", "generated.json", "physical.json"} | streams(
            {"go-selected", f"go-{label}-compile", "translate"}
            | {f"{mode}-{step}" for mode in PROFILES for step in ("compile", "listing", "direct")})
        picked |= {f"{mode}.rustc-dep-info" for mode in PROFILES}
        case = args.proof / label
        folders = store_directory(case, picked, {"generated"}, complete, ("replay", label), take)
        source = ("replay", label, "example_test.go.source")
        if source in kept:
            _, size, sha, _ = SCOPES[label]
            need(len(kept[source]) == size and digest(kept[source]) == sha, "wrong original or authored bytes")
        if "generated" in folders:
            if ("replay", label, "generated.json") not in kept:
                need(not complete, "completed Rust inventory missing")
                skipped.append(label + "/generated")
                continue
            frozen = read_project(case / "generated")
            listing = [{"path": "/".join(p), "bytes": len(b), "sha256": digest(b)}
                       for p, b in sorted(frozen.items())]
            need(listing == json.loads(select(label, "generated.json")), "retained crate differs from frozen inventory")
            for p, b in sorted(frozen.items()):
                take(("replay", label, "generated", *p), b)

    if complete:
        receipt = json.loads(select("receipt.json"))
        need(receipt == json.loads(kept["driver", "verifier.stdout"]) and
             kept["driver", "verifier.stderr"] == b"" and receipt["compiler_sha256"] == args.compiler_sha256,
             "success receipt does not match checked compiler and streams")
        need(select("go-stock-canonical.exit-status") == b"0\n" and
             select("go-stock-canonical.stderr") == b"", "canonical Go original was not successful")
        for label, (root, _, sha, want) in SCOPES.items():
            row = receipt["original" if label == "stock" else "separate_authored_control"]
            need(row["root"] == root and row["original"] is (label == "stock") and
                 row["source_sha256"] == sha and digest(row["capture"].encode()) == want == row["capture_sha256"],
                 "stock and authored expected captures are not clearly separated")
            physical = json.loads(select(label, "physical.json"))
            need(len(physical["chain"]) == 9 and {f"src/{s}.rs" for s in ("lib", "go_io", "go_example",
                 "go_slice", "go_string", "go_std", "go_json_v1_stream")} <= physical["chain"].keys(), "incomplete qualified native test source chain")
            for path, sha in physical["chain"].items():
                need(digest(select(label, "generated", *path.split("/"))) == sha, "physical source link differs")
            need(select(label, "go-selected.exit-status") == b"0\n" and
                 select(label, "go-selected.stderr") == b"", "selected native Go did not succeed")
            need(set(row["rust"]) == set(PROFILES), "proof does not include both Rust profiles")
            for mode in PROFILES:
                r = row["rust"][mode]
                need(r["root"] == physical["root"] and r["dep_info_sha256"] ==
                     digest(select(label, mode + ".rustc-dep-info")) and
                     select(label, mode + "-direct.exit-status") == b"0\n" and
                     select(label, mode + "-direct.stderr") == b"", "wrong live Rust profile or raw direct report")

    root = args.destination / "proof"
    root.mkdir(mode=0o700)
    for path, raw in sorted(kept.items()):
        leaf = root.joinpath(*path)
        leaf.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with leaf.open("xb") as w:
            need(w.write(raw) == len(raw), "partial bounded proof copy")
    print(json.dumps({"completed": complete, "bytes": total, "omitted_unsealed": skipped,
                      "files": [{"path": "proof/" + "/".join(p), "bytes": len(b), "sha256": digest(b)}
                                for p, b in sorted(kept.items())]}, sort_keys=True, indent=2))


if __name__ == "__main__":
    main()
