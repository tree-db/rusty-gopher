#!/usr/bin/env python3
"""First actual original frozen root-page Go-free Rust qualification stages.

Only called after exact current source/no-grant scope is independently
reviewed and the final typed original selected-source Rust crates have
actually been emitted twice, physically verified, and shown identical.
The caller authenticates all helper source bytes and retained original
native/input metadata. This helper never selects another observer,
reconstructs source, rebuilds/runs Go native code, or changes a crate.
"""
import hashlib
import json
import os
from pathlib import Path
import shutil

def req(ok,reason):
    if not ok:raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def qualify_root_page_rust(nd,root_driver,manual,prior,resume,author,cargo_source,node_verifier,native_checker_path,
                           proof,prepared,compiler,compiler_pin,compiler_cache,generated,repeat,selected,summary,cargo_custody,phase):
    actual=prepared["actual"];root,work=prepared["root"],prepared["work"]
    native_proof=actual["native_proof"]
    req(actual["root"]==root and actual["work"]==work and generated!=repeat and nd.record(compiler)==compiler_pin
        and manual.generated_snapshot(generated)==selected and manual.generated_snapshot(repeat)==selected,
        "different actual root-page compiler or deterministic explicit original Rust source")
    required=set(summary["required_linked_rust_sources"])
    req(required and required.issubset(selected),"missing independent physical root-page required Rust source closure")
    actual["check_root_page_custody"](prepared["staged"])
    expected=dict(actual["source_census"])
    for path,pin in prepared["staged"].items():
        req(path not in expected,"different selected original source and explicit adapter paths")
        expected[path]=pin
    req(nd.census(root)==expected,"different frozen original source before detachment")
    phase("detach_actual_original_go_source")
    original_paths=(root,actual["goroot"],actual["combined"],work/"gocache")
    if compiler_cache is not None:
        original_paths=(*original_paths,compiler_cache)
    else:
        req(not os.path.lexists(proof/"compiler-gocache"),"unexpected current compiler build cache with retained actual compiler")
    detached={}
    for path in original_paths:
        dest=path.with_name(path.name+"-detached-after-translation")
        req(not os.path.lexists(dest) and path.is_dir() and not path.is_symlink(),"different actual Go custody directory")
        path.rename(dest)
        req(not os.path.lexists(path) and dest.is_dir() and not dest.is_symlink(),
            "original actual Go source/toolchain/cache remains at its selected path")
        detached[path]=dest
    req(nd.census(detached[root])==expected,"different frozen source after detach")
    phase("actual_go_free_rust_toolchain_identity")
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
    phase("actual_go_free_rust_offline_locked_metadata")
    raw_meta,meta_stderr=nd.command(proof,"generated-cargo-metadata",[cargo,"metadata","--offline","--locked",
        "--format-version","1","--filter-platform",prior.TARGET,"--manifest-path",generated/"Cargo.toml"],generated,clean)
    req(meta_stderr==b"" and manual.generated_snapshot(generated)==selected,"different immutable generated crate or Cargo metadata stderr")
    resolution=cargo_source.verify_generated_metadata(raw_meta,generated,cargo_custody)
    nd.emit_json(proof/"GENERATED-LOCKED-TARGET.json",resolution)
    phase("actual_go_free_rust_debug_release")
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
        observed=node_verifier.verify_root_page_rust_transcript(nd.raw(actual["run_root"]/"index.db",*root_driver.INDEX),
            actual["prior_root_record_observation"],actual["native_stdout"],actual["native_stderr"],
            stdout,stderr,detached[root],native_checker_path,rust_exit=0)
        req((stdout,stderr)==(actual["native_stdout"],actual["native_stderr"])
            and observed["actual_byte_equal_historical_native_streams"] is True
            and len(observed["actual_independent_ordered_root_page_checks"])==4
            and observed["actual_independent_ordered_root_page_checks"]==actual["original_observation"]["observations"]
            and observed["actual_pager_closed"] is True and nd.record(exe)==exe_pin
            and manual.generated_snapshot(generated)==selected and manual.generated_snapshot(repeat)==selected
            and nd.census(actual["run_root"])==actual["run_census"],
            "Go-free Rust root-page result differs from exact prior four native candidate checks")
        nd.emit_json(proof/(mode+"-independent-root-page-transcript.json"),observed)
        nd.emit(proof/(mode+"-go2rust-output"),nd.raw(exe))
        outputs[mode]={"binary":exe_pin,"status":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),
            "prerequisites":len(actual_paths),"actual_original_candidate_root_page_checks":4}
    req(nd.census(detached[root])==expected and nd.record(compiler)==compiler_pin
        and nd.raw(native_proof/"native.bin",digest=prepared["page_restore"].CURRENT_NATIVE_SHA256)
        and not os.access(native_proof/"native.bin",os.X_OK) and nd.census(native_proof)==actual["native_census"]
        and manual.generated_snapshot(generated)==selected and manual.generated_snapshot(repeat)==selected
        and nd.census(actual["run_root"])==actual["run_census"]
        and all(not os.path.lexists(path) for path in original_paths)
        and cargo_source.verify_generated_metadata(raw_meta,generated,cargo_custody)==resolution,
        "different final original source/native/input or immutable locked vendor custody")
    return outputs
