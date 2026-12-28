#!/usr/bin/env python3
"""Verify permanent public lower-search source evidence against the exact actual archive.
No extraction, prior compiler/native/Rust execution, DB, executable, or transcript export.
"""
import argparse,hashlib,io,json,stat,zipfile
from pathlib import Path,PurePosixPath
ARCHIVE=(152614,"20393c4cbd369c1130bedcd677a3ceaf3d70c773cd6daf64e9b70eca711e6fc8")
MANIFEST=(4609,"6999b3c6fcea27bd25365f79d79a6b1ddb4182be0b5edce3fa4c45b3397a5406")
SOURCES={"root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","lower_adapter.rs"}
OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
def need(ok,msg):
    if not ok:raise ValueError(msg)
def pin(raw):return (len(raw),hashlib.sha256(raw).hexdigest())
def archive_source(path):
    need(path.is_absolute() and path.resolve(strict=True)==path and path.is_file() and path.stat().st_size==ARCHIVE[0],"different immutable actual runtime archive extent")
    with path.open("rb") as f:raw=f.read(ARCHIVE[0]+1)
    need(pin(raw)==ARCHIVE,"different immutable actual runtime archive bytes")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        need(len(rows)==47 and len({r.filename for r in rows})==47 and
            all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and
                0<=r.file_size<=8<<20 and not PurePosixPath(r.filename).is_absolute() and ".." not in PurePosixPath(r.filename).parts and
                r.filename==PurePosixPath(r.filename).as_posix() and "\\" not in r.filename for r in rows) and
            sum(r.file_size for r in rows)<=32<<20,"different actual bounded regular archive roster")
        names={r.filename for r in rows}
        need({k for k in names if k.startswith("rust-live/")}=={"rust-live/src/"+name for name in SOURCES},"different immutable actual linked source-only allowlist")
        out={name:z.read("rust-live/src/"+name) for name in SOURCES}
        result=json.loads(z.read("proof/RESULT.json"))
        custody=json.loads(z.read("proof/generated-lower-metadata-custody.json"))
        need(all(pin(raw)==tuple(custody["sources"][name]) for name,raw in out.items()),"different immutable actual linked generated source custody")
        need(result["status"]=="PASS" and result["native_rows"]==14 and result["old_oracle_mismatches"]==2 and result["independently_decoded_native_mismatch"]==0 and
            result["new_native_executed"] is False and result["historical_compiler_native_writer_replayed"] is False and result["rust_modes_executed"]==["debug","release"] and
            tuple(result["retained_native_observations"])==OBS and result["same_live_complete_Node"] is True and result["error_read_unentered"] is True and
            result["no_general_go_layout_or_error_identity"] is True,"different actual qualified lower runtime result")
    return out
def verify_candidate(canonical,raw_manifest,files):
    manifest=json.loads(raw_manifest)
    need(manifest["schema"]=="bounded_lower_generated_source_v1" and manifest["qualified_commit"]=="1ad26b859737c90b58f2a090293f5f10331e87cb" and
        tuple(manifest["actual_runtime_artifact"])==ARCHIVE and set(manifest["sources"])==set(files)==SOURCES,"different compact selected lower source manifest roster")
    for name,raw in files.items():
        need(pin(raw)==tuple(manifest["sources"][name])==tuple(manifest["linked_source_pins"][name]),"different candidate linked source hash "+name)
        need(raw==canonical[name],"different immutable actual linked source bytes "+name)
    # The independently emitted compact provenance is preserved
    # byte-for-byte, not replaced by a candidate's self-census.
    need(pin(raw_manifest)==MANIFEST,"different exact measured source-only provenance manifest")
    return manifest
def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("--archive",type=Path,required=True);p.add_argument("--snapshot",type=Path,required=True);a=p.parse_args()
    root=a.snapshot
    need(root.is_absolute() and root.resolve(strict=True)==root and root.is_dir() and
        {p.name for p in root.iterdir()}==SOURCES|{"manifest.json"},"different exact public source-only directory roster")
    def read(name):
        path=root/name
        need(path.resolve(strict=True)==path and path.is_file() and not path.is_symlink(),"different regular durable source evidence path")
        return path.read_bytes()
    canonical=archive_source(a.archive);files={name:read(name) for name in SOURCES};raw=read("manifest.json")
    manifest=verify_candidate(canonical,raw,files)
    # Copied altered source plus recomputed candidate-linked and public
    # source digest still cannot substitute for the immutable member.
    fake=dict(files);name="metadata_root.rs";fake[name]+=b"\n"
    changed=json.loads(raw);changed["sources"][name]=pin(fake[name]);changed["linked_source_pins"][name]=pin(fake[name])
    try:verify_candidate(canonical,(json.dumps(changed,sort_keys=True,separators=(",",":"))+"\n").encode(),fake)
    except ValueError as e:need("different immutable actual linked source bytes" in str(e),"copied source refused at different boundary")
    else:raise ValueError("copied recomputed source and manifest accepted")
    changed=json.loads(raw);changed["hand_storage_and_selected_final_block"]=False
    try:verify_candidate(canonical,(json.dumps(changed,sort_keys=True,separators=(",",":"))+"\n").encode(),files)
    except ValueError as e:need("different exact measured source-only provenance manifest" in str(e),"copied false scope refused at different boundary")
    else:raise ValueError("copied false hand-cut authority accepted")
    print("RG_DURABLE_LOWER_SOURCE_VERIFIED "+json.dumps({"manifest":MANIFEST,"sources":manifest["sources"],"actual_runtime_artifact":ARCHIVE,
        "retained_native_observations":OBS,"queries":14,"copied_source_and_recomputed_manifest_refused":True,"copied_false_scope_refused":True,
        "compiler_native_rust_executed":False},sort_keys=True),flush=True)
if __name__=="__main__":main()
