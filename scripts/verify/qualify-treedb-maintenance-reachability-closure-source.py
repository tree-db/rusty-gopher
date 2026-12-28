#!/usr/bin/env python3
"""New actual maintenance closure source-only witness. Never invokes the old
decoder probe command, original native body, Rust app, or typed capture lowering."""
import argparse, copy, hashlib, json, os, re, subprocess, sys
from pathlib import Path

BASE_BLOB="dcffcdf72ff1ffd09c18cbfa6bb14ff7d26cba01"
ORIGINAL="engine/db/maintenance_reachability.go"
ORIGINAL_BLOB="bc282aef646e51a73cbfed5f787d8fa6ae37e5e3"
ROOT="go.method/v1:treedb.dev/engine/db#DB.maintenanceReachabilityScan"
OWNER="treedb.dev/engine/db"
DECL=(7003,57885,"9b1d14516987bd674e19ce0731dcd698ce62935135319e4b5df015ad9c3654fb")
BODY=(7177,57885,"5a0c7b41574593ea4c1352105102c7cbb44dcace7076b8d908180bc48308fffc")
SIGNATURE="func(ctx context.Context, snap *treedb.dev/engine/db.Snapshot, opts treedb.dev/engine/db.maintenanceReachabilityScanOptions) (result treedb.dev/engine/db.maintenanceReachabilityResult, scanErr error)"
COMMAND="cmd/rg-maintenance-reachability-closure-source-probe/main.go"
COMMAND_BYTES=b"""package main
import ("context"; "treedb.dev/engine/db")
func main(){ var d *db.DB; _,_,_=d.CollectRetainedValueLogLiveIDs(context.Background(),nil) }
"""
def sha(b): return hashlib.sha256(b).hexdigest()
def blob(b): return hashlib.sha1(("blob %d\0"%len(b)).encode()+b).hexdigest()
def need(ok,why):
    if not ok: raise RuntimeError(why)
def exact_replace(s,a,b,n=1):
    need(s.count(a)==n,"different authenticated definitions seam: "+a[:96])
    return s.replace(a,b)
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink(),"nonphysical input")
    return p
def span(row,raw):
    a,b=row["go_start"],row["go_end"]
    need(type(a) is int and type(b) is int and DECL[0]<=a<b<=DECL[1] and row["sha256"]==sha(raw[a:b]),"different lexical physical source span")
    return a,b
def parse_lexical(parser,source,go):
    raw=physical(source/ORIGINAL).read_bytes()
    need(len(raw)==69585 and blob(raw)==ORIGINAL_BLOB,"different exact original source")
    p=subprocess.run([str(parser),str(source/ORIGINAL),"DB","maintenanceReachabilityScan"],cwd=source,env={"PATH":str(go.parent)+":/usr/bin:/bin","LC_ALL":"C","TZ":"UTC"},capture_output=True,timeout=60)
    need(p.returncode==0 and p.stderr==b"" and 0<len(p.stdout)<=2*1024*1024,"lexical parser refused or exceeds receipt bound")
    doc=json.loads(p.stdout)
    need(doc["schema"]=="rg-original-lexical-closure-call-ancestry/v1" and doc["source_sha256"]==sha(raw) and doc["typed_capture_authority"] is False and doc["original_execution"] is False,"different exact lexical receipt")
    for key,pin in (("root",DECL),("body",BODY)):
        need((*span(doc[key],raw),doc[key]["sha256"])==pin,"different exact actual root/body")
    closures=doc["closures"];calls=doc["calls"]
    need(0<len(closures)<=128 and 0<len(calls)<=2048,"different bounded lexical roster")
    by={}
    for c in closures:
        a,b=span(c["source"],raw);ta,tb=span(c["type_source"],raw);ba,bb=span(c["body"],raw)
        parent=by.get(c["parent"])
        need(c["id"]==len(by)+1 and c["depth"]==(parent["depth"]+1 if parent else 1) and (parent is not None or c["parent"]==0) and a==ta<tb<=ba<bb==b,"different closure identity/ancestry")
        if parent: need(parent["body"]["go_start"]<a<b<parent["body"]["go_end"],"different nested closure body ancestry")
        if c.get("binding"):
            x,y=span(c["binding_source"],raw)
            need(raw[x:y]==c["binding"].encode() and y<a and c["binding_token"] in ("=",":="),"different lexical closure binding")
        by[c["id"]]=c
    pairs=set()
    for c in calls:
        a,b=span(c["source"],raw)
        need((a,b) not in pairs and c["invocation"] in ("call","defer","go"),"different unique lexical call identity")
        pairs.add((a,b))
        path=c["closure_path"]
        membership=[x["id"] for x in closures if x["source"]["go_start"]<=a and b<=x["source"]["go_end"]]
        need(path==membership and all(by[x]["parent"]==(path[j-1] if j else 0) for j,x in enumerate(path)),"different lexical physical call path")
    process=[x for x in closures if x.get("binding")=="processRange"]
    flush=[x for x in closures if x.get("binding")=="flushPendingOuterLeaves"]
    need(len(process)==len(flush)==1 and process[0]["parent"]==flush[0]["id"],"different actual original processRange closure parent")
    return doc,p.stdout,raw,process[0]
def definitions(base,parent,lex,raw):
    text=physical(base).read_bytes()
    need(blob(text)==BASE_BLOB,"wrong authenticated prior source-only definitions")
    s=text.decode()
    s=exact_replace(s,"rg-valuelog-summary-decode-root-cut-probe","rg-maintenance-reachability-closure-source-probe",5)
    s=exact_replace(s,"original_summary_decoder","original_maintenance_reachability_closure",3)
    s=exact_replace(s,"rg-fresh-original-valuelog-summary-decoder-root-cut/v1","rg-fresh-original-maintenance-reachability-closure-root-cuts/v1")
    s=exact_replace(s,"len(data)==17624","len(data)==69585")
    s=exact_replace(s,"f03c5b9e9ee1783c7e8224ab7c95338d6e6532e5","a383a89938dedd42cfc1f87aed729e240e6fb5b1")
    s=exact_replace(s,'row.get("role")=="function" and row.get("generic")','row.get("role")=="method" and row.get("generic")')
    s=exact_replace(s,'native = by.get("treedb.dev/internal/valuelog")','native = by.get(OWNER)')
    s=exact_replace(s,'((native, "internal/valuelog"),','((native, "engine/db"),')
    a=s.index('    valuelog_go_files = native.get("GoFiles")')
    b=s.index('    need(entry.get("Name")',a)
    need(s[a:b].count("different exact original direct cut selected owner/file order")==1,"different selected package specialization")
    s=s[:a]+'''    root_files=native.get("GoFiles") or []
    need("maintenance_reachability.go" in root_files and root_files==sorted(root_files),"different exact original checked file order")
'''+s[b:]
    s=exact_replace(s,'"valuelog_go_files": valuelog_go_files','"root_go_files": root_files')
    s=exact_replace(s,'need("treedb.dev/internal/valuelog" in (entry.get("Imports") or [])','need(OWNER in (entry.get("Imports") or [])')
    ns={"__name__":"authenticated_prior_definitions_only"}
    exec(compile(s,str(base),"exec"),ns,ns)
    ns.update(ORIGINAL=ORIGINAL,ORIGINAL_BLOB=ORIGINAL_BLOB,DECL_START=DECL[0],DECL_END=DECL[1],DECL_SHA=DECL[2],BODY_SHA=BODY[2],OWNER=OWNER,ORIGINAL_ID=ROOT,ORIGINAL_SIGNATURE=SIGNATURE,COMMAND=COMMAND,COMMAND_BYTES=COMMAND_BYTES,ADDITIONS={COMMAND:COMMAND_BYTES},STATUS=b"?? "+COMMAND.encode()+b"\n",COMPILER_PARENT=parent,WRAPPER=None,STOCK_SOURCE_PINS={},CUTS={},SITES=[(*span(x["source"],raw),raw[slice(*span(x["source"],raw))]) for x in lex["calls"]])
    return ns
def matcher(ns,lex,raw,process):
    check=ns["need"]
    targets={
        44295:("summaryVSet.ReadLeafFrameValuePtrSummary(pendingOuterLeaves[firstNeed].ptr().ValuePtr(), readChecksum, &frameSummary)","go.method/v1:treedb.dev/internal/valuelog#Set.ReadLeafFrameValuePtrSummary"),
        45040:("frameSummary.SubIndexPtrs(subIdx)","go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.SubIndexPtrs"),
        44776:("itemPtr.GroupedSubIndex()","go.method/v1:treedb.dev/engine/page#LogRecordRef.GroupedSubIndex"),
        44623:("itemPtr.HasKnownNoValuePtrs()","go.method/v1:treedb.dev/engine/page#LogRecordRef.HasKnownNoValuePtrs"),
        45250:("appendSummaryPtr(item, ptr)",None),
    }
    specific={(a,a+len(t)):v for a,(t,v) in targets.items()}
    specific[(44336,44336+len("pendingOuterLeaves[firstNeed].ptr().ValuePtr()"))]="go.method/v1:treedb.dev/engine/page#LogRecordRef.ValuePtr"
    specific[(44336,44336+len("pendingOuterLeaves[firstNeed].ptr()"))]="go.method/v1:treedb.dev/engine/db#pendingOuterLeaf.ptr"
    def observe(checked,receipt,source,pins):
        rows=checked["packages"]
        root=ns["checked_original_declaration"](rows,receipt)
        focus=checked.get("focused_source_calls")
        check(isinstance(focus,dict) and focus.get("schema")=="go2rust-archive-diagnostic-focused-source-calls/v1" and focus.get("root")==ROOT and focus.get("root_cuts_only") is True and focus.get("complete_direct_static_census") is False and not focus.get("local_body_requested") and not focus.get("local_body") and not focus.get("root_cut_fragment") and not focus.get("root_observation_fragment"),"different source-only closure focus")
        bodies,sites,cuts=focus["bodies"],focus["sites"],focus.get("cut_declarations",[])
        check(isinstance(bodies,list) and isinstance(sites,list) and isinstance(cuts,list) and len(bodies)<=1 and len(sites)<=2048 and len(cuts)<=len(sites),"different bounded closure focus")
        for k,cap in (("indexed_owners",32),("indexed_declarations",4096),("visited_nodes",100000)):
            check(type(focus[k]) is int and 0<=focus[k]<=cap,"different bounded closure budget")
        if focus.get("complete_root_cut_census") is not True:
            check(focus.get("status") in ("incomplete","root_unavailable") and focus.get("failure") and not bodies and not sites and not cuts,"partial closure focus masquerades as graph")
            return {"complete":False,"status":focus["status"],"reason":focus["failure"],"lexical_closures":len(lex["closures"]),"lexical_calls":len(lex["calls"]),"typed_capture_authority":False}
        check(root is not None and bodies==[root] and focus.get("status")=="complete_root_cut_census" and not focus.get("failure"),"different actual closure root")
        check(len(sites)==len(lex["calls"]),"different complete lexical/checked call count")
        pkg={r["package"]:r for r in rows}
        ds={}
        for p in rows:
            for d in p.get("declarations",[]):
                check(d["id"] not in ds,"different unique checked declaration")
                ds[d["id"]]=d
        local={}
        def local_body(d):
            name=d["go_file"];own=d["id"].split(":",1)[1].split("#",1)[0]
            if own=="treedb.dev" or own.startswith("treedb.dev/"):
                check(pins.get(name)==d["go_sha256"],"different selected checked local declaration source")
                if name not in local:
                    b=ns["under"](source,name).read_bytes()
                    check(len(b)<=8*1024*1024 and sha(b)==pins[name],"different actual selected local file")
                    local[name]=b
                b=local[name];a,z=d["go_start"],d["go_end"]
                check(type(a) is int and type(z) is int and 0<=a<z<=len(b) and sha(b[a:z])==d["declaration_sha256"],"different actual checked local declaration extent")
        local_body(root)
        cutmap={}
        for c in cuts:
            ident=c["id"]
            check(ident not in cutmap and ds.get(ident)==c and c.get("go_signature") and c.get("status") in ("source_checked_unprobed","bodyless_source_checked_unprobed"),"different exact checked callable cut declaration")
            local_body(c);cutmap[ident]=c
        check(list(cutmap)==sorted(cutmap),"different checked callable cut ordering")
        used=set();counts={};boundary_counts={};seen={}
        for lr,item in zip(lex["calls"],sites):
            s=item["site"];p=lr["source"];a,z=p["go_start"],p["go_end"]
            check(s.get("owner")==ROOT and s.get("go_file")==ORIGINAL and s.get("go_sha256")==receipt["go_sha256"] and (s.get("go_start"),s.get("go_end"),s.get("call_sha256"))==(a,z,p["sha256"]),"different closure/source ordered call extent")
            depth=len(lr["closure_path"])
            check(s.get("closure_depth",0)==depth and s.get("invocation")==lr["invocation"],"different actual checked lexical closure ancestry")
            kind=s["kind"];boundary=item.get("boundary","");target=s.get("target","");owner=s.get("target_package","")
            selection=s.get("selection") or []
            check(isinstance(selection,list) and len(selection)<=128 and all(type(v) is int and v>=0 for v in selection) and (not selection or s.get("receiver")),"different checked receiver selection geometry")
            if target:
                check(kind in ("direct_method","direct_function") and target in cutmap,"different actual direct typed cut")
                used.add(target);d=cutmap[target]
                expected="nested_closure" if depth else lr["invocation"]+"_invocation" if lr["invocation"]!="call" else "generic_body" if s.get("generic") or d.get("generic") else "bodyless_source" if d["status"]=="bodyless_source_checked_unprobed" else "explicit_root_cut"
                check(boundary==expected,"different actual checked callable boundary/closure")
            elif kind in ("direct_function","direct_method"):
                check(boundary=="selected_owner_unavailable" and owner in pkg and pkg[owner]["status"]!="source_typechecked" and pkg[owner]["declarations"]==[],"different targetless selected owner refusal evidence")
            elif kind=="opaque_callable":
                check(boundary=="opaque_package" and owner and owner not in pkg,"different opaque callable owner boundary")
            elif kind in ("builtin","conversion"):
                check(boundary==("nested_closure" if depth else ""),"different builtin/conversion closure boundary")
            else: check(boundary==kind and bool(kind),"different unresolved dynamic callable boundary")
            counts[kind]=counts.get(kind,0)+1
            boundary_counts[boundary]=boundary_counts.get(boundary,0)+1
            if (a,z) in specific:
                wanted=specific[(a,z)]
                check(lr["closure_path"] and lr["closure_path"][-1]==process["id"] and (target==wanted and boundary=="nested_closure" if wanted else not target and kind not in ("direct_method","direct_function","opaque_callable","builtin","conversion")),"different exact original summary worker call/closure/cut")
                seen[(a,z)]={"site":s,"boundary":boundary,"lexical_closure_path":lr["closure_path"]}
        check(used==set(cutmap),"different complete direct cut roster")
        check(set(seen)==set(specific),"missing original processRange summary source sites")
        return {"complete":True,"status":focus["status"],"root":ROOT,"checked_signature":root["go_signature"],"lexical_closures":len(lex["closures"]),"lexical_calls":len(sites),"process_range":process,"checked_call_kind_counts":counts,"checked_boundary_counts":boundary_counts,"checked_direct_cuts":len(cutmap),"summary_worker_sites":list(seen.values()),"typed_capture_authority":False,"private_local_ir":False,"fragment_emission":False,"original_execution":False}
    def verified(checked,receipt,source,pins):
        actual=observe(checked,receipt,source,pins)
        if not actual["complete"]: return actual
        focus=checked["focused_source_calls"]
        i=next(i for i,x in enumerate(focus["sites"]) if x["site"]["go_start"]==44295)
        def refuse(edit,why):
            f=copy.deepcopy(focus);edit(f)
            try: observe(dict(checked,focused_source_calls=f),receipt,source,pins)
            except ns["ProbeError"] as exc:
                check(str(exc)==why,"different copied closure receipt refusal: "+str(exc));return True
            raise ns["ProbeError"]("copied closure receipt unexpectedly accepted")
        def swapped(f): f["sites"][i],f["sites"][i+1]=f["sites"][i+1],f["sites"][i]
        actual["receipt_controls"]={
          "closure_depth":refuse(lambda f:f["sites"][i]["site"].update(closure_depth=0),"different actual checked lexical closure ancestry"),
          "nested_boundary":refuse(lambda f:f["sites"][i].update(boundary="explicit_root_cut"),"different actual checked callable boundary/closure"),
          "ordered_nested_source":refuse(swapped,"different closure/source ordered call extent"),
          "wrong_target":refuse(lambda f:f["sites"][i]["site"].update(target="go.method/v1:treedb.dev/internal/valuelog#File.ReadLeafFrameValuePtrSummary"),"different actual direct typed cut" if not any(c["id"]=="go.method/v1:treedb.dev/internal/valuelog#File.ReadLeafFrameValuePtrSummary" for c in focus.get("cut_declarations",[])) else "different exact original summary worker call/closure/cut"),
          "source_only":refuse(lambda f:f.update(local_body_requested=True),"different source-only closure focus")}
        return actual
    return verified

def main():
    p=argparse.ArgumentParser()
    for key in ("source","compiler","go","out","parser","base","compiler-parent"): p.add_argument("--"+key,required=True)
    a=p.parse_args()
    source=Path(a.source);go=physical(Path(a.go));parser=physical(Path(a.parser))
    need(source.resolve(strict=True)==source and source.is_dir() and re.fullmatch(r"[0-9a-f]{40}",a.compiler_parent),"different source or compiler pin")
    lex,lex_bytes,raw,process=parse_lexical(parser,source,go)
    ns=definitions(Path(a.base),a.compiler_parent,lex,raw)
    ns["verified_focus"]=matcher(ns,lex,raw,process)
    sys.argv=[sys.argv[0],"--source",a.source,"--compiler",a.compiler,"--go",a.go,"--out",a.out]
    rc=ns["main"]()
    out=Path(a.out)
    if out.is_dir():
        with (out/"LEXICAL-CLOSURES.json").open("xb") as f:f.write(lex_bytes)
        print(json.dumps({"lexical_receipt_sha256":sha(lex_bytes),"lexical_receipt_bytes":len(lex_bytes),"lexical_closures":len(lex["closures"]),"lexical_calls":len(lex["calls"]),"typed_capture_authority":False,"original_execution":False},sort_keys=True))
    return rc
if __name__=="__main__": sys.exit(main())
