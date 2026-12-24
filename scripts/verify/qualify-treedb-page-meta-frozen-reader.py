#!/usr/bin/env python3
"""Actual frozen original TreeDB Meta conversion, Go-free debug/release.

Only previously retained exact Go/source/candidate/native/SHA artifacts.
No Go writer, native Meta oracle, metadata ELF tool, or database is run.
The old page comparator supplies independent source/observer/action checks;
the Meta command has its own same-binary evidence and explicit policy.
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
import types
import zipfile

SOURCE_ARTIFACT = (89017249, "a8a51576fb2b7d9991801fb9d03103ec2cf2663c3d79b595ef449c0125a7f7e1")
SHA_ARTIFACT = (2258282, "51a58da132c4f72c5c4a4e7357c91aab2e9b5bb4086ceb718aad4855abe94918")
NATIVE_RESTORE_SHA = "b1fb9fb127dbb2e224e06675b89ee64ef96d3ab2075c6cf3c955ada9d36192e3"
WIRE_VERIFIER_SHA = "fdc382b901f9583cd370e69bb701af59429a6e60fa3f89fe0e05fbb764c6a779"
META_POLICY_SHA = "eaf5fd08315019fbe8bf8b06681889935e6976acc8591ccc748f9c76aa735c38"
DELTA_INDEX_SHA = "523e1d05de13c56e59e90be9f55754e60903db0f8603fdd1df109b04f98307e1"
OBSERVER_SCOPE_SHA = "183b707aa237c551b26874b32696b188aaf288e55ce5a28d58c5d69fba8c4cb1"
CHECKER_SHA = "d387b504be2be0556408f84f3c0798106cd05233cb42c301b19f39edc862599a"
CARGO_RESTORE_SHA = "77bb3db42310e66ae007424f5d4bf0cf6fd90ff714d3d9789492070a69328619"
CARGO_PAIR = {"Cargo.toml": "45596ebde39f5dab77f1db775bdb3bf1eaa1f8082e93d4eb1f95a6846ca447a0",
              "Cargo.lock": "6abccc9c6f2d991e7c6923c1e10133734626f02e5beb427711d53a9c9705d198"}
TARGET = "x86_64-unknown-linux-gnu"
HAND_INPUTS = {
    "page-local-adapters.json": (1950, "86e6a67f457b422ce0a5a89d2baa95e434c3b1ddf66a30d19089905d12e8ba6f"),
    "page_decode_header.rs": (575, "97826f7df139e465b5e4eef57d77125a03f02fe19e05ffa39e7a0343175d043d"),
    "page_target_endian.rs": (94, "475af27c635b747b6b04a8558ba8e37b1848cefaefebac5f8779ade9eeb96706"),
}
_PHASE, _PROOF = "prerequisite", None


def req(ok, message):
    if not ok:
        raise ValueError(message)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def load_exact(path, digest, name):
    req(path.is_absolute() and path.resolve(strict=True) == path
        and stat.S_ISREG(path.lstat().st_mode), "noncanonical exact qualification helper")
    raw = path.read_bytes()
    req(sha(raw) == digest, "different exact qualification helper: " + str(path))
    obj = types.ModuleType(name)
    obj.__file__ = str(path)
    exec(compile(raw, str(path), "exec"), obj.__dict__)
    return obj


def actual_cargo_build(nd, raw, generated, vendor, resolution, rust_target, executable):
    """Bind actual Cargo build messages to the authenticated active graph.

    The graph is the already measured target metadata, not a name inferred
    from a dependency filename. A build output directory is evidence only
    from an actual active package's proved original custom-build target.
    """
    active = resolution["features"]
    by_id = {row["id"]: (name,row) for name,row in active.items()}
    req(len(by_id)==len(active)==10 and "libc" not in active, "different actual Cargo active package universe")
    seen, artifacts, out_dirs, complete, root_count = set(), [], {}, [], 0
    for line in raw.splitlines():
        req(bool(line), "empty actual Cargo JSON build record")
        row = nd.object_json(line)
        reason = row.get("reason")
        if reason == "build-finished":
            req(row.get("success") is True, "actual Cargo build-finished refused")
            complete.append(row)
            continue
        req(not complete, "extra Cargo record after actual build-finished")
        if reason == "compiler-message":
            req(row.get("package_id") in by_id and row["message"].get("level") not in ("error","failure-note"),
                "unmapped or unsuccessful actual Cargo diagnostic")
            continue
        if reason == "compiler-artifact":
            identity = row["package_id"]
            req(identity in by_id, "actual Cargo built an unapproved package")
            name, owner = by_id[identity]
            target = row["target"]
            # The exact resolved target receipt intentionally records these four fields.
            # Cargo\'s full raw artifact (including edition) remains in the actual build log.
            keys = ("name","kind","crate_types","src_path")
            matches = [t for t in owner["targets"] if all(t.get(k)==target.get(k) for k in keys)]
            req(len(matches)==1 and matches[0]["physical_source_present"] is True,
                "actual Cargo artifact target not in measured source graph")
            source = Path(target["src_path"])
            expected_owner = generated if name=="go2rust-output" else vendor / (name+"-"+owner["version"])
            req(source.is_absolute() and expected_owner in source.parents
                and source.resolve(strict=True)==source and source.is_file() and not source.is_symlink(),
                "different actual Cargo artifact physical source target")
            req(set(row["features"]).issubset(owner["enabled_features"]), "unapproved actual Cargo artifact feature")
            seen.add(name)
            if name=="go2rust-output":
                req(row.get("executable")==str(executable) and target["kind"]==["bin"] and row["fresh"] is False,
                    "different actual generated root executable")
                root_count+=1
            artifacts.append({"package":name,"id":identity,"target":target,"features":row["features"],
                              "fresh":row["fresh"],"source_sha256":sha(nd.raw(source))})
            continue
        if reason == "build-script-executed":
            identity=row["package_id"]
            req(identity in by_id,"unknown actual Cargo build script owner")
            name,owner=by_id[identity]
            req(any("custom-build" in t["kind"] and t["physical_source_present"] is True for t in owner["targets"]),
                "actual Cargo build script lacks measured source target")
            directory=Path(row["out_dir"])
            req(directory.is_absolute() and rust_target in directory.parents
                and directory.resolve(strict=True)==directory and directory.is_dir() and not directory.is_symlink()
                and directory not in out_dirs,"different actual Cargo build-script output path")
            out_dirs[directory]=name
            continue
        raise ValueError("unexpected actual Cargo build message: "+str(reason))
    req(len(complete)==root_count==1 and seen==set(active), "different actual complete active Cargo build roster")
    req(any(r["package"]=="sha2" and "lib" in r["target"]["kind"] and r["fresh"] is False
            for r in artifacts),"missing actual selected SHA256 crate compilation")
    return artifacts,out_dirs


def exact_meta_prerequisites(nd,author,raw,dependency,executable,generated,selected,custody,
                             resolution,rust_target,mode,build_log,proof):
    vendor=custody["vendor"]
    artifacts,outputs=actual_cargo_build(nd,build_log,generated,vendor,resolution,rust_target,executable)
    observed=author.bound_dependency_sources(raw,dependency,executable,generated)
    _,_,rhs=raw.decode("utf-8")[:-1].partition(": ")
    active=resolution["features"]
    active_dirs={name+"-"+row["version"]:name for name,row in active.items() if name!="go2rust-output"}
    paths,rows=set(),[]
    for token in author.cargo_dependency_words(rhs):
        word=Path(token)
        path=word if word.is_absolute() else generated / word
        req(path.resolve(strict=True)==path and path.is_file() and not path.is_symlink() and path not in paths,
            "noncanonical/duplicate actual Cargo prerequisite")
        raw_source=nd.raw(path)
        digest=sha(raw_source)
        if path.is_relative_to(generated):
            rel=path.relative_to(generated).as_posix()
            req(selected.get(rel)==digest,"different actual generated source prerequisite")
            kind,owner="generated","go2rust-output"
        elif path.is_relative_to(vendor):
            rel=path.relative_to(vendor).as_posix()
            owner=active_dirs.get(Path(rel).parts[0])
            record=custody["source"]["vendor"].get(rel)
            req(owner is not None and record is not None
                and record["bytes"]==len(raw_source) and record["sha256"]==digest,
                "different actual locked active vendor source prerequisite")
            kind="locked_vendor"
        else:
            dirs=[d for d in outputs if path.is_relative_to(d)]
            req(len(dirs)==1,"unknown Cargo prerequisite outside generated/active locked source or actual build-script output")
            directory=dirs[0]
            owner=outputs[directory]
            rel=path.relative_to(rust_target).as_posix()
            kind="actual_build_script_output"
            dest=proof / (mode+"-build-script-content") / digest
            if dest.exists():req(nd.raw(dest)==raw_source,"different actual build-script output content")
            else:nd.emit(dest,raw_source)
        paths.add(path)
        rows.append({"token":token,"kind":kind,"owner":owner,"path":rel,"sha256":digest,"bytes":len(raw_source)})
    req(paths==observed,"different complete actual Cargo prerequisite census")
    return paths,{"dependency_sha256":sha(raw),"actual_build_json_sha256":sha(build_log),
                  "active_artifacts":artifacts,"files":rows,"build_script_outputs":{str(p):n for p,n in outputs.items()}}


def main():
    global _PHASE, _PROOF
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("source-artifact", "native-artifact", "candidate-artifact", "sha-artifact", "repository", "evidence"):
        parser.add_argument("--" + name, required=True, type=Path)
    a = parser.parse_args()
    req(sys.platform == "linux" and os.uname().machine == "x86_64", "different pinned qualification host")
    repo = a.repository.resolve(strict=True)
    tools = repo / "scripts/verify"
    wire = load_exact(tools / "qualify-treedb-page-frozen-reader.py", WIRE_VERIFIER_SHA, "page_shared_verifier")
    nd = load_exact(tools / "capture-treedb-page-native-baseline.py", wire.NATIVE_DRIVER_SHA, "page_native_helpers")
    collector = nd.module(tools / "capture-treedb-page-library-selection.py", nd.COLLECTOR_SHA, "meta_rejoin_collector")
    restore = nd.module(tools / "restore-treedb-page-retained-preseed.py", nd.RESTORE_SHA, "meta_rejoin_restore")
    freezer = nd.module(tools / "prepare-treedb-page-wire-input.py", nd.FREEZER_SHA, "meta_rejoin_freezer")
    author = load_exact(tools / "verify-typed-ir.py", wire.AUTHOR_SHA, "meta_independent_author")
    manual = load_exact(tools / "verify-typed-ir-manual.py", wire.MANUAL_VERIFIER_SHA, "meta_independent_manual")
    old_policy = load_exact(tools / "prepare-treedb-page-final-capsule-policy.py", wire.POLICY_HELPER_SHA, "page_explicit_policy")
    policy = load_exact(tools / "prepare-treedb-page-meta-capsule-policy.py", META_POLICY_SHA, "meta_explicit_policy")
    checker = load_exact(tools / "verify-treedb-page-meta-native-transcript.py", CHECKER_SHA, "meta_independent_transcript")
    native = load_exact(tools / "restore-treedb-page-meta-native-baseline.py", NATIVE_RESTORE_SHA, "meta_actual_native_restore")
    cargo_source = load_exact(tools / "restore-treedb-meta-sha256-cargo-custody.py", CARGO_RESTORE_SHA, "meta_actual_sha_sources")
    proof, work = a.evidence, native.WORK
    req(proof.is_absolute() and proof.parent.resolve(strict=True) == proof.parent
        and not os.path.lexists(proof) and not os.path.lexists(work), "different fresh precise qualification roots")
    proof.mkdir(mode=0o700)
    _PROOF = proof
    _PHASE = "exact_prior_native_and_locked_rust_source_restore"
    req(a.source_artifact == work.parent / "retained-treedb-page-native-input.zip",
        "different original native source restore path")
    nd.raw(a.source_artifact, *SOURCE_ARTIFACT)
    nd.raw(a.sha_artifact, *SHA_ARTIFACT)
    cargo_custody = cargo_source.restore_sha256_cargo_custody(a.sha_artifact, proof / "locked-sha-source")
    base,custody,reader,native_proof,frozen,native_source,linked,source_census,env,known = native.restore_meta_native(
        nd,collector,freezer,restore,checker,repo,a.source_artifact,a.native_artifact,proof)
    goroot, modcache, go = custody / "toolchain/go", custody / "preseed/modcache", custody / "toolchain/go/bin/go"
    req(env == {"PATH": str(goroot / "bin") + ":/usr/bin:/bin", "HOME": str(work / "home"),
           "TMPDIR": str(work / "tmp"), "LC_ALL": "C", "TZ": "UTC",
           "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GO111MODULE": "",
           "GOROOT": str(goroot), "GOPATH": str(work / "gopath"), "GOMODCACHE": str(modcache),
           "GOCACHE": str(work / "gocache"), "GOCACHEPROG": "", "GOOS": "linux", "GOARCH": "amd64",
           "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "", "GOFLAGS": "", "GOFIPS140": "off",
           "GODEBUG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off",
           "GOVCS": "*:off", "GOPRIVATE": "", "GONOSUMDB": "none", "GOINSECURE": ""},
        "different exact actual native Meta process profile")
    nd.readonly(base)
    nd.readonly(modcache)
    nd.readonly(goroot, allow_authenticated_toolchain_links=True)
    _PHASE = "actual_same_meta_source_export_rejoin"
    listed = nd.command(proof, "actual-meta-rejoin-go-list",
                        [go, "list", "-mod=readonly", "-deps", "-export", "-compiled", "-json", native.SELECTOR],
                        reader, env)[0]
    req(nd.snapshot(work, collector, listed, reader, native.SELECTOR, env) == native_source
        and nd.census(reader) == source_census, "different actual same native Meta selected source/export identities")
    req(nd.effective(proof, "actual-meta-rejoin-go-env", go, reader, env) ==
        nd.object_json(nd.raw(native_proof / "go-env-before.stdout")),
        "different effective Meta Go selection profile")
    _PHASE = "actual_candidate_compiler_build"
    compiler_cache = proof / "compiler-gocache"
    compiler_cache.mkdir()
    compiler = proof / "go2rust"
    nd.command(proof, "compiler-build", [go, "build", "-p=2", "-mod=readonly", "-trimpath",
               "-buildvcs=false", "-o", compiler, "."], repo, dict(env,GOCACHE=str(compiler_cache)), timeout=600)
    compiler_pin = nd.record(compiler)
    # New explicit local hand boundary, never another original Go source.
    target = reader / "cmd/page_meta_probe"
    new_assets = repo / "testdata/typed_ir/treedb_page_meta_native"
    old_assets = repo / "testdata/typed_ir/treedb_page_wire_native"
    for name, pin in HAND_INPUTS.items():
        source = (new_assets / "cmd/page_meta_probe" if name.endswith(".json")
                  else old_assets / "cmd/page_wire_probe") / name
        nd.emit(target / name, nd.raw(source, *pin))
    manual_path = target / "page-local-adapters.json"
    _PHASE = "measured_meta_source_effect_policy_and_observer_census"
    actual_policy = policy.measured_meta_policy(old_policy, old_assets / "policy/index.json",
        new_assets / "policy/delta-index.json", DELTA_INDEX_SHA, native_source, linked,
        a.candidate_artifact, work / "native-selected-content")
    req(actual_policy["provider_observers"] == [], "pre-emission explicit Meta source manifest has observer authority")
    allowed = nd.object_json(nd.raw(new_assets / "policy/observer-scope.json", digest=OBSERVER_SCOPE_SHA))
    manifest = target / "dependency-capsules.json"
    nd.emit(manifest, old_policy.canonical_manifest(actual_policy))
    nd.emit(proof / "pre-emission-source-manifest.json", nd.raw(manifest))
    def translation(out):
        return [compiler, "translate", "--backend", "typed-ir", "--source", reader, "--package", native.SELECTOR,
                "--tests", "omit", "--postprocess", "none", "--out", out,
                "--manual-adapters", manual_path, "--manual-dependency-capsules", manifest,
                "--native-init-evidence", native_proof / "native-artifact.json"]
    no_output = proof / "no-observer-output"
    result = wire.compile_attempt(nd,proof,"pre-emission-census",translation(no_output),reader,env,True)
    observed = wire.observed_census(nd,result,manifest,no_output,native.SOURCE_SHA,native.BINARY_SHA)
    nd.emit_json(proof / "ACTUAL-OBSERVER-CENSUS.json", observed)
    observer_specs = policy.bind_meta_observers(observed["roles"], allowed)
    req([{k: row[k] for k in ("role","observed_packages")} for row in observer_specs] == observed["roles"],
        "different actual measured approved Meta observer scope")
    actual_policy["provider_observers"] = observer_specs
    manifest.unlink()
    nd.emit(manifest,old_policy.canonical_manifest(actual_policy))
    nd.emit(proof / "FINAL-DEPENDENCY-CAPSULE-MANIFEST.json",nd.raw(manifest))
    nd.readonly(reader)
    expected = dict(source_census)
    for path in [*(target / name for name in HAND_INPUTS),manifest]:
        expected[path.relative_to(reader).as_posix()] = {k:v for k,v in nd.record(path).items() if k!="path"}
    req(nd.census(reader) == expected, "different exact Meta hand/source custody")
    _PHASE = "actual_final_explicit_meta_translation"
    generated, repeat = proof / "generated", proof / "repeat"
    for ordinal, output in enumerate((generated,repeat),1):
        wire.compile_attempt(nd,proof,"translate-"+str(ordinal),translation(output),reader,env,False)
        req(nd.record(compiler) == compiler_pin and nd.census(reader) == expected,
            "different original Meta compiler/source during translation")
    selected = manual.generated_snapshot(generated)
    req(manual.generated_snapshot(repeat)==selected, "different repeated generated Meta crate bytes")
    profile = {"native_binary_sha256": native.BINARY_SHA, "native_receipt_sha256": native.NATIVE_SHA,
               "source_snapshot_sha256": native.SOURCE_SHA, "manual_path": manual_path.relative_to(reader).as_posix(),
               "manual_bodies": {"DecodeHeader"}, "omissions":4, "cargo_assets": CARGO_PAIR,
               "selected_value_roles": {"bytes-equal":3,"errors-is":3,"fmt-errorf-single-wrap":1,
                  "sha256-sum256":1,"immutable-text-error-global-load":9,
                  "little-endian-invoke":17,"little-endian-put-invoke":6}}
    required = wire.validate_generated(nd,manifest,proof,generated,reader,source_census,native_source,
                                       linked,observer_specs,observed,manual,profile)
    nd.emit_json(proof / "GENERATED-SNAPSHOT.json",selected)
    nd.emit(proof / "LICENSE-TreeDB", nd.raw(reader / "LICENSE"))
    req(nd.snapshot(work,collector,listed,reader,native.SELECTOR,env)==native_source
        and collector.check_known_sources(goroot,modcache,collector.module_sums(base))==known,
        "different actual same Meta source/export/module custody")
    _PHASE = "detach_original_go_paths"
    original_paths = (reader,base,goroot,modcache,work / "gocache",compiler_cache)
    detached_paths = {}
    for path in original_paths:
        detached = path.with_name(path.name + "-detached-after-translation")
        req(not os.path.lexists(detached) and path.is_dir() and not path.is_symlink(), "different original Go custody directory")
        path.rename(detached)
        req(not os.path.lexists(path) and detached.is_dir() and not detached.is_symlink(),
            "selected original Go source/cache remains at actual path")
        detached_paths[path] = detached
    req(nd.census(detached_paths[reader])==expected, "different frozen Meta custody after detach")
    _PHASE = "actual_go_free_rust_offline_locked_metadata"
    rustup = Path(shutil.which("rustup") or "").resolve(strict=True)
    tool_env = {"PATH":os.environ["PATH"],"HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust = Path(nd.command(proof,"rustc-path",[rustup,"which","rustc"],proof,tool_env)[0].decode().strip()).resolve(strict=True)
    cargo = Path(nd.command(proof,"cargo-path",[rustup,"which","cargo"],proof,tool_env)[0].decode().strip()).resolve(strict=True)
    rust_tools, empty_path, cargo_home, rust_tmp = (proof / "rust-tools",proof / "empty-path",proof / "cargo-home",proof / "rust-tmp")
    for d in (rust_tools,empty_path,cargo_home,rust_tmp):d.mkdir()
    tool_paths = {}
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld"):
        path = rust.parent / name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        real = path.resolve(strict=True)
        req(real.is_file() and os.access(real,os.X_OK),"missing actual individual Rust build tool")
        (rust_tools / name).symlink_to(real)
        tool_paths[name]=str(real)
    vendor = cargo_custody["vendor"]
    config = '[source.crates-io]\nreplace-with = "exact-locked-vendor"\n[source.exact-locked-vendor]\ndirectory = ' + json.dumps(str(vendor)) + '\n[net]\noffline = true\n'
    nd.emit(cargo_home / "config.toml",config.encode())
    rust_target = proof / "target"
    clean = {"PATH":str(rust_tools),"HOME":str(cargo_home),"CARGO_HOME":str(cargo_home),
             "TMPDIR":str(rust_tmp),"RUSTC":str(rust),"LC_ALL":"C","TZ":"UTC",
             "CARGO_NET_OFFLINE":"true","RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(rust_target)}
    clean_run = dict(clean,PATH=str(empty_path))
    req(not shutil.which("go",path=clean["PATH"]) and not shutil.which("go",path=clean_run["PATH"]),
        "Go is present on actual Rust build/run PATH")
    tool = cargo_custody["source"]["toolchain"]
    for name,path in (("rustc",rust),("cargo",cargo)):
        record = nd.record(path)
        version,stderr = nd.command(proof,name+"-version",[path,"--version","--verbose"],proof,clean)
        req(not stderr and version.startswith((name+" 1.93.1 ").encode())
            and record["bytes"] == tool[name]["bytes"] and record["sha256"] == tool[name]["sha256"]
            and sha(version) == tool[name+"_version_sha256"], "different actual retained Rust toolchain binary/version")
    nd.emit_json(proof / "RUST-TOOL-CUSTODY.json",{"compiler":compiler_pin,"rust_tools":tool_paths,
        "build_env":clean,"run_env":clean_run,"go_on_rust_path":False,"vendor_source":cargo_custody["source_sha256"],
        "original_selected_source_available_at_original_path":False,"original_go_toolchain_available_at_original_path":False})
    raw_meta,meta_stderr=nd.command(proof,"generated-cargo-metadata",[cargo,"metadata","--offline","--locked",
        "--format-version","1","--filter-platform",TARGET,"--manifest-path",generated / "Cargo.toml"],generated,clean)
    req(meta_stderr==b"" and manual.generated_snapshot(generated)==selected,"different immutable generated crate or Cargo metadata stderr")
    resolution=cargo_source.verify_generated_metadata(raw_meta,generated,cargo_custody)
    nd.emit_json(proof / "GENERATED-LOCKED-TARGET.json",resolution)
    _PHASE = "actual_go_free_rust_debug_release"
    outputs = {}
    expected_stdout = nd.raw(native_proof / "process.stdout")
    expected_stderr = nd.raw(native_proof / "process.stderr",digest=native.STDERR_SHA)
    for mode in ("debug","release"):
        req(manual.generated_snapshot(generated)==selected,"different generated source before Rust build")
        args=[cargo,"build","--locked","--offline","--target",TARGET,"--target-dir",rust_target,"--message-format=json"]
        if mode=="release":args.append("--release")
        build_log,_=nd.command(proof,mode+"-build",args,generated,clean,timeout=600,silent=False)
        exe,dep = rust_target / TARGET / mode / "go2rust-output", rust_target / TARGET / mode / "go2rust-output.d"
        raw_dep=nd.raw(dep)
        actual_paths,dependencies=exact_meta_prerequisites(nd,author,raw_dep,dep,exe,generated,selected,cargo_custody,resolution,rust_target,mode,build_log,proof)
        req({generated / rel for rel in required}.issubset(actual_paths),
            "missing actual linked original counterpart or explicit native value/manual Rust implementation")
        nd.emit(proof / (mode+"-sources.d"),raw_dep)
        nd.emit_json(proof / (mode+"-actual-source-prerequisites.json"),dependencies)
        exe_pin=nd.record(exe)
        stdout,stderr=nd.command(proof,mode+"-run",[exe],empty_path,clean_run,timeout=30,silent=False)
        req((stdout,stderr)==(expected_stdout,expected_stderr)
            and checker.verify(nd.raw(frozen / "meta-slot-0.bin"),nd.raw(frozen / "meta-slot-1.bin"),stderr)
                == checker.verify(nd.raw(frozen / "meta-slot-0.bin"),nd.raw(frozen / "meta-slot-1.bin"),expected_stderr)
            and nd.record(exe)==exe_pin and manual.generated_snapshot(generated)==selected,
            "Go-free Rust Meta output/source differs from exact prior native decoder stream")
        nd.emit(proof / (mode+"-go2rust-output"),nd.raw(exe))
        outputs[mode]={"binary":exe_pin,"status":0,"stdout_sha256":sha(stdout),"stderr_sha256":sha(stderr),
                       "prerequisites":len(actual_paths)}
    req(nd.census(detached_paths[reader])==expected and nd.record(compiler)==compiler_pin
        and nd.raw(native_proof / "native.bin",digest=native.BINARY_SHA)
        and all(not os.path.lexists(path) for path in original_paths)
        and cargo_source.verify_generated_metadata(raw_meta,generated,cargo_custody)==resolution,
        "different final original Meta input/source or immutable locked vendor custody")
    nd.emit_json(proof / "RESULT.json",{"schema":"treedb-original597-meta-go-free-rust-positive/v1","status":"PASS",
        "native_binary_sha256":native.BINARY_SHA,"native_receipt_sha256":native.NATIVE_SHA,
        "frozen_input_sha256":native.FREEZE_SHA,"native_reader_reexecution":False,"native_writer_reexecution":False,
        "source_snapshot_sha256":native.SOURCE_SHA,"native_source_rows":98,
        "final_manifest_sha256":sha(nd.raw(proof / "FINAL-DEPENDENCY-CAPSULE-MANIFEST.json")),
        "capsule_receipt_sha256":sha(nd.raw(generated / "go2rust-dependency-capsules.json")),
        "rust_source_sha256":cargo_custody["source_sha256"],"rust_target_sha256":cargo_custody["target_sha256"],
        "original_go_source_counterparts":12,"ordinary_native_expected_bytes_equal":True,
        "repeated_generated_source_byte_identical":True,"rust":outputs,
        "go_on_rust_path":False,"selected_go_source_hidden":True,"database_execution":False,
        "node_traversal":False,"selected_root_claim":False,"new_source_acquisition":False})


if __name__ == "__main__":
    try:
        main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as exc:
        result={"schema":"treedb-original597-meta-go-free-rust/stop-v1","phase":_PHASE,"reason":str(exc),
                "native_reader_reexecution":False,"native_writer_reexecution":False}
        if _PROOF is not None:
            with (_PROOF / "STOP.json").open("x",encoding="utf-8") as file:
                json.dump(result,file,sort_keys=True)
                file.write("\n")
        print(json.dumps(result,sort_keys=True),file=sys.stderr)
        raise SystemExit(1)
