"""Count the expected rows, distinguish refusals from failures, preserve previous wins."""
import argparse
import csv
import json
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def require(ok, message):
    if not ok:
        raise ValueError(message)


def tsv(p):
    with p.open() as f:
        return list(csv.DictReader(f, delimiter="\t"))


def tutorial(out):
    baseline = tsv(ROOT/"audits/go-by-example/coverage-b728bb0/ledger.tsv")
    read = lambda name: [json.loads(l) for l in (out/name).read_text().splitlines()]
    a, n = read("admission.jsonl"), read("native.jsonl")
    passed_before = {x["lesson"] for x in baseline if x["admission"] == "admitted"}
    admitted = {x["id"] for x in a if x["status"] == "admitted"}
    require(len(a) == len({x["id"] for x in a}) == 85, "incomplete 85-source admission census")
    require({x["id"] for x in a} == {x["lesson"] for x in baseline}, "changed tutorial cohort")
    require(all(x["status"] in {"admitted","refused"} for x in a), "non-compiler admission failures")
    require(not passed_before - admitted, f"lost previous admissions: {sorted(passed_before-admitted)}")
    require(len(n) == len(admitted) and {x["id"] for x in n} == admitted, "missing native results")
    require(all(x["status"] in {"verified","both-build-not-run"} for x in n), "native build or runtime failure")
    print(f"85 unchanged programs: {len(admitted)} admitted; native {dict(Counter(x['status'] for x in n))}")
    return {"admission":dict(Counter(x["status"] for x in a)),
            "native":dict(Counter(x["status"] for x in n))}


def fixed(out):
    old = ROOT/"audits/fixed-27/coverage-48c836e"
    def key(row):
        return row["cohort"], row["package"], row["mode"]
    a, old_a = tsv(out/"admission.tsv"), tsv(old/"admission.tsv")
    require(len(a) == 54 and len({key(x) for x in a}) == 54, "missing fixed package/mode results")
    require({key(x) for x in a} == {key(x) for x in old_a}, "changed fixed cohort")
    require(all(x["admission"] in {"emitted","compiler-refusal"} for x in a), "infrastructure/contract failures")
    passed = {key(x) for x in a if x["admission"] == "emitted"}
    prev = {key(x) for x in old_a if x["admission"] == "emitted"}
    require(not prev - passed, f"lost previously emitted fixed packages: {sorted(prev-passed)}")
    def roots(p):
        return {(r["cohort"],r["package"],r["root"]) for r in tsv(p/"original-roots.tsv")
                if r["go"] == r["rust_debug"] == r["rust_release"] == "pass"}
    missing = roots(old) - roots(out)
    require(not missing, f"lost matched original test roots: {sorted(missing)}")
    print(f"54 fixed package/mode results; {len(passed)} emissions, {len(roots(out))} matched original test roots")
    return {"emitted":len(passed),"paired_original_roots":len(roots(out))}


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("lane", choices=["tutorial","fixed-27"])
    p.add_argument("reports", type=Path)
    a = p.parse_args()
    counts = (tutorial if a.lane == "tutorial" else fixed)(a.reports)
    (a.reports/"counts.json").write_text(json.dumps(counts, indent=2, sort_keys=True)+"\n")
