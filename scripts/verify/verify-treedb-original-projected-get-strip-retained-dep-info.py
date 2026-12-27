#!/usr/bin/env python3
"""Verify only retained exact actual generated-strip library dep-info; no builds or execution."""
import argparse
import hashlib
import io
import json
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import tempfile
import zipfile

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
    while token.startswith("./"):token=token[2:]
    return pure(token)

def rejoin_token(token,crate,local,expected):
    path=dependency_path(token)
    candidates={path} if path.is_absolute() else {crate/path,local/path}
    found=candidates&expected
    need(len(found)==1,"unexpected or ambiguous linked-library prerequisite")
    return next(iter(found))

def exact_rule(dep,library,crate,local,expected):
    text=dep.decode("utf-8")
    need(len(dep)<=1<<20 and "\r" not in text,"different bounded actual dep-info representation")
    rules=[]
    for line in text.splitlines():
        if ": " not in line:continue
        target,values=line.split(": ",1)
        # Bind only the actual reported .rlib target. Other rules confer no grant.
        target_path=dependency_path(target)
        candidates={target_path} if target_path.is_absolute() else {crate/target_path,local/target_path,library.parent/target_path}
        if library in candidates:rules.append((line,values.split()))
    need(len(rules)==1,"missing unique actual linked-library artifact dependency rule")
    rule,tokens=rules[0]
    need(tokens and len(tokens)==len(set(tokens)),"duplicate or missing actual library prerequisites")
    resolved=[rejoin_token(n,crate,local,expected) for n in tokens]
    need(len(resolved)==len(set(resolved)) and set(resolved)==expected,"different exact complete linked-library prerequisite set")
    return rule,sorted(p.relative_to(local).as_posix() for p in resolved)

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
    build=member(mode+"-runnable-build.stdout",16<<20)
    build_status=json.loads(member(mode+"-runnable-build.status.json",1<<20))
    need(build_status.get("exit")==0 and build_status.get("stdout")==pin(build),"different retained actual successful build compiler-event transcript")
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
    expected={local/name for name in expected_files}
    rule,resolved=exact_rule(dep,library,crate,local,expected)
    need(resolved==sorted(expected_files),"different exact durable library prerequisites")
    for name in resolved:
        need(overlay_census["generated-strip/"+name]==expected_files[name],"different exact prior physical source custody")
    # Copies only: no prior compiler or source/runtime work re-executed.
    wrong=dep.replace(rule.encode(),(rule+" "+str(local/"unexpected_unowned.rs")).encode(),1)
    try:exact_rule(wrong,library,crate,local,expected)
    except ValueError as e:need(str(e)=="unexpected or ambiguous linked-library prerequisite","different extra prerequisite refusal")
    else:raise ValueError("unexpected extra prerequisite accepted")
    target=rule.split(": ",1)[0]
    wrong_target=dep.replace(rule.encode(),(target+".other"+rule[len(target):]).encode(),1)
    try:exact_rule(wrong_target,library,crate,local,expected)
    except ValueError as e:need(str(e)=="missing unique actual linked-library artifact dependency rule","different wrong target rule refusal")
    else:raise ValueError("wrong artifact target rule accepted")
    return {"mode":mode,"actual_library_artifact_basename":library.name,"prior_library_artifact":row["actual_linked_generated_library"],
            "actual_dep_info":pin(dep),"exact_target_rule_sha256":sha(rule.encode()),"exact_prerequisites":{n:expected_files[n] for n in resolved},
            "extra_prerequisite_refused":True,"wrong_artifact_target_refused":True}

def main():
    p=argparse.ArgumentParser();p.add_argument("--artifact",required=True);p.add_argument("--repository",required=True);p.add_argument("--out",required=True);a=p.parse_args()
    repo=Path(a.repository)
    need(repo.is_absolute() and repo.resolve(strict=True)==repo and repo.is_dir(),"different actual repository")
    out=Path(a.out)
    need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_symlink(),"output must be fresh and physical")
    staged=Path(tempfile.mkdtemp(prefix=".strip-library-deps-stage-",dir=out.parent))
    report={"schema":"rg-retained-generated-strip-linked-library-dep-info/v1","prior_head":PRIOR_HEAD,"prior_tree":PRIOR_TREE,
            "prior_artifact":{"id":PRIOR_ARTIFACT_ID,"bytes":PRIOR_ARTIFACT_BYTES,"sha256":PRIOR_ARTIFACT_SHA},
            "source_compiler_reexecuted":False,"native_reexecution":False,"rust_build_or_execution_replayed":False,"raw_zip_durable":False,
            "outcome":"incomplete"}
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
        report["outcome"]="retained_exact_linked_generated_library_prerequisites_verified_no_execution"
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
