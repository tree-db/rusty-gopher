#!/usr/bin/env python3
"""Actual unchanged original read-only scalar root fragment; no execution."""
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
PRIOR_NAME="qualify-treedb-valuelog-record-size-scalar-local-ir.py"
PRIOR_BLOB="b377da61840171339bfa5b4020482eefba34620b"
SUPPORT="retained-scalar-root-cut-source-census-support.py"
SUPPORT_BLOB="3196b44acc9fc5eeb6ac3d6a8c339a74100a1ac8"
PARENT="9126a5da72a88e6bc9e7e133b122ca516d3d2f3d"
ROOT="go.func/v1:treedb.dev/internal/valuelog#recordSizeExceedsMax"
SCHEMA="rg-original-record-size-scalar-fragment/v1"
SUCCESS="original_record_size_scalar_fragment_private_root_fragment_rendered_no_execution"
MANIFEST="record-size-fragment.json"
RUNTIME_PINS={
    "go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
    "typed_ir_runtime.rs":(279,"0071dc0b22ce381a10a3cba36bc162c88f9ed3b4289132f225e32d5c5c8aa6a1"),
}
def digest(data):return hashlib.sha256(data).hexdigest()
def git_blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def pinned(name,blob):
    path=HERE/name
    if path.resolve(strict=True)!=path or not path.is_file() or git_blob(path.read_bytes())!=blob:
        raise RuntimeError("different exact prior scalar verifier definitions")
    return runpy.run_path(str(path),run_name="retained_scalar_definitions")
PRIOR=pinned(PRIOR_NAME,PRIOR_BLOB)
SOURCE=PRIOR["PRIOR"]

def verify_strong(ns,ir):
    need=ns["need"]
    rows=ir["instruction_rows"]
    terms=ir["terminators"]
    vals={r["id"]:r for r in ir["value_rows"]}
    need(all(r.get("index_operand")==0 for r in rows),"different exact scalar serialized index_operand")
    need(all(r["op"] in ("load","const","convert","binary","declare","store") and
             len(r["results"])==(0 if r["op"] in ("declare","store") else 1) for r in rows),
         "different exact scalar instruction result arity")
    early=next(t for t in terms if t["block"]==ir["read_only_scalar"]["return_blocks"][0])
    value=early["inputs"][0]
    op=next(r for r in rows if value in r["results"])
    need(op["op"]=="const" and op.get("scalar_constant")=="false" and op.get("constant_kind")==1 and
         op.get("type")==vals[value]["type"]=="bool","different exact scalar early bool false metadata")
    need(all(t.get("use_result_slots") is False for t in terms),"different exact scalar explicit CFG result-slot convention")
    need(all(r.get("symbol",0)==0 and r.get("type","")=="" for r in rows if r["op"]=="store"),
         "different exact scalar plain store metadata")

def independent_controls(ns,ir,declaration):
    need,ProbeError=ns["need"],ns["ProbeError"]
    def refuse(mutate,why):
        forged=copy.deepcopy(ir);mutate(forged)
        # These controls address the prior serialized verifier only;
        # they make no claimed ordinary compiler / IR validity.
        need(PRIOR["verify_physical"](ns,forged,declaration)["verified_cfg"],
             "different historical serialized acceptance control")
        try:verify_strong(ns,forged)
        except ProbeError as exc:
            need(str(exc)==why,"different strengthened scalar receipt refusal: "+str(exc));return True
        raise ProbeError("accepted copied scalar serialized metadata contradiction")
    def index(f):f["instruction_rows"][0]["index_operand"]=1
    def extra(f):
        row=next(r for r in f["instruction_rows"] if r["op"]=="load")
        old=next(v for v in f["value_rows"] if v["id"]==row["results"][0])
        new=copy.deepcopy(old);new["id"]=len(f["value_rows"])+1
        row["results"].append(new["id"]);f["value_rows"].append(new)
        f["values"]+=1;f["read_only_scalar"]["checked_expression_values"]+=1
    def wrong_bool(f):
        early=next(t for t in f["terminators"] if t["block"]==f["read_only_scalar"]["return_blocks"][0])
        v=early["inputs"][0]
        row=next(r for r in f["instruction_rows"] if v in r["results"])
        row["constant_kind"]=3;row["type"]="int64"
        next(x for x in f["value_rows"] if x["id"]==v)["type"]="int64"
    def slots(kind):
        def mutate(f):next(t for t in f["terminators"] if t["kind"]==kind)["use_result_slots"]=True
        return mutate
    def store_symbol(f):next(r for r in f["instruction_rows"] if r["op"]=="store")["symbol"]=f["read_only_scalar"]["local_symbols"][0]
    def store_type(f):next(r for r in f["instruction_rows"] if r["op"]=="store")["type"]="int64"
    return {
        "serialized_actual_index_operand":refuse(index,"different exact scalar serialized index_operand"),
        "serialized_exact_result_arity":refuse(extra,"different exact scalar instruction result arity"),
        "serialized_early_bool_kind_type":refuse(wrong_bool,"different exact scalar early bool false metadata"),
        "serialized_branch_and_jump_slots":all(refuse(slots(k),"different exact scalar explicit CFG result-slot convention") for k in (1,2)),
        "serialized_plain_store_metadata":all(refuse(m,"different exact scalar plain store metadata") for m in (store_symbol,store_type)),
    }

def scalar_code(raw):
    # Bounded ordinary scalar output has no chars, lifetimes, or raw
    # strings. Mask ordinary strings/comments without trusting marker text.
    s=[];i=0;deep=0
    while i<len(raw):
        if raw.startswith("/*",i):
            deep+=1;i+=2;s.append(" ");continue
        if deep:
            if raw.startswith("*/",i):deep-=1;i+=2
            else:
                s.append("\n" if raw[i]=="\n" else " ");i+=1
            continue
        if raw.startswith("//",i):
            end=raw.find("\n",i)
            if end<0:end=len(raw)
            s.append(" ");i=end;continue
        if raw[i]=="'" or raw.startswith('r"',i) or re.match(r'r#+["]',raw[i:i+260]):
            raise ValueError("unexpected nonprimitive scalar Rust lexical form")
        if raw[i]=='"':
            j=i+1
            while j<len(raw) and raw[j]!='"':
                j+=2 if raw[j]=="\\" else 1
            if j>=len(raw):raise ValueError("unterminated scalar Rust string")
            s.append(" ");i=j+1;continue
        s.append(raw[i]);i+=1
    if deep:raise ValueError("unterminated scalar Rust comment")
    return "".join(s)

def files_from_receipt(r):
    root=r["rust_fragment"].encode("utf-8");trait=r["cut_trait_rust"].encode("utf-8")
    if digest(root)!=r["rust_sha256"] or digest(trait)!=r["cut_trait_sha256"] or r["rust_types"]!="" or r["rust_types_sha256"]!=digest(b""):
        raise ValueError("different exact generated scalar source/type digest")
    code=scalar_code(r["rust_fragment"])
    modules=set(re.findall(r"crate::([A-Za-z_][A-Za-z_0-9]*)::",code))
    if "go_root_observation_abi" not in modules or modules-{"go_root_observation_abi","go_memory","typed_ir_runtime"}:
        raise ValueError("different exact ordinary scalar runtime module roster")
    files={"record-size.rs":root,"go_root_observation_abi.rs":trait}
    expected={m+".rs" for m in modules-{"go_root_observation_abi"}}
    for row in r["runtime_sources"]:
        name=row["path"];data=row["source"].encode("utf-8")
        if name in files or name not in expected or RUNTIME_PINS.get(name)!=(len(data),digest(data)) or row["sha256"]!=digest(data):
            raise ValueError("different exact pinned ordinary scalar runtime source asset")
        files[name]=data
    if set(files)!={"record-size.rs","go_root_observation_abi.rs",*expected}:
        raise ValueError("different complete generated scalar runtime asset roster")
    return files,code

def check_fragment(ns,ir,focus):
    need=ns["need"]
    fragment=ir.get("fragment")
    need(isinstance(fragment,dict),"missing actual explicit scalar fragment observation")
    if fragment.get("status")!="fragment_rendered":
        need(fragment.get("status")=="refused" and isinstance(fragment.get("failure"),str) and fragment["failure"] and not fragment.get("receipt") and
             not fragment.get("callback") and not fragment.get("broad_callback"),"different actual partial scalar fragment refusal")
        return {"status":"refused","reason":fragment["failure"]},None
    r=fragment.get("receipt");proof=ir["read_only_scalar"]
    need(isinstance(r,dict) and not fragment.get("failure") and not fragment.get("callback") and not fragment.get("broad_callback") and
         r.get("schema")=="go2rust-focused-root-observation-fragment/v1" and r.get("declaration")==focus["bodies"][0] and
         r.get("read_only_scalar")==proof and not r.get("read_only_tuple") and r.get("mutable_formal_index")==-1 and
         all(r.get(k) is False for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")),
         "different actual receiverless scalar fragment source/proof/authority")
    params=[{"go_type":"uint32","rust_type":"u32"}];results=[{"go_type":"bool","rust_type":"bool"}]
    need(r.get("params")==params and r.get("results")==results,"different exact generated scalar root ABI")
    need(r.get("caller_error_abi")=={"go_type":"","rust_type":""} and r.get("caller_error_parameter")==r.get("caller_error_source")=="" and
         r.get("caller_error_loads")==0 and not r.get("caller_error_sdk_source_sha256") and
         r.get("cuts")==r.get("endian_sites")==r.get("records")==r.get("metadata_only_types")==[] and
         r.get("stock_source_sha256")=={} and r.get("stock_selected_go_files")==r.get("stock_compiled_go_files")==[],
         "unexpected caller error/cut/record/stock provider demand")
    reads=proof["scalar_global_reads"];symbol=reads[0]["symbol"];name="read_scalar_"+str(symbol)
    methods=r.get("scalar_methods")
    need(methods==[{"declaration_and_first_read":reads[0],"symbol":symbol,"rust_name":name,
                    "result":{"go_type":"int64","rust_type":"i64"},"calls":2,"needs_independent_implementation":True}],
         "different exact one caller-owned scalar ABI and two physical reads")
    trait="pub trait RootCuts: 'static {\n    fn "+name+"() -> i64;\n}\n"
    need(r.get("cut_trait_rust")==trait,"different exact generated scalar caller trait")
    raw=r.get("rust_fragment");rust_symbol=r.get("rust_symbol")
    need(isinstance(raw,str) and 0<len(raw.encode())<=128<<10 and isinstance(rust_symbol,str) and
         re.fullmatch(r"s_[1-9][0-9]*_g_recordSizeExceedsMax",rust_symbol) is not None,
         "different exact original generated scalar root source")
    abi=r"pub fn "+re.escape(rust_symbol)+r"<Cut: crate::go_root_observation_abi::RootCuts>\(mut [A-Za-z_][A-Za-z_0-9]*: u32\) -> bool \{"
    need(re.fullmatch(abi,raw.splitlines()[0]) is not None,"different actual generated scalar function ABI")
    try:files,code=files_from_receipt(r)
    except ValueError as exc:raise ns["ProbeError"](str(exc)) from exc
    # Each reached physical load has its own distinct actual result SSA.
    statements=["t_"+str(q["value"])+" = Cut::"+name+"();" for q in reads]
    lines=[x.strip() for x in code.splitlines()]
    need(all(lines.count(line)==1 for line in statements) and lines.index(statements[0])<lines.index(statements[1]) and code.count("Cut::")==2,
         "different exact generated per-occurrence scalar read statements")
    need("_g_observed_caller_error" not in code,"unexpected emitted caller error")
    manifest=json.dumps(r,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode("utf-8")+b"\n"
    need(0<len(manifest)<=1024*1024 and all(0<len(x)<=512*1024 for x in files.values()),"different bounded public generated scalar source extent")
    files[MANIFEST]=manifest
    return {"status":"fragment_rendered","rust_symbol":rust_symbol,"rust_sha256":r["rust_sha256"],
            "cut_trait_sha256":r["cut_trait_sha256"],"manifest_sha256":digest(manifest),"scalar_methods":methods,
            "params":params,"results":results,"read_only_scalar":proof,
            "generated_files":{n:{"bytes":len(x),"sha256":digest(x)} for n,x in files.items()},
            "emission_authority":False,"application_authority":False,"provider_authority":False,
            "startup_authority":False,"cut_implementation_authority":False,"execution_authority":False},files

def matcher(ns,x,receipt,source,pins):
    need,ProbeError=ns["need"],ns["ProbeError"]
    focus=x.get("focused_source_calls")
    need(isinstance(focus,dict) and focus.get("root_observation_requested") is True and focus.get("root_observation_fragment_requested") is True and
         not focus.get("root_cut_local_ir_requested") and not focus.get("root_cut_fragment_requested") and not focus.get("root_cut_local_ir") and
         not focus.get("local_body") and not focus.get("root_fragment"),
         "different explicit scalar fragment report-only mode")
    projected=copy.deepcopy(focus)
    projected["root_observation_fragment_requested"]=False
    if isinstance(projected.get("root_observation"),dict):projected["root_observation"].pop("fragment",None)
    actual=PRIOR["matcher"](ns,dict(x,focused_source_calls=projected),receipt,source,pins)
    if not actual["complete"] or not actual.get("root_observation",{}).get("verified_cfg"):return actual
    old_ir=projected["root_observation"]
    verify_strong(ns,old_ir)
    controls=independent_controls(ns,old_ir,focus["bodies"][0])
    actual["strengthened_serialized_receipt_controls"]=controls
    raw=focus["root_observation"]
    summary,files=check_fragment(ns,raw,focus)
    actual["root_fragment"]=summary
    if files is None:return actual
    def refused(mutate,why):
        changed=copy.deepcopy(raw);mutate(changed["fragment"]["receipt"])
        try:check_fragment(ns,changed,focus)
        except ProbeError as exc:
            need(str(exc)==why,"different copied scalar fragment control boundary: "+str(exc));return True
        raise ProbeError("incorrect copied scalar emitted receipt accepted")
    def changed_count(r):r["scalar_methods"][0]["calls"]=1
    def wrong_first_site(r):r["scalar_methods"][0]["declaration_and_first_read"]=r["read_only_scalar"]["scalar_global_reads"][1]
    def swapped_read(r):
        reads=raw["read_only_scalar"]["scalar_global_reads"]
        target="t_"+str(reads[1]["value"])+" = Cut::"
        r["rust_fragment"]=r["rust_fragment"].replace(target,"t_"+str(reads[0]["value"])+" = Cut::",1)
        r["rust_sha256"]=digest(r["rust_fragment"].encode())
    summary["receipt_controls"]={**controls,
        "wrong_caller_read_count":refused(changed_count,"different exact one caller-owned scalar ABI and two physical reads"),
        "wrong_first_caller_read_site":refused(wrong_first_site,"different exact one caller-owned scalar ABI and two physical reads"),
        "rehashed_same_scalar_wrong_result":refused(swapped_read,"different exact generated per-occurrence scalar read statements"),
    }
    need(sys.argv.count("--out")==1,"different exact source output argument")
    out=Path(sys.argv[sys.argv.index("--out")+1])
    need(out.is_absolute() and out.resolve(strict=True)==out and out.is_dir(),"nonphysical source output")
    stage=out/"fragment-assets.staging";dest=out/"fragment-assets"
    need(not stage.exists() and not stage.is_symlink() and not dest.exists() and not dest.is_symlink(),"different fresh scalar source asset output")
    stage.mkdir(mode=0o700)
    try:
        for name,data in files.items():
            need(Path(name).name==name,"invalid generated scalar source filename")
            with (stage/name).open("xb") as f:f.write(data)
        need({x.name for x in stage.iterdir()}==set(files) and all((stage/name).read_bytes()==data for name,data in files.items()),
             "different complete staged scalar source bytes")
        os.rename(stage,dest)
    finally:
        if stage.exists():shutil.rmtree(stage)
    return actual

def export(out):
    def require(ok,msg):
        if not ok:raise ValueError(msg)
    require(out.is_absolute() and out.resolve(strict=True)==out and out.is_dir(),"different physical successful scalar source proof")
    result=json.loads((out/"RESULT.json").read_bytes())
    require(result.get("schema")==SCHEMA and result.get("outcome")==SUCCESS and result.get("native_original_executed") is False and
            result.get("rust_application_built_or_executed") is False,"only successful scalar source-only proof may be exported")
    summary=result["archive_admission"]["focused_source_calls"]["root_fragment"]
    require(summary.get("status")=="fragment_rendered" and all(summary.get(k) is False for k in
            ("emission_authority","application_authority","provider_authority","startup_authority","cut_implementation_authority","execution_authority")) and
            all(summary["receipt_controls"].values()),"different successful generated scalar source proof summary")
    directory=out/"fragment-assets"
    require(directory.resolve(strict=True)==directory and directory.is_dir(),"different physical generated scalar source directory")
    manifest=(directory/MANIFEST).read_bytes()
    require(0<len(manifest)<=1024*1024 and digest(manifest)==summary["manifest_sha256"],"different successful scalar source manifest")
    r=json.loads(manifest);files,_=files_from_receipt(r);files[MANIFEST]=manifest
    require({x.name for x in directory.iterdir()}==set(files) and set(summary["generated_files"])==set(files),"different complete public scalar source asset roster")
    for name,data in files.items():
        path=directory/name
        require(path.resolve(strict=True)==path and path.is_file() and path.read_bytes()==data and
                len(data)<=512*1024 and summary["generated_files"].get(name)=={"bytes":len(data),"sha256":digest(data)},
                "different exact retained public scalar asset")
    chunk_bytes=3072;chunks=[manifest[i:i+chunk_bytes] for i in range(0,len(manifest),chunk_bytes)]
    print(json.dumps({"retained_public_source_bundle":{"schema":"rg-retained-public-fragment-bundle/v1","encoding":"base64",
        "manifest_bytes":len(manifest),"manifest_sha256":digest(manifest),"chunk_bytes":chunk_bytes,"chunks":len(chunks),
        "files":summary["generated_files"]}},sort_keys=True))
    for index,chunk in enumerate(chunks):
        print(json.dumps({"retained_public_source_chunk":{"offset":index*chunk_bytes,"bytes":len(chunk),
            "sha256":digest(chunk),"base64":base64.b64encode(chunk).decode("ascii")}},sort_keys=True))

def main():
    if len(sys.argv)==4 and sys.argv[1:3]==["--export-retained-public-source-bundle","--out"]:
        export(Path(sys.argv[3]));return 0
    support=pinned(SUPPORT,SUPPORT_BLOB)
    return support["run_source_census"]({"root_id":ROOT,"root_role":"function","root_signature":SOURCE["SIG"],
        "root_file":SOURCE["ROOT_FILE"],"root_file_blob":SOURCE["ROOT_GO_BLOB"],"root_file_bytes":111030,
        "decl_start":3148,"decl_end":3340,"decl_sha256":SOURCE["DECL_SHA"],"body_sha256":"8726e53122ed1570ce9f172db7b3ef33cedb4c2b4b011832840d449cf32c29f6",
        "decl_blob":"ff94fa9e557a1c0e84f8dfeec4c77306fc89afda",
        "command":"cmd/rg-record-size-scalar-fragment/main.go","command_bytes":SOURCE["COMMAND_BYTES"],
        "wrapper":"internal/valuelog/rg_record_size_scalar_fragment.go","wrapper_bytes":SOURCE["WRAPPER_BYTES"],"sites":SOURCE["SITES"],"cuts":{},"stock_source_pins":{},
        "outcome_prefix":"original_record_size_scalar_fragment","compiler_parent":PARENT,"observe_root":True,"emit_root":True,
        "report_schema":SCHEMA,"observation_kind":"scalar"},matcher)
if __name__=="__main__":sys.exit(main())
