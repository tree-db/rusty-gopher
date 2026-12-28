#!/usr/bin/env python3
"""Inspect immutable public composed Count source/lock and retained prior receipt.
No Actions artifact download or fresh ZIP-equality claim, compiler/native/Rust,
raw page/transcript/DB, or historical execution replay.
"""
import argparse,hashlib,json,stat,subprocess
from pathlib import Path
QUALIFIED="de1d8cb55c1f69203715112651b74086de0c0665"
QUALIFIED_TREE="729e50aa98975c7d4a3636194c6e4a72aeca1575"
RUNTIME="3dd2123088c662221e43de88301144b43b7ae08f"
SOURCE="evidence/treedb-original-lower-leaf-search-composed-count/"
RECEIPT_FILE="evidence/treedb-original-lower-leaf-search-composed-count-offline/receipt.json"
RECEIPT=(1405,"947649c344abf9ae2e83ca32b2e93b598688f54c0c5776c3c54b413e067e1a62")
MANIFEST=(7096,"6963d6aa827c732960ef089fb1af149cc141034a8b318208b499ebfb42b1bf61")
MANIFEST_BLOB="9ab4ad7d96a1af35f584854acf675804f030b368"
CHANGED={
    "lower_adapter.rs":("4dc360272b50d0d5f4a1cbbca20e88533d0aa5c4",(12927,"5e5d0c57c51431df81e927bb50bf683e65d85193aede8f12d9a05cdfe25235ea")),
    "node_count_root.rs":("b5c0f57c54b967f6c075a30b4191ce51f4618f0b",(641,"8dd9bf0c444fc4fc1ddf0d895d760c41b847c4622785620df63925bf8e52b610")),
    "Cargo.lock":("ae99c14e6a5d0890f907f288422ca0778c53bba9",(7158,"f2f6e094121c56f367500824b035afee295d2299b44a4297beac4f5c99e6c09a"))}
PRIOR="25fbe3b8c8c320cc9812f0297e6510e6c9308751"
PRIOR_TREE="f41b16c3d468610ee49e0436993f564e5c69e150"
PRIOR_DIR="evidence/treedb-original-lower-leaf-search-composed/"
GET16="2cbb08b1af47f1b7b563450771b6f93d9f9568db"
GET16_TREE="2e533fd0688d78b54ab2cbd0b7d06beb44fafcf0"
GET16_DIR="evidence/treedb-original-lower-leaf-search-composed-get16/"
PREVIOUS={"root.rs","metadata_root.rs","go_memory_types.rs","go_root_cut_abi.rs","metadata_cut_abi.rs","leaf_compare_root.rs","leaf_compare_types.rs"}
ARCHIVE=(34204,"d990b64147285d2418cfd5b37045133f4d9f6c9b4e12d79f77ebf769f6521abd")
OBS=(4529,"8319dae63bb627fc04ac2a5135a714384c70e593143b942379aafcb2aa32f5f0")
def need(ok,msg):
    if not ok:raise ValueError(msg)
def pin(raw):return len(raw),hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact physical public source/receipt path")
    return p.read_bytes()
def git(repo,*args):
    result=subprocess.run(["git","--no-replace-objects","-C",str(repo),*args],capture_output=True,timeout=120)
    need(result.returncode==0,"different exact immutable Git source custody")
    return result.stdout
def verify_source(raw,immutable,git_blob,expected,name):
    need(blob(raw)==blob(immutable)==git_blob and raw==immutable and pin(raw)==expected,
        "different exact immutable public source/lock bytes "+name)
def checked_file(repo,commit,path,git_blob,expected):
    raw=physical(repo/path)
    immutable=git(repo,"show",commit+":"+path)
    need(git(repo,"rev-parse",commit+":"+path).decode().strip()==git_blob and
        git(repo,"hash-object","--",path).decode().strip()==git_blob,"different exact public source Git blob "+path)
    verify_source(raw,immutable,git_blob,expected,path)
    return raw
def checkout(repo,commit,tree):
    need(repo.is_absolute() and repo.resolve(strict=True)==repo and git(repo,"rev-parse","HEAD").decode().strip()==commit and
        git(repo,"rev-parse","HEAD^{tree}").decode().strip()==tree and not git(repo,"status","--porcelain","--untracked-files=normal"),
        "different prior immutable public source checkout")
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","prior","get16"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    need(git(a.repo,"rev-parse",QUALIFIED+"^{tree}").decode().strip()==QUALIFIED_TREE,"different exact prior qualified public source tree")
    checkout(a.prior,PRIOR,PRIOR_TREE);checkout(a.get16,GET16,GET16_TREE)
    manifest_raw=checked_file(a.repo,QUALIFIED,SOURCE+"manifest.json",MANIFEST_BLOB,MANIFEST)
    manifest=json.loads(manifest_raw)
    need(manifest["schema"]=="bounded_lower_generated_count_source_v1" and manifest["qualified_commit"]==RUNTIME and
        tuple(manifest["actual_runtime_artifact"])==ARCHIVE and tuple(manifest["retained_native_observations"])==OBS and
        manifest["queries"]==14 and manifest["Count_calls"]==28 and manifest["historical_compiler_native_writer_replayed"] is False and
        manifest["private_observation_export"] is False and set(manifest["changed_assets"])==set(CHANGED),
        "different exact qualified public source manifest scope")
    for name,(git_blob,expected) in CHANGED.items():
        raw=checked_file(a.repo,QUALIFIED,SOURCE+name,git_blob,expected)
        need(tuple(manifest["changed_assets"][name])==expected,"different exact public asset manifest pin "+name)
        if name=="Cargo.lock":need(tuple(manifest["fresh_cargo_lock"])==expected,"different retained actual fresh lock pin")
        try:verify_source(raw+b"\n",raw,git_blob,expected,name)
        except ValueError:pass
        else:raise ValueError("accepted copied changed public asset")
    refs=manifest["unchanged_source_refs"]
    need(set(refs)==PREVIOUS|{"node_get16_root.rs"},"different exact eight immutable public source references")
    for name,row in refs.items():
        if name in PREVIOUS:repo,commit,path=a.prior,PRIOR,PRIOR_DIR+name
        else:repo,commit,path=a.get16,GET16,GET16_DIR+name
        need(row["commit"]==commit and row["path"]==path and tuple(row["pin"])==tuple(manifest["linked_source_pins"][name]),
            "different exact prior public source ref "+name)
        checked_file(repo,commit,path,row["git_blob"],tuple(row["pin"]))
    receipt_raw=physical(a.repo/RECEIPT_FILE);need(pin(receipt_raw)==RECEIPT,"different exact retained sanitized prior evidence bytes")
    receipt=json.loads(receipt_raw)
    need(receipt["schema"]=="rg-sanitized-prior-archive-equality-receipt/v1" and receipt["qualified_source_commit"]==QUALIFIED and
        receipt["qualified_source_tree"]==QUALIFIED_TREE and receipt["qualified_runtime_commit"]==RUNTIME and receipt["prior_archive_id"]==18056319900 and
        receipt["scope"]=={"retained_sanitized_prior_actual_evidence":True,"fresh_zip_equality_claim":False,"no_raw_archive_page_or_observations":True,"no_execution_replay":True},
        "different retained sanitized prior evidence scope")
    observed=receipt["actual_prior_verifier"];event=observed["observed_compact_result"]
    need(observed["workflow_run_id"]==52319245434 and observed["job_id"]==161809424322 and observed["status"]=="success" and
        observed["observed_utc"]=="2026-12-28T14:50:47.7188068Z" and tuple(event["archive"])==ARCHIVE and tuple(event["manifest"])==MANIFEST and
        event["changed_assets"]==manifest["changed_assets"] and event["immutable_prior_source_refs"]==8 and event["Count_calls"]==28 and
        event["native_reference_rows"]==14 and tuple(event["native_reference_observations"])==OBS and
        event["copied_source_and_lock_recomputed_manifest_refused"] is True and event["copied_false_scope_refused"] is True and event["compiler_native_rust_executed"] is False,
        "different retained prior actual verifier observation")
    print("RG_COUNT_OFFLINE_DURABLE_VERIFIED "+json.dumps({"public_changed_assets":event["changed_assets"],"manifest":MANIFEST,
        "public_immutable_prior_refs":8,"retained_prior_actual_receipt":RECEIPT,"prior_actual_archive_pin":ARCHIVE,"prior_native_reference_rows":14,
        "prior_Count_calls":28,"fresh_zip_equality_verified":False,"archive_downloaded":False,"compiler_native_rust_replayed":False,
        "copied_public_asset_refused":True},sort_keys=True),flush=True)
if __name__=="__main__":main()
