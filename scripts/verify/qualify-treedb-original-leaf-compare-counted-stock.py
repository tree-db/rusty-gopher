#!/usr/bin/env python3
"""Fresh original compareLeafKey after qualified generic counted/affine stock expansion; source only.
Use exact immutable prior selected-source setup helpers; independently pin this different original root and complete nineteen source sites, including checked BigEndian Uint64/Uint32 and bytes.Compare.
No ordinary startup, native application, Rust compilation or execution. Explicit private generated source only.
"""
import argparse
from collections import Counter
import importlib.util
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import zipfile

parent=Path(__file__).resolve(strict=True).parent
common_path=Path(os.environ["RG_EXACT_COMPARE_SOURCE_HELPERS"]).resolve(strict=True)/"scripts/verify/qualify-treedb-iterator-next-private-root-fragment.py"
common_bytes=common_path.read_bytes()
common_blob=hashlib.sha1(b"blob "+str(len(common_bytes)).encode()+b"\x00"+common_bytes).hexdigest()
if common_path.is_symlink() or common_blob!="e51245839cad8312baebcb104738ce9f920e5a03":raise ValueError("different exact previous selected-source helper bytes")
spec=importlib.util.spec_from_file_location("previous_exact_selected_source_helpers",common_path)
if spec is None or spec.loader is None:raise ValueError("missing exact selected source setup helper")
common=importlib.util.module_from_spec(spec);spec.loader.exec_module(common)
need,physical,sha,git,call,save,original_receipt,full_custody,stream_json,selected_package,verify_selected_local_tree,first_reject,bounded_json,verify_external_pins,verify_admission_package_files,verify_compact_checked_census,verified_refusal_census=(
    getattr(common,name) for name in ("need","physical","sha","git","call","save","original_receipt","full_custody","stream_json","selected_package","verify_selected_local_tree","first_reject","bounded_json","verify_external_pins","verify_admission_package_files","verify_compact_checked_census","verified_refusal_census"))
ProbeError=common.ProbeError
COMMAND,ADDITIONS=common.COMMAND,common.ADDITIONS
ORIGINAL="internal/node/leaf.go"
FILE_SHA="a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"
ORIGINAL_ID="go.func/v1:treedb.dev/internal/node#compareLeafKey"
DECL_START,DECL_END=939,3132
DECL_SHA="33c1c5cb3935771fa9059318b70a7554847783f14fc832f1f40c9d9159b34c7f"
BODY_SHA="1d105f4d848e55486e48b4aff703e3f9eaec428d845acc19aba94887f2128b69"
SITES=[
    (989,995,b"len(a)","builtin","","len"),
    (997,1003,b"len(b)","builtin","","len"),
    (1080,1110,b"binary.BigEndian.Uint64(a[:8])","opaque_callable","encoding/binary","Uint64"),
    (1120,1150,b"binary.BigEndian.Uint64(b[:8])","opaque_callable","encoding/binary","Uint64"),
    (1272,1317,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1329,1374,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1557,1589,b"binary.BigEndian.Uint64(a[8:16])","opaque_callable","encoding/binary","Uint64"),
    (1599,1631,b"binary.BigEndian.Uint64(b[8:16])","opaque_callable","encoding/binary","Uint64"),
    (1733,1778,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (1789,1834,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2027,2060,b"binary.BigEndian.Uint64(a[16:24])","opaque_callable","encoding/binary","Uint64"),
    (2071,2104,b"binary.BigEndian.Uint64(b[16:24])","opaque_callable","encoding/binary","Uint64"),
    (2192,2237,b"binary.BigEndian.Uint64(a[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2248,2293,b"binary.BigEndian.Uint64(b[minLen-8 : minLen])","opaque_callable","encoding/binary","Uint64"),
    (2465,2494,b"bytes.Compare(a[16:], b[16:])","opaque_callable","bytes","Compare"),
    (2525,2555,b"binary.BigEndian.Uint32(a[:4])","opaque_callable","encoding/binary","Uint32"),
    (2565,2595,b"binary.BigEndian.Uint32(b[:4])","opaque_callable","encoding/binary","Uint32"),
    (2695,2740,b"binary.BigEndian.Uint32(a[minLen-4 : minLen])","opaque_callable","encoding/binary","Uint32"),
    (2751,2796,b"binary.BigEndian.Uint32(b[minLen-4 : minLen])","opaque_callable","encoding/binary","Uint32"),
]

def independent_root(raw,decls,selection):
    need(len(raw)==82913 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and
         common.git_blob(raw)=="913593ff4c8dfe486f62f51879f3d9b9e090bce6","different actual selected original tree source")
    body=raw[DECL_START:DECL_END];row=decls.get(ORIGINAL_ID)
    need(sha(body)==DECL_SHA and sha(body[body.index(b"{"):])==BODY_SHA and row is not None and
         row["id"]==ORIGINAL_ID and row["go_file"]==ORIGINAL and row["go_sha256"]==FILE_SHA and row["go_start"]==DECL_START and row["go_end"]==DECL_END and
         row["declaration_sha256"]==DECL_SHA and row["body_sha256"]==BODY_SHA and row["go_signature"]=="func(a []byte, b []byte) int" and
         row["function"]=="compareLeafKey" and row["role"]=="function" and row["status"]=="source_checked_unprobed" and not row["generic"],
         "different independently pinned checked original compare declaration")
    need(all(raw[a:b]==part for a,b,part,_,_,_ in SITES),"different exact original complete stock/builtin call text")
    return row

def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls") and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented actual local body")
        return "original_leaf_compare_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_direct_static_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and not focus.get("local_body"),
            "incomplete focus invented checked original local IR")
        return "original_leaf_compare_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False}

def verify_graph_free_controls():
    checked={"diagnostic_roster_complete":False,"failure":"checked source refused"}
    outcome,row=graph_free_boundary(checked,None,None)
    need(outcome=="original_leaf_compare_checked_source_refused" and row["complete"] is False,"different graph-free checked refusal classification")
    checked={"diagnostic_roster_complete":True}
    focus={"complete_direct_static_census":False,"status":"root_unavailable","failure":"root unavailable","bodies":[],"sites":[]}
    outcome,row=graph_free_boundary(checked,focus,None)
    need(outcome=="original_leaf_compare_focus_refused" and row["complete"] is False,"different graph-free focus refusal classification")
    for bad_checked,bad_focus in (
        ({"diagnostic_roster_complete":False,"failure":"checked source refused","focused_source_calls":{}},focus),
        (checked,{**focus,"bodies":[{"forged":True}]}),
        (checked,{**focus,"sites":[{"forged":True}]}),
        (checked,{**focus,"local_body":{"forged":True}}),
    ):
        try:
            graph_free_boundary(bad_checked,bad_focus,None)
        except (ProbeError,ValueError):
            continue
        raise ValueError("graph-free refusal accepted phantom checked source authority")


def measure_counted_stock(local, raw):
    """Join the independently pinned actual source spans to serialized
    live-verified IR and the exact private receipt, not a runtime oracle."""
    def span(row):
        need(isinstance(row,dict) and row.get("known") is True and
             type(row.get("go_start")) is int and type(row.get("go_end")) is int and
             DECL_START<=row["go_start"]<row["go_end"]<=DECL_END,
             "different actual retained compare source span")
        return row["go_start"],row["go_end"]
    def keyed(rows,fn):
        out={fn(r):r for r in rows}
        need(len(out)==len(rows),"duplicate actual compare physical/source identity")
        return out
    stock=local["scalar_stock"]
    need(stock["read_only"] is True and stock["startup_authority"] is False and stock["emission_authority"] is False,
         "different actual private scalar stock authority")
    op=keyed(local["instruction_rows"],lambda r:(r["block"],r["index"]))
    values=keyed(local["value_rows"],lambda r:r["id"])
    places=keyed(local["place_rows"],lambda r:r["id"])
    producers=keyed([{"value":v,"op":r} for r in op.values() for v in r["results"]],lambda r:r["value"])
    need(set(producers)==set(values),"different actual complete compare SSA producer roster")
    branch=keyed(local["branches"],lambda r:r["block"])
    jumps=keyed(local["jumps"],lambda r:r["block"])
    formals=local["formal_rows"]
    need(len(formals)==2 and [r["name"] for r in formals]==["a","b"] and all(r["type"] in ("[]byte","[]uint8") and r["symbol"]>0 for r in formals),
         "different actual compare byte descriptor formals")
    source_calls={(a,b):(part,name) for a,b,part,kind,_,name in SITES if kind=="opaque_callable"}
    calls=keyed(stock["calls"],lambda r:span(r["source"]))
    need(set(calls)==set(source_calls) and len(calls)==17,"different actual scalar stock source span roster")
    by_value={}
    for key, row in calls.items():
        _,name=source_calls[key]
        ins=op[row["block"],row["instruction"]]
        need(ins["op"]=="call" and span(ins["span"])==key and ins["inputs"]==row["inputs"] and
             ins["results"]==[row["result"]] and row["result"] in values and
             len(row["inputs"])==(2 if name=="Compare" else 1) and
             row.get("guarded_width",0)==({"Uint64":8,"Uint32":4,"Compare":0}[name]),
             "different actual original scalar stock physical call")
        if name=="Compare":
            need(ins.get("symbol")==row["symbol"] and ins.get("instance")==row["instance"] and not ins.get("callee"),
                 "different direct lexical stock callable")
        else:
            recv=producers[row["receiver_value"]]["op"];ref=producers[row["callable"]]["op"]
            need(ref["op"]=="method_ref" and ref.get("symbol")==row["symbol"] and
                 ref["inputs"]==[row["receiver_value"]] and recv["op"]=="load" and recv["places"]==[row["receiver_place"]] and
                 ins.get("callee")==row["callable"] and recv["block"]==ref["block"]==ins["block"] and recv["index"]<ref["index"]<ins["index"],
                 "different actual endian receiver/call preparation")
        for v in row["inputs"]:
            need(v not in by_value and v in values,"duplicate/missing actual stock sampled argument")
            by_value[v]=key
    want_views={}
    for key,(part,name) in source_calls.items():
        for match in re.finditer(rb"[ab]\[[^\]]+\]",part):
            extent=(key[0]+match.start(),key[0]+match.end())
            need(extent not in want_views and raw[extent[0]:extent[1]]==match.group(),"different original affine byte window extent")
            want_views[extent]=key
    affine=stock["affine"]
    need(len(affine["length_symbols"])==2 and len(set(affine["length_symbols"]+[affine["min_symbol"]]))==3 and
         all(i>0 for i in affine["length_symbols"]+[affine["min_symbol"]]) and
         branch[affine["min_branch"]]["targets"][0]==affine["min_true"] and affine["min_join"]>0,
         "different actual checked minimum-length branch/slots")
    views=keyed(affine["views"],lambda r:span(r["source"]))
    need(set(views)==set(want_views) and len(views)==18 and set(by_value)=={v["result"] for v in views.values()},
         "different actual complete affine stock view/call census")
    for key,v in views.items():
        ins=op[v["block"],v["instruction"]]
        guard=branch[v["guard_branch"]]
        need(ins["op"]=="slice_view" and span(ins["span"])==key and ins["inputs"]==v["inputs"] and
             ins["results"]==[v["result"]] and ins["bound_mask"]==v["bound_mask"] and 0<v["bound_mask"]<=3 and
             v["base"]==v["inputs"][0] and by_value[v["result"]]==want_views[key] and
             values[v["result"]]["type"] in ("[]byte","[]uint8") and v["required_min"]>0 and
             v["guard_edge"] in (0,1) and guard["targets"][v["guard_edge"]]==v["guard_target"],
             "different actual affine instruction/ordered guarded stock consumer")
    counted=stock["counted"]
    loop_text=b"for i := 0; i < minLen; i++ {\n\t\tif a[i] != b[i] {\n\t\t\tif a[i] < b[i] {\n\t\t\t\treturn -1\n\t\t\t}\n\t\t\treturn 1\n\t\t}\n\t}"
    body=raw[DECL_START:DECL_END]
    need(body.count(loop_text)==1,"different exact original counted source extent")
    start=DECL_START+body.index(loop_text);loop=(start,start+len(loop_text))
    edge=[counted[k] for k in ("entry","header","body","post","done")]
    need(all(type(i) is int and i>0 for i in edge) and len(set(edge))==5 and
         counted["index_symbol"]>0 and counted["index_symbol"] not in {r["symbol"] for r in formals} and
         counted["fresh_iteration_slot"] is True and
         span(branch[counted["header"]]["span"])==loop and branch[counted["header"]]["targets"]==[counted["body"],counted["done"]] and
         all(jumps[counted[k]]["target"]==counted["header"] and span(jumps[counted[k]]["span"])==loop for k in ("entry","post")),
         "different actual original counted branch/backedge/slot")
    pred=producers[branch[counted["header"]]["inputs"][0]]["op"]
    need(pred["op"]=="binary" and pred["token"]=="<" and raw[slice(*span(pred["span"]))]==b"i < minLen",
         "different actual counted header condition")
    want_reads={(start+m.start(),start+m.end()) for m in re.finditer(rb"[ab]\[i\]",loop_text)}
    reads=keyed(counted["reads"],lambda r:span(r["source"]))
    need(set(reads)==want_reads and len(reads)==4,"different actual original counted indexed byte rows")
    consumers={}
    for key,r in sorted(reads.items()):
        ins=op[r["block"],r["instruction"]];pl=places[r["place"]]
        need(ins["op"]=="load" and span(ins["span"])==key and ins["results"]==[r["result"]] and ins["places"]==[r["place"]] and
             pl["kind"]=="index" and span(pl["span"])==key and pl["base"]==r["base"] and pl["index"]==r["index"] and
             pl["type"] in ("byte","uint8") and values[r["result"]]["type"] in ("byte","uint8"),
             "different original indexed physical source place/load")
        base=producers[r["base"]]["op"];idx=producers[r["index"]]["op"]
        need(base["op"]==idx["op"]=="load" and span(base["span"])==(key[0],key[0]+1) and
             span(idx["span"])==(key[0]+2,key[0]+3) and places[idx["places"][0]]["symbol"]==counted["index_symbol"] and
             places[base["places"][0]]["symbol"]==formals[0 if raw[key[0]:key[0]+1]==b"a" else 1]["symbol"] and
             base["block"]==idx["block"]==ins["block"] and base["index"]<idx["index"]<ins["index"],
             "different actual ordered immutable byte/induction samples")
        consumers.setdefault(r["consumer"],[]).append(r["result"])
    need(len(consumers)==2,"different exact original two indexed comparison consumers")
    for consumer,args in consumers.items():
        c=producers[consumer]["op"];text=raw[slice(*span(c["span"]))]
        need(c["op"]=="binary" and c["inputs"]==args and
             (text,c["token"]) in ((b"a[i] != b[i]","!="),(b"a[i] < b[i]","<")),
             "different original source/physical indexed comparison token")
    need(local["operations"].get("method_ref")==16 and local["operations"].get("slice_view")==18,
         "different actual exact stock preparation operation count")
    return {"stock_calls":len(calls),"affine_views":len(views),"counted_reads":len(reads),
            "counted_edge":edge,"fresh_iteration_slot":counted["fresh_iteration_slot"]}

def measured_fragment_assets(local, row):
    need(row["physical"]==local["scalar_stock"] and row["root"]==ORIGINAL_ID and row["status"]=="fragment_rendered" and
         row["startup_authority"] is False and row["application_authority"] is False and
         isinstance(row["rust_symbol"],str) and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",row["rust_symbol"]),
         "different actual private scalar fragment source/physical authority")
    need(len(row["params"])==2 and all(x["go_type"] in ("[]byte","[]uint8") and x["rust_type"]=="crate::go_memory::Slice<u8>" for x in row["params"]) and
         len(row["results"])==1 and row["results"][0]["go_type"]=="int" and row["results"][0]["rust_type"]=="i64",
         "different actual original comparator private ABI")
    source=row["rust_fragment"].encode();types_source=row["rust_types"].encode()
    need(0<len(source)<=128<<10 and 0<len(types_source)<=128<<10 and sha(source)==row["rust_sha256"] and
         sha(types_source)==row["rust_types_sha256"] and source.startswith(("pub fn "+row["rust_symbol"]+"(").encode()),
         "different exact generated source and type module pins")
    assets=keyed_fragment_runtime(row)
    return {"root.rs":source,"go_memory_types.rs":types_source},assets

ENDIAN_STOCK_PINS={
    "binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
    "native_endian_big.go":"cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8",
    "native_endian_little.go":"b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f",
    "varint.go":"8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726",
}

def keyed_fragment_runtime(row):
    pins={x["path"]:x["sha256"] for x in row["runtime_assets"]}
    actual={x["path"]:x for x in row["runtime_sources"]}
    need(len(pins)==len(row["runtime_assets"])==len(row["runtime_sources"])==len(actual) and set(pins)==set(actual) and
         set(pins) in ({"go_memory.rs","go_callable.rs"},{"go_memory.rs","go_callable.rs","typed_ir_runtime.rs"}) and
         all(sha(x["source"].encode())==x["sha256"]==pins[path] for path,x in actual.items()),
         "different actual closed private runtime source pins")
    need(row["stock_source_sha256"]==ENDIAN_STOCK_PINS,
         "different canonical selected stock source pins")
    return pins

def observe_compare(diagnostics,reject,selection,receipt,report,source):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest;report["compiler_stage"]=typed.get("stage")
    need(typed["schema"]=="go2rust-typed-ir-diagnostics/v1" and typed["status"]=="failed" and typed["scope"]=="selected" and
        typed["normal_failure"]==reject and typed["stage"]=="source" and reject["code"]=="typed-ir-source" and
        typed.get("archived_source_input") is None and typed["graph_state"]=="not_built" and typed["functions"]==[] and typed["override_candidates"]==[],
        "nonqualifying actual source-only private-root observation")
    admission=typed["archive_source_admission"]
    need(admission["schema"]=="go2rust-archive-source-admission/v1" and admission["source_preflight_complete"] is True and
        admission["normal_failure"]==reject["detail"] and admission["archive_module_limit"]==24 and
        admission["diagnostic_census_only"] is True and admission["diagnostic_focus"]==ORIGINAL_ID and
        admission["diagnostic_local_body"] is True and admission["diagnostic_local_fragment"] is True and
        not admission.get("diagnostic_focus_cuts_only") and not admission.get("diagnostic_focus_cut_local_ir") and
        not admission.get("diagnostic_focus_cut_fragment") and admission["typecheck_started"] is False and
        admission["selected_package_rows"]==selection["package_count"] and admission["external_module_pins"]==selection["external_module_count"] and
        admission["external_package_rows"]==selection["external_package_rows"],"different actual selected source preflight profile")
    verify_external_pins(admission["selected_source_input"],selection,receipt,diagnostic=True)
    modules,packages=admission["modules"],admission["packages"]
    verify_admission_package_files(packages,selection)
    need([r["package"] for r in packages]==sorted(r["import"] for r in selection["roster"] if not r["standard"]) and
        [(r["path"],r["version"],r["language"]) for r in modules]==[(p["Path"],p["Version"],p["Language"]) for p in selection["external_pins"]],
        "different actual source preflight owner roster")
    for row in modules:
        need(row["status"] in ("refused","manifest_authenticated"),"unknown actual module admission status")
        if row["status"]=="manifest_authenticated":
            pin=next(x for x in selection["external_pins"] if x["Path"]==row["path"]);manifest=row.get("manifest") or {}
            need(row.get("archive_h1")==pin["Sum"] and row.get("go_mod_sha256") and manifest.get("sha256")==row["go_mod_sha256"] and manifest.get("language")==pin["Language"],"different actual authenticated module receipt")
    need(all(r["status"] in ("blocked_by_module","refused","source_preflight_checked") for r in packages),"different actual package admission status")
    verified_refusal_census(modules,packages)
    first=next((r for r in modules if r["status"]=="refused"),None)
    if first is None:first=next((r for r in packages if r["status"]=="refused"),None)
    if first is None:
        need(reject["detail"]=="explicit focused local fragment report-only observation; normal source preflight complete" and all(r["status"]=="manifest_authenticated" for r in modules) and all(r["status"]=="source_preflight_checked" for r in packages),"different clean explicit source-only stop")
    else:need(first is not None and first["failure"]==reject["detail"],"different actual first ordered preflight refusal")
    checked=admission["diagnostic_checked_source"]
    rows=verify_compact_checked_census(checked,selection)
    report["checked_source"]={"packages":checked.get("typechecked_packages",0),"declarations":checked.get("checked_declarations",0),
        "complete":checked["diagnostic_roster_complete"],"root":None}
    if not checked["diagnostic_roster_complete"]:
        outcome,report["focus"]=graph_free_boundary(checked,None,None)
        return outcome
    decls={}
    for pkg in rows:
        for row in pkg.get("declarations",[]):
            need(row["id"] not in decls,"duplicate actual checked declaration")
            decls[row["id"]]=row
    raw=physical(source/ORIGINAL).read_bytes()
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["local_body_requested"] is True and focus["local_fragment_requested"] is True and not focus.get("root_cuts_only") and not focus.get("root_cut_local_ir_requested") and
         not focus.get("root_cut_fragment_requested"),"different exact actual receiverless local body source route")
    root=None
    if ORIGINAL_ID in decls:
        root=independent_root(raw,decls,selection)
        report["checked_source"]["root"]=root
    boundary=graph_free_boundary(checked,focus,root)
    if boundary is not None:
        outcome,report["focus"]=boundary;return outcome
    need(root is not None and focus["status"]=="complete_static_census" and focus["bodies"]==[root] and len(focus["sites"])==len(SITES)==19 and
         not focus.get("cut_declarations") and 0<focus["visited_nodes"]<=4096,
         "different complete actual direct checked receiverless source census")
    endian=[]
    for row,(a,b,part,kind,pkg,name) in zip(focus["sites"],SITES):
        site=row["site"]
        need(site["owner"]==ORIGINAL_ID and site["kind"]==kind and site["invocation"]=="call" and site["go_file"]==ORIGINAL and
             site["go_start"]==a and site["go_end"]==b and site["go_sha256"]==FILE_SHA and site["call_sha256"]==sha(part) and
             site["target_name"]==name and site.get("target_package","")==pkg and not site.get("target") and not site.get("generic") and not site.get("closure_depth"),
             "different complete actual checked compare source call identity")
        if kind=="builtin":
            need(not row.get("boundary") and not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"different ordinary len source boundary")
        else:
            need(row["boundary"]=="opaque_package","different explicit opaque stock boundary")
            if pkg=="encoding/binary":
                need(site["receiver"]=="encoding/binary.bigEndian" and site["selection"]==[6 if name=="Uint64" else 3] and not site.get("selection_indirect"),
                     "different checked canonical endian selection source")
                endian.append(name)
            else:need(not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"different direct bytes.Compare source")
    need(Counter(endian)=={"Uint64":12,"Uint32":4},"different actual same checked endian method selection")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":focus["sites"]}
    local=focus["local_body"]
    need(local["schema"]=="go2rust-archive-diagnostic-focused-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
         local["startup_expanded"] is False and local["emission_authority"] is False and isinstance(local.get("fragment"),dict),
         "different actual receiverless local structural authority")
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and
             all(local.get(k,0)==0 for k in ("blocks","instructions","values","places")) and
             all(not local.get(k) for k in ("operations","calls","formal_rows","value_rows","place_rows","instruction_rows","returns")) and local["fragment"]["status"]=="blocked_by_local_ir",
             "refused local root invented physical rows")
        return "original_leaf_compare_local_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and all(type(local[k]) is int and 0<local[k] for k in ("blocks","instructions","values","places")) and
         len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
         Counter(r["op"] for r in local["instruction_rows"])==local["operations"] ,
         "different complete actual verified receiverless local structural receipt")
    report["local_ir"]={k:local[k] for k in ("blocks","instructions","values","places","operations")}
    # A positive structure is a measured local root, not independent
    # emitted semantics. This fresh attempt records precise first
    # compiler boundary or retained actual source; any new stock
    # admission must be qualified before runtime or authority claims.
    calls=local["calls"];opaque=[r["site"] for r in focus["sites"] if r.get("boundary")=="opaque_package"]
    physical_calls=local["scalar_stock"]["calls"]
    need(len(calls)<=64 and len(physical_calls)<=64,"different bounded actual scalar call diagnostic roster")
    # Local call rows follow the verified block/instruction traversal,
    # whereas the independent focus rows follow source AST order.
    # Keep both actual order and exact source identity, not a positional
    # lexical zip and not an order-free comparison of physical rows.
    def source_key(site):
        return site["go_start"],site["go_end"]
    def physical_key(row):
        return source_key(row["source"])
    report["local_ir"]["actual_call_order"]=[{"source":list(source_key(row["site"])),
        "name":row["site"]["target_name"],"instance":row.get("instance",0),
        "type_arg_count":len(row.get("type_args",[]))} for row in calls]
    report["local_ir"]["actual_physical_call_order"]=[{"source":list(physical_key(row)),
        "instance":row.get("instance",0),"block":row["block"],"instruction":row["instruction"]} for row in physical_calls]
    # A bounded source/physical receipt may be retained as observed
    # metadata if a subsequent independent source join refuses. No raw
    # generated source is exported on a witness failure.
    observed=local["scalar_stock"]
    need(len(observed.get("affine",{}).get("views",[]))<=64 and len(observed.get("counted",{}).get("reads",[]))<=32,
         "different bounded actual affine/counted diagnostic roster")
    report["local_ir"]["observed_affine"]=observed.get("affine")
    report["local_ir"]["observed_counted"]=observed.get("counted")
    source_by_key={source_key(site):site for site in opaque}
    actual_by_key={source_key(row["site"]):row for row in calls}
    physical_by_key={physical_key(row):row for row in physical_calls}
    orders=[(r["block"],r["instruction"]) for r in physical_calls]
    need(len(calls)==len(opaque)==len(physical_calls)==len(source_by_key)==len(actual_by_key)==len(physical_by_key)==17 and
         set(source_by_key)==set(actual_by_key)==set(physical_by_key) and len(set(orders))==17 and orders==sorted(orders) and
         [source_key(row["site"]) for row in calls]==[physical_key(row) for row in physical_calls] and
         all(row["site"]==source_by_key[key] and type(row.get("instance")) is int and row["instance"]>0 and
             row["instance"]==physical_by_key[key]["instance"] and not row.get("type_args") for key,row in actual_by_key.items()),
         "different independently retained stock physical call site roster")
    for row in calls:
        inputs=row["input_types"];results=row["result_types"]
        need((len(inputs)==1 and all(x in ("[]byte","[]uint8") for x in inputs) and results==[{"Uint64":"uint64","Uint32":"uint32"}[row["site"]["target_name"]]]) if row["site"]["target_name"] in ("Uint64","Uint32") else
             (len(inputs)==2 and all(x in ("[]byte","[]uint8") for x in inputs) and results==["int"]),
             "different actual checked compare stock call input/result shape")
    report["local_ir"]["calls"]=calls
    report["local_ir"]["counted_stock"]=measure_counted_stock(local,raw)
    fragment=local["fragment"];report["fragment"]={"status":fragment["status"],"failure":fragment.get("failure")}
    if fragment["status"]=="refused":
        need(isinstance(fragment.get("failure"),str) and fragment["failure"],"different exact measured private fragment refusal")
        return "original_leaf_compare_private_fragment_refused"
    need(fragment["status"]=="fragment_rendered" and not fragment.get("failure"),"different actual retained emitted fragment state")
    receipts=[(name,row) for name,row in fragment.items() if name.endswith("receipt") and isinstance(row,dict)]
    need(len(receipts)==1,"different actual single private source receipt")
    name,row=receipts[0];rust=row.get("rust_fragment")
    need(name=="scalar_stock_receipt","different actual qualified scalar stock fragment kind")
    files,assets=measured_fragment_assets(local,row)
    need(isinstance(rust,str) and 0<len(rust.encode())<=128<<10 and sha(rust.encode())==row.get("rust_sha256"),"different actual emitted private source digest")
    report["fragment"].update({"receipt_kind":name,"rust_sha256":row["rust_sha256"],"rust_symbol":row.get("rust_symbol"),"source_receipt_present":True,
        "files":{path:{"bytes":len(data),"sha256":sha(data)} for path,data in files.items()},"runtime_source_pins":assets})
    return "original_leaf_compare_private_fragment_observed"

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True)
    parser.add_argument("--compiler", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    source = physical(Path(args.source), directory=True)
    compiler = physical(Path(args.compiler))
    go = physical(Path(args.go))
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
         not out.exists() and not out.is_relative_to(source), "output must be fresh, physical, and outside original checkout")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-leaf-compare-counted-stock/v1",
              "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        verify_graph_free_controls()
        receipt = original_receipt(source)
        need(git(source, "status", "--porcelain=v1", "--untracked-files=all") == b"", "original not initially clean")
        report["original"] = receipt
        report["reachability_additions"] = {path:sha(raw) for path,raw in ADDITIONS.items()}
        need(not (source / COMMAND).exists() and
             not (source / COMMAND).parent.exists(), "reachability paths not fresh")
        (source / COMMAND).parent.mkdir(mode=0o700)
        for path,data in ADDITIONS.items():
            with (source / path).open("xb") as handle:
                handle.write(data)
        full_custody(source, receipt)
        for name in ("home", "gopath", "gocache", "gomodcache", "tmp"):
            (out / name).mkdir(mode=0o700)
        env = {
            "PATH": os.environ["PATH"],
            "HOME": str(out / "home"), "GOPATH": str(out / "gopath"),
            "GOCACHE": str(out / "gocache"), "GOMODCACHE": str(out / "gomodcache"),
            "TMPDIR": str(out / "tmp"), "GOTMPDIR": str(out / "tmp"),
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
            "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
            "GOTOOLCHAIN": "local", "GOTELEMETRY": "off",
            "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
            "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": "",
            "LC_ALL": "C", "TZ": "UTC",
        }
        actual_root=call([go,"env","GOROOT"],source,env,120)
        need(actual_root.returncode==0 and actual_root.stdout.strip() and not actual_root.stderr,"actual pinned Go root unavailable")
        stock_root=Path(actual_root.stdout.strip().decode()).resolve(strict=True)
        need((stock_root/"bin/go").resolve(strict=True)==go,"different actual selected stock Go toolchain")
        chosen_go = shutil.which("go", path=env["PATH"])
        need(chosen_go is not None and Path(chosen_go).resolve(strict=True) == go, "compiler Go path differs from checked tool")
        keys = ["GOVERSION", "GOOS", "GOARCH", "GOAMD64", "CGO_ENABLED", "GOTOOLCHAIN",
                "GOPROXY", "GOSUMDB", "GOWORK", "GOENV"]
        version = call([go, "env", "-json", *keys], source, env, 120)
        report["profile_command"] = save(version, out, "profile")
        need(version.returncode == 0, "actual Go profile unavailable")
        profile = json.loads(version.stdout)
        # Go 1.26.3 envcmd reports cfg.EnvFile() as an empty path when
        # the process GOENV is explicitly off; the launch env above stays off.
        expected_profile = {"GOVERSION": "go1.26.3", "GOOS": "linux", "GOARCH": "amd64",
                            "GOAMD64": "v1", "CGO_ENABLED": "0", "GOTOOLCHAIN": "local",
                            "GOPROXY": "off", "GOSUMDB": "off", "GOWORK": "off", "GOENV": ""}
        need(isinstance(profile, dict), "different actual profile JSON shape")
        # Measurement-only: preserve strict equality and the exact
        # requested configuration. Expose only the fixed public profile
        # fields; never print an unexpected path, URL, or other value.
        def public_profile_value(key, value):
            if value is None:
                return None
            if key in {"GOPROXY", "GOSUMDB", "GOWORK", "GOENV"}:
                return value if value in ("", "off") else "<non-off-value>"
            if not isinstance(value, str) or not re.fullmatch(r"[A-Za-z0-9_.+-]{0,40}", value):
                return "<noncanonical-value>"
            return value
        observed = {key: public_profile_value(key, profile.get(key)) for key in expected_profile}
        report["profile_observed"] = observed
        report["profile_expected"] = expected_profile
        report["profile_unexpected_key_count"] = len(set(profile) - set(expected_profile))
        need(profile == expected_profile, "different actual ordinary cache-only profile: " +
             json.dumps({"expected": expected_profile, "observed": observed,
                         "unexpected_key_count": report["profile_unexpected_key_count"]}, sort_keys=True))
        report["profile"] = profile
        # The compiler always keeps its cache-only policy. Only this
        # separately authorized setup obtains pinned module source from
        # the ordinary public Go proxy/checksum service, no direct VCS.
        setup = dict(env, GOPROXY="https://proxy.golang.org", GOSUMDB="sum.golang.org")
        downloaded = call([go, "mod", "download", "-json"], source, setup, 900)
        report["cache_setup"] = save(downloaded, out, "cache")
        full_custody(source, receipt)
        if downloaded.returncode != 0:
            # A failed setup has no verified pinned checksum receipt. Never
            # classify it as an ordinary checked-source blocker, regardless
            # of the text of a downloader or checksum error.
            reason = downloaded.stderr.decode(errors="replace")
            if not reason:
                try:
                    reason = next((row["Error"] for row in stream_json(downloaded.stdout) if row.get("Error")), "")
                except (ProbeError, ValueError, UnicodeDecodeError):
                    reason = downloaded.stdout.decode(errors="replace")
            report["cache_setup_failure_detail"] = reason
            raise ProbeError("module cache setup failed before verified pinned checksum receipts")
        pins = {tuple(line.split()) for line in (source / "go.sum").read_text().splitlines()}
        need(all(len(pin) == 3 for pin in pins), "invalid pinned Go checksum rows")
        cache_rows = []
        for row in stream_json(downloaded.stdout):
            path, version = row.get("Path"), row.get("Version")
            need(isinstance(path, str) and isinstance(version, str) and not row.get("Error"),
                 "invalid actual module cache receipt")
            for file_key, sum_key, pinned_version in (
                ("Zip", "Sum", version), ("GoMod", "GoModSum", version + "/go.mod")
            ):
                digest = row.get(sum_key)
                if row.get(file_key) or digest:
                    need(isinstance(digest, str) and (path, pinned_version, digest) in pins,
                         f"downloaded module receipt is absent from pinned go.sum: {path}@{pinned_version}")
            zip_relative = None
            if row.get("Zip"):
                cache = physical(Path(env["GOMODCACHE"]), directory=True)
                selected_zip = physical(Path(row["Zip"]))
                need(selected_zip.is_relative_to(cache), "downloaded pinned ZIP outside selected private cache")
                zip_relative = selected_zip.relative_to(cache).as_posix()
            cache_rows.append({"path": path, "version": version, "zip_relative": zip_relative,
                               "sum": row.get("Sum", ""), "go_mod_sum": row.get("GoModSum", "")})
        report["cache_modules"] = cache_rows
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-iterator-next-source-probe"],
                      source, env, 900)
        report["go_list"] = save(listed, out, "go-list")
        full_custody(source, receipt)
        if listed.returncode != 0:
            report["outcome"] = "go_list_blocked"
            report["first_reason"] = listed.stderr.decode(errors="replace")
            return exit_code
        report["selection"] = selected_package(stream_json(listed.stdout), source)
        report["selected_local_tree"] = verify_selected_local_tree(source, report["selection"]["local_source_pins"])
        project, diagnostics = out / "generated", out / "diagnostics.json"
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-iterator-next-source-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-local-body", "--archive-admission-local-fragment", "--rust-source-map"], source, env, 1200)
        report["compiler"] = save(translated, out, "translate")
        full_custody(source, receipt)
        need(verify_selected_local_tree(source, report["selection"]["local_source_pins"]) == report["selected_local_tree"],
             "selected local pinned source roster changed during compiler observation")
        reject=first_reject(translated);report["first_reject"]=reject
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),
            "unexpected actual source-only private root attempt or partial ordinary output")
        report["outcome"]=observe_compare(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        if report["outcome"]=="original_leaf_compare_private_fragment_observed":
            need(all(sha(physical(stock_root/"src"/"encoding"/"binary"/name).read_bytes())==pin for name,pin in ENDIAN_STOCK_PINS.items()),
                 "different independently measured selected SDK endian source bytes")
            report["fragment"]["measured_endian_stock_source_pins"]=ENDIAN_STOCK_PINS
            exact_diagnostics=physical(diagnostics).read_bytes()
            need(sha(exact_diagnostics)==report["diagnostics_sha256"],"actual diagnostic bytes changed before explicit retention")
            verified=json.loads(exact_diagnostics)["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
            files,assets=measured_fragment_assets(verified,verified["fragment"]["scalar_stock_receipt"])
            need({path:{"bytes":len(data),"sha256":sha(data)} for path,data in files.items()}==report["fragment"]["files"] and
                 assets==report["fragment"]["runtime_source_pins"],"generated source receipt changed before explicit retention")
            for path,data in files.items():
                (out/path).write_bytes(data)
            (out/"fragment-pins.json").write_text(json.dumps(report["fragment"],sort_keys=True,indent=2)+"\n")
        return int(report["outcome"] not in ("original_leaf_compare_private_fragment_observed","original_leaf_compare_local_ir_refused","original_leaf_compare_private_fragment_refused"))
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
