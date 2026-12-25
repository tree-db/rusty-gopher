#!/usr/bin/env python3
"""Source-only strict untouched sliceslice gate from exact prior/current actual raw receipts."""
from copy import deepcopy
import hashlib,json,runpy
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
root=ROOT/"testdata/typed_ir/builtin-float-print"
replay=runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need,required,accepted=replay["need"],replay["required_original_pass"],replay["accepted_result"]
sha=lambda b:hashlib.sha256(b).hexdigest()
def pinned(name,n,digest):
    raw=(root/name).read_bytes()
    need(len(raw)==n and sha(raw)==digest,"different exact actual retained "+name)
    return json.loads(raw)
actual=pinned("retained-1037-actual.json",8917,"3c4bde63adb32f188c273a4b20bb37b087261f0b29faae0f4fd63f3b67b015d6")
prior=pinned("retained-1033.json",7006,"5fc75816da584cbb4f8d36cb30bb1d09bcef2299cbd24462b8f2b7e1832cfc57")
need(actual["compiler_sha256"]=="943158b7ae268b977b671783e9ceaf1189d633f06f2e12852e162c109e1ac2d1" and actual["native_reexecution"] is False,"different actual compiler/native scope")
manifest_raw=(root/"manifest.json").read_bytes()
line=b'      "required_pass": true,\n'
need(manifest_raw.count(line)==1 and sha(manifest_raw.replace(line,b""))==actual["selection_sha256"],"manifest must add one required original success")
spec,=[v for v in json.loads(manifest_raw)["cases"] if v["id"]=="ken-sliceslice"]
rows={v["id"]:v for v in actual["cases"]}
need(len(rows)==4,"different actual neutral/original roster")
row=rows["ken-sliceslice"]
old,=[v for v in prior["cases"] if v["id"]==row["id"]]
need(row["source_sha256"]==old["source_sha256"]==spec["source"]["sha256"] and row["native"]==old["native"] and row["prior_primary"]==old["diagnostics"][0] and row["native_reexecution"] is False and row["neutral_native_executed"] is False,"different actual untouched original custody")
need(required(spec,False),"required original pass missing")
strict=deepcopy(row);strict["required_pass"]=True
need(accepted(strict),"actual original D/R success required")
refusal=deepcopy(strict);refusal["status"]="structured-refusal";refusal["profiles"]={}
need(not accepted(refusal),"structured refusal cannot satisfy original success")
for mode in ("debug","release"):
    for kind in ("missing","build","run","stream","status"):
        bad=deepcopy(strict)
        if kind=="missing":del bad["profiles"][mode]
        elif kind=="build":bad["profiles"][mode]["build"]["exit"]=101
        elif kind=="run":bad["profiles"][mode]["run"]["exit"]=2
        elif kind=="stream":bad["profiles"][mode]["run"]["stderr"]="0"*64
        else:bad["profiles"][mode]["status"]="refusal"
        need(not accepted(bad),"false required original mode accepted")
grid=rows["builtin-float-shortest"]
need(grid["neutral_native_executed"] is True and grid["native"]["stderr"]=="45781d98fdc4cf18fef5fe400029e4e1969db7261907205c46f152d024737de4" and grid["status"]=="pass" and all(grid["profiles"][mode]["run"]==grid["native"] and grid["profiles"][mode]["build"]["exit"]==0 for mode in ("debug","release")),"different actual numeric-grid raw parity")
for id in ("float-panic-still-refused","float-interface-print-still-refused"):
    x=rows[id];need(x["neutral_native_executed"] is True and x["status"]=="structured-refusal" and x["translation"]["exit"]==2 and x["native"]["exit"]==0,"different actual adjacent refusal")
print("PASS exact original sliceslice required D/R success, fresh float grid and adjacent controls retained; eleven false original acceptance controls denied")
