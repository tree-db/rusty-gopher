#!/usr/bin/env python3
"""Source-only retained func5 required success and prior neutral callable receipts.

Historical artifacts were independently audited on isolated source.
This gate reads checked-in receipt bytes and current generic predicates;
it does not reexecute either compiler, native Go or Rust workloads.
"""
from copy import deepcopy
import hashlib,json,runpy
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
neutral_root=ROOT/"testdata/typed_ir/go-parent-global-callable"
original_root=ROOT/"testdata/typed_ir/retained-func5-parent-global-callable"
replay=runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need,required,accepted=replay["need"],replay["required_original_pass"],replay["accepted_result"]
sha=lambda b:hashlib.sha256(b).hexdigest()
def pinned(root,name,n,digest):
    raw=(root/name).read_bytes()
    need(len(raw)==n and sha(raw)==digest,"different exact retained "+name)
    return json.loads(raw)
prior=pinned(neutral_root,"retained-1063.json",6048,"8addcd9667ded3ed2af6463d5970a312fcc0567e24a4b25a5b00a70abdd9a3eb")
neutral=pinned(neutral_root,"retained-1103-actual.json",16628,"3e97847196d511518d033e082494c938db8c3406fdcaea45b4c961b457906f68")
actual=pinned(original_root,"retained-1106-actual.json",3979,"3fdf0f6adc152c8cd30110852ddac61e5c57dac194bb2717f775bba66b2e1554")
compiler="3195a11164916deb47477be3e1b5bf433b839e967546b46d3b913ba6db0b28f4"
need(actual["compiler_sha256"]==neutral["compiler_sha256"]==compiler and actual["native_reexecution"] is False and neutral["native_reexecution"] is False,"different historical compiler/native custody")
need(actual["prior_native"]==neutral["prior_native"] and actual["prior_candidate"]==neutral["prior_candidate"],"different retained historical input")
need(actual["prior_native"]["receipt_sha256"]==actual["prior_candidate"]["sha256"]=="8addcd9667ded3ed2af6463d5970a312fcc0567e24a4b25a5b00a70abdd9a3eb","different retained historical prior raw receipt")
manifest=(original_root/"manifest.json").read_bytes()
line=b'      "required_pass": true,\n'
need(manifest.count(line)==1 and sha(manifest.replace(line,b""))==actual["selection_sha256"],"manifest changed beyond required success")
spec,=json.loads(manifest)["cases"]
row,=actual["cases"]
old,=[x for x in prior["cases"] if x["id"]=="func5"]
diag={"code":"typed-ir-unsupported","column":2,"detail":"go indirect invocation requires an immutable checked function parameter","line":78,"path":"func5.go"}
need(spec["id"]==row["id"]==old["id"]=="func5","different retained original")
need(spec["source"]["path"]=="test/func5.go" and spec["source"]["bytes"]==1521 and spec["source"]["git"]=="2e058be7e6e19526fb24502964b5466d6e3fa86a" and
     row["source_sha256"]==old["source_sha256"]==spec["source"]["sha256"]=="704d721f8c593445d80aac62807bf7cd14ca50e2649873eb2449307394a892b8" and spec["output"] is None,"different unchanged func5 source")
need(row["native"]==old["native"]=={"exit":0,"stdout":sha(b""),"stderr":sha(b"")} and row["native_reexecution"] is False and row["neutral_native_executed"] is False and row["neutral"] is False and row["retained_neutral_oracle"] is False,"different native retention")
need(old["status"]=="structured-compiler-refusal" and old["translation"]["exit"]==2 and not old["profiles"] and old["diagnostics"]==[diag] and row["prior_primary"]==diag,"different earlier actual refusal")
need(row["translation"]["exit"]==0 and row["mapped"]["path"]=="src/go/func5.rs" and row["mapped"]["sha256"]=="4cb0684bf2c4662267d72cf4821acd86b1d4eaf0a6645415ed41414bf531214a","different historical actual generated original")
need(row["profiles"]["debug"]["dep_info_sha256"]=="dfa1b059a85d3cf179f468eb5ff3a29485832615fcb939159166d8b014222445" and
     row["profiles"]["release"]["dep_info_sha256"]=="a5470bcc184291e968458c9b6c54c7432f845493ffe826384be723999fa3e3f4","different historical linked stream receipts")
need(required(spec,False),"required actual success not selected")
strict=deepcopy(row);strict["required_pass"]=True
need(accepted(strict),"exact historical D/R success must qualify")
refusal=deepcopy(strict);refusal["status"]="structured-refusal";refusal["profiles"]={}
need(not accepted(refusal),"structured refusal cannot qualify")
for mode in ("debug","release"):
    for kind in ("missing","build","run","stream","status"):
        bad=deepcopy(strict)
        if kind=="missing":del bad["profiles"][mode]
        elif kind=="build":bad["profiles"][mode]["build"]["exit"]=101
        elif kind=="run":bad["profiles"][mode]["run"]["exit"]=2
        elif kind=="stream":bad["profiles"][mode]["run"]["stderr"]="0"*64
        else:bad["profiles"][mode]["status"]="refusal"
        need(not accepted(bad),"false required profile accepted")
neutral_manifest=(neutral_root/"manifest.json").read_bytes()
need(sha(neutral_manifest)==neutral["selection_sha256"],"different historical neutral selection")
specs={x["id"]:x for x in json.loads(neutral_manifest)["cases"]}
rows={x["id"]:x for x in neutral["cases"]}
positive={
    "global-parent-direct-and-helper":("35020c46b81d7d8a34f617654c21abddae6b34c0deb60c70eaf57402471a2b67","be89885687eee7b528840f07c0d9306c9aa051d1fb7903b8d03290cb2c762c93","fd5e4ebfd407853340d181b5a4ff921ef4f144879cdd9f3420b210661caa6976","961915177c2890185203c792ec5f9cefe45f5242f6e5895553d4f355f57a9d90"),
    "global-helper-only-dominated":("0d85986cc64c63fd87a9526812f83aec081c87f05e4004b70c2428b2da48b890","7ea02b68eb86da28e869cb861785601c3f3818d0015cf4deff08753e37f1bdda","a162e8f27f3c2878d2751cd57a2e865e0e2d417cf745d9fbd7906bf956e92ab7","935a7ceb5c8366177618f2ee896ae47c90fffc670fab8f91b593751e8c9572f5"),
}
negative={"global-two-entry-writes","global-conditional-entry-write","global-explicit-init-write","global-local-alias","global-effectful-helper","global-helper-ordinary-use","global-worker-access","global-entry-reentry-dormant"}
need(len(neutral["cases"])==len(specs)==10 and set(rows)==set(specs)==set(positive)|negative,"different actual neutral roster")
need(all(x["neutral"] and x["neutral_native_executed"] and not x["native_reexecution"] and x["native"]["exit"]==0 and x["native"]["stdout"]==sha(b"") and x["source_sha256"]==sha(specs[x["id"]]["neutral_source"].encode()) for x in rows.values()),"different fresh neutral native history")
for key,(digest,mapped,debug,release) in positive.items():
    x=rows[key]
    need(x["status"]=="pass" and x["translation"]["exit"]==0 and x["native"]["stderr"]==digest and x["mapped"]["sha256"]==mapped and
         set(x["profiles"])=={"debug","release"} and all(y["status"]=="pass" and y["build"]["exit"]==0 and y["run"]==x["native"] for y in x["profiles"].values()) and
         x["profiles"]["debug"]["dep_info_sha256"]==debug and x["profiles"]["release"]["dep_info_sha256"]==release,"different former exact neutral parity")
for key in negative:
    x=rows[key]
    need(x["status"]=="structured-refusal" and x["translation"]["exit"]==2 and not x.get("profiles") and
         specs[key]["expected_refusal_detail"] in x["diagnostic"]["detail"],"different former exact adjacent refusal")
print("PASS retained historical unchanged func5 D/R required-success contract, two native/Rust neutral passes, eight adjacent refusals; eleven false original qualifications denied. No workload replay.")
