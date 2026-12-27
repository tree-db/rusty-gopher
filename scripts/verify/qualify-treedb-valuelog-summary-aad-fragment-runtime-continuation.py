#!/usr/bin/env python3
"""Authenticated retained exact original two-owner byte fragment parity; no source compiler or application."""
import argparse
import copy
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import struct
import subprocess
import sys
import zipfile

ARTIFACT_ID=17995387572
RUN_ID=52159330850
ARTIFACT_BYTES=1481534
ARTIFACT_SHA="f6889ebcaeb300509d9e5715aef2404e9f4e53447d5e2c030383ba0db128b5fe"
RESULT_SHA="c1456baaa1c706ce8d8bc7ae21a80f404d3678f23e7f28c36a1fbb86f672600f"
DIAGNOSTICS_BYTES=10016420
DIAGNOSTICS_SHA="e4bde59c14f3e4a145683d317a7f89d9b5c26ea31bd24babba06432f4cb85837"
SOURCE_PROOF_HEAD="3b7936096621443e294d8adb66adef82e296b4a5"
SOURCE_COMPILER_PARENT="ef6f941842c1e9471236bfb581fd10ec83fa3873"
PIN="2981ed978647a4c197912596e2581eec663cd9fd"
TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
ROOT_ID="go.func/v1:treedb.dev/internal/valuelog#appendValueLogSummaryAAD"
CHILD_ID="go.func/v1:treedb.dev/internal/crypto#AppendValueLogAAD"
ROOT_MODULE="ir_pkg_2_g_valuelog"
CHILD_MODULE="ir_pkg_1_g_crypto"
ROOT_SYMBOL="s_1_g_appendValueLogSummaryAAD"
CHILD_SYMBOL="s_6_g_AppendValueLogAAD"
RECORD="Record_11"
ROOT_DECL_BLOB="f569432788cbdda69cb5c05d27d35b662d92d7ea"
CHILD_DECL_BLOB="f6e4f4699ecd835f3d246b8b37b0e93ac7412bcf"
CONST_BLOB="ada5e3bfd41e8ee5a1e87b74c7c555c7501e20c0"
ROOT_FILE_BLOB="0b2720966b72bc39300b9f573d246348a455c1a4"
CHILD_FILE_BLOB="e2f74f13cd65bb92eea0a5f385a4a7f9ae6b98f1"
DURABLE_DIR="docs/evidence/treedb-valuelog-summary-aad-fragment-2026-12-27"
PROVENANCE_SHA="54616504b050933e0cf6da94165f7f30f2a94dc7d66c022d64314248a61e6615"
HEAP_MODE = "go1.26.3-linux-amd64-v1-heap"
HEAP_FLAG = "-gcflags=all=-d=variablemakethreshold=0"
STOCK_SHA = {
    "binary.go":"fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df",
    "native_endian_big.go":"cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8",
    "native_endian_little.go":"b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f",
    "varint.go":"8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726",
}
HEAP_SHA = {
    "runtime/slice.go":"90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
    "runtime/msize.go":"0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd",
    "runtime/malloc.go":"67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
    "internal/runtime/gc/sizeclasses.go":"7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c",
    "internal/runtime/gc/malloc.go":"889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c",
    "cmd/compile/internal/ssagen/ssa.go":"d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe",
    "cmd/compile/internal/base/flag.go":"796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73",
}
FRAGMENT_FILES={
  "child.rs": {
    "bytes": 7333,
    "sha256": "014f540e46d23d8094a87533ce15c9c575b5ff05575153d696acd82e306f01dd"
  },
  "fragment.json": {
    "bytes": 16959,
    "sha256": "69c73eae163dba879289ffe0b091489ad99f340a4db322858bc680dbabb310e7"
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
    "sha256": "d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1"
  },
  "heap-profile.json": {
    "bytes": 850,
    "sha256": "f58518d4f11c8faade3aeb6788e9462f19a6c48799ca4206756e9efb924472c6"
  },
  "original-child-declaration.go": {
    "bytes": 431,
    "sha256": "156505ea470ce59ef01d846bb3d1b472eb06bef718c045a7ec8fd1b49d156a2d"
  },
  "original-package-constant.go": {
    "bytes": 45,
    "sha256": "b8bb4d8a85ab0347b3046b03bd49dcd323e9bfd64636a18660c5410b9a04b91e"
  },
  "original-root-declaration.go": {
    "bytes": 191,
    "sha256": "4f522d7eb0ace54c6b6fa88a13c3f0091152e2ed56eacec456ecf803efa6c9de"
  },
  "public-source-bundle.json": {
    "bytes": 53913,
    "sha256": "2056e5cc998802c2dfcba684e83a1bcc9657526390a81dc3d0c53f8cca434022"
  },
  "root.rs": {
    "bytes": 1859,
    "sha256": "472ea30cd5cd9e4c9ed7b738aa05396dc569dc7e06aa6dfed5542ffb0a06b732"
  }
}
DURABLE_FILES={
  "child.rs": {
    "bytes": 7333,
    "sha256": "014f540e46d23d8094a87533ce15c9c575b5ff05575153d696acd82e306f01dd"
  },
  "fragment.json": {
    "bytes": 16959,
    "sha256": "69c73eae163dba879289ffe0b091489ad99f340a4db322858bc680dbabb310e7"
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
    "sha256": "d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1"
  },
  "heap-profile.json": {
    "bytes": 850,
    "sha256": "f58518d4f11c8faade3aeb6788e9462f19a6c48799ca4206756e9efb924472c6"
  },
  "public-source-bundle.json": {
    "bytes": 53913,
    "sha256": "2056e5cc998802c2dfcba684e83a1bcc9657526390a81dc3d0c53f8cca434022"
  },
  "root.rs": {
    "bytes": 1859,
    "sha256": "472ea30cd5cd9e4c9ed7b738aa05396dc569dc7e06aa6dfed5542ffb0a06b732"
  }
}

GO_DRIVER="package main\nimport(\n \"fmt\"\n crypto \"example.test/byteproof/child\"\n \"example.test/byteproof/root\"\n)\ntype spec struct { id int; root bool; mode,n,lo,hi,max int; fileID uint32; frameOffset uint64 }\nvar cases=[]spec{\n {0,true,-1,0,0,0,0,0,0},\n {1,true,0,0,0,0,0,1,2},\n {2,true,1,48,5,5,48,305419896,72623859790382856},\n {3,true,1,64,4,9,60,4294967295,18446744073709551615},\n {4,true,1,24,2,6,22,16909060,1234605616436508552},\n {5,true,1,14,3,9,12,7,9},\n {6,false,1,24,2,6,22,4294967295,1},\n {7,false,1,14,3,9,12,0,18446744073709551615},\n {8,false,1,40,7,12,36,2864434397,1161981756646125696},\n {9,true,-1,0,0,0,0,2147483648,9223372036854775808},\n {10,true,1,40,2,6,36,1437226410,72340172838076673},\n {11,true,1,40,2,6,37,16909060,283686952306183},\n}\nfunc header(s []byte) string { return fmt.Sprintf(\"%t,%d,%d,%x\",s==nil,len(s),cap(s),s) }\nfunc main(){\n for _,c:=range cases{\n  var arena,dst []byte\n  if c.mode==0{arena=make([]byte,0);dst=arena[:0:0]}\n  if c.mode==1{arena=make([]byte,c.n);for i:=range arena{arena[i]=byte(i*17+c.id*13)};dst=arena[c.lo:c.hi:c.max]}\n  before,arenaBefore:=header(dst),fmt.Sprintf(\"%x\",arena)\n  var out []byte\n  kind:=\"child\"\n  if c.root{kind=\"root\";out=root.Run(dst,c.fileID,c.frameOffset)}else{out=crypto.AppendValueLogAAD(dst,c.fileID,c.frameOffset)}\n  outBefore,dstAfter,arenaAfter:=header(out),header(dst),fmt.Sprintf(\"%x\",arena)\n  if len(arena)>c.lo{arena[c.lo]=0xa1}\n  outAfterOld,dstAfterOld,arenaAfterOld:=header(out),header(dst),fmt.Sprintf(\"%x\",arena)\n  if len(out)>0{out[0]=0xb2}\n  if cap(out)>len(out){out[:cap(out)][len(out)]=0xc3}\n  fmt.Printf(\"%d|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%x|%x\\n\",c.id,kind,before,arenaBefore,outBefore,dstAfter,arenaAfter,outAfterOld,dstAfterOld,arenaAfterOld,header(out),header(dst),arena,out[:cap(out)])\n }\n}\n"
RUST_DRIVER="#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nmod go_memory;\nmod go_memory_types;\nmod go_callable;\n@RUNTIME_MODULE@\nmod @ROOT_MODULE@ { include!(\"root.rs\"); }\nmod @CHILD_MODULE@ { include!(\"child.rs\"); }\nuse go_memory::Slice;\nuse std::fmt::Write;\nstruct Spec {id:i64,root:bool,mode:i64,n:i64,lo:i64,hi:i64,max:i64,file_id:u32,frame_offset:u64}\nconst CASES:&[Spec]=&[\n Spec{id:0,root:true,mode:-1,n:0,lo:0,hi:0,max:0,file_id:0,frame_offset:0},\n Spec{id:1,root:true,mode:0,n:0,lo:0,hi:0,max:0,file_id:1,frame_offset:2},\n Spec{id:2,root:true,mode:1,n:48,lo:5,hi:5,max:48,file_id:305419896,frame_offset:72623859790382856},\n Spec{id:3,root:true,mode:1,n:64,lo:4,hi:9,max:60,file_id:4294967295,frame_offset:18446744073709551615},\n Spec{id:4,root:true,mode:1,n:24,lo:2,hi:6,max:22,file_id:16909060,frame_offset:1234605616436508552},\n Spec{id:5,root:true,mode:1,n:14,lo:3,hi:9,max:12,file_id:7,frame_offset:9},\n Spec{id:6,root:false,mode:1,n:24,lo:2,hi:6,max:22,file_id:4294967295,frame_offset:1},\n Spec{id:7,root:false,mode:1,n:14,lo:3,hi:9,max:12,file_id:0,frame_offset:18446744073709551615},\n Spec{id:8,root:false,mode:1,n:40,lo:7,hi:12,max:36,file_id:2864434397,frame_offset:1161981756646125696},\n Spec{id:9,root:true,mode:-1,n:0,lo:0,hi:0,max:0,file_id:2147483648,frame_offset:9223372036854775808},\n Spec{id:10,root:true,mode:1,n:40,lo:2,hi:6,max:36,file_id:1437226410,frame_offset:72340172838076673},\n Spec{id:11,root:true,mode:1,n:40,lo:2,hi:6,max:37,file_id:16909060,frame_offset:283686952306183},\n];\nfn hex(s:&Slice<u8>)->String { let mut out=String::new();for i in 0..s.len(){write!(&mut out,\"{:02x}\",s.get(i)).unwrap();}out }\nfn header(s:&Slice<u8>)->String{format!(\"{},{},{},{}\",s.is_nil(),s.len(),s.cap(),hex(s))}\nfn main(){\n for c in CASES{\n  let (arena,dst)=if c.mode==0{let a=Slice::<u8>::literal(vec![]);let d=a.view(Some(0),Some(0),Some(0));(a,d)}\n  else if c.mode==1{let a=Slice::literal((0..c.n).map(|i|(i*17+c.id*13) as u8).collect());let d=a.view(Some(c.lo),Some(c.hi),Some(c.max));(a,d)}\n  else{(Slice::<u8>::default(),Slice::<u8>::default())};\n  let before=header(&dst);let arena_before=hex(&arena);\n  let (kind,out)=if c.root{(\"root\",@ROOT_MODULE@::@ROOT_SYMBOL@(dst.clone(),c.file_id,c.frame_offset))}\n  else{(\"child\",@CHILD_MODULE@::@CHILD_SYMBOL@(dst.clone(),c.file_id,c.frame_offset))};\n  let out_before=header(&out);let dst_after=header(&dst);let arena_after=hex(&arena);\n  if arena.len()>c.lo{arena.set(c.lo,0xa1)}\n  let out_after_old=header(&out);let dst_after_old=header(&dst);let arena_after_old=hex(&arena);\n  if out.len()>0{out.set(0,0xb2)}\n  if out.cap()>out.len(){out.view(None,Some(out.cap()),None).set(out.len(),0xc3)}\n  let out_cap=out.view(None,Some(out.cap()),None);\n  println!(\"{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}\",c.id,kind,before,arena_before,out_before,dst_after,arena_after,out_after_old,dst_after_old,arena_after_old,header(&out),header(&dst),hex(&arena),hex(&out_cap))\n }\n}\n"

class ProofError(RuntimeError):
    pass

RUNTIME_CASES=[
    (0,True,-1,0,0,0,0,0,0),
    (1,True,0,0,0,0,0,1,2),
    (2,True,1,48,5,5,48,305419896,72623859790382856),
    (3,True,1,64,4,9,60,4294967295,18446744073709551615),
    (4,True,1,24,2,6,22,16909060,1234605616436508552),
    (5,True,1,14,3,9,12,7,9),
    (6,False,1,24,2,6,22,4294967295,1),
    (7,False,1,14,3,9,12,0,18446744073709551615),
    (8,False,1,40,7,12,36,2864434397,1161981756646125696),
    (9,True,-1,0,0,0,0,2147483648,9223372036854775808),
    (10,True,1,40,2,6,36,1437226410,72340172838076673),
    (11,True,1,40,2,6,37,16909060,283686952306183),
]
def expected_two_owner_parity(classes):
    # Pinned small non-scanning byte capacities. Each fixture stays
    # below the large-cap growth threshold; make's cap is explicit.
    need(isinstance(classes,list) and len(classes)>0 and classes==sorted(set(classes)) and classes[0]==0,"different actual pinned size class table")
    def hdr(nil,n,cap,raw):
        need(len(raw)==n,"independent expected descriptor extent differs")
        return ",".join(("true" if nil else "false",str(n),str(cap),bytes(raw).hex()))
    rows=[]
    for id,root,mode,n,lo,hi,maximum,fid,offset in RUNTIME_CASES:
        arena=bytearray((i*17+id*13)&255 for i in range(n)) if mode==1 else bytearray()
        before_arena=bytes(arena)
        prefix=bytes(arena[lo:hi]) if mode==1 else b""
        base=len(prefix);cap=maximum-lo if mode==1 else 0
        dst_before=hdr(mode<0,base,cap,prefix)
        # Actual original byte serialization, independent of the
        # generated/native implementation's endian operation.
        body=b"vlog"+struct.pack("<I",fid)+struct.pack("<Q",offset)
        tag=b"vptr-summary-v1" if root else b""
        child_growth=cap<base+len(body)
        child_cap=base+len(body) if child_growth else cap
        output=bytearray(prefix+body+tag);new_len=len(output)
        need(child_cap<256 and new_len<256,"bounded small profile capacity fixture")
        root_growth=root and child_cap<new_len
        if root_growth:
            requested=max(new_len,2*child_cap)
            out_cap=next((value for value in classes if value>=requested),0)
            need(out_cap>=new_len,"missing exact independent small byte capacity class")
        else:out_cap=child_cap
        alias=mode==1 and not child_growth and not root_growth
        if not child_growth:arena[lo+base:lo+base+len(body)]=body
        if root and alias:arena[lo+base+len(body):lo+new_len]=tag
        def dst_header():return hdr(mode<0,base,cap,bytes(arena[lo:hi]) if mode==1 else b"")
        out_before=hdr(False,new_len,out_cap,output)
        dst_after=dst_header();arena_after=bytes(arena)
        if len(arena)>lo:
            arena[lo]=0xa1
            if alias:output[0]=0xa1
        out_after_old=hdr(False,new_len,out_cap,output)
        dst_after_old=dst_header();arena_after_old=bytes(arena)
        output[0]=0xb2
        if alias:arena[lo]=0xb2
        if out_cap>new_len and alias:arena[lo+new_len]=0xc3
        if alias:out_backing=bytes(arena[lo:lo+out_cap])
        else:
            tail=bytearray(out_cap-new_len)
            if tail:tail[0]=0xc3
            out_backing=bytes(output)+bytes(tail)
        row=[str(id),"root" if root else "child",dst_before,before_arena.hex(),out_before,dst_after,arena_after.hex(),
             out_after_old,dst_after_old,arena_after_old.hex(),hdr(False,new_len,out_cap,output),dst_header(),bytes(arena).hex(),out_backing.hex()]
        rows.append("|".join(row))
    return ("\n".join(rows)+"\n").encode()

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
    artifact_raw=physical(path).read_bytes()
    need(len(artifact_raw)==ARTIFACT_BYTES and sha(artifact_raw)==ARTIFACT_SHA,"different actual authenticated ZIP bytes")
    wanted={"RESULT.json":8<<20,"diagnostics.json":16<<20}
    wanted.update({"fragment/"+name:max(1,info["bytes"]) for name,info in FRAGMENT_FILES.items()})
    allowed=set(wanted)|{name+"."+ext for name in ("profile","cache","go-list","translate") for ext in ("stdout","stderr")}
    with zipfile.ZipFile(io.BytesIO(artifact_raw),"r") as archive:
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


def verify_fragment_abi(receipt,root,child,types):
    need(receipt.get("schema")=="go2rust-focused-private-two-owner-byte-fragment/v1" and
         receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         receipt.get("heap_profile")==HEAP_MODE and receipt.get("stock_source_sha256")==STOCK_SHA and
         len(receipt.get("bodies") or [])==2,"different complete actual private renderer receipt")
    abi="crate::go_memory::Slice<u8>";local=r"mut [A-Za-z_][A-Za-z0-9_]*: "
    for row,raw,module,symbol,decl in zip(receipt["bodies"],(root,child),(ROOT_MODULE,CHILD_MODULE),(ROOT_SYMBOL,CHILD_SYMBOL),(ROOT_ID,CHILD_ID)):
        need(row.get("package_module")==module and row.get("rust_symbol")==symbol and row.get("declaration",{}).get("id")==decl and
             row.get("rust_fragment")==raw.decode() and row.get("rust_sha256")==sha(raw),"different exact actual retained body text/owner")
        signature=r"pub fn "+symbol+r"\("+local+re.escape(abi)+r", "+local+r"u32, "+local+r"u64\) -> "+re.escape(abi)+r" \{"
        need(re.fullmatch(signature,raw.decode().splitlines()[0]) is not None,"different independently expected actual byte function ABI")
        params=row.get("params") or []
        need(len(params)==3 and all(a.get("go_name")==name and a.get("go_type") in gt and a.get("rust_type")==rt for a,name,gt,rt in
             zip(params,("dst","fileID","frameOffset"),(("[]byte","[]uint8"),("uint32",),("uint64",)),(abi,"u32","u64"))) and
             row.get("result",{}).get("go_name")=="" and row.get("result",{}).get("go_type") in ("[]byte","[]uint8") and
             row.get("result",{}).get("rust_type")==abi,"different actual independently expected checked formal/return ABI")
    expect=("#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+RECORD+" {\n}\n").encode()
    need(types==expect and receipt.get("rust_types")==types.decode() and receipt.get("rust_types_sha256")==sha(types) and
         receipt.get("records")==[{"go_type":"encoding/binary.littleEndian","go_owner":"encoding/binary","rust_name":RECORD,"rust_sha256":sha(expect)}],
         "different exact complete nominal stock record")
    target=("crate::"+CHILD_MODULE+"::"+CHILD_SYMBOL+"(").encode()
    need(root.count(target)==1 and root.count(b".append_values(")==1 and root.count(b"qualified_heap_capacity")==1 and
         child.count(b".to_le_bytes()")==2 and b".to_be_bytes()" not in child and b".get(3)" in child and b".get(7)" in child and
         child.count(b"args.0.set(i as i64, byte)")==2 and ("crate::go_memory_types::"+RECORD).encode() in child,
         "different independently expected actual direct child/append/stock renderer")
    need(set(re.findall(rb"crate::([a-zA-Z_][a-zA-Z0-9_]*)::",root))=={b"go_memory",CHILD_MODULE.encode()} and
         set(re.findall(rb"crate::([a-zA-Z_][a-zA-Z0-9_]*)::",child))=={b"go_memory",b"go_memory_types",b"go_callable"},
         "different exact actual retained per-package module dependency roster")
    need(receipt.get("runtime_assets")==[{"path":"go_memory.rs","sha256":FRAGMENT_FILES["go_memory.rs"]["sha256"]},
          {"path":"go_callable.rs","sha256":FRAGMENT_FILES["go_callable.rs"]["sha256"]}],
         "different exact actual runtime asset roster")

def verify_emitted_operand_chain(closure,root,child):
    rb,cb=closure["bodies"]
    def frame(body):
        slots={r["name"]:r["symbol"] for r in body["formal_rows"]}
        values={r["id"]:r for r in body["value_rows"]};places={r["id"]:r for r in body["place_rows"]}
        producers={}
        for row in body["instruction_rows"]:
            for v in row["results"]:
                need(v in values and v not in producers,"different original physical SSA inventory")
                producers[v]=row
        need(len(values)==body["values"] and len(places)==body["places"] and len(producers)==len(values),
             "different complete retained physical producer inventory")
        def load(v,name,symbol=None):
            op=producers.get(v)
            need(op is not None and op["op"]=="load" and op["results"]==[v] and len(op["places"])==1,"different actual physical lexical load")
            place=places[op["places"][0]]
            expected=slots.get(name) if symbol is None else symbol
            need(place.get("kind")=="symbol" and place.get("name")==name and place.get("symbol")==expected and
                 not place.get("parent") and not place.get("base") and not place.get("index"),
                 "different exact physical source lexical slot")
            return "t_"+str(v)+" = (v_"+str(expected)+"_g_"+name+").load();"
        return slots,values,places,producers,load
    rs,rv,rp,rr,rl=frame(rb);cs,cv,cp,cr,cl=frame(cb)
    need(rs=={"dst":2,"fileID":3,"frameOffset":4} and cs=={"dst":7,"fileID":8,"frameOffset":9},
         "different actual root/child formal SSA slot identity")
    direct=closure["direct_call"]
    need(direct.get("target_instance")==2 and direct.get("target_symbol")==6 and direct["inputs"]==[1,2,3] and direct["result"]==4,
         "different actual root direct child result/argument identities")
    call_line="t_4 = crate::"+CHILD_MODULE+"::"+CHILD_SYMBOL+"(t_1.clone(), t_2.clone(), t_3.clone());"
    app=one([o for o in rb["instruction_rows"] if o["op"]=="append"],"different exact actual root spread append")
    need(app["inputs"]==[5,6] and app["results"]==[7] and app.get("spread") is True and
         one(rb["returns"],"different actual root return")["inputs"]==[7],
         "different actual root tag append/result chain")
    root_lines=[rl(1,"dst"),rl(2,"fileID"),rl(3,"frameOffset"),call_line,"(v_2_g_dst).store((t_4).clone());",
                rl(5,"dst"),'t_6 = b"vptr-summary-v1".to_vec();']
    child_lines=[];calls=[]
    need({p["symbol"] for p in cb["place_rows"] if p.get("name")=="base" and p.get("kind")=="symbol"}=={12},"different actual child base slot")
    base_symbol=12
    for row,low,high,formal in zip(closure["stock_calls"],(4,8),(8,16),("fileID","frameOffset")):
        view_id,scalar=row["inputs"];v=cr[view_id]
        need(v["op"]=="slice_view" and v["bound_mask"]==3 and len(v["inputs"])==3 and not v["places"],"different actual stock descriptor view")
        base,lo,hi=v["inputs"]
        child_lines.append(cl(base,"dst"))
        for operand,want in ((lo,low),(hi,high)):
            op=cr[operand]
            need(op["op"]=="binary" and op.get("token")=="+" and len(op["inputs"])==2,"different actual source view bound")
            left,right=op["inputs"];constant=cr[right]
            need(constant["op"]=="const" and constant.get("scalar_constant")==str(want),"different actual view bound constant")
            child_lines.extend([cl(left,"base",base_symbol),f"t_{right} = ({want}i64);",f"t_{operand} = t_{left}.wrapping_add(t_{right});"])
        child_lines.append(f"t_{view_id} = (t_{base}).view(Some(i64::try_from(t_{lo}.clone()).unwrap_or(-1)), Some(i64::try_from(t_{hi}.clone()).unwrap_or(-1)), None);")
        child_lines.append(cl(scalar,formal))
        line=f"let _ = t_{row['callable']}.call_or((t_{view_id}.clone(), t_{scalar}.clone()), crate::go_callable::nil_call);"
        child_lines.append(line);calls.append(line)
    ret=one(cb["returns"],"different actual final original child return")
    need(ret["inputs"]==[64],"different actual returned child descriptor SSA")
    child_lines.extend([cl(64,"dst"),"return t_64.clone();"])
    def ordered(raw,lines):
        source=raw.decode().splitlines()
        indexes=[]
        for line in lines:
            if source.count(line)!=1:return False
            indexes.append(source.index(line))
        return indexes==sorted(set(indexes))
    def root_ok(raw):
        app_line=one([line for line in raw.decode().splitlines() if line.startswith("t_7 = (t_5).clone().append_values((t_6).clone(), ")],
                     "different exact emitted append producer/operands")
        return ordered(raw,root_lines+[app_line,"return t_7.clone();"])
    need(root_ok(root) and ordered(child,child_lines),"different exact emitted source-to-physical operand/descriptor chain")
    def reject_root(raw):
        try:return not root_ok(raw)
        except ProofError:return True
    wrong_root=root.replace(call_line.encode(),call_line.replace("t_2.clone()","0u32").encode(),1)
    wrong_view=child.replace(calls[0].encode(),calls[0].replace("t_51.clone()","t_62.clone()").encode(),1)
    wrong_scalar=child.replace(cl(52,"fileID").encode(),b"t_52 = 0u32;",1)
    wrong_tag=root.replace(b'vptr-summary-v1',b'vptr-summary-v2',1)
    need(wrong_root!=root and reject_root(wrong_root) and wrong_view!=child and not ordered(wrong_view,child_lines) and
         wrong_scalar!=child and not ordered(wrong_scalar,child_lines) and wrong_tag!=root and reject_root(wrong_tag),
         "different exact emitted same-type view/formal/constant counterfeit controls")
    return {"root_direct_scalar":True,"same_type_stock_view":True,"child_formal_scalar":True,"literal_tag":True}

def abi_controls(receipt,root,child,types):
    def refuses(r,a,b,t):
        try:verify_fragment_abi(r,a,b,t)
        except ProofError:return True
        raise ProofError("counterfeit actual retained emitted ABI accepted")
    wrong=copy.deepcopy(receipt);raw=root.replace(b": u32",b": u64",1)
    need(raw!=root,"missing actual formal width negative")
    wrong["bodies"][0]["rust_fragment"]=raw.decode();wrong["bodies"][0]["rust_sha256"]=sha(raw)
    width=refuses(wrong,raw,child,types)
    wrong=copy.deepcopy(receipt);raw=types.replace(b" {\n}",b" {\n    pub counterfeit: u8,\n}",1)
    need(raw!=types,"missing actual nominal record negative")
    wrong["rust_types"]=raw.decode();wrong["rust_types_sha256"]=sha(raw);wrong["records"][0]["rust_sha256"]=sha(raw)
    record=refuses(wrong,root,child,raw)
    wrong=copy.deepcopy(receipt);raw=child.replace(b".to_le_bytes()",b".to_be_bytes()",1)
    need(raw!=child,"missing actual endian direction negative")
    wrong["bodies"][1]["rust_fragment"]=raw.decode();wrong["bodies"][1]["rust_sha256"]=sha(raw)
    endian=refuses(wrong,root,raw,types)
    return {"formal_width":width,"empty_nominal_record":record,"stock_direction":endian}

def verify_durable_public_files(rows,repo):
    directory=Path(repo)/DURABLE_DIR
    need(directory.resolve(strict=True)==directory and directory.is_dir() and not directory.is_symlink() and
         {p.name for p in directory.iterdir()}==set(DURABLE_FILES)|{"provenance.json"},"different exact durable public generated source roster")
    def git_blob_at(path):
        result=run(["git","--no-replace-objects","cat-file","blob","HEAD:"+path],repo,None,30)
        need(result.returncode==0 and not result.stderr,"different exact durable Git source blob")
        return result.stdout
    for name,pin in DURABLE_FILES.items():
        path=physical(directory/name);raw=path.read_bytes()
        need(len(raw)==pin["bytes"] and sha(raw)==pin["sha256"] and raw==rows[name] and
             raw==git_blob_at(DURABLE_DIR+"/"+name),"different exact durable generated source vs authenticated prior artifact")
    path=physical(directory/"provenance.json");raw=path.read_bytes()
    need(len(raw)<=65536 and sha(raw)==PROVENANCE_SHA and raw==git_blob_at(DURABLE_DIR+"/provenance.json"),
         "different exact durable compact verified source provenance")
    provenance=json.loads(raw)
    need(provenance.get("source_proof_head")==SOURCE_PROOF_HEAD and provenance.get("artifact_id")==ARTIFACT_ID and
         provenance.get("artifact_sha256")==ARTIFACT_SHA and provenance.get("raw_zip_preserved") is False and
         provenance.get("generated_files")==DURABLE_FILES,"different exact durable generated-source evidence scope")
    return {"files":DURABLE_FILES,"provenance_sha256":sha(raw),"raw_zip_preserved":False}

def verify_retained_temporal_receipts(closure,root_decl,child_decl):
    rb,cb=closure["bodies"];ops=cb["instruction_rows"]
    root_app=one([o for o in rb["instruction_rows"] if o["op"]=="append"],"missing actual root append")
    root_ret=one(rb["returns"],"missing actual root return")
    need(rb["entry"]==root_app["block"]==root_ret["block"] and root_ret["inputs"]==root_app["results"],"different root append entry/return block")
    byplace={p["id"]:p for p in cb["place_rows"]}
    byvalue={v:o for o in ops for v in o["results"]}
    def before(a,b):return a["block"]==b["block"] and a["index"]<b["index"]
    def find(kind,source):
        need(child_decl.count(source)==1,"ambiguous actual source expression")
        start=8527+child_decl.index(source)
        return one([o for o in ops if o["op"]==kind and o["span"].get("known") is True and
            (o["span"].get("go_start"),o["span"].get("go_end"))==(start,start+len(source))],"missing exact child source operation")
    def load(v,symbol):
        o=byvalue.get(v)
        need(o is not None and o["op"]=="load" and len(o["places"])==1 and byplace[o["places"][0]].get("symbol")==symbol and byplace[o["places"][0]].get("kind")=="symbol",
             "different actual checked lexical slot load")
        return o
    def stores(symbol):
        return [o for o in ops if o["op"]=="store" and any(byplace[p].get("symbol")==symbol for p in o["places"])]
    dst=7;base=12
    length=find("len",b"len(dst)");cap=find("cap",b"cap(dst)");guard=find("binary",b"cap(dst) < base+16")
    bs=stores(base)
    need(len(bs)==1 and bs[0]["inputs"]==length["results"],"different complete child base slot store census")
    branch=one(cb["branches"],"missing original child growth branch")
    bound=byvalue[guard["inputs"][1]]
    need(cb["entry"]==branch["block"]==guard["block"] and branch["inputs"]==guard["results"] and
         before(load(length["inputs"][0],dst),length) and before(length,bs[0]) and
         before(bs[0],load(cap["inputs"][0],dst)) and before(load(cap["inputs"][0],dst),cap) and
         before(bs[0],load(bound["inputs"][0],base)) and before(load(bound["inputs"][0],base),bound) and
         before(cap,guard) and before(bound,guard) and before(byvalue[bound["inputs"][1]],bound),
         "different exact child entry/guard chronology")
    make=find("make",b"make([]byte, base, base+16)");cp=find("copy",b"copy(grown, dst)")
    alloc=one([o for o in ops if o["op"]=="store" and o["inputs"]==make["results"]],"missing actual allocation store")
    grown=byplace[alloc["places"][0]]["symbol"]
    need(make["block"]==branch["targets"][0] and before(make,alloc) and before(alloc,load(cp["inputs"][0],grown)) and
         before(load(cp["inputs"][0],grown),cp) and before(load(cp["inputs"][1],dst),cp),"different exact allocation/store/copy chronology")
    reslice=find("slice_view",b"dst[:base+16]")
    retained=one([o for o in stores(dst) if o["inputs"]==reslice["results"]],"missing actual retained reslice store")
    need(before(reslice,retained),"different actual child extension write")
    byte_stores=[]
    for i in range(4):
        raw=("dst[base+"+str(i)+"]").encode()
        start=8527+child_decl.index(raw);need(child_decl.count(raw)==1,"ambiguous original byte index")
        p=one([p for p in cb["place_rows"] if p.get("kind")=="index" and p["span"].get("go_start")==start and p["span"].get("go_end")==start+len(raw)],"missing actual original byte index place")
        store=one([o for o in ops if o["op"]=="store" and o["places"]==[p["id"]]],"missing actual original byte write")
        byte_stores.append((load(p["base"],dst),store))
    views=[find("slice_view",b"dst[base+4:base+8]"),find("slice_view",b"dst[base+8:base+16]")]
    samples=byte_stores+[(load(v["inputs"][0],dst),v) for v in views]
    need(all(before(retained,l) and before(l,use) for l,use in samples),"different actual post-reslice dst load chronology")
    return {"root_append_return_block":root_ret["block"],"child_guard_block":guard["block"],"base_store":[bs[0]["block"],bs[0]["index"]],
       "allocation_copy_indices":[make["index"],alloc["index"],load(cp["inputs"][0],grown)["index"],load(cp["inputs"][1],dst)["index"],cp["index"]],
       "reslice_store":[retained["block"],retained["index"]],"post_reslice_samples":[[l["index"],use["index"]] for l,use in samples]}
def temporal_controls(closure,root_decl,child_decl):
    actual=verify_retained_temporal_receipts(closure,root_decl,child_decl)
    def rejects(mutator,reason):
        q=copy.deepcopy(closure);mutator(q)
        try:verify_retained_temporal_receipts(q,root_decl,child_decl)
        except ProofError as e:need(str(e)==reason,"wrong temporal negative reason: "+str(e));return True
        raise ProofError("copied temporal receipt unexpectedly accepted")
    def entry(q):q["bodies"][1]["entry"]=actual["reslice_store"][0]
    def root_return(q):q["bodies"][0]["returns"][0]["block"]=99
    def allocation(q):
        ops=q["bodies"][1]["instruction_rows"];indices=actual["allocation_copy_indices"];block=one([o["block"] for o in ops if o["op"]=="make"],"missing copied allocation")
        a=one([o for o in ops if o["block"]==block and o["index"]==indices[1]],"missing copied allocation store")
        b=one([o for o in ops if o["block"]==block and o["index"]==indices[2]],"missing copied allocation load");a["index"],b["index"]=b["index"],a["index"]
    def hoist(q):
        ops=q["bodies"][1]["instruction_rows"];block,index=actual["reslice_store"];old=actual["post_reslice_samples"][0][0]
        a=one([o for o in ops if o["block"]==block and o["index"]==index],"missing copied reslice store")
        b=one([o for o in ops if o["block"]==block and o["index"]==old],"missing copied byte load");a["index"],b["index"]=b["index"],a["index"]
    def extra_base(q):
        ops=q["bodies"][1]["instruction_rows"];b,i=actual["base_store"]
        op=copy.deepcopy(one([o for o in ops if o["block"]==b and o["index"]==i],"missing copied base store"))
        op["index"]=999;ops.append(op)
    return {"actual":actual,"controls":{"child_entry":rejects(entry,"different exact child entry/guard chronology"),
       "allocation_order":rejects(allocation,"different exact allocation/store/copy chronology"),"post_reslice_load":rejects(hoist,"different actual post-reslice dst load chronology"),
       "root_return_block":rejects(root_return,"different root append entry/return block"),"base_store_census":rejects(extra_base,"different complete child base slot store census")}}
def expected_sources(rows,repo):
    need(sha(rows["RESULT.json"])==RESULT_SHA and len(rows["diagnostics.json"])==DIAGNOSTICS_BYTES and sha(rows["diagnostics.json"])==DIAGNOSTICS_SHA,"different prior actual source proof streams")
    need(all(len(rows[name])==pin["bytes"] and sha(rows[name])==pin["sha256"] for name,pin in FRAGMENT_FILES.items()),"different exact retained original fragment files")
    prior=json.loads(rows["RESULT.json"]);diag=json.loads(rows["diagnostics.json"])
    need(prior.get("outcome")=="original_two_owner_byte_functions_fragment_rendered_no_execution" and prior.get("compiler_stage")=="source" and
         prior.get("schema")=="rg-fresh-original-valuelog-summary-aad-two-owner-fragment/v1" and prior.get("compiler_parent")==SOURCE_COMPILER_PARENT and prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False and
         prior.get("observed_private_local_state")=={"status":"local_function_closure_checked","failure":""} and
         prior.get("observed_private_fragment_state")=={"status":"fragment_rendered","failure":""},"different actual source-only qualification")
    need(prior.get("diagnostics_sha256")==DIAGNOSTICS_SHA and prior.get("diagnostics_bytes")==DIAGNOSTICS_BYTES and len(prior.get("receipt_controls") or {})==7 and all(v is True for v in prior["receipt_controls"].values()),"different actual source controls")
    a=prior["archive_admission"];focus=a["focused_source_calls"];verified=focus["verified_local_function_closure"]
    need(a.get("diagnostic_roster_complete") is True and a.get("diagnostic_typechecked_packages")==74 and a.get("diagnostic_checked_declarations")==10539 and
         a.get("preflight_refused") is True and a.get("typecheck_started") is False and a.get("package_status_counts")=={"refused":40,"source_preflight_checked":34} and
         focus.get("root")==ROOT_ID and focus.get("sites")==8 and focus.get("bodies")==2 and focus.get("complete") is True and
         len(focus.get("actual_receipt_controls") or {})==4 and all(v is True for v in focus["actual_receipt_controls"].values()),"different actual checked owners and source closure")
    need(verified.get("root_frame",{}).get("instructions")==8 and verified.get("child_frame",{}).get("instructions")==77 and
         verified.get("direct_call",{}).get("inputs")==[1,2,3] and verified.get("stock_calls")==[
         {"callable":43,"instance":3,"scalar":52,"view":51,"width":4},{"callable":54,"instance":4,"scalar":63,"view":62,"width":8}],"different checked physical frame summary")
    need(diag.get("schema")=="go2rust-typed-ir-diagnostics/v1" and diag.get("status")=="failed" and diag.get("stage")=="source" and diag.get("graph_state")=="not_built" and diag.get("functions")==[] and diag.get("override_candidates")==[] and
         diag["archive_source_admission"].get("typecheck_started") is False,"different actual ordinary non-admission")
    need(not diag.get("emission") and diag["archive_source_admission"].get("diagnostic_local_fragment_append_profile")==HEAP_MODE and diag["archive_source_admission"].get("diagnostic_local_fragment") is True and diag["archive_source_admission"].get("diagnostic_local_body") is True,"different scoped private observation flags")
    actual=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    receipt=json.loads(rows["fragment.json"]);closure=actual["function_closure"]
    need(actual.get("status")=="local_function_closure_checked" and actual["fragment"].get("status")=="fragment_rendered" and
         actual["fragment"].get("function_closure_receipt")==receipt and len(closure.get("argument_sources") or [])==3,"different concrete retained raw diagnostic fragment")
    emitted=prior["generated_original"]
    need(emitted.get("artifact_files")==FRAGMENT_FILES and emitted.get("heap_profile")==HEAP_MODE and emitted.get("stock_record")==RECORD and
         emitted.get("startup_authority") is False and emitted.get("application_authority") is False and
         len(emitted.get("abi_controls") or {})==5 and all(v is True for v in emitted["abi_controls"].values()),"different actual source ABI qualification")
    need(prior.get("selected_local_tree")=={"roster_sha256":"55c5fb1b050f40536d66cc6a06e495a462001e967bdff9b189c45bc169df8875","selected_local_files":317,"tracked_files":315,"tracked_source_bytes":4334205},"different exact selected original source roster")
    root_decl=rows["original-root-declaration.go"];child_decl=rows["original-child-declaration.go"];constant=rows["original-package-constant.go"]
    need(git_blob(root_decl)==ROOT_DECL_BLOB and git_blob(child_decl)==CHILD_DECL_BLOB and git_blob(constant)==CONST_BLOB and
         focus["root_checked_declaration"].get("declaration_sha256")==sha(root_decl) and focus["child_checked_declaration"].get("declaration_sha256")==sha(child_decl) and
         verified["constant"].get("SHA256")==sha(constant),"different original exact pinned source declarations")
    original=prior["original"];child=original["child"];spec=original["physical_package_const_source"]
    need(original.get("commit")==PIN and original.get("tree")==TREE and original.get("go_blob")==ROOT_FILE_BLOB and child.get("go_blob")==CHILD_FILE_BLOB and
         original.get("declaration_source","").encode()==root_decl and child.get("declaration_source","").encode()==child_decl and
         (original.get("go_start"),original.get("go_end"),child.get("go_start"),child.get("go_end"))==(3265,3456,8527,8958) and
         spec.get("git_blob")==CONST_BLOB and (spec.get("start"),spec.get("end"))==(273,318) and spec.get("sha256")==sha(constant),"different physical original source pins")
    verify_fragment_abi(receipt,rows["root.rs"],rows["child.rs"],rows["go_memory_types.rs"])
    controls=abi_controls(receipt,rows["root.rs"],rows["child.rs"],rows["go_memory_types.rs"])
    precision={"emitted":verify_emitted_operand_chain(closure,rows["root.rs"],rows["child.rs"]),"temporal":temporal_controls(closure,root_decl,child_decl)}
    durable=verify_durable_public_files(rows,repo)
    native_files={"go.mod":b"module example.test/byteproof\n\ngo 1.26.3\n","child/child.go":b"package crypto\nimport \"encoding/binary\"\n"+child_decl+b"\n",
      "root/root.go":b"package root\nimport crypto \"example.test/byteproof/child\"\nconst (\n"+constant+b"\n)\n"+root_decl+b"\nfunc Run(dst []byte,fileID uint32,frameOffset uint64) []byte{return appendValueLogSummaryAAD(dst,fileID,frameOffset)}\n","main.go":GO_DRIVER.encode()}
    files={name:rows[name] for name in ("root.rs","child.rs","go_memory_types.rs","go_memory.rs","go_callable.rs")}
    driver=RUST_DRIVER
    for src,dest in (("@ROOT_MODULE@",ROOT_MODULE),("@ROOT_SYMBOL@",ROOT_SYMBOL),("@CHILD_MODULE@",CHILD_MODULE),("@CHILD_SYMBOL@",CHILD_SYMBOL),("@RUNTIME_MODULE@","")):
        need(src in driver,"missing exact caller ABI placeholder")
        driver=driver.replace(src,dest)
    need("@" not in driver,"unexpected caller ABI substitution")
    files["main.rs"]=driver.encode()
    return files,native_files,controls,precision,durable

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
    need(len(tables)==1 and all(t==cls for t in tables),"different retained generated heap class tables vs actual Go SDK")
    return files,[int(x) for x in cls.split(b",") if x.strip()]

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
    report = {"schema": "rg-original-two-owner-byte-fragment-runtime-continuation/v1",
              "outcome": "incomplete", "artifact_id": ARTIFACT_ID, "artifact_run": RUN_ID,
              "source_proof_head": SOURCE_PROOF_HEAD, "artifact_sha256": ARTIFACT_SHA,
              "original_package_startup_executed": False, "original_application_executed": False,
              "source_compiler_invoked": False}
    try:
        rows = read_artifact(artifact)
        repo=Path(__file__).resolve(strict=True).parents[2]
        sources,native_files,controls,precision,durable=expected_sources(rows,repo)
        report["durable_generated_source"]=durable
        report['abi_controls']=controls
        report["retained_precision_controls"]=precision
        
        native_root=out / 'native-source'
        native_root.mkdir(mode=0o700)
        for name,raw in native_files.items():
            target=native_root / name
            target.parent.mkdir(parents=True,exist_ok=True)
            with target.open('xb') as handle:handle.write(raw)
        report["source_receipts"] = {name: {"sha256": sha(raw), "bytes": len(raw)} for name, raw in sources.items()}
        report["native_source_receipts"]={name:{"sha256":sha(raw),"bytes":len(raw)} for name,raw in native_files.items()}
        report["prior_result_sha256"] = sha(rows["RESULT.json"])
        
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
        sdk,classes=verify_actual_sdk(go,go_env,out,sources["root.rs"])
        expected=expected_two_owner_parity(classes)
        report["expected"]={"rows":12,"bytes":len(expected),"sha256":sha(expected)}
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
        need(verify_actual_sdk(go,go_env,out,sources["root.rs"])==(sdk,classes),"actual stock/heap Go SDK source custody changed")
        for name, raw in sources.items():
            need(physical(out / name).read_bytes() == raw, "isolated source custody changed")
        for name,raw in native_files.items():
            need(physical(native_root / name).read_bytes()==raw,"isolated native original source changed")
        for label, binary in (("native", native_bin), ("debug", out / "rust-debug"), ("release", out / "rust-release")):
            need(digest_file(binary) == bins[label], "isolated executable custody changed")
        for name, row in linker.items():
            actual = physical(Path(row["path"]), executable=True)
            need((private / name).resolve(strict=True) == actual and digest_file(actual) ==
                 {"sha256": row["sha256"], "bytes": row["bytes"]}, "exact linker custody changed")
        need(digest_file(artifact) == {"sha256": ARTIFACT_SHA, "bytes": ARTIFACT_BYTES},
             "prior finalized artifact custody changed")
        need(verify_durable_public_files(rows,repo)==durable,"durable generated source custody changed")
        report["rust_build_and_run_go_free_path"] = True
        report["outcome"] = "actual_original_two_owner_byte_functions_isolated_native_rust_parity"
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
