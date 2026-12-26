#!/usr/bin/env python3
"""Source-only retained range4 required success and prior neutral append receipts.

Historical artifacts were independently audited on the isolated source.
This gate reads checked-in receipt bytes and current generic predicates;
it does not reexecute either compiler, native Go or Rust workloads.
"""
from copy import deepcopy
import hashlib,json,runpy
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
neutral_root=ROOT/"testdata/typed_ir/default-global-append"
original_root=ROOT/"testdata/typed_ir/retained-range4-default-global-append"
replay=runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need,required,accepted=replay["need"],replay["required_original_pass"],replay["accepted_result"]
sha=lambda b:hashlib.sha256(b).hexdigest()
def pinned(root,name,n,digest):
    raw=(root/name).read_bytes()
    need(len(raw)==n and sha(raw)==digest,"different exact retained "+name)
    return json.loads(raw)
prior=pinned(neutral_root,"retained-1063.json",6048,"8addcd9667ded3ed2af6463d5970a312fcc0567e24a4b25a5b00a70abdd9a3eb")
before=pinned(neutral_root,"retained-1080.json",2753,"77577f4b0a58ce5d197ece1bca6072f41bc30c8865a3c386db187ed05b2e7946")
neutral=pinned(neutral_root,"retained-1083-actual.json",18817,"57f7db744b4524c6ab2826703579aa41c45619103fce53f5bfc44c1fd5b6e72c")
actual=pinned(original_root,"retained-1086-actual.json",3985,"444c25b574215769adb37d760ab78b1d3f0512a638e83ec28a89ba73465b4390")
compiler="3fb5846fab659176d1ddf2e77dca28b330b351b56e791c60f774d803db57b10d"
need(actual["compiler_sha256"]==neutral["compiler_sha256"]==compiler and actual["native_reexecution"] is False and neutral["native_reexecution"] is False,"different historical compiler/native custody")
need(actual["prior_native"]==neutral["prior_native"] and actual["prior_candidate"]==neutral["prior_candidate"],"different retained historical inputs")
manifest=(original_root/"manifest.json").read_bytes()
line=b'      "required_pass": true,\n'
need(manifest.count(line)==1 and sha(manifest.replace(line,b""))==actual["selection_sha256"],"manifest changed beyond required success")
spec,=json.loads(manifest)["cases"]
row,=actual["cases"]
old,=[x for x in prior["cases"] if x["id"]=="range4"]
stopped,=before["cases"]
diag={"code":"typed-ir-unsupported","column":10,"detail":"typed memory: append needs the authenticated Go target heap-growth profile","line":184,"path":"range4.go"}
need(spec["id"]==row["id"]==old["id"]==stopped["id"]=="range4","different retained original")
need(spec["source"]["path"]=="test/range4.go" and spec["source"]["bytes"]==5204 and spec["source"]["git"]=="e8c8da0ae36ef53df2106b1e4c06dd1e5c7e4c45" and row["source_sha256"]==old["source_sha256"]==stopped["source_sha256"]==spec["source"]["sha256"],"different unchanged range4 source")
need(row["native"]==old["native"]==stopped["native"] and row["native"]["exit"]==0 and row["native_reexecution"] is False and row["neutral_native_executed"] is False and row["neutral"] is False,"different native retention")
need(old["translation"]["exit"]==2 and not old["profiles"] and stopped["translation"]["exit"]==2 and not stopped.get("profiles") and stopped["diagnostic"]==row["prior_primary"]==diag,"different earlier actual refusal")
need(row["translation"]["exit"]==0 and row["mapped"]["path"]=="src/go/range4.rs" and row["mapped"]["sha256"]=="00a697df7ba8a1047aab6e35be80f01e777ae4d64ecb982f3305d08992f1a52b","different historical actual generated original")
need(row["profiles"]["debug"]["dep_info_sha256"]=="7ec04ded98a42381b1fef8fd1c6adc3880450eeaaceea7811db9a4f34e719c22" and row["profiles"]["release"]["dep_info_sha256"]=="10d81006c94e70bca1d3de7236f901dd3a608ef3d3c983c02839cdb3dd28575f","different historical linked stream receipts")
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
rows={x["id"]:x for x in neutral["cases"]}
positive={"global-int-capacity-and-alias":"e59a36de54477ec6e573eed1179f2a3f41b9c339ccad7f442a05692e290798bf","global-primitive-widths-fixed-count":"203f639ff8c31fc500f456ef2fc6bf884abea4f0c70f151500ad2a362299e415"}
negative={"default-local-self-append","different-global-append","spread-global-append","global-field-append","global-effectful-append-argument","global-pointer-element-append","global-named-slice-append","global-append-source-worker"}
need(len(neutral["cases"])==10 and set(rows)==set(positive)|negative,"different actual neutral roster")
need(all(x["neutral"] and x["neutral_native_executed"] and x["native"]["exit"]==0 for x in rows.values()),"different fresh neutral native history")
for key,digest in positive.items():
    x=rows[key]
    need(x["status"]=="pass" and x["translation"]["exit"]==0 and x["native"]["stderr"]==digest and set(x["profiles"])=={"debug","release"} and all(y["status"]=="pass" and y["build"]["exit"]==0 and y["run"]==x["native"] for y in x["profiles"].values()),"different former exact neutral parity")
for key in negative:
    x=rows[key]
    need(x["status"]=="structured-refusal" and x["translation"]["exit"]==2 and not x.get("profiles"),"different former exact adjacent refusal")
print("PASS retained historical unchanged range4 D/R required-success contract, two native/Rust neutral passes, eight adjacent refusals; eleven false original qualifications denied. No workload replay.")
