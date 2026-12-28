#!/usr/bin/env python3
"""Actual sparse selected original processRange literal source-only verification.
The full-root cut command from #1999 is not rerun. No named clone, local IR,
native original, Rust app, DB or writer. The checked capture receipt survives
a subsequent conservative selected-call owner-index refusal."""
import argparse,copy,hashlib,json,sys
from pathlib import Path

PREVIOUS_BLOB="f8b4a1ea66058db75d6092cddd16bc04baa78b7a"
OFFSET="36061"
def need(ok,why):
    if not ok: raise RuntimeError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def blob(b):return hashlib.sha1(("blob %d\0"%len(b)).encode()+b).hexdigest()
def replace(s,a,b,n=1):
    need(s.count(a)==n,"different exact previous definition seam: "+a[:96])
    return s.replace(a,b)
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"nonphysical receipt input")
    return p
def previous(path):
    raw=physical(path).read_bytes()
    need(blob(raw)==PREVIOUS_BLOB,"different exact prior closure source-only definitions")
    s=raw.decode()
    marker='    ns={"__name__":"authenticated_prior_definitions_only"}'
    insert='''    s=exact_replace(s,'"--archive-admission-focus-cuts-only", "--rust-source-map"','"--archive-admission-focus-cuts-only", "--archive-admission-focus-closure", "36061", "--rust-source-map"')
    s=exact_replace(s,'original_maintenance_reachability_closure','original_selected_process_range_sparse_literal',3)
    s=exact_replace(s,'rg-fresh-original-maintenance-reachability-closure-root-cuts/v1','rg-fresh-original-selected-process-range-sparse-capture/v1')
    s=exact_replace(s,'admission.get("diagnostic_focus_cuts_only") is True','admission.get("diagnostic_focus_cuts_only") is True and admission.get("diagnostic_focus_closure")=="36061" and admission.get("diagnostic_focus_cut_local_ir",False) is False and admission.get("diagnostic_focus_cut_fragment",False) is False')
'''
    s=replace(s,marker,insert+marker)
    # New exact selected-literal status is intentionally distinct from the
    # preceding whole-root cuts census. No old probe invocation is made.
    s=replace(s,'focus.get("complete_root_cut_census") is not True','focus.get("complete_selected_literal_cut_census") is not True')
    s=replace(s,'focus.get("status")=="complete_root_cut_census"','focus.get("status")=="complete_selected_literal_cut_census"')
    s=replace(s,'not focus.get("root_cut_fragment") and not focus.get("root_observation_fragment")','focus.get("root_cut_local_ir_requested",False) is False and focus.get("root_cut_fragment_requested",False) is False and focus.get("root_cut_local_ir") is None')
    s=replace(s,'used.add(target);d=cutmap[target]','''used.add(target);d=cutmap[target]
                canonical_owner=target.split(":",1)[1].split("#",1)[0]
                canonical_kind="direct_method" if target.startswith("go.method/v1:") else "direct_function" if target.startswith("go.func/v1:") else ""
                check(kind==canonical_kind and owner==canonical_owner and s.get("target_name")==d.get("function"),"different direct checked call declaration metadata")''')
    s=replace(s,'else: check(boundary==kind and bool(kind),"different unresolved dynamic callable boundary")','else: check(kind in ("closure","indirect","dynamic_interface","unresolved") and boundary==kind,"different unresolved dynamic callable boundary")')
    s=replace(s,'not target and kind not in ("direct_method","direct_function","opaque_callable","builtin","conversion")','not target and kind=="indirect" and boundary=="indirect"')
    s=replace(s,'        actual["receipt_controls"]={','''        def unknown_kind(f):
            item=next(row for row in f["sites"] if row["site"]["go_start"]==45250)
            item["site"]["kind"]="invented_indirect";item["boundary"]="invented_indirect"
        actual["receipt_controls"]={
          "wrong_target_package":refuse(lambda f:f["sites"][i]["site"].update(target_package="example.invalid/owner"),"different direct checked call declaration metadata"),
          "wrong_target_name":refuse(lambda f:f["sites"][i]["site"].update(target_name="Wrong"),"different direct checked call declaration metadata"),
          "wrong_target_kind":refuse(lambda f:f["sites"][i]["site"].update(kind="direct_function"),"different direct checked call declaration metadata"),
          "invented_fallback_kind":refuse(unknown_kind,"different unresolved dynamic callable boundary"),''')
    ns={"__name__":"previous_closure_source_definitions_only"}
    exec(compile(s,str(path),"exec"),ns,ns)
    return ns
def capture_check(focus,lex,raw,root,process):
    need(focus.get("selected_literal_offset")==OFFSET and not focus.get("complete_root_cut_census") and focus.get("root_cut_local_ir_requested",False) is False and focus.get("root_cut_fragment_requested",False) is False and focus.get("root_cut_local_ir") is None,"different selected literal-only focus")
    r=focus.get("selected_literal")
    if r is None:
        need(not focus.get("complete_selected_literal_cut_census") and focus.get("status") in ("incomplete","root_unavailable"),"missing complete selected checked identity receipt")
        return {"complete_checked_capture_identities":False,"reason":focus.get("failure"),"storage_authority":False,"emission_authority":False}
    need(isinstance(r,dict) and root is not None and r["schema"]=="go2rust-archive-selected-literal-capture-source/v1" and r["root"]==root["id"] and r["root_declaration_sha256"]==root["declaration_sha256"] and r["go_file"]==root["go_file"] and r["go_sha256"]==root["go_sha256"] and r["complete_checked_capture_identities"] is True and r["storage_authority"] is False and r["emission_authority"] is False,"different checked capture source/authority")
    def span(row):
        a,b=row["go_start"],row["go_end"]
        need(type(a) is int and type(b) is int and root["go_start"]<=a<b<=root["go_end"] and row["sha256"]==sha(raw[a:b]),"different exact capture physical source extent")
        return a,b
    literals=lex["closures"];by={x["id"]:x for x in literals}
    need(len(r["literals"])==len(literals) and all(x["id"]==y["id"] and x["parent"]==y["parent"] and x["depth"]==y["depth"] and x["source"]==y["source"] and x["body"]==y["body"] and x["signature"] for x,y in zip(r["literals"],literals)),"different checked literal identity versus independent lexical AST")
    def path(i):
        out=[]
        while i:
            need(i in by and i not in out,"different lexical literal parent chain")
            out.append(i);i=by[i]["parent"]
        return out[::-1]
    selected=r["selected_literal"]
    need(selected==process["id"] and r["selected_path"]==path(selected) and process["source"]["go_start"]==int(OFFSET),"different exact original processRange literal identity")
    def owns(owner,literal):
        return owner==0 or owner in path(literal)
    def physical_owner(a,b):
        inside=[x["id"] for x in literals if x["source"]["go_start"]<=a and b<=x["source"]["go_end"]]
        return inside[-1] if inside else 0
    vars={}
    positions=set()
    for v in r["captured_variables"]:
        i=v["id"];owner=v["owner_literal"];kind=v["definition_kind"];name=v["name"]
        a,b=span(v["definition"]);p=v["object_go_start"]
        need(type(i) is int and i>0 and i not in vars and v["go_type"] and name and type(p) is int and root["go_start"]<=p<root["go_end"] and physical_owner(a,b)==owner,"different actual checked capture definition identity/owner")
        need((a,b,kind,p) not in positions,"duplicate actual physical capture declaration identity");positions.add((a,b,kind,p))
        if kind=="identifier":
            need(p==a and raw[a:b]==name.encode(),"different captured identifier physical identity")
        elif kind=="type_switch_case":
            need(raw[a:b].startswith((b"case",b"default")) and raw[p:p+len(name)]==name.encode(),"different captured implicit type-switch source identity")
        else: raise RuntimeError("unknown captured declaration kind")
        vars[i]=v
    need(list(vars)==sorted(vars) and 0<len(vars)<=8192,"different bounded ordered checked captures")
    demands={};use_coords=set();used=set()
    for u in r["captured_uses"]:
        i=u["variable"];literal=u["literal"];v=vars.get(i)
        a,b=span(u["source"])
        need(v is not None and selected in path(literal) and owns(v["owner_literal"],literal) and v["owner_literal"]!=literal and physical_owner(a,b)==literal and raw[a:b]==v["name"].encode() and (a,b) not in use_coords,"different checked captured use/lexical owner")
        use_coords.add((a,b));used.add(i)
        x=literal
        while x and x!=v["owner_literal"] and selected in path(x):
            d=demands.setdefault((x,i),{"literal":x,"variable":i,"direct":False,"transitive":False})
            d["direct" if x==literal else "transitive"]=True
            x=by[x]["parent"]
    need(used==set(vars) and 0<len(use_coords)<=8192 and r["capture_demands"]==[demands[k] for k in sorted(demands)],"different independently reconstructed capture demand")
    # Independently pin key original lexical objects and actual nested
    # append worker. These checks are not name-based compiler lowering.
    nested=[x for x in literals if x.get("binding")=="appendSummaryPtr"]
    need(len(nested)==1 and nested[0]["parent"]==selected and nested[0]["source"]["go_start"]==42897,"different exact appendSummaryPtr literal")
    append_id=nested[0]["id"]
    checks=[]
    for name,start,owner,want_literal in (("pendingOuterLeaves",16210,0,selected),("readChecksum",35805,process["parent"],selected),("r",36066,selected,append_id),("wr",36102,selected,append_id)):
        matches=[v for v in vars.values() if v["name"]==name and v["object_go_start"]==start and v["owner_literal"]==owner and v["definition_kind"]=="identifier"]
        need(len(matches)==1,"missing exact original checked capture variable "+name)
        matched=matches[0]
        need(demands.get((want_literal,matched["id"]),{}).get("direct") is True,"missing exact actual direct capture demand "+name)
        checks.append({"variable":matched,"demand":demands[(want_literal,matched["id"])]})
    return {"complete_checked_capture_identities":True,"selected_literal":selected,"selected_path":r["selected_path"],"append_literal":append_id,"checked_literals":len(literals),"checked_captured_variables":len(vars),"checked_capture_uses":len(use_coords),"checked_capture_demands":len(demands),"specific_original_captures":checks,"storage_authority":False,"emission_authority":False}
def admission_scope(a):
    need(a.get("diagnostic_focus_cuts_only") is True and a.get("diagnostic_focus_closure")==OFFSET and a.get("diagnostic_focus_cut_local_ir",False) is False and a.get("diagnostic_focus_cut_fragment",False) is False,"different admission selected literal source-only scope")
def sparse_work(checked,focus):
    owner=next((r for r in checked["packages"] if r["package"]=="treedb.dev/engine/db"),None)
    if owner is not None and owner.get("status")=="source_typechecked":
        files,decls=owner["sources"],owner["declarations"]
        canon=lambda rows:sha(json.dumps(rows,sort_keys=True,separators=(",",":")).encode())
        need(len(files)==197 and len(decls)==4281 and canon(files)=="5b8b42bfb1a8b0008a06b42b5bc3da01c48604240203702040ed01352187f335" and canon(decls)=="dcf64cf20dc4350f0fe674c2ddecae307ef1a82397cffad9c6fa793e1e50232e","different actual checked root owner vs retained measured geometry")
    w=focus.get("sparse_selected_index")
    if w is None:
        need(not focus.get("selected_literal") and not focus.get("complete_selected_literal_cut_census"),"missing actual selected sparse index proof")
        return None
    limits={"owners":32,"materialized_targets":4096,"declaration_probes":4096,"file_probes":512,"ast_declaration_probes":8192}
    need(set(w)==set(limits) and all(type(w[k]) is int and 0<=w[k]<=v for k,v in limits.items()) and w["owners"]==focus["indexed_owners"] and w["materialized_targets"]==focus["indexed_declarations"],"different exact sparse index probe caps/census")
    if focus.get("selected_literal"):
        need(w["materialized_targets"]>=1 and w["owners"]>=1 and w["declaration_probes"]>=1 and w["file_probes"]>=1 and w["ast_declaration_probes"]>=1,"different selected actual sparse root materialization")
    if focus.get("complete_selected_literal_cut_census"):
        cut_ids={r["id"] for r in focus.get("cut_declarations",[])}
        # Recursive direct calls can reference the root itself, not a
        # second materialized declaration.
        need(w["materialized_targets"]==len(cut_ids|{focus["root"]}),"different sparse materialized selected callable roster")
    return dict(w)

def main():
    parser=argparse.ArgumentParser()
    for k in ("source","compiler","go","out","parser","base","prior","compiler-parent"):parser.add_argument("--"+k,required=True)
    a=parser.parse_args()
    prev=previous(Path(a.prior))
    source=Path(a.source);go=physical(Path(a.go));lex,lex_bytes,raw,process=prev["parse_lexical"](physical(Path(a.parser)),source,go)
    need(len(lex_bytes)==68166 and sha(lex_bytes)=="ed3c6c60d3f02d93eeee8d48cd36d2af9dd34fe44735316700c5a8e45ba157eb" and len(lex["closures"])==21 and len(lex["calls"])==353,"different exact prior independent lexical source receipt")
    need(process["source"]["go_start"]==int(OFFSET),"different independently parsed original processRange offset")
    filtered=dict(lex,calls=[c for c in lex["calls"] if process["id"] in c["closure_path"]])
    need(0<len(filtered["calls"])<len(lex["calls"]),"different selected lexical subtree call roster")
    base=prev["definitions"](Path(a.base),a.compiler_parent,filtered,raw)
    inherited=prev["matcher"](base,filtered,raw,process)
    original_admission=base["verified_admission_counts"]
    def verified_admission(admission,*args):
        admission_scope(admission)
        actual=original_admission(admission,*args)
        for key in ("diagnostic_focus_cut_local_ir","diagnostic_focus_cut_fragment"):
            bad=dict(admission,**{key:True})
            try:admission_scope(bad)
            except RuntimeError as e:need(str(e)=="different admission selected literal source-only scope","different copied admission flag reason")
            else:raise RuntimeError("copied admission IR/fragment request accepted")
        actual["selected_admission_scope_controls"]={"private_ir_request":True,"private_fragment_request":True}
        return actual
    base["verified_admission_counts"]=verified_admission
    def verified(checked,receipt,source,pins):
        focus=checked["focused_source_calls"]
        root=base["checked_original_declaration"](checked["packages"],receipt)
        captures=capture_check(focus,lex,raw,root,process)
        work=sparse_work(checked,focus)
        result=inherited(checked,receipt,source,pins)
        def scope_controls(key,value):
            mutated=dict(focus,**{key:value})
            try:capture_check(mutated,lex,raw,root,process)
            except RuntimeError as e:
                need(str(e)=="different selected literal-only focus","different copied focus request/payload reason");return True
            raise RuntimeError("copied focus IR/fragment request/payload accepted")
        result["selected_focus_scope_controls"]={
            "private_ir_request":scope_controls("root_cut_local_ir_requested",True),
            "private_fragment_request":scope_controls("root_cut_fragment_requested",True),
            "private_ir_payload":scope_controls("root_cut_local_ir",{"status":"local_ir_checked"})}
        result["sparse_selected_index"]=work
        if work is not None:
            bad=dict(focus,sparse_selected_index=dict(work,declaration_probes=4097))
            try:sparse_work(checked,bad)
            except RuntimeError as e:need(str(e)=="different exact sparse index probe caps/census","different copied sparse cap refusal")
            else:raise RuntimeError("over-budget copied sparse index accepted")
            result["sparse_probe_cap_control"]=True
        if captures["complete_checked_capture_identities"]:
            def refuse(edit,why):
                f=copy.deepcopy(focus);edit(f["selected_literal"])
                try:capture_check(f,lex,raw,root,process)
                except RuntimeError as ex:
                    need(str(ex)==why,"different copied capture boundary: "+str(ex));return True
                raise RuntimeError("invalid copied capture receipt admitted")
            captures["receipt_controls"]={
                "wrong_parent":refuse(lambda r:r["literals"][r["selected_literal"]-1].update(parent=0),"different checked literal identity versus independent lexical AST"),
                "wrong_object_position":refuse(lambda r:r["captured_variables"][0].update(object_go_start=r["captured_variables"][0]["object_go_start"]+1),"different captured identifier physical identity" if focus["selected_literal"]["captured_variables"][0]["definition_kind"]=="identifier" else "different captured implicit type-switch source identity"),
                "wrong_demand":refuse(lambda r:r["capture_demands"][0].update(direct=not r["capture_demands"][0]["direct"]),"different independently reconstructed capture demand"),
                "missing_use":refuse(lambda r:r["captured_uses"].clear(),"different independently reconstructed capture demand"),
                "no_storage_grant":refuse(lambda r:r.update(storage_authority=True),"different checked capture source/authority")}
        result["selected_checked_capture_source"]=captures
        result.pop("typed_capture_authority",None)
        result["storage_authority"]=False
        return result
    base["verified_focus"]=verified
    sys.argv=[sys.argv[0],"--source",a.source,"--compiler",a.compiler,"--go",a.go,"--out",a.out]
    rc=base["main"]()
    out=Path(a.out)
    if out.is_dir():
        with (out/"LEXICAL-CLOSURES.json").open("xb") as f:f.write(lex_bytes)
        print(json.dumps({"lexical_receipt_sha256":sha(lex_bytes),"lexical_receipt_bytes":len(lex_bytes),"lexical_closures":len(lex["closures"]),"lexical_calls":len(filtered["calls"]),"whole_root_lexical_calls":len(lex["calls"]),"storage_authority":False,"original_execution":False},sort_keys=True))
    return rc
if __name__=="__main__":sys.exit(main())
