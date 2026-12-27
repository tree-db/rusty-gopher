#!/usr/bin/env python3
"""Runtime-only continuation of the authenticated original ForEachSubIndexPtr two-method fragment.
No source compiler invocation or original TreeDB package/startup replay.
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

ARTIFACT_ID = 17986290834
RUN_ID = 52133824569
ARTIFACT_BYTES = 1605008
ARTIFACT_SHA = "319af3e4cb5b7f4bade16160b5cdb6e03554b84bc39d59584a6f65dd26b7ed10"
SOURCE_PROOF_HEAD = "c9b3a82af3e62d53586526bcf5f0832bf9abb705"
SOURCE_COMPILER_PARENT = "2c5c1bcb5e14dc6ee8a9a0e35f7be7a0905994ef"
RESULT_SHA = "a955be4d12cf22c4ab914928104b7d8e3683176a38f5c7904893fc2d1adbbfc3"
DIAGNOSTICS_SHA = "7727f038b30e8e9cdf42f232a597fafa22dc3a6f476eff6b1fffcf4112484809"
DIAGNOSTICS_BYTES = 10182978
ROOT_SHA = "f6bc85201d7fb35fb09d1b4ad9de43fbbe302d7f05fe1e159cbfa47af0957740"
CHILD_SHA = "c97238dfd13229e95a3636ed1c81538c97ed836c7b8bc41bad0811d658d06b4b"
TYPES_SHA = "780e4fc28e1332b886ad6b258486a027529275d21a79b45cc107cc34a55fc0a7"
RECEIPT_SHA = "1131343119f3691d6694960ab035d7b621def70ee924f0c53cc4f758ab0af057"
RUNTIME_SHA = {
    "go_memory.rs":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523",
    "go_callable.rs":"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
    "go_interface.rs":"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
    "go_interface_std.rs":"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
    "go_fmt_scalar.rs":"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c",
}
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
ROOT_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.ForEachSubIndexPtr"
CHILD_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.SubIndexPtrs"
PACKAGE_MODULE = "ir_pkg_1_g_valuelog"
ROOT_SYMBOL = "s_1_g_ForEachSubIndexPtr"
CHILD_SYMBOL = "s_6_g_SubIndexPtrs"
ORIGINAL_FILE_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"
PAGE_FILE_BLOB = "fa4c8cffe1867a3d27013114be62233a4c87cce7"
NATIVE_FILES = {
  "go.mod": "module treedb.dev\n\ngo 1.26.0\n",
  "engine/page/ptr.go": "package page\ntype ValuePtr struct {\n\tOffset uint64\n\tLength uint32\n\tFileID uint32\n}\n",
  "cmd/fragment/main.go": "package main\nimport \"treedb.dev/internal/valuelog\"\nfunc main(){valuelog.Run()}\n",
  "internal/valuelog/isolated.go": "package valuelog\nimport (\n \"fmt\"\n \"strings\"\n \"treedb.dev/engine/page\"\n)\ntype LeafFrameValuePtrEntry struct {\n\tSubIndex uint8\n\tPtrs     []page.ValuePtr\n}\ntype LeafFrameValuePtrSummary struct {\n\tK               uint8\n\tDistinctFileIDs []uint32\n\tEntries         []LeafFrameValuePtrEntry\n\tptrArena        []page.ValuePtr\n}\nfunc (s *LeafFrameValuePtrSummary) SubIndexPtrs(subIndex uint8) []page.ValuePtr {\n\tif s == nil || len(s.Entries) == 0 {\n\t\treturn nil\n\t}\n\tlo, hi := 0, len(s.Entries)\n\tfor lo < hi {\n\t\tmid := int(uint(lo+hi) >> 1)\n\t\tif s.Entries[mid].SubIndex < subIndex {\n\t\t\tlo = mid + 1\n\t\t} else {\n\t\t\thi = mid\n\t\t}\n\t}\n\tif lo < len(s.Entries) && s.Entries[lo].SubIndex == subIndex {\n\t\treturn s.Entries[lo].Ptrs\n\t}\n\treturn nil\n}\nfunc (s *LeafFrameValuePtrSummary) ForEachSubIndexPtr(subIndex uint8, fn func(page.ValuePtr) error) error {\n\tfor _, ptr := range s.SubIndexPtrs(subIndex) {\n\t\tif err := fn(ptr); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n\treturn nil\n}\n\ntype runtimeMarker struct { tag uint8 }\nfunc (m *runtimeMarker) Error() string { return \"same text\" }\nfunc code(err error,a,b *runtimeMarker) string {\n if err==nil{return \"nil\"}\n if err==a{return \"a\"}\n if err==b{return \"b\"}\n var typedNil *runtimeMarker\n if err==typedNil{return \"typednil\"}\n return \"other\"\n}\nfunc point(p page.ValuePtr) string {return fmt.Sprintf(\"%d,%d,%d\",p.Offset,p.Length,p.FileID)}\nfunc list(values []page.ValuePtr) string {\n var rows []string\n for _,p:=range values{rows=append(rows,point(p))}\n return strings.Join(rows,\";\")\n}\nfunc printCase(label string,err error,a,b *runtimeMarker,trace []string,s *LeafFrameValuePtrSummary){\n entries,arena:=\"-\",\"-\"\n if s!=nil {\n  if len(s.Entries)>0 { entries=list(s.Entries[0].Ptrs) }\n  arena=list(s.ptrArena)\n }\n fmt.Printf(\"%s %s [%s] owner=[%s] arena=[%s]\\n\",label,code(err,a,b),strings.Join(trace,\";\"),entries,arena)\n}\nfunc storage() *LeafFrameValuePtrSummary {\n arena:=[]page.ValuePtr{{10,1,101},{20,2,102},{30,3,103},{40,4,104},{50,5,105}}\n return &LeafFrameValuePtrSummary{K:9,DistinctFileIDs:[]uint32{101,102,103,104,105},\n  Entries:[]LeafFrameValuePtrEntry{{1,arena[:3:4]},{4,nil},{7,arena[3:3:5]},{9,arena[4:5:5]}},ptrArena:arena}\n}\nfunc Run(){\n a,b:=&runtimeMarker{1},&runtimeMarker{2}\n fmt.Printf(\"same-text-distinct %t %t\\n\",a.Error()==b.Error(),a!=b)\n var s *LeafFrameValuePtrSummary\n printCase(\"nil-receiver\",s.ForEachSubIndexPtr(1,nil),a,b,nil,s)\n s=&LeafFrameValuePtrSummary{}\n printCase(\"nil-entries\",s.ForEachSubIndexPtr(1,nil),a,b,nil,s)\n s=&LeafFrameValuePtrSummary{Entries:[]LeafFrameValuePtrEntry{}}\n printCase(\"empty-entries\",s.ForEachSubIndexPtr(1,nil),a,b,nil,s)\n for _,tc:=range []struct{label string;which uint8}{{\"miss\",3},{\"nil-ptrs\",4},{\"zero-len-ptrs\",7}} {\n  s=storage();printCase(tc.label,s.ForEachSubIndexPtr(tc.which,nil),a,b,nil,s)\n }\n for _,mode:=range []string{\"all\",\"error-first\",\"error-second\",\"typed-nil-second\",\"sampled-old-descriptor\"}{\n  s=storage();var trace []string\n  err:=s.ForEachSubIndexPtr(1,func(ptr page.ValuePtr)error{\n   trace=append(trace,point(ptr))\n   // A callback argument is a value copy; changing it cannot change\n   // the owner. In the descriptor mutation case explicitly write the\n   // old backing and replace the matching Entry.Ptrs descriptor.\n   ptr.Length=9999\n   switch mode {\n   case \"error-first\": return a\n   case \"error-second\":if len(trace)==2{return b}\n   case \"typed-nil-second\":if len(trace)==2{var e *runtimeMarker;return e}\n   case \"sampled-old-descriptor\":\n    if len(trace)==1 {\n     s.ptrArena[1].Offset=2020\n     s.Entries[0].Ptrs=[]page.ValuePtr{{90,99,900}}\n    }\n   }\n   return nil\n  })\n  printCase(mode,err,a,b,trace,s)\n }\n}\n"
}
EXPECTED = "same-text-distinct true true\nnil-receiver nil [] owner=[-] arena=[-]\nnil-entries nil [] owner=[-] arena=[]\nempty-entries nil [] owner=[-] arena=[]\nmiss nil [] owner=[10,1,101;20,2,102;30,3,103] arena=[10,1,101;20,2,102;30,3,103;40,4,104;50,5,105]\nnil-ptrs nil [] owner=[10,1,101;20,2,102;30,3,103] arena=[10,1,101;20,2,102;30,3,103;40,4,104;50,5,105]\nzero-len-ptrs nil [] owner=[10,1,101;20,2,102;30,3,103] arena=[10,1,101;20,2,102;30,3,103;40,4,104;50,5,105]\nall nil [10,1,101;20,2,102;30,3,103] owner=[10,1,101;20,2,102;30,3,103] arena=[10,1,101;20,2,102;30,3,103;40,4,104;50,5,105]\nerror-first a [10,1,101] owner=[10,1,101;20,2,102;30,3,103] arena=[10,1,101;20,2,102;30,3,103;40,4,104;50,5,105]\nerror-second b [10,1,101;20,2,102] owner=[10,1,101;20,2,102;30,3,103] arena=[10,1,101;20,2,102;30,3,103;40,4,104;50,5,105]\ntyped-nil-second typednil [10,1,101;20,2,102] owner=[10,1,101;20,2,102;30,3,103] arena=[10,1,101;20,2,102;30,3,103;40,4,104;50,5,105]\nsampled-old-descriptor nil [10,1,101;2020,2,102;30,3,103] owner=[90,99,900] arena=[10,1,101;2020,2,102;30,3,103;40,4,104;50,5,105]\n".encode()
DECLARATIONS = {
  "type LeafFrameValuePtrEntry struct": {
    "source": "type LeafFrameValuePtrEntry struct {\n\tSubIndex uint8\n\tPtrs     []page.ValuePtr\n}",
    "blob": "8052f697b71ff58a422497527a1e60db8aa74880",
    "start": 746,
    "end": 826
  },
  "type LeafFrameValuePtrSummary struct": {
    "source": "type LeafFrameValuePtrSummary struct {\n\tK               uint8\n\tDistinctFileIDs []uint32\n\tEntries         []LeafFrameValuePtrEntry\n\tptrArena        []page.ValuePtr\n}",
    "blob": "08fc43bfc4add77487b13c62608d814ef02ce4f4",
    "start": 1233,
    "end": 1397
  },
  "func (s *LeafFrameValuePtrSummary) SubIndexPtrs": {
    "source": "func (s *LeafFrameValuePtrSummary) SubIndexPtrs(subIndex uint8) []page.ValuePtr {\n\tif s == nil || len(s.Entries) == 0 {\n\t\treturn nil\n\t}\n\tlo, hi := 0, len(s.Entries)\n\tfor lo < hi {\n\t\tmid := int(uint(lo+hi) >> 1)\n\t\tif s.Entries[mid].SubIndex < subIndex {\n\t\t\tlo = mid + 1\n\t\t} else {\n\t\t\thi = mid\n\t\t}\n\t}\n\tif lo < len(s.Entries) && s.Entries[lo].SubIndex == subIndex {\n\t\treturn s.Entries[lo].Ptrs\n\t}\n\treturn nil\n}",
    "blob": "cd2bb1a6c11f295461708644ff698a3ae9d47da8",
    "start": 2305,
    "end": 2712
  },
  "type ValuePtr struct": {
    "source": "type ValuePtr struct {\n\tOffset uint64\n\tLength uint32\n\tFileID uint32\n}",
    "blob": "739a273e382ebf5999e964f7f2e0895255a6af1b",
    "start": 2137,
    "end": 2206
  },
  "func (s *LeafFrameValuePtrSummary) ForEachSubIndexPtr": {
    "source": "func (s *LeafFrameValuePtrSummary) ForEachSubIndexPtr(subIndex uint8, fn func(page.ValuePtr) error) error {\n\tfor _, ptr := range s.SubIndexPtrs(subIndex) {\n\t\tif err := fn(ptr); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n\treturn nil\n}",
    "blob": "9d2f06a73d9874c46bc042da2b60085484c09cbb",
    "start": 2858,
    "end": 3082
  }
}
RUST_DRIVER = "#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nmod go_memory;\nmod go_memory_types;\nmod go_callable;\nmod go_interface;\nmod go_interface_std;\nmod go_fmt_scalar;\n@EXTRA_MODULES@\nmod @PACKAGE_MODULE@;\nuse go_memory::{Ptr,Slice};\nuse go_callable::Func;\nuse go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};\nuse go_memory_types::{@VALUE_PTR@ as ValuePtr,@ENTRY@ as Entry,@SUMMARY@ as Summary};\nuse std::cell::RefCell;\nuse std::rc::Rc;\ntype Callback=Func<(ValuePtr,),InterfaceValue>;\ntype Marker=Option<Rc<u8>>;\nconst MARKER:TypeInfo=TypeInfo{key:TypeKey(0x52470001),name:\"*valuelog.runtimeMarker\",comparable:true};\nconst ERROR:MethodKey=MethodKey(0x52470002);\nfn marker(value:Marker)->InterfaceValue{\n    BoxBuilder::new(MARKER,value,&[ERROR])\n        .method(ERROR,|_:&Marker,():()|b\"same text\".to_vec())\n        .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))\n        .key_validator(|_|Ok::<(),EqualityFault>(())).finish()\n}\nfn code(err:&InterfaceValue,a:&InterfaceValue,b:&InterfaceValue,typed_nil:&InterfaceValue)->&'static str{\n    if err.is_nil(){\"nil\"}else if err.go_equal(a).unwrap(){\"a\"}else if err.go_equal(b).unwrap(){\"b\"}\n    else if err.go_equal(typed_nil).unwrap(){\"typednil\"}else{\"other\"}\n}\nfn point(p:&ValuePtr)->String{format!(\"{},{},{}\",p.f_0_g_Offset,p.f_1_g_Length,p.f_2_g_FileID)}\nfn list(p:&Slice<ValuePtr>)->String{(0..p.len()).map(|i|point(&p.get(i))).collect::<Vec<_>>().join(\";\")}\nfn show(label:&str,err:&InterfaceValue,a:&InterfaceValue,b:&InterfaceValue,t:&InterfaceValue,trace:&[String],s:&Ptr<Summary>){\n    let (mut entries,mut arena)=(\"-\".to_string(),\"-\".to_string());\n    if !s.is_nil(){\n        let q=s.deref_place().load();\n        if q.f_2_g_Entries.len()>0{entries=list(&q.f_2_g_Entries.get(0).f_1_g_Ptrs);}\n        arena=list(&q.f_3_g_ptrArena);\n    }\n    println!(\"{} {} [{}] owner=[{}] arena=[{}]\",label,code(err,a,b,t),trace.join(\";\"),entries,arena);\n}\nfn ptr(o:u64,n:u32,f:u32)->ValuePtr{ValuePtr{f_0_g_Offset:o,f_1_g_Length:n,f_2_g_FileID:f}}\nfn ent(i:u8,p:Slice<ValuePtr>)->Entry{Entry{f_0_g_SubIndex:i,f_1_g_Ptrs:p}}\nfn storage()->Ptr<Summary>{\n    let arena=Slice::literal(vec![ptr(10,1,101),ptr(20,2,102),ptr(30,3,103),ptr(40,4,104),ptr(50,5,105)]);\n    let entries=Slice::literal(vec![ent(1,arena.view(Some(0),Some(3),Some(4))),ent(4,Slice::default()),\n        ent(7,arena.view(Some(3),Some(3),Some(5))),ent(9,arena.view(Some(4),Some(5),Some(5)))]);\n    Ptr::new(Summary{f_0_g_K:9,f_1_g_DistinctFileIDs:Slice::literal(vec![101,102,103,104,105]),\n        f_2_g_Entries:entries,f_3_g_ptrArena:arena})\n}\nfn invoke(s:Ptr<Summary>,which:u8,f:Callback)->InterfaceValue{@PACKAGE_MODULE@::@ROOT_SYMBOL@(s,which,f)}\nfn main(){\n    let a=marker(Some(Rc::new(1)));let b=marker(Some(Rc::new(2)));let typed_nil=marker(None);\n    let text_a=a.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(());\n    let text_b=b.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(());\n    println!(\"same-text-distinct {} {}\",text_a==text_b,!a.go_equal(&b).unwrap());\n    let s=Ptr::<Summary>::default();show(\"nil-receiver\",&invoke(s.clone(),1,Callback::default()),&a,&b,&typed_nil,&[],&s);\n    let s=Ptr::new(Summary::default());show(\"nil-entries\",&invoke(s.clone(),1,Callback::default()),&a,&b,&typed_nil,&[],&s);\n    let mut q=Summary::default();q.f_2_g_Entries=Slice::literal(vec![]);\n    let s=Ptr::new(q);show(\"empty-entries\",&invoke(s.clone(),1,Callback::default()),&a,&b,&typed_nil,&[],&s);\n    for (label,which) in [(\"miss\",3u8),(\"nil-ptrs\",4),(\"zero-len-ptrs\",7)]{\n        let s=storage();show(label,&invoke(s.clone(),which,Callback::default()),&a,&b,&typed_nil,&[],&s);\n    }\n    for mode in [\"all\",\"error-first\",\"error-second\",\"typed-nil-second\",\"sampled-old-descriptor\"]{\n        let s=storage();let trace=Rc::new(RefCell::new(Vec::<String>::new()));\n        let captured_trace=trace.clone();let captured_s=s.clone();let ca=a.clone();let cb=b.clone();let ct=typed_nil.clone();\n        let f=Callback::new(move |(mut p,)| {\n            let mut t=captured_trace.borrow_mut();t.push(point(&p));let count=t.len();drop(t);\n            p.f_1_g_Length=9999;\n            match mode{\n                \"error-first\"=>return ca.clone(),\n                \"error-second\" if count==2=>return cb.clone(),\n                \"typed-nil-second\" if count==2=>return ct.clone(),\n                \"sampled-old-descriptor\" if count==1=>{\n                    let q=captured_s.deref_place().load();\n                    let mut next=q.f_3_g_ptrArena.get(1);next.f_0_g_Offset=2020;q.f_3_g_ptrArena.set(1,next);\n                    let mut entry=q.f_2_g_Entries.get(0);entry.f_1_g_Ptrs=Slice::literal(vec![ptr(90,99,900)]);\n                    q.f_2_g_Entries.set(0,entry);\n                }\n                _=>{}\n            }\n            InterfaceValue::nil()\n        });\n        let err=invoke(s.clone(),1,f);show(mode,&err,&a,&b,&typed_nil,&trace.borrow(),&s);\n    }\n}\n"


class ProofError(RuntimeError):
    pass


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
    need(digest_file(path)=={"sha256":ARTIFACT_SHA,"bytes":ARTIFACT_BYTES},"different finalized source artifact")
    wanted={"RESULT.json":8<<20,"diagnostics.json":16<<20,"fragment/closure-fragment.json":2<<20,
            "fragment/root.rs":64<<10,"fragment/child.rs":64<<10,"fragment/go_memory_types.rs":64<<10}
    wanted.update({"fragment/"+name:512<<10 for name in RUNTIME_SHA})
    allowed=set(wanted)|{name+"."+ext for name in ("profile","cache","go-list","translate") for ext in ("stdout","stderr")}
    with zipfile.ZipFile(path,"r") as archive:
        info=archive.infolist()
        need(0<len(info)<=64,"different bounded source proof artifact inventory")
        names={};total=0
        for item in info:
            name=item.filename;p=PurePosixPath(name)
            need(name and not p.is_absolute() and ".." not in p.parts and "\\" not in name and
                 name not in names and not item.flag_bits&1 and item.file_size>=0,"different finalized artifact member")
            mode=item.external_attr>>16
            need(item.is_dir() and name=="fragment/" or not item.is_dir() and name in allowed and
                 stat.S_IFMT(mode) in (0,stat.S_IFREG),"unexpected or nonregular finalized proof member")
            total+=item.file_size
            need(total<=128*1024*1024,"different bounded finalized proof archive")
            names[name]=item
        out={}
        for name,limit in wanted.items():
            item=names.get(name)
            need(item is not None and not item.is_dir() and 0<item.file_size<=limit,"missing exact retained source proof file "+name)
            with archive.open(item) as handle: raw=handle.read(limit+1)
            need(len(raw)==item.file_size,"different exact retained proof member extent")
            out[PurePosixPath(name).name]=raw
    return out

def one(rows,reason):
    need(len(rows)==1,reason)
    return rows[0]


def verify_method_abi(receipt,root,child,types):
    recv_name="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
    entry_name="treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    value_name="treedb.dev/engine/page.ValuePtr"
    expected={
        recv_name:("treedb.dev/internal/valuelog",[("K","uint8"),("DistinctFileIDs","[]uint32"),("Entries","[]"+entry_name),("ptrArena","[]"+value_name)]),
        entry_name:("treedb.dev/internal/valuelog",[("SubIndex","uint8"),("Ptrs","[]"+value_name)]),
        value_name:("treedb.dev/engine/page",[("Offset","uint64"),("Length","uint32"),("FileID","uint32")])}
    records=receipt.get("records")
    need(isinstance(records,list) and len(records)==6,"different exact original nominal/underlying record roster")
    named={r.get("go_type"):r for r in records if r.get("go_owner")}
    need(set(named)==set(expected) and sum(bool(r.get("go_owner")) for r in records)==3,
         "different exact named original source record owners")
    def record(name):return "crate::go_memory_types::"+named[name]["rust_name"]
    def rust_type(go_type):
        if go_type.startswith("[]"):return "crate::go_memory::Slice<"+rust_type(go_type[2:])+">"
        if go_type in named:return record(go_type)
        need(go_type in {"uint8","uint32","uint64"},"different exact checked primitive ABI")
        return {"uint8":"u8","uint32":"u32","uint64":"u64"}[go_type]
    complete=[];ids=set();shapes={name:0 for name in expected}
    for row in records:
        typ,name,fields=row.get("type_id"),row.get("rust_name"),row.get("fields")
        need(type(typ) is int and typ>0 and typ not in ids and name=="Record_"+str(typ) and isinstance(fields,list),
             "different exact generated record identity")
        ids.add(typ);shape=[(f.get("go_name"),f.get("go_type")) for f in fields]
        matched=one([key for key,(_,want) in expected.items() if shape==want],"different actual original record field shape")
        shapes[matched]+=1
        if row.get("go_owner"):
            need(row.get("go_type")==matched and row.get("go_owner")==expected[matched][0],"different actual nominal owner")
        else:need(isinstance(row.get("go_type"),str) and row["go_type"].startswith("struct{"),"different underlying record kind")
        decl="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+name+" {\n"
        for ordinal,field in enumerate(fields):
            gn,gt=shape[ordinal]
            need(field.get("ordinal")==ordinal and field.get("rust_name")=="f_"+str(ordinal)+"_g_"+gn and
                 field.get("rust_type")==rust_type(gt),"different independently expected full original field ABI")
            decl+="    pub "+field["rust_name"]+": "+field["rust_type"]+",\n"
        decl+="}\n"
        need(sha(decl.encode())==row.get("rust_sha256"),"different complete reconstructed record hash")
        complete.append(decl+"\n")
    need(all(x==2 for x in shapes.values()) and "".join(complete).encode()==types and
         receipt.get("rust_types")==types.decode() and receipt.get("rust_types_sha256")==sha(types),
         "different entire named/underlying generated type module")
    receiver_type="crate::go_memory::Ptr<"+record(recv_name)+">"
    child_type=rust_type("[]"+value_name)
    callback_type="crate::go_callable::Func<("+record(value_name)+",), crate::go_interface::InterfaceValue>"
    error_type="crate::go_interface::InterfaceValue"
    root_row,child_row=receipt["root_method"],receipt["child_method"]
    recv={"go_type":"*"+recv_name,"rust_type":receiver_type}
    key={"go_type":"uint8","rust_type":"u8"}
    need(root_row.get("receiver")==child_row.get("receiver")==recv and root_row.get("params")==
         [key,{"go_type":"func("+value_name+") error","rust_type":callback_type}] and
         root_row.get("results")==[{"go_type":"error","rust_type":error_type}] and child_row.get("params")==[key] and
         child_row.get("results")==[{"go_type":"[]"+value_name,"rust_type":child_type}],"different exact independent method ABI")
    local=r"mut [A-Za-z_][A-Za-z0-9_]*: "
    for method,raw,symbol,args,result in ((root_row,root,ROOT_SYMBOL,[receiver_type,"u8",callback_type],error_type),
                                         (child_row,child,CHILD_SYMBOL,[receiver_type,"u8"],child_type)):
        need(method.get("rust_symbol")==symbol and method.get("rust_fragment")==raw.decode() and
             method.get("rust_sha256")==sha(raw),"different actual method source receipt")
        signature=r"pub fn "+re.escape(symbol)+r"\("+r", ".join(local+re.escape(arg) for arg in args)+r"\) -> "+re.escape(result)+r" \{"
        need(re.fullmatch(signature,raw.decode().splitlines()[0]) is not None,
             "different independently expected full actual emitted Rust method signature")
    need(("crate::"+PACKAGE_MODULE+"::"+CHILD_SYMBOL+"(").encode() in root and root.count(b".call_or(")==2 and
         b".is_nil()" in root and b"crate::go_callable::" not in child and b"crate::go_interface::" not in child,
         "different exact actual generated method and callback forwarding text")
    return {name:named[name]["rust_name"] for name in expected}


def abi_controls(receipt,root,child,types):
    def refused(r,a,b,c):
        try:verify_method_abi(r,a,b,c)
        except ProofError:return True
        raise ProofError("self-consistent counterfeit original closure ABI accepted")
    wrong=copy.deepcopy(receipt)
    old=wrong["root_method"]["params"][1]["rust_type"]
    new=old.replace("crate::go_memory_types::","bogus::",1)
    raw=root.replace(old.encode(),new.encode(),1)
    need(raw!=root,"missing exact callback ABI source control")
    wrong["root_method"]["params"][1]["rust_type"]=new
    wrong["root_method"]["rust_fragment"]=raw.decode();wrong["root_method"]["rust_sha256"]=sha(raw)
    callback=refused(wrong,raw,child,types)
    wrong=copy.deepcopy(receipt)
    first=child.decode().splitlines()[0]
    changed=first.replace(": u8",": u16",1)
    need(changed!=first,"missing exact child formal width control")
    raw=child.decode().replace(first,changed,1).encode()
    wrong["child_method"]["params"][0]["rust_type"]="u16"
    wrong["child_method"]["rust_fragment"]=raw.decode();wrong["child_method"]["rust_sha256"]=sha(raw)
    width=refused(wrong,root,raw,types)
    wrong=copy.deepcopy(receipt)
    first=root.decode().splitlines()[0]
    changed=first.rsplit(" -> ",1)[0]+" -> bool {"
    raw=root.decode().replace(first,changed,1).encode();need(raw!=root,"missing exact root error ABI control")
    wrong["root_method"]["results"][0]["rust_type"]="bool"
    wrong["root_method"]["rust_fragment"]=raw.decode();wrong["root_method"]["rust_sha256"]=sha(raw)
    error=refused(wrong,raw,child,types)
    wrong=copy.deepcopy(receipt)
    value=one([r for r in wrong["records"] if r.get("go_type")=="treedb.dev/engine/page.ValuePtr" and r.get("go_owner")],"missing exact named ptr record control")
    field=one([f for f in value["fields"] if f.get("go_name")=="Length"],"missing exact Length field")
    start=types.decode().index("pub struct "+value["rust_name"]+" {")
    end=types.decode().index("}\n",start)+2
    record_start=types.decode().rfind("#[allow(non_camel_case_types)]",0,start)
    old_record=types.decode()[record_start:end]
    changed_record=old_record.replace("f_1_g_Length: u32","f_1_g_Length: u64",1)
    need(changed_record!=old_record,"missing exact field ABI counterfeit")
    field["rust_type"]="u64";value["rust_sha256"]=sha(changed_record.encode())
    changed_types=types.decode().replace(old_record,changed_record,1).encode()
    wrong["rust_types"]=changed_types.decode();wrong["rust_types_sha256"]=sha(changed_types)
    field_control=refused(wrong,root,child,changed_types)
    return {"callback_type":callback,"child_key_width":width,"root_error_result":error,"nominal_field_type":field_control}


def expected_sources(rows):
    need(sha(rows["RESULT.json"])==RESULT_SHA and sha(rows["diagnostics.json"])==DIAGNOSTICS_SHA and
         len(rows["diagnostics.json"])==DIAGNOSTICS_BYTES and sha(rows["closure-fragment.json"])==RECEIPT_SHA,
         "different exact prior finalized source and receipt hashes")
    prior=json.loads(rows["RESULT.json"]);diagnostic=json.loads(rows["diagnostics.json"]);receipt=json.loads(rows["closure-fragment.json"])
    need(prior.get("schema")=="rg-fresh-original-valuelog-foreach-two-method-fragment/v1" and prior.get("compiler_parent")==SOURCE_COMPILER_PARENT and
         prior.get("outcome")=="original_foreach_two_method_fragment_rendered_no_execution" and prior.get("compiler_stage")=="source" and
         prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False and
         prior.get("ordinary_project_emitted") is False and prior.get("translation_attempted") is True and
         prior.get("diagnostics_sha256")==DIAGNOSTICS_SHA and prior.get("diagnostics_bytes")==DIAGNOSTICS_BYTES,
         "different actual measured source-only two-method result")
    need(prior.get("receipt_controls")=={"local_pin_identity":True},"different independently selected local source control")
    original=prior["original"]
    need(original.get("commit")==PIN and original.get("tree")==TREE and original.get("go_file")=="internal/valuelog/vptr_summary.go" and
         original.get("go_blob")==ORIGINAL_FILE_BLOB and original.get("go_sha256")=="912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04",
         "different exact selected original physical source")
    root_decl=DECLARATIONS["func (s *LeafFrameValuePtrSummary) ForEachSubIndexPtr"]
    child_decl=DECLARATIONS["func (s *LeafFrameValuePtrSummary) SubIndexPtrs"]
    for decl,received in ((root_decl,original),(child_decl,original["subindex"])):
        src=decl["source"].encode()
        need(received.get("go_start")==decl["start"] and received.get("go_end")==decl["end"] and
             received.get("declaration_sha256")==sha(src) and received.get("body_sha256")==sha(src[src.index(b"{"):]),
             "different actual original root/child body hash")
    expected_nominals=[]
    for name,row in DECLARATIONS.items():
        src=row["source"].encode()
        need(git_blob(src)==row["blob"],"different independently pinned original declaration bytes")
        path="engine/page/ptr.go" if name=="type ValuePtr struct" else "internal/valuelog/isolated.go"
        need(NATIVE_FILES[path].encode().count(src)==1,"missing exact isolated native source declaration")
        if name.startswith("type "):
            page=name=="type ValuePtr struct";go_name=name.split(" ")[1]
            expected_nominals.append({"go_type":("treedb.dev/engine/page." if page else "treedb.dev/internal/valuelog.")+go_name,
                "go_file":"engine/page/page.go" if page else "internal/valuelog/vptr_summary.go",
                "go_start":row["start"],"go_end":row["end"],"declaration_git_blob":row["blob"],"declaration_sha256":sha(src),
                "file_git_blob":PAGE_FILE_BLOB if page else ORIGINAL_FILE_BLOB})
    need(original.get("nominal_type_sources")==expected_nominals,"different exact pinned original full nominal declaration roster")
    selected=prior["selection"]["local_source_pins"]
    need(selected.get("internal/valuelog/vptr_summary.go")==original["go_sha256"] and isinstance(selected.get("engine/page/page.go"),str) and
         len(selected["engine/page/page.go"])==64 and prior["selection"].get("package_count")==209 and
         prior["selection"].get("external_module_count")==11 and prior["selection"].get("external_package_rows")==48 and
         prior.get("selected_local_tree")=={"roster_sha256":"d31c1fa2f251fb519a2d16b8e5587c1ee1b94df38e6c5067e1a6700708db6469",
           "selected_local_files":316,"tracked_files":315,"tracked_source_bytes":4334205},
         "different exact measured selected pinned original source roster")
    admission=prior["archive_admission"];local=admission["focused_local_ir"];summary=admission["focused_closure_fragment"]
    need(admission.get("diagnostic_roster_complete") is True and admission.get("diagnostic_typechecked_packages")==74 and
         admission.get("diagnostic_checked_declarations")==10538 and admission.get("typecheck_started") is False and admission.get("preflight_refused") is True and
         admission.get("package_status_counts")=={"refused":40,"source_preflight_checked":34} and
         admission.get("module_status_counts")=={"manifest_authenticated":11} and
         isinstance(admission.get("actual_receipt_controls"),dict) and len(admission["actual_receipt_controls"])==18 and
         all(v is True for v in admission["actual_receipt_controls"].values()),"different exact measured source/IR controls")
    need(local.get("status")=="local_method_closure_checked" and local.get("checked") is True and local.get("root")==ROOT_ID and
         local.get("dynamic_target_resolved") is False and local.get("startup_expanded") is False and local.get("emission_authority") is False and
         len(local.get("bodies") or [])==2,"different actual checked local closure")
    for body,decl,identity,extent in zip(local["bodies"],(root_decl,child_decl),(ROOT_ID,CHILD_ID),((7,17,15,8,1,1),(20,68,52,46,6,2))):
        need(body["declaration"]["id"]==identity and body["declaration"]["go_start"]==decl["start"] and body["declaration"]["go_end"]==decl["end"] and
             body["declaration"]["declaration_sha256"]==sha(decl["source"].encode()) and
             tuple(body[k] for k in ("blocks","instructions","values","places","symbol","instance"))==extent,
             "different exact measured root/child physical IR extent")
    need(local["static_call"]["target_instance"]==2 and local["static_call"]["target_symbol"]==6 and local["static_call"]["result"]==4 and
         local["range"]["descriptor"]==4 and local["range"]["state"]==5 and local["dynamic_call"]["dynamic"] is True and
         local["dynamic_call"]["formal_symbol"]==4 and local["dynamic_call"]["result"]==11 and local["error"]["callback_result"]==11 and
         local["error"]["error_return_value"]==14 and local["error"]["nil_return_value"]==15 and
         local["child_source_alias"]["descriptor_value"]==51 and local["child_source_alias"]["return_block"]==18,
         "different exact measured callback/sampled-range/error/child alias joins")
    need(diagnostic.get("stage")=="source" and diagnostic.get("graph_state")=="not_built" and diagnostic.get("functions")==[] and
         diagnostic.get("override_candidates")==[] and not diagnostic.get("emission") and
         diagnostic["archive_source_admission"].get("typecheck_started") is False,"different ordinary source-stage non-admission")
    actual=diagnostic["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    need(actual["fragment"].get("status")=="fragment_rendered" and actual["fragment"].get("closure_receipt")==receipt and
         actual["method_closure"]["child_source_proof"]["returned_receiver_descriptors"][0]==receipt.get("returned_child_receiver_descriptor")==local["child_source_alias"],
         "different exact checked raw receipt / descriptor custody")
    need(receipt.get("schema")=="go2rust-focused-local-two-method-fragment/v1" and receipt.get("package_module")==PACKAGE_MODULE and
         receipt.get("caller_owned_callback_abi") is True and all(receipt.get(k) is False for k in
         ("dynamic_target_resolved","nil_callback_execution_qualified","startup_authority","application_authority")),
         "different explicit caller-owned private fragment authority")
    need(receipt["root_method"]["declaration"]==local["bodies"][0]["declaration"] and
         receipt["child_method"]["declaration"]==local["bodies"][1]["declaration"],
         "different exact emitted source declaration ownership")
    root,child,types=rows["root.rs"],rows["child.rs"],rows["go_memory_types.rs"]
    fragment_hashes={"root.rs":ROOT_SHA,"child.rs":CHILD_SHA,"go_memory_types.rs":TYPES_SHA,
                     "closure-fragment.json":RECEIPT_SHA,**RUNTIME_SHA}
    need(summary.get("status")=="fragment_rendered" and summary.get("file_hashes")==fragment_hashes and
         set(rows)==set(fragment_hashes)|{"RESULT.json","diagnostics.json"} and all(sha(rows[n])==v for n,v in fragment_hashes.items()),
         "different exact retained complete fragment asset hashes")
    assets=[{"path":name,"sha256":digest} for name,digest in RUNTIME_SHA.items()]
    need(receipt.get("runtime_assets")==summary.get("runtime_assets")==assets and
         receipt.get("runtime_sources")==[{"path":name,"sha256":digest,"source":rows[name].decode()} for name,digest in RUNTIME_SHA.items()],
         "different exact embedded runtime source and artifact custody")
    # The actual retained assets were separately verified against compiler
    # source and pinned stock toolchain in the source-only runner. No
    # source compiler or formatter semantic replay in this continuation.
    need([x.get("path") for x in summary["runtime_source_custody"]]==list(RUNTIME_SHA),
         "different actual source-runtime custody roster")
    embedded={"go_memory.rs":("internal/compiler/runtime/go_memory.rs","9a2453b43cde07f10468294e8a01f75e20b13665"),
              "go_callable.rs":("internal/compiler/runtime/typed_ir_callable.rs","eb70fa53d8757686ca6398009ed34cc52bdaedf8"),
              "go_interface.rs":("internal/compiler/runtime/go_interface.rs","af8651238c34a06ff19e25f8313a81b87d888fc0"),
              "go_interface_std.rs":("internal/compiler/runtime/go_interface_std.rs","fbbc13def0fa79fd3367a53cf229d666fe9194c7")}
    for row in summary["runtime_source_custody"]:
        name=row["path"]
        if name in embedded:
            source,blob=embedded[name]
            need(row.get("source_path")==source and row.get("source_git_blob")==blob==git_blob(rows[name]),
                 "different exact retained embedded compiler runtime source")
        else:
            need(name=="go_fmt_scalar.rs" and row.get("dragonbox_rows")==696 and row.get("print_range_rows")==711 and
                 row.get("scalar_git_blob")=="5409b8939565a69a8082a9e17c1c7608a60911fe" and
                 row.get("float_git_blob")=="a954b4f2ab71bb0a29a9c8d6d1a2de5281343871" and
                 row.get("print_range_scope")=="materialized ordered ranges and exact receipt digest; not independent IsPrint semantic equality",
                 "different retained materialized runtime source custody")
    names=verify_method_abi(receipt,root,child,types)
    controls=abi_controls(receipt,root,child,types)
    files={"root.rs":root,"child.rs":child,"go_memory_types.rs":types,**{name:rows[name] for name in RUNTIME_SHA}}
    files[PACKAGE_MODULE+".rs"]=b'include!("root.rs");\ninclude!("child.rs");\n'
    driver=RUST_DRIVER
    for mark,value in {"@EXTRA_MODULES@":"","@PACKAGE_MODULE@":PACKAGE_MODULE,"@ROOT_SYMBOL@":ROOT_SYMBOL,
                       "@VALUE_PTR@":names["treedb.dev/engine/page.ValuePtr"],"@ENTRY@":names["treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"],
                       "@SUMMARY@":names["treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"]}.items():
        need(mark in driver,"missing exact isolated caller ABI substitution");driver=driver.replace(mark,value)
    need("@" not in driver,"unexpected unresolved caller ABI substitution")
    files["main.rs"]=driver.encode()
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
         all(re.fullmatch(r"[0-9a-f]{64}",x) for x in (ARTIFACT_SHA,ROOT_SHA,CHILD_SHA,TYPES_SHA,RECEIPT_SHA,RESULT_SHA,DIAGNOSTICS_SHA,*RUNTIME_SHA.values())),"unmeasured draft artifact pins")
    parser = argparse.ArgumentParser()
    parser.add_argument("--artifact", required=True)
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
    report = {"schema": "rg-original-foreach-two-method-fragment-runtime-continuation/v1",
              "outcome": "incomplete", "artifact_id": ARTIFACT_ID, "artifact_run": RUN_ID,
              "source_proof_head": SOURCE_PROOF_HEAD, "artifact_sha256": ARTIFACT_SHA,
              "original_package_startup_executed": False, "original_application_executed": False,
              "source_compiler_invoked": False}
    try:
        rows = read_artifact(artifact)
        sources, controls=expected_sources(rows)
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
        report["expected"] = {"rows": 12, "bytes": len(expected), "sha256": sha(expected)}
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
        report["outcome"] = "actual_original_foreach_two_method_fragment_isolated_native_rust_parity"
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
