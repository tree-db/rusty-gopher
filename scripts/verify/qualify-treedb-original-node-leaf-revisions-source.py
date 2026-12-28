#!/usr/bin/env python3
"""Fresh actual original Node.leafEntryRevisions private direct scalar-return cut source/local IR diagnostic.
Use exact immutable selected-source setup and the original direct field return.
Record the first actual source/local/fragment boundary; no native/Rust execution.
"""
import argparse
from collections import Counter
import types
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import zipfile

helper_root=Path(os.environ["RG_EXACT_NODE_COUNT_SOURCE_HELPERS"]).resolve(strict=True)
common_path=helper_root/"scripts/verify/qualify-treedb-iterator-next-private-root-fragment.py"
common_bytes=common_path.read_bytes()
common_blob=hashlib.sha1(b"blob "+str(len(common_bytes)).encode()+b"\x00"+common_bytes).hexdigest()
if common_path.is_symlink() or common_path.resolve(strict=True)!=common_path or common_blob!="e51245839cad8312baebcb104738ce9f920e5a03":raise ValueError("different exact previous selected-source helper bytes")
# The pinned source-only helper has only standard Python imports. Execute
# the authenticated snapshot directly rather than a loader/cache reread.
common=types.ModuleType("previous_exact_selected_source_helpers")
common.__file__=str(common_path)
exec(compile(common_bytes,str(common_path),"exec"),vars(common))
need,physical,sha,git,call,save,original_receipt,full_custody,stream_json,selected_package,verify_selected_local_tree,first_reject,bounded_json,verify_external_pins,verify_admission_package_files,verify_compact_checked_census,verified_refusal_census=(
    getattr(common,name) for name in ("need","physical","sha","git","call","save","original_receipt","full_custody","stream_json","selected_package","verify_selected_local_tree","first_reject","bounded_json","verify_external_pins","verify_admission_package_files","verify_compact_checked_census","verified_refusal_census"))
ProbeError=common.ProbeError
COMMAND,ADDITIONS=common.COMMAND,common.ADDITIONS
ORIGINAL="internal/node/node.go"
FILE_SHA="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"
ORIGINAL_ID="go.method/v1:treedb.dev/internal/node#Node.leafEntryRevisions"
CUT_ID="go.method/v1:treedb.dev/internal/node#Node.rawFlags"
def exactly_source(raw,page,decls,selection):
    need(len(raw)==17532 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and common.git_blob(raw)=="19d2e66ed14bf807759a152419c17c4abf7fd0e1" and
        len(page)==11054 and common.git_blob(page)=="fa4c8cffe1867a3d27013114be62233a4c87cce7" and
        sha(page)==selection["local_source_pins"]["engine/page/page.go"] and
        page.count(b"PageTypeLeaf     PageType = 0x04")==1 and raw.count(b"leafEntryRevisionFlag        uint16 = 0x0040")==1,
        "different exact selected original Node/PageType checked source")
    expected={
        ORIGINAL_ID:(8216,8361,b"func (n *Node) leafEntryRevisions() bool {\n\tif n.ptype != page.PageTypeLeaf {\n\t\treturn false\n\t}\n\treturn n.rawFlags()&leafEntryRevisionFlag != 0\n}","leafEntryRevisions","func() bool","method"),
        CUT_ID:(7225,7293,b"func (n *Node) rawFlags() uint16 {\n\treturn getUint16At(n.data, 12)\n}","rawFlags","func() uint16","method")}
    exact={}
    for ident,(start,end,text,name,signature,role) in expected.items():
        row=decls.get(ident)
        need(raw[start:end]==text and row is not None and row["id"]==ident and row["go_file"]==ORIGINAL and
            row["go_sha256"]==FILE_SHA and row["go_start"]==start and row["go_end"]==end and row["declaration_sha256"]==sha(text) and
            row["body_sha256"]==sha(text[text.index(b"{"):]) and row["function"]==name and row["go_signature"]==signature and
            row["role"]==role and row["status"]=="source_checked_unprobed" and not row["generic"],"different exact source root/cut declaration "+name)
        exact[ident]=row
    return exact
def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls") and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented focus")
        return "original_node_leaf_revisions_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_root_cut_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and focus.get("cut_declarations",[])==[] and not focus.get("root_cut_local_ir"),
            "incomplete focus invented root graph")
        return "original_node_leaf_revisions_root_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False}
    return None
def verify_graph_free_controls():
    need(graph_free_boundary({"diagnostic_roster_complete":False,"failure":"neutral"},None,None)[0]=="original_node_leaf_revisions_checked_source_refused","different checked refusal control")
    focus={"status":"root_unavailable","failure":"neutral","bodies":[],"sites":[]}
    need(graph_free_boundary({"diagnostic_roster_complete":True},focus,None)[0]=="original_node_leaf_revisions_root_focus_refused","different focus refusal control")
    try:graph_free_boundary({"diagnostic_roster_complete":True},dict(focus,bodies=[{}]),None)
    except ProbeError:pass
    else:raise ProbeError("accepted invented root on copied source refusal")

def exact_guarded_bool_ir(local,site,cut):
    span=lambda start,end:{"known":True,"go_start":start,"go_end":end}
    need(1<=local["blocks"]<=8 and 0<local["instructions"]<=32 and 0<local["values"]<=32 and 0<local["places"]<=16 and
        len(local["calls"])==len(local["fields"])==len(local["formal_rows"])==1 and len(local["returns"])==2 and
        all(not local.get(k) for k in ("slice_element_alias","read_indexes","error_reads","receiver_descriptor","selected_map_lookup","loop_control","tuple_returns")),
        "different actual bounded guarded scalar root frame")
    exact_id=lambda n,limit:type(n) is int and 1<=n<=limit
    need(len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
        all(exact_id(r["id"],local["values"]) for r in local["value_rows"]) and all(exact_id(r["id"],local["places"]) for r in local["place_rows"]),
        "different exact one-based physical rows")
    values={r["id"]:r for r in local["value_rows"]};places={r["id"]:r for r in local["place_rows"]}
    need(set(values)==set(range(1,local["values"]+1)) and set(places)==set(range(1,local["places"]+1)),"different exact unique physical rows")
    ops=local["instruction_rows"];points={}
    need(len(ops)==local["instructions"] and Counter(r["op"] for r in ops)==local["operations"] and local["operations"].get("call")==1 and local["operations"].get("method_ref")==1 and
        not local["operations"].get("store") and not local["operations"].get("address") and
        len({(r["block"],r["index"]) for r in ops})==len(ops) and all(exact_id(r["block"],local["blocks"]) and type(r["index"]) is int and r["index"]>=0 for r in ops),
        "different exact bounded physical instruction census")
    for op in ops:
        for ident in op["results"]:
            need(exact_id(ident,local["values"]) and ident not in points,"different exact unique SSA producer");points[ident]=op
    need(set(points)==set(values),"different exact complete SSA producer set")
    formal=local["formal_rows"][0]
    need(formal["index"]==-1 and formal["name"]=="n" and formal["type"]=="*treedb.dev/internal/node.Node" and
        formal["span"]==span(8222,8223) and type(formal["symbol"]) is int and formal["symbol"]>0,"different actual checked receiver formal")
    def at(op,begin,end,typ=None,value_type=None):
        matches=[r for r in ops if r["op"]==op and r["span"]==span(begin,end)]
        need(len(matches)==1 and len(matches[0]["results"])==1,"different exact checked source producer "+op)
        row=matches[0];ident=row["results"][0];v=values[ident]
        need(v["span"]==row["span"] and (typ is None or row["type"]==typ) and (value_type is None or v["type"]==value_type),
            "different exact checked typed source producer "+op)
        return row,ident
    def same_block_before(first,last):
        need(first["block"]==last["block"] and first["index"]<last["index"],"different actual ordered same-block producer/consumer")
    def receiver(begin,end,sampled_end=None):
        # Ordinary bound method lowering samples the receiver at the
        # full checked selector, while its place is still the exact
        # receiver identifier. Direct field sampling retains ident span.
        row,ident=at("load",begin,end if sampled_end is None else sampled_end,formal["type"],formal["type"])
        need(not row["inputs"] and len(row["places"])==1 and exact_id(row["places"][0],local["places"]),"different checked sampled receiver load")
        slot=places[row["places"][0]]
        need(slot["kind"]=="symbol" and slot["symbol"]==formal["symbol"] and type(slot["symbol"]) is int and slot["type"]==formal["type"] and slot["span"]==span(begin,end) and
            all(k not in slot for k in ("parent","base","index","field_path")),"different checked canonical receiver place")
        return row,ident
    r1,rv1=receiver(8263,8264)
    field,fv=at("load",8263,8270,"treedb.dev/engine/page.PageType","treedb.dev/engine/page.PageType")
    need(len(field["places"])==1 and not field["inputs"] and exact_id(field["places"][0],local["places"]),"different actual checked ptype field load")
    place=places[field["places"][0]]
    need(place["kind"]=="field" and place["field_path"]==[2] and type(place["field_path"][0]) is int and
        exact_id(place["parent"],local["places"]) and all(k not in place for k in ("base","index","symbol")) and
        place["type"]==values[fv]["type"] and place["span"]==field["span"],"different checked named PageType field projection")
    deref=places[place["parent"]]
    need(deref["kind"]=="deref" and deref["base"]==rv1 and type(deref["base"]) is int and deref["span"]==field["span"] and
        deref["type"]=="treedb.dev/internal/node.Node" and all(k not in deref for k in ("parent","symbol","index","field_path")) and
        local["fields"][0]=={"source_span":span(8263,8270),"name":"ptype","ordinal":2,"go_type":place["type"],"place":place["id"],"parent":deref["id"],"direct_receiver":True},
        "different actual direct PageType source/physical receipt")
    leaf,leafv=at("const",8274,8291,place["type"],place["type"])
    guard,gv=at("binary",8263,8291)
    need(guard["type"] in ("bool","untyped bool") and values[gv]["type"]==guard["type"],"different actual checked guard boolean type")
    need(leaf["scalar_constant"]=="4" and not leaf["inputs"] and not leaf["places"] and guard["token"]=="!=" and guard["inputs"]==[fv,leafv] and not guard["places"],
        "different actual checked PageType comparison source/order")
    same_block_before(r1,field);same_block_before(field,leaf);same_block_before(leaf,guard)
    false,falsev=at("const",8303,8308,"bool","bool")
    need(false["scalar_constant"]=="false" and not false["inputs"] and not false["places"],"different actual early false producer")
    r2,rv2=receiver(8320,8321,8330)
    receipt=local["calls"][0]
    need(receipt["site"]==site and receipt["declaration"]==cut and type(receipt["symbol"]) is int and receipt["symbol"]>0 and
        type(receipt["instance"]) is int and receipt["instance"]>0 and receipt["receiver_value"]==rv2 and not receipt["inputs"] and len(receipt["results"])==1 and
        exact_id(receipt["method_value"],local["values"]),"different actual checked same-receiver method cut")
    method=points[receipt["method_value"]];call,cv=at("call",8320,8332,"func() uint16","uint16")
    need(method["op"]=="method_ref" and method["type"]=="func() uint16" and values[receipt["method_value"]]["type"]==method["type"] and values[receipt["method_value"]]["span"]==method["span"] and method["span"]==span(8320,8330) and method["symbol"]==receipt["symbol"] and method["instance"]==receipt["instance"] and
        method["inputs"]==[rv2] and not method["places"] and call["callee"]==receipt["method_value"] and not call.get("symbol") and not call.get("instance") and
        not call["inputs"] and not call["places"] and receipt["block"]==call["block"] and receipt["instruction"]==call["index"] and receipt["results"]==[cv],
        "different actual ordered sampled method and direct cut result")
    same_block_before(r2,method);same_block_before(method,call)
    mask,mv=at("const",8333,8354,"uint16","uint16")
    masked,bv=at("binary",8320,8354,"uint16","uint16")
    zero,zv=at("const",8358,8359,"uint16","uint16")
    different,dv=at("binary",8320,8359,"bool","bool")
    need(mask["scalar_constant"]=="64" and zero["scalar_constant"]=="0" and all(not op["inputs"] and not op["places"] for op in (mask,zero)) and
        masked["token"]=="&" and masked["inputs"]==[cv,mv] and not masked["places"] and
        different["token"]=="!=" and different["inputs"]==[bv,zv] and not different["places"],"different actual ordered mask and nonzero scalar result source")
    same_block_before(call,mask);same_block_before(mask,masked);same_block_before(masked,zero);same_block_before(zero,different)
    expected=[
        {"block":false["block"],"inputs":[falsev],"use_result_slots":False,"span":span(8296,8308)},
        {"block":different["block"],"inputs":[dv],"use_result_slots":False,"span":span(8313,8359)}]
    need(len(local["returns"])==2 and all(row in local["returns"] for row in expected) and false["block"]!=different["block"],
        "different actual direct early/body return source/SSA")
    # The historical root-cut report does not serialize branch terminators.
    # Do not infer or grant source guard orientation from these SSA rows.
    return {"guard_value":gv,"field_value":fv,"leaf_constant":leafv,"method_value":receipt["method_value"],"receiver_value":rv2,"cut_result":cv,
        "mask_value":mv,"masked_value":bv,"nonzero_value":dv,"early_false":falsev,"body_return":dv,
        "source_guard_polarity_observed":False,"branch_terminators_serialized":"terminator_rows" in local,
        "checked_source_guard_and_scalar_producers":True,"sampled_producer_custody_only":True}
def observe_leaf_revisions(diagnostics,reject,selection,receipt,report,source):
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
        not admission.get("diagnostic_local_body") and not admission.get("diagnostic_local_fragment") and
        not admission.get("diagnostic_focus_cuts_only") and admission["diagnostic_focus_cut_local_ir"] is True and
        admission["diagnostic_focus_cut_fragment"] is True and admission["typecheck_started"] is False and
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
    if admission.get("diagnostic_focus_cuts_only_stop"):
        need(first is None and reject["detail"]=="explicit root cuts-only checked source report stop" and all(r["status"]=="manifest_authenticated" for r in modules) and all(r["status"]=="source_preflight_checked" for r in packages),"different clean explicit source-only stop")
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
    raw=physical(source/ORIGINAL).read_bytes();page=physical(source/"engine/page/page.go").read_bytes()
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["root_cuts_only"] is True and focus["root_cut_local_ir_requested"] is True and
        focus["root_cut_fragment_requested"] is True and not focus.get("local_body_requested") and not focus.get("local_body") and
        focus["complete_direct_static_census"] is False,"different exact actual guarded scalar root-cut route")
    boundary=graph_free_boundary(checked,focus,None)
    if boundary is not None:
        outcome,report["focus"]=boundary;return outcome
    exact=exactly_source(raw,page,decls,selection);root,cut=exact[ORIGINAL_ID],exact[CUT_ID]
    report["checked_source"]["root"]=root
    need(focus["status"]=="complete_root_cut_census" and focus["bodies"]==[root] and focus["cut_declarations"]==[cut] and len(focus["sites"])==1,
        "different exact original leafEntryRevisions root and one rawFlags cut")
    edge=focus["sites"][0];site=edge["site"]
    need(edge["boundary"]=="explicit_root_cut" and site["owner"]==ORIGINAL_ID and site["go_file"]==ORIGINAL and site["go_sha256"]==FILE_SHA and
        site["go_start"]==8320 and site["go_end"]==8332 and raw[8320:8332]==b"n.rawFlags()" and
        site["call_sha256"]==sha(raw[8320:8332]) and site["invocation"]=="call" and site["kind"]=="direct_method" and
        site["target"]==CUT_ID and site["target_name"]=="rawFlags" and not site.get("generic") and not site.get("closure_depth") and
        site["receiver"]=="*treedb.dev/internal/node.Node" and len(site["selection"])==1 and type(site["selection"][0]) is int and site["selection"][0]>=0 and site["selection_indirect"] is True,
        "different exact actual original rawFlags method call")
    local=focus["root_cut_local_ir"]
    need(local["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and local["provider_authority"] is False,
        "different actual private guarded scalar root scope")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"root_call":site,"cut":cut,"transitive_graph_complete":False}
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and all(local[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns","slice_element_alias","read_indexes","error_reads","receiver_descriptor","selected_map_lookup","loop_control","tuple_returns")) and "fragment" not in local,
            "refused private guarded scalar root invented physical rows or fragment")
        return "original_node_leaf_revisions_private_root_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and local["type_rows"]>0,"different actual private guarded boolean root IR")
    report["local_ir"]={k:local[k] for k in ("type_rows","blocks","instructions","values","places","operations")}
    report["observed_physical_rows"]={k:local[k] for k in ("formal_rows","instruction_rows","value_rows","place_rows","calls","fields","returns")}
    report["physical_guarded_bool"]=exact_guarded_bool_ir(local,site,cut)
    for change in ("field","mask","operator","receiver_sample_extent"):
        copied=json.loads(json.dumps(local))
        if change=="field":copied["fields"][0]["ordinal"]=1
        elif change=="mask":next(row for row in copied["instruction_rows"] if row["op"]=="const" and row["span"]["go_start"]==8333)["scalar_constant"]="128"
        elif change=="operator":next(row for row in copied["instruction_rows"] if row["op"]=="binary" and row["span"]["go_end"]==8354)["token"]="|"
        else:
            row=next(row for row in copied["instruction_rows"] if row["op"]=="load" and row["span"]["go_start"]==8320)
            row["span"]["go_end"]=8321
            next(value for value in copied["value_rows"] if value["id"]==row["results"][0])["span"]["go_end"]=8321
        try:exact_guarded_bool_ir(copied,site,cut)
        except (ProbeError,KeyError,IndexError):pass
        else:raise ProbeError("accepted copied guarded scalar root receipt "+change)
    fragment=local.get("fragment")
    need(isinstance(fragment,dict) and fragment["root"]==ORIGINAL_ID and fragment["status"]=="refused" and
        isinstance(fragment.get("failure"),str) and fragment["failure"] and not fragment.get("rust_fragment") and not fragment.get("rust_types") and
        not fragment.get("cut_trait_rust"),"unexpected original guarded bool fragment; no independent scalar method emission grant")
    report["fragment"]={"status":"refused","failure":fragment["failure"],"copied_controls":4}
    return "original_node_leaf_revisions_private_root_fragment_refused"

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
    report = {"schema": "rg-fresh-original-node-leaf-revisions-private-root/v1",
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
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-focus-cut-local-ir", "--archive-admission-focus-cut-fragment", "--rust-source-map"], source, env, 1200)
        report["compiler"] = save(translated, out, "translate")
        full_custody(source, receipt)
        need(verify_selected_local_tree(source, report["selection"]["local_source_pins"]) == report["selected_local_tree"],
             "selected local pinned source roster changed during compiler observation")
        reject=first_reject(translated);report["first_reject"]=reject
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),
            "unexpected actual source-only private root attempt or partial ordinary output")
        report["outcome"]=observe_leaf_revisions(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        return int(report["outcome"] not in ("original_node_leaf_revisions_private_root_ir_refused","original_node_leaf_revisions_private_root_fragment_refused","original_node_leaf_revisions_checked_source_refused","original_node_leaf_revisions_root_focus_refused"))
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","physical_guarded_bool","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
