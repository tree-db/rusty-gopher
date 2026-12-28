#!/usr/bin/env python3
"""Verify public generated rawFlags source and sanitized prior runtime evidence.
No prior artifact download, raw/private scalar or observation fingerprints,
fresh ZIP-equality claim, compiler/native/Rust, or historical workload replay.
"""
import argparse,hashlib,json,stat,subprocess
from pathlib import Path
RUNTIME="b3379eb89dbae2188d0fe0b24ede879a259c93cf"
RUNTIME_TREE="9367b707f788b6ad6fbed1050ff18dc934d094c6"
SOURCE="b4ffdd6892c0a01cbc1d03464d165a8cfb67aa96"
GET16="2cbb08b1af47f1b7b563450771b6f93d9f9568db"
GET16_TREE="2e533fd0688d78b54ab2cbd0b7d06beb44fafcf0"
GET16_PATH="evidence/treedb-original-lower-leaf-search-composed-get16/node_get16_root.rs"
MEMORY_PATH="internal/compiler/runtime/go_memory.rs"
RECEIPT=(2319,"f700ffeed22858aa6c7c837462dac3dd37dd8c2d9adcb18ad146fb9d612bde56")
ASSETS={
    "root.rs":(848,"628e4d31d071c43261856de15cd4d090cc06eebee9a657671cd3ee96aef1c6c2"),
    "go_memory_types.rs":(1717,"a2ceb728f37cf022d65ee709ccd28acfbc1eef8372e5c709f79a7f8c88e10cfd"),
    "go_root_cut_abi.rs":(262,"435421778bb08f17a42497574dd24292bdd9489e28c1418ea0240d01fa99c1ee")}
def need(ok,msg):
    if not ok:raise ValueError(msg)
def pin(raw):return len(raw),hashlib.sha256(raw).hexdigest()
def blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(p):
    need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact public physical source path")
    return p.read_bytes()
def git(repo,*args):
    result=subprocess.run(["git","--no-replace-objects","-C",str(repo),*args],capture_output=True,timeout=120)
    need(result.returncode==0,"different exact immutable public Git source custody")
    return result.stdout
def checked_file(repo,commit,path,git_blob,expected):
    raw=physical(repo/path);immutable=git(repo,"show",commit+":"+path)
    need(git(repo,"rev-parse",commit+":"+path).decode().strip()==git_blob and raw==immutable and
        blob(raw)==git_blob and pin(raw)==expected,"different exact immutable public dependency bytes "+path)
    return raw
def verify_public(files,receipt):
    need(set(files)==set(ASSETS)==set(receipt["public_original_source_assets"]),"different exact public rawFlags source roster")
    for name,raw in files.items():
        need(pin(raw)==ASSETS[name]==tuple(receipt["public_original_source_assets"][name]),"different exact previously observed public source pin "+name)
    root=files["root.rs"];trait=files["go_root_cut_abi.rs"]
    need(root.startswith(b"pub fn s_1_g_rawFlags<Cut: crate::go_root_cut_abi::RootCuts>(") and
        root.count(b"Cut::cut_4(t_2.clone(), t_3.clone())")==1 and trait.count(b"fn cut_4(arg_0: crate::go_memory::Slice<u8>, arg_1: i64) -> u16;")==1,
        "different exact public rawFlags/get16 cut ABI source")
def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","get16","snapshot"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    need(a.snapshot.is_absolute() and a.snapshot.resolve(strict=True)==a.snapshot and a.snapshot.is_dir() and {p.name for p in a.snapshot.iterdir()}==set(ASSETS)|{"receipt.json"},
        "different exact minimal public source and sanitized receipt directory")
    need(git(a.repo,"rev-parse",RUNTIME+"^{tree}").decode().strip()==RUNTIME_TREE and
        git(a.get16,"rev-parse","HEAD").decode().strip()==GET16 and git(a.get16,"rev-parse","HEAD^{tree}").decode().strip()==GET16_TREE and
        not git(a.get16,"status","--porcelain","--untracked-files=normal"),"different exact prior public source custody")
    raw_receipt=physical(a.snapshot/"receipt.json")
    need(pin(raw_receipt)==RECEIPT,"different exact retained sanitized prior evidence")
    receipt=json.loads(raw_receipt)
    need(receipt["schema"]=="rg-sanitized-original-node-rawflags-source-runtime-evidence/v1" and receipt["source_commit"]==SOURCE and
        receipt["source_verifier_job"]==161825125619 and receipt["source_observed_utc"]=="2026-12-28T15:17:22.9554069Z" and
        receipt["runtime_commit"]==RUNTIME and receipt["runtime_verifier_job"]==161837928522 and receipt["runtime_observed_utc"]=="2026-12-28T15:37:19.7632986Z" and
        receipt["prior_actual_source"]=={"status":"fragment_rendered","checked_source_complete":True,"physical_ir_checked":True,
            "independent_source_shape_and_dispatch_checked":True,"source_physical_copied_controls":2,"render_copied_controls":3} and
        receipt["prior_actual_runtime"]=={"status":"PASS","native_original_once":True,"rust_modes":["debug","release"],"observation_rows":15,
            "all_modes_match_independent_oracle":True,"generated_get16_cut_calls_per_rust_mode":14,"linked_sources_per_rust_mode":6,
            "cache_vs_raw_header_distinguished":True,"distinct_receiver_alias_and_copy_controls":True,"descriptor_values_and_visible_bytes_unchanged_per_getter":True,
            "private_scratch_header_change_only":True,"nil_short_catch_only":True,"read_only_fixture_acquisition":True,"private_work_removed":True,
            "historical_workload_replayed":False,"panic_identity_authority":False,"general_application_authority":False} and
        receipt["scope"]=={"retained_prior_actual_evidence":True,"private_scalar_and_observation_fingerprints_omitted":True,"raw_runtime_zip_exported":False,
            "fresh_zip_equality_claim":False,"private_data_replayed":False},"different exact sanitized prior actual evidence scope")
    files={name:physical(a.snapshot/name) for name in ASSETS};verify_public(files,receipt)
    refs=receipt["public_dependency_refs"]
    expected={
        "get16_root.rs":{"commit":GET16,"path":GET16_PATH,"git_blob":"ce66abda3ffb027ea9d9ab94857c4f37fd67eb48",
            "pin":[1713,"33e8cf0647f7b51c460d2a8da188ab42ef0acf347bb650aed4d2419643dd080f"]},
        "go_memory.rs":{"commit":RUNTIME,"path":MEMORY_PATH,"git_blob":"9a2453b43cde07f10468294e8a01f75e20b13665",
            "pin":[29410,"5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"]}}
    need(refs==expected,"different exact immutable public dependency refs")
    for name,row in refs.items():
        repo=a.get16 if name=="get16_root.rs" else a.repo
        checked_file(repo,row["commit"],row["path"],row["git_blob"],tuple(row["pin"]))
    fake=dict(files);fake["root.rs"]+=b"\n"
    altered=json.loads(raw_receipt);altered["public_original_source_assets"]["root.rs"]=pin(fake["root.rs"])
    try:verify_public(fake,altered)
    except ValueError:pass
    else:raise ValueError("copied public generated source and rehashed receipt accepted")
    print("RG_RAWFLAGS_SANITIZED_PUBLIC_SOURCE_VERIFIED "+json.dumps({"public_source_assets":ASSETS,"public_immutable_dependency_refs":2,
        "retained_sanitized_prior_receipt":RECEIPT,"prior_actual_observation_rows":15,"prior_actual_generated_get16_cut_calls_per_rust_mode":14,
        "prior_actual_all_modes_match":True,"private_scalar_and_observation_fingerprints_omitted":True,"fresh_zip_equality_verified":False,
        "archive_downloaded":False,"compiler_native_rust_replayed":False,"copied_public_source_refused":True},sort_keys=True),flush=True)
if __name__=="__main__":main()
