#!/usr/bin/env python3
"""Extract only exact public generated movement source and compact provenance
from the qualified fifth-body witness. No compiler/native/Rust execution,
no database, binaries, input archives, stdout/stderr or vendor extraction.
"""
import argparse
import base64
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import stat
import zipfile

ARTIFACT=18004185590
ARCHIVE_BYTES=872483
ARCHIVE_SHA="9c3604af2808cb9bcd44cfdb85945b374182ffe386db3f5e4bcc4cc7a3ed3159"
WITNESS_HEAD="2665430029b0bdb6e25b94d60fe57fb61512b2f2"
ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
NAMES=("root.rs","go_memory_types.rs","go_root_cut_abi.rs","advance_generated.rs","go_advance_types.rs","go_advance_cut_abi.rs",
       "setkey_generated.rs","go_setkey_types.rs","get16_generated.rs","ensure_generated.rs","go_ensure_types.rs")
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return [len(raw),sha(raw)]
def safe(name):
    p=PurePosixPath(name)
    return name and not p.is_absolute() and p.as_posix()==name and all(part not in ("",".","..") for part in p.parts) and all(c not in name for c in ("\\","\x00","\r","\n"))
def main():
    p=argparse.ArgumentParser();p.add_argument("--archive",type=Path,required=True);a=p.parse_args()
    path=a.archive;need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file(),"different actual physical source artifact")
    with path.open("rb") as f:archive=f.read(ARCHIVE_BYTES+1)
    need(len(archive)==ARCHIVE_BYTES and sha(archive)==ARCHIVE_SHA,"different exact qualified fifth source artifact")
    with zipfile.ZipFile(io.BytesIO(archive)) as z:
        rows=z.infolist();names={r.filename for r in rows}
        need(len(rows)==len(names)==98 and all(safe(r.filename) and not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and
             not(r.flag_bits&1) and 0<=r.file_size<=16<<20 for r in rows) and sum(r.file_size for r in rows)<=64<<20,
             "different actual bounded fifth evidence archive roster")
        def read(member,limit=8<<20):
            need(member in names and z.getinfo(member).file_size<=limit,"missing exact allowed source evidence member "+member)
            raw=z.read(member);need(len(raw)==z.getinfo(member).file_size,"different exact evidence member extent")
            return raw
        result=json.loads(read("proof/RESULT.json"))
        need(result["status"]=="PASS" and result["prior_source_translation_replayed"] is False and result["old_writer_or_application_executed"] is False and
             result["same_live_checked_record_and_memory"] is True and result["full_go_layout"] is False and result["generated_root_traversal"] is False and
             result["actual_generated_methods"]==["Iterator.Next","combinedLeafKeyState.advanceOne","combinedLeafKeyState.setKey","getUint16LEAt","combinedLeafKeyState.ensureScratch"] and
             result["rust_asserted_cut_counts"]=={"generated_advanceOne":5,"generated_setKey":5,"generated_getUint16LEAt":10,"generated_ensureScratch":1} and
             all(result["rust"][mode]["source_prerequisites"]==22 and result["rust"][mode]["minlz_prerequisites"]==50 for mode in ("debug","release")),
             "different actual qualified fifth source/entered movement evidence")
        custody=json.loads(read("proof/rust-source-dependency-custody.json"))["source"]
        need(len([n for n in custody if n.startswith("src/")])==22,"different exact qualified source dependency census")
        files={name:read("rust-live/src/"+name,128<<10) for name in NAMES}
        files["next_adapter.rs"]=read("proof/materialized-hand-adapter.rs",128<<10)
        for name,raw in files.items():
            need(pin(raw)==custody["src/"+name] and raw.decode("utf-8").encode()==raw and b"\x00" not in raw,
                 "different exact linked public generated/shim source "+name)
        need(sha(files["root.rs"])==result["next_source_pins"]["rust_sha256"] and
             sha(files["go_memory_types.rs"])==result["next_source_pins"]["rust_types_sha256"] and
             sha(files["go_root_cut_abi.rs"])==result["next_source_pins"]["cut_trait_sha256"] and
             sha(files["get16_generated.rs"])==result["get16_source_sha256"],
             "different exact retained unrelocated generated source")
        ensure=json.loads(read("proof/ensure-source/same-live-ensure-ABI.json"))
        need(ensure["nominal_type"]=="treedb.dev/internal/tree.combinedLeafKeyState" and len(ensure["original_fields"])==19 and
             ensure["projected_ordinals"]==[11,12] and ensure["original_rust_sha256"]==result["ensure_source_sha256"] and
             ensure["relocated_rust_sha256"]==sha(files["ensure_generated.rs"]) and ensure["alias_sha256"]==sha(files["go_ensure_types.rs"]),
             "different existing exact shared ensureScratch source/ABI relocation receipt")
        adapter=json.loads(read("proof/hand-adapter-authority.json"))
        need(adapter["hand_advance_primitives"]==[] and adapter["generated_ensureScratch"]=="s_1_g_ensureScratch" and
             adapter["actual_materialized"]==pin(files["next_adapter.rs"]),"different actual explicit selected hand shim boundary")
        # Preserve only source hashes, original identities, bounded
        # authority and the actual linked public source files. No DB,
        # native/Rust executable hashes or observation transcript exported.
        manifest={"schema":"rg-durable-public-generated-iterator-movement-source/v1","original_commit":ORIGINAL,
            "original_tree":ORIGINAL_TREE,"qualified_witness_head":WITNESS_HEAD,"qualified_source_artifact":{"id":ARTIFACT,"bytes":ARCHIVE_BYTES,"sha256":ARCHIVE_SHA},
            "generated_methods":result["actual_generated_methods"],"source_pins":{"next":result["next_source_pins"],"advance":result["advance_source_pins"],"get16":result["get16_source_sha256"],"ensure":result["ensure_source_sha256"]},
            "shared_ensure_abi":ensure,"linked_public_source":{name:pin(raw) for name,raw in files.items()},
            "ordinary_runtime_asset_pins":{name:custody["src/"+name] for name in ("go_memory.rs","go_callable.rs")},
            "hand_initialization_storage":True,"entered_hand_movement_cut":False,"other_next_error_cuts_unentered":True,
            "full_layout_or_traversal_authority":False,"compiler_native_rust_executed":False}
        for name,raw in sorted(files.items()):
            chunks=[raw[i:i+3072] for i in range(0,len(raw),3072)]
            need(chunks and len(chunks)<=43,"different bounded public source chunk census")
            for index,part in enumerate(chunks):
                print("RG_DURABLE_PUBLIC_SOURCE_CHUNK "+json.dumps({"name":name,"index":index,"count":len(chunks),"bytes":len(raw),"sha256":sha(raw),"chunk_bytes":len(part),"chunk_sha256":sha(part),"base64":base64.b64encode(part).decode("ascii")},sort_keys=True),flush=True)
        print("RG_DURABLE_PUBLIC_MANIFEST "+json.dumps(manifest,sort_keys=True,separators=(",",":")),flush=True)
if __name__=="__main__":main()
