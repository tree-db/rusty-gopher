#!/usr/bin/env python3
"""Held source-only actual selected leaf fragment receipt matcher.
Requires the generic checked full-dispatch renderer custody separately.
Not an independent all-SSA semantic oracle; no original execution."""
import hashlib,json,re
from pathlib import Path
ROOT_FILE="engine/db/maintenance_reachability.go"
PAGE_FILE="engine/page/page.go"
ROOT_SHA="53b8c3980d74075abb3b5715df64af69244ccaa95e4a031d6617ca60b5cc2ef8"
PAGE_SHA="912cd9d5f5c9a4d6e32b0bdcdaf9d81522b5501b6ba79503ca25bfba57013a40"
ROOT="go.method/v1:treedb.dev/engine/db#DB.maintenanceReachabilityScan"
PROFILE="go1.26.3-linux-amd64-v1-heap"
HEAP_FLAG="-gcflags=all=-d=variablemakethreshold=0"
HEAP_PINS={
 "runtime/slice.go":"90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
 "runtime/msize.go":"0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd",
 "runtime/malloc.go":"67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
 "internal/runtime/gc/sizeclasses.go":"7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c",
 "internal/runtime/gc/malloc.go":"889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c",
 "cmd/compile/internal/ssagen/ssa.go":"d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe",
 "cmd/compile/internal/base/flag.go":"796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73",
}
DB="treedb.dev/engine/db."
PAGE="treedb.dev/engine/page."
OMIT="omitted_nonobserved"
PROJECT="root_projected"
FULL="complete_checked_data"
WANTS={
 DB+"chunkRange":(ROOT_FILE,35392,35427,"72be9dbefcb66f48e7a842bff5194d8e48b92f6cff6ab248e905a94df5dee789","root_field_projection",
     [("start","int",PROJECT),("end","int",PROJECT)]),
 DB+"scannedPtr":(ROOT_FILE,35435,35499,"dcad49c584c8b9c79919db8d441018bfe72b8e44e3997dd5052f4f6883952015","complete_checked_data_record",
     [("pageID","uint64",FULL),("ptr",PAGE+"ValuePtr",FULL)]),
 DB+"workerResult":(ROOT_FILE,35507,35802,"494dc103b534d12a29329734211665ba766daaf32bd37d9c79030846053b8c0d","root_field_projection",
     [("err","error",OMIT),("outerLeafRecords","int64",OMIT),("outerLeafBytes","int64",OMIT),("recordsScanned","int64",OMIT),
      ("physicalBytesRead","uint64",OMIT),("leafFrameProjections","uint64",OMIT),("leafTotals",DB+"leafGenerationSubtreeStats",OMIT),("ptrs","[]"+DB+"scannedPtr",PROJECT)]),
 DB+"pendingOuterLeaf":(ROOT_FILE,58038,58228,"185cfbebce3772f6ba689b4ae05f177bc20d8b922bc22ac5a91b2f5ee860ef72","root_field_projection",
     [("pageID","uint64",PROJECT),("offset","uint64",OMIT),("fileID","uint32",OMIT),("recordLengthHint","uint32",OMIT),("weight","uint32",OMIT),("subIndex","uint16",OMIT)]),
 PAGE+"ValuePtr":(PAGE_FILE,2142,2206,"ff13da6edfe7c10cf4b0f9693f137ba89ddfe3972b51274ed51994186c6a7d20","complete_checked_data_record",
     [("Offset","uint64",FULL),("Length","uint32",FULL),("FileID","uint32",FULL)]),
}
def need(ok,why):
    if not ok:raise RuntimeError(why)
def sha(b):return hashlib.sha256(b).hexdigest()
def canonical_dispatch_terms(rust,local):
    # Exact ordinary emitted grammar for this one pinned source literal:
    # no user string literal/comment code markers. The compiler's shared
    # lexer/re-render checker separately authenticates all block rows.
    need(len(rust)<=128*1024,"different bounded actual selected Rust source")
    entry=local["entry"];rows=local["block_rows"]
    marker=f"let mut pc: u32 = {entry};\nloop {{\nmatch pc {{\n"
    need(rust.count(marker)==1 and rust.count("let mut pc: u32 = ")==1,"different emitted selected checked entry")
    body=rust.split(marker,1)[1];tail='_ => unreachable!("invalid Go IR program counter"),\n}\n}\n}\n'
    need(body.endswith(tail),"different emitted selected default dispatch")
    body=body[:-len(tail)]
    hits=list(re.finditer(r"(?m)^([1-9][0-9]*) => \{\n",body))
    need(len(hits)==len(rows) and hits[0].start()==0 and [int(m[1]) for m in hits]==[x["block"] for x in rows],"different full emitted selected block roster")
    terms=[]
    for j,(m,row) in enumerate(zip(hits,rows)):
        end=hits[j+1].start() if j+1<len(hits) else len(body)
        raw=body[m.end():end]
        need(raw.endswith("}\n"),"different exact selected emitted block boundary")
        lines=[x.strip() for x in raw[:-2].splitlines() if x.strip()]
        need(lines,"empty selected emitted block")
        kind=row["terminator"];targets=row["targets"];inputs=row["inputs"]
        if kind=="jump":
            need(len(targets)==1 and not inputs,"different checked jump")
            term=f"pc = {targets[0]};"
        elif kind=="branch":
            need(len(targets)==2 and len(inputs)==1,"different checked branch")
            term=f"pc = if t_{inputs[0]} {{ {targets[0]} }} else {{ {targets[1]} }};"
        elif kind=="return":
            need(not targets and not inputs,"different checked void return")
            term="return ();"
        else:
            need(kind=="unreachable" and not targets and not inputs,"different checked selected terminator")
            term='unreachable!("unreachable Go IR block");'
        need(lines[-1]==term,"different exact emitted selected terminator")
        terms.append({"block":row["block"],"term":term})
    return terms
def verify_fragment(local,source_root,repo,go_root):
    r=local.get("fragment")
    need(isinstance(r,dict) and r["schema"]=="go2rust-selected-literal-fragment/v1" and r["status"]=="fragment_rendered" and r["root"]==ROOT and r["selected_literal"]==19 and not r.get("failure") and
         r["ancestor_bodies_lowered"]==0 and all(r[k] is False for k in ("ancestor_call_graph_expanded","parent_storage_materialized","startup_authority","application_authority","cut_implementation_authority","execution_authority")) and r.get("dispatch_source_verified") is True,"different exact selected fragment source-only authority/dispatch custody")
    need((local["entry"],local["blocks"],local["instructions"],local["values"],local["places"],local["type_rows"])==(1,13,30,24,23,27),"different actual prior selected verified frame geometry")
    expected_ops={"append":1,"binary":3,"call":1,"composite":1,"const":5,"declare":1,"is_nil":1,"load":10,"make":1,"store":5,"unary":1}
    need(local["operations"]==expected_ops,"different actual prior selected operation census")
    raw_sources={file:(source_root/file).read_bytes() for file in (ROOT_FILE,PAGE_FILE)}
    need(sha(raw_sources[ROOT_FILE])==ROOT_SHA and sha(raw_sources[PAGE_FILE])==PAGE_SHA,"different exact pinned original selected type sources")
    rows=r["records"];names={}
    need(len(rows)==len(WANTS),"different exact selected record roster")
    for row in rows:
        typ=row["go_type"];want=WANTS.get(typ)
        need(want is not None and typ not in names and type(row["type_id"]) is int and row["type_id"]>0 and row["rust_name"]=="Record_"+str(row["type_id"]),"different selected nominal record identity")
        file,a,b,digest,disp,fields=want
        need((row["go_file"],row["go_start"],row["go_end"],row["declaration_sha256"],row["disposition"])==(file,a,b,digest,disp) and row["go_sha256"]==sha(raw_sources[file]) and sha(raw_sources[file][a:b])==digest and len(row["fields"])==len(fields),"different actual selected nominal TypeSpec source")
        names[typ]=row["rust_name"]
    need(len(set(names.values()))==len(names),"different unique selected Rust nominal names")
    def rt(typ):
        p={"int":"i64","uint64":"u64","uint32":"u32"}
        if typ in p:return p[typ]
        if typ=="[]"+DB+"scannedPtr":return "crate::go_memory::Slice<crate::go_memory_types::"+names[DB+"scannedPtr"]+">"
        need(typ in names,"different exact demanded selected field type")
        return "crate::go_memory_types::"+names[typ]
    complete=[]
    for row in rows:
        one='#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct '+row["rust_name"]+' {\n'
        for ordinal,(got,want) in enumerate(zip(row["fields"],WANTS[row["go_type"]][-1])):
            name,typ,disp=want
            need((got["ordinal"],got["go_name"],got["go_type"],got["disposition"])==(ordinal,name,typ,disp),"different selected checked field ordinal/type/disposition")
            if disp==OMIT:
                need(not got.get("rust_name") and not got.get("rust_type"),"unobserved selected field materialized")
                continue
            rust_name=f"f_{ordinal}_g_{name}"
            rust_type=rt(typ)
            need(got["rust_name"]==rust_name and got["rust_type"]==rust_type,"different independent selected emitted field ABI")
            one+=f"    pub {rust_name}: {rust_type},\n"
        one+="}\n"
        need(sha(one.encode())==row["rust_sha256"],"different independent selected nominal definition source")
        complete.append(one+"\n")
    need(r["rust_types"]=="".join(complete) and sha(r["rust_types"].encode())==r["rust_types_sha256"],"different whole selected generated type module")
    frame=local["frame"];slots=frame["ordered_capture_slots"];formals=frame["formal_rows"]
    need([(x["variable"],x["symbol"],x["name"]) for x in slots]==[(180,4,"wr"),(179,5,"r")] and [(x["symbol"],x["name"]) for x in formals]==[(2,"item"),(3,"ptr")],"different actual selected ordered capture/formal slots")
    need(len(r["captures"])==len(r["formals"])==2,"different selected actual capture/formal ABI roster")
    for got,slot,typ in zip(r["captures"],slots,(DB+"workerResult",DB+"chunkRange")):
        need(got["slot"]==slot and slot["go_type"]==typ and got["rust_type"]==rt(typ) and got["rust_cell_type"]=="crate::go_memory::Place<"+rt(typ)+">","different selected actual caller-owned capture cell ABI")
    for got,formal,typ in zip(r["formals"],formals,(DB+"pendingOuterLeaf",PAGE+"ValuePtr")):
        need(got=={"go_type":typ,"rust_type":rt(typ)} and formal["type"]==typ,"different selected actual formal ABI")
    calls=local["calls"]
    need(len(calls)==len(r["cuts"])==1,"different selected actual typed cut roster")
    c=r["cuts"][0];call=calls[0]
    need(c["declaration"]==call["declaration"] and (c["symbol"],c["instance"],c["rust_name"],c["calls"])==(6,2,"cut_6",1) and c["needs_independent_implementation"] is True and not c.get("receiver") and
         c["params"]==[{"go_type":"uint32","rust_type":"u32"}] and c["results"]==[{"go_type":"bool","rust_type":"bool"}],"different selected direct scalar caller cut ABI")
    trait="pub trait RootCuts: 'static {\n    fn cut_6(arg_0: u32) -> bool;\n}\n"
    need(r["cut_trait_rust"]==trait and sha(trait.encode())==r["cut_trait_sha256"],"different selected typed caller cut trait")
    rust=r["rust_fragment"];need(sha(rust.encode())==r["rust_sha256"] and r["rust_symbol"]=="s_1_g_closure_3","different actual selected generated body identity")
    sig="pub fn s_1_g_closure_3<Cut: crate::go_root_cut_abi::RootCuts>(v_4_g_wr: "+r["captures"][0]["rust_cell_type"]+", v_5_g_r: "+r["captures"][1]["rust_cell_type"]+", mut v_2_g_item: "+rt(DB+"pendingOuterLeaf")+", mut v_3_g_ptr: "+rt(PAGE+"ValuePtr")+") -> () {"
    need(rust.splitlines()[0]==sig,"different actual selected emitted ordered capture signature")
    need(rust.count("Cut::cut_6(")==1 and "t_2 = Cut::cut_6(t_1.clone());" in rust and rust.count(".append_values(")==1 and rust.count("crate::go_memory::Slice::make(")==1,"different selected actual emitted direct cut and heap operation census")
    terms=canonical_dispatch_terms(rust,local)
    heap=r["heap_receipt"].encode()
    need(r["heap_profile"]==PROFILE and sha(heap)==r["heap_sha256"] and json.loads(heap)=={"profile":PROFILE,"oracle_go_flag":HEAP_FLAG,"go_source_sha256":HEAP_PINS},"different selected authenticated actual heap receipt")
    for file,digest in HEAP_PINS.items():
        path=go_root/"src"/file
        need(path.is_file() and not path.is_symlink() and sha(path.read_bytes())==digest,"different pinned actual Go SDK heap source")
    assets={"leaf.rs":rust.encode(),"go_memory_types.rs":r["rust_types"].encode(),"go_root_cut_abi.rs":trait.encode(),"selected-leaf-fragment.json":(json.dumps(r,sort_keys=True,indent=2)+"\n").encode()}
    for row in r["runtime_sources"]:
        name=row["path"];raw=row["source"].encode()
        need(name not in assets and 0<len(raw)<=512*1024 and sha(raw)==row["sha256"],"different actual selected runtime source hash")
        if name=="go_memory.rs":expected=(repo/"internal/compiler/runtime/go_memory.rs").read_bytes()
        elif name=="typed_ir_runtime.rs":
            go=(repo/"internal/compiler/typed_ir_rust.go").read_bytes();seam=b"const typedIRRustRuntime = `"
            need(go.count(seam)==1,"different actual primitive runtime source seam");expected=go.split(seam,1)[1].split(b"`",1)[0]
        else:raise RuntimeError("unexpected actual selected runtime source")
        need(raw==expected,"different exact tracked selected runtime source")
        assets[name]=raw
    need("go_memory.rs" in assets,"missing actual selected memory source")
    need(0<sum(len(x) for x in assets.values())<=1024*1024,"different bounded selected public source assets")
    return assets,{"entry":local["entry"],"terms":terms,"records":len(rows),"capture_slots":[4,5],"direct_cut_symbol":6,"source_fragment_sha256":r["rust_sha256"],"source_types_sha256":r["rust_types_sha256"]}
