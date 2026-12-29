#!/usr/bin/env python3
"""Pure route/custody controls and the actual unaltered tutorial row check."""
import argparse
import ast
import json
import hashlib
import re
import signal
import subprocess
from time import monotonic
import os
from pathlib import Path, PurePosixPath
import runpy
import shutil
import tempfile
import tarfile
import tomllib
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[2]
MODULE = ROOT / "tooling/ci/approved_cargo_graphs.py"
A = runpy.run_path(str(MODULE))
GRAPH, ERR = A["GRAPH"], A["CargoGraphError"]
SOURCE_BLOB = "0576060ed1af4b3ca705f94e795def85e70a2b92"
SOURCE_SHA = "757a285bc845b19cd85e53f7e5c5475b72fc898fa8da12db9b02d15baab2bab7"


def require(ok, detail):
    if not ok:
        raise AssertionError(detail)


def refused(callback):
    try:
        callback()
    except (OSError, ValueError, KeyError, TypeError):
        return
    raise AssertionError("unapproved Cargo route accepted")


def route_functions():
    # Read only the pure actual audit dispatch functions. Do not
    # execute the audit argument parser or launch any program.
    wanted = {"dependency_free_cargo_shape", "approved_cargo_module", "cargo_failure", "cargo_route"}
    tree = ast.parse((ROOT/"audits/go-by-example/audit.py").read_text())
    selected = [node for node in tree.body if isinstance(node, ast.FunctionDef) and node.name in wanted]
    require({node.name for node in selected}==wanted, "different actual audit routing function roster")
    scope={"os":os,"Path":Path,"runpy":runpy,"tomllib":tomllib}
    exec(compile(ast.Module(body=selected,type_ignores=[]),str(ROOT/"audits/go-by-example/audit.py"),"exec"),scope)
    return scope["approved_cargo_module"]


def project(directory,manifest,lock):
    directory.mkdir()
    (directory/"src").mkdir()
    (directory/"src/main.rs").write_text("fn main() {}\n")
    if manifest is not None:
        (directory/"Cargo.toml").write_bytes(manifest)
    if lock is not None:
        (directory/"Cargo.lock").write_bytes(lock)
    return directory


def copied_linkage(work, approved_project):
    target=work/"target"
    root=target/"debug"
    deps=root/"deps"
    deps.mkdir(parents=True)
    binary=root/"go2rust-output"
    binary.write_bytes(b"test artifact")
    depbin=deps/"go2rust_output-123abc"
    os.link(binary,depbin)
    depbin.with_suffix(".d").write_text(f"{depbin}: src/main.rs\n")
    vendor=work/"vendor"
    row={"reason":"compiler-artifact","executable":str(binary),"fresh":False,
         "target":{"kind":["bin"],"name":"go2rust-output","src_path":str(approved_project/"src/main.rs")},
         "profile":{"test":False,"opt_level":"0"},"manifest_path":str(approved_project/"Cargo.toml")}
    artifacts=[row]
    for name,(version,_) in A["CRATES"].items():
        if name=="libc":
            continue
        artifacts.append({"reason":"compiler-artifact","executable":None,"fresh":False,
                          "package_id":f"registry+https://github.com/rust-lang/crates.io-index#{name}@{version}",
                          "manifest_path":str(vendor/f"{name}-{version}"/"Cargo.toml")})
    def encode(rows):
        return b"\n".join(json.dumps(x).encode() for x in [*rows,{"reason":"build-finished","success":True}])
    snapshot=A["generated_snapshot"](approved_project)
    def check(rows):
        return A["linked_cargo"](encode(rows),target,"debug",approved_project,snapshot,vendor)
    actual,receipt=check(artifacts)
    require(actual==binary and receipt["active_packages"]==sorted(set(A["CRATES"])-{"libc"}),"different exact synthetic linkage")
    refused(lambda:check([*artifacts,row]))
    refused(lambda:check([dict(row,fresh=True),*artifacts[1:]]))
    refused(lambda:check(artifacts[:-1]))
    depbin.with_suffix(".d").write_text(f"{depbin}: src/main.rs ../foreign.rs\n")
    refused(lambda:check(artifacts))


def omission_controls():
    shipped={".gitignore":"a",".gitattributes":"b","sub/.gitignore":"c",
             ".git":"d",".cargo-ok":"e","src/lib.rs":"f"}
    retained={key:value for key,value in shipped.items() if key not in (".gitignore",".gitattributes")}
    check=A["checked_vendor_projection"]
    require(check(shipped,retained)=={".gitignore":"a",".gitattributes":"b"},"different exact root-only metadata filter")
    for key in ("sub/.gitignore",".git",".cargo-ok","src/lib.rs"):
        missing=dict(retained);del missing[key]
        refused(lambda missing=missing:check(shipped,missing))
    addition=dict(retained);addition[".gitignore"]="a"
    refused(lambda:check(shipped,addition))
    changed=dict(retained);changed["src/lib.rs"]="other"
    refused(lambda:check(shipped,changed))


def exact_omission_receipt(receipt):
    require(receipt=={"pinned_cargo_vendor_filter_source":A["VENDOR_FILTER_SOURCE"],
                      "archive_files":350,"vendor_files":345,
                      "omissions":A["MEASURED_VENDOR_OMISSIONS"]},
            "different measured actual approved Cargo root omission receipt")


def ancestor_acquisition_controls(work):
    # Both Cargo config spellings are forbidden before acquisition:
    # not even Rust/Cargo version or vendor subprocess may start.
    parent=work/"ambient"
    parent.mkdir()
    cargo=parent/".cargo"
    cargo.mkdir()
    staging=parent/"staging"
    staging.mkdir()
    invoked=[]
    def forbidden(*args,**kwargs):
        invoked.append(args)
        raise AssertionError("ambient Cargo acquisition subprocess started")
    for name in ("config","config.toml"):
        config=cargo/name
        config.write_text("[net]\noffline=true\n")
        destination=staging/"cache"
        with patch.object(subprocess,"check_output",forbidden),patch.object(subprocess,"run",forbidden):
            refused(lambda:A["prepare_cache"](ROOT,destination))
        require(not invoked and not destination.exists(),"ancestor config acquired cache or started process")
        config.unlink()
    # A checked package-local lock cannot grant an enclosing workspace.
    parent_manifest=parent/"Cargo.toml"
    parent_manifest.write_text('[workspace]\nresolver = "2"\n')
    destination=staging/"cache"
    def exact_refusal(callback):
        try:
            callback()
        except ERR as exc:
            require("enclosing Cargo manifest is not approved" in str(exc),"different enclosing manifest refusal")
        else:
            raise AssertionError("enclosing workspace admitted")
    with patch.object(subprocess,"check_output",forbidden),patch.object(subprocess,"run",forbidden):
        exact_refusal(lambda:A["prepare_cache"](ROOT,destination))
    require(not invoked and not destination.exists(),"enclosing workspace acquired cache or started process")
    manifest,lock=A["approved_pair"](ROOT)
    package=project(staging/"project",manifest,lock)
    with patch.dict(os.environ,{"RG_GBE_APPROVED_CARGO_CACHE":str(staging/"missing")},clear=False):
        exact_refusal(lambda:A["cargo_build"](package,staging,work/"cargo",work/"rustc",{},forbidden,"debug"))
    require(not invoked,"enclosing workspace started offline Cargo")
    parent_manifest.unlink()


def live_batch(cache,work,manifest,lock,copied):
    # A separate deterministic synthetic SHA program exercises the
    # exact successful audit batch function. It is not a tutorial row,
    # a generated-compiler coverage claim, or an allowlist addition.
    out=project(work/"batch-project",manifest,lock)
    go_raw=b'package main\n'
    go_sha=hashlib.sha256(go_raw).hexdigest()
    (out/"go2rust-manifest.json").write_text(json.dumps({"files":[
        {"go":"synthetic.go","rust":"src/main.rs","sha256":go_sha}]}))
    (out/"src/main.rs").write_text('use sha2::{Digest,Sha256};\nfn main(){println!("{:x}",Sha256::digest(b"abc"));}\n')
    expected=b"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad\n"
    scratch=work/"batch-scratch"
    scratch.mkdir()
    tools=work/"native-tools"
    tools.mkdir()
    for name in ("cc","gcc","as","ar","ld"):
        path=shutil.which(name)
        if path:
            (tools/name).symlink_to(Path(path).resolve())
    require(not shutil.which("go",path=str(tools)),"Go unexpectedly present in synthetic Cargo replay")
    wrapper=shutil.which("rustc")
    require(wrapper is not None,"pinned Rust compiler unavailable in actual batch control")
    rust=Path(subprocess.check_output([wrapper,"--print","sysroot"],text=True,
              env={**os.environ,"RUSTUP_AUTO_INSTALL":"0"}).strip())/"bin/rustc"
    nativeenv={"HOME":str(scratch),"PATH":str(tools),"TMPDIR":str(scratch),"TZ":"UTC","LANG":"C.UTF-8","GOMAXPROCS":"1"}
    private=dict(nativeenv)
    if "LD_LIBRARY_PATH" in os.environ: private["LD_LIBRARY_PATH"]=os.environ["LD_LIBRARY_PATH"]
    # Extract actual audit functions (not the top-level parser/all85)
    # and execute the same batch profile loop with its normal command,
    # source-map, cache, transcript and linkage receipt checks.
    wanted={"invoke","dependency_free_cargo_shape","approved_cargo_module","approved_cargo_build",
            "cargo_failure","sanitize","row_diagnostic","approved_cargo_batch"}
    tree=ast.parse((ROOT/"audits/go-by-example/audit.py").read_text())
    selected=[node for node in tree.body if isinstance(node,ast.FunctionDef) and node.name in wanted]
    require({node.name for node in selected}==wanted,"different actual batch-function roster")
    fingerprint=lambda b:hashlib.sha256(b).hexdigest()
    scope=dict(os=os,Path=Path,PurePosixPath=PurePosixPath,json=json,runpy=runpy,tomllib=tomllib,
               shutil=shutil,tempfile=tempfile,subprocess=subprocess,signal=signal,monotonic=monotonic,
               re=re,root=work,rust=rust,scratch=scratch,nativeenv=nativeenv,private_rust_env=private,
               fingerprint=fingerprint)
    exec(compile(ast.Module(body=selected,type_ignores=[]),str(ROOT/"audits/go-by-example/audit.py"),"exec"),scope)
    def outcome(row):
        return {"exit":row[0],"stdout_sha256":fingerprint(row[1]),"stderr_sha256":fingerprint(row[2])}
    raw=(0,expected,b"",0)
    info={"go_path":"synthetic.go","go_sha256":go_sha,"outcomes":{"synthetic-oracle":outcome(raw)}}
    with patch.dict(os.environ,{"RG_GBE_APPROVED_CARGO_CACHE":str(cache),"RG_GBE_APPROVED_CARGO_MODULE":str(MODULE)},clear=False):
        approved=scope["approved_cargo_module"](out)
        require(approved and approved["GRAPH"]==GRAPH,"different actual batch route")
        result=scope["approved_cargo_batch"](approved,out,info,raw,outcome)
    require(result["status"]=="verified" and set(result["cargo_profiles"])=={"debug","release"},"synthetic actual Cargo batch failed: "+str(result))
    for name in ("debug","release"):
        receipt=result["cargo_profiles"][name]
        require(receipt["profile"]==name and receipt["active_packages"]==sorted(set(A["CRATES"])-{"libc"}) and
                len(receipt["dep_info_sha256"])==64,"different actual synthetic batch linkage")
        exact_omission_receipt(receipt["vendor_omission_receipt"])
        require((scratch/(name+".stdout")).read_bytes()==expected and (scratch/(name+".stderr")).read_bytes()==b"" and
                result["outcomes"][name]==outcome(raw),"different actual synthetic batch transcript")
    print("synthetic approved Cargo batch: debug/release exact SHA transcript and active-nine linkage",flush=True)
    # The actual shared row path must preserve a dependency-bearing
    # failure instead of aborting the audit or invoking Cargo. These
    # copied invalid caches are never used for native builds.
    invoked=[]
    def forbidden(*args,**kwargs):
        invoked.append(args)
        raise AssertionError("malformed approved cache invoked Cargo")
    scope["invoke"]=forbidden
    def failure_row(path,label):
        record={"go_path":"synthetic.go","go_sha256":go_sha,"outcomes":{"synthetic-oracle":outcome(raw)}}
        with patch.dict(os.environ,{"RG_GBE_APPROVED_CARGO_CACHE":str(path),"RG_GBE_APPROVED_CARGO_MODULE":str(MODULE)},clear=False):
            rejected=scope["approved_cargo_batch"](approved,out,record,raw,outcome)
        require(rejected["status"]=="native-rust-build-failed" and rejected["stage"]=="debug-cargo" and
                rejected["exit"]==2 and not rejected["cargo_profiles"] and not invoked,
                "malformed cache did not produce exact no-invocation row: "+label)
        return rejected

    loop=work/"cache-loop"
    loop.symlink_to(loop.name)
    refused(lambda:A["actual_directory"](loop))
    failure_row(loop,"looping cache root")
    loop.unlink()
    checksum=copied/"vendor"/"sha2-0.10.9"/".cargo-checksum.json"
    original=checksum.read_bytes()
    checksum.unlink()
    checksum.symlink_to(checksum.name)
    refused(lambda:A["exact_bytes"](checksum))
    failure_row(copied,"looping cache file")
    checksum.unlink()
    checksum.write_bytes(original)
    deep=b"["*4096+b"0"+b"]"*4096
    quoted={"files":{"[{"+chr(92)+chr(34):"["*128},"package":"literal"}
    require(A["unique_json"](json.dumps(quoted).encode())==quoted,"quoted Cargo JSON brackets treated as nesting")
    refused(lambda:A["unique_json"](deep))
    checksum.write_bytes(deep)
    rejected=failure_row(copied,"overdeep cache JSON")
    require("overdeep Cargo checksum metadata" in rejected["diagnostic"]["detail"],
            "different actual overdeep checksum row diagnosis")
    checksum.write_bytes(original)
    restored={}
    require(A["validate_cache"](copied,restored)==GRAPH,"restored malformed cache controls did not recover")
    exact_omission_receipt(restored)
    print("malformed approved Cargo caches: exact row failures, no Cargo invocation",flush=True)



def diagnostic_controls():
    tree=ast.parse((ROOT/"audits/go-by-example/audit.py").read_text())
    wanted={"sanitize","row_diagnostic"}
    selected=[node for node in tree.body if isinstance(node,ast.FunctionDef) and node.name in wanted]
    require({node.name for node in selected}==wanted,"different actual diagnostic function roster")
    scope={"json":json,"root":ROOT}
    exec(compile(ast.Module(body=selected,type_ignores=[]),str(ROOT/"audits/go-by-example/audit.py"),"exec"),scope)
    diagnostic=scope["row_diagnostic"]
    span={"file_name":str(ROOT/"src/main.rs"),"is_primary":True,"line_start":12,"column_start":7}
    event={"reason":"compiler-message","message":{"level":"error","message":"unresolved import sha2",
        "code":{"code":"E0432"},"spans":[{"is_primary":False},span]}}
    warning=json.loads(json.dumps(event));warning["message"]["level"]="warning"
    encode=lambda item:json.dumps(item).encode()+b"\n"
    result=diagnostic(encode(warning)+encode(event),b"could not compile root")
    require(result=={"detail":"unresolved import sha2","code":"E0432","path":"$AUDIT/src/main.rs","line":12,"column":7},
            "nested actual Cargo compiler error hidden or lost primary span")
    require(diagnostic(encode(warning),b"ordinary failure")=={"detail":"ordinary failure"},
            "non-error Cargo event replaced old fallback")
    require(diagnostic(encode(event),encode({"code":"legacy","detail":"legacy error"}))=={"code":"legacy","detail":"legacy error"},
            "existing top-level source diagnostic changed")
    event["message"]["message"]="x"*1400
    require(len(diagnostic(encode(event),b"summary")["detail"])==1200,"Cargo diagnostic exceeds bound")


def replay_environment_controls():
    tree=ast.parse((ROOT/"audits/go-by-example/replay.py").read_text())
    selected=[node for node in tree.body if isinstance(node,ast.FunctionDef) and node.name=="replay_environment"]
    require(len(selected)==1,"missing actual standalone replay module routing function")
    scope={"HERE":ROOT/"audits/go-by-example"}
    exec(compile(ast.Module(body=selected,type_ignores=[]),str(ROOT/"audits/go-by-example/replay.py"),"exec"),scope)
    route=scope["replay_environment"]
    clean={"PATH":"sample"}
    require(route(clean)=={"PATH":"sample","RG_GBE_APPROVED_CARGO_MODULE":str(MODULE)} and clean=={"PATH":"sample"},
            "standalone replay changed raw dependency-free environment or required cache")
    explicit={"RG_GBE_APPROVED_CARGO_CACHE":"/explicit/offline-cache","RG_GBE_APPROVED_CARGO_MODULE":str(MODULE),"PATH":"sample"}
    require(route(explicit)==explicit,"explicit pre-existing verified cache or canonical module dropped")
    refused(lambda:route({"RG_GBE_APPROVED_CARGO_MODULE":"/ambient/approved_cargo_graphs.py"}))


def metadata_controls(work,actual_route,raw):
    # Exercise both actual classifiers and the row boundary used by
    # the all-85 census and isolated batch. Every malformed asset must
    # fail a row and leave the next valid raw lesson available without
    # importing a graph or invoking a native process.
    malformed=[
        ("root-boolean",b"dependencies=false\n",None),
        ("root-list",b"dev-dependencies=[]\n",None),
        ("root-legacy",b"build_dependencies=false\n",None),
        ("root-workspace",b"workspace=false\n",None),
        ("target-scalar",b"target=false\n",None),
        ("target-row",b'target."cfg(unix)"=false\n',None),
        ("target-dependency",b'target."cfg(unix)".dependencies=false\n',None),
        ("target-legacy",b'target."cfg(unix)".dev_dependencies=[]\n',None),
        ("lock-empty-string",None,b'package=""\n'),
        ("lock-scalar-row",None,b"package=[false]\n"),
        ("lock-dependencies",None,b"[[package]]\ndependencies=false\n"),
        ("lock-source",None,b"[[package]]\nsource=false\n"),
    ]
    # The parser's nested arrays can exceed Python's recursion bound.
    # The exact parser error is not part of the public row schema.
    deep=b"nested="+b"["*2000+b"0"+b"]"*2000+b"\n"
    malformed.extend((("deep-manifest",deep,None),("deep-lock",None,deep)))
    bad=[project(work/("metadata-"+name),manifest,lock) for name,manifest,lock in malformed]
    for name in ("Cargo.toml","Cargo.lock"):
        oversized=project(work/("oversize-"+name),None,None)
        with (oversized/name).open("wb") as stream:
            stream.truncate(A["MAX_CARGO_INPUT_BYTES"]+1)
        bad.append(oversized)
    invoked=[]
    def forbidden(*args,**kwargs):
        invoked.append(args)
        raise AssertionError("malformed Cargo metadata reached an external route")
    route=actual_route.__globals__["cargo_route"]
    collected=[]
    with patch.object(runpy,"run_path",forbidden),patch.object(subprocess,"run",forbidden),patch.object(subprocess,"Popen",forbidden):
        for asset in bad:
            refused(lambda asset=asset:actual_route(asset))
            refused(lambda asset=asset:A["project_graph"](asset))
            info={"id":asset.name}
            approved,failure=route(asset,info)
            require(approved is None and failure is not None and failure["id"]==info["id"] and
                    failure["status"]=="native-rust-build-failed" and failure["stage"]=="cargo-graph" and failure["exit"]==2,
                    "malformed metadata did not record its own Cargo failure row")
            collected.append(failure)
            approved,failure=route(raw,{"id":"next-valid"})
            require(approved is None and failure is None,"valid next raw row did not continue")
    require(len(collected)==len(bad) and not invoked,"malformed metadata escaped row boundary")
    valid_empty=project(work/"metadata-empty",b'[dependencies]\n[target."cfg(unix)".dev_dependencies]\n',
                        b"package=[]\n")
    require(actual_route(valid_empty) is None and A["project_graph"](valid_empty) is None,
            "valid empty dependency/lock tables changed raw route")
    # A real canonical path with a non-BMP scalar and DEL must survive
    # TOML decoding exactly, not become forbidden surrogate escapes.
    unicode_vendor=work/"vendor-\U0001f642-\x7f"
    unicode_vendor.mkdir()
    config=A["vendor_config"](unicode_vendor)
    parsed=tomllib.loads(config.decode("utf-8"))
    require(parsed["source"]["private-vendor"]["directory"]==str(unicode_vendor),
            "canonical Unicode vendor path did not round trip through Cargo TOML")


def pure_tests():
    replay_environment_controls()
    diagnostic_controls()
    omission_controls()
    manifest,lock=A["approved_pair"](ROOT)
    actual_route=route_functions()
    with tempfile.TemporaryDirectory(prefix="approved-cargo-tests-") as temp:
        work=Path(temp).resolve()
        ancestor_acquisition_controls(work)
        raw=project(work/"raw",b'[package]\nname="go2rust-output"\nversion="0.0.0"\n',
                    b'version = 4\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n')
        absent=project(work/"absent",None,None)
        metadata_controls(work,actual_route,raw)
        exact=project(work/"arbitrary-name",manifest,lock)
        changed=project(work/"changed",manifest,lock.replace(b"3078c762",b"4078c762",1))
        path=project(work/"path",manifest.replace(b'sha2 = "=0.10.9"',b'sha2 = { path = "../sha2" }'),lock)
        git=project(work/"git",manifest.replace(b'sha2 = "=0.10.9"',b'sha2 = { git = "https://example.invalid/repo" }'),lock)
        with patch.dict(os.environ,{"RG_GBE_APPROVED_CARGO_MODULE":str(MODULE)},clear=False):
            require(actual_route(raw) is None and actual_route(absent) is None,"raw dependency-free path changed")
            require(actual_route(exact)["GRAPH"]==GRAPH,"source filename changed approved graph selection")
            for bad in (changed,path,git):
                refused(lambda bad=bad:actual_route(bad))
        with patch.dict(os.environ,{},clear=True):
            require(actual_route(raw) is None,"raw route now requires external graph configuration")
            refused(lambda:actual_route(exact))
        # Cargo 1.93.1 accepts legacy underscore spellings at the
        # manifest root and in target tables. Neither route may treat
        # these nonempty unapproved tables as dependency-free, even
        # when the lock is absent or contains only the root package.
        dependency_free=actual_route.__globals__["dependency_free_cargo_shape"]
        raw_manifest=b'[package]\nname="go2rust-output"\nversion="0.0.0"\nedition="2021"\n'
        raw_lock=b'version = 4\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n'
        tables=("dev_dependencies","build_dependencies",
                "target.'cfg(unix)'.dev_dependencies","target.'cfg(unix)'.build_dependencies")
        for i,table in enumerate(tables):
            header=("\n["+table+"]\n").encode()
            for j,root_lock in enumerate((None,raw_lock)):
                legacy=project(work/f"legacy-{i}-{j}",raw_manifest+header+b'sha2 = "=0.10.9"\n',root_lock)
                require(not dependency_free(legacy),"legacy Cargo dependency table selected raw rustc")
                refused(lambda legacy=legacy:A["project_graph"](legacy))
                with patch.dict(os.environ,{"RG_GBE_APPROVED_CARGO_MODULE":str(MODULE)},clear=False):
                    refused(lambda legacy=legacy:actual_route(legacy))
                empty=project(work/f"legacy-empty-{i}-{j}",raw_manifest+header,root_lock)
                require(dependency_free(empty) and A["project_graph"](empty) is None,
                        "empty legacy dependency table changed raw dependency-free route")
        (exact/"build.rs").write_text("fn main() {}")
        refused(lambda:A["generated_snapshot"](exact))
        (exact/"build.rs").unlink()
        (exact/".cargo").mkdir()
        (exact/".cargo/config.toml").write_text("[net]\noffline=false\n")
        refused(lambda:A["generated_snapshot"](exact))
        shutil.rmtree(exact/".cargo")
        # Unavailable cache and changed graph must fail before invocation.
        invoked=[]
        def forbidden(*args,**kwargs):
            invoked.append(args)
            raise AssertionError("unexpected Cargo invocation")
        with patch.dict(os.environ,{"RG_GBE_APPROVED_CARGO_CACHE":str(work/"missing")},clear=False):
            refused(lambda:A["cargo_build"](exact,work,work/"cargo",work/"rustc",{},forbidden,"debug"))
            refused(lambda:A["cargo_build"](changed,work,work/"cargo",work/"rustc",{},forbidden,"debug"))
        require(not invoked,"unapproved Cargo route executed")
        copied_linkage(work,exact)


def cache_tests(cache):
    cache=cache.resolve(strict=True)
    actual_receipt={}
    require(A["validate_cache"](cache,actual_receipt)==GRAPH,"different actual approved pre-staged cache")
    exact_omission_receipt(actual_receipt)
    manifest,lock=A["approved_pair"](ROOT)
    with tempfile.TemporaryDirectory(prefix="approved-cargo-cache-tests-",dir=cache.parent) as temp:
        work=Path(temp).resolve()
        copied=work/"copied"
        shutil.copytree(cache,copied)
        package="sha2-"+A["CRATES"]["sha2"][0]
        archive=copied/"archives"/(package+".crate")
        renamed=archive.with_suffix(".missing")
        archive.rename(renamed)
        refused(lambda:A["validate_cache"](copied))
        renamed.rename(archive)
        data=archive.read_bytes()
        archive.write_bytes(data+b"x")
        refused(lambda:A["validate_cache"](copied))
        archive.write_bytes(data)
        directory=copied/"vendor"/package
        checksums=directory/".cargo-checksum.json"
        old=checksums.read_bytes()
        row=json.loads(old)
        member=next(iter(row["files"]))
        source=directory/member
        data=source.read_bytes()
        source.write_bytes(data+b"x")
        refused(lambda:A["validate_cache"](copied))
        # A self-consistent modified vendor checksum is still not the
        # actual registry archive authenticated by the locked package.
        row["files"][member]=A["sha"](data+b"x")
        checksums.write_text(json.dumps(row))
        refused(lambda:A["validate_cache"](copied))
        source.write_bytes(data)
        checksums.write_bytes(old)
        # A missing retained file with a self-consistent physical
        # checksum roster is still a different actual archived graph.
        row=json.loads(old)
        source.unlink();del row["files"][member]
        checksums.write_text(json.dumps(row))
        refused(lambda:A["validate_cache"](copied))
        source.write_bytes(data);checksums.write_bytes(old)
        # Even adding back the exact omitted public archive bytes
        # changes the pinned Cargo vendor projection and must fail.
        cfg=copied/"vendor"/"cfg-if-1.0.4"
        metadata=cfg/".gitignore"
        require(not metadata.exists(),"different actual observed root metadata omission")
        with tarfile.open(copied/"archives"/"cfg-if-1.0.4.crate","r:gz") as tar:
            stream=tar.extractfile("cfg-if-1.0.4/.gitignore")
            require(stream is not None,"missing exact observed public archive metadata")
            with stream:
                original=stream.read()
        cfg_checksums=cfg/".cargo-checksum.json"
        cfg_old=cfg_checksums.read_bytes()
        cfg_row=json.loads(cfg_old)
        metadata.write_bytes(original)
        cfg_row["files"][".gitignore"]=A["sha"](original)
        cfg_checksums.write_text(json.dumps(cfg_row))
        refused(lambda:A["validate_cache"](copied))
        metadata.unlink();cfg_checksums.write_bytes(cfg_old)
        restored={}
        require(A["validate_cache"](copied,restored)==GRAPH,"copied cache did not restore")
        exact_omission_receipt(restored)
        symlink=work/"symlink"
        symlink.symlink_to(cache)
        refused(lambda:A["validate_cache"](symlink))
        actual=project(work/"arbitrary",manifest,lock)
        seen=[]
        def invoke(args,env,cwd,timeout):
            seen.append(args)
            require(args[1:]==["build","--locked","--offline","--message-format=json","--bin","go2rust-output"],"different approved Cargo build command")
            require(env["CARGO_NET_OFFLINE"]=="true" and env["CARGO_BUILD_JOBS"]=="1" and env["RUSTC"]==str(work/"rustc") and cwd==actual,
                    "different approved offline isolated environment")
            require(Path(env["CARGO_HOME"]).is_relative_to(work) and Path(env["CARGO_TARGET_DIR"]).is_relative_to(work),
                    "ambient Cargo home or target")
            return 7,b"",b"synthetic build failure",0
        with patch.dict(os.environ,{"RG_GBE_APPROVED_CARGO_CACHE":str(cache)},clear=False):
            result=A["cargo_build"](actual,work,work/"cargo",work/"rustc",{"PATH":""},invoke,"debug")
        require(result[0]==7 and len(seen)==1,"approved dependency route did not preserve build failure")
        live_batch(cache,work,manifest,lock,copied)


def actual_report(report):
    rows=[json.loads(line) for line in report.read_text().splitlines()]
    sha=[row for row in rows if row["id"]=="sha256-hashes"]
    require(len(sha)==1,"missing actual unchanged SHA256 tutorial native-build row")
    row=sha[0]
    require(row["go_path"]=="examples/sha256-hashes/sha256-hashes.go" and row["git_blob"]==SOURCE_BLOB and row["go_sha256"]==SOURCE_SHA,
            "different actual original SHA256 tutorial source")
    require(row["status"]=="both-build-not-run" and row["cargo_graph"]==GRAPH and set(row["cargo_profiles"])=={"debug"},
            "actual all-85 SHA256 build did not use the single approved Cargo route")
    receipt=row["cargo_profiles"]["debug"]
    require(receipt["profile"]=="debug" and receipt["active_packages"]==sorted(set(A["CRATES"])-{"libc"}) and
            len(receipt["dep_info_sha256"])==64,"different actual approved Cargo linked-source receipt")
    exact_omission_receipt(receipt["vendor_omission_receipt"])
    require(all(other.get("cargo_graph")==GRAPH and set(other.get("cargo_profiles",{}))=={"debug"}
                for other in rows if "cargo_graph" in other), "different actual approved Cargo build profile")
    print("actual unchanged SHA256 tutorial: both-language build only; no new safe-run or denominator")


if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--cache",type=Path)
    p.add_argument("--report",type=Path)
    args=p.parse_args()
    if not __debug__:
        p.error("do not run optimized Python")
    if args.report:
        actual_report(args.report)
    else:
        pure_tests()
        if args.cache:
            cache_tests(args.cache)
        print("approved Cargo route and adverse custody controls passed")
