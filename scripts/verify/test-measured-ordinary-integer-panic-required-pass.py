#!/usr/bin/env python3
"""Source-only enforcement for already qualified fatal scope and actual original success."""
from copy import deepcopy
import hashlib,json,runpy
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
root=ROOT/"testdata/typed_ir/integer-panic"
replay=runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need,required,accepted=replay["need"],replay["required_original_pass"],replay["accepted_result"]
sha=lambda b:hashlib.sha256(b).hexdigest()
def pinned(name,length,digest):
    raw=(root/name).read_bytes()
    need(len(raw)==length and sha(raw)==digest,"different retained actual "+name)
    return json.loads(raw)
original=pinned("retained-1029-original-actual.json",3976,"b56024804cacc4c0a1c776c9240f9600799ba1d4de21a8e4d030e9dcf7af2818")
fatal=pinned("retained-1029-fatal-actual.json",25855,"b408ba9ac064d125602afc759e4c99706d4a3f6c09f6f772712ea772e53affa4")
prior=pinned("retained-1026.json",7014,"07a27285c20f5626648b872ce84752ec48b03ec841de66cf1d368d12659b0dfa")
need(original["compiler_sha256"]==fatal["compiler_sha256"]=="fb3a2f7032f65235c35b6e25528791cd14c08056773f536916df0fc90b55fe3d","different actual qualified compiler")
manifest_raw=(root/"manifest.json").read_bytes()
manifest=json.loads(manifest_raw)
added=b'      "required_pass": true,\n'
need(manifest_raw.count(added)==1 and sha(manifest_raw.replace(added,b""))==original["selection_sha256"],"manifest change must be exact required success line")
spec,=manifest["cases"]
row,=original["cases"]
native,=[v for v in prior["cases"] if v["id"]=="interface-receiver"]
need(spec["id"]==row["id"]==native["id"] and row["source_sha256"]==spec["source"]["sha256"]==native["source_sha256"] and row["native"]==native["native"] and row["prior_primary"]==native["diagnostics"][0] and row["native_reexecution"] is False and original["native_reexecution"] is False and row["neutral"] is False,"different original source/native/diagnostic custody")
need(required(spec,False),"original required pass missing")
strict=deepcopy(row);strict["required_pass"]=True
need(accepted(strict),"actual retained original debug/release success now required")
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
rows=fatal["cases"]
need(len(rows)==14 and fatal["runtime_GOTRACEBACK"]=="none" and fatal["full_default_traceback_parity"] is False,"different fatal scope")
for id in ("ordinary-return","named-signed-boundary","named-unsigned-boundary","alias-value-identity","plain-integer","pointer-only-string","untyped"):
    n=rows[id];need(n["native"]["exit"]==(0 if id=="ordinary-return" else 2) and n["native_reexecution"] is False and n["new_native_executed"]==(id!="ordinary-return") and n["translation"]["exit"]==0 and all(n[mode]["build"]["exit"]==0 and n[mode]["run"]==n["native"] for mode in ("debug","release")),"different actual positive fatal/native profile")
for id in ("value-string-callback","value-error-callback","local-named","uintptr","deferred","recover","interface-payload"):
    n=rows[id];need(n["atomic_refusal"] is True and n["translation"]["exit"]==2,"different actual adjacent refusal")
print("PASS retained original must actually pass both Rust profiles; seven fatal positives and seven adjacent refusals retained; eleven counterfeit original receipts denied")
