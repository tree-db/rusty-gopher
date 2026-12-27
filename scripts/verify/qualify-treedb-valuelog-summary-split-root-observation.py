#!/usr/bin/env python3
"""Fresh exact original split checked read-only ordinary tuple CFG, no emission."""
from collections import Counter
import copy
import runpy
import sys
from pathlib import Path

HERE=Path(__file__).resolve(strict=True).parent
PRIOR=runpy.run_path(str(HERE/"qualify-treedb-valuelog-summary-split-root-cut-source.py"))
SPLIT_ID=PRIOR["ORIGINAL_ID"]
STRIP_ID=PRIOR["STRIP_ID"]
SPANS={
    "lower":(4654,4667),"low_arg":(4654,4663),"zero":(4666,4667),
    "upper":(4671,4692),"up_arg":(4671,4680),"len":(4683,4692),"len_body":(4687,4691),
    "logical":(4654,4692),"guard":(4651,4727),"invalid":(4697,4724),
    "nil1":(4704,4707),"nil2":(4709,4712),"error":(4714,4724),
    "valid":(4729,4790),"call":(4736,4790),"view":(4766,4782),
    "view_body":(4766,4770),"view_low":(4771,4780),"flags":(4784,4789),
}
ERROR_SOURCE={"name":"ErrCorrupt","kind":"caller_owned_error_source_cut","type":"error",
              "go_file":"internal/valuelog/valuelog.go","start":639,"end":698,
              "sha256":"e07afae4b09db3749b093cdb1cf0fec78c9da7f8c8b5885b41e552a5b5d031ec"}
ERROR_FILE_SHA="0091f02f4c45db6577f93d2efe62a249450dabe919f48d3cfcb7d17ce8e44552"

def verify_ir(ns,ir,focus,receipt,source,pins):
    need,sha,under=ns["need"],ns["sha"],ns["under"]
    def span(row,key):
        return row.get("span")=={"known":True,"go_start":SPANS[key][0],"go_end":SPANS[key][1]}
    def bounded_span(row):
        q=row.get("span")
        return isinstance(q,dict) and ((q=={"known":False}) or
            (q.get("known") is True and type(q.get("go_start")) is int and type(q.get("go_end")) is int and
             PRIOR["DECL_START"]<=q["go_start"]<=q["go_end"]<=PRIOR["DECL_END"]))
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-observation/v1" and ir.get("root")==SPLIT_ID and
         ir.get("declaration")==focus["bodies"][0] and not ir.get("startup_expanded") and not ir.get("emission_authority") and
         not ir.get("provider_authority") and not ir.get("cut_implementation_authority") and not ir.get("execution_authority") and
         not ir.get("fragment") and ir.get("mutable_formal")==0,
         "different actual source-only tuple observation authority")
    if ir.get("status")!="local_ir_observed":
        need(ir.get("status")=="refused" and isinstance(ir.get("failure"),str) and ir["failure"] and
             not ir.get("read_only_tuple") and not ir.get("instruction_rows"),"partial refused tuple observation")
        return {"verified_cfg":False,"status":ir["status"],"reason":ir["failure"]}
    need(not ir.get("failure") and isinstance(ir.get("read_only_tuple"),dict),"missing actual read-only tuple receipt")
    proof=ir["read_only_tuple"]
    need(proof.get("named_results") is True,"different actual named tuple result profile")
    rows,values,places,terms=ir["instruction_rows"],ir["value_rows"],ir["place_rows"],ir["terminators"]
    need(len(rows)==ir["instructions"] and len(values)==ir["values"] and len(places)==ir["places"] and len(terms)==ir["blocks"] and
         0<len(rows)<=64 and 0<len(values)<=64 and 0<len(places)<=64 and 0<len(terms)<=16 and
         all(bounded_span(x) for x in rows+values+places+terms),"different bounded complete raw physical row census")
    need([x["id"] for x in values]==list(range(1,len(values)+1)) and [x["id"] for x in places]==list(range(1,len(places)+1)) and
         [x["block"] for x in terms]==list(range(1,len(terms)+1)),"different exact raw row identity order")
    vals={x["id"]:x for x in values};pl={x["id"]:x for x in places};cfg={x["block"]:x for x in terms};ops={};defs={};byblock={}
    for row in rows:
        block,index=row["block"],row["index"]
        blockrows=byblock.setdefault(block,[])
        need(block in cfg and index==len(blockrows) and (block,index) not in ops and
             all(v in vals for v in row["inputs"]+row["results"]) and all(v in pl for v in row["places"]),
             "different complete actual physical instruction ordering")
        blockrows.append(row);ops[(block,index)]=row
        for v in row["results"]:
            need(v not in defs and vals[v]["span"]==row["span"],"different unique actual physical SSA producer")
            defs[v]=row
    need(set(defs)==set(vals) and all(x.get("kind")=="symbol" and type(x.get("symbol")) is int and x["symbol"]>0 and
         not x.get("parent") and not x.get("base") and not x.get("index") and not x.get("field_path") for x in places),
         "different complete actual read-only place/value roster")
    counts=Counter(x["op"] for x in rows)
    want={"const":1,"declare":4,"zero":6,"load":8,"store":12,"binary":2,"call":1,"slice_view":1,"len":1}
    if counts.get("convert"):want["convert"]=1
    need(dict(counts)==want and dict(counts)==ir["operations"],"different complete actual tuple opcode census")
    formals=ir["formal_rows"]
    need(len(formals)==3 and [x["index"] for x in formals]==[0,1,2] and
         [x["name"] for x in formals]==["body","prefixLen","flags"] and [x["type"] for x in formals[:2]]==["[]byte","int"] and
         formals[2]["type"] in ("byte","uint8") and len({x["symbol"] for x in formals})==3,
         "different exact checked tuple formals")
    symbols=[x["symbol"] for x in formals]
    def load(v,formal,key,block,before):
        op=defs.get(v,{})
        need(op.get("op")=="load" and op.get("block")==block and op["index"]<before and op.get("inputs")==[] and
             len(op.get("places",[]))==1 and span(op,key) and pl[op["places"][0]]["symbol"]==symbols[formal] and
             pl[op["places"][0]]["type"]==formals[formal]["type"]==vals[v]["type"]==op.get("type") and span(pl[op["places"][0]],key),
             "different actual sampled checked formal")
        return op["index"]
    def stores(block,symbol):
        return [r for r in byblock.get(block,[]) if r["op"]=="store" and len(r["places"])==1 and pl[r["places"][0]]["symbol"]==symbol]
    lower,upper,skip,join,bad,good=[proof[k] for k in ("lower_branch","upper_block","short_circuit_block","join_branch","invalid_return","valid_return")]
    need(lower==ir["entry"] and all(x in cfg for x in (lower,upper,skip,join,bad,good)) and len({lower,upper,skip,join,bad,good})==6,
         "different actual tuple CFG role identities")
    need(Counter(x["kind"] for x in terms)[2]==2 and Counter(x["kind"] for x in terms)[3]==2 and
         all(x["kind"] in (1,2,3,4) for x in terms),"different complete actual branch/return census")
    lv,uv,ll=[proof[k] for k in ("lower_value","upper_value","length_value")]
    need(cfg[lower]["kind"]==2 and cfg[lower]["inputs"]==[lv] and cfg[lower]["targets"]==[skip,upper] and span(cfg[lower],"logical"),
         "different actual short-circuit true/false edge")
    for block in (skip,upper):
        need(cfg[block]["kind"]==1 and cfg[block]["inputs"]==[] and cfg[block]["targets"]==[join] and span(cfg[block],"logical"),
             "different actual short-circuit join edge")
    lo,hi=defs[lv],defs[uv]
    need(lo["op"]==hi["op"]=="binary" and lo.get("token")=="<" and hi.get("token")==">" and lo["block"]==lower and hi["block"]==upper and
         span(lo,"lower") and span(hi,"upper") and len(lo["inputs"])==len(hi["inputs"])==2 and hi["inputs"][1]==ll and
         vals[lv]["type"] in ("bool","untyped bool") and vals[uv]["type"] in ("bool","untyped bool") and vals[lo["inputs"][1]]["type"]=="int",
         "different actual checked ordered comparison operators/operands")
    low_at=load(lo["inputs"][0],1,"low_arg",lower,lo["index"]);zero=defs[lo["inputs"][1]]
    if zero["op"]=="convert":
        need(len(zero["inputs"])==1 and span(zero,"zero") and zero["block"]==lower and zero["index"]<lo["index"],
             "different actual zero context conversion")
        zero=defs[zero["inputs"][0]]
    need(zero["op"]=="const" and zero["block"]==lower and low_at<zero["index"]<lo["index"] and
         zero.get("scalar_constant")=="0" and not zero["inputs"] and not zero["places"] and span(zero,"zero"),
         "different actual exact zero lower bound")
    up_at=load(hi["inputs"][0],1,"up_arg",upper,hi["index"]);length=defs[ll]
    need(length["op"]=="len" and length["block"]==upper and up_at<length["index"]<hi["index"] and span(length,"len") and
         length.get("name")=="len" and length.get("symbol",0)>0 and length.get("type")=="int" and len(length["inputs"])==1 and not length["places"],
         "different actual canonical typed slice len")
    need(load(length["inputs"][0],0,"len_body",upper,length["index"])>up_at,"different sampled upper bound order")
    temp=proof["logical_slot"];tempstores=stores(lower,temp)+stores(skip,temp)+stores(upper,temp)
    need(len(tempstores)==3 and len(stores(lower,temp))==len(stores(skip,temp))==len(stores(upper,temp))==1 and
         stores(skip,temp)[0]["inputs"]==[lv] and stores(upper,temp)[0]["inputs"]==[uv] and
         defs[stores(lower,temp)[0]["inputs"][0]]["op"]=="zero",
         "different complete actual short-circuit logical store roster")
    term=cfg[join]
    need(term["kind"]==2 and len(term["inputs"])==1 and len(term["targets"])==2 and term["targets"][0]==bad and span(term,"guard"),
         "different actual joined conditional branch")
    merged=defs[term["inputs"][0]]
    need(merged["op"]=="load" and merged["block"]==join and span(merged,"logical") and
         len(merged["places"])==1 and pl[merged["places"][0]]["symbol"]==temp,"different actual merged logical value")
    false=term["targets"][1];seen=set()
    while false!=good:
        need(false in cfg and false not in seen and not byblock.get(false) and cfg[false]["kind"]==1 and
             cfg[false]["inputs"]==[] and len(cfg[false]["targets"])==1,"different actual false continuation")
        seen.add(false);false=cfg[false]["targets"][0]
    need(cfg[bad]["kind"]==cfg[good]["kind"]==3 and cfg[bad]["use_result_slots"] is True and cfg[good]["use_result_slots"] is True and
         cfg[bad]["inputs"]==[] and cfg[good]["inputs"]==[] and span(cfg[bad],"invalid") and span(cfg[good],"valid"),
         "different actual distinct named tuple returns")
    callrows=ir["calls"]
    need(len(callrows)==1 and callrows[0].get("cut")==focus["cut_declarations"][0] and callrows[0].get("source")==focus["sites"][1]["site"] and
         callrows[0].get("block")==good and not callrows[0].get("receiver_value") and not callrows[0].get("method_value"),
         "different actual direct checked tuple cut")
    cr=callrows[0];call=ops[(good,cr["instruction"])]
    need(call["op"]=="call" and span(call,"call") and call.get("symbol")==cr["symbol"] and call.get("instance")==cr["instance"] and
         call.get("name")=="stripFrameSummaryTrailerBytes" and call.get("type")==PRIOR["CUTS"][STRIP_ID]["go_signature"] and
         not call.get("callee") and call["inputs"]==cr["inputs"] and
         call["results"]==cr["results"]==proof["returned_values"] and len(call["results"])==3 and
         call["inputs"]==[proof["view_value"],proof["flag_value"]],"different actual ordered direct tuple call")
    view=defs[proof["view_value"]]
    need(view["op"]=="slice_view" and view["block"]==good and view["index"]<call["index"] and span(view,"view") and
         view["type"]=="[]byte" and view["bound_mask"]==1 and len(view["inputs"])==2 and not view["places"],
         "different actual low-bound-only descriptor")
    base_at=load(view["inputs"][0],0,"view_body",good,view["index"])
    need(load(view["inputs"][1],1,"view_low",good,view["index"])>base_at and
         load(proof["flag_value"],2,"flags",good,call["index"])>view["index"],"different exact descriptor/flag evaluation order")
    need(ir["source_globals"]==[ERROR_SOURCE] and pins.get(ERROR_SOURCE["go_file"])==ERROR_FILE_SHA,
         "different exact checked caller error source")
    errorraw=under(source,ERROR_SOURCE["go_file"]).read_bytes()
    need(sha(errorraw)==ERROR_FILE_SHA and sha(errorraw[ERROR_SOURCE["start"]:ERROR_SOURCE["end"]])==ERROR_SOURCE["sha256"],
         "different actual pinned caller error declaration bytes")
    invalid=proof["invalid_values"]
    need(len(invalid)==3 and [vals[v]["type"] for v in invalid]==["[]byte","[]byte","error"] and
         [defs[v]["op"] for v in invalid]==["zero","zero","load"] and all(defs[v]["block"]==bad for v in invalid) and
         span(defs[invalid[0]],"nil1") and span(defs[invalid[1]],"nil2") and span(defs[invalid[2]],"error"),
         "different actual invalid typed nil/error tuple")
    errload=defs[invalid[2]]
    need(len(errload["places"])==1 and pl[errload["places"][0]]["name"]=="ErrCorrupt" and pl[errload["places"][0]]["type"]=="error" and
         span(pl[errload["places"][0]],"error"),"different actual sampled caller error slot")
    slots=proof["result_slots"]
    need(len(slots)==3 and len(set(slots))==3 and not set(slots)&set(symbols+[temp]) and
         [vals[v]["type"] for v in call["results"]]==["[]byte","[]byte","error"],"different exact actual ordered result slot ABI")
    names=["framePayload","summaryEnvelope","err"]
    for block,expected,key in ((bad,invalid,"invalid"),(good,call["results"],"valid")):
        writes=[op for op in byblock[block] if op["op"]=="store"]
        need(len(writes)==3 and all(len(x["places"])==len(x["inputs"])==1 and span(x,key) for x in writes) and
             [pl[x["places"][0]]["symbol"] for x in writes]==slots and [pl[x["places"][0]]["name"] for x in writes]==names and
             [x["inputs"][0] for x in writes]==expected and [pl[x["places"][0]]["type"] for x in writes]==[vals[v]["type"] for v in expected] and
             all(defs[v]["index"]<writes[0]["index"] for v in expected),
             "different actual ordered returned tuple stores")
    declarations=[x for x in rows if x["op"]=="declare"]
    need(sorted(x["symbol"] for x in declarations)==sorted(slots+[temp]) and all(x["block"]==lower and not x["places"] and not x["inputs"] and not x["results"] for x in declarations) and
         all(not x.get("symbol") and not x["places"] and not x["inputs"] and len(x["results"])==1 and
             x.get("type")==vals[x["results"][0]]["type"] for x in rows if x["op"]=="zero") and
         all(span(x,"logical") if x["symbol"]==temp else x["span"]=={"known":True,"go_start":PRIOR["DECL_START"],"go_end":PRIOR["DECL_END"]} for x in declarations),
         "different actual declaration and SSA zero storage-only census")
    for slot in slots:
        need(sum(len(stores(block,slot)) for block in cfg)==3 and len(stores(lower,slot))==1 and defs[stores(lower,slot)[0]["inputs"][0]]["op"]=="zero",
             "different complete actual result slot store census")
    need(all(len(x["places"])==1 and pl[x["places"][0]]["symbol"] in slots+[temp] for x in rows if x["op"]=="store"),
         "different complete actual read-only store target census")
    return {"verified_cfg":True,"status":ir["status"],"blocks":ir["blocks"],"instructions":ir["instructions"],
            "values":ir["values"],"places":ir["places"],"operations":dict(counts),"read_only_tuple":proof,
            "calls":callrows,"source_globals":ir["source_globals"],"emission_authority":False}

def matcher(ns,checked,receipt,source,pins):
    need,ProbeError=ns["need"],ns["ProbeError"]
    actual=PRIOR["verified_focus"](ns,checked,receipt,source,pins)
    if not actual["complete"]:return actual
    focus=checked["focused_source_calls"]
    need(focus.get("root_observation_requested") is True and not focus.get("root_observation_fragment_requested") and
         not focus.get("root_cut_local_ir_requested") and not focus.get("root_cut_fragment_requested") and not focus.get("root_cut_local_ir"),
         "different explicit local IR source observation route")
    raw=focus.get("root_observation")
    observed=verify_ir(ns,raw,focus,receipt,source,pins)
    actual["root_observation"]=observed
    if not observed["verified_cfg"]:return actual
    def refused(mutate,why):
        changed=copy.deepcopy(raw);mutate(changed)
        try:verify_ir(ns,changed,focus,receipt,source,pins)
        except ProbeError as exc:
            need(str(exc)==why,"different actual tuple receipt negative boundary: "+str(exc))
            return True
        raise ProbeError("incorrect original tuple physical receipt accepted")
    def branch(r):
        term=next(x for x in r["terminators"] if x["block"]==r["read_only_tuple"]["lower_branch"])
        term["targets"].reverse()
    def view(r):
        row=next(x for x in r["instruction_rows"] if x["results"]==[r["read_only_tuple"]["view_value"]])
        row["bound_mask"]=2
    def returned(r):
        block=r["read_only_tuple"]["valid_return"]
        rows=[x for x in r["instruction_rows"] if x["block"]==block and x["op"]=="store"]
        rows[0]["inputs"],rows[1]["inputs"]=rows[1]["inputs"],rows[0]["inputs"]
    def zero(r):
        row=next(x for x in r["instruction_rows"] if x["op"]=="zero")
        row["symbol"]=r["read_only_tuple"]["logical_slot"]
    def error(r):r["source_globals"][0]["sha256"]="0"*64
    observed["receipt_controls"]={
        "short_circuit_edge":refused(branch,"different actual short-circuit true/false edge"),
        "wrong_slice_bound":refused(view,"different actual low-bound-only descriptor"),
        "swapped_same_type_return_stores":refused(returned,"different actual ordered returned tuple stores"),
        "zero_direct_storage":refused(zero,"different actual declaration and SSA zero storage-only census"),
        "different_caller_error_source":refused(error,"different exact checked caller error source"),
    }
    return actual

if __name__=="__main__":
    ns=runpy.run_path(str(HERE/"retained-root-cut-source-census-support.py"))
    command="cmd/rg-valuelog-summary-split-root-ir-probe/main.go"
    wrapper="internal/valuelog/rg_value_ptr_summary_split_root_ir_probe.go"
    sys.exit(ns["run_source_census"]({
        "root_id":SPLIT_ID,"root_role":"function","root_signature":PRIOR["ORIGINAL_SIGNATURE"],
        "decl_start":PRIOR["DECL_START"],"decl_end":PRIOR["DECL_END"],"decl_sha256":PRIOR["DECL_SHA"],
        "body_sha256":PRIOR["BODY_SHA"],"decl_blob":PRIOR["DECL_BLOB"],
        "command":command,"command_bytes":PRIOR["COMMAND_BYTES"],
        "wrapper":wrapper,"wrapper_bytes":PRIOR["WRAPPER_BYTES"],
        "sites":PRIOR["SITES"],"cuts":PRIOR["CUTS"],"stock_source_pins":{},
        "outcome_prefix":"original_summary_split_tuple","compiler_parent":"31d5d3aabc453c21a8e17a851ab120eaf522bd68",
        "observe_root":True,
    },matcher))
