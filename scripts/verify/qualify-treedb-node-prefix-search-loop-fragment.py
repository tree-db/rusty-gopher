#!/usr/bin/env python3
"""Fresh original selected Node.searchLeafColumnarPrefixV2 private source/IR observation.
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
  "searchLeafColumnarPrefixV2": [
    "go.method/v1:treedb.dev/internal/node#Node.searchLeafColumnarPrefixV2",
    "internal/node/leaf.go",
    "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
    68673,
    70535,
    "902f3bd4310e6d26f368e9bc4b0878057835e571c4633b407eb33584fb78c3f7",
    "0ff87e5e406c8378a209b338acb7a183b40ea11b04b97e608f7f15790585715f",
    "func(key []byte) (uint16, bool, error)"
  ],
  "compareLeafKey": [
    "go.func/v1:treedb.dev/internal/node#compareLeafKey",
    "internal/node/leaf.go",
    "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
    939,
    3132,
    "33c1c5cb3935771fa9059318b70a7554847783f14fc832f1f40c9d9159b34c7f",
    "1d105f4d848e55486e48b4aff703e3f9eaec428d845acc19aba94887f2128b69",
    "func(a []byte, b []byte) int"
  ],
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
  "searchLeafColumnarPrefixV2BlockWithMeta": [
    "go.method/v1:treedb.dev/internal/node#Node.searchLeafColumnarPrefixV2BlockWithMeta",
    "internal/node/leaf.go",
    "a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0",
    63532,
    66354,
    "383a5cf74eb8f0c01eef1dd6905e209b68ec07b213c27e5786070d0182dad682",
    "7fccc8c54796cd9f49ce8b3269bb6710500bb7b8b0083ec47d237ef787af2567",
    "func(data []byte, count uint16, keysBlobBase int, prefixStart int, blockStart uint16, blockEnd uint16, target []byte) (uint16, bool, error)"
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
  "Count": [
    "go.method/v1:treedb.dev/internal/node#Node.Count",
    "internal/node/node.go",
    "44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33",
    12255,
    12304,
    "e60712e46b58c7c33270c032b2b76a89bbba1d473c86271b614fcbd7f3a0bca7",
    "230cd1a7e53e9177c41fc91c99dbdf167e2bdca0db0b711d949c235c643ed46e",
    "func() uint16"
  ]
}
ORIGINAL_ID=PINS["searchLeafColumnarPrefixV2"][0]
SITE_ROWS=[
  [
    68762,
    68796,
    "n.leafColumnarPrefixV2EnsureMeta()",
    "direct_method",
    "leafColumnarPrefixV2EnsureMeta"
  ],
  [
    68864,
    68873,
    "n.Count()",
    "direct_method",
    "Count"
  ],
  [
    69036,
    69046,
    "int(count)",
    "conversion",
    ""
  ],
  [
    69065,
    69074,
    "len(data)",
    "builtin",
    "len"
  ],
  [
    69147,
    69157,
    "int(count)",
    "conversion",
    ""
  ],
  [
    69211,
    69220,
    "len(data)",
    "builtin",
    "len"
  ],
  [
    69307,
    69403,
    "n.searchLeafColumnarPrefixV2BlockWithMeta(data, count, keysBlobBase, prefixStart, 0, count, key)",
    "direct_method",
    "searchLeafColumnarPrefixV2BlockWithMeta"
  ],
  [
    69461,
    69471,
    "int(count)",
    "conversion",
    ""
  ],
  [
    69587,
    69608,
    "int(uint(lo+hi) >> 1)",
    "conversion",
    ""
  ],
  [
    69591,
    69602,
    "uint(lo+hi)",
    "conversion",
    ""
  ],
  [
    69618,
    69640,
    "uint16(mid * interval)",
    "conversion",
    ""
  ],
  [
    69718,
    69726,
    "int(idx)",
    "conversion",
    ""
  ],
  [
    69743,
    69773,
    "int(getUint16At(data, keyOff))",
    "conversion",
    ""
  ],
  [
    69747,
    69772,
    "getUint16At(data, keyOff)",
    "direct_function",
    "getUint16At"
  ],
  [
    69786,
    69795,
    "len(data)",
    "builtin",
    "len"
  ],
  [
    69829,
    69861,
    "int(getUint16At(data, keyOff+2))",
    "conversion",
    ""
  ],
  [
    69833,
    69860,
    "getUint16At(data, keyOff+2)",
    "direct_function",
    "getUint16At"
  ],
  [
    69928,
    69937,
    "len(data)",
    "builtin",
    "len"
  ],
  [
    70003,
    70049,
    "int(getUint16At(data, prefixStart+int(idx)*2))",
    "conversion",
    ""
  ],
  [
    70007,
    70048,
    "getUint16At(data, prefixStart+int(idx)*2)",
    "direct_function",
    "getUint16At"
  ],
  [
    70037,
    70045,
    "int(idx)",
    "conversion",
    ""
  ],
  [
    70154,
    70176,
    "compareLeafKey(k, key)",
    "direct_function",
    "compareLeafKey"
  ],
  [
    70257,
    70266,
    "uint16(0)",
    "conversion",
    ""
  ],
  [
    70296,
    70324,
    "uint16((pos - 1) * interval)",
    "conversion",
    ""
  ],
  [
    70354,
    70370,
    "uint16(interval)",
    "conversion",
    ""
  ],
  [
    70425,
    70533,
    "n.searchLeafColumnarPrefixV2BlockWithMeta(data, count, keysBlobBase, prefixStart, blockStart, blockEnd, key)",
    "direct_method",
    "searchLeafColumnarPrefixV2BlockWithMeta"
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
            row["role"]==("function" if name in ("compareLeafKey","getUint16At") else "method") and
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
    need(len(out)==26,"different independent original root site count")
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
    root=raw[PINS["searchLeafColumnarPrefixV2"][3]:PINS["searchLeafColumnarPrefixV2"][4]]
    need(root.count(b"return 0, false, ErrCorruptedNode")==4,"different exact source corruption return roster")
    return {"metadata_cut_declaration":PINS["leafColumnarPrefixV2EnsureMeta"][0],"two_source_assignment_sets":dict.fromkeys(fields,2),
        "cached_count_early_return_source":True,"zero_count_source":True,"lower_same_owner_error_return_occurrences":4,
        "physical_mutation_authority":False,"runtime_cache_mutation_observed":False}


def lower_loop_physical(source,local):
    raw=physical(source/ORIGINAL).read_bytes()
    loop=local["loop_control"]
    need(loop["span"]=={"known":True,"go_start":69564,"go_end":70229} and raw[69564:69577]==b"for lo < hi {" and loop["comparison"]=="<",
        "different exact original condition-only source loop")
    roles=[loop[k] for k in ("entry","header","body","post","done","normal_body_exit")]
    need(all(type(x)is int and 0<x<=local["blocks"] for x in roles) and len(set(roles))==6,"different complete actual loop CFG roles")
    ops={(r["block"],r["index"]):r for r in local["instruction_rows"]}
    places={r["id"]:r for r in local["place_rows"]}
    values={r["id"]:r for r in local["value_rows"]}
    producers={v:r for r in ops.values() for v in r["results"]}
    predicate=producers[loop["predicate"]]
    need(predicate["block"]==loop["header"] and predicate["op"]=="binary" and predicate["token"]=="<" and
        predicate["inputs"]==loop["operands"] and len(loop["operands"])==2 and predicate["span"]=={"known":True,"go_start":69568,"go_end":69575},
        "different actual checked source loop header comparison")
    symbols={}
    for value,name,begin,end in zip(loop["operands"],("lo","hi"),(69568,69573),(69570,69575)):
        op=producers[value]
        need(op["op"]=="load" and len(op["places"])==1 and op["block"]==loop["header"] and op["index"]<predicate["index"] and
            raw[begin:end]==name.encode() and op["span"]==values[value]["span"]=={"known":True,"go_start":begin,"go_end":end},
            "different actual sampled original condition operand")
        place=places[op["places"][0]]
        need(place["name"]==name and place["kind"]=="symbol" and place["symbol"]>0,"different actual source condition storage")
        symbols[name]=place["symbol"]
    need(symbols["lo"]!=symbols["hi"],"different exact condition storage identities")
    expected_stores={(69539,69546):("lo",True,b"lo := 0"),(69548,69562):("hi",True,b"hi := restarts"),
        (69664,69672):("hi",False,b"hi = mid"),(70187,70199):("lo",False,b"lo = mid + 1"),(70214,70222):("hi",False,b"hi = mid")}
    seen=set()
    for write in loop["stores"]:
        key=(write["span"]["go_start"],write["span"]["go_end"])
        need(key in expected_stores and key not in seen,"different actual loop condition-variable source write");seen.add(key)
        name,initial,source_text=expected_stores[key]
        op=ops[(write["block"],write["instruction"])];pl=places[write["place"]]
        need(raw[key[0]:key[1]]==source_text and write["initial"] is initial and (write["block"]==loop["entry"])==initial and
            write["symbol"]==symbols[name]==pl["symbol"] and pl["name"]==name and
            op["op"]=="store" and op["places"]==[write["place"]] and op["inputs"]==[write["value"]] and op["span"]==write["span"] and
            producers[write["value"]]["block"]==write["block"] and producers[write["value"]]["index"]<write["instruction"],
            "different actual source/physical sampled loop variable write")
    need(seen==set(expected_stores),"different complete actual loop mutation receipt")
    cont=loop["continues"]
    need(len(cont)==1 and cont[0]["span"]=={"known":True,"go_start":69676,"go_end":69684} and raw[69676:69684]==b"continue" and
        cont[0]["target"]==loop["post"] and cont[0]["block"] not in roles,"different exact same-loop continue-to-post source/CFG receipt")
    returns={r["block"]:r for r in local["returns"]}
    tuple_rows=local["tuple_returns"]
    expected_tuple={(69300,69403):(69307,69403),(70418,70533):(70425,70533)}
    need(len(tuple_rows)==2,"different complete direct tuple return roster")
    used=set()
    for row in tuple_rows:
        s0=row["span"];cr=row["call_span"];key=(s0["go_start"],s0["go_end"])
        need(key in expected_tuple and key not in used and expected_tuple[key]==(cr["go_start"],cr["go_end"]) and raw[key[0]:cr["go_start"]]==b"return ",
            "different actual direct tuple-expanded source return");used.add(key)
        op=ops[(row["block"],row["instruction"])];ret=returns[row["block"]]
        need(op["op"]=="call" and op["span"]==cr and op["results"]==row["results"]==ret["inputs"] and
            ret["span"]==s0 and not ret["use_result_slots"] and len(row["results"])==3 and
            [values[v]["type"] for v in row["results"]]==["uint16","bool","error"],
            "different exact actual direct checked cut result tuple")
    errors=local["error_reads"];need(len(errors)==4 and len({r["symbol"] for r in errors})==1,"different direct same-owner error return census")
    node=physical(source/"internal/node/node.go").read_bytes()
    error_decl={"package":"treedb.dev/internal/node","name":"ErrCorruptedNode","go_file":"internal/node/node.go",
        "go_sha256":sha(node),"go_start":421,"go_end":499,"declaration_sha256":sha(node[421:499]),"go_type":"error"}
    for row in errors:
        sp=row["span"];op=ops[(row["block"],row["instruction"])];ret=returns[row["block"]]
        need(row["declaration"]==error_decl and raw[sp["go_start"]:sp["go_end"]]==b"ErrCorruptedNode" and
            op["op"]=="load" and op["places"]==[row["place"]] and op["results"]==[row["value"]] and
            ret["inputs"][-1]==row["value"] and not ret["use_result_slots"],"different direct returned original same-owner error sample")
    return {"loop_control":loop,"direct_tuple_returns":tuple_rows,"same_owner_error_returns":errors,"runtime_or_emission_authority":False}
 
def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls") and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented focus")
        return "original_node_prefix_search_loop_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_root_cut_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and focus.get("cut_declarations",[])==[] and not focus.get("root_cut_local_ir"),
            "incomplete focus invented root graph")
        return "original_node_prefix_search_loop_root_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False,
            "root_independently_source_checked":root is not None}
    return None

def check_graph_free_classification():
    incomplete={"diagnostic_roster_complete":False,"failure":"neutral incomplete checked roster"}
    complete={"diagnostic_roster_complete":True}
    unavailable={"status":"root_unavailable","failure":"neutral unavailable root","bodies":[],"sites":[]}
    got=graph_free_boundary(incomplete,None,None)
    need(got[0]=="original_node_prefix_search_loop_checked_source_refused" and got[1]["failure"]==incomplete["failure"],
        "different source-only incomplete diagnostic control")
    got=graph_free_boundary(complete,unavailable,None)
    need(got[0]=="original_node_prefix_search_loop_root_focus_refused" and not got[1]["root_independently_source_checked"],
        "different source-only unavailable root control")
    forged=dict(unavailable,bodies=[{}])
    try:graph_free_boundary(complete,forged,None)
    except ProbeError:pass
    else:raise ProbeError("incomplete source refusal accepted invented graph")
 

def lower_fragment(source,local,report):
    fragment=local.get("fragment")
    need(isinstance(fragment,dict) and fragment["root"]==ORIGINAL_ID,"missing actual requested lower root source fragment")
    if fragment["status"]=="refused":
        need(isinstance(fragment.get("failure"),str) and fragment["failure"] and not fragment.get("rust_fragment") and
            not fragment.get("rust_types") and not fragment.get("cut_trait_rust") and not fragment.get("unnamed_tuple_result"),"refused lower source invented emitted authority")
        report["fragment_status"]="refused";report["fragment_failure"]=fragment["failure"]
        return "original_node_prefix_search_loop_private_root_fragment_refused"
    need(fragment["status"]=="fragment_rendered" and not fragment.get("failure") and fragment["full_root_control"] and
        fragment["error_nilness_only"] and not fragment["full_go_layout"] and not fragment["cut_implementation_authority"] and not fragment["application_authority"] and not fragment.get("named_error_result") and
        not fragment.get("unnamed_error_result"),"different exact private lower generated source authority")
    raw=physical(source/ORIGINAL).read_bytes()
    body=fragment["rust_fragment"];types=fragment["rust_types"];trait=fragment["cut_trait_rust"]
    for text,digest in ((body,fragment["rust_sha256"]),(types,fragment["rust_types_sha256"]),(trait,fragment["cut_trait_sha256"])):
        need(isinstance(text,str) and 0<len(text.encode())<128<<10 and sha(text.encode())==digest,"different actual generated source bytes")
    need(body.startswith("pub fn "+fragment["rust_symbol"]+"<Cut: crate::go_root_cut_abi::RootCuts>(") and
        len(fragment["results"])==3 and [r["go_type"] for r in fragment["results"]]==["uint16","bool","error"] and
        [r["rust_type"] for r in fragment["results"]]==["u16","bool","crate::go_root_cut_abi::RootCutError"],"different actual private unnamed tuple ABI")
    p=fragment["unnamed_tuple_result"];returns={r["block"]:r for r in local["returns"]}
    ops={(r["block"],r["index"]):r for r in local["instruction_rows"]};vals={r["id"]:r for r in local["value_rows"]}
    need(len(p["type_ids"])==3 and len(p["returns"])==len(returns)==8 and len(p["error_locals"])==1 and
        len(fragment["cuts"])==5 and sum(c["calls"] for c in fragment["cuts"])==8 and len(fragment["error_read_cuts"])==1 and
        fragment["error_read_cuts"][0]["calls"]==4,"different complete lower tuple/cut/read receipt")
    expected=Counter({"direct_cut_tuple":2,"canonical_nil":1,"independent_error_read":4,"guarded_cut_local_error":1})
    need(Counter(r["error_kind"] for r in p["returns"])==expected,"different actual original tuple error categories")
    need(body.count("let mut pc: u32 = %d;"%p["entry"])==1,"different actual rendered entry")
    arms={};block=None
    for line in body.splitlines():
        m=re.fullmatch(r"(\d+) => \{",line.strip())
        if m:
            block=int(m.group(1));need(block not in arms,"duplicated actual rendered dispatch arm");arms[block]=[]
        elif block is not None:arms[block].append(line.strip())
    need(set(arms)==set(range(1,local["blocks"]+1)),"different actual generated control block roster")
    cfg=local["dispatch_control"]
    need(cfg["entry"]==p["entry"] and len(cfg["terms"])==local["blocks"] and {x["block"] for x in cfg["terms"]}==set(arms),"different complete checked dispatch control")
    for term in cfg["terms"]:
        b=term["block"];kind=term["kind"];targets=term["targets"];inputs=term["inputs"]
        need(not term["use_result_slots"],"different actual unnamed control result")
        actual=[x for x in arms[b] if x.startswith("pc = ")]
        if kind=="jump":need(len(targets)==1 and not inputs and actual==["pc = %d;"%targets[0]],"different actual exact checked jump")
        elif kind=="branch":need(len(targets)==2 and len(inputs)==1 and actual==["pc = if t_%d { %d } else { %d };"%(inputs[0],targets[0],targets[1])],"different actual exact checked branch polarity")
        else:need(kind in ("return","unreachable") and not targets and not actual,"different actual checked terminal block")
    seen=set()
    for row in p["returns"]:
        b=row["block"];ret=returns[b];sp=row["source"];esp=row["error_source"];ids=row["values"]
        need(b not in seen and sp==ret["span"] and ids==ret["inputs"] and not ret["use_result_slots"] and
            [vals[x]["type"] for x in ids]==["uint16","bool","error"],"different checked and rendered original tuple return")
        seen.add(b)
        expected_return="return ("+", ".join("t_%d.clone()"%v for v in ids)+");"
        need(arms[b].count(expected_return)==1 and sum(x.startswith("return ") for x in arms[b])==1,"different emitted exact tuple return sample order")
        expr=raw[esp["go_start"]:esp["go_end"]];kind=row["error_kind"]
        if kind=="direct_cut_tuple":
            need(raw[sp["go_start"]:esp["go_start"]]==b"return " and expr.startswith(b"n.searchLeafColumnarPrefixV2BlockWithMeta("),"different original expanded cut tuple")
        else:
            need(expr=={"canonical_nil":b"nil","independent_error_read":b"ErrCorruptedNode","guarded_cut_local_error":b"err"}[kind],"different original sampled tuple error expression")
    localerr=p["error_locals"][0]
    c=ops[(localerr["cut_block"],localerr["cut_instruction"])]
    d=ops[(localerr["cut_block"],localerr["declare_instruction"])]
    w=ops[(localerr["cut_block"],localerr["store_instruction"])]
    l=ops[(localerr["cut_block"],localerr["condition_load"])]
    g=ops[(localerr["cut_block"],localerr["predicate_instruction"])]
    r=ops[(localerr["return_block"],localerr["return_load"])]
    need(c["op"]=="call" and c["results"]==[localerr["cut_value"]] and d["op"]=="declare" and d["symbol"]==localerr["symbol"] and
        w["op"]=="store" and w["places"]==[localerr["store_place"]] and w["inputs"]==[localerr["cut_value"]] and
        l["op"]=="load" and l["results"]==[localerr["condition_value"]] and g["op"]=="is_nil" and g["token"]=="!=" and
        g["inputs"]==[localerr["condition_value"]] and g["results"]==[localerr["predicate"]] and r["op"]=="load" and
        r["results"]==[localerr["returned_value"]] and returns[localerr["return_block"]]["inputs"][-1]==localerr["returned_value"] and
        localerr["true_block"]==localerr["return_block"] and localerr["false_block"]!=localerr["true_block"],
        "different exact original cut error initialization/guard/return physical roster")
    need(arms[localerr["cut_block"]].count("pc = if t_%d { %d } else { %d };"%(localerr["predicate"],localerr["true_block"],localerr["false_block"]))==1,
        "different actual rendered guarded error branch")
    report["fragment_status"]="fragment_rendered"
    report["fragment_pins"]={key:fragment[key] for key in ("rust_sha256","rust_types_sha256","cut_trait_sha256","rust_symbol","cuts","error_read_cuts","records","runtime_assets","results","unnamed_tuple_result")}
    return "original_node_prefix_search_loop_private_root_fragment_rendered"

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
    need(selection["local_source_pins"][ORIGINAL]==sha(raw)==PINS["searchLeafColumnarPrefixV2"][2],"different exact selected original leaf source")
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["root_cuts_only"] is True and focus["root_cut_local_ir_requested"] is True and
        focus["root_cut_fragment_requested"] is True and not focus.get("local_body_requested") and not focus.get("local_body") and
        focus["complete_direct_static_census"] is False,"different exact root-only Node source IR route")
    root=None
    if ORIGINAL_ID in decls:
        root=independent_source(source,selection,decls,["searchLeafColumnarPrefixV2"])["searchLeafColumnarPrefixV2"]
        report["checked_source"]["root"]=root
    boundary=graph_free_boundary(checked,focus,root)
    if boundary is not None:
        outcome,report["focus"]=boundary
        return outcome
    need(root is not None,"complete selected lower root lacks independently checked declaration")
    exact=independent_source(source,selection,decls,PINS)
    expected=expected_sites(raw,root)
    sites,cuts=focus["sites"],focus.get("cut_declarations",[])
    cutmap={r["id"]:r for r in cuts}
    names=[n for n in PINS if n!="searchLeafColumnarPrefixV2"]
    need(focus["status"]=="complete_root_cut_census" and not focus.get("failure") and focus["bodies"]==[root] and
        len(sites)==len(expected) and cuts==sorted([exact[n] for n in names],key=lambda r:r["id"]) and len(cutmap)==len(cuts)==5,
        "different exact original selected root and five checked cuts")
    actual_starts=[];cut_counts=Counter();method_selection={}
    for edge in sites:
        site=edge["site"];start,end=site["go_start"],site["go_end"]
        need(start in expected and start not in actual_starts and site["owner"]==ORIGINAL_ID and site["go_file"]==ORIGINAL and
            site["go_sha256"]==PINS["searchLeafColumnarPrefixV2"][2] and site["invocation"]=="call" and
            not site.get("generic") and not site.get("closure_depth"),"different exact original lower root site geometry")
        end_pin,site_sha,kind,name=expected[start]
        need(end==end_pin and sha(raw[start:end])==site_sha==site["call_sha256"] and site["kind"]==kind,
            "different actual checked lower root call source bytes/type")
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
                "different actual lower root builtin/conversion boundary")
            if kind=="builtin":need(site["target_name"]==name,"different actual checked builtin")
    need(actual_starts==list(expected) and cut_counts=={"leafColumnarPrefixV2EnsureMeta":1,"Count":1,
        "searchLeafColumnarPrefixV2BlockWithMeta":2,"getUint16At":3,"compareLeafKey":1},
        "different complete actual immediate source cut roster/order")
    local=focus["root_cut_local_ir"]
    need(local["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and local["provider_authority"] is False,
        "different actual private lower root IR scope")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":len(sites),"cut_declarations":cuts,
        "root_calls":sites,"cut_counts":dict(cut_counts),"method_selection":method_selection,"transitive_graph_complete":False}
    report["metadata_source_roles"]=metadata_source_roles(source)
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and
            all(local[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns","slice_element_alias","read_indexes","error_reads","receiver_descriptor","loop_control","tuple_returns")),
            "refused private lower IR presented invented physical rows")
        return "original_node_prefix_search_loop_private_root_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and all(type(local[k]) is int and 0<local[k] for k in ("type_rows","blocks","instructions","values","places")) and
        len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
        Counter(r["op"] for r in local["instruction_rows"])==local["operations"] and len(local["calls"])==sum(cut_counts.values()),
        "different actual independently bounded structural lower IR receipt")
    actual_calls={(r["site"]["go_start"],r["site"]["go_end"],r["site"]["target"]) for r in local["calls"]}
    expected_calls={(r["site"]["go_start"],r["site"]["go_end"],r["site"]["target"]) for r in sites if r["site"]["kind"].startswith("direct_")}
    need(actual_calls==expected_calls and all(r["declaration"]==cutmap[r["site"]["target"]] for r in local["calls"]),
        "different actual structural lower IR checked cut target census")
    report["lower_loop_physical"]=lower_loop_physical(source,local)
    report["local_ir"]={k:local[k] for k in ("type_rows","blocks","instructions","values","places","operations")}
    return lower_fragment(source,local,report)

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True)
    parser.add_argument("--compiler", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--require-ir", action="store_true", help="require genuinely verified private root IR rather than a measured refusal")
    args = parser.parse_args()
    source = physical(Path(args.source), directory=True)
    compiler = physical(Path(args.compiler))
    go = physical(Path(args.go))
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
         not out.exists() and not out.is_relative_to(source), "output must be fresh, physical, and outside original checkout")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-node-prefix-search-loop-private-root-ir/v1",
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
        return int(args.require_ir and report["outcome"]!="original_node_prefix_search_loop_private_root_fragment_rendered")
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256","fragment_status","fragment_failure","fragment_pins",
            "checked_source","focus","local_status","local_failure","local_ir","metadata_source_roles","lower_loop_physical","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
