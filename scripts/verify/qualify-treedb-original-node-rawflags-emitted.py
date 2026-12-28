#!/usr/bin/env python3
"""Fresh actual original Node.rawFlags private direct scalar-return cut source/local IR diagnostic.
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
ORIGINAL_ID="go.method/v1:treedb.dev/internal/node#Node.rawFlags"
CUT_ID="go.func/v1:treedb.dev/internal/node#getUint16At"
def exactly_source(raw,decls,selection):
    need(len(raw)==17532 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and
        common.git_blob(raw)=="19d2e66ed14bf807759a152419c17c4abf7fd0e1","different exact selected original Node source")
    expected={
        ORIGINAL_ID:(7225,7293,b"func (n *Node) rawFlags() uint16 {\n\treturn getUint16At(n.data, 12)\n}","rawFlags","func() uint16","method"),
        CUT_ID:(2157,2262,b"func getUint16At(b []byte, off int) uint16 {\n\t_ = b[off+1]\n\treturn uint16(b[off]) | uint16(b[off+1])<<8\n}","getUint16At","func(b []byte, off int) uint16","function")}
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
        return "original_node_rawflags_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_root_cut_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and focus.get("cut_declarations",[])==[] and not focus.get("root_cut_local_ir"),
            "incomplete focus invented root graph")
        return "original_node_rawflags_root_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False}
    return None
def verify_graph_free_controls():
    need(graph_free_boundary({"diagnostic_roster_complete":False,"failure":"neutral"},None,None)[0]=="original_node_rawflags_checked_source_refused",
        "different incomplete source refusal control")
    focus={"status":"root_unavailable","failure":"neutral","bodies":[],"sites":[]}
    need(graph_free_boundary({"diagnostic_roster_complete":True},focus,None)[0]=="original_node_rawflags_root_focus_refused","different incomplete focus refusal control")
    try:graph_free_boundary({"diagnostic_roster_complete":True},dict(focus,bodies=[{}]),None)
    except ProbeError:pass
    else:raise ProbeError("accepted invented root on copied source refusal")

def exact_scalar_cut_ir(local,site,cut):
    span=lambda start,end:{"known":True,"go_start":start,"go_end":end}
    need(local["blocks"]==1 and local["instructions"]==4 and local["values"]==local["instructions"] and local["places"]==3 and
        len(local["calls"])==len(local["fields"])==len(local["returns"])==len(local["formal_rows"])==1 and
        all(not local.get(k) for k in ("slice_element_alias","read_indexes","error_reads","receiver_descriptor","selected_map_lookup","loop_control","tuple_returns")),
        "different actual direct scalar cut local frame")
    exact_id=lambda n,limit:type(n) is int and 1<=n<=limit
    need(len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and all(exact_id(r["id"],local["values"]) for r in local["value_rows"]) and all(exact_id(r["id"],3) for r in local["place_rows"]),"different exact one-based physical IDs")
    values={r["id"]:r for r in local["value_rows"]};places={r["id"]:r for r in local["place_rows"]}
    need(set(values)==set(range(1,local["values"]+1)) and set(places)=={1,2,3},"different exact unique source row set")
    ops=local["instruction_rows"]
    need(len(ops)==local["instructions"] and [r["index"] for r in ops]==list(range(len(ops))) and all(r["block"]==1 for r in ops) and
        Counter(r["op"] for r in ops)==local["operations"] and all(len(r["results"])==1 and exact_id(r["results"][0],local["values"]) for r in ops) and
        {r["results"][0] for r in ops}==set(values),"different exact local ordered source producer rows")
    recv,field,const,call=ops;arg=const
    need(recv["op"]==field["op"]=="load" and recv["span"]==span(7280,7281) and field["span"]==span(7280,7286) and
        len(recv["places"])==len(field["places"])==1 and not recv["inputs"] and not field["inputs"] and
        exact_id(recv["places"][0],3) and exact_id(field["places"][0],3),"different actual sampled receiver/data source loads")
    formal=local["formal_rows"][0]
    need(formal["index"]==-1 and formal["name"]=="n" and formal["type"]=="*treedb.dev/internal/node.Node" and formal["span"]==span(7231,7232) and type(formal["symbol"]) is int and formal["symbol"]>0,"different exact original root receiver formal")
    rv,fv=recv["results"][0],field["results"][0]
    slot=places[recv["places"][0]];project=places[field["places"][0]]
    need(slot["kind"]=="symbol" and type(slot["symbol"]) is int and slot["symbol"]==formal["symbol"] and slot["type"]=="*treedb.dev/internal/node.Node" and
        slot["span"]==span(7280,7281) and all(k not in slot for k in ("parent","base","index","field_path")) and
        project["kind"]=="field" and project["field_path"]==[0] and type(project["field_path"][0]) is int and all(k not in project for k in ("base","index","symbol")) and project["type"]=="[]byte" and project["span"]==span(7280,7286) and
        exact_id(project["parent"],3),"different actual checked data projection")
    deref=places[project["parent"]]
    need(deref["kind"]=="deref" and type(deref["base"]) is int and deref["base"]==rv and deref["type"]=="treedb.dev/internal/node.Node" and deref["span"]==span(7280,7286) and all(k not in deref for k in ("parent","symbol","index","field_path")) and
        len({slot["id"],project["id"],deref["id"]})==3 and values[rv]["type"]==recv["type"]==slot["type"] and values[rv]["span"]==recv["span"] and values[fv]["type"]==field["type"]=="[]byte" and values[fv]["span"]==field["span"] and
        local["fields"][0]=={"source_span":span(7280,7286),"name":"data","ordinal":0,"go_type":"[]byte","place":project["id"],"parent":deref["id"],"direct_receiver":True},
        "different exact direct receiver data field source/physical receipt")
    need(const["op"]=="const" and const["span"]==span(7288,7290) and not const["inputs"] and not const["places"],
        "different actual checked literal offset producer")
    need(const["scalar_constant"]=="12","different serialized actual constant value")
    av=arg["results"][0]
    need(values[av]["type"]==const["type"]=="int" and values[av]["span"]==const["span"] and call["op"]=="call" and call["span"]==span(7268,7291) and call["inputs"]==[fv,av] and not call["places"] and
        type(call.get("symbol")) is int and call["symbol"]>0 and type(call.get("instance")) is int and call["instance"]>0 and call["type"]=="func(b []byte, off int) uint16" and values[call["results"][0]]["type"]=="uint16" and values[call["results"][0]]["span"]==call["span"],
        "different actual ordered scalar get16 cut operand/result")
    receipt=local["calls"][0]
    need(receipt["site"]==site and receipt["declaration"]==cut and receipt["symbol"]==call["symbol"] and receipt["instance"]==call["instance"] and
        receipt["block"]==1 and receipt["instruction"]==call["index"] and receipt["inputs"]==call["inputs"] and receipt["results"]==call["results"] and
        not receipt.get("receiver_value") and not receipt.get("method_value") and
        local["returns"]==[{"block":1,"inputs":call["results"],"use_result_slots":False,"span":span(7261,7291)}],
        "different actual direct call-to-return source/SSA")
    if "entry" in local or "terminator_rows" in local:
        need(local.get("entry")==1 and local.get("terminator_rows")==[{"block":1,"kind":"return","inputs":call["results"],"targets":[],"use_result_slots":False,"span":span(7261,7291)}],"different serialized exact direct scalar root terminator")
    return {"receiver_value":rv,"data_value":fv,"offset_value":av,"cut_result":call["results"][0],"cut_instance":call["instance"],"cut_symbol":call["symbol"],
        "ordered_direct_return":True,"scalar_constant_receipt":const.get("scalar_constant"),"contextual_conversion":False}
def qualify_rawflags_fragment(frag,local,physical_receipt,source,selection):
    proof=frag["scalar_cut_result"];site=local["calls"][0];field=local["fields"][0]
    need(frag["schema"]=="go2rust-focused-root-cut-rust-fragment/v1" and frag["root"]==ORIGINAL_ID and frag["status"]=="fragment_rendered" and not frag.get("failure") and
        frag["full_root_control"] is True and frag["full_go_layout"] is False and frag["cut_implementation_authority"] is False and frag["application_authority"] is False and
        frag["error_nilness_only"] is False and frag["explicit_unsupported_panic_edges"]==0 and all(not frag.get(k) for k in ("named_error_result","error_read_cuts","writes","selected_map_error_abi","selected_map_runtime_sources")),
        "different exact source-only direct scalar result fragment authority")
    span=lambda a,b:{"known":True,"go_start":a,"go_end":b}
    need(proof["receiver_symbol"]==local["formal_rows"][0]["symbol"] and proof["receiver_value"]==physical_receipt["receiver_value"] and
        proof["receiver_place"]==local["instruction_rows"][0]["places"][0] and proof["deref_place"]==field["parent"] and proof["field_place"]==field["place"] and
        proof["field_name"]==field["name"]=="data" and proof["field_ordinal"]==field["ordinal"]==0 and proof["field_value"]==physical_receipt["data_value"] and
        proof["offset_value"]==physical_receipt["offset_value"] and proof["offset_constant"]=="12" and proof["cut_symbol"]==physical_receipt["cut_symbol"] and
        proof["cut_instance"]==physical_receipt["cut_instance"] and proof["return_value"]==physical_receipt["cut_result"] and
        proof["field_source"]==span(7280,7286) and proof["call_source"]==span(7268,7291) and proof["return_source"]==span(7261,7291),
        "different exact actual scalar cut source/physical result credential")
    cuts=frag["cuts"]
    need(len(cuts)==1 and cuts[0]["declaration"]==site["declaration"] and cuts[0]["instance"]==proof["cut_instance"] and cuts[0]["symbol"]==proof["cut_symbol"] and
        cuts[0]["rust_name"]=="cut_"+str(proof["cut_symbol"]) and cuts[0]["calls"]==1 and cuts[0]["needs_independent_implementation"] is True and not cuts[0].get("receiver") and
        cuts[0]["params"]==[{"go_type":"[]byte","rust_type":"crate::go_memory::Slice<u8>"},{"go_type":"int","rust_type":"i64"}] and
        cuts[0]["results"]==frag["results"]==[{"go_type":"uint16","rust_type":"u16"}] and not frag.get("params") and
        frag["receiver"]["go_type"]=="*treedb.dev/internal/node.Node" and
        frag["runtime_assets"]==[{"path":"go_memory.rs","sha256":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"}],
        "different exact private rawFlags root/cut ABI")
    roster={
        "Node":[("data","crate::go_memory::Slice<u8>"),("count","u16"),("ptype","u16"),("keyScratch","crate::go_memory::Slice<u8>"),("fixedKeyScratch","bool"),
                ("leafKey","crate::go_memory::Slice<u8>"),("leafLayout","leafEntryLayout"),("leafEntry","i64"),("leafIndex","u16"),("leafFlags","u8"),("leafValid","bool"),
                ("leafColPrefixMetaValid","bool"),("leafColPrefixMetaCount","u16"),("leafColPrefixValDirStart","i64"),("leafColPrefixFlagsStart","i64"),
                ("leafColPrefixPrefixStart","i64"),("leafColPrefixRevisionStart","i64"),("leafColPrefixHeaderEnd","i64"),("leafColPrefixKeysBlobBase","i64"),
                ("internalMetaValid","bool"),("internalMetaCount","u16"),("internalMetaFlags","u16"),("internalMeta","internalBaseDeltaMeta")],
        "leafEntryLayout":[("headerSize","i64"),("prefixLen","i64"),("suffixLen","i64"),("keyLen","i64"),("valLen","i64"),("flags","u8"),("revision","u64"),("keyOff","i64"),("valOff","i64")],
        "internalBaseDeltaMeta":[("low","crate::go_memory::Slice<u8>"),("high","crate::go_memory::Slice<u8>"),("prefix","crate::go_memory::Slice<u8>"),("baseChildID","u64"),("footerStart","i64"),("tailStart","i64")]}
    records=frag["records"];named={}
    for row in records:
        kind=row["go_type"].removeprefix("treedb.dev/internal/node.")
        need(kind in roster and kind not in named and row["disposition"]=="complete_checked_data_record" and re.fullmatch(r"Record_[0-9]+",row["rust_name"]),
            "different complete checked original named record")
        file=row["go_file"];raw=physical(source/file).read_bytes()
        need(sha(raw)==selection["local_source_pins"][file]==row["go_sha256"] and 0<=row["go_start"]<row["go_end"]<=len(raw) and
            sha(raw[row["go_start"]:row["go_end"]])==row["declaration_sha256"],"different exact original record source declaration")
        decl=raw[row["go_start"]:row["go_end"]].decode()
        need(re.fullmatch(r"(?:type\s+)?"+kind+r"\s+struct\s*\{[\s\S]*\}",decl),"different actual original named record TypeSpec")
        named[kind]=row
    need(set(named)==set(roster) and len({r["type_id"] for r in records})==len({r["rust_name"] for r in records})==3,
        "different exact original complete Node and nested records")
    typ="crate::go_memory::Ptr<crate::go_memory_types::"+named["Node"]["rust_name"]+">"
    need(frag["receiver"]["rust_type"]==typ,"different exact original root complete Node ABI")
    expected_types=bytearray()
    for row in records:
        kind=row["go_type"].removeprefix("treedb.dev/internal/node.")
        fields=row["fields"];expected=roster[kind]
        need(len(fields)==len(expected),"different exact complete original record field count")
        body=["#[allow(non_camel_case_types)]","#[derive(Clone, Default)]","pub struct "+row["rust_name"]+" {"]
        for i,(f,(name,want)) in enumerate(zip(fields,expected)):
            if want in named:want="crate::go_memory_types::"+named[want]["rust_name"]
            need(f["ordinal"]==i and f["go_name"]==name and f["rust_name"]=="f_"+str(i)+"_g_"+name and f["rust_type"]==want and
                f["disposition"]=="complete_checked_data","different exact complete original record field source/type")
            body.append("    pub "+f["rust_name"]+": "+want+",")
        body.append("}")
        raw=("\n".join(body)+"\n").encode()
        need(sha(raw)==row["rust_sha256"],"different exact reconstructed complete record source")
        expected_types.extend(raw+b"\n")
    rust=frag["rust_fragment"].encode();types=frag["rust_types"].encode();trait=frag["cut_trait_rust"].encode()
    need(all(0<len(a)<=128<<10 and sha(a)==b for a,b in ((rust,frag["rust_sha256"]),(types,frag["rust_types_sha256"]),(trait,frag["cut_trait_sha256"]))) and
        types==bytes(expected_types),"different exact emitted rawFlags source/type/trait pins")
    symbol=frag["rust_symbol"];cut=cuts[0]["rust_name"]
    need(re.fullmatch("s_[0-9]+_g_rawFlags",symbol),"different exact original root Rust symbol")
    recv="v_"+str(proof["receiver_symbol"])+"_g_n"; rv="t_"+str(proof["receiver_value"]);data="t_"+str(proof["field_value"]);off="t_"+str(proof["offset_value"]);result="t_"+str(proof["return_value"])
    slice_type="crate::go_memory::Slice<u8>"
    expected_body=[
        "pub fn "+symbol+"<Cut: crate::go_root_cut_abi::RootCuts>(mut "+recv+": "+typ+") -> u16 {",
        "let mut "+recv+" = crate::go_memory::Place::new("+recv+");",
        "let mut v_3_g_: crate::go_memory::Place<u16> = crate::go_memory::Place::new(0);",
        "let mut "+rv+": "+typ+" = <"+typ+">::default();",
        "let mut "+data+": "+slice_type+" = <"+slice_type+">::default();",
        "let mut "+off+": i64 = 0;","let mut "+result+": u16 = 0;",
        "let mut pc: u32 = 1;","loop {","match pc {","1 => {",
        rv+" = ("+recv+").load();",
        data+" = ((("+rv+").deref_place()).field(0, |v| &v.f_0_g_data, |v| &mut v.f_0_g_data)).load();",
        off+" = (12i64);",result+" = Cut::"+cut+"("+data+".clone(), "+off+".clone());",
        "return "+result+".clone();","}",'_ => unreachable!("invalid Go IR program counter"),',"}","}","}"]
    need([line.strip() for line in rust.decode().splitlines() if line.strip()]==expected_body,
        "different independently reconstructed original direct rawFlags dispatch source")
    expected_trait=("#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\n"+
        "impl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\n"+
        "pub trait RootCuts: 'static {\n    fn "+cut+"(arg_0: "+slice_type+", arg_1: i64) -> u16;\n}\n").encode()
    need(trait==expected_trait,"different exact independent original cut trait source")
    pins={"root":{"bytes":len(rust),"sha256":sha(rust)},"types":{"bytes":len(types),"sha256":sha(types)},"trait":{"bytes":len(trait),"sha256":sha(trait)},
        "rust_symbol":symbol,"cut_symbol":cut,"receiver":frag["receiver"],"results":frag["results"],"runtime_assets":frag["runtime_assets"],
        "named_records":{kind:{"rust_name":row["rust_name"],"field_count":len(row["fields"])} for kind,row in named.items()}}
    return pins,rust,types,trait

def observe_rawflags(diagnostics,reject,selection,receipt,report,source):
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
    raw=physical(source/ORIGINAL).read_bytes()
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["root_cuts_only"] is True and focus["root_cut_local_ir_requested"] is True and
        focus["root_cut_fragment_requested"] is True and not focus.get("local_body_requested") and not focus.get("local_body") and
        focus["complete_direct_static_census"] is False,"different exact actual scalar root-cut source route")
    boundary=graph_free_boundary(checked,focus,None)
    if boundary is not None:
        outcome,report["focus"]=boundary;return outcome
    exact=exactly_source(raw,decls,selection);root,cut=exact[ORIGINAL_ID],exact[CUT_ID]
    report["checked_source"]["root"]=root
    need(focus["status"]=="complete_root_cut_census" and focus["bodies"]==[root] and focus["cut_declarations"]==[cut] and len(focus["sites"])==1,
        "different exact original rawFlags root and one get16 cut")
    edge=focus["sites"][0];site=edge["site"]
    need(edge["boundary"]=="explicit_root_cut" and site["owner"]==ORIGINAL_ID and site["go_file"]==ORIGINAL and site["go_sha256"]==FILE_SHA and
        site["go_start"]==7268 and site["go_end"]==7291 and raw[7268:7291]==b"getUint16At(n.data, 12)" and
        site["call_sha256"]==sha(raw[7268:7291]) and site["invocation"]=="call" and site["kind"]=="direct_function" and
        site["target"]==CUT_ID and site["target_name"]=="getUint16At" and not site.get("generic") and not site.get("closure_depth") and
        not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"different exact actual original get16 call site")
    local=focus["root_cut_local_ir"]
    need(local["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and local["provider_authority"] is False,
        "different actual private scalar root scope")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"root_call":site,"cut":cut,"transitive_graph_complete":False}
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and all(local[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns","slice_element_alias","read_indexes","error_reads","receiver_descriptor","selected_map_lookup","loop_control","tuple_returns")) and "fragment" not in local,
            "refused private scalar root invented physical rows")
        return "original_node_rawflags_private_root_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and local["type_rows"]>0,"different actual private scalar root IR")
    report["local_ir"]={k:local[k] for k in ("type_rows","blocks","instructions","values","places","operations")}
    report["observed_physical_rows"]={k:local[k] for k in ("formal_rows","instruction_rows","value_rows","place_rows","calls","fields","returns")}
    report["physical_scalar_cut"]=exact_scalar_cut_ir(local,site,cut)
    for change in ("field","call_return"):
        copied=json.loads(json.dumps(local))
        if change=="field":copied["fields"][0]["ordinal"]=1
        else:copied["returns"][0]["inputs"]=[copied["calls"][0]["inputs"][1]]
        try:exact_scalar_cut_ir(copied,site,cut)
        except (ProbeError,KeyError,IndexError):pass
        else:raise ProbeError("accepted copied scalar root-cut receipt "+change)
    fragment=local.get("fragment")
    need(isinstance(fragment,dict) and fragment["root"]==ORIGINAL_ID,"missing requested original rawFlags fragment status")
    if fragment["status"]=="refused":
        need(isinstance(fragment.get("failure"),str) and fragment["failure"] and not fragment.get("rust_fragment") and not fragment.get("rust_types") and
            not fragment.get("cut_trait_rust") and not fragment.get("scalar_cut_result"),"different actual rawFlags renderer refusal")
        report["fragment"]={"status":"refused","failure":fragment["failure"],"copied_controls":2}
        return "original_node_rawflags_private_root_fragment_refused"
    pins,rust,types,trait=qualify_rawflags_fragment(fragment,local,report["physical_scalar_cut"],source,selection)
    for kind in ("offset","overwrite","trait"):
        copied=json.loads(json.dumps(fragment))
        if kind=="offset":
            copied["rust_fragment"]=copied["rust_fragment"].replace("(12i64)","(13i64)",1)
            copied["rust_sha256"]=sha(copied["rust_fragment"].encode())
        elif kind=="overwrite":
            copied["rust_fragment"]=copied["rust_fragment"].replace("return t_4.clone();","t_4 = 0;\nreturn t_4.clone();",1)
            copied["rust_sha256"]=sha(copied["rust_fragment"].encode())
        else:
            copied["cut_trait_rust"]=copied["cut_trait_rust"].replace("arg_1: i64","arg_1: u64",1)
            copied["cut_trait_sha256"]=sha(copied["cut_trait_rust"].encode())
        need(copied!=fragment,"different copied scalar root renderer control")
        try:qualify_rawflags_fragment(copied,local,report["physical_scalar_cut"],source,selection)
        except (ProbeError,KeyError):pass
        else:raise ProbeError("accepted copied rehashed scalar root renderer change "+kind)
    for name,raw in (("root.rs",rust),("go_memory_types.rs",types),("go_root_cut_abi.rs",trait),("fragment-pins.json",json.dumps(pins,sort_keys=True,indent=2).encode()+b"\n")):
        with (diagnostics.parent/name).open("xb") as handle:handle.write(raw)
    report["fragment"]={"status":"fragment_rendered","pins":pins,"copied_source_physical_controls":2,"copied_render_controls":3}
    return "original_node_rawflags_private_root_fragment_rendered"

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
    report = {"schema": "rg-fresh-original-node-rawflags-private-root/v1",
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
        report["outcome"]=observe_rawflags(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        return int(report["outcome"] not in ("original_node_rawflags_private_root_fragment_rendered","original_node_rawflags_private_root_ir_refused","original_node_rawflags_private_root_fragment_refused","original_node_rawflags_checked_source_refused","original_node_rawflags_root_focus_refused"))
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","physical_scalar_cut","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
