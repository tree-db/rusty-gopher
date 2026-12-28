#!/usr/bin/env python3
"""Fresh explicit original lexical local IR; never emit or execute."""
from collections import Counter, defaultdict
import copy
import json
from pathlib import Path
import sys

HERE=Path(__file__).resolve(strict=True).parent
PRIOR="qualify-treedb-valuelog-leaf-compact-eligibility-local-ir.py"
PRIOR_BLOB="d5286afea4640e8a3fb452b5180aa97e680d4236"
import hashlib
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
prior=HERE/PRIOR
if prior.resolve(strict=True)!=prior or not prior.is_file():
    raise RuntimeError("different physical historical lexical source verifier")
prior_raw=prior.read_bytes()
if blob(prior_raw)!=PRIOR_BLOB:raise RuntimeError("different exact historical lexical source verifier")
old={"__file__":str(prior),"__name__":"retained_original_lexical_source_definitions"}
exec(compile(prior_raw,str(prior),"exec"),old,old)
ROOT=old["ROOT"]
PARENT="92e65c31796a263fb33ea949b46117a734740f2a"
GUARDS={(6322,6383),(6751,7039),(6800,7036),(7340,7484),(7426,7481)}
SHORT={(6325,6363),(6754,6795),(6842,6903),(6842,6924),(6842,6946),(6842,7015)}
INDEX={(6781,6788)}
VIEWS={(6887,6897):1,(6907,6917):1,(6928,6938):1,(6971,6979):2,(7405,7423):1}
RETURNS={(6368,6380),(7021,7032),(7486,7559)}
WRITES={(6803,6840),(7343,7378),(7397,7423),(7466,7477)}
REFUSAL_KEYS=("operations","calls","source_globals","formal_rows","value_rows","place_rows","instruction_rows","terminators",
              "read_only_lexical","read_only_scalar","read_only_tuple","root_callback","root_callback_broad")

def actual_span(row,key="span"):
    span=row.get(key) or {}
    if span.get("known") is not True:return None
    return (span.get("go_start"),span.get("go_end"))

def validate(ns,focus,root):
    need=ns["need"];q=focus.get("root_observation")
    need(isinstance(q,dict) and q.get("schema")=="go2rust-archive-diagnostic-root-observation/v1" and q.get("root")==ROOT and q.get("declaration")==root and
         all(q.get(k) is False for k in ("startup_expanded","emission_authority","provider_authority","cut_implementation_authority","execution_authority")) and q.get("fragment") is None,
         "different actual lexical root IR observation scope")
    if q.get("status")=="refused":
        reason=q.get("failure")
        need(isinstance(reason,str) and 0<len(reason)<=4096 and reason.startswith(("focused root observation source: ","focused root observation physical IR: ","focused root observation checked instance graph: ","lower: ","extent: ")) and
             all(q.get(k)==0 for k in ("entry","mutable_formal","type_rows","blocks","instructions","values","places")) and not any(q.get(k) for k in REFUSAL_KEYS),
             "different exact complete zero-row lexical local-IR refusal")
        return {"profile":"receiverless_lexical","status":"refused","failure":reason,"verified_cfg":False,"actual_local_ir_rows":0}
    need(q.get("status")=="local_ir_observed" and not q.get("failure") and q.get("entry")==1 and q.get("mutable_formal")==0 and
         not any(q.get(k) for k in ("read_only_scalar","read_only_tuple","root_callback","root_callback_broad")),
         "different actual accepted receiverless lexical local IR")
    rc=q.get("read_only_lexical")
    need(isinstance(rc,dict) and rc.get("stock_source_sha256")==old["STOCK"] and len(rc.get("local_symbols",[]))==3 and
         len(set(rc["local_symbols"]))==3 and len(rc.get("logical_temps",[]))==6 and len(set(rc["logical_temps"]))==6 and
         not set(rc["local_symbols"])&set(rc["logical_temps"]) and rc.get("local_writes")==4 and rc.get("checked_expression_values")==q["values"],
         "different actual exact lexical source/physical profile")
    formals=q["formal_rows"]
    need([(x["index"],x["name"],x["type"]) for x in formals]==[(0,"fileID","uint32"),(1,"path","string")] and
         len({x["symbol"] for x in formals})==2 and not ({x["symbol"] for x in formals}&set(rc["local_symbols"]+rc["logical_temps"])),
         "different exact immutable signature and canonical lexical slots")
    path_slot=formals[1]["symbol"]
    constants={x["name"]:x for x in q["source_globals"]}
    need(set(constants)=={"PathSeparator","compactLeafPagePayloadDirName"} and all(x["kind"]=="checked_constant" for x in constants.values()) and
         constants["PathSeparator"]["go_file"]=="os/path_unix.go" and (constants["PathSeparator"]["start"],constants["PathSeparator"]["end"])==(224,247) and
         constants["PathSeparator"]["sha256"]==hashlib.sha256(b"PathSeparator     = '/'").hexdigest() and
         constants["compactLeafPagePayloadDirName"]["go_file"]==old["ROOT_FILE"] and
         (constants["compactLeafPagePayloadDirName"]["start"],constants["compactLeafPagePayloadDirName"]["end"])==(328,371) and
         constants["compactLeafPagePayloadDirName"]["sha256"]==hashlib.sha256(b'compactLeafPagePayloadDirName = "leaf_vlog"').hexdigest(),
         "different exact imported/local checked lexical constants")
    values=q["value_rows"];places=q["place_rows"];ops=q["instruction_rows"];terms=q["terminators"]
    need(all(type(q[k]) is int and 0<q[k]<=m for k,m in (("type_rows",4096),("blocks",128),("values",1024),("places",1024),("instructions",2048))) and
         len(values)==q["values"] and [x["id"] for x in values]==list(range(1,1+q["values"])) and
         len(places)==q["places"] and [x["id"] for x in places]==list(range(1,1+q["places"])) and
         len(terms)==q["blocks"] and [x["block"] for x in terms]==list(range(1,1+q["blocks"])) and len(ops)==q["instructions"],
         "different complete physical lexical IR row census")
    byv={x["id"]:x for x in values};byp={x["id"]:x for x in places};byt={x["block"]:x for x in terms}
    coord={};prod={};groups=defaultdict(list)
    for op in ops:
        k=(op["block"],op["index"]);need(k not in coord and k[0] in byt and type(k[1]) is int and k[1]>=0,
             "different exact physical lexical instruction coordinates")
        coord[k]=op;groups[k[0]].append(k[1])
        need(all(x in byv for x in op["inputs"]) and all(x in byp for x in op["places"]) and
             not op.get("callee") and not op.get("spread") and not op.get("ellipsis"),"different exact lexical physical operands")
        for id in op["results"]:
            need(id in byv and id not in prod and actual_span(byv[id])==actual_span(op),
                 "different unique lexical SSA producer source span")
            prod[id]=op
        if op["op"]=="zero":
            need(len(op["results"])==1 and not op["inputs"] and not op["places"] and op.get("type")==byv[op["results"][0]]["type"],
                 "different exact original lexical logical zero metadata")
    need(set(prod)==set(byv) and all(v==list(range(len(v))) for v in groups.values()) and dict(Counter(x["op"] for x in ops))==q["operations"],
         "different inverse lexical physical producer/operation census")
    for b,t in byt.items():
        k=t["kind"];need(k in (1,2,3,4) and all(x in byt for x in t["targets"]) and all(x in byv for x in t["inputs"]) and
                          t.get("use_result_slots") is False and (len(t["inputs"]),len(t["targets"]))=={1:(0,1),2:(1,2),3:(1,0),4:(0,0)}[k],
                          "different exact lexical terminator ABI")
    def reach(start,target,avoid=0):
        seen=set();todo=[start]
        while todo:
            at=todo.pop()
            if at in seen or at==avoid:continue
            if at==target:return True
            seen.add(at);todo.extend(byt[at]["targets"])
        return False
    def before(v,b,index):
        a=prod[v];x=a["block"]
        return a["index"]<index if x==b else reach(q["entry"],x) and reach(x,b) and not reach(q["entry"],b,x)
    for op in ops:
        need(all(before(x,op["block"],op["index"]) for x in op["inputs"]),"different lexical source operand dominance")
        for p in op["places"]:
            need(all(before(byp[p][x],op["block"],op["index"]) for x in ("base","index") if byp[p].get(x)),
                 "different exact lexical address operand dominance")
    for b,t in byt.items():
        need(all(before(x,b,len(groups[b])) for x in t["inputs"]),"different lexical terminator operand dominance")
        if t["kind"]==2:need(byv[t["inputs"][0]]["type"] in ("bool","untyped bool"),"different lexical boolean branch type")
    def conditional(rows,want):
        need(isinstance(rows,list) and len(rows)==len(want) and {actual_span(x,"Source") for x in rows}==want,
             "different exact lexical source conditional span roster")
        out=set()
        for row in rows:
            b=row["Block"];yes,no,join=(row[k] for k in ("True","False","Join"))
            need(b in byt and b not in out and join in byt and yes!=no and byt[b]["kind"]==2 and byt[b]["targets"]==[yes,no] and
                 actual_span(byt[b])==actual_span(row,"Source"),"different source/physical lexical conditional edges")
            out.add(b)
        return out
    g=conditional(rc["guards"],GUARDS);s=conditional(rc["short_circuit"],SHORT)
    need(not g&s and g|s=={b for b,t in byt.items() if t["kind"]==2},"different complete lexical conditional branch census")
    ret=rc["return_blocks"]
    need(len(ret)==len(RETURNS) and set(ret)=={b for b,t in byt.items() if t["kind"]==3} and
         {actual_span(byt[b]) for b in ret}==RETURNS and all(byv[byt[b]["inputs"][0]]["type"]=="bool" for b in ret),
         "different source/physical lexical return census")
    def sample_path(value,sp,op):
        a=prod[value]
        need(a["op"]=="load" and actual_span(a)==(sp[0],sp[0]+4) and a["results"]==[value] and len(a["places"])==1 and
             byp[a["places"][0]].get("symbol")==path_slot and byp[a["places"][0]]["type"]=="string" and before(value,op["block"],op["index"]),
             "different exact original path formal source sample")
    seen=set()
    for row in rc["string_indexes"]+rc["string_views"]:
        sp=actual_span(row,"source_span");key=(row["block"],row["instruction"]);op=coord.get(key);v=row["value"]
        need(sp not in seen and op is not None and op["results"]==[v] and actual_span(op)==sp and actual_span(byv[v])==sp,
             "different exact lexical physical string index/view site")
        seen.add(sp)
        if sp in INDEX:
            need(op["op"]=="load" and len(op["places"])==1 and byv[v]["type"] in ("byte","uint8"),"different original lexical string byte index")
            pl=byp[op["places"][0]];base,index=pl.get("base"),pl.get("index")
            need(pl["kind"]=="index" and actual_span(pl)==sp and base in prod and index in prod and
                 prod[index]["op"]=="const" and prod[index].get("scalar_constant")=="0","different original lexical path byte index/base")
            sample_path(base,sp,op)
        else:
            need(sp in VIEWS and op["op"]=="slice_view" and op["bound_mask"]==VIEWS[sp] and len(op["inputs"])==2 and not op["places"] and
                 byv[v]["type"]=="string" and op["type"]=="string","different exact original lexical string view bound role")
            base,bound=op["inputs"];sample_path(base,sp,op)
            a=prod[bound]
            if sp==(6971,6979):need(a["op"]=="load" and actual_span(a)==(6977,6978),"different actual high-only local bound")
            elif sp==(7405,7423):need(a["op"]=="len" and actual_span(a)==(7410,7421),"different actual low-only volume length bound")
            else:need(a["op"]=="binary" and a.get("token")=="+" and actual_span(a)==(sp[0]+5,sp[1]-2),"different actual low-only i+1 bound")
    need(seen==INDEX|set(VIEWS) and len(rc["string_indexes"])==1 and len(rc["string_views"])==5 and
         len([x for x in ops if x["op"]=="slice_view"])==5,"different complete original physical string indexing/view roster")
    # Original source arm fallthroughs, not just a matching jump target.
    guard_rows={actual_span(x,"Source"):x for x in rc["guards"]}
    expect={}
    def jump(origin,target,sp):
        need(origin in byt and origin not in expect and byt[origin]["kind"]==1 and byt[origin]["targets"]==[target] and
             actual_span(byt[origin])==sp,"different exact original lexical continuation jump origin")
        expect[origin]=(target,sp)
    for sp,row in guard_rows.items():jump(row["False"],row["Join"],sp)
    outer=guard_rows[(6751,7039)];inner=guard_rows[(6800,7036)]
    jump(inner["Join"],outer["Join"],(6751,7039))
    outer=guard_rows[(7340,7484)];inner=guard_rows[(7426,7481)]
    jump(inner["Join"],outer["Join"],(7340,7484))
    last_write=[x for x in ops if x["op"]=="store" and actual_span(x)==(7466,7477)]
    need(len(last_write)==1,"different exact original final conditional assignment")
    jump(last_write[0]["block"],inner["Join"],(7426,7481))
    for row in rc["short_circuit"]:
        sp=actual_span(row,"Source");b,yes,no,join=(row[k] for k in ("Block","True","False","Join"))
        skip,rhs=(yes,no) if sp==(6325,6363) else (no,yes)
        jump(skip,join,sp)
        samples=[x for x in ops if x["block"]==join and x["op"]=="load" and actual_span(x)==sp and len(x["places"])==1 and
                 byp[x["places"][0]].get("symbol") in rc["logical_temps"]]
        need(len(samples)==1,"different actual lexical logical join sample")
        slot=byp[samples[0]["places"][0]]["symbol"]
        stores=[x for x in ops if x["op"]=="store" and actual_span(x)==sp and len(x["places"])==1 and byp[x["places"][0]].get("symbol")==slot]
        right=[x for x in stores if reach(rhs,x["block"]) and not reach(skip,x["block"]) and x["block"] not in (b,skip)]
        need(len(stores)==3 and len(right)==1 and sum(x["block"]==b for x in stores)==1 and sum(x["block"]==skip for x in stores)==1,
             "different exact original lexical logical temporary stores")
        jump(right[0]["block"],join,sp)
    need(set(expect)=={b for b,t in byt.items() if t["kind"]==1} and len(expect)==20 and q["blocks"]==34,
         "different complete original lexical jump origin inventory")
    # The two actual source initializer stores must precede all physical
    # operations under their disjoint original condition expressions.
    for init,cond in [((6803,6840),(6842,7015)),((7343,7378),(7380,7392))]:
        stores=[x for x in ops if x["op"]=="store" and actual_span(x)==init]
        condition=[x for x in ops if (actual_span(x) or (0,0))[0]>=cond[0] and (actual_span(x) or (0,0))[1]<=cond[1]]
        need(len(stores)==1 and condition,"different exact original lexical initializer/condition operation inventory")
        a=stores[0]
        for x in condition:
            source=a["block"];target=x["block"]
            need(a["index"]<x["index"] if source==target else reach(q["entry"],source) and reach(source,target) and not reach(q["entry"],target,source),
                 "different exact original initializer-before-condition chronology")

    ordinary_writes=[]
    for op in ops:
        if op["op"]=="store" and len(op["places"])==1 and byp[op["places"][0]].get("symbol") in rc["local_symbols"]+[path_slot]:
            ordinary_writes.append(op)
    need(len(ordinary_writes)==4 and {actual_span(x) for x in ordinary_writes}==WRITES and
         {byp[x["places"][0]].get("symbol") for x in ordinary_writes}==set(rc["local_symbols"]+[path_slot]),
         "different exact original lexical mutable storage census")
    physical_calls=q["calls"];nonbuiltin=[x["site"] for x in focus["sites"] if x["site"]["kind"]!="builtin"]
    need(len(physical_calls)==7 and {tuple((x["source"]["go_start"],x["source"]["go_end"])) for x in physical_calls}==
         {(x["go_start"],x["go_end"]) for x in nonbuiltin},"different complete actual lexical cut/source call roster")
    call_abi={(6326,6349):([("uint32",(6342,6348))],"bool"),
              (6808,6840):([("string",(6830,6834)),("byte",(6836,6839))],"int"),
              (6953,7015):([("string",(6971,6979)),("string",(6981,7014))],"bool"),
              (7353,7378):([("string",(7373,7377))],"string"),
              (7429,7454):([("string",(7449,7453))],"string"),
              (7493,7526):([("string",(7507,7525))],"string"),
              (7507,7525):([("string",(7520,7524))],"string")}
    for call in physical_calls:
        match=next(x for x in nonbuiltin if (x["go_start"],x["go_end"])==(call["source"]["go_start"],call["source"]["go_end"]))
        op=coord.get((call["block"],call["instruction"]))
        need(call["source"]==match and op is not None and op["op"]=="call" and op.get("symbol")==call["symbol"] and
             op.get("instance")==call["instance"] and op["inputs"]==call["inputs"] and op["results"]==call["results"] and
             len(call["results"])==1 and not call.get("method_value") and not call.get("discarded_results"),
             "different actual physical lexical call identity")
        need(call.get("cut")==focus["cut_declarations"][0] if match["kind"]=="direct_function" else call.get("cut") is None,
             "different exact physical lexical caller-owned cut identity")
        args,result=call_abi[(match["go_start"],match["go_end"])]
        def sample(v,typ,sp):
            a=prod[v];need((byv[v]["type"] in ("byte","uint8") if typ=="byte" else byv[v]["type"]==typ),
                           "different exact source lexical physical call argument samples/ABI")
            constant={(6836,6839):"47",(6981,7014):'"/leaf_vlog"'}.get(sp)
            if a["op"]=="convert" and constant is not None:
                need(a["type"]==byv[v]["type"] and not a["places"] and len(a["inputs"])==1 and
                     actual_span(a) in (sp,(match["go_start"],match["go_end"])),
                     "different exact contextual lexical constant conversion")
                a=prod[a["inputs"][0]]
            need(actual_span(a)==sp,"different exact source lexical physical call argument samples/ABI")
            if constant is not None:
                need(a["op"]=="const" and a.get("scalar_constant")==constant and not a["inputs"] and not a["places"],
                     "different exact original lexical constant operand")
            slots={(6342,6348):formals[0]["symbol"],(6830,6834):path_slot,(7373,7377):path_slot,(7520,7524):path_slot}
            if sp in slots:
                need(a["op"]=="load" and len(a["places"])==1 and byp[a["places"][0]].get("symbol")==slots[sp],
                     "different exact original lexical call formal sample")
            if sp==(7449,7453):
                need(a["op"]=="load" and len(a["places"])==1 and byp[a["places"][0]].get("symbol") in rc["local_symbols"] and
                     byp[a["places"][0]].get("name")=="tail","different exact original lexical tail sample")
        need(len(args)==len(call["inputs"]) and byv[call["results"][0]]["type"]==result,
             "different exact source lexical physical call argument samples/ABI")
        for v,(typ,sp) in zip(call["inputs"],args):sample(v,typ,sp)
    need(sum(x.get("cut") is not None for x in physical_calls)==1 and len([x for x in ops if x["op"]=="call"])==7 and
         len([x for x in ops if x["op"]=="len"])==1,"different inverse lexical cut/builtin physical census")
    return {"profile":"receiverless_lexical","status":"local_ir_observed","verified_cfg":True,"actual_local_ir_rows":q["instructions"],
            "physical_counts":{k:q[k] for k in ("blocks","instructions","values","places","type_rows")},
            "guards":len(g),"short_circuits":len(s),"string_indexes":1,"string_views":5,"local_writes":4,
            "direct_and_opaque_calls":7,"no_runtime":True}


def matcher(ns,checked,receipt,source,pins):
    actual=old["checked_focus"](ns,checked,receipt,source,pins)
    if not actual["complete"]:return actual
    need,ProbeError=ns["need"],ns["ProbeError"];focus=checked["focused_source_calls"];root=actual["source_root"]
    actual["root_observation"]=validate(ns,focus,root)
    def source_negative(mutate,why):
        c=copy.deepcopy(checked);mutate(c)
        try:old["checked_focus"](ns,c,receipt,source,pins)
        except ProbeError as e:need(str(e)==why,"different copied original lexical source refusal: "+str(e));return True
        raise ProbeError("accepted copied lexical exact source contradiction")
    def wrong_stock(c):c["focused_source_calls"]["sites"][1]["site"]["target_name"]="IndexByte"
    def wrong_order(c):
        sites=c["focused_source_calls"]["sites"];sites[-1],sites[-2]=sites[-2],sites[-1]
    controls={"source_order":source_negative(wrong_order,"different exact original lexical call traversal order"),
              "stock_identity":source_negative(wrong_stock,"different exact original canonical lexical opaque call identity")}
    def negative(change,why):
        f=copy.deepcopy(focus);change(f["root_observation"])
        try:validate(ns,f,root)
        except ProbeError as e:need(str(e)==why,"different copied lexical physical refusal: "+str(e));return True
        raise ProbeError("accepted copied lexical physical contradiction")
    if actual["root_observation"]["status"]=="refused":
        controls["refusal_with_rows"]=negative(lambda q:q.update(instructions=1),"different exact complete zero-row lexical local-IR refusal")
        controls["interruption_not_gate"]=negative(lambda q:q.update(failure="independent root observation typed IR diagnostic interrupted"),"different exact complete zero-row lexical local-IR refusal")
    else:
        q=focus["root_observation"];rc=q["read_only_lexical"]
        controls["duplicate_producer"]=negative(lambda q:q["instruction_rows"][0]["results"].extend(q["instruction_rows"][0]["results"]),"different unique lexical SSA producer source span") if q["instruction_rows"][0]["results"] else negative(lambda q:q.update(values=q["values"]+1),"different actual exact lexical source/physical profile")
        def wrong_mask(q):
            site=q["read_only_lexical"]["string_views"][0]
            op=next(x for x in q["instruction_rows"] if (x["block"],x["index"])==(site["block"],site["instruction"]))
            op["bound_mask"]=2 if op["bound_mask"]==1 else 1
        controls["wrong_bound_role"]=negative(wrong_mask,"different exact original lexical string view bound role")
        def stale_path_slot(q):
            site=q["read_only_lexical"]["string_indexes"][0]
            op=next(x for x in q["instruction_rows"] if (x["block"],x["index"])==(site["block"],site["instruction"]))
            place=q["place_rows"][op["places"][0]-1]
            base=next(x for x in q["instruction_rows"] if place["base"] in x["results"])
            alternate=next(x["symbol"] for x in q["place_rows"] if x.get("symbol") in q["read_only_lexical"]["local_symbols"] and x["type"]=="string")
            q["place_rows"][base["places"][0]-1]["symbol"]=alternate
        controls["wrong_sampled_path_slot"]=negative(stale_path_slot,"different exact original path formal source sample")
        def wrong_branch(q):
            row=q["read_only_lexical"]["guards"][0]
            row["True"],row["False"]=row["False"],row["True"]
        controls["wrong_branch_edge"]=negative(wrong_branch,"different source/physical lexical conditional edges")
        def borrowed_jump(q):
            inner=next(x for x in q["read_only_lexical"]["guards"] if actual_span(x,"Source")== (7426,7481))
            outer=next(x for x in q["read_only_lexical"]["guards"] if actual_span(x,"Source")== (7340,7484))
            term=next(x for x in q["terminators"] if x["block"]==inner["True"])
            term["targets"]=[outer["Join"]];term["span"]=copy.deepcopy(outer["Source"])
        controls["borrowed_jump_origin"]=negative(borrowed_jump,"different exact original lexical continuation jump origin")
        def duplicate_call(q):q["calls"][-1]=copy.deepcopy(q["calls"][0])
        controls["copied_call_roster"]=negative(duplicate_call,"different complete actual lexical cut/source call roster")
    actual["receipt_controls"]=controls
    return actual

def main():
    helper=HERE/old["SUPPORT"]
    if helper.resolve(strict=True)!=helper or not helper.is_file():
        raise RuntimeError("different physical retained source observation support")
    helper_raw=helper.read_bytes()
    if blob(helper_raw)!=old["SUPPORT_BLOB"]:raise RuntimeError("different exact retained source observation support")
    support={"__file__":str(helper),"__name__":"retained_lexical_observation_definitions"}
    exec(compile(helper_raw,str(helper),"exec"),support,support)
    code=support["run_source_census"]({"root_id":ROOT,"root_role":"function","root_signature":old["SIG"],
        "root_file":old["ROOT_FILE"],"root_file_blob":old["ROOT_BLOB"],"root_file_bytes":8752,
        "decl_start":6253,"decl_end":7561,"decl_sha256":old["DECL_SHA"],"body_sha256":old["BODY_SHA"],"decl_blob":"004f4d76b2b03cec63c5660fdfcca238c416661b",
        "command":old["COMMAND"],"command_bytes":old["COMMAND_BYTES"],"wrapper":old["WRAPPER"],"wrapper_bytes":old["WRAPPER_BYTES"],
        "sites":old["SITES"],"cuts":old["CUTS"],"stock_source_pins":old["STOCK"],"outcome_prefix":"original_leaf_compact_eligibility_recheck",
        "compiler_parent":PARENT,"observe_root":True,"emit_root":False,
        "report_schema":"rg-original-leaf-compact-eligibility-lexical-ir-recheck/v1","observation_kind":"scalar"},matcher)
    # The pinned transport's 'scalar' label is historical. This new
    # explicitly typed receiverless lexical report never treats a checked
    # refusal as an IR success; normalize only a complete verified refusal.
    if code==1 and sys.argv.count("--out")==1:
        out=Path(sys.argv[sys.argv.index("--out")+1]);result=out/"RESULT.json"
        if result.is_file() and not result.is_symlink() and result.resolve(strict=True)==result:
            actual=json.loads(result.read_text())
            source=actual.get("archive_admission",{}).get("focused_source_calls") or {}
            receipt=source.get("root_observation") or {}
            if (actual.get("schema")=="rg-original-leaf-compact-eligibility-lexical-ir-recheck/v1" and
                actual.get("outcome")=="original_leaf_compact_eligibility_recheck_private_ordinary_scalar_not_observed" and
                actual.get("compiler_parent")==PARENT and actual.get("compiler_stage")=="source" and
                actual.get("native_original_executed") is False and actual.get("rust_application_built_or_executed") is False and
                source.get("complete") is True and receipt.get("profile")=="receiverless_lexical" and
                receipt.get("status")=="refused" and receipt.get("verified_cfg") is False and receipt.get("actual_local_ir_rows")==0 and
                isinstance(receipt.get("failure"),str) and receipt["failure"] and
                set(source.get("receipt_controls") or {})=={"source_order","stock_identity","refusal_with_rows","interruption_not_gate"} and
                all(x is True for x in source["receipt_controls"].values())):
                print(json.dumps({"source_measurement":"verified_controlled_refusal","local_ir_observed":False},sort_keys=True))
                return 0
    return code
if __name__=="__main__":sys.exit(main())
