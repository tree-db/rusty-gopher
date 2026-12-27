#!/usr/bin/env python3
"""Run isolated exact original trailer strip and its already-generated Rust fragment.
No Rusty Gopher/source compiler invocation or original TreeDB application startup.
"""
import argparse
import copy
import re
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import stat
import subprocess
import sys
import zipfile

ARTIFACT_ID=17990905277
RUN_ID=52145477651
ARTIFACT_BYTES=1548362
ARTIFACT_SHA="d3bbc516252f4ef23d2d223aa25b5739d5409b84d292e3bf481d1c8de7ee849a"
SOURCE_PROOF_HEAD="395fda481fb660bee4d6ee2048cee767bb4fbe90"
SOURCE_PROOF_TREE="af6f02b5bf463eda0cf1e16ba50e2e36854d9357"
RESULT_SHA="07f76b39112756b73aa4d1dd1e431f1cacb04fdee6148be2d19bc21af92e0095"
DIAGNOSTICS_SHA="e79924a94ed6da3931ad38728e95fe4a407884658ebbce8d322ef0dbe3c41ef5"
DIAGNOSTICS_BYTES=10175087
SOURCE_DIR="testdata/typed_ir/treedb_readonly_vlog_generated_strip"
PROVENANCE_SHA="a3a5a94e45a8ce37c255dd504a866fc8be435f63aa7bfc6a413c085ac824972d"
FILE_PINS={
  "endian-read-fragment.json": {
    "bytes": 184447,
    "sha256": "98ace95d3393050c225a12e5128b25325963e659eff4e6036627a8eae75912d1",
    "git_blob": "d6ab026a31887a4005b3976d3041f6888f81ea03"
  },
  "go_callable.rs": {
    "bytes": 4908,
    "sha256": "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
    "git_blob": "eb70fa53d8757686ca6398009ed34cc52bdaedf8"
  },
  "go_fmt_scalar.rs": {
    "bytes": 77657,
    "sha256": "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c",
    "git_blob": "aab5f29a7e08f4bcfd2824632f51aba789e54b7f"
  },
  "go_interface.rs": {
    "bytes": 21738,
    "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
    "git_blob": "af8651238c34a06ff19e25f8313a81b87d888fc0"
  },
  "go_interface_std.rs": {
    "bytes": 27581,
    "sha256": "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
    "git_blob": "fbbc13def0fa79fd3367a53cf229d666fe9194c7"
  },
  "go_memory.rs": {
    "bytes": 29410,
    "sha256": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
    "git_blob": "9a2453b43cde07f10468294e8a01f75e20b13665"
  },
  "go_memory_types.rs": {
    "bytes": 82,
    "sha256": "d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1",
    "git_blob": "d5fa3af555807313d01c6f20c70a9f9031e1172e"
  },
  "method.rs": {
    "bytes": 9013,
    "sha256": "832e5dafd99133ce5078745021896f1541b03c285976ce84e293d78a2c954b40",
    "git_blob": "44c3e446114f6296abcdb8c97ae8d5c11e70a202"
  }
}
RUNTIME_SHA={
  "go_memory.rs": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
  "go_callable.rs": "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
  "go_interface.rs": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
  "go_interface_std.rs": "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
  "go_fmt_scalar.rs": "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"
}
METHOD_SHA="832e5dafd99133ce5078745021896f1541b03c285976ce84e293d78a2c954b40"
TYPES_SHA="d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1"
RECEIPT_SHA="98ace95d3393050c225a12e5128b25325963e659eff4e6036627a8eae75912d1"
TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
PIN="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_ID="go.func/v1:treedb.dev/internal/valuelog#stripFrameSummaryTrailerBytes"
ORIGINAL_FILE_BLOB="0b2720966b72bc39300b9f573d246348a455c1a4"
DECL_BLOB="2fd418900aa92f57a3fc087dd438ba69dc3f87ef"
DECL_SHA="196b2dbbe60804d53a284a1fb1522e66beb05dbb99f9a41bf7e29ac054619804"
ROOT_SYMBOL="s_1_g_stripFrameSummaryTrailerBytes"
NATIVE_FILES={
  "go.mod": "module treedb.dev\n\ngo 1.26.0\n",
  "cmd/fragment/main.go": "package main\nimport \"treedb.dev/internal/valuelog\"\nfunc main(){valuelog.RGRunStripCases()}\n",
  "internal/valuelog/isolated.go": "package valuelog\n\nimport (\n    \"encoding/binary\"\n    \"errors\"\n    \"fmt\"\n)\n\nconst (\n    FrameFlagHasValuePtrSummary byte = 1 << 2\n    valuePtrSummaryLenSize    = 4\n)\nvar (\n    ErrCorrupt         = errors.New(\"valuelog: corrupt record\")\n)\n\nfunc stripFrameSummaryTrailerBytes(afterPrefix []byte, flags byte) (framePayload, summaryEnvelope []byte, err error) {\n\tif flags&FrameFlagHasValuePtrSummary == 0 {\n\t\treturn afterPrefix, nil, nil\n\t}\n\tif len(afterPrefix) < valuePtrSummaryLenSize {\n\t\treturn nil, nil, ErrCorrupt\n\t}\n\ttrailerLen := binary.LittleEndian.Uint32(afterPrefix[len(afterPrefix)-valuePtrSummaryLenSize:])\n\tif trailerLen == 0 {\n\t\treturn nil, nil, ErrCorrupt\n\t}\n\tif uint64(trailerLen)+valuePtrSummaryLenSize > uint64(len(afterPrefix)) {\n\t\treturn nil, nil, ErrCorrupt\n\t}\n\tpayloadEnd := len(afterPrefix) - valuePtrSummaryLenSize - int(trailerLen)\n\treturn afterPrefix[:payloadEnd], afterPrefix[payloadEnd : len(afterPrefix)-valuePtrSummaryLenSize], nil\n}\n\nfunc code(err error, other error) string {\n    if err == nil { return \"nil\" }\n    if err == ErrCorrupt { return \"corrupt\" }\n    if err == other { return \"other\" }\n    return \"foreign\"\n}\nfunc desc(p []byte) string {\n    hex := fmt.Sprintf(\"%x\", p)\n    if len(p)==0 {hex=\"-\"}\n    return fmt.Sprintf(\"%t,%d,%d,%s\",p==nil,len(p),cap(p),hex)\n}\nfunc show(label string,p,q []byte, err,other error) {\n    fmt.Printf(\"%s %s p=%s q=%s\\n\",label,code(err,other),desc(p),desc(q))\n}\nfunc RGRunStripCases(){\n    other:=errors.New(\"valuelog: corrupt record\")\n    fmt.Printf(\"same-text-distinct %t %t\\n\",ErrCorrupt.Error()==other.Error(),ErrCorrupt!=other)\n    call:=func(label string,src []byte,flags byte){p,q,e:=stripFrameSummaryTrailerBytes(src,flags);show(label,p,q,e,other)}\n    call(\"nil-clear\",nil,0)\n    call(\"empty-clear\",make([]byte,0),0)\n    capBacking:=[]byte{31,32,33,34}\n    call(\"cap-empty-clear\",capBacking[:0],0)\n    offset:=[]byte{0x90,1,2,3,0x91}\n    p,q,e:=stripFrameSummaryTrailerBytes(offset[1:4:5],1)\n    show(\"offset-clear\",p,q,e,other);p[1]=0x77\n    fmt.Printf(\"offset-clear-alias %x\\n\",offset)\n    call(\"nil-summary\",nil,4)\n    call(\"short-summary\",[]byte{1,2,3},4)\n    call(\"zero-trailer\",[]byte{4,5,0,0,0,0},4)\n    call(\"oversized-trailer\",[]byte{0xaa,2,0,0,0},4)\n    call(\"max-u32-trailer\",[]byte{255,255,255,255},4)\n    call(\"summary-only\",[]byte{0x11,0x22,2,0,0,0},4)\n    backing:=[]byte{0x90,0x10,0x20,0x30,0x40,2,0,0,0,0x91,0x92}\n    input:=backing[1:9:11]\n    p,q,e=stripFrameSummaryTrailerBytes(input,5);show(\"offset-split\",p,q,e,other)\n    p[1]=0x77;q[0]=0x88\n    fmt.Printf(\"split-alias %x %x %x\\n\",backing,p[:3],q)\n    p=append(p,0x99);q=append(q,0x66)\n    fmt.Printf(\"split-cap-append p=%s q=%s backing=%x input=%x\\n\",desc(p),desc(q),backing,input)\n    call(\"unknown-clear\",[]byte{0x41,0,0,0,0},0x80)\n    call(\"unknown-summary\",[]byte{0xab,0xcd,1,0,0,0},0x84)\n    call(\"single-byte-summary\",[]byte{0xab,0xcd,1,0,0,0},4)\n    call(\"clear-looking-trailer\",[]byte{0xab,0xcd,1,0,0,0},0)\n}\n"
}
RUST_DRIVER="#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nmod go_memory;\nmod go_memory_types;\nmod go_callable;\nmod go_interface;\nmod go_interface_std;\nmod go_fmt_scalar;\n\nmod method;\nuse go_memory::Slice;\nuse go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};\nuse std::rc::Rc;\ntype Marker=Option<Rc<u8>>;\nconst MARKER:TypeInfo=TypeInfo{key:TypeKey(0x52470001),name:\"*valuelog.runtimeMarker\",comparable:true};\nconst ERROR:MethodKey=MethodKey(0x52470002);\nfn marker(value:Marker)->InterfaceValue{\n    BoxBuilder::new(MARKER,value,&[ERROR])\n        .method(ERROR,|_:&Marker,():()|b\"valuelog: corrupt record\".to_vec())\n        .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))\n        .key_validator(|_|Ok::<(),EqualityFault>(())).finish()\n}\nfn code(err:&InterfaceValue,corrupt:&InterfaceValue,other:&InterfaceValue)->&'static str{\n    if err.is_nil(){\"nil\"}else if err.go_equal(corrupt).unwrap(){\"corrupt\"}else if err.go_equal(other).unwrap(){\"other\"}else{\"foreign\"}\n}\nfn hex(s:&Slice<u8>)->String{(0..s.len()).map(|i|format!(\"{:02x}\",s.get(i))).collect::<Vec<_>>().join(\"\")}\nfn desc(s:&Slice<u8>)->String{format!(\"{},{},{},{}\",s.is_nil(),s.len(),s.cap(),if s.len()==0{\"-\".to_string()}else{hex(s)})}\nfn show(label:&str,p:&Slice<u8>,q:&Slice<u8>,err:&InterfaceValue,corrupt:&InterfaceValue,other:&InterfaceValue){\n    println!(\"{} {} p={} q={}\",label,code(err,corrupt,other),desc(p),desc(q));\n}\ntype StripABI=fn(Slice<u8>,u8,InterfaceValue)->(Slice<u8>,Slice<u8>,InterfaceValue);\nconst STRIP:StripABI=method::s_1_g_stripFrameSummaryTrailerBytes;\nfn invoke(src:Slice<u8>,flags:u8,err:&InterfaceValue)->(Slice<u8>,Slice<u8>,InterfaceValue){STRIP(src,flags,err.clone())}\nfn main(){\n    let corrupt=marker(Some(Rc::new(1)));let other=marker(Some(Rc::new(2)));\n    let a=corrupt.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(());\n    let b=other.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(());\n    println!(\"same-text-distinct {} {}\",a==b,!corrupt.go_equal(&other).unwrap());\n    let call=|label:&str,src:Slice<u8>,flags:u8|{let(p,q,e)=invoke(src,flags,&corrupt);show(label,&p,&q,&e,&corrupt,&other);};\n    call(\"nil-clear\",Slice::default(),0);\n    call(\"empty-clear\",Slice::literal(vec![]),0);\n    let cap_backing=Slice::literal(vec![31,32,33,34]);call(\"cap-empty-clear\",cap_backing.view(None,Some(0),None),0);\n    let offset=Slice::literal(vec![0x90,1,2,3,0x91]);\n    let(p,q,e)=invoke(offset.view(Some(1),Some(4),Some(5)),1,&corrupt);show(\"offset-clear\",&p,&q,&e,&corrupt,&other);p.set(1,0x77);\n    println!(\"offset-clear-alias {}\",hex(&offset));\n    call(\"nil-summary\",Slice::default(),4);\n    call(\"short-summary\",Slice::literal(vec![1,2,3]),4);\n    call(\"zero-trailer\",Slice::literal(vec![4,5,0,0,0,0]),4);\n    call(\"oversized-trailer\",Slice::literal(vec![0xaa,2,0,0,0]),4);\n    call(\"max-u32-trailer\",Slice::literal(vec![255,255,255,255]),4);\n    call(\"summary-only\",Slice::literal(vec![0x11,0x22,2,0,0,0]),4);\n    let backing=Slice::literal(vec![0x90,0x10,0x20,0x30,0x40,2,0,0,0,0x91,0x92]);\n    let input=backing.view(Some(1),Some(9),Some(11));\n    let(mut p,mut q,e)=invoke(input.clone(),5,&corrupt);show(\"offset-split\",&p,&q,&e,&corrupt,&other);\n    p.set(1,0x77);q.set(0,0x88);\n    println!(\"split-alias {} {} {}\",hex(&backing),hex(&p.view(None,Some(3),None)),hex(&q));\n    p=p.append_values(vec![0x99],|_,_|panic!(\"unexpected growth\"));q=q.append_values(vec![0x66],|_,_|panic!(\"unexpected growth\"));\n    println!(\"split-cap-append p={} q={} backing={} input={}\",desc(&p),desc(&q),hex(&backing),hex(&input));\n    call(\"unknown-clear\",Slice::literal(vec![0x41,0,0,0,0]),0x80);\n    call(\"unknown-summary\",Slice::literal(vec![0xab,0xcd,1,0,0,0]),0x84);\n    call(\"single-byte-summary\",Slice::literal(vec![0xab,0xcd,1,0,0,0]),4);\n    call(\"clear-looking-trailer\",Slice::literal(vec![0xab,0xcd,1,0,0,0]),0);\n}\n"
EXPECTED="same-text-distinct true true\nnil-clear nil p=true,0,0,- q=true,0,0,-\nempty-clear nil p=false,0,0,- q=true,0,0,-\ncap-empty-clear nil p=false,0,4,- q=true,0,0,-\noffset-clear nil p=false,3,4,010203 q=true,0,0,-\noffset-clear-alias 9001770391\nnil-summary corrupt p=true,0,0,- q=true,0,0,-\nshort-summary corrupt p=true,0,0,- q=true,0,0,-\nzero-trailer corrupt p=true,0,0,- q=true,0,0,-\noversized-trailer corrupt p=true,0,0,- q=true,0,0,-\nmax-u32-trailer corrupt p=true,0,0,- q=true,0,0,-\nsummary-only nil p=false,0,6,- q=false,2,6,1122\noffset-split nil p=false,2,10,1020 q=false,2,8,3040\nsplit-alias 9010778840020000009192 107788 8840\nsplit-cap-append p=false,3,10,107799 q=false,3,8,994066 backing=9010779940660000009192 input=1077994066000000\nunknown-clear nil p=false,5,5,4100000000 q=true,0,0,-\nunknown-summary nil p=false,1,6,ab q=false,1,5,cd\nsingle-byte-summary nil p=false,1,6,ab q=false,1,5,cd\nclear-looking-trailer nil p=false,6,6,abcd01000000 q=true,0,0,-\n".encode()

class ProofError(RuntimeError):pass

def need(ok, reason):
    if not ok:
        raise ProofError(reason)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def git_blob(raw):
    return hashlib.sha1(b"blob " + str(len(raw)).encode() + b"\0" + raw).hexdigest()


def physical(path, executable=False):
    path = Path(path)
    need(path.is_absolute() and path.resolve(strict=True) == path and path.is_file() and
         stat.S_ISREG(path.lstat().st_mode), "different physical proof file")
    if executable:
        need(os.access(path, os.X_OK), "missing actual executable tool")
    return path


def digest_file(path, limit=256 * 1024 * 1024):
    path = physical(path)
    size = path.stat().st_size
    need(0 < size <= limit, "unexpected proof file extent")
    h = hashlib.sha256()
    total = 0
    with path.open("rb") as handle:
        while True:
            chunk = handle.read(1 << 20)
            if not chunk:
                break
            total += len(chunk)
            need(total <= size, "proof file changed while reading")
            h.update(chunk)
    need(total == size and path.stat().st_size == size, "different exact proof file size")
    return {"sha256": h.hexdigest(), "bytes": size}


def run(argv, cwd, env, timeout):
    return subprocess.run([str(x) for x in argv], cwd=cwd, env=env,
                          capture_output=True, timeout=timeout, check=False)


def saved(result, root, label):
    (root / (label + ".stdout")).write_bytes(result.stdout)
    (root / (label + ".stderr")).write_bytes(result.stderr)
    return {"status": result.returncode, "stdout_sha256": sha(result.stdout),
            "stderr_sha256": sha(result.stderr), "stdout_bytes": len(result.stdout),
            "stderr_bytes": len(result.stderr)}


def read_artifact(path):
    need(digest_file(path)=={"sha256":ARTIFACT_SHA,"bytes":ARTIFACT_BYTES},"different actual finalized source artifact")
    wanted={"RESULT.json":8<<20,"diagnostics.json":16<<20}
    wanted.update({"fragment-proof/"+name:pin["bytes"] for name,pin in FILE_PINS.items()})
    with zipfile.ZipFile(path,"r") as archive:
        info=archive.infolist()
        names={};total=0
        for item in info:
            name=item.filename;p=PurePosixPath(name)
            need(name and not p.is_absolute() and ".." not in p.parts and "\\" not in name and name not in names and
                 not item.flag_bits&1 and item.file_size>=0,"different finalized artifact member")
            mode=item.external_attr>>16
            need((item.is_dir() and name=="fragment-proof/") or (not item.is_dir() and name in wanted and
                 stat.S_IFMT(mode) in (0,stat.S_IFREG)),"unexpected or nonregular finalized source proof member")
            names[name]=item;total+=item.file_size
            need(total<=32<<20,"different bounded finalized source proof archive")
        need({n for n,r in names.items() if not r.is_dir()}==set(wanted),"different complete source proof inventory")
        out={}
        for name,limit in wanted.items():
            item=names[name]
            need(0<item.file_size<=limit,"missing exact retained source proof extent "+name)
            with archive.open(item) as handle: raw=handle.read(limit+1)
            need(len(raw)==item.file_size,"different actual retained member bytes")
            out[PurePosixPath(name).name]=raw
    return out

def verify_abi(receipt,method,types_rust):
    need(receipt.get("rust_symbol")==ROOT_SYMBOL and receipt.get("rust_sha256")==sha(method) and
         receipt.get("rust_types_sha256")==sha(types_rust) and receipt.get("rust_fragment").encode()==method and
         receipt.get("rust_types").encode()==types_rust,"different exact retained emitted source bytes")
    slice_type="crate::go_memory::Slice<u8>";error_type="crate::go_interface::InterfaceValue"
    error={"go_type":"error","rust_type":error_type}
    need(receipt.get("params")==[{"go_type":"[]byte","rust_type":slice_type},{"go_type":"byte","rust_type":"u8"}] and
         receipt.get("results")==[{"go_type":"[]byte","rust_type":slice_type},{"go_type":"[]byte","rust_type":slice_type},error] and
         receipt.get("caller_error_abi")==error and receipt.get("caller_error_parameter")=="_g_focused_caller_error" and
         receipt.get("startup_authority") is False and receipt.get("application_authority") is False,"different complete retained caller ABI")
    sig=(r"pub fn "+ROOT_SYMBOL+r"\(mut ([A-Za-z_][A-Za-z0-9_]*): "+re.escape(slice_type)+r", mut ([A-Za-z_][A-Za-z0-9_]*): u8, "+
         re.escape(receipt["caller_error_parameter"])+r": "+re.escape(error_type)+r"\) -> "+
         re.escape("("+slice_type+", "+slice_type+", "+error_type+")")+r" \{")
    match=re.fullmatch(sig,method.decode().splitlines()[0])
    need(match is not None and len(set(match.groups()))==2,"different exact retained generated first-line callable ABI")
    record=receipt.get("stock_receiver_rust_record")
    need(record=="Record_11" and types_rust.decode()=="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+record+" {\n}\n",
         "different precise stateless selected endian type asset")
    need(method.count(b"_g_focused_caller_error.clone()")==3 and method.count(b"u32::from_le_bytes(")==1 and method.count(b".view(")==3,
         "different exact emitted caller error/stock read/live descriptor roster")

def abi_controls(receipt,method,types_rust):
    out={}
    first,rest=method.split(b"\n",1)
    for name,old,new in (("flags_width",b": u8,",b": u16,"),("caller_error_type",b"_g_focused_caller_error: crate::go_interface::InterfaceValue",b"_g_focused_caller_error: u8"),
                         ("returned_descriptor_type",b"-> (crate::go_memory::Slice<u8>, crate::go_memory::Slice<u8>,",b"-> (crate::go_memory::Slice<u8>, crate::go_memory::Slice<u32>,")):
        need(first.count(old)==1,"different exact ABI counterfactual input")
        mutant=first.replace(old,new)+b"\n"+rest
        fake=copy.deepcopy(receipt);fake["rust_fragment"]=mutant.decode();fake["rust_sha256"]=sha(mutant)
        try:verify_abi(fake,mutant,types_rust)
        except ProofError as e:
            need(str(e)=="different exact retained generated first-line callable ABI","ABI mutant failed different gate");out[name]=True
        else:raise ProofError("incorrect generated ABI accepted: "+name)
    return out

def expected_sources(rows,repository):
    need(sha(rows["RESULT.json"])==RESULT_SHA and len(rows["diagnostics.json"])==DIAGNOSTICS_BYTES and
         sha(rows["diagnostics.json"])==DIAGNOSTICS_SHA,"different exact retained checked original result or diagnostics")
    prior=json.loads(rows["RESULT.json"]);diag=json.loads(rows["diagnostics.json"])
    need(prior.get("schema")=="rg-retained-original-valuelog-strip-fragment-verification/v1" and
         prior.get("outcome")=="original_summary_trailer_strip_fragment_rendered_no_execution" and
         prior.get("prior_witness_head")=="1af27b2c68678ff18c79113fa772d33de1284e19" and
         prior.get("prior_witness_tree")=="8b1b108503a2e17ef67ca9b340054a5152e876c3" and
         prior.get("source_compiler_reexecuted") is False and prior.get("native_original_executed") is False and
         prior.get("rust_application_built_or_executed") is False and prior.get("ordinary_project_emitted") is False,
         "different retained actual source-only eligibility")
    need(prior.get("receipt_controls")=={name:True for name in ("blocked_parser_inventory","explicit_fragment_flag_false","local_pin_identity",
         "missing_parser_file","refused_parser_digest","wrong_parser_digest","wrong_parser_size")} and
         prior["archive_admission"].get("actual_receipt_controls")=={name:True for name in ("call_signature_not_result",
         "caller_error_place","emitted_scalar_abi","final_view_bounds","missing_actual_parser_row","named_result_slot_order","ordered_guard_targets",
         "wrong_actual_parser_digest")},"different actual retained proof controls")
    actual=prior["archive_admission"]
    local=actual["focused_local_ir"];summary=actual["focused_endian_read_fragment"]
    checked=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    receipt=json.loads(rows["endian-read-fragment.json"])
    need(diag.get("stage")=="source" and diag.get("graph_state")=="not_built" and diag.get("functions")==[] and
         diag.get("override_candidates")==[] and diag["archive_source_admission"].get("diagnostic_local_fragment") is True and
         diag["archive_source_admission"].get("typecheck_started") is False and checked["fragment"].get("endian_read_receipt")==receipt and
         local.get("root")==ORIGINAL_ID and local.get("status")=="local_ir_checked" and
         [local.get(k) for k in ("blocks","instructions","values","places")]==[13,87,62,39] and
         local.get("endian_read")==receipt.get("endian_read") and local.get("startup_expanded") is False and local.get("emission_authority") is False,
         "different retained precise checked source and local IR rejoin")
    decl=receipt["declaration"];original=prior["original"]
    native=NATIVE_FILES["internal/valuelog/isolated.go"].encode()
    start=native.index(b"func stripFrameSummaryTrailerBytes");end=native.index(b"\n\nfunc code",start)
    body=native[start:end]
    need(original["commit"]==PIN and original["tree"]==TREE and original["go_blob"]==ORIGINAL_FILE_BLOB and
         original["go_start"]==decl["go_start"]==3683 and original["go_end"]==decl["go_end"]==4403 and
         decl["id"]==ORIGINAL_ID and decl["declaration_sha256"]==original["declaration_sha256"]==DECL_SHA==sha(body) and
         git_blob(body)==DECL_BLOB and sha(body[body.index(b"{"):])==decl["body_sha256"]==original["body_sha256"] and
         decl["go_sha256"]==original["go_sha256"] and len(body)==720,"different isolated actual original function declaration bytes")
    for name,raw,blob in (("flag",b"FrameFlagHasValuePtrSummary byte = 1 << 2","d784131c37474353a6cc139cd69f2ea9cc4ae40f"),
                          ("error",b'ErrCorrupt         = errors.New("valuelog: corrupt record")',"f07f9e1101d28ba77b9c9e42a8183ef683fb314e"),
                          ("length",b"valuePtrSummaryLenSize    = 4","e5b427bf9fac1f3b9d6c15d79eee870dfa9bf4ef")):
        source=original["physical_package_const_source"] if name=="length" else original["physical_cross_file_globals"][name]
        need(native.count(raw)==1 and git_blob(raw)==blob==source["git_blob"] and sha(raw)==source["sha256"],
             "different exact isolated original flag/length/error declaration bytes")
    root=Path(repository)/SOURCE_DIR
    need(root.is_absolute() and root.resolve(strict=True)==root and root.is_dir(),"missing actual durable source directory")
    need({p.name for p in root.iterdir()}==set(FILE_PINS)|{"PROVENANCE.json"},"different durable generated source roster")
    prov=physical(root/"PROVENANCE.json").read_bytes()
    need(sha(prov)==PROVENANCE_SHA and json.loads(prov)["generated"]["files"]==FILE_PINS,"different durable exact source provenance")
    need(summary["file_hashes"]=={name:pin["sha256"] for name,pin in FILE_PINS.items()} and
         summary.get("status")=="fragment_rendered" and summary.get("startup_authority") is False and summary.get("application_authority") is False,
         "different actual retained complete generated asset roster")
    for name,pin in FILE_PINS.items():
        raw=physical(root/name).read_bytes()
        need(raw==rows[name] and len(raw)==pin["bytes"] and sha(raw)==pin["sha256"] and git_blob(raw)==pin["git_blob"],
             "different durable/original generated asset bytes "+name)
    assets=[{"path":name,"sha256":h} for name,h in RUNTIME_SHA.items()]
    need(receipt["runtime_assets"]==summary["runtime_assets"]==assets and
         receipt["runtime_sources"]==[{"path":name,"sha256":h,"source":rows[name].decode()} for name,h in RUNTIME_SHA.items()],
         "different exact retained embedded runtime sources")
    method=rows["method.rs"];types_rust=rows["go_memory_types.rs"]
    need(sha(method)==METHOD_SHA and sha(types_rust)==TYPES_SHA and sha(rows["endian-read-fragment.json"])==RECEIPT_SHA,
         "different exact retained original code/source manifest")
    verify_abi(receipt,method,types_rust)
    controls=abi_controls(receipt,method,types_rust)
    files={"method.rs":method,"go_memory_types.rs":types_rust,**{name:rows[name] for name in RUNTIME_SHA},"main.rs":RUST_DRIVER.encode()}
    return files,controls

def linker_path(root):
    tools = {}
    private = root / "linker-tools"
    private.mkdir(mode=0o700)
    for name in ("cc", "ld", "as", "gcc", "ar", "nm", "ranlib", "strip", "objcopy"):
        found = shutil.which(name)
        if found is None and name not in ("cc", "ld", "as"):
            continue
        need(found is not None, "missing actual required linker tool: " + name)
        actual = physical(Path(found).resolve(strict=True), executable=True)
        (private / name).symlink_to(actual)
        tools[name] = {"path": str(actual), **digest_file(actual)}
    need(shutil.which("go", path=str(private)) is None and
         all(shutil.which(name, path=str(private)) == str(private / name) for name in ("cc", "ld", "as")),
         "private exact linker PATH is not Go-free")
    return private, tools


def main():
    need(ARTIFACT_ID > 0 and RUN_ID > 0 and ARTIFACT_BYTES > 0 and
         all(re.fullmatch(r"[0-9a-f]{64}",x) for x in (ARTIFACT_SHA,METHOD_SHA,TYPES_SHA,RECEIPT_SHA,RESULT_SHA,DIAGNOSTICS_SHA,*RUNTIME_SHA.values())),"unmeasured draft artifact pins")
    parser = argparse.ArgumentParser()
    parser.add_argument("--artifact", required=True)
    parser.add_argument("--repository", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--rustc", required=True)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    artifact = physical(args.artifact)
    go = physical(args.go, executable=True)
    rustc = physical(args.rustc, executable=True)
    out = Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True) == out.parent and not out.exists(), "proof output not fresh")
    out.mkdir(mode=0o700)
    report = {"schema": "rg-original-trailer-strip-fragment-runtime-continuation/v1",
              "outcome": "incomplete", "artifact_id": ARTIFACT_ID, "artifact_run": RUN_ID,
              "source_proof_head": SOURCE_PROOF_HEAD, "artifact_sha256": ARTIFACT_SHA,
              "original_package_startup_executed": False, "original_application_executed": False,
              "source_compiler_invoked": False}
    try:
        rows = read_artifact(artifact)
        repository=Path(args.repository)
        need(repository.is_absolute() and repository.resolve(strict=True)==repository and repository.is_dir(),"different actual repository root")
        sources, controls=expected_sources(rows,repository)
        report['abi_controls']=controls
        expected=EXPECTED
        native_root=out / 'native-source'
        native_root.mkdir(mode=0o700)
        for name,raw in NATIVE_FILES.items():
            target=native_root / name
            target.parent.mkdir(parents=True,exist_ok=True)
            with target.open('xb') as handle:handle.write(raw.encode())
        report["source_receipts"] = {name: {"sha256": sha(raw), "bytes": len(raw)} for name, raw in sources.items()}
        report["native_source_receipts"]={name:{"sha256":sha(raw.encode()),"bytes":len(raw.encode())} for name,raw in NATIVE_FILES.items()}
        report["prior_result_sha256"] = sha(rows["RESULT.json"])
        report["expected"] = {"rows": 19, "bytes": len(expected), "sha256": sha(expected)}
        for name, raw in sources.items():
            with (out / name).open("xb") as handle:
                handle.write(raw)
        private, linker = linker_path(out)
        report["linker_tools"] = linker
        rust_env = dict(os.environ, PATH=str(private), LC_ALL="C", TZ="UTC")
        need(shutil.which("go", path=rust_env["PATH"]) is None, "Rust path unexpectedly contains Go")
        rust_version = run([rustc, "--version"], out, rust_env, 30)
        report["rust_profile"] = saved(rust_version, out, "rust-version")
        need(rust_version.returncode == 0 and rust_version.stdout.startswith(b"rustc 1.93.1 ") and not rust_version.stderr,
             "different actual pinned Rust toolchain")
        for name in ("home", "gopath", "gocache", "gomodcache", "tmp"):
            (out / name).mkdir(mode=0o700)
        go_env = {"PATH": os.environ["PATH"], "HOME": str(out / "home"), "GOPATH": str(out / "gopath"),
                  "GOCACHE": str(out / "gocache"), "GOMODCACHE": str(out / "gomodcache"),
                  "TMPDIR": str(out / "tmp"), "GOTMPDIR": str(out / "tmp"),
                  "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "",
                  "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
                  "GOTOOLCHAIN": "local", "GOTELEMETRY": "off", "GOPROXY": "off", "GONOPROXY": "none",
                  "GOSUMDB": "off", "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none",
                  "GOINSECURE": "", "LC_ALL": "C", "TZ": "UTC"}
        go_version = run([go, "env", "GOVERSION"], out, go_env, 30)
        report["go_profile"] = saved(go_version, out, "go-version")
        need(go_version.returncode == 0 and go_version.stdout == b"go1.26.3\n" and not go_version.stderr,
             "different actual pinned Go toolchain")
        builds, bins, results = {}, {}, {}
        native_bin = out / "native"
        build = run([go, "build", "-trimpath", "-buildvcs=false", "-o", native_bin, "./cmd/fragment"], native_root, go_env, 180)
        builds["native"] = saved(build, out, "build-native")
        report["builds"] = builds
        need(build.returncode == 0, "isolated exact native method declaration build failed")
        bins["native"] = digest_file(native_bin)
        for label, opt in (("debug", "0"), ("release", "3")):
            binary = out / ("rust-" + label)
            build = run([rustc, "--edition=2021", "-C", "opt-level="+opt, "-C",
                         "linker="+linker["cc"]["path"], "-o", binary, out / "main.rs"], out, rust_env, 180)
            builds[label] = saved(build, out, "build-"+label)
            need(build.returncode == 0, "isolated generated original Rust fragment build failed: "+label)
            bins[label] = digest_file(binary)
        report["binaries"] = bins
        report["runs"] = results
        for label, binary in (("native", native_bin), ("debug", out / "rust-debug"), ("release", out / "rust-release")):
            result = run([binary], out, go_env if label == "native" else rust_env, 60)
            results[label] = saved(result, out, label)
            need(result.returncode == 0 and result.stdout == expected and not result.stderr,
                 "isolated exact original fragment parity differs: "+label)
        for name, raw in sources.items():
            need(physical(out / name).read_bytes() == raw, "isolated source custody changed")
        for name,raw in NATIVE_FILES.items():
            need(physical(native_root / name).read_bytes()==raw.encode(),"isolated native original source changed")
        for label, binary in (("native", native_bin), ("debug", out / "rust-debug"), ("release", out / "rust-release")):
            need(digest_file(binary) == bins[label], "isolated executable custody changed")
        for name, row in linker.items():
            actual = physical(Path(row["path"]), executable=True)
            need((private / name).resolve(strict=True) == actual and digest_file(actual) ==
                 {"sha256": row["sha256"], "bytes": row["bytes"]}, "exact linker custody changed")
        need(digest_file(artifact) == {"sha256": ARTIFACT_SHA, "bytes": ARTIFACT_BYTES},
             "prior finalized artifact custody changed")
        report["rust_build_and_run_go_free_path"] = True
        report["outcome"] = "actual_original_summary_trailer_strip_fragment_isolated_native_rust_parity"
        return 0
    except (ProofError, OSError, ValueError, KeyError, TypeError, subprocess.TimeoutExpired, zipfile.BadZipFile) as error:
        report["outcome"] = "runtime_only_proof_failure"
        report["reason"] = str(error)
        return 1
    finally:
        (out / "RESULT.json").write_text(json.dumps(report, sort_keys=True, indent=2)+"\n")
        print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    sys.exit(main())
