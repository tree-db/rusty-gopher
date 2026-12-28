#!/usr/bin/env python3
"""Actual unchanged original receiverless scalar source/IR observation.
No emitter, native or Rust process. Reuses exact previous source census
definitions only, with a distinct independent positive physical verifier.
"""
import copy
import hashlib
from collections import Counter
from pathlib import Path
import runpy
import sys

ROOT="go.func/v1:treedb.dev/internal/valuelog#recordSizeExceedsMax"
OLD="qualify-treedb-valuelog-record-size-scalar-root-observation.py"
OLD_BLOB="c59928226826d10f51ee59a224186e45e4aa2ca5"
SUPPORT="retained-scalar-root-cut-source-census-support.py"
SUPPORT_BLOB="3196b44acc9fc5eeb6ac3d6a8c339a74100a1ac8"
GATE="focused root observation source: exact bounded checked root and cut receipt"
INTERRUPTED="independent root observation typed IR diagnostic interrupted"
SPANS={"guard":(3199,3247),"first_compare":(3202,3227),"first_read":(3202,3222),"zero":(3226,3227),
       "early_return":(3232,3244),"false":(3239,3244),"define":(3249,3297),"local":(3249,3258),
       "add":(3262,3297),"folded_header":(3262,3279),"header":(3268,3278),"convert":(3282,3297),
       "formal_decl":(3174,3182),"formal_read":(3288,3296),"final_return":(3299,3338),"second_compare":(3306,3338),
       "local_read":(3306,3315),"second_read":(3318,3338)}
def git_blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def prior_source():
    old=Path(__file__).resolve(strict=True).with_name(OLD);raw=old.read_bytes()
    if git_blob(raw)!=OLD_BLOB:raise RuntimeError("different exact prior actual scalar source definitions")
    text=raw.decode()
    start="    # The existing mode is not a new scalar admission."
    end="\ndef verified_focus("
    if text.count(start)!=1 or text.count(end)!=1:raise RuntimeError("different exact prior scalar source-only seam")
    lo=text.index(start);hi=text.index(end,lo)
    text=text[:lo]+"    return result\n"+text[hi:]
    namespace={"__name__":"prior_actual_scalar_source_definitions","__file__":str(old)}
    exec(compile(text,str(old),"exec"),namespace,namespace)
    return namespace
PRIOR=prior_source()
def verify_physical(ns,ir,root):
    need=ns["need"]
    def span(row,key,field="span"):
        a,b=SPANS[key];return row.get(field)=={"known":True,"go_start":a,"go_end":b}
    def bounded(row):
        s=row.get("span")
        return s=={"known":False} or isinstance(s,dict) and s.get("known") is True and type(s.get("go_start")) is int and type(s.get("go_end")) is int and 3148<=s["go_start"]<=s["go_end"]<=3340
    need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-observation/v1" and ir.get("root")==ROOT and ir.get("declaration")==root and
         not any(ir.get(k) for k in ("startup_expanded","emission_authority","provider_authority","execution_authority","cut_implementation_authority","fragment","mutable_formal","read_only_tuple","root_callback","root_callback_broad")),
         "different explicit nonemitting receiverless scalar IR scope")
    if ir.get("status")=="refused":
        reason=ir.get("failure")
        need(isinstance(reason,str) and reason and reason!=INTERRUPTED and all(ir.get(k)==0 for k in ("entry","type_rows","blocks","instructions","values","places")) and
             not any(ir.get(k) for k in ("operations","calls","source_globals","formal_rows","value_rows","place_rows","instruction_rows","terminators","read_only_scalar")),
             "different actual noninterrupted complete zero-row scalar refusal")
        return {"status":"refused","failure":reason,"verified_cfg":False,"historical_zero_cut_gate":reason==GATE,"new_boundary":reason!=GATE}
    need(ir.get("status")=="local_ir_observed" and not ir.get("failure") and isinstance(ir.get("read_only_scalar"),dict) and
         not ir.get("calls"),"missing actual no-cut scalar local IR")
    gl=ir.get("source_globals",[])
    need(gl==[{"name":"HeaderSize","kind":"checked_constant","type":"untyped int","go_file":"internal/valuelog/valuelog.go","start":149,"end":183,"sha256":"4eef4acfeb53c0b43d8e61aa70510c559c416bb64c3861a1cf5ec4de4e82990f"}],"different actual checked HeaderSize source declaration")
    proof=ir["read_only_scalar"];rows=ir["instruction_rows"];vals=ir["value_rows"];places=ir["place_rows"];terms=ir["terminators"]
    need(len(rows)==ir["instructions"] and len(vals)==ir["values"] and len(places)==ir["places"] and len(terms)==ir["blocks"] and
         0<len(rows)<=64 and 0<len(vals)<=64 and 0<len(places)<=64 and len(terms)==4 and all(bounded(x) for x in rows+vals+places+terms),
         "different bounded actual scalar physical row census")
    need([x["id"] for x in vals]==list(range(1,len(vals)+1)) and [x["id"] for x in places]==list(range(1,len(places)+1)) and
         [x["block"] for x in terms]==list(range(1,len(terms)+1)),"different complete scalar row identities")
    V={x["id"]:x for x in vals};P={x["id"]:x for x in places};T={x["block"]:x for x in terms};B={};D={};O={}
    for row in rows:
        b,j=row["block"],row["index"];br=B.setdefault(b,[])
        need(b in T and j==len(br) and (b,j) not in O and all(v in V for v in row["inputs"]+row["results"]) and all(x in P for x in row["places"]),"different raw scalar physical instruction order")
        br.append(row);O[(b,j)]=row
        for v in row["results"]:
            need(v not in D and V[v]["span"]==row["span"] and V[v]["type"]==row.get("type"),"different unique typed scalar producer")
            D[v]=row
    need(set(D)==set(V) and proof.get("checked_expression_values")==len(V) and dict(Counter(x["op"] for x in rows))==ir["operations"] and
         all(x.get("kind")=="symbol" and x.get("symbol",0)>0 and not any(x.get(k) for k in ("parent","base","index","field_path")) for x in places),
         "different complete scalar SSA/place/opcode roster")
    formals=ir["formal_rows"]
    need(len(formals)==1 and formals[0].get("index")==0 and formals[0].get("name")=="valueLen" and formals[0].get("type")=="uint32" and
         formals[0].get("symbol",0)>0 and span(formals[0],"formal_decl") and len(proof.get("local_symbols",[]))==1,"different exact scalar formal/local ABI")
    formal=formals[0]["symbol"];local=proof["local_symbols"][0]
    reads=proof.get("scalar_global_reads",[])
    need(len(reads)==2 and reads[0]["symbol"]==reads[1]["symbol"] and len({formal,local,reads[0]["symbol"]})==3 and
         reads[0]["place"]!=reads[1]["place"] and reads[0]["value"]!=reads[1]["value"],"different distinct per-occurrence same imported scalar identity")
    used=set();used_places=set()
    def consume(row):
        key=(row["block"],row["index"]);need(key in O and key not in used and O[key]==row,"different unique scalar producer custody")
        used.add(key);used_places.update(row["places"]);return row
    def no_effect(row):
        if any(row.get(k) for k in ("callee","instance","receiver","declaring_receiver","spread","ellipsis","field_path","bound_mask","composite_keys","extract_index")):return False
        if row.get("op")=="const":return not row.get("token") and bool(row.get("constant_kind")) and isinstance(row.get("scalar_constant"),str)
        if row.get("op")=="binary":return isinstance(row.get("token"),str) and bool(row["token"]) and not row.get("scalar_constant") and not row.get("constant_kind")
        return not any(row.get(k) for k in ("token","scalar_constant","constant_kind"))
    def load(v,symbol,key,b,before,typ):
        row=D.get(v,{})
        need(row.get("op")=="load" and row.get("block")==b and row["index"]<before and span(row,key) and not row["inputs"] and
             len(row["places"])==1 and P[row["places"][0]]["symbol"]==symbol and span(P[row["places"][0]],key) and
             P[row["places"][0]]["type"]==V[v]["type"]==row["type"]==typ and not row.get("symbol") and no_effect(row),
             "different exact actual sampled scalar storage")
        return consume(row)
    def constant(v,key,b,before,value,typ=None):
        row=D.get(v,{})
        if row.get("op")=="convert":
            need(row.get("block")==b and row["index"]<before and len(row["inputs"])==1 and not row["places"] and span(row,key) and no_effect(row),"different actual checked scalar constant conversion")
            consume(row);before=row["index"];row=D[row["inputs"][0]]
        need(row.get("op")=="const" and row.get("block")==b and row["index"]<before and row.get("scalar_constant")==value and
             (span(row,key) or key=="folded_header" and span(row,"header")) and not row["inputs"] and not row["places"] and not row.get("symbol") and no_effect(row) and
             (typ is None or V[v]["type"]==typ),"different exact checked scalar constant")
        consume(row);return row
    comparisons=[]
    for i,(r,key,compare_key,tok,ordinal) in enumerate(zip(reads,("first_read","second_read"),("first_compare","second_compare"),("<=",">"),(0,1))):
        need(r.get("go_owner")=="treedb.dev/internal/limits" and r.get("variable")=="MaxRecordSize" and r.get("go_type")=="int64" and
             r.get("declaration_file")=="internal/limits/record.go" and r.get("declaration_file_sha256")=="6e6a3b0c1e4b2885a148ec532bd1337bfe635e5e95a325ec274b36fc65103dcd" and
             r.get("declaration_sha256")=="937d919d0ed3103494d20e728338664ca7d96dfdd4c1d6be615587bb43d2e520" and r.get("declaration_start")==116 and r.get("declaration_end")==154 and
             span(r,key,"source_span") and r.get("caller_owned_read") is True and r.get("compare_operand")==ordinal,
             "different exact selected mutable scalar per-site source identity")
        b=r["block"];cmp=O[(b,r["compare_instruction"])]
        ld=load(r["value"],r["symbol"],key,b,cmp["index"],"int64")
        need(ld["index"]==r["instruction"] and ld["places"]==[r["place"]] and cmp.get("op")=="binary" and cmp.get("token")==tok and span(cmp,compare_key) and
             len(cmp["inputs"])==2 and cmp["inputs"][ordinal]==r["value"] and len(cmp["results"])==1 and not cmp["places"] and not cmp.get("symbol") and no_effect(cmp) and
             V[cmp["results"][0]]["type"] in ("bool","untyped bool"),"different exact per-site scalar comparison argument/consumer")
        uses=sum(x["inputs"].count(r["value"])+int(x.get("callee")==r["value"]) for x in rows)+sum(x["inputs"].count(r["value"]) for x in terms)
        need(uses==1,"different sole actual mutable scalar SSA consumer")
        if i==0:
            z=constant(cmp["inputs"][1],"zero",b,cmp["index"],"0","int64")
            need(ld["index"]<z["index"],"different first scalar operand evaluation order")
        else:
            other=load(cmp["inputs"][0],local,"local_read",b,ld["index"],"int64")
            need(other["index"]<ld["index"],"different later scalar operand evaluation order")
        consume(cmp);comparisons.append(cmp)
    first,second=comparisons;guard=first["block"];final=second["block"]
    need(guard==ir["entry"] and guard!=final and T[guard]["kind"]==2 and len(T[guard]["targets"])==2 and span(T[guard],"guard") and T[guard]["inputs"]==first["results"] and
         proof.get("guard_blocks")==[guard] and proof.get("return_blocks")==[T[guard]["targets"][0],final],
         "different exact scalar source guard and result roles")
    yes,no=T[guard]["targets"]
    need(len({guard,yes,no,final})==4 and T[no]["kind"]==1 and not B.get(no) and T[no]["inputs"]==[] and T[no]["targets"]==[final] and span(T[no],"guard"),
         "different exact scalar false source continuation")
    for b,key in ((yes,"early_return"),(final,"final_return")):
        need(T[b]["kind"]==3 and not T[b].get("use_result_slots") and len(T[b]["inputs"])==1 and not T[b]["targets"] and span(T[b],key),
             "different exact scalar explicit bool return")
    constant(T[yes]["inputs"][0],"false",yes,len(B.get(yes,[])),"false")
    need(T[final]["inputs"]==second["results"],"different exact final returned scalar comparison")
    declarations=[x for x in rows if x["op"]=="declare"];stores=[x for x in rows if x["op"]=="store"]
    need(len(declarations)==len(stores)==1,"different exact immutable scalar definition/store roster")
    decl,store=declarations[0],stores[0]
    need(decl["block"]==store["block"]==final and decl["index"]+1==store["index"] and span(decl,"define") and span(store,"define") and
         decl["symbol"]==local and decl["type"]=="int64" and not decl["inputs"] and not decl["results"] and not decl["places"] and
         len(store["inputs"])==1 and len(store["places"])==1 and not store["results"] and P[store["places"][0]]["symbol"]==local and
         P[store["places"][0]]["type"]=="int64" and span(P[store["places"][0]],"local") and no_effect(decl) and no_effect(store),
         "different exact actual immutable local storage")
    add=D[store["inputs"][0]]
    need(add["op"]=="binary" and add.get("token")=="+" and add["block"]==final and add["index"]<decl["index"] and span(add,"add") and
         len(add["inputs"])==2 and add["type"]=="int64" and not add["places"] and not add.get("symbol") and no_effect(add),"different actual ordered checked scalar addition")
    folded=constant(add["inputs"][0],"folded_header",final,add["index"],"20","int64")
    convert=D[add["inputs"][1]]
    need(convert["op"]=="convert" and convert["block"]==final and folded["index"]<convert["index"]<add["index"] and span(convert,"convert") and
         len(convert["inputs"])==1 and convert["type"]=="int64" and not convert["places"] and not convert.get("symbol") and no_effect(convert),"different actual uint32 to int64 source conversion")
    formal_load=load(convert["inputs"][0],formal,"formal_read",final,convert["index"],"uint32")
    need(folded["index"]<=D[add["inputs"][0]]["index"]<formal_load["index"] and store["index"]<second["index"] and store["index"]<D[second["inputs"][0]]["index"],"different immutable scalar initialization/evaluation chronology")
    for op in (convert,add,decl,store):consume(op)
    need(used==set(O) and used_places==set(P),"different complete exact scalar physical operation/place custody")
    return {"status":"local_ir_observed","verified_cfg":True,"blocks":len(T),"instructions":len(rows),"values":len(V),"places":len(P),
            "formal_symbol":formal,"immutable_local_symbol":local,"guard_block":guard,"return_blocks":[yes,final],"scalar_reads":reads,
            "typed_constant_20":True,"uint32_to_int64":True,"actual_scalar_compare_return":second["results"][0]}
def checked(ns,x,receipt,source,pins):
    result=PRIOR["checked_focus"](ns,x,receipt,source,pins)
    if not result["complete"]:return result
    focus=x["focused_source_calls"]
    result["root_observation"]=verify_physical(ns,focus["root_observation"],focus["bodies"][0])
    return result
def matcher(ns,x,receipt,source,pins):
    result=checked(ns,x,receipt,source,pins)
    if not result["complete"]:return result
    need,ProbeError=ns["need"],ns["ProbeError"]
    def refuse(mutate,reason):
        forged=copy.deepcopy(x);mutate(forged["focused_source_calls"])
        try:checked(ns,forged,receipt,source,pins)
        except ProbeError as err:need(str(err)==reason,"different copied scalar proof refusal "+str(err));return True
        raise ProbeError("accepted copied scalar physical counterfeit")
    proof=result["root_observation"];controls={}
    def reorder(f):f["sites"][0],f["sites"][1]=f["sites"][1],f["sites"][0]
    controls["source_order"]=refuse(reorder,"different complete ordered scalar conversion sites")
    if not proof["verified_cfg"]:
        def interruption(f):f["root_observation"]["failure"]=INTERRUPTED
        controls["copied_interruption_is_not_source_gate"]=refuse(interruption,"different actual noninterrupted complete zero-row scalar refusal")
        result["receipt_controls"]=controls;return result
    def stale(f):r=f["root_observation"]["read_only_scalar"]["scalar_global_reads"];r[1]["value"]=r[0]["value"]
    def wrong_operand(f):
        ir=f["root_observation"];r=ir["read_only_scalar"]["scalar_global_reads"][0];row=next(x for x in ir["instruction_rows"] if x["block"]==r["block"] and x["index"]==r["compare_instruction"]);row["inputs"].reverse()
    def wrong_return(f):
        ir=f["root_observation"];term=next(x for x in ir["terminators"] if x["block"]==proof["return_blocks"][1]);early=next(x for x in ir["terminators"] if x["block"]==proof["return_blocks"][0]);term["inputs"]=list(early["inputs"])
    def wrong_order(f):
        ir=f["root_observation"];row=next(x for x in ir["instruction_rows"] if x["op"]=="binary" and x.get("token")=="+");row["inputs"].reverse()
    controls.update({"stale_scalar_value":refuse(stale,"different distinct per-occurrence same imported scalar identity"),
                     "wrong_comparison_operand":refuse(wrong_operand,"different exact per-site scalar comparison argument/consumer"),
                     "wrong_return_value":refuse(wrong_return,"different exact final returned scalar comparison"),
                     "wrong_addition_order":refuse(wrong_order,"different actual checked scalar constant conversion")})
    # Independent serialized refusal control only: no old compiler replay.
    # A zero-row report with the observed historical exact gate reason
    # is distinguishable from the known compiler interruption reason.
    root=x["focused_source_calls"]["bodies"][0]
    baseline={"schema":"go2rust-archive-diagnostic-root-observation/v1","root":ROOT,"status":"refused","declaration":root,
              "failure":GATE,"entry":0,"type_rows":0,"blocks":0,"instructions":0,"values":0,"places":0}
    v=verify_physical(ns,baseline,root);need(not v["verified_cfg"] and v["historical_zero_cut_gate"],"different copied historical zero-cut refusal")
    bad=copy.deepcopy(baseline);bad["failure"]=INTERRUPTED
    try:verify_physical(ns,bad,root)
    except ProbeError as err:need(str(err)=="different actual noninterrupted complete zero-row scalar refusal","different copied interruption boundary")
    else:raise ProbeError("copied compiler interruption treated as historical source gate")
    controls["copied_interruption_gate_discriminator"]=True
    result["receipt_controls"]=controls;return result
def main():
    helper=Path(__file__).resolve(strict=True).with_name(SUPPORT);raw=helper.read_bytes()
    if git_blob(raw)!=SUPPORT_BLOB:raise RuntimeError("different separately pinned scalar source support")
    support=runpy.run_path(str(helper),run_name="retained_scalar_root_cut_support")
    return support["run_source_census"]({"root_id":ROOT,"root_role":"function","root_signature":PRIOR["SIG"],
        "root_file":PRIOR["ROOT_FILE"],"root_file_blob":PRIOR["ROOT_GO_BLOB"],"root_file_bytes":111030,
        "decl_start":3148,"decl_end":3340,"decl_sha256":PRIOR["DECL_SHA"],"body_sha256":"8726e53122ed1570ce9f172db7b3ef33cedb4c2b4b011832840d449cf32c29f6",
        "decl_blob":"ff94fa9e557a1c0e84f8dfeec4c77306fc89afda",
        "command":"cmd/rg-record-size-scalar-local-ir/main.go","command_bytes":PRIOR["COMMAND_BYTES"],
        "wrapper":"internal/valuelog/rg_record_size_scalar_local_ir.go","wrapper_bytes":PRIOR["WRAPPER_BYTES"],"sites":PRIOR["SITES"],"cuts":{},"stock_source_pins":{},
        "outcome_prefix":"original_record_size_scalar_local_ir","compiler_parent":"77d4726dda529f3ff549b78671ac0c11615dca98","observe_root":True,"emit_root":False,
        "report_schema":"rg-original-record-size-scalar-local-ir/v1","observation_kind":"scalar"},matcher)
if __name__=="__main__":sys.exit(main())
