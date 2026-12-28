#!/usr/bin/env python3
"""Actual original resolveWorkerFileState source-only selected lexical witness.
No prior source command replay, no local IR, parent/storage, native or Rust."""
import argparse,copy,hashlib,json,sys
from pathlib import Path
SPARSE_BLOB="d0662ae5a52de5d9b8658df7144451a1ae0325a2"
ROOT="go.method/v1:treedb.dev/engine/db#DB.maintenanceReachabilityScan"
OWNER="treedb.dev/engine/db"
OFFSET="36845"
SELECTED=15
PATH=[11,14,15]
ROOT_FILE="engine/db/maintenance_reachability.go"
TYPE_FILE="engine/db/leaf_generation_plan.go"
ERROR_FILE="internal/valuelog/errors.go"
TYPE_BLOB="1b4f3aaa6ef27153e77abe0932d67c21a62693b0"
ERROR_BLOB="a00f686c58a5a464158109f92e87cf5ef696860e"
CAPTURES={
 "leafScan":(0,10047,10055,"*"+OWNER+".leafGenerationScanContext"),
 "lastFileID":(14,36584,36594,"uint32"),
 "lastFileValid":(14,36611,36624,"bool"),
 "lastFileState":(14,36636,36649,OWNER+".leafGenerationScanFileState")}
USES=[("lastFileValid",36912,36925),("lastFileID",36929,36939),("lastFileState",36965,36978),("leafScan",37005,37013),
      ("lastFileID",37319,37329),("lastFileState",37343,37356),("lastFileValid",37422,37435),("lastFileState",37455,37468)]
SITES=[(37080,37159),(37210,37308)]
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
def specialize(path):
    raw=physical(path).read_bytes();need(blob(raw)==SPARSE_BLOB,"different exact preceding sparse selected source definitions")
    s=raw.decode()
    s=replace(s,'OFFSET="36061"','OFFSET="36845"')
    s=replace(s,'"--archive-admission-focus-closure", "36061", "--rust-source-map"','"--archive-admission-focus-closure", "36845", "--rust-source-map"')
    s=replace(s,'admission.get("diagnostic_focus_closure")=="36061"','admission.get("diagnostic_focus_closure")=="36845"')
    s=replace(s,"    s=exact_replace(s,'original_maintenance_reachability_closure','original_selected_process_range_sparse_literal',3)",'''    s=exact_replace(s,'original_maintenance_reachability_closure','original_selected_resolve_worker_literal',3)
    s=exact_replace(s,'original_selected_resolve_worker_literal_complete_immediate_checked_source_cuts_only','original_selected_resolve_worker_literal_complete_opaque_source_census_only',2)
    s=exact_replace(s,'original_selected_resolve_worker_literal_source_boundary_observed_no_complete_root_cuts','original_selected_resolve_worker_literal_source_boundary_observed',1)''')
    s=replace(s,'rg-fresh-original-selected-process-range-sparse-capture/v1','rg-fresh-original-selected-resolve-worker-literal-source/v1')
    s=replace(s,'    s=replace(s,marker,insert+marker)','    s=replace(s,marker,insert+marker)\n    s=replace(s,"rg-maintenance-reachability-closure-source-probe","rg-resolve-worker-literal-source-probe",2)')
    ns={"__name__":"authenticated_sparse_definitions_only"}
    exec(compile(s,str(path),"exec"),ns,ns)
    return ns
def span(row,raw):
    a,b=row["go_start"],row["go_end"]
    need(type(a) is int and type(b) is int and 7003<=a<b<=57885 and row["sha256"]==sha(raw[a:b]),"different actual checked lexical physical span")
    return a,b
def source_types(source,pins,raw):
    types=physical(source/TYPE_FILE).read_bytes()
    errors=physical(source/ERROR_FILE).read_bytes()
    need(blob(types)==TYPE_BLOB and blob(errors)==ERROR_BLOB and pins.get(TYPE_FILE)==sha(types) and pins.get(ERROR_FILE)==sha(errors),"different authenticated selected map/error source files")
    context=b"type leafGenerationScanContext struct {\n"
    file=b"type leafGenerationScanFileState struct {\n"
    need(types.count(context)==types.count(file)==1,"different exact nominal source declarations")
    fields=[]
    for prefix,wants in ((context,[b"fileStateByID   map[uint32]*leafGenerationScanFileState"]),
                         (file,[b"genID        uint64",b"source       *valuelog.File",b"sealedExtent uint64"])):
        a=types.index(prefix);b=types.index(b"\n}",a)+2;block=types[a:b]
        need(all(block.count(w)==1 for w in wants),"different selected nominal map/pointer source field")
        fields.append({"go_start":a,"go_end":b,"sha256":sha(block)})
    sentinel=b'var ErrFileNotFound = errors.New("valuelog: file not found")'
    need(errors.count(sentinel)==1,"different exact original caller error declaration source")
    a=errors.index(sentinel);b=a+len(sentinel)
    selected=raw[int(OFFSET):37478]
    required=[b"src, ok := leafScan.fileStateByID[fileID]",b"if !ok || src == nil",b"if src.source == nil",
              b"lastFileID = fileID",b"lastFileState = *src",b"lastFileValid = true",b"valuelog.ErrFileNotFound"]
    need(all(selected.count(x)==1 for x in required) and selected.count(b"return &lastFileState, nil")==2,
         "different exact original selected map/cache/error lexical source")
    return {"type_file_sha256":sha(types),"type_sources":fields,"error_file_sha256":sha(errors),
            "error_declaration":{"go_start":a,"go_end":b,"sha256":sha(sentinel)},"checked_map_runtime":False,"checked_error_runtime":False}
def scope(admission):
    need(admission.get("diagnostic_focus_cuts_only") is True and admission.get("diagnostic_focus_closure")==OFFSET and admission.get("diagnostic_focus_closure_local_ir",False) is False
         and not admission.get("diagnostic_focus_closure_fragment_profile") and admission.get("diagnostic_focus_cut_local_ir",False) is False and admission.get("diagnostic_focus_cut_fragment",False) is False,
         "different exact selected resolver source-only admission scope")
def check(focus,checked,root,lex,raw,source,pins):
    need(focus["root"]==ROOT and focus["root_cuts_only"] is True and not focus["complete_direct_static_census"] and not focus.get("complete_root_cut_census")
         and focus["selected_literal_offset"]==OFFSET and focus.get("selected_literal_local_ir_requested",False) is False and focus.get("selected_literal_fragment_requested",False) is False
         and focus.get("selected_literal_local_ir") is None and focus.get("root_cut_local_ir_requested",False) is False and focus.get("root_cut_fragment_requested",False) is False and focus.get("root_cut_local_ir") is None
         and not focus.get("local_body_requested") and not focus.get("local_body"),"different exact selected resolver source-only scope")
    if focus.get("complete_selected_literal_cut_census") is not True:
        need(focus["status"] in ("incomplete","root_unavailable") and focus["failure"] and not focus["bodies"] and not focus["sites"] and not focus.get("cut_declarations"),"different incomplete selected resolver source boundary")
        return None
    need(root is not None and focus["status"]=="complete_selected_literal_cut_census" and focus["bodies"]==[root] and not focus.get("failure"),"different complete selected resolver checked source root")
    r=focus["selected_literal"]
    need(r["root"]==ROOT and r["schema"]=="go2rust-archive-selected-literal-capture-source/v1" and r["root_declaration_sha256"]==root["declaration_sha256"] and r["go_file"]==root["go_file"] and r["go_sha256"]==root["go_sha256"]
         and r["complete_checked_capture_identities"] is True and r["storage_authority"] is False and r["emission_authority"] is False and r["selected_literal"]==SELECTED and r["selected_path"]==PATH,"different exact resolver selected lexical identity")
    need(len(r["literals"])==len(lex["closures"])==21 and all(x["id"]==y["id"] and x["parent"]==y["parent"] and x["depth"]==y["depth"] and x["source"]==y["source"] and x["body"]==y["body"] and x["signature"] for x,y in zip(r["literals"],lex["closures"])),"different original resolver checked ancestry")
    child=r["literals"][SELECTED-1]
    need(span(child["source"],raw)==(36845,37478) and child["parent"]==14 and child["signature"]=="func(fileID uint32) (*treedb.dev/engine/db.leafGenerationScanFileState, error)","different exact resolver checked closure signature/source")
    names={};ids={}
    for v in r["captured_variables"]:
        name=v["name"];want=CAPTURES.get(name)
        need(want is not None and name not in names and type(v["id"]) is int and v["id"]>0 and v["id"] not in ids,"different exact resolver capture roster")
        owner,a,b,typ=want
        need(v["owner_literal"]==owner and v["definition_kind"]=="identifier" and v["go_type"]==typ and v["object_go_start"]==a and span(v["definition"],raw)==(a,b) and raw[a:b]==name.encode(),
             "different actual resolver capture lexical object identity")
        names[name]=v;ids[v["id"]]=name
    need(set(names)==set(CAPTURES),"different exact resolver capture roster")
    uses=[]
    for u in r["captured_uses"]:
        name=ids.get(u["variable"]);a,b=span(u["source"],raw)
        need(name is not None and u["literal"]==SELECTED and raw[a:b]==name.encode(),"different selected resolver capture source use")
        uses.append((name,a,b))
    need(uses==USES,"different exact complete resolver capture uses")
    need(r["capture_demands"]==[{"literal":SELECTED,"variable":i,"direct":True,"transitive":False} for i in sorted(ids)],"different exact resolver capture demands")
    need(not focus.get("cut_declarations"),"opaque fmt sites acquired checked declaration grant")
    packages={p["package"] for p in checked["packages"]}
    sites=focus["sites"];lexsites=[x for x in lex["calls"] if SELECTED in x["closure_path"]]
    need(len(sites)==len(lexsites)==len(SITES) and "fmt" not in packages,"different exact opaque fmt resolver source census")
    for item,lrow,(a,b) in zip(sites,lexsites,SITES):
        z=item["site"]
        need(span(lrow["source"],raw)==(a,b) and lrow["closure_path"]==PATH and lrow["invocation"]=="call" and raw[a:b].startswith(b"fmt.Errorf(") and z["owner"]==ROOT and z["go_file"]==ROOT_FILE and z["go_sha256"]==root["go_sha256"]
             and (z["go_start"],z["go_end"],z["call_sha256"])==(a,b,sha(raw[a:b])) and z["kind"]=="opaque_callable" and item["boundary"]=="opaque_package" and z.get("target_name")=="Errorf" and z.get("target_package")=="fmt" and not z.get("target")
             and z["closure_depth"]==3 and z["invocation"]=="call" and not z.get("selection") and not z.get("receiver") and not z.get("selection_indirect") and not z.get("generic"),
             "different actual resolver opaque fmt call geometry")
    return {"captures":[names[n] for n in sorted(names)],"uses":len(uses),"demands":r["capture_demands"],"opaque_fmt_sites":sites,"source_types":source_types(source,pins,raw)}
def main():
    p=argparse.ArgumentParser()
    for k in ("source","compiler","go","out","parser","base","prior","sparse-prior","compiler-parent"):p.add_argument("--"+k,required=True)
    a=p.parse_args();sparse=specialize(Path(a.sparse_prior));prev=sparse["previous"](Path(a.prior))
    source=Path(a.source);lex,lex_bytes,raw,process=prev["parse_lexical"](physical(Path(a.parser)),source,physical(Path(a.go)))
    need(len(lex_bytes)==68166 and sha(lex_bytes)=="ed3c6c60d3f02d93eeee8d48cd36d2af9dd34fe44735316700c5a8e45ba157eb" and len(lex["closures"])==21 and len(lex["calls"])==353,"different exact retained original lexical source inventory")
    children=[x for x in lex["closures"] if x.get("binding")=="resolveWorkerFileState"]
    need(len(children)==1 and children[0]["id"]==SELECTED and children[0]["parent"]==process["id"]==14 and span(children[0]["source"],raw)==(36845,37478),"different actual resolver lexical source")
    filtered=dict(lex,calls=[x for x in lex["calls"] if SELECTED in x["closure_path"]])
    need(len(filtered["calls"])==2,"different selected resolver call count")
    base=prev["definitions"](Path(a.base),a.compiler_parent,filtered,raw)
    original=base["verified_admission_counts"]
    def verified_admission(admission,*args):
        scope(admission);actual=original(admission,*args)
        controls={}
        for key,val in (("diagnostic_focus_closure_local_ir",True),("diagnostic_focus_closure_fragment_profile","heap"),("diagnostic_focus_cut_fragment",True)):
            try:scope(dict(admission,**{key:val}))
            except RuntimeError as e:need(str(e)=="different exact selected resolver source-only admission scope","different copied resolver admission refusal");controls[key]=True
            else:raise RuntimeError("copied incorrect resolver admission accepted")
        actual["selected_resolver_admission_controls"]=controls
        return actual
    base["verified_admission_counts"]=verified_admission
    def verified(checked,receipt,source,pins):
        focus=checked["focused_source_calls"];root=base["checked_original_declaration"](checked["packages"],receipt)
        work=sparse["sparse_work"](checked,focus)
        observed=check(focus,checked,root,lex,raw,Path(source),pins)
        result={"complete":False,"status":focus["status"],"sparse_index":work,"checked_child_source":observed is not None,"native_original_executed":False,"rust_application_built_or_executed":False}
        if observed is None:result["reason"]=focus["failure"];return result
        def refuse(edit,why):
            bad=copy.deepcopy(focus);edit(bad)
            try:check(bad,checked,root,lex,raw,Path(source),pins)
            except RuntimeError as e:need(str(e)==why,"different copied resolver source refusal: "+str(e));return True
            raise RuntimeError("copied selected resolver source receipt accepted")
        result["source_controls"]={
          "wrong_source_only_scope":refuse(lambda f:f.update(selected_literal_local_ir_requested=True),"different exact selected resolver source-only scope"),
          "missing_capture_use":refuse(lambda f:f["selected_literal"]["captured_uses"].pop(0),"different exact complete resolver capture uses"),
          "wrong_rearm_capture_owner":refuse(lambda f:next(v for v in f["selected_literal"]["captured_variables"] if v["name"]=="lastFileValid").update(owner_literal=0),"different actual resolver capture lexical object identity"),
          "wrong_opaque_target_owner":refuse(lambda f:f["sites"][0]["site"].update(target_package="errors"),"different actual resolver opaque fmt call geometry")}
        result["complete"]=True;result["resolver_source"]=observed
        return result
    base["verified_focus"]=verified
    sys.argv=[sys.argv[0],"--source",a.source,"--compiler",a.compiler,"--go",a.go,"--out",a.out]
    rc=base["main"]()
    out=Path(a.out)
    if out.is_dir():
        with (out/"LEXICAL-CLOSURES.json").open("xb") as f:f.write(lex_bytes)
        print(json.dumps({"lexical_receipt_sha256":sha(lex_bytes),"lexical_receipt_bytes":len(lex_bytes),"selected_resolver_lexical_calls":2,"original_execution":False,"storage_authority":False},sort_keys=True))
    return rc
if __name__=="__main__":sys.exit(main())
