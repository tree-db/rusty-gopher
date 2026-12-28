#!/usr/bin/env python3
"""Actual selected nested appendSummaryPtr FuncLit, checked captures and
one disposable ordinary closure frame only. No named clone, parent call
graph/IR body, storage materialization, Rust emission or native execution."""
import argparse,copy,hashlib,json,re,sys
from pathlib import Path
SPARSE_DEFINITIONS_BLOB="d0662ae5a52de5d9b8658df7144451a1ae0325a2"
ROOT="go.method/v1:treedb.dev/engine/db#DB.maintenanceReachabilityScan"
OFFSET="42897"
SELECTED=19
SELECTED_PATH=[11,14,19]
SOURCE_SPAN=(42897,43295,"08b4921418a0160402c8454c230df89787f90bf2e8479eea68f5cf84316c3b4e")
CUT="go.func/v1:treedb.dev/engine/page#IsValueLogFileID"
CAPTURES={
  179:("r",36066,36067,"454349e422f05297191ead13e21d3db520e5abef52055e4964b82fb213f593a1","treedb.dev/engine/db.chunkRange"),
  180:("wr",36102,36104,"bc3fafdb3abbcdf78aaf40a184f12299919d5b8829e394ec8a21ecfbc0404f65","treedb.dev/engine/db.workerResult")}
USES=[(180,43015,43017),(179,43048,43049),(179,43056,43057),(180,43171,43173),(180,43222,43224),(180,43239,43241)]
SITES=[(42954,42987,"acf38f0fddd5d59a319e0447ed791f7f271567a3e283cae3c7e6d5e6c489dba2","direct_function","IsValueLogFileID"),
       (43181,43211,"bbdf5b6412c7f283ebd1bae073775644685e9750b63eb99fd04de2557332240a","builtin","make"),
       (43232,43290,"f3f3591745eb14e34eb9a566dd76cb6c2eb8efff39f0682c2d140a365c3eaead","builtin","append")]
def need(ok,why):
    if not ok:raise RuntimeError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def blob(b):return hashlib.sha1(("blob %d\0"%len(b)).encode()+b).hexdigest()
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"different exact physical input")
    return p
def replace(s,a,b,n=1):
    need(s.count(a)==n,"different exact sparse prior definition seam: "+a[:96])
    return s.replace(a,b)
def sparse_definitions(path):
    raw=physical(path).read_bytes();need(blob(raw)==SPARSE_DEFINITIONS_BLOB,"different exact preceding sparse selected source definitions")
    s=raw.decode()
    s=replace(s,'OFFSET="36061"','OFFSET="42897"')
    s=replace(s,'"--archive-admission-focus-closure", "36061", "--rust-source-map"','"--archive-admission-focus-closure", "42897", "--archive-admission-focus-closure-local-ir", "--rust-source-map"')
    s=replace(s,'admission.get("diagnostic_focus_closure")=="36061"','admission.get("diagnostic_focus_closure")=="42897" and admission.get("diagnostic_focus_closure_local_ir") is True')
    s=replace(s,"    s=exact_replace(s,'original_maintenance_reachability_closure','original_selected_process_range_sparse_literal',3)",'''    s=exact_replace(s,'original_maintenance_reachability_closure','original_selected_append_literal',3)
    s=exact_replace(s,'original_selected_append_literal_complete_immediate_checked_source_cuts_only','original_selected_append_literal_local_ir_checked_no_emission',2)
    s=exact_replace(s,'original_selected_append_literal_source_boundary_observed_no_complete_root_cuts','original_selected_append_literal_source_or_local_ir_boundary_observed',1)''')
    s=replace(s,'rg-fresh-original-selected-process-range-sparse-capture/v1','rg-fresh-original-selected-append-literal-local-ir/v1')
    s=replace(s,'    s=replace(s,marker,insert+marker)','    s=replace(s,marker,insert+marker)\n    s=replace(s,"rg-maintenance-reachability-closure-source-probe","rg-append-summary-literal-frame-probe",2)')
    ns={"__name__":"authenticated_sparse_definitions_only"}
    exec(compile(s,str(path),"exec"),ns,ns)
    return ns
def span(row,raw):
    a,b=row["go_start"],row["go_end"]
    need(type(a) is int and type(b) is int and 7003<=a<b<=57885 and row["sha256"]==sha(raw[a:b]),"different actual checked lexical physical span")
    return a,b
def scope(admission):
    need(admission.get("diagnostic_focus_cuts_only") is True and admission.get("diagnostic_focus_closure")==OFFSET and admission.get("diagnostic_focus_closure_local_ir") is True and admission.get("diagnostic_focus_cut_local_ir",False) is False and admission.get("diagnostic_focus_cut_fragment",False) is False,"different exact selected literal local-only admission scope")
def source_check(focus,checked,root,lex,raw,base):
    need(focus["root"]==ROOT and focus["root_cuts_only"] is True and not focus["complete_direct_static_census"] and not focus.get("complete_root_cut_census") and focus["selected_literal_offset"]==OFFSET and focus["selected_literal_local_ir_requested"] is True and
         focus.get("root_cut_local_ir_requested",False) is False and focus.get("root_cut_fragment_requested",False) is False and focus.get("root_cut_local_ir") is None and not focus.get("local_body_requested") and not focus.get("local_body"),"different exact selected child local source scope")
    if focus.get("complete_selected_literal_cut_census") is not True:
        need(focus["status"] in ("incomplete","root_unavailable") and focus["failure"] and not focus["bodies"] and not focus["sites"] and not focus.get("cut_declarations") and focus.get("selected_literal_local_ir") is None,"different incomplete selected child source boundary")
        return None
    need(root is not None and focus["status"]=="complete_selected_literal_cut_census" and focus["bodies"]==[root] and not focus.get("failure"),"different complete selected child source root")
    r=focus["selected_literal"]
    need(r["root"]==ROOT and r["schema"]=="go2rust-archive-selected-literal-capture-source/v1" and r["root_declaration_sha256"]==root["declaration_sha256"] and r["go_file"]==root["go_file"] and r["go_sha256"]==root["go_sha256"] and r["complete_checked_capture_identities"] is True and r["storage_authority"] is False and r["emission_authority"] is False and r["selected_literal"]==SELECTED and r["selected_path"]==SELECTED_PATH,"different exact child selected lexical identity")
    need(len(r["literals"])==len(lex["closures"])==21 and all(x["id"]==y["id"] and x["parent"]==y["parent"] and x["depth"]==y["depth"] and x["source"]==y["source"] and x["body"]==y["body"] and x["signature"] for x,y in zip(r["literals"],lex["closures"])),"different exact checked literal ancestry vs independently parsed source")
    child=r["literals"][SELECTED-1]
    need((*span(child["source"],raw),child["source"]["sha256"])==SOURCE_SPAN and child["parent"]==14,"different actual appendSummaryPtr physical source")
    captures=r["captured_variables"]
    need([v["id"] for v in captures]==sorted(CAPTURES),"different exact child checked capture roster")
    for v in captures:
        name,a,b,digest,typ=CAPTURES[v["id"]]
        need(v["name"]==name and v["go_type"]==typ and v["owner_literal"]==14 and v["definition_kind"]=="identifier" and v["object_go_start"]==a and (*span(v["definition"],raw),v["definition"]["sha256"])==(a,b,digest) and raw[a:b]==name.encode(),"different actual child checked variable definition")
    actual=[(u["variable"],*span(u["source"],raw)) for u in r["captured_uses"] if u["literal"]==SELECTED]
    need(len(r["captured_uses"])==len(USES)==6 and actual==USES and all(raw[a:b]==CAPTURES[i][0].encode() for i,a,b in actual),"different exact child checked capture uses")
    need(r["capture_demands"]==[{"literal":SELECTED,"variable":i,"direct":True,"transitive":False} for i in sorted(CAPTURES)],"different actual child direct capture demand")
    cuts=focus.get("cut_declarations")
    need(len(cuts)==1 and cuts[0]["id"]==CUT,"different exact child checked direct cut roster")
    cut=cuts[0]
    need(cut["function"]=="IsValueLogFileID" and cut["role"]=="function" and cut["generic"] is False and cut["go_file"]=="engine/page/value_log.go" and cut["go_start"]==139 and cut["go_end"]==215 and cut["go_sha256"]=="5daa429d4be36177e181de4a8cf10bab96fa8bd39d852b53de53c422dbfb9e03" and cut["declaration_sha256"]=="4d241aea81b5f6e05e86dc8e2f6d38a92f3ed825d4f15bc96600ccfbddccb242" and cut["body_sha256"]=="f12643e3f2168f31079a69f41168d423701e58fea08e2147c36299b462388059" and cut["go_signature"]=="func(id uint32) bool","different exact original child direct cut declaration")
    rows=[d for p in checked["packages"] if p["package"]=="treedb.dev/engine/page" for d in p["declarations"] if d["id"]==CUT]
    need(rows==[cut],"different independently checked child direct cut receipt")
    sites=focus["sites"];lexsites=[x for x in lex["calls"] if SELECTED in x["closure_path"]]
    need(len(sites)==len(lexsites)==len(SITES),"different complete actual selected child call roster")
    for item,lr,(a,b,digest,kind,name) in zip(sites,lexsites,SITES):
        site=item["site"]
        need((site["go_start"],site["go_end"],site["call_sha256"],site["kind"],site.get("target_name"))==(a,b,digest,kind,name) and site["owner"]==ROOT and site["go_file"]==root["go_file"] and site["go_sha256"]==root["go_sha256"] and site["closure_depth"]==3 and site["invocation"]=="call" and item["boundary"]=="nested_closure" and lr["closure_path"]==SELECTED_PATH and (*span(lr["source"],raw),lr["source"]["sha256"])==(a,b,digest) and not site.get("selection") and not site.get("receiver") and not site.get("selection_indirect") and not site.get("generic"),"different actual selected child call source geometry")
        need(site.get("target","")== (CUT if kind=="direct_function" else "") and site.get("target_package","")== ("treedb.dev/engine/page" if kind=="direct_function" else ""),"different selected child direct/builtin package/cut")
    return r
def check_frame(local,source,raw):
    f=local.get("frame")
    if f is None:return None
    need(f["root_instance"]>0 and f["selected_closure"]==3 and f["selected_symbol"]>0 and f["ancestor_bodies_lowered"]==0 and f["ancestor_call_graph_expanded"] is False and f["storage_materialized"] is False,"different abstract selected child lexical frame ownership")
    chain=f["lexical_context_chain"]
    need(len(chain)==3,"different exact ancestor descriptor count")
    for j,(row,id) in enumerate(zip(chain,SELECTED_PATH)):
        literal=source["literals"][id-1]
        need(row["literal"]==id and row["closure"]==j+1 and row["parent"]==j and row["source"]==literal["source"] and row["signature"]==literal["signature"] and row["selected"] is (j==2) and type(row["capture_count"]) is int and row["capture_count"]>=0,"different original source/ordinary closure parent chain")
    need(chain[-1]["capture_count"]==2,"different actual selected child ordinary capture count")
    ordered=f["ordered_capture_slots"]
    need([x["variable"] for x in ordered]==[180,179] and len({x["symbol"] for x in ordered})==2,"different actual ordinary capture environment order")
    for row in ordered:
        name,a,b,digest,typ=CAPTURES[row["variable"]]
        need(row["symbol"]>0 and row["name"]==name and row["go_type"]==typ and row["owner_literal"]==14 and row["shared_cell"] is True and row["caller_owned_environment"] is True and (*span(row["definition"],raw),row["definition"]["sha256"])==(a,b,digest),"different actual selected child abstract canonical capture slot")
    formals=f["formal_rows"]
    need(len(formals)==2 and len({x["symbol"] for x in formals}|{x["symbol"] for x in ordered})==4,"different unique selected formal/capture symbol identities")
    for i,(row,name,start,typ) in enumerate(zip(formals,("item","ptr"),(42902,42925),("treedb.dev/engine/db.pendingOuterLeaf","treedb.dev/engine/page.ValuePtr"))):
        need(row["index"]==i and row["symbol"]>0 and row["name"]==name and row["type"]==typ and row["span"]=={"known":True,"go_start":start,"go_end":start+len(name)},"different exact selected child formal source")
    return f
def local_check(local,source,focus,raw):
    need(local["schema"]=="go2rust-archive-selected-literal-local-ir/v1" and local["root"]==ROOT and local["selected_literal"]==SELECTED and all(local[k] is False for k in ("startup_expanded","provider_authority","emission_authority","runtime_authority")),"different exact selected local-only IR authority")
    frame=check_frame(local,source,raw)
    if local["status"]!="selected_literal_local_ir_checked":
        need(local["status"]=="refused" and local["failure"] and all(not local.get(k) for k in ("blocks","values","places","instructions","operations","calls","value_rows","place_rows","instruction_rows","block_rows")),"different honest selected local refusal without partial IR")
        return {"complete":False,"failure":local["failure"],"frame":frame,"source_capture_complete":True}
    need(not local.get("failure") and frame is not None,"different checked selected local frame")
    def op_span(x):
        if not x.get("known"):return
        need(SOURCE_SPAN[0]<=x["go_start"]<=x["go_end"]<=SOURCE_SPAN[1],"outside actual selected child physical IR span")
    values=local["value_rows"];places=local["place_rows"];ops=local["instruction_rows"];blocks=local["block_rows"]
    need((len(values),len(places),len(ops),len(blocks))==(local["values"],local["places"],local["instructions"],local["blocks"]) and all(local[k]>0 for k in ("entry","type_rows","blocks","values","places","instructions")) and [v["id"] for v in values]==list(range(1,len(values)+1)) and [p["id"] for p in places]==list(range(1,len(places)+1)) and [b["block"] for b in blocks]==list(range(1,len(blocks)+1)),"different complete ordinary selected IR row census")
    for x in values+places+ops+blocks:op_span(x["span"])
    from collections import Counter
    need(dict(Counter(x["op"] for x in ops))==local["operations"] and all(local["operations"].get(k)==1 for k in ("call","make","append","composite")) and local["operations"].get("store",0)>=2,"different actual selected child operation census")
    byblock={}
    for x in ops:byblock.setdefault(x["block"],[]).append(x)
    need(all([x["index"] for x in xs]==list(range(len(xs))) and 1<=k<=len(blocks) for k,xs in byblock.items()),"different actual complete IR instruction coordinates")
    need(local["entry"]<=len(blocks) and all(b["terminator"] in ("branch","jump","return","unreachable") and all(type(t) is int and 1<=t<=len(blocks) for t in b["targets"]) for b in blocks),"different selected verified CFG term roster")
    need(len(local["calls"])==1,"different actual selected IR external cut census")
    call=local["calls"][0];op=next(x for x in ops if x["op"]=="call")
    need(call["declaration"]==focus["cut_declarations"][0] and call["site"]==focus["sites"][0]["site"] and call["block"]==op["block"] and call["instruction"]==op["index"] and call["symbol"]==op["symbol"] and call["instance"]==op["instance"] and call["inputs"]==op["inputs"] and call["results"]==op["results"] and len(call["inputs"])==len(call["results"])==1 and values[call["inputs"][0]-1]["type"]=="uint32" and values[call["results"][0]-1]["type"]=="bool","different exact actual selected unexpanded cut operand types/coords")
    slots={x["name"]:x["symbol"] for x in frame["ordered_capture_slots"]}
    def root_symbol(i):
        visited=set()
        while i:
            need(1<=i<=len(places) and i not in visited,"different actual physical capture place ancestry")
            visited.add(i);p=places[i-1]
            if p["kind"]=="symbol":return p.get("symbol",0)
            i=p.get("parent",0)
        return 0
    stores=[places[i-1] for x in ops if x["op"]=="store" for i in x["places"]]
    wr=[p for p in stores if p.get("field_path")==[7] and root_symbol(p["id"])==slots["wr"]]
    need(len(wr)==2 and any(p.get("field_path")==[0] and root_symbol(p["id"])==slots["r"] for p in places) and any(p.get("field_path")==[1] and root_symbol(p["id"])==slots["r"] for p in places),"different actual selected child captured record field writes/reads")
    comp=next(x for x in ops if x["op"]=="composite")
    need(comp.get("composite_keys")==[[0],[1]],"different actual selected child keyed record composite")
    return {"complete":True,"frame":frame,"source_capture_complete":True,"entry":local["entry"],"types":local["type_rows"],"blocks":local["blocks"],"instructions":local["instructions"],"values":local["values"],"places":local["places"],"operations":local["operations"],"cut":call,"captured_wr_field_stores":len(wr),"composite_keys":comp["composite_keys"]}
def main():
    p=argparse.ArgumentParser()
    for k in ("source","compiler","go","out","parser","base","prior","sparse-prior","compiler-parent"):p.add_argument("--"+k,required=True)
    a=p.parse_args();sparse=sparse_definitions(Path(a.sparse_prior));prev=sparse["previous"](Path(a.prior))
    source=Path(a.source);lex,lex_bytes,raw,process=prev["parse_lexical"](physical(Path(a.parser)),source,physical(Path(a.go)))
    need(len(lex_bytes)==68166 and sha(lex_bytes)=="ed3c6c60d3f02d93eeee8d48cd36d2af9dd34fe44735316700c5a8e45ba157eb" and len(lex["closures"])==21 and len(lex["calls"])==353,"different retained original lexical source receipt")
    children=[x for x in lex["closures"] if x.get("binding")=="appendSummaryPtr"]
    need(len(children)==1 and children[0]["id"]==SELECTED and children[0]["parent"]==process["id"]==14 and (*span(children[0]["source"],raw),children[0]["source"]["sha256"])==SOURCE_SPAN,"different actual selected original child")
    filtered=dict(lex,calls=[x for x in lex["calls"] if SELECTED in x["closure_path"]])
    need(len(filtered["calls"])==3,"different actual selected child lexical call count")
    base=prev["definitions"](Path(a.base),a.compiler_parent,filtered,raw)
    original=base["verified_admission_counts"]
    def verified_admission(admission,*args):
        scope(admission);actual=original(admission,*args)
        controls={}
        for key,value in (("diagnostic_focus_closure_local_ir",False),("diagnostic_focus_cut_local_ir",True),("diagnostic_focus_cut_fragment",True)):
            try:scope(dict(admission,**{key:value}))
            except RuntimeError as e:need(str(e)=="different exact selected literal local-only admission scope","different copied selected frame admission refusal");controls[key]=True
            else:raise RuntimeError("copied incorrect selected local admission accepted")
        actual["selected_child_admission_controls"]=controls
        return actual
    base["verified_admission_counts"]=verified_admission
    def verified(checked,receipt,source,pins):
        focus=checked["focused_source_calls"];root=base["checked_original_declaration"](checked["packages"],receipt)
        work=sparse["sparse_work"](checked,focus)
        s=source_check(focus,checked,root,lex,raw,base)
        result={"complete":False,"status":focus["status"],"sparse_index":work,"checked_child_source":s is not None,"native_original_executed":False,"rust_application_built_or_executed":False}
        if s is None:
            result["reason"]=focus["failure"];return result
        def refuse_source(edit,why):
            bad=copy.deepcopy(focus);edit(bad)
            try:source_check(bad,checked,root,lex,raw,base)
            except RuntimeError as e:need(str(e)==why,"different copied selected child source refusal: "+str(e));return True
            raise RuntimeError("copied selected child source receipt accepted")
        result["selected_child_source_controls"]={
            "missing_local_request":refuse_source(lambda f:f.update(selected_literal_local_ir_requested=False),"different exact selected child local source scope"),
            "root_fragment_request":refuse_source(lambda f:f.update(root_cut_fragment_requested=True),"different exact selected child local source scope"),
            "wrong_capture_owner":refuse_source(lambda f:f["selected_literal"]["captured_variables"][0].update(owner_literal=0),"different actual child checked variable definition"),
            "wrong_direct_cut_package":refuse_source(lambda f:f["sites"][0]["site"].update(target_package="example.invalid/owner"),"different selected child direct/builtin package/cut")}
        local=focus["selected_literal_local_ir"]
        observed=local_check(local,s,focus,raw)
        result["selected_child_capture_source"]={"literal":SELECTED,"path":SELECTED_PATH,"captures":s["captured_variables"],"uses":len(s["captured_uses"]),"demands":s["capture_demands"],"cut":focus["cut_declarations"][0]}
        result["selected_literal_local_ir"]=observed;result["complete"]=observed["complete"]
        if not observed["complete"]:result["reason"]=observed["failure"];return result
        def refuse(edit,why):
            bad=copy.deepcopy(local);edit(bad)
            try:local_check(bad,s,focus,raw)
            except (ValueError,RuntimeError) as e:need(str(e)==why,"different copied selected frame refusal: "+str(e));return True
            raise RuntimeError("copied invalid selected frame receipt admitted")
        result["physical_controls"]={
            "wrong_parent":refuse(lambda x:x["frame"]["lexical_context_chain"][-1].update(parent=0),"different original source/ordinary closure parent chain"),
            "swapped_capture_order":refuse(lambda x:x["frame"]["ordered_capture_slots"].reverse(),"different actual ordinary capture environment order"),
            "materialization":refuse(lambda x:x["frame"].update(storage_materialized=True),"different abstract selected child lexical frame ownership"),
            "stale_operation_census":refuse(lambda x:x["operations"].update(append=2),"different actual selected child operation census"),
            "wrong_composite_keys":refuse(lambda x:next(v for v in x["instruction_rows"] if v["op"]=="composite").update(composite_keys=[[1],[0]]),"different actual selected child keyed record composite")}
        return result
    base["verified_focus"]=verified
    sys.argv=[sys.argv[0],"--source",a.source,"--compiler",a.compiler,"--go",a.go,"--out",a.out]
    rc=base["main"]()
    out=Path(a.out)
    if out.is_dir():
        with (out/"LEXICAL-CLOSURES.json").open("xb") as f:f.write(lex_bytes)
        print(json.dumps({"lexical_receipt_sha256":sha(lex_bytes),"lexical_receipt_bytes":len(lex_bytes),"selected_child_lexical_calls":3,"original_execution":False,"storage_authority":False},sort_keys=True))
    return rc
if __name__=="__main__":sys.exit(main())
