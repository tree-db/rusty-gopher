#!/usr/bin/env python3
"""Retained exact Split -> retained generated Strip native/Rust parity.
No new Rusty Gopher, Go list, original package/application startup or database work.
"""
import argparse
import copy
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import runpy
import shutil
import stat
import subprocess
import sys
import zipfile

SOURCE_HEAD="c6d2d1d3dbe4a37835fe312677cbe91f94c0d443"
SOURCE_TREE="20c80689e89357a48bfbebffc65a7eb70f4e7389"
SOURCE_RUN=52176320952
SOURCE_ARTIFACT=18001893127
SOURCE_BYTES=1599540
SOURCE_SHA="1639499f5feeb3ab2da8349fea863f0fa0ba687bac916fdf71e430ed5e9eca31"
RESULT_SHA="d756382e4a1793000dd65d9d87d5d0a3c14d3ad76291d9aff4b4ad8d3fbbbf74"
DIAGNOSTIC_SHA="dd29aec70f4d52ea5a33bc453e11f9fac65b47d645be8f5c5f7e909ba267aea6"
DIAGNOSTIC_BYTES=10120346
SPLIT_SOURCE_DIR="docs/evidence/treedb-valuelog-summary-split-2026-12-27"
STRIP_HEAD="1a7a5ca6bc6e9fe2b958300f4396c60b812718db"
STRIP_DIR="testdata/typed_ir/treedb_readonly_vlog_generated_strip"
STRIP_HELPER="scripts/verify/qualify-treedb-valuelog-summary-trailer-strip-fragment-runtime.py"
STRIP_HELPER_BLOB="4a27c3c9d0a25b89050dddd73f93b35bd349a7ad"
STRIP_HELPER_SHA="e1be0e6099400e33d1f3ae40fc7de746e072810f78920700e7c73b82eaf85b12"
ORIGINAL_HEAD="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
FILE_PINS=json.loads("{\"split.rs\":{\"bytes\":4561,\"sha256\":\"12fd9e0bb88d02118961d3fd589dfa2bbd193e5e73f7f197d8342f275949833b\",\"git_blob\":\"0fa69f605b30b1b4e8d3278c0c93529626c137dc\"},\"go_root_observation_abi.rs\":{\"bytes\":237,\"sha256\":\"1fda83be3143cbe9f8892e04217d0cbe8dec6b67d6d97bd0e75e182b8ebbe142\",\"git_blob\":\"b658c10e2f94eab3e51c265f0405e1a4d08d33d6\"},\"split-fragment.json\":{\"bytes\":175714,\"sha256\":\"1369674da5ab1529955fcab7ead1b79eb3cc2c2ae5646c60a9d4f58af5725d11\",\"git_blob\":\"554914e8edb7c959b0a22b1c500fa4e12156975f\"},\"go_memory.rs\":{\"bytes\":29410,\"sha256\":\"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523\",\"git_blob\":\"9a2453b43cde07f10468294e8a01f75e20b13665\"},\"go_callable.rs\":{\"bytes\":4908,\"sha256\":\"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90\",\"git_blob\":\"eb70fa53d8757686ca6398009ed34cc52bdaedf8\"},\"go_interface.rs\":{\"bytes\":21738,\"sha256\":\"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a\",\"git_blob\":\"af8651238c34a06ff19e25f8313a81b87d888fc0\"},\"go_interface_std.rs\":{\"bytes\":27581,\"sha256\":\"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5\",\"git_blob\":\"fbbc13def0fa79fd3367a53cf229d666fe9194c7\"},\"go_fmt_scalar.rs\":{\"bytes\":77657,\"sha256\":\"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c\",\"git_blob\":\"aab5f29a7e08f4bcfd2824632f51aba789e54b7f\"}}")
PROVENANCE_SHA="ea0eabcd4549719400bdb4859876d002d1e829a5f7e27e17e953f7b0ed575218"
ROOT="s_1_g_splitFrameSummaryTrailer"
CUT="cut_g_stripFrameSummaryTrailerBytes_e25a218b35a242c3"
SUCCESS="original_summary_split_tuple_private_root_fragment_rendered_no_execution"
GO_DRIVER="func code(err error, other error) string {\n if err==nil{return \"nil\"};if err==ErrCorrupt{return \"corrupt\"};if err==other{return \"other\"};return \"foreign\"\n}\nfunc desc(p []byte) string{\n hex:=fmt.Sprintf(\"%x\",p);if len(p)==0{hex=\"-\"};return fmt.Sprintf(\"%t,%d,%d,%s\",p==nil,len(p),cap(p),hex)\n}\nfunc show(label string,p,q []byte,e,other error){fmt.Printf(\"%s %s p=%s q=%s\\n\",label,code(e,other),desc(p),desc(q))}\nfunc RGRunSplitCases(){\n other:=errors.New(\"valuelog: corrupt record\")\n fmt.Printf(\"same-text-distinct %t %t\\n\",ErrCorrupt.Error()==other.Error(),ErrCorrupt!=other)\n call:=func(label string,b []byte,prefix int,flags byte){p,q,e:=splitFrameSummaryTrailer(b,prefix,flags);show(label,p,q,e,other)}\n call(\"nil-clear\",nil,0,0)\n call(\"nil-guard-low\",nil,-1,0)\n call(\"nil-guard-high\",nil,1,4)\n call(\"empty-clear\",make([]byte,0),0,0)\n capBacking:=[]byte{11,12,13,14};call(\"cap-empty\",capBacking[:0],0,0)\n body:=[]byte{0x90,1,2,3,0x91};input:=body[1:4:5]\n call(\"prefix-at-len\",input,3,0x80)\n call(\"prefix-within-cap-beyond-len\",input,4,0)\n call(\"prefix-low-min\",input,-1<<63,4)\n call(\"prefix-high-max\",input,1<<63-1,4)\n call(\"clear-offset\",input,1,0)\n call(\"summary-after-prefix-short\",[]byte{0xa0,1,2,3},1,4)\n call(\"summary-zero\",[]byte{0xa0,0,0,0,0},1,4)\n call(\"summary-oversized\",[]byte{0xa0,0xaa,2,0,0,0},1,5)\n call(\"summary-max-u32\",[]byte{0xa0,255,255,255,255},1,4)\n call(\"summary-only\",[]byte{0xa0,0x11,0x22,2,0,0,0},1,4)\n call(\"clear-trailer-like\",[]byte{0xa0,0xab,0xcd,1,0,0,0},1,0x80)\n backing:=[]byte{0x90,0xa0,0xa1,0x10,0x20,0x30,0x40,2,0,0,0,0x91,0x92}\n original:=backing[1:11:13]\n p,q,e:=splitFrameSummaryTrailer(original,2,0x84)\n show(\"offset-summary\",p,q,e,other)\n p[0]=0x77;q[1]=0x88;backing[4]=0x55;backing[5]=0x66\n fmt.Printf(\"aliases p=%s q=%s backing=%x original=%s\\n\",desc(p),desc(q),backing,desc(original))\n p=append(p,0x99);q=append(q,0x44)\n fmt.Printf(\"tail-append p=%s q=%s backing=%x original=%s\\n\",desc(p),desc(q),backing,desc(original))\n}\n"
RUST_DRIVER="#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nmod go_memory;\nmod go_memory_types;\nmod go_callable;\nmod go_interface;\nmod go_interface_std;\nmod go_fmt_scalar;\n\nmod method;\nmod split;\nmod go_root_observation_abi;\nuse go_memory::Slice;\nuse go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};\nuse std::rc::Rc;\ntype Marker=Option<Rc<u8>>;\nconst MARKER:TypeInfo=TypeInfo{key:TypeKey(0x52470001),name:\"*valuelog.runtimeMarker\",comparable:true};\nconst ERROR:MethodKey=MethodKey(0x52470002);\nfn marker(value:Marker)->InterfaceValue{\n    BoxBuilder::new(MARKER,value,&[ERROR])\n        .method(ERROR,|_:&Marker,():()|b\"valuelog: corrupt record\".to_vec())\n        .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))\n        .key_validator(|_|Ok::<(),EqualityFault>(())).finish()\n}\nfn code(err:&InterfaceValue,corrupt:&InterfaceValue,other:&InterfaceValue)->&'static str{\n    if err.is_nil(){\"nil\"}else if err.go_equal(corrupt).unwrap(){\"corrupt\"}else if err.go_equal(other).unwrap(){\"other\"}else{\"foreign\"}\n}\nfn hex(s:&Slice<u8>)->String{(0..s.len()).map(|i|format!(\"{:02x}\",s.get(i))).collect::<Vec<_>>().join(\"\")}\nfn desc(s:&Slice<u8>)->String{format!(\"{},{},{},{}\",s.is_nil(),s.len(),s.cap(),if s.len()==0{\"-\".to_string()}else{hex(s)})}\nfn show(label:&str,p:&Slice<u8>,q:&Slice<u8>,err:&InterfaceValue,corrupt:&InterfaceValue,other:&InterfaceValue){\n    println!(\"{} {} p={} q={}\",label,code(err,corrupt,other),desc(p),desc(q));\n}\nuse std::cell::Cell;\nthread_local!{\n static CORRUPT: InterfaceValue=marker(Some(Rc::new(1)));\n static CUT_CALLS: Cell<usize>=Cell::new(0);\n}\ntype Triple=(Slice<u8>,Slice<u8>,InterfaceValue);\ntype StripABI=fn(Slice<u8>,u8,InterfaceValue)->Triple;\nconst STRIP:StripABI=method::s_1_g_stripFrameSummaryTrailerBytes;\nstruct Cut;\nimpl go_root_observation_abi::RootCuts for Cut{\n fn cut_g_stripFrameSummaryTrailerBytes_e25a218b35a242c3(src:Slice<u8>,flags:u8)->Triple{\n   CUT_CALLS.with(|n|n.set(n.get()+1));\n   CORRUPT.with(|e|STRIP(src,flags,e.clone()))\n }\n}\ntype SplitABI=fn(Slice<u8>,i64,u8,InterfaceValue)->Triple;\nconst SPLIT:SplitABI=split::s_1_g_splitFrameSummaryTrailer::<Cut>;\nfn invoke(src:Slice<u8>,prefix:i64,flags:u8,err:&InterfaceValue)->Triple{\n let count=CUT_CALLS.with(Cell::get);\n let expected=if prefix>=0&&prefix<=src.len(){1}else{0};\n let result=SPLIT(src,prefix,flags,err.clone());\n assert_eq!(CUT_CALLS.with(Cell::get),count+expected);\n result\n}\nfn main(){\n let corrupt=CORRUPT.with(|e|e.clone());let other=marker(Some(Rc::new(2)));\n let a=corrupt.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(());\n let b=other.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(());\n println!(\"same-text-distinct {} {}\",a==b,!corrupt.go_equal(&other).unwrap());\n let call=|label:&str,src:Slice<u8>,prefix:i64,flags:u8|{let(p,q,e)=invoke(src,prefix,flags,&corrupt);show(label,&p,&q,&e,&corrupt,&other);};\n call(\"nil-clear\",Slice::default(),0,0);\n call(\"nil-guard-low\",Slice::default(),-1,0);\n call(\"nil-guard-high\",Slice::default(),1,4);\n call(\"empty-clear\",Slice::literal(vec![]),0,0);\n let cap_backing=Slice::literal(vec![11,12,13,14]);call(\"cap-empty\",cap_backing.view(None,Some(0),None),0,0);\n let body=Slice::literal(vec![0x90,1,2,3,0x91]);let input=body.view(Some(1),Some(4),Some(5));\n call(\"prefix-at-len\",input.clone(),3,0x80);\n call(\"prefix-within-cap-beyond-len\",input.clone(),4,0);\n call(\"prefix-low-min\",input.clone(),i64::MIN,4);\n call(\"prefix-high-max\",input.clone(),i64::MAX,4);\n call(\"clear-offset\",input,1,0);\n call(\"summary-after-prefix-short\",Slice::literal(vec![0xa0,1,2,3]),1,4);\n call(\"summary-zero\",Slice::literal(vec![0xa0,0,0,0,0]),1,4);\n call(\"summary-oversized\",Slice::literal(vec![0xa0,0xaa,2,0,0,0]),1,5);\n call(\"summary-max-u32\",Slice::literal(vec![0xa0,255,255,255,255]),1,4);\n call(\"summary-only\",Slice::literal(vec![0xa0,0x11,0x22,2,0,0,0]),1,4);\n call(\"clear-trailer-like\",Slice::literal(vec![0xa0,0xab,0xcd,1,0,0,0]),1,0x80);\n let backing=Slice::literal(vec![0x90,0xa0,0xa1,0x10,0x20,0x30,0x40,2,0,0,0,0x91,0x92]);\n let original=backing.view(Some(1),Some(11),Some(13));\n let (mut p,mut q,e)=invoke(original.clone(),2,0x84,&corrupt);show(\"offset-summary\",&p,&q,&e,&corrupt,&other);\n p.set(0,0x77);q.set(1,0x88);backing.set(4,0x55);backing.set(5,0x66);\n println!(\"aliases p={} q={} backing={} original={}\",desc(&p),desc(&q),hex(&backing),desc(&original));\n p=p.append_values(vec![0x99],|_,_|panic!(\"unexpected growth\"));q=q.append_values(vec![0x44],|_,_|panic!(\"unexpected growth\"));\n println!(\"tail-append p={} q={} backing={} original={}\",desc(&p),desc(&q),hex(&backing),desc(&original));\n assert_eq!(CUT_CALLS.with(Cell::get),12);\n}\n"
EXPECTED="same-text-distinct true true\nnil-clear nil p=true,0,0,- q=true,0,0,-\nnil-guard-low corrupt p=true,0,0,- q=true,0,0,-\nnil-guard-high corrupt p=true,0,0,- q=true,0,0,-\nempty-clear nil p=false,0,0,- q=true,0,0,-\ncap-empty nil p=false,0,4,- q=true,0,0,-\nprefix-at-len nil p=false,0,1,- q=true,0,0,-\nprefix-within-cap-beyond-len corrupt p=true,0,0,- q=true,0,0,-\nprefix-low-min corrupt p=true,0,0,- q=true,0,0,-\nprefix-high-max corrupt p=true,0,0,- q=true,0,0,-\nclear-offset nil p=false,2,3,0203 q=true,0,0,-\nsummary-after-prefix-short corrupt p=true,0,0,- q=true,0,0,-\nsummary-zero corrupt p=true,0,0,- q=true,0,0,-\nsummary-oversized corrupt p=true,0,0,- q=true,0,0,-\nsummary-max-u32 corrupt p=true,0,0,- q=true,0,0,-\nsummary-only nil p=false,0,6,- q=false,2,6,1122\nclear-trailer-like nil p=false,6,6,abcd01000000 q=true,0,0,-\noffset-summary nil p=false,2,10,1020 q=false,2,8,3040\naliases p=false,2,10,7755 q=false,2,8,6688 backing=90a0a177556688020000009192 original=false,10,12,a0a17755668802000000\ntail-append p=false,3,10,775599 q=false,3,8,998844 backing=90a0a177559988440000009192 original=false,10,12,a0a17755998844000000\n".encode()

class ProofError(RuntimeError):pass
def need(ok,reason):
    if not ok:raise ProofError(reason)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(path,executable=False):
    p=Path(path)
    need(p.is_absolute() and p.resolve(strict=True)==p and p.is_file() and not p.is_symlink() and (not executable or os.access(p,os.X_OK)),"different physical input file")
    return p
def git(root,*args):
    r=subprocess.run(["/usr/bin/git","-C",str(root),*args],env=dict(os.environ,GIT_NO_REPLACE_OBJECTS="1"),stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=30,check=False)
    need(r.returncode==0 and not r.stderr,"different authenticated Git query")
    return r.stdout
def tree(root,head,want=None):
    need(root.is_absolute() and root.resolve(strict=True)==root and root.is_dir() and git(root,"rev-parse","HEAD").strip().decode()==head,
         "different exact physical checkout")
    if want is not None:need(git(root,"rev-parse","HEAD^{tree}").strip().decode()==want,"different exact physical checkout tree")
def tracked(root,name,expected):
    raw=physical(root/name).read_bytes()
    need(git(root,"rev-parse","HEAD:"+name).strip().decode()==expected and blob(raw)==expected and
         git(root,"show","HEAD:"+name)==raw,"different exact tracked physical source: "+name)
    return raw
def read_artifact(path):
    raw=physical(path).read_bytes()
    need(len(raw)==SOURCE_BYTES and sha(raw)==SOURCE_SHA,"different finalized exact Split source artifact")
    root={"RESULT.json","profile.stdout","profile.stderr","cache.stdout","cache.stderr","go-list.stdout","go-list.stderr",
          "translate.stdout","translate.stderr","diagnostics.json"}
    expected=root|{"fragment-assets/"+name for name in FILE_PINS}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        infos=z.infolist();names={x.filename for x in infos}
        need(len(infos)==len(names) and {x.filename for x in infos if not x.is_dir()}==expected and
             all(not x.is_dir() or x.filename=="fragment-assets/" for x in infos),"different complete retained source ZIP members")
        result={}
        total=0
        for x in infos:
            if x.is_dir():continue
            need(not (x.flag_bits&1) and stat.S_IFMT(x.external_attr>>16) in (0,stat.S_IFREG) and
                 not PurePosixPath(x.filename).is_absolute() and ".." not in PurePosixPath(x.filename).parts and
                 0<=x.file_size<=64<<20,"different safe bounded retained member")
            total+=x.file_size;need(total<=96<<20,"different retained source archive budget")
            result[x.filename]=z.read(x)
            need(len(result[x.filename])==x.file_size,"different retained member size")
        return result
def verify_split(rows,repository):
    need(sha(rows["RESULT.json"])==RESULT_SHA and len(rows["diagnostics.json"])==DIAGNOSTIC_BYTES and
         sha(rows["diagnostics.json"])==DIAGNOSTIC_SHA,"different exact retained Split result/diagnostics")
    result=json.loads(rows["RESULT.json"]);raw=json.loads(rows["diagnostics.json"])
    need(result.get("schema")=="rg-fresh-original-valuelog-summary-split-root-fragment/v1" and result.get("outcome")==SUCCESS and
         result.get("native_original_executed") is False and result.get("rust_application_built_or_executed") is False and
         raw.get("stage")=="source" and raw.get("graph_state")=="not_built" and raw.get("functions")==[] and raw.get("override_candidates")==[],
         "different actual retained private-only source stage")
    checked=raw["archive_source_admission"]["diagnostic_checked_source"]
    focus=checked["focused_source_calls"];observation=focus["root_observation"]
    summary=result["archive_admission"]["focused_source_calls"]["root_fragment"]
    earlier=result["archive_admission"]["focused_source_calls"]["root_observation"]
    need(all(summary["receipt_controls"].values()) and len(summary["receipt_controls"])==7 and
         all(earlier["receipt_controls"].values()) and earlier["verified_cfg"] is True and
         summary["rust_symbol"]==ROOT and summary["cut"]["rust_name"]==CUT,
         "different actual retained source/physical/ABI authority")
    current=Path(__file__).resolve(strict=True).parent/"qualify-treedb-valuelog-summary-split-root-fragment.py"
    need(blob(current.read_bytes())=="7a9e7381c6a942292f679edf850598c53e7cc2a1","different exact verified definitions-only Split helper")
    helper=runpy.run_path(str(current))
    ns={"need":need,"ProbeError":ProofError}
    helper["checked_cut_owner_and_pin"](ns,checked,focus)
    verified,files=helper["check_fragment"](ns,observation,focus)
    need(files is not None and all(summary.get(k)==v for k,v in verified.items()),"different independently rejoined retained Split receipt")
    d=repository/SPLIT_SOURCE_DIR
    need(d.is_absolute() and d.resolve(strict=True)==d and d.is_dir() and {x.name for x in d.iterdir()}==set(FILE_PINS)|{"PROVENANCE.json"},"different complete durable Split source files")
    provenance=physical(d/"PROVENANCE.json").read_bytes()
    need(sha(provenance)==PROVENANCE_SHA and json.loads(provenance)["generated"]["files"]==FILE_PINS,"different compact source custody provenance")
    for name,p in FILE_PINS.items():
        data=tracked(repository,SPLIT_SOURCE_DIR+"/"+name,p["git_blob"])
        need(data==files[name]==rows["fragment-assets/"+name] and len(data)==p["bytes"] and sha(data)==p["sha256"],
             "different exact durable and retained Split bytes")
    return files,verified
def verify_strip(repository,split):
    tree(repository,STRIP_HEAD)
    helper=tracked(repository,STRIP_HELPER,STRIP_HELPER_BLOB)
    need(sha(helper)==STRIP_HELPER_SHA,"different prior qualified runtime helper")
    old=runpy.run_path(str(repository/STRIP_HELPER))
    provenance=tracked(repository,STRIP_DIR+"/PROVENANCE.json","f124a7929306ec8ff3f4f09ef654ee7109180ced")
    need(sha(provenance)==old["PROVENANCE_SHA"] and json.loads(provenance)["generated"]["files"]==old["FILE_PINS"],
         "different exact prior Strip durable provenance")
    d=repository/STRIP_DIR;files={}
    need(d.resolve(strict=True)==d and d.is_dir() and {x.name for x in d.iterdir()}==set(old["FILE_PINS"])|{"PROVENANCE.json"},
         "different prior complete durable Strip source roster")
    for name,p in old["FILE_PINS"].items():
        raw=tracked(repository,STRIP_DIR+"/"+name,p["git_blob"])
        need(len(raw)==p["bytes"] and sha(raw)==p["sha256"],"different retained Strip generated source")
        files[name]=raw
    receipt=json.loads(files["endian-read-fragment.json"])
    old["verify_abi"](receipt,files["method.rs"],files["go_memory_types.rs"])
    for row in receipt["runtime_sources"]:
        name=row["path"];need(files[name]==split[name]==row["source"].encode() and sha(files[name])==row["sha256"],
             "different exact common runtime ABI asset")
    need({x["path"] for x in receipt["runtime_sources"]}==set(split)-{"split.rs","go_root_observation_abi.rs","split-fragment.json"},
         "different exact common runtime asset roster")
    return files,old
def native_sources(original,split,strip):
    tree(original,ORIGINAL_HEAD,ORIGINAL_TREE)
    vptr=tracked(original,"internal/valuelog/vptr_summary.go","0b2720966b72bc39300b9f573d246348a455c1a4")
    valuelog=tracked(original,"internal/valuelog/valuelog.go","ade8e1a9a0cb91d79bf4bc5b3ed6f0fdba2f59fd")
    need(sha(vptr)=="912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04" and
         sha(valuelog)=="0091f02f4c45db6577f93d2efe62a249450dabe919f48d3cfcb7d17ce8e44552",
         "different exact original source")
    dsplit=vptr[4528:4792];dstrip=vptr[3683:4403]
    for receipt,decl in ((json.loads(split["split-fragment.json"]),dsplit),(json.loads(strip["endian-read-fragment.json"]),dstrip)):
        source=receipt["declaration"]
        need(sha(decl)==source["declaration_sha256"] and sha(decl[decl.index(b"{"):])==source["body_sha256"],
             "different exact original split/strip declaration bytes")
    length=vptr[434:464];flag=valuelog[402:444];error=valuelog[638:698]
    need(length==b"\tvaluePtrSummaryLenSize    = 4" and flag==b"\tFrameFlagHasValuePtrSummary byte = 1 << 2" and
         error==b'\tErrCorrupt         = errors.New("valuelog: corrupt record")',"different exact original constants and singleton source")
    source=b'package valuelog\nimport ("encoding/binary"; "errors"; "fmt")\nconst (\n'+length+b'\n'+flag+b'\n)\nvar (\n'+error+b'\n)\n'+dstrip+b'\n'+dsplit+b'\n'+GO_DRIVER.encode()
    return {"go.mod":b"module treedb.dev\n\ngo 1.26.0\n","cmd/fragment/main.go":b'package main\nimport "treedb.dev/internal/valuelog"\nfunc main(){valuelog.RGRunSplitCases()}\n',
            "internal/valuelog/isolated.go":source}
def verify_depinfo(path,output,sources,externs=()):
    # The compiler is invoked with explicit absolute source and extern
    # paths and canonical crate-name/out-dir output. Authenticate its
    # actual make-style dependency evidence; no extra compile/run.
    raw=physical(path).read_bytes()
    need(0<len(raw)<=256<<10,"different bounded actual Rust dep-info")
    text=raw.decode("utf-8").replace("\\\n"," ")
    source_set={physical(x) for x in sources};extern_set={physical(x) for x in externs}
    output=physical(output);allowed_targets=source_set|extern_set|{path,output}
    def resolve(token):
        need(token and "\\" not in token and not token.startswith("#"),"unregistered Rust dep-info token")
        p=Path(token);p=p if p.is_absolute() else path.parent/p
        return p.resolve(strict=True)
    observed=set();seen_outputs=set();seen_extern=set();first_rule=None
    for line in text.splitlines():
        if not line.strip():continue
        left,sep,right=line.partition(":")
        need(sep==":" and left.strip(),"different actual Rust dep-info row")
        target_tokens=left.split();targets={resolve(x) for x in target_tokens}
        need(len(targets)==len(target_tokens) and targets and targets<=allowed_targets,"different actual Rust dep-info output/source target")
        dep_tokens=right.split();dep={resolve(x) for x in dep_tokens}
        need(len(dep)==len(dep_tokens),"duplicate actual Rust dep-info prerequisite")
        if not dep:
            need(targets<=source_set|extern_set,"unexpected empty actual Rust build target")
            continue
        need(targets<={path,output} and not (targets&seen_outputs) and source_set<=dep<=source_set|extern_set,
             "different exact actual Rust compilation source prerequisites")
        if first_rule is None:first_rule=dep
        need(dep==first_rule,"different actual output/dep-info prerequisite rules")
        observed|=dep;seen_outputs|=targets;seen_extern|=(dep&extern_set)
    need(seen_outputs=={path,output} and source_set<=observed<=source_set|extern_set,
         "missing actual generated crate link/source dep-info")
    return {"bytes":len(raw),"sha256":sha(raw),"target":output.name,
            "sources":sorted(x.name for x in source_set),"externs_seen":sorted(x.name for x in seen_extern),
            "externs_explicit":sorted(x.name for x in extern_set)}

def main():
    parser=argparse.ArgumentParser()
    for name in ("artifact","repository","strip-repository","original-source","go","rustc","out"):parser.add_argument("--"+name,required=True)
    args=parser.parse_args()
    artifact=physical(args.artifact);go=physical(args.go,executable=True);rustc=physical(args.rustc,executable=True)
    repository=Path(args.repository);strip_repo=Path(args.strip_repository);original=Path(args.original_source)
    out=Path(args.out)
    need(repository.is_absolute() and repository.resolve(strict=True)==repository and repository.is_dir() and
         out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists(),"different fresh physical output")
    out.mkdir(mode=0o700)
    report={"schema":"rg-original-summary-split-generated-strip-runtime/v1","outcome":"incomplete","source_artifact":SOURCE_ARTIFACT,"source_run":SOURCE_RUN,
            "source_head":SOURCE_HEAD,"source_tree":SOURCE_TREE,"source_artifact_sha256":SOURCE_SHA,"strip_head":STRIP_HEAD,
            "source_compiler_invoked":False,"original_package_startup_executed":False,"original_application_executed":False,"writer_or_db_executed":False,
            "raw_source_zip_durable":False}
    try:
        rows=read_artifact(artifact)
        split,verified=verify_split(rows,repository)
        strip,old=verify_strip(strip_repo,split)
        native=native_sources(original,split,strip)
        report["split_abi"]={"symbol":verified["rust_symbol"],"cut":verified["cut"]["rust_name"],"params":verified["params"],"results":verified["results"]}
        report["source_files"]=FILE_PINS
        report["strip_abi_controls"]=old["abi_controls"](json.loads(strip["endian-read-fragment.json"]),strip["method.rs"],strip["go_memory_types.rs"])
        report["common_runtime_assets"]={n:{"bytes":len(split[n]),"sha256":sha(split[n])} for n in sorted(set(split)-{"split.rs","go_root_observation_abi.rs","split-fragment.json"})}
        report["native_sources"]={n:{"bytes":len(b),"sha256":sha(b)} for n,b in native.items()}
        code={n:b for n,b in split.items() if n.endswith(".rs")}
        code.update({"method.rs":strip["method.rs"],"go_memory_types.rs":strip["go_memory_types.rs"],"main.rs":RUST_DRIVER.encode()})
        need(len(code)==10,"different complete isolated generated plus caller Rust source roster")
        sources=[]
        for n,b in code.items():
            file=out/n
            with file.open("xb") as f:f.write(b)
            sources.append(file)
        root=out/"native-source";root.mkdir(mode=0o700)
        for n,b in native.items():
            file=root/n;file.parent.mkdir(parents=True,exist_ok=True)
            with file.open("xb") as f:f.write(b)
        run,saved,digest_file,linker_path=(old[n] for n in ("run","saved","digest_file","linker_path"))
        private,linker=linker_path(out);report["linker"]=linker
        rust_env=dict(os.environ,PATH=str(private),LC_ALL="C",TZ="UTC")
        need(shutil.which("go",path=rust_env["PATH"]) is None,"Rust path unexpectedly contains Go")
        version=run([rustc,"--version"],out,rust_env,30)
        report["rust_profile"]=saved(version,out,"rust-version")
        need(version.returncode==0 and version.stdout.startswith(b"rustc 1.93.1 ") and not version.stderr,"different pinned Rust toolchain")
        for n in ("home","gopath","gocache","gomodcache","tmp"):(out/n).mkdir(mode=0o700)
        go_env={"PATH":os.environ["PATH"],"HOME":str(out/"home"),"GOPATH":str(out/"gopath"),"GOCACHE":str(out/"gocache"),
                "GOMODCACHE":str(out/"gomodcache"),"TMPDIR":str(out/"tmp"),"GOTMPDIR":str(out/"tmp"),"GOENV":"off","GOWORK":"off","GOFLAGS":"",
                "GOEXPERIMENT":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOTELEMETRY":"off",
                "GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","LC_ALL":"C","TZ":"UTC"}
        version=run([go,"env","GOVERSION"],out,go_env,30)
        report["go_profile"]=saved(version,out,"go-version")
        need(version.returncode==0 and version.stdout==b"go1.26.3\n" and not version.stderr,"different pinned native Go toolchain")
        report["builds"]={};report["binaries"]={};report["dep_info"]={};report["runs"]={}
        native_bin=out/"native"
        build=run([go,"build","-trimpath","-buildvcs=false","-o",native_bin,"./cmd/fragment"],root,go_env,180)
        report["builds"]["native"]=saved(build,out,"build-native")
        need(build.returncode==0,"isolated exact native Split/Strip build failed")
        bins={"native":native_bin}
        report["binaries"]["native"]=digest_file(native_bin)
        for label,opt in (("debug","0"),("release","3")):
            name="split_"+label;binary=out/name;dep=out/(name+".d")
            build=run([rustc,"--edition=2021","--crate-name",name,"--crate-type","bin","--emit=link,dep-info","--out-dir",out,
                       "-C","opt-level="+opt,"-C","linker="+linker["cc"]["path"],out/"main.rs"],out,rust_env,180)
            report["builds"][label]=saved(build,out,"build-"+label)
            need(build.returncode==0,"isolated exact generated Split/Strip Rust build failed: "+label)
            bins[label]=binary;report["binaries"][label]=digest_file(binary)
            report["dep_info"][label]=verify_depinfo(dep,binary,sources)
        need(EXPECTED.count(b"\n")==20 and len(EXPECTED)==1125 and sha(EXPECTED)=="5e9d800f0b95ce1de48b5dcb356c29471d8c20d57e9643dfbc7f65e6167e5ece",
             "different independent expected transcript")
        report["expected"]={"rows":20,"bytes":len(EXPECTED),"sha256":sha(EXPECTED)}
        for label,binary in bins.items():
            r=run([binary],out,go_env if label=="native" else rust_env,60)
            report["runs"][label]=saved(r,out,label)
            need(r.returncode==0 and r.stdout==EXPECTED and not r.stderr,"different actual exact isolated Split/Strip parity: "+label)
        for n,b in code.items():need(physical(out/n).read_bytes()==b,"different final staged Rust source")
        for n,b in native.items():need(physical(root/n).read_bytes()==b,"different final staged native source")
        for label,binary in bins.items():
            need(digest_file(binary)==report["binaries"][label],"different final binary custody")
            if label!="native":need(verify_depinfo(out/(binary.name+".d"),binary,sources)==report["dep_info"][label],"different final Rust dep-info")
        for name,row in linker.items():
            actual=physical(Path(row["path"]),executable=True)
            need((private/name).resolve(strict=True)==actual and digest_file(actual)=={"sha256":row["sha256"],"bytes":row["bytes"]},"different final linker custody")
        need(read_artifact(artifact)==rows and verify_split(rows,repository)[0]==split and verify_strip(strip_repo,split)[0]==strip and
             native_sources(original,split,strip)==native,"different exact original/retained/durable source custody after execution")
        report["rust_go_free_path"]=True
        report["rust_direct_cut_controls"]={"valid_prefix_calls":12,"invalid_prefix_calls":0,
            "invalid_prefix_cases":5,"checked_on_every_invocation":True}
        report["outcome"]="actual_original_split_to_generated_strip_isolated_native_rust_parity"
        return 0
    except (RuntimeError,OSError,ValueError,KeyError,TypeError,IndexError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        report["outcome"]="runtime_only_proof_failure";report["reason"]=str(exc);return 1
    finally:
        with (out/"RESULT.json").open("x") as f:json.dump(report,f,sort_keys=True,indent=2);f.write("\n")
        print(json.dumps(report,sort_keys=True))

if __name__=="__main__":
    sys.exit(main())
