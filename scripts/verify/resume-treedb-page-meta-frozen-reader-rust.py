#!/usr/bin/env python3
"""Resume only Rust qualification of the exact actual #864 Meta emission.

The first normal run completed both identical real typed-IR translations
and every source/operation/startup/observer check, then stopped before
Cargo metadata on a nonsemantic verbose Cargo OS display line. The
immutable emitted crate and original four input archives are retained.
This path never restores Go source/toolchain or builds/runs Go or the
original native reader/writer. It uses the same actual Rust check helpers.
"""
import argparse
import io
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import zipfile

OLD_HEAD = "c655b433f46832418909342f787797991f9872ea"
OLD_TREE = "3bebb1d23de420079a130d1d46888af571909fc4"
OLD_COMPILER_TREE = "d0acc65add6d613fc317ac4fb9ee656962a8a7fc"
OLD_PROOF = (22437492, "dcf858fd4e4eec765658cf4a1e6376751e171644addccb1d075a5e74fc70cefa")
INPUT_WRAPPER = (114264488, "3ab8e0966bbac9ea08b78327d02646fba4f5d68400a0428d50beb82e645b72b4")
LEDGER_SHA = "38773e49eaa781fbf289ce825b23717736a446f7d04e01571a9fe70a97c0d55e"
OLD_DRIVER_SHA = "86cd66a57d9b659eac05d2205c30d821486b89c87fe92ec58237c9c8d1e667dc"
OLD_COMPILER = (37513163, "cb0412681aea07db470a9d0fddd26fa243fc9a5bd78211524f068da08dbecbd0")
FINAL_MANIFEST_SHA = "f969af639ff56c14228a071029a9415d71bfa91aa4ef83c49a9321e55b948498"
FINAL_SIDECAR_SHA = "9b696a3c6fe73f1f587f5cf7aa5a5cb6bc9db57fa65056a0d46934a227bcd8c9"
IMMUTABLE_ROOT = "3e83aab45baa50e0579ab73ad1d2e969fb1bc6df83b90423f2a674bf3a9293f5"
NATIVE_MEMBER = "retained-treedb-page-meta-native-proof.zip"
SHA_MEMBER = "retained-treedb-meta-locked-sha-sources.zip"
WRAPPER_PINS = {
    "retained-treedb-page-native-input.zip": (89017249, "a8a51576fb2b7d9991801fb9d03103ec2cf2663c3d79b595ef449c0125a7f7e1"),
    NATIVE_MEMBER: (18342110, "4855aa394ca68c9563636ce9a45ddc8cea81d6c432a4fab4485d873b2d1f4f1e"),
    "retained-treedb-page-candidate-inventory.zip": (4646125, "9131d3b92e3ef80fce0997e0d380bf593dda6c37577ee8577d954308aa65ecae"),
    SHA_MEMBER: (2258282, "51a58da132c4f72c5c4a4e7357c91aab2e9b5bb4086ceb718aad4855abe94918"),
}
TOOL_BINARY_PINS = {
    "cargo": (40754960, "6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f"),
    "rustc": (656984, "bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"),
}
_PHASE, _PROOF = "prerequisite", None


def req(ok, reason):
    if not ok:
        raise ValueError(reason)


def sha(raw):
    import hashlib
    return hashlib.sha256(raw).hexdigest()


def load_exact(path, digest, name):
    import types
    req(path.is_absolute() and path.resolve(strict=True) == path
        and stat.S_ISREG(path.lstat().st_mode), "noncanonical exact qualification helper")
    raw = path.read_bytes()
    req(sha(raw) == digest, "different exact qualification helper: " + str(path))
    obj = types.ModuleType(name)
    obj.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), obj.__dict__)
    return obj


def archive_roster(nd, z, count, expanded_limit):
    entries={}
    size=0
    for info in z.infolist():
        name=info.filename
        nd.rel(name)
        req(name not in entries and not info.is_dir() and not info.flag_bits & 1
            and stat.S_IFMT(info.external_attr >> 16) in (0, stat.S_IFREG)
            and 0<=info.file_size<=nd.LIMIT, "different exact regular prior member")
        entries[name]=info
        size+=info.file_size
        req(size<=expanded_limit,"different prior expanded archive bound")
    req(len(entries)==count,"different exact prior member roster size")
    return entries


def take(z, entries, name, size, digest):
    req(name in entries and entries[name].file_size==size,"different exact prior member size: "+name)
    raw=z.read(entries[name])
    req(len(raw)==size and sha(raw)==digest,"different exact prior member bytes: "+name)
    return raw


def restore_emitted(nd, manual, old_proof_path, ledger_path, proof, native):
    ledger=nd.object_json(nd.raw(ledger_path,21544,LEDGER_SHA))
    req(len(ledger)==150,"different independent actual prior source ledger")
    archive=nd.raw(old_proof_path,*OLD_PROOF)
    saved={}
    with zipfile.ZipFile(io.BytesIO(archive)) as z:
        entries=archive_roster(nd,z,150,56906217)
        req(set(entries)==set(ledger) and sum(e.file_size for e in entries.values())==56906217,
            "different exact previous full emitted artifact member census")
        for name,pin in ledger.items():
            raw=take(z,entries,name,pin["bytes"],pin["sha256"])
            if name=="go2rust":
                req((len(raw),sha(raw))==OLD_COMPILER,"different actual prior assembler binary")
                continue # never restore a Go translator executable
            if name.startswith(("generated/","repeat/")) or name in {
                "GENERATED-SNAPSHOT.json","actual-selected-site-action-owners.json","ACTUAL-OBSERVER-CENSUS.json",
                "FINAL-DEPENDENCY-CAPSULE-MANIFEST.json","pre-emission-source-manifest.json",
                "STOP.json","prior-native-meta-baseline.json","prior-native-meta-transcript-proof.json",
                "LICENSE-TreeDB","locked-sha-source/SHA256-LOCKED-SOURCES.json",
                "locked-sha-source/SHA256-LOCKED-TARGET.json","cargo-version.stdout"
            } or name.endswith((".status.json",".request.json",".stdout",".stderr")) and name.startswith(
                ("compiler-build","actual-meta-rejoin","translate-","pre-emission-census","rustc-version","cargo-version")):
                saved[name]=raw
    req(nd.raw(old_proof_path,*OLD_PROOF)==archive,"actual prior emitted archive changed")
    selected=nd.object_json(saved["GENERATED-SNAPSHOT.json"])
    gen={k.removeprefix("generated/"):v for k,v in saved.items() if k.startswith("generated/")}
    repeat={k.removeprefix("repeat/"):v for k,v in saved.items() if k.startswith("repeat/")}
    req(len(gen)==len(repeat)==len(selected)==47 and gen==repeat
        and {k:sha(v) for k,v in gen.items()}==selected,
        "different actual repeated previously emitted crate")
    req(nd.object_json(saved["STOP.json"])=={"native_reader_reexecution":False,"native_writer_reexecution":False,
        "phase":"actual_go_free_rust_offline_locked_metadata","reason":"different actual retained Rust toolchain binary/version",
        "schema":"treedb-original597-meta-go-free-rust/stop-v1"},"different actual original STOP")
    for tag,exit_code in (("compiler-build",0),("actual-meta-rejoin-go-env",0),("actual-meta-rejoin-go-list",0),
                          ("pre-emission-census",2),("translate-1",0),("translate-2",0)):
        row=nd.object_json(saved[tag+".status.json"])
        req(row=={"exit":exit_code,"stdout_sha256":sha(saved[tag+".stdout"]),"stderr_sha256":sha(saved[tag+".stderr"])},
            "different actual prior compiler/source process: "+tag)
    req(saved["translate-1.stdout"]==saved["translate-2.stdout"]==b"typed-ir: generated 12 Go source counterparts\n"
        and not saved["translate-1.stderr"] and not saved["translate-2.stderr"]
        and not saved["pre-emission-census.stdout"]
        and sha(saved["FINAL-DEPENDENCY-CAPSULE-MANIFEST.json"])==FINAL_MANIFEST_SHA
        and sha(gen["go2rust-dependency-capsules.json"])==FINAL_SIDECAR_SHA,
        "different actual previous source/emission proof")
    preflight=nd.object_json(saved["pre-emission-census.stderr"])
    observed=nd.object_json(saved["ACTUAL-OBSERVER-CENSUS.json"])
    marker="GO2RUST_DEPENDENCY_CAPSULE_OBSERVER_CENSUS:"
    req(preflight["code"]=="typed-ir-unsupported" and preflight["detail"].startswith(marker)
        and nd.object_json(preflight["detail"][len(marker):].encode())==observed
        and observed["manifest_sha256"]==sha(saved["pre-emission-source-manifest.json"])
        and observed["source_sha256"]==native.SOURCE_SHA and observed["native_binary_sha256"]==native.BINARY_SHA,
        "different actual prior fail-closed observer census")
    sidecar=nd.object_json(gen["go2rust-dependency-capsules.json"])
    common=nd.object_json(gen["go2rust-typed-ir.json"])
    counts=nd.object_json(saved["actual-selected-site-action-owners.json"])
    req(sidecar["schema"]=="go2rust-dependency-capsules/receipt-v2"
        and sidecar["manifest_sha256"]==FINAL_MANIFEST_SHA
        and sidecar["native_binary_sha256"]==native.BINARY_SHA and sidecar["native_receipt_sha256"]==native.NATIVE_SHA
        and sidecar["source_snapshot_sha256"]==native.SOURCE_SHA and sidecar["immutable_root_startup_sha256"]==IMMUTABLE_ROOT
        and len(sidecar["owners"])==98 and len(sidecar["effects"])==3296
        and len(sidecar["actual_linked_task_order"])==34 and len(sidecar["source_only"])==3253
        and [{k:r[k] for k in ("role","observed_packages")} for r in sidecar["provider_observers"]]==observed["roles"]
        and common==counts["typed_ir"] and common["backend"]=="typed-ir" and not common["legacy_fallback"]
        and (common["files"],common["functions"],common["blocks"],common["operations"])==(12,27,237,1535)
        and counts["source_counterparts"]==12 and counts["manual_bodies"]==counts["manual_initializers"]==1
        and counts["omitted_unreached_declarations"]==4,
        "different actual prior measured typed-source/operation/owner proof")
    for row in sidecar["emitted_operation_sites"]:
        body=gen[row["rust_file"]]
        start,end=row["rust_start"],row["rust_end"]
        req(0<=start<end<=len(body) and sha(body[start:end])==row["rust_sha256"],
            "different actual prior physical operation emission")
    req(len(sidecar["emitted_operation_sites"])==counts["actual_operation_sites"]==114
        and len(sidecar["represented_startup_actions"])==10
        and sidecar["represented_startup_actions"]==counts["represented_startup_actions"],
        "different actual prior physical operation/startup action census")
    root=gen[sidecar["root_rust"]]
    start=root.index(b"fn main() {\n")+len(b"fn main() {\n")
    for row in sidecar["represented_startup_actions"]:
        end=row["rust_end"]
        req(row["rust_start"]==start and start<end<=len(root) and sha(root[start:end])==row["rust_sha256"],
            "different actual prior contiguous startup emission")
        start=end
    for row in sidecar["cargo_assets"]+sidecar["runtime_assets"]+sidecar["licenses"]:
        body=gen[row["path"]]
        req(len(body)==row["bytes"] and sha(body)==row["sha256"],"different actual prior asset")
    required=counts["required_linked_rust_sources"]
    req(required==sorted(set(required)) and len(required)==23 and set(required)<=set(gen),"different actual prior required Rust source roster")
    generated=proof/"generated"
    for name,raw in sorted(gen.items()):
        nd.emit(generated/nd.rel(name),raw)
    req(manual.generated_snapshot(generated)==selected,"different actual restored generated crate")
    for name,raw in saved.items():
        if not name.startswith(("generated/","repeat/")):
            nd.emit(proof/"prior-emission"/nd.rel(name),raw)
    nd.emit(proof/"PRIOR-STOP.json",saved["STOP.json"])
    nd.emit_json(proof/"PRIOR-ACTUAL-META-EMISSION.json",{
        "head":OLD_HEAD,"tree":OLD_TREE,"compiler_tree":OLD_COMPILER_TREE,
        "prior_proof_artifact_id":17793672284,"prior_proof_sha256":OLD_PROOF[1],
        "actual_assembler":{"bytes":OLD_COMPILER[0],"sha256":OLD_COMPILER[1]},
        "prior_generated_files":47,"prior_repeated_generated_source_byte_identical":True,
        "prior_native_binary_sha256":native.BINARY_SHA,"prior_native_source_sha256":native.SOURCE_SHA,
        "prior_final_manifest_sha256":FINAL_MANIFEST_SHA,"prior_final_sidecar_sha256":FINAL_SIDECAR_SHA,
        "prior_metadata_build_stop":True,"actual_previous_typed_ir":common,
        "required_linked_rust_sources":required})
    return generated,selected,required,saved


def restore_frozen_oracle(nd, checker, native, wrapper_path, proof, saved):
    raw=nd.raw(wrapper_path,*INPUT_WRAPPER)
    inputs={}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        entries=archive_roster(nd,z,4,sum(x[0] for x in WRAPPER_PINS.values()))
        req(set(entries)==set(WRAPPER_PINS),"different exact previous input wrapper members")
        for name,pin in WRAPPER_PINS.items():
            nested=take(z,entries,name,*pin)
            # Do not restore or write the original Go inputs or candidate archive.
            if name in (NATIVE_MEMBER,SHA_MEMBER):inputs[name]=nested
    req(nd.raw(wrapper_path,*INPUT_WRAPPER)==raw,"different actual prior input wrapper changed")
    expected={}
    with zipfile.ZipFile(io.BytesIO(inputs[NATIVE_MEMBER])) as z:
        entries=archive_roster(nd,z,native.ARTIFACT_MEMBERS,128*1024*1024)
        content={name for name in entries if name.startswith("native-selected-content/")}
        req(set(entries)-content==set(native.PINS) and len(content)==native.CONTENT_COUNT,
            "different exact original native Meta physical member census")
        selected=("freeze/META-INPUT-FREEZE.json","freeze/meta-slot-0.bin","freeze/meta-slot-1.bin",
                  "freeze/prior-frozen-original-597.json","reader-proof/native-artifact.json",
                  "reader-proof/source.json","reader-proof/linked-native-init.stdout",
                  "reader-proof/process.stdout","reader-proof/process.stderr","reader-proof/process.status.json",
                  "reader-proof/native-reference.stdout","reader-proof/native-reference.stderr",
                  "META-NATIVE-BASELINE.json","META-NATIVE-TRANSCRIPT-PROOF.json")
        for name in selected:
            expected[name]=take(z,entries,name,*native.PINS[name])
        # Authenticate the original executable, never recreate a file for it.
        native_bytes=take(z,entries,"reader-proof/native.bin",*native.PINS["reader-proof/native.bin"])
        req(sha(native_bytes)==native.BINARY_SHA,"different actual prior native decoder binary")
    req(expected["META-NATIVE-BASELINE.json"]==saved["prior-native-meta-baseline.json"]
        and expected["META-NATIVE-TRANSCRIPT-PROOF.json"]==saved["prior-native-meta-transcript-proof.json"],
        "different prior same original native Meta evidence")
    if "reader-proof/source.json" not in expected:raise ValueError("missing prior selected source metadata")
    req(sha(expected["reader-proof/source.json"])==native.SOURCE_SHA
        and sha(expected["reader-proof/native-artifact.json"])==native.NATIVE_SHA
        and sha(expected["reader-proof/linked-native-init.stdout"])==native.LINKED_SHA
        and sha(expected["freeze/META-INPUT-FREEZE.json"])==native.FREEZE_SHA,
        "different actual prior selected source/linked/slot receipt")
    stdout,stderr=expected["reader-proof/process.stdout"],expected["reader-proof/process.stderr"]
    req(not stdout and expected["reader-proof/native-reference.stdout"]==stdout
        and len(stderr)==2703 and sha(stderr)==native.STDERR_SHA
        and expected["reader-proof/native-reference.stderr"]==stderr
        and nd.object_json(expected["reader-proof/process.status.json"])==
            {"exit":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr)},
        "different actual prior native Meta process streams")
    slot0,slot1=expected["freeze/meta-slot-0.bin"],expected["freeze/meta-slot-1.bin"]
    req(nd.object_json(expected["META-NATIVE-TRANSCRIPT-PROOF.json"])==checker.verify(slot0,slot1,stderr),
        "different independent actual frozen slot reference")
    for name in ("freeze/META-INPUT-FREEZE.json","freeze/meta-slot-0.bin","freeze/meta-slot-1.bin",
                 "reader-proof/native-artifact.json","reader-proof/process.stdout","reader-proof/process.stderr",
                 "reader-proof/process.status.json"):
        nd.emit(proof/"prior-native"/nd.rel(name),expected[name])
    sha_archive=proof/"retained-sha-source.zip"
    nd.emit(sha_archive,inputs[SHA_MEMBER])
    return stdout,stderr,slot0,slot1,sha_archive


def cargo_identity(raw):
    # Cargo's final OS display line is host presentation, not a
    # compiler identity. The previous actual clean PATH could not
    # discover that display's bitness/distro label. Rebind every other
    # exact verbose line and the separately checked binary SHA.
    lines=raw.splitlines(keepends=True)
    req(len(lines)>1 and all(line.endswith(b"\n") for line in lines)
        and lines[-1].startswith(b"os: ") and sum(line.startswith(b"os: ") for line in lines)==1,
        "different actual Cargo verbose format")
    return b"".join(lines[:-1]),lines[-1]


def main():
    global _PHASE,_PROOF
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("prior-proof","input-wrapper","repository","evidence"):
        parser.add_argument("--"+name,required=True,type=Path)
    a=parser.parse_args()
    req(sys.platform=="linux" and os.uname().machine=="x86_64","different pinned qualification host")
    repo=a.repository.resolve(strict=True)
    tools=repo/"scripts/verify"
    prior=load_exact(tools/"qualify-treedb-page-meta-frozen-reader.py",OLD_DRIVER_SHA,"prior_actual_meta_qualification")
    nd=load_exact(tools/"capture-treedb-page-native-baseline.py","9055b1fe33318a1a13c77983fb6ba42a3d21cd2f327b66350f5c8b19f436b42b","prior_generic_receipt_helpers")
    author=load_exact(tools/"verify-typed-ir.py","c180e17f14c490b04f05a046d28a4eb37dbc87d0a67337f9bff963ddfdcb0396","prior_cargo_dep_parser")
    manual=load_exact(tools/"verify-typed-ir-manual.py","5c29dd5e44b2e467990aee54d5a1661ac40d77f0a5d22eea0647a57a1fd071bf","prior_generated_snapshot")
    checker=load_exact(tools/"verify-treedb-page-meta-native-transcript.py",prior.CHECKER_SHA,"prior_meta_checker")
    native=load_exact(tools/"restore-treedb-page-meta-native-baseline.py",prior.NATIVE_RESTORE_SHA,"prior_native_metadata_constants")
    cargo_source=load_exact(tools/"restore-treedb-meta-sha256-cargo-custody.py",prior.CARGO_RESTORE_SHA,"prior_actual_sha_sources")
    proof=a.evidence
    req(proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and not os.path.lexists(proof) and not os.path.lexists(native.WORK),
        "different canonical fresh Rust-only qualification roots")
    proof.mkdir(mode=0o700)
    _PROOF=proof
    _PHASE="authenticate_actual_previous_generated_output_and_native_oracle"
    ledger=repo/"testdata/typed_ir/treedb_page_meta_native/proof/actual-864-emitted-physical-members.json"
    generated,selected,required,saved=restore_emitted(nd,manual,a.prior_proof,ledger,proof,native)
    expected_stdout,expected_stderr,slot0,slot1,sha_archive=restore_frozen_oracle(nd,checker,native,a.input_wrapper,proof,saved)
    cargo_custody=cargo_source.restore_sha256_cargo_custody(sha_archive,proof/"locked-sha-source")
    req(nd.raw(cargo_custody["root"]/"SHA256-LOCKED-SOURCES.json")==saved["locked-sha-source/SHA256-LOCKED-SOURCES.json"]
        and nd.raw(cargo_custody["root"]/"SHA256-LOCKED-TARGET.json")==saved["locked-sha-source/SHA256-LOCKED-TARGET.json"],
        "different exact previous generated Rust dependency custody")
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
        and not os.path.lexists(native.WORK),"Go-free actual Rust-only qualification has original Go path or executable")
    physical={name:nd.record(path) for name,path in (("rustc",rust),("cargo",cargo))}
    nd.emit_json(proof/"ACTUAL-RUST-TOOL-BINARIES.json",physical)
    tool=cargo_custody["source"]["toolchain"]
    for name in ("rustc","cargo"):
        req((physical[name]["bytes"],physical[name]["sha256"])==TOOL_BINARY_PINS[name]
            ==(tool[name]["bytes"],tool[name]["sha256"]),"different actual pinned Rust toolchain physical binary: "+name)
    rust_version,rust_stderr=nd.command(proof,"rustc-version",[rust,"--version","--verbose"],proof,clean)
    cargo_version,cargo_stderr=nd.command(proof,"cargo-version",[cargo,"--version","--verbose"],proof,clean)
    prior_rust=nd.raw(cargo_custody["root"]/"logs/rustc-version.stdout",digest=tool["rustc_version_sha256"])
    prior_cargo=nd.raw(cargo_custody["root"]/"logs/cargo-version.stdout",digest=tool["cargo_version_sha256"])
    stable_before,display_before=cargo_identity(prior_cargo)
    stable_now,display_now=cargo_identity(cargo_version)
    req(not rust_stderr and not cargo_stderr and rust_version==prior_rust and stable_now==stable_before,
        "different actual stable pinned Rust toolchain version identity")
    nd.emit_json(proof/"RUST-TOOL-CUSTODY.json",{"physical":physical,"tool_paths":tool_paths,
            "build_env":clean,"run_env":clean_run,"rustc_verbose_sha256":sha(rust_version),
            "cargo_verbose_sha256":sha(cargo_version),"prior_cargo_verbose_sha256":sha(prior_cargo),
            "cargo_stable_identity_sha256":sha(stable_now),"previous_cargo_os_display":display_before.decode().rstrip("\n"),
            "actual_cargo_os_display":display_now.decode().rstrip("\n"),
            "go_on_rust_path":False,"original_go_source_and_toolchain_restored":False})
    _PHASE="actual_go_free_rust_offline_locked_metadata"
    raw_meta,meta_stderr=nd.command(proof,"generated-cargo-metadata",[cargo,"metadata","--offline","--locked",
        "--format-version","1","--filter-platform",prior.TARGET,"--manifest-path",generated/"Cargo.toml"],generated,clean)
    req(meta_stderr==b"" and manual.generated_snapshot(generated)==selected,"different immutable generated crate or Cargo metadata stderr")
    resolution=cargo_source.verify_generated_metadata(raw_meta,generated,cargo_custody)
    nd.emit_json(proof/"GENERATED-LOCKED-TARGET.json",resolution)
    _PHASE="actual_go_free_rust_debug_release"
    outputs={}
    for mode in ("debug","release"):
        req(manual.generated_snapshot(generated)==selected,"different actual restored generated source before Rust build")
        args=[cargo,"build","--locked","--offline","--target",prior.TARGET,"--target-dir",rust_target,"--message-format=json"]
        if mode=="release":args.append("--release")
        build_log,_=nd.command(proof,mode+"-build",args,generated,clean,timeout=600,silent=False)
        exe,dep=rust_target/prior.TARGET/mode/"go2rust-output",rust_target/prior.TARGET/mode/"go2rust-output.d"
        raw_dep=nd.raw(dep)
        actual_paths,dependencies=prior.exact_meta_prerequisites(nd,author,raw_dep,dep,exe,generated,selected,
            cargo_custody,resolution,rust_target,mode,build_log,proof)
        req({generated/rel for rel in required}.issubset(actual_paths),
            "missing actual linked original counterpart or explicit native value/manual Rust implementation")
        nd.emit(proof/(mode+"-sources.d"),raw_dep)
        nd.emit_json(proof/(mode+"-actual-source-prerequisites.json"),dependencies)
        exe_pin=nd.record(exe)
        stdout,stderr=nd.command(proof,mode+"-run",[exe],empty_path,clean_run,timeout=30,silent=False)
        req((stdout,stderr)==(expected_stdout,expected_stderr)
            and checker.verify(slot0,slot1,stderr)==checker.verify(slot0,slot1,expected_stderr)
            and nd.record(exe)==exe_pin and manual.generated_snapshot(generated)==selected,
            "Go-free Rust Meta output/source differs from exact prior native reference")
        nd.emit(proof/(mode+"-go2rust-output"),nd.raw(exe))
        outputs[mode]={"binary":exe_pin,"status":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),
                       "prerequisites":len(actual_paths)}
    req(manual.generated_snapshot(generated)==selected and not os.path.lexists(native.WORK)
        and cargo_source.verify_generated_metadata(raw_meta,generated,cargo_custody)==resolution,
        "different final original Meta input/source or immutable locked vendor custody")
    nd.emit_json(proof/"RESULT.json",{
        "schema":"treedb-original597-meta-go-free-rust-positive/v1","status":"PASS",
        "resumed_previous_actual_emission":True,"previous_proof_artifact_id":17793672284,
        "previous_proof_sha256":OLD_PROOF[1],"previous_input_wrapper_artifact_id":17793946910,
        "previous_input_wrapper_sha256":INPUT_WRAPPER[1],"original_compiler_sha256":OLD_COMPILER[1],
        "native_binary_sha256":native.BINARY_SHA,"native_receipt_sha256":native.NATIVE_SHA,
        "frozen_input_sha256":native.FREEZE_SHA,"native_reader_reexecution":False,"native_writer_reexecution":False,
        "source_snapshot_sha256":native.SOURCE_SHA,"native_source_rows":98,"final_manifest_sha256":FINAL_MANIFEST_SHA,
        "capsule_receipt_sha256":FINAL_SIDECAR_SHA,"rust_source_sha256":cargo_custody["source_sha256"],
        "rust_target_sha256":cargo_custody["target_sha256"],"original_go_source_counterparts":12,
        "ordinary_native_expected_bytes_equal":True,"prior_repeated_generated_source_byte_identical":True,
        "prior_generated_source_byte_identical":True,"rust":outputs,"go_on_rust_path":False,
        "original_go_source_restored":False,"go_translation_reexecuted":False,
        "database_execution":False,"node_traversal":False,"selected_root_claim":False,"new_source_acquisition":False})


if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        result={"schema":"treedb-original597-meta-go-free-rust-resume/stop-v1","phase":_PHASE,"reason":str(exc),
                "native_reader_reexecution":False,"native_writer_reexecution":False,"go_translation_reexecuted":False}
        if _PROOF is not None:
            with (_PROOF/"STOP.json").open("x",encoding="utf-8") as file:
                json.dump(result,file,sort_keys=True)
                file.write("\n")
        print(json.dumps(result,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
