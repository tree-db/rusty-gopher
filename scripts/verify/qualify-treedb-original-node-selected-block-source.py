#!/usr/bin/env python3
"""Fresh actual original Node.searchLeafColumnarPrefixV2BlockWithMeta private root-cut source/local IR observation.
Record the first actual checked-source/local boundary only; no native/Rust execution or fragment request.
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
ORIGINAL="internal/node/leaf.go"
FILE_SHA="a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"
ORIGINAL_ID="go.method/v1:treedb.dev/internal/node#Node.searchLeafColumnarPrefixV2BlockWithMeta"
ROOT_SHA="383a5cf74eb8f0c01eef1dd6905e209b68ec07b213c27e5786070d0182dad682"
SITES=[
  {
    "name": "int",
    "start": 63818,
    "end": 63833,
    "text": "int(blockStart)"
  },
  {
    "name": "int",
    "start": 63870,
    "end": 63883,
    "text": "int(blockEnd)"
  },
  {
    "name": "len",
    "start": 63988,
    "end": 63997,
    "text": "len(data)"
  },
  {
    "name": "int",
    "start": 64073,
    "end": 64086,
    "text": "int(blockEnd)"
  },
  {
    "name": "len",
    "start": 64143,
    "end": 64152,
    "text": "len(data)"
  },
  {
    "name": "int",
    "start": 64211,
    "end": 64251,
    "text": "int(getUint16At(data, restartKeyDirOff))"
  },
  {
    "name": "getUint16At",
    "start": 64215,
    "end": 64250,
    "text": "getUint16At(data, restartKeyDirOff)"
  },
  {
    "name": "len",
    "start": 64267,
    "end": 64276,
    "text": "len(data)"
  },
  {
    "name": "int",
    "start": 64319,
    "end": 64361,
    "text": "int(getUint16At(data, restartKeyDirOff+2))"
  },
  {
    "name": "getUint16At",
    "start": 64323,
    "end": 64360,
    "text": "getUint16At(data, restartKeyDirOff+2)"
  },
  {
    "name": "len",
    "start": 64442,
    "end": 64451,
    "text": "len(data)"
  },
  {
    "name": "int",
    "start": 64528,
    "end": 64543,
    "text": "int(blockStart)"
  },
  {
    "name": "getUint16At",
    "start": 64550,
    "end": 64585,
    "text": "getUint16At(data, restartPrefixOff)"
  },
  {
    "name": "compareLeafKey",
    "start": 64727,
    "end": 64761,
    "text": "compareLeafKey(restartKey, target)"
  },
  {
    "name": "len",
    "start": 65096,
    "end": 65107,
    "text": "len(target)"
  },
  {
    "name": "bytes.Equal",
    "start": 65125,
    "end": 65180,
    "text": "bytes.Equal(restartKey[:commonLen], target[:commonLen])"
  },
  {
    "name": "getUint64BEAt",
    "start": 65196,
    "end": 65228,
    "text": "getUint64BEAt(target, commonLen)"
  },
  {
    "name": "getUint64BEAt",
    "start": 65240,
    "end": 65283,
    "text": "getUint64BEAt(data, restartStart+commonLen)"
  },
  {
    "name": "int",
    "start": 65395,
    "end": 65412,
    "text": "int(blockStart+1)"
  },
  {
    "name": "len",
    "start": 65428,
    "end": 65437,
    "text": "len(data)"
  },
  {
    "name": "int",
    "start": 65548,
    "end": 65585,
    "text": "int(getUint16At(data, nextKeyDirOff))"
  },
  {
    "name": "getUint16At",
    "start": 65552,
    "end": 65584,
    "text": "getUint16At(data, nextKeyDirOff)"
  },
  {
    "name": "int",
    "start": 65746,
    "end": 65779,
    "text": "int(getUint16At(data, prefixOff))"
  },
  {
    "name": "getUint16At",
    "start": 65750,
    "end": 65778,
    "text": "getUint16At(data, prefixOff)"
  },
  {
    "name": "composePrefixVirtualKeyU64At",
    "start": 65983,
    "end": 66045,
    "text": "composePrefixVirtualKeyU64At(prevU, data, curStart, suffixLen)"
  },
  {
    "name": "n.searchLeafColumnarPrefixV2BlockGeneric",
    "start": 66200,
    "end": 66352,
    "text": "n.searchLeafColumnarPrefixV2BlockGeneric(data, count, keysBlobBase, prefixStart, blockStart, blockEnd, restartKeyDirOff, restartKey, restartEnd, target)"
  }
]
def exactly_source(raw,node,decls,selection):
    need(len(raw)==82913 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and
        common.git_blob(raw)=="913593ff4c8dfe486f62f51879f3d9b9e090bce6" and sha(raw[63532:66354])==ROOT_SHA,"different exact original selected block source")
    need(len(node)==17532 and common.git_blob(node)=="19d2e66ed14bf807759a152419c17c4abf7fd0e1" and sha(node)=="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"==selection["local_source_pins"]["internal/node/node.go"] and sha(node[421:499])=="fce3ae37f815b79cc814e36a0b50904ba1ead96b7967de761cb8e1f08bacfcc6","different exact selected same-owner error declaration source")
    root=decls[ORIGINAL_ID]
    need(root["id"]==ORIGINAL_ID and root["go_file"]==ORIGINAL and root["go_sha256"]==FILE_SHA and
        root["go_start"]==63532 and root["go_end"]==66354 and root["declaration_sha256"]==ROOT_SHA and
        root["body_sha256"]==sha(raw[63532:66354][raw[63532:66354].index(b"{"):]) and root["function"]=="searchLeafColumnarPrefixV2BlockWithMeta" and root["role"]=="method" and root["status"]=="source_checked_unprobed" and not root.get("generic"),
        "different exact checked selected block declaration")
    need(root["go_signature"].replace("blockStart, blockEnd uint16","blockStart uint16, blockEnd uint16")==
        "func(data []byte, count uint16, keysBlobBase int, prefixStart int, blockStart uint16, blockEnd uint16, target []byte) (uint16, bool, error)",
        "different exact checked selected block signature")
    return root
def qualify_sites(raw,focus,decls):
    expected={(r["start"],r["end"]):r for r in SITES}
    seen=set(); cuts={}; opaque=0
    for edge in focus["sites"]:
        site=edge["site"]; key=(site["go_start"],site["go_end"]); r=expected.get(key)
        need(r is not None and key not in seen and raw[key[0]:key[1]]==r["text"].encode() and
            site["owner"]==ORIGINAL_ID and site["go_file"]==ORIGINAL and site["go_sha256"]==FILE_SHA and
            site["call_sha256"]==sha(raw[key[0]:key[1]]) and site["invocation"]=="call" and not site.get("generic") and not site.get("closure_depth"),
            "different exact checked source call roster")
        seen.add(key); name=r["name"]; target=site.get("target","")
        if name in ("int","len"):
            need(site["kind"]==("conversion" if name=="int" else "builtin") and not target and not edge.get("boundary"),"different exact ordinary conversion or builtin")
        elif name=="bytes.Equal" and site["kind"]=="opaque_callable":
            need(site["target_package"]=="bytes" and site["target_name"]=="Equal" and edge["boundary"]=="opaque_package" and not target,"different exact opaque bytes.Equal source call")
            opaque+=1
        else:
            method=name.startswith("n."); leaf=name.split(".")[-1]
            owner="bytes" if name=="bytes.Equal" else "treedb.dev/internal/node"
            ident=("go.method/v1:"+owner+"#Node." if method else "go.func/v1:"+owner+"#")+leaf
            need(site["kind"]==("direct_method" if method else "direct_function") and site["target_name"]==leaf and site["target_package"]==owner and
                target==ident and edge["boundary"]=="explicit_root_cut" and target in decls,"different exact checked direct source cut")
            if method:need(site["receiver"]=="*treedb.dev/internal/node.Node" and site["selection_indirect"] is True and len(site["selection"])==1,"different exact same receiver method cut")
            cuts[key]=site
    need(seen==set(expected) and len(seen)==26 and len(cuts)+opaque==11,"different complete actual lexical source census")
    want={s["target"] for s in cuts.values()}
    rows=focus["cut_declarations"]
    need(len(rows)==len(want) and {r["id"] for r in rows}==want and all(r==decls[r["id"]] for r in rows),"different exact checked cut declarations")
    return cuts
def qualify_local(local,cuts,decls):
    rows=local["instruction_rows"]; values=local["value_rows"]; places=local["place_rows"]; terms=local["terminator_rows"]
    need(len(rows)==local["instructions"] and len(values)==local["values"] and len(places)==local["places"] and
        {r["id"] for r in values}==set(range(1,len(values)+1)) and {r["id"] for r in places}==set(range(1,len(places)+1)) and
        Counter(r["op"] for r in rows)==local["operations"],"different actual structural operation census")
    ops={(r["block"],r["index"]):r for r in rows}
    need(len(ops)==len(rows) and len(terms)==local["blocks"] and {r["block"] for r in terms}==set(range(1,local["blocks"]+1)) and local["entry"] in {r["block"] for r in terms},"different structural block/instruction coordinates")
    seen=set()
    for r in local["calls"]:
        site=r["site"]; key=(site["go_start"],site["go_end"])
        need(key in cuts and key not in seen and site==cuts[key] and r["declaration"]==decls[site["target"]],"different actual physical cut source identity")
        op=ops[(r["block"],r["instruction"])]
        need(op["op"]=="call" and op["inputs"]==r["inputs"] and op["results"]==r["results"] and r["instance"]>0 and r["symbol"]>0,"different actual physical cut call")
        seen.add(key)
    need(seen==set(cuts),"different complete actual physical direct cut census")
    errrows=local.get("same_owner_error_reads") or []
    want_err={(a,a+16) for a in (64019,64174,64473,64612,65708)}
    got_err=set(); symbols=set(); error_places=set(); error_values=set()
    for r in errrows:
        span=r["span"]; key=(span["go_start"],span["go_end"]); decl=r["declaration"]
        op=ops[(r["block"],r["instruction"])]
        need(key in want_err and key not in got_err and decl["name"]=="ErrCorruptedNode" and decl["package"]=="treedb.dev/internal/node" and decl["go_type"]=="error" and decl["go_file"]=="internal/node/node.go" and decl["go_sha256"]=="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33" and decl["go_start"]==421 and decl["go_end"]==499 and decl["declaration_sha256"]=="fce3ae37f815b79cc814e36a0b50904ba1ead96b7967de761cb8e1f08bacfcc6" and op["op"]=="load" and op["places"]==[r["place"]] and op["results"]==[r["value"]] and r["symbol"]>0 and any(t["block"]==r["block"] and t["kind"]=="return" and len(t["inputs"])==3 and t["inputs"][2]==r["value"] for t in terms),"different actual direct same-owner error return receipt")
        got_err.add(key);symbols.add(r["symbol"]);error_places.add(r["place"]);error_values.add(r["value"])
    need(got_err==want_err and len(symbols)==1 and len(error_places)==len(error_values)==5,"different complete actual same-owner error return sites")
    return {"structural_operation_census":True,"direct_cut_sites":len(seen),"same_owner_error_read_rows":len(local.get("same_owner_error_reads") or []),"full_branch_polarity_authority":False,"emission_authority":False}
def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls") and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented focus")
        return "original_node_selected_block_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_root_cut_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and focus.get("cut_declarations",[])==[] and not focus.get("root_cut_local_ir"),
            "incomplete focus invented root graph")
        return "original_node_selected_block_root_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False}
    return None
def verify_graph_free_controls():
    need(graph_free_boundary({"diagnostic_roster_complete":False,"failure":"neutral"},None,None)[0]=="original_node_selected_block_checked_source_refused","different checked refusal control")
    focus={"status":"root_unavailable","failure":"neutral","bodies":[],"sites":[]}
    need(graph_free_boundary({"diagnostic_roster_complete":True},focus,None)[0]=="original_node_selected_block_root_focus_refused","different focus refusal control")
    try:graph_free_boundary({"diagnostic_roster_complete":True},dict(focus,bodies=[{}]),None)
    except ProbeError:pass
    else:raise ProbeError("accepted invented root on copied source refusal")

def observe_selected_block(diagnostics,reject,selection,receipt,report,source):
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
    raw=physical(source/ORIGINAL).read_bytes()
    root=exactly_source(raw,physical(source/"internal/node/node.go").read_bytes(),decls,selection)
    report["checked_source"]["root"]=root
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["root_cuts_only"] is True and focus["root_cut_local_ir_requested"] is True and
        not focus.get("root_cut_fragment_requested") and not focus.get("local_body_requested") and not focus.get("local_body") and
        focus["complete_direct_static_census"] is False,"different exact source-only selected-block route")
    boundary=graph_free_boundary(checked,focus,None)
    if boundary is not None:
        outcome,report["focus"]=boundary;return outcome
    need(focus["status"]=="complete_root_cut_census" and focus["bodies"]==[root],"different exact selected block root")
    cuts=qualify_sites(raw,focus,decls)
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":26,"checked_direct_cuts":len(cuts),"transitive_graph_complete":False}
    local=focus["root_cut_local_ir"]
    need(local["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and local["provider_authority"] is False and "fragment" not in local,
        "different source-only selected block local scope")
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        counts=("type_rows","blocks","instructions","values","places")
        payload=("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns")
        core={"schema","root","status","failure","declaration","startup_expanded","emission_authority","provider_authority",*counts,*payload}
        need(set(local)==core and isinstance(local["failure"],str) and 0<len(local["failure"])<=4096 and
            all(type(local[k]) is int and local[k]==0 for k in counts) and all(local[k] is None for k in payload),
            "refused source-only root invented physical evidence")
        return "original_node_selected_block_private_root_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and local["type_rows"]>0,"different local source-only checked status")
    report["local_ir"]={k:local[k] for k in ("type_rows","blocks","instructions","values","places","operations")}
    report["structural_ir"]=qualify_local(local,cuts,decls)
    return "original_node_selected_block_private_root_ir_checked"

# Only fixed literal public compiler diagnostics, taken from the pinned C source.
# Unknown raw error text may include private local runner paths: never publish it.
SAFE_REASONS=frozenset([
  "explicit root cuts-only checked source report stop",
  "focused root-cut method source: unproved readonly metadata method source: bounded readonly receiver method",
  "focused root-cut method source: unproved dynamic/opaque root call effect",
  "focused root-cut method source: unproved root nonlocal variable",
  "focused root-cut method source: exact bounded checked root and cut receipt",
  "focused root-cut method source: each checked source loop requires exact caller callback tail",
  "focused root-cut method source: exact caller callback loop-tail source",
  "focused root-cut method source: exact checked direct source cut",
  "focused root-cut method source: ordinary checked pointer receiver",
  "focused root-cut method source: unproved checked field source operand",
  "focused root-cut method source: exact ordinary checked unexpanded source cut declaration",
  "focused root-cut method physical IR: unproved root storage",
  "focused root-cut method physical IR: unproved physical root call",
  "focused root-cut method physical IR: different actual checked root result signature",
  "exact checked focus declaration not found",
  "exact checked focus declaration has no ordinary non-generic body",
  "focused checked source node budget exceeded",
  "focused checked source call budget exceeded",
  "checked focused direct call has no exact declaration origin",
  "different actual checked cut declaration",
  "different actual focused body source identity",
  "independent focused checked-source census interrupted",
  "missing exact checked focus input",
  "invalid exact focus declaration ID"
])
def safe_reason(reason):
    if reason is None:return None
    if isinstance(reason,str) and reason in SAFE_REASONS:return reason
    return {"known_literal":False,"raw_text_omitted":True,"bytes":len(reason.encode()),"sha256":sha(reason.encode())} if isinstance(reason,str) else {"known_literal":False,"raw_text_omitted":True}
def public_report(report):
    out={"schema":"rg-fresh-original-node-selected-block-public/v1","outcome":report["outcome"],
         "root":ORIGINAL_ID,"original_source_sha256":FILE_SHA,"root_source_sha256":ROOT_SHA,
         "compiler_source_commit":"afbd9e7910c9ad4da6db784a57adefab70a4ad84",
         "native_original_executed":False,"rust_application_built_or_executed":False,
         "fragment_requested":False,"emission_authority":False,"provider_authority":False,
         "raw_diagnostic_exported":False}
    if report["outcome"]=="probe_integrity_or_operation_failure" or report["outcome"]=="go_list_blocked":
        out["failure_type"]=report.get("failure_type","source_setup")
        return out
    if report.get("compiler_stage")=="source":out["compiler_stage"]="source"
    if report.get("checked_source"):
        ck=report["checked_source"]
        out["checked_source"]={k:ck[k] for k in ("packages","declarations","complete")}
        out["checked_source"]["exact_root"]=ck.get("root") is not None
    if report.get("focus"):
        focus=report["focus"]
        out["focus"]={k:focus[k] for k in ("status","complete","bodies","sites","checked_direct_cuts","transitive_graph_complete") if k in focus}
        if "failure" in focus:out["focus"]["failure"]=safe_reason(focus["failure"])
    if report.get("local_status"):out["local_status"]=report["local_status"]
    if report.get("local_failure"):out["local_failure"]=safe_reason(report["local_failure"])
    if report.get("local_ir"):out["local_ir"]={k:report["local_ir"][k] for k in ("type_rows","blocks","instructions","values","places")}
    if report.get("structural_ir"):out["structural_ir"]=report["structural_ir"]
    if report.get("first_reject"):out["preflight_reason"]=safe_reason(report["first_reject"].get("detail"))
    return out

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
    os.umask(0o077)
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-node-selected-block-private-root/v1",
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
            report["cache_setup_failure_detail"] = "module setup failed"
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
            report["first_reason"] = "go list failed"
            return exit_code
        report["selection"] = selected_package(stream_json(listed.stdout), source)
        report["selected_local_tree"] = verify_selected_local_tree(source, report["selection"]["local_source_pins"])
        project, diagnostics = out / "generated", out / "diagnostics.json"
        translated = call([compiler, "translate", "--source", source, "--package", "./cmd/rg-iterator-next-source-probe",
                           "--backend", "typed-ir", "--tests", "omit", "--postprocess", "none",
                           "--out", project, "--diagnostics", diagnostics, "--diagnostic-scope", "selected",
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-focus-cut-local-ir", "--rust-source-map"], source, env, 1200)
        report["compiler"] = save(translated, out, "translate")
        full_custody(source, receipt)
        need(verify_selected_local_tree(source, report["selection"]["local_source_pins"]) == report["selected_local_tree"],
             "selected local pinned source roster changed during compiler observation")
        reject=first_reject(translated);report["first_reject"]=reject
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),
            "unexpected actual source-only private root attempt or partial ordinary output")
        report["outcome"]=observe_selected_block(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        return int(report["outcome"] not in ("original_node_selected_block_private_root_ir_refused","original_node_selected_block_private_root_ir_checked","original_node_selected_block_checked_source_refused","original_node_selected_block_root_focus_refused"))
    except (ProbeError,OSError,ValueError,KeyError,IndexError,TypeError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report={"schema":"rg-fresh-original-node-selected-block-private-root/v1","outcome":"probe_integrity_or_operation_failure","failure_type":type(error).__name__,"first_reason":"bounded source observation integrity/operation failure","native_original_executed":False,"rust_application_built_or_executed":False}
        return exit_code
    finally:
        # Raw compiler diagnostic remains owner-only and never an artifact.
        # Join its actual bytes to the observation digest before compact public projection.
        if report.get("diagnostics_sha256"):
            if not (out/"diagnostics.json").is_file() or sha((out/"diagnostics.json").read_bytes())!=report["diagnostics_sha256"]:
                report={"outcome":"probe_integrity_or_operation_failure","failure_type":"diagnostic_digest_mismatch"}
        result=out/"PUBLIC_RESULT.json"
        result.write_text(json.dumps(public_report(report),sort_keys=True,indent=2)+"\n")
        print(result.read_text(),end="")
        if report["outcome"]=="probe_integrity_or_operation_failure":return exit_code
if __name__=="__main__":sys.exit(main())
