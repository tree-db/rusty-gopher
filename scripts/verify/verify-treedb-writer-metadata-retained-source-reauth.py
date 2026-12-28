#!/usr/bin/env python3
"""Reauthenticate actual retained emitted metadata source; no compiler/native/Rust replay."""
import argparse
import base64
import copy
import hashlib
import json
from pathlib import Path
import stat
import sys
import zipfile

HERE=Path(__file__).resolve(strict=True).parent
PARENT="7b0b4a3f421a6f38ee275af9d45fedef9a56eb02"
ARTIFACT=18064550458
ZIP_SIZE=1450979
ZIP_SHA="a27cb685fc1bc027773eab4aabb9a4d7aa3dc2aa40a43394d46ec5af1bfefeec"
RESULT_SHA="c3ccc4e21e2caaa991fd3fc34a359d303dea6728ffa9b0724eb99e6024a6dd12"
DIAG_SIZE=9989734
DIAG_SHA="e48c95eae6c6c9d4c9126fc33748a110cc435ee89a3737e3f5121002fce744fb"
FAILED="qualify-treedb-valuelog-writer-compact-eligibility-method-metadata-fragment.py"
FAILED_BLOB="e650f6f51a12d3059562ad98ea5eec7602f76dcd"
BASE="qualify-treedb-valuelog-summary-decoder-root-cut-source.py"
BASE_BLOB="dcffcdf72ff1ffd09c18cbfa6bb14ff7d26cba01"
ROSTER={"RESULT.json","profile.stdout","profile.stderr","cache.stdout","cache.stderr","go-list.stdout","go-list.stderr","translate.stdout","translate.stderr","diagnostics.json"}
EXPECTED={
 "writer-eligibility.rs":(2733,"49a08214fe563f61a9f7ae13c54be60386ebf9f556fb5b45e9948742ce3fbfbd"),
 "go_memory_types.rs":(267,"1737703a68ecde555a2484402616ee63737ae79f39f7b19ec47211ab96a7d3f8"),
 "go_root_cut_abi.rs":(186,"708311e68c62c61a8c551c0b1db3cbd83f60548c054afdf0dcd0374257540723"),
 "go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
 "go_callable.rs":(4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"),
 "writer-eligibility-fragment.json":(20929,"9531170aeee05b631dcd14aabf66076dba2689d7fe2819916c64bcb56acc9835"),
}
class ProbeError(RuntimeError):pass
def need(ok,reason):
    if not ok:raise ProbeError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(p,directory=False):
    need(p.is_absolute() and p.resolve(strict=True)==p and not p.is_symlink() and (p.is_dir() if directory else p.is_file()),"different physical retained input")
    return p
def raw_definition(name,pin):
    path=physical(HERE/name);raw=path.read_bytes()
    need(blob(raw)==pin,"different exact authenticated retained definition bytes")
    return path,raw
def defs(path,raw):
    d={"__file__":str(path),"__name__":"retained_actual_metadata_definitions_only"}
    exec(compile(raw,str(path),"exec"),d,d)
    return d
def read_zip(path):
    path=physical(path)
    need(path.stat().st_size==ZIP_SIZE and sha(path.read_bytes())==ZIP_SHA,"different final immutable failed source-witness ZIP")
    with zipfile.ZipFile(path) as z:
        rows=z.infolist()
        need(len(rows)==len(ROSTER) and {r.filename for r in rows}==ROSTER and len({r.filename for r in rows})==len(rows) and
             sum(r.file_size for r in rows)<=32*1024*1024 and all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) for r in rows),
             "different exact regular retained diagnostic member roster")
        need(z.testzip() is None,"different retained ZIP member CRC")
        return {n:z.read(n) for n in ("RESULT.json","diagnostics.json","go-list.stdout","go-list.stderr")}

def base_scope(old):
    path,raw=raw_definition(BASE,BASE_BLOB)
    # Same exact original source-custody specialization seams as the
    # already-qualified method support, definitions only. No main call.
    text=raw.decode("utf-8")
    for a,b in (
        ('ORIGINAL = "internal/valuelog/vptr_summary.go"','ORIGINAL = '+repr(old["ROOT_FILE"])),
        ('ORIGINAL_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"','ORIGINAL_BLOB = '+repr(old["ROOT_BLOB"])),
        ('len(data)==17624','len(data)==111030'),
        ('f03c5b9e9ee1783c7e8224ab7c95338d6e6532e5','441943ef18caf6067ef963c8f221728a2e582e8f'),
        ('row.get("role")=="function"','row.get("role")=="method"')):
        need(text.count(a)==1,"different unique retained original source definition seam")
        text=text.replace(a,b,1)
    ns=defs(path,text.encode())
    ns.update({"ORIGINAL_ID":old["ROOT"],"ORIGINAL_SIGNATURE":old["SIG"],"DECL_START":9770,"DECL_END":9930,
               "DECL_SHA":old["DECL_SHA"],"BODY_SHA":old["BODY_SHA"],"SITES":old["SITES"],"CUTS":old["CUTS"],"STATUS":b""})
    return ns

def selected_sdk(ns,listing,sdk,old,source):
    need(len(listing)<=8<<20 and sdk.is_absolute(),"different bounded retained SDK selection")
    rows=ns["stream_json"](listing)
    need(len(rows)==209 and len({x.get("ImportPath") for x in rows})==209,"different actual selected package roster")
    val=[r for r in rows if r.get("ImportPath")==old["OWNER"]]
    osrows=[r for r in rows if r.get("ImportPath")=="os"]
    need(len(val)==len(osrows)==1 and not val[0].get("Error") and not val[0].get("Incomplete") and
         val[0].get("GoFiles",[]).count("writer.go")==1 and val[0].get("GoFiles",[]).count("leaf_page_payload.go")==1 and
         Path(val[0]["Dir"]).is_absolute() and val[0]["Dir"].endswith("/internal/valuelog"),
         "different exact retained original package selection")
    row=osrows[0]
    need(row.get("Standard") is True and row.get("Goroot") is True and not row.get("Error") and not row.get("Incomplete") and
         row.get("GoFiles",[]).count("file.go")==1 and Path(row["Dir"]).is_absolute() and row["Dir"].endswith("/src/os"),
         "different actual retained canonical SDK os.File selection")
    data=physical(physical(sdk,directory=True)/"src/os/file.go").read_bytes()
    name=data[2015:2061]
    need(len(data)==30167 and sha(data)==old["STOCK"]["os/file.go"] and sha(name)=="864ada6f103e2f3a0e490ea8b4490dde145a1f493e6032a738ebf993182efdc1" and
         name==b"func (f *File) Name() string { return f.name }","different actual read-only pinned SDK Name bytes")
    sdk_receipt={"source":"os/file.go","sha256":old["STOCK"]["os/file.go"],"declaration":[2015,2061],"declaration_sha256":sha(name),
                 "opaque_file_layout":True,"provider_grant":False}
    selected={old["ROOT_FILE"]:sha(physical(source/old["ROOT_FILE"]).read_bytes())}
    return sdk_receipt,selected

def main():
    ap=argparse.ArgumentParser();ap.add_argument("--artifact",type=Path,required=True);ap.add_argument("--original-source",type=Path,required=True)
    ap.add_argument("--sdk-root",type=Path,required=True);ap.add_argument("--out",type=Path,required=True);a=ap.parse_args()
    source=physical(a.original_source,directory=True);sdk=physical(a.sdk_root,directory=True)
    need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent and not a.out.exists() and not a.out.is_relative_to(source),
         "different exact fresh pure metadata evidence destination")
    a.out.mkdir(mode=0o700)
    result={"schema":"rg-retained-actual-writer-guarded-metadata-source/v1","parent":PARENT,"artifact":ARTIFACT,"zip_sha256":ZIP_SHA,
            "historical_result_sha256":RESULT_SHA,"historical_diagnostics_sha256":DIAG_SHA,"historical_witness_outcome":"probe_integrity_or_operation_failure",
            "historical_witness_failure":"different exact original emitted bool ABI","compiler_executed":False,"native_executed":False,"rust_executed":False,
            "database_executed":False,"raw_zip_preserved":False,"outcome":"failed"}
    try:
        z=read_zip(a.artifact);report=json.loads(z["RESULT.json"]);diag=json.loads(z["diagnostics.json"])
        need(sha(z["RESULT.json"])==RESULT_SHA and len(z["diagnostics.json"])==DIAG_SIZE and sha(z["diagnostics.json"])==DIAG_SHA and not z["go-list.stderr"],
             "different exact immutable original failure receipt/diagnostics bytes")
        need(report.get("outcome")=="probe_integrity_or_operation_failure" and "archive_admission" not in report and
             report.get("first_reason")=="different exact original emitted bool ABI" and report.get("compiler_stage")=="source" and
             report.get("diagnostics_sha256")==DIAG_SHA and report.get("diagnostics_bytes")==DIAG_SIZE and "located_original_emission" not in report and
             report.get("native_original_executed") is False and report.get("rust_application_built_or_executed") is False,
             "different actual historical failed witness boundary")
        admission=diag["archive_source_admission"];checked=admission["diagnostic_checked_source"];focus=checked["focused_source_calls"]
        need(diag.get("stage")=="source" and diag.get("graph_state")=="not_built" and admission.get("typecheck_started") is False and
             admission.get("diagnostic_focus_cut_local_ir") is True and admission.get("diagnostic_focus_cut_fragment") is True and
             not admission.get("diagnostic_focus_root_observation") and not admission.get("diagnostic_local_body") and
             focus.get("root_cut_local_ir_requested") is True and focus.get("root_cut_fragment_requested") is True and not focus.get("root_fragment"),
             "different actual retained private method source request")
        raw_ir=focus["root_cut_local_ir"];frag=raw_ir["fragment"]
        need(raw_ir["status"]=="local_ir_checked" and frag["status"]=="fragment_rendered" and "params" not in frag,
             "different actual raw complete source fragment and canonical omitted empty params")
        projected=copy.deepcopy(checked);pf=projected["focused_source_calls"];pf["root_cut_fragment_requested"]=False;physical_ir=pf["root_cut_local_ir"];physical_ir.pop("fragment")
        path,raw=raw_definition(FAILED,FAILED_BLOB)
        failed=defs(path,raw);previous=failed["definitions"](failed["PREVIOUS"],failed["PREVIOUS_BLOB"]);old=previous["definitions"]()
        # Exactly one canonical serialized-empty-parameter condition is
        # corrected. The original strict witness remains byte-identical.
        anchor=b'frag.get("params")==[]'
        need(raw.count(anchor)==1,"different exact measured omitted-params verifier seam")
        corrected_raw=raw.replace(anchor,b'("params" not in frag)',1)
        need(corrected_raw.replace(b'("params" not in frag)',anchor,1)==raw,"different reversible exact one-condition witness correction")
        fixed=defs(path,corrected_raw)
        ns=base_scope(old);receipt=ns["original_receipt"](source)
        stock,pins=selected_sdk(ns,z["go-list.stdout"],sdk,old,source)
        old["stock"]=lambda _ns:copy.deepcopy(stock)
        observed=old["census"](ns,projected,receipt,source,pins)
        need(observed.get("complete") is True,"different exact retained complete checked source census")
        copied_source=fixed["source_controls"](ns,old,projected,receipt,source,pins)
        actual=previous["matcher"](ns,projected,receipt,source,pins,old)
        need(actual.get("method_local_ir_status")=="local_ir_checked" and actual.get("local_ir_independently_verified") is True and
             actual["method_local_ir"]==physical_ir and len(fixed["canon"](physical_ir))==fixed["IR_SIZE"] and sha(fixed["canon"](physical_ir))==fixed["IR_SHA"],
             "different exact reauthenticated complete prior #2221 actual physical IR")
        try:failed["fragment_assets"](ns,physical_ir,frag,source)
        except ns["ProbeError"] as exc:need(str(exc)=="different exact original emitted bool ABI","different independently repeated old exact serialized witness refusal")
        else:raise ProbeError("historical exact strict omitted-params refusal disappeared")
        assets,scope=fixed["fragment_assets"](ns,physical_ir,frag,source)
        controls=fixed["emitted_controls"](ns,physical_ir,frag,source)
        false_abi={}
        for label,value in (("explicit_empty_params",[]),("explicit_null_params",None),("unexpected_argument",[{"go_type":"string","rust_type":"Vec<u8>"}])):
            bad=copy.deepcopy(frag);bad["params"]=value
            try:fixed["fragment_assets"](ns,physical_ir,bad,source)
            except ns["ProbeError"] as exc:need(str(exc)=="different exact original emitted bool ABI","different copied omitted-params refusal");false_abi[label]=True
            else:raise ProbeError("accepted contradictory provided serialized params")
        need({k:(len(v),sha(v)) for k,v in assets.items()}==EXPECTED and scope["status"]=="fragment_rendered" and scope.get("independent_complete_dispatch") is True and
             len(copied_source)==3 and all(copied_source.values()) and len(actual["copied_physical_controls"])==4 and all(actual["copied_physical_controls"].values()) and
             len(controls)==4 and all(controls.values()) and len(false_abi)==3 and all(false_abi.values()),
             "different independently verified actual generated source/ABI and copied control roster")
        dest=a.out/"fragment-assets";dest.mkdir(mode=0o700)
        for name,bytes_ in assets.items():
            with (dest/name).open("xb") as out:out.write(bytes_)
        bundle=(json.dumps({"files":{k:base64.b64encode(v).decode("ascii") for k,v in sorted(assets.items())}},sort_keys=True,separators=(",",":"))+"\n").encode()
        need(len(bundle)<=1024*1024,"different bounded exact retained source bundle")
        manifest={"size":len(bundle),"sha256":sha(bundle),"files":{k:{"size":len(v),"sha256":sha(v)} for k,v in assets.items()},"chunks":(len(bundle)+3071)//3072}
        result.update(outcome="retained_actual_fragment_verified",historical_strict_refusal_reproduced=True,canonical_params_omitted=True,
                      actual_local_ir_independently_verified=True,actual_emitted_fragment_independently_verified=True,source_controls=copied_source,
                      copied_physical_controls=actual["copied_physical_controls"],copied_emitted_controls=controls,copied_false_abi_controls=false_abi,
                      actual_source=scope,public_source_bundle=manifest)
        print(json.dumps({"writer_metadata_public_source_bundle":manifest},sort_keys=True))
        for off in range(0,len(bundle),3072):
            raw=bundle[off:off+3072];print(json.dumps({"writer_metadata_public_source_chunk":{"offset":off,"size":len(raw),"sha256":sha(raw),"base64":base64.b64encode(raw).decode("ascii")}},sort_keys=True))
    except Exception as exc:
        result["failure"]=str(exc);raise
    finally:
        with (a.out/"RESULT.json").open("x") as out:json.dump(result,out,sort_keys=True,indent=2);out.write("\n")
    return 0
if __name__=="__main__":raise SystemExit(main())
