#!/usr/bin/env python3
"""Verify retained linked-library dep-info under the exact pinned compiler workspace convention; no builds or execution."""
import argparse
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import tempfile
import tomllib
import zipfile

RUST_RELEASE_COMMIT="01f6ddf7588f42ae2d7eb0a2f21d44e8e96674cf"
CARGO_RELEASE_COMMIT="083ac5135f967fd9dc906ab057a2315861c7a80d"
# Independently authenticated public release sources for Rust 1.93.1.
# Cargo path_args selects the workspace root for a path dependency
# whose source is beneath it; add_path_args sets both the path argument
# and rustc process working directory. This overrides the ordinary
# package-root fill_env. The raw rustc dep-info writer uses prefer_local
# source filenames and actual output paths, not diagnostic path remaps.
PATH_CONVENTION_SOURCES={
    "cargo_submodule":{"rust_commit":RUST_RELEASE_COMMIT,"path":"src/tools/cargo","gitlink":CARGO_RELEASE_COMMIT},
    "cargo_compilation":{"commit":CARGO_RELEASE_COMMIT,"path":"src/cargo/core/compiler/compilation.rs","git_blob":"dff2d00ba80632e895e3072aec867007fcffcf97","sha256":"0728c3d56fcb231620b9414bdae8f8892c280f7fa9126c303915f74d60313c57"},
    "cargo_compiler":{"commit":CARGO_RELEASE_COMMIT,"path":"src/cargo/core/compiler/mod.rs","git_blob":"974c58abc7fa806e67f9e3cf525c12e5952d8e8e","sha256":"bfc01e95e463fea7d667126f61ed3ade3f39c303d1bc28dc390f9243e81c621c"},
    "cargo_workspace":{"commit":CARGO_RELEASE_COMMIT,"path":"src/cargo/util/workspace.rs","git_blob":"92b9cc639c9fc99bf3d2c6aa21bc80bf805a1e63","sha256":"a8ab44391e698a50d1b8f57a33ff6205866560e7f49520c1334aa8db2f419f83"},
    "rustc_dep_info":{"commit":RUST_RELEASE_COMMIT,"path":"compiler/rustc_interface/src/passes.rs","git_blob":"ddfec9f886a6abba2b013c52d0412feb4506bd3c","sha256":"d41ae55bb8b63be4c1f73f5016effb2b9f9c08ed76fce95777c2b53436fd7ff5"},
}
PRIOR_RULE_SHA={"debug":"84ec5461e5303a560c0a5a49cce0381f3c4a78cd8d56fc50dadc6d3fa4b19474",
                "release":"8adc897196e6db6c344ae83420f4d20a4c2bde5f8a6e4926c178634cda081cc1"}

PRIOR_ARTIFACT_ID=17992889815
PRIOR_ARTIFACT_BYTES=10666401
PRIOR_ARTIFACT_SHA="dd15f0d520f00cd3c7710313179290a7c6d571b86e24accb4f0f87e6d3a3f94f"
PRIOR_HEAD="f72e007e1be4a0c122dbe9ae2456e8f015451fbc"
PRIOR_TREE="3ec5d9d635fa3cb8ef582c2acb238073edf2ac7d"
OVERLAY_RECEIPT={"bytes":34940,"sha256":"67d845f8a88c693cdb36eb0d9d589cd0d59f854480bf7bcefc6c2ebc6212c1d0"}
NATIVE_SHA="ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363"
EMPTY_SHA="e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
LOCAL_PACKAGE="rg_valuelog_strip_fragment"
LOCAL_SOURCE="testdata/typed_ir/treedb_readonly_vlog_generated_strip"
LOCAL_FILES={
  "endian-read-fragment.json": {
    "bytes": 184447,
    "sha256": "98ace95d3393050c225a12e5128b25325963e659eff4e6036627a8eae75912d1"
  },
  "go_callable.rs": {
    "bytes": 4908,
    "sha256": "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"
  },
  "go_fmt_scalar.rs": {
    "bytes": 77657,
    "sha256": "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"
  },
  "go_interface.rs": {
    "bytes": 21738,
    "sha256": "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
  },
  "go_interface_std.rs": {
    "bytes": 27581,
    "sha256": "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"
  },
  "go_memory.rs": {
    "bytes": 29410,
    "sha256": "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
  },
  "go_memory_types.rs": {
    "bytes": 82,
    "sha256": "d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1"
  },
  "method.rs": {
    "bytes": 9013,
    "sha256": "832e5dafd99133ce5078745021896f1541b03c285976ce84e293d78a2c954b40"
  },
  "Cargo.toml": {
    "bytes": 151,
    "sha256": "416ef28a61b2866ab9e2c1f87a77cecbba8d568426a3f76bb0ce7dcd28d9e8d0"
  },
  "lib.rs": {
    "bytes": 3117,
    "sha256": "41765429d2c61450e05caff228e9943b63763ec9f4ac08fa7993cfddf33947fb"
  },
  "PROVENANCE.json": {
    "bytes": 4498,
    "sha256": "a3a5a94e45a8ce37c255dd504a866fc8be435f63aa7bfc6a413c085ac824972d"
  },
  "RUNTIME-QUALIFICATION.json": {
    "bytes": 3750,
    "sha256": "58815d503f3fdd8173182bf8c51e419e37cc61873ec5b56b31e9f71934e63801"
  }
}

def need(ok,message):
    if not ok:raise ValueError(message)

def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def physical(path):
    path=Path(path)
    need(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"different exact physical regular input")
    return path

def pure(name):
    need(isinstance(name,str) and name and "\\" not in name and "\x00" not in name and not any(c.isspace() for c in name),
         "different unescaped dependency path token")
    path=PurePosixPath(name)
    need(".." not in path.parts and str(path)==name,"noncanonical dependency path token")
    return path

def dependency_path(token):
    if token.startswith("./"):token=token[2:]
    return pure(token)

def exact_rule(dep,library,base,expected):
    text=dep.decode("utf-8")
    need(len(dep)<=1<<20 and "\r" not in text,"different bounded actual dep-info representation")
    def resolve(token):
        path=dependency_path(token)
        return path if path.is_absolute() else base/path
    rules=[]
    for line in text.splitlines():
        if ": " not in line:continue
        target,values=line.split(": ",1)
        # One authenticated workspace root applies to the entire raw
        # rule. Never use the package directory or target's parent as
        # an alternate interpretation for individual relative tokens.
        if resolve(target)==library:rules.append((line,values.split()))
    need(len(rules)==1,"missing unique actual linked-library artifact dependency rule under workspace convention")
    rule,tokens=rules[0]
    need(tokens and len(tokens)==len(set(tokens)),"duplicate or missing actual library prerequisites")
    resolved=[resolve(token) for token in tokens]
    need(len(resolved)==len(set(resolved)),"ambiguous duplicate actual library prerequisite")
    need(set(resolved)==expected,"different exact complete linked-library prerequisite set under workspace convention")
    return rule,sorted(resolved)

def retained_process(member,tag):
    request_raw=member(tag+".request.json",1<<20);request=json.loads(request_raw)
    status_raw=member(tag+".status.json",1<<20);status=json.loads(status_raw)
    stdout=member(tag+".stdout",16<<20);stderr=member(tag+".stderr",16<<20)
    need(isinstance(request,dict) and set(request)=={"argv","cwd","environment"} and
         isinstance(request["argv"],list) and request["argv"] and all(isinstance(x,str) and x for x in request["argv"]) and
         pure(request["cwd"]).is_absolute() and isinstance(request["environment"],dict) and
         all(isinstance(k,str) and isinstance(v,str) for k,v in request["environment"].items()) and
         status.get("exit")==0 and status.get("stdout")==pin(stdout) and status.get("stderr")==pin(stderr),
         "different exact retained successful subprocess request/status/stream custody: "+tag)
    evidence={"request":pin(request_raw),"status":pin(status_raw),"stdout":pin(stdout),"stderr":pin(stderr)}
    return request,stdout,evidence

def exact_compiler_version(raw,name,commit):
    lines=raw.decode("utf-8").splitlines()
    need(lines and re.fullmatch(re.escape(name)+r" 1\.93\.1 \("+commit[:9]+r" [0-9]{4}-[0-9]{2}-[0-9]{2}\)",lines[0]) is not None and
         [x for x in lines if x.startswith("commit-hash: ")]==["commit-hash: "+commit] and
         [x for x in lines if x.startswith("host: ")]==["host: x86_64-unknown-linux-gnu"],
         "different actual retained pinned compiler release commit: "+name)

def verified_workspace_convention(mode,member,lib,root_event,library,crate,local,build_request):
    env=build_request["environment"]
    names={"PATH","HOME","CARGO_HOME","RUSTC","TMPDIR","LC_ALL","TZ","RUSTUP_TOOLCHAIN","CARGO_TARGET_DIR","CARGO_NET_OFFLINE"}
    need(set(env)==names and env["LC_ALL"]=="C" and env["TZ"]=="UTC" and
         env["RUSTUP_TOOLCHAIN"]=="1.93.1" and env["CARGO_NET_OFFLINE"]=="true" and
         all(pure(env[name]).is_absolute() for name in ("PATH","HOME","CARGO_HOME","RUSTC","TMPDIR","CARGO_TARGET_DIR")),
         "different exact sanitized retained compiler environment; no wrappers/remap overrides")
    target=pure(env["CARGO_TARGET_DIR"])
    flags=["--release"] if mode=="release" else []
    argv=build_request["argv"];cargo=pure(argv[0]);binname=root_event["target"]["name"]
    need(cargo.is_absolute() and pure(build_request["cwd"])==crate and
         argv==[str(cargo),"build","--bin",binname,"--offline","--locked","--message-format=json-render-diagnostics",*flags] and
         library.parent.parent.parent==target and pure(root_event["executable"])==target/mode/binname,
         "different actual retained Cargo request/target directory (no -Z root-dir or remap flags)")
    cargo_req,cargo_ver,cargo_proof=retained_process(member,"cargo-version")
    rust_req,rust_ver,rust_proof=retained_process(member,"rustc-version")
    meta_req,meta_raw,meta_proof=retained_process(member,"cargo-metadata")
    need(cargo_req["argv"]==[str(cargo),"--version","--verbose"] and rust_req["argv"]==[env["RUSTC"],"--version","--verbose"] and
         meta_req["argv"]==[str(cargo),"metadata","--locked","--offline","--format-version","1"] and
         pure(meta_req["cwd"])==crate and cargo_req["environment"]==rust_req["environment"]==meta_req["environment"]==env and
         cargo_req["cwd"]==rust_req["cwd"],
         "different retained actual compiler/metadata command environment")
    exact_compiler_version(cargo_ver,"cargo",CARGO_RELEASE_COMMIT)
    exact_compiler_version(rust_ver,"rustc",RUST_RELEASE_COMMIT)
    config_raw=member("CARGO-OFFLINE-CONFIG.toml",1<<20);config=tomllib.loads(config_raw.decode())
    need(set(config)=={"source","net"} and config["net"]=={"offline":True} and
         set(config["source"])=={"crates-io","vendored-sources"} and
         config["source"]["crates-io"]=={"replace-with":"vendored-sources"} and
         set(config["source"]["vendored-sources"])=={"directory"} and
         pure(config["source"]["vendored-sources"]["directory"]).is_absolute(),
         "different authored Cargo offline config; no wrapper, dep-info basedir or remap override")
    metadata=json.loads(meta_raw)
    need(isinstance(metadata,dict) and metadata.get("workspace_root")==str(crate) and metadata.get("target_directory")==str(target) and
         isinstance(metadata.get("packages"),list) and isinstance(metadata.get("workspace_members"),list),
         "different actual Cargo workspace/target metadata")
    def package(event,path):
        rows=[p for p in metadata["packages"] if p.get("manifest_path")==str(path)]
        need(len(rows)==1 and rows[0].get("source") is None and rows[0].get("id")==event.get("package_id") and
             event.get("target") in rows[0].get("targets",[]),"different actual Cargo path dependency manifest/source/target")
        return rows[0]
    root=package(root_event,crate/"Cargo.toml");pkg=package(lib,local/"Cargo.toml")
    need(root["id"] in metadata["workspace_members"] and local.parent==crate and
         pure(lib["target"]["src_path"])==local/"lib.rs" and pure(lib["target"]["src_path"]).is_relative_to(crate) and
         pkg.get("name")==LOCAL_PACKAGE,
         "different actual path-package source within authenticated workspace root")
    evidence={"relative_base":"single_pinned_cargo_rustc_workspace_root","workspace_root_sha256":sha(str(crate).encode()),
              "target_directory_sha256":sha(str(target).encode()),"rustc_process_cwd_scope":"pinned Cargo path_args/add_path_args convention joined to actual retained path package, not an independently observed process cwd",
              "cargo_release_commit":CARGO_RELEASE_COMMIT,"rust_release_commit":RUST_RELEASE_COMMIT,
              "cargo_version":cargo_proof,"rustc_version":rust_proof,"cargo_metadata":meta_proof,
              "authored_offline_config":pin(config_raw),"exact_no_wrapper_remap_or_root_dir_request_flags":True}
    return crate,evidence

def read_artifact(path):
    a=physical(path)
    need(a.stat().st_size==PRIOR_ARTIFACT_BYTES,"different retained proof ZIP size")
    raw=a.read_bytes();need(sha(raw)==PRIOR_ARTIFACT_SHA,"different retained proof ZIP bytes")
    z=zipfile.ZipFile(io.BytesIO(raw))
    rows=z.infolist();need(0<len(rows)<=30000 and len({r.filename for r in rows})==len(rows),"different bounded unique proof ZIP inventory")
    members={}
    total=0
    for row in rows:
        name=row.filename.rstrip("/") if row.is_dir() else row.filename
        p=pure(name);need(not p.is_absolute() and p.parts and "." not in p.parts and not row.flag_bits&1,"unsafe retained proof member")
        mode=stat.S_IFMT(row.external_attr>>16)
        need(mode in ((0,stat.S_IFDIR) if row.is_dir() else (0,stat.S_IFREG)) and 0<=row.file_size<=256*1024*1024,
             "different regular bounded retained proof member")
        total+=row.file_size;need(total<=1024*1024*1024,"retained proof member extent exceeds bound")
        if not row.is_dir():members[name]=row
    need("RESULT.json" in members and "ACTUAL-EXPLICIT-HAND-OVERLAY.json" in members and "STOP.json" not in members,
         "different exact prior successful proof member scope")
    def member(name,limit=64*1024*1024):
        need(name in members and members[name].file_size<=limit,"missing bounded exact retained proof member "+name)
        body=z.read(members[name]);need(len(body)==members[name].file_size,"different retained proof member extent")
        return body
    return z,member

def verify_profile(mode,row,member,expected_files,overlay_census):
    dep=member(mode+"-generated-library.d",1<<20)
    need(pin(dep)==row["actual_library_dep_info"],"different reported retained library dep-info digest")
    root_dep=member(mode+"-runnable.d",1<<20)
    need(pin(root_dep)==row["actual_dep_info"],"different reported retained runnable dep-info digest")
    build_request,build,build_evidence=retained_process(member,mode+"-runnable-build")
    events=[json.loads(line) for line in build.splitlines()]
    libs=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("target",{}).get("name")==LOCAL_PACKAGE and x["target"].get("kind")==["lib"]]
    need(len(libs)==1,"different unique actual generated library compiler artifact")
    lib=libs[0];manifest=pure(lib["manifest_path"]);local=manifest.parent;crate=local.parent
    need(manifest.is_absolute() and manifest.name=="Cargo.toml" and local.name=="generated-strip" and
         pure(lib["target"]["src_path"])==local/"lib.rs" and lib.get("features")==[],"different exact actual uninstrumented generated library target")
    paths=[pure(path) for path in lib["filenames"] if path.endswith(".rlib")]
    need(len(paths)==1 and paths[0].is_absolute() and paths[0].parent.name=="deps" and paths[0].parent.parent.name==mode and
         re.fullmatch(r"librg_valuelog_strip_fragment-[0-9a-f]+\.rlib",paths[0].name),"different exact actual linked Rust library artifact")
    library=paths[0]
    roots=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")]
    need(len(roots)==1 and roots[0].get("fresh") is False and isinstance(roots[0].get("executable"),str) and pure(roots[0]["executable"]).is_absolute() and pure(roots[0]["executable"]).parent==library.parent.parent and
         len([x for x in events if x.get("reason")=="build-finished" and x.get("success") is True])==1,
         "different retained root binary/compiler artifact relationship")
    base,convention=verified_workspace_convention(mode,member,lib,roots[0],library,crate,local,build_request)
    expected={local/name for name in expected_files}
    rule,resolved_paths=exact_rule(dep,library,base,expected)
    resolved=sorted(p.relative_to(local).as_posix() for p in resolved_paths)
    need(resolved==sorted(expected_files) and sha(rule.encode())==PRIOR_RULE_SHA[mode],"different exact prior actual linked-library rule/prerequisites")
    for name in resolved:
        need(overlay_census["generated-strip/"+name]==expected_files[name],"different exact prior physical source custody")
    # Copies only: the previously measured raw rule is unchanged.
    # A uniformly workspace-relative spelling is accepted, while a
    # mixed package-relative token, alias duplicate, and target-parent
    # assumption must be refused under the single established base.
    target=rule.split(": ",1)[0]
    relative=[p.relative_to(base).as_posix() for p in resolved_paths]
    uniform=target+": "+" ".join(relative)
    def replaced(line):return dep.replace(rule.encode(),line.encode(),1)
    need(exact_rule(replaced(uniform),library,base,expected)[1]==resolved_paths,"different uniform workspace-relative control")
    mixed=relative[0].split("/",1)[1]
    need((local/mixed) in expected and (base/mixed) not in expected,"different actual mixed-base control geometry")
    def refused(label,raw,want):
        try:exact_rule(raw,library,base,expected)
        except ValueError as exc:need(str(exc)==want,"different exact "+label+" refusal");return True
        raise ValueError("unexpected "+label+" accepted")
    set_failure="different exact complete linked-library prerequisite set under workspace convention"
    target_failure="missing unique actual linked-library artifact dependency rule under workspace convention"
    mixed_ok=refused("mixed base",replaced(target+": "+" ".join([mixed,*relative[1:]])),set_failure)
    alias_ok=refused("ambiguous duplicate spelling",replaced(uniform+" "+str(resolved_paths[0])),"ambiguous duplicate actual library prerequisite")
    extra_ok=refused("extra prerequisite",replaced(rule+" "+str(local/"unexpected_unowned.rs")),set_failure)
    target_ok=refused("wrong artifact target",replaced(target+".other"+rule[len(target):]),target_failure)
    target_parent_ok=refused("target-parent base",replaced(library.name+rule[len(target):]),target_failure)
    return {"mode":mode,"actual_library_artifact_basename":library.name,"prior_library_artifact":row["actual_linked_generated_library"],
            "actual_dep_info":pin(dep),"exact_target_rule_sha256":sha(rule.encode()),"exact_prerequisites":{n:expected_files[n] for n in resolved},
            "actual_build":build_evidence,"path_convention":convention,"uniform_workspace_relative_control":True,"mixed_base_refused":mixed_ok,
            "ambiguous_duplicate_refused":alias_ok,"extra_prerequisite_refused":extra_ok,"wrong_artifact_target_refused":target_ok,
            "target_parent_base_refused":target_parent_ok}

def main():
    p=argparse.ArgumentParser();p.add_argument("--artifact",required=True);p.add_argument("--repository",required=True);p.add_argument("--out",required=True);a=p.parse_args()
    repo=Path(a.repository)
    need(repo.is_absolute() and repo.resolve(strict=True)==repo and repo.is_dir(),"different actual repository")
    out=Path(a.out)
    need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_symlink(),"output must be fresh and physical")
    staged=Path(tempfile.mkdtemp(prefix=".strip-library-deps-stage-",dir=out.parent))
    report={"schema":"rg-retained-generated-strip-linked-library-dep-info-convention/v2","prior_head":PRIOR_HEAD,"prior_tree":PRIOR_TREE,
            "prior_artifact":{"id":PRIOR_ARTIFACT_ID,"bytes":PRIOR_ARTIFACT_BYTES,"sha256":PRIOR_ARTIFACT_SHA},
            "source_compiler_reexecuted":False,"native_reexecution":False,"rust_build_or_execution_replayed":False,"raw_zip_durable":False,
            "outcome":"incomplete","pinned_path_convention_sources":PATH_CONVENTION_SOURCES}
    try:
        z,member=read_artifact(Path(a.artifact))
        with z:
            result_raw=member("RESULT.json",4<<20);result=json.loads(result_raw)
            need(result.get("status")=="PASS" and result.get("schema")=="rg-original-projected-get-explicit-generated-strip-overlay-offline-parity/v1" and
                 result.get("original_runtime_parity") is True and result.get("actual_frozen_database_immutable") is True and
                 result.get("source_compiler_reexecuted") is False and result.get("native_reexecution") is False and result.get("actual_overlay_receipt")==OVERLAY_RECEIPT,
                 "different exact retained successful original hybrid result")
            overlay_raw=member("ACTUAL-EXPLICIT-HAND-OVERLAY.json",1<<20)
            need(pin(overlay_raw)==OVERLAY_RECEIPT,"different exact previous actual hand-overlay source census")
            overlay=json.loads(overlay_raw)
            need(overlay.get("schema")=="rg-explicit-retained-compiled-hand-overlay/v1" and overlay.get("actual_local_library_files")==LOCAL_FILES and
                 overlay.get("current_generated_root_and_other_prior_files_unchanged") is True,"different exact durable local library source roster")
            for name,want in LOCAL_FILES.items():
                data=physical(repo/LOCAL_SOURCE/name).read_bytes()
                need(pin(data)==want,"different exact durable generated Git source file")
            expected={name:want for name,want in LOCAL_FILES.items() if name.endswith(".rs")}
            need(len(expected)==8,"different library Rust source roster")
            profiles=result.get("profiles")
            need(isinstance(profiles,list) and [row.get("mode") for row in profiles]==["debug","release"] and
                 all(row.get("runtime_stderr")=={"bytes":2013481,"sha256":NATIVE_SHA} and row.get("runtime_stdout")=={"bytes":0,"sha256":EMPTY_SHA} and
                     row.get("actual_linked_prior_rust_paths")==170 and row.get("actual_linked_local_library_rust")==8 for row in profiles),
                 "different retained actual bounded transcript observations")
            report["prior_result_sha256"]=sha(result_raw)
            report["prior_runtime_transcript"]={"original_native_rows":4405,"bytes_each_profile":2013481,"sha256_each_profile":NATIVE_SHA,"already_measured":True}
            report["profiles"]=[verify_profile(row["mode"],row,member,expected,overlay["actual_complete_physical_census"]) for row in profiles]
        report["outcome"]="retained_exact_linked_generated_library_workspace_convention_verified_no_execution"
        with (staged/"RESULT.json").open("x") as handle:json.dump(report,handle,indent=2,sort_keys=True);handle.write("\n")
        result_sha=sha((staged/"RESULT.json").read_bytes())
        need(not out.exists() and not out.is_symlink() and {x.name for x in staged.iterdir()}=={"RESULT.json"},"different success-only evidence output")
        staged.rename(out)
        print(json.dumps({"result_sha256":result_sha,**report},sort_keys=True))
    except Exception as exc:
        print(json.dumps({"outcome":"retained_library_dependency_proof_refused","first_reason":str(exc),"source_compiler_reexecuted":False,
                          "native_reexecution":False,"rust_build_or_execution_replayed":False},sort_keys=True))
        raise
    finally:
        if staged.exists():shutil.rmtree(staged)

if __name__=="__main__":main()
