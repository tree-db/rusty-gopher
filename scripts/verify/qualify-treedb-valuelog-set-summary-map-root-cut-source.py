#!/usr/bin/env python3
"""Fresh original selected Set map-root source and verified local IR only."""
import copy, hashlib
from pathlib import Path
import importlib.util
ROOT="go.method/v1:treedb.dev/internal/valuelog#Set.ReadLeafFrameValuePtrSummary"
CUT="go.method/v1:treedb.dev/internal/valuelog#File.ReadLeafFrameValuePtrSummary"
OWNER="treedb.dev/internal/valuelog"
SIG="func(ptr treedb.dev/engine/page.ValuePtr, verifyCRC bool, dst *treedb.dev/internal/valuelog.LeafFrameValuePtrSummary) (bool, error)"
FILE="internal/valuelog/vptr_summary.go"
FILE_BLOB="0b2720966b72bc39300b9f573d246348a455c1a4"
FILE_SHA="912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04"
START,END=12290,12633
DECL_SHA="766bba32269407f8c9f259b541a5947b9239652e5932c03002258358d28c0ff5"
BODY_SHA="885ccbf13c0dd468c2740ac2c6480aabe239f667c179e2b8df87dd2ad8c3c572"
DECL_BLOB="c61937543aacc810bfae4003d2a08ed5c03c9804"
CUTS={CUT:{"go_file":FILE,"go_file_blob":FILE_BLOB,"go_sha256":FILE_SHA,"go_start":12972,"go_end":17623,"declaration_sha256":"e7f7505222116f067f0eae62e2051671aae6ea1c010940829e57d414d33d134c","body_sha256":"0f92d3a536fe9be8ae0e23bd120df4672a256a75627cb34b0415fb8e8b1f08de","go_signature":SIG,"role":"method"}}
SITES=[(12580,12631,b"f.ReadLeafFrameValuePtrSummary(ptr, verifyCRC, dst)")]
COMMAND="cmd/rg-valuelog-set-summary-map-root-cut-probe/main.go"
COMMAND_BYTES=b"""package main

import (
    "treedb.dev/engine/page"
    "treedb.dev/internal/valuelog"
)

func main() {
    var s *valuelog.Set
    var dst valuelog.LeafFrameValuePtrSummary
    _, _ = s.ReadLeafFrameValuePtrSummary(page.ValuePtr{}, false, &dst)
}
"""
SOURCE_PINS={
 "internal/valuelog/manager.go":"d0f93217c60f90e3333f921b16567bf05e3954bd",
 "internal/valuelog/errors.go":"a00f686c58a5a464158109f92e87cf5ef696860e",
 "internal/valuelog/valuelog.go":"ade8e1a9a0cb91d79bf4bc5b3ed6f0fdba2f59fd",
 "engine/page/page.go":"fa4c8cffe1867a3d27013114be62233a4c87cce7",
}
ERROR_FILE="internal/valuelog/valuelog.go"
ERROR_FILE_SHA="0091f02f4c45db6577f93d2efe62a249450dabe919f48d3cfcb7d17ce8e44552"
ERROR_DECL_SHA="e07afae4b09db3749b093cdb1cf0fec78c9da7f8c8b5885b41e552a5b5d031ec"
PARENT="7a3cbe4ee7570091477bc27a5cff4e0151ba67c4"
def need(ok,reason):
    if not ok:raise ValueError(reason)
def sha(b):return hashlib.sha256(b).hexdigest()
def git_blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+bytes(1)+b).hexdigest()
def span(q,a,b):
    return isinstance(q,dict) and q=={"known":True,"go_start":a,"go_end":b}
def verify_map(focus,root):
    r=focus.get("root_cut_local_ir")
    need(isinstance(r,dict) and r.get("schema")=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and r.get("root")==ROOT and r.get("declaration")==root and all(r.get(k) is False for k in ("startup_expanded","emission_authority","provider_authority")) and not r.get("fragment"),"different actual private map-only IR report scope")
    if r.get("status")=="refused":
        need(isinstance(r.get("failure"),str) and r["failure"] and not r.get("selected_map_lookup"),"different nonqualifying actual private map refusal")
        return {"selected_map_ir_checked":False,"local_status":"refused","reason":r["failure"]}
    need(r.get("status")=="local_ir_checked" and not r.get("failure"),"different actual verified map IR status")
    m=r["selected_map_lookup"]
    need(m["map_field_ordinal"]==3 and m["fresh_error_keys"]==[[0],[1]] and len(m["fresh_error_inputs"])==2 and m["caller_error_file"]==ERROR_FILE and m["caller_error_file_sha256"]==ERROR_FILE_SHA and m["caller_error_declaration_sha256"]==ERROR_DECL_SHA and (m["caller_error_start"],m["caller_error_end"])==(639,698),"different exact actual selected map field/error declaration custody")
    vals,places,ops,forms,returns,calls,fields=(r[k] for k in ("value_rows","place_rows","instruction_rows","formal_rows","returns","calls","fields"))
    need(type(r["blocks"]) is int and 2<=r["blocks"]<=32 and r["values"]==len(vals)<=128 and r["places"]==len(places)<=128 and r["instructions"]==len(ops)<=256 and 0<r["type_rows"]<=4096 and len(forms)==4 and len(returns)==3 and len(calls)==1 and len(fields)==3,"different complete actual root map typed physical roster")
    v={x["id"]:x for x in vals};p={x["id"]:x for x in places}
    need(list(v)==list(range(1,len(vals)+1)) and list(p)==list(range(1,len(places)+1)),"different complete physical value/place IDs")
    opids={(x["block"],x["index"]):x for x in ops};need(len(opids)==len(ops) and all(1<=b<=r["blocks"] and i>=0 for b,i in opids),"different physical instruction coordinates")
    for b in {b for b,_ in opids}:need([i for bb,i in opids if bb==b]==list(range(sum(bb==b for bb,_ in opids))),"different complete ordered physical block instruction rows")
    prod={}
    for x in ops:
        for ident in x["results"] or []:
            need(ident in v and ident not in prod,"different unique actual physical result producer");prod[ident]=x
        need(all(ident in v for ident in x["inputs"] or []) and all(ident in p for ident in x["places"] or []),"different actual physical operands")
    need(set(prod)==set(v),"different complete actual physical SSA producers")
    expected_forms=[("s","*"+OWNER+".Set"),("ptr","treedb.dev/engine/page.ValuePtr"),("verifyCRC","bool"),("dst","*"+OWNER+".LeafFrameValuePtrSummary")]
    need([(f["name"],f["type"]) for f in forms]==expected_forms and [f["index"] for f in forms]==[-1,0,1,2] and len({f["symbol"] for f in forms})==4,"different exact actual original pointer/formal types")
    fieldmap={x["place"]:x for x in fields};need(len(fieldmap)==3,"different physical field occurrence roster")
    field=fieldmap[m["map_field"]]
    need(field["name"]=="Files" and field["ordinal"]==3 and field["go_type"]=="map[uint32]*"+OWNER+".File" and field["direct_receiver"] is True and span(field["source_span"],12470,12477) and p[field["place"]]["field_path"]==[3],"different actual selected Direct Files field")
    keys=[x for x in fields if x["name"]=="FileID"]
    need(len(keys)==2 and all(x["ordinal"]==2 and x["go_type"]=="uint32" and x["direct_receiver"] is False and p[x["place"]]["field_path"]==[2] and p[x["parent"]].get("symbol")==forms[1]["symbol"] for x in keys) and {tuple((x["source_span"]["go_start"],x["source_span"]["go_end"])) for x in keys}=={(12478,12488),(12539,12549)},"different exact actual by-value key field occurrences")
    q=p[m["map_index"]]
    need(q["kind"]=="index" and q["base"]==m["map_value"] and q["index"]==m["key_value"] and span(q["span"],12470,12489),"different actual map index pseudo-place")
    lookup=prod[m["element"]]
    need(lookup==prod[m["ok"]] and lookup["op"]=="map_lookup" and lookup["results"]==[m["element"],m["ok"]] and lookup["places"]==[m["map_index"]] and lookup["block"]==m["lookup"] and span(lookup["span"],12470,12489) and v[m["element"]]["type"]=="*"+OWNER+".File" and v[m["ok"]]["type"]=="bool","different actual typed comma-ok map producer")
    base,key=prod[m["map_value"]],prod[m["key_value"]]
    need(base["op"]==key["op"]=="load" and base["places"]==[m["map_field"]] and key["places"]==[next(x["place"] for x in keys if x["source_span"]["go_start"]==12478)] and base["block"]==key["block"]==lookup["block"] and base["index"]<key["index"]<lookup["index"],"different actual sampled map/key operand chronology")
    for local,value in ((m["element_local"],m["element"]),(m["ok_local"],m["ok"])):
        stores=[x for x in ops if x["op"]=="store" and len(x["places"] or [])==1 and p[x["places"][0]].get("symbol")==local]
        need(len(stores)==1 and stores[0]["inputs"]==[value] and stores[0]["block"]==lookup["block"] and stores[0]["index"]>lookup["index"],"different actual map-result local stores")
    need(len({m[k] for k in ("nil_return","absent_return","cut_return")})==3 and len(m["nil_targets"])==len(m["absent_targets"])==2 and len(set(m["nil_targets"]))==len(set(m["absent_targets"]))==2 and m["nil_guard"]!=m["absent_guard"],"different actual distinct map return/branch receipt")
    globalop=prod[m["caller_error_load"]]
    need(globalop["op"]=="load" and span(globalop["span"],12446,12456) and len(globalop["places"])==1 and p[globalop["places"][0]].get("symbol")==m["caller_error_symbol"] and p[globalop["places"][0]].get("name")=="ErrCorrupt" and v[m["caller_error_load"]]["type"]=="error","different actual caller error load")
    rec,box=prod[m["fresh_error_record"]],prod[m["fresh_error_box"]]
    need(rec["op"]=="composite" and rec["inputs"]==m["fresh_error_inputs"] and span(rec["span"],12516,12568) and v[m["fresh_error_record"]]["type"]=="*"+OWNER+".fileNotFoundError" and box["op"]=="box" and box["inputs"]==[m["fresh_error_record"]] and v[m["fresh_error_box"]]["type"]=="error" and rec["block"]==box["block"]==m["absent_return"] and rec["index"]<box["index"],"different actual fresh error record and canonical box")
    erkey,erbool=[prod[x] for x in m["fresh_error_inputs"]]
    need(erkey["op"]=="load" and erkey["places"]==[next(x["place"] for x in keys if x["source_span"]["go_start"]==12539)] and erbool["op"]=="const" and erbool.get("scalar_constant")=="true" and erkey["index"]<erbool["index"]<rec["index"],"different actual repeated checked key and snapshot true field")
    c=calls[0];method=prod[c["method_value"]];recv=prod[c["receiver_value"]];call=opids[(c["block"],c["instruction"])]
    need(c["declaration"]==focus["cut_declarations"][0] and c["site"]==focus["sites"][0]["site"] and c["symbol"]>0 and c["instance"]>0 and call["op"]=="call" and call.get("callee")==c["method_value"] and call["inputs"]==c["inputs"] and call["results"]==c["results"] and span(call["span"],12580,12631) and c["block"]==method["block"]==recv["block"]==m["cut_return"] and method["op"]=="method_ref" and method["inputs"]==[c["receiver_value"]] and method.get("symbol")==c["symbol"] and method.get("instance")==c["instance"] and span(method["span"],12580,12610) and recv["op"]=="load" and span(recv["span"],12580,12610) and len(recv["places"])==1 and p[recv["places"][0]].get("symbol")==m["element_local"] and span(p[recv["places"][0]]["span"],12580,12581) and recv["index"]<method["index"]<call["index"],"different exact actual selected opaque pointer cut sampling")
    last=method["index"]
    for ident,formal in zip(c["inputs"],forms[1:]):
        op=prod[ident];need(op["op"]=="load" and len(op["places"])==1 and p[op["places"][0]].get("symbol")==formal["symbol"] and op["block"]==c["block"] and last<op["index"]<call["index"],"different actual ordered forwarded source formals");last=op["index"]
    need(len(c["inputs"])==3 and len(c["results"])==2 and [v[x]["type"] for x in c["results"]]==["bool","error"],"different actual cut tuple types")
    rr={x["block"]:x for x in returns}
    need(set(rr)=={m["nil_return"],m["absent_return"],m["cut_return"]} and all(not x["use_result_slots"] and len(x["inputs"])==2 for x in returns),"different complete actual source return block roster")
    for block,want,extent in ((m["nil_return"],m["caller_error_load"],(12432,12456)),(m["absent_return"],m["fresh_error_box"],(12502,12568))):
        a=rr[block];need(a["inputs"][1]==want and prod[a["inputs"][0]]["op"]=="const" and prod[a["inputs"][0]].get("scalar_constant")=="false" and span(a["span"],*extent),"different actual distinct false/error early returns")
    need(rr[m["cut_return"]]["inputs"]==c["results"] and span(rr[m["cut_return"]]["span"],12573,12631),"different actual direct returned cut tuple")
    need(r["operations"].get("map_lookup")==r["operations"].get("box")==r["operations"].get("method_ref")==r["operations"].get("call")==1,"different exact map/error/call effect census")
    return {"selected_map_ir_checked":True,"local_status":"local_ir_checked","counts":{k:r[k] for k in ("type_rows","blocks","instructions","values","places","operations")},"physical_map":m,"formal_rows":forms,"fields":fields,"cut":c,"returns":returns}
def matcher(ns,checked,receipt,source,pins):
    rows=checked["packages"];root=ns["checked_original_declaration"](rows,receipt);f=checked.get("focused_source_calls")
    need(isinstance(f,dict) and f.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and f.get("root")==ROOT and f.get("root_cuts_only") is True and f.get("root_cut_local_ir_requested") is True and not f.get("root_cut_fragment_requested") and not f.get("local_body_requested") and not f.get("complete_direct_static_census"),"different exact explicit root map source route")
    if not f.get("complete_root_cut_census"):
        need(f.get("status") in ("incomplete","root_unavailable") and f.get("failure") and not f.get("bodies") and not f.get("sites") and not f.get("cut_declarations"),"different incomplete original root source boundary")
        return {"complete":False,"selected_map_ir_checked":False,"status":f["status"],"reason":f["failure"]}
    need(root is not None and f.get("bodies")==[root] and f.get("status")=="complete_root_cut_census" and len(f["sites"])==len(f["cut_declarations"])==1,"different exact one checked Set body and File cut")
    decls={d["id"]:d for p in rows for d in p.get("declarations",[])}
    cut=f["cut_declarations"][0];need(decls.get(CUT)==cut and cut.get("id")==CUT and all(cut.get(k)==v for k,v in CUTS[CUT].items() if k!="go_file_blob") and cut.get("status")=="source_checked_unprobed" and not cut.get("generic"),"different independently pinned actual File cut declaration")
    row=f["sites"][0];s=row["site"];method_count=sum(i.startswith("go.method/v1:"+OWNER+"#File.") for i in decls)
    need(method_count==152 and row.get("boundary")=="explicit_root_cut" and s.get("owner")==ROOT and s.get("target")==CUT and s.get("target_name")=="ReadLeafFrameValuePtrSummary" and s.get("target_package")==OWNER and s.get("kind")=="direct_method" and s.get("invocation")=="call" and s.get("receiver")=="*"+OWNER+".File" and s.get("selection_indirect") is True and len(s.get("selection",[]))==1 and type(s["selection"][0]) is int and 0<=s["selection"][0]<method_count and not s.get("generic") and not s.get("closure_depth") and (s.get("go_start"),s.get("go_end"))==SITES[0][:2] and s.get("go_file")==FILE and s.get("go_sha256")==FILE_SHA and s.get("call_sha256")==sha(SITES[0][2]),"different actual checked direct opaque File call/selection")
    actual_sources={}
    for name,w in SOURCE_PINS.items():
        b=ns["physical"](source/name).read_bytes();need(git_blob(b)==w and pins.get(name)==sha(b),"different independently pinned selected original map/error/record source")
        actual_sources[name]={"git_blob":w,"sha256":sha(b)}
    actual=verify_map(f,root);actual.update({"complete":True,"checked_root":root,"direct_checked_cut":cut,"method_roster_count":method_count,"source_pins":actual_sources})
    if not actual["selected_map_ir_checked"]:return actual
    def adverse(label,reason,fn):
        q=copy.deepcopy(f);fn(q["root_cut_local_ir"])
        try:verify_map(q,root)
        except ValueError as e:need(str(e)==reason,"different copied map proof refusal boundary: "+label);return True
        raise ValueError("incorrect copied map proof accepted: "+label)
    actual["copied_controls"]={
      "wrong_selected_field":adverse("field","different exact actual selected map field/error declaration custody",lambda r:r["selected_map_lookup"].update({"map_field_ordinal":2})),
      "swapped_lookup_results":adverse("lookup","different actual typed comma-ok map producer",lambda r:r["selected_map_lookup"].update({"element":r["selected_map_lookup"]["ok"],"ok":r["selected_map_lookup"]["element"]})),
      "wrong_error_key_order":adverse("error keys","different exact actual selected map field/error declaration custody",lambda r:r["selected_map_lookup"].update({"fresh_error_keys":[[1],[0]]})),
      "wrong_sampled_receiver":adverse("receiver","different exact actual selected opaque pointer cut sampling",lambda r:r["calls"][0].update({"receiver_value":r["selected_map_lookup"]["map_value"]})),
      "different_return":adverse("return","different actual direct returned cut tuple",lambda r:next(x for x in r["returns"] if x["block"]==r["selected_map_lookup"]["cut_return"])["inputs"].reverse()),
    }
    return actual
def main():
    p=Path(__file__).resolve().with_name("retained-root-cut-source-census-support.py")
    spec=importlib.util.spec_from_file_location("selected_map_support",p);require=spec.loader
    support=importlib.util.module_from_spec(spec);require.exec_module(support)
    config={"root_id":ROOT,"root_role":"method","root_signature":SIG,"decl_start":START,"decl_end":END,"decl_sha256":DECL_SHA,"body_sha256":BODY_SHA,"decl_blob":DECL_BLOB,"command":COMMAND,"command_bytes":COMMAND_BYTES,"wrapper":None,"wrapper_bytes":None,"sites":SITES,"cuts":CUTS,"stock_source_pins":{},"outcome_prefix":"original_set_summary_selected_map","compiler_parent":PARENT,"observe_root":False,"emit_root":False,"cut_local_ir":True,"report_schema":"rg-fresh-original-valuelog-set-summary-map-source/v1"}
    support.run_source_census(config,matcher)
if __name__=="__main__":main()
