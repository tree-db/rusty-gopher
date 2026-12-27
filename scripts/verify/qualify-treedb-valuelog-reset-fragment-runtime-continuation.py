#!/usr/bin/env python3
"""Runtime-only continuation of the authenticated original Reset mutation method fragment.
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

ARTIFACT_ID = 17987903191
RUN_ID = 52140764929
ARTIFACT_BYTES = 1453258
ARTIFACT_SHA = "e4528ab49b183c6df1ee6b16344826d82633fdc3ef1f71275172296edfadb5f62"
SOURCE_PROOF_HEAD = "182d5add1321f60842963dc4dd10863191132906"
SOURCE_COMPILER_PARENT = "e69fd485581218ec633546d0eab74c94a5e78874"
RESULT_SHA = "8fb6a11c5f6c7608e20ad9d9265cffca0e15929619f52cc8cb58494035ab4bb3"
DIAGNOSTICS_SHA = "27503657962cd3b06cdf7034a7655e9a158aaef4aa762a56f280c9720c46612a"
DIAGNOSTICS_BYTES = 9939063
ROOT_SHA = "7b2a01baffa47683106905f9b09b38a646e475f3f467c3cb03493aabb3bf736f"
TYPES_SHA = "853b355f5fefd96c29a4775043601b856c7d22f3ee1eae2985f10140c367232e"
RECEIPT_SHA = "a016ed51214ff0e017225377376576964762ae653c60c31ef121dfe4fc2cc85a"
RUNTIME_SHA = {"go_memory.rs":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"}
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
ROOT_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.Reset"
ROOT_SYMBOL = "s_1_g_Reset"
ORIGINAL_FILE_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"
PAGE_FILE_BLOB = "fa4c8cffe1867a3d27013114be62233a4c87cce7"
NATIVE_FILES = {
  "go.mod": "module treedb.dev\n\ngo 1.26.0\n",
  "engine/page/ptr.go": "package page\ntype ValuePtr struct {\n\tOffset uint64\n\tLength uint32\n\tFileID uint32\n}\n",
  "cmd/fragment/main.go": "package main\nimport \"treedb.dev/internal/valuelog\"\nfunc main(){valuelog.Run()}\n",
  "internal/valuelog/isolated.go": "package valuelog\nimport (\"fmt\"; \"treedb.dev/engine/page\")\ntype LeafFrameValuePtrEntry struct {\n\tSubIndex uint8\n\tPtrs     []page.ValuePtr\n}\ntype LeafFrameValuePtrSummary struct {\n\tK               uint8\n\tDistinctFileIDs []uint32\n\tEntries         []LeafFrameValuePtrEntry\n\tptrArena        []page.ValuePtr\n}\nfunc (s *LeafFrameValuePtrSummary) Reset() {\n\tif s == nil {\n\t\treturn\n\t}\n\ts.K = 0\n\ts.DistinctFileIDs = s.DistinctFileIDs[:0]\n\ts.Entries = s.Entries[:0]\n\ts.ptrArena = s.ptrArena[:0]\n}\n\nfunc hd[T any](s []T) string {return fmt.Sprintf(\"%t,%d,%d\",s==nil,len(s),cap(s))}\nfunc header(label string,s *LeafFrameValuePtrSummary){\n fmt.Printf(\"%s K=%d ids=%s entries=%s arena=%s\\n\",label,s.K,hd(s.DistinctFileIDs),hd(s.Entries),hd(s.ptrArena))\n}\nfunc ptr(o uint64,n,f uint32) page.ValuePtr{return page.ValuePtr{Offset:o,Length:n,FileID:f}}\nfunc point(p page.ValuePtr) string {return fmt.Sprintf(\"%d,%d,%d\",p.Offset,p.Length,p.FileID)}\nfunc Run(){\n var s *LeafFrameValuePtrSummary;s.Reset();fmt.Println(\"nil-receiver ok\")\n s=&LeafFrameValuePtrSummary{K:9};s.Reset();header(\"nil-fields\",s)\n s=&LeafFrameValuePtrSummary{K:8,DistinctFileIDs:make([]uint32,0),Entries:make([]LeafFrameValuePtrEntry,0),ptrArena:make([]page.ValuePtr,0)}\n s.Reset();header(\"zero-cap\",s)\n ids0:=[]uint32{21,22,23}\n arena0:=[]page.ValuePtr{ptr(301,1,31),ptr(302,2,32),ptr(303,3,33),ptr(304,4,34)}\n entries0:=[]LeafFrameValuePtrEntry{{5,arena0[0:1:2]},{6,arena0[2:3:4]}}\n s=&LeafFrameValuePtrSummary{K:7,DistinctFileIDs:ids0[:0],Entries:entries0[:0],ptrArena:arena0[:0]}\n s.Reset();header(\"empty-cap\",s)\n fmt.Printf(\"empty-cap-backing %d %d %d %d %s %s\\n\",s.DistinctFileIDs[:cap(s.DistinctFileIDs)][2],ids0[0],s.Entries[:cap(s.Entries)][1].SubIndex,entries0[0].SubIndex,point(s.ptrArena[:cap(s.ptrArena)][3]),point(arena0[0]))\n ids:=[]uint32{10,11,12,13,14,15}\n arena:=[]page.ValuePtr{ptr(10,1,101),ptr(20,2,102),ptr(30,3,103),ptr(40,4,104),ptr(50,5,105),ptr(60,6,106)}\n entries:=[]LeafFrameValuePtrEntry{{1,arena[0:1:2]},{2,arena[1:3:4]},{3,nil},{4,arena[3:4:5]},{5,arena[4:5:6]}}\n oldPtrs:=entries[1].Ptrs\n s=&LeafFrameValuePtrSummary{K:11,DistinctFileIDs:ids[1:4:5],Entries:entries[1:3:4],ptrArena:arena[2:4:5]}\n header(\"offset-before\",s)\n s.Reset();header(\"offset-reset\",s)\n fmt.Printf(\"offset-visible-backings %d,%d,%d,%d %d,%d,%d %s;%s;%s old=%s\\n\",\n  s.DistinctFileIDs[:cap(s.DistinctFileIDs)][0],s.DistinctFileIDs[:cap(s.DistinctFileIDs)][1],\n  s.DistinctFileIDs[:cap(s.DistinctFileIDs)][2],s.DistinctFileIDs[:cap(s.DistinctFileIDs)][3],\n  s.Entries[:cap(s.Entries)][0].SubIndex,s.Entries[:cap(s.Entries)][1].SubIndex,s.Entries[:cap(s.Entries)][2].SubIndex,\n  point(s.ptrArena[:cap(s.ptrArena)][0]),point(s.ptrArena[:cap(s.ptrArena)][1]),point(s.ptrArena[:cap(s.ptrArena)][2]),point(oldPtrs[1]))\n s.DistinctFileIDs=append(s.DistinctFileIDs,77)\n s.Entries=append(s.Entries,LeafFrameValuePtrEntry{9,arena[0:1:2]})\n s.ptrArena=append(s.ptrArena,ptr(90,9,900))\n header(\"append-header\",s)\n fmt.Printf(\"append-old %d,%d,%d %d,%d,%d %s;%s;%s old=%s nested=%s\\n\",\n  ids[0],ids[1],ids[5],entries[0].SubIndex,entries[1].SubIndex,entries[4].SubIndex,\n  point(arena[1]),point(arena[2]),point(arena[5]),point(oldPtrs[1]),point(entries[1].Ptrs[0]))\n ids[1]=88;entries[1].SubIndex=8;arena[2].Offset=99\n fmt.Printf(\"external-new %d %d %s old=%s\\n\",s.DistinctFileIDs[0],s.Entries[0].SubIndex,point(s.ptrArena[0]),point(oldPtrs[1]))\n s.Reset();header(\"second-reset\",s)\n fmt.Printf(\"second-backings %d %d %s old=%s tails=%d,%d,%s\\n\",\n  s.DistinctFileIDs[:cap(s.DistinctFileIDs)][0],s.Entries[:cap(s.Entries)][0].SubIndex,point(s.ptrArena[:cap(s.ptrArena)][0]),point(oldPtrs[1]),\n  s.DistinctFileIDs[:cap(s.DistinctFileIDs)][3],s.Entries[:cap(s.Entries)][2].SubIndex,point(s.ptrArena[:cap(s.ptrArena)][2]))\n}\n"
}
EXPECTED = "nil-receiver ok\nnil-fields K=0 ids=true,0,0 entries=true,0,0 arena=true,0,0\nzero-cap K=0 ids=false,0,0 entries=false,0,0 arena=false,0,0\nempty-cap K=0 ids=false,0,3 entries=false,0,2 arena=false,0,4\nempty-cap-backing 23 21 6 5 304,4,34 301,1,31\noffset-before K=11 ids=false,3,4 entries=false,2,3 arena=false,2,3\noffset-reset K=0 ids=false,0,4 entries=false,0,3 arena=false,0,3\noffset-visible-backings 11,12,13,14 2,3,4 30,3,103;40,4,104;50,5,105 old=30,3,103\nappend-header K=0 ids=false,1,4 entries=false,1,3 arena=false,1,3\nappend-old 10,77,15 1,9,5 20,2,102;90,9,900;60,6,106 old=90,9,900 nested=10,1,101\nexternal-new 88 8 99,9,900 old=99,9,900\nsecond-reset K=0 ids=false,0,4 entries=false,0,3 arena=false,0,3\nsecond-backings 88 8 99,9,900 old=99,9,900 tails=14,4,50,5,105\n".encode()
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
  "type ValuePtr struct": {
    "source": "type ValuePtr struct {\n\tOffset uint64\n\tLength uint32\n\tFileID uint32\n}",
    "blob": "739a273e382ebf5999e964f7f2e0895255a6af1b",
    "start": 2137,
    "end": 2206
  },
  "func (s *LeafFrameValuePtrSummary) Reset": {
    "source": "func (s *LeafFrameValuePtrSummary) Reset() {\n\tif s == nil {\n\t\treturn\n\t}\n\ts.K = 0\n\ts.DistinctFileIDs = s.DistinctFileIDs[:0]\n\ts.Entries = s.Entries[:0]\n\ts.ptrArena = s.ptrArena[:0]\n}",
    "blob": "1d507dbe80ba4bdfc9d9198640ef92ab8b0e0f75",
    "start": 1399,
    "end": 1580
  }
}
RUST_DRIVER = "#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nmod go_memory;\nmod go_memory_types;\nmod method;\nuse go_memory::{Ptr,Slice};\nuse go_memory_types::{@VALUE_PTR@ as ValuePtr,@ENTRY@ as Entry,@SUMMARY@ as Summary};\nfn hd<T:'static>(s:&Slice<T>)->String{format!(\"{},{},{}\",s.is_nil(),s.len(),s.cap())}\nfn header(label:&str,s:&Ptr<Summary>){\n let q=s.deref_place().load();\n println!(\"{} K={} ids={} entries={} arena={}\",label,q.f_0_g_K,hd(&q.f_1_g_DistinctFileIDs),hd(&q.f_2_g_Entries),hd(&q.f_3_g_ptrArena));\n}\nfn ptr(o:u64,n:u32,f:u32)->ValuePtr{ValuePtr{f_0_g_Offset:o,f_1_g_Length:n,f_2_g_FileID:f}}\nfn point(p:&ValuePtr)->String{format!(\"{},{},{}\",p.f_0_g_Offset,p.f_1_g_Length,p.f_2_g_FileID)}\nfn ent(i:u8,p:Slice<ValuePtr>)->Entry{Entry{f_0_g_SubIndex:i,f_1_g_Ptrs:p}}\nfn full<T:Clone+'static>(s:&Slice<T>)->Slice<T>{s.view(None,Some(s.cap()),None)}\nfn reset(s:&Ptr<Summary>){method::@METHOD@(s.clone())}\nfn main(){\n let s=Ptr::<Summary>::default();reset(&s);println!(\"nil-receiver ok\");\n let s=Ptr::new(Summary{f_0_g_K:9,..Summary::default()});reset(&s);header(\"nil-fields\",&s);\n let s=Ptr::new(Summary{f_0_g_K:8,f_1_g_DistinctFileIDs:Slice::literal(vec![]),f_2_g_Entries:Slice::literal(vec![]),f_3_g_ptrArena:Slice::literal(vec![])});\n reset(&s);header(\"zero-cap\",&s);\n let ids0=Slice::literal(vec![21,22,23]);\n let arena0=Slice::literal(vec![ptr(301,1,31),ptr(302,2,32),ptr(303,3,33),ptr(304,4,34)]);\n let entries0=Slice::literal(vec![ent(5,arena0.view(Some(0),Some(1),Some(2))),ent(6,arena0.view(Some(2),Some(3),Some(4)))]);\n let s=Ptr::new(Summary{f_0_g_K:7,f_1_g_DistinctFileIDs:ids0.view(None,Some(0),None),\n  f_2_g_Entries:entries0.view(None,Some(0),None),f_3_g_ptrArena:arena0.view(None,Some(0),None)});\n reset(&s);header(\"empty-cap\",&s);\n let q=s.deref_place().load();\n println!(\"empty-cap-backing {} {} {} {} {} {}\",full(&q.f_1_g_DistinctFileIDs).get(2),ids0.get(0),\n  full(&q.f_2_g_Entries).get(1).f_0_g_SubIndex,entries0.get(0).f_0_g_SubIndex,\n  point(&full(&q.f_3_g_ptrArena).get(3)),point(&arena0.get(0)));\n let ids=Slice::literal(vec![10,11,12,13,14,15]);\n let arena=Slice::literal(vec![ptr(10,1,101),ptr(20,2,102),ptr(30,3,103),ptr(40,4,104),ptr(50,5,105),ptr(60,6,106)]);\n let entries=Slice::literal(vec![ent(1,arena.view(Some(0),Some(1),Some(2))),ent(2,arena.view(Some(1),Some(3),Some(4))),\n  ent(3,Slice::default()),ent(4,arena.view(Some(3),Some(4),Some(5))),ent(5,arena.view(Some(4),Some(5),Some(6)))]);\n let old_ptrs=entries.get(1).f_1_g_Ptrs;\n let s=Ptr::new(Summary{f_0_g_K:11,f_1_g_DistinctFileIDs:ids.view(Some(1),Some(4),Some(5)),\n  f_2_g_Entries:entries.view(Some(1),Some(3),Some(4)),f_3_g_ptrArena:arena.view(Some(2),Some(4),Some(5))});\n header(\"offset-before\",&s);reset(&s);header(\"offset-reset\",&s);\n let q=s.deref_place().load();let d=full(&q.f_1_g_DistinctFileIDs);let e=full(&q.f_2_g_Entries);let a=full(&q.f_3_g_ptrArena);\n println!(\"offset-visible-backings {},{},{},{} {},{},{} {};{};{} old={}\",d.get(0),d.get(1),d.get(2),d.get(3),\n  e.get(0).f_0_g_SubIndex,e.get(1).f_0_g_SubIndex,e.get(2).f_0_g_SubIndex,point(&a.get(0)),point(&a.get(1)),point(&a.get(2)),point(&old_ptrs.get(1)));\n let mut q=s.deref_place().load();\n q.f_1_g_DistinctFileIDs=q.f_1_g_DistinctFileIDs.clone().append_values(vec![77],|_,_|panic!(\"unexpected external no-growth append\"));\n q.f_2_g_Entries=q.f_2_g_Entries.clone().append_values(vec![ent(9,arena.view(Some(0),Some(1),Some(2)))],|_,_|panic!(\"unexpected external no-growth append\"));\n q.f_3_g_ptrArena=q.f_3_g_ptrArena.clone().append_values(vec![ptr(90,9,900)],|_,_|panic!(\"unexpected external no-growth append\"));\n s.deref_place().store(q);header(\"append-header\",&s);\n println!(\"append-old {},{},{} {},{},{} {};{};{} old={} nested={}\",ids.get(0),ids.get(1),ids.get(5),\n  entries.get(0).f_0_g_SubIndex,entries.get(1).f_0_g_SubIndex,entries.get(4).f_0_g_SubIndex,\n  point(&arena.get(1)),point(&arena.get(2)),point(&arena.get(5)),point(&old_ptrs.get(1)),point(&entries.get(1).f_1_g_Ptrs.get(0)));\n ids.set(1,88);\n let mut e=entries.get(1);e.f_0_g_SubIndex=8;entries.set(1,e);\n let mut a=arena.get(2);a.f_0_g_Offset=99;arena.set(2,a);\n let q=s.deref_place().load();\n println!(\"external-new {} {} {} old={}\",q.f_1_g_DistinctFileIDs.get(0),q.f_2_g_Entries.get(0).f_0_g_SubIndex,point(&q.f_3_g_ptrArena.get(0)),point(&old_ptrs.get(1)));\n reset(&s);header(\"second-reset\",&s);\n let q=s.deref_place().load();let d=full(&q.f_1_g_DistinctFileIDs);let e=full(&q.f_2_g_Entries);let a=full(&q.f_3_g_ptrArena);\n println!(\"second-backings {} {} {} old={} tails={},{},{}\",d.get(0),e.get(0).f_0_g_SubIndex,point(&a.get(0)),\n  point(&old_ptrs.get(1)),d.get(3),e.get(2).f_0_g_SubIndex,point(&a.get(2)));\n}\n"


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
    wanted={"RESULT.json":8<<20,"diagnostics.json":16<<20,"fragment-proof/method-fragment.json":2<<20,
            "fragment-proof/method.rs":64<<10,"fragment-proof/go_memory_types.rs":64<<10}
    wanted.update({"fragment-proof/"+name:512<<10 for name in RUNTIME_SHA})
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
            need(item.is_dir() and name=="fragment-proof/" or not item.is_dir() and name in allowed and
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


def verify_method_abi(receipt,method,types):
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
    need(named[recv_name]["rust_name"]=="Record_3" and
         receipt.get("receiver")=={"go_type":"*"+recv_name,"rust_type":receiver_type} and
         receipt.get("params")==[] and receipt.get("results")==[],
         "different exact independent zero-argument receiver/void ABI")
    need(receipt.get("rust_symbol")==ROOT_SYMBOL and receipt.get("rust_fragment")==method.decode() and
         receipt.get("rust_sha256")==sha(method),"different actual method source receipt")
    signature=r"pub fn "+re.escape(ROOT_SYMBOL)+r"\(mut [A-Za-z_][A-Za-z0-9_]*: "+re.escape(receiver_type)+r"\) -> \(\) \{"
    need(re.fullmatch(signature,method.decode().splitlines()[0]) is not None,
         "different independently expected full actual emitted Reset signature")
    need(method.count(b".view(")==3 and method.count(b".store(")>=4 and
         set(re.findall(rb"crate::([A-Za-z_][A-Za-z0-9_]*)::",method))=={b"go_memory",b"go_memory_types"},
         "different exact actual retained Reset renderer module/descriptor scope")
    return {name:named[name]["rust_name"] for name in expected}


def abi_controls(receipt,method,types):
    def refused(r,m,t):
        try:verify_method_abi(r,m,t)
        except ProofError:return True
        raise ProofError("self-consistent counterfeit original Reset ABI accepted")
    wrong=copy.deepcopy(receipt)
    old=wrong["receiver"]["rust_type"]
    new=old.replace("Record_3","Record_999",1)
    raw=method.replace(old.encode(),new.encode(),1)
    need(raw!=method,"missing exact receiver nominal ABI control")
    wrong["receiver"]["rust_type"]=new
    wrong["rust_fragment"]=raw.decode();wrong["rust_sha256"]=sha(raw)
    recv=refused(wrong,raw,types)
    wrong=copy.deepcopy(receipt)
    first=method.decode().splitlines()[0]
    changed=first.replace(" -> () {"," -> u8 {",1)
    raw=method.decode().replace(first,changed,1).encode()
    need(raw!=method,"missing exact void result ABI control")
    wrong["results"]=[{"go_type":"uint8","rust_type":"u8"}]
    wrong["rust_fragment"]=raw.decode();wrong["rust_sha256"]=sha(raw)
    result=refused(wrong,raw,types)
    wrong=copy.deepcopy(receipt)
    row=one([r for r in wrong["records"] if r.get("go_type")=="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary" and r.get("go_owner")],"missing exact named summary field control")
    field=one([f for f in row["fields"] if f.get("go_name")=="K"],"missing exact scalar K field")
    start=types.decode().index("pub struct "+row["rust_name"]+" {")
    end=types.decode().index("}\n",start)+2
    record_start=types.decode().rfind("#[allow(non_camel_case_types)]",0,start)
    old_record=types.decode()[record_start:end]
    changed_record=old_record.replace("f_0_g_K: u8","f_0_g_K: u16",1)
    need(changed_record!=old_record,"missing exact nominal field ABI counterfeit")
    field["rust_type"]="u16";row["rust_sha256"]=sha(changed_record.encode())
    changed_types=types.decode().replace(old_record,changed_record,1).encode()
    wrong["rust_types"]=changed_types.decode();wrong["rust_types_sha256"]=sha(changed_types)
    scalar=refused(wrong,method,changed_types)
    return {"receiver_nominal":recv,"void_result":result,"scalar_field_width":scalar}


PREPARED_STATUSES = ("source_typechecked","source_typechecked_declaration_census_refused","blocked_by_dependency","source_typecheck_refused")


def verify_prepared_local_parser(rows,selection):
    local={row["import"]:row for row in selection["roster"] if row["main_module"]}
    pins,sizes=selection["local_source_pins"],selection["local_source_sizes"]
    counts=dict.fromkeys(PREPARED_STATUSES,0)
    for row in rows:
        name,status=row.get("package"),row.get("status")
        if name not in local or status not in counts:
            continue
        counts[status]+=1
        prefix=name.removeprefix("treedb.dev").lstrip("/")
        need(name=="treedb.dev" or name.startswith("treedb.dev/"),"different local selected parser owner")
        expected={}
        for leaf in local[name]["go_files"]:
            path=(PurePosixPath(prefix)/leaf).as_posix()
            need(path in pins and path in sizes and path not in expected,"different selected local parser file pin")
            expected[path]={"go_file":path,"sha256":pins[path],"bytes":sizes[path]}
        actual={}
        for item in row.get("sources") or []:
            path=item.get("go_file")
            need(path not in actual and path in expected and item==expected[path],
                 "different prepared local parser path/digest/size")
            actual[path]=item
        need(actual==expected,"incomplete prepared local parser file inventory")
    return counts


def verify_raw_mutation_place_types(raw,mutation):
    rows=raw["place_rows"]
    by_place={p["id"]:p for p in rows}
    need(len(by_place)==len(rows)==22,"different exact raw Reset place roster")
    recv=raw["receiver"]["type"]
    need(recv=="*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary","different exact raw Reset receiver type")
    for row in mutation["writes"]:
        places=[row["destination_place"]]
        if row["same_slice_header_base"]:places.append(row["previous_place"])
        for pid in places:
            field=by_place.get(pid)
            need(isinstance(field,dict) and field.get("kind")=="field" and
                 field.get("field_path")==[row["field_ordinal"]] and field.get("type")==row["go_type"],
                 "different exact typed receiver field place")
            parent=by_place.get(field.get("parent"))
            need(isinstance(parent,dict) and parent.get("kind")=="deref" and parent.get("type")==recv[1:] and
                 parent.get("base") and not parent.get("parent"),
                 "different exact typed receiver dereference parent")
    return True


def retained_precision_controls(checked,selection,raw,mutation):
    counts=verify_prepared_local_parser(checked["packages"],selection)
    need(sum(counts.values())>0,"missing actual prepared local parser roster")
    local={row["import"] for row in selection["roster"] if row["main_module"]}
    sample=next((row for row in checked["packages"] if row.get("package") in local and
                 row.get("status") in PREPARED_STATUSES and row.get("sources")),None)
    need(sample is not None,"missing actual prepared parser row control")
    def refused(call):
        try:call()
        except ProofError:return True
        raise ProofError("copied prepared source/field type counterexample accepted")
    negatives={}
    # Actual complete selected source may stay entirely typechecked. These
    # copied status controls cover the adjacent prepared-but-failed path
    # without claiming a new actual source failure or compiler replay.
    for status in ("blocked_by_dependency","source_typecheck_refused"):
        sample_status=copy.deepcopy(sample);sample_status["status"]=status
        need(verify_prepared_local_parser([sample_status],selection)[status]==1,"different prepared-status positive control")
        for kind in ("missing","digest","size"):
            wrong=copy.deepcopy(sample_status)
            if kind=="missing":wrong["sources"].pop()
            elif kind=="digest":wrong["sources"][0]["sha256"]="0"*64
            else:wrong["sources"][0]["bytes"]+=1
            negatives[status+"_"+kind]=refused(lambda:verify_prepared_local_parser([wrong],selection))
    verify_raw_mutation_place_types(raw,mutation)
    # Copy only the retained local frame, not the entire large diagnostics.
    wrong=copy.deepcopy(raw);field=one([p for p in wrong["place_rows"] if p["id"]==mutation["writes"][1]["previous_place"]],"missing same-field descriptor type control")
    field["type"]="uint8"
    negatives["wrong_field_place_type"]=refused(lambda:verify_raw_mutation_place_types(wrong,mutation))
    wrong=copy.deepcopy(raw);field=one([p for p in wrong["place_rows"] if p["id"]==mutation["writes"][2]["destination_place"]],"missing receiver parent control")
    parent=one([p for p in wrong["place_rows"] if p["id"]==field["parent"]],"missing receiver parent deref control")
    parent["type"]="uint8"
    negatives["wrong_dereference_type"]=refused(lambda:verify_raw_mutation_place_types(wrong,mutation))
    return counts,negatives


def expected_sources(rows):
    need(sha(rows["RESULT.json"])==RESULT_SHA and sha(rows["diagnostics.json"])==DIAGNOSTICS_SHA and
         len(rows["diagnostics.json"])==DIAGNOSTICS_BYTES and sha(rows["method-fragment.json"])==RECEIPT_SHA,
         "different exact prior finalized Reset source and receipt hashes")
    prior=json.loads(rows["RESULT.json"]);diagnostic=json.loads(rows["diagnostics.json"]);receipt=json.loads(rows["method-fragment.json"])
    need(prior.get("schema")=="rg-fresh-original-valuelog-reset-fragment/v1" and prior.get("compiler_parent")==SOURCE_COMPILER_PARENT and
         prior.get("outcome")=="original_reset_method_fragment_rendered_no_execution" and prior.get("compiler_stage")=="source" and
         prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False and
         prior.get("compiler",{}).get("status")==2 and prior.get("diagnostics_sha256")==DIAGNOSTICS_SHA and
         prior.get("diagnostics_bytes")==DIAGNOSTICS_BYTES,
         "different actual measured source-only Reset result")
    need(prior.get("receipt_controls")=={"local_pin_identity":True,"missing_parser_file":True,"wrong_parser_digest":True,"wrong_parser_size":True},
         "different independently selected source controls")
    original=prior["original"]
    need(original.get("commit")==PIN and original.get("tree")==TREE and original.get("go_file")=="internal/valuelog/vptr_summary.go" and
         original.get("go_blob")==ORIGINAL_FILE_BLOB and original.get("go_sha256")=="912da1c1cfa8077cecf6336849b09ee5135d139a2703a0b446c2da3177396b04",
         "different exact selected original physical source")
    root_decl=DECLARATIONS["func (s *LeafFrameValuePtrSummary) Reset"]
    src=root_decl["source"].encode()
    need(original.get("go_start")==root_decl["start"] and original.get("go_end")==root_decl["end"] and
         original.get("declaration_sha256")==sha(src) and original.get("body_sha256")==sha(src[src.index(b"{"):]),
         "different actual original Reset body hash")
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
    need(original.get("nominal_type_sources")==expected_nominals,"different exact pinned original complete nominal declarations")
    selection=prior["selection"];selected=selection["local_source_pins"]
    need(selected.get("internal/valuelog/vptr_summary.go")==original["go_sha256"] and isinstance(selected.get("engine/page/page.go"),str) and
         len(selected["engine/page/page.go"])==64 and selection.get("package_count")==209 and
         selection.get("external_module_count")==11 and selection.get("external_package_rows")==48 and
         prior.get("selected_local_tree")=={"roster_sha256":"2a835f3aa18ca51d5054c0b91de9035e132d0768fd802647222811293d567051",
           "selected_local_files":316,"tracked_files":315,"tracked_source_bytes":4334205},
         "different exact measured selected pinned original source roster")
    admission=prior["archive_admission"];local=admission["focused_local_ir"];summary=admission["focused_method_fragment"]
    need(admission.get("diagnostic_roster_complete") is True and admission.get("diagnostic_typechecked_packages")==74 and
         admission.get("diagnostic_checked_declarations")==10538 and admission.get("typecheck_started") is False and admission.get("preflight_refused") is True and
         admission.get("package_status_counts")=={"refused":40,"source_preflight_checked":34} and
         admission.get("module_status_counts")=={"manifest_authenticated":11} and
         admission.get("actual_receipt_controls")==dict.fromkeys(("emitted_void_abi","ordered_nil_branch","sibling_previous_descriptor","wrong_slice_bound","wrong_source_span","wrong_zero_payload"),True),
         "different actual measured source/IR controls")
    need(local.get("status")=="local_ir_checked" and local.get("checked") is True and local.get("root")==ROOT_ID and
         local.get("startup_authority") is False and local.get("emission_authority") is False and
         tuple(local[k] for k in ("blocks","instructions","values","places"))==(4,23,19,22) and
         local.get("receiver")=={"index":-1,"name":"s","span":{"go_end":1406,"go_start":1405,"known":True},"symbol":2,
               "type":"*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"},
         "different actual exact checked local Reset frame")
    mutation=local["mutation"]
    need(mutation.get("schema")=="go2rust-archive-diagnostic-focused-receiver-mutation/v1" and
         mutation.get("guard_block")==1 and mutation.get("nil_predicate")==2 and mutation.get("nil_return_block")==2 and
         mutation.get("nonnil_target")==3 and mutation.get("final_return_block")==4 and
         mutation.get("startup_authority") is False and mutation.get("emission_authority") is False and
         mutation.get("nil_guard")=={"go_end":1456,"go_start":1448,"known":True},
         "different actual guarded receiver mutation")
    writes=mutation.get("writes")
    expected_writes=[
      ("K","uint8","scalar_zero",0,4,3,4,4,2,False),
      ("DistinctFileIDs","[]uint32","same_slice_zero_length",1,7,5,9,8,8,True),
      ("Entries","[]treedb.dev/internal/valuelog.LeafFrameValuePtrEntry","same_slice_zero_length",2,13,10,14,13,14,True),
      ("ptrArena","[]treedb.dev/engine/page.ValuePtr","same_slice_zero_length",3,19,15,19,18,20,True)]
    need(isinstance(writes,list) and len(writes)==4,"different exact four receiver writes")
    for row,expect in zip(writes,expected_writes):
        need(tuple(row[k] for k in ("field","go_type","kind","field_ordinal","destination_place","receiver_value","stored_value","zero_value","store_index","same_slice_header_base"))==expect and
             row["store_block"]==4,"different actual original receiver mutation row")
        if row["same_slice_header_base"]:
            need(row["previous_place"]!=row["destination_place"] and row["previous_descriptor"]>0,
                 "different actual prior descriptor source custody")
    need([(r["previous_place"],r["previous_descriptor"]) for r in writes[1:]]==[(10,7),(16,12),(22,17)],
         "different exact retained same-field slice descriptor IDs")
    need(diagnostic.get("stage")=="source" and diagnostic.get("graph_state")=="not_built" and diagnostic.get("functions")==[] and
         diagnostic.get("override_candidates")==[] and not diagnostic.get("emission") and
         diagnostic["archive_source_admission"].get("typecheck_started") is False,"different ordinary source-stage non-admission")
    checked=diagnostic["archive_source_admission"]["diagnostic_checked_source"]
    actual=checked["focused_source_calls"]["local_body"]
    need(actual["fragment"].get("status")=="fragment_rendered" and actual["fragment"].get("mutation_method_receipt")==receipt and
         actual["method_mutation"]==mutation==receipt.get("method_mutation")==summary.get("method_mutation") and
         actual["declaration"]==receipt.get("declaration") and actual["declaration"]["id"]==ROOT_ID,
         "different exact retained raw mutation receipt / source declaration custody")
    need(receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         receipt.get("metadata_only_types",[])==[], "different explicit private fragment authority")
    method,types=rows["method.rs"],rows["go_memory_types.rs"]
    fragment_hashes={"method.rs":ROOT_SHA,"go_memory_types.rs":TYPES_SHA,"method-fragment.json":RECEIPT_SHA,**RUNTIME_SHA}
    need(summary.get("status")=="fragment_rendered" and summary.get("asset_directory")=="fragment-proof" and
         summary.get("rust_sha256")==ROOT_SHA and summary.get("rust_types_sha256")==TYPES_SHA and
         summary.get("method_fragment_json_sha256")==RECEIPT_SHA and summary.get("rust_symbol")==ROOT_SYMBOL and
         set(rows)==set(fragment_hashes)|{"RESULT.json","diagnostics.json"} and all(sha(rows[n])==v for n,v in fragment_hashes.items()),
         "different exact retained complete Reset asset hashes")
    assets=[{"path":name,"sha256":digest} for name,digest in RUNTIME_SHA.items()]
    need(receipt.get("runtime_assets")==summary.get("runtime_assets")==assets and
         summary.get("runtime_sources")==[{"asset":"go_memory.rs","source_git_blob":"9a2453b43cde07f10468294e8a01f75e20b13665",
                                         "source_path":"internal/compiler/runtime/go_memory.rs"}] and
         git_blob(rows["go_memory.rs"])=="9a2453b43cde07f10468294e8a01f75e20b13665",
         "different exact retained embedded memory runtime source custody")
    prepared_counts,precision=retained_precision_controls(checked,selection,actual,mutation)
    names=verify_method_abi(receipt,method,types)
    controls=abi_controls(receipt,method,types)
    files={"method.rs":method,"go_memory_types.rs":types,**{name:rows[name] for name in RUNTIME_SHA}}
    driver=RUST_DRIVER
    for mark,value in {"@METHOD@":ROOT_SYMBOL,"@VALUE_PTR@":names["treedb.dev/engine/page.ValuePtr"],
                       "@ENTRY@":names["treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"],
                       "@SUMMARY@":names["treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"]}.items():
        need(mark in driver,"missing exact isolated caller ABI substitution");driver=driver.replace(mark,value)
    need("@" not in driver,"unexpected unresolved caller ABI substitution")
    files["main.rs"]=driver.encode()
    return files,controls,prepared_counts,precision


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
         all(re.fullmatch(r"[0-9a-f]{64}",x) for x in (ARTIFACT_SHA,ROOT_SHA,TYPES_SHA,RECEIPT_SHA,RESULT_SHA,DIAGNOSTICS_SHA,*RUNTIME_SHA.values())),"unmeasured draft artifact pins")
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
    report = {"schema": "rg-original-valuelog-reset-fragment-runtime-continuation/v1",
              "outcome": "incomplete", "artifact_id": ARTIFACT_ID, "artifact_run": RUN_ID,
              "source_proof_head": SOURCE_PROOF_HEAD, "artifact_sha256": ARTIFACT_SHA,
              "original_package_startup_executed": False, "original_application_executed": False,
              "source_compiler_invoked": False}
    try:
        rows = read_artifact(artifact)
        sources, controls, prepared_counts, precision=expected_sources(rows)
        report['abi_controls']=controls
        report["prepared_local_parser_status_counts"]=prepared_counts
        report["retained_precision_controls"]=precision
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
        report["expected"] = {"rows": 13, "bytes": len(expected), "sha256": sha(expected)}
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
        report["outcome"] = "actual_original_reset_method_fragment_isolated_native_rust_parity"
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
