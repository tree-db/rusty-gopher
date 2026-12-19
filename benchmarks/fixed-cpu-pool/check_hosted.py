#!/usr/bin/env python3
"""Validate that an informational hosted benchmark receipt is complete."""
import argparse
from collections import defaultdict
import csv
import hashlib
import itertools
import json
import math
from pathlib import Path

CASES = {"idle", "fine", "coarse"}
VARIANTS = {("go", "fresh"), ("go", "reused"), ("rust", "fresh"), ("rust", "reused")}
ROUND_COUNT, WARMUP_COUNT, SAMPLE_COUNT = 4, 1, 3
IDENTITY = ["case", "cores", "round", "order", "language", "protocol"]


def need(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def rows(path, names):
    with path.open(newline="") as file:
        reader = csv.DictReader(file, delimiter="\t")
        need(reader.fieldnames == names, ("invalid columns", path.name))
        yield from reader


def check(data, raw_rows, equality_rows, summary):
    need((data["rounds"], data["warmups"], data["inner_samples"]) ==
         (ROUND_COUNT, WARMUP_COUNT, SAMPLE_COUNT), "wrong hosted repeat counts")
    masks = set(data["cpu_masks"])
    need(masks in ({"one"}, {"one", "four"}), "invalid core matrix")
    skip = data["four_core_skip_reason"]
    need((masks == {"one", "four"} and skip is None) or
         (masks == {"one"} and isinstance(skip, str) and bool(skip)),
         "a four-core result must exist or have an explicit skip reason")
    cpus = data["cpu_masks"].get("four", data["cpu_masks"]["one"]).split(",")
    expected_width = 4 if "four" in masks else 1
    need(len(cpus) == len(set(cpus)) == expected_width and cpus[0] == data["cpu_masks"]["one"]
         and all(cpu.isdigit() for cpu in cpus), "reported CPU mask width does not match its label")
    topo = data["topology"]
    need(len(topo) == expected_width and [row["cpu"] for row in topo] == list(map(int, cpus)),
         "topology does not identify every selected CPU")
    if "four" in masks:
        need(len({row["socket"] for row in topo}) == 1 and len({row["core_id"] for row in topo}) == 4 and
             all(type(row[k]) is int and row[k] >= 0 for row in topo for k in ("socket", "core_id")),
             "the four-core result does not identify four physical cores on one socket")
        quota = data["cpu_quota"]["effective_visible_cores"]
        need(quota is None or quota >= 4, "four-core result conflicts with the visible CPU quota")
    need(set(data["expected_indexed_values"]) == CASES, "missing expected indexed values")
    need(set(summary) == {f"{case}/{mode}" for case, mode in itertools.product(CASES, masks)},
         "missing matched summary")
    for row in summary.values():
        need(set(row) == {f"{a}_{b}_ns" for a,b in VARIANTS} |
             {"fresh_rust_over_go_paired", "reused_rust_over_go_paired",
              "go_fresh_over_reused_paired", "rust_fresh_over_reused_paired"} and
             all(type(v) in (int,float) and math.isfinite(v) and v > 0 for v in row.values()),
             "incomplete or unsafe summary")

    expected = {(a,b,r,e,f) for a,b,r,(e,f) in
                itertools.product(CASES, masks, range(ROUND_COUNT), VARIANTS)}
    keys = defaultdict(set)
    orders = {}
    for row in raw_rows:
        key = row["case"], row["cores"], int(row["round"]), row["language"], row["protocol"]
        sample, order = int(row["sample"]), int(row["order"])
        need(key in expected and 0 <= sample < SAMPLE_COUNT and 0 <= order < len(VARIANTS),
             "raw observation outside matrix")
        need(sample not in keys[key] and int(row["ns"]) > 0, "duplicate or invalid timing")
        need(orders.setdefault(key, order) == order, "inconsistent counterbalance order")
        keys[key].add(sample)
    need(set(keys) == expected and all(len(v) == SAMPLE_COUNT for v in keys.values()),
         "incomplete raw paired observations")
    for case, mask, r in itertools.product(CASES, masks, range(ROUND_COUNT)):
        need({orders[case,mask,r,e,f] for e,f in VARIANTS} == set(range(len(VARIANTS))),
             "incomplete counterbalance order")

    hashes = {case: hashlib.sha256(json.dumps(values, separators=(",", ":")).encode()).hexdigest()
              for case, values in data["expected_indexed_values"].items()}
    checked = set()
    for row in equality_rows:
        key = row["case"], row["cores"], int(row["round"]), row["language"], row["protocol"]
        need(key in expected and key not in checked and orders[key] == int(row["order"]),
             "missing/duplicate native equality observation")
        need(int(row["matched_iterations"]) == WARMUP_COUNT + SAMPLE_COUNT and
             row["observed_indexed_values_sha256"] == hashes[row["case"]],
             "unmatched indexed result or iteration")
        checked.add(key)
    need(checked == expected, "incomplete indexed equality comparison")
    return len(checked), len(checked) * SAMPLE_COUNT


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("evidence", type=Path)
    root = ap.parse_args().evidence
    data = json.loads((root/"inputs.json").read_text())
    summary = json.loads((root/"summary.json").read_text())
    equality, timings = check(data, rows(root/"raw.tsv", IDENTITY+["sample","ns"]),
                              rows(root/"equality.tsv", IDENTITY+["matched_iterations",
                                   "observed_indexed_values_sha256"]), summary)
    print(f"Verified {equality} native indexed-output receipts, {timings} paired timing samples.")
    if data["four_core_skip_reason"] is not None:
        print("Four-core result omitted: " + data["four_core_skip_reason"])


if __name__ == "__main__":
    main()
