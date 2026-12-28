#!/usr/bin/env python3
"""Actual unchanged Writer method local IR after per-site scalar proof.
The compiler receives the existing explicit root-cut-local-ir flag, not
the receiverless observation route. No product change, rendering,
startup, provider, native invocation, or original writer replay.
"""
import copy
import hashlib
from pathlib import Path
import runpy
import sys

def exact_definitions(path,blob):
    raw=path.read_bytes()
    if hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()!=blob:
        raise RuntimeError("different exact retained verifier definitions")
    return runpy.run_path(str(path),run_name="retained_checked_source_definitions")
# Exact independently pinned original imported mutable scalar sites.
LIMITS_FILE_SHA="6e6a3b0c1e4b2885a148ec532bd1337bfe635e5e95a325ec274b36fc65103dcd"
LIMITS_DECL_SHA="937d919d0ed3103494d20e728338664ca7d96dfdd4c1d6be615587bb43d2e520"
SCALAR_SITES=((11293,11313,11293,11317,0),(11349,11369,11321,11369,1))

def swap_bound_receiver(ir):
    methods=[row for row in ir["calls"] if row["site"]["kind"]=="direct_method"]
    methods[0]["receiver_value"]=methods[1]["receiver_value"]

def verify_cut_physical(ns,ir):
    need=ns["need"]
    instructions={(r["block"],r["index"]):r for r in ir["instruction_rows"]}
    need(len(instructions)==ir["instructions"],"different unique actual cut instruction coordinates")
    producers={}
    for coordinate,op in instructions.items():
        for value in op.get("results") or []:
            need(value not in producers,"duplicate actual cut value producer")
            producers[value]=(coordinate,op)
    places={r["id"]:r for r in ir["place_rows"]}
    need(len(places)==ir["places"],"different unique actual cut place coordinates")
    formals=[r for r in ir["formal_rows"] if r.get("index")==-1]
    need(len(formals)==1 and formals[0].get("name")=="w" and type(formals[0].get("symbol")) is int and formals[0]["symbol"]>0,
         "different exact actual root receiver slot")
    receiver_slot=formals[0]["symbol"]
    method_end={10751:10780,11020:11035}
    def span(row,start,end):
        return row=={"known":True,"go_start":start,"go_end":end}
    seen=set();method_values=set()
    for cut in ir["calls"]:
        key=(cut["block"],cut["instruction"])
        site=cut["site"];start,end=site["go_start"],site["go_end"]
        op=instructions.get(key,{})
        need(key not in seen and op.get("op")=="call" and span(op.get("span"),start,end) and
             (op.get("inputs") or [])==(cut.get("inputs") or []) and
             (op.get("results") or [])==(cut.get("results") or []) and not op.get("places"),
             "different exact physical cut call coordinate/operands")
        seen.add(key)
        if site["kind"]=="direct_function":
            need(op.get("symbol")==cut["symbol"] and op.get("instance")==cut["instance"] and not op.get("callee"),
                 "different actual direct physical cut target")
            continue
        mv,rv=cut["method_value"],cut["receiver_value"]
        need(mv not in method_values and op.get("callee")==mv and not op.get("symbol") and not op.get("instance"),
             "different actual bound physical cut callable")
        method_values.add(mv)
        coord,method=producers.get(mv,((0,-1),{}))
        rcoord,recv=producers.get(rv,((0,-1),{}))
        need(start in method_end and coord[0]==rcoord[0]==key[0] and rcoord[1]<coord[1]<key[1] and
             method.get("op")=="method_ref" and method.get("symbol")==cut["symbol"] and method.get("instance")==cut["instance"] and
             method.get("inputs")==[rv] and method.get("results")==[mv] and not method.get("places") and
             span(method.get("span"),start,method_end[start]) and
             recv.get("op")=="load" and not recv.get("inputs") and recv.get("results")==[rv] and len(recv.get("places") or [])==1,
             "different actual physical bound method/receiver producer")
        rp=places.get(recv["places"][0],{})
        need(rp.get("symbol")==receiver_slot and span(rp.get("span"),start,start+1) and not any(rp.get(k) for k in ("field_path","parent","base","index")),
             "different actual checked root receiver storage sample")
    need(len(seen)==4 and len(method_values)==2,"incomplete unique actual physical cut roster")
    return True

def verify_scalar_physical(ns,ir):
    need=ns["need"]
    rows=ir.get("scalar_global_reads")
    need(isinstance(rows,list) and len(rows)==2,"different exact two actual per-site scalar reads")
    ops={(r["block"],r["index"]):r for r in ir["instruction_rows"]}
    values={r["id"]:r for r in ir["value_rows"]}
    places={r["id"]:r for r in ir["place_rows"]}
    need(len(ops)==ir["instructions"] and len(values)==ir["values"] and len(places)==ir["places"],
         "different unique scalar physical row census")
    def span(x,start,end):
        return x=={"known":True,"go_start":start,"go_end":end}
    def is_id(x):return type(x) is int and x>0
    seen=set()
    for row,(start,end,cstart,cend,ordinal) in zip(rows,SCALAR_SITES):
        need(row.get("go_owner")=="treedb.dev/internal/limits" and row.get("variable")=="MaxRecordSize" and
             row.get("go_type")=="int64" and row.get("declaration_file")=="internal/limits/record.go" and
             row.get("declaration_file_sha256")==LIMITS_FILE_SHA and row.get("declaration_sha256")==LIMITS_DECL_SHA and
             row.get("declaration_start")==116 and row.get("declaration_end")==154 and
             span(row.get("source_span"),start,end) and row.get("caller_owned_read") is True and
             row.get("compare_operand")==ordinal and all(is_id(row.get(k)) for k in ("symbol","place","value","block")) and
             type(row.get("instruction")) is int and row["instruction"]>=0 and
             type(row.get("compare_instruction")) is int and row["compare_instruction"]>row["instruction"],
             "different exact source-bound scalar declaration/read receipt")
        b,li,ci=row["block"],row["instruction"],row["compare_instruction"]
        v,pl,symbol=row["value"],row["place"],row["symbol"]
        need((b,li) not in seen and (b,ci) not in seen,"duplicate scalar read/consumer receipt")
        seen.update(((b,li),(b,ci)))
        load,cmp=ops.get((b,li),{}),ops.get((b,ci),{})
        place,val=places.get(pl,{}),values.get(v,{})
        need(place.get("symbol")==symbol and place.get("type")=="int64" and span(place.get("span"),start,end) and
             not any(place.get(k) for k in ("parent","base","index","field_path")) and
             val.get("type")=="int64" and span(val.get("span"),start,end) and
             load.get("op")=="load" and not load.get("inputs") and load.get("results")==[v] and load.get("places")==[pl] and
             span(load.get("span"),start,end) and cmp.get("op")=="binary" and cmp.get("token")==">" and
             len(cmp.get("inputs") or [])==2 and cmp["inputs"][ordinal]==v and len(cmp.get("results") or [])==1 and
             span(cmp.get("span"),cstart,cend),"different actual canonical scalar place/load/comparison use")
        by_value=[(key,i) for key,op in ops.items() for i,input_id in enumerate(op.get("inputs") or []) if input_id==v]
        need(by_value==[((b,ci),ordinal)] and not any(op.get("callee")==v for op in ops.values()) and
             not any(r.get("base")==v or r.get("index")==v for r in places.values()) and
             not any(v in (r.get("inputs") or []) for r in ir["returns"]),"different actual sole global read value consumer")
        by_place=[key for key,op in ops.items() for pid in op.get("places") or [] if pid==pl]
        need(by_place==[(b,li)],"different exact read-only global storage use")
    need(rows[0]["symbol"]==rows[1]["symbol"] and rows[0]["place"]!=rows[1]["place"] and rows[0]["value"]!=rows[1]["value"],
         "different distinct per-site samples of same checked global")
    return rows

def main():
    here=Path(__file__).resolve(strict=True).parent
    old=exact_definitions(here/"qualify-treedb-valuelog-writer-summary-trailer-root-cut-source.py","f8ab8b9bf7db3a515611a0dd8b108b47a9a19fe7")
    support=exact_definitions(here/"retained-root-cut-method-local-ir-support.py","bec8d24554cc3e50a7d31fa5654188fbd76794e3")
    p=old["ROOT_PIN"];root=p["id"]
    def verify(ns,checked,receipt,source,pins):
        need=ns["need"];f=checked.get("focused_source_calls")
        need(isinstance(f,dict) and f.get("root")==root and f.get("root_cuts_only") is True and
             f.get("root_cut_local_ir_requested") is True and not f.get("root_cut_fragment_requested") and
             not f.get("root_fragment") and not f.get("root_observation") and not f.get("local_body_requested"),
             "different actual explicit existing method local-IR route")
        ir=f.get("root_cut_local_ir")
        # Reuse the independently pinned source-only census on an exact
        # projection of the actual receipt. Only the explicit new
        # local-IR mode/extension fields are projected out; the actual
        # returned IR report remains separately authenticated below.
        projected=copy.deepcopy(checked)
        projected_focus=projected["focused_source_calls"]
        projected_focus["root_cut_local_ir_requested"]=False
        projected_focus["root_cut_local_ir"]=None
        census=old["verified_focus"](ns,projected,receipt,source,pins)
        if not census["complete"]:
            need(ir is None,"incomplete actual source census acquired local IR")
            return {**census,"method_local_ir_requested":True,"method_local_ir_status":"source_boundary"}
        # The prior actual source run #1998 independently measured
        # these two direct, checked Writer method selection ordinals.
        # The unchanged checked source/SDK route must retain them.
        selections={r["site"]["target"]:r["site"].get("selection") for r in f["sites"] if r["site"]["kind"]=="direct_method"}
        need(selections=={
            "go.method/v1:treedb.dev/internal/valuelog#Writer.allowsCompactLeafLogPayload":[31],
            "go.method/v1:treedb.dev/internal/valuelog#Writer.sealSummaryAt":[33]},
            "different exact prior checked Writer method selection ordinals")
        need(isinstance(ir,dict) and ir.get("schema")=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and
             ir.get("root")==root and ir.get("declaration")==f["bodies"][0] and
             ir.get("startup_expanded") is False and ir.get("emission_authority") is False and
             ir.get("provider_authority") is False and not ir.get("fragment"),"different exact actual private method local-IR receipt boundary")
        status=ir.get("status")
        scalar_rows=[]
        if status=="refused":
            need(isinstance(ir.get("failure"),str) and ir["failure"] and
                 all(ir.get(k)==0 for k in ("type_rows","blocks","instructions","values","places")) and
                 not any(ir.get(k) for k in ("operations","calls","fields","slice_element_alias","scalar_global_reads","formal_rows","value_rows","place_rows","instruction_rows","returns")),
                 "actual method refusal exposed unqualified physical IR rows")
        elif status=="local_ir_checked":
            need(not ir.get("failure") and all(type(ir.get(k)) is int and 0<ir[k]<=4096 for k in ("type_rows","blocks","instructions","values","places")),
                 "different actual verified bounded method IR census")
            operations=ir.get("operations")
            need(isinstance(operations,dict) and all(isinstance(k,str) and type(v) is int and v>0 for k,v in operations.items()) and
                 sum(operations.values())==ir["instructions"],"different actual verified method operation census")
            need(all(isinstance(ir.get(k),list) and len(ir[k])==ir[n] for k,n in (("instruction_rows","instructions"),("value_rows","values"),("place_rows","places"))),
                 "different actual complete private physical rows")
            declarations={d["id"]:d for d in f["cut_declarations"]}
            sites={row["site"]["go_start"]:row["site"] for row in f["sites"] if row["site"]["kind"] in ("direct_method","direct_function")}
            actual=set();calls=ir.get("calls")
            need(isinstance(calls,list) and len(calls)==len(sites)==4,"different actual four physical source cuts")
            for call in calls:
                site=call.get("site",{});start=site.get("go_start")
                need(start in sites and start not in actual and sites[start]==site and
                     call.get("declaration")==declarations.get(site.get("target")) and
                     all(type(call.get(k)) is int and call[k]>0 for k in ("instance","symbol","block")) and
                     type(call.get("instruction")) is int and call["instruction"]>=0,"different actual checked physical source cut")
                if site["kind"]=="direct_method":
                    need(type(call.get("method_value")) is int and call["method_value"]>0 and type(call.get("receiver_value")) is int and call["receiver_value"]>0,"different checked physical bound receiver")
                else:need(not call.get("method_value") and not call.get("receiver_value"),"unexpected direct function receiver")
                actual.add(start)
            need(actual==set(sites),"different actual physical source cut census")
            verify_cut_physical(ns,ir)
            for name,mutate,reason in (
                ("changed_cut_coordinate",lambda x:x["calls"][0].update(instruction=x["calls"][0]["instruction"]+100000),"physical cut call coordinate/operands"),
                ("swapped_bound_receiver",lambda x:swap_bound_receiver(x),"physical bound method/receiver producer"),
            ):
                forged=copy.deepcopy(ir);mutate(forged)
                try:verify_cut_physical(ns,forged)
                except ns["ProbeError"] as exc:need(reason in str(exc),"different copied cut adverse control "+name)
                else:need(False,"accepted copied cut adverse control "+name)
            scalar_rows=verify_scalar_physical(ns,ir)
            for name,mutate,reason in (
                ("swapped_site_sample",lambda x:x["scalar_global_reads"][0].update(value=x["scalar_global_reads"][1]["value"]),"canonical scalar place/load/comparison"),
                ("changed_global_declaration",lambda x:x["scalar_global_reads"][0].update(declaration_start=115),"source-bound scalar declaration/read"),
            ):
                forged=copy.deepcopy(ir);mutate(forged)
                try:verify_scalar_physical(ns,forged)
                except ns["ProbeError"] as exc:need(reason in str(exc),"different copied scalar adverse control "+name)
                else:need(False,"accepted copied scalar adverse control "+name)
        else:need(False,"unexpected actual method local-IR status")
        return {**census,"method_local_ir_requested":True,"method_local_ir_status":status,
                "exact_first_boundary":ir.get("failure"),"method_local_ir":ir,
                "global_read_ir_proved":bool(scalar_rows),"scalar_global_reads":scalar_rows,"emission_authority":False,"execution_authority":False}
    return support["run_source_census"]({"root_id":root,"root_role":"method","root_signature":p["go_signature"],
        "root_file":p["go_file"],"root_file_blob":p["go_file_blob"],"root_file_bytes":p["go_file_bytes"],
        "decl_start":p["go_start"],"decl_end":p["go_end"],"decl_sha256":p["declaration_sha256"],
        "body_sha256":p["body_sha256"],"decl_blob":p["decl_blob"],"command":old["COMMAND"],"command_bytes":old["COMMAND_BYTES"],
        "wrapper":old["WRAPPER"],"wrapper_bytes":old["WRAPPER_BYTES"],"sites":[row[:3] for row in old["EXPECTED"]],"cuts":old["CUTS"],
        "stock_source_pins":{},"outcome_prefix":"original_writer_summary_trailer_scalar_method_ir",
        "compiler_parent":"e79c7e225ddb4fbe58ef2ed08170cd78f7688649","observe_root":False,"emit_root":False,
        "report_schema":"rg-original-writer-summary-trailer-scalar-method-local-ir/v1","method_local_ir":True},verify)
if __name__=="__main__":sys.exit(main())
