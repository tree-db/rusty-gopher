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

CASES = {"idle": (0, 0), "fine": (64, 7), "coarse": (8, 900)}
EPOCHS, WORKERS = 8, 4
PROTOCOLS = ("fresh", "reused")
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


def verify_quota(quota):
    state = quota["status"]
    expected = quota["visible_levels_expected"]
    levels = quota["cpu_max_levels"]
    root_na = quota.get("root_cpu_max_not_applicable", False)  # Older receipts had no exempt level.
    need(type(root_na) is bool, "invalid unified-root quota marker")
    accounted = len(levels) + int(root_na)
    need(type(expected) is int and expected >= 0 and accounted <= expected, "invalid quota inventory")
    finite = []
    for row in levels:
        cap, period = row.split()
        need(period.isascii() and period.isdigit() and int(period) > 0, "invalid quota period")
        if cap != "max":
            need(cap.isascii() and cap.isdigit() and int(cap) > 0, "invalid finite quota")
            finite.append(int(cap) / int(period))
    reported = quota["effective_visible_cores"]
    if state == "unresolved":
        need(reported is None and (not expected or accounted < expected),
             "unresolved quota reported as a completed read")
    else:
        need(expected > 0 and accounted == expected, "verified quota was not read completely")
        if finite:
            need(state == "verified-limited" and reported == min(finite), "wrong effective CPU quota")
        else:
            need(state == "verified-unlimited" and reported is None, "all visible quotas should be unlimited")
    return state, reported


def index_digest(words):
    return hashlib.sha256(json.dumps(words, separators=(",", ":")).encode()).hexdigest()


def verify_workloads(data):
    need((data["epochs_per_sample"], data["workers_per_pool"]) == (EPOCHS, WORKERS),
         "wrong hosted epochs or workers")
    declared = data["cases_jobs_per_epoch_and_recurrence_steps"]
    need(set(declared) == set(CASES) and all(
        declared[case] == list(dimensions) and all(type(n) is int for n in declared[case])
        for case, dimensions in CASES.items()), "wrong hosted workload dimensions")
    indexed = data["expected_indexed_values"]
    builds = data["builds"]
    need(set(indexed) == set(CASES), "missing expected indexed values")
    need(set(builds) == {f"{case}-{mode}" for case in CASES for mode in PROTOCOLS},
         "missing fresh/reused build evidence")
    hashes = {}
    for case, (jobs, steps) in CASES.items():
        values = indexed[case]
        total = EPOCHS * jobs
        need(isinstance(values, list) and len(values) == total,
             ("unexpected indexed workload length", case, total))
        # Independently derive the fixed repeated batch, not a digest
        # merely accepted from a potentially mislabeled build record.
        batch = []
        for seed in range(jobs):
            state = seed+1
            for step in range(steps):
                state = ((5*state+step+1) % (1<<64)) ^ (state//2)
            batch.append(state | 1)
        hashes[case] = index_digest(values)
        need(hashes[case] == index_digest(batch*EPOCHS), ("unexpected indexed workload digest", case))

        for mode in PROTOCOLS:
            build = builds[f"{case}-{mode}"]
            calls, words = (EPOCHS, jobs) if mode == "fresh" else (1, total)
            shape = dict(logical_jobs_per_sample=total, returned_words_per_call=words,
                         worker_pool_starts_per_sample=calls, workers_per_pool=WORKERS)
            need(all(type(build.get(field)) is int and build[field] == n for field,n in shape.items())
                 and build.get("indexed_values_sha256") == hashes[case],
                 ("bad build lifetime dimensions or indexed workload digest", case, mode))
    return hashes


def middle(values):
    ordered = sorted(values)
    half = len(ordered)//2
    return ordered[half] if len(ordered)%2 else (ordered[half-1]+ordered[half])/2


def verify_timing_summary(samples, masks, summary):
    # Read the raw groups themselves; do not import the producer or divide
    # overall medians. Every ratio compares arms in the same native round.
    for case, mask in itertools.product(CASES, masks):
        per_round = [
            {arm: middle(samples[(case, mask, r)+arm].values()) for arm in VARIANTS}
            for r in range(ROUND_COUNT)
        ]
        calculated = {f"{language}_{protocol}_ns": middle(row[language,protocol] for row in per_round)
                      for language,protocol in VARIANTS}
        for protocol in ("fresh", "reused"):
            calculated[f"{protocol}_rust_over_go_paired"] = middle(
                row["rust",protocol] / row["go",protocol] for row in per_round)
        for language in ("go", "rust"):
            calculated[f"{language}_fresh_over_reused_paired"] = middle(
                row[language,"fresh"] / row[language,"reused"] for row in per_round)
        stored = summary[f"{case}/{mask}"]
        for field, value in calculated.items():
            need(stored[field] == value,
                 ("summary does not match raw timings", case, mask, field, stored[field], value))


def check(data, raw_rows, equality_rows, summary):
    need(data["go_version"] == "go version go1.26.3 linux/amd64" and
         data["rust_version"].split()[:2] == ["rustc", "1.93.1"] and
         data["cargo_version"].split()[:2] == ["cargo", "1.93.1"],
         "hosted receipt did not use the pinned Go, rustc and Cargo binaries")
    need((data["rounds"], data["warmups"], data["inner_samples"]) ==
         (ROUND_COUNT, WARMUP_COUNT, SAMPLE_COUNT), "wrong hosted repeat counts")
    masks = set(data["cpu_masks"])
    need(masks in ({"one"}, {"one", "four"}), "invalid core matrix")
    skip = data["four_core_skip_reason"]
    need((masks == {"one", "four"} and skip is None) or
         (masks == {"one"} and isinstance(skip, str) and bool(skip)),
         "a four-core result must exist or have an explicit skip reason")
    state, quota = verify_quota(data["cpu_quota"])
    if state == "unresolved":
        need(masks == {"one"} and skip == "visible cgroup v2 CPU quota could not be verified",
             "unresolved quota must force an explicit one-core result")
    elif quota is not None and quota < 4:
        need(masks == {"one"} and skip == "visible cgroup CPU quota is less than four cores",
             "a visible quota below four must force one core")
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
    hashes = verify_workloads(data)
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
    samples = defaultdict(dict)
    orders = {}
    for row in raw_rows:
        key = row["case"], row["cores"], int(row["round"]), row["language"], row["protocol"]
        sample, order = int(row["sample"]), int(row["order"])
        need(key in expected and 0 <= sample < SAMPLE_COUNT and 0 <= order < len(VARIANTS),
             "raw observation outside matrix")
        ns = int(row["ns"])
        need(sample not in samples[key] and ns > 0, "duplicate or invalid timing")
        need(orders.setdefault(key, order) == order, "inconsistent counterbalance order")
        samples[key][sample] = ns
    need(set(samples) == expected and all(len(v) == SAMPLE_COUNT for v in samples.values()),
         "incomplete raw paired observations")
    for case, mask, r in itertools.product(CASES, masks, range(ROUND_COUNT)):
        need({orders[case,mask,r,e,f] for e,f in VARIANTS} == set(range(len(VARIANTS))),
             "incomplete counterbalance order")
    for case, mask, (language, protocol) in itertools.product(CASES, masks, VARIANTS):
        need(sorted(orders[case,mask,r,language,protocol] for r in range(ROUND_COUNT))
             == list(range(len(VARIANTS))),
             ("arm is not counterbalanced across rounds", case, mask, language, protocol))
    verify_timing_summary(samples, masks, summary)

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
    print(f"Verified {equality} native indexed-output receipts and recomputed summaries from {timings} paired timing samples.")
    if data["four_core_skip_reason"] is not None:
        print("Four-core result omitted: " + data["four_core_skip_reason"])


if __name__ == "__main__":
    main()
