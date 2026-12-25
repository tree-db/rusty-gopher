#!/usr/bin/env python3
"""Source-only strict original gate for exact prior and sole corrected #1021 actual receipts."""
from copy import deepcopy
import json
from pathlib import Path
import runpy

ROOT = Path(__file__).resolve().parents[2]
replay = runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need, sha = replay["need"], replay["sha"]
required, accepted = replay["required_original_pass"], replay["accepted_result"]
root = ROOT / "testdata/typed_ir/worker-local-callable"
manifest_raw = (root / "manifest.json").read_bytes()
manifest = json.loads(manifest_raw)
prior_raw = (root / "retained-1021-actual.json").read_bytes()
corrected_raw = (root / "retained-1021-corrected-actual.json").read_bytes()
need(len(prior_raw) == 23068 and sha(prior_raw) == "f04bcfd9a8e7e80cefa97c7d0c640bf9c9aa15e0440e6394bf5a26c00315f86b" and
     len(corrected_raw) == 4277 and sha(corrected_raw) == "2b846346a1ea8108bcdbfba88cdd2116b5d2a4b46e145893ad6d41306d876939",
     "different independently retained worker-local actual receipts")
prior, corrected = json.loads(prior_raw), json.loads(corrected_raw)
need(prior["compiler_sha256"] == "4277340057229910e82164db9e4df961cb1ff320b09ff120556e1a6563558595" and
     corrected["compiler_sha256"] == "f1949fdfa7a6407ea17a7da066320520af6a3bb05b7b836714ad644de4ae07f6" and
     prior["schema"] == corrected["schema"] == manifest["schema"] and
     prior["native_reexecution"] is False and corrected["native_reexecution"] is False,
     "different prior/corrected actual compiler or receipt scope")
line = b'      "required_pass": true,\n'
need(manifest_raw.count(line) == 1 and sha(manifest_raw.replace(line, b"")) == prior["selection_sha256"],
     "original manifest change must be the single required success declaration")
correction_raw = (root / "correction-own-cells.json").read_bytes()
need(sha(correction_raw) == corrected["selection_sha256"], "different actual sole correction selection")
correction = json.loads(correction_raw)
rows = {r["id"]: r for r in manifest["cases"]}
prior_cases = {x["id"]: x for x in prior["cases"]}
stopped_id = "worker-local-value-method-direct-literal-mutable-cell"
need(len(rows) == len(prior_cases) == 15 and set(rows) == set(prior_cases) and
     len(corrected["cases"]) == len(correction["cases"]) == 1 and
     correction["cases"][0]["id"] == stopped_id,
     "different actual retained case roster")
need(sum(x["status"] == "structured-refusal" and "expected_refusal_detail" in x for x in prior_cases.values()) == 12,
     "missing actual adjacent negative controls")

def replace_sole(raw):
    old = prior_cases[stopped_id]
    need(old["status"] == "structured-refusal" and old["translation"]["exit"] == 2 and
         "mapped" not in old and not old.get("profiles") and old["neutral_native_executed"] is True,
         "different actual stopped neutral")
    need(raw["id"] == stopped_id and raw["source_sha256"] == old["source_sha256"] and
         raw["native"] == old["native"] and raw["native_reexecution"] is False and
         raw["neutral_native_executed"] is False and raw["retained_neutral_oracle"] is True and
         raw["retained_neutral_regenerated_after_structured_refusal"] is True and
         raw["retained_neutral_previous_refusal"] == {
             "prior_diagnostic": old["diagnostic"], "prior_batch_sha256": old["batch_sha256"]},
         "corrected neutral did not retain exact prior native/refusal")
    proof = deepcopy(raw)
    proof.update(neutral=False, required_pass=True)
    need(accepted(proof), "corrected neutral must actually pass both raw Rust profiles")
    result = deepcopy(prior_cases)
    result[stopped_id] = raw
    return result

results = replace_sole(corrected["cases"][0])
for kind in ("source", "native", "rerun", "prior", "profile"):
    x = deepcopy(corrected["cases"][0])
    if kind == "source":
        x["source_sha256"] = "0" * 64
    elif kind == "native":
        x["native"]["stderr"] = "0" * 64
    elif kind == "rerun":
        x["neutral_native_executed"] = True
    elif kind == "prior":
        x["retained_neutral_previous_refusal"]["prior_batch_sha256"] = "0" * 64
    else:
        x["profiles"].pop("debug")
    try:
        replace_sole(x)
    except RuntimeError:
        continue
    raise RuntimeError("fabricated correction accepted: " + kind)

contracts = []
for key, row in rows.items():
    x = deepcopy(results[key])
    neutral = "neutral_source" in row
    need(x["neutral"] == neutral and
         x["source_sha256"] == (sha(row["neutral_source"].encode()) if neutral else row["source"]["sha256"]),
         "different actual retained source " + key)
    if required(row, neutral):
        contracts.append(key)
        x["required_pass"] = True
    need(accepted(x), "actual retained case did not satisfy current acceptance " + key)
need(contracts == ["fixedbugs-issue10353"], "wrong original success requirement")
passed = deepcopy(results["fixedbugs-issue10353"])
passed["required_pass"] = True
need(passed["native_reexecution"] is False and accepted(passed), "required original actual D/R did not pass")
refusal = deepcopy(passed)
refusal.update(status="structured-refusal", diagnostic=manifest["prior_candidate"]["diagnostic"])
refusal.pop("profiles")
need(not accepted(refusal), "required original structured refusal accepted")
refusal.pop("required_pass")
need(accepted(refusal), "exploratory original refusal no longer accepted")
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
        need(not accepted(x), "fabricated required-original profile failure accepted: " + mode + "/" + kind)
print("PASS exact prior original/first+12 controls and sole corrected neutral; strict issue10353 and fabricated failure predicates; no compiler/native/Rust rerun")
