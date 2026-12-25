#!/usr/bin/env python3
"""Source-only required unchanged cplx2 actual parity and complex-grid evidence."""
from copy import deepcopy
import hashlib,json,runpy
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
root=ROOT/"testdata/typed_ir/retained-1045-ordinary-originals"
replay=runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need,required,accepted=replay["need"],replay["required_original_pass"],replay["accepted_result"]
sha=lambda b:hashlib.sha256(b).hexdigest()
def pinned(name,n,digest):
    b=(root/name).read_bytes()
    need(len(b)==n and sha(b)==digest,"different actual retained "+name)
    return json.loads(b)
prior=pinned("receipt.json",6020,"1b374269f95a03b6c496e95f8d1f9d7af0f38bb60cda15428edc25369efcc205")
actual=pinned("retained-cplx2-1051-actual.json",14192,"519416678148807b30a5d81a4e7c3e17c3f2366bbbeb50d5670cda9f59466ce5")
need(actual["compiler_sha256"]=="f62d436208090241b6cd3ff4ab4caab9e76d4cd0f6efe3273a6eb74ed81d7759" and actual["native_reexecution"] is False,"different actual compiler/native scope")
manifest=(root/"complex-manifest.json").read_bytes();line=b'      "required_pass": true,\n'
need(manifest.count(line)==1 and sha(manifest.replace(line,b""))==actual["selection_sha256"],"manifest must add only required actual success")
spec,=[x for x in json.loads(manifest)["cases"] if x["id"]=="ken-cplx2"]
rows={x["id"]:x for x in actual["cases"]};need(len(rows)==8,"different actual neutral/original roster")
row=rows["ken-cplx2"];old,=[x for x in prior["cases"] if x["id"]==row["id"]]
need(row["source_sha256"]==old["source_sha256"]==spec["source"]["sha256"] and row["native"]==old["native"] and row["prior_primary"]==old["diagnostics"][0] and row["native_reexecution"] is False and row["neutral_native_executed"] is False,"different retained actual original custody")
need(required(spec,False),"required success not selected")
strict=deepcopy(row);strict["required_pass"]=True
need(accepted(strict),"actual previous debug/release success must qualify")
refusal=deepcopy(strict);refusal["status"]="structured-refusal";refusal["profiles"]={}
need(not accepted(refusal),"structured refusal cannot qualify required success")
for mode in ("debug","release"):
    for kind in ("missing","build","run","stream","status"):
        bad=deepcopy(strict)
        if kind=="missing":del bad["profiles"][mode]
        elif kind=="build":bad["profiles"][mode]["build"]["exit"]=101
        elif kind=="run":bad["profiles"][mode]["run"]["exit"]=2
        elif kind=="stream":bad["profiles"][mode]["run"]["stderr"]="0"*64
        else:bad["profiles"][mode]["status"]="refusal"
        need(not accepted(bad),"false required profile accepted")
grid=rows["complex-scalar-dynamic-grid"]
need(grid["neutral_native_executed"] is True and grid["native"]["stderr"]=="51202281a2ffbdfad05a1907560a0de4cc7dc307f2dd04d91e40e6c9cfa7f0b5" and grid["status"]=="pass" and all(grid["profiles"][mode]["build"]["exit"]==0 and grid["profiles"][mode]["run"]==grid["native"] for mode in ("debug","release")),"different actual dynamic grid raw parity")
for id in ("array-complex","map-complex","pointer-complex","boxed-complex","callback-complex","opaque-complex"):
    x=rows[id];need(x["neutral_native_executed"] is True and x["status"]=="structured-refusal" and x["translation"]["exit"]==2 and x["native"]["exit"]==0,"different actual adjacent refusal")
print("PASS exact unchanged cplx2 required debug/release, dynamic grid and six adjacent controls with eleven counterfeit original controls denied")
