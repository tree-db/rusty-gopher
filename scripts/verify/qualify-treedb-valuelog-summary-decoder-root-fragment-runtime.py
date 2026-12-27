#!/usr/bin/env python3
"""Artifact-only isolated original decoder + retained generated Reset parity.

No original writer, ordinary source compiler, package startup or application replay.
Only exact retained generated sources and bounded selected original trailer bytes.
"""
import argparse
import base64
import copy
import hashlib
import io
import json
import os
from pathlib import Path,PurePosixPath
import re
import runpy
import shutil
import stat
import struct
import subprocess
import sys
import zipfile
import zlib

PIN="2981ed978647a4c197912596e2581eec663cd9fd"
TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
DECODER_HEAD="e8eb08cdcfb069fc3950a9c293215e86ce0a980d"
DECODER_TREE="4339b0421c6d5a569aee9c8a2a7d360fdc9f2d88"
DECODER_SOURCE_ARTIFACT=(17998101742,163265,"f3f3b47cb4a8c1e33be10e8c14bef2c5c2c0aaa964fbf85bde52103a850ae5d0")
DECODER_DIAG_ARTIFACT=(17998265361,1529338,"af4ea4fac74c24c1ce32a44b362d41d8755c92f8cca34ef36e74d765f523987d")
DECODER_RESULT_SHA="cc451c0dcd494eb3738bc7ed12d2bdeb3572d48ff542c607bd525b9c588e1647"
DECODER_DIAG_SHA="72477a09c1cefb03732c43d52ba2480a63cf2352cf9c2b826f059884ed78c2ce"
DECODER_DIAG_BYTES=10647675
DECODER_SOURCE_SCRIPT="scripts/verify/qualify-treedb-valuelog-summary-decoder-root-fragment.py"
DECODER_SOURCE_SCRIPT_BLOB="14df84225eae9b0a56193c696dd3ce7357fd222b"
DECODER_SYMBOL="s_1_g_decodeLeafValuePtrSummary"
DECODER_FILES={
 "decoder-fragment.json":"4c258d52a6488cd622bfdaec6eaab3618d0bacc7f9751b8add366f26385e9a03",
 "decoder.rs":"39ad113f0dbd44e46706d92e9034c6e6863398adf773f4769a9c5eea0862488a",
 "go_memory_types.rs":"da1287e232fe9c314a6415939b6ce4411d10ad3493209d5c1933fc524c4e3925",
 "go_root_observation_abi.rs":"cab64351b602bb6fbf4b5c615a91f193193460cc900d1c7bb6b70046ec6be9ae",
 "go_callable.rs":"c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90",
 "go_fmt_scalar.rs":"4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c",
 "go_interface.rs":"eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a",
 "go_interface_std.rs":"8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5",
 "go_memory.rs":"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"}
RESET_ARTIFACT=(17987903191,1453258,"e4528ab49b183c6df1ee6b16344826d82633fdc3ef1f71275172296edfadb5f6")
RESET_HEAD="182d5add1321f60842963dc4dd10863191132906"
RESET_RESULT_SHA="8fb6a11c5f6c7608e20ad9d9265cffca0e15929619f52cc8cb58494035ab4bb3"
RESET_DIAG_SHA="27503657962cd3b06cdf7034a7655e9a158aaef4aa762a56f280c9720c46612a"
RESET_DIAG_BYTES=9939063
ROOT_SYMBOL="s_1_g_Reset"
RESET_FILES={
 "method-fragment.json":"a016ed51214ff0e017225377376576964762ae653c60c31ef121dfe4fc2cc85a",
 "method.rs":"7b2a01baffa47683106905f9b09b38a646e475f3f467c3cb03493aabb3bf736f",
 "go_memory_types.rs":"853b355f5fefd96c29a4775043601b856c7d22f3ee1eae2985f10140c367232e",
 "go_memory.rs":DECODER_FILES["go_memory.rs"]}
WRITER_ARTIFACT=(17790590179,23347868,"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
FREEZE_MEMBER="FROZEN-ORIGINAL-597.json"
FREEZE_BYTES=3291
FREEZE_SHA="c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005"
LEAF_REL="leaf_vlog/value-l255-000001.log"
LEAF_MEMBER="database/"+LEAF_REL
LEAF_BYTES=12049
LEAF_SHA="fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4"
SUMMARY="treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"
ENTRY="treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"
VALUE="treedb.dev/engine/page.ValuePtr"
ERROR_TEXT="valuelog: corrupt record"
NIL_DST_TEXT="valuelog: nil summary dst"
TYPE_FIELDS={
 SUMMARY:("treedb.dev/internal/valuelog",[("K","uint8"),("DistinctFileIDs","[]uint32"),("Entries","[]"+ENTRY),("ptrArena","[]"+VALUE)]),
 ENTRY:("treedb.dev/internal/valuelog",[("SubIndex","uint8"),("Ptrs","[]"+VALUE)]),
 VALUE:("treedb.dev/engine/page",[("Offset","uint64"),("Length","uint32"),("FileID","uint32")])}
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



def one(rows,message):
    need(len(rows)==1,message)
    return rows[0]

def authenticated_zip(path,pin,wanted,allowed=None,dirs=(),member_limit=64,total_limit=64<<20):
    aid,size,digest=pin
    need(type(aid) is int and aid>0 and physical(path).stat().st_size==size,"different bounded finalized ZIP extent")
    raw=path.read_bytes()
    need(len(raw)==size and sha(raw)==digest,"different exact finalized ZIP bytes")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        infos=z.infolist();need(0<len(infos)<=member_limit,"different bounded ZIP roster")
        by={};total=0
        for x in infos:
            name=x.filename;rel=PurePosixPath(name);mode=x.external_attr>>16
            need(name and not rel.is_absolute() and ".." not in rel.parts and "\\" not in name and name not in by and
                 not x.flag_bits&1 and x.file_size>=0,"invalid exact finalized ZIP member")
            if x.is_dir():need(stat.S_IFMT(mode) in (0,stat.S_IFDIR) and (allowed is None or name in dirs),"unexpected ZIP directory")
            else:need(stat.S_IFMT(mode) in (0,stat.S_IFREG) and (allowed is None or name in allowed),"unexpected or nonregular ZIP member")
            total+=x.file_size;need(total<=total_limit,"different bounded uncompressed ZIP extent")
            by[name]=x
        out={}
        for name,limit in wanted.items():
            x=by.get(name);need(x is not None and not x.is_dir() and 0<x.file_size<=limit,"missing exact retained ZIP member "+name)
            with z.open(x) as f:data=f.read(limit+1)
            need(len(data)==x.file_size,"different retained ZIP member extent")
            out[name]=data
        if allowed is not None:
            need({k for k,v in by.items() if not v.is_dir()}==set(allowed),"different exact retained ZIP file roster")
    return out

def verified_leaf_trailers(path):
    # Only the exact retained freeze receipt and selected leaf-log bytes
    # are read. No database directory, original writer or reader is run.
    rows=authenticated_zip(path,WRITER_ARTIFACT,{FREEZE_MEMBER:FREEZE_BYTES,LEAF_MEMBER:LEAF_BYTES},total_limit=50749815)
    freeze_raw,leaf=rows[FREEZE_MEMBER],rows[LEAF_MEMBER]
    need(len(freeze_raw)==FREEZE_BYTES and sha(freeze_raw)==FREEZE_SHA and len(leaf)==LEAF_BYTES and sha(leaf)==LEAF_SHA,
         "different exact selected historical leaf-log member/freeze")
    freeze=json.loads(freeze_raw)
    need(freeze.get("schema")=="treedb-original-597-frozen-writer/v1" and freeze.get("original_commit")==PIN and
         freeze.get("original_tree")==TREE and freeze.get("one_targeted_native_writer") is True and
         freeze.get("native_reader_execution") is False and freeze.get("rust_translation") is False and
         freeze.get("new_original_checkout") is False and freeze.get("new_module_acquisition") is False and
         freeze["actual_database"].get(LEAF_REL)=={"bytes":LEAF_BYTES,"sha256":LEAF_SHA},
         "different exact historical original freeze/selected member identity")
    offsets=[0,3590,6668,9727];lengths=[1121,1135,1121,855];out=[];evidence=[];off=0
    for i,(want,extent) in enumerate(zip(offsets,lengths)):
        need(off==want and off+20<=len(leaf),"different exact retained grouped record offset")
        header=leaf[off:off+20];n=struct.unpack_from("<I",header,16)[0];end=off+20+n
        need(0<n<=LEAF_BYTES and end<=len(leaf) and header[4]==1 and header[5]==1,"different exact grouped record source header")
        body=leaf[off+20:end]
        need(zlib.crc32(header[4:]+body)==struct.unpack_from("<I",header,0)[0],"different authentic outer IEEE CRC")
        need(len(body)>=16 and body[0]==1 and body[1]==5 and 0<body[2]<=255 and body[3]==5 and body[4:12]==b"\0"*8,
             "different exact original unencrypted grouped MinLZ/dict0 summary profile")
        k=body[2];header_end=12+8*k+4*(k+1)
        need(header_end+4<=len(body),"different original grouped header extent")
        rids=struct.unpack_from("<"+"Q"*k,body,12)
        offs=struct.unpack_from("<"+"I"*(k+1),body,12+8*k)
        need(all(rids) and list(offs)==sorted(offs),"different actual original grouped ID/offset roster")
        trailer_len=struct.unpack_from("<I",body,len(body)-4)[0];start=len(body)-4-trailer_len
        need(trailer_len==extent and start>header_end and start+trailer_len==len(body)-4,"different exact actual summary trailer delimiter")
        trailer=body[start:start+trailer_len]
        need(zlib.crc32(trailer[:-4])==struct.unpack_from("<I",trailer,len(trailer)-4)[0],"different authentic inner summary IEEE CRC")
        evidence.append({"record_offset":off,"record_bytes":20+n,"k":k,"trailer_bytes":trailer_len,"trailer_sha256":sha(trailer),
                         "outer_ieee_crc_verified":True,"inner_ieee_crc_verified":True,"flags":5})
        out.append((k,trailer));off=end
    need(off==len(leaf),"different complete selected grouped leaf-log record extent")
    return out,{"member":LEAF_MEMBER,"member_bytes":LEAF_BYTES,"member_sha256":LEAF_SHA,"freeze_sha256":FREEZE_SHA,"records":evidence}

def verify_reset_abi(receipt,method,types):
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



def verify_retained_reset(path):
    names={"RESULT.json":8<<20,"diagnostics.json":16<<20,**{"fragment-proof/"+name:512<<10 for name in RESET_FILES}}
    allowed=set(names)|{name+"."+ext for name in ("profile","cache","go-list","translate") for ext in ("stdout","stderr")}
    rows=authenticated_zip(path,RESET_ARTIFACT,names,allowed,("fragment-proof/",))
    need(sha(rows["RESULT.json"])==RESET_RESULT_SHA and len(rows["diagnostics.json"])==RESET_DIAG_BYTES and sha(rows["diagnostics.json"])==RESET_DIAG_SHA,
         "different exact original Reset retained proof streams")
    files={name:rows["fragment-proof/"+name] for name in RESET_FILES}
    need(all(sha(raw)==RESET_FILES[name] for name,raw in files.items()),"different exact retained generated Reset bytes")
    prior=json.loads(rows["RESULT.json"]);diag=json.loads(rows["diagnostics.json"]);r=json.loads(files["method-fragment.json"])
    need(prior.get("outcome")=="original_reset_method_fragment_rendered_no_execution" and prior.get("native_original_executed") is False and
         prior.get("rust_application_built_or_executed") is False and prior.get("compiler_stage")=="source" and
         diag.get("stage")=="source" and diag.get("graph_state")=="not_built" and diag.get("functions")==[] and
         diag["archive_source_admission"].get("typecheck_started") is False,"different exact retained source-only Reset authority")
    actual=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]
    need(actual.get("status")=="local_ir_checked" and actual["fragment"].get("status")=="fragment_rendered" and
         actual["fragment"].get("mutation_method_receipt")==r and r.get("startup_authority") is False and r.get("application_authority") is False and
         prior["archive_admission"]["focused_local_ir"]["mutation"]["startup_authority"] is False,
         "different exact actual retained source/IR Reset fragment")
    named=verify_reset_abi(r,files["method.rs"],files["go_memory_types.rs"])
    return r,files,named

def verify_retained_decoder(source_zip,diag_zip,repo,stock_root):
    wanted={"RESULT.json":8<<20,**{"fragment-assets/"+name:(2<<20 if name=="decoder-fragment.json" else 512<<10) for name in DECODER_FILES}}
    rows=authenticated_zip(source_zip,DECODER_SOURCE_ARTIFACT,wanted,set(wanted),("fragment-assets/",))
    diag_wanted={"RESULT.json":8<<20,"diagnostics.json":16<<20,**{name+"."+ext:32<<20 for name in ("profile","cache","go-list","translate") for ext in ("stdout","stderr")}}
    # Empty stderr members are legitimate: authenticate the whole ZIP
    # and read only the positive-sized exact result and diagnostics.
    dr=authenticated_zip(diag_zip,DECODER_DIAG_ARTIFACT,{"RESULT.json":8<<20,"diagnostics.json":16<<20},set(diag_wanted),total_limit=128<<20)
    need(rows["RESULT.json"]==dr["RESULT.json"] and sha(rows["RESULT.json"])==DECODER_RESULT_SHA and
         len(dr["diagnostics.json"])==DECODER_DIAG_BYTES and sha(dr["diagnostics.json"])==DECODER_DIAG_SHA,
         "different exact retained source/diagnostic decoder streams")
    files={name:rows["fragment-assets/"+name] for name in DECODER_FILES}
    need(all(sha(raw)==DECODER_FILES[name] for name,raw in files.items()),"different actual retained decoder asset hashes")
    prior=json.loads(rows["RESULT.json"]);diag=json.loads(dr["diagnostics.json"])
    need(prior.get("outcome")=="original_summary_decoder_private_root_fragment_rendered_no_execution" and prior.get("native_original_executed") is False and
         prior.get("rust_application_built_or_executed") is False and prior.get("compiler_stage")=="source" and
         diag.get("stage")=="source" and diag.get("graph_state")=="not_built" and diag.get("functions")==[] and
         diag.get("override_candidates")==[] and not diag.get("emission") and diag["archive_source_admission"].get("typecheck_started") is False,
         "different retained decoder source-only authority")
    raw_focus=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]
    raw=raw_focus["root_observation"];r=json.loads(files["decoder-fragment.json"])
    need(raw["fragment"].get("status")=="fragment_rendered" and raw["fragment"].get("receipt")==r and
         all(r.get(k) is False for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")) and
         prior.get("root_fragment_controls")==dict.fromkeys(("root_width","caller_error_count","cut_symbol","endian_order"),True),
         "different exact retained decoder fragment/controls")
    # Reuse the exact frozen independent SOURCE RECEIPT validator only.
    # It reads pinned Go SDK/tracked runtime assets, not the compiler,
    # Go list, original package or executable.
    script=physical(repo/DECODER_SOURCE_SCRIPT)
    need(git_blob(script.read_bytes())==DECODER_SOURCE_SCRIPT_BLOB,"different exact prior independent emitted source verifier")
    verifier=runpy.run_path(str(script),run_name="retained_decoder_source_verifier")
    try:summary,verified=verifier["checked_decoder_fragment"](raw,raw_focus,prior["selection"],stock_root)
    except verifier["ProbeError"] as e:raise ProofError("retained decoder independent source receipt: "+str(e))
    need(summary==prior["root_fragment"] and verified==files,"different independently revalidated original generated source bundle")
    return r,files,prior,summary

def build_reset_alias_map(old,new):
    def key(row):
        return (row.get("go_owner") or "",row.get("go_type"),tuple((f.get("ordinal"),f.get("go_name"),f.get("go_type"),f.get("rust_name")) for f in row["fields"]))
    old_records,new_records=old["records"],new["records"]
    need(len(old_records)==6 and len(new_records) in (7,8),"different bounded original Reset/decoder record rosters")
    mapping={};details=[];matched={}
    for row in old_records:
        other=one([n for n in new_records if key(n)==key(row)],"different complete nominal/underlying Reset<->decoder shape identity")
        a,b=row["rust_name"],other["rust_name"]
        need(re.fullmatch(r"Record_[1-9][0-9]*",a) and re.fullmatch(r"Record_[1-9][0-9]*",b) and a not in mapping and b not in matched,
             "different exact one-to-one transient record alias")
        mapping[a]=b;matched[b]=other
    def translate(t):
        return re.sub(r"(?<![A-Za-z0-9_])Record_[1-9][0-9]*(?![A-Za-z0-9_])",lambda m:mapping[m.group(0)],t)
    for row in old_records:
        other=matched[mapping[row["rust_name"]]]
        need(all(translate(a["rust_type"])==b["rust_type"] for a,b in zip(row["fields"],other["fields"])),"different full normalized Reset<->decoder field Rust ABI")
        details.append({"go_type":row["go_type"],"go_owner":row.get("go_owner") or "","old_rust_name":row["rust_name"],"new_rust_name":other["rust_name"],
                        "old_record_sha256":row["rust_sha256"],"new_record_sha256":other["rust_sha256"]})
    need(mapping.get("Record_3")=="Record_5" and translate(old["receiver"]["rust_type"])==new["params"][2]["rust_type"],
         "different exact generated Reset receiver alias to decoder mutable formal")
    needle=lambda d:re.fullmatch(r"Record_[1-9][0-9]*",d)
    named={row["go_type"]:row["rust_name"] for row in new_records if row.get("go_owner")}
    need(set(named)==set(TYPE_FIELDS)|{"encoding/binary.littleEndian"} and named[SUMMARY]=="Record_5","different exact decoder named receiver/field ABI")
    alias="extern crate decoder_types_runtime;\npub use decoder_types_runtime::go_memory;\npub mod go_memory_types {\n"
    for a,b in sorted(mapping.items()):
        alias+="    pub type "+a+" = decoder_types_runtime::go_memory_types::"+b+";\n"
    alias+="}\npub mod method { include!(\"reset.rs\"); }\n"
    return alias.encode(),details,named

def alias_controls(old,new):
    def refuse(q):
        try:build_reset_alias_map(old,q)
        except (ProofError,KeyError):return True
        raise ProofError("counterfeit nominal Reset/decoder alias accepted")
    wrong=copy.deepcopy(new)
    rec=one([r for r in wrong["records"] if r.get("go_type")==SUMMARY and r.get("go_owner")],"missing actual alias receiver record")
    rec["fields"][0]["go_type"]="uint16"
    shape=refuse(wrong)
    wrong=copy.deepcopy(new)
    rec=one([r for r in wrong["records"] if r.get("go_type")==ENTRY and r.get("go_owner")],"missing actual alias Entry field record")
    rec["fields"][1]["rust_type"]="crate::go_memory::Slice<u32>"
    field=refuse(wrong)
    wrong=copy.deepcopy(new)
    rec=one([r for r in wrong["records"] if r.get("go_type")==VALUE and r.get("go_owner")],"missing actual alias ValuePtr record")
    rec["go_owner"]="wrong.owner"
    owner=refuse(wrong)
    return {"shape":shape,"normalized_field_abi":field,"nominal_owner":owner}

class Desc:
    def __init__(self,back=None,start=0,length=0,capacity=0):
        self.back=back;self.start=start;self.n=length;self.cap=capacity
    @staticmethod
    def literal(values):return Desc(list(values),0,len(values),len(values))
    def view(self,lo,hi,maximum=None):
        m=self.cap if maximum is None else maximum
        need(0<=lo<=hi<=m<=self.cap,"independent descriptor view bounds")
        return Desc(self.back,self.start+lo,hi-lo,m-lo)
    def resize(self,n,zero):
        if n>self.cap:return Desc.literal([zero() for _ in range(n)])
        return self.view(0,n)
    def get(self,i):
        need(0<=i<self.n and self.back is not None,"independent descriptor read bound")
        return self.back[self.start+i]
    def set(self,i,v):
        need(0<=i<self.n and self.back is not None,"independent descriptor write bound")
        self.back[self.start+i]=v
    def text(self,fmt):
        return ("true" if self.back is None else "false")+","+str(self.n)+","+str(self.cap)+"["+";".join(fmt(self.get(i)) for i in range(self.n))+"]"
def point(p):return ",".join(str(x) for x in p)
def entry(e):return str(e[0])+"{"+e[1].text(point)+"}"
def zero_ptr():return (0,0,0)
def zero_entry():return (0,Desc())
def default_summary():return {"k":0,"ids":Desc(),"entries":Desc(),"arena":Desc()}
def setup(mode,persistent):
    empty=(Desc(),Desc(),Desc(),Desc())
    if mode==4:return None,empty
    if mode==1:return persistent,empty
    if mode==0:return default_summary(),empty
    if mode==5:return {"k":0,"ids":Desc.literal([]),"entries":Desc.literal([]),"arena":Desc.literal([])},empty
    if mode==2:
        ids=Desc.literal([9001,11,12,13,14,15,9002])
        arena=Desc.literal([(9001,91,901),(10,1,101),(20,2,102),(30,3,103),(40,4,104),(50,5,105),(60,6,106),(9002,92,902)])
        entries=Desc.literal([(90,Desc()),(7,arena.view(1,3,4)),(8,arena.view(3,4,5)),(9,Desc()),(91,arena.view(6,7,8))])
        s={"k":9,"ids":ids.view(1,3,6),"entries":entries.view(1,3,4),"arena":arena.view(1,3,7)}
        return s,(ids,entries,arena,entries.get(1)[1])
    if mode==3:
        ids=Desc.literal([13]);arena=Desc.literal([(500,5,500)]);entries=Desc.literal([(8,arena.view(0,1,1))])
        s={"k":9,"ids":ids,"entries":entries,"arena":arena}
        return s,(ids,entries,arena,entries.get(0)[1])
    raise ProofError("unknown independent fixture storage mode")
def reset(s):
    s["k"]=0
    for name in ("ids","entries","arena"):s[name]=s[name].view(0,0)
def decode_reference(k,plain,s):
    # Independent expected source semantics for the bounded fixture.
    # It is not linked to or used by either actual implementation.
    if s is None:return "fresh",NIL_DST_TEXT
    bad=("corrupt",ERROR_TEXT)
    if len(plain)<8:return bad
    end=len(plain)-4;body=plain[:end]
    if zlib.crc32(body)!=struct.unpack_from("<I",plain,end)[0] or plain[0]!=1:return bad
    ec=plain[1];dc=struct.unpack_from("<H",plain,2)[0];off=4
    if ec==0 or ec>k or dc==0 or off+dc*4>end:return bad
    reset(s);s["k"]=k;s["ids"]=s["ids"].resize(dc,lambda:0)
    prev=-1
    for i in range(dc):
        fid=struct.unpack_from("<I",plain,off)[0]
        if fid&0x80000000==0 or (i>0 and fid<=prev):reset(s);return bad
        s["ids"].set(i,fid);prev=fid;off+=4
    s["entries"]=s["entries"].resize(ec,zero_entry)
    scan=off;total=0;prev=-1
    for _ in range(ec):
        if scan+3>end:reset(s);return bad
        sub=plain[scan];cnt=struct.unpack_from("<H",plain,scan+1)[0]
        if sub<=prev or sub>=k or cnt==0:reset(s);return bad
        prev=sub;scan+=3
        if scan+cnt*14>end:reset(s);return bad
        total+=cnt;scan+=cnt*14
    if scan!=end:reset(s);return bad
    s["arena"]=s["arena"].resize(total,zero_ptr);pos=0
    for i in range(ec):
        sub=plain[off];cnt=struct.unpack_from("<H",plain,off+1)[0];off+=3
        ptrs=s["arena"].view(pos,pos+cnt,pos+cnt)
        for j in range(cnt):
            idx,o,n=struct.unpack_from("<HQI",plain,off)
            if idx>=dc:reset(s);return bad
            ptrs.set(j,(o,n,s["ids"].get(idx)));off+=14
        s["entries"].set(i,(sub,ptrs));pos+=cnt
    return "nil",""
def snap(label,phase,code,text,s,old):
    if s is None:head=["nil","-","-","-"]
    else:head=[str(s["k"]),s["ids"].text(str),s["entries"].text(entry),s["arena"].text(point)]
    return "|".join([label,phase,code,text,*head,old[0].text(str),old[1].text(entry),old[2].text(point),old[3].text(point)])
def encode_summary(ids,entries):
    body=bytearray(struct.pack("<BBH",1,len(entries),len(ids)))
    for fid in ids:body+=struct.pack("<I",fid)
    for sub,ptrs in entries:
        body+=struct.pack("<BH",sub,len(ptrs))
        for idx,offset,length in ptrs:body+=struct.pack("<HQI",idx,offset,length)
    return bytes(body)+struct.pack("<I",zlib.crc32(body))
def replace_body(plain,start,data):
    body=bytearray(plain[:-4]);body[start:start+len(data)]=data
    return bytes(body)+struct.pack("<I",zlib.crc32(body))
def with_body(body):return bytes(body)+struct.pack("<I",zlib.crc32(body))
def fixture_cases(authentic):
    # Values are deliberately high unsigned values, and the first entry
    # has two pointer records to expose the exact full-slice cap=cnt.
    ids=[0x80000000,0xffffffff]
    ptrs=[(1,[(0,0xfedcba9876543210,0xffffffff),(1,7,0)]),(3,[(1,0x8000000000000001,123)])]
    valid=encode_summary(ids,ptrs)
    cases=[]
    for i,(k,plain) in enumerate(authentic):cases.append((f"actual-fresh-{i}",0,k,0,plain))
    for i,(k,plain) in enumerate(authentic):cases.append((f"actual-reuse-{i}",1,k,0,plain))
    cases.extend([("offset-reuse",2,4,1,valid),("grow-detached",3,4,2,valid),("empty-allocated",5,4,0,valid),
                  ("nil-receiver",4,4,0,valid),("tiny",2,4,0,b"\x01"),
                  ("crc",2,4,0,valid[:-1]+bytes([valid[-1]^1])),
                  ("version",2,4,0,replace_body(valid,0,b"\x02")),
                  ("entry-zero",2,4,0,replace_body(valid,1,b"\0")),
                  ("k-bound",2,1,0,valid),
                  ("distinct-zero",2,4,0,replace_body(valid,2,b"\0\0")),
                  ("distinct-extent",2,4,0,replace_body(valid,2,b"\xff\xff")),
                  ("unmarked-file",2,4,0,replace_body(valid,4,struct.pack("<I",1))),
                  ("duplicate-file",2,4,0,replace_body(valid,8,struct.pack("<I",ids[0]))),
                  ("bad-sub",2,4,0,replace_body(valid,12,b"\x04")),
                  ("zero-pointers",2,4,0,replace_body(valid,13,b"\0\0")),
                  ("extra-body",2,4,0,with_body(valid[:-4]+b"\xaa")),
                  ("short-pointer",2,4,0,with_body(valid[:-5])),
                  ("late-first-entry-index",2,4,0,replace_body(valid,29,struct.pack("<H",2))),
                  ("late-second-entry-index",2,4,0,replace_body(valid,46,struct.pack("<H",2)))])
    need(len(cases)==27 and len({label for label,*_ in cases})==len(cases),"different bounded independent fixture case roster")
    result=[];data=bytearray(struct.pack("<I",len(cases)));persistent=default_summary();evidence=[]
    for label,mode,k,action,plain in cases:
        labelraw=label.encode("ascii");need(len(labelraw)<=64 and len(plain)<=2048,"bounded fixture input")
        data+=struct.pack("<BBBBI",len(labelraw),mode,k,action,len(plain))+labelraw+plain
        s,old=setup(mode,persistent)
        result.append(snap(label,"before","-","",s,old))
        code,text=decode_reference(k,plain,s)
        need((label.startswith("actual-") or label in ("offset-reuse","grow-detached","empty-allocated"))==(code=="nil"),
             "different independent expected success/failure")
        if label.startswith("actual-"):
            need(s is not None and s["k"]==k and s["entries"].n>0 and s["arena"].n>0,"different authentic decoded summary extent")
        result.append(snap(label,"after",code,text,s,old))
        if action:
            need(code=="nil" and s is not None and s["arena"].n>=3,"different independent mutation baseline")
            q=s["arena"].get(0);s["arena"].set(0,(0x123456789abcdef0,q[1],q[2]))
            idx=1 if action==1 else 0
            q=old[3].get(idx);old[3].set(idx,(q[0],77,q[2]))
            returned=s["entries"].get(0)[1];q=returned.get(1);returned.set(1,(0x0fedcba987654321,q[1],q[2]))
            need(returned.cap==returned.n==2 and returned.get(0)==s["arena"].get(0) and returned.get(1)==s["arena"].get(1),
                 "different independent alias/triple-index semantics")
            result.append(snap(label,"mutated",code,text,s,old))
        if mode==4:result.append(label+"|identity|true")
        evidence.append({"label":label,"mode":mode,"bytes":len(plain),"expected_error":code,"original_authentic":label.startswith("actual-")})
    need(len(data)<=64<<10,"different bounded combined input fixture")
    expected=("\n".join(result)+"\n").encode()
    need(len(expected)<=2<<20,"different bounded independent expected transcript")
    return bytes(data),expected,evidence

GO_DRIVER="type runtimeOld struct { ids []uint32; entries []LeafFrameValuePtrEntry; arena,nested []page.ValuePtr }\nfunc mkptr(o uint64,n,f uint32) page.ValuePtr{return page.ValuePtr{Offset:o,Length:n,FileID:f}}\nfunc setupDecoder(mode byte,persistent *LeafFrameValuePtrSummary)(*LeafFrameValuePtrSummary,runtimeOld){\n if mode==4{return nil,runtimeOld{}}\n if mode==1{return persistent,runtimeOld{}}\n if mode==0{return &LeafFrameValuePtrSummary{},runtimeOld{}}\n if mode==5{return &LeafFrameValuePtrSummary{DistinctFileIDs:make([]uint32,0),Entries:make([]LeafFrameValuePtrEntry,0),ptrArena:make([]page.ValuePtr,0)},runtimeOld{}}\n if mode==2{\n  ids:=[]uint32{9001,11,12,13,14,15,9002}\n  arena:=[]page.ValuePtr{mkptr(9001,91,901),mkptr(10,1,101),mkptr(20,2,102),mkptr(30,3,103),mkptr(40,4,104),mkptr(50,5,105),mkptr(60,6,106),mkptr(9002,92,902)}\n  entries:=[]LeafFrameValuePtrEntry{{90,nil},{7,arena[1:3:4]},{8,arena[3:4:5]},{9,nil},{91,arena[6:7:8]}}\n  return &LeafFrameValuePtrSummary{K:9,DistinctFileIDs:ids[1:3:6],Entries:entries[1:3:4],ptrArena:arena[1:3:7]},runtimeOld{ids,entries,arena,entries[1].Ptrs}\n }\n if mode==3{\n  ids:=[]uint32{13};arena:=[]page.ValuePtr{mkptr(500,5,500)};entries:=[]LeafFrameValuePtrEntry{{8,arena[:1:1]}}\n  return &LeafFrameValuePtrSummary{K:9,DistinctFileIDs:ids,Entries:entries,ptrArena:arena},runtimeOld{ids,entries,arena,entries[0].Ptrs}\n }\n panic(\"different fixture mode\")\n}\nfunc point(p page.ValuePtr)string{return fmt.Sprintf(\"%d,%d,%d\",p.Offset,p.Length,p.FileID)}\nfunc desc[T any](s []T,fmtItem func(T)string)string{\n rows:=make([]string,0,len(s));for _,v:=range s{rows=append(rows,fmtItem(v))}\n return fmt.Sprintf(\"%t,%d,%d[%s]\",s==nil,len(s),cap(s),strings.Join(rows,\";\"))\n}\nfunc fmtID(v uint32)string{return fmt.Sprintf(\"%d\",v)}\nfunc fmtEntry(e LeafFrameValuePtrEntry)string{return fmt.Sprintf(\"%d{%s}\",e.SubIndex,desc(e.Ptrs,point))}\nfunc state(label,phase,code,text string,s *LeafFrameValuePtrSummary,old runtimeOld){\n a,b,c,d:=\"nil\",\"-\",\"-\",\"-\"\n if s!=nil{a=fmt.Sprintf(\"%d\",s.K);b=desc(s.DistinctFileIDs,fmtID);c=desc(s.Entries,fmtEntry);d=desc(s.ptrArena,point)}\n fmt.Printf(\"%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s\\n\",label,phase,code,text,a,b,c,d,desc(old.ids,fmtID),desc(old.entries,fmtEntry),desc(old.arena,point),desc(old.nested,point))\n}\nfunc errorCode(err error)(string,string){\n if err==nil{return \"nil\",\"\"}\n if err==ErrCorrupt{return \"corrupt\",err.Error()}\n if err.Error()==\"valuelog: nil summary dst\"{return \"fresh\",err.Error()}\n panic(\"different source error\")\n}\nfunc Run(){\n if len(os.Args)!=2{panic(\"one bounded fixture path required\")}\n raw,e:=os.ReadFile(os.Args[1]);if e!=nil||len(raw)>65536||len(raw)<4{panic(\"different exact fixture\")}\n take:=func(n int)[]byte{if n<0||n>len(raw){panic(\"fixture extent\")};b:=raw[:n];raw=raw[n:];return b}\n count:=int(binary.LittleEndian.Uint32(take(4)));if count!=27{panic(\"fixture count\")}\n var persistent LeafFrameValuePtrSummary\n for i:=0;i<count;i++{\n  hdr:=take(8);label:=string(take(int(hdr[0])));mode,k,action:=hdr[1],hdr[2],hdr[3]\n  plain:=take(int(binary.LittleEndian.Uint32(hdr[4:8])));if len(plain)>2048{panic(\"fixture case extent\")}\n  s,old:=setupDecoder(mode,&persistent)\n  state(label,\"before\",\"-\",\"\",s,old)\n  err:=decodeLeafValuePtrSummary(k,plain,s);code,text:=errorCode(err)\n  state(label,\"after\",code,text,s,old)\n  if action!=0{\n   if code!=\"nil\"||s==nil||len(s.ptrArena)<3||len(s.Entries)==0{panic(\"different mutation baseline\")}\n   s.ptrArena[0].Offset=0x123456789abcdef0\n   idx:=0;if action==1{idx=1}else if action!=2{panic(\"fixture action\")}\n   old.nested[idx].Length=77\n   s.Entries[0].Ptrs[1].Offset=0x0fedcba987654321\n   if len(s.Entries[0].Ptrs)!=2||cap(s.Entries[0].Ptrs)!=2||s.Entries[0].Ptrs[0]!=s.ptrArena[0]||s.Entries[0].Ptrs[1]!=s.ptrArena[1]{panic(\"source alias/full slice mismatch\")}\n   state(label,\"mutated\",code,text,s,old)\n  }\n  if mode==4{\n   other:=decodeLeafValuePtrSummary(k,plain,s)\n   if code!=\"fresh\"||other==nil||other==err||other==ErrCorrupt||other.Error()!=err.Error(){panic(\"different new error identity\")}\n   fmt.Printf(\"%s|identity|true\\n\",label)\n  }\n }\n if len(raw)!=0{panic(\"trailing fixture bytes\")}\n}\n"
RUST_DRIVER="#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nextern crate decoder_types_runtime;\nextern crate reset_adapter;\nuse decoder_types_runtime::{decoder,go_root_observation_abi::RootCuts};\nuse decoder_types_runtime::go_memory::{Slice,Ptr};\nuse decoder_types_runtime::go_memory_types::{@SUMMARY@ as Summary,@ENTRY@ as Entry,@VALUE@ as ValuePtr};\nuse decoder_types_runtime::go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};\nuse std::rc::Rc;\ntype Marker=Rc<Vec<u8>>;\nconst ERROR_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x52474401),name:\"*errors.errorString\",comparable:true};\nconst ERROR:MethodKey=MethodKey(0x52474402);\nfn error_value(text:Vec<u8>)->InterfaceValue{\n BoxBuilder::new(ERROR_TYPE,Rc::new(text),&[ERROR])\n    .method(ERROR,|v:&Marker,():()|v.as_ref().clone())\n    .comparable(|a,b|Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b)))\n    .key_validator(|_|Ok::<(),EqualityFault>(())).finish()\n}\nfn error_text(v:&InterfaceValue)->String{\n String::from_utf8(v.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(())).unwrap()\n}\nstruct Cuts;\nimpl RootCuts for Cuts{\n fn cut_g_New_f0a5b47be176530d(arg0:Vec<u8>)->InterfaceValue{error_value(arg0)}\n fn cut_g_IsValueLogFileID_07ed25fb6190342a(arg0:u32)->bool{arg0&0x80000000!=0}\n fn cut_g_Checksum_cc3471f5aee664c0(arg0:Slice<u8>)->u32{\n  let mut crc=0xffff_ffffu32;\n  for i in 0..arg0.len(){\n   crc^=u32::from(arg0.get(i));\n   for _ in 0..8{crc=if crc&1!=0{(crc>>1)^0xedb8_8320}else{crc>>1};}\n  }\n  !crc\n }\n fn cut_g_Reset_fe1c0d8322a4883e(receiver:Ptr<Summary>){reset_adapter::method::s_1_g_Reset(receiver)}\n}\nfn point(p:&ValuePtr)->String{format!(\"{},{},{}\",p.f_0_g_Offset,p.f_1_g_Length,p.f_2_g_FileID)}\nfn ptr(o:u64,n:u32,f:u32)->ValuePtr{ValuePtr{f_0_g_Offset:o,f_1_g_Length:n,f_2_g_FileID:f}}\nfn ent(sub:u8,p:Slice<ValuePtr>)->Entry{Entry{f_0_g_SubIndex:sub,f_1_g_Ptrs:p}}\nfn desc<T:Clone+'static>(s:&Slice<T>,fmt:impl Fn(&T)->String)->String{\n let rows=(0..s.len()).map(|i|fmt(&s.get(i))).collect::<Vec<_>>();\n format!(\"{},{},{}[{}]\",s.is_nil(),s.len(),s.cap(),rows.join(\";\"))\n}\nfn fmt_id(v:&u32)->String{v.to_string()}\nfn fmt_entry(e:&Entry)->String{format!(\"{}{{{}}}\",e.f_0_g_SubIndex,desc(&e.f_1_g_Ptrs,point))}\n#[derive(Default)] struct Old{ids:Slice<u32>,entries:Slice<Entry>,arena:Slice<ValuePtr>,nested:Slice<ValuePtr>}\nfn setup(mode:u8,persistent:&Ptr<Summary>)->(Ptr<Summary>,Old){\n if mode==4{return (Ptr::default(),Old::default())}\n if mode==1{return (persistent.clone(),Old::default())}\n if mode==0{return (Ptr::new(Summary::default()),Old::default())}\n if mode==5{return (Ptr::new(Summary{f_0_g_K:0,f_1_g_DistinctFileIDs:Slice::literal(vec![]),f_2_g_Entries:Slice::literal(vec![]),f_3_g_ptrArena:Slice::literal(vec![])}),Old::default())}\n if mode==2{\n  let ids=Slice::literal(vec![9001,11,12,13,14,15,9002]);\n  let arena=Slice::literal(vec![ptr(9001,91,901),ptr(10,1,101),ptr(20,2,102),ptr(30,3,103),ptr(40,4,104),ptr(50,5,105),ptr(60,6,106),ptr(9002,92,902)]);\n  let entries=Slice::literal(vec![ent(90,Slice::default()),ent(7,arena.view(Some(1),Some(3),Some(4))),ent(8,arena.view(Some(3),Some(4),Some(5))),ent(9,Slice::default()),ent(91,arena.view(Some(6),Some(7),Some(8)))]);\n  let s=Ptr::new(Summary{f_0_g_K:9,f_1_g_DistinctFileIDs:ids.view(Some(1),Some(3),Some(6)),f_2_g_Entries:entries.view(Some(1),Some(3),Some(4)),f_3_g_ptrArena:arena.view(Some(1),Some(3),Some(7))});\n  let nested=entries.get(1).f_1_g_Ptrs;return (s,Old{ids,entries,arena,nested})\n }\n if mode==3{\n  let ids=Slice::literal(vec![13]);let arena=Slice::literal(vec![ptr(500,5,500)]);let entries=Slice::literal(vec![ent(8,arena.view(Some(0),Some(1),Some(1)))]);\n  let s=Ptr::new(Summary{f_0_g_K:9,f_1_g_DistinctFileIDs:ids.clone(),f_2_g_Entries:entries.clone(),f_3_g_ptrArena:arena.clone()});\n  let nested=entries.get(0).f_1_g_Ptrs;return(s,Old{ids,entries,arena,nested})\n }\n panic!(\"different fixture mode\")\n}\nfn state(label:&str,phase:&str,code:&str,text:&str,s:&Ptr<Summary>,old:&Old){\n let (a,b,c,d)=if s.is_nil(){(\"nil\".to_string(),\"-\".to_string(),\"-\".to_string(),\"-\".to_string())}\n else{let q=s.deref_place().load();(q.f_0_g_K.to_string(),desc(&q.f_1_g_DistinctFileIDs,fmt_id),desc(&q.f_2_g_Entries,fmt_entry),desc(&q.f_3_g_ptrArena,point))};\n println!(\"{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}\",label,phase,code,text,a,b,c,d,desc(&old.ids,fmt_id),desc(&old.entries,fmt_entry),desc(&old.arena,point),desc(&old.nested,point))\n}\nfn classify(err:&InterfaceValue,corrupt:&InterfaceValue)->(&'static str,String){\n if err.is_nil(){return(\"nil\",String::new())}\n let text=error_text(err);\n if err.go_equal(corrupt).unwrap(){return(\"corrupt\",text)}\n if text==\"valuelog: nil summary dst\"{return(\"fresh\",text)}\n panic!(\"different actual error\")\n}\nfn take<'a>(raw:&mut &'a [u8],n:usize)->&'a [u8]{assert!(n<=raw.len());let (head,tail)=raw.split_at(n);*raw=tail;head}\nfn invoke(k:u8,plain:&[u8],s:&Ptr<Summary>,corrupt:&InterfaceValue)->InterfaceValue{\n decoder::s_1_g_decodeLeafValuePtrSummary::<Cuts>(k,Slice::literal(plain.to_vec()),s.clone(),corrupt.clone())\n}\nfn main(){\n let args=std::env::args_os().collect::<Vec<_>>();assert_eq!(args.len(),2);\n let bytes=std::fs::read(&args[1]).unwrap();assert!(bytes.len()<=65536&&bytes.len()>=4);\n let mut raw=bytes.as_slice();let count=u32::from_le_bytes(take(&mut raw,4).try_into().unwrap());assert_eq!(count,27);\n let persistent=Ptr::new(Summary::default());let corrupt=error_value(b\"valuelog: corrupt record\".to_vec());\n for _ in 0..count{\n  let hdr=take(&mut raw,8);let label=std::str::from_utf8(take(&mut raw,usize::from(hdr[0]))).unwrap();\n  let (mode,k,action)=(hdr[1],hdr[2],hdr[3]);let plain=take(&mut raw,u32::from_le_bytes(hdr[4..8].try_into().unwrap()) as usize);assert!(plain.len()<=2048);\n  let(s,old)=setup(mode,&persistent);\n  state(label,\"before\",\"-\",\"\",&s,&old);\n  let err=invoke(k,plain,&s,&corrupt);let(code,text)=classify(&err,&corrupt);\n  state(label,\"after\",code,&text,&s,&old);\n  if action!=0{\n   assert_eq!(code,\"nil\");assert!(!s.is_nil());let q=s.deref_place().load();assert!(q.f_3_g_ptrArena.len()>=3&&q.f_2_g_Entries.len()>0);\n   let mut p=q.f_3_g_ptrArena.get(0);p.f_0_g_Offset=0x123456789abcdef0;q.f_3_g_ptrArena.set(0,p);\n   let idx=if action==1{1}else{assert_eq!(action,2);0};let mut p=old.nested.get(idx);p.f_1_g_Length=77;old.nested.set(idx,p);\n   let first=q.f_2_g_Entries.get(0).f_1_g_Ptrs;assert_eq!(first.len(),2);assert_eq!(first.cap(),2);\n   let mut p=first.get(1);p.f_0_g_Offset=0x0fedcba987654321;first.set(1,p);\n   assert_eq!(point(&first.get(0)),point(&q.f_3_g_ptrArena.get(0)));assert_eq!(point(&first.get(1)),point(&q.f_3_g_ptrArena.get(1)));\n   state(label,\"mutated\",code,&text,&s,&old);\n  }\n  if mode==4{\n   let other=invoke(k,plain,&s,&corrupt);\n   assert_eq!(code,\"fresh\");assert!(!other.is_nil()&&!other.go_equal(&err).unwrap()&&!other.go_equal(&corrupt).unwrap());\n   assert_eq!(error_text(&other),text);println!(\"{}|identity|true\",label);\n  }\n }\n assert!(raw.is_empty());\n}\n"

def verify_original_source(source,prior):
    need(source.is_absolute() and source.resolve(strict=True)==source and source.is_dir(),"different physical pinned original source checkout")
    def git(*args):
        r=run(["git","--no-replace-objects",*args],source,None,30)
        need(r.returncode==0 and not r.stderr,"different exact original source Git state")
        return r.stdout
    need(git("rev-parse","HEAD").strip().decode()==PIN and git("rev-parse","HEAD^{tree}").strip().decode()==TREE and
         not git("status","--porcelain=v1","--untracked-files=all"),"different exact original pinned read-only source")
    source_rows={
      "internal/valuelog/vptr_summary.go":"0b2720966b72bc39300b9f573d246348a455c1a4",
      "internal/valuelog/valuelog.go":"ade8e1a9a0cb91d79bf4bc5b3ed6f0fdba2f59fd",
      "engine/page/page.go":"fa4c8cffe1867a3d27013114be62233a4c87cce7",
      "engine/page/value_log.go":"ab4b274c28c386ede931f045b0a6dafb9d8bd70c",
      "internal/crc/crc.go":"4f8d062a4b6744524306d250d1af62c15fe0eae6"}
    raw={}
    for name,blob in source_rows.items():
        b=physical(source/name).read_bytes()
        need(git_blob(b)==blob and git("cat-file","blob",blob)==b,"different exact pinned source Git file "+name)
        raw[name]=b
    original=prior["original"]
    s=raw["internal/valuelog/vptr_summary.go"];page=raw["engine/page/page.go"];mask=raw["engine/page/value_log.go"];error=raw["internal/valuelog/valuelog.go"];crc=raw["internal/crc/crc.go"]
    need(original.get("commit")==PIN and original.get("tree")==TREE and original.get("go_blob")==source_rows["internal/valuelog/vptr_summary.go"] and
         original.get("go_sha256")==sha(s) and (original.get("go_start"),original.get("go_end"))==(8318,11410),"different exact retained original decoder source selection")
    rows={
      "constants":(s,227,597,"c23380711702ffe3b36e3307493749b584c0b8b0"),
      "entry":(s,746,826,"8052f697b71ff58a422497527a1e60db8aa74880"),
      "summary":(s,1233,1397,"08fc43bfc4add77487b13c62608d814ef02ce4f4"),
      "reset":(s,1399,1580,"1d507dbe80ba4bdfc9d9198640ef92ab8b0e0f75"),
      "decoder":(s,8318,11410,"f03c5b9e9ee1783c7e8224ab7c95338d6e6532e5"),
      "valueptr":(page,2137,2206,"739a273e382ebf5999e964f7f2e0895255a6af1b"),
      "mask":(mask,14,58,"9749988831ce84f95bbfcd0d1a3b78e76fe634f8"),
      "errcorrupt":(error,639,698,"f07f9e1101d28ba77b9c9e42a8183ef683fb314e")}
    decl={}
    for name,(data,start,end,blob) in rows.items():
        b=data[start:end];need(git_blob(b)==blob,"different exact original isolated source declaration "+name);decl[name]=b
    need(sha(decl["decoder"])==original["declaration_sha256"]=="2b2ba5d4387d901d728f51c73a145cba18739077777694d936e1bf12fce57422" and
         sha(decl["decoder"][decl["decoder"].index(b"{"):])==original["body_sha256"]=="71889aae4fa85246e7d695065ebfdaee255ea101ca5dfc7fbdb624bcf1e32b19" and
         decl["errcorrupt"]==b'ErrCorrupt         = errors.New("valuelog: corrupt record")' and
         decl["mask"]==b"const valueLogFileIDMask uint32 = 0x80000000","different exact original decoder/error/mask source")
    cuts=original["physical_direct_cut_sources"]
    def cut(key,data):
        row=cuts[key];b=data[row["go_start"]:row["go_end"]]
        need(sha(data)==row["go_sha256"] and git_blob(data)==row["go_file_blob"] and sha(b)==row["declaration_sha256"] and
             sha(b[b.index(b"{"):])==row["body_sha256"],"different exact independently pinned original cut source")
        return b
    need(cut("go.method/v1:treedb.dev/internal/valuelog#LeafFrameValuePtrSummary.Reset",s)==decl["reset"],"different exact generated Reset source identity")
    decl["ismask"]=cut("go.func/v1:treedb.dev/engine/page#IsValueLogFileID",mask)
    checksum=cut("go.func/v1:treedb.dev/internal/crc#Checksum",crc)
    need(b"CRC-32/IEEE" in crc and b"hash/crc32.ChecksumIEEE" in crc and
         b"return crc32.Checksum(data, table)" in checksum and b"table           = crc32.MakeTable(crc32.IEEE)" in crc,
         "different actual documented IEEE caller-cut source")
    files={
      "go.mod":b"module treedb.dev\n\ngo 1.26.3\n",
      "engine/page/isolated.go":b"package page\n"+decl["valueptr"]+b"\n"+decl["mask"]+b"\n"+decl["ismask"]+b"\n",
      "internal/crc/isolated.go":b"package crc\nimport \"hash/crc32\"\n// Caller-owned exact bounded IEEE checksum cut, not the original accelerated implementation.\nfunc Checksum(data []byte) uint32 { return crc32.ChecksumIEEE(data) }\n",
      "internal/valuelog/isolated.go":b"package valuelog\nimport(\"encoding/binary\";\"errors\";\"fmt\";\"os\";\"strings\";\"treedb.dev/engine/page\";\"treedb.dev/internal/crc\")\n"+decl["constants"]+b"\nvar (\n\t"+decl["errcorrupt"]+b"\n)\n"+
          b"\n".join(decl[name] for name in ("entry","summary","reset","decoder"))+b"\n"+GO_DRIVER.encode(),
      "cmd/fixture/main.go":b"package main\nimport \"treedb.dev/internal/valuelog\"\nfunc main(){valuelog.Run()}\n"}
    need(files["internal/valuelog/isolated.go"].count(decl["decoder"])==1 and files["internal/valuelog/isolated.go"].count(decl["reset"])==1,
         "different exact isolated original declaration custody")
    evidence={name:{"git_blob":source_rows[name],"sha256":sha(data),"bytes":len(data)} for name,data in raw.items()}
    evidence["declarations"]={name:{"git_blob":git_blob(data),"sha256":sha(data),"bytes":len(data)} for name,data in decl.items()}
    evidence["crc_cut"]={"go_source_sha256":sha(checksum),"caller_adapter":"standard hash/crc32.ChecksumIEEE; no accelerated original CRC execution"}
    return files,evidence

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



def write_files(root,files):
    root.mkdir(mode=0o700)
    for name,data in files.items():
        path=root/name
        rel=PurePosixPath(name)
        need(not rel.is_absolute() and ".." not in rel.parts and isinstance(data,bytes),"different isolated file path")
        path.parent.mkdir(mode=0o700,parents=True,exist_ok=True)
        with path.open("xb") as f:f.write(data)
def recheck(root,files):
    for name,data in files.items():need(physical(root/name).read_bytes()==data,"different exact isolated source bytes "+name)
def public_bundle(out,files,aliases,report):
    # Successful public generated source custody only; do not include
    # raw DB/trailer inputs, stdout pointer rows, executable bytes,
    # raw artifacts, credentials, environment or private paths.
    need(report.get("outcome")=="actual_original_decoder_and_generated_reset_isolated_native_rust_parity" and
         report.get("original_application_executed") is False and report.get("source_compiler_invoked") is False,
         "public source export requires measured isolated parity")
    allfiles=dict(files);allfiles["reset/alias-map.json"]=(json.dumps(aliases,sort_keys=True,indent=2)+"\n").encode()
    roster={}
    total=0
    for name,raw in sorted(allfiles.items()):
        need(re.fullmatch(r"[A-Za-z0-9_./-]+\.(rs|json)",name) and not PurePosixPath(name).is_absolute() and ".." not in PurePosixPath(name).parts and
             0<len(raw)<=2<<20,"different bounded public generated source member")
        total+=len(raw);need(total<=2<<20,"different bounded aggregate public generated source")
        roster[name]={"bytes":len(raw),"sha256":sha(raw),"source":raw.decode("utf-8")}
    manifest={"schema":"rg-retained-public-decoder-reset-source-bundle/v1","decoder_source_head":DECODER_HEAD,
              "reset_source_head":RESET_HEAD,"raw_zip_preserved":False,"raw_database_preserved":False,
              "original_application_executed":False,"source_compiler_invoked":False,"files":roster}
    raw=(json.dumps(manifest,sort_keys=True,indent=2)+"\n").encode()
    need(len(raw)<=4<<20,"different bounded public source manifest")
    with (out/"public-source-bundle.json").open("xb") as f:f.write(raw)
    return {"bytes":len(raw),"sha256":sha(raw),"file_count":len(roster),"raw_zip_preserved":False,"raw_database_preserved":False}
def export_public_source(out):
    out=Path(out);need(out.is_absolute() and out.resolve(strict=True)==out and out.is_dir(),"different exact successful output directory")
    result=json.loads(physical(out/"RESULT.json").read_bytes())
    need(result.get("outcome")=="actual_original_decoder_and_generated_reset_isolated_native_rust_parity" and
         result.get("original_application_executed") is False and result.get("source_compiler_invoked") is False,
         "public source export requires measured successful parity")
    path=physical(out/"public-source-bundle.json");need(0<path.stat().st_size<=4<<20,"different bounded manifest")
    raw=path.read_bytes();m=json.loads(raw);pin=result["public_source_bundle"]
    need(len(raw)==pin["bytes"] and sha(raw)==pin["sha256"] and m.get("schema")=="rg-retained-public-decoder-reset-source-bundle/v1" and
         m.get("decoder_source_head")==DECODER_HEAD and m.get("reset_source_head")==RESET_HEAD and
         m.get("raw_zip_preserved") is False and m.get("raw_database_preserved") is False and len(m["files"])==pin["file_count"],
         "different verified successful public generated manifest")
    roster={};total=0
    for name,row in m["files"].items():
        need(re.fullmatch(r"[A-Za-z0-9_./-]+\.(rs|json)",name) and not PurePosixPath(name).is_absolute() and ".." not in PurePosixPath(name).parts,
             "different public source member path")
        data=row["source"].encode();total+=len(data)
        need(0<len(data)<=2<<20 and total<=2<<20 and len(data)==row["bytes"] and sha(data)==row["sha256"],"different exact public source asset in manifest")
        roster[name]={"bytes":len(data),"sha256":sha(data)}
    required={"decoder/"+name for name in DECODER_FILES}|{"decoder/lib.rs","reset/reset.rs","reset/old-types.rs","reset/reset-fragment.json","reset/lib.rs","reset/alias-map.json","driver/main.rs"}
    need(set(roster)==required,"different exact source-only export roster")
    chunk=3072
    print(json.dumps({"retained_public_source_bundle":{"schema":"rg-retained-public-fragment-bundle/v1","encoding":"base64","manifest_bytes":len(raw),
          "manifest_sha256":sha(raw),"chunk_bytes":chunk,"chunks":(len(raw)+chunk-1)//chunk,"files":roster}},sort_keys=True),flush=True)
    for offset in range(0,len(raw),chunk):
        data=raw[offset:offset+chunk]
        print(json.dumps({"retained_public_source_chunk":{"offset":offset,"bytes":len(data),"sha256":sha(data),"base64":base64.b64encode(data).decode("ascii")}},sort_keys=True),flush=True)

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
    for name in ("decoder","diagnostics","reset","writer","original-source","go","rustc","out"):parser.add_argument("--"+name,required=True)
    args=parser.parse_args()
    paths={name:physical(getattr(args,name)) for name in ("decoder","diagnostics","reset","writer")}
    original=Path(args.original_source);go=physical(args.go,executable=True);rustc=physical(args.rustc,executable=True)
    out=Path(args.out);need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists(),"proof output not fresh")
    out.mkdir(mode=0o700)
    repo=Path(__file__).resolve(strict=True).parents[2]
    report={"schema":"rg-original-decoder-retained-generated-reset-runtime-continuation/v1","outcome":"incomplete",
       "decoder_source_head":DECODER_HEAD,"reset_source_head":RESET_HEAD,"source_compiler_invoked":False,
       "original_writer_executed":False,"original_reader_executed":False,"original_application_executed":False,"original_package_startup_executed":False,
       "caller_cuts":{"checksum":"real IEEE (native standard library / Rust independent bit recurrence), no accelerated original execution",
                      "page":"exact checked page.IsValueLogFileID source mask","error":"exact caller singleton and fresh error identities",
                      "reset":"exact retained generated Reset method via verified cross-crate nominal alias"}}
    try:
        report["artifacts"]={name:{"id":pin[0],"bytes":pin[1],"sha256":pin[2]} for name,pin in
          (("decoder",DECODER_SOURCE_ARTIFACT),("diagnostics",DECODER_DIAG_ARTIFACT),("reset",RESET_ARTIFACT),("writer",WRITER_ARTIFACT))}
        private,tools=linker_path(out);report["linker_tools"]=tools
        rust_env=dict(os.environ,PATH=str(private),LC_ALL="C",TZ="UTC")
        need(shutil.which("go",path=rust_env["PATH"]) is None,"Rust path unexpectedly contains Go")
        rv=run([rustc,"--version"],out,rust_env,30);report["rust_profile"]=saved(rv,out,"rust-version")
        need(rv.returncode==0 and rv.stdout.startswith(b"rustc 1.93.1 ") and not rv.stderr,"different actual pinned Rust toolchain")
        for name in ("home","gopath","gocache","gomodcache","tmp"):(out/name).mkdir(mode=0o700)
        go_env={"PATH":os.environ["PATH"],"HOME":str(out/"home"),"GOPATH":str(out/"gopath"),"GOCACHE":str(out/"gocache"),"GOMODCACHE":str(out/"gomodcache"),
           "TMPDIR":str(out/"tmp"),"GOTMPDIR":str(out/"tmp"),"GOENV":"off","GOWORK":"off","GOFLAGS":"","GOEXPERIMENT":"",
           "GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local","GOTELEMETRY":"off","GOPROXY":"off",
           "GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off","GOPRIVATE":"","GONOSUMDB":"none","GOINSECURE":"","LC_ALL":"C","TZ":"UTC"}
        gv=run([go,"env","GOVERSION"],out,go_env,30);report["go_profile"]=saved(gv,out,"go-version")
        need(gv.returncode==0 and gv.stdout==b"go1.26.3\n" and not gv.stderr,"different actual pinned Go toolchain")
        gr=run([go,"env","GOROOT"],out,go_env,30)
        need(gr.returncode==0 and not gr.stderr,"different actual pinned Go SDK root")
        stock_root=Path(gr.stdout.strip().decode()).resolve(strict=True);need((stock_root/"bin/go").resolve(strict=True)==go,"different selected Go SDK executable")
        decoder,df,prior,source_summary=verify_retained_decoder(paths["decoder"],paths["diagnostics"],repo,stock_root)
        old,rf,old_named=verify_retained_reset(paths["reset"])
        need(df["go_memory.rs"]==rf["go_memory.rs"],"different actual generated decoder/Reset memory runtime bytes")
        alias,aliases,named=build_reset_alias_map(old,decoder);report["alias_map"]=aliases;report["alias_controls"]=alias_controls(old,decoder)
        report["decoder_source_receipts"]={"file_hashes":source_summary["file_hashes"],"runtime_source_custody":source_summary["runtime_source_custody"],"cut_trait_sha256":source_summary["cut_trait_sha256"]}
        native_files,source_pins=verify_original_source(original,prior);report["original_source_receipts"]=source_pins
        authentic,leaf=verified_leaf_trailers(paths["writer"]);report["authentic_input_custody"]=leaf
        input_raw,expected,cases=fixture_cases(authentic);report["cases"]=cases
        report["expected"]={"rows":expected.count(b"\n"),"bytes":len(expected),"sha256":sha(expected)}
        input_path=out/"fixture.bin"
        with input_path.open("xb") as f:f.write(input_raw)
        decoder_lib=b"pub mod go_memory;\npub mod go_callable;\npub mod go_interface;\npub mod go_interface_std;\npub mod go_fmt_scalar;\npub mod go_memory_types;\npub mod go_root_observation_abi;\npub mod decoder;\n"
        decoder_files={**df,"lib.rs":decoder_lib}
        reset_files={"reset.rs":rf["method.rs"],"old-types.rs":rf["go_memory_types.rs"],"reset-fragment.json":rf["method-fragment.json"],"lib.rs":alias}
        driver=RUST_DRIVER
        for a,b in (("@SUMMARY@",named[SUMMARY]),("@ENTRY@",named[ENTRY]),("@VALUE@",named[VALUE])):
            need(a in driver,"missing exact isolated caller ABI placeholder");driver=driver.replace(a,b)
        need("@" not in driver,"different unresolved decoder driver ABI")
        driver_files={"main.rs":driver.encode()}
        roots={"native":out/"native-source","decoder":out/"decoder-source","reset":out/"reset-source","driver":out/"driver-source"}
        groups={"native":native_files,"decoder":decoder_files,"reset":reset_files,"driver":driver_files}
        for name,files in groups.items():write_files(roots[name],files)
        report["isolated_source_files"]={name:{path:{"bytes":len(raw),"sha256":sha(raw)} for path,raw in files.items()} for name,files in groups.items()}
        builds={};executables={};libs={};runs={};deps={};dep_specs={}
        report["builds"]=builds;report["binaries"]=executables;report["libraries"]=libs;report["runs"]=runs;report["rust_dep_info"]=deps
        native_bin=out/"native"
        p=run([go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",native_bin,"./cmd/fixture"],roots["native"],go_env,180)
        builds["native"]=saved(p,out,"build-native")
        need(p.returncode==0,"isolated exact original decoder/Reset native compile refused")
        executables["native"]=digest_file(native_bin)
        for profile,opt in (("debug","0"),("release","3")):
            d=out/profile;d.mkdir(mode=0o700)
            dec=d/"libdecoder_types_runtime.rlib";rst=d/"libreset_adapter.rlib";exe=d/"driver"
            common=[rustc,"--edition=2021","-C","opt-level="+opt]
            p=run([*common,"--crate-name","decoder_types_runtime","--crate-type=rlib","--emit=link,dep-info","--out-dir",d,roots["decoder"]/"lib.rs"],d,rust_env,180)
            builds[profile+"-decoder"]=saved(p,out,"build-"+profile+"-decoder")
            need(p.returncode==0,"actual retained decoder Rust crate refused "+profile);libs[profile+"-decoder"]=digest_file(dec)
            key=profile+"-decoder";dep_specs[key]=(d/"decoder_types_runtime.d",dec,[roots["decoder"]/name for name in decoder_files if name.endswith(".rs")],[]);deps[key]=verify_depinfo(*dep_specs[key])
            p=run([*common,"--crate-name","reset_adapter","--crate-type=rlib","--emit=link,dep-info","--out-dir",d,"--extern","decoder_types_runtime="+str(dec),"-L","dependency="+str(d),roots["reset"]/"lib.rs"],d,rust_env,180)
            builds[profile+"-reset"]=saved(p,out,"build-"+profile+"-reset")
            need(p.returncode==0,"actual retained generated Reset alias crate refused "+profile);libs[profile+"-reset"]=digest_file(rst)
            need(digest_file(dec)==libs[profile+"-decoder"],"supplied exact decoder extern changed during Reset alias compile")
            key=profile+"-reset";dep_specs[key]=(d/"reset_adapter.d",rst,[roots["reset"]/"lib.rs",roots["reset"]/"reset.rs"],[dec]);deps[key]=verify_depinfo(*dep_specs[key])
            p=run([*common,"--crate-name","driver","--emit=link,dep-info","--out-dir",d,"--extern","decoder_types_runtime="+str(dec),"--extern","reset_adapter="+str(rst),
                "-L","dependency="+str(d),"-C","linker="+tools["cc"]["path"],roots["driver"]/"main.rs"],d,rust_env,180)
            builds[profile+"-driver"]=saved(p,out,"build-"+profile+"-driver")
            need(p.returncode==0,"actual retained isolated original decoder Rust caller refused "+profile);executables[profile]=digest_file(exe)
            need(digest_file(dec)==libs[profile+"-decoder"] and digest_file(rst)==libs[profile+"-reset"],"supplied exact decoder/Reset extern changed during caller compile")
            key=profile+"-driver";dep_specs[key]=(d/"driver.d",exe,[roots["driver"]/"main.rs"],[dec,rst]);deps[key]=verify_depinfo(*dep_specs[key])
        for label,binary in (("native",native_bin),("debug",out/"debug/driver"),("release",out/"release/driver")):
            p=run([binary,input_path],out,go_env if label=="native" else rust_env,90)
            runs[label]=saved(p,out,label)
            if p.stdout!=expected:
                got=p.stdout.splitlines();want=expected.splitlines()
                report["first_mismatching_row_index"]=next((i for i,(a,b) in enumerate(zip(got,want)) if a!=b),min(len(got),len(want)))
            need(p.returncode==0 and p.stdout==expected and not p.stderr,"different isolated independent expected decoder transcript: "+label)
        for name,files in groups.items():recheck(roots[name],files)
        need(physical(input_path).read_bytes()==input_raw and verify_original_source(original,prior)==(native_files,source_pins),"different exact retained isolated input/original source custody")
        for label,binary in (("native",native_bin),("debug",out/"debug/driver"),("release",out/"release/driver")):
            need(digest_file(binary)==executables[label],"different exact isolated executable bytes")
        for profile in ("debug","release"):
            for label,leafname in (("decoder","libdecoder_types_runtime.rlib"),("reset","libreset_adapter.rlib")):
                need(digest_file(out/profile/leafname)==libs[profile+"-"+label],"different exact isolated Rust library custody")
        need(all(verify_depinfo(*spec)==deps[label] for label,spec in dep_specs.items()),"actual Rust dep-info custody changed")
        for name,row in tools.items():
            tool=physical(Path(row["path"]),executable=True)
            need((private/name).resolve(strict=True)==tool and digest_file(tool)=={"sha256":row["sha256"],"bytes":row["bytes"]},"different exact private linker tool custody")
        for name,pin in (("decoder",DECODER_SOURCE_ARTIFACT),("diagnostics",DECODER_DIAG_ARTIFACT),("reset",RESET_ARTIFACT),("writer",WRITER_ARTIFACT)):
            need(digest_file(paths[name])=={"sha256":pin[2],"bytes":pin[1]},"different exact finalized prior artifact custody")
        need(verify_retained_decoder(paths["decoder"],paths["diagnostics"],repo,stock_root)==(decoder,df,prior,source_summary),"retained decoder source/runtime/SDK custody changed")
        report["rust_build_and_run_go_free_path"]=True
        report["outcome"]="actual_original_decoder_and_generated_reset_isolated_native_rust_parity"
        public={**{"decoder/"+name:raw for name,raw in decoder_files.items()},**{"reset/"+name:raw for name,raw in reset_files.items()},
                **{"driver/"+name:raw for name,raw in driver_files.items()}}
        report["public_source_bundle"]=public_bundle(out,public,aliases,report)
        return 0
    except (ProofError,OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        report["outcome"]="retained_decoder_runtime_only_failure";report["reason"]=str(e);return 1
    finally:
        (out/"RESULT.json").write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
        print(json.dumps(report,sort_keys=True))
if __name__=="__main__":
    if len(sys.argv)==3 and sys.argv[1]=="--export-public-source-bundle":
        export_public_source(sys.argv[2]);sys.exit(0)
    sys.exit(main())
