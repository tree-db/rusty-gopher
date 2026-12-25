#!/usr/bin/env python3
"""Source-only required-pass validation from independently retained actual ptrfun receipts."""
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
    need(len(b)==n and sha(b)==digest,"different retained actual "+name)
    return json.loads(b)
prior=pinned("receipt.json",6020,"1b374269f95a03b6c496e95f8d1f9d7af0f38bb60cda15428edc25369efcc205")
actual=pinned("retained-ptrfun-1048-actual.json",3981,"1850ae63310625c54e411b1a8753a342afd5d76d81d52cd05e097f51b78f75da")
need(actual["compiler_sha256"]=="9c6e6d39602ee6dac597cc1e68160209981694ff0285b27aeef8c4f03f956272" and actual["native_reexecution"] is False,"different actual compiler/native scope")
manifest=(root/"ptrfun-manifest.json").read_bytes();line=b'      "required_pass": true,\n'
need(manifest.count(line)==1 and sha(manifest.replace(line,b""))==actual["selection_sha256"],"manifest must add only required actual success")
spec,=json.loads(manifest)["cases"];row,=actual["cases"];old,=[x for x in prior["cases"] if x["id"]==spec["id"]]
need(spec["id"]==row["id"]=="ken-ptrfun" and row["source_sha256"]==old["source_sha256"]==spec["source"]["sha256"] and row["native"]==old["native"] and row["prior_primary"]==old["diagnostics"][0] and row["native_reexecution"] is False and row["neutral_native_executed"] is False,"different retained unchanged original/source/native/diagnostic")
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
print("PASS exact unchanged ptrfun required original debug/release and eleven false acceptance controls; no historical workload replay")
