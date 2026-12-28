#!/usr/bin/env python3
"""Fresh selected original appendSummaryPtr emitted source witness.
Reuses authenticated previous source/physical matcher definitions only,
with the new explicit heap fragment route. No original/native/Rust app."""
import base64,copy,hashlib,json,sys
from pathlib import Path
HERE=Path(__file__).resolve().parent
PREVIOUS=HERE/"qualify-treedb-selected-append-literal-local-ir.py"
PREVIOUS_BLOB="69fd9a8e40b3278002a9ab38cae94dc3b8895e1c"
PROFILE="go1.26.3-linux-amd64-v1-heap"
MATCHER=HERE/"retained-selected-append-literal-fragment-source-matcher.py"
MATCHER_BLOB="1472f266d6fdd4ae13d0c8b62380c17f978ff258"
RETAINED={}
def need(ok,why):
    if not ok:raise RuntimeError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def blob(b):return hashlib.sha1(("blob %d\0"%len(b)).encode()+b).hexdigest()
def exact(s,old,new):
    need(s.count(old)==1,"different exact prior selected-leaf definition seam: "+old[:96])
    return s.replace(old,new)
def fragment_controls(local,source_root,repo,go_root,matcher):
    global RETAINED
    files,proof=matcher["verify_fragment"](local,source_root,repo,go_root)
    def refuse(edit,reason):
        bad=copy.deepcopy(local);edit(bad)
        try:matcher["verify_fragment"](bad,source_root,repo,go_root)
        except RuntimeError as e:
            need(str(e)==reason,"different copied selected fragment refusal: "+str(e));return True
        raise RuntimeError("copied selected fragment receipt accepted")
    def rust_copy(bad,old,new):
        r=bad["fragment"];text=r["rust_fragment"]
        need(old!=new and text.count(old)==1,"different unique actual copied source guard seam")
        r["rust_fragment"]=text.replace(old,new,1);r["rust_sha256"]=sha(r["rust_fragment"].encode())
    branch=next(b for b in local["block_rows"] if b["terminator"]=="branch")
    a,b=branch["targets"];v=branch["inputs"][0]
    term=f"pc = if t_{v} {{ {a} }} else {{ {b} }};"
    wrong=f"pc = if t_{v} {{ {b} }} else {{ {a} }};"
    worker=next(i for i,row in enumerate(local["fragment"]["records"]) if row["go_type"]=="treedb.dev/engine/db.workerResult")
    controls={
        "wrong_capture_cell":refuse(lambda x:x["fragment"]["captures"][0].update(rust_cell_type=x["fragment"]["captures"][1]["rust_cell_type"]),"different selected actual caller-owned capture cell ABI"),
        "hidden_worker_field":refuse(lambda x:x["fragment"]["records"][worker]["fields"][0].update(disposition="root_projected"),"different selected checked field ordinal/type/disposition"),
        "wrong_cut_symbol":refuse(lambda x:x["fragment"]["cuts"][0].update(symbol=7),"different selected direct scalar caller cut ABI"),
        "wrong_cut_source":refuse(lambda x:rust_copy(x,"Cut::cut_6(","Cut::cut_7("),"different selected actual emitted direct cut and heap operation census"),
        "wrong_dispatch_entry":refuse(lambda x:rust_copy(x,"let mut pc: u32 = 1;","let mut pc: u32 = 2;"),"different emitted selected checked entry"),
        "wrong_branch_target":refuse(lambda x:rust_copy(x,term,wrong),"different exact emitted selected terminator"),
        "missing_dispatch_proof":refuse(lambda x:x["fragment"].update(dispatch_source_verified=False),"different exact selected fragment source-only authority/dispatch custody"),
    }
    RETAINED=dict(files)
    return dict(proof,complete=True,copied_controls=controls,
        generated_files={name:{"bytes":len(raw),"sha256":sha(raw)} for name,raw in sorted(files.items())})
def definitions(matcher):
    raw=PREVIOUS.read_bytes();need(blob(raw)==PREVIOUS_BLOB,"different exact preceding selected leaf local-IR source definitions")
    s=raw.decode()
    s=exact(s,'"--archive-admission-focus-closure-local-ir", "--rust-source-map"','"--archive-admission-focus-closure-local-ir", "--archive-admission-focus-closure-fragment-profile", "'+PROFILE+'", "--rust-source-map"')
    s=exact(s,'original_selected_append_literal_local_ir_checked_no_emission','original_selected_append_literal_fragment_emitted_no_execution')
    s=exact(s,'original_selected_append_literal_source_or_local_ir_boundary_observed','original_selected_append_literal_source_or_fragment_boundary_observed')
    s=exact(s,'rg-fresh-original-selected-append-literal-local-ir/v1','rg-fresh-original-selected-append-literal-fragment/v1')
    s=exact(s,'admission.get("diagnostic_focus_closure_local_ir") is True and admission.get("diagnostic_focus_cut_local_ir",False)','admission.get("diagnostic_focus_closure_local_ir") is True and admission.get("diagnostic_focus_closure_fragment_profile")=="'+PROFILE+'" and admission.get("diagnostic_focus_cut_local_ir",False)')
    s=exact(s,'focus["selected_literal_local_ir_requested"] is True and','focus["selected_literal_local_ir_requested"] is True and focus.get("selected_literal_fragment_requested") is True and')
    s=exact(s,'("diagnostic_focus_closure_local_ir",False),("diagnostic_focus_cut_local_ir",True),','("diagnostic_focus_closure_local_ir",False),("diagnostic_focus_closure_fragment_profile","wrong"),("diagnostic_focus_cut_local_ir",True),')
    s=exact(s,'            "root_fragment_request":refuse_source','            "missing_selected_fragment_request":refuse_source(lambda f:f.update(selected_literal_fragment_requested=False),"different exact selected child local source scope"),\n            "root_fragment_request":refuse_source')
    seam='''            "wrong_composite_keys":refuse(lambda x:next(v for v in x["instruction_rows"] if v["op"]=="composite").update(composite_keys=[[1],[0]]),"different actual selected child keyed record composite")}
        return result'''
    insert='''            "wrong_composite_keys":refuse(lambda x:next(v for v in x["instruction_rows"] if v["op"]=="composite").update(composite_keys=[[1],[0]]),"different actual selected child keyed record composite")}
        fragment=local.get("fragment")
        if not isinstance(fragment,dict) or fragment.get("status")!="fragment_rendered":
            result["complete"]=False
            result["reason"]=(fragment or {}).get("failure") or "selected fragment absent after complete local IR"
            return result
        result["selected_literal_fragment"]=fragment_controls(local,Path(a.source),REPO,Path(a.go).resolve().parent.parent,FRAGMENT_MATCHER)
        return result'''
    s=exact(s,seam,insert)
    ns={"__name__":"authenticated_selected_leaf_definitions_only","fragment_controls":fragment_controls,"REPO":HERE.parents[1],"FRAGMENT_MATCHER":matcher}
    exec(compile(s,str(PREVIOUS),"exec"),ns,ns)
    return ns
def main():
    raw=MATCHER.read_bytes();need(blob(raw)==MATCHER_BLOB,"different exact actual selected fragment matcher")
    matcher={"__name__":"authenticated_selected_fragment_matcher_definitions_only"}
    exec(compile(raw,MATCHER.as_posix(),"exec"),matcher,matcher)
    need("--out" in sys.argv and sys.argv.count("--out")==1,"different explicit selected output")
    out=Path(sys.argv[sys.argv.index("--out")+1])
    rc=definitions(matcher)["main"]()
    if rc!=0:return rc
    need(out.is_dir() and (out/"RESULT.json").is_file() and 5<=len(RETAINED)<=6,"missing actual selected fragment source assets")
    result=json.loads((out/"RESULT.json").read_bytes())
    need(result["outcome"]=="original_selected_append_literal_fragment_emitted_no_execution","different actual successful selected source outcome")
    target=out/"fragment-assets";target.mkdir(mode=0o700)
    allowed={"leaf.rs","go_memory_types.rs","go_root_cut_abi.rs","go_memory.rs","typed_ir_runtime.rs","selected-leaf-fragment.json"}
    need(set(RETAINED)<=allowed and set(RETAINED)>=(allowed-{"typed_ir_runtime.rs"}),"different exact selected public source asset roster")
    for name,b in sorted(RETAINED.items()):
        with (target/name).open("xb") as f:f.write(b)
    # Optional explicit success-only bounded public source manifest,
    # same base64 chunk protocol as earlier generated source receipts.
    bundle={"schema":"rg-retained-public-fragment-bundle/v1","files":[{"path":name,"bytes":len(b),"sha256":sha(b),"base64":base64.b64encode(b).decode()} for name,b in sorted(RETAINED.items())]}
    encoded=(json.dumps(bundle,sort_keys=True,separators=(",",":"))+"\n").encode()
    need(len(encoded)<=1536*1024,"different bounded selected public generated source manifest")
    print(json.dumps({"public_fragment_bundle_schema":bundle["schema"],"manifest_bytes":len(encoded),"manifest_sha256":sha(encoded),"chunks":(len(encoded)+3071)//3072},sort_keys=True))
    for off in range(0,len(encoded),3072):
        block=encoded[off:off+3072]
        print(json.dumps({"public_fragment_bundle_chunk":off//3072,"offset":off,"bytes":len(block),"sha256":sha(block),"base64":base64.b64encode(block).decode()},sort_keys=True))
    return 0
if __name__=="__main__":sys.exit(main())
