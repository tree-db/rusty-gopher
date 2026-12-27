#!/usr/bin/env python3
"""Runtime-only continuation of the authenticated original summary trailer append byte/endian fragment.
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

ARTIFACT_ID=17986748881
RUN_ID=52136728924
ARTIFACT_BYTES=1459876
ARTIFACT_SHA="e1bb727883597d4547c6fe4e0d2a9867021f4142f358765323960fd739bf6f1a"
SOURCE_PROOF_HEAD="4aef21e787b452402d3b03b68cba2fc82c753d8b"
SOURCE_COMPILER_PARENT="08f9ff4f7903c39a3da463b9c3471d1205ec5fea"
RESULT_SHA="b8e061e4a4c42ae7362026d3be91c33d02bc7bc01a002049347758a9cd64c8a2"
DIAGNOSTICS_SHA="78c9bb5a229da28562409f92d916bfa6ffdcb45f8aea7994e9899785474c9ed9"
DIAGNOSTICS_BYTES=9926876
FRAGMENT_FILES={
  "fragment.json": {
    "bytes": 7979,
    "sha256": "799c135bc7a12c62011cecdd11bf32e90c904460a01481eeedf520c9a6c8e36b"
  },
  "fragment.rs": {
    "bytes": 4224,
    "sha256": "243130b6a69be95fb2e09070ff11f909625ec47a783acf1e4278b3bd03ee0203"
  },
  "go_callable.rs": {
    "bytes": 4908,
    "sha256": "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"
  },
  "go_memory.rs": {
    "bytes": 29410,
    "sha256": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
  },
  "go_memory_types.rs": {
    "bytes": 82,
    "sha256": "21129214c89bf1b2838b6ef1594bc8cf811db21cd74019c5f24bc2da94f3477e"
  },
  "heap-profile.json": {
    "bytes": 850,
    "sha256": "f58518d4f11c8faade3aeb6788e9462f19a6c48799ca4206756e9efb924472c6"
  },
  "original.go": {
    "bytes": 17624,
    "sha256": "912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04"
  }
}
STOCK_SHA={
  "binary.go": "fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
  "native_endian_big.go": "cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8",
  "native_endian_little.go": "b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f",
  "varint.go": "8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726"
}
HEAP_SHA={
  "cmd/compile/internal/base/flag.go": "796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73",
  "cmd/compile/internal/ssagen/ssa.go": "d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe",
  "internal/runtime/gc/malloc.go": "889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c",
  "internal/runtime/gc/sizeclasses.go": "7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c",
  "runtime/malloc.go": "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
  "runtime/msize.go": "0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd",
  "runtime/slice.go": "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0"
}
HEAP_MODE="go1.26.3-linux-amd64-v1-heap"
HEAP_FLAG="-gcflags=all=-d=variablemakethreshold=0"
PIN="2981ed978647a4c197912596e2581eec663cd9fd"
TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ORIGINAL_BLOB="0b2720966b72bc39300b9f573d246348a455c1a4"
DECL_BLOB="83cf81fc9c9bf638a58c6acd507a88922797c214"
CONST_BLOB="e5b427bf9fac1f3b9d6c15d79eee870dfa9bf4ef"
ROOT_ID="go.func/v1:treedb.dev/internal/valuelog#appendFrameSummaryTrailerBytes"
ROOT_SYMBOL="s_1_g_appendFrameSummaryTrailerBytes"
RECORD="Record_10"
NATIVE_FILES={
  "go.mod": "module treedb.dev\n\ngo 1.26.0\n",
  "main.go": "package main\nimport (\"encoding/binary\";\"fmt\")\nconst valuePtrSummaryLenSize    = 4\nfunc appendFrameSummaryTrailerBytes(dst, trailer []byte) []byte {\n\tif len(trailer) == 0 {\n\t\treturn dst\n\t}\n\tdst = append(dst, trailer...)\n\tvar lenBuf [valuePtrSummaryLenSize]byte\n\tbinary.LittleEndian.PutUint32(lenBuf[:], uint32(len(trailer)))\n\treturn append(dst, lenBuf[:]...)\n}\ntype setup struct { dst,tail,arena,tArena []byte }\nfunc cases(id int) setup {\n  switch id {\n  case 0: return setup{}\n  case 1: a:=make([]byte,0,0);return setup{dst:a,tail:make([]byte,0,0),arena:a}\n  case 2: a:=[]byte{1,2,3,4,5,6,7,8};return setup{dst:a[1:3:8],tail:nil,arena:a}\n  case 3: a:=[]byte{1,2,3,4,5,6,7,8}; t:=[]byte{9};return setup{dst:a[1:3:8],tail:t,arena:a,tArena:t}\n  case 4: a:=[]byte{1,2,3,4}; t:=[]byte{9};return setup{dst:a[0:3:4],tail:t,arena:a,tArena:t}\n  case 5: a:=[]byte{1,2,3,4}; t:=[]byte{9,10};return setup{dst:a[0:3:4],tail:t,arena:a,tArena:t}\n  case 6: t:=[]byte{9};return setup{tail:t,tArena:t}\n  case 7: a:=[]byte{1,2,3,4,5,6,7,8,9,10,11,12};return setup{dst:a[1:4:12],tail:a[3:7:12],arena:a,tArena:a}\n  case 8: a:=[]byte{1,2,3,4,5,6,7,8,9,10,11,12};return setup{dst:a[1:4:5],tail:a[3:7:12],arena:a,tArena:a}\n  case 9: a:=[]byte{1,2,3,4,5,6,7,8,9,10,11,12};return setup{dst:a[2:5:12],tail:a[0:3:12],arena:a,tArena:a}\n  case 10: t:=make([]byte,300);for i:=range t { t[i]=byte(i*19+3) };return setup{tail:t,tArena:t}\n  case 11: a:=make([]byte,0,8); t:=[]byte{7,6,5,4}; return setup{dst:a,tail:t,arena:a[:cap(a)],tArena:t}\n  case 12: a:=[]byte{1,2,3,4,5,6,7,8,9,10,11,12};return setup{dst:a[1:3:12],tail:a[4:8:12],arena:a,tArena:a}\n  case 13: a:=[]byte{1,2,3,4}; t:=make([]byte,0,0);return setup{dst:a[0:2:4],tail:t,arena:a,tArena:t}\n  default: panic(\"unknown case\")\n  }\n}\nfunc bytes(s []byte) string {if s==nil{return \"nil\"}; if len(s)==0{return \"empty\"};return fmt.Sprintf(\"%x\",s)}\nfunc desc(s []byte) string {return fmt.Sprintf(\"%t,%d,%d,%s\",s==nil,len(s),cap(s),bytes(s))}\nfunc main(){\n for id:=0;id<14;id++ {\n  c:=cases(id); out:=appendFrameSummaryTrailerBytes(c.dst,c.tail)\n  before:=desc(out); beforeA:=desc(c.arena);beforeT:=desc(c.tArena)\n  if cap(out)>0 {out[:cap(out)][0]=0xe1}\n  afterA:=desc(c.arena);afterT:=desc(c.tArena)\n  if len(c.arena)>0 {c.arena[len(c.arena)-1]=0xe2}\n  fmt.Printf(\"%d|%s|%s|%s|%s|%s|%s|%s\\n\",id,before,beforeA,beforeT,afterA,afterT,desc(out),bytes(out[:cap(out)]))\n }\n}\n"
}
EXPECTED="0|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|true,0,0,nil|nil\n1|false,0,0,empty|false,0,0,empty|true,0,0,nil|false,0,0,empty|true,0,0,nil|false,0,0,empty|empty\n2|false,2,7,0203|false,8,8,0102030405060708|true,0,0,nil|false,8,8,01e1030405060708|true,0,0,nil|false,2,7,e103|e10304050607e2\n3|false,7,7,02030901000000|false,8,8,0102030901000000|false,1,1,09|false,8,8,01e1030901000000|false,1,1,09|false,7,7,e10309010000e2|e10309010000e2\n4|false,8,8,0102030901000000|false,4,4,01020309|false,1,1,09|false,4,4,01020309|false,1,1,09|false,8,8,e102030901000000|e102030901000000\n5|false,9,16,010203090a02000000|false,4,4,01020304|false,2,2,090a|false,4,4,01020304|false,2,2,090a|false,9,16,e10203090a02000000|e10203090a0200000000000000000000\n6|false,5,8,0901000000|true,0,0,nil|false,1,1,09|true,0,0,nil|false,1,1,09|false,5,8,e101000000|e101000000000000\n7|false,11,11,0203040405060704000000|false,12,12,010203040405060704000000|false,12,12,010203040405060704000000|false,12,12,01e103040405060704000000|false,12,12,01e103040405060704000000|false,11,11,e1030404050607040000e2|e1030404050607040000e2\n8|false,11,16,0203040405060704000000|false,12,12,0102030405060708090a0b0c|false,12,12,0102030405060708090a0b0c|false,12,12,0102030405060708090a0b0c|false,12,12,0102030405060708090a0b0c|false,11,16,e103040405060704000000|e1030404050607040000000000000000\n9|false,10,10,03040501020303000000|false,12,12,010203040501020303000000|false,12,12,010203040501020303000000|false,12,12,0102e1040501020303000000|false,12,12,0102e1040501020303000000|false,10,10,e10405010203030000e2|e10405010203030000e2\n10|false,304,320,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e21342c010000|true,0,0,nil|false,300,300,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134|true,0,0,nil|false,300,300,0316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134|false,304,320,e116293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e21342c010000|e116293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e2134475a6d8093a6b9ccdff205182b3e5164778a9db0c3d6e9fc0f2235485b6e8194a7bacde0f306192c3f5265788b9eb1c4d7eafd102336495c6f8295a8bbcee1f4071a2d405366798c9fb2c5d8ebfe1124374a5d708396a9bccfe2f5081b2e4154677a8da0b3c6d9ecff1225384b5e718497aabdd0e3f6091c2f4255687b8ea1b4c7daed001326394c5f728598abbed1e4f70a1d304356697c8fa2b5c8dbee0114273a4d60738699acbfd2e5f80b1e3144576a7d90a3b6c9dcef0215283b4e6174879aadc0d3e6f90c1f3245586b7e91a4b7caddf00316293c4f6275889baec1d4e7fa0d203346596c7f92a5b8cbdef104172a3d506376899cafc2d5e8fb0e21342c01000000000000000000000000000000000000\n11|false,8,8,0706050404000000|false,8,8,0706050404000000|false,4,4,07060504|false,8,8,e106050404000000|false,4,4,07060504|false,8,8,e1060504040000e2|e1060504040000e2\n12|false,10,11,02030506070804000000|false,12,12,01020305060708040000000c|false,12,12,01020305060708040000000c|false,12,12,01e10305060708040000000c|false,12,12,01e10305060708040000000c|false,10,11,e1030506070804000000|e1030506070804000000e2\n13|false,2,4,0102|false,4,4,01020304|false,0,0,empty|false,4,4,e1020304|false,0,0,empty|false,2,4,e102|e10203e2\n".encode()
RUST_DRIVER="#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nmod go_memory;\nmod go_memory_types;\nmod go_callable;\n@EXTRA_MODULES@\nmod fragment;\nuse go_memory::Slice;\ntype S=Slice<u8>;\nstruct Setup{dst:S,tail:S,arena:S,t_arena:S}\nfn lit(v:Vec<u8>)->S{S::literal(v)}\nfn cases(id:u8)->Setup{\n    let nil=||S::default();\n    match id{\n        0=>Setup{dst:nil(),tail:nil(),arena:nil(),t_arena:nil()},\n        1=>{let a=lit(vec![]);Setup{dst:a.clone(),tail:lit(vec![]),arena:a,t_arena:nil()}},\n        2=>{let a=lit(vec![1,2,3,4,5,6,7,8]);Setup{dst:a.view(Some(1),Some(3),Some(8)),tail:nil(),arena:a,t_arena:nil()}},\n        3=>{let a=lit(vec![1,2,3,4,5,6,7,8]);let t=lit(vec![9]);Setup{dst:a.view(Some(1),Some(3),Some(8)),tail:t.clone(),arena:a,t_arena:t}},\n        4|5=>{let a=lit(vec![1,2,3,4]);let t=lit(if id==4{vec![9]}else{vec![9,10]});Setup{dst:a.view(Some(0),Some(3),Some(4)),tail:t.clone(),arena:a,t_arena:t}},\n        6=>{let t=lit(vec![9]);Setup{dst:nil(),tail:t.clone(),arena:nil(),t_arena:t}},\n        7|8=>{let a=lit(vec![1,2,3,4,5,6,7,8,9,10,11,12]);Setup{dst:a.view(Some(1),Some(4),Some(if id==7{12}else{5})),\n               tail:a.view(Some(3),Some(7),Some(12)),arena:a.clone(),t_arena:a}},\n        9=>{let a=lit(vec![1,2,3,4,5,6,7,8,9,10,11,12]);Setup{dst:a.view(Some(2),Some(5),Some(12)),\n               tail:a.view(Some(0),Some(3),Some(12)),arena:a.clone(),t_arena:a}},\n        10=>{let t=lit((0u32..300).map(|i|(i*19+3) as u8).collect());Setup{dst:nil(),tail:t.clone(),arena:nil(),t_arena:t}},\n        11=>{let a=S::make(0,8);let t=lit(vec![7,6,5,4]);Setup{dst:a.clone(),tail:t.clone(),arena:a.view(None,Some(a.cap()),None),t_arena:t}},\n        12=>{let a=lit(vec![1,2,3,4,5,6,7,8,9,10,11,12]);Setup{dst:a.view(Some(1),Some(3),Some(12)),tail:a.view(Some(4),Some(8),Some(12)),arena:a.clone(),t_arena:a}},\n        13=>{let a=lit(vec![1,2,3,4]);let t=lit(vec![]);Setup{dst:a.view(Some(0),Some(2),Some(4)),tail:t.clone(),arena:a,t_arena:t}},\n        _=>panic!(\"unknown case\")\n    }\n}\nfn bytes(s:&S)->String{\n    if s.is_nil(){return \"nil\".to_string()}\n    if s.len()==0{return \"empty\".to_string()}\n    (0..s.len()).map(|i|format!(\"{:02x}\",s.get(i))).collect::<Vec<_>>().join(\"\")\n}\nfn desc(s:&S)->String{format!(\"{},{},{},{}\",s.is_nil(),s.len(),s.cap(),bytes(s))}\nfn main(){\n    for id in 0u8..14{\n        let c=cases(id);let out=fragment::@ROOT_SYMBOL@(c.dst,c.tail);\n        let before=desc(&out);let before_a=desc(&c.arena);let before_t=desc(&c.t_arena);\n        if out.cap()>0{out.view(None,Some(out.cap()),None).set(0,0xe1);}\n        let after_a=desc(&c.arena);let after_t=desc(&c.t_arena);\n        if c.arena.len()>0{c.arena.set(c.arena.len()-1,0xe2);}\n        println!(\"{}|{}|{}|{}|{}|{}|{}|{}\",id,before,before_a,before_t,after_a,after_t,desc(&out),bytes(&out.view(None,Some(out.cap()),None)));\n    }\n}\n"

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
    need(digest_file(path)=={"sha256":ARTIFACT_SHA,"bytes":ARTIFACT_BYTES},"different exact finalized source artifact")
    wanted={"RESULT.json":8<<20,"diagnostics.json":16<<20}
    wanted.update({"fragment/"+name:max(1,info["bytes"]) for name,info in FRAGMENT_FILES.items()})
    allowed=set(wanted)|{name+"."+ext for name in ("profile","cache","go-list","translate") for ext in ("stdout","stderr")}
    with zipfile.ZipFile(path,"r") as archive:
        info=archive.infolist()
        need(0<len(info)<=64,"different bounded source evidence ZIP")
        names={};total=0
        for member in info:
            name=member.filename;p=PurePosixPath(name)
            need(name and not p.is_absolute() and ".." not in p.parts and "\\" not in name and name not in names and
                 not member.flag_bits&1 and member.file_size>=0,"invalid finalized source member")
            mode=member.external_attr>>16
            need(member.is_dir() and name=="fragment/" or not member.is_dir() and name in allowed and
                 stat.S_IFMT(mode) in (0,stat.S_IFREG),"unexpected or nonregular finalized source member")
            total+=member.file_size;need(total<=128*1024*1024,"different bounded finalized source archive")
            names[name]=member
        out={}
        for name,limit in wanted.items():
            member=names.get(name)
            need(member is not None and not member.is_dir() and 0<member.file_size<=limit,"missing exact retained source member "+name)
            with archive.open(member) as handle:raw=handle.read(limit+1)
            need(len(raw)==member.file_size,"different retained source member extent")
            out[PurePosixPath(name).name]=raw
    return out

def one(rows,message):
    need(len(rows)==1,message)
    return rows[0]

def verify_fragment_abi(receipt,fragment,types):
    need(receipt.get("rust_symbol")==ROOT_SYMBOL and receipt.get("stock_receiver_rust_record")==RECORD and
         receipt.get("rust_fragment")==fragment.decode() and receipt.get("rust_sha256")==sha(fragment) and
         receipt.get("rust_types")==types.decode() and receipt.get("rust_types_sha256")==sha(types),
         "different complete actual renderer receipt")
    abi="crate::go_memory::Slice<u8>"
    local=r"mut [A-Za-z_][A-Za-z0-9_]*: "
    signature=r"pub fn "+ROOT_SYMBOL+r"\("+local+re.escape(abi)+r", "+local+re.escape(abi)+r"\) -> "+re.escape(abi)+r" \{"
    need(re.fullmatch(signature,fragment.decode().splitlines()[0]) is not None,"different independently expected actual byte slice ABI")
    expect=("#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+RECORD+" {\n}\n").encode()
    need(types==expect,"different independently expected complete stateless stock record")
    need(fragment.count(b".append_slice(")==2 and fragment.count(b"crate::go_memory::qualified_heap_capacity")==2 and
         fragment.count(b".to_le_bytes()")==1 and b".get(3)" in fragment and b"args.0.set(i as i64, byte)" in fragment and
         ("crate::go_memory_types::"+RECORD).encode() in fragment and
         set(re.findall(rb"crate::([a-zA-Z_][a-zA-Z0-9_]*)::",fragment))=={b"go_memory",b"go_memory_types",b"go_callable"},
         "different independently expected exact live append and endian renderer")

def abi_controls(receipt,fragment,types):
    def refuses(r,f,t):
        try:verify_fragment_abi(r,f,t)
        except ProofError:return True
        raise ProofError("counterfeit actual retained fragment ABI accepted")
    wrong=copy.deepcopy(receipt);raw=fragment.replace(b"crate::go_memory::Slice<u8>",b"crate::go_memory::Slice<u16>",1)
    need(raw!=fragment,"missing actual parameter width control")
    wrong["rust_fragment"]=raw.decode();wrong["rust_sha256"]=sha(raw)
    para=refuses(wrong,raw,types)
    wrong=copy.deepcopy(receipt);raw=types.replace(b" {\n}",b" {\n    pub counterfeit: u8,\n}",1)
    need(raw!=types,"missing actual stock empty record control")
    wrong["rust_types"]=raw.decode();wrong["rust_types_sha256"]=sha(raw)
    empty=refuses(wrong,fragment,raw)
    wrong=copy.deepcopy(receipt);raw=fragment.replace(b".to_le_bytes()",b".to_be_bytes()",1)
    need(raw!=fragment,"missing actual stock endian control")
    wrong["rust_fragment"]=raw.decode();wrong["rust_sha256"]=sha(raw)
    order=refuses(wrong,raw,types)
    return {"formal_width":para,"empty_stock_record":empty,"endian_direction":order}

def physical_source_span(row,start,end):
    span=row.get("span") or {}
    return span.get("known") is True and span.get("go_start")==start and span.get("go_end")==end

def verify_retained_typed_slots_and_guard(actual):
    places,values,rows=actual["place_rows"],actual["value_rows"],actual["instruction_rows"]
    p={x["id"]:x for x in places};v={x["id"]:x for x in values}
    need(set(p)==set(range(1,len(places)+1)) and set(v)==set(range(1,len(values)+1)) and
         len(p)==len(places) and len(v)==len(values),"different actual retained value/place roster")
    proof=actual["endian_append"]
    dst,trailer,buf=(proof[k] for k in ("destination_symbol","trailer_symbol","buffer_symbol"))
    byte_types={"[]byte","[]uint8"};array_types={"[4]byte","[4]uint8"}
    expected={dst:byte_types,trailer:byte_types,buf:array_types}
    seen=set()
    for place in places:
        symbol=place.get("symbol")
        if symbol not in expected:continue
        need(place.get("kind")=="symbol" and place.get("type") in expected[symbol] and
             not any(place.get(k) for k in ("parent","base","index","field_path")) and
             (symbol!=buf or place.get("array_length")==4),
             "different exact typed and unprojected retained local symbol place")
        seen.add(symbol)
    need(seen==set(expected),"different complete retained local symbol place census")
    defs={}
    for row in rows:
        for value in row.get("results",[]):
            need(value in v and value not in defs,"different exact retained unique actual SSA definition")
            defs[value]=row
    def op(kind,start,end):
        return one([r for r in rows if r["op"]==kind and physical_source_span(r,start,end)],"different exact retained source operation")
    def result(row):
        need(len(row.get("results") or [])==1,"different actual retained SSA result")
        return row["results"][0]
    def before(a,b):
        return a["block"]==b["block"] and a["index"]<b["index"]
    guard=op("len",4864,4876);length=op("len",5021,5033)
    for row in (guard,length):
        need(len(row.get("inputs") or [])==1 and row["inputs"][0] in v and v[row["inputs"][0]]["type"] in byte_types and
             v[result(row)]["type"]=="int" and not row.get("places"),
             "different exact original len operand slice and int result")
        load=defs[row["inputs"][0]]
        need(load.get("op")=="load" and len(load.get("places") or [])==1 and
             p[load["places"][0]].get("symbol")==trailer and before(load,row),
             "different exact trailer SSA formal load and order")
    cond=op("binary",4864,4881)
    need(len(cond.get("inputs") or [])==2 and cond["inputs"][0]==result(guard) and cond.get("token")=="==" and before(guard,cond),
         "different exact actual retained empty comparison")
    rhs=defs[cond["inputs"][1]]
    need(before(rhs,cond),"different actual guard right operand must precede comparison")
    zero=rhs
    if rhs["op"]=="convert":
        need(len(rhs.get("inputs") or [])==1 and v[result(rhs)]["type"]=="int",
             "different exact converted guard zero operand type")
        zero=defs[rhs["inputs"][0]]
        need(before(zero,rhs),"different actual guard zero must precede conversion")
    need(zero["op"]=="const" and zero.get("scalar_constant")=="0" and before(zero,cond),
         "different exact actual guard zero source/order")
    scalar=op("convert",5014,5034);invoke=op("call",4973,5035)
    need(scalar.get("inputs")==[result(length)] and v[result(scalar)]["type"]=="uint32" and
         result(scalar)==proof["put_scalar"] and before(length,scalar) and before(scalar,invoke) and
         invoke.get("inputs")==[proof["put_view"],proof["put_scalar"]] and invoke.get("callee")==proof["stock_callable_value"],
         "different exact checked trailer length scalar conversion and call")
    return {"guard_input":guard["inputs"][0],"scalar_len_input":length["inputs"][0],"scalar_len_result":result(length),
            "scalar_value":result(scalar),"trailer_symbol":trailer,"put_view":proof["put_view"],"callable_value":proof["stock_callable_value"]}

def verify_emitted_scalar_chain(fragment,chain):
    # The actual private fragment uses the ordinary, non-readable SSA
    # names and physical callable renderer. Join the checked length
    # input/result to its actual conversion and call operands; merely
    # recognizing endian helper snippets cannot qualify a forged call.
    load="t_{scalar_len_input} = (v_{trailer_symbol}_g_trailer).load();".format(**chain)
    length="t_{scalar_len_result} = (t_{scalar_len_input}).len();".format(**chain)
    scalar="t_{scalar_value} = (t_{scalar_len_result} as u32);".format(**chain)
    call="let _ = t_{callable_value}.call_or((t_{put_view}.clone(), t_{scalar_value}.clone()), crate::go_callable::nil_call);".format(**chain)
    lines=[line.strip() for line in fragment.decode().splitlines()]
    needed=(load,length,scalar,call)
    need(all(lines.count(line)==1 for line in needed) and
         [lines.index(line) for line in needed]==sorted(lines.index(line) for line in needed),
         "different actual emitted trailer length SSA load/conversion/stock call forwarding")
    return {"load":load,"length":length,"convert":scalar,"call":call}

def retained_precision_controls(actual,fragment,chain):
    def refuse(mutation,reason):
        changed=copy.deepcopy(actual);mutation(changed)
        try:verify_retained_typed_slots_and_guard(changed)
        except ProofError:return True
        raise ProofError("counterfeit retained source operand/slot/order accepted: "+reason)
    def wrong_len(report,start,end):
        row=one([r for r in report["instruction_rows"] if r["op"]=="len" and physical_source_span(r,start,end)],"missing actual len control")
        one([v for v in report["value_rows"] if v["id"]==row["inputs"][0]],"missing actual len operand")["type"]="uint32"
    def wrong_slot(report):
        view=one([r for r in report["instruction_rows"] if r["op"]=="slice_view" and physical_source_span(r,5056,5065)],"missing final array view control")
        one([p for p in report["place_rows"] if p["id"]==view["places"][0]],"missing final view place")["field_path"]=[1]
    def wrong_slot_type(report):
        row=one([r for r in report["instruction_rows"] if r["op"]=="len" and physical_source_span(r,5021,5033)],"missing scalar len")
        load=one([r for r in report["instruction_rows"] if row["inputs"][0] in r.get("results",[])],"missing scalar trailer load")
        one([p for p in report["place_rows"] if p["id"]==load["places"][0]],"missing actual trailer slot")["type"]="uint32"
    def delayed_zero_conversion(report):
        cond=one([r for r in report["instruction_rows"] if r["op"]=="binary" and physical_source_span(r,4864,4881)],"missing actual guard compare")
        old=cond["inputs"][1];new=len(report["value_rows"])+1
        value=copy.deepcopy(one([v for v in report["value_rows"] if v["id"]==old],"missing actual guard RHS SSA"))
        value["id"]=new;value["type"]="int";report["value_rows"].append(value)
        final=report["endian_append"]["return_block"]
        report["instruction_rows"].append({"block":final,"index":sum(r["block"]==final for r in report["instruction_rows"]),
                                                "op":"convert","inputs":[old],"results":[new],"places":[]})
        cond["inputs"][1]=new
    # Preserve all writer/append/capacity text, only replace the
    # actual scalar at the checked call site with a counterfeit zero.
    needle=verify_emitted_scalar_chain(fragment,chain)["call"]
    counterfeit=needle.replace("t_{}.clone()".format(chain["scalar_value"]),"0u32")
    need(counterfeit!=needle,"missing actual emitted scalar counterfeit control")
    altered=fragment.replace(needle.encode(),counterfeit.encode(),1)
    need(altered!=fragment and altered.count(b".to_le_bytes()")==1 and altered.count(b".append_slice(")==2,
         "different exact preserved renderer text counterfeit")
    try:verify_emitted_scalar_chain(altered,chain)
    except ProofError:forwarding=True
    else:raise ProofError("counterfeit emitted source scalar forwarding accepted")
    return {"guard_len_operand_byte_slice":refuse(lambda r:wrong_len(r,4864,4876),"wrong guard len input type"),
            "scalar_len_operand_byte_slice":refuse(lambda r:wrong_len(r,5021,5033),"wrong scalar len input type"),
            "unprojected_local_array_place":refuse(wrong_slot,"projected final array place"),
            "typed_local_trailer_place":refuse(wrong_slot_type,"mistyped trailer slot"),
            "guard_zero_conversion_order":refuse(delayed_zero_conversion,"delayed converted zero"),
            "emitted_scalar_forwarding":forwarding}

def expected_sources(rows):
    need(sha(rows["RESULT.json"])==RESULT_SHA and len(rows["diagnostics.json"])==DIAGNOSTICS_BYTES and
         sha(rows["diagnostics.json"])==DIAGNOSTICS_SHA and all(
         len(rows[k])==v["bytes"] and sha(rows[k])==v["sha256"] for k,v in FRAGMENT_FILES.items()),
         "different exact retained source proof/diagnostic/fragment/runtime asset hashes")
    prior=json.loads(rows["RESULT.json"]);diag=json.loads(rows["diagnostics.json"]);receipt=json.loads(rows["fragment.json"])
    need(prior.get("schema")=="rg-fresh-original-valuelog-summary-trailer-append-fragment/v1" and
         prior.get("compiler_parent")==SOURCE_COMPILER_PARENT and prior.get("outcome")=="original_summary_trailer_append_fragment_rendered_no_execution" and
         prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False and
         prior.get("ordinary_graph_state")=="not_built" and prior.get("compiler_stage")=="source" and
         prior.get("diagnostics_bytes")==DIAGNOSTICS_BYTES and prior.get("diagnostics_sha256")==DIAGNOSTICS_SHA and
         prior.get("actual_local_status")=="local_ir_checked" and prior.get("actual_fragment_status")=="fragment_rendered",
         "different actual measured original private source result")
    need(isinstance(prior.get("receipt_controls"),dict) and len(prior["receipt_controls"])==9 and
         all(v is True for v in prior["receipt_controls"].values()),"different actual source/stage controls")
    original=rows["original.go"];original_receipt=prior["original"]
    decl=original[4794:5071];constant=original[435:464]
    need(len(original)==17624 and git_blob(original)==ORIGINAL_BLOB and git_blob(decl)==DECL_BLOB and git_blob(constant)==CONST_BLOB and
         constant==b"valuePtrSummaryLenSize    = 4" and original_receipt.get("commit")==PIN and original_receipt.get("tree")==TREE and
         original_receipt.get("go_file")=="internal/valuelog/vptr_summary.go" and original_receipt.get("go_blob")==ORIGINAL_BLOB and
         original_receipt.get("go_sha256")==sha(original) and original_receipt.get("declaration_sha256")==sha(decl) and
         original_receipt.get("go_start")==4794 and original_receipt.get("go_end")==5071 and
         NATIVE_FILES["main.go"].encode().count(decl)==1 and NATIVE_FILES["main.go"].encode().count(constant)==1,
         "different independently authenticated exact isolated original Go declaration and constant")
    need(prior["selection"]["local_source_pins"].get("internal/valuelog/vptr_summary.go")==sha(original) and
         prior["selection"].get("package_count")==209 and prior["selection"].get("external_module_count")==11 and
         prior["selection"].get("external_package_rows")==48 and prior.get("selected_local_tree")=={
             "roster_sha256":"d6104b150b9b32945a889158e2b9298ea5ce257fcb4af97a19e82b419ffa9167",
             "selected_local_files":317,"tracked_files":315,"tracked_source_bytes":4334205},
         "different exact actual measured selected original source")
    a=prior["archive_admission"];local=a["focused_local_ir"];proof=local["proof"]
    need(a.get("diagnostic_roster_complete") is True and a.get("diagnostic_typechecked_packages")==74 and
         a.get("diagnostic_checked_declarations")==10539 and a.get("typecheck_started") is False and a.get("preflight_refused") is True and
         a.get("package_status_counts")=={"refused":40,"source_preflight_checked":34} and a.get("module_status_counts")=={"manifest_authenticated":11} and
         isinstance(a.get("actual_local_controls"),dict) and len(a["actual_local_controls"])==8 and
         all(v is True for v in a["actual_local_controls"].values()),"different exact actual complete prior source and private IR controls")
    need(local.get("root")==ROOT_ID and local.get("status")=="local_ir_checked" and local.get("checked") is True and
         tuple(local[k] for k in ("blocks","instructions","values","places"))==(4,22,18,12) and
         local.get("complete_instruction_roster") is True and local.get("complete_terminator_roster") is True and local.get("exact_len_contract") is True and
         local.get("stock_receiver_symbol")==9 and proof.get("buffer_symbol")==7 and proof.get("stock_receiver_place")==8 and
         proof.get("put_view")==12 and proof.get("put_scalar")==15 and proof.get("final_view")==17 and proof.get("first_append_result")==8 and
         proof.get("final_append_result")==18 and proof.get("stock_instance")==2 and proof.get("constant_value")==4 and
         local.get("startup_expanded") is False and local.get("emission_authority") is False,
         "different exact actual private append/array/stock/len evidence")
    need(diag.get("stage")=="source" and diag.get("graph_state")=="not_built" and diag.get("functions")==[] and
         diag.get("override_candidates")==[] and not diag.get("emission") and
         diag["archive_source_admission"].get("typecheck_started") is False and
         diag["archive_source_admission"].get("diagnostic_local_fragment_append_profile")==HEAP_MODE,
         "different actual ordinary source non-admission")
    actual=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    need(actual["fragment"].get("status")=="fragment_rendered" and actual["fragment"].get("endian_append_receipt")==receipt and
         actual.get("endian_append")==proof and actual.get("declaration")==receipt.get("declaration") and
         receipt["declaration"].get("id")==ROOT_ID and receipt["declaration"].get("declaration_sha256")==sha(decl),
         "different exact retained raw diagnostic and private fragment receipt")
    need(receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         receipt.get("stock_receiver_symbol")==local["stock_receiver_symbol"] and receipt.get("stock_receiver_external") is True and
         receipt.get("stock_receiver_global") is True and receipt.get("stock_receiver_package")=="encoding/binary" and
         receipt.get("stock_receiver_name")=="LittleEndian" and receipt.get("stock_receiver_go_type")=="encoding/binary.littleEndian" and
         receipt.get("stock_receiver_place")==proof["stock_receiver_place"] and receipt.get("stock_receiver_span")=={"File":1,"Start":4973,"End":4992} and
         receipt.get("stock_method_instance")==proof["stock_instance"],"different retained canonical imported stock receiver identity")
    place=one([p for p in actual["place_rows"] if p["id"]==receipt["stock_receiver_place"]],"missing actual stock place")
    need(place.get("kind")=="symbol" and place.get("symbol")==9 and not any(place.get(k) for k in ("parent","base","index","field_path")),
         "different exact unprojected canonical stock place")
    def ins(block,index):return one([r for r in actual["instruction_rows"] if (r["block"],r["index"])==(block,index)],"missing actual stock row")
    load=ins(receipt["stock_load_block"],receipt["stock_load_index"]);method=ins(receipt["stock_method_block"],receipt["stock_method_index"])
    need(load.get("op")=="load" and load.get("places")==[8] and load.get("results")==[10] and
         method.get("op")=="method_ref" and method.get("inputs")==[10] and method.get("results")==[11] and
         method.get("symbol")==receipt["stock_method_symbol"],"different actual sampled global/method preparation")
    emitted=prior["generated_original"]
    need(emitted.get("artifact_files")==FRAGMENT_FILES and emitted.get("rust_symbol")==ROOT_SYMBOL and
         emitted.get("stock_receiver_record")==RECORD and emitted.get("heap_profile")==HEAP_MODE and
         emitted.get("abi_controls")=={"empty_stock_record":True,"formal_width":True,"little_endian_direction":True},
         "different actual prior rendered source summary")
    heap=rows["heap-profile.json"]
    need(receipt.get("heap_profile")==HEAP_MODE and receipt.get("heap_receipt")==heap.decode() and receipt.get("heap_receipt_sha256")==sha(heap) and
         json.loads(heap)=={"profile":HEAP_MODE,"oracle_go_flag":HEAP_FLAG,"go_source_sha256":HEAP_SHA} and
         receipt.get("stock_source_sha256")==STOCK_SHA and
         sorted(receipt.get("stock_selected_go_files") or [])==["binary.go","native_endian_little.go","varint.go"] and
         sorted(receipt.get("stock_compiled_go_files") or [])==["binary.go","native_endian_little.go","varint.go"],
         "different exact pinned heap and selected stock source proof")
    assets=[{"path":"go_memory.rs","sha256":FRAGMENT_FILES["go_memory.rs"]["sha256"]},
            {"path":"go_callable.rs","sha256":FRAGMENT_FILES["go_callable.rs"]["sha256"]}]
    need(receipt.get("runtime_assets")==assets and git_blob(rows["go_memory.rs"])=="9a2453b43cde07f10468294e8a01f75e20b13665" and
         git_blob(rows["go_callable.rs"])=="eb70fa53d8757686ca6398009ed34cc52bdaedf8","different exact actual embedded compiler runtime sources")
    verify_fragment_abi(receipt,rows["fragment.rs"],rows["go_memory_types.rs"])
    controls=abi_controls(receipt,rows["fragment.rs"],rows["go_memory_types.rs"])
    chain=verify_retained_typed_slots_and_guard(actual)
    emitted_chain=verify_emitted_scalar_chain(rows["fragment.rs"],chain)
    precision=retained_precision_controls(actual,rows["fragment.rs"],chain)
    files={name:rows[name] for name in FRAGMENT_FILES}
    need("@ROOT_SYMBOL@" in RUST_DRIVER and "@EXTRA_MODULES@" in RUST_DRIVER,"missing actual isolated caller ABI substitution")
    driver=RUST_DRIVER.replace("@ROOT_SYMBOL@",ROOT_SYMBOL).replace("@EXTRA_MODULES@","")
    need("@" not in driver,"unexpected caller ABI substitution")
    files["main.rs"]=driver.encode()
    return files,controls,precision,emitted_chain

def verify_actual_sdk(go,go_env,out,fragment):
    probe=run([go,"env","GOROOT"],out,go_env,30)
    need(probe.returncode==0 and not probe.stderr and probe.stdout.strip(),"different actual pinned Go root")
    root=Path(probe.stdout.strip().decode()).resolve(strict=True)
    need((root/"bin/go").resolve(strict=True)==go,"different actual selected Go compiler root")
    files={}
    for path,digest in {**{"encoding/binary/"+k:v for k,v in STOCK_SHA.items()},**HEAP_SHA}.items():
        file=physical(root/"src"/path)
        pin=digest_file(file,8<<20)
        need(pin["sha256"]==digest,"different actual stock/heap Go SDK source: "+path)
        files[path]=pin
    size=physical(root/"src/internal/runtime/gc/sizeclasses.go").read_bytes()
    cls=one(re.findall(rb"var SizeClassToSize = [^{]+\{([0-9, ]+)\}",size),"different actual verified heap class table")
    tables=re.findall(rb"qualified_heap_capacity\(old, new_len, 1, false, &\[([0-9, ]+)\]\)",fragment)
    need(len(tables)==2 and all(t==cls for t in tables),"different retained generated heap class tables vs actual Go SDK")
    return files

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
         all(re.fullmatch(r"[0-9a-f]{64}",x) for x in (ARTIFACT_SHA,RESULT_SHA,DIAGNOSTICS_SHA,*STOCK_SHA.values(),*HEAP_SHA.values())),"unmeasured draft artifact pins")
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
    report = {"schema": "rg-original-summary-trailer-append-fragment-runtime-continuation/v1",
              "outcome": "incomplete", "artifact_id": ARTIFACT_ID, "artifact_run": RUN_ID,
              "source_proof_head": SOURCE_PROOF_HEAD, "artifact_sha256": ARTIFACT_SHA,
              "original_package_startup_executed": False, "original_application_executed": False,
              "source_compiler_invoked": False}
    try:
        rows = read_artifact(artifact)
        sources, controls, precision, emitted_chain=expected_sources(rows)
        report['abi_controls']=controls
        report["retained_precision_controls"]=precision
        report["emitted_scalar_chain"]=emitted_chain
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
        report["expected"] = {"rows": 14, "bytes": len(expected), "sha256": sha(expected)}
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
        sdk=verify_actual_sdk(go,go_env,out,sources["fragment.rs"])
        report["heap_oracle_flag"]=HEAP_FLAG
        report["actual_go_sdk_source_receipts"]=sdk
        builds, bins, results = {}, {}, {}
        native_bin = out / "native"
        build = run([go, "build", "-trimpath", "-buildvcs=false", "-o", native_bin, HEAP_FLAG, "."], native_root, go_env, 180)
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
        need(verify_actual_sdk(go,go_env,out,sources["fragment.rs"])==sdk,"actual stock/heap Go SDK source custody changed")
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
        report["outcome"] = "actual_original_summary_trailer_append_fragment_isolated_native_rust_parity"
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
