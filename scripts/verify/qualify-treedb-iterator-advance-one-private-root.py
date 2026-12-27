#!/usr/bin/env python3
"""Fresh actual original advanceOne private root IR attempt, diagnostic only.
Use the earlier exact immutable selected-source setup/roster helpers,
but independently pin this different root and its complete source sites.
Private Rust source only when explicitly required; no ordinary startup, native application or Rust execution.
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
ORIGINAL="internal/tree/iterator.go"
FILE_SHA="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c"
PIN_ROWS=[
  [
    "getUint16LEAt",
    "go.func/v1:treedb.dev/internal/tree#getUint16LEAt",
    3011,
    3118,
    "4a260c1bf8b72b84f7291e868ed607291001c8a7acde82cee2f8dd408b95d8ff",
    "42712af63c4f2e23d5c5b58bd03b6c1ede8efd80496d95598274f08e09078d64",
    "func(b []byte, off int) uint16"
  ],
  [
    "ensureScratch",
    "go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.ensureScratch",
    5295,
    5564,
    "dadf5125f90a509e32f7f0f585a987ece0e19fc5c6b21cf661d8428212458857",
    "6a7e79b6c6b42ca6b629b28108ba8662050904c800400e14cadc7057d9eec4b9",
    "func(size int) []byte"
  ],
  [
    "setKey",
    "go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.setKey",
    5566,
    5823,
    "bd031243989992901ef177fe4201a470c96aed1325b899366414d98b0e7824e4",
    "f3fb02f4d247568f4939edd98dcd7ae3217748c4bfc5b89051d55ab1220d9fb0",
    "func(index uint16, key []byte, flags byte, keyStart int, keyEnd int, inScratch bool)"
  ],
  [
    "advanceOne",
    "go.method/v1:treedb.dev/internal/tree#combinedLeafKeyState.advanceOne",
    8234,
    9650,
    "04c91472b649f306d93956d727c1053c3b403586d61f43a4da5050f6ceb6830b",
    "3b2986ba8c159da126c927cd33d1394f79ca6f674b57559b5ab9403cef1222db",
    "func(index uint16) (key []byte, flags byte, err error)"
  ]
]
PINS={row[0]:row[1:] for row in PIN_ROWS}
ORIGINAL_ID=PINS["advanceOne"][0]
SITE_TEXT=[
  [
    "int(index)",
    "conversion",
    "",
    2
  ],
  [
    "int(getUint16LEAt(data, s.prefixStart+int(index)*2))",
    "conversion",
    "",
    1
  ],
  [
    "getUint16LEAt(data, s.prefixStart+int(index)*2)",
    "direct_function",
    "getUint16LEAt",
    1
  ],
  [
    "len(s.key)",
    "builtin",
    "len",
    1
  ],
  [
    "len(data)",
    "builtin",
    "len",
    2
  ],
  [
    "int(getUint16LEAt(data, node.NodeHeaderSize+int(index+1)*2))",
    "conversion",
    "",
    1
  ],
  [
    "getUint16LEAt(data, node.NodeHeaderSize+int(index+1)*2)",
    "direct_function",
    "getUint16LEAt",
    1
  ],
  [
    "int(index+1)",
    "conversion",
    "",
    1
  ],
  [
    "s.setKey(index, suffix, flags, keyStart, keyEnd, false)",
    "direct_method",
    "setKey",
    2
  ],
  [
    "len(suffix)",
    "builtin",
    "len",
    1
  ],
  [
    "cap(s.keyScratch)",
    "builtin",
    "cap",
    1
  ],
  [
    "copy(cur[prefixLen:], suffix)",
    "builtin",
    "copy",
    2
  ],
  [
    "s.setKey(index, cur, flags, keyStart, keyEnd, true)",
    "direct_method",
    "setKey",
    2
  ],
  [
    "s.ensureScratch(totalLen)",
    "direct_method",
    "ensureScratch",
    1
  ],
  [
    "len(cur)",
    "builtin",
    "len",
    1
  ],
  [
    "copy(cur, prevKey[:prefixLen])",
    "builtin",
    "copy",
    1
  ]
]
METHOD_GEOMETRY={"ensureScratch":2,"setKey":3}

def independent_source(raw,decls,names=None):
    need(len(raw)==53600 and sha(raw)==FILE_SHA,"different actual original iterator source")
    checked={}
    for name in (PINS if names is None else names):
        ident,start,end,decl_sha,body_sha,sig=PINS[name]
        data=raw[start:end]
        row=decls.get(ident)
        need(sha(data)==decl_sha and sha(data[data.index(b"{"):])==body_sha and row is not None and
            row["id"]==ident and row["go_file"]==ORIGINAL and row["go_sha256"]==FILE_SHA and
            row["go_start"]==start and row["go_end"]==end and row["declaration_sha256"]==decl_sha and
            row["body_sha256"]==body_sha and row["go_signature"]==sig and row["function"]==name and
            row["role"]==("function" if name=="getUint16LEAt" else "method") and
            row["status"]=="source_checked_unprobed" and not row["generic"],
            "different independently pinned actual source declaration/body/signature "+name)
        checked[name]=row
    return checked

def expected_sites(raw,root):
    spans={}
    for text,kind,name,count in SITE_TEXT:
        word=text.encode();start=root["go_start"];end=root["go_end"];positions=[]
        while True:
            at=raw.find(word,start,end)
            if at<0:break
            positions.append(at);start=at+1
        need(len(positions)==count,"different actual independent source site text census "+text)
        for at in positions:
            need(at not in spans,"ambiguous independent source site")
            spans[at]=(at+len(word),sha(word),kind,name)
    need(len(spans)==21,"different exact independent original call site count")
    return dict(sorted(spans.items()))

def verify_read_receipts(source,selection,local,raw):
    node=physical(source/"internal/node/node.go").read_bytes()
    node_sha="44d48f9ca5df72f54efdc028e602ed933a13f366de6eec4d9768ba71dc0a4c33"
    decl_sha="fce3ae37f815b79cc814e36a0b50904ba1ead96b7967de761cb8e1f08bacfcc6"
    need(len(node)==17532 and sha(node)==node_sha==selection["local_source_pins"]["internal/node/node.go"] and
        common.git_blob(node)=="19d2e66ed14bf807759a152419c17c4abf7fd0e1" and sha(node[421:499])==decl_sha,
        "different actual independently pinned original imported error declaration bytes")
    expected_error={"package":"treedb.dev/internal/node","name":"ErrCorruptedNode","go_file":"internal/node/node.go",
        "go_sha256":node_sha,"go_start":421,"go_end":499,"declaration_sha256":decl_sha,"go_type":"error"}
    start,end=PINS["advanceOne"][1:3]
    index_text=b"data[s.flagsStart+int(index)]"
    index_start=raw.index(index_text,start,end)
    error_text=b"node.ErrCorruptedNode";error_spans=[]
    at=start
    while True:
        at=raw.find(error_text,at,end)
        if at<0:break
        error_spans.append((at,at+len(error_text)));at+=1
    need(len(error_spans)==4,"different exact original imported error read site roster")
    def validate(candidate):
        places={r["id"]:r for r in candidate["place_rows"]}
        values={r["id"]:r for r in candidate["value_rows"]}
        ops={(r["block"],r["index"]):r for r in candidate["instruction_rows"]}
        index_rows=candidate.get("read_indexes",[]);errors=candidate.get("error_reads",[])
        need(len(index_rows)==1 and len(errors)==4,"different complete direct read source/physical roster")
        def check_load(row,wanted_span):
            sp={"known":True,"go_start":wanted_span[0],"go_end":wanted_span[1]}
            place=places.get(row["place"]);value=values.get(row["value"]);op=ops.get((row["block"],row["instruction"]))
            need(place is not None and value is not None and op is not None and row["span"]==sp and
                place["span"]==sp and value["span"]==sp and op["span"]==sp and op["op"]=="load" and
                op["places"]==[row["place"]] and op["results"]==[row["value"]] and not op["inputs"],
                "different actual direct read physical load span/result or place")
            need(sum(row["place"] in item["places"] for item in candidate["instruction_rows"])==1,
                "different source-bound direct read has another physical use")
            return place,value
        read=index_rows[0];place,value=check_load(read,(index_start,index_start+len(index_text)))
        need(place["kind"]=="index" and place.get("base")==read["base"] and place.get("index")==read["index"] and
            read["base"] in values and read["index"] in values and place["type"]==value["type"]=="byte" and
            read["base"]!=read["index"],"different actual typed direct primitive slice read place")
        symbols=set()
        for row,span in zip(sorted(errors,key=lambda r:r["span"]["go_start"]),error_spans):
            place,value=check_load(row,span)
            need(row["declaration"]==expected_error and place["kind"]=="symbol" and place["type"]==value["type"]=="error" and
                place["symbol"]==row["symbol"] and row["symbol"]>0 and place.get("name")=="ErrCorruptedNode",
                "different actual source-bound unexpanded imported error read")
            symbols.add(row["symbol"])
        need(len(symbols)==1,"different actual imported error object symbol identity")
    validate(local)
    for mode in ("missing_error_read","wrong_index_operand"):
        forged=json.loads(json.dumps(local))
        if mode=="missing_error_read":forged["error_reads"].pop()
        else:forged["read_indexes"][0]["index"]=forged["read_indexes"][0]["base"]
        try:validate(forged)
        except ProbeError:pass
        else:raise ProbeError("contradictory private read receipt accepted: "+mode)
    validate(local)
    return {"read_indexes":local["read_indexes"],"error_reads":local["error_reads"],"controls":["missing_error_read","wrong_index_operand"]}

def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls") and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented focus")
        return "original_advance_one_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_root_cut_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and focus.get("cut_declarations",[])==[] and not focus.get("root_cut_local_ir"),
            "incomplete focus invented root graph")
        return "original_advance_one_root_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False,
            "root_independently_source_checked":root is not None}
    return None

def check_graph_free_classification():
    incomplete={"diagnostic_roster_complete":False,"failure":"neutral incomplete checked roster"}
    complete={"diagnostic_roster_complete":True}
    unavailable={"status":"root_unavailable","failure":"neutral unavailable root","bodies":[],"sites":[]}
    got=graph_free_boundary(incomplete,None,None)
    need(got[0]=="original_advance_one_checked_source_refused" and got[1]["failure"]==incomplete["failure"],
        "different source-only incomplete diagnostic control")
    got=graph_free_boundary(complete,unavailable,None)
    need(got[0]=="original_advance_one_root_focus_refused" and not got[1]["root_independently_source_checked"],
        "different source-only unavailable root control")
    forged=dict(unavailable,bodies=[{}])
    try:graph_free_boundary(complete,forged,None)
    except ProbeError:pass
    else:raise ProbeError("incomplete source refusal accepted invented graph")
 
def verify_named_error_returns(ir,frag,source):
    proof=frag.get("named_error_result")
    need(isinstance(proof,dict) and proof["result_index"]==2 and proof["symbol"]>0 and proof["type_id"]>0 and proof["initial_block"]>0,
         "different actual named error result slot")
    symbol=proof["symbol"]
    raw=physical(source/ORIGINAL).read_bytes()
    start,end=PINS["advanceOne"][1:3]
    returns={}
    for match in re.finditer(rb"return (?:nil, 0, node\.ErrCorruptedNode|suffix, flags, nil|cur, flags, nil)",raw[start:end]):
        x,y=start+match.start(),start+match.end()
        expr=match.group().rsplit(b", ",1)[1]
        returns[(x,y)]=(y-len(expr),y,"canonical_nil" if expr==b"nil" else "independent_error_read")
    need(len(returns)==8,"different exact original return roster")
    span=lambda x,y:{"known":True,"go_start":x,"go_end":y}
    physical_rows={(r["block"],r["index"]):r for r in ir["instruction_rows"]}
    places={r["id"]:r for r in ir["place_rows"]}
    values={r["id"]:r for r in ir["value_rows"]}
    points={v:r for r in ir["instruction_rows"] for v in r["results"]}
    reads={(r["span"]["go_start"],r["span"]["go_end"]):r for r in ir["error_reads"]}
    initial=(proof["initial_block"],proof["initial_store"])
    initial_op=physical_rows[initial]
    need(initial_op["op"]=="store" and initial_op["span"]==span(start,end) and len(initial_op["places"])==1 and
         places[initial_op["places"][0]]["symbol"]==symbol and len(initial_op["inputs"])==1 and
         points[initial_op["inputs"][0]]["op"]=="zero","different actual named error initial nil result storage")
    expected_stores={initial};seen=set()
    for row in proof["returns"]:
        key=(row["source"]["go_start"],row["source"]["go_end"])
        need(key in returns and key not in seen and row["source"]==span(*key),"different actual original return receipt")
        seen.add(key);x,y,kind=returns[key];site=(row["block"],row["instruction"])
        need(site not in expected_stores and row["kind"]==kind and row["error_source"]==span(x,y) and row["result_symbol"]==symbol,
             "different exact explicit original error return")
        expected_stores.add(site);op=physical_rows[site];pl=places[row["place"]];p=points[row["value"]]
        need(op["span"]==row["source"] and op["op"]=="store" and op["inputs"]==[row["value"]] and op["places"]==[row["place"]] and
             pl["kind"]=="symbol" and pl["symbol"]==symbol and pl["type"]=="error" and
             values[row["value"]]["type"]=="error" and values[row["value"]]["span"]==row["error_source"] and p["span"]==row["error_source"] and
             p["block"]==row["block"] and p["index"]<row["instruction"] and
             any(r["block"]==row["block"] and r["span"]==row["source"] and r["use_result_slots"] and not r["inputs"] for r in ir["returns"]),
             "different actual named error result physical store/producer/return")
        if kind=="canonical_nil":need(p["op"]=="zero" and not row.get("error_read_symbol"),"different actual nil source return producer")
        else:
            read=reads[(x,y)]
            need(p["op"]=="load" and read["symbol"]==row["error_read_symbol"] and read["value"]==row["value"] and
                 (read["block"],read["instruction"])==(p["block"],p["index"]),"different actual independent error-read return producer")
    actual_stores={(r["block"],r["index"]) for r in ir["instruction_rows"] if r["op"]=="store" and
                   any(places[p]["kind"]=="symbol" and places[p].get("symbol")==symbol for p in r["places"])}
    need(seen==set(returns) and actual_stores==expected_stores and len(ir["returns"])==8,"different complete actual named error slot/return census")

def verify_advance_fragment(ir,cutmap,source,local_pins):
    frag=ir.get("fragment")
    need(isinstance(frag,dict) and frag.get("schema")=="go2rust-focused-root-cut-rust-fragment/v1" and frag.get("root")==ORIGINAL_ID and
         frag.get("cut_implementation_authority") is False and frag.get("application_authority") is False and
         frag.get("full_go_layout") is False,"different exact private fragment scope")
    if frag.get("status")=="refused":
        need(isinstance(frag.get("failure"),str) and frag["failure"] and not frag.get("rust_fragment") and not frag.get("cuts") and not frag.get("error_read_cuts") and not frag.get("named_error_result"),
             "rejected source fragment presented as actual generated source")
        return {"status":"refused","reason":frag["failure"]}
    need(frag.get("status")=="fragment_rendered" and frag.get("full_root_control") is True and
         frag.get("error_nilness_only") is True and frag.get("explicit_unsupported_panic_edges")==0 and not frag.get("failure"),
         "different actual private root control or explicit unsupported edge contract")
    for key,digest in (("rust_fragment","rust_sha256"),("rust_types","rust_types_sha256"),("cut_trait_rust","cut_trait_sha256")):
        need(isinstance(frag.get(key),str) and 0<len(frag[key].encode())<=128*1024 and sha(frag[key].encode())==frag.get(digest),
             "different actual generated source bytes: "+key)
    need(re.fullmatch(r"s_[0-9]+_[A-Za-z0-9_]+",frag["rust_symbol"]) and
         frag["rust_fragment"].startswith("pub fn "+frag["rust_symbol"]+"<Cut: crate::go_root_cut_abi::RootCuts>(") and
         len(re.findall(r"(?m)^\d+ => \{$",frag["rust_fragment"]))==ir["blocks"] and
         "unsupported private checked Go panic edge" not in frag["rust_fragment"],
         "different complete actual ordinary rendered root control")
    need(frag.get("receiver",{}).get("go_type")=="*treedb.dev/internal/tree.combinedLeafKeyState" and [x["go_type"] for x in frag.get("params",[])]==["uint16"] and [x["go_type"] for x in frag.get("results",[])]==["[]byte","byte","error"] and frag["results"][-1]["rust_type"]=="crate::go_root_cut_abi::RootCutError",
         "different original checked root method ABI")
    cuts=frag.get("cuts")
    need(isinstance(cuts,list) and len(cuts)==3,"different generated hand cut trait roster")
    actual_cuts={row["declaration"]["id"]:row for row in cuts}
    need(set(actual_cuts)==set(cutmap),"different actual checked cut declaration identities")
    need(sum(row["calls"] for row in cuts)==7,"different actual rendered cut use count")
    common.verify_fragment_cuts(ir,actual_cuts)
    for key,row in actual_cuts.items():
        need(row["declaration"]==cutmap[key] and row["needs_independent_implementation"] is True and
             re.fullmatch(r"cut_[0-9]+",row["rust_name"]) and
             frag["rust_fragment"].count("Cut::"+row["rust_name"]+"(")==row["calls"] and
             frag["cut_trait_rust"].count("fn "+row["rust_name"]+"(")==1,
             "different actual generated trait ABI/call occurrence")
        if key.startswith("go.method/"):
            need(row.get("receiver",{}).get("go_type","").startswith("*"),"missing actual checked pointer receiver")
        else:
            need(not row.get("receiver"),"different actual direct function cut receiver")
        for arg in ([row["receiver"]] if row.get("receiver") else [])+row["params"]+row["results"]:
            need(arg.get("go_type") and arg.get("rust_type"),"missing actual typed cut ABI data")
    expected_trait="#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\nimpl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\npub trait RootCuts: 'static {\n"
    need([row["symbol"] for row in cuts]==sorted(row["symbol"] for row in cuts),"unstable actual cut trait order")
    for row in cuts:
        args=(["receiver: "+row["receiver"]["rust_type"]] if row.get("receiver") else [])+[f"arg_{i}: "+arg["rust_type"] for i,arg in enumerate(row["params"])]
        results=[arg["rust_type"] for arg in row["results"]]
        ret="()" if not results else (results[0] if len(results)==1 else "("+", ".join(results)+")")
        expected_trait+="    fn "+row["rust_name"]+"("+", ".join(args)+") -> "+ret+";\n"
    error_cuts=frag.get("error_read_cuts",[])
    need(len(error_cuts)==1,"different complete typed independent error-read trait")
    ec=error_cuts[0];reads=ir["error_reads"]
    need(len(reads)==4 and ec["calls"]==len(reads) and all(ec["declaration"]==r["declaration"] and ec["symbol"]==r["symbol"] for r in reads) and
         ec["rust_name"]=="read_error_"+str(ec["symbol"]) and ec["needs_independent_implementation"] is True and ec["result"]==frag["results"][-1] and
         frag["rust_fragment"].count("Cut::"+ec["rust_name"]+"()")==4,"different actual typed error-read cut")
    expected_trait+="    fn "+ec["rust_name"]+"() -> "+ec["result"]["rust_type"]+";\n"
    need(frag["cut_trait_rust"]==expected_trait+"}\n","different complete independently reconstructed typed cut trait")
    verify_named_error_returns(ir,frag,source)
    records=frag.get("records")
    need(isinstance(records,list) and 0<len(records)<=64,"different actual projected record roster")
    by_type={}
    complete_records=[]
    for row in records:
        need(row["go_type"] not in by_type and row["go_file"] in local_pins and
             row["go_sha256"]==local_pins[row["go_file"]] and
             row["disposition"] in ("root_field_projection","complete_checked_data_record","opaque_cut_only") and
             re.fullmatch(r"Record_[0-9]+",row["rust_name"]),
             "different checked generated record identity")
        common.verify_independent_record_type(source,row)
        raw=common.under(source,row["go_file"]).read_bytes()
        start,end=row["go_start"],row["go_end"]
        need(sha(raw)==row["go_sha256"] and type(start) is int and type(end) is int and 0<=start<end<=len(raw) and
             sha(raw[start:end])==row["declaration_sha256"],"different actual checked original type declaration bytes")
        pattern=r"(?m)^#\[allow\(non_camel_case_types\)\]\n#\[derive\(Clone, Default\)\]\npub struct "+row["rust_name"]+r" \{\n(?:    [^\n]+\n)*\}\n"
        matches=re.findall(pattern,frag["rust_types"])
        need(len(matches)==1 and sha(matches[0].encode())==row["rust_sha256"],"different exact generated record declaration")
        fields=row["fields"]
        need(isinstance(fields,list) and [f["ordinal"] for f in fields]==list(range(len(fields))),"different original field ordinal roster")
        for field in fields:
            need(field.get("go_name") and field.get("go_type") and field["disposition"] in ("root_projected","complete_checked_data","omitted_nonobserved"),
                 "different projected source field")
            if field["disposition"]=="omitted_nonobserved":
                need(not field.get("rust_name") and not field.get("rust_type"),"omitted source field received Rust representation")
            else:
                need(field.get("rust_name") and field.get("rust_type") and
                     "    pub "+field["rust_name"]+": "+field["rust_type"]+",\n" in matches[0],"projected field absent from actual Rust")
        rebuilt="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+row["rust_name"]+" {\n"+"".join("    pub "+f["rust_name"]+": "+f["rust_type"]+",\n" for f in fields if f["disposition"]!="omitted_nonobserved")+"}\n"
        need(matches[0]==rebuilt,"different exact record fields from independent projection roster")
        complete_records.append(rebuilt+"\n")
        if row["disposition"]=="complete_checked_data_record":
            need(all(f["disposition"]=="complete_checked_data" for f in fields),"incomplete supposedly complete generated checked data record")
        by_type[row["go_type"]]=row
    need(set(by_type)=={"treedb.dev/internal/tree.combinedLeafKeyState","treedb.dev/engine/page.ChildRef","treedb.dev/engine/page.LogRecordRef"} and frag["rust_types"]=="".join(complete_records),"different complete independent record module roster")
    places={r["id"]:r for r in ir["place_rows"]}
    for field in ir["fields"]:
        parent=places[field["parent"]]
        record=by_type.get(parent["type"])
        need(record is not None and 0<=field["ordinal"]<len(record["fields"]),"missing actual root field's generated source record")
        rendered=record["fields"][field["ordinal"]]
        need(rendered["go_name"]==field["name"] and rendered["go_type"]==field["go_type"] and
             rendered["disposition"]!="omitted_nonobserved","actual root field absent from generated representation")
    writes=frag.get("writes")
    need(isinstance(writes,list) and len(writes)>0,"missing checked source projected writes")
    common.verify_complete_projected_writes(ir,writes)
    assets=frag.get("runtime_assets")
    need(isinstance(assets,list) and {r["path"] for r in assets} in
         ({"go_memory.rs","go_callable.rs"},{"go_memory.rs","go_callable.rs","typed_ir_runtime.rs"}) and
         len({r["path"] for r in assets})==len(assets),"different ordinary Go-free runtime asset scope")
    return {"status":"fragment_rendered","rust_symbol":frag["rust_symbol"],"rust_sha256":frag["rust_sha256"],
            "rust_types_sha256":frag["rust_types_sha256"],"cut_trait_sha256":frag["cut_trait_sha256"],
            "records":len(records),"projected_root_writes":len(writes),"cuts":len(cuts),"cut_calls":7, "error_read_calls":4, "named_error_returns":8,
            "complete_data_records":sum(row["disposition"]=="complete_checked_data_record" for row in records),
            "opaque_cut_records":sum(row["disposition"]=="opaque_cut_only" for row in records),
            "runtime_assets":assets,"explicit_unsupported_panic_edges":0,"error_nilness_only":True,
            "full_go_layout":False,"cut_implementation_authority":False,"application_authority":False}


def observe_private_root(diagnostics,reject,selection,receipt,report,source,wanted_fragment=False):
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
        bool(admission.get("diagnostic_focus_cut_fragment"))==wanted_fragment and admission["typecheck_started"] is False and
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
    need(selection["local_source_pins"][ORIGINAL]==sha(raw),"different selected actual local original file")
    focus=checked["focused_source_calls"]
    need(focus["root"]==ORIGINAL_ID and focus["root_cuts_only"] is True and focus["root_cut_local_ir_requested"] is True and
        bool(focus.get("root_cut_fragment_requested"))==wanted_fragment and not focus.get("local_body_requested") and not focus.get("local_body") and
        focus["complete_direct_static_census"] is False,"different exact root-only IR route")
    sites,cuts=focus["sites"],focus.get("cut_declarations",[])
    root=None
    if ORIGINAL_ID in decls:
        root=independent_source(raw,decls,["advanceOne"])["advanceOne"]
        report["checked_source"]["root"]=root
    boundary=graph_free_boundary(checked,focus,root)
    if boundary is not None:
        outcome,report["focus"]=boundary
        return outcome
    need(root is not None,"complete root focus lacks independently checked declaration")
    exact=independent_source(raw,decls)
    expected=expected_sites(raw,root)
    cutmap={r["id"]:r for r in cuts}
    need(focus["status"]=="complete_root_cut_census" and not focus.get("failure") and focus["bodies"]==[root] and
        len(sites)==len(expected) and cuts==sorted([exact[n] for n in ("getUint16LEAt","ensureScratch","setKey")],key=lambda r:r["id"]),
        "different exact complete root and three checked cuts")
    actual_starts=[]
    cut_counts=Counter()
    for edge in sites:
        site=edge["site"];start,end=site["go_start"],site["go_end"]
        need(start in expected and start not in actual_starts and site["owner"]==ORIGINAL_ID and site["go_file"]==ORIGINAL and
            site["go_sha256"]==FILE_SHA and site["invocation"]=="call" and not site.get("generic") and not site.get("closure_depth"),
            "different actual original root call geometry")
        end_pin,site_sha,kind,name=expected[start]
        need(end==end_pin and sha(raw[start:end])==site_sha==site["call_sha256"] and site["kind"]==kind,
            "different actual checked source call bytes/type")
        actual_starts.append(start)
        if kind.startswith("direct_"):
            ident=PINS[name][0]
            need(site["target_name"]==name and site["target"]==ident and ident in cutmap and edge["boundary"]=="explicit_root_cut",
                "different actual independently checked cut declaration")
            cut_counts[name]+=1
            if kind=="direct_method":
                need(site["receiver"]=="*treedb.dev/internal/tree.combinedLeafKeyState" and
                    site["selection"]==[METHOD_GEOMETRY[name]] and site.get("selection_indirect") is True,
                    "different actual direct checked receiver selection")
            else:need(not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),"different actual direct function selection")
        else:
            need(not site.get("target") and not edge.get("boundary") and not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),
                "different actual builtin/conversion boundary")
            if kind=="builtin":need(site["target_name"]==name,"different actual checked builtin")
    need(actual_starts==list(expected) and cut_counts=={"getUint16LEAt":2,"ensureScratch":1,"setKey":4},"different complete actual direct root call census/order")
    local=focus["root_cut_local_ir"]
    need(local["schema"]=="go2rust-archive-diagnostic-root-cut-local-ir/v1" and local["root"]==ORIGINAL_ID and local["declaration"]==root and
        local["startup_expanded"] is False and local["emission_authority"] is False and local["provider_authority"] is False and (wanted_fragment or not local.get("fragment")),
        "different actual private IR scope")
    report["focus"]={"status":focus["status"],"complete":True,"bodies":1,"sites":len(sites),"cut_declarations":cuts,
        "root_calls":sites,"cut_counts":dict(cut_counts),"transitive_graph_complete":False}
    report["local_status"]=local["status"];report["local_failure"]=local.get("failure")
    if local["status"]=="refused":
        need(isinstance(local["failure"],str) and local["failure"] and
            all(local[k]==0 for k in ("type_rows","blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("operations","calls","fields","formal_rows","value_rows","place_rows","instruction_rows","returns","slice_element_alias")),
            "refused private IR presented phantom physical rows")
        return "original_advance_one_private_root_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and all(type(local[k]) is int and 0<local[k] for k in ("type_rows","blocks","instructions","values","places")) and
        len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
        Counter(r["op"] for r in local["instruction_rows"])==local["operations"] and len(local["calls"])==sum(cut_counts.values()),
        "different actual independently bounded structural IR receipt")
    actual_calls={(r["site"]["go_start"],r["site"]["go_end"],r["site"]["target"]) for r in local["calls"]}
    expected_calls={(r["site"]["go_start"],r["site"]["go_end"],r["site"]["target"]) for r in sites if r["site"]["kind"].startswith("direct_")}
    need(actual_calls==expected_calls and all(r["declaration"]==cutmap[r["site"]["target"]] for r in local["calls"]),
        "different actual structural IR checked cut target census")
    report["local_ir"]={k:local[k] for k in ("type_rows","blocks","instructions","values","places","operations")}
    report["read_receipts"]=verify_read_receipts(source,selection,local,raw)
    if wanted_fragment:
        report["fragment"]=verify_advance_fragment(local,cutmap,source,selection["local_source_pins"])
        return "original_advance_one_private_root_fragment_rendered" if report["fragment"]["status"]=="fragment_rendered" else "original_advance_one_private_root_fragment_refused"
    return "original_advance_one_private_root_ir_checked"

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", required=True)
    parser.add_argument("--compiler", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--require-ir", action="store_true", help="require genuinely verified private root IR rather than a measured refusal")
    parser.add_argument("--require-fragment",action="store_true",help="require actual checked private generated Rust source; never compile or execute it")
    args = parser.parse_args()
    need(not(args.require_ir and args.require_fragment),"select exactly one private qualification goal")
    source = physical(Path(args.source), directory=True)
    compiler = physical(Path(args.compiler))
    go = physical(Path(args.go))
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and
         not out.exists() and not out.is_relative_to(source), "output must be fresh, physical, and outside original checkout")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-fresh-original-advance-one-private-root-ir/v1",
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
                           "--archive-source-module-limit", "24", "--archive-admission-census-only", "--archive-admission-focus", ORIGINAL_ID, "--archive-admission-focus-cut-local-ir", *(["--archive-admission-focus-cut-fragment"] if args.require_fragment else []), "--rust-source-map"], source, env, 1200)
        report["compiler"] = save(translated, out, "translate")
        full_custody(source, receipt)
        need(verify_selected_local_tree(source, report["selection"]["local_source_pins"]) == report["selected_local_tree"],
             "selected local pinned source roster changed during compiler observation")
        reject=first_reject(translated);report["first_reject"]=reject
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),
            "unexpected actual source-only private root attempt or partial ordinary output")
        report["outcome"]=observe_private_root(diagnostics,reject,report["selection"],receipt,report,source,args.require_fragment)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        return int((args.require_ir and report["outcome"]!="original_advance_one_private_root_ir_checked") or (args.require_fragment and report["outcome"]!="original_advance_one_private_root_fragment_rendered"))
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","read_receipts","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
