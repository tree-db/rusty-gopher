#!/usr/bin/env python3
"""Source-only retained cplx5 required success and frozen-array/complex neutral/fatal receipts.

Historical artifacts were independently audited on exact isolated source.
This gate checks retained bytes and current generic acceptance predicates;
it does not execute either compiler, native Go, or Rust workloads.
"""
from copy import deepcopy
import hashlib,json,runpy
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
neutral_root=ROOT/"testdata/typed_ir/frozen-array-worker"
fatal_root=ROOT/"testdata/typed_ir/plain-complex-panic"
original_root=ROOT/"testdata/typed_ir/retained-cplx5-frozen-array-complex"
replay=runpy.run_path(str(Path(__file__).with_name("replay-measured-ordinary.py")))
need,required,accepted=replay["need"],replay["required_original_pass"],replay["accepted_result"]
sha=lambda b:hashlib.sha256(b).hexdigest()
pin=lambda b:{"bytes":len(b),"sha256":sha(b)}
def pinned(root,name,n,digest):
    raw=(root/name).read_bytes()
    need(len(raw)==n and sha(raw)==digest,"different exact retained "+name)
    return json.loads(raw)
prior=pinned(ROOT/"testdata/typed_ir/complex-storage","retained-1057.json",6238,"b3b97148cb67fc542cfae2db478b91acd505bf917b3ae5bd04b91831571d8ae7")
neutral=pinned(neutral_root,"retained-1129-actual.json",18737,"00a5cc4dbfa87513179786ef1301dcf3ce9e2f11d51c3b9ab46d897b18b8a999")
fatal=pinned(fatal_root,"retained-1129-actual.json",15464,"40cbc84e76cebb0aec17fac215cd42c0c103e94fdc5dffb052c6bf18c0dc3161")
actual=pinned(original_root,"retained-1139-actual.json",3963,"08946bcd6f5d1d57d52b20842d7489bf4a782b1386b5169752cd1784fd74214c")
compiler="31489a0f9c7572f59d68b925ad413329f2d5bec4c33d1125df91081ef7c5568a"
need(actual["compiler_sha256"]==neutral["compiler_sha256"]==compiler and fatal["compiler"]=={"bytes":50768086,"sha256":compiler},"different historical actual compiler")
need(all(x["native_reexecution"] is False for x in (actual,neutral,fatal)),"different historical native custody")
need(actual["prior_native"]==neutral["prior_native"] and actual["prior_candidate"]==neutral["prior_candidate"],"different retained historical input")
need(actual["prior_native"]["receipt_sha256"]==actual["prior_candidate"]["sha256"]=="b3b97148cb67fc542cfae2db478b91acd505bf917b3ae5bd04b91831571d8ae7","different retained historical prior raw receipt")
manifest=(original_root/"manifest.json").read_bytes()
line=b'      "required_pass": true,\n'
need(manifest.count(line)==1 and sha(manifest.replace(line,b""))==actual["selection_sha256"],"manifest changed beyond required success")
spec,=json.loads(manifest)["cases"]
row,=actual["cases"]
old,=[x for x in prior["cases"] if x["id"]=="ken-cplx5"]
diag={"code":"typed-ir-unsupported","column":0,"detail":"typed complex scalars require the checked ordinary scalar-only ownership profile","line":0,"path":""}
need(spec["id"]==row["id"]==old["id"]=="ken-cplx5","different retained original")
need(spec["source"]["path"]=="test/ken/cplx5.go" and spec["source"]["bytes"]==1158 and spec["source"]["git"]=="4e8f4433d3cb2e076dd6b021608ee6d8de202ac3" and
     row["source_sha256"]==old["source_sha256"]==spec["source"]["sha256"]=="98549fb9acc3ea1bb52f8a4a0f8ee5ec1c6fb94d035729a80ca6b22a6e3fdde1" and spec["output"] is None,"different unchanged cplx5 original source")
need(row["native"]==old["native"]=={"exit":0,"stdout":sha(b""),"stderr":sha(b"")} and row["native_reexecution"] is False and row["neutral_native_executed"] is False and row["neutral"] is False and row["retained_neutral_oracle"] is False,"different native retention")
need(old["status"]=="structured-compiler-refusal" and old["translation"]["exit"]==2 and not old["profiles"] and old["diagnostics"]==[diag] and row["prior_primary"]==diag,"different earlier actual refusal")
need(row["translation"]["exit"]==0 and row["mapped"]["path"]=="src/go/cplx5.rs" and row["mapped"]["sha256"]=="deed9c99fc8604e9fa6fadbc66486109f654beeb08371fae9170fa50928e98e8","different historical actual generated original")
need(row["profiles"]["debug"]["dep_info_sha256"]=="e73ef056a1dd8cc7f55d6aa7c59a7e69280c87b44b5ae8e5e33ae2508bffd0f0" and
     row["profiles"]["release"]["dep_info_sha256"]=="9b0e506f093648c8865dad0d26ea293351874a63c536e8ba8448867fe2c4bb69","different historical linked stream receipts")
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
    "parent-complex-storage": [
        "23436b96af18960c5e90f2d709980537e51b6ecf67edd303025444ac6c2fffaf",
        "93f50ae99ce269d5c0108bc6092aa7170f8cdedea9b33689e1b9c2e68759ac9f",
        "7130b4706e5a121de0524606e2c53b196d78e7daef9ca35475aaa7b49bac6ee1",
        "4461581b6eee9b149bb14e6fe3f97af78558bc2561756bdbbe7e74a03327c650"
    ],
    "ordinary-int-frozen-array": [
        "78ccba678bd1ca0b575f3f5f5b36e1fa86c3dbc1032c68f0772cce263d526f03",
        "593ef7bc36f1f3e7b92b232493e6c0e7760fdcaec83f2e96b64c6422d53e8f6e",
        "0a888e66993163f906009c2d470fd4148b8b57e2317570fcf029a4e1964e8a16",
        "394f807cb9126c2150736ddb48d7c683e3c564a202e04225cc597f1bffdadebe"
    ]
}
negative=set(["parent-postspawn-store","parent-projection-address","worker-store","alternate-worker-call","worker-dynamic-index","secondary-worker-global","parent-root-copy","worker-helper-global","entry-reentry-gated","aggregate-capture-budget"])
need(len(neutral["cases"])==len(specs)==12 and set(rows)==set(specs)==set(positive)|negative,"different actual neutral roster")
need(all(x["neutral"] and x["neutral_native_executed"] and not x["native_reexecution"] and x["native"]["exit"]==0 and x["native"]["stdout"]==sha(b"") and x["source_sha256"]==sha(specs[x["id"]]["neutral_source"].encode()) for x in rows.values()),"different fresh neutral native history")
for key,(digest,mapped,debug,release) in positive.items():
    x=rows[key]
    need(x["status"]=="pass" and x["translation"]["exit"]==0 and x["native"]["stderr"]==digest and x["mapped"]["sha256"]==mapped and
         set(x["profiles"])=={"debug","release"} and all(y["status"]=="pass" and y["build"]["exit"]==0 and y["run"]==x["native"] for y in x["profiles"].values()) and
         x["profiles"]["debug"]["dep_info_sha256"]==debug and x["profiles"]["release"]["dep_info_sha256"]==release,"different historical ordinary exact neutral parity")
for key in negative:
    x=rows[key]
    need(x["status"]=="structured-refusal" and x["translation"]["exit"]==2 and not x.get("profiles") and
         specs[key]["expected_refusal_detail"] in x["diagnostic"]["detail"],"different former exact adjacent refusal")
need(rows["entry-reentry-gated"]["native"]["stderr"]==sha(b"17\n") and rows["aggregate-capture-budget"]["native"]["stderr"]==sha(b"7\n"),"different measured entry reentry or aggregate budget control")
fatal_manifest=(fatal_root/"manifest.json").read_bytes()
need(pin(fatal_manifest)==fatal["selection"] and fatal["runtime_GOTRACEBACK"]=="none" and fatal["plain_complex_fatal"] is True and fatal["general_unwind"] is False and fatal["full_default_traceback_parity"] is False,"different exact fatal selection/profile")
fspecs={x["id"]:x for x in json.loads(fatal_manifest)["cases"]}
frows={x["id"]:x for x in fatal["cases"]}
fatal_pins={
    "complex64-signed-zero": [
        "7f03651c50875caac55f6176db8dd83abb599a24cb1b2cd6d4f71b38f1767e52",
        "b793078a4149e34479b59fd7df6e63d35f9720d3fe5979599d72361c2dcf716f",
        "fa5f4f2768d65d5fee8a21e4f33fb6461d1cf611b822986c50942802bf24b36f"
    ],
    "complex128-fraction": [
        "b6ee5bf03b313110ada95c22b939a88d773291f24fdc3a2cbba87b199f36982e",
        "d422ee9752a49efc47a492227e3a5d85718161967ea324b9f56a82976645f90f",
        "6b6bc9fd6129704d8d4b628eab7045f86bb8ecab5b19927a4ad10bdb31bce30f"
    ]
}
need(len(fatal["cases"])==len(fspecs)==2 and set(frows)==set(fspecs)==set(fatal_pins),"different actual fatal neutral roster")
for key,(mapped,debug,release) in fatal_pins.items():
    x=frows[key];spec=fspecs[key]
    need(x["source"]==pin(spec["source"].encode()) and x["native_reexecution"] is False and x["new_native_executed"] is True and x["native_build"]["exit"]==0 and
         x["translation"]["exit"]==0 and x["status"]=="pass" and x["native"]=={"exit":2,"stdout":pin(b""),"stderr":pin(spec["stderr"].encode())},"different current historical fatal parity")
    need(x["mapped"]["sha256"]==mapped and x["physical_links"]["src/go_complex_scalar.rs"]=={"bytes":4110,"sha256":"0ca7445b821d250d8a989f16b6b422cfe48f9c3564e39a4696b745703deddd64"} and
         set(x["profiles"])=={"debug","release"} and all(y["build"]["exit"]==0 and y["run"]==x["native"] and set(y["linked"])==set(x["physical_links"]) for y in x["profiles"].values()) and
         x["profiles"]["debug"]["dependencies"]["sha256"]==debug and x["profiles"]["release"]["dependencies"]["sha256"]==release,"different actual fatal runtime/link receipts")
print("PASS retained historical unchanged cplx5 D/R required-success contract, two ordinary and two exact fatal neutral passes, ten adjacent refusals; eleven false original qualifications denied. No workload replay.")
