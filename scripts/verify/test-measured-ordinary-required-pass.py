#!/usr/bin/env python3
"""Source-only required-original gate regression against independently retained actual #1000 receipt.

The altered states below are predicate controls, never new workload outcomes.
"""
from copy import deepcopy
import json
from pathlib import Path
import runpy

ROOT = Path(__file__).resolve().parents[2]
replay = runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need, sha = replay["need"], replay["sha"]
required, accepted = replay["required_original_pass"], replay["accepted_result"]
root = ROOT / "testdata/typed_ir/shared-global-channel"
manifest_raw = (root / "manifest.json").read_bytes()
manifest = json.loads(manifest_raw)
raw = (root / "retained-1000-actual.json").read_bytes()
need(len(raw) == 12690 and sha(raw) == "85c5503264a119c4c2d25e8bdb63217630af4f5a95766959953e1600d4425681",
     "different independently retained actual #1000 receipt")
prior = json.loads(raw)
need(prior["compiler_sha256"] == "634f4fed17c3776df4d97803281e6dc1e5300f6d54482086ce808f4c487463dc" and
     prior["schema"] == manifest["schema"] and prior["native_reexecution"] is False,
     "different prior actual compiler/receipt profile")
line = b'      "required_pass": true,\n'
need(manifest_raw.count(line) == 1 and
     sha(manifest_raw.replace(line, b"")) == prior["selection_sha256"],
     "manifest change must be the single explicit required original success contract")
rows = {r["id"]: r for r in manifest["cases"]}
results = {x["id"]: x for x in prior["cases"]}
need(len(rows) == len(results) == 7 and set(rows) == set(results), "different retained case roster")
contracts = []
for key, row in rows.items():
    x = deepcopy(results[key])
    neutral = "neutral_source" in row
    need(x["neutral"] == neutral and
         x["source_sha256"] == (sha(row["neutral_source"].encode()) if neutral else row["source"]["sha256"]),
         "different actual retained case source")
    if required(row, neutral):
        contracts.append(key)
        x["required_pass"] = True
    need(accepted(x), "actual retained case did not satisfy current acceptance: " + key)
need(contracts == ["chan-select8"], "wrong original success requirement")
need(sum(x["status"] == "structured-refusal" for x in results.values()) == 5,
     "missing actual adjacent negative controls")

passed = deepcopy(results["chan-select8"])
passed["required_pass"] = True
need(passed["native_reexecution"] is False and accepted(passed), "actual original debug/release success not accepted")
refusal = deepcopy(passed)
refusal.update(status="structured-refusal", diagnostic=manifest["prior_candidate"]["diagnostic"])
refusal.pop("profiles")
need(not accepted(refusal), "required original structured refusal was accepted")
refusal.pop("required_pass")
need(accepted(refusal), "exploratory original refusal no longer records progress")
for mode in ("debug", "release"):
    for kind in ("missing", "build", "run", "stream", "status"):
        x = deepcopy(passed)
        if kind == "missing":
            x["profiles"].pop(mode)
        elif kind == "build":
            x["profiles"][mode]["build"]["exit"] = 101
        elif kind == "run":
            x["profiles"][mode]["run"]["exit"] = 1
        elif kind == "stream":
            x["profiles"][mode]["run"]["stderr"] = sha(b"changed stream")
        else:
            x["profiles"][mode]["status"] = "runtime-mismatch"
        need(not accepted(x), "fabricated required-original profile failure was accepted: " + mode + "/" + kind)
for row, neutral in [
    ({"required_pass": False}, False), ({"required_pass": "true"}, False),
    ({"required_pass": True}, True),
    ({"required_pass": True, "expected_refusal_detail": "scope"}, False),
]:
    try:
        required(row, neutral)
    except RuntimeError:
        continue
    raise RuntimeError("invalid required-pass contract was accepted")
print("PASS: actual retained #1000 select8 D/R + adjacent negatives; explicit refusal and ten profile-failure predicate controls rejected; no compiler/native/Rust rerun")
