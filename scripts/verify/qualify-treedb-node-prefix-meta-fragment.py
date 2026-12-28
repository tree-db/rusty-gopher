#!/usr/bin/env python3
"""Fresh original selected Node.leafColumnarPrefixV2EnsureMeta private source/IR observation.
Exact original root and immediate checked cut declarations; no native, Rust,
startup, emitter or ASM provider authority. Metadata cache writes are source
roles only until a separate actual verified physical/runtime observation.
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

parent=Path(os.environ["RG_EXACT_NODE_SOURCE_HELPERS"]).resolve(strict=True)/"scripts/verify"
common_path=parent/"qualify-treedb-iterator-next-private-root-fragment.py"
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
PINS={
  "leafColumnarPrefixV2EnsureMeta": [
    "go.method/v1:treedb.dev/internal/node#Node.leafColumnarPrefixV2EnsureMeta",
    "internal/node/leaf.go",
    "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
    44851,
    46244,
    "320eae1b686402626ca04a3c1a8d294b983190109e2009ca95c0c7553bbb850e",
    "56ee541464cae886c5e6a1ef10745eec8066b0d9aa57eba526eb721635fdc5a3",
    "func() error"
  ],
  "Count": [
    "go.method/v1:treedb.dev/internal/node#Node.Count",
    "internal/node/node.go",
    "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    12255,
    12304,
    "e60712e46b58c7c33270c032b2b76a89bbba1d473c86271b614fcbd7f3a0bca7",
    "230cd1a7e53e9177c41fc91c99dbdf167e2bdca0db0b711d949c235c643ed46e",
    "func() uint16"
  ],
  "getUint16At": [
    "go.func/v1:treedb.dev/internal/node#getUint16At",
    "internal/node/node.go",
    "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    2157,
    2262,
    "6eb8c3c5513cf35a2503efc646cf7b443ebfed768aba11c5b7ce63562da382aa",
    "42712af63c4f2e23d5c5b58bd03b6c1ede8efd80496d95598274f08e09078d64",
    "func(b []byte, off int) uint16"
  ],
  "leafEntryRevisions": [
    "go.method/v1:treedb.dev/internal/node#Node.leafEntryRevisions",
    "internal/node/node.go",
    "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    8216,
    8361,
    "d78f9bc9604498bcdaa7b9a3fcbb13fb8208097a61202865be0fbc18a2e90247",
    "5ee5add0baaf042cc0ef34387736f8641fa89c929600a97106916ff9e988ec8c",
    "func() bool"
  ]
}
ORIGINAL_ID=PINS["leafColumnarPrefixV2EnsureMeta"][0]
SITE_ROWS=[
  [
    44917,
    44926,
    "n.Count()",
    "direct_method",
    "Count"
  ],
  [
    45270,
    45281,
    "len(n.data)",
    "builtin",
    "len"
  ],
  [
    45415,
    45425,
    "int(count)",
    "conversion",
    ""
  ],
  [
    45474,
    45484,
    "int(count)",
    "conversion",
    ""
  ],
  [
    45533,
    45543,
    "int(count)",
    "conversion",
    ""
  ],
  [
    45576,
    45586,
    "int(count)",
    "conversion",
    ""
  ],
  [
    45638,
    45660,
    "n.leafEntryRevisions()",
    "direct_method",
    "leafEntryRevisions"
  ],
  [
    45678,
    45688,
    "int(count)",
    "conversion",
    ""
  ],
  [
    45733,
    45744,
    "len(n.data)",
    "builtin",
    "len"
  ],
  [
    45790,
    45830,
    "int(getUint16At(n.data, NodeHeaderSize))",
    "conversion",
    ""
  ],
  [
    45794,
    45829,
    "getUint16At(n.data, NodeHeaderSize)",
    "direct_function",
    "getUint16At"
  ],
  [
    45872,
    45883,
    "len(n.data)",
    "builtin",
    "len"
  ]
]

def independent_source(source,selection,decls,names):
    result={}
    for name in names:
        ident,file,fsha,start,end,decl_sha,body_sha,sig=PINS[name]
        raw=physical(source/file).read_bytes()
        data=raw[start:end];row=decls.get(ident)
        need(selection["local_source_pins"][file]==sha(raw)==fsha and sha(data)==decl_sha and
            sha(data[data.index(b"{"):])==body_sha and row is not None and
            row["id"]==ident and row["go_file"]==file and row["go_sha256"]==fsha and row["go_start"]==start and row["go_end"]==end and
            row["declaration_sha256"]==decl_sha and row["body_sha256"]==body_sha and row["go_signature"]==sig and row["function"]==name and
            row["role"]==("function" if name in ("getUint16At",) else "method") and
            row["status"]=="source_checked_unprobed" and not row["generic"],"different independently pinned actual Node source declaration/body/signature "+name)
        result[name]=row
    return result

def expected_sites(raw,root):
    out={}
    for start,end,word,kind,name in SITE_ROWS:
        expected=word.encode()
        need(root["go_start"]<=start<end<=root["go_end"] and start not in out and raw[start:end]==expected,
            "different exact original selected call byte extent")
        out[start]=(end,sha(expected),kind,name)
    need(len(out)==12,"different independent original root site count")
    return out

def metadata_source_roles(source):
    raw=physical(source/"internal/node/leaf.go").read_bytes()
    node=physical(source/"internal/node/node.go").read_bytes()
    _,_,_,start,end,_,_,_=PINS["leafColumnarPrefixV2EnsureMeta"]
    body=raw[start:end]
    fields=["leafColPrefixMetaValid","leafColPrefixMetaCount","leafColPrefixValDirStart","leafColPrefixFlagsStart",
        "leafColPrefixPrefixStart","leafColPrefixRevisionStart","leafColPrefixHeaderEnd","leafColPrefixKeysBlobBase"]
    writes=re.findall(rb"\bn\.(leafColPrefix[A-Za-z]+)\s*=(?!=)",body)
    need(Counter(x.decode() for x in writes)=={name:2 for name in fields},"different exact source metadata field assignment roster")
    owner=node[node.index(b"type Node struct {"):];owner=owner[:owner.index(b"\n}\n")+2]
    need(all(len(re.findall(rb"(?m)^\s+"+name.encode()+rb"\s+[^\n]+",owner))==1 for name in fields),
        "different exact original Node metadata field declaration roster")
    need(b"if n.leafColPrefixMetaValid && n.leafColPrefixMetaCount == count {\n\t\treturn nil\n\t}" in body and
         b"if count == 0 {" in body and b"return ErrCorruptedNode" in body,"different actual checked source cache reuse and metadata bounds source")
    root=raw[PINS["leafColumnarPrefixV2EnsureMeta"][3]:PINS["leafColumnarPrefixV2EnsureMeta"][4]]
    need(root.count(b"return ErrCorruptedNode")==2,"different exact source corruption return roster")
    return {"metadata_cut_declaration":PINS["leafColumnarPrefixV2EnsureMeta"][0],"two_source_assignment_sets":dict.fromkeys(fields,2),
        "cached_count_early_return_source":True,"zero_count_source":True,"metadata_same_owner_error_return_occurrences":2,
        "physical_mutation_authority":False,"runtime_cache_mutation_observed":False}


def metadata_physical(source,local):
    # Independent source-to-physical receipt only. No runtime write,
    # cached value, error identity or provider execution is inferred.
    node=physical(source/"internal/node/node.go").read_bytes()
    raw=physical(source/ORIGINAL).read_bytes()
    start,end=421,499
    need(sha(node)==PINS["Count"][2] and node[start:end]==b'ErrCorruptedNode               = errors.New("corrupted node: invalid offsets")',
        "different exact original same-owner sentinel declaration")
    error_decl={"package":"treedb.dev/internal/node","name":"ErrCorruptedNode","go_file":"internal/node/node.go",
        "go_sha256":sha(node),"go_start":start,"go_end":end,"declaration_sha256":sha(node[start:end]),"go_type":"error"}
    expected=[(45756,45772),(45895,45911)]
    reads=sorted(local["error_reads"],key=lambda r:r["span"]["go_start"])
    need(len(reads)==2 and len({r["symbol"] for r in reads})==1 and len({r["place"] for r in reads})==2 and len({r["value"] for r in reads})==2,
        "different independent same-owner canonical error typed read roster")
    ops={(r["block"],r["index"]):r for r in local["instruction_rows"]}
    places={r["id"]:r for r in local["place_rows"]}
    vals={r["id"]:r for r in local["value_rows"]}
    returns={r["block"]:r for r in local["returns"]}
    for read,(at,after) in zip(reads,expected):
        span=read["span"];value=read["value"];place=read["place"]
        need(span=={"known":True,"go_start":at,"go_end":after} and raw[at:after]==b"ErrCorruptedNode" and
            read["declaration"]==error_decl,"different exact same-owner direct error source use")
        op=ops[(read["block"],read["instruction"])];pl=places[place]
        need(op["op"]=="load" and op["places"]==[place] and op["results"]==[value] and op["inputs"]==[] and op["span"]==span and
            pl["symbol"]==read["symbol"] and pl["name"]=="ErrCorruptedNode" and pl["span"]==span and vals[value]["span"]==span,
            "different actual authenticated source/physical same-owner error load")
        ret=returns[read["block"]]
        need(ret["inputs"]==[value] and not ret["use_result_slots"] and raw[ret["span"]["go_start"]:ret["span"]["go_end"]]==b"return ErrCorruptedNode",
            "different actual directly returned canonical error SSA")
        need(all(not (row["op"] in ("store","declare","zero") and (place in row["places"] or row.get("symbol")==read["symbol"])) for row in ops.values()),
            "different actual readonly canonical error symbol storage roster")
    names=["leafColPrefixMetaValid","leafColPrefixMetaCount","leafColPrefixValDirStart","leafColPrefixFlagsStart",
        "leafColPrefixPrefixStart","leafColPrefixRevisionStart","leafColPrefixHeaderEnd","leafColPrefixKeysBlobBase"]
    field_types=["bool","uint16"]+["int"]*6
    assignments={}
    for row in local["fields"]:
        if row["name"] not in names:continue
        ordinal=names.index(row["name"]);span=row["source_span"]
        need(row["direct_receiver"] and row["ordinal"]==11+ordinal and row["go_type"]==field_types[ordinal] and
            raw[span["go_start"]:span["go_end"]]==("n."+row["name"]).encode(),"different original checked cache field identity")
        need(row["place"] not in assignments,"duplicate actual cache field place")
        assignments[row["place"]]=row
    stores=[]
    for op in ops.values():
        touched=[assignments[p] for p in op["places"] if p in assignments]
        if op["op"]=="store" and touched:
            need(len(touched)==1 and len(op["places"])==len(op["inputs"])==1 and vals[op["inputs"][0]]["type"]==touched[0]["go_type"],
                "different actual cache field store shape")
            field=touched[0];span=op["span"]
            need(raw[span["go_start"]:span["go_end"]].startswith(("n."+field["name"]+" = ").encode()),
                "different actual original cache field assignment source")
            stores.append({"field":field["name"],"ordinal":field["ordinal"],"place":field["place"],"value":op["inputs"][0],
                "block":op["block"],"instruction":op["index"],"span":span})
        elif touched:need(op["op"]=="load","different unexpected actual cache field storage use")
    need(Counter(x["field"] for x in stores)==dict.fromkeys(names,2),"different exact actual two cache-field assignment rosters")
    return {"same_owner_direct_return_error_reads":reads,"cache_field_stores":stores,"cache_field_stores_verified":16,
        "runtime_cache_behavior_observed":False,"error_identity_startup_provider_authority":False}
 
def verify_metadata_fragment(ir,cutmap,source,local_pins):
    frag=ir.get("fragment")
    need(isinstance(frag,dict) and frag.get("schema")=="go2rust-focused-root-cut-rust-fragment/v1" and frag.get("root")==ORIGINAL_ID and
        frag.get("cut_implementation_authority") is False and frag.get("application_authority") is False and frag.get("full_go_layout") is False,
        "different exact private metadata fragment scope")
    if frag.get("status")=="refused":
        need(isinstance(frag.get("failure"),str) and frag["failure"] and not frag.get("rust_fragment") and not frag.get("cuts") and
            not frag.get("error_read_cuts") and not frag.get("unnamed_error_result"),"refused source fragment presented generated rows")
        return {"status":"refused","reason":frag["failure"]}
    need(frag.get("status")=="fragment_rendered" and frag.get("full_root_control") is True and frag.get("error_nilness_only") is True and
        frag.get("explicit_unsupported_panic_edges")==0 and not frag.get("named_error_result"),"different actual metadata generated source control")
    for key,digest in (("rust_fragment","rust_sha256"),("rust_types","rust_types_sha256"),("cut_trait_rust","cut_trait_sha256")):
        need(isinstance(frag.get(key),str) and 0<len(frag[key].encode())<=128*1024 and sha(frag[key].encode())==frag.get(digest),
            "different actual generated metadata source bytes: "+key)
    raw=frag["rust_fragment"];symbol=frag["rust_symbol"]
    need(re.fullmatch(r"s_[0-9]+_[A-Za-z0-9_]+",symbol) and raw.startswith("pub fn "+symbol+"<Cut: crate::go_root_cut_abi::RootCuts>(") and
        frag["receiver"]["go_type"]=="*treedb.dev/internal/node.Node" and not frag.get("params") and
        frag["results"]==[{"go_type":"error","rust_type":"crate::go_root_cut_abi::RootCutError"}],"different original exact metadata root ABI")
    cuts=frag.get("cuts",[])
    actual_cuts={row["declaration"]["id"]:row for row in cuts}
    need(len(cuts)==len(actual_cuts)==3 and set(actual_cuts)==set(cutmap) and all(row["calls"]==1 for row in cuts),
        "different complete generated metadata cut ABI")
    common.verify_fragment_cuts(ir,actual_cuts)
    expected_trait="#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\nimpl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\npub trait RootCuts: 'static {\n"
    need([row["symbol"] for row in cuts]==sorted(row["symbol"] for row in cuts),"different exact cut trait order")
    for row in cuts:
        ident=row["declaration"]["id"];need(row["declaration"]==cutmap[ident] and row["needs_independent_implementation"] is True and
            row["rust_name"]=="cut_"+str(row["symbol"]) and raw.count("Cut::"+row["rust_name"]+"(")==1,"different actual metadata cut source")
        args=(["receiver: "+row["receiver"]["rust_type"]] if row.get("receiver") else [])+[f"arg_{i}: "+arg["rust_type"] for i,arg in enumerate(row["params"])]
        result=[arg["rust_type"] for arg in row["results"]]
        ret="()" if not result else (result[0] if len(result)==1 else "("+", ".join(result)+")")
        expected_trait+="    fn "+row["rust_name"]+"("+", ".join(args)+") -> "+ret+";\n"
    error_cuts=frag.get("error_read_cuts",[]);reads=ir["error_reads"]
    need(len(error_cuts)==1 and len(reads)==2,"different complete same-owner per-site error reader")
    ec=error_cuts[0]
    need(ec["calls"]==2 and all(ec["declaration"]==r["declaration"] and ec["symbol"]==r["symbol"] for r in reads) and
        ec["rust_name"]=="read_error_"+str(ec["symbol"]) and ec["result"]==frag["results"][0] and
        ec["needs_independent_implementation"] is True and raw.count("Cut::"+ec["rust_name"]+"()")==2,"different exact same-owner checked reader ABI")
    expected_trait+="    fn "+ec["rust_name"]+"() -> "+ec["result"]["rust_type"]+";\n}\n"
    need(frag["cut_trait_rust"]==expected_trait,"different complete independently reconstructed metadata trait")
    records=frag.get("records",[]);need(len(records)==1,"different exact original Node projected record roster")
    record=records[0];node=physical(source/"internal/node/node.go").read_bytes()
    start,end=3446,4190;decl=node[start:end]
    need(record["go_type"]=="treedb.dev/internal/node.Node" and record["go_file"]=="internal/node/node.go" and
        record["go_sha256"]==local_pins[record["go_file"]]==sha(node) and record["go_start"]==start and record["go_end"]==end and
        decl.startswith(b"Node struct {") and decl.endswith(b"}") and node[start-6:start]==b"\ntype " and
        record["declaration_sha256"]==sha(decl) and record["disposition"]=="root_field_projection" and
        re.fullmatch(r"Record_[0-9]+",record["rust_name"]),"different exact original Node TypeSpec")
    fields=record["fields"]
    original=[]
    for line in decl.decode().splitlines()[1:-1]:
        line=line.split("//",1)[0].strip()
        if not line:continue
        name,typ=line.split()
        if typ=="page.PageType":typ="treedb.dev/engine/page.PageType"
        elif typ in ("leafEntryLayout","internalBaseDeltaMeta"):typ="treedb.dev/internal/node."+typ
        original.append((name,typ))
    need(len(original)==len(fields)==23 and [r["ordinal"] for r in fields]==list(range(23)) and
        [(r["go_name"],r["go_type"]) for r in fields]==original,"different complete original Node checked field roster")
    projected={0,*range(11,19)}
    for row in fields:
        ordinal=row["ordinal"]
        need(row["disposition"]==("root_projected" if ordinal in projected else "omitted_nonobserved"),"different exact Node field projection")
        if ordinal in projected:
            expected_type="crate::go_memory::Slice<u8>" if ordinal==0 else ("bool" if ordinal==11 else ("u16" if ordinal==12 else "i64"))
            need(row["rust_name"]=="f_"+str(ordinal)+"_g_"+row["go_name"] and row["rust_type"]==expected_type,"different exact Node projected field ABI")
        else:need(not row.get("rust_name") and not row.get("rust_type"),"unobserved original Node field emitted")
    reconstructed="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+record["rust_name"]+" {\n"+"".join(
        "    pub "+r["rust_name"]+": "+r["rust_type"]+",\n" for r in fields if r["ordinal"] in projected)+"}\n"
    need(sha(reconstructed.encode())==record["rust_sha256"] and frag["rust_types"]==reconstructed+"\n" and
        frag["receiver"]["rust_type"]=="crate::go_memory::Ptr<crate::go_memory_types::"+record["rust_name"]+">",
        "different complete exact generated Node record module/receiver")
    writes=frag.get("writes",[]);need(len(writes)==16,"different complete actual metadata writes")
    common.verify_complete_projected_writes(ir,writes)
    actual=metadata_physical(source,ir)
    expected={(x["block"],x["instruction"],x["place"],x["value"],x["ordinal"],x["span"]["go_start"]) for x in actual["cache_field_stores"]}
    need({(x["block"],x["instruction"],x["field"]["place"],x["value"],x["field"]["ordinal"],x["source_span"]["go_start"]) for x in writes}==expected,
        "different independent original cache source/physical write roster")
    proof=frag.get("unnamed_error_result")
    need(isinstance(proof,dict) and proof["entry"]>0 and proof["type_id"]>0 and len(proof["returns"])==len(ir["returns"])==5,
        "different exact unnamed original metadata return roster")
    blocks={}
    for line in raw.splitlines():
        x=line.strip()
        if x.endswith(" => {") and x[:-5].isdigit():
            key=int(x[:-5]);need(key not in blocks,"duplicate actual emitted dispatch block");blocks[key]=[]
        elif blocks:blocks[next(reversed(blocks))].append(x)
    need(set(blocks)==set(range(1,ir["blocks"]+1)) and raw.count(f"let mut pc: u32 = {proof['entry']};")==1,
        "different complete emitted metadata dispatch/entry")
    source_raw=physical(source/ORIGINAL).read_bytes()
    term={r["block"]:r for r in ir["returns"]}
    ops={(r["block"],r["index"]):r for r in ir["instruction_rows"]}
    read_by_value={r["value"]:r for r in reads}
    nil_count=0;used=set()
    for rr in proof["returns"]:
        value=rr["value"];block=rr["block"];ret=term[block];op=ops[(block,rr["instruction"])]
        need(block not in used and rr["source"]==ret["span"] and ret["inputs"]==[value] and not ret["use_result_slots"] and
            op["results"]==[value] and op["span"]==rr["error_source"],"different independent physical unnamed error result")
        used.add(block)
        word=source_raw[rr["error_source"]["go_start"]:rr["error_source"]["go_end"]]
        if rr["kind"]=="canonical_nil":
            need(word==b"nil" and op["op"]=="zero" and not op.get("symbol") and not op["places"] and not op["inputs"],"different actual canonical nil return")
            sample=f"t_{value} = crate::go_root_cut_abi::RootCutError::Nil;";nil_count+=1
        else:
            read=read_by_value[value]
            need(rr["kind"]=="independent_error_read" and word==b"ErrCorruptedNode" and rr["error_read_symbol"]==ec["symbol"]==read["symbol"] and
                read["block"]==block and read["instruction"]==rr["instruction"] and op["op"]=="load" and op["places"]==[read["place"]],
                "different actual independent same-owner read return")
            sample=f"t_{value} = Cut::{ec['rust_name']}();"
        returned=f"return t_{value}.clone();"
        lines=blocks[block]
        need(lines.count(sample)==lines.count(returned)==1 and lines.index(sample)<lines.index(returned),
            "different exact actual generated metadata sampled error return")
    need(nil_count==3 and used==set(term) and raw.count("return ")==5,"different all actual emitted metadata returns")
    for w in writes:
        field=w["field"];suffix=f".store((t_{w['value']}).clone());"
        matches=[line for line in blocks[w["block"]] if line.endswith(suffix) and ("f_"+str(field["ordinal"])+"_g_"+field["name"]) in line]
        need(len(matches)==1,"different actual emitted metadata cache store")
    assets=frag.get("runtime_assets",[])
    need(len(assets)==len({r["path"] for r in assets}) and {r["path"] for r in assets} in
        ({"go_memory.rs","go_callable.rs"},{"go_memory.rs","go_callable.rs","typed_ir_runtime.rs"}),"different actual private metadata runtime assets")
    return {"status":"fragment_rendered","rust_symbol":symbol,"rust_sha256":frag["rust_sha256"],"rust_types_sha256":frag["rust_types_sha256"],
        "cut_trait_sha256":frag["cut_trait_sha256"],"records":1,"projected_fields":9,"cache_writes":16,"cuts":3,"cut_calls":3,
        "error_read_calls":2,"unnamed_error_returns":5,"runtime_assets":assets,"full_go_layout":False,
        "startup_application_provider_error_identity_authority":False}

def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls") and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented focus")
        return "original_node_prefix_meta_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_root_cut_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and focus.get("cut_declarations",[])==[] and not focus.get("root_cut_local_ir"),
            "incomplete focus invented root graph")
        return "original_node_prefix_meta_root_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False,
            "root_independently_source_checked":root is not None}
    return None

def check_graph_free_classification():
    incomplete={"diagnostic_roster_complete":False,"failure":"neutral incomplete checked roster"}
    complete={"diagnostic_roster_complete":True}
    unavailable={"status":"root_unavailable","failure":"neutral unavailable root","bodies":[],"sites":[]}
    got=graph_free_boundary(incomplete,None,None)
    need(got[0]=="original_node_prefix_meta_checked_source_refused" and got[1]["failure"]==incomplete["failure"],
        "different source-only incomplete diagnostic control")
    got=graph_free_boundary(complete,unavailable,None)
    need(got[0]=="original_node_prefix_meta_root_focus_refused" and not got[1]["root_independently_source_checked"],
        "different source-only unavailable root control")
    forged=dict(unavailable,bodies=[{}])
    try:graph_free_boundary(complete,forged,None)
    except ProbeError:pass
    else:raise ProbeError("incomplete source refusal accepted invented graph")
 

def observe_private_root(diagnostics,reject,selection,receipt,report,source):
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
        admission.get("diagnostic_focus_cut_fragment") is True and admission["typecheck_started"] is False and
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
    need(selection["local_source_pins"][ORIGINAL]==sha(raw)==PINS["leafColumnarPrefixV2EnsureMeta"][2],"different exact selected original leaf source")
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["root_cuts_only"] is True and focus["root_cut_local_ir_requested"] is True and
        focus.get("root_cut_fragment_requested") is True and not focus.get("local_body_requested") and not focus.get("local_body") and
        focus["complete_direct_static_census"] is False,"different exact root-only Node source IR route")
    root=None
    if ORIGINAL_ID in decls:
        root=independent_source(source,selection,decls,["leafColumnarPrefixV2EnsureMeta"])["leafColumnarPrefixV2EnsureMeta"]
        report["checked_source"]["root"]=root
    boundary=graph_free_boundary(checked,focus,root)
    if boundary is not None:
        outcome,report["focus"]=boundary
        return outcome
    need(root is not None,"complete selected metadata root lacks independently checked declaration")
    exact=independent_source(source,selection,decls,PINS)
    expected=expected_sites(raw,root)
    sites,cuts=focus["sites"],focus.get("cut_declarations",[])
    cutmap={r["id"]:r for r in cuts}
    names=[n for n in PINS if n!="leafColumnarPrefixV2EnsureMeta"]
    need(focus["status"]=="complete_root_cut_census" and not focus.get("failure") and focus["bodies"]==[root] and
        len(sites)==len(expected) and cuts==sorted([exact[n] for n in names],key=lambda r:r["id"]) and len(cutmap)==len(cuts)==3,
        "different exact original selected root and three checked cuts")
    actual_starts=[];cut_counts=Counter();method_selection={}
    for edge in sites:
        site=edge["site"];start,end=site["go_start"],site["go_end"]
        need(start in expected and start not in actual_starts and site["owner"]==ORIGINAL_ID and site["go_file"]==ORIGINAL and
            site["go_sha256"]==PINS["leafColumnarPrefixV2EnsureMeta"][2] and site["invocation"]=="call" and
            not site.get("generic") and not site.get("closure_depth"),"different exact original metadata root site geometry")
        end_pin,site_sha,kind,name=expected[start]
        need(end==end_pin and sha(raw[start:end])==site_sha==site["call_sha256"] and site["kind"]==kind,
            "different actual checked metadata root call source bytes/type")
        actual_starts.append(start)
        if kind.startswith("direct_"):
            ident=PINS[name][0]
            need(site["target_name"]==name and site["target"]==ident and ident in cutmap and edge["boundary"]=="explicit_root_cut",
                "different independently checked immediate Node cut")
            cut_counts[name]+=1
            if kind=="direct_method":
                sel=site.get("selection",[])
                need(site["receiver"]=="*treedb.dev/internal/node.Node" and len(sel)==1 and type(sel[0]) is int and sel[0]>=0 and
                    site.get("selection_indirect") is True,"different actual direct checked Node receiver selection")
                if name in method_selection:need(method_selection[name]==sel,"different repeated actual selected Node method identity")
                method_selection[name]=sel
            else:need(not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"different direct function selection")
        else:
            need(not site.get("target") and not edge.get("boundary") and not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),
                "different actual metadata root builtin/conversion boundary")
            if kind=="builtin":need(site["target_name"]==name,"different actual checked builtin")
    need(actual_starts==list(expected) and cut_counts=={"Count":1,"leafEntryRevisions":1,"getUint16At":1},
        "different complete actual immediate source cut roster/order")
    local=focus["root_cut_local_ir"]
    need(local["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and local["provider_authority"] is False,
        "different actual private metadata root IR scope")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":len(sites),"cut_declarations":cuts,
        "root_calls":sites,"cut_counts":dict(cut_counts),"method_selection":method_selection,"transitive_graph_complete":False}
    report["metadata_source_roles"]=metadata_source_roles(source)
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and
            all(local[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns","slice_element_alias","read_indexes","error_reads","receiver_descriptor")),
            "refused private metadata IR presented invented physical rows")
        return "original_node_prefix_meta_private_root_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and all(type(local[k]) is int and 0<local[k] for k in ("type_rows","blocks","instructions","values","places")) and
        len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
        Counter(r["op"] for r in local["instruction_rows"])==local["operations"] and len(local["calls"])==sum(cut_counts.values()),
        "different actual independently bounded structural metadata IR receipt")
    actual_calls={(r["site"]["go_start"],r["site"]["go_end"],r["site"]["target"]) for r in local["calls"]}
    expected_calls={(r["site"]["go_start"],r["site"]["go_end"],r["site"]["target"]) for r in sites if r["site"]["kind"].startswith("direct_")}
    need(actual_calls==expected_calls and all(r["declaration"]==cutmap[r["site"]["target"]] for r in local["calls"]),
        "different actual structural metadata IR checked cut target census")
    report["metadata_physical"]=metadata_physical(source,local)
    report["local_ir"]={k:local[k] for k in ("type_rows","blocks","instructions","values","places","operations")}
    report["fragment"]=verify_metadata_fragment(local,cutmap,source,selection["local_source_pins"])
    return "original_node_prefix_meta_private_root_fragment_rendered" if report["fragment"]["status"]=="fragment_rendered" else "original_node_prefix_meta_private_root_fragment_refused"

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True)
    parser.add_argument("--compiler", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--require-fragment", action="store_true", help="require actual private generated source, no Rust execution")
    args = parser.parse_args()
    source = physical(Path(args.source), directory=True)
    compiler = physical(Path(args.compiler))
    go = physical(Path(args.go))
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
         not out.exists() and not out.is_relative_to(source), "output must be fresh, physical, and outside original checkout")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-node-prefix-meta-fragment/v1",
              "compiler_sha256": sha(compiler.read_bytes()),
              "native_original_executed": False, "rust_application_built_or_executed": False,
              "outcome": "incomplete"}
    exit_code = 1
    try:
        check_graph_free_classification()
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
        report["outcome"]=observe_private_root(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        return int(args.require_fragment and report["outcome"]!="original_node_prefix_meta_private_root_fragment_rendered")
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","metadata_source_roles","metadata_physical","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
