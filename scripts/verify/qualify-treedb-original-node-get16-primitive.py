#!/usr/bin/env python3
"""Fresh actual original getUint16At private receiverless emitted source, diagnostic only.
Use exact immutable selected-source setup/roster helpers; independently pin the original receiverless root, two conversions and three indexed source reads, including the discarded bounds read.
No ordinary startup, native application, Rust compilation or execution. Explicit private generated source only.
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

helper_root=Path(os.environ["RG_EXACT_NODE_GET16_SOURCE_HELPERS"]).resolve(strict=True)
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
PINS={"getUint16At":["go.func/v1:treedb.dev/internal/node#getUint16At",2157,2262,
    "6eb8c3c5513cf35a2503efc646cf7b443ebfed768aba11c5b7ce63562da382aa",
    "42712af63c4f2e23d5c5b58bd03b6c1ede8efd80496d95598274f08e09078d64","func(b []byte, off int) uint16"]}
ORIGINAL_ID=PINS["getUint16At"][0]
SITES=[(2224,2238,b"uint16(b[off])"),(2241,2257,b"uint16(b[off+1])")]
SOURCE_READS=[(2207,2215,b"b[off+1]","discarded_bounds_read"),(2231,2237,b"b[off]","low_byte"),(2248,2256,b"b[off+1]","high_byte")]

def independent_root(raw,decls,selection):
    ident,start,end,digest,body_digest,sig=PINS["getUint16At"]
    need(len(raw)==17532 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and
         common.git_blob(raw)=="19d2e66ed14bf807759a152419c17c4abf7fd0e1","different actual selected original Node source")
    body=raw[start:end];decl=decls.get(ident)
    need(sha(body)==digest and sha(body[body.index(b"{"):])==body_digest and decl is not None and
         decl["id"]==ident and decl["go_file"]==ORIGINAL and decl["go_sha256"]==FILE_SHA and decl["go_start"]==start and decl["go_end"]==end and
         decl["declaration_sha256"]==digest and decl["body_sha256"]==body_digest and decl["go_signature"]==sig and
         decl["function"]=="getUint16At" and decl["role"]=="function" and decl["status"]=="source_checked_unprobed" and not decl["generic"],
         "different independently pinned checked original receiverless declaration")
    need(all(raw[a:b]==part for a,b,part in SITES) and all(raw[a:b]==part for a,b,part,_ in SOURCE_READS) and
         raw[2203:2215]==b"_ = b[off+1]" and raw[2224:2260]==b"uint16(b[off]) | uint16(b[off+1])<<8",
         "different exact original indexed/converted/bit source extents")
    return decl

def source_read_spans(raw):
    need(all(raw[a:b]==part for a,b,part,_ in SOURCE_READS),"different independent original read bytes")
    return [{"span":{"known":True,"go_start":a,"go_end":b},"source_sha256":sha(part),"role":role} for a,b,part,role in SOURCE_READS]

def graph_free_boundary(checked,focus,root):
    if not checked["diagnostic_roster_complete"]:
        need("focused_source_calls" not in checked and focus is None and isinstance(checked["failure"],str) and checked["failure"],
            "incomplete checked source invented actual local body")
        return "original_node_get16_checked_source_refused",{"status":"incomplete_checked_source_roster","failure":checked["failure"],"complete":False}
    if not focus.get("complete_direct_static_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and isinstance(focus["failure"],str) and focus["failure"] and
            focus["bodies"]==[] and focus["sites"]==[] and "local_body" not in focus,
            "incomplete focus invented checked original local IR")
        return "original_node_get16_focus_refused",{"status":focus["status"],"failure":focus["failure"],"complete":False,"root_independently_source_checked":root is not None}
    return None

def verify_graph_free_controls():
    incomplete={"diagnostic_roster_complete":False,"failure":"measured fixture refusal"}
    unavailable={"diagnostic_roster_complete":True}
    no_root={"status":"root_unavailable","failure":"measured root missing","bodies":[],"sites":[]}
    need(graph_free_boundary(incomplete,None,None)[0]=="original_node_get16_checked_source_refused" and
         graph_free_boundary(unavailable,no_root,None)[0]=="original_node_get16_focus_refused","different graph-free source reporting control")
    bad=dict(no_root,local_body={"status":"local_ir_checked"})
    try:graph_free_boundary(unavailable,bad,None)
    except ProbeError:pass
    else:raise ProbeError("accepted invented checked local body on graph-free refusal")

def verified_read_ir(local,raw):
    # This is structural ordinary lowering evidence only. Each of the
    # three actual reads (even the discarded first read) has its own
    # checked source span and actual typed physical place/value/producer.
    span=lambda a,b:{"known":True,"go_start":a,"go_end":b}
    places={r["id"]:r for r in local["place_rows"]};values={r["id"]:r for r in local["value_rows"]}
    instructions=local["instruction_rows"];points={v:r for r in instructions for v in r["results"]}
    need(len(places)==len(local["place_rows"]) and len(values)==len(local["value_rows"]) and len(points)==sum(len(r["results"]) for r in instructions),"different unique physical place/value/producer census")
    formals=local["formal_rows"]
    # Go byte is exactly the predeclared uint8 alias. Preserve the
    # independently pinned checked source signature and accept only the
    # two exact equivalent physical canonical type spellings here.
    same=lambda a,b:a==b or (a,b) in (("byte","uint8"),("uint8","byte"),("[]byte","[]uint8"),("[]uint8","[]byte"))
    need(len(formals)==2 and [r["name"] for r in formals]==["b","off"] and same(formals[0]["type"],"[]byte") and formals[1]["type"]=="int" and not local.get("receiver"),
         "different actual original receiverless formal ABI")
    def shape(id,op,a,b):
        r=points[id];need(r["op"]==op and r["span"]==span(a,b) and values[id]["span"]==span(a,b) and r["results"]==[id],"different actual checked source producer")
        return r
    def formal_load(id,formal,a,b):
        r=shape(id,"load",a,b);need(len(r["places"])==1 and not r["inputs"],"different actual sampled formal load")
        pl=places[r["places"][0]]
        need(pl["kind"]=="symbol" and pl["symbol"]==formal["symbol"] and same(pl["type"],formal["type"]) and same(values[id]["type"],formal["type"]) and pl["span"]==span(a,b),
             "different actual checked original formal slot load")
        return r
    rows=[]
    for a,b,part,role in SOURCE_READS:
        matches=[r for r in instructions if r["op"]=="load" and r["span"]==span(a,b)]
        need(len(matches)==1 and len(matches[0]["results"])==1 and len(matches[0]["places"])==1 and not matches[0]["inputs"],
             "different actual retained source index read, including discarded access")
        op=matches[0];value=op["results"][0];place=places[op["places"][0]]
        need(place["kind"]=="index" and place["span"]==span(a,b) and same(place["type"],"byte") and same(values[value]["type"],"byte") and values[value]["span"]==span(a,b),
             "different actual checked direct slice byte index place")
        base,index=place["base"],place["index"]
        base_op=formal_load(base,formals[0],a,a+1)
        if part==b"b[off]":idx_op=formal_load(index,formals[1],a+2,b-1)
        else:
            idx_op=shape(index,"binary",a+2,b-1)
            need(idx_op.get("token")=="+" and len(idx_op["inputs"])==2 and values[index]["type"]=="int","different actual checked original index addition")
            left,right=idx_op["inputs"]
            l=formal_load(left,formals[1],a+2,a+5);c=shape(right,"const",a+6,a+7)
            need(c.get("scalar_constant")=="1" and l["block"]==c["block"]==idx_op["block"] and l["index"]<c["index"]<idx_op["index"],
                 "different actual ordered index addition operand producers")
        need(base_op["block"]==idx_op["block"]==op["block"] and base_op["index"]<idx_op["index"]<op["index"],
             "different actual source slice/index/read sample order")
        need(sum(place["id"] in item["places"] for item in instructions)==1,"different independent direct read physical place use")
        rows.append({"source":{"go_start":a,"go_end":b,"sha256":sha(part),"role":role},"place":place["id"],"value":value,"physical_go_type":values[value]["type"],"block":op["block"],"instruction":op["index"]})
    need(len({r["place"] for r in rows})==3 and len({r["value"] for r in rows})==3 and
         [r["instruction"] for r in rows]==sorted(r["instruction"] for r in rows),"different complete ordered original index read roster")
    def produced(op,a,b):
        matches=[r for r in instructions if r["op"]==op and r["span"]==span(a,b)]
        need(len(matches)==1 and len(matches[0]["results"])==1,"different actual checked bit expression producer")
        return matches[0]
    lo=produced("convert",2224,2238);hi=produced("convert",2241,2257)
    need(lo["inputs"]==[rows[1]["value"]] and hi["inputs"]==[rows[2]["value"]] and
         all(values[r["results"][0]]["type"]=="uint16" for r in (lo,hi)),"different actual typed uint16 conversion operands")
    shifted=produced("binary",2241,2260);combined=produced("binary",2224,2260)
    need(shifted.get("token")=="<<" and combined.get("token")=="|" and len(shifted["inputs"])==2 and
         shifted["inputs"][0]==hi["results"][0] and combined["inputs"]==[lo["results"][0],shifted["results"][0]] and
         all(values[r["results"][0]]["type"]=="uint16" for r in (shifted,combined)),
         "different exact original checked shift/or value join")
    c=points[shifted["inputs"][1]]
    need(c["op"]=="const" and c["span"]==span(2259,2260) and c.get("scalar_constant")=="8" and
         len(local["returns"])==1 and local["returns"][0]["inputs"]==combined["results"] and not local["returns"][0]["use_result_slots"],
         "different checked actual shift count and returned bit expression")
    return {"indexed_reads":rows,"converted_values":[lo["results"][0],hi["results"][0]],"shift_value":shifted["results"][0],"returned_value":combined["results"][0],
            "discarded_bounds_access_structurally_retained":True,"panic_identity_or_runtime":False}

def verify_primitive_fragment(local,root,physical_rows):
    outer=local["fragment"]
    if outer["status"]=="refused":
        need(isinstance(outer.get("failure"),str) and outer["failure"] and not outer.get("primitive_read_receipt"),"refused private renderer invented source")
        return {"status":"refused","reason":outer["failure"]}
    need(outer["status"]=="fragment_rendered" and not outer.get("failure") and not outer.get("receipt") and not outer.get("method_receipt") and not outer.get("search_method_receipt"),
         "different explicit no-stock receiverless source fragment scope")
    frag=outer["primitive_read_receipt"];proof=frag["primitive_read_proof"]
    need(frag["declaration"]==root and frag["startup_authority"] is False and frag["application_authority"] is False and frag["panic_identity_authority"] is False and
         frag["compiler_memory_runtime_sha256"]=="5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523" and
         proof["discarded_read_count"]==1 and proof["return_value"]==physical_rows["returned_value"] and len(proof["reads"])==3 and
         len(frag["params"])==2 and len(frag["results"])==1 and frag["params"][0]["go_type"] in ("[]byte","[]uint8") and
         frag["params"][0]["rust_type"]=="crate::go_memory::Slice<u8>" and frag["params"][1]=={"go_type":"int","rust_type":"i64"} and
         frag["results"]==[{"go_type":"uint16","rust_type":"u16"}] and re.fullmatch(r"s_[0-9]+_g_getUint16At",frag["rust_symbol"]),
         "different exact actual no-stock primitive fragment ABI/runtime/scope")
    places={r["id"]:r for r in local["place_rows"]}
    for j,(row,wanted) in enumerate(zip(proof["reads"],physical_rows["indexed_reads"])):
        expect={"known":True,"go_start":wanted["source"]["go_start"],"go_end":wanted["source"]["go_end"]}
        need(row["span"]==expect and row["place"]==wanted["place"] and row["value"]==wanted["value"] and
             row["block"]==wanted["block"] and row["instruction"]==wanted["instruction"] and row["discarded"]==(j==0) and
             row["base"]==places[row["place"]]["base"] and row["index"]==places[row["place"]]["index"],
             "different complete actual emitted source read binding")
    args=[f"mut v_{item['symbol']}_g_{item['name']}: "+abi["rust_type"] for item,abi in zip(local["formal_rows"],frag["params"])]
    signature="pub fn "+frag["rust_symbol"]+"("+", ".join(args)+") -> u16 {\n"
    def verify_emitted(raw,digest):
        need(isinstance(raw,str) and 0<len(raw.encode())<=65536 and sha(raw.encode())==digest and raw.startswith(signature),
             "different exact emitted private read signature/text")
        lines=[line for line in raw.split("\n") if line.strip()]
        position=-1
        for row in proof["reads"]:
            expected=f"t_{row['value']} = ((t_{row['base']}).index_place(i64::try_from(t_{row['index']}.clone()).unwrap_or(-1))).load();"
            need(lines.count(expected)==1 and lines.index(expected)>position,"different exact ordered actual emitted slice read, including discarded access")
            position=lines.index(expected)
        need(raw.count(".index_place(")==3 and ".store(" not in raw and
             lines.count(f"return t_{proof['return_value']}.clone();")==1 and
             set(re.findall(r"crate::([A-Za-z0-9_]+)::",raw))=={"go_memory"},
             "different complete actual emitted readonly source/root return/module scope")
        lo,hi=physical_rows["converted_values"];shift=physical_rows["shift_value"];returned=physical_rows["returned_value"]
        need(lines.count(f"t_{lo} = (t_{proof['reads'][1]['value']} as u16);")==1 and lines.count(f"t_{hi} = (t_{proof['reads'][2]['value']} as u16);")==1 and
             lines.count(f"t_{returned} = (t_{lo} | t_{shift});")==1,"different actual emitted checked conversion/or source operands")
        op=next(r for r in local["instruction_rows"] if shift in r["results"])
        count=op["inputs"][1];shift_lines=[line for line in lines if line.startswith(f"t_{shift} = ")]
        need(len(shift_lines)==1 and f"t_{hi} << (t_{count} as u32)" in shift_lines[0] and
             f"(t_{count} as u128) >= (u16::BITS as u128)" in shift_lines[0],"different actual emitted checked shift/count/width")
    # Independently require unique definitions and source-ordered uses
    # for both actual off+1 operands and actual shift count 8.
    instructions=local["instruction_rows"];points={v:op for op in instructions for v in op["results"]}
    values={row["id"]:row for row in local["value_rows"]}
    shifts=[op for op in instructions if op["op"]=="binary" and op.get("token")=="<<"]
    need(len(shifts)==1 and len(shifts[0]["inputs"])==2,"different actual checked primitive shift")
    count=shifts[0]["inputs"][1]
    def const_line(value,want):
        op=points[value]
        need(op["op"]=="const" and op.get("scalar_constant")==str(want) and values[value]["type"] in ("int","untyped int"),"different actual checked primitive constant")
        return f"t_{value} = ({want}i64);"
    count_line=const_line(count,8)
    additions=[]
    for row in (proof["reads"][0],proof["reads"][2]):
        value=row["index"];op=points[value]
        need(op["op"]=="binary" and op.get("token")=="+" and len(op["inputs"])==2 and values[value]["type"]=="int","different actual checked primitive index addition")
        left,right=op["inputs"];constant=const_line(right,1)
        additions.append((value,left,right,constant,f"t_{value} = t_{left}.wrapping_add(t_{right});",row["value"]))
    need(len({x[0] for x in additions})==2,"different complete primitive addition roster")
    prior_verify=verify_emitted
    def verify_emitted(raw,digest):
        prior_verify(raw,digest)
        lines=[line.strip() for line in raw.splitlines() if line.strip()]
        def definition(value,line):
            matches=[j for j,x in enumerate(lines) if x.startswith(f"t_{value} = ")]
            need(len(matches)==1 and lines[matches[0]]==line,"different unique actual emitted primitive operand definition")
            return matches[0]
        # Reconstruct every direct arm assignment from the independent
        # checked physical instruction/place/formal rows, not merely its
        # consumed temporary. The exact primitive route has one block.
        forms={r["symbol"]:r for r in local["formal_rows"]}
        places={r["id"]:r for r in local["place_rows"]}
        expected=[]
        for op in instructions:
            need(op["block"]==1 and len(op["results"])==1,"different exact primitive direct block/producer")
            value=op["results"][0];kind=op["op"];inputs=op["inputs"]
            if kind=="load":
                need(len(op["places"])==1 and not inputs,"different direct primitive load shape")
                pl=places[op["places"][0]]
                if pl["kind"]=="symbol":
                    formal=forms[pl["symbol"]]
                    expression=f"(v_{formal['symbol']}_g_{formal['name']}).load()"
                elif pl["kind"]=="index":
                    expression=f"((t_{pl['base']}).index_place(i64::try_from(t_{pl['index']}.clone()).unwrap_or(-1))).load()"
                else:raise ProbeError("different actual primitive source load place")
            elif kind=="const":
                need(op.get("scalar_constant") in ("1","8") and not inputs and not op["places"],"different exact primitive literal")
                expression=f"({op['scalar_constant']}i64)"
            elif kind=="convert":
                need(len(inputs)==1 and not op["places"] and values[value]["type"]=="uint16","different exact primitive conversion")
                expression=f"(t_{inputs[0]} as u16)"
            elif kind=="binary":
                need(len(inputs)==2 and not op["places"],"different exact primitive binary shape")
                left,right=inputs
                if op["token"]=="+":expression=f"t_{left}.wrapping_add(t_{right})"
                elif op["token"]=="|":expression=f"(t_{left} | t_{right})"
                elif op["token"]=="<<":expression=f'{{ if t_{right} < 0 {{ panic!("negative Go shift count"); }} if (t_{right} as u128) >= (u16::BITS as u128) {{ 0 }} else {{ t_{left} << (t_{right} as u32) }} }}'
                else:raise ProbeError("different actual primitive binary token")
            else:raise ProbeError("different actual primitive operation")
            expected.append(f"t_{value} = {expression};")
        expected.append(f"return t_{proof['return_value']}.clone();")
        prefix=["let mut pc: u32 = 1;","loop {","match pc {","1 => {"]
        tail=["}","_ => unreachable!(\"invalid Go IR program counter\"),","}","}","}"]
        need(lines.count(prefix[0])==1,"different exact primitive entry")
        entry=lines.index(prefix[0])
        need(lines[entry:]==prefix+expected+tail,"different complete ordered direct primitive arm/source custody")
        pre=[line for line in lines[1:entry]]
        formal_pre=[f"let mut v_{r['symbol']}_g_{r['name']} = crate::go_memory::Place::new(v_{r['symbol']}_g_{r['name']});" for r in local["formal_rows"]]
        need(pre[:len(formal_pre)]==formal_pre,"different exact primitive formal storage prelude")
        pre=pre[len(formal_pre):]
        need(len(pre)==len(values)+1 and re.fullmatch(r"let mut v_[1-9][0-9]*_g_: crate::go_memory::Place<u16> = crate::go_memory::Place::new\(0\);",pre[0]) is not None,
             "different sole unused primitive result slot")
        def zero_value(row):
            typ=row["type"]
            if typ in ("[]byte","[]uint8"):
                rt="crate::go_memory::Slice<u8>";zero="<crate::go_memory::Slice<u8>>::default()"
            elif typ in ("int","untyped int"):rt="i64";zero="0"
            elif typ in ("byte","uint8"):rt="u8";zero="0"
            elif typ=="uint16":rt="u16";zero="0"
            else:raise ProbeError("different primitive physical SSA type")
            return f"let mut t_{row['id']}: {rt} = {zero};"
        need(pre[1:]==[zero_value(values[v]) for v in sorted(values)],"different exact primitive value prelude")
        count_at=definition(count,count_line)
        shifted=shifts[0]["results"][0]
        shift_at=[j for j,line in enumerate(lines) if line.startswith(f"t_{shifted} = ")]
        need(len(shift_at)==1 and count_at<shift_at[0],"different actual shift operand definition/use order")
        for value,left,right,constant,addition,result in additions:
            left_at=[j for j,line in enumerate(lines) if line.startswith(f"t_{left} = ")]
            read_at=[j for j,line in enumerate(lines) if line.startswith(f"t_{result} = ")]
            need(len(left_at)==len(read_at)==1 and left_at[0]<definition(right,constant)<definition(value,addition)<read_at[0],"different actual index operand definition/use order")
    raw=frag["rust_fragment"];verify_emitted(raw,frag["rust_sha256"])
    mutations=[(count_line,count_line.replace("8i64","7i64"))]+[(row[4],row[4].replace(".wrapping_add(",".wrapping_sub(")) for row in additions]
    for original,changed in mutations:
        need(raw.count(original)==1 and original!=changed,"different exact copied primitive operand mutation")
        altered=raw.replace(original,changed,1)
        try:verify_emitted(altered,sha(altered.encode()))
        except ProbeError:pass
        else:raise ProbeError("accepted recomputed emitted wrong arithmetic operand")

    discarded=proof["reads"][0]
    wanted=f"t_{discarded['value']} = ((t_{discarded['base']}).index_place(i64::try_from(t_{discarded['index']}.clone()).unwrap_or(-1))).load();"
    removed=raw.replace(wanted,f"t_{discarded['value']} = 0u8;",1)
    need(removed!=raw,"missing actual emitted discarded-read mutation oracle")
    try:verify_emitted(removed,sha(removed.encode()))
    except ProbeError:pass
    else:raise ProbeError("accepted missing actual discarded bounds read with recomputed source digest")
    verify_emitted(raw,frag["rust_sha256"])
    return {"status":"fragment_rendered","rust_symbol":frag["rust_symbol"],"rust_sha256":frag["rust_sha256"],
            "runtime_memory_sha256":frag["compiler_memory_runtime_sha256"],"reads":proof["reads"],
            "return_value":proof["return_value"],"discarded_read_control":"same_digest_recomputed_missing_read_refused","arithmetic_definition_copied_controls":3,"complete_direct_arm_and_prelude_verified":True,
            "startup_authority":False,"application_authority":False,"panic_identity_authority":False}

def observe_get16(diagnostics,reject,selection,receipt,report,source):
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
    need(focus["root"]==ORIGINAL_ID and focus["local_body_requested"] is True and focus["local_fragment_requested"] is True and not focus.get("root_cuts_only") and not focus.get("root_cut_local_ir_requested") and
         not focus.get("root_cut_fragment_requested"),"different exact actual receiverless local body source route")
    root=None
    if ORIGINAL_ID in decls:
        root=independent_root(raw,decls,selection)
        report["checked_source"]["root"]=root
        report["source_index_extents"]=source_read_spans(raw)
    boundary=graph_free_boundary(checked,focus,root)
    if boundary is not None:
        outcome,report["focus"]=boundary;return outcome
    need(root is not None and focus["status"]=="complete_static_census" and focus["bodies"]==[root] and len(focus["sites"])==2 and
         not focus.get("cut_declarations") and 0<focus["visited_nodes"]<=4096,
         "different complete actual direct checked receiverless source census")
    for row,(a,b,part) in zip(focus["sites"],SITES):
        site=row["site"]
        need(site["owner"]==ORIGINAL_ID and site["kind"]=="conversion" and site["invocation"]=="call" and site["go_file"]==ORIGINAL and
             site["go_start"]==a and site["go_end"]==b and site["go_sha256"]==FILE_SHA and site["call_sha256"]==sha(part) and
             not site.get("target") and not row.get("boundary") and not site.get("receiver") and not site.get("selection") and not site.get("selection_indirect"),
             "different exact actual typed uint16 conversion checked source site")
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
        return "original_node_get16_local_ir_refused"
    need(local["status"]=="local_ir_checked" and not local.get("failure") and all(type(local[k]) is int and 0<local[k] for k in ("blocks","instructions","values","places")) and
         len(local["instruction_rows"])==local["instructions"] and len(local["value_rows"])==local["values"] and len(local["place_rows"])==local["places"] and
         Counter(r["op"] for r in local["instruction_rows"])==local["operations"] and not local.get("calls"),
         "different complete actual verified receiverless local structural receipt")
    report["local_ir"]={k:local[k] for k in ("blocks","instructions","values","places","operations")}
    report["physical_read_receipts"]=verified_read_ir(local,raw)
    report["fragment"]=verify_primitive_fragment(local,root,report["physical_read_receipts"])
    return "original_node_get16_private_fragment_rendered" if report["fragment"]["status"]=="fragment_rendered" else "original_node_get16_private_fragment_refused"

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
    report = {"schema": "rg-fresh-original-node-get16-private-fragment/v1",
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
        report["outcome"]=observe_get16(diagnostics,reject,report["selection"],receipt,report,source)
        full_custody(source,receipt)
        need(verify_selected_local_tree(source,report["selection"]["local_source_pins"])==report["selected_local_tree"],
            "changed actual selected source after private root observation")
        if report["outcome"]=="original_node_get16_private_fragment_rendered":
            exact_diagnostics=physical(diagnostics).read_bytes()
            need(sha(exact_diagnostics)==report["diagnostics_sha256"],"actual diagnostics changed before explicit retention")
            local=json.loads(exact_diagnostics)["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
            fragment=local["fragment"]["primitive_read_receipt"]
            raw_fragment=fragment["rust_fragment"].encode()
            need(sha(raw_fragment)==fragment["rust_sha256"]==report["fragment"]["rust_sha256"],"different exact measured emitted fragment before explicit retention")
            (out/"root.rs").write_bytes(raw_fragment)
            (out/"fragment-pins.json").write_text(json.dumps(report["fragment"],sort_keys=True,indent=2)+"\n")
        return int(report["outcome"]!="original_node_get16_private_fragment_rendered")
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="probe_integrity_or_operation_failure";report["first_reason"]=str(error)
        return exit_code
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps({k:report.get(k) for k in ("outcome","first_reason","first_reject","compiler_stage","diagnostics_sha256",
            "checked_source","focus","local_status","local_failure","local_ir","source_index_extents","physical_read_receipts","fragment","selected_local_tree","native_original_executed","rust_application_built_or_executed")}
            |{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
