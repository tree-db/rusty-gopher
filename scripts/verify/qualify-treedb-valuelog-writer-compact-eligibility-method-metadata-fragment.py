#!/usr/bin/env python3
"""Actual original guarded metadata method emitted-source witness; no execution."""
import base64
import copy
import hashlib
import json
from pathlib import Path
import sys

HERE=Path(__file__).resolve(strict=True).parent
PREVIOUS="qualify-treedb-valuelog-writer-compact-eligibility-method-metadata-ir.py"
PREVIOUS_BLOB="3a255ae2f57abb8e6c3b126e35b8b5b8250d1d87"
SUPPORT="retained-root-cut-method-fragment-support.py"
SUPPORT_BLOB="fd08669e398fdc55186001f033d826b291dc7410"
PARENT="47629fd622eda323c4b84faf76f07e6b31f91952"
OWNER="treedb.dev/internal/valuelog"
ROOT="go.method/v1:"+OWNER+"#Writer.allowsCompactLeafLogPayload"
# Independently retained #2221 complete actual original local IR, not
# the old refusal or an application execution. Canonical JSON only.
IR_SIZE=11557
IR_SHA="896f7fbd9ce40d20325614399094e9bd9b905a0ec4f3310eaad7b6e32491e39d"
def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def canon(x):return json.dumps(x,sort_keys=True,separators=(",",":"),ensure_ascii=False).encode()
def definitions(name,pin):
    path=HERE/name
    if path.resolve(strict=True)!=path or not path.is_file():raise RuntimeError("different physical retained definition file")
    raw=path.read_bytes()
    if blob(raw)!=pin:raise RuntimeError("different exact retained definition bytes")
    d={"__file__":str(path),"__name__":"retained_guarded_metadata_emission_definitions"}
    exec(compile(raw,str(path),"exec"),d,d)
    return d

def source_controls(ns,old,projected,receipt,source,pins):
    need,ProbeError=ns["need"],ns["ProbeError"]
    def reject(mutate,reason):
        bad=copy.deepcopy(projected);mutate(bad)
        try:old["census"](ns,bad,receipt,source,pins)
        except ProbeError as exc:need(str(exc)==reason,"different copied source control: "+str(exc));return True
        raise ProbeError("accepted contradictory copied original metadata source receipt")
    def swap(c):c["focused_source_calls"]["sites"].reverse()
    def wrong_receiver(c):c["focused_source_calls"]["sites"][1]["site"]["receiver"]="*"+OWNER+".Writer"
    def wrong_cut(c):
        cut=c["focused_source_calls"]["cut_declarations"][0];cut["go_signature"]="func() bool"
        owner=next(r for r in c["packages"] if r.get("package")==OWNER)
        next(r for r in owner["declarations"] if r["id"]==old["CUT"])["go_signature"]="func() bool"
    return {"source_call_order":reject(swap,"different exact ordered Writer eligibility source calls"),
            "source_direct_cut_signature":reject(wrong_cut,"different exact checked lexical helper cut"),
            "source_opaque_receiver":reject(wrong_receiver,"different exact checked opaque file Name method")}

def expected_root(ns,ir,r,writer,meta,direct):
    """Reconstruct every executable ordinary line from the retained actual IR."""
    need=ns["need"]
    w="crate::go_memory_types::"+writer["rust_name"];opaque="crate::go_memory_types::"+meta["opaque_rust_name"]
    ptr=lambda x:"crate::go_memory::Ptr<"+x+">"
    gtypes={"*"+OWNER+".Writer":ptr(w),"*os.File":ptr(opaque),"bool":"bool","untyped bool":"bool","uint32":"u32",
            "string":"Vec<u8>","func() string":"crate::go_callable::Func<(), Vec<u8>>"}
    zero=lambda rt: "false" if rt=="bool" else "0" if rt=="u32" else "Vec::new()" if rt=="Vec<u8>" else "crate::go_callable::Func::default()" if rt.startswith("crate::go_callable::") else "<"+rt+">::default()"
    need(ir["formal_rows"]==[{"index":-1,"name":"w","span":{"known":True,"go_start":9776,"go_end":9777},"symbol":2,"type":"*"+OWNER+".Writer"}] and
         ir["readonly_metadata"]["LogicalSlot"]==4 and r["rust_symbol"]=="s_1_g_allowsCompactLeafLogPayload",
         "different exact original receiver/guard symbol ABI")
    # Root symbol1, formal receiver2, unnamed bool result3, actual
    # declared logical temporary4; only result3 is not source-read.
    names={2:"v_2_g_w",3:"v_3_g_",4:"v_4_g_tmp_4"}
    pre=["pub fn "+r["rust_symbol"]+"<Cut: crate::go_root_cut_abi::RootCuts>(mut "+names[2]+": "+ptr(w)+") -> bool {",
         "let mut "+names[2]+" = crate::go_memory::Place::new("+names[2]+");",
         "let mut "+names[3]+": crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);",
         "let mut "+names[4]+": crate::go_memory::Place<bool> = crate::go_memory::Place::new(false);"]
    for v in ir["value_rows"]:
        need(v["type"] in gtypes,"different bounded original metadata value type");rt=gtypes[v["type"]]
        pre.append("let mut t_"+str(v["id"])+": "+rt+" = "+zero(rt)+";")
    pre+=["let mut pc: u32 = 1;","loop {","match pc {"]
    places={x["id"]:x for x in ir["place_rows"]}
    active={f["ordinal"]:f for f in writer["fields"] if f["disposition"]=="root_projected"}
    def t(v):return "t_"+str(v)
    def place(pid):
        p=places[pid]
        if p["kind"]=="symbol":return names[p["symbol"]]
        if p["kind"]=="deref":return "("+t(p["base"])+").deref_place()"
        need(p["kind"]=="field" and len(p["field_path"])==1 and p["field_path"][0] in active,
             "different actual ordinary projected place rendering")
        n=p["field_path"][0];f=active[n]["rust_name"]
        return "("+place(p["parent"])+").field("+str(n)+", |v| &v."+f+", |v| &mut v."+f+")"
    receipt=ir["readonly_metadata"]["call"]
    def operation(op):
        k=op["op"];rs=op["results"];ins=op["inputs"]
        if k=="load":return t(rs[0])+" = ("+place(op["places"][0])+").load();"
        if k=="is_nil":return t(rs[0])+" = ("+t(ins[0])+").is_nil();"
        if k=="declare":return names[op["symbol"]]+" = crate::go_memory::Place::new(<bool>::default());"
        if k=="zero":return t(rs[0])+" = false;"
        if k=="const":return t(rs[0])+" = false;"
        if k=="store":return "("+place(op["places"][0])+").store(("+t(ins[0])+").clone());"
        if k=="method_ref":
            need(rs==[receipt["MethodValue"]] and ins==[receipt["ReceiverValue"]],"different actual metadata method-ref renderer input")
            return t(rs[0])+" = { let _g_receiver = "+t(ins[0])+".clone(); crate::go_callable::Func::new(move |(): ()| Cut::"+meta["rust_name"]+"(_g_receiver.clone())) };"
        if k=="call" and op.get("callee")==receipt["MethodValue"]:
            return t(rs[0])+" = "+t(op["callee"])+".call_or((), crate::go_callable::nil_call);"
        need(k=="call" and op.get("symbol")==direct["symbol"] and ins==ir["calls"][0]["inputs"],"different actual ordinary direct cut renderer input")
        return t(rs[0])+" = Cut::"+direct["rust_name"]+"("+", ".join(t(v)+".clone()" for v in ins)+");"
    for term in ir["terminator_rows"]:
        b=term["block"];pre.append(str(b)+" => {")
        pre += [operation(op) for op in ir["instruction_rows"] if op["block"]==b]
        targets=term["targets"];ins=term["inputs"]
        if term["kind"]=="branch":pre.append("pc = if "+t(ins[0])+" { "+str(targets[0])+" } else { "+str(targets[1])+" };")
        elif term["kind"]=="jump":pre.append("pc = "+str(targets[0])+";")
        else:
            need(term["kind"]=="return" and len(ins)==1 and not targets and not term["use_result_slots"],"different actual ordinary bool return")
            pre.append("return "+t(ins[0])+".clone();")
        pre.append("}")
    pre+=['_ => unreachable!("invalid Go IR program counter"),',"}","}","}"]
    return pre

def fragment_assets(ns,ir,frag,source):
    need=ns["need"]
    need(frag.get("schema")=="go2rust-focused-root-cut-rust-fragment/v1" and frag.get("status")=="fragment_rendered" and frag.get("root")==ROOT and
         frag.get("full_root_control") is True and frag.get("full_go_layout") is False and frag.get("cut_implementation_authority") is False and
         frag.get("application_authority") is False and frag.get("error_nilness_only") is False and
         not any(frag.get(k) for k in ("caller_state","named_error_result","error_read_cuts","writes","caller_runtime_sources","explicit_unsupported_panic_edges")),
         "different verified explicit readonly metadata fragment authority")
    assets={}
    for field,name,digest in (("rust_fragment","writer-eligibility.rs","rust_sha256"),("rust_types","go_memory_types.rs","rust_types_sha256"),("cut_trait_rust","go_root_cut_abi.rs","cut_trait_sha256")):
        raw=frag[field].encode();need(0<len(raw)<=128*1024 and sha(raw)==frag.get(digest),"different actual generated metadata source bytes");assets[name]=raw
    md=frag.get("readonly_metadata_abi");call=ir["readonly_metadata"]["call"]
    need(isinstance(md,dict) and md.get("source_call")==call and md.get("rust_name")=="metadata_name_"+str(call["symbol"]) and
         md.get("caller_owned") is True and md.get("needs_independent_implementation") is True and md.get("pointee_layout_authority") is False and md.get("calls")==1 and
         md.get("opaque_go_type")=="os.File" and type(md.get("opaque_pointee_type_id")) is int and 0<md["opaque_pointee_type_id"]<=ir["type_rows"] and
         md.get("opaque_rust_name")=="Record_"+str(md["opaque_pointee_type_id"]),"different exact selected caller-owned Name/token ABI")
    opaque="crate::go_memory_types::"+md["opaque_rust_name"];ptr=lambda x:"crate::go_memory::Ptr<"+x+">"
    need(md.get("receiver")=={"go_type":"*os.File","rust_type":ptr(opaque)} and md.get("result")=={"go_type":"string","rust_type":"Vec<u8>"},
         "different exact raw-byte opaque Name receiver/result ABI")
    token=("#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+md["opaque_rust_name"]+";\n").encode()
    need(sha(token)==md.get("opaque_rust_sha256"),"different exact opaque unit token bytes")
    records=frag.get("records")
    need(isinstance(records,list) and len(records)==1,"different exact projected Writer-only record roster")
    w=records[0];need(w.get("go_type")==OWNER+".Writer" and w.get("disposition")=="root_field_projection" and
         type(w.get("type_id")) is int and 0<w["type_id"]<=ir["type_rows"] and w["type_id"]!=md["opaque_pointee_type_id"] and
         w.get("rust_name")=="Record_"+str(w["type_id"]) and w.get("go_file")=="internal/valuelog/writer.go","different actual projected Writer record identity")
    raw=ns["under"](source,w["go_file"]).read_bytes()
    need(sha(raw)==w["go_sha256"] and 0<=w["go_start"]<w["go_end"]<=len(raw) and sha(raw[w["go_start"]:w["go_end"]])==w["declaration_sha256"] and
         raw[w["go_start"]:w["go_end"]].startswith(b"Writer struct {"),"different exact original projected record declaration")
    start=raw.index(b"type Writer struct {");end=raw.index(b"\n}",start)
    original=[line.strip().split(None,1) for line in raw[start:end].splitlines()[1:] if line.strip() and not line.strip().startswith(b"//")]
    fields=w.get("fields")
    need(isinstance(fields,list) and [x["ordinal"] for x in fields]==list(range(len(original))) and
         [x["go_name"] for x in fields]==[x[0].decode() for x in original],"different actual complete original Writer field names/order")
    active=[x for x in fields if x.get("disposition")=="root_projected"]
    need([(x["ordinal"],x["go_name"],x["go_type"],x.get("rust_type"),x.get("rust_name")) for x in active]==
         [(13,"f","*os.File",ptr(opaque),"f_13_g_f"),(33,"fileID","uint32","u32","f_33_g_fileID")] and
         all(x.get("disposition")=="omitted_nonobserved" and not x.get("rust_name") and not x.get("rust_type") for x in fields if x not in active),
         "different exact only observed Writer fields/no opaque SDK layout")
    writer_lines=["#[allow(non_camel_case_types)]","#[derive(Clone, Default)]","pub struct "+w["rust_name"]+" {"]
    writer_lines += ["    pub "+x["rust_name"]+": "+x["rust_type"]+"," for x in active];rendered=("\n".join(writer_lines+["}"])+"\n").encode()
    need(sha(rendered)==w["rust_sha256"] and rendered+b"\n"+token==assets["go_memory_types.rs"],"different exact entire projected record/opaque token source")
    writer="crate::go_memory_types::"+w["rust_name"]
    need(frag.get("receiver")=={"go_type":"*"+OWNER+".Writer","rust_type":ptr(writer)} and frag.get("params")==[] and
         frag.get("results")==[{"go_type":"bool","rust_type":"bool"}],"different exact original emitted bool ABI")
    cuts=frag.get("cuts");physical=ir["calls"][0]
    need(isinstance(cuts,list) and len(cuts)==1,"different separate checked lexical cut roster")
    direct=cuts[0]
    need(direct.get("declaration")==physical["declaration"] and direct.get("instance")==physical["instance"] and direct.get("symbol")==physical["symbol"] and
         direct.get("rust_name")=="cut_"+str(physical["symbol"]) and direct.get("calls")==1 and direct.get("needs_independent_implementation") is True and
         not direct.get("receiver") and direct.get("params")==[{"go_type":"uint32","rust_type":"u32"},{"go_type":"string","rust_type":"Vec<u8>"}] and
         direct.get("results")==[{"go_type":"bool","rust_type":"bool"}],"different exact original typed lexical cut ABI")
    trait=("pub trait RootCuts: 'static {\n    fn "+direct["rust_name"]+"(arg_0: u32, arg_1: Vec<u8>) -> bool;\n    fn "+md["rust_name"]+
           "(receiver: "+ptr(opaque)+") -> Vec<u8>;\n}\n").encode()
    need(trait==assets["go_root_cut_abi.rs"],"different exact full independent direct/metadata cut trait")
    # Complete code line inverse, including prelude and all seven actual
    # terminators. No additional branch/store/call/comment code accepted.
    need([x.strip() for x in assets["writer-eligibility.rs"].decode().splitlines() if x.strip()]==expected_root(ns,ir,frag,w,md,direct),
         "different exact full ordinary metadata root dispatch rendering")
    expected_runtime={
      "go_memory.rs":("docs/evidence/treedb-valuelog-leaf-compact-eligibility-2026-12-28/go_memory.rs","9a2453b43cde07f10468294e8a01f75e20b13665","5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"),
      "go_callable.rs":("docs/evidence/treedb-valuelog-writer-summary-trailer-2026-12-28/go_callable.rs","eb70fa53d8757686ca6398009ed34cc52bdaedf8","c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90")}
    repo=HERE.parents[1];runtime=frag.get("metadata_runtime_sources");roster=frag.get("runtime_assets")
    need(isinstance(runtime,list) and len(runtime)==2 and isinstance(roster,list) and
         roster==[{"path":k,"sha256":v[2]} for k,v in expected_runtime.items()],"different exact metadata runtime reference roster")
    for item in runtime:
        k=item["path"];need(k in expected_runtime and k not in assets,"different exact unique metadata runtime source")
        rel,g,digest=expected_runtime[k];p=repo/rel
        need(p.resolve(strict=True)==p and p.is_file(),"different prior durable exact runtime source path")
        prior=p.read_bytes();actual=item["source"].encode()
        need(blob(prior)==g and sha(prior)==digest and actual==prior and item["sha256"]==digest,"different actual durable common runtime source bytes")
        assets[k]=actual
    need(set(expected_runtime)<=set(assets),"incomplete exact metadata runtime source roster")
    reduced={k:v for k,v in frag.items() if k not in ("rust_fragment","rust_types","cut_trait_rust","metadata_runtime_sources")}
    assets["writer-eligibility-fragment.json"]=(json.dumps(reduced,sort_keys=True,indent=2)+"\n").encode()
    return assets,{"status":"fragment_rendered","root":ROOT,"rust_symbol":frag["rust_symbol"],"scope":"source_only","metadata_abi":md,
                   "independent_complete_dispatch":True,"assets":{k:{"size":len(v),"sha256":sha(v)} for k,v in assets.items()}}

def emitted_controls(ns,ir,frag,source):
    need,ProbeError=ns["need"],ns["ProbeError"]
    def reject(field,hashfield,old,new,reason):
        bad=copy.deepcopy(frag);need(bad[field].count(old)==1,"different actual copied emitted control anchor")
        bad[field]=bad[field].replace(old,new,1);bad[hashfield]=sha(bad[field].encode())
        try:fragment_assets(ns,ir,bad,source)
        except ProbeError as exc:need(str(exc)==reason,"different copied emitted control: "+str(exc));return True
        raise ProbeError("accepted copied emitted metadata contradiction")
    md=frag["readonly_metadata_abi"];name=md["opaque_rust_name"]
    return {"branch_target":reject("rust_fragment","rust_sha256","pc = if t_2 { 3 } else { 2 };","pc = if t_2 { 2 } else { 3 };","different exact full ordinary metadata root dispatch rendering"),
            "same_type_receiver":reject("rust_fragment","rust_sha256","let _g_receiver = t_12.clone();","let _g_receiver = t_5.clone();","different exact full ordinary metadata root dispatch rendering"),
            "opaque_layout":reject("rust_types","rust_types_sha256","pub struct "+name+";","pub struct "+name+" { leaked: u8 }","different exact entire projected record/opaque token source"),
            "wrong_metadata_trait":reject("cut_trait_rust","cut_trait_sha256","fn "+md["rust_name"]+"(","fn metadata_wrong(","different exact full independent direct/metadata cut trait")}

def main():
    previous=definitions(PREVIOUS,PREVIOUS_BLOB);old=previous["definitions"]()
    support=definitions(SUPPORT,SUPPORT_BLOB);public={}
    def observe(ns,checked,receipt,source,pins):
        need=ns["need"];focus=checked.get("focused_source_calls")
        need(isinstance(focus,dict) and focus.get("root_cut_local_ir_requested") is True and focus.get("root_cut_fragment_requested") is True and
             not focus.get("root_observation") and not focus.get("root_fragment"),"different actual explicit metadata method source/fragment request")
        ir=focus.get("root_cut_local_ir");frag=ir.get("fragment") if isinstance(ir,dict) else None
        projected=copy.deepcopy(checked);pf=projected["focused_source_calls"];pf["root_cut_fragment_requested"]=False
        if isinstance(pf.get("root_cut_local_ir"),dict):pf["root_cut_local_ir"].pop("fragment",None)
        observed=old["census"](ns,projected,receipt,source,pins)
        if not observed["complete"]:return {**observed,"method_local_ir_requested":True,"method_local_ir_status":"source_boundary","checked_method_fragment":None}
        # All three exact source mutations run before any positive or
        # refused physical branch. No historical compiler/source run.
        controls=source_controls(ns,old,projected,receipt,source,pins)
        actual=previous["matcher"](ns,projected,receipt,source,pins,old)
        actual["copied_source_controls"]=controls
        if actual.get("method_local_ir_status")!="local_ir_checked":
            need(frag is None,"unproved metadata source acquired private fragment")
            return {**actual,"checked_method_fragment":None}
        physical=actual["method_local_ir"];data=canon(physical)
        need(actual.get("local_ir_independently_verified") is True and len(data)==IR_SIZE and sha(data)==IR_SHA,
             "different exact independently retained actual original local IR")
        need(isinstance(frag,dict),"requested original metadata fragment missing")
        if frag.get("status")!="fragment_rendered":
            need(frag.get("status")=="refused" and isinstance(frag.get("failure"),str) and frag["failure"] and
                 not any(frag.get(k) for k in ("rust_fragment","rust_types","cut_trait_rust","metadata_runtime_sources","readonly_metadata_abi")),
                 "refused original metadata method exposed unproved generated source")
            return {**actual,"checked_method_fragment":{"status":"refused","failure":frag["failure"]}}
        assets,scope=fragment_assets(ns,physical,frag,source)
        scope["copied_emitted_controls"]=emitted_controls(ns,physical,frag,source)
        public.update(assets)
        return {**actual,"checked_method_fragment":scope}
    status=support["run_source_census"]({"root_id":old["ROOT"],"root_role":"method","root_signature":old["SIG"],"root_file":old["ROOT_FILE"],"root_file_blob":old["ROOT_BLOB"],
        "root_file_bytes":111030,"decl_start":9770,"decl_end":9930,"decl_sha256":old["DECL_SHA"],"body_sha256":old["BODY_SHA"],
        "decl_blob":"441943ef18caf6067ef963c8f221728a2e582e8f","command":old["COMMAND"],"command_bytes":old["COMMAND_BYTES"],
        "wrapper":old["WRAPPER"],"wrapper_bytes":old["WRAPPER_BYTES"],"sites":old["SITES"],"cuts":old["CUTS"],"stock_source_pins":old["STOCK"],
        "outcome_prefix":"original_writer_guarded_metadata_method_fragment","compiler_parent":PARENT,"observe_root":False,"emit_root":False,
        "report_schema":"rg-original-writer-guarded-metadata-method-fragment/v1","method_local_ir":True,"method_fragment":True},observe)
    if status:return status
    if len(public)!=6:raise RuntimeError("successful verified original metadata fragment missing exact source assets")
    out=Path(sys.argv[sys.argv.index("--out")+1]);dest=out/"fragment-assets";dest.mkdir(mode=0o700)
    for name,raw in public.items():(dest/name).write_bytes(raw)
    bundle=(json.dumps({"files":{k:base64.b64encode(v).decode("ascii") for k,v in sorted(public.items())}},sort_keys=True,separators=(",",":"))+"\n").encode()
    if len(bundle)>1024*1024:raise RuntimeError("actual metadata source bundle extent exceeded")
    print(json.dumps({"writer_metadata_public_source_bundle":{"size":len(bundle),"sha256":sha(bundle),"files":{k:{"size":len(v),"sha256":sha(v)} for k,v in sorted(public.items())},"chunks":(len(bundle)+3071)//3072}},sort_keys=True))
    for off in range(0,len(bundle),3072):
        raw=bundle[off:off+3072]
        print(json.dumps({"writer_metadata_public_source_chunk":{"offset":off,"size":len(raw),"sha256":sha(raw),"base64":base64.b64encode(raw).decode("ascii")}},sort_keys=True))
    return 0
if __name__=="__main__":raise SystemExit(main())
