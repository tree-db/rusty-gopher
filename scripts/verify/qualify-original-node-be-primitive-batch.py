#!/usr/bin/env python3
"""Combined actual unchanged Node BE16/32/64 primitive read source, native and Go-free Rust D/R. No database, previous workload replay or compiler changes."""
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
import stat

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
NODE_BLOB="19d2e66ed14bf807759a152419c17c4abf7fd0e1"
ORIGINAL_COMMIT="2981ed978647a4c197912596e2581eec663cd9fd"
COMPILER_COMMIT="bbd3375e1d454fb4e574429bcc95179678c92e68"
COMPILER_TREE="c098b3c8f7a860464f9c2c050e8af1b53dc7ad37"
MEMORY_PATH="internal/compiler/runtime/go_memory.rs"
MEMORY_BLOB="9a2453b43cde07f10468294e8a01f75e20b13665"
MEMORY_SHA="5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
PINS={
  "16": {
    "name": "getUint16BEAt",
    "id": "go.func/v1:treedb.dev/internal/node#getUint16BEAt",
    "start": 2264,
    "end": 2371,
    "digest": "64f455b70a266be7e28abec689596e01f8c7a2542bab35594f25dc68afd97fca",
    "body_digest": "2819eb9896f4c75b8d434db8b9ea8e963198bd093a5d2e3271037b68ba3fc524",
    "sig": "func(b []byte, off int) uint16"
  },
  "32": {
    "name": "getUint32BEAt",
    "id": "go.func/v1:treedb.dev/internal/node#getUint32BEAt",
    "start": 2534,
    "end": 2693,
    "digest": "6563c910e6427152931f9ce7c84bbf444cb44da6095fa1463db8123fd6b270e3",
    "body_digest": "f4e900cc922710b60d8439902e244d6e1464a471220e9697a3850b81d0407ef6",
    "sig": "func(b []byte, off int) uint32"
  },
  "64": {
    "name": "getUint64BEAt",
    "id": "go.func/v1:treedb.dev/internal/node#getUint64BEAt",
    "start": 2956,
    "end": 3215,
    "digest": "725ed057881c1e29ae631fea64412b12688f6f904fa6a12d3b418f2068e76fe3",
    "body_digest": "490457825123397231103945183bbaf6fc5834fec62249a6de2d398deb693800",
    "sig": "func(b []byte, off int) uint64"
  }
}
PREVIOUS_BLOCK_HEAD="93b72b420d83e6370b2c4157df462754aa99db0f"
PREVIOUS_BLOCK_JOB=162035058517

def span(a,b):return {"known":True,"go_start":a,"go_end":b}
def norm_type(s):return {"byte":"uint8","[]byte":"[]uint8"}.get(s,s)
def parse_source(raw,bits,selection):
    pin=PINS[str(bits)];start,end=pin["start"],pin["end"];source=raw[start:end]
    need(len(raw)==17532 and sha(raw)==FILE_SHA==selection["local_source_pins"][ORIGINAL] and common.git_blob(raw)==NODE_BLOB and
        sha(source)==pin["digest"] and sha(source[source.index(b"{"):])==pin["body_digest"],"different exact original primitive source bytes")
    width=bits//8
    # Independently authenticate the complete pinned body shape, not a
    # generated substitute. Each original offset/shift is derived from
    # actual source bytes, then compared to the width's BE expression.
    text=source.decode("ascii")
    assert_prefix=f"func {pin['name']}(b []byte, off int) uint{bits} {{\n\t_ = b[off+{width-1}]\n\treturn "
    need(text.startswith(assert_prefix) and text.endswith("\n}"),"different exact original BE primitive source shape")
    discarded_a=start+text.index("b[off+")
    discarded_b=discarded_a+len(f"b[off+{width-1}]")
    terms=[];expression=text[len(assert_prefix):-2]
    pattern=rf"uint{bits}\((b\[off(?:\+([0-9]+))?\])\)(?:<<([0-9]+))?"
    found=list(re.finditer(pattern,expression))
    need(len(found)==width,"different complete original BE expression terms")
    for n,m in enumerate(found):
        idx=int(m.group(2) or 0);shift=int(m.group(3) or 0)
        need(idx==n and shift==8*(width-1-n) and (m.group(3) is None)==(shift==0),
            "different exact original BE offset/shift sequence")
        if n:need(re.fullmatch(r"\s*\|\s*",expression[found[n-1].end():m.start()]) is not None,"different source BE OR chain")
        base=start+len(assert_prefix)
        ca=base+m.start();cb=base+m.end(1)+1;ra=base+m.start(1);rb=base+m.end(1)
        term={"conversion":(ca,cb),"read":(ra,rb),"offset":idx,"shift":shift,"term":(base+m.start(),base+m.end())}
        if shift:term["shift_count"]=(base+m.start(3),base+m.end(3))
        terms.append(term)
    need(found[0].start()==0 and found[-1].end()==len(expression),"different exact original BE returned expression extent")
    return {"pin":pin,"width":width,"discarded":(discarded_a,discarded_b,width-1),"terms":terms,
            "return_span":(start+text.index("return "),end-2)}

def checked_root(plan,decls):
    pin=plan["pin"];row=decls.get(pin["id"])
    need(row is not None and row["id"]==pin["id"] and row["go_file"]==ORIGINAL and row["go_sha256"]==FILE_SHA and
        row["go_start"]==pin["start"] and row["go_end"]==pin["end"] and row["declaration_sha256"]==pin["digest"] and
        row["body_sha256"]==pin["body_digest"] and row["function"]==pin["name"] and row["role"]=="function" and
        row["go_signature"]==pin["sig"] and row["status"]=="source_checked_unprobed" and not row.get("generic"),
        "different exact checked original BE declaration")
    return row

def verify_read_ir(local,plan,bits):
    rows=local["instruction_rows"];vals={r["id"]:r for r in local["value_rows"]};places={r["id"]:r for r in local["place_rows"]}
    points={v:r for r in rows for v in r["results"]}
    need(len(rows)==local["instructions"] and len(vals)==len(local["value_rows"])==local["values"] and
        len(places)==len(local["place_rows"])==local["places"] and len(points)==len(rows)==len(vals) and
        all(r["block"]==1 and len(r["results"])==1 and type(r["index"]) is int and r["index"]>=0 for r in rows) and
        [r["index"] for r in rows]==list(range(len(rows))) and Counter(r["op"] for r in rows)==local["operations"] and local["blocks"]==1,
        "different actual exact one-block BE IR census")
    formals=local["formal_rows"]
    need(len(formals)==2 and [r["name"] for r in formals]==["b","off"] and norm_type(formals[0]["type"])=="[]uint8" and
        formals[1]["type"]=="int" and formals[0]["symbol"]!=formals[1]["symbol"] and not local.get("receiver"),
        "different actual BE formal ABI")
    used=set();used_places=set()
    def producer(v,kind,a,b,ty=None):
        op=points[v];value=vals[v]
        need(v not in used and op["op"]==kind and op["results"]==[v] and op["span"]==span(a,b)==value["span"] and
            norm_type(op["type"])==norm_type(value["type"]) and (ty is None or norm_type(value["type"])==norm_type(ty)) and
            not op.get("symbol") and not op.get("instance") and not op.get("callee") and not op.get("spread") and not op.get("field_path") and op["bound_mask"]==0,
            "different exact actual BE producer/source/type")
        used.add(v);return op
    def load_formal(v,formal,a,b):
        op=producer(v,"load",a,b,formal["type"])
        need(len(op["places"])==1 and not op["inputs"] and not op.get("token") and not op.get("scalar_constant"),"different complete sampled formal load")
        pl=places[op["places"][0]]
        need(pl["id"] not in used_places and pl["kind"]=="symbol" and pl["symbol"]==formal["symbol"] and
            norm_type(pl["type"])==norm_type(formal["type"]) and pl["span"]==span(a,b) and not pl.get("parent") and not pl.get("base") and
            not pl.get("index") and not pl.get("field_path"),"different actual canonical formal place")
        used_places.add(pl["id"]);return op
    def constant(v,want,a,b):
        op=producer(v,"const",a,b)
        need(op.get("scalar_constant")==str(want) and vals[v]["type"] in ("int","untyped int") and not op["inputs"] and not op["places"] and not op.get("token"),
            "different actual exact BE integer literal")
        return op
    def by_source(kind,a,b):
        matched=[r for r in rows if r["op"]==kind and r["span"]==span(a,b)]
        need(len(matched)==1,"different unique actual BE source operation")
        return matched[0]["results"][0]
    def read(a,b,off):
        value=by_source("load",a,b);op=producer(value,"load",a,b,"uint8")
        need(len(op["places"])==1 and not op["inputs"] and not op.get("token") and not op.get("scalar_constant"),"different actual direct indexed read")
        pl=places[op["places"][0]]
        need(pl["id"] not in used_places and pl["kind"]=="index" and pl["span"]==span(a,b) and norm_type(pl["type"])=="uint8" and
            not pl.get("symbol") and not pl.get("parent") and not pl.get("field_path"),"different actual independent indexed byte place")
        used_places.add(pl["id"]);base,index=pl["base"],pl["index"]
        baseop=load_formal(base,formals[0],a,a+1)
        if off==0:idxop=load_formal(index,formals[1],a+2,b-1)
        else:
            idxop=producer(index,"binary",a+2,b-1,"int")
            need(idxop.get("token")=="+" and len(idxop["inputs"])==2 and not idxop["places"] and not idxop.get("scalar_constant"),"different actual checked BE index addition")
            left,right=idxop["inputs"];l=load_formal(left,formals[1],a+2,a+5);c=constant(right,off,a+6,b-1)
            need(l["index"]<c["index"]<idxop["index"],"different actual ordered BE index operands")
        need(baseop["index"]<idxop["index"]<op["index"],"different actual ordered BE slice/index/read")
        return {"span":span(a,b),"place":pl["id"],"base":base,"index":index,"value":value,"block":1,"instruction":op["index"]}
    a,b,offset=plan["discarded"];discarded=read(a,b,offset)
    receipts=[dict(discarded,discarded=True)];aggregate=None;first_start=None;last_read=discarded["instruction"]
    ty=f"uint{bits}"
    shifts=[];adds=[]
    for term in plan["terms"]:
        a,b=term["read"];rr=read(a,b,term["offset"]);receipts.append(dict(rr,discarded=False))
        need(last_read<rr["instruction"],"different actual ordered original BE read roster");last_read=rr["instruction"]
        ca,cb=term["conversion"];cv=by_source("convert",ca,cb);co=producer(cv,"convert",ca,cb,ty)
        need(co["inputs"]==[rr["value"]] and not co["places"] and not co.get("token") and not co.get("scalar_constant") and rr["instruction"]<co["index"],
            "different original BE conversion sample")
        value=cv
        if term["shift"]:
            sa,sb=term["term"];sv=by_source("binary",sa,sb);shift=producer(sv,"binary",sa,sb,ty)
            need(shift.get("token")=="<<" and len(shift["inputs"])==2 and shift["inputs"][0]==cv and not shift["places"],
                "different exact BE left shift source")
            count_a,count_b=term["shift_count"];count=constant(shift["inputs"][1],term["shift"],count_a,count_b)
            need(co["index"]<count["index"]<shift["index"],"different actual BE shift chronology")
            shifts.append((sv,shift["inputs"][1],term["shift"]));value=sv
        if aggregate is None:
            aggregate=value;first_start=term["term"][0]
        else:
            end=term["term"][1];merged=by_source("binary",first_start,end);op=producer(merged,"binary",first_start,end,ty)
            need(op.get("token")=="|" and op["inputs"]==[aggregate,value] and not op["places"] and
                points[aggregate]["index"]<points[value]["index"]<op["index"],"different exact original BE OR chain")
            aggregate=merged
    use_count=sum(r["value"] in x["inputs"] for r in receipts[:1] for x in rows)
    need(use_count==0 and all(len(r["results"])==1 for r in rows) and used==set(vals) and used_places==set(places) and
        len({x["place"] for x in receipts})==plan["width"]+1,"different complete physical BE operation/read/unused-discard roster")
    returns=local["returns"]
    need(len(returns)==1 and returns[0]["block"]==1 and returns[0]["inputs"]==[aggregate] and returns[0]["use_result_slots"] is False and
        returns[0]["span"]==span(*plan["return_span"]) and vals[aggregate]["type"]==ty,"different exact actual BE return")
    return {"reads":receipts,"return_value":aggregate,"shifts":shifts,"operations":len(rows)}

def verify_be_fragment(local,root,plan,physical,bits):
    outer=local["fragment"]
    need(outer["status"]=="fragment_rendered" and not outer.get("failure") and not outer.get("receipt") and not outer.get("method_receipt") and not outer.get("search_method_receipt"),
        "different rendered/no-stock private BE fragment")
    frag=outer["primitive_read_receipt"];proof=frag["primitive_read_proof"]
    rt=f"u{bits}";gt=f"uint{bits}"
    need(frag["declaration"]==root and frag["startup_authority"] is False and frag["application_authority"] is False and frag["panic_identity_authority"] is False and
        frag["compiler_memory_runtime_sha256"]==MEMORY_SHA and proof["discarded_read_count"]==1 and proof["return_value"]==physical["return_value"] and
        proof["reads"]==physical["reads"] and len(frag["params"])==2 and frag["params"][0]["go_type"] in ("[]byte","[]uint8") and
        frag["params"][0]["rust_type"]=="crate::go_memory::Slice<u8>" and frag["params"][1]=={"go_type":"int","rust_type":"i64"} and
        frag["results"]==[{"go_type":gt,"rust_type":rt}] and re.fullmatch(r"s_[0-9]+_g_"+plan["pin"]["name"],frag["rust_symbol"]),
        "different exact actual BE fragment receipt/source ABI")
    vals={v["id"]:v for v in local["value_rows"]};places={r["id"]:r for r in local["place_rows"]};forms={r["symbol"]:r for r in local["formal_rows"]}
    args=[f"mut v_{form['symbol']}_g_{form['name']}: "+abi["rust_type"] for form,abi in zip(local["formal_rows"],frag["params"])]
    signature="pub fn "+frag["rust_symbol"]+"("+", ".join(args)+f") -> {rt} {{"
    expected=[];lines_by_value={}
    for op in local["instruction_rows"]:
        v=op["results"][0];kind=op["op"];inputs=op["inputs"]
        if kind=="load":
            pl=places[op["places"][0]]
            if pl["kind"]=="symbol":
                form=forms[pl["symbol"]];expr=f"(v_{form['symbol']}_g_{form['name']}).load()"
            elif pl["kind"]=="index":
                expr=f"((t_{pl['base']}).index_place(i64::try_from(t_{pl['index']}.clone()).unwrap_or(-1))).load()"
            else:raise ProbeError("different actual BE load place")
        elif kind=="const":expr=f"({op['scalar_constant']}i64)"
        elif kind=="convert":expr=f"(t_{inputs[0]} as {rt})"
        elif kind=="binary":
            left,right=inputs
            if op["token"]=="+":expr=f"t_{left}.wrapping_add(t_{right})"
            elif op["token"]=="|":expr=f"(t_{left} | t_{right})"
            elif op["token"]=="<<":
                expr=f'{{ if t_{right} < 0 {{ panic!("negative Go shift count"); }} if (t_{right} as u128) >= ({rt}::BITS as u128) {{ 0 }} else {{ t_{left} << (t_{right} as u32) }} }}'
            else:raise ProbeError("different exact actual BE binary operation")
        else:raise ProbeError("different actual BE rendered operation")
        row=f"t_{v} = {expr};";expected.append(row);lines_by_value[v]=row
    expected.append(f"return t_{proof['return_value']}.clone();")
    prefix=["let mut pc: u32 = 1;","loop {","match pc {","1 => {"]
    tail=["}","_ => unreachable!(\"invalid Go IR program counter\"),","}","}","}"]
    formal_pre=[f"let mut v_{r['symbol']}_g_{r['name']} = crate::go_memory::Place::new(v_{r['symbol']}_g_{r['name']});" for r in local["formal_rows"]]
    def zero_value(row):
        t=norm_type(row["type"])
        if t=="[]uint8":ty="crate::go_memory::Slice<u8>";zero="<crate::go_memory::Slice<u8>>::default()"
        elif t in ("int","untyped int"):ty="i64";zero="0"
        elif t=="uint8":ty="u8";zero="0"
        elif t==gt:ty=rt;zero="0"
        else:raise ProbeError("different actual BE value type")
        return f"let mut t_{row['id']}: {ty} = {zero};"
    def verify(raw,digest):
        need(isinstance(raw,str) and 0<len(raw.encode())<=65536 and sha(raw.encode())==digest and
            all(c in "\n\t" or 32<=ord(c)<=126 for c in raw),"different exact ASCII/LF emitted BE source")
        lines=[line.strip(" \t") for line in raw.split("\n") if line.strip(" \t")]
        need(lines[0]==signature and lines.count(prefix[0])==1 and raw.count(".index_place(")==plan["width"]+1 and ".store(" not in raw and
            set(re.findall(r"crate::([A-Za-z0-9_]+)::",raw))=={"go_memory"},"different exact BE emitted root signature/readonly modules")
        entry=lines.index(prefix[0]);pre=lines[1:entry]
        need(lines[entry:]==prefix+expected+tail and pre[:len(formal_pre)]==formal_pre,
            "different complete ordered actual BE direct arm")
        pre=pre[len(formal_pre):]
        need(len(pre)==len(vals)+1 and re.fullmatch(r"let mut v_[1-9][0-9]*_g_: crate::go_memory::Place<"+rt+r"> = crate::go_memory::Place::new\(0\);",pre[0]) is not None and
            pre[1:]==[zero_value(vals[v]) for v in sorted(vals)],"different actual BE result/value prelude")
    raw=frag["rust_fragment"];verify(raw,frag["rust_sha256"])
    d=proof["reads"][0]["value"];line=lines_by_value[d];changed=raw.replace(line,f"t_{d} = 0u8;",1);need(changed!=raw,"missing emitted discarded BE read")
    try:verify(changed,sha(changed.encode()))
    except ProbeError:pass
    else:raise ProbeError("accepted copied emitted BE discarded read omission")
    shift,count,want=physical["shifts"][0];line=lines_by_value[count];changed=raw.replace(line,line.replace(f"({want}i64)",f"({want-1}i64)"),1)
    need(changed!=raw,"missing emitted BE shift copied control")
    try:verify(changed,sha(changed.encode()))
    except ProbeError:pass
    else:raise ProbeError("accepted copied emitted BE shift count")
    verify(raw,frag["rust_sha256"])
    return raw.encode(),frag["rust_symbol"],{"root":plan["pin"]["id"],"width":bits,"reads":len(proof["reads"]),"discarded_reads":1,
        "physical_operations":physical["operations"],"rust_sha256":frag["rust_sha256"],"rust_symbol":frag["rust_symbol"],"complete_direct_dispatch_verified":True,"copied_source_controls":2}
def observe_be(diagnostics,reject,selection,receipt,report,source,plan,bits):
    ident=plan["pin"]["id"]
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest;report["compiler_stage"]=typed.get("stage")
    need(typed["schema"]=="go2rust-typed-ir-diagnostics/v1" and typed["status"]=="failed" and typed["scope"]=="selected" and
        typed["normal_failure"]==reject and typed["stage"]=="source" and reject["code"]=="typed-ir-source" and
        typed.get("archived_source_input") is None and typed["graph_state"]=="not_built" and typed["functions"]==[] and typed["override_candidates"]==[],
        "nonqualifying actual source-only private-root observation")
    admission=typed["archive_source_admission"]
    need(admission["schema"]=="go2rust-archive-source-admission/v1" and admission["source_preflight_complete"] is True and
        admission["normal_failure"]==reject["detail"] and admission["archive_module_limit"]==24 and
        admission["diagnostic_census_only"] is True and admission["diagnostic_focus"]==ident and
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
    if admission.get("diagnostic_fragment_only_stop"):
        need(first is None and reject["detail"]=="explicit focused local fragment report-only observation; normal source preflight complete" and all(r["status"]=="manifest_authenticated" for r in modules) and all(r["status"]=="source_preflight_checked" for r in packages),"different clean explicit source-only fragment stop")
    else:need(first is not None and first["failure"]==reject["detail"],"different actual first ordered preflight refusal")
    checked=admission["diagnostic_checked_source"]
    rows=verify_compact_checked_census(checked,selection)
    report["checked_source"]={"packages":checked.get("typechecked_packages",0),"declarations":checked.get("checked_declarations",0),
        "complete":checked["diagnostic_roster_complete"],"root":None}
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls"),"incomplete source roster invented focus")
        report.update({"status":"checked_source_refused","reason":safe_reason(checked.get("failure"))})
        raise ProbeError("actual BE checked source refused")
    decls={}
    for pkg in rows:
        for row in pkg.get("declarations",[]):
            need(row["id"] not in decls,"duplicate actual checked declaration")
            decls[row["id"]]=row
    raw=physical(source/ORIGINAL).read_bytes()
    # The actual physical file remains pinned even if the checked root
    # is absent; graph-free refusal is handled before declaration access.
    need(sha(raw)==FILE_SHA and common.git_blob(raw)==NODE_BLOB,"different selected original BE source")
    focus=checked["focused_source_calls"]
    need(focus["root"]==ident and focus["local_body_requested"] is True and focus["local_fragment_requested"] is True and not focus.get("root_cuts_only") and
         not focus.get("root_cut_local_ir_requested") and not focus.get("root_cut_fragment_requested"),"different actual receiverless local body/fragment route")
    if not focus.get("complete_direct_static_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and focus["bodies"]==[] and focus["sites"]==[] and
            not focus.get("local_body") and isinstance(focus.get("failure"),str) and focus["failure"],"incomplete BE focus invented physical body")
        report.update({"status":"root_focus_refused","reason":safe_reason(focus["failure"])})
        raise ProbeError("actual BE root focus refused")
    root=checked_root(plan,decls)
    need(focus["status"]=="complete_static_census" and focus["bodies"]==[root] and len(focus["sites"])==plan["width"] and
         not focus.get("cut_declarations") and 0<focus["visited_nodes"]<=4096,"different complete actual BE checked source census")
    expected={term["conversion"] for term in plan["terms"]};seen=set()
    for row in focus["sites"]:
        site=row["site"];key=(site["go_start"],site["go_end"]);a,b=key
        need(key in expected and key not in seen and site["owner"]==ident and site["kind"]=="conversion" and site["invocation"]=="call" and
            site["go_file"]==ORIGINAL and site["go_sha256"]==FILE_SHA and site["call_sha256"]==sha(raw[a:b]) and
            not site.get("target") and not row.get("boundary") and not site.get("receiver") and not site.get("selection") and
            not site.get("selection_indirect") and not site.get("generic") and not site.get("closure_depth"),"different actual original BE checked conversion site")
        seen.add(key)
    need(seen==expected,"different complete actual BE conversion site set")
    report["checked_source"]={"packages":checked["typechecked_packages"],"declarations":checked["checked_declarations"],"exact_root":True,"conversion_sites":len(seen)}
    local=focus["local_body"]
    need(local["schema"]=="go2rust-archive-diagnostic-focused-local-ir/v1" and local["root"]==ident and local["declaration"]==root and
         local["startup_expanded"] is False and local["emission_authority"] is False and isinstance(local.get("fragment"),dict),"different actual receiverless structural authority")
    if local["status"]=="refused":
        need(isinstance(local.get("failure"),str) and local["failure"] and all(local.get(k,0)==0 for k in ("blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("operations","calls","formal_rows","value_rows","place_rows","instruction_rows","returns")) and
            local["fragment"]["status"]=="blocked_by_local_ir" and not local["fragment"].get("primitive_read_receipt"),"refused original BE local IR invented rows")
        report.update({"status":"local_ir_refused","reason":safe_reason(local["failure"])})
        raise ProbeError("actual BE local IR refused")
    need(local["status"]=="local_ir_checked" and not local.get("failure") and not local.get("calls"),"different actual checked BE local IR")
    physical_rows=verify_read_ir(local,plan,bits)
    outer=local["fragment"]
    if outer["status"]=="refused":
        need(isinstance(outer.get("failure"),str) and outer["failure"] and not outer.get("primitive_read_receipt"),"refused BE renderer invented source")
        report.update({"status":"fragment_refused","reason":safe_reason(outer["failure"])})
        raise ProbeError("actual BE private renderer refused")
    raw_source,symbol,rendered=verify_be_fragment(local,root,plan,physical_rows,bits)
    need(sha(diagnostics.read_bytes())==digest,"changed private actual diagnostic before BE source retention")
    report.update({"status":"fragment_rendered",**rendered})
    return raw_source,symbol

# Known public fixed diagnostic literals only. Unknown diagnostic text
# may contain local paths: retain a nonprivate diagnostic digest, not text.
def safe_reason(value):
    if not isinstance(value,str):return None
    if value in SAFE_REASONS:return value
    return {"omitted":True,"bytes":len(value.encode()),"sha256":sha(value.encode())}
SAFE_REASONS=frozenset([
  "complete checked source and physical operation/place/read coverage",
  "different actual checked original primitive read source",
  "different actual original primitive read file",
  "different actual verified local IR extent",
  "different bounded actual ordinary primitive read renderer",
  "different exact actual checked primitive read declaration",
  "different exact verified nonstartup receiverless primitive read frame",
  "exact checked focus declaration has no ordinary non-generic body",
  "exact checked focus declaration not found",
  "exact checked formal identity",
  "exact explicit returned source value",
  "exact single-block receiverless frame",
  "exact sole physical expression producer",
  "explicit focused local fragment report-only observation; normal source preflight complete",
  "focused primitive read source: complete checked source and physical operation/place/read coverage",
  "focused primitive read source: different actual checked original primitive read source",
  "focused primitive read source: different actual original primitive read file",
  "focused primitive read source: different actual verified local IR extent",
  "focused primitive read source: different bounded actual ordinary primitive read renderer",
  "focused primitive read source: different exact actual checked primitive read declaration",
  "focused primitive read source: different exact verified nonstartup receiverless primitive read frame",
  "focused primitive read source: exact checked formal identity",
  "focused primitive read source: exact explicit returned source value",
  "focused primitive read source: exact single-block receiverless frame",
  "focused primitive read source: exact sole physical expression producer",
  "focused primitive read source: private primitive read renderer interrupted",
  "focused primitive read source: unique discarded source bounds read",
  "focused primitive read source: unproved private primitive read runtime module",
  "private primitive read renderer interrupted",
  "unique discarded source bounds read",
  "unproved checked primitive read: complete checked source and physical operation/place/read coverage",
  "unproved checked primitive read: different actual checked original primitive read source",
  "unproved checked primitive read: different actual original primitive read file",
  "unproved checked primitive read: different actual verified local IR extent",
  "unproved checked primitive read: different bounded actual ordinary primitive read renderer",
  "unproved checked primitive read: different exact actual checked primitive read declaration",
  "unproved checked primitive read: different exact verified nonstartup receiverless primitive read frame",
  "unproved checked primitive read: exact checked formal identity",
  "unproved checked primitive read: exact explicit returned source value",
  "unproved checked primitive read: exact single-block receiverless frame",
  "unproved checked primitive read: exact sole physical expression producer",
  "unproved checked primitive read: private primitive read renderer interrupted",
  "unproved checked primitive read: unique discarded source bounds read",
  "unproved checked primitive read: unproved private primitive read runtime module",
  "unproved private primitive read runtime module"
])

NATIVE_OBSERVER_PATH="internal/node/zz_rusty_gopher_original_be_witness.go"
NATIVE_COMMAND_PATH="cmd/rg-original-be-native-witness/main.go"
NATIVE_OBSERVER=r'''package node

// Temporary qualification observer: the implementations under test
// remain the original unmodified, selected Node functions.
func RustyGopherOriginalBEWitness(bits int,b []byte,off int)(v uint64,trapped bool){
    defer func(){if recover()!=nil{v=0;trapped=true}}()
    switch bits{
    case 16:v=uint64(getUint16BEAt(b,off))
    case 32:v=uint64(getUint32BEAt(b,off))
    case 64:v=getUint64BEAt(b,off)
    default:panic("invalid synthetic width")
    }
    return
}
'''
NATIVE_COMMAND=r'''package main
import("bytes";"encoding/hex";"fmt";"os";"strconv";"strings";"treedb.dev/internal/node")
func integer(s string)int{n,e:=strconv.Atoi(s);if e!=nil{panic("invalid synthetic integer")};return n}
func main(){
    if len(os.Args)!=2{panic("expected synthetic matrix")}
    raw,e:=os.ReadFile(os.Args[1]);if e!=nil{panic("cannot read synthetic matrix")}
    for _,line:=range strings.Split(strings.TrimSuffix(string(raw),"\n"),"\n"){
        p:=strings.Split(line,"|");if len(p)!=7{panic("invalid synthetic matrix row")}
        bits,lo,hi,mx,off:=integer(p[0]),integer(p[3]),integer(p[4]),integer(p[5]),integer(p[6])
        var whole,view []byte
        if p[2]=="nil"{
            if lo!=0||hi!=0||mx!=-1{panic("invalid synthetic nil descriptor")}
        }else{
            decoded,e:=hex.DecodeString(p[2]);if e!=nil{panic("invalid synthetic bytes")}
            whole=make([]byte,len(decoded));copy(whole,decoded)
            if mx<0{view=whole[lo:hi]}else{view=whole[lo:hi:mx]}
        }
        oldNil,oldLen,oldCap:=view==nil,len(view),cap(view)
        oldVisible:=append([]byte(nil),view...);oldWhole:=append([]byte(nil),whole...)
        value,caught:=node.RustyGopherOriginalBEWitness(bits,view,off)
        same:=oldNil==(view==nil)&&oldLen==len(view)&&oldCap==cap(view)&&bytes.Equal(oldVisible,view)&&bytes.Equal(oldWhole,whole)
        fmt.Printf("%d|%s|%t|%016x|%t|%d|%d|%t\n",bits,p[1],caught,value,same,oldLen,oldCap,oldNil)
    }
}
'''
RUST_DRIVER=r'''#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod be16;
mod be32;
mod be64;
use go_memory::Slice;
fn decode_hex(s:&str)->Vec<u8>{
    assert_eq!(s.len()%2,0);
    let mut v=Vec::with_capacity(s.len()/2);
    for i in (0..s.len()).step_by(2){v.push(u8::from_str_radix(&s[i..i+2],16).unwrap())}
    v
}
fn main(){
    let args:Vec<_>=std::env::args_os().collect();assert_eq!(args.len(),2);
    let matrix=std::fs::read_to_string(&args[1]).unwrap();
    std::panic::set_hook(Box::new(|_|{}));
    for line in matrix.lines(){
        let p:Vec<_>=line.split('|').collect();assert_eq!(p.len(),7);
        let bits=p[0].parse::<u32>().unwrap();
        let lo=p[3].parse::<i64>().unwrap();let hi=p[4].parse::<i64>().unwrap();let mx=p[5].parse::<i64>().unwrap();let off=p[6].parse::<i64>().unwrap();
        let whole=if p[2]=="nil"{Slice::<u8>::default()}else{Slice::literal(decode_hex(p[2]))};
        let view=if p[2]=="nil"{assert_eq!((lo,hi,mx),(0,0,-1));whole.clone()}else{whole.view(Some(lo),Some(hi),if mx<0{None}else{Some(mx)})};
        let old_nil=view.is_nil();let old_len=view.len();let old_cap=view.cap();let old_visible=view.to_vec();let old_whole=whole.to_vec();
        let res=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||match bits{
            16=>u64::from(be16::@BE16@(view.clone(),off)),
            32=>u64::from(be32::@BE32@(view.clone(),off)),
            64=>be64::@BE64@(view.clone(),off),
            _=>panic!("invalid synthetic width"),
        }));
        let (caught,value)=match res{Ok(value)=>(false,value),Err(_)=>(true,0u64)};
        let same=old_nil==view.is_nil()&&old_len==view.len()&&old_cap==view.cap()&&old_visible==view.to_vec()&&old_whole==whole.to_vec();
        println!("{}|{}|{}|{:016x}|{}|{}|{}|{}",bits,p[1],caught,value,same,old_len,old_cap,old_nil);
    }
}
'''
def exclusive(path,data):
    need(path.parent.resolve(strict=True)==path.parent and not path.exists() and not path.is_symlink(),"different fresh owner-only output path")
    with path.open("xb") as handle:handle.write(data)
    need(path.stat().st_mode & 0o777==0o600,"different owner-only file mode")
    return path

def matrix_bytes():
    # Entirely synthetic public control data. The native and generated
    # Rust probes consume the same immutable case descriptors; Python
    # independently constructs expected BE values and catch-only flags.
    cases=[]
    def seq(n):return bytes((i*73+0x89)&255 for i in range(n))
    for bits in (16,32,64):
        w=bits//8
        def add(label,whole,lo,hi,mx,off):
            cases.append((bits,label,whole,lo,hi,mx,off))
        add("nil",None,0,0,-1,0)
        add("empty",b"",0,0,-1,0)
        add("one-short",seq(w-1),0,w-1,-1,0)
        add("exact",seq(w),0,w,-1,0)
        add("exact-plus1",seq(w),0,w,-1,1)
        add("minus1",seq(w),0,w,-1,-1)
        add("long-first",seq(w+3),0,w+3,-1,0)
        add("long-last",seq(w+3),0,w+3,-1,3)
        add("long-short",seq(w+3),0,w+3,-1,4)
        add("zeros",bytes(w),0,w,-1,0)
        add("ones",bytes([255])*w,0,w,-1,0)
        add("high-bits",bytes(0x80 if j%2==0 else 0x7f for j in range(w)),0,w,-1,0)
        add("subview",seq(w+5),2,w+2,-1,0)
        add("clipped-subview-short",seq(w+5),2,w+2,w+2,1)
    need(len(cases)==42 and len({(r[0],r[1]) for r in cases})==42,"different complete synthetic BE matrix")
    data=[];oracle=[];valid=traps=0
    for bits,label,whole,lo,hi,mx,off in cases:
        nil=whole is None;raw=b"" if nil else whole;view=raw[lo:hi];capacity=(len(raw) if mx<0 else mx)-lo
        width=bits//8;ok=off>=0 and off+width<=len(view)
        v=int.from_bytes(view[off:off+width],"big") if ok else 0
        valid+=int(ok);traps+=int(not ok)
        data.append(f"{bits}|{label}|{'nil' if nil else raw.hex()}|{lo}|{hi}|{mx}|{off}\n")
        oracle.append(f"{bits}|{label}|{str(not ok).lower()}|{v:016x}|true|{len(view)}|{capacity}|{str(nil).lower()}\n")
    need(valid==21 and traps==21,"different synthetic BE valid/catch-only roster")
    return "".join(data).encode(),"".join(oracle).encode(),{"rows":42,"valid_rows":valid,"catch_only_rows":traps,"widths":[16,32,64]}

def status_rows(paths):
    return "".join("?? "+p+"\n" for p in sorted(paths)).encode()

def native_source_custody(source,receipt,selection,extra):
    need(git(source,"rev-parse","HEAD").strip().decode()==receipt["commit"] and git(source,"rev-parse","HEAD^{tree}").strip().decode()==receipt["tree"] and
        git(source,"status","--porcelain=v1","--untracked-files=all")==status_rows(set(ADDITIONS)|set(extra)) and
        sha(physical(source/"go.mod").read_bytes())==receipt["go_mod_sha256"] and sha(physical(source/"go.sum").read_bytes())==receipt["go_sum_sha256"],
        "different exact original source plus temporary additive native observer")
    for path,digest in selection["local_source_pins"].items():
        need(sha(physical(source/path).read_bytes())==digest,"changed selected original source during native qualification")
    for path,data in {**ADDITIONS,**extra}.items():
        need(physical(source/path).read_bytes()==data,"changed exact additive native/reachability source")

def safe_process_failure(result,stage,report):
    report["process_stage"]=stage;report["process_status"]=result.returncode
    if result.returncode==0:return
    # Compiler diagnostics remain outside the public artifact. Retain
    # only a bounded path-free Rust diagnostic code/message if present.
    if stage.startswith("rust-") and stage.endswith("-build"):
        for line in result.stderr.splitlines():
            try:item=json.loads(line)
            except (ValueError,UnicodeDecodeError):continue
            if item.get("level")!="error":continue
            message=item.get("message","");code=(item.get("code") or {}).get("code")
            if isinstance(message,str) and 0<len(message)<=180 and re.fullmatch(r"[A-Za-z0-9 _.,:;\-()\[\]'\"\x60!?=+<>*]+",message):
                report["rust_diagnostic"]={"message":message,"code":code if isinstance(code,str) and re.fullmatch(r"E[0-9]{4}",code) else None}
            break
    raise ProbeError("actual bounded process failed")

def compare_rows(actual,expected,stage,report):
    report["process_stage"]=stage
    if actual==expected:return
    a=actual.splitlines();b=expected.splitlines()
    at=next((j for j,(x,y) in enumerate(zip(a,b)) if x!=y),min(len(a),len(b)))
    report["observation_mismatch"]={"first_row":at,"observed_rows":len(a),"expected_rows":len(b)}
    # Synthetic numeric rows only; reject arbitrary diagnostic text.
    pattern=rb"(16|32|64)\|[a-z0-9-]{1,32}\|(true|false)\|[0-9a-f]{16}\|(true|false)\|[0-9]+\|[0-9]+\|(true|false)"
    for name,group in (("actual",a),("expected",b)):
        if at<len(group) and re.fullmatch(pattern,group[at]):report["observation_mismatch"][name]=group[at].decode("ascii")
    raise ProbeError("different actual synthetic BE observations")

def native_once(source,receipt,selection,private,go,env,matrix,expected,report):
    full_custody(source,receipt)
    extra={NATIVE_OBSERVER_PATH:NATIVE_OBSERVER.encode(),NATIVE_COMMAND_PATH:NATIVE_COMMAND.encode()}
    created=[];command_dir=(source/NATIVE_COMMAND_PATH).parent
    need(not command_dir.exists() and not command_dir.is_symlink(),"different fresh native command path")
    command_dir.mkdir(mode=0o700)
    try:
        for path,data in extra.items():
            created.append(exclusive(source/path,data))
        native_source_custody(source,receipt,selection,extra)
        binary=private/"native-be"
        report["process_stage"]="native-build"
        built=call([go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"./cmd/rg-original-be-native-witness"],source,env,900)
        safe_process_failure(built,"native-build",report)
        bp=sha(physical(binary).read_bytes());native_source_custody(source,receipt,selection,extra)
        mp=sha(physical(matrix).read_bytes())
        report["native_original_attempted"]=True
        run=call([binary,matrix],source,env,120)
        safe_process_failure(run,"native-run",report)
        report["native_original_executed"]=True
        need(not run.stderr and sha(physical(binary).read_bytes())==bp and sha(physical(matrix).read_bytes())==mp,"different native process/source/matrix custody")
        compare_rows(run.stdout,expected,"native-observation",report)
        native_source_custody(source,receipt,selection,extra)
        report["native_matches_oracle"]=True
        report["native_observation_rows"]=len(run.stdout.splitlines())
    finally:
        # Remove only exact additive observer/command files authored by
        # this qualification, leaving original tracked source unchanged.
        for path in reversed(created):
            expected_bytes=extra[path.relative_to(source).as_posix()]
            need(physical(path).read_bytes()==expected_bytes,"changed additive native observer before cleanup")
            path.unlink()
        command_dir.rmdir()
        full_custody(source,receipt)

def rust_modes(private,rustc,assets,symbols,matrix,expected,report):
    src=private/"rust-src";src.mkdir(mode=0o700);build=private/"rust-build";build.mkdir(mode=0o700)
    driver=RUST_DRIVER
    for bits,symbol in symbols.items():
        key=f"@BE{bits}@";need(driver.count(key)==1,"different exact generated BE caller roster");driver=driver.replace(key,symbol)
    need("@" not in driver,"unresolved generated BE caller")
    exact={**assets,"main.rs":driver.encode()}
    need(set(exact)=={"be16.rs","be32.rs","be64.rs","go_memory.rs","main.rs"},"different exact Go-free linked BE source roster")
    for name,data in exact.items():exclusive(src/name,data)
    paths={src/name for name in exact}
    def same_src():
        need(set(src.iterdir())==paths and all(physical(src/name).read_bytes()==data for name,data in exact.items()),"changed exact Rust BE source assets")
    home=private/"rust-home";home.mkdir(mode=0o700);tmp=private/"rust-tmp";tmp.mkdir(mode=0o700);tools=private/"rust-tools";tools.mkdir(mode=0o700)
    for name in ("rustc","cc","gcc","ar","as","ld","ranlib","strip","sh","uname"):
        chosen=str(rustc) if name=="rustc" else shutil.which(name)
        need(chosen is not None,"different selected Rust linker tool")
        target=Path(chosen).resolve(strict=True);need(target.is_file() and os.access(target,os.X_OK),"different selected executable Rust tool")
        (tools/name).symlink_to(target)
    need(shutil.which("go",path=str(tools)) is None and shutil.which("cc",path=str(tools))==str(tools/"cc"),"different Go-free Rust tool path")
    rust_raw=physical(rustc).read_bytes()
    need(len(rust_raw)==656984 and sha(rust_raw)=="bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d","different pinned Rust compiler")
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    version=call([rustc,"--version","--verbose"],src,env,120)
    need(version.returncode==0 and b"release: 1.93.1" in version.stdout and b"host: x86_64-unknown-linux-gnu" in version.stdout,"different exact Rust toolchain")
    mp=sha(physical(matrix).read_bytes())
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        same_src();crate="original_node_be_"+mode;binary=build/crate;dep=build/(crate+".d")
        report["process_stage"]="rust-"+mode+"-build"
        result=call([rustc,"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker="+str(tools/"cc"),"--out-dir",build,"--emit=link,dep-info","--error-format=json","main.rs"],src,env,240)
        safe_process_failure(result,"rust-"+mode+"-build",report)
        bp=sha(physical(binary).read_bytes());dr=physical(dep).read_bytes();rules={}
        for line in dr.decode().splitlines():
            lhs,sep,rhs=line.partition(": ")
            if sep and lhs in (str(binary),str(dep)):
                need(lhs not in rules,"duplicate actual Rust dep output rule");rules[lhs]=rhs.split(" ")
        need(set(rules)=={str(binary),str(dep)} and rules[str(binary)]==rules[str(dep)],"different exact actual Rust dependency rules")
        linked=[]
        for item in rules[str(binary)]:
            path=Path(item);path=Path(os.path.abspath(path if path.is_absolute() else src/path))
            need(path.resolve(strict=True)==path and path.is_file(),"different actual linked BE source")
            linked.append(path)
        need(len(linked)==len(set(linked))==5 and set(linked)==paths,"different exact actual five BE linked sources")
        same_src()
        report["rust_modes_attempted"].append(mode)
        run=call([binary,matrix],src,env,120);safe_process_failure(run,"rust-"+mode+"-run",report)
        report["rust_modes_process_completed"].append(mode)
        need(not run.stderr and sha(physical(binary).read_bytes())==bp and sha(physical(matrix).read_bytes())==mp,"different Rust process/matrix custody")
        compare_rows(run.stdout,expected,"rust-"+mode+"-observation",report);same_src()
        report["rust_modes_executed"].append(mode);report["rust_linked_sources_per_mode"][mode]=len(linked)


def main():
    os.umask(0o077)
    parser=argparse.ArgumentParser()
    for name in ("source","compiler","compiler-source","go","rustc","out"):parser.add_argument("--"+name,required=True)
    args=parser.parse_args()
    source=physical(Path(args.source),directory=True);compiler=physical(Path(args.compiler));compiler_source=physical(Path(args.compiler_source),directory=True);go=physical(Path(args.go));rustc=physical(Path(args.rustc))
    public=Path(args.out)
    need(public.is_absolute() and public.parent.resolve(strict=True)==public.parent and not public.exists() and not public.is_relative_to(source) and not public.is_relative_to(compiler_source),"different fresh public proof path")
    public.mkdir(mode=0o700);out=public/"private";out.mkdir(mode=0o700)
    report={"schema":"rg-original-node-be-primitive-batch/v1","outcome":"incomplete","previous_selected_block_head":PREVIOUS_BLOCK_HEAD,"previous_selected_block_job":PREVIOUS_BLOCK_JOB,"original_commit":ORIGINAL_COMMIT,"compiler_commit":COMPILER_COMMIT,"compiler_tree":COMPILER_TREE,"native_original_attempted":False,"native_original_executed":False,"native_matches_oracle":False,"rust_modes_attempted":[],"rust_modes_process_completed":[],"rust_modes_executed":[],"rust_linked_sources_per_mode":{},"roots":{},"synthetic_only":True,"database_opened":False,"historical_workload_replayed":False,"private_raw_exported":False,"panic_identity_authority":False,"private_work_removed":False,"process_stage":"setup"}
    setup_report={};created=[];created_dir=False;receipt=None;assets={};symbols={};success=False;env=None
    try:
        compiler_hash=sha(compiler.read_bytes())
        def compiler_custody():
            need(git(compiler_source,"rev-parse","HEAD").strip().decode()==COMPILER_COMMIT and git(compiler_source,"rev-parse","HEAD^{tree}").strip().decode()==COMPILER_TREE and git(compiler_source,"status","--porcelain=v1","--untracked-files=all")==b"" and sha(compiler.read_bytes())==compiler_hash,"different exact qualified compiler source/binary custody")
            raw=physical(compiler_source/MEMORY_PATH).read_bytes()
            need(len(raw)==29410 and sha(raw)==MEMORY_SHA and common.git_blob(raw)==MEMORY_BLOB,"different exact ordinary memory runtime")
            return raw
        assets["go_memory.rs"]=compiler_custody();report["compiler_sha256"]=compiler_hash
        receipt = original_receipt(source)
        need(git(source, "status", "--porcelain=v1", "--untracked-files=all") == b"", "original not initially clean")
        setup_report["original"] = receipt
        setup_report["reachability_additions"] = {path:sha(raw) for path,raw in ADDITIONS.items()}
        need(not (source / COMMAND).exists() and
             not (source / COMMAND).parent.exists(), "reachability paths not fresh")
        (source / COMMAND).parent.mkdir(mode=0o700)
        created_dir=True
        for path,data in ADDITIONS.items():
            with (source / path).open("xb") as handle:
                handle.write(data)
            created.append(path)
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
        setup_report["profile_command"] = save(version, out, "profile")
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
        setup_report["profile_observed"] = observed
        setup_report["profile_expected"] = expected_profile
        setup_report["profile_unexpected_key_count"] = len(set(profile) - set(expected_profile))
        need(profile == expected_profile, "different actual ordinary cache-only profile: " +
             json.dumps({"expected": expected_profile, "observed": observed,
                         "unexpected_key_count": setup_report["profile_unexpected_key_count"]}, sort_keys=True))
        setup_report["profile"] = profile
        # The compiler always keeps its cache-only policy. Only this
        # separately authorized setup obtains pinned module source from
        # the ordinary public Go proxy/checksum service, no direct VCS.
        setup = dict(env, GOPROXY="https://proxy.golang.org", GOSUMDB="sum.golang.org")
        downloaded = call([go, "mod", "download", "-json"], source, setup, 900)
        setup_report["cache_setup"] = save(downloaded, out, "cache")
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
            setup_report["cache_setup_failure_detail"] = reason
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
        setup_report["cache_modules"] = cache_rows
        listed = call([go, "list", "-deps", "-json", "-mod=readonly", "./cmd/rg-iterator-next-source-probe"],
                      source, env, 900)
        setup_report["go_list"] = save(listed, out, "go-list")
        full_custody(source, receipt)
        if listed.returncode != 0:
            setup_report["outcome"] = "go_list_blocked"
            setup_report["first_reason"] = listed.stderr.decode(errors="replace")
            raise ProbeError("actual selected Go source roster unavailable")
        setup_report["selection"] = selected_package(stream_json(listed.stdout), source)
        setup_report["selected_local_tree"] = verify_selected_local_tree(source, setup_report["selection"]["local_source_pins"])

        selection=setup_report["selection"];local_tree=setup_report["selected_local_tree"]
        raw=physical(source/ORIGINAL).read_bytes()
        for bits in (16,32,64):
            report["process_stage"]="source-"+str(bits);root_report={};report["roots"][str(bits)]=root_report
            plan=parse_source(raw,bits,selection)
            root_report["source"]={k:plan["pin"][k] for k in ("id","start","end","digest","body_digest","sig")}
            unit=out/("source-"+str(bits));unit.mkdir(mode=0o700);project=unit/"generated";diagnostics=unit/"diagnostics.json"
            translated=call([compiler,"translate","--source",source,"--package","./cmd/rg-iterator-next-source-probe","--backend","typed-ir","--tests","omit","--postprocess","none","--out",project,"--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only","--archive-admission-focus",plan["pin"]["id"],"--archive-admission-local-body","--archive-admission-local-fragment","--rust-source-map"],source,env,1200)
            root_report["compiler_process_status"]=translated.returncode
            full_custody(source,receipt);compiler_custody()
            need(verify_selected_local_tree(source,selection["local_source_pins"])==local_tree,"changed actual selected source during BE observation")
            reject=first_reject(translated)
            need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),"different expected source-only private-root stop")
            source_asset,symbol=observe_be(diagnostics,reject,selection,receipt,root_report,source,plan,bits)
            assets["be"+str(bits)+".rs"]=source_asset;symbols[bits]=symbol
        need(set(symbols)=={16,32,64},"different complete generated BE asset roster")
        report["process_stage"]="synthetic-matrix";matrix_raw,expected,matrix_report=matrix_bytes();report["synthetic_matrix"]=matrix_report
        matrix=exclusive(out/"matrix.tsv",matrix_raw)
        report["process_stage"]="native";native_once(source,receipt,selection,out,go,env,matrix,expected,report)
        report["process_stage"]="rust";rust_modes(out,rustc,assets,symbols,matrix,expected,report)
        need(report["native_matches_oracle"] and report["rust_modes_executed"]==["debug","release"],"incomplete original BE parity")
        full_custody(source,receipt);compiler_custody();need(verify_selected_local_tree(source,selection["local_source_pins"])==local_tree,"changed selected original source after executable observations")
        report["public_sources"]={name:{"bytes":len(raw),"sha256":sha(raw)} for name,raw in sorted(assets.items())}
        report["outcome"]="original_node_be16_32_64_generated_native_debug_release_parity";report["process_stage"]="complete";success=True
    except (ProbeError,OSError,ValueError,KeyError,TypeError,AssertionError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as error:
        report["outcome"]="qualification_failure";report["failure_type"]=type(error).__name__;report["failure_reason"]=safe_reason(str(error));success=False
    finally:
        try:
            for name in reversed(created):
                path=source/name;need(physical(path).read_bytes()==ADDITIONS[name],"changed authored reachability file before cleanup");path.unlink()
            if created_dir:(source/COMMAND).parent.rmdir()
            if receipt is not None:need(original_receipt(source)==receipt and git(source,"status","--porcelain=v1","--untracked-files=all")==b"","different clean original source after cleanup")
            cache=out/"gomodcache"
            if cache.exists() and env is not None:
                # Go may extract read-only module trees. Use its supported
                # cleanup of this exact owner-only per-run cache, never a
                # user/shared cache or arbitrary recursive chmod.
                need(physical(out,directory=True)==out and out.stat().st_uid==os.getuid() and out.stat().st_mode & 0o777==0o700 and
                     not cache.is_symlink() and physical(cache,directory=True)==cache and cache.stat().st_uid==os.getuid() and
                     env["GOMODCACHE"]==str(cache) and cache.parent==out,"different owned private module cache cleanup target")
                cleaned=call([go,"clean","-modcache"],source,env,240)
                report["private_go_modcache_cleanup_status"]=cleaned.returncode
                need(cleaned.returncode==0 and not cache.exists() and not cache.is_symlink(),"private Go module cache cleanup failed")
            shutil.rmtree(out);report["private_work_removed"]=not out.exists()
            need(report["private_work_removed"],"private work cleanup failed")
            if success:
                for name,raw in assets.items():exclusive(public/name,raw)
        except (ProbeError,OSError,ValueError,RuntimeError) as error:
            report["outcome"]="cleanup_or_retention_failure";report["failure_type"]=type(error).__name__;report["failure_reason"]=safe_reason(str(error));success=False
        result=json.dumps(report,sort_keys=True,indent=2).encode()+b"\n"
        exclusive(public/"PUBLIC_RESULT.json",result)
        print(json.dumps({"outcome":report["outcome"],"process_stage":report["process_stage"],"root_statuses":{k:v.get("status") for k,v in report["roots"].items()},"native_original_executed":report["native_original_executed"],"native_matches_oracle":report["native_matches_oracle"],"rust_modes_executed":report["rust_modes_executed"],"synthetic_matrix":report.get("synthetic_matrix"),"private_work_removed":report["private_work_removed"],"result_sha256":sha(result)},sort_keys=True))
    return int(not success)

if __name__=="__main__":sys.exit(main())
