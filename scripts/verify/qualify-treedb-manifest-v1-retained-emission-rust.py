#!/usr/bin/env python3
"""Go-free D/R of the one exact retained V1 emitted crate.

This driver deliberately does not invoke any Go program, compiler or native
binary. Only independently reviewed emitted source files, the original five
frozen database inputs and authenticated prior process streams are restored.
Fill candidate-specific artifact/member/required-linked pins only after an
actual successful final runtime binding and independent emission review.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import stat
import subprocess
import sys
import types
import zipfile

EMISSION_ARCHIVE = (27752948, "511c2d79816b85f9cfdbe95ed8fd856048e5e28fa2556de5273234eed789cf8d")
EMISSION_PREFIX = "v1-manifest-runtime-emission-proof/"
RESULT_PIN = (2479, "7a72fcfea5821664df8b35b6a335bd898ff196a50db1ab06ba43534646fe869a")
SNAPSHOT_PIN = (10911, "5998b820151a136fdc3dacf6cb98d1806ca112d86ba1b33881bdf47f55d4451b")
SIDECAR_PIN = (13057880, "a217494b70d7feff2631c0f41f3d01abc59c37277caecaa0e53718e382830c83")
TRANSLATE_STDOUT_PIN = (46, "19abe1bd7724e983245ce090f725ce548d2d5533878f83625f9818b4b322ab2f")
TRANSLATE_STDERR_PIN = (27091, "10a98c143c5b42c2eb48c047cea1adee8bbd38acc3f659b29a91f4957c7be0e4")
TRANSLATE_STATUS_PIN = (248, "b674697aa7ea899c1bbe1ef7a41aab1d30487bfa98d84eb131f22f04d4915ed8")
ROLE_SHA = "5d5ad01c40436b142e56e091894c076de290e2125dc73b31e452012ce81462df"
SOURCE_SHA = "5dfc52f45cf79f8c7d50b3105c238ed7566a0d66b02c059dac3701e7895bff1c"
NATIVE_SHA = "2b506c05fb0832bae172677b2493f28b102b33b800ba2694ced7c30b3fbcb0c1"
REQUIRED_LINKS = [
    "src/go/cmd/page_manifest_probe/main.rs",
    "src/go/engine/page/child_ref.rs",
    "src/go/engine/page/durable_meta_v1.rs",
    "src/go/engine/page/freelist.rs",
    "src/go/engine/page/layout_assert.rs",
    "src/go/engine/page/meta.rs",
    "src/go/engine/page/page.rs",
    "src/go/engine/page/value_log.rs",
    "src/go/engine/page/value_ptr_flags.rs",
    "src/go/internal/crc/combine.rs",
    "src/go/internal/crc/crc.rs",
    "src/go/readonly/readonly.rs",
    "src/go/readonly/vlog.rs",
    "src/go/readonly/zz_go2rust_manifest_v1_probe.rs",
    "src/go_callable.rs",
    "src/go_crc32_roots.rs",
    "src/go_exit.rs",
    "src/go_fmt_scalar.rs",
    "src/go_interface.rs",
    "src/go_interface_std.rs",
    "src/go_iter_startup.rs",
    "src/go_manual_local_resource_abi.rs",
    "src/go_manual_readonly.rs",
    "src/go_manual_resource_errors.rs",
    "src/go_map.rs",
    "src/go_memory.rs",
    "src/go_memory_types.rs",
    "src/go_native_byte_lexical.rs",
    "src/go_native_local_inventory.rs",
    "src/go_native_local_resource.rs",
    "src/go_native_readonly_resource.rs",
    "src/go_parse_uint_core.rs",
    "src/go_selected_crc32_external.rs",
    "src/go_selected_sha256.rs",
    "src/go_stock_crc32_roots.rs",
    "src/go_string_range.rs",
    "src/ir_pkg_1_g_main.rs",
    "src/ir_pkg_2_g_page.rs",
    "src/ir_pkg_3_g_crc.rs",
    "src/ir_pkg_4_g_readonly.rs",
    "src/main.rs",
    "src/manual_adapter_1.rs",
    "src/manual_adapter_1_source.rs",
    "src/manual_initializer_1.rs",
    "src/manual_initializer_1_source.rs",
    "src/manual_local_resource_vlog_construct.rs",
    "src/manual_local_resource_vlog_construct_source.rs",
    "src/manual_local_resource_vlog_contains.rs",
    "src/manual_local_resource_vlog_contains_source.rs",
    "src/manual_local_resource_vlog_retire.rs",
    "src/manual_local_resource_vlog_retire_source.rs",
    "src/manual_local_resource_vlog_scan.rs",
    "src/manual_local_resource_vlog_scan_source.rs",
    "src/manual_resource_close.rs",
    "src/manual_resource_close_source.rs",
    "src/manual_resource_count.rs",
    "src/manual_resource_count_source.rs",
    "src/manual_resource_get.rs",
    "src/manual_resource_get_source.rs",
    "src/manual_resource_open.rs",
    "src/manual_resource_open_source.rs",
    "src/manual_resource_set_verify.rs",
    "src/manual_resource_set_verify_source.rs",
    "src/typed_ir_runtime.rs"
]
RUNTIME_MANIFEST_SHA = "9a6468416e811b7f4401797b1fea2cc85e498575cb24e0e48a1c2ddbeb5bc076"
V1_RETAINED_SHA = "50893426d94bcc0d6bfb5c9d8c648f52eadc5e946c717a8e8f1c33959825f7e7"
NATIVE_HELPER_SHA = "9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b"
META_QUALIFIER_SHA = "86cd66a57d9b659eac05d2205c30d821486b89c87fe92ec58237c9c8d1e667dc"
META_RESUME_SHA = "fd1c92b1e67ce310b1e099110ecbe46565cd8bba24b4509b15b8da20bc212766"
AUTHOR_SHA = "c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396"
CARGO_HELPER_SHA = "77bb3db42310e66ae007424f5d4bf0cf6fd90ff714d3d9789492070a69328619"
PHASE = "actual_emission_and_frozen_input_custody"
PROOF = None

def req(ok, reason):
    if not ok:
        raise ValueError(reason)

def sha(raw):
    return hashlib.sha256(raw).hexdigest()

def raw(path, pin=None):
    req(path.is_absolute() and path.resolve(strict=True)==path
        and stat.S_ISREG(path.lstat().st_mode),"different regular exact physical input")
    b=path.read_bytes()
    if pin is not None:
        req((len(b),sha(b))==pin,"different actual pinned artifact or input:"+str(path))
    return b

def doc(b):
    def unique(pairs):
        out={}
        for k,v in pairs:
            req(k not in out,"duplicate JSON key")
            out[k]=v
        return out
    return json.loads(b,object_pairs_hook=unique)

def module(repo,name,pin):
    path=repo/"scripts/verify"/name
    b=raw(path)
    req(sha(b)==pin,"different exact protected helper:"+name)
    m=types.ModuleType(name)
    m.__file__=str(path)
    exec(compile(b,str(path),"exec"),m.__dict__)
    return m

def rel(name):
    req(type(name) is str and name and "\\" not in name and "\x00" not in name,
        "different actual relative source path")
    path=PurePosixPath(name)
    req(not path.is_absolute() and all(p not in (".","..","") for p in path.parts)
        and path.as_posix()==name,"different canonical exact relative source path")
    return Path(*path.parts)

def members(archive):
    rows={}
    for info in archive.infolist():
        req(info.filename==info.orig_filename and info.filename not in rows and not(info.flag_bits&1),
            "duplicate/invalid actual retained artifact member")
        rows[info.filename]=info
    return rows

def take(archive,rows,name,pin):
    info=rows.get(name)
    req(info is not None and not info.is_dir()
        and stat.S_IFMT(info.external_attr>>16)==stat.S_IFREG and info.file_size==pin[0],
        "different exact retained member extent/type:"+name)
    data=archive.read(info)
    req((len(data),sha(data))==pin,"different exact actual retained member:"+name)
    return data

def restore_generated(nd,a,proof):
    archive_raw=raw(a,EMISSION_ARCHIVE)
    generated=proof/"generated"
    generated.mkdir(mode=0o700)
    with zipfile.ZipFile(io.BytesIO(archive_raw)) as z:
        rows=members(z)
        result_raw=take(z,rows,EMISSION_PREFIX+"RESULT.json",RESULT_PIN)
        snapshot_raw=take(z,rows,EMISSION_PREFIX+"GENERATED-SNAPSHOT.json",SNAPSHOT_PIN)
        result,snapshot=doc(result_raw),doc(snapshot_raw)
        req(result["status"]=="EMITTED_PENDING_INDEPENDENT_LINK_AND_RUST_EXECUTION"
            and result["actual_translation_processes"]==1
            and result["runtime_request"]["runtime"]["sha256"]==RUNTIME_MANIFEST_SHA
            and result["new_native_execution"] is False and result["new_rust_execution"] is False
            and result["generated_snapshot"]["bytes"]==SNAPSHOT_PIN[0]
            and result["generated_snapshot"]["sha256"]==SNAPSHOT_PIN[1]
            and result["capsule_receipt"]["bytes"]==SIDECAR_PIN[0]
            and result["capsule_receipt"]["sha256"]==SIDECAR_PIN[1]
            and type(snapshot) is dict and len(snapshot)==77,
            "different actual independently authenticated emission result")
        root=EMISSION_PREFIX+"generated/"
        actual={name[len(root):] for name,row in rows.items() if name.startswith(root) and not row.is_dir()}
        req(actual==set(snapshot),"different complete emitted source file roster")
        for name,pin in snapshot.items():
            req(set(pin)=={"bytes","sha256"} and type(pin["bytes"]) is int
                and 0<=pin["bytes"]<=100*1024*1024 and type(pin["sha256"]) is str,
                "different exact generated snapshot pin")
            nd.emit(generated/rel(name),take(z,rows,root+name,(pin["bytes"],pin["sha256"])))
        receipt=raw(generated/"go2rust-dependency-capsules.json",SIDECAR_PIN)
        sidecar=doc(receipt)
        req(sidecar["manifest_sha256"]==RUNTIME_MANIFEST_SHA
            and sidecar["source_snapshot_sha256"]==SOURCE_SHA
            and sidecar["native_binary_sha256"]==NATIVE_SHA
            and nd.census(generated)==snapshot
            and sha(raw(generated/"Cargo.toml"))=="45596ebde39f5dab77f1db775bdb3bf1eaa1f8082e93d4eb1f95a6846ca447a0"
            and sha(raw(generated/"Cargo.lock"))=="6abccc9c6f2d991e7c6923c1e10133734626f02e5beb427711d53a9c9705d198",
            "different restored actual emitted runtime manifest or complete crate/Cargo topology")
        lexical=raw(generated/"src/go_native_byte_lexical.rs",(8893,"2da94d7d70e6258cbb85f05a126be6ac8b035fd791c62285996c592a4ba030ba"))
        req(sha(lexical[:8584])=="b9bfc14af7e81c632308ec50125cbd5da5f8074c4afbfc9f0a3746dd86a72448",
            "different exact qualified raw lexical kernel prefix")
        role_rows=[{"role":x["role"],"observed_packages":x["observed_packages"]}
                   for x in sidecar["provider_observers"]]
        req(len(role_rows)==28 and sha(json.dumps(role_rows,separators=(",",":")).encode())==ROLE_SHA,
            "different actual final observer role roster")
        owners=sidecar["owners"]
        outer=[x["path"] for x in owners if not x.get("local_package_id",0)]
        source_only=[x["path"] for x in owners if x.get("local_source_only",False)]
        req(len(owners)==168 and len({x["path"] for x in owners})==168
            and len(source_only)==14 and set(source_only)<=set(outer)
            and len(outer)==164 and len(sidecar["source_checked_dependency_owners"])==len(outer)
            and {x["path"] for x in sidecar["source_checked_dependency_owners"]}==set(outer),
            "different actual complete emitted outer/local owner projection")
        stdout=take(z,rows,EMISSION_PREFIX+"runtime-translate.stdout",TRANSLATE_STDOUT_PIN)
        stderr=take(z,rows,EMISSION_PREFIX+"runtime-translate.stderr",TRANSLATE_STDERR_PIN)
        status_raw=take(z,rows,EMISSION_PREFIX+"runtime-translate.status.json",TRANSLATE_STATUS_PIN)
        status=doc(status_raw)
        req(status["exit"]==0 and status["stderr_sha256"]==sha(stderr)
            and status["stdout_sha256"]==sha(stdout),"different successful actual compiler process")
        prefix=b"GO2RUST_CAPSULE_SCAN_PROFILE "
        profiles=[doc(line[len(prefix):]) for line in stderr.splitlines() if line.startswith(prefix)]
        stages={"common_prelude","member_policy","source_and_graph","ir","dynamic","standalone_zero_crossing"}
        req(len(profiles)==3 and all(r["schema"]=="go2rust-typed-ir-outer-scan-profile/v1"
            and r["common_prepares"]==1 and r["completed_owners"]==len(outer)
            and r["standalone_zero_crossing_count"]==1 and set(r["stage_ns"])==stages
            and all(type(v) is int and v>=0 for v in r["stage_ns"].values())
            and sum(r["stage_ns"].values())<=r["total_ns"] for r in profiles),
            "different actual complete shared-prelude scan against emitted owner projection")
        phase_prefix=b"GO2RUST_CAPSULE_PHASE "
        phases=[doc(line[len(phase_prefix):]) for line in stderr.splitlines() if line.startswith(phase_prefix)]
        req(len(phases)==132 and phases[-1]["phase"]=="output.publish"
            and phases[-1]["event"]=="done",
            "different actual completed emission phase ledger")
    nd.emit(proof/"RETAINED-EMISSION-RESULT.json",result_raw)
    nd.emit(proof/"RETAINED-TRANSLATE.stdout",stdout)
    nd.emit(proof/"RETAINED-TRANSLATE.stderr",stderr)
    nd.emit(proof/"RETAINED-TRANSLATE.status.json",status_raw)
    nd.emit_json(proof/"ACTUAL-OUTER-SCAN-PROFILE-REJOIN.json",{
        "schema":"treedb-v1-actual-outer-scan-profile-rejoin/v1",
        "source_checked_dependency_owners":len(sidecar["source_checked_dependency_owners"]),
        "actual_outer_owner_paths":outer,"actual_outer_owners":len(outer),
        "actual_generated_local_owners":len(owners)-len(outer),
        "actual_source_only_local_owners":len(source_only),
        "actual_external_owners":len(outer)-len(source_only),
        "prior_wrapper_expected_dependency_owner_count":150,
        "corrected_actual_complete_outer_owner_count":len(outer),
        "prior_measured_scan_outer_ns":1665506195149,"profiles":profiles,
        "actual_output_publish_completed_ns":phases[-1]["total_elapsed_ns"],
        "compiler_or_native_reexecution":False})
    nd.emit(proof/"GENERATED-SNAPSHOT.json",snapshot_raw)
    links=set(REQUIRED_LINKS)
    req(type(REQUIRED_LINKS) is list and len(links)==len(REQUIRED_LINKS) and links
        and len(links)==64 and links=={name for name in snapshot if name.endswith(".rs")}
        and all(name in snapshot and rel(name) for name in links),
        "different independently reviewed exact physical linked-source request")
    nd.readonly(generated)
    return generated,snapshot,links

def restore_frozen(nd,v,repo,a,proof):
    archive_raw=raw(a,(v.ARTIFACT_BYTES,v.ARTIFACT_SHA))
    ledger=v.load_pins(repo)
    frozen=proof/"frozen-manifest-input"
    frozen.mkdir(mode=0o700)
    with zipfile.ZipFile(io.BytesIO(archive_raw)) as z:
        rows=members(z)
        for name,pin in v.FROZEN.items():
            member=v.P+"frozen-manifest-input/"+name
            req(ledger[member][:2]==pin,"different independently authenticated frozen input ledger")
            nd.emit(frozen/rel(name),take(z,rows,member,pin))
        expected_stdout=take(z,rows,v.R+"native-reference.stdout",(0,v.EMPTY_SHA))
        expected_stderr=take(z,rows,v.R+"native-reference.stderr",(2548,v.STDERR_SHA))
        status=doc(take(z,rows,v.R+"process.status.json",ledger[v.R+"process.status.json"][:2]))
        req(status=={"exit":0,"stdout_sha256":sha(expected_stdout),"stderr_sha256":sha(expected_stderr)},
            "different exact original native process result")
    expected={k:{"bytes":p[0],"sha256":p[1]} for k,p in v.FROZEN.items()}
    req(nd.census(frozen)==expected,"different complete five frozen original inputs")
    nd.readonly(frozen)
    nd.emit(proof/"RETAINED-NATIVE.stdout",expected_stdout)
    nd.emit(proof/"RETAINED-NATIVE.stderr",expected_stderr)
    return frozen,expected,expected_stdout,expected_stderr

def run():
    global PHASE,PROOF
    p=argparse.ArgumentParser(description=__doc__)
    for n in ("repository","emission-artifact","native-artifact","sha-artifact","evidence"):
        p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args()
    repo=a.repository.resolve(strict=True)
    proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and
        proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and not os.path.lexists(proof) and repo not in proof.parents,
        "different fresh independent Go-free Rust evidence context")
    nd=module(repo,"capture-treedb-page-native-baseline.py",NATIVE_HELPER_SHA)
    v=module(repo,"verify-treedb-retained-manifest-native-proof.py",V1_RETAINED_SHA)
    prior=module(repo,"qualify-treedb-page-meta-frozen-reader.py",META_QUALIFIER_SHA)
    resume=module(repo,"resume-treedb-page-meta-frozen-reader-rust.py",META_RESUME_SHA)
    author=module(repo,"verify-typed-ir.py",AUTHOR_SHA)
    cargo_source=module(repo,"restore-treedb-meta-sha256-cargo-custody.py",CARGO_HELPER_SHA)
    proof.mkdir(mode=0o700)
    PROOF=proof
    generated,snapshot,links=restore_generated(nd,a.emission_artifact,proof)
    frozen,frozen_snapshot,expected_stdout,expected_stderr=restore_frozen(nd,v,repo,a.native_artifact,proof)
    req(not Path(str(v.ORIGINAL_ROOT)).exists() and not Path(str(v.HISTORICAL_ROOT)).exists(),
        "original Go source or historical native application was unexpectedly materialized")
    custody=cargo_source.restore_sha256_cargo_custody(a.sha_artifact,proof/"locked-sha-source")
    PHASE="actual_go_free_rust_toolchain_identity"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    tool_env={"PATH":os.environ["PATH"],"HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(nd.command(proof,"rustc-path",[rustup,"which","rustc"],proof,tool_env)[0].decode().strip()).resolve(strict=True)
    cargo=Path(nd.command(proof,"cargo-path",[rustup,"which","cargo"],proof,tool_env)[0].decode().strip()).resolve(strict=True)
    rust_tools,empty_path,cargo_home,tmp=(proof/"rust-tools",proof/"empty-path",proof/"cargo-home",proof/"rust-tmp")
    for d in (rust_tools,empty_path,cargo_home,tmp):d.mkdir()
    paths={}
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld"):
        p=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        resolved=p.resolve(strict=True)
        req(resolved.is_file() and os.access(resolved,os.X_OK),"missing physical Rust build tool:"+name)
        (rust_tools/name).symlink_to(resolved)
        paths[name]=str(resolved)
    vendor=custody["vendor"]
    config='[source.crates-io]\nreplace-with = "exact-locked-vendor"\n[source.exact-locked-vendor]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    nd.emit(cargo_home/"config.toml",config.encode())
    target=proof/"target"
    clean={"PATH":str(rust_tools),"HOME":str(cargo_home),"CARGO_HOME":str(cargo_home),
        "TMPDIR":str(tmp),"RUSTC":str(rust),"LC_ALL":"C","TZ":"UTC","CARGO_NET_OFFLINE":"true",
        "RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(target)}
    clean_run=dict(clean,PATH=str(empty_path))
    req(not shutil.which("go",path=clean["PATH"]) and not shutil.which("go",path=clean_run["PATH"]),
        "different Go-free build/run isolated PATH")
    physical={name:nd.record(p) for name,p in (("rustc",rust),("cargo",cargo))}
    retained_tool=custody["source"]["toolchain"]
    for name in ("rustc","cargo"):
        req((physical[name]["bytes"],physical[name]["sha256"])==resume.TOOL_BINARY_PINS[name]
            ==(retained_tool[name]["bytes"],retained_tool[name]["sha256"]),
            "different exact actual Rust physical binary:"+name)
    rust_ver,rust_err=nd.command(proof,"rustc-version",[rust,"--version","--verbose"],proof,clean)
    cargo_ver,cargo_err=nd.command(proof,"cargo-version",[cargo,"--version","--verbose"],proof,clean)
    old_rust=nd.raw(custody["root"]/"logs/rustc-version.stdout",digest=retained_tool["rustc_version_sha256"])
    old_cargo=nd.raw(custody["root"]/"logs/cargo-version.stdout",digest=retained_tool["cargo_version_sha256"])
    stable_old,display_old=resume.cargo_identity(old_cargo)
    stable_now,display_now=resume.cargo_identity(cargo_ver)
    req(not rust_err and not cargo_err and rust_ver==old_rust and stable_now==stable_old,
        "different exact retained actual Rust version")
    nd.emit_json(proof/"RUST-TOOL-CUSTODY.json",{"physical":physical,"tool_paths":paths,
        "build_env":clean,"run_env":clean_run,"rustc_version_sha256":sha(rust_ver),
        "cargo_stable_identity_sha256":sha(stable_now),"cargo_os_prior":display_old.decode(),
        "cargo_os_current":display_now.decode(),"go_on_path":False})
    PHASE="actual_go_free_rust_offline_locked_metadata"
    metadata,err=nd.command(proof,"generated-cargo-metadata",[cargo,"metadata","--offline","--locked",
       "--format-version","1","--filter-platform",prior.TARGET,"--manifest-path",generated/"Cargo.toml"],generated,clean)
    req(not err and nd.census(generated)==snapshot,"different immutable generated crate during metadata")
    resolution=cargo_source.verify_generated_metadata(metadata,generated,custody)
    nd.emit_json(proof/"GENERATED-LOCKED-TARGET.json",resolution)
    selected={name:pin["sha256"] for name,pin in snapshot.items()}
    outputs={}
    for mode in ("debug","release"):
        PHASE="actual_go_free_rust_"+mode
        req(nd.census(generated)==snapshot and nd.census(frozen)==frozen_snapshot,
            "different immutable emitted source/frozen inputs before Rust build")
        args=[cargo,"build","--locked","--offline","--target",prior.TARGET,"--target-dir",target,"--message-format=json"]
        if mode=="release":args.append("--release")
        log,_=nd.command(proof,mode+"-build",args,generated,clean,timeout=600,silent=False)
        exe=target/prior.TARGET/mode/"go2rust-output"
        dep=exe.with_suffix(".d")
        raw_dep=nd.raw(dep)
        actual_paths,dependencies=prior.exact_meta_prerequisites(nd,author,raw_dep,dep,exe,
            generated,selected,custody,resolution,target,mode,log,proof)
        req({generated/rel(name) for name in links}.issubset(actual_paths),
            "missing independently reviewed exact linked generated/hand/runtime Rust source")
        nd.emit(proof/(mode+"-sources.d"),raw_dep)
        nd.emit_json(proof/(mode+"-actual-source-prerequisites.json"),dependencies)
        exe_pin=nd.record(exe)
        stdout,stderr=nd.command(proof,mode+"-run",[exe],frozen,clean_run,timeout=60,silent=False)
        req((stdout,stderr)==(expected_stdout,expected_stderr) and nd.record(exe)==exe_pin
            and nd.census(generated)==snapshot and nd.census(frozen)==frozen_snapshot,
            "Go-free Rust result differs from retained exact original native V1 transcript or input changed")
        nd.emit(proof/(mode+"-go2rust-output"),nd.raw(exe))
        outputs[mode]={"binary":exe_pin,"status":0,"stdout_sha256":sha(stdout),
            "stderr_sha256":sha(stderr),"linked_sources":len(actual_paths)}
    req(cargo_source.verify_generated_metadata(metadata,generated,custody)==resolution
        and nd.census(generated)==snapshot and nd.census(frozen)==frozen_snapshot
        and not Path(str(v.ORIGINAL_ROOT)).exists() and not Path(str(v.HISTORICAL_ROOT)).exists(),
        "different final exact offline source/frozen custody")
    nd.emit_json(proof/"RESULT.json",{"schema":"treedb-original597-v1-go-free-rust-positive/v1",
        "status":"PASS","emission_archive_sha256":EMISSION_ARCHIVE[1],
        "runtime_manifest_sha256":RUNTIME_MANIFEST_SHA,"native_archive_sha256":v.ARTIFACT_SHA,
        "actual_native_stdout_sha256":sha(expected_stdout),"actual_native_stderr_sha256":sha(expected_stderr),
        "candidate_manifest_observations":2,"rust":outputs,"native_or_go_compiler_reexecution":False,
        "new_rust_source_acquisition":False,"go_on_rust_path":False,"database_open":False,
        "complete_597_key_reader_claim":False})

if __name__=="__main__":
    try:
        run()
    except (OSError,ValueError,TypeError,KeyError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        if PROOF is not None:
            with (PROOF/"STOP.json").open("x",encoding="utf-8") as out:
                json.dump({"schema":"treedb-original597-v1-go-free-rust-stop/v1",
                    "phase":PHASE,"reason":str(exc),"native_or_go_compiler_reexecution":False,
                    "new_rust_source_acquisition":False},out,sort_keys=True)
                out.write("\n")
        print("STOP: "+str(exc),file=sys.stderr)
        raise SystemExit(1)
