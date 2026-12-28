#!/usr/bin/env python3
"""Pure route/custody controls and the actual unaltered tutorial row check."""
import argparse
import ast
import json
import os
from pathlib import Path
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
    wanted = {"dependency_free_cargo_shape", "approved_cargo_module"}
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


def pure_tests():
    omission_controls()
    manifest,lock=A["approved_pair"](ROOT)
    actual_route=route_functions()
    with tempfile.TemporaryDirectory(prefix="approved-cargo-tests-") as temp:
        work=Path(temp).resolve()
        raw=project(work/"raw",b'[package]\nname="go2rust-output"\nversion="0.0.0"\n',
                    b'version = 4\n[[package]]\nname = "go2rust-output"\nversion = "0.0.0"\n')
        absent=project(work/"absent",None,None)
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
