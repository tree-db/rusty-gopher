#!/usr/bin/env python3
"""Fresh actual original encoder broad checked root/closure IR observation.

Reuse the exact independently qualified source census definitions and physical
original source pins. The old compiler/runtime is not replayed; this is the
new explicit nonemitting ordinary private observation.
"""
import copy
import hashlib
from pathlib import Path
import runpy
import sys

PRIOR_PATH=Path(__file__).resolve(strict=True).parent/"qualify-treedb-valuelog-summary-encoder-root-cut-source.py"
PRIOR_BLOB="a58ad2915cb5208eea21a89c821d4f15671cc22a"
COMPILER_PARENT="7a2792dd2307cedc8aa00f13694ff855ee57196f"

def prior_definitions():
    raw=PRIOR_PATH.read_bytes()
    if hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()!=PRIOR_BLOB:
        raise RuntimeError("different exact prior checked encoder source census definitions")
    text=raw.decode("utf-8")
    old='not f.get("root_observation")'
    new='f.get("root_observation_requested") is True and not f.get("root_observation_fragment_requested")'
    if text.count(old)!=1:raise RuntimeError("different exact original source matcher observation seam")
    text=text.replace(old,new,1)
    ns={"__file__":str(PRIOR_PATH),"__name__":"authenticated_encoder_source_census_definitions"}
    exec(compile(text,str(PRIOR_PATH),"exec"),ns,ns)
    return ns

PRIOR=prior_definitions()

def verify_broad(ns,focus,source):
    need,under=ns["need"],ns["under"]
    ir=focus.get("root_observation")
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-observation/v1" and ir.get("root")==PRIOR["ROOT"] and
         ir.get("declaration")==focus["bodies"][0] and not ir.get("startup_expanded") and not ir.get("emission_authority") and
         not ir.get("provider_authority") and not ir.get("cut_implementation_authority") and not ir.get("execution_authority") and
         not ir.get("fragment") and not ir.get("root_callback") and not ir.get("read_only_tuple"),"different exact nonemitting broader encoder observation")
    if ir.get("status")!="local_callback_broad_ir_observed":
        need(ir.get("status")=="refused" and isinstance(ir.get("failure"),str) and ir["failure"] and not ir.get("root_callback_broad"),
             "different honest broader encoder source/IR refusal")
        return {"verified_cfg":False,"status":ir["status"],"reason":ir["failure"],"source_compiler_observation_only":True}
    need(not ir.get("failure") and isinstance(ir.get("root_callback_broad"),dict),"missing actual broader verified root/closure receipt")
    b=ir["root_callback_broad"];frames=b.get("frames");sites=b.get("sites");captures=b.get("captures")
    cut_id=PRIOR["DIRECT"]["n.ForEachLeafValuePtr"]
    cut=next(x for x in focus["cut_declarations"] if x.get("id")==cut_id)
    need(b.get("callback_cut")==cut and b.get("source_terminals")==2 and type(b.get("callback_instance")) is int and b["callback_instance"]>0 and
         type(b.get("callback_closure")) is int and b["callback_closure"]>0 and isinstance(frames,list) and len(frames)==2 and
         isinstance(sites,list) and len(sites)==43 and isinstance(captures,list) and len(captures)==2,"different exact broader callback frames/cut/source terminals")
    root,child=frames
    need(root["closure"]==0 and child["closure"]==b["callback_closure"] and root["symbol"]!=child["symbol"] and
         all(type(f["symbol"]) is int and f["symbol"]>0 and type(f["entry"]) is int and 0<f["entry"]<=f["blocks"]<=256 and
             0<f["instructions"]<=8192 and 0<f["values"]<=8192 and 0<f["places"]<=8192 and
             isinstance(f["operations"],dict) and sum(f["operations"].values())==f["instructions"] for f in frames),
         "different exact complete physical root and callback frame census")
    source_sites={(x["site"]["go_start"],x["site"]["go_end"]):x["site"] for x in focus["sites"]}
    actual=set();physical=set();calls=0
    for row in sites:
        site=row["source"];key=(site["go_start"],site["go_end"])
        need(key in source_sites and source_sites[key]==site and key not in actual,"different exact unique physical checked source occurrence")
        actual.add(key)
        frame=child if site.get("closure_depth",0)==1 else root
        at=(row["frame"],row["block"],row["instruction"])
        need(at not in physical and row["frame"]==frame["symbol"] and type(row["block"]) is int and 0<row["block"]<=frame["blocks"] and
             type(row["instruction"]) is int and 0<=row["instruction"]<frame["instructions"] and
             isinstance(row.get("inputs"),list) and isinstance(row.get("results"),list) and
             all(type(v) is int and 0<v<=frame["values"] for v in row["inputs"]+row["results"]),
             "different unique physical checked source frame/site extent")
        physical.add(at)
        if site["kind"] in ("direct_method","direct_function","opaque_callable"):
            calls+=1
            need(row["op"]=="call" and type(row.get("target_instance")) is int and row["target_instance"]>0 and
                 type(row.get("target_symbol")) is int and row["target_symbol"]>0,"different physical checked direct/stock callable target")
            if site.get("selection"):
                need(row.get("method_value",0)>0 and row.get("receiver_value",0)>0 and row.get("callee")==row["method_value"],
                     "different sampled physical bound method")
            if site.get("target")==cut_id:
                need(row["target_instance"]==b["callback_instance"] and row["frame"]==root["symbol"] and len(row["inputs"])==1,
                     "different actual callback-accepting cut site")
        else:need(not row.get("target_instance") and not row.get("target_symbol"),"unexpected callable authority on builtin/conversion")
    need(actual==set(source_sites) and calls==18,"different complete actual checked source/physical call roster")
    raw=under(source,PRIOR["ORIGINAL"]).read_bytes()
    leaf=raw.index(b"leafPtrs",raw.index(b"var leafPtrs",PRIOR["DECL_START"]))
    distinct=raw.index(b"distinctFiles",PRIOR["DECL_START"])
    expected=[(leaf,"leafPtrs","[]treedb.dev/engine/page.ValuePtr",True),(distinct,"distinctFiles","[]uint32",False)]
    slots=set();values=set()
    for c,(pos,name,ty,local) in zip(captures,expected):
        span=c["source_span"]
        need(span=={"known":True,"go_start":pos,"go_end":pos+len(name)} and raw[pos:pos+len(name)]==name.encode() and c["go_type"]==ty and
             c["loop_local"] is local,"different independently pinned loop-local and outer capture definitions")
        need(type(c["symbol"]) is int and c["symbol"]>0 and c["symbol"] not in slots and type(c["append_value"]) is int and
             0<c["append_value"]<=child["values"] and c["append_value"] not in values and
             0<c["declare_block"]<=root["blocks"] and 0<=c["declare_index"]<root["instructions"],"different physical captured header declaration and append value roster")
        slots.add(c["symbol"]);values.add(c["append_value"])
    return {"verified_cfg":True,"status":ir["status"],"root_frame":root,"closure_frame":child,"callback_cut":cut_id,
            "callback_instance":b["callback_instance"],"source_terminals":2,"physical_source_sites":len(sites),"physical_callable_sites":calls,
            "captures":captures,"source_compiler_observation_only":True}

def matcher(ns,checked,receipt,source,pins):
    need=ns["need"]
    out=PRIOR["matcher"](ns,checked,receipt,source,pins)
    if not out.get("complete"):return out
    f=checked["focused_source_calls"]
    observed=verify_broad(ns,f,source)
    if observed.get("verified_cfg"):
        def refuses(mutate,reason):
            changed=copy.deepcopy(f);mutate(changed["root_observation"]["root_callback_broad"])
            try:verify_broad(ns,changed,source)
            except ns["ProbeError"] as exc:
                need(str(exc)==reason,"different exact copied broad callback receipt refusal");return True
            raise ns["ProbeError"]("incorrect copied broader callback receipt accepted")
        observed["receipt_controls"]={
            "duplicate_physical_source":refuses(lambda b:b["sites"].__setitem__(1,copy.deepcopy(b["sites"][0])),"different exact unique physical checked source occurrence"),
            "wrong_capture_loop_ancestry":refuses(lambda b:b["captures"][0].__setitem__("loop_local",False),"different independently pinned loop-local and outer capture definitions"),
            "wrong_callback_frame":refuses(lambda b:next(x for x in b["sites"] if x["source"].get("closure_depth",0)==1).__setitem__("frame",b["frames"][0]["symbol"]),"different unique physical checked source frame/site extent"),
        }
    out["root_observation"]=observed
    return out

if __name__=="__main__":
    helper=runpy.run_path(str(Path(__file__).resolve(strict=True).parent/"retained-root-cut-source-census-support.py"))
    token="rg-valuelog-summary-encoder-callback-ir-probe"
    old_token="rg-valuelog-summary-encoder-root-cut-probe"
    command=PRIOR["COMMAND"].replace(old_token,token)
    wrapper="internal/valuelog/rg_value_ptr_summary_encoder_callback_ir_probe.go"
    old_name=b"RGValuePtrSummaryEncoderRootCutProbe"
    new_name=b"RGValuePtrSummaryEncoderCallbackIRProbe"
    sys.exit(helper["run_source_census"]({
        "root_id":PRIOR["ROOT"],"root_role":"function","root_signature":PRIOR["ROOT_SIGNATURE"],
        "decl_start":PRIOR["DECL_START"],"decl_end":PRIOR["DECL_END"],"decl_sha256":PRIOR["DECL_SHA"],"body_sha256":PRIOR["BODY_SHA"],"decl_blob":PRIOR["DECL_BLOB"],
        "command":command,"command_bytes":PRIOR["COMMAND_BYTES"].replace(old_name,new_name),
        "wrapper":wrapper,"wrapper_bytes":PRIOR["WRAPPER_BYTES"].replace(old_name,new_name),
        "sites":[row[:3] for row in PRIOR["EXPECTED"]],"cuts":PRIOR["CUTS"],"stock_source_pins":PRIOR["STOCK_SOURCE_PINS"],
        "outcome_prefix":"original_summary_encoder_callback","compiler_parent":COMPILER_PARENT,
        "observe_root":True,"emit_root":False,"report_schema":"rg-fresh-original-valuelog-summary-encoder-callback-ir/v1","observation_kind":"callback",
    },matcher))
