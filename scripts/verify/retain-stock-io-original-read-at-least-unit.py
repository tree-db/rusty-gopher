#!/usr/bin/env python3
"""Retain bounded named evidence for the exact stock external io.TestReadAtLeast."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "retain-stock-io-string-reader-seek.py"))
UNIT = runpy.run_path(str(HERE / "verify-stock-io-original-read-at-least-unit.py"))
directory, names, exact_read, need, digest, read_project = (
    BASE[k] for k in ("directory", "names", "exact_read", "need", "digest", "read_project")
)
prove_active_root = UNIT["prove_active_root"]
ROOT, NOTICE = UNIT["ROOT"], UNIT["BSD"]
SOURCES = {Path(p).name + ".source": UNIT["PINS"][p] for p in UNIT["FILES"]}
SCOPE = "only the unchanged stock external io.TestReadAtLeast; no production io or full suite claim"
RAW = ("stdout", "stderr", "exit-status")
DRIVER = {f"verifier.{kind}" for kind in RAW}
STAGES = {"go-stock-unit-compile", "go-stock-unit", "translate"}
for profile in ("debug", "release"):
    STAGES |= {f"{profile}-{kind}" for kind in ("compile", "listing", "direct")}
PROOF = set(SOURCES) | {
    "LICENSE-Go-Website", "generated.json", "physical.json", "receipt.json",
    "debug.rustc-dep-info", "release.rustc-dep-info",
} | {f"{stage}.{kind}" for stage in STAGES for kind in RAW}
MAX_FILES, MAX_ONE, MAX_TOTAL = 104, 1024 * 1024, 6 * 1024 * 1024


def check_snapshot(raw, files):
    expect = [{"path": "/".join(parts), "bytes": len(data), "sha256": digest(data)}
              for parts, data in sorted(files.items())]
    need(json.loads(raw["generated.json"]) == expect, "generated archive differs from sealed compiler output")


def verify_completed(raw, frozen, compiler):
    need(set(raw) == PROOF and bool(frozen), "successful replay omitted exact stock proof members")
    receipt = json.loads(raw["receipt.json"])
    need(receipt["scope"] == SCOPE and receipt["compiler_sha256"] == compiler and
         receipt["source_blob"] == "38bec8243e7baa5e76a6fb128ba204785b082cab" and
         receipt["source_sha256"] == SOURCES["io_test.go.source"] and
         receipt["original_active_source_pins"] == UNIT["PINS"] and
         receipt["stock_bsd_notice"] == NOTICE and
         receipt["other_original_roots"] == "53 units, 18 examples and 2 benchmarks excluded",
         "successful replay lacks the named original custody contract")
    chain, qualified, _ = prove_active_root(frozen)
    planned = json.loads(raw["physical.json"])
    need(planned == {"root": qualified, "source": UNIT["INPUT"],
                     "chain": {p.as_posix(): digest(frozen[p.parts]) for p in chain}},
         "retained receipt does not identify every linked original module")
    need(all(raw[x + ".exit-status"] == b"0\n" for x in STAGES),
         "successful replay has failed or missing stage status")
    go = raw["go-stock-unit.stdout"]
    root = ROOT.encode()
    need(re.findall(rb"(?m)^=== RUN   (\S+)$", go) == [root] and
         re.findall(rb"(?m)^--- PASS: (\S+) \(", go) == [root] and
         raw["go-stock-unit.stderr"] == b"", "native Go root or actual stderr differs")
    for profile in ("debug", "release"):
        need(receipt["rust"][profile] == {
            "root": qualified, "status": 0, "stderr_bytes": 0,
            "dep_info_sha256": digest(raw[profile + ".rustc-dep-info"]),
        }, "unexpected native Rust linkage receipt")
        need(raw[f"{profile}-listing.stdout"].splitlines() == [f"{qualified}: test".encode()] and
             f"test {qualified} ... ok\n".encode() in raw[f"{profile}-direct.stdout"] and
             b"1 passed; 0 failed" in raw[f"{profile}-direct.stdout"] and
             raw[f"{profile}-direct.stderr"] == b"", "exact generated root or actual stderr differs")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("proof", type=Path)
    ap.add_argument("driver", type=Path)
    ap.add_argument("destination", type=Path)
    ap.add_argument("compiler")
    p = ap.parse_args()
    need(re.fullmatch(r"[a-f0-9]{64}", p.compiler), "invalid checked compiler digest")
    kept, raw, frozen = {}, {}, {}
    total, omitted_unsealed = 0, False

    def take(parts, data):
        nonlocal total
        total += len(data)
        need(parts not in kept and len(kept) < MAX_FILES and len(data) <= MAX_ONE and total <= MAX_TOTAL,
             "original stock I/O retention bounds exceeded")
        kept[parts] = data

    with directory(p.driver) as fd:
        need(names(fd) == DRIVER, "unexpected or missing driver receipts")
        for name in sorted(DRIVER):
            take(("driver", name), exact_read(fd, name))
    driver_status = kept[("driver", "verifier.exit-status")]
    need(re.fullmatch(rb"[0-9]{1,3}\n", driver_status), "invalid replay driver status")
    complete = driver_status == b"0\n"
    if os.path.lexists(p.proof):
        with directory(p.proof) as fd:
            found = names(fd)
            need(found <= (PROOF | {"generated"}), "unexpected evidence root member")
            for name in sorted(found & PROOF):
                raw[name] = exact_read(fd, name)
                take(("replay", name), raw[name])
        if "generated" in found and "generated.json" in raw:
            frozen = read_project(p.proof / "generated")
            check_snapshot(raw, frozen)
            for parts, data in sorted(frozen.items()):
                take(("replay", "generated", *parts), data)
        elif "generated" in found:
            omitted_unsealed = True
    if "LICENSE-Go-Website" in raw:
        need(digest(raw["LICENSE-Go-Website"]) == NOTICE, "unverified original Go BSD notice")
    for name, pin in SOURCES.items():
        if name in raw:
            need(digest(raw[name]) == pin, "unverified original external Go file")
    if complete:
        verify_completed(raw, frozen, p.compiler)

    archive = p.destination / "proof"
    archive.mkdir(mode=0o700)
    for parts, data in sorted(kept.items()):
        path = archive.joinpath(*parts)
        path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        with path.open("xb") as stream:
            need(stream.write(data) == len(data), "incomplete checked evidence copy")
    print(json.dumps({
        "completed": complete, "total_bytes": total, "omitted_unsealed_generated": omitted_unsealed,
        "limits": {"count": MAX_FILES, "one_member": MAX_ONE, "total": MAX_TOTAL},
        "files": [{"path": "proof/" + "/".join(parts), "bytes": len(data), "sha256": digest(data)}
                  for parts, data in sorted(kept.items())],
    }, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
