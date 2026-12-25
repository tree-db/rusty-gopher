#!/usr/bin/env python3
"""Actual original #883 root-page selected-source pre-emission census.

Only the newly measured compiler runs, on the actual original
root-page probe and source/export/input evidence from the retained
one original native observation. The full v4 policy is explicit and
initially has *no* provider observer grant. A complete structured
census must refuse emission; any earlier compiler refusal is retained
exactly. No old/new native application, Rust build/run, or source
acquisition occurs.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
import time
import types
import zipfile

ROOT_QUALIFIER_SHA="aca01721c7bb4ef918ec8dabd8adb69bf41f31a5047936ddd5b5d380523d4bde"
ROOT_PAGE_DRIVER_SHA="7866691d972f8cdb03739faa04a1ac8abbe36a1f140fae8feaa38ba4d9e9dfff"
ROOT_PAGE_RESTORE_SHA="40c19264f61955bf777e6ffe33dce255721177904f790d8feb00aece51083d97"
ROOT_PAGE_POLICY_SHA="afb0677d57c2594dbebd2f4c773df5a6e807d79ec0059e7fd4a77884f2fa6d72"
ROOT_PAGE_POLICY_INDEX_SHA="8094373efc0c2e6e2ecf16f59e61890976b4c270a5f359e16dc090f6a507213a"
LOCAL_MANIFEST=(4067,"ec2434135eaed44f037d9d82df8c9007f7f9a72dcc31b76c4055b41ce3530912")
NODE_HAND=(94,"475af27c635b747b6b04a8558ba8e37b1848cefaefebac5f8779ade9eeb96706")
PREFLIGHT=(6683448,"bc2d2d98026d2629d6734b37184f741617b1046ed7d4a2d2f6d4134602c43096")
PREFLIGHT_TIMEOUT=1200
_PHASE,_PROOF="prerequisite",None

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def load_exact(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "noncanonical root-page source/census helper")
    raw=path.read_bytes()
    req(sha(raw)==digest,"different exact root-page source/census helper: "+str(path))
    obj=types.ModuleType(name);obj.__file__=str(path)
    exec(compile(raw,str(path),"exec"),obj.__dict__)
    return obj

def prepare_root_page_inputs(a,repo,proof,reviewed_scope=None):
    tools=repo/"scripts/verify"
    qual=load_exact(tools/"qualify-treedb-root-record-frozen-reader.py",ROOT_QUALIFIER_SHA,"prior_root_record_source_helpers")
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",qual.ROOT_DRIVER_SHA,"prior_root_native_driver")
    page_driver=load_exact(tools/"capture-treedb-root-page-native-baseline.py",ROOT_PAGE_DRIVER_SHA,"prior_page_source_only")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"root_page_native_source_helpers")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"original_writer_custody_only")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    collector=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"selected_source_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"original_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"prior_eight_cache_only")
    prior_checker=nd.module(tools/"verify-treedb-root-record-native-transcript.py",root_driver.RECORD_CHECKER_SHA,"prior_root_record_transcript")
    prior_restore=load_exact(tools/"restore-treedb-root-record-rust-source-custody.py",qual.NATIVE_RESTORE_SHA,"prior_root_record_custody")
    page_checker=load_exact(tools/"verify-treedb-root-page-native-transcript.py",page_driver.ROOT_PAGE_CHECKER_SHA,"prior_root_page_independent_transcript")
    page_restore=load_exact(tools/"restore-treedb-root-page-rust-source-custody.py",ROOT_PAGE_RESTORE_SHA,"root_page_source_only_custody")
    wire=load_exact(tools/"qualify-treedb-page-frozen-reader.py",qual.WIRE_VERIFIER_SHA,"original_pure_census")
    prior_qual=load_exact(tools/"qualify-treedb-page-meta-frozen-reader.py",qual.META_QUALIFIER_SHA,"prior_manual_page_inputs")
    policy=load_exact(tools/"prepare-treedb-root-page-capsule-policy.py",ROOT_PAGE_POLICY_SHA,"actual_root_page_source_policy")
    actual=page_restore.restore_root_page_native_inputs(nd,root_driver,page_driver,prior_restore,replay,historical,
        collector,writer,restore,eight,prior_checker,page_checker,repo,a.native_artifact,a.root_page_artifact,
        a.latest_artifact,a.eight_artifact,a.preseed_artifact,proof)
    candidate=qual.candidate_input(nd,root_driver,collector,a.candidate_artifact,proof)
    old=actual["prior_root_record"]
    root,work,go,env=actual["root"],actual["work"],actual["go"],actual["env"]
    received=actual["original_observation"]
    req(received["root_page_checks"]==received["valid_root_page_checks"]==4 and received["pager_closed"] is True
        and received["actual_complete_transcript_equal"] is True and received["selected_root_claim"] is False,
        "different actual retained original four root-page observations")
    target=root/"cmd/page_root_page_probe"
    current_assets=repo/"testdata/typed_ir/treedb_page_root_page_native/cmd/page_root_page_probe"
    old_wire=repo/"testdata/typed_ir/treedb_page_wire_native/cmd/page_wire_probe"
    old_root_assets=repo/"testdata/typed_ir/treedb_page_root_record_native"
    staged={}
    def stage(name,raw):
        path=target/name
        req(not os.path.lexists(path),"unexpected pre-existing local hand/capsule source file")
        nd.emit(path,raw)
        staged[path.relative_to(root).as_posix()]={"bytes":len(raw),"sha256":sha(raw)}
        return path
    local_manifest=stage("page-local-adapters.json",nd.raw(current_assets/"page-local-adapters.json",*LOCAL_MANIFEST))
    for name in ("page_decode_header.rs","page_target_endian.rs"):
        stage(name,nd.raw(old_wire/name,*prior_qual.HAND_INPUTS[name]))
    stage("node_target_endian.rs",nd.raw(current_assets/"node_target_endian.rs",*NODE_HAND))
    for name,pin in qual.RESOURCE_HAND.items():
        stage(name,nd.raw(old_root_assets/"cmd/page_root_record_probe"/name,*pin))
    policy_index=repo/"testdata/typed_ir/treedb_root_page_capsule_policy/index.json"
    prior_policy_index=old_root_assets/"policy/index.json"
    nd.raw(policy_index,digest=ROOT_PAGE_POLICY_INDEX_SHA);nd.raw(prior_policy_index,digest=qual.POLICY_INDEX_SHA)
    native=actual["native_proof"];prior_native=old["native_proof"]
    current=policy.measured_root_page_policy(nd.raw(actual["candidate_json"]),nd.raw(native/"source.json"),
        nd.raw(native/"selection.stdout"),nd.raw(native/"linked-native-init.stdout"),actual["content_dir"],policy_index,
        nd.raw(candidate),nd.raw(prior_native/"source.json"),nd.raw(prior_native/"linked-native-init.stdout"),
        work/"native-selected-content",prior_policy_index)
    raw=policy.old_helper().canonical(current)
    req(current["schema"]=="go2rust-dependency-capsules/v4" and current["provider_observers"]==[]
        and (len(raw),sha(raw))==PREFLIGHT,"different exact independent original current empty-observer policy")
    if reviewed_scope is None:
        # Existing actual source/no-grant qualification is unchanged.
        manifest=stage("dependency-capsules.json",raw)
        nd.emit(proof/"PRE-EMISSION-SOURCE-MANIFEST.json",raw)
    else:
        # Separate final driver only, after exact retained prior structured
        # no-grant census AND independently reviewed source policy are
        # authenticated by the caller. Staging happens before freeze. No
        # manifest or source root is subsequently unfrozen or rewritten.
        nd.emit(proof/"PRE-EMISSION-SOURCE-MANIFEST.json",raw)
        specs=reviewed_scope(nd,wire,policy,proof,raw,actual,candidate)
        req(type(specs) is list and specs,"missing exact independently reviewed current observer scope")
        req(current["provider_observers"]==[] and policy.old_helper().canonical(current)==raw,
            "different original explicit no-grant manifest before final binding")
        final=dict(current)
        final["provider_observers"]=specs
        final_raw=policy.old_helper().canonical(final)
        manifest=stage("dependency-capsules.json",final_raw)
        nd.emit(proof/"FINAL-DEPENDENCY-CAPSULE-MANIFEST.json",final_raw)
    actual["check_root_page_custody"](staged)
    nd.readonly(root)
    actual["check_root_page_custody"](staged)
    return {"actual":actual,"nd":nd,"wire":wire,"page_driver":page_driver,"root":root,"work":work,
        "go":go,"env":env,"local_manifest":local_manifest,"manifest":manifest,"staged":staged,
        "candidate":candidate,"page_restore":page_restore}

def preflight(nd,wire,proof,argv,root,env,manifest,empty,source_sha,binary_sha):
    argv=[str(x) for x in argv]
    request={"argv":argv,"cwd":str(root),"environment":env,"timeout_seconds":PREFLIGHT_TIMEOUT}
    nd.emit_json(proof/"root-page-preflight.request.json",request)
    start=time.monotonic_ns()
    try:
        result=subprocess.run(argv,cwd=root,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,timeout=PREFLIGHT_TIMEOUT,check=False)
    except subprocess.TimeoutExpired as exc:
        nd.emit(proof/"root-page-preflight.stdout",exc.stdout or b"")
        nd.emit(proof/"root-page-preflight.stderr",exc.stderr or b"")
        nd.emit_json(proof/"root-page-preflight.status.json",{"timed_out":True,"elapsed_ns":time.monotonic_ns()-start})
        raise
    elapsed=time.monotonic_ns()-start
    nd.emit(proof/"root-page-preflight.stdout",result.stdout)
    nd.emit(proof/"root-page-preflight.stderr",result.stderr)
    nd.emit_json(proof/"root-page-preflight.status.json",{"exit":result.returncode,"elapsed_ns":elapsed,
        "stdout_sha256":sha(result.stdout),"stderr_sha256":sha(result.stderr)})
    if result.stderr:
        sys.stderr.buffer.write(result.stderr)
        if not result.stderr.endswith(b"\n"):sys.stderr.buffer.write(b"\n")
        sys.stderr.flush()
    return wire.observed_census(nd,result,manifest,empty,source_sha,binary_sha)

def main():
    global _PHASE,_PROOF
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("native-artifact","root-page-artifact","latest-artifact","eight-artifact","preseed-artifact",
                 "candidate-artifact","repository","evidence"):
        parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned source-only qualification host")
    repo=a.repository.resolve(strict=True);proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not os.path.lexists(proof),
        "expected fresh independently retained root-page source census")
    proof.mkdir(mode=0o700);_PROOF=proof
    _PHASE="exact_retained_original_source_and_candidate_native_input_rejoin"
    prepared=prepare_root_page_inputs(a,repo,proof)
    actual=prepared["actual"];nd=prepared["nd"]
    root,go,env=prepared["root"],prepared["go"],prepared["env"]
    staged=prepared["staged"]
    _PHASE="build_the_actual_current_explicit_generic_subset_compiler"
    compiler_cache=proof/"compiler-gocache";compiler_cache.mkdir()
    compiler=proof/"go2rust"
    nd.command(proof,"compiler-build",[go,"build","-p=2","-mod=readonly","-trimpath",
        "-buildvcs=false","-o",compiler,"."],repo,dict(env,GOCACHE=str(compiler_cache)),timeout=600)
    compiler_pin=nd.record(compiler)
    actual["check_root_page_custody"](staged)
    _PHASE="actual_complete_checked_no_grant_pre_emission_observer_census"
    empty=proof/"no-observer-output"
    argv=[compiler,"translate","--backend","typed-ir","--source",root,"--package",prepared["page_driver"].SELECTOR,
        "--tests","omit","--postprocess","none","--out",empty,"--manual-adapters",prepared["local_manifest"],
        "--manual-dependency-capsules",prepared["manifest"],"--native-init-evidence",actual["native_manifest"]]
    try:
        observed=preflight(nd,prepared["wire"],proof,argv,root,env,prepared["manifest"],empty,
            prepared["page_restore"].CURRENT_SOURCE_SHA256,prepared["page_restore"].CURRENT_NATIVE_SHA256)
    finally:
        req(nd.record(compiler)==compiler_pin,"different actual source-only compiler binary")
        actual["check_root_page_custody"](staged)
    nd.emit_json(proof/"ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json",observed)
    req(not os.path.lexists(empty),"actual empty-observer policy must never publish output")
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original597-root-page-generated-subset-pre-emission-census/v1",
        "status":"PASS","compiler":compiler_pin,"source_scope":"actual v4 original checked selected local subset",
        "candidate_json":nd.record(actual["candidate_json"]),"current_native_artifact":nd.record(a.root_page_artifact),
        "observer_census":nd.record(proof/"ACTUAL-ROOT-PAGE-OBSERVER-CENSUS.json"),
        "empty_manifest_sha256":sha(nd.raw(prepared["manifest"])),"actual_observer_roles":len(observed["roles"]),
        "actual_original_native_root_page_checks":4,"provider_observer_grant":False,
        "generated_output":False,"native_reexecution":False,"rust_execution":False,"new_source_acquisition":False,
        "selected_root_claim":False,"node_traversal":False,"database_open":False})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,TypeError,KeyError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        stop={"schema":"treedb-original597-root-page-generated-subset-pre-emission-census/stop-v1",
            "phase":_PHASE,"reason":str(exc),"native_reexecution":False,"rust_execution":False,
            "new_source_acquisition":False,"provider_observer_grant":False}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump(stop,out,sort_keys=True);out.write("\n")
        print("STOP: "+str(exc),file=sys.stderr);raise SystemExit(1)
