#!/usr/bin/env python3
"""Actual unchanged original compose plus three new BE length/capacity controls. No database, prior workload or old BE source/rows replay."""
import argparse
from collections import Counter
import hashlib
import io
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import types
import zipfile

# Exact previously qualified driver snapshot, not a module loader re-read.
# Its only transitive repository helper is itself pinned and authenticated.
prior_path=Path(__file__).resolve(strict=True).parent/"qualify-original-node-be-primitive-batch.py"
if prior_path.is_symlink() or prior_path.resolve(strict=True)!=prior_path:raise ValueError("different physical retained BE verifier path")
prior_bytes=prior_path.read_bytes()
if hashlib.sha1(b"blob "+str(len(prior_bytes)).encode()+b"\x00"+prior_bytes).hexdigest()!="6add379c5fdcb74f9b930ff3048c7b061bf854ef":raise ValueError("different retained exact BE verifier definitions")
BE=types.ModuleType("retained_exact_be_witness")
BE.__file__=str(prior_path)
exec(compile(prior_bytes,str(prior_path),"exec"),vars(BE))
need,physical,sha,git,call,save,original_receipt,full_custody,stream_json,selected_package,verify_selected_local_tree,first_reject,bounded_json,verify_external_pins,verify_admission_package_files,verify_compact_checked_census,verified_refusal_census,exclusive,safe_reason,norm_type=(
    getattr(BE,name) for name in ("need","physical","sha","git","call","save","original_receipt","full_custody","stream_json","selected_package","verify_selected_local_tree","first_reject","bounded_json","verify_external_pins","verify_admission_package_files","verify_compact_checked_census","verified_refusal_census","exclusive","safe_reason","norm_type"))
common=BE.common;ProbeError=BE.ProbeError;COMMAND,ADDITIONS=BE.COMMAND,BE.ADDITIONS
COMPILER_COMMIT="2265468a19857da8d3d7af60a6e24d5607c85a43"
COMPILER_TREE="8a3f4014e1179c9a92f3319440da1938e81f31e2"
ORIGINAL_COMMIT=BE.ORIGINAL_COMMIT


# Independent actual compose source/IR witness helpers, held. No tool side effects.
COMPOSE_ID="go.func/v1:treedb.dev/internal/node#composePrefixVirtualKeyU64At"
COMPOSE_FILE="internal/node/leaf.go"
COMPOSE_FILE_BLOB="913593ff4c8dfe486f62f51879f3d9b9e090bce6"
COMPOSE_FILE_SHA="a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0"
COMPOSE_START=4647
COMPOSE_END=5543
COMPOSE_SHA="cd5db9c01bdbc9f9e2c755df896750bc87c9ed54f34ea0b3985f9606f0975bfe"
COMPOSE_BODY_SHA="340cff31e3d68323bd7510fc4ce4c94ea42877771b827b593f0c2a58a6584ad5"
COMPOSE_SIGNATURE="func(prev uint64, data []byte, off int, suffixLen int) uint64"
BE_NAMES={16:"getUint16BEAt",32:"getUint32BEAt",64:"getUint64BEAt"}
BE_ASSET_PINS={"be16.rs":(1715,"7f50485d208cb8203e4d6868f95ddd89206394f35f84ba189669f01b7be2752f"),
 "be32.rs":(3017,"36e151a5e7f52a05afccdc455dba27a9d49485588e86a48a55eaabad569d4adb"),
 "be64.rs":(5621,"c8612c049db62fb912dcdf3d731406c489cdd797de21ad4455e72b7d0cfc52af"),
 "go_memory.rs":(29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523")}
BE_SYMBOLS={w:"s_1_g_"+n for w,n in BE_NAMES.items()}
def span(a,b):return {"known":True,"go_start":a,"go_end":b}
def parse_compose_source(raw):
    need(len(raw)==82913 and sha(raw)==COMPOSE_FILE_SHA and common.git_blob(raw)==COMPOSE_FILE_BLOB,"different exact original compose file")
    raw_root=raw[COMPOSE_START:COMPOSE_END]
    need(sha(raw_root)==COMPOSE_SHA and sha(raw_root[raw_root.index(b"{"):])==COMPOSE_BODY_SHA,"different exact original compose body")
    text=raw_root.decode("ascii")
    head="func composePrefixVirtualKeyU64At(prev uint64, data []byte, off int, suffixLen int) uint64 {\n\tswitch suffixLen {\n"
    need(text.startswith(head) and text.endswith("\t}\n}"),"different exact original compose source switch")
    tag_at=COMPOSE_START+text.index("switch suffixLen")+len("switch ")
    switch_at=COMPOSE_START+text.index("switch suffixLen")
    switch_end=COMPOSE_END-2
    cases=[];source_calls={}
    def expression(raw_expr,base):
        tokens=[]
        for m in re.finditer(r"[A-Za-z_][A-Za-z_0-9]*|0[xX][0-9A-Fa-f]+|[0-9]+|<<|[&|+()\[\],]|\s+",raw_expr):
            if m.group().isspace():continue
            tokens.append((m.group(),base+m.start(),base+m.end()))
        need("".join(x[0] for x in tokens)==re.sub(r"\s+","",raw_expr),"different complete compose lexical expression")
        i=0
        def peek():return tokens[i][0] if i<len(tokens) else None
        def pop(want=None):
            nonlocal i
            need(i<len(tokens) and (want is None or tokens[i][0]==want),"different original compose expression token")
            result=tokens[i];i+=1;return result
        def item():
            tok,a,b=pop()
            if tok=="(":
                node=parse(0);_,_,end=pop(")")
                return {**node,"outer":(a,end)}
            if re.fullmatch(r"(?:0[xX][0-9A-Fa-f]+|[0-9]+)",tok):
                return {"kind":"const","value":int(tok,0),"span":(a,b),"outer":(a,b)}
            need(re.fullmatch(r"[A-Za-z_][A-Za-z_0-9]*",tok) is not None,"different actual source term")
            if peek()=="(":
                pop("(");args=[parse(0)]
                while peek()==",":pop(",");args.append(parse(0))
                _,_,end=pop(")")
                node={"kind":"convert" if tok=="uint64" else "call","name":tok,"arguments":args,"span":(a,end),"outer":(a,end)}
                need(tok=="uint64" and len(args)==1 or tok in BE_NAMES.values() and len(args)==2,"different exact original compose callable")
                need(node["span"] not in source_calls,"duplicate original compose call extent");source_calls[node["span"]]=node
                return node
            leaf={"kind":"ident","name":tok,"span":(a,b),"outer":(a,b)}
            if peek()=="[":
                pop("[");idx=parse(0);_,_,end=pop("]")
                need(tok=="data","different original direct indexed formal")
                return {"kind":"index","base":leaf,"index":idx,"span":(a,end),"outer":(a,end)}
            need(tok in ("prev","data","off","suffixLen"),"different checked original compose formal")
            return leaf
        prec={"&":2,"<<":2,"+":1,"|":1}
        def parse(minimum):
            left=item()
            while peek() in prec and prec[peek()]>=minimum:
                op,_,_=pop();right=parse(prec[op]+1);a=left["outer"][0];b=right["outer"][1]
                left={"kind":"binary","token":op,"left":left,"right":right,"span":(a,b),"outer":(a,b)}
            return left
        node=parse(0);need(i==len(tokens),"unconsumed original compose term");return node
    pattern=r"\t(?:(?:case ([0-7]):)|(?:default:))\n\t\treturn ([^\n]+)\n"
    cursor=len(head)
    for m in re.finditer(pattern,text):
        need(m.start()==cursor,"different exact original compose case roster/order")
        cursor=m.end();case=int(m.group(1)) if m.group(1) is not None else None
        a=COMPOSE_START+m.start(2);b=COMPOSE_START+m.end(2)
        cases.append({"case":case,"case_span":(COMPOSE_START+m.start(1),COMPOSE_START+m.end(1)) if case is not None else None,
                      "return_span":(a-len("return "),b),"expression":expression(m.group(2),a)})
    need(cursor==len(text)-len("\t}\n}") and [c["case"] for c in cases]==[*range(8),None],"different complete original switch clauses")
    need(sum(x["kind"]=="convert" for x in source_calls.values())==12 and sum(x["kind"]=="call" for x in source_calls.values())==9,"different original compose conversion/cut roster")
    return {"cases":cases,"calls":source_calls,"tag_span":(tag_at,tag_at+len("suffixLen")),"switch_span":(switch_at,switch_end),
            "root_span":(COMPOSE_START,COMPOSE_END)}


def verify_compose_ir(ir,plan,source_sites,decls):
    need(ir["schema"]=="go2rust-archive-diagnostic-root-observation/v1" and ir["root"]==COMPOSE_ID and ir["declaration"]==decls[COMPOSE_ID] and
        ir["status"]=="local_ir_observed" and ir["entry"]==1 and ir["mutable_formal"]==0 and ir["source_globals"]==[] and
        not any(ir[k] for k in ("startup_expanded","emission_authority","provider_authority","cut_implementation_authority","execution_authority")) and
        all(not ir.get(k) for k in ("read_only_tuple","read_only_scalar","read_only_lexical","root_callback","root_callback_broad")),"different actual verified compose structural authority")
    proof=ir["read_only_scalar_switch"]
    values={r["id"]:r for r in ir["value_rows"]};places={r["id"]:r for r in ir["place_rows"]}
    rows=ir["instruction_rows"];terms={r["block"]:r for r in ir["terminators"]};points={v:r for r in rows for v in r["results"]}
    blocks={n:[] for n in terms}
    for r in rows:blocks[r["block"]].append(r)
    need(len(values)==len(ir["value_rows"])==ir["values"]==len(points)==len(rows)==ir["instructions"] and
        len(places)==len(ir["place_rows"])==ir["places"] and len(terms)==len(ir["terminators"])==ir["blocks"]==19 and
        set(terms)==set(range(1,20)) and all(len(r["results"])==1 for r in rows) and
        all([r["index"] for r in group]==list(range(len(group))) for group in blocks.values()) and Counter(r["op"] for r in rows)==ir["operations"],"different complete actual compose physical census")
    formals=ir["formal_rows"];formal={r["name"]:r for r in formals}
    need(len(formals)==len(formal)==4 and [(r["name"],norm_type(r["type"])) for r in formals]==[("prev","uint64"),("data","[]uint8"),("off","int"),("suffixLen","int")] and
        len({r["symbol"] for r in formals})==4,"different exact compose formal ABI")
    calls={(r["block"],r["instruction"]):r for r in ir["calls"]}
    need(len(calls)==len(ir["calls"])==9 and all(not any(r.get(k) for k in ("method_value","receiver_value","discarded_results","cross_block_method")) for r in calls.values()),"different exact original direct cut roster")
    used=set();used_places=set();used_blocks=set();cut_rows=[];read_rows=[];seen_cut_sites=set();cut_identity={}
    def producer(id,n,block,after,before):
        op=points[id];v=values[id]
        need(id not in used and op["results"]==[id] and op["block"]==block and after<op["index"]<before and op["span"]==span(*n["span"])==v["span"] and
            not op.get("callee") and not op.get("receiver") and not op.get("declaring_receiver") and not op.get("spread") and not op.get("ellipsis") and
            not op.get("field_path") and not op.get("composite_keys") and op["bound_mask"]==0 and op["index_operand"]==0,"different exact actual compose sampled producer")
        return op,v
    def walk(n,id,block,after,before):
        op,v=producer(id,n,block,after,before);kind=n["kind"];typ=norm_type(v["type"])
        if kind!="call":need(norm_type(op["type"])==typ and not op.get("symbol") and not op.get("instance"),"different physical compose sampled op type")
        if kind!="const":need(not op.get("scalar_constant"),"different nonconstant compose op")
        if kind!="binary":need(not op.get("token"),"different nonbinary compose token")
        if kind=="ident":
            f=formal[n["name"]]
            need(op["op"]=="load" and not op["inputs"] and len(op["places"])==1 and norm_type(f["type"])==typ,"different actual compose formal sample")
            pl=places[op["places"][0]]
            need(pl["id"] not in used_places and pl["kind"]=="symbol" and pl["symbol"]==f["symbol"] and norm_type(pl["type"])==typ and
                pl["span"]==op["span"] and not any(pl.get(k) for k in ("parent","base","index","field_path")),"different exact compose canonical formal storage")
            used_places.add(pl["id"])
        elif kind=="const":
            if op["op"]=="convert":
                need(len(op["inputs"])==1 and not op["places"],"different contextual compose constant conversion")
                walk(n,op["inputs"][0],block,after,op["index"])
            else:need(op["op"]=="const" and op.get("scalar_constant")==str(n["value"]) and not op["inputs"] and not op["places"],"different exact checked integer literal")
        elif kind=="index":
            need(op["op"]=="load" and not op["inputs"] and len(op["places"])==1 and typ=="uint8","different actual original direct index")
            pl=places[op["places"][0]]
            need(pl["id"] not in used_places and pl["kind"]=="index" and norm_type(pl["type"])==typ and pl["span"]==op["span"] and
                not any(pl.get(k) for k in ("symbol","parent","field_path")),"different exact compose direct indexed place")
            used_places.add(pl["id"]);a=walk(n["base"],pl["base"],block,after,op["index"]);walk(n["index"],pl["index"],block,a,op["index"])
            read_rows.append({"span":op["span"],"place":pl["id"],"base":pl["base"],"index":pl["index"],"value":id,"block":block,"instruction":op["index"]})
        elif kind=="convert":
            need(op["op"]=="convert" and len(op["inputs"])==1 and not op["places"] and typ=="uint64","different actual uint64 conversion")
            walk(n["arguments"][0],op["inputs"][0],block,after,op["index"])
        elif kind=="binary":
            need(op["op"]=="binary" and op.get("token")==n["token"] and len(op["inputs"])==2 and not op["places"] and typ in ("int","uint64"),"different exact actual compose typed binary")
            a=walk(n["left"],op["inputs"][0],block,after,op["index"]);walk(n["right"],op["inputs"][1],block,a,op["index"])
        elif kind=="call":
            cut_id="go.func/v1:treedb.dev/internal/node#"+n["name"];decl=decls[cut_id];r=calls[(block,op["index"])]
            expected_site=source_sites[n["span"]]
            width=next(w for w,name in BE_NAMES.items() if name==n["name"])
            need(op["op"]=="call" and op["type"]==decl["go_signature"] and typ==f"uint{width}" and len(op["inputs"])==2 and not op["places"] and
                op["symbol"]==r["symbol"]>0 and op["instance"]==r["instance"]>0 and op["inputs"]==r["inputs"] and r["results"]==[id] and
                r["source"]==expected_site and r["cut"]==decl and n["span"] not in seen_cut_sites,"different complete actual direct compose cut")
            seen_cut_sites.add(n["span"])
            pair=(r["symbol"],r["instance"]);need(cut_identity.setdefault(cut_id,pair)==pair,"different repeated checked cut identity")
            a=after
            for j,arg in enumerate(n["arguments"]):a=walk(arg,op["inputs"][j],block,a,op["index"])
            cut_rows.append({"block":block,"instruction":op["index"],"span":op["span"],"symbol":op["symbol"],"instance":op["instance"],"inputs":op["inputs"],"result":id})
        else:raise ProbeError("different actual compose expression")
        used.add(id);return op["index"]
    def mark(block):
        need(block in blocks and block not in used_blocks,"different unique actual switch CFG role")
        used_blocks.add(block);return terms[block],blocks[block]
    probe=ir["entry"];term,ops=mark(probe)
    tag=proof["tag"];need(points[tag]["index"]==0 and walk({"kind":"ident","name":"suffixLen","span":plan["tag_span"]},tag,probe,-1,len(ops))==0,"different sole saved original switch tag")
    after=0;case_rows=[]
    for clause in plan["cases"]:
        if clause["case"] is not None:
            need(term["kind"]==2 and not term["use_result_slots"] and len(term["inputs"])==1 and len(term["targets"])==2 and term["span"]==span(*clause["case_span"]),"different ordered actual case branch")
            eq=term["inputs"][0];op,v=producer(eq,{"span":clause["case_span"]},probe,after,len(ops))
            need(op["op"]=="binary" and op.get("token")=="==" and op["type"]==v["type"]=="bool" and op["inputs"][0]==tag and len(op["inputs"])==2 and
                not op["places"] and not op.get("symbol") and not op.get("instance"),"different exact sampled tag equality")
            walk({"kind":"const","value":clause["case"],"span":clause["case_span"]},op["inputs"][1],probe,after,op["index"]);used.add(eq)
            body,next_probe=term["targets"]
            row={"constant":str(clause["case"]),"probe":probe,"equal":eq,"body":body}
            probe=next_probe;term,ops=mark(probe);after=-1
        else:
            need(probe==proof["default_probe"] and not ops and term["kind"]==1 and not term["inputs"] and not term["use_result_slots"] and
                len(term["targets"])==1 and term["span"]==span(*plan["switch_span"]),"different actual exhausted switch default")
            body=term["targets"][0];row={"body":body}
        ret,body_ops=mark(body)
        need(ret["kind"]==3 and not ret["use_result_slots"] and len(ret["inputs"])==1 and not ret["targets"] and ret["span"]==span(*clause["return_span"]),"different exact original clause return")
        value=ret["inputs"][0];walk(clause["expression"],value,body,-1,len(body_ops));need(values[value]["type"]=="uint64","different exact compose return type")
        row["return_value"]=value;case_rows.append(row)
    dead=proof["unreachable_join"];ret,ops=mark(dead)
    need(not ops and ret["kind"]==4 and not ret["inputs"] and not ret["targets"] and not ret["use_result_slots"] and ret["span"]==span(*plan["root_span"]),
        "different sole unreachable ordinary switch join")
    need(used==set(values) and used_places==set(places) and used_blocks==set(terms) and case_rows==proof["cases"] and cut_rows==proof["cuts"] and
        read_rows==proof["reads"] and seen_cut_sites=={k for k,v in plan["calls"].items() if v["kind"]=="call"} and len(read_rows)==4 and len(cut_identity)==3,
        "different complete independently rejoined switch CFG/source/physical census")
    return {"cases":len(case_rows),"cuts":len(cut_rows),"reads":len(read_rows),"operations":len(rows),"blocks":len(terms),"cut_identity":cut_identity}


def verify_compose_fragment(ir,physical,decls,report):
    outer=ir["fragment"]
    need(outer["status"]=="fragment_rendered" and not outer.get("failure"),"different actual emitted compose fragment outcome")
    frag=outer["receipt"];switch=ir["read_only_scalar_switch"]
    need(frag["schema"]=="go2rust-focused-root-observation-fragment/v1" and frag["declaration"]==decls[COMPOSE_ID] and
        frag["read_only_scalar_switch"]==switch and frag["mutable_formal_index"]==-1 and not frag.get("caller_error_parameter") and not frag.get("caller_error_loads") and
        not any(frag[k] for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")) and
        not frag.get("records") and frag["rust_types"]=="" and frag["rust_types_sha256"]==sha(b"") and
        len(frag["params"])==4 and [(norm_type(x["go_type"]),x["rust_type"]) for x in frag["params"]]==
            [("uint64","u64"),("[]uint8","crate::go_memory::Slice<u8>"),("int","i64"),("int","i64")] and
        frag["results"]==[{"go_type":"uint64","rust_type":"u64"}],"different exact compose private ABI/authority/structural receipt")
    symbols={};abi={};names={}
    for cut in frag["cuts"]:
        key=cut["stable_cut_key"];decl=decls[key];fn=decl["function"];width=next(w for w,n in BE_NAMES.items() if n==fn)
        expected="cut_g_"+fn+"_"+sha(key.encode())[:16]
        need(key not in abi and cut["declaration"]==decl and cut["rust_name"]==expected and cut["needs_independent_implementation"] is True and
            (cut["symbol"],cut["instance"])==physical["cut_identity"][key] and cut["calls"]==({16:4,32:4,64:1}[width]) and
            len(cut["params"])==2 and [(norm_type(x["go_type"]),x["rust_type"]) for x in cut["params"]]==[("[]uint8","crate::go_memory::Slice<u8>"),("int","i64")] and
            cut["results"]==[{"go_type":f"uint{width}","rust_type":f"u{width}"}] and cut["symbol"] not in symbols,
            "different exact generated original compose cut trait ABI")
        abi[key]=cut;symbols[cut["symbol"]]=cut["rust_name"];names[width]=cut["rust_name"]
    need(len(abi)==3 and set(names)=={16,32,64},"different complete compose cut manifest")
    trait="pub trait RootCuts: 'static {\n"
    for key,cut in sorted(abi.items()):
        trait+="    fn "+cut["rust_name"]+"(arg0: crate::go_memory::Slice<u8>, arg1: i64) -> "+cut["results"][0]["rust_type"]+";\n"
    trait+="}\n"
    need(frag["cut_trait_rust"]==trait and frag["cut_trait_sha256"]==sha(trait.encode()),"different exact generated compose trait text")
    values={r["id"]:r for r in ir["value_rows"]};places={r["id"]:r for r in ir["place_rows"]};formals={r["symbol"]:r for r in ir["formal_rows"]}
    ops={n:[] for n in range(1,ir["blocks"]+1)}
    for op in ir["instruction_rows"]:ops[op["block"]].append(op)
    terms={r["block"]:r for r in ir["terminators"]}
    def rust_type(t):
        return {"uint64":"u64","uint32":"u32","uint16":"u16","uint8":"u8","int":"i64","untyped int":"i64","bool":"bool","untyped bool":"bool","[]uint8":"crate::go_memory::Slice<u8>"}[norm_type(t)]
    def line(op):
        v=op["results"][0];inputs=op["inputs"];typ=rust_type(values[v]["type"]);k=op["op"]
        if k=="load":
            pl=places[op["places"][0]]
            if pl["kind"]=="symbol":
                formal=formals[pl["symbol"]];expr=f"(v_{formal['symbol']}_g_{formal['name']}).load()"
            else:
                need(pl["kind"]=="index","different emitted compose load place")
                expr=f"((t_{pl['base']}).index_place(i64::try_from(t_{pl['index']}.clone()).unwrap_or(-1))).load()"
        elif k=="const":expr=f"({op['scalar_constant']}{typ})"
        elif k=="convert":expr=f"(t_{inputs[0]} as {typ})"
        elif k=="call":expr="Cut::"+symbols[op["symbol"]]+"("+", ".join(f"t_{j}.clone()" for j in inputs)+")"
        elif k=="binary":
            a,b=inputs;token=op["token"]
            if token=="+":expr=f"t_{a}.wrapping_add(t_{b})"
            elif token in ("&","|","=="):expr=f"(t_{a} {token} t_{b})"
            elif token=="<<":expr=f'{{ if t_{b} < 0 {{ panic!("negative Go shift count"); }} if (t_{b} as u128) >= ({typ}::BITS as u128) {{ 0 }} else {{ t_{a} << (t_{b} as u32) }} }}'
            else:raise ProbeError("different exact actual compose emitted binary token")
        else:raise ProbeError("different exact actual compose emitted op")
        return f"t_{v} = {expr};"
    args=[f"mut v_{r['symbol']}_g_{r['name']}: "+rust_type(r["type"]) for r in ir["formal_rows"]]
    symbol=frag["rust_symbol"];need(re.fullmatch(r"s_[0-9]+_g_composePrefixVirtualKeyU64At",symbol),"different actual source symbol")
    signature="pub fn "+symbol+"<Cut: crate::go_root_observation_abi::RootCuts>("+", ".join(args)+") -> u64 {"
    formal_pre=[f"let mut v_{r['symbol']}_g_{r['name']} = crate::go_memory::Place::new(v_{r['symbol']}_g_{r['name']});" for r in ir["formal_rows"]]
    value_pre=[]
    for v,row in sorted(values.items()):
        typ=rust_type(row["type"]);zero="<crate::go_memory::Slice<u8>>::default()" if typ.startswith("crate::go_memory") else "false" if typ=="bool" else "0"
        value_pre.append(f"let mut t_{v}: {typ} = {zero};")
    expected=["let mut pc: u32 = 1;","loop {","match pc {"]
    for block,group in sorted(ops.items()):
        expected.append(f"{block} => {{");expected.extend(line(op) for op in group)
        term=terms[block];kind=term["kind"]
        if kind==1:expected.append(f"pc = {term['targets'][0]};")
        elif kind==2:expected.append(f"pc = if t_{term['inputs'][0]} {{ {term['targets'][0]} }} else {{ {term['targets'][1]} }};")
        elif kind==3:expected.append(f"return t_{term['inputs'][0]}.clone();")
        elif kind==4:expected.append('unreachable!("unreachable Go IR block");')
        else:raise ProbeError("different original compose terminator")
        expected.append("}")
    expected+=['_ => unreachable!("invalid Go IR program counter"),',"}","}","}"]
    def record_mismatch(stage,actual,expected):
        at=next((i for i,(a,b) in enumerate(zip(actual,expected)) if a!=b),min(len(actual),len(expected)))
        def public_row(row):
            # Public emitted Rust only; unexpected paths/control bytes or
            # excessively long lines remain digest-only.
            if len(row)<=256 and re.fullmatch(r"[A-Za-z0-9_ :;<>,.(){}\[\]!?=+*&|%^-]*",row):return row
            return {"omitted":True,"bytes":len(row.encode()),"sha256":sha(row.encode())}
        detail={"substage":stage,"first_row":at,"actual_rows":len(actual),"expected_rows":len(expected)}
        if at<len(actual):detail["actual"]=public_row(actual[at])
        if at<len(expected):detail["expected"]=public_row(expected[at])
        report["public_renderer_mismatch"]=detail
    def verify(raw,digest,diagnose=False):
        need(isinstance(raw,str) and 0<len(raw.encode())<=131072 and sha(raw.encode())==digest and all(c in "\n\t" or 32<=ord(c)<=126 for c in raw),"different exact ASCII/LF generated compose source")
        lines=[row.strip(" \t") for row in raw.split("\n") if row.strip(" \t")]
        if diagnose and (not lines or lines[0]!=signature):record_mismatch("signature",lines[:1],[signature])
        need(lines[0]==signature and lines.count(expected[0])==1,"different exact compose generated signature")
        at=lines.index(expected[0]);pre=lines[1:at]
        if diagnose and pre[:len(formal_pre)]!=formal_pre:record_mismatch("formal_prelude",pre[:len(formal_pre)],formal_pre)
        need(pre[:len(formal_pre)]==formal_pre,"different exact compose generated formal prelude")
        pre=pre[len(formal_pre):]
        slot_pattern=r"let mut v_[1-9][0-9]*_g_: crate::go_memory::Place<u64> = crate::go_memory::Place::new\(0\);"
        if diagnose:
            if len(pre)!=len(value_pre)+1 or not pre or re.fullmatch(slot_pattern,pre[0]) is None:record_mismatch("result_value_prelude",pre,[slot_pattern]+value_pre)
            elif pre[1:]!=value_pre:record_mismatch("value_prelude",pre[1:],value_pre)
            elif lines[at:]!=expected:record_mismatch("dispatcher",lines[at:],expected)
        need(len(pre)==len(value_pre)+1 and re.fullmatch(slot_pattern,pre[0]) is not None and
            pre[1:]==value_pre and lines[at:]==expected,"different complete independently reconstructed ordinary compose dispatcher")
        need(set(re.findall(r"crate::([A-Za-z0-9_]+)::",raw))=={"go_memory","go_root_observation_abi"},"different exact compose renderer runtime modules")
    raw=frag["rust_fragment"];verify(raw,frag["rust_sha256"],diagnose=True)
    first_case=ir["read_only_scalar_switch"]["cases"][0];t=terms[first_case["probe"]]
    before=f"pc = if t_{t['inputs'][0]} {{ {t['targets'][0]} }} else {{ {t['targets'][1]} }};"
    after=f"pc = if t_{t['inputs'][0]} {{ {t['targets'][1]} }} else {{ {t['targets'][0]} }};"
    copied=raw.replace(before,after,1);need(copied!=raw,"missing copied case polarity control")
    for adversarial in (copied,raw.replace("let mut pc:", "\u00a0let mut pc:",1)):
        try:verify(adversarial,sha(adversarial.encode()))
        except ProbeError:pass
        else:raise ProbeError("accepted copied changed compose renderer")
    verify(raw,frag["rust_sha256"])
    runtime={r["path"]:r for r in frag["runtime_sources"]}
    need(set(runtime)=={"go_memory.rs"} and runtime["go_memory.rs"]["sha256"]==BE_ASSET_PINS["go_memory.rs"][1] and
        sha(runtime["go_memory.rs"]["source"].encode())==BE_ASSET_PINS["go_memory.rs"][1],"different actual ordinary compose memory runtime")
    return {"root.rs":raw.encode(),"go_root_observation_abi.rs":trait.encode(),"go_memory.rs":runtime["go_memory.rs"]["source"].encode()},symbol,names


def observe_compose(diagnostics,reject,selection,receipt,report,source):
    typed,digest=bounded_json(diagnostics,extent_report=report)
    report["diagnostics_sha256"]=digest;report["compiler_stage"]=typed.get("stage")
    need(typed["schema"]=="go2rust-typed-ir-diagnostics/v1" and typed["status"]=="failed" and typed["scope"]=="selected" and
        typed["normal_failure"]==reject and typed["stage"]=="source" and reject["code"]=="typed-ir-source" and
        typed.get("archived_source_input") is None and typed["graph_state"]=="not_built" and typed["functions"]==[] and typed["override_candidates"]==[],
        "nonqualifying actual source-only private-root observation")
    admission=typed["archive_source_admission"]
    need(admission["schema"]=="go2rust-archive-source-admission/v1" and admission["source_preflight_complete"] is True and
        admission["normal_failure"]==reject["detail"] and admission["archive_module_limit"]==24 and
        admission["diagnostic_census_only"] is True and admission["diagnostic_focus"]==COMPOSE_ID and
        not admission.get("diagnostic_local_body") and not admission.get("diagnostic_local_fragment") and
        not admission.get("diagnostic_focus_cuts_only") and not admission.get("diagnostic_focus_cut_local_ir") and
        admission["diagnostic_focus_root_observation"] is True and admission["diagnostic_focus_cut_fragment"] is True and admission["typecheck_started"] is False and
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
    report["checked_source"]={"packages":checked.get("typechecked_packages",0),"declarations":checked.get("checked_declarations",0),"complete":checked["diagnostic_roster_complete"]}
    if not checked["diagnostic_roster_complete"]:
        need(not checked.get("focused_source_calls"),"incomplete compose source roster invented focus")
        report["source_status"]="checked_source_refused";report["source_reason"]=safe_reason(checked.get("failure"))
        raise ProbeError("actual original compose source refused")
    decls={}
    for pkg in rows:
        for row in pkg.get("declarations",[]):
            need(row["id"] not in decls,"duplicate checked declaration")
            decls[row["id"]]=row
    raw=physical(source/COMPOSE_FILE).read_bytes();plan=parse_compose_source(raw)
    need(selection["local_source_pins"][COMPOSE_FILE]==COMPOSE_FILE_SHA,"different actual selected compose source")
    focus=checked["focused_source_calls"]
    need(focus["root"]==COMPOSE_ID and focus["root_cuts_only"] is True and focus["root_observation_requested"] is True and
        focus["root_observation_fragment_requested"] is True and not focus.get("root_cut_local_ir_requested") and not focus.get("root_cut_fragment_requested") and
        not focus.get("local_body_requested") and not focus.get("local_body") and focus["complete_direct_static_census"] is False,"different exact receiverless root observation route")
    root=decls.get(COMPOSE_ID)
    eligible=(root is not None and root.get("go_file")==COMPOSE_FILE and root.get("go_sha256")==COMPOSE_FILE_SHA and root.get("go_start")==COMPOSE_START and
        root.get("go_end")==COMPOSE_END and root.get("declaration_sha256")==COMPOSE_SHA and root.get("body_sha256")==COMPOSE_BODY_SHA and
        root.get("go_signature")==COMPOSE_SIGNATURE and root.get("function")=="composePrefixVirtualKeyU64At" and root.get("role")=="function" and
        root.get("status")=="source_checked_unprobed" and not root.get("generic"))
    if not focus.get("complete_root_cut_census"):
        need(focus["status"] in ("incomplete","root_unavailable") and focus["bodies"]==[] and focus["sites"]==[] and not focus.get("root_observation") and
            isinstance(focus.get("failure"),str) and focus["failure"] and (focus["status"]!="root_unavailable" or not eligible),"contradictory graph-free compose source refusal")
        report["source_status"]="root_focus_refused";report["source_reason"]=safe_reason(focus["failure"])
        raise ProbeError("actual original compose focus refused")
    need(eligible and focus["status"]=="complete_root_cut_census" and focus["bodies"]==[root] and len(focus["sites"])==21 and
        0<focus["visited_nodes"]<=4096,"different exact original compose checked source census")
    node=physical(source/"internal/node/node.go").read_bytes()
    expected_cuts={}
    for width in (16,32,64):
        pin=BE.PINS[str(width)]
        checked_cut=BE.checked_root(BE.parse_source(node,width,selection),decls)
        expected_cuts[pin["id"]]=checked_cut
    need(len(focus["cut_declarations"])==3 and {r["id"]:r for r in focus["cut_declarations"]}==expected_cuts,"different complete original compose checked direct cut declarations")
    source_sites={}
    for row in focus["sites"]:
        site=row["site"];key=(site["go_start"],site["go_end"]);a,b=key;n=plan["calls"].get(key)
        need(n is not None and key not in source_sites and site["owner"]==COMPOSE_ID and site["invocation"]=="call" and
            site["go_file"]==COMPOSE_FILE and site["go_sha256"]==COMPOSE_FILE_SHA and site["call_sha256"]==sha(raw[a:b]) and
            not any(site.get(k) for k in ("receiver","selection","selection_indirect","generic","closure_depth")),"different original compose checked source call identity")
        if n["kind"]=="convert":need(site["kind"]=="conversion" and not site.get("target") and not row.get("boundary"),"different actual checked scalar conversion")
        else:need(site["kind"]=="direct_function" and site["target_name"]==n["name"] and site["target_package"]=="treedb.dev/internal/node" and
            site["target"]=="go.func/v1:treedb.dev/internal/node#"+n["name"] and row["boundary"]=="explicit_root_cut","different exact original direct cut source site")
        source_sites[key]=site
    need(set(source_sites)==set(plan["calls"]),"different complete compose checked source site set")
    report["source_status"]="complete";report["source_sites"]={"cases":9,"conversions":12,"direct_cuts":9}
    local=focus["root_observation"]
    if local["status"]=="refused":
        need(local["root"]==COMPOSE_ID and local["declaration"]==root and all(local.get(k,0)==0 for k in ("entry","mutable_formal","type_rows","blocks","instructions","values","places")) and
            all(not local.get(k) for k in ("calls","source_globals","formal_rows","value_rows","place_rows","instruction_rows","terminators","read_only_scalar_switch","fragment")),
            "refused compose local body invented physical evidence")
        report["local_status"]="refused";report["local_reason"]=safe_reason(local.get("failure"))
        raise ProbeError("actual original compose local IR refused")
    data=verify_compose_ir(local,plan,source_sites,decls);report["local_status"]="local_ir_observed"
    report["physical"]={k:v for k,v in data.items() if k!="cut_identity"}
    if local["fragment"]["status"]=="refused":
        need(local["fragment"].get("failure") and not local["fragment"].get("receipt"),"refused compose fragment invented Rust")
        report["fragment_status"]="refused";report["fragment_reason"]=safe_reason(local["fragment"]["failure"])
        raise ProbeError("actual original compose fragment refused")
    assets,symbol,names=verify_compose_fragment(local,data,decls,report)
    need(sha(physical(diagnostics).read_bytes())==digest,"changed exact actual compose private diagnostic before retained source")
    report["fragment_status"]="fragment_rendered";report["public_compose_source"]={name:{"bytes":len(raw),"sha256":sha(raw)} for name,raw in sorted(assets.items())}
    return assets,symbol,names


# Held independent synthetic actual composePrefixVirtualKeyU64At matrix.
# Actual root unchanged original leaf.go 4647:5543; file SHA a44ac8d7febe22c1e43b72370db5089d855f072af3b50477694dff11000859e0
# root SHA cd5db9c01bdbc9f9e2c755df896750bc87c9ed54f34ea0b3985f9606f0975bfe
# body SHA 340cff31e3d68323bd7510fc4ce4c94ea42877771b827b593f0c2a58a6584ad5
def compose_matrix():
    rows=[];oracle=[]
    prev=0x89abcdeffedcba98
    def patterned(n):return bytes((0xE1+37*i)&255 for i in range(n))
    for suffix in (*range(9),-1,9):
        width=0 if suffix==0 else suffix if 1<=suffix<=7 else 8
        cases=[("whole",patterned(width+4),0,width+4,-1,2),
               ("view",patterned(width+7),2,width+4,width+4,1),
               ("short",patterned(max(width-1,0)),0,max(width-1,0),-1,0),
               ("negative",patterned(width+1),0,width+1,-1,-1)]
        for label,backing,low,high,maxcap,off in cases:
            rows.append((suffix,label,prev,backing,low,high,maxcap,off))
    rows.append((0,"nil-inactive",prev,None,0,0,-1,-99))
    rows.append((8,"nil-default",prev,None,0,0,-1,0))
    for suffix,label,prior,backing,lo,hi,mx,off in rows:
        view=b"" if backing is None else backing[lo:hi]
        capacity=(0 if backing is None else len(backing) if mx<0 else mx)-lo
        width=0 if suffix==0 else suffix if 1<=suffix<=7 else 8
        valid=width==0 or off>=0 and off+width<=len(view)
        lowmask=(1<<(8*width))-1
        expected=(prior&~lowmask)|int.from_bytes(view[off:off+width],"big") if valid and width else prior if valid else 0
        # Independent binary partition of width into ascending powers of
        # two: odd leading byte uses direct read; each remaining 2/4/8
        # byte segment enters exactly its corresponding generated BE cut.
        # A trap stops all later segments; entered cut remains counted.
        entered=[];cursor=off
        for segment in (1,2,4,8):
            if not width & segment:continue
            if segment>1:entered.append(segment*8)
            if cursor<0 or cursor+segment>len(view):break
            cursor+=segment
        oracle.append((suffix,label,expected,not valid,tuple(entered),len(view),capacity,backing is None))
    assert len(rows)==46 and len({(r[0],r[1]) for r in rows})==46
    return rows,oracle

def executable_matrix():
    rows,oracle=compose_matrix();data=[];native=[];rust=[]
    for row,want in zip(rows,oracle):
        suffix,label,prev,backing,lo,hi,mx,off=row
        _,_,value,trap,cuts,n,cap,nil=want
        data.append(f"compose|{suffix}|{label}|{prev:016x}|{'nil' if backing is None else backing.hex()}|{lo}|{hi}|{mx}|{off}\n")
        result=f"compose|{suffix}|{label}|{str(trap).lower()}|{value:016x}|true|{n}|{cap}|{str(nil).lower()}"
        native.append(result+"\n");rust.append(result+"|"+",".join(map(str,cuts))+"\n")
    # Separate targeted controls motivated by the prior BE coverage
    # review: avoid replaying any of the previously qualified 42 rows.
    for width in (16,32,64):
        n=width//8;backing=bytes((0x39+23*i)&255 for i in range(n+5))
        data.append(f"be|{width}|spare-cap-short|0000000000000000|{backing.hex()}|2|{2+n}|-1|1\n")
        result=f"be|{width}|spare-cap-short|true|0000000000000000|true|{n}|{n+3}|false"
        native.append(result+"\n");rust.append(result+"|\n")
    need(len(data)==len(native)==len(rust)==49 and len(set(data))==49,"different actual compose plus targeted BE synthetic roster")
    return "".join(data).encode(),"".join(native).encode(),"".join(rust).encode(),{"compose_rows":46,"compose_legal_rows":25,"compose_catch_only_rows":21,"new_be_spare_cap_catch_only_rows":3,"prior_be_rows_replayed":0}

def retained_be_assets(path):
    raw=physical(path).read_bytes()
    need(len(raw)==12504 and sha(raw)=="12f6ba22363914068b23e5fb6e941616e60217f230652eef476dbd4488697fde","different exact previously qualified public BE archive")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        roster=z.infolist()
        need(len(roster)==5 and {r.filename for r in roster}==set(BE_ASSET_PINS)|{"PUBLIC_RESULT.json"} and
            all(not r.is_dir() and not (r.flag_bits&1) and (r.external_attr>>16&0o170000) in (0,0o100000) and 0<r.file_size<=65536 for r in roster) and
            z.testzip() is None,"different exact public BE archive roster")
        files={r.filename:z.read(r) for r in roster}
    result=files.pop("PUBLIC_RESULT.json")
    need(len(result)==5513 and sha(result)=="391fdf6d343074455d300b2369cb017423662f86d8b48555ce4ac816f4ce22f5","different actual previously qualified BE compact receipt")
    receipt=json.loads(result)
    need(receipt["outcome"]=="original_node_be16_32_64_generated_native_debug_release_parity" and receipt["native_matches_oracle"] is True and
        receipt["native_original_executed"] is True and receipt["rust_modes_executed"]==["debug","release"] and receipt["private_work_removed"] is True and
        receipt["synthetic_matrix"]=={"rows":42,"valid_rows":21,"catch_only_rows":21,"widths":[16,32,64]} and not receipt["database_opened"] and not receipt["historical_workload_replayed"] and len(files)==4,
        "different actual previously qualified public BE execution scope")
    for name,data in files.items():
        n,d=BE_ASSET_PINS[name]
        need(len(data)==n and sha(data)==d and receipt["public_sources"][name]=={"bytes":n,"sha256":d},"different retained generated BE public asset")
    for w,symbol in BE_SYMBOLS.items():need(receipt["roots"][str(w)]["rust_symbol"]==symbol and receipt["roots"][str(w)]["status"]=="fragment_rendered","different retained actual generated BE symbol")
    return files

COMPOSE_NATIVE_OBSERVER_PATH="internal/node/zz_rusty_gopher_original_compose_witness.go"
COMPOSE_NATIVE_COMMAND_PATH="cmd/rg-original-compose-native-witness/main.go"
COMPOSE_NATIVE_OBSERVER=r'''package node
// Temporary test observer only. All four original functions remain untouched.
func RustyGopherOriginalComposeWitness(prev uint64,data []byte,off,suffixLen int)(v uint64,trapped bool){
 defer func(){if recover()!=nil{v=0;trapped=true}}()
 v=composePrefixVirtualKeyU64At(prev,data,off,suffixLen);return
}
func RustyGopherOriginalComposeBEControl(bits int,data []byte,off int)(v uint64,trapped bool){
 defer func(){if recover()!=nil{v=0;trapped=true}}()
 switch bits{case 16:v=uint64(getUint16BEAt(data,off));case 32:v=uint64(getUint32BEAt(data,off));case 64:v=getUint64BEAt(data,off);default:panic("invalid synthetic width")}
 return
}
'''
COMPOSE_NATIVE_COMMAND=r'''package main
import("bytes";"encoding/hex";"fmt";"os";"strconv";"strings";"treedb.dev/internal/node")
func integer(s string)int{v,e:=strconv.Atoi(s);if e!=nil{panic("invalid synthetic integer")};return v}
func main(){
 if len(os.Args)!=2{panic("invalid synthetic arguments")}
 raw,e:=os.ReadFile(os.Args[1]);if e!=nil{panic("synthetic cases unavailable")}
 for _,line:=range strings.Split(strings.TrimSuffix(string(raw),"\n"),"\n"){
  p:=strings.Split(line,"|");if len(p)!=9{panic("invalid synthetic case")}
  tag:=integer(p[1]);previous,e:=strconv.ParseUint(p[3],16,64);if e!=nil{panic("invalid synthetic prior")}
  lo,hi,mx,off:=integer(p[5]),integer(p[6]),integer(p[7]),integer(p[8])
  var whole,view []byte
  if p[4]=="nil"{if lo!=0||hi!=0||mx!=-1{panic("invalid nil view")}}else{
   whole,e=hex.DecodeString(p[4]);if e!=nil{panic("invalid synthetic hex")}
   if whole==nil{whole=[]byte{}}
   if mx<0{view=whole[lo:hi]}else{view=whole[lo:hi:mx]}
  }
  old:=append([]byte(nil),whole...);visible:=append([]byte(nil),view...);nilBefore,n,k:=view==nil,len(view),cap(view)
  var value uint64;var trapped bool
  switch p[0]{case "compose":value,trapped=node.RustyGopherOriginalComposeWitness(previous,view,off,tag)
  case "be":value,trapped=node.RustyGopherOriginalComposeBEControl(tag,view,off)
  default:panic("invalid synthetic mode")}
  same:=bytes.Equal(old,whole)&&bytes.Equal(visible,view)&&(view==nil)==nilBefore&&len(view)==n&&cap(view)==k
  fmt.Printf("%s|%d|%s|%t|%016x|%t|%d|%d|%t\n",p[0],tag,p[2],trapped,value,same,n,k,nilBefore)
 }
}
'''
COMPOSE_RUST_DRIVER=r'''#![allow(dead_code,non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments)]
mod root;mod go_root_observation_abi;mod go_memory;mod be16;mod be32;mod be64;
use go_memory::Slice;
use std::cell::RefCell;
thread_local!{static ENTERED:RefCell<Vec<u16>>=const{RefCell::new(Vec::new())};}
struct Cut;
impl go_root_observation_abi::RootCuts for Cut{
 fn @CUT16@(b:Slice<u8>,off:i64)->u16{ENTERED.with(|c|c.borrow_mut().push(16));be16::s_1_g_getUint16BEAt(b,off)}
 fn @CUT32@(b:Slice<u8>,off:i64)->u32{ENTERED.with(|c|c.borrow_mut().push(32));be32::s_1_g_getUint32BEAt(b,off)}
 fn @CUT64@(b:Slice<u8>,off:i64)->u64{ENTERED.with(|c|c.borrow_mut().push(64));be64::s_1_g_getUint64BEAt(b,off)}
}
fn decode(s:&str)->Vec<u8>{assert_eq!(s.len()%2,0);(0..s.len()).step_by(2).map(|i|u8::from_str_radix(&s[i..i+2],16).unwrap()).collect()}
fn main(){
 let a:Vec<_>=std::env::args_os().collect();assert_eq!(a.len(),2);
 let raw=std::fs::read_to_string(&a[1]).unwrap();
 std::panic::set_hook(Box::new(|_|{}));
 for line in raw.lines(){
  let p:Vec<_>=line.split('|').collect();assert_eq!(p.len(),9);
  let tag=p[1].parse::<i64>().unwrap();let prev=u64::from_str_radix(p[3],16).unwrap();
  let lo=p[5].parse::<i64>().unwrap();let hi=p[6].parse::<i64>().unwrap();let mx=p[7].parse::<i64>().unwrap();let off=p[8].parse::<i64>().unwrap();
  let whole=if p[4]=="nil"{Slice::<u8>::default()}else{Slice::literal(decode(p[4]))};
  let view=if p[4]=="nil"{assert_eq!((lo,hi,mx),(0,0,-1));whole.clone()}else{whole.view(Some(lo),Some(hi),if mx<0{None}else{Some(mx)})};
  let before=(view.is_nil(),view.len(),view.cap(),view.to_vec(),whole.to_vec());
  ENTERED.with(|c|c.borrow_mut().clear());
  let actual=std::panic::catch_unwind(std::panic::AssertUnwindSafe(||match p[0]{
   "compose"=>root::@ROOT@::<Cut>(prev,view.clone(),off,tag),
   "be"=>match tag{16=>u64::from(be16::s_1_g_getUint16BEAt(view.clone(),off)),
     32=>u64::from(be32::s_1_g_getUint32BEAt(view.clone(),off)),64=>be64::s_1_g_getUint64BEAt(view.clone(),off),_=>panic!("invalid synthetic width")},
   _=>panic!("invalid synthetic mode"),
  }));
  let (value,trapped)=match actual{Ok(v)=>(v,false),Err(_)=>(0,true)};
  let same=before==(view.is_nil(),view.len(),view.cap(),view.to_vec(),whole.to_vec());
  let trace=ENTERED.with(|c|c.borrow().iter().map(|w|w.to_string()).collect::<Vec<_>>().join(","));
  println!("{}|{}|{}|{}|{:016x}|{}|{}|{}|{}|{}",p[0],tag,p[2],trapped,value,same,view.len(),view.cap(),view.is_nil(),trace);
 }
}
'''


def compare_observation(actual,expected,stage,report):
    report["process_stage"]=stage
    if actual==expected:return
    a,b=actual.splitlines(),expected.splitlines()
    report["observation_mismatch"]={"first_row":next((i for i,(x,y) in enumerate(zip(a,b)) if x!=y),min(len(a),len(b))),"observed_rows":len(a),"expected_rows":len(b)}
    raise ProbeError("different actual compact synthetic compose observation")

def native_compose_once(source,receipt,selection,private,go,env,matrix,expected,report):
    full_custody(source,receipt)
    extra={COMPOSE_NATIVE_OBSERVER_PATH:COMPOSE_NATIVE_OBSERVER.encode(),COMPOSE_NATIVE_COMMAND_PATH:COMPOSE_NATIVE_COMMAND.encode()}
    created=[];command_dir=(source/COMPOSE_NATIVE_COMMAND_PATH).parent
    need(not command_dir.exists() and not command_dir.is_symlink(),"different fresh native compose command")
    command_dir.mkdir(mode=0o700)
    try:
        for path,data in extra.items():created.append(exclusive(source/path,data))
        BE.native_source_custody(source,receipt,selection,extra)
        binary=private/"native-compose";report["process_stage"]="native-build"
        built=call([go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"./cmd/rg-original-compose-native-witness"],source,env,900)
        BE.safe_process_failure(built,"native-build",report)
        bp=sha(physical(binary).read_bytes());BE.native_source_custody(source,receipt,selection,extra)
        mp=sha(physical(matrix).read_bytes());report["native_original_attempted"]=True
        run=call([binary,matrix],source,env,120);BE.safe_process_failure(run,"native-run",report)
        report["native_original_executed"]=True
        need(not run.stderr and sha(physical(binary).read_bytes())==bp and sha(physical(matrix).read_bytes())==mp,"different native synthetic compose binary/matrix custody")
        compare_observation(run.stdout,expected,"native-observation",report);BE.native_source_custody(source,receipt,selection,extra)
        report["native_matches_oracle"]=True;report["native_observation_rows"]=len(run.stdout.splitlines())
    finally:
        for path in reversed(created):
            need(physical(path).read_bytes()==extra[path.relative_to(source).as_posix()],"changed exact authored native compose source before cleanup");path.unlink()
        command_dir.rmdir();full_custody(source,receipt)

def rust_compose_modes(private,rustc,assets,symbol,names,matrix,expected,report):
    src=private/"rust-src";src.mkdir(mode=0o700);build=private/"rust-build";build.mkdir(mode=0o700)
    driver=COMPOSE_RUST_DRIVER
    for placeholder,value in {"@ROOT@":symbol,**{f"@CUT{w}@":n for w,n in names.items()}}.items():
        need(driver.count(placeholder)==1,"different exact original compose caller");driver=driver.replace(placeholder,value)
    need("@" not in driver,"unresolved generated compose caller")
    exact={**assets,"main.rs":driver.encode()}
    need(set(exact)=={"root.rs","go_root_observation_abi.rs","go_memory.rs","be16.rs","be32.rs","be64.rs","main.rs"},"different seven exact Go-free compose source assets")
    for name,data in exact.items():exclusive(src/name,data)
    paths={src/name for name in exact}
    def same_src():
        need(set(src.iterdir())==paths and all(physical(src/name).read_bytes()==data for name,data in exact.items()),"changed exact Rust compose sources")
    home=private/"rust-home";home.mkdir(mode=0o700);tmp=private/"rust-tmp";tmp.mkdir(mode=0o700);tools=private/"rust-tools";tools.mkdir(mode=0o700)
    for name in ("rustc","cc","gcc","ar","as","ld","ranlib","strip","sh","uname"):
        chosen=str(rustc) if name=="rustc" else shutil.which(name)
        need(chosen is not None,"different selected Rust linker tool")
        target=Path(chosen).resolve(strict=True);need(target.is_file() and os.access(target,os.X_OK),"different selected executable Rust tool")
        (tools/name).symlink_to(target)
    need(shutil.which("go",path=str(tools)) is None and shutil.which("cc",path=str(tools))==str(tools/"cc"),"different Go-free Rust tool PATH")
    rust_raw=physical(rustc).read_bytes()
    need(len(rust_raw)==656984 and sha(rust_raw)=="bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d","different exact pinned Rust compiler")
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    version=call([rustc,"--version","--verbose"],src,env,120)
    need(version.returncode==0 and b"release: 1.93.1" in version.stdout and b"host: x86_64-unknown-linux-gnu" in version.stdout,"different exact Rust toolchain")
    mp=sha(physical(matrix).read_bytes())
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        same_src();crate="original_node_compose_"+mode;binary=build/crate;dep=build/(crate+".d");report["process_stage"]="rust-"+mode+"-build"
        result=call([rustc,"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker="+str(tools/"cc"),"--out-dir",build,"--emit=link,dep-info","--error-format=json","main.rs"],src,env,240)
        BE.safe_process_failure(result,"rust-"+mode+"-build",report)
        bp=sha(physical(binary).read_bytes());dr=physical(dep).read_bytes();rules={}
        for line in dr.decode().splitlines():
            lhs,sep,rhs=line.partition(": ")
            if sep and lhs in (str(binary),str(dep)):
                need(lhs not in rules,"duplicate actual Rust dependency rule");rules[lhs]=rhs.split(" ")
        need(set(rules)=={str(binary),str(dep)} and rules[str(binary)]==rules[str(dep)],"different exact Rust dependency rules")
        linked=[]
        for item in rules[str(binary)]:
            path=Path(item);path=Path(os.path.abspath(path if path.is_absolute() else src/path))
            need(path.resolve(strict=True)==path and path.is_file(),"different actual linked compose source");linked.append(path)
        need(len(linked)==len(set(linked))==7 and set(linked)==paths,"different exact seven linked compose sources")
        same_src();report["rust_modes_attempted"].append(mode)
        run=call([binary,matrix],src,env,120);BE.safe_process_failure(run,"rust-"+mode+"-run",report)
        report["rust_modes_process_completed"].append(mode)
        need(not run.stderr and sha(physical(binary).read_bytes())==bp and sha(physical(matrix).read_bytes())==mp,"different Rust compose binary/matrix custody")
        compare_observation(run.stdout,expected,"rust-"+mode+"-observation",report);same_src()
        report["rust_modes_executed"].append(mode);report["rust_linked_sources_per_mode"][mode]=len(linked)
    report["rust_cut_trace_per_observation_verified"]=True


def main():
    os.umask(0o077)
    parser=argparse.ArgumentParser()
    for name in ("source","compiler-source","go","rustc","be-archive","out"):parser.add_argument("--"+name,required=True)
    args=parser.parse_args()
    source=physical(Path(args.source),directory=True);compiler_source=physical(Path(args.compiler_source),directory=True)
    go=physical(Path(args.go));rustc=physical(Path(args.rustc));be_archive=physical(Path(args.be_archive))
    public=Path(args.out)
    need(public.is_absolute() and public.parent.resolve(strict=True)==public.parent and not public.exists() and
        not public.is_relative_to(source) and not public.is_relative_to(compiler_source),"different fresh private compose proof output")
    public.mkdir(mode=0o700);out=public/"private";out.mkdir(mode=0o700)
    report={"schema":"rg-original-node-compose-executable/v1","outcome":"incomplete","original_commit":ORIGINAL_COMMIT,
        "compiler_source_commit":COMPILER_COMMIT,"compiler_source_tree":COMPILER_TREE,"compiler_source_authenticated":False,
        "compiler_build_from_exact_source":False,"compiler_observed_binary_sha256":None,"prior_be_runtime_head":"304233d95393ad3ca1876e07608eb02d2780e0c9",
        "prior_be_runtime_job":162056657113,"prior_be_artifact":18089652821,"native_original_attempted":False,"native_original_executed":False,
        "native_matches_oracle":False,"rust_modes_attempted":[],"rust_modes_process_completed":[],"rust_modes_executed":[],"rust_linked_sources_per_mode":{},
        "synthetic_only":True,"database_opened":False,"historical_workload_replayed":False,"prior_be_rows_replayed":0,
        "prior_be_source_replayed":False,"private_raw_exported":False,"private_work_removed":False,"panic_identity_authority":False,"process_stage":"setup"}
    setup_report={};created=[];created_dir=False;receipt=None;assets={};success=False;env=None
    def compiler_source_custody():
        need(git(compiler_source,"rev-parse","HEAD").strip().decode()==COMPILER_COMMIT and
            git(compiler_source,"rev-parse","HEAD^{tree}").strip().decode()==COMPILER_TREE and
            git(compiler_source,"status","--porcelain=v1","--untracked-files=all")==b"","different exact qualified compiler source checkout")
        report["compiler_source_authenticated"]=True
    try:
        compiler_source_custody()
        retained=retained_be_assets(be_archive)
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
        report["process_stage"]="compiler-build"
        compiler=out/"qualified-compose-compiler"
        compiler_source_custody()
        compiled=call([go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",compiler,"."],compiler_source,env,900)
        BE.safe_process_failure(compiled,"compiler-build",report)
        compiler_source_custody();compiler_hash=sha(physical(compiler).read_bytes())
        report["compiler_observed_binary_sha256"]=compiler_hash;report["compiler_build_from_exact_source"]=True
        def compiler_custody():
            compiler_source_custody()
            need(sha(physical(compiler).read_bytes())==compiler_hash,"changed actual observed qualified compiler binary")
        report["process_stage"]="compose-source-ir-emission"
        unit=out/"compose";unit.mkdir(mode=0o700);project=unit/"generated";diagnostics=unit/"diagnostics.json"
        translated=call([compiler,"translate","--source",source,"--package","./cmd/rg-iterator-next-source-probe","--backend","typed-ir",
            "--tests","omit","--postprocess","none","--out",project,"--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24",
            "--archive-admission-census-only","--archive-admission-focus",COMPOSE_ID,"--archive-admission-focus-root-observation","--archive-admission-focus-cut-fragment","--rust-source-map"],source,env,1200)
        report["compiler_process_status"]=translated.returncode
        full_custody(source,receipt);compiler_custody()
        need(verify_selected_local_tree(source,selection["local_source_pins"])==local_tree,"changed actual selected compose source during observation")
        reject=first_reject(translated)
        need(translated.returncode==2 and reject is not None and not project.exists() and not project.is_symlink(),"different expected private original compose stop")
        generated,symbol,names=observe_compose(diagnostics,reject,selection,receipt,report,source)
        need(generated["go_memory.rs"]==retained["go_memory.rs"],"different independently reauthenticated shared ordinary memory source")
        assets={**retained,**generated}
        need(set(assets)=={"root.rs","go_root_observation_abi.rs","go_memory.rs","be16.rs","be32.rs","be64.rs"},"different actual linked public compose source roster")
        report["process_stage"]="synthetic-matrix"
        data,expected_native,expected_rust,matrix_report=executable_matrix();report["synthetic_matrix"]=matrix_report
        matrix=exclusive(out/"matrix.tsv",data)
        native_compose_once(source,receipt,selection,out,go,env,matrix,expected_native,report)
        rust_compose_modes(out,rustc,assets,symbol,names,matrix,expected_rust,report)
        need(report["native_matches_oracle"] and report["rust_modes_executed"]==["debug","release"] and report["rust_cut_trace_per_observation_verified"],"incomplete actual compose execution")
        full_custody(source,receipt);compiler_custody()
        need(verify_selected_local_tree(source,selection["local_source_pins"])==local_tree and sha(physical(be_archive).read_bytes())=="12f6ba22363914068b23e5fb6e941616e60217f230652eef476dbd4488697fde","changed original selected source or retained public BE archive")
        report["public_sources"]={key:{"bytes":len(raw),"sha256":sha(raw)} for key,raw in sorted(assets.items())}
        report["outcome"]="original_node_compose_with_generated_be_native_debug_release_parity";report["process_stage"]="complete";success=True
    except Exception as error:
        report["outcome"]="qualification_failure";report["failure_type"]=type(error).__name__;report["failure_reason"]=safe_reason(str(error));success=False
    finally:
        try:
            for name in reversed(created):
                path=source/name;need(physical(path).read_bytes()==ADDITIONS[name],"changed exact authored reachability file before cleanup");path.unlink()
            if created_dir:(source/COMMAND).parent.rmdir()
            if receipt is not None:need(original_receipt(source)==receipt and git(source,"status","--porcelain=v1","--untracked-files=all")==b"","different clean original source after cleanup")
            cache=out/"gomodcache"
            if cache.exists() and env is not None:
                need(physical(out,directory=True)==out and out.stat().st_uid==os.getuid() and out.stat().st_mode&0o777==0o700 and
                    not cache.is_symlink() and physical(cache,directory=True)==cache and cache.stat().st_uid==os.getuid() and
                    env["GOMODCACHE"]==str(cache) and cache.parent==out,"different owned private module cache cleanup target")
                cleaned=call([go,"clean","-modcache"],source,env,240);report["private_go_modcache_cleanup_status"]=cleaned.returncode
                need(cleaned.returncode==0 and not cache.exists() and not cache.is_symlink(),"private Go module cache cleanup failed")
            shutil.rmtree(out);report["private_work_removed"]=not out.exists();need(report["private_work_removed"],"private work cleanup failed")
            if success:
                for name,raw in assets.items():exclusive(public/name,raw)
        except Exception as error:
            report["outcome"]="cleanup_or_retention_failure";report["failure_type"]=type(error).__name__;report["failure_reason"]=safe_reason(str(error));success=False
        result=json.dumps(report,sort_keys=True,indent=2).encode()+b"\n";exclusive(public/"PUBLIC_RESULT.json",result)
        print(json.dumps({"outcome":report["outcome"],"process_stage":report["process_stage"],"source_status":report.get("source_status"),
            "local_status":report.get("local_status"),"fragment_status":report.get("fragment_status"),"native_original_executed":report["native_original_executed"],
            "native_matches_oracle":report["native_matches_oracle"],"rust_modes_executed":report["rust_modes_executed"],"synthetic_matrix":report.get("synthetic_matrix"),
            "prior_be_rows_replayed":report["prior_be_rows_replayed"],"private_work_removed":report["private_work_removed"],"result_sha256":sha(result)},sort_keys=True))
    return int(not success)

if __name__=="__main__":sys.exit(main())
