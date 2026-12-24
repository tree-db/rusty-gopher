#!/usr/bin/env python3
"""Actual frozen TreeDB root-record candidate conversion, Go-free debug/release.

Rejoin the retained original checked source and single old native observation.
The original private decoder and ordinary caller are translated. Only five
explicit source-owned Pager operations and the prior narrow page adapters are
handwritten. Never rerun the Go writer, native reader or an old executable.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import time
import types
import zipfile

NATIVE_RESTORE_SHA="93010f77d64e737dc07c3863e9f2cadb8f351f53efeff50ccb9ca3e8901209b0"
ROOT_DRIVER_SHA="02c04efd98f28af77364cbf524fe9bb7904830524b5156fe9b6c50c334ed55ce"
WIRE_VERIFIER_SHA="fdc382b901f9583cd370e69bb701af59429a6e60fa3f89fe0e05fbb764c6a779"
META_QUALIFIER_SHA="86cd66a57d9b659eac05d2205c30d821486b89c87fe92ec58237c9c8d1e667dc"
META_RESUME_SHA="fd1c92b1e67ce310b1e099110ecbe46565cd8bba24b4509b15b8da20bc212766"
POLICY_SHA="4a6fc44b6c1dba1b23bdef545be9d79288439447fbfda8733bca01d916dff15a"
POLICY_INDEX_SHA="b9b38c7aa165dc1c6d004e53a1cdd3406189e89189cc04fa5c1c5060a26f55ea"
OBSERVER_SCOPE_SHA="5c64956a7a4493468730fc0d7ae0e3f269006d76a2323a1e7ec2b346194edd49"
EMISSION_VERIFIER_SHA="168c7b8a476fea3fd2df12db03c6782c5f6e2df8ce8b7a51ef08c0f73edd2539"
PRE_MANIFEST=(6692151,"24a236947682f8ebd9d74e459add9201a287d502370933f97193ed18aaad8d90")
CANDIDATE_ARTIFACT=(6620256,"897b77dd3e7b69ee9b431f3c15a9416fc25b89eed89f20dc448f353f22a9bba4")
CANDIDATE_PINS={
    "RESULT.json": (285,"56512060fb24395449fd61bb41f048e15de21e1fa5c8006585d7955b3e70108a"),
    "SOURCE-CANDIDATE-INPUT.json": (641666,"6af510c39cd621266fcd31773aa72ddc267a1187a7de475bc10b62305fe671be"),
    "CANDIDATES.json": (15223609,"1798a65406ee7a98eb76eb3c809833a914998f45900faf21a7bcd8774def2fe9"),
    "build.stderr": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "build.stdout": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "candidates.status": (2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"),
    "candidates.stderr": (0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
    "go-binary.sha256": (108,"f873035eb2597362b5a93a05a8aa0bd5a9efb7c039bd5fa4ea21c375f6300dab"),
    "go-version.stdout": (32,"8ccf388c477b87cd5032fe803a73f16df6ed23ec5e3fcfea99800136c2d18bb7"),
    "helper.sha256": (152,"0f875962c20c91f9b8484875eead5c79d1c2a677585165c31d9e359ae986a00b"),
    "source-candidate-inventory": (7571255,"1e97ac41a622afa87c5be5d6b865363d9ee4e0926ab17a846f13bee43037028c"),
}
RESOURCE_HAND={
    "manual-resource-open.rs": (7511,"decf9500c4fa1f93044ab256c39f95b4c5cf6484601896cac50b31f80444d5fb"),
    "manual-resource-set-verify.rs": (460,"0bb81db2c07fed4f330e98e3f928cd464dcf5190fe9e3606e115356ac4ef7202"),
    "manual-resource-count.rs": (337,"d0983857cbb23cb4d86baf28ff7528fbfec01b23732e7bacbc2df69b378a88ad"),
    "manual-resource-get.rs": (1438,"0815e92e9274c624a744f12cfaf26beeacd718c5b83c544fc17c04fa56d3b28e"),
    "manual-resource-close.rs": (558,"12df23cf9bd7d7fe9b88868ff6b7cdff85c812147a846b2d1bc7411d9cc37b15"),
}
_PHASE,_PROOF="prerequisite",None
FINAL_TRANSLATION_TIMEOUT=1200
PHASE_PREFIX=b"GO2RUST_CAPSULE_PHASE "

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def load_exact(path,digest,name):
    req(path.is_absolute() and path.resolve(strict=True)==path
        and stat.S_ISREG(path.lstat().st_mode),"noncanonical exact qualification helper")
    raw=path.read_bytes()
    req(sha(raw)==digest,"different exact qualification helper: "+str(path))
    obj=types.ModuleType(name)
    obj.__file__=str(path)
    exec(compile(raw,str(path),"exec"),obj.__dict__)
    return obj

def candidate_input(nd,driver,collector,artifact,proof):
    nd.raw(artifact,*CANDIDATE_ARTIFACT)
    with zipfile.ZipFile(artifact) as z:
        rows=driver.archive_rows(nd,z,len(CANDIDATE_PINS),23437109)
        req(set(rows)==set(CANDIDATE_PINS),"different actual previous candidate archive member roster")
        for name,pin in CANDIDATE_PINS.items():
            raw=driver.take(nd,collector,z,rows,name,pin)
            # Retain the actual source/candidate evidence, not another executable.
            if name!="source-candidate-inventory":
                nd.emit(proof/"prior-selection"/name,raw)
    req(nd.raw(proof/"prior-selection/candidates.status")==b"0\n"
        and nd.raw(proof/"prior-selection/candidates.stderr")==b""
        and nd.raw(proof/"prior-selection/build.stdout")==b""
        and nd.raw(proof/"prior-selection/build.stderr")==b"",
        "different actual previous source analyzer status")
    path=proof/"prior-selection/CANDIDATES.json"
    row=nd.object_json(nd.raw(path,*CANDIDATE_PINS["CANDIDATES.json"]))
    result=nd.object_json(nd.raw(proof/"prior-selection/RESULT.json"))
    req(row["package_count"]==result["packages"]==168
        and row["local_package_count"]==result["local_packages"]==18
        and row["physical_content_count"]==3063 and result["sha256"]==sha(nd.raw(path))
        and row["source_effect_authority"] is False and row["no_provider_grant"] is True
        and result["native_replay"] is False and result["new_source_acquisition"] is False,
        "different actual previous source-only candidate scope")
    return path

def compiler_phase_events(nd,stderr):
    events=[]
    current=None
    last_total=-1
    try:
        for line in stderr.splitlines():
            if not line.startswith(PHASE_PREFIX):continue
            event=nd.object_json(line[len(PHASE_PREFIX):])
            req(set(event)=={"schema","sequence","phase","event","total_elapsed_ns","phase_elapsed_ns"}
                and event["schema"]=="go2rust-typed-ir-capsule-phase/v1"
                and type(event["sequence"]) is int and event["sequence"]>0
                and isinstance(event["phase"],str) and event["phase"]
                and event["event"] in ("start","done")
                and type(event["total_elapsed_ns"]) is int and type(event["phase_elapsed_ns"]) is int
                and 0<=event["phase_elapsed_ns"]<=event["total_elapsed_ns"]
                and event["total_elapsed_ns"]>=last_total,"different actual compiler phase event")
            if event["event"]=="start":
                req(current is None and event["sequence"]==len(events)//2+1 and event["phase_elapsed_ns"]==0,
                    "different actual compiler phase start order")
                current=event
            else:
                req(current is not None and event["sequence"]==current["sequence"]
                    and event["phase"]==current["phase"]
                    and event["phase_elapsed_ns"]==event["total_elapsed_ns"]-current["total_elapsed_ns"],
                    "different actual compiler phase completion interval")
                current=None
            events.append(event);last_total=event["total_elapsed_ns"]
    except (ValueError,TypeError,KeyError) as exc:
        return events,False,str(exc)
    complete=bool(events and current is None and events[-1]["phase"]=="output.publish"
                  and events[-1]["event"]=="done")
    return events,complete,""

def final_translate(nd,proof,tag,argv,root,env):
    """Same exact actual final translation; longer measured bounded budget.

    The expected no-observer preflight remains the unchanged old helper.
    Only these two actual final compiler processes opt into raw phase
    timing in stderr. Neither generated bytes nor input policy is changed
    by the diagnostic switch.
    """
    argv=[str(x) for x in argv]
    active=dict(env,GO2RUST_TYPED_IR_CAPSULE_PROGRESS="1")
    nd.emit_json(proof/(tag+".request.json"),{"argv":argv,"cwd":str(root),"environment":active,
        "timeout_seconds":FINAL_TRANSLATION_TIMEOUT})
    start=time.monotonic_ns()
    timeout_error=None
    try:
        r=subprocess.run(argv,cwd=root,env=active,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,timeout=FINAL_TRANSLATION_TIMEOUT,check=False)
        stdout,stderr=r.stdout,r.stderr
        status={"exit":r.returncode}
    except subprocess.TimeoutExpired as exc:
        timeout_error=exc;stdout,stderr=exc.stdout or b"",exc.stderr or b""
        status={"timed_out":True}
    elapsed=time.monotonic_ns()-start
    req(elapsed>=0,"different actual monotonic compiler process duration")
    status.update({"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),
                   "timeout_seconds":FINAL_TRANSLATION_TIMEOUT,"elapsed_ns":elapsed})
    nd.emit(proof/(tag+".stdout"),stdout);nd.emit(proof/(tag+".stderr"),stderr)
    nd.emit_json(proof/(tag+".status.json"),status)
    # A terminated process may leave a partial final trace line; retain
    # every complete preceding event and the exact raw stderr/status.
    events,complete,parse_error=compiler_phase_events(nd,stderr)
    nd.emit_json(proof/(tag+".phase-progress.json"),{"schema":"treedb-root-record-actual-compiler-phase-progress/v1",
        "process_elapsed_ns":elapsed,"timeout_seconds":FINAL_TRANSLATION_TIMEOUT,
        "process_status":status,"compiler_events":events,"compiler_trace_complete":complete,
        "parse_error":parse_error,"raw_stderr_sha256":sha(stderr)})
    if stderr:
        sys.stderr.buffer.write(stderr)
        if not stderr.endswith(b"\n"):sys.stderr.buffer.write(b"\n")
        sys.stderr.flush()
    if timeout_error is not None:raise timeout_error
    req(r.returncode==0,"actual final typed-IR translation refused")
    req(not parse_error and complete,"missing actual completed opt-in compiler phase trace")
    return r

def main():
    global _PHASE,_PROOF
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("native-artifact","latest-artifact","eight-artifact","preseed-artifact",
                 "candidate-artifact","sha-artifact","repository","evidence"):
        parser.add_argument("--"+name,required=True,type=Path)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned qualification host")
    repo=a.repository.resolve(strict=True)
    tools=repo/"scripts/verify"
    root_driver=load_exact(tools/"capture-treedb-root-record-native-baseline.py",ROOT_DRIVER_SHA,"root_actual_driver")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py",root_driver.NATIVE_SHA,"root_native_helpers")
    historical=load_exact(tools/"capture-treedb-original-597-native-writer.py",root_driver.WRITER_HELPER_SHA,"writer_custody_only")
    replay=load_exact(tools/"restore-treedb-original-writer-selection.py",root_driver.REPLAY_SHA,"source_restore_only")
    collector=nd.module(tools/"capture-treedb-page-library-selection.py",replay.COLLECTOR_SHA,"root_collector")
    writer=nd.module(tools/"capture-treedb-original-writer-selection.py",replay.WRITER_SHA,"original_source_census")
    restore=nd.module(tools/"restore-treedb-page-retained-preseed.py",replay.RESTORE_SHA,"root_preseed")
    eight=nd.module(tools/"prepare-treedb-writer-missing-module-cache.py",replay.EIGHT_SHA,"old_eight_source")
    checker=nd.module(tools/"verify-treedb-root-record-native-transcript.py",root_driver.RECORD_CHECKER_SHA,"root_transcript")
    native=load_exact(tools/"restore-treedb-root-record-rust-source-custody.py",NATIVE_RESTORE_SHA,"root_rust_source")
    wire=load_exact(tools/"qualify-treedb-page-frozen-reader.py",WIRE_VERIFIER_SHA,"prior_wire_pure")
    prior=load_exact(tools/"qualify-treedb-page-meta-frozen-reader.py",META_QUALIFIER_SHA,"prior_meta_pure")
    resume=load_exact(tools/"resume-treedb-page-meta-frozen-reader-rust.py",META_RESUME_SHA,"prior_rust_tool_identity")
    author=load_exact(tools/"verify-typed-ir.py",wire.AUTHOR_SHA,"root_independent_author")
    manual=load_exact(tools/"verify-typed-ir-manual.py",wire.MANUAL_VERIFIER_SHA,"root_manual_checker")
    policy=load_exact(tools/"prepare-treedb-root-record-capsule-policy.py",POLICY_SHA,"root_policy")
    emission=load_exact(tools/"verify-treedb-root-record-emitted-physical.py",EMISSION_VERIFIER_SHA,"root_emission")
    cargo_source=load_exact(tools/"restore-treedb-meta-sha256-cargo-custody.py",prior.CARGO_RESTORE_SHA,"root_locked_sha")
    proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and not os.path.lexists(proof) and not os.path.lexists(native.WORK),
        "different fresh root-record proof locations")
    proof.mkdir(mode=0o700)
    _PROOF=proof
    _PHASE="restore_exact_prior_native_and_source"
    actual=native.restore_root_record_native_inputs(nd,root_driver,replay,historical,collector,writer,restore,eight,checker,
        repo,a.native_artifact,a.latest_artifact,a.eight_artifact,a.preseed_artifact,proof)
    work,root,go,env=actual["work"],actual["root"],actual["go"],actual["env"]
    native_proof=actual["native_proof"]
    native_manifest=actual["native_manifest"]
    cargo_custody=cargo_source.restore_sha256_cargo_custody(a.sha_artifact,proof/"locked-sha-source")
    candidate=candidate_input(nd,root_driver,collector,a.candidate_artifact,proof)
    _PHASE="compiler_build"
    compiler_cache=proof/"compiler-gocache"
    compiler_cache.mkdir()
    compiler=proof/"go2rust"
    nd.command(proof,"compiler-build",[go,"build","-p=2","-mod=readonly","-trimpath",
        "-buildvcs=false","-o",compiler,"."],repo,dict(env,GOCACHE=str(compiler_cache)),timeout=600)
    compiler_pin=nd.record(compiler)
    # Only user-owned Rust inputs are added. The original selected .go
    # source and actual original private decoder remain byte-identical.
    target=root/"cmd/page_root_record_probe"
    assets=repo/"testdata/typed_ir/treedb_page_root_record_native"
    meta_assets=repo/"testdata/typed_ir/treedb_page_meta_native/cmd/page_meta_probe"
    wire_assets=repo/"testdata/typed_ir/treedb_page_wire_native/cmd/page_wire_probe"
    for name,pin in prior.HAND_INPUTS.items():
        source=(meta_assets if name.endswith(".json") else wire_assets)/name
        nd.emit(target/name,nd.raw(source,*pin))
    for name,pin in RESOURCE_HAND.items():
        nd.emit(target/name,nd.raw(assets/"cmd/page_root_record_probe"/name,*pin))
    local_manifest=target/"page-local-adapters.json"
    manifest=target/"dependency-capsules.json"
    _PHASE="actual_checked_pre_emission_policy_and_observer_census"
    policy_index=assets/"policy/index.json"
    observer_scope=assets/"policy/observer-scope.json"
    nd.raw(policy_index,digest=POLICY_INDEX_SHA)
    nd.raw(observer_scope,digest=OBSERVER_SCOPE_SHA)
    actual_policy=policy.measured_root_record_policy(nd.raw(candidate),nd.raw(native_proof/"source.json"),
        nd.raw(native_proof/"linked-native-init.stdout"),work/"native-selected-content",policy_index)
    manifest_bytes=policy.canonical
    req(actual_policy["provider_observers"]==[],"root-record pre-emission manifest prematurely grants provider observers")
    raw_pre=manifest_bytes(actual_policy)
    req((len(raw_pre),sha(raw_pre))==PRE_MANIFEST,"different independently reviewed exact pre-emission policy")
    nd.emit(manifest,raw_pre)
    nd.emit(proof/"PRE-EMISSION-SOURCE-MANIFEST.json",raw_pre)
    def translation(out):
        return [compiler,"translate","--backend","typed-ir","--source",root,"--package",root_driver.SELECTOR,
            "--tests","omit","--postprocess","none","--out",out,
            "--manual-adapters",local_manifest,"--manual-dependency-capsules",manifest,
            "--native-init-evidence",native_manifest]
    empty=proof/"no-observer-output"
    res=wire.compile_attempt(nd,proof,"pre-emission-census",translation(empty),root,env,True)
    try:
        observed=wire.observed_census(nd,res,manifest,empty,native.SOURCE_SHA,native.NATIVE_BINARY_SHA)
    except ValueError:
        # The exact structured pre-emission rejection is already retained
        # as raw evidence by compile_attempt. Also expose it in the normal
        # CI log; never replace it with an inferred provider or grant.
        sys.stderr.buffer.write(res.stderr)
        if res.stderr and not res.stderr.endswith(b"\n"):sys.stderr.buffer.write(b"\n")
        sys.stderr.flush()
        raise
    nd.emit_json(proof/"ACTUAL-OBSERVER-CENSUS.json",observed)
    specs=policy.bind_root_record_observers(observed,observer_scope)
    req([{k:r[k] for k in ("role","observed_packages")} for r in specs]==observed["roles"],
        "different actual measured exact observer scope")
    actual_policy["provider_observers"]=specs
    manifest.unlink()
    nd.emit(manifest,manifest_bytes(actual_policy))
    nd.emit(proof/"FINAL-DEPENDENCY-CAPSULE-MANIFEST.json",nd.raw(manifest))
    nd.readonly(root)
    expected=dict(actual["source_census"])
    for path in [*(target/name for name in prior.HAND_INPUTS),*(target/name for name in RESOURCE_HAND),manifest]:
        record=nd.record(path)
        expected[path.relative_to(root).as_posix()]={k:v for k,v in record.items() if k!="path"}
    req(nd.census(root)==expected and nd.census(native_proof)==actual["native_census"],
        "different original source and explicit adapter custody")
    _PHASE="actual_final_explicit_root_record_translation"
    generated,repeat=proof/"generated",proof/"repeat"
    for ordinal,out in enumerate((generated,repeat),1):
        _PHASE="actual_final_explicit_root_record_translation_"+str(ordinal)
        final_translate(nd,proof,"translate-"+str(ordinal),translation(out),root,env)
        req(nd.record(compiler)==compiler_pin and nd.census(root)==expected,
            "different original compiler/source during translation")
    selected=manual.generated_snapshot(generated)
    req(manual.generated_snapshot(repeat)==selected,"different repeated generated root-record crate bytes")
    summary=emission.validate_root_record_emission(generated,root,native_proof/"source.json",
        native_proof/"linked-native-init.stdout",native_manifest,manifest,local_manifest,candidate,manual)
    required=set(summary["required_linked_rust_sources"])
    nd.emit_json(proof/"INDEPENDENT-ROOT-RECORD-EMISSION.json",summary)
    nd.emit_json(proof/"GENERATED-SNAPSHOT.json",selected)
    nd.emit(proof/"LICENSE-TreeDB",nd.raw(root/"LICENSE"))
    req(nd.snapshot(work,actual["scope"],actual["listed"],root,root_driver.SELECTOR,env)==actual["source"]
        and nd.census(actual["combined"])==actual["cache_files"]
        and actual["check_modules"]()==actual["checked_modules"] and nd.record(go)==actual["go_pin"],
        "different actual original selected source/export/module custody")
    req(summary["required_linked_rust_sources"] and required.issubset(selected),
        "different independent exact linked generated source request")
    _PHASE="detach_actual_original_go_source"
    original_paths=(root,actual["goroot"],actual["combined"],work/"gocache",compiler_cache)
    detached={}
    for path in original_paths:
        dest=path.with_name(path.name+"-detached-after-translation")
        req(not os.path.lexists(dest) and path.is_dir() and not path.is_symlink(),"different actual Go custody directory")
        path.rename(dest)
        req(not os.path.lexists(path) and dest.is_dir() and not dest.is_symlink(),
            "original actual Go source/toolchain/cache remains at its selected path")
        detached[path]=dest
    req(nd.census(detached[root])==expected,"different frozen source after detach")
    _PHASE="actual_go_free_rust_toolchain_identity"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    tool_env={"PATH":os.environ["PATH"],"HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(nd.command(proof,"rustc-path",[rustup,"which","rustc"],proof,tool_env)[0].decode().strip()).resolve(strict=True)
    cargo=Path(nd.command(proof,"cargo-path",[rustup,"which","cargo"],proof,tool_env)[0].decode().strip()).resolve(strict=True)
    rust_tools,empty_path,cargo_home,rust_tmp=(proof/"rust-tools",proof/"empty-path",proof/"cargo-home",proof/"rust-tmp")
    for d in (rust_tools,empty_path,cargo_home,rust_tmp):d.mkdir()
    tool_paths={}
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld"):
        path=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        real=path.resolve(strict=True)
        req(real.is_file() and os.access(real,os.X_OK),"missing actual individual Rust build tool")
        (rust_tools/name).symlink_to(real)
        tool_paths[name]=str(real)
    vendor=cargo_custody["vendor"]
    config='[source.crates-io]\nreplace-with = "exact-locked-vendor"\n[source.exact-locked-vendor]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    nd.emit(cargo_home/"config.toml",config.encode())
    rust_target=proof/"target"
    clean={"PATH":str(rust_tools),"HOME":str(cargo_home),"CARGO_HOME":str(cargo_home),
        "TMPDIR":str(rust_tmp),"RUSTC":str(rust),"LC_ALL":"C","TZ":"UTC","CARGO_NET_OFFLINE":"true",
        "RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(rust_target)}
    clean_run=dict(clean,PATH=str(empty_path))
    req(not shutil.which("go",path=clean["PATH"]) and not shutil.which("go",path=clean_run["PATH"])
        and all(not os.path.lexists(path) for path in original_paths),"Go-free Rust qualification contains an original Go path/executable")
    physical={name:nd.record(path) for name,path in (("rustc",rust),("cargo",cargo))}
    nd.emit_json(proof/"ACTUAL-RUST-TOOL-BINARIES.json",physical)
    tool=cargo_custody["source"]["toolchain"]
    for name in ("rustc","cargo"):
        req((physical[name]["bytes"],physical[name]["sha256"])==resume.TOOL_BINARY_PINS[name]
            ==(tool[name]["bytes"],tool[name]["sha256"]),"different exact Rust toolchain physical binary: "+name)
    rust_version,rust_stderr=nd.command(proof,"rustc-version",[rust,"--version","--verbose"],proof,clean)
    cargo_version,cargo_stderr=nd.command(proof,"cargo-version",[cargo,"--version","--verbose"],proof,clean)
    prior_rust=nd.raw(cargo_custody["root"]/"logs/rustc-version.stdout",digest=tool["rustc_version_sha256"])
    prior_cargo=nd.raw(cargo_custody["root"]/"logs/cargo-version.stdout",digest=tool["cargo_version_sha256"])
    stable_before,display_before=resume.cargo_identity(prior_cargo)
    stable_now,display_now=resume.cargo_identity(cargo_version)
    req(not rust_stderr and not cargo_stderr and rust_version==prior_rust and stable_now==stable_before,
        "different exact stable retained Rust toolchain version")
    nd.emit_json(proof/"RUST-TOOL-CUSTODY.json",{"physical":physical,"tool_paths":tool_paths,"build_env":clean,"run_env":clean_run,
        "rustc_verbose_sha256":sha(rust_version),"cargo_verbose_sha256":sha(cargo_version),
        "prior_cargo_verbose_sha256":sha(prior_cargo),"cargo_stable_identity_sha256":sha(stable_now),
        "previous_cargo_os_display":display_before.decode().rstrip("\n"),"actual_cargo_os_display":display_now.decode().rstrip("\n"),
        "go_on_rust_path":False,"original_go_toolchain_and_source_available_at_original_path":False})
    _PHASE="actual_go_free_rust_offline_locked_metadata"
    raw_meta,meta_stderr=nd.command(proof,"generated-cargo-metadata",[cargo,"metadata","--offline","--locked",
        "--format-version","1","--filter-platform",prior.TARGET,"--manifest-path",generated/"Cargo.toml"],generated,clean)
    req(meta_stderr==b"" and manual.generated_snapshot(generated)==selected,"different immutable generated crate or Cargo metadata stderr")
    resolution=cargo_source.verify_generated_metadata(raw_meta,generated,cargo_custody)
    nd.emit_json(proof/"GENERATED-LOCKED-TARGET.json",resolution)
    _PHASE="actual_go_free_rust_debug_release"
    outputs={}
    for mode in ("debug","release"):
        req(manual.generated_snapshot(generated)==selected and nd.census(actual["run_root"])==actual["run_census"],
            "different generated source or frozen index before Rust build")
        args=[cargo,"build","--locked","--offline","--target",prior.TARGET,"--target-dir",rust_target,"--message-format=json"]
        if mode=="release":args.append("--release")
        build_log,_=nd.command(proof,mode+"-build",args,generated,clean,timeout=600,silent=False)
        exe,dep=rust_target/prior.TARGET/mode/"go2rust-output",rust_target/prior.TARGET/mode/"go2rust-output.d"
        raw_dep=nd.raw(dep)
        actual_paths,dependencies=prior.exact_meta_prerequisites(nd,author,raw_dep,dep,exe,generated,selected,
            cargo_custody,resolution,rust_target,mode,build_log,proof)
        req({generated/rel for rel in required}.issubset(actual_paths),
            "missing actual linked counterpart or explicit resource/manual Rust implementation")
        nd.emit(proof/(mode+"-sources.d"),raw_dep)
        nd.emit_json(proof/(mode+"-actual-source-prerequisites.json"),dependencies)
        exe_pin=nd.record(exe)
        stdout,stderr=nd.command(proof,mode+"-run",[exe],actual["run_root"],clean_run,timeout=30,silent=False)
        observed=checker.verify(nd.raw(actual["run_root"]/"index.db",*root_driver.INDEX),actual["prior_meta"],stdout,stderr)
        req((stdout,stderr)==(actual["native_stdout"],actual["native_stderr"])
            and observed==actual["original_observation"] and nd.record(exe)==exe_pin
            and manual.generated_snapshot(generated)==selected and nd.census(actual["run_root"])==actual["run_census"],
            "Go-free Rust root-record result differs from exact prior native candidate stream")
        nd.emit(proof/(mode+"-go2rust-output"),nd.raw(exe))
        outputs[mode]={"binary":exe_pin,"status":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),
            "prerequisites":len(actual_paths),"original_candidates_accepted":observed["accepted_record_candidates"]}
    req(nd.census(detached[root])==expected and nd.record(compiler)==compiler_pin
        and nd.raw(native_proof/"native.bin",digest=native.NATIVE_BINARY_SHA)
        and not os.access(native_proof/"native.bin",os.X_OK) and nd.census(native_proof)==actual["native_census"]
        and all(not os.path.lexists(path) for path in original_paths)
        and cargo_source.verify_generated_metadata(raw_meta,generated,cargo_custody)==resolution,
        "different final original source/native/input or immutable locked vendor custody")
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original597-root-record-go-free-rust-positive/v1","status":"PASS",
        "native_binary_sha256":native.NATIVE_BINARY_SHA,"original_native_manifest_sha256":native.ORIGINAL_MANIFEST_SHA,
        "actual_native_custody_envelope_sha256":sha(nd.raw(native_manifest)),
        "source_snapshot_sha256":native.SOURCE_SHA,"native_source_rows":168,
        "candidate_inventory_sha256":sha(nd.raw(candidate)),"native_reader_reexecution":False,"native_writer_reexecution":False,
        "final_manifest_sha256":sha(nd.raw(proof/"FINAL-DEPENDENCY-CAPSULE-MANIFEST.json")),
        "capsule_receipt_sha256":sha(nd.raw(generated/"go2rust-dependency-capsules.json")),
        "rust_source_sha256":cargo_custody["source_sha256"],"rust_target_sha256":cargo_custody["target_sha256"],
        "original_candidates_accepted":2,"ordinary_native_expected_bytes_equal":True,
        "repeated_generated_source_byte_identical":True,"rust":outputs,"go_on_rust_path":False,"selected_go_source_hidden":True,
        "final_translation_timeout_seconds":FINAL_TRANSLATION_TIMEOUT,
        "actual_translation_phase_progress":[nd.record(proof/f"translate-{j}.phase-progress.json") for j in (1,2)],
        "database_open":False,"root_closure_validation":False,"node_traversal":False,"selected_root_claim":False,
        "new_source_acquisition":False})

if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        result={"schema":"treedb-original597-root-record-go-free-rust/stop-v1","phase":_PHASE,"reason":str(exc),
            "native_reader_reexecution":False,"native_writer_reexecution":False,"new_source_acquisition":False}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump(result,out,sort_keys=True)
                out.write("\n")
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)
