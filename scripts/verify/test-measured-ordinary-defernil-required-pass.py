#!/usr/bin/env python3
"""Source-only retained defernil required success and prior bounded recovery neutral receipts.

Historical artifacts were independently audited on isolated source.
This gate reads checked-in receipt bytes and current generic predicates;
it does not reexecute either compiler, native Go or Rust workloads.
"""
from copy import deepcopy
import hashlib,json,runpy
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
neutral_root=ROOT/"testdata/typed_ir/bounded-void-recover"
original_root=ROOT/"testdata/typed_ir/retained-defernil-bounded-recover"
replay=runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need,required,accepted=replay["need"],replay["required_original_pass"],replay["accepted_result"]
sha=lambda b:hashlib.sha256(b).hexdigest()
def pinned(root,name,n,digest):
    raw=(root/name).read_bytes()
    need(len(raw)==n and sha(raw)==digest,"different exact retained "+name)
    return json.loads(raw)
prior=pinned(ROOT/"testdata/typed_ir/complex-storage","retained-1057.json",6238,"b3b97148cb67fc542cfae2db478b91acd505bf917b3ae5bd04b91831571d8ae7")
neutral=pinned(neutral_root,"retained-1119-actual.json",18350,"8f4a2eb04082d51a69e3696b16b2f66bd520f0e4d310b2fbb347912b091201bc")
actual=pinned(original_root,"retained-1122-actual.json",3893,"e0916082a8b9ca9b888895e0b19004528ffaa7ee53d0c24815c614ab73968e7b")
compiler="da326cdef0886a4aad31f1244e5a0474d5045e28cc599c6e51dc586caf26f035"
need(actual["compiler_sha256"]==neutral["compiler_sha256"]==compiler and actual["native_reexecution"] is False and neutral["native_reexecution"] is False,"different historical compiler/native custody")
need(actual["prior_native"]==neutral["prior_native"] and actual["prior_candidate"]==neutral["prior_candidate"],"different retained historical input")
need(actual["prior_native"]["receipt_sha256"]==actual["prior_candidate"]["sha256"]=="b3b97148cb67fc542cfae2db478b91acd505bf917b3ae5bd04b91831571d8ae7","different retained historical prior raw receipt")
manifest=(original_root/"manifest.json").read_bytes()
line=b'      "required_pass": true,\n'
need(manifest.count(line)==1 and sha(manifest.replace(line,b""))==actual["selection_sha256"],"manifest changed beyond required success")
spec,=json.loads(manifest)["cases"]
row,=actual["cases"]
old,=[x for x in prior["cases"] if x["id"]=="defernil"]
diag={"code":"typed-ir-unsupported","column":10,"detail":"builtin recover not yet lowered","line":18,"path":"defernil.go"}
need(spec["id"]==row["id"]==old["id"]=="defernil","different retained original")
need(spec["source"]["path"]=="test/defernil.go" and spec["source"]["bytes"]==563 and spec["source"]["git"]=="5be3abd2f508e64d2af4d159e73cb9982a4167c2" and
     row["source_sha256"]==old["source_sha256"]==spec["source"]["sha256"]=="c71c2f98e6c7882c599d102b2dbd201aa29e413256f5ac38fcdf0abb8d2b3519" and spec["output"] is None,"different unchanged defernil source")
need(row["native"]==old["native"]=={"exit":0,"stdout":sha(b""),"stderr":sha(b"")} and row["native_reexecution"] is False and row["neutral_native_executed"] is False and row["neutral"] is False and row["retained_neutral_oracle"] is False,"different native retention")
need(old["status"]=="structured-compiler-refusal" and old["translation"]["exit"]==2 and not old["profiles"] and old["diagnostics"]==[diag] and row["prior_primary"]==diag,"different earlier actual refusal")
need(row["translation"]["exit"]==0 and row["mapped"]["path"]=="src/go/defernil.rs" and row["mapped"]["sha256"]=="dee8be2c96098f70a57322f2a11b294b7cd8917060bd2c641edee1e352af8bcf","different historical actual generated original")
need(row["profiles"]["debug"]["dep_info_sha256"]=="9f91794e4d1a4bfbde3dc92a019cc5f9d5097e650f7bfe6393b62f9a0763ccfb" and
     row["profiles"]["release"]["dep_info_sha256"]=="14e056e9d6c55975bb794f46c8f2cc51702e80655c4eed4855882e688bbf9013","different historical linked stream receipts")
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
    "sampled-nil-and-nonnil": [
        "239a7da2b252d311a834965c0cc62ecfff18a57156a1132fab661eef64a0debc",
        "dd77a977a0f7bcab7c0e90408a5a37f9b2a8ed1f4b093096960bef181cf5b417",
        "fbde047a3128058f31a02ab1a329cd3412008e6409ca08b5d267587993e9d30d",
        "1f62fd6b24b13f28dcde12d6c3d426d2a1751378e0a3a3138c8aff86babaa6de"
    ],
    "direct-recover-only": [
        "2a66fca060bbc6e783e713c29f8672bb8c6bfa49fe46325d4a4537be959ca054",
        "8dfb41f083cbfe1be60f643860b6e3eea65080fcabd45f3de1ebca2ec33547ee",
        "8337ee1d30041581b3a4f1907f11897a3d5bca2d0a6fc7455028f2dbb505dde9",
        "722d8cf41db7e16b5b98e0edfae255767e8d0419914c9b8746f5e26bf8691082"
    ],
    "normal-and-replacement": [
        "ed9a30d219a20c37c854709492835dae5b513da8d57105c6af94338bb8598909",
        "49d240b4fbab6cc1b40607a031d5b03a2b6c2c44832bcea5f312dce4d24e7ec4",
        "071be6b7d69cc860f7f9c5c49313c29e03500c251d02fcaa4bbc4123798dedee",
        "6915e22a2bec3dc4b76208c1f984d46e9980c3407e9caede041462c54781883b"
    ]
}
negative={"payload-assertion","named-result","unproved-implicit-trap","multiple-nil-capable","named-deferred-recover","escaped-literal","global-observation","captured-literal"}
need(len(neutral["cases"])==len(specs)==11 and set(rows)==set(specs)==set(positive)|negative,"different actual neutral roster")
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
print("PASS retained historical unchanged defernil D/R required-success contract, three native/Rust neutral passes, eight adjacent refusals; eleven false original qualifications denied. No workload replay.")
