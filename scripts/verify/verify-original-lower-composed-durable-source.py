#!/usr/bin/env python3
"""Verify permanent public composed lower-search source evidence against the exact actual archive.
No extraction, prior compiler/native/Rust execution, DB, executable, or transcript export.
"""
import argparse,hashlib,io,json,stat,zipfile
from pathlib import Path,PurePosixPath
ARCHIVE=(171813,"d68aec942eb64a255a3f83203eb1efe20064843a636e94db348874fdd653d1c5")
MANIFEST=(4618,"b7b129b55b506a181917ba22c287a36b5cc4e5e050488a73966f38028751a69b")
SOURCES={"root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","lower_adapter.rs","leaf_compare_root.rs","leaf_compare_types.rs"}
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
        need(len(rows)==49 and len({r.filename for r in rows})==49 and
            all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and
                0<=r.file_size<=8<<20 and not PurePosixPath(r.filename).is_absolute() and ".." not in PurePosixPath(r.filename).parts and
                r.filename==PurePosixPath(r.filename).as_posix() and "\\" not in r.filename for r in rows) and
            sum(r.file_size for r in rows)<=32<<20,"different actual bounded regular archive roster")
        names={r.filename for r in rows}
        need({k for k in names if k.endswith(".rs")}==SOURCES|{"go_memory.rs","go_callable.rs"},"different immutable actual linked source-only allowlist")
        out={name:z.read(name) for name in SOURCES}
        result_raw=z.read("RESULT.json");result=json.loads(result_raw)
        need(pin(result_raw)==(3759,"09d1bfdc499f108fe6ffe76a7663c28962d55091fc15d2c34ee537f5aac94a59") and
            all(pin(raw)==tuple(result["linked_source_pins"][name]) for name,raw in out.items()),
            "different immutable actual linked generated source custody")
        need(result["status"]=="PASS" and result["native_rows"]==14 and result["native_reference_prior_mismatch_count"]==2 and
            result["new_native_executed"] is False and result["historical_compiler_native_writer_replayed"] is False and result["rust_modes_executed"]==["debug","release"] and
            tuple(result["retained_native_observations"])==OBS and result["same_live_complete_Node"] is True and result["error_read_unentered"] is True and
            result["general_application_authority"] is False and result["hand_selected_final_block_and_storage_remain"] is True and
            result["generated_methods"]==["Node.searchLeafColumnarPrefixV2","Node.leafColumnarPrefixV2EnsureMeta","compareLeafKey"] and
            result["explicit_hand_cuts"]==["Count","leafEntryRevisions","getUint16At","selected final BlockWithMeta","ErrCorruptedNode nilness"] and
            result["source_namespace_inverse"] is True and len(result["linked_source_pins"])==18,
            "different actual qualified composed lower runtime result")
        for mode in ("debug","release"):
            tag="rust-"+mode+"-lower-search"
            status=json.loads(z.read(tag+".status.json"));stdout=z.read(tag+".stdout");stderr=z.read(tag+".stderr")
            need(status["exit"]==0 and stdout==b"" and tuple(status["stdout"])==pin(stdout) and tuple(status["stderr"])==pin(stderr)==OBS and
                result["rust"][mode]["source_prerequisites"]==18 and result["rust"][mode]["minlz_prerequisites"]==50,
                "different actual composed retained mode receipt")
    return out
def verify_candidate(canonical,raw_manifest,files):
    manifest=json.loads(raw_manifest)
    need(manifest["schema"]=="bounded_lower_generated_compare_source_v1" and manifest["qualified_commit"]=="28f3b1eec7537f7f538c7ab649b8dd47eed28292" and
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
    fake=dict(files);name="leaf_compare_root.rs";fake[name]+=b"\n"
    changed=json.loads(raw);changed["sources"][name]=pin(fake[name]);changed["linked_source_pins"][name]=pin(fake[name])
    try:verify_candidate(canonical,(json.dumps(changed,sort_keys=True,separators=(",",":"))+"\n").encode(),fake)
    except ValueError as e:need("different immutable actual linked source bytes" in str(e),"copied source refused at different boundary")
    else:raise ValueError("copied recomputed source and manifest accepted")
    changed=json.loads(raw);changed["hand_selected_final_block_and_storage_remain"]=False
    try:verify_candidate(canonical,(json.dumps(changed,sort_keys=True,separators=(",",":"))+"\n").encode(),files)
    except ValueError as e:need("different exact measured source-only provenance manifest" in str(e),"copied false scope refused at different boundary")
    else:raise ValueError("copied false hand-cut authority accepted")
    print("RG_DURABLE_COMPOSED_LOWER_SOURCE_VERIFIED "+json.dumps({"manifest":MANIFEST,"sources":manifest["sources"],"actual_runtime_artifact":ARCHIVE,
        "retained_native_observations":OBS,"queries":14,"copied_source_and_recomputed_manifest_refused":True,"copied_false_scope_refused":True,
        "compiler_native_rust_executed":False},sort_keys=True),flush=True)
if __name__=="__main__":main()
