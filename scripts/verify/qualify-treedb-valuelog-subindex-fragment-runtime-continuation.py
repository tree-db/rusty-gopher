#!/usr/bin/env python3
"""Runtime-only continuation of the authenticated original SubIndex method fragment.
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

# Exact values substituted only once actual frozen source proof finishes.
ARTIFACT_ID = 17977124552
RUN_ID = 52113962917
ARTIFACT_BYTES = 43929
ARTIFACT_SHA = "40ce66a2b0540e4e4369bba7e2cc3c4454431fcb62889a86451d4fb1cf87d357"
SOURCE_PROOF_HEAD = "9686f505d8c5c4fc543027b04dca5361ef7e2ad7"
SOURCE_COMPILER_PARENT = "5976f10348fdd8feddf0cdf45694a0cb98d62d8d"
METHOD_SHA = "fe1c37a7645ba974b2188bfca63ea1d06209f6999889d534ca9c14340d67320b"
TYPES_SHA = "cda8185828ee77b3439b79c91b1e8e2f826b835f3e1363e066e2d96bc443de3a"
RECEIPT_SHA = "d0747d701db7118a29377e62edafcc8c69894a5fdefd4a01cebc54d9f9e6e028"
RESULT_SHA = "62e4873b3a0b6f1d678c0367d7a7c087a2bcc9fe99b22076a088b96f60eebe10"
TREE = "71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
PIN = "2981ed978647a4c197912596e2581eec663cd9fd"
ROOT_ID = "go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.SubIndexPtrs"
ORIGINAL_FILE_BLOB = "0b2720966b72bc39300b9f573d246348a455c1a4"
PAGE_FILE_BLOB = "fa4c8cffe1867a3d27013114be62233a4c87cce7"
NATIVE_FILES = {
  "go.mod": "module treedb.dev\n\ngo 1.26.0\n",
  "engine/page/ptr.go": "package page\ntype ValuePtr struct {\n\tOffset uint64\n\tLength uint32\n\tFileID uint32\n}\n",
  "internal/valuelog/isolated.go": "package valuelog\nimport (\n \"fmt\"\n \"treedb.dev/engine/page\"\n)\ntype LeafFrameValuePtrEntry struct {\n\tSubIndex uint8\n\tPtrs     []page.ValuePtr\n}\ntype LeafFrameValuePtrSummary struct {\n\tK               uint8\n\tDistinctFileIDs []uint32\n\tEntries         []LeafFrameValuePtrEntry\n\tptrArena        []page.ValuePtr\n}\nfunc (s *LeafFrameValuePtrSummary) SubIndexPtrs(subIndex uint8) []page.ValuePtr {\n\tif s == nil || len(s.Entries) == 0 {\n\t\treturn nil\n\t}\n\tlo, hi := 0, len(s.Entries)\n\tfor lo < hi {\n\t\tmid := int(uint(lo+hi) >> 1)\n\t\tif s.Entries[mid].SubIndex < subIndex {\n\t\t\tlo = mid + 1\n\t\t} else {\n\t\t\thi = mid\n\t\t}\n\t}\n\tif lo < len(s.Entries) && s.Entries[lo].SubIndex == subIndex {\n\t\treturn s.Entries[lo].Ptrs\n\t}\n\treturn nil\n}\n\nfunc printRow(label string, r []page.ValuePtr) {\n fmt.Printf(\"%s %t %d %d\",label,r==nil,len(r),cap(r))\n for _,p:=range r { fmt.Printf(\" %d,%d,%d\",p.Offset,p.Length,p.FileID) }\n fmt.Println()\n}\n\nfunc Run() {\n var absent *LeafFrameValuePtrSummary\n printRow(\"nil-receiver\",absent.SubIndexPtrs(1))\n printRow(\"nil-entries\",(&LeafFrameValuePtrSummary{}).SubIndexPtrs(1))\n printRow(\"empty-entries\",(&LeafFrameValuePtrSummary{Entries:[]LeafFrameValuePtrEntry{}}).SubIndexPtrs(1))\n arena:=[]page.ValuePtr{{10,1,101},{20,2,102},{30,3,103},{40,4,104},{50,5,105}}\n s:=&LeafFrameValuePtrSummary{K:255,DistinctFileIDs:[]uint32{101,102,103,104,105},Entries:[]LeafFrameValuePtrEntry{\n   {1,arena[1:3:4]}, {4,nil}, {7,arena[3:3:5]}, {250,arena[4:5:5]},\n },ptrArena:arena}\n for _,x:=range []uint8{0,1,2,4,6,7,8,249,250,251,255} { printRow(fmt.Sprintf(\"seek-%d\",x),s.SubIndexPtrs(x)) }\n r:=s.SubIndexPtrs(1)\n r[0].Offset=2020\n printRow(\"return-mutates-owner\",s.Entries[0].Ptrs)\n s.ptrArena[2].Length=303\n printRow(\"owner-mutates-return\",r)\n r2:=r[:3]\n printRow(\"capacity-tail\",r2)\n r2[2].FileID=404\n printRow(\"capacity-alias-owner\",s.ptrArena[3:4:5])\n printRow(\"end-hit\",s.SubIndexPtrs(250))\n printRow(\"empty-hit\",s.SubIndexPtrs(7))\n}\n",
  "cmd/fragment/main.go": "package main\nimport \"treedb.dev/internal/valuelog\"\nfunc main(){valuelog.Run()}\n"
}
EXPECTED = "nil-receiver true 0 0\nnil-entries true 0 0\nempty-entries true 0 0\nseek-0 true 0 0\nseek-1 false 2 3 20,2,102 30,3,103\nseek-2 true 0 0\nseek-4 true 0 0\nseek-6 true 0 0\nseek-7 false 0 2\nseek-8 true 0 0\nseek-249 true 0 0\nseek-250 false 1 1 50,5,105\nseek-251 true 0 0\nseek-255 true 0 0\nreturn-mutates-owner false 2 3 2020,2,102 30,3,103\nowner-mutates-return false 2 3 2020,2,102 30,303,103\ncapacity-tail false 3 3 2020,2,102 30,303,103 40,4,104\ncapacity-alias-owner false 1 2 40,4,404\nend-hit false 1 1 50,5,105\nempty-hit false 0 2\n".encode()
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
  }
}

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
    need(digest_file(path)=={"sha256":ARTIFACT_SHA,"bytes":ARTIFACT_BYTES},"different finalized prior source proof")
    wanted={"RESULT.json":8<<20,"method-fragment.json":1<<20,"method.rs":64<<10,"go_memory_types.rs":64<<10,
            "go_memory.rs":64<<10,"typed_ir_runtime.rs":1<<20}
    with zipfile.ZipFile(path,"r") as archive:
        info=archive.infolist()
        need(0<len(info)<=128,"different bounded prior artifact inventory")
        names={}
        total=0
        for item in info:
            name=item.filename
            p=PurePosixPath(name)
            need(name and not p.is_absolute() and ".." not in p.parts and "\\" not in name and
                 name not in names and not item.flag_bits&1 and item.file_size>=0,"invalid finalized artifact member")
            mode=item.external_attr>>16
            need(item.is_dir() or stat.S_IFMT(mode) in (0,stat.S_IFREG),"nonregular finalized proof member")
            total+=item.file_size
            need(total<=128*1024*1024,"finalized proof archive exceeds bound")
            names[name]=item
        out={}
        for name,limit in wanted.items():
            item=names.get(name)
            if item is None and name=="typed_ir_runtime.rs":continue
            need(item is not None and not item.is_dir() and 0<item.file_size<=limit,"missing exact retained proof member: "+name)
            raw=archive.read(item)
            need(len(raw)==item.file_size,"different finalized proof member extent")
            out[name]=raw
    return out

def expected_sources(rows):
    need(sha(rows["RESULT.json"])==RESULT_SHA and sha(rows["method-fragment.json"])==RECEIPT_SHA,
         "different exact prior complete source or method receipt")
    prior=json.loads(rows["RESULT.json"])
    receipt=json.loads(rows["method-fragment.json"])
    # Specific actual prior result schema/hash/outcome and complete original
    # source/IR/fragment/asset receipt fields repinned after frozen source run.
    need(prior.get("schema")=="rg-retained-original-valuelog-subindex-fragment-verification/v1" and
         prior.get("prior_compiler_parent")==SOURCE_COMPILER_PARENT and
         prior.get("prior_witness_head")=="c169a5140d52c59c3a3417ce6965fe28fd5c48fe" and
         prior.get("prior_witness_tree")=="2f0885edfdbc0be1fc22688fc8b21a6a68fa438e" and
         prior.get("prior_artifact")=={"id":17976959092,"bytes":1438627,"sha256":"0ceb46fd8ab45575ff96dd0e780228c01810aabebfcfaf000b8295b5903e9aaa"} and
         prior.get("prior_result_sha256")=="a03e3477f28a52e688e927aae5f7e9c0de43b47daef3d09ec56e0871ddfeec40" and
         prior.get("retained_fragment_observation_before_verification")=={"status":"fragment_rendered","failure":None} and
         prior.get("outcome")=="retained_original_method_fragment_verified_no_execution" and
         prior.get("source_compiler_reexecuted") is False and prior.get("ordinary_project_emitted") is False and
         prior.get("native_original_executed") is False and prior.get("rust_application_built_or_executed") is False,
         "different original generated method source status")
    original=prior["original"]
    need(original.get("commit")==PIN and original.get("tree")==TREE and
         original.get("go_file")=="internal/valuelog/vptr_summary.go" and original.get("go_blob")==ORIGINAL_FILE_BLOB,
         "different exact original source file")
    d=DECLARATIONS["func (s *LeafFrameValuePtrSummary) SubIndexPtrs"]
    need(original.get("go_start")==d["start"] and original.get("go_end")==d["end"] and
         original.get("declaration_sha256")==sha(d["source"].encode()),"different original method source identity")
    expected_nominals=[]
    for name,row in DECLARATIONS.items():
        src=row["source"].encode()
        need(git_blob(src)==row["blob"],"different independent exact source declaration "+name)
        target="engine/page/ptr.go" if name=="type ValuePtr struct" else "internal/valuelog/isolated.go"
        need(NATIVE_FILES[target].encode().count(src)==1,"missing exact native original declaration")
        if name.startswith("type "):
            is_page=name=="type ValuePtr struct"
            go_name=name.split(" ")[1]
            expected_nominals.append({"go_type":("treedb.dev/engine/page." if is_page else "treedb.dev/internal/valuelog.")+go_name,
                "go_file":"engine/page/page.go" if is_page else "internal/valuelog/vptr_summary.go","go_start":row["start"],"go_end":row["end"],
                "declaration_git_blob":row["blob"],"declaration_sha256":sha(src),"file_git_blob":PAGE_FILE_BLOB if is_page else ORIGINAL_FILE_BLOB})
    need(original.get("nominal_type_sources")==expected_nominals,"different exact prior checked original nominal source declarations")
    selected=prior["selection"]["local_source_pins"]
    need(selected.get("internal/valuelog/vptr_summary.go")==original.get("go_sha256") and
         isinstance(selected.get("engine/page/page.go"),str) and len(selected["engine/page/page.go"])==64,
         "missing exact selected original source roster for native type and method")
    method,types=rows["method.rs"],rows["go_memory_types.rs"]
    need(receipt["declaration"]["id"]==ROOT_ID and receipt["declaration"]["declaration_sha256"]==original["declaration_sha256"] and
         receipt["rust_fragment"].encode()==method and receipt["rust_types"].encode()==types and
         receipt["rust_sha256"]==METHOD_SHA==sha(method) and receipt["rust_types_sha256"]==TYPES_SHA==sha(types) and
         receipt.get("startup_authority") is False and receipt.get("application_authority") is False and
         receipt.get("returned_receiver_descriptor"),"different exact private emitted method and alias receipt")
    a=prior["archive_admission"]
    local=a["focused_local_ir"]
    alias={"descriptor_value":51,"field_place":46,"index_place":45,"receiver_field_place":43,"return_block":18,
           "source_span":{"go_end":2695,"go_start":2677,"known":True}}
    controls=a["actual_receipt_controls"]
    need(a.get("diagnostic_roster_complete") is True and a.get("diagnostic_typechecked_packages")==74 and
         a.get("diagnostic_checked_declarations")==10538 and a.get("typecheck_started") is False and
         local.get("checked") is True and local.get("root")==ROOT_ID and local.get("blocks")==20 and
         local.get("instructions")==68 and local.get("values")==52 and local.get("places")==46 and
         local.get("branches")==6 and local.get("jumps")==11 and local.get("returned_receiver_descriptor")==alias and
         local.get("short_circuit_slot_types")=={"5":"untyped bool","10":"untyped bool"} and
         isinstance(controls,dict) and len(controls)==12 and all(value is True for value in controls.values()),
         "different retained actual verified local IR/CFG/alias/source census")
    observed=a["focused_method_fragment"]
    need(observed.get("status")=="fragment_rendered" and observed.get("rust_sha256")==METHOD_SHA and
         observed.get("rust_types_sha256")==TYPES_SHA and observed.get("method_fragment_json_sha256")==RECEIPT_SHA and
         observed.get("returned_receiver_descriptor")==receipt["returned_receiver_descriptor"] and
         observed.get("metadata_only_types")==receipt.get("metadata_only_types") and
         observed.get("runtime_assets")==receipt.get("runtime_assets"),
         "different prior actual method source proof")
    assets=receipt["runtime_assets"]
    need(isinstance(assets,list) and 1<=len(assets)<=2,"different exact method runtime asset roster")
    files={"original_fragment.rs":method,"go_memory_types.rs":types}
    found=set()
    for asset in assets:
        name=asset["path"]
        need(name in ("go_memory.rs","typed_ir_runtime.rs") and name not in found and name in rows and
             sha(rows[name])==asset["sha256"],"different exact method runtime asset")
        files[name]=rows[name];found.add(name)
    need("go_memory.rs" in found and found==set(rows)&{"go_memory.rs","typed_ir_runtime.rs"},"different retained method runtime files")
    runtime_sources=observed["runtime_sources"]
    need(isinstance(runtime_sources,list) and len(runtime_sources)==len(found),"different prior runtime asset source roster")
    for row in runtime_sources:
        name=row.get("asset")
        need(name in found,"different prior runtime source asset")
        if name=="go_memory.rs":
            need(row.get("source_git_blob")=="9a2453b43cde07f10468294e8a01f75e20b13665" and
                 git_blob(rows[name])==row["source_git_blob"],"different exact retained runtime memory source")
        else:
            need(row.get("source_path")=="internal/compiler/typed_ir_rust.go" and
                 row.get("source_git_blob")=="aaa716575db3b97a8e6932b994c9242a9975e57a" and
                 row.get("go_end",0)-row.get("go_start",0)==len(rows[name]),"different exact retained primitive runtime source span")
    verify_method_abi(receipt,method.decode(),types.decode())
    controls=abi_controls(receipt,method.decode(),types.decode())
    files["main.rs"]=subindex_rust_driver(receipt)
    need(len(EXPECTED)==526 and EXPECTED.count(b"\n")==20,"different exact subindex expected transcript")
    return files,controls

def record_text(record):
    name=record["rust_name"]
    return "#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+name+" {\n"+"".join("    pub "+field["rust_name"]+": "+field["rust_type"]+",\n" for field in record["fields"])+"}\n"

def verify_method_abi(receipt,rust,types_rust):
    records=receipt.get("records")
    need(isinstance(records,list) and len(records)==6,"different exact full receiver record roster")
    summary="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
    entry="treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
    ptr="treedb.dev/engine/page.ValuePtr"
    named={}
    ids=set()
    for record in records:
        ident,name=record.get("type_id"),record.get("rust_name")
        need(type(ident) is int and ident>0 and ident not in ids and name=="Record_"+str(ident),"different actual generated record identity")
        ids.add(ident)
        if record.get("go_owner"):
            go_type=record.get("go_type")
            need(go_type not in named and go_type in (summary,entry,ptr),"different actual complete named record")
            named[go_type]=record
    need(set(named)=={summary,entry,ptr},"different original nominal names")
    def record_type(name):
        return "crate::go_memory_types::"+named[name]["rust_name"]
    def slice_type(name):
        return "crate::go_memory::Slice<"+name+">"
    expected={
      summary:("treedb.dev/internal/valuelog",[
        ("K","uint8","u8"),("DistinctFileIDs","[]uint32",slice_type("u32")),
        ("Entries","[]"+entry,slice_type(record_type(entry))),("ptrArena","[]"+ptr,slice_type(record_type(ptr)))]),
      entry:("treedb.dev/internal/valuelog",[
        ("SubIndex","uint8","u8"),("Ptrs","[]"+ptr,slice_type(record_type(ptr)))]),
      ptr:("treedb.dev/engine/page",[("Offset","uint64","u64"),("Length","uint32","u32"),("FileID","uint32","u32")]),
    }
    shapes={}
    for name,(owner,fields) in expected.items():
        record=named[name]
        need(record.get("go_owner")==owner,"different actual original nominal owner")
        actual=[(f.get("go_name"),f.get("go_type"),f.get("rust_type")) for f in record["fields"]]
        need(actual==fields,"different independently expected generated Rust field ABI")
        shapes[tuple(fields)]=0
    complete=[]
    for record in records:
        fields=record.get("fields")
        need(isinstance(fields,list) and len(fields)<=4,"different actual bounded record fields")
        actual=tuple((f.get("go_name"),f.get("go_type"),f.get("rust_type")) for f in fields)
        need(actual in shapes,"different actual complete expected record shape")
        shapes[actual]+=1
        field_names=set()
        for i,f in enumerate(fields):
            rn=f.get("rust_name")
            need(f.get("ordinal")==i and isinstance(rn,str) and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*",rn) and rn not in field_names,
                 "different actual checked field ordinal/name")
            field_names.add(rn)
        if not record.get("go_owner"):
            need(record.get("go_type","").startswith("struct{"),"different anonymous underlying record")
        decl=record_text(record)
        need(sha(decl.encode())==record.get("rust_sha256"),"different reconstructed record bytes")
        complete.append(decl+"\n")
    need(all(n==2 for n in shapes.values()) and "".join(complete)==types_rust,"different complete named/anonymous generated type module")
    need(sha(types_rust.encode())==receipt.get("rust_types_sha256"),"different generated type module digest")
    receiver="crate::go_memory::Ptr<"+record_type(summary)+">"
    result=slice_type(record_type(ptr))
    symbol=receipt.get("rust_symbol")
    need(symbol=="s_1_g_SubIndexPtrs" and receipt.get("receiver")=={"go_type":"*"+summary,"rust_type":receiver} and
         receipt.get("params")==[{"go_type":"uint8","rust_type":"u8"}] and
         receipt.get("results")==[{"go_type":"[]"+ptr,"rust_type":result}],"different exact actual declared method ABI")
    lines=rust.splitlines()
    need(lines and sha(rust.encode())==receipt.get("rust_sha256"),"different exact emitted Rust method digest")
    sig=re.fullmatch(r"pub fn "+re.escape(symbol)+r"\(([^)]*)\) -> (.+) \{",lines[0])
    need(sig is not None and sig.group(2)==result,"different actual emitted method result signature")
    parts=sig.group(1).split(", ")
    need(len(parts)==2,"different actual emitted method parameter count")
    names=[]
    for arg,expected_type in zip(parts,(receiver,"u8")):
        parsed=re.fullmatch(r"(?:mut )?([A-Za-z_][A-Za-z0-9_]*): (.+)",arg)
        need(parsed is not None and parsed.group(2)==expected_type,"different actual emitted receiver/parameter type")
        names.append(parsed.group(1))
    need(len(set(names))==2,"different actual emitted parameter names")
    return receiver

def abi_controls(receipt,rust,types_rust):
    receiver=verify_method_abi(receipt,rust,types_rust)
    wrong=copy.deepcopy(receipt)
    victim=next(r for r in wrong["records"] if r.get("go_type")=="treedb.dev/engine/page.ValuePtr")
    victim["fields"][0]["rust_type"]="u32"
    victim["rust_sha256"]=sha(record_text(victim).encode())
    bad_types="".join(record_text(r)+"\n" for r in wrong["records"])
    wrong["rust_types"]=bad_types
    wrong["rust_types_sha256"]=sha(bad_types.encode())
    def must_refuse(operation):
        try:
            operation()
        except ProofError:
            return True
        raise ProofError("counterfeit generated nominal or signature receipt accepted")
    field=must_refuse(lambda:verify_method_abi(wrong,rust,bad_types))
    bad=copy.deepcopy(receipt)
    lines=rust.splitlines(keepends=True)
    need(receiver in lines[0],"missing actual receiver signature control")
    lines[0]=lines[0].replace(receiver,"u64",1)
    bad_rust="".join(lines)
    bad["rust_fragment"]=bad_rust
    bad["rust_sha256"]=sha(bad_rust.encode())
    signature=must_refuse(lambda:verify_method_abi(bad,bad_rust,types_rust))
    bad_width=copy.deepcopy(receipt)
    width_lines=rust.splitlines(keepends=True)
    width_lines[0],count=re.subn(r": u8\)",": u16)",width_lines[0],count=1)
    need(count==1,"missing actual second formal width control")
    width_rust="".join(width_lines)
    bad_width["rust_fragment"]=width_rust
    bad_width["rust_sha256"]=sha(width_rust.encode())
    width=must_refuse(lambda:verify_method_abi(bad_width,width_rust,types_rust))
    return {"independent_full_record_field_type":field,"independent_emitted_signature":signature,
            "independent_emitted_parameter_width":width}

def subindex_rust_driver(receipt):
    import re
    def need(ok, reason):
        if not ok:
            raise ValueError(reason)
    def ident(value, pattern):
        need(isinstance(value,str) and re.fullmatch(pattern,value), "different generated Rust identifier")
        return value
    records=receipt["records"]
    need(isinstance(records,list) and 0<len(records)<=64,"bounded exact record manifest")
    def named(owner,name,fields):
        matches=[r for r in records if r.get("go_owner")==owner and r.get("go_type") in (owner+"."+name,name)]
        need(len(matches)==1,"different actual nominal record "+name)
        r=matches[0]
        rust=ident(r["rust_name"],r"Record_[0-9]+")
        actual=r["fields"]
        need(len(actual)==len(fields),"different complete actual nominal field roster")
        out={}
        for i,field in enumerate(fields):
            row=actual[i]
            need(row["ordinal"]==i and row["go_name"]==field,"different checked nominal field ordinal")
            out[field]=ident(row["rust_name"],r"[A-Za-z_][A-Za-z0-9_]*")
        need(len(set(out.values()))==len(out),"duplicate generated nominal field")
        return rust,out
    summary,sf=named("treedb.dev/internal/valuelog","LeafFrameValuePtrSummary",["K","DistinctFileIDs","Entries","ptrArena"])
    entry,ef=named("treedb.dev/internal/valuelog","LeafFrameValuePtrEntry",["SubIndex","Ptrs"])
    ptr,pf=named("treedb.dev/engine/page","ValuePtr",["Offset","Length","FileID"])
    symbol=ident(receipt["rust_symbol"],r"s_[0-9]+_g_SubIndexPtrs")
    # Actual emitted source type digest/ABI and field-type checks are
    # independently required by the final probe before this driver is used.
    template=r'''mod go_memory;
mod go_memory_types;
mod original_fragment;
@RUNTIME_MODULE@
use go_memory::{Ptr,Slice};
use go_memory_types::{@SUMMARY@ as Summary,@ENTRY@ as Entry,@PTR@ as ValuePtr};

fn val(offset:u64,length:u32,file_id:u32)->ValuePtr {
    ValuePtr{@OFFSET@:offset,@LENGTH@:length,@FILEID@:file_id}
}
fn row(label:&str,r:Slice<ValuePtr>) {
    print!("{} {} {} {}",label,r.is_nil(),r.len(),r.cap());
    for i in 0..r.len(){let p=r.get(i);print!(" {},{},{}",p.@OFFSET@,p.@LENGTH@,p.@FILEID@);}
    println!();
}
fn method(s:Ptr<Summary>,id:u8)->Slice<ValuePtr>{original_fragment::@SYMBOL@(s,id)}
fn main() {
    row("nil-receiver",method(Ptr::<Summary>::default(),1));
    row("nil-entries",method(Ptr::new(Summary::default()),1));
    let mut empty=Summary::default();
    empty.@ENTRIES@=Slice::literal(vec![]);
    row("empty-entries",method(Ptr::new(empty),1));
    let arena=Slice::literal(vec![val(10,1,101),val(20,2,102),val(30,3,103),val(40,4,104),val(50,5,105)]);
    let entries=Slice::literal(vec![
        Entry{@SUBINDEX@:1u8,@PTRS@:arena.view(Some(1),Some(3),Some(4))},
        Entry{@SUBINDEX@:4u8,@PTRS@:Slice::default()},
        Entry{@SUBINDEX@:7u8,@PTRS@:arena.view(Some(3),Some(3),Some(5))},
        Entry{@SUBINDEX@:250u8,@PTRS@:arena.view(Some(4),Some(5),Some(5))}
    ]);
    let owner=Ptr::new(Summary{@K@:255u8,@IDS@:Slice::literal(vec![101u32,102,103,104,105]),@ENTRIES@:entries,@ARENA@:arena.clone()});
    for x in [0u8,1,2,4,6,7,8,249,250,251,255]{row(&format!("seek-{}",x),method(owner.clone(),x));}
    let r=method(owner.clone(),1);
    let mut p=r.get(0);p.@OFFSET@=2020;r.set(0,p);
    row("return-mutates-owner",owner.deref_place().load().@ENTRIES@.get(0).@PTRS@);
    let a=owner.deref_place().load().@ARENA@;
    let mut p=a.get(2);p.@LENGTH@=303;a.set(2,p);
    row("owner-mutates-return",r.clone());
    let r2=r.view(None,Some(3),None);
    row("capacity-tail",r2.clone());
    let mut p=r2.get(2);p.@FILEID@=404;r2.set(2,p);
    row("capacity-alias-owner",owner.deref_place().load().@ARENA@.view(Some(3),Some(4),Some(5)));
    row("end-hit",method(owner.clone(),250));
    row("empty-hit",method(owner,7));
}
'''
    names={"SUMMARY":summary,"ENTRY":entry,"PTR":ptr,"OFFSET":pf["Offset"],"LENGTH":pf["Length"],"FILEID":pf["FileID"],
           "K":sf["K"],"IDS":sf["DistinctFileIDs"],"ENTRIES":sf["Entries"],"ARENA":sf["ptrArena"],
           "SUBINDEX":ef["SubIndex"],"PTRS":ef["Ptrs"],"SYMBOL":symbol,
           "RUNTIME_MODULE":"mod typed_ir_runtime;" if any(x.get("path")=="typed_ir_runtime.rs" for x in receipt["runtime_assets"]) else ""}
    for key,value in names.items():
        template=template.replace("@"+key+"@",value)
    need("@" not in template,"unfilled bounded generated Rust harness field")
    return template.encode()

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
    report = {"schema": "rg-original-subindex-method-fragment-runtime-continuation/v1",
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
        report["expected"] = {"rows": 20, "bytes": len(expected), "sha256": sha(expected)}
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
        report["outcome"] = "actual_original_subindex_fragment_isolated_native_rust_parity"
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
