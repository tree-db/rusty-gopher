#!/usr/bin/env python3
"""One actual unchanged original Writer local-IR method attempt.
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
def main():
    here=Path(__file__).resolve(strict=True).parent
    old=exact_definitions(here/"qualify-treedb-valuelog-writer-summary-trailer-root-cut-source.py","f8ab8b9bf7db3a515611a0dd8b108b47a9a19fe7")
    support=exact_definitions(here/"retained-root-cut-source-census-support.py","bec8d24554cc3e50a7d31fa5654188fbd76794e3")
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
        if status=="refused":
            need(isinstance(ir.get("failure"),str) and ir["failure"] and
                 all(ir.get(k)==0 for k in ("type_rows","blocks","instructions","values","places")) and
                 not any(ir.get(k) for k in ("operations","calls","fields","slice_element_alias","formal_rows","value_rows","place_rows","instruction_rows","returns")),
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
        else:need(False,"unexpected actual method local-IR status")
        return {**census,"method_local_ir_requested":True,"method_local_ir_status":status,
                "exact_first_boundary":ir.get("failure"),"method_local_ir":ir,
                "global_read_ir_proved":False,"emission_authority":False,"execution_authority":False}
    return support["run_source_census"]({"root_id":root,"root_role":"method","root_signature":p["go_signature"],
        "root_file":p["go_file"],"root_file_blob":p["go_file_blob"],"root_file_bytes":p["go_file_bytes"],
        "decl_start":p["go_start"],"decl_end":p["go_end"],"decl_sha256":p["declaration_sha256"],
        "body_sha256":p["body_sha256"],"decl_blob":p["decl_blob"],"command":old["COMMAND"],"command_bytes":old["COMMAND_BYTES"],
        "wrapper":old["WRAPPER"],"wrapper_bytes":old["WRAPPER_BYTES"],"sites":[row[:3] for row in old["EXPECTED"]],"cuts":old["CUTS"],
        "stock_source_pins":{},"outcome_prefix":"original_writer_summary_trailer_method_ir",
        "compiler_parent":"fc64805e352748b13fb847081ff36f024db07b50","observe_root":False,"emit_root":False,
        "report_schema":"rg-original-writer-summary-trailer-method-local-ir/v1","method_local_ir":True},verify)
if __name__=="__main__":sys.exit(main())
