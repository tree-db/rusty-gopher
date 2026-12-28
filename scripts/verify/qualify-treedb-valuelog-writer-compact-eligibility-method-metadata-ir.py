#!/usr/bin/env python3
"""Independently verify the actual checked original guarded metadata method IR."""
from collections import Counter
import copy
import hashlib
import json
from pathlib import Path
import sys

HERE=Path(__file__).resolve(strict=True).parent
PREVIOUS="qualify-treedb-valuelog-writer-compact-eligibility-method-local-ir.py"
PREVIOUS_BLOB="ac603e148648f29e86769897113b45091ac98c1b"
PARENT="f2ce52da53f358b2ab9fdf7e3762d11d693063cc"
OWNER="treedb.dev/internal/valuelog"
RECEIVER="*"+OWNER+".Writer"
STRUCT=OWNER+".Writer"
NIL_LEFT=(9828,9836)
NIL_RIGHT=(9840,9850)
LOGICAL=(9828,9850)
GUARD=(9825,9870)
FALSE_RETURN=(9855,9867)
FALSE=(9862,9867)
FINAL=(9872,9928)
OUTER=(9879,9928)
INNER=(9917,9927)
METHOD=(9917,9925)
FILE_GUARD=(9840,9843)
FILE_CALL=(9917,9920)
SCALAR=(9907,9915)
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def definitions():
    path=HERE/PREVIOUS
    if path.resolve(strict=True)!=path or not path.is_file():raise RuntimeError("different physical frozen method witness")
    data=path.read_bytes()
    if blob(data)!=PREVIOUS_BLOB:raise RuntimeError("different exact frozen method witness")
    scope={"__file__":str(path),"__name__":"retained_original_eligibility_method_definitions"}
    exec(compile(data,str(path),"exec"),scope,scope)
    return scope

def span(row):
    x=row.get("span",{})
    return (x.get("go_start"),x.get("go_end")) if x.get("known") is True else None
def source_span(row):
    x=row.get("source_span",{})
    return (x.get("go_start"),x.get("go_end")) if x.get("known") is True else None
def pos(it):return it["block"],it["index"]
def positive(ns,actual,ir):
    need=ns["need"]
    m=ir.get("readonly_metadata")
    need(ir.get("status")=="local_ir_checked" and not ir.get("failure") and ir.get("entry")==1 and
         type(ir.get("type_rows")) is int and ir["type_rows"]>0 and isinstance(m,dict) and
         not any(ir.get(k) for k in ("fragment","slice_element_alias","read_indexes","error_reads","receiver_descriptor","scalar_global_reads","slice_argument_views")),
         "different exact local readonly metadata admission")
    need(m.get("FileField")==13 and m.get("ScalarField")==33 and m.get("OuterMetadataOperand")==1 and
         type(m.get("LogicalSlot")) is int and m["LogicalSlot"]>0 and m.get("OuterBlock")==7,
         "different actual checked field/metadata receipt")
    for key,value in (("Guard",{"Block":4,"True":5,"False":6,"Join":7,"Source":{"known":True,"go_start":9825,"go_end":9870}}),
                      ("ShortCircuit",{"Block":1,"True":3,"False":2,"Join":4,"Source":{"known":True,"go_start":9828,"go_end":9850}})):
        need(m.get(key)==value,"different exact nil guard/short-circuit receipt")
    ops=ir.get("instruction_rows");vals=ir.get("value_rows");places=ir.get("place_rows");terms=ir.get("terminator_rows")
    need(all(isinstance(x,list) for x in (ops,vals,places,terms)) and all(type(ir.get(k)) is int for k in ("blocks","instructions","values","places")) and
         ir["blocks"]==len(terms)==7 and ir["instructions"]==len(ops)>0 and ir["values"]==len(vals)>0 and ir["places"]==len(places)>0,
         "different complete physical metadata IR roster")
    need([x.get("block") for x in terms]==list(range(1,8)) and [x.get("id") for x in vals]==list(range(1,len(vals)+1)) and
         [x.get("id") for x in places]==list(range(1,len(places)+1)) and
         [(x.get("block"),x.get("index")) for x in ops]==[(b,i) for b in range(1,8) for i in range(sum(x.get("block")==b for x in ops))],
         "different exact physical metadata row coordinates")
    need(Counter(x.get("op") for x in ops)==ir.get("operations"),"different actual physical metadata opcode counts")
    vv={x["id"]:x for x in vals};pp={x["id"]:x for x in places};tt={x["block"]:x for x in terms};by={pos(x):x for x in ops}
    prod={}
    for x in ops:
        need(isinstance(x.get("results"),list) and len(x["results"])<=1 and isinstance(x.get("inputs"),list) and isinstance(x.get("places"),list) and
             all(v in vv for v in x["inputs"]+x["results"]) and all(v in pp for v in x["places"]) and
             not x.get("bound_mask") and not x.get("spread") and not x.get("field_path"),
             "different bounded actual metadata physical operation")
        for v in x["results"]:
            need(v not in prod,"duplicate actual metadata SSA producer");prod[v]=x
    need(set(prod)==set(vv) and all((vv[v]["type"]==x.get("type") if x.get("op")!="call" else (span(x),vv[v]["type"]) in ((INNER,"string"),(OUTER,"bool"))) and span(vv[v])==span(x) for v,x in prod.items()),
         "different complete actual metadata value/producer inverse")
    used_ops=set();used_places=set();used_values=set()
    def use(op,kind,src=None):
        need(op.get("op")==kind and (src is None or span(op)==src) and pos(op) not in used_ops,
             "different exact metadata operation "+kind)
        used_ops.add(pos(op));used_values.update(op["results"]);return op
    def producer(v,kind,src=None):
        need(v in prod,"missing exact metadata producer")
        return use(prod[v],kind,src)
    def one(source,kind,block=None):
        candidates=[x for x in ops if x.get("op")==kind and span(x)==source and (block is None or x["block"]==block)]
        need(len(candidates)==1,"different exact metadata source-bearing "+kind)
        return candidates[0]
    def whole(pid,symbol,ty,src):
        need(pid in pp,"missing exact metadata whole place");p=pp[pid]
        need(p.get("kind")=="symbol" and p.get("symbol")==symbol and p.get("type")==ty and span(p)==src and
             not any(p.get(k) for k in ("parent","base","index","field_path")),"different canonical metadata receiver/temporary place")
        used_places.add(pid);return p
    def result_load(v,symbol,ty,source,block):
        x=producer(v,"load",source)
        need(x["block"]==block and x.get("type")==ty and not x["inputs"] and len(x["places"])==1 and
             not any(x.get(k) for k in ("symbol","callee","instance","token","scalar_constant")),"different exact metadata local load")
        whole(x["places"][0],symbol,ty,source);return x
    form=ir.get("formal_rows")
    need(isinstance(form,list) and len(form)==1 and form[0].get("index")==-1 and form[0].get("name")=="w" and form[0].get("type")==RECEIVER and
         type(form[0].get("symbol")) is int and form[0]["symbol"]>0 and span(form[0]) is not None and 9775<=span(form[0])[0]<span(form[0])[1]<=9786,
         "different original canonical Writer receiver")
    root=form[0]["symbol"];slot=m["LogicalSlot"];need(slot!=root,"different logical temp and original receiver")
    fields=ir.get("fields")
    need(isinstance(fields,list) and len(fields)==3 and
         {(source_span(x),x.get("ordinal"),x.get("name"),x.get("go_type"),x.get("direct_receiver")) for x in fields}==
         {(FILE_GUARD,13,"f","*os.File",True),(FILE_CALL,13,"f","*os.File",True),(SCALAR,33,"fileID","uint32",True)},
         "different exact three original projected field source rows")
    def field(v,src,sampled,ordinal,ty,block):
        x=producer(v,"load",sampled)
        need(x["block"]==block and x.get("type")==ty and not x["inputs"] and len(x["places"])==1 and
             not any(x.get(k) for k in ("symbol","callee","instance","token","scalar_constant")),"different exact projected metadata load")
        pid=x["places"][0];p=pp[pid]
        need(p.get("kind")=="field" and p.get("type")==ty and p.get("field_path")==[ordinal] and span(p)==src and
             not any(p.get(k) for k in ("symbol","base","index")) and p.get("parent") in pp,"different exact original metadata field place")
        par=pp[p["parent"]]
        need(par.get("kind")=="deref" and par.get("type")==STRUCT and span(par)==src and par.get("base") in vv and
             not any(par.get(k) for k in ("symbol","parent","index","field_path")),"different original metadata dereference")
        rows=[r for r in fields if source_span(r)==src]
        need(len(rows)==1 and rows[0].get("place")==pid and rows[0].get("parent")==p["parent"],"different original source/physical projected field inverse")
        base=result_load(par["base"],root,RECEIVER,(src[0],src[0]+1),block)
        need(base["index"]<x["index"],"different sampled root field chronology")
        used_places.update((pid,p["parent"]));return x,base,par["base"]
    def term(block,kind,src,inputs,targets):
        t=tt[block]
        need(t.get("kind")==kind and span(t)==src and t.get("inputs")==inputs and t.get("targets")==targets and t.get("use_result_slots") is False,
             "different exact original metadata CFG "+kind)
        return t
    # The synthetic local has actual checked bool/untyped bool type;
    # every write and joined load is independently tied to this same slot.
    d=use(one(LOGICAL,"declare",1),"declare",LOGICAL);temp=d.get("type")
    need(temp in ("bool","untyped bool") and d.get("symbol")==slot and not d["results"] and not d["places"] and not d["inputs"],
         "different exact synthetic guard declaration")
    def store_at(block):
        x=use(one(LOGICAL,"store",block),"store",LOGICAL)
        need(len(x["inputs"])==1 and len(x["places"])==1 and not x["results"] and not x.get("type") and not x.get("symbol") and
             vv[x["inputs"][0]]["type"]==temp,"different exact synthetic guard store")
        whole(x["places"][0],slot,temp,LOGICAL);return x
    initial=store_at(1);skip=store_at(3);right_store=store_at(2)
    z=producer(initial["inputs"][0],"zero",LOGICAL)
    need(z["block"]==1 and z["index"]==d["index"]+1 and initial["index"]==z["index"]+1 and z.get("type")==temp and
         not z["inputs"] and not z["places"],"different exact synthetic guard zero/initial store")
    left_id=tt[1]["inputs"][0]
    left=producer(left_id,"is_nil",NIL_LEFT)
    need(left["block"]==1 and left.get("type") in ("bool","untyped bool") and left.get("token")=="==" and
         len(left["inputs"])==1 and not left["places"] and not left.get("symbol"),"different exact original receiver nil predicate")
    left_base=result_load(left["inputs"][0],root,RECEIVER,(9828,9829),1)
    need(left_base["index"]<left["index"]<d["index"]<initial["index"]<len([x for x in ops if x["block"]==1]),"different exact source receiver nil order")
    term(1,"branch",LOGICAL,[left_id],[3,2])
    need(skip["inputs"]==[left_id],"different original skipped left nil value")
    right_id=right_store["inputs"][0]
    right=producer(right_id,"is_nil",NIL_RIGHT)
    need(right["block"]==2 and right.get("type")==temp and right.get("token")=="==" and len(right["inputs"])==1 and
         not right["places"] and not right.get("symbol"),"different exact guarded file nil predicate")
    sample,_,_=field(right["inputs"][0],FILE_GUARD,FILE_GUARD,13,"*os.File",2)
    need(sample["index"]<right["index"]<right_store["index"],"different exact guarded file nil chronology")
    term(2,"jump",LOGICAL,[],[4]);term(3,"jump",LOGICAL,[],[4])
    joined_id=tt[4]["inputs"][0]
    joined=result_load(joined_id,slot,temp,LOGICAL,4)
    term(4,"branch",GUARD,[joined_id],[5,6])
    fr=tt[5]["inputs"][0];false=producer(fr,"const",FALSE)
    need(false["block"]==5 and false.get("type")=="bool" and false.get("scalar_constant")=="false" and not false["inputs"] and not false["places"],
         "different exact original false return constant")
    term(5,"return",FALSE_RETURN,[fr],[]);term(6,"jump",GUARD,[],[7])
    call=m.get("call");directs=ir.get("calls")
    need(isinstance(call,dict) and isinstance(directs,list) and len(directs)==1 and call.get("site")==actual["source_calls"][1]["site"] and
         call.get("signature")=="func() string" and call.get("sdk_file")=="os/file.go" and call.get("sdk_file_sha256")==actual["canonical_Name_source"]["sha256"] and
         call.get("sdk_declaration_sha256")==actual["canonical_Name_source"]["declaration_sha256"] and call.get("caller_owned") is True and
         all(type(call.get(k)) is int and call[k]>0 for k in ("instance","symbol","MethodValue","ReceiverValue","ReceiverBase","Result")) and
         call.get("block")==7,"different exact canonical caller-owned Name receipt")
    direct=directs[0]
    need(direct.get("declaration")==actual["direct_cuts"][0] and direct.get("site")==actual["source_calls"][0]["site"] and
         direct.get("block")==7 and direct.get("instruction")==m.get("OuterInstruction") and len(direct.get("inputs",[]))==2 and len(direct.get("results",[]))==1 and
         direct["inputs"][1]==call["Result"] and not direct.get("method_value") and not direct.get("receiver_value") and
         all(type(direct.get(k)) is int and direct[k]>0 for k in ("instance","symbol")),"different exact direct nested metadata argument")
    scalar,scalar_base,_=field(direct["inputs"][0],SCALAR,SCALAR,33,"uint32",7)
    file_sample,file_base,base_id=field(call["ReceiverValue"],FILE_CALL,METHOD,13,"*os.File",7)
    need(base_id==call["ReceiverBase"],"different actual canonical metadata receiver base")
    ref=producer(call["MethodValue"],"method_ref",METHOD)
    need(ref["block"]==7 and ref.get("name")=="Name" and ref.get("type")=="func() string" and ref.get("symbol")==call["symbol"] and
         ref.get("instance")==call["instance"] and ref["inputs"]==[call["ReceiverValue"]] and not ref["places"] and not ref.get("callee"),
         "different exact sampled canonical Name method reference")
    inner=producer(call["Result"],"call",INNER)
    need(pos(inner)==(call["block"],call.get("instruction")) and inner.get("type")=="func() string" and
         inner.get("callee")==call["MethodValue"] and not inner["inputs"] and not inner["places"] and not inner.get("symbol") and not inner.get("instance"),
         "different actual guarded caller-owned metadata invocation")
    out=producer(direct["results"][0],"call",OUTER)
    need(pos(out)==(direct["block"],direct["instruction"]) and out.get("name")=="allowsCompactLeafLogPayload" and
         out.get("type")=="func(fileID uint32, path string) bool" and out.get("symbol")==direct["symbol"] and out.get("instance")==direct["instance"] and
         out["inputs"]==direct["inputs"] and not out["places"] and not out.get("callee"),
         "different exact checked terminal boolean cut operation")
    need(scalar_base["index"]<scalar["index"]<file_base["index"]<file_sample["index"]<ref["index"]<inner["index"]<out["index"],
         "different exact nested caller argument execution chronology")
    term(7,"return",FINAL,direct["results"],[])
    need(ir.get("returns")==[{"block":b,"inputs":tt[b]["inputs"],"use_result_slots":False,"span":tt[b]["span"]} for b in (5,7)] and
         used_ops==set(by) and used_values==set(vv) and used_places==set(pp),"different complete original metadata instruction/value/place/CFG inverse")
    return {"metadata":m,"blocks":len(terms),"instructions":len(ops),"values":len(vals),"places":len(places),
            "readonly_caller_metadata":True,"direct_cut_count":1,"root_receiver_symbol":root,"field_samples":fields,
            "actual_execution_authority":False,"provider_authority":False,"emission_authority":False}

def matcher(ns,checked,receipt,source,pins,old):
    need,ProbeError=ns["need"],ns["ProbeError"]
    observed=old["census"](ns,checked,receipt,source,pins)
    if not observed["complete"]:return {**observed,"method_local_ir_requested":True,"method_local_ir_status":"source_boundary"}
    focus=checked["focused_source_calls"];ir=focus.get("root_cut_local_ir")
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and ir.get("root")==old["ROOT"] and
         ir.get("declaration")==observed["source_root"] and ir.get("startup_expanded") is False and ir.get("emission_authority") is False and
         ir.get("provider_authority") is False and not ir.get("fragment"),"different exact explicit method-local readonly metadata source boundary")
    if ir.get("status")=="refused":
        need(isinstance(ir.get("failure"),str) and 0<len(ir["failure"])<=4096 and
             all(type(ir.get(k)) is int and ir[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
             not any(ir.get(k) for k in ("operations","calls","fields","readonly_metadata","scalar_global_reads","formal_rows","value_rows","place_rows","instruction_rows","terminator_rows","returns")),
             "different exact readonly metadata zero-row refusal")
        return {**observed,"method_local_ir_requested":True,"method_local_ir_status":"refused","exact_first_boundary":ir["failure"],
                "method_local_ir":ir,"local_ir_independently_verified":False}
    proof=positive(ns,observed,ir)
    def reject(mutate,reason):
        bad=copy.deepcopy(ir);mutate(bad)
        try:positive(ns,observed,bad)
        except ProbeError as exc:need(str(exc)==reason,"different copied original metadata refusal: "+str(exc));return True
        raise ProbeError("accepted copied original metadata physical contradiction")
    def wrong_guard(q):
        item=next(x for x in q["fields"] if source_span(x)==FILE_GUARD)
        q["place_rows"][item["place"]-1]["field_path"]=[16]
    def wrong_receiver(q):
        c=q["readonly_metadata"]["call"];c["ReceiverBase"]=next(x["base"] for x in q["place_rows"] if x["kind"]=="deref" and span(x)==SCALAR)
    def wrong_branch(q):q["terminator_rows"][0]["targets"].reverse()
    def wrong_callee(q):
        c=q["readonly_metadata"]["call"];next(x for x in q["instruction_rows"] if pos(x)==(c["block"],c["instruction"]))["callee"]=c["ReceiverValue"]
    controls={"same_type_guard_field":reject(wrong_guard,"different exact original metadata field place"),
              "same_type_receiver_base":reject(wrong_receiver,"different actual canonical metadata receiver base"),
              "short_circuit_branch":reject(wrong_branch,"different exact original metadata CFG branch"),
              "different_callee_sample":reject(wrong_callee,"different actual guarded caller-owned metadata invocation")}
    return {**observed,"method_local_ir_requested":True,"method_local_ir_status":"local_ir_checked","exact_first_boundary":None,
            "method_local_ir":ir,"local_ir_independently_verified":True,"readonly_metadata_proof":proof,"copied_physical_controls":controls}

def main():
    old=definitions();old["PARENT"]=PARENT
    old["matcher"]=lambda ns,checked,receipt,source,pins:matcher(ns,checked,receipt,source,pins,old)
    return old["main"]()
if __name__=="__main__":sys.exit(main())
