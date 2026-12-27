#!/usr/bin/env python3
"""Exact original generated split tuple fragment source proof, no execution."""
import base64
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import sys

HERE=Path(__file__).resolve(strict=True).parent
PRIOR=runpy.run_path(str(HERE/"qualify-treedb-valuelog-summary-split-root-observation.py"))
SOURCE=PRIOR["PRIOR"]
SPLIT_ID=SOURCE["ORIGINAL_ID"]
STRIP_ID=SOURCE["STRIP_ID"]
ERROR_SOURCE_SHA="865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"
RUNTIME_PINS={
    "go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
    "go_callable.rs":(4908,"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"),
    "go_interface.rs":(21738,"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"),
    "go_interface_std.rs":(27581,"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"),
    "go_fmt_scalar.rs":(77657,"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"),
}
SLICE="crate::go_memory::Slice<u8>"
ERROR="crate::go_interface::InterfaceValue"
TUPLE="("+SLICE+", "+SLICE+", "+ERROR+")"
MANIFEST="split-fragment.json"
SUCCESS="original_summary_split_tuple_private_root_fragment_rendered_no_execution"

def digest(data):return hashlib.sha256(data).hexdigest()

def files_from_receipt(r):
    root=r["rust_fragment"].encode("utf-8")
    trait=r["cut_trait_rust"].encode("utf-8")
    if r["rust_sha256"]!=digest(root) or r["cut_trait_sha256"]!=digest(trait) or r["rust_types"]!="" or r["rust_types_sha256"]!=digest(b""):
        raise ValueError("different exact generated tuple source/type digest")
    files={"split.rs":root,"go_root_observation_abi.rs":trait}
    for asset in r["runtime_sources"]:
        name=asset["path"];data=asset["source"].encode("utf-8")
        if name in files or name not in RUNTIME_PINS or RUNTIME_PINS[name]!=(len(data),digest(data)) or asset["sha256"]!=digest(data):
            raise ValueError("different exact pinned runtime source asset")
        files[name]=data
    if set(files)!={"split.rs","go_root_observation_abi.rs",*RUNTIME_PINS}:
        raise ValueError("different exact complete generated asset roster")
    return files

def check_fragment(ns,ir,focus):
    need=ns["need"]
    f=ir.get("fragment")
    need(isinstance(f,dict),"missing actual explicit tuple fragment observation")
    if f.get("status")!="fragment_rendered":
        need(f.get("status")=="refused" and isinstance(f.get("failure"),str) and f["failure"] and not f.get("receipt"),
             "partial refused tuple source fragment")
        return {"status":"refused","reason":f["failure"]},None
    r=f.get("receipt")
    proof=ir["read_only_tuple"]
    need(isinstance(r,dict) and not f.get("failure") and r.get("schema")=="go2rust-focused-root-observation-fragment/v1" and
         r.get("declaration")==focus["bodies"][0] and r.get("read_only_tuple")==proof and r.get("mutable_formal_index")==-1 and
         all(r.get(k) is False for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")),
         "different actual no-stock read-only tuple fragment scope")
    params,results=r.get("params"),r.get("results")
    need(isinstance(params,list) and len(params)==3 and [x["rust_type"] for x in params]==[SLICE,"i64","u8"] and
         [x["go_type"] for x in params[:2]]==["[]byte","int"] and params[2]["go_type"] in ("byte","uint8") and
         isinstance(results,list) and len(results)==3 and [x["rust_type"] for x in results]==[SLICE,SLICE,ERROR] and
         [x["go_type"] for x in results]==["[]byte","[]byte","error"],"different exact generated ordered tuple root ABI")
    need(r.get("caller_error_abi")=={"go_type":"error","rust_type":ERROR} and r.get("caller_error_parameter")=="_g_observed_caller_error" and
         r.get("caller_error_source")=="ErrCorrupt" and r.get("caller_error_loads")==1 and r.get("caller_error_sdk_source_sha256")==ERROR_SOURCE_SHA,
         "different exact emitted caller-owned error source")
    need(r.get("records")==[] and r.get("endian_sites")==[] and r.get("stock_source_sha256")=={} and
         r.get("stock_selected_go_files")==[] and r.get("stock_compiled_go_files")==[] and r.get("rust_types")=="" and
         r.get("rust_types_sha256")==digest(b""),"unexpected generated record or stock provider demand")
    metadata=r.get("metadata_only_types")
    need(isinstance(metadata,list) and len(metadata)==1 and metadata[0].get("canonical_builtin_use_counts")=={"len":1} and
         len(metadata[0].get("canonical_builtin_symbols",[]))==1 and metadata[0].get("type_id",0)>0,
         "different actual canonical len metadata-only type custody")
    call=ir["calls"][0];cuts=r.get("cuts")
    name="cut_g_stripFrameSummaryTrailerBytes_"+digest(STRIP_ID.encode())[:16]
    need(isinstance(cuts,list) and len(cuts)==1 and cuts[0].get("stable_cut_key")==STRIP_ID and cuts[0].get("source")==call["source"] and
         cuts[0].get("declaration")==call["cut"] and cuts[0].get("rust_name")==name and
         cuts[0].get("instance")==call["instance"] and cuts[0].get("symbol")==call["symbol"] and
         cuts[0].get("calls")==1 and cuts[0].get("needs_independent_implementation") is True and not cuts[0].get("receiver") and
         cuts[0].get("params")==[params[0],params[2]] and cuts[0].get("results")==results,
         "different exact emitted direct tuple cut authority/ABI")
    trait="pub trait RootCuts: 'static {\n    fn "+name+"(arg0: "+SLICE+", arg1: u8) -> "+TUPLE+";\n}\n"
    need(r.get("cut_trait_rust")==trait and r.get("cut_trait_sha256")==digest(trait.encode()),"different exact generated caller tuple trait")
    raw=r.get("rust_fragment");symbol=r.get("rust_symbol")
    need(isinstance(raw,str) and 0<len(raw.encode())<=128<<10 and isinstance(symbol,str) and
         re.fullmatch(r"s_[1-9][0-9]*_g_splitFrameSummaryTrailer",symbol) is not None and
         r.get("rust_sha256")==digest(raw.encode()),"different exact retained ordinary emitted split source")
    first=raw.splitlines()[0]
    pattern=(r"pub fn "+re.escape(symbol)+r"<Cut: crate::go_root_observation_abi::RootCuts>\("+", ".join(
        r"mut ([A-Za-z_][A-Za-z0-9_]*): "+re.escape(t) for t in (SLICE,"i64","u8"))+
        r", _g_observed_caller_error: "+re.escape(ERROR)+r"\) -> "+re.escape(TUPLE)+r" \{")
    match=re.fullmatch(pattern,first)
    need(match is not None and len(set(match.groups()))==3,"different actual complete generated split function first-line ABI")
    # Exact full emitted statement lines are independently joined to
    # actual physical input/output SSA identities. No raw substring-only
    # authority, no claim this is a whole Rust syntax parser.
    inputs=call["inputs"];outputs=call["results"]
    statement="{ let (_g_call_result_0, _g_call_result_1, _g_call_result_2) = Cut::"+name+"("+", ".join("t_"+str(v)+".clone()" for v in inputs)+");\n"
    statement+="".join("t_"+str(v)+" = _g_call_result_"+str(j)+";\n" for j,v in enumerate(outputs))+"}"
    lines=raw.splitlines();body="\n".join(lines)
    need(body.count(statement)==1 and raw.count("Cut::"+name+"(")==1,"different actual generated ordered direct tuple assignment")
    err_line="t_"+str(proof["invalid_values"][2])+" = _g_observed_caller_error.clone();"
    need(lines.count(err_line)==1 and raw.count("_g_observed_caller_error.clone()")==1,
         "different actual generated invalid singleton error read")
    need("crate::go_memory_types::" not in raw and "crate::go_callable::" not in raw and "from_le_bytes(" not in raw and "from_be_bytes(" not in raw,
         "unexpected generated nominal/callback/stock code")
    try:files=files_from_receipt(r)
    except ValueError as exc:raise ns["ProbeError"](str(exc)) from exc
    manifest=json.dumps(r,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode("utf-8")+b"\n"
    need(len(manifest)<=1024*1024 and all(len(x)<=512*1024 for x in files.values()),"different bounded public generated source extent")
    files[MANIFEST]=manifest
    return {"status":"fragment_rendered","rust_symbol":symbol,"rust_sha256":r["rust_sha256"],"cut_trait_sha256":r["cut_trait_sha256"],
            "manifest_sha256":digest(manifest),"generated_files":{n:{"bytes":len(x),"sha256":digest(x)} for n,x in files.items()},
            "params":params,"results":results,"cut":cuts[0],"caller_error_sdk_source_sha256":ERROR_SOURCE_SHA,
            "read_only_tuple":proof,"emission_authority":False,"application_authority":False},files

def checked_cut_owner_and_pin(ns,checked,focus):
    need=ns["need"]
    matches=[(pkg,row) for pkg in checked["packages"] for row in pkg.get("declarations",[]) if row.get("id")==STRIP_ID]
    need(len(matches)==1 and matches[0][0].get("package")==SOURCE["OWNER"] and
         matches[0][0].get("status")=="source_typechecked","different actual checked containing cut owner")
    cut=focus["cut_declarations"][0]
    need(matches[0][1]==cut,"different actual checked cut roster")
    need(cut.get("go_signature")==SOURCE["CUTS"][STRIP_ID]["go_signature"],"different independently pinned checked cut signature")

def checked_cut_controls(ns,checked,focus):
    need,ProbeError=ns["need"],ns["ProbeError"]
    checked_cut_owner_and_pin(ns,checked,focus)
    def refused(mutate,why):
        changed=copy.deepcopy(checked);f=changed["focused_source_calls"]
        mutate(changed,f)
        try:checked_cut_owner_and_pin(ns,changed,f)
        except ProbeError as exc:
            need(str(exc)==why,"different independent checked cut control boundary: "+str(exc))
            return True
        raise ProbeError("incorrect actual independent checked cut receipt accepted")
    def same_wrong_signature(c,f):
        row=next(row for pkg in c["packages"] for row in pkg.get("declarations",[]) if row.get("id")==STRIP_ID)
        forged="func(afterPrefix []byte, flags uint16) (framePayload []byte, summaryEnvelope []byte, err error)"
        row["go_signature"]=forged
        f["cut_declarations"][0]["go_signature"]=forged
    def wrong_owner(c,f):
        origin=next(pkg for pkg in c["packages"] if any(row.get("id")==STRIP_ID for row in pkg.get("declarations",[])))
        other=next(pkg for pkg in c["packages"] if pkg.get("package")!=SOURCE["OWNER"] and pkg.get("status")=="source_typechecked")
        row=next(row for row in origin["declarations"] if row.get("id")==STRIP_ID)
        origin["declarations"].remove(row)
        other.setdefault("declarations",[]).append(row)
    return {
        "same_forged_cut_signature_in_both_rows":refused(same_wrong_signature,"different independently pinned checked cut signature"),
        "cut_relocated_to_other_checked_owner":refused(wrong_owner,"different actual checked containing cut owner"),
    }

def matcher(ns,checked,receipt,source,pins):
    need,ProbeError=ns["need"],ns["ProbeError"]
    focus=checked.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("root_observation_requested") is True and
         focus.get("root_observation_fragment_requested") is True and not focus.get("root_cut_local_ir_requested") and
         not focus.get("root_cut_fragment_requested") and not focus.get("root_cut_local_ir"),"different explicit tuple fragment report-only mode")
    # Independently rejoin the actual raw checked source/IR using the
    # prior source-only verifier's definitions. This local projection
    # removes only the new fragment observation and flag, not the
    # actual physical receipt, and does not run any prior compiler.
    projected=copy.deepcopy(focus)
    projected["root_observation_fragment_requested"]=False
    if isinstance(projected.get("root_observation"),dict):projected["root_observation"].pop("fragment",None)
    actual=PRIOR["matcher"](ns,dict(checked,focused_source_calls=projected),receipt,source,pins)
    if not actual["complete"] or not actual.get("root_observation",{}).get("verified_cfg"):return actual
    source_controls=checked_cut_controls(ns,checked,focus)
    raw=focus["root_observation"]
    summary,files=check_fragment(ns,raw,focus)
    actual["root_fragment"]=summary
    if files is None:return actual
    def refused(mutate,why):
        changed=copy.deepcopy(raw);mutate(changed["fragment"]["receipt"])
        try:check_fragment(ns,changed,focus)
        except ProbeError as exc:
            need(str(exc)==why,"different actual generated tuple receipt control boundary: "+str(exc))
            return True
        raise ProbeError("incorrect actual generated tuple receipt accepted")
    def width(r):
        r["params"][1]["rust_type"]="i32"
        first,sep,tail=r["rust_fragment"].partition("\n")
        r["rust_fragment"]=first.replace(": i64,",": i32,",1)+sep+tail
        r["rust_sha256"]=digest(r["rust_fragment"].encode())
    def cut_symbol(r):r["cuts"][0]["symbol"]+=10000
    def return_swap(r):
        a,b=raw["read_only_tuple"]["returned_values"][:2]
        first="t_"+str(a)+" = _g_call_result_0;"
        second="t_"+str(b)+" = _g_call_result_1;"
        need(first in r["rust_fragment"] and second in r["rust_fragment"],"missing actual tuple assignment control")
        r["rust_fragment"]=r["rust_fragment"].replace(first,"t_"+str(a)+" = _g_call_result_1;",1).replace(second,"t_"+str(b)+" = _g_call_result_0;",1)
        r["rust_sha256"]=digest(r["rust_fragment"].encode())
    def error_count(r):r["caller_error_loads"]+=1
    def runtime(r):
        asset=r["runtime_sources"][0];asset["source"]+="\n";asset["sha256"]=digest(asset["source"].encode())
    summary["receipt_controls"]={
        **source_controls,
        "changed_root_width":refused(width,"different exact generated ordered tuple root ABI"),
        "wrong_physical_cut_symbol":refused(cut_symbol,"different exact emitted direct tuple cut authority/ABI"),
        "same_type_emitted_result_swap":refused(return_swap,"different actual generated ordered direct tuple assignment"),
        "wrong_caller_error_count":refused(error_count,"different exact emitted caller-owned error source"),
        "self_consistent_other_runtime":refused(runtime,"different exact pinned runtime source asset"),
    }
    # Generated source is exposed only after every actual source, ABI,
    # asset and copied receipt check. The workflow uploads this staged
    # set only if the entire explicit source observation succeeds.
    need(sys.argv.count("--out")==1,"different exact source output argument")
    out=Path(sys.argv[sys.argv.index("--out")+1])
    need(out.is_absolute() and out.resolve(strict=True)==out and out.is_dir(),"nonphysical source output")
    stage=out/"fragment-assets.staging";dest=out/"fragment-assets"
    need(not stage.exists() and not stage.is_symlink() and not dest.exists() and not dest.is_symlink(),"different fresh source asset output")
    stage.mkdir(mode=0o700)
    try:
        for name,data in files.items():
            need(Path(name).name==name,"invalid generated source filename")
            with (stage/name).open("xb") as f:f.write(data)
        need({x.name for x in stage.iterdir()}==set(files) and all((stage/name).read_bytes()==data for name,data in files.items()),
             "different complete staged generated source bytes")
        os.rename(stage,dest)
    finally:
        if stage.exists():shutil.rmtree(stage)
    return actual

def export_retained_public_source_bundle(out):
    def require(ok,message):
        if not ok:raise ValueError(message)
    require(out.is_absolute() and out.resolve(strict=True)==out and out.is_dir(),"different physical successful source proof")
    result=json.loads((out/"RESULT.json").read_bytes())
    require(result.get("schema")=="rg-fresh-original-valuelog-summary-split-root-fragment/v1" and result.get("outcome")==SUCCESS and result.get("native_original_executed") is False and
            result.get("rust_application_built_or_executed") is False,"only successful source-only proof may be exported")
    summary=result["archive_admission"]["focused_source_calls"]["root_fragment"]
    require(summary.get("status")=="fragment_rendered" and summary.get("emission_authority") is False and
            summary.get("application_authority") is False and all(summary["receipt_controls"].values()),"different successful generated source proof summary")
    directory=out/"fragment-assets"
    require(directory.resolve(strict=True)==directory and directory.is_dir(),"different physical generated source directory")
    manifest=(directory/MANIFEST).read_bytes()
    require(0<len(manifest)<=1024*1024 and digest(manifest)==summary["manifest_sha256"],"different successful generated manifest")
    r=json.loads(manifest)
    files=files_from_receipt(r);files[MANIFEST]=manifest
    require({x.name for x in directory.iterdir()}==set(files),"different complete public source asset roster")
    for name,data in files.items():
        path=directory/name
        require(path.resolve(strict=True)==path and path.is_file() and path.read_bytes()==data,"different exact retained public asset")
        require(len(data)<=512*1024 and summary["generated_files"].get(name)=={"bytes":len(data),"sha256":digest(data)},
                "different public source asset digest/extent")
    require(set(summary["generated_files"])==set(files),"different successful public source file census")
    chunk_bytes=3072
    chunks=[manifest[i:i+chunk_bytes] for i in range(0,len(manifest),chunk_bytes)]
    print(json.dumps({"retained_public_source_bundle":{"schema":"rg-retained-public-fragment-bundle/v1","encoding":"base64",
        "manifest_bytes":len(manifest),"manifest_sha256":digest(manifest),"chunk_bytes":chunk_bytes,"chunks":len(chunks),
        "files":summary["generated_files"]}},sort_keys=True))
    for index,chunk in enumerate(chunks):
        print(json.dumps({"retained_public_source_chunk":{"offset":index*chunk_bytes,"bytes":len(chunk),
            "sha256":digest(chunk),"base64":base64.b64encode(chunk).decode("ascii")}},sort_keys=True))

if __name__=="__main__":
    if len(sys.argv)==4 and sys.argv[1:3]==["--export-retained-public-source-bundle","--out"]:
        export_retained_public_source_bundle(Path(sys.argv[3]))
        sys.exit(0)
    ns=runpy.run_path(str(HERE/"retained-root-cut-source-census-support.py"))
    command="cmd/rg-valuelog-summary-split-fragment-probe/main.go"
    wrapper="internal/valuelog/rg_value_ptr_summary_split_fragment_probe.go"
    sys.exit(ns["run_source_census"]({
        "root_id":SPLIT_ID,"root_role":"function","root_signature":SOURCE["ORIGINAL_SIGNATURE"],
        "decl_start":SOURCE["DECL_START"],"decl_end":SOURCE["DECL_END"],"decl_sha256":SOURCE["DECL_SHA"],
        "body_sha256":SOURCE["BODY_SHA"],"decl_blob":SOURCE["DECL_BLOB"],
        "command":command,"command_bytes":SOURCE["COMMAND_BYTES"],"wrapper":wrapper,"wrapper_bytes":SOURCE["WRAPPER_BYTES"],
        "sites":SOURCE["SITES"],"cuts":SOURCE["CUTS"],"stock_source_pins":{"errors/errors.go":ERROR_SOURCE_SHA},
        "outcome_prefix":"original_summary_split_tuple","compiler_parent":"272e60b1418b3251eabaabe58b846e838122c656",
        "observe_root":True,"emit_root":True,"report_schema":"rg-fresh-original-valuelog-summary-split-root-fragment/v1",
    },matcher))
