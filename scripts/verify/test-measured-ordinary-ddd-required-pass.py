#!/usr/bin/env python3
"""Source-only required-success contract and reviewed metadata, not raw receipt replay.

The historical actual qualification was independently verified before integration.
The raw ZIPs and candidate receipt bytes are intentionally not embedded or
reconstructed here. Only the already tracked native receipt is available for
byte-level verification. The tests exercise the current generic acceptance gate
on a small explicit projection of the observed result, not a fabricated receipt.
"""
import copy
import hashlib
import json
import runpy
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
def need(ok, message):
    if not ok:
        raise RuntimeError(message)
def sha(raw):
    return hashlib.sha256(raw).hexdigest()
def read(path, digest):
    raw = (ROOT / path).read_bytes()
    need(sha(raw) == digest, "different pinned source-only input: " + path)
    return raw
def parse(path,digest):
    return json.loads(read(path,digest))
empty=sha(b"")
old=parse("testdata/typed_ir/recursive-slice/retained-1070.json",
          "8e2445f0edf10db15ab2afce8a26973d10e173a09901fce31a6fda3f75a6bbfc")
old_case,=[x for x in old["cases"] if x["id"]=="ddd"]
native=old_case["native"]
need(native=={"exit":0,"stdout":empty,"stderr":empty} and old_case["source_sha256"]==
     "0e9c86c4eadea76c23722194f33e91e2a1b80795fa175883dc1ee8d7003dfebb" and
     old_case["translation"]["exit"]==2 and not old_case.get("profiles") and
     old_case["diagnostics"]==[{"code":"typed-ir-unsupported","path":"ddd.go","line":165,"column":13,
                               "detail":"recursive typed-ir Rust type expansion: 12"}],"different retained native/old refusal")
manifest=parse("testdata/typed_ir/retained-ddd-promoted-interface/manifest.json","30307b906b80dd1923e5e46d33735776975b7e60a2a721bccf412339c9069284")
row,=manifest["cases"]
need(row["id"]=="ddd" and row["required_pass"] is True and "neutral_source" not in row and
     "expected_refusal_detail" not in row and row["source"]==
     {"path":"test/ddd.go","bytes":4330,"git":"84503f7d5b182751a825ff42dc97e1cb01583e74",
      "sha256":old_case["source_sha256"]},"different required original selection")
inverse=copy.deepcopy(manifest)
del inverse["cases"][0]["required_pass"]
need(sha((json.dumps(inverse,indent=2)+"\n").encode())=="32a9c448d1f24f4bebd1c50f27d8cfbe19ffaab571dc6d56825c5492bda4d3d5","required-pass label changed prior selection")
observed=parse("testdata/typed_ir/retained-ddd-promoted-interface/reviewed-observed-metadata.json","cfa0799d239175bc9d7dcb80efad7168548dde1472d5b9db1346cfffee849a0a")
need(observed["schema"]=="rusty-gopher-reviewed-observed-qualification-metadata/v1" and
     observed["raw_receipt_bytes_embedded"] is False and observed["raw_transfer"] is False and
     observed["historical_workload_replay"] is False,"misrepresented metadata as retained archive")
need(observed["retained_native"]["sha256"]==manifest["prior_native"]["receipt_sha256"] and
     observed["retained_native"]["source_sha256"]==row["source"]["sha256"] and
     observed["retained_native"]["exit"]==native["exit"] and
     observed["retained_native"]["stdout_sha256"]==native["stdout"] and
     observed["retained_native"]["stderr_sha256"]==native["stderr"],"different observed native authority")
before=observed["previous_candidate"]
need(before["pr"]==1145 and before["actual_translation_exit"]==2 and before["generated_crate"] is False and
     before["native_reexecution"] is False and before["receipt_sha256"]=="e8af11a0899d45e05afd25716c5438d537fb8c6c26eb3fc9a198bba048fb254f","different observed earlier refusal")
actual=observed["original_pass"]
need(actual["pr"]==1157 and actual["translation_exit"]==0 and actual["source_sha256"]==row["source"]["sha256"] and
     actual["source_bytes"]==row["source"]["bytes"] and actual["source_git"]==row["source"]["git"] and
     actual["receipt_bytes"]==3897 and actual["receipt_sha256"]=="ddb5126c0e2337048c5698c16cd45d20c3f43f38f949b23b01704104aea094ca" and
     actual["native_reexecution"] is False and actual["source_only_backedge_refusal_test"]=="passed","different observed original success metadata")
need(actual["mapped_path"]=="src/go/ddd.rs" and actual["mapped_bytes"]==94265 and
     actual["mapped_sha256"]=="89a9b78c1197af34565477f0534732d978abcf32066fd062c0e3dc7ef074b92e","different observed generated source metadata")
for mode in ("debug","release"):
    d=actual[mode]
    need(d["build_exit"]==d["run_exit"]==0 and d["stdout_sha256"]==native["stdout"] and d["stderr_sha256"]==native["stderr"],
         "observed profile did not match native")
for key,path,npositive,nnegative,digest in (
    ("generic_promoted","testdata/typed_ir/recursive-promoted-method/manifest.json",2,6,"6c30f6494b3e6521e76eaba0329d1771d252acb2af16bcccf5d23b8d22328549"),
    ("generic_interface","testdata/typed_ir/recursive-local-interface/manifest.json",2,8,"4ea4b34dcec06740d8147037924b1e557be8075781f2f427d6e6d8aa16dfe8cc")):
    spec=parse(path,digest)
    group=observed[key];pos=[x for x in spec["cases"] if "expected_refusal_detail" not in x]
    neg=[x for x in spec["cases"] if "expected_refusal_detail" in x]
    need(len(pos)==npositive and len(neg)==nnegative and {x["id"] for x in pos}=={x["id"] for x in group["positive"]} and
         group["native_valid_adjacent_refusals"]==nnegative and group["positive_native_debug_release_exit"]==0 and
         group["positive_stdout_bytes"]==0 and group["prior_ddd_reexecution"] is False,"different observed neutral qualification scope")
need(observed["generic_interface"]["compiler_sha256"]==actual["compiler_sha256"],"different candidate compiler metadata")
api=runpy.run_path(str(ROOT/"scripts/verify/replay-measured-ordinary.py"),run_name="ddd_source_contract")
required=api["required_original_pass"]
accepted=api["accepted_result"]
need(required(row,False),"current verifier forgot required pass")
for invalid,neutral in [(dict(row,required_pass=False),False),(row,True),(dict(row,expected_refusal_detail="test"),False)]:
    try:
        required(invalid,neutral)
    except RuntimeError:
        pass
    else:
        raise RuntimeError("current verifier accepted invalid required declaration")
# Explicit minimum contract projection of the observed statuses/streams.
# This is a unit-test object, NOT the historical receipt or a reconstruction.
projection={"required_pass":True,"neutral":False,"status":"pass","native":native,
            "profiles":{mode:{"status":"pass","build":{"exit":actual[mode]["build_exit"]},
                              "run":{"exit":actual[mode]["run_exit"],"stdout":actual[mode]["stdout_sha256"],
                                     "stderr":actual[mode]["stderr_sha256"]}} for mode in ("debug","release")}}
need(accepted(projection),"current required-success predicate rejected observed success projection")
def reject(edit):
    x=copy.deepcopy(projection);edit(x)
    need(not accepted(x),"false required original qualification accepted")
reject(lambda x:x.update(status="structured-refusal"))
reject(lambda x:x.update(native=None))
reject(lambda x:x["native"].update(exit=2))
reject(lambda x:x.update(profiles={}))
reject(lambda x:x["profiles"].pop("release"))
reject(lambda x:x["profiles"].update(extra={}))
reject(lambda x:x["profiles"]["debug"]["build"].update(exit=1))
reject(lambda x:x["profiles"]["release"].update(status="blocked"))
reject(lambda x:x["profiles"]["debug"]["run"].update(stdout="wrong"))
reject(lambda x:x["profiles"]["release"]["run"].update(stderr="wrong"))
reject(lambda x:x.update(neutral=True))
print("PASS ddd required-success source contract and independently observed qualification metadata; eleven false original qualifications denied. Only existing native receipt bytes verified; no historical raw receipt reconstruction or workload replay.")
