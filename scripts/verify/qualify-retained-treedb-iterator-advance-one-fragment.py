#!/usr/bin/env python3
"""Compile only the retained, authenticated generated original advanceOne source.
No Go compiler, source translator, native application, cut execution or Rust
executable is run. The prior generated source is rejoined to its exact original
tracked source bytes and typed structural receipts before Go-free rustc.
"""
import argparse
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import zipfile

parent=Path(__file__).resolve(strict=True).parent
prior_path=parent/"qualify-treedb-iterator-advance-one-private-root.py"
prior_raw=prior_path.read_bytes()
if prior_path.is_symlink() or hashlib.sha1(b"blob "+str(len(prior_raw)).encode()+b"\x00"+prior_raw).hexdigest()!="365bc5f77aa49ae38302d3d6ffb1953217439c74":
    raise ValueError("different exact qualified retained-source verifier")
spec=importlib.util.spec_from_file_location("qualified_advance_one_source_verifier",prior_path)
if spec is None or spec.loader is None:raise ValueError("missing exact retained source verifier")
prior=importlib.util.module_from_spec(spec);spec.loader.exec_module(prior)
common=prior.common
need,physical,sha,git,call,save,original_receipt,full_custody,verify_selected_local_tree,first_reject,bounded_json=(
    getattr(prior,n) for n in ("need","physical","sha","git","call","save","original_receipt","full_custody","verify_selected_local_tree","first_reject","bounded_json"))
tracked_compiler_asset=common.tracked_compiler_asset
ProbeError=prior.ProbeError
ARTIFACT=17996550151
ARCHIVE_BYTES=303460
ARCHIVE_SHA="a7ae4b466c52782757cbabf361d55503090d950a93184ad859783dcf01f11a35"
RESULT_SHA="de5baa77e75b01c476e8f9a009dcb14cabb94f4f3ed58b3bac69f00092437649"
DIAGNOSTICS_SHA="d443f84d31f18a5d991aa2e589b655bc6a706950b902d0c14a57267b03f5813d"
SOURCE_RESULT="original_advance_one_private_root_fragment_rendered"
FRAGMENT_PINS={"rust_sha256":"c2db66f465334e941f49bf791623e43b12131547ac44df0c96e7c7e9bd40c454",
               "rust_types_sha256":"99c5690374084d30224a049141fd8f14642b19980323e82e535c1a2007c5ee03",
               "cut_trait_sha256":"cb6c48c47e2c3a7cc92993b19d598c73db3aa32b808b8021fa1a21e71da025c6"}
MEMBERS={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr"}

def read_exact_archive(archive,out):
    need(archive.stat().st_size==ARCHIVE_BYTES,"different exact prior source-only artifact extent")
    with archive.open("rb") as stream:raw_archive=stream.read(ARCHIVE_BYTES+1)
    need(len(raw_archive)==ARCHIVE_BYTES and sha(raw_archive)==ARCHIVE_SHA,"different exact prior source-only artifact bytes")
    retained=out/"retained";retained.mkdir(mode=0o700)
    data={}
    with zipfile.ZipFile(io.BytesIO(raw_archive),"r") as z:
        rows=z.infolist()
        need(len(rows)==len(MEMBERS) and {r.filename for r in rows}==MEMBERS and
             all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and 0<=r.file_size<=8<<20 and
                 not(r.flag_bits&1) and r.compress_type in (zipfile.ZIP_STORED,zipfile.ZIP_DEFLATED) for r in rows) and
             sum(r.file_size for r in rows)<=16<<20,"different complete bounded exact source evidence member roster")
        for row in rows:
            raw=z.read(row)
            need(len(raw)==row.file_size,"different physical retained source artifact member")
            data[row.filename]=raw
            with (retained/row.filename).open("xb") as h:h.write(raw)
    need(sha(data["RESULT.json"])==RESULT_SHA and sha(data["diagnostics.json"])==DIAGNOSTICS_SHA,
         "different independently measured retained source evidence members")
    return retained,data

def reauthenticate(archive,source,out,report):
    retained,data=read_exact_archive(archive,out)
    result=json.loads(data["RESULT.json"])
    need(result.get("outcome")==SOURCE_RESULT and result.get("native_original_executed") is False and
         result.get("rust_application_built_or_executed") is False and result.get("diagnostics_sha256")==DIAGNOSTICS_SHA and
         result.get("local_status")=="local_ir_checked" and result.get("compiler_stage")=="source",
         "different actual prior source-only gate result")
    source_receipt=original_receipt(source)
    need(source_receipt==result["original"] and git(source,"status","--porcelain=v1","--untracked-files=all")==b"",
         "different exact original tracked source checkout")
    need(not (source/prior.COMMAND).exists() and not (source/prior.COMMAND).parent.exists(),"different fresh source-only reachability paths")
    (source/prior.COMMAND).parent.mkdir(mode=0o700)
    for path,raw in prior.ADDITIONS.items():
        with (source/path).open("xb") as h:h.write(raw)
    full_custody(source,source_receipt)
    selection=result["selection"]
    pins=verify_selected_local_tree(source,selection["local_source_pins"])
    need(pins==result["selected_local_tree"],"different actual retained selected tracked source custody")
    streams=result["compiler"]
    proc=subprocess.CompletedProcess([],streams["status"],data["translate.stdout"],data["translate.stderr"])
    need(proc.returncode==2 and sha(proc.stdout)==streams["stdout_sha256"] and sha(proc.stderr)==streams["stderr_sha256"] and len(proc.stdout)==streams["stdout_bytes"] and len(proc.stderr)==streams["stderr_bytes"],
         "different authenticated prior source-only translator stream receipt")
    reject=first_reject(proc)
    need(reject is not None and reject==result["first_reject"],"different retained actual first source rejection")
    actual={"first_reject":reject}
    outcome=prior.observe_private_root(retained/"diagnostics.json",reject,selection,source_receipt,actual,source,True)
    need(outcome==SOURCE_RESULT and actual["diagnostics_sha256"]==DIAGNOSTICS_SHA and
         all(actual.get(k)==result.get(k) for k in ("checked_source","focus","local_status","local_failure","local_ir","read_receipts","fragment","compiler_stage")),
         "different independently rejoined retained private root receipt")
    typed,digest=bounded_json(retained/"diagnostics.json")
    need(digest==DIAGNOSTICS_SHA,"different re-read retained source receipt")
    fragment=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]["fragment"]
    need(all(fragment.get(k)==v for k,v in FRAGMENT_PINS.items()) and fragment["rust_symbol"]=="s_1_g_advanceOne" and
         len(fragment["cuts"])==3 and len(fragment["error_read_cuts"])==1 and fragment["named_error_result"]["result_index"]==2,
         "different exact independently measured generated advanceOne body/types/trait")
    full_custody(source,source_receipt)
    report["retained_source"]={"artifact":ARTIFACT,"archive_bytes":ARCHIVE_BYTES,"archive_sha256":ARCHIVE_SHA,"result_sha256":RESULT_SHA,
        "diagnostics_sha256":DIAGNOSTICS_SHA,"member_pins":{k:sha(v) for k,v in data.items()},"fragment":actual["fragment"],"selected_local_tree":pins}
    return fragment,source_receipt,selection,pins

def compile_advance_fragment(fragment,compiler_source,rustc,out,env,proof):
    need(fragment["status"]=="fragment_rendered","private compile requires generated source")
    src=out/"private-rust-src";build=out/"private-rust-build"
    src.mkdir(mode=0o700);build.mkdir(mode=0o700)
    need(not any(c.isspace() for c in str(src)+str(build)),"private direct rustc dep-info supports physical paths without whitespace")
    exact_sources={
        "root.rs":fragment["rust_fragment"].encode(),
        "go_memory_types.rs":fragment["rust_types"].encode(),
        "go_root_cut_abi.rs":fragment["cut_trait_rust"].encode(),
    }
    for row in fragment["runtime_assets"]:
        name=row["path"]
        if name=="go_memory.rs":raw=tracked_compiler_asset(compiler_source,"internal/compiler/runtime/go_memory.rs")
        elif name=="go_callable.rs":raw=tracked_compiler_asset(compiler_source,"internal/compiler/runtime/typed_ir_callable.rs")
        elif name=="typed_ir_runtime.rs":
            data=tracked_compiler_asset(compiler_source,"internal/compiler/typed_ir_rust.go")
            anchor=b"const typedIRRustRuntime = `"
            need(data.count(anchor)==1,"different embedded runtime source")
            raw=data.split(anchor,1)[1].split(b"`",1)[0]
        else:raise ProbeError("unexpected requested runtime asset")
        need(sha(raw)==row["sha256"],"different actual emitted runtime asset digest: "+name)
        exact_sources[name]=raw
    # This is not a hand implementation or executable witness. Every
    # unresolved trait method explicitly refuses, and no Rust code runs.
    # The concrete type forces the generated generic root to compile
    # and monomorphize in both debug and optimized library profiles.
    def rust_ret(items):
        t=[x["rust_type"] for x in items]
        return "()" if not t else (t[0] if len(t)==1 else "(" + ", ".join(t) + ")")
    lines=["pub struct RefuseCuts;","impl crate::go_root_cut_abi::RootCuts for RefuseCuts {"]
    for cut in fragment["cuts"]:
        args=(["receiver: "+cut["receiver"]["rust_type"]] if cut.get("receiver") else [])+[f"arg_{i}: "+arg["rust_type"] for i,arg in enumerate(cut["params"])]
        lines.append("    fn "+cut["rust_name"]+"("+", ".join(args)+") -> "+rust_ret(cut["results"])+" { panic!(\"unimplemented private compile-only cut\") }")
    error_cuts=fragment["error_read_cuts"]
    need(len(error_cuts)==1,"different exact independent error-read compile cut")
    for cut in error_cuts:
        lines.append("    fn "+cut["rust_name"]+"() -> "+cut["result"]["rust_type"]+" { panic!(\"unimplemented private compile-only error read\") }")
    lines.append("}")
    formals=["receiver: "+fragment["receiver"]["rust_type"]]+[f"arg_{i}: "+row["rust_type"] for i,row in enumerate(fragment.get("params",[]))]
    values=["receiver"]+[f"arg_{i}" for i,_ in enumerate(fragment.get("params",[]))]
    lines.append("pub fn compile_only_instantiate("+", ".join(formals)+") -> "+rust_ret(fragment.get("results",[]))+" { crate::root::"+fragment["rust_symbol"]+"::<RefuseCuts>("+", ".join(values)+") }")
    exact_sources["compile_refusal.rs"]=("\n".join(lines)+"\n").encode()
    modules=[name[:-3] for name in sorted(exact_sources)]
    exact_sources["lib.rs"]=("#![allow(non_snake_case, non_camel_case_types, unused_mut, unused_variables, unused_assignments, dead_code, unused_imports)]\n"+"".join("pub mod "+m+";\n" for m in modules)).encode()
    for name,data in exact_sources.items():
        with (src/name).open("xb") as f:f.write(data)
    pins={name:sha(raw) for name,raw in exact_sources.items()}
    proof.update({"status":"compiling","source_pins":pins,"refusal_carrier":"compile_only_no_execution","modes":[],"executed":False})
    rust_env={"PATH":"","HOME":env["HOME"],"LC_ALL":"C","TZ":"UTC","TMPDIR":env["TMPDIR"]}
    need(shutil.which("go",path=rust_env["PATH"]) is None,"Go-free private compile path")
    version=call([rustc,"--version","--verbose"],src,rust_env,30)
    need(version.returncode==0 and b"release: 1.93.1" in version.stdout and b"host: x86_64-unknown-linux-gnu" in version.stdout,
         "different exact pinned Rust compiler")
    proof["rustc_version_sha256"]=sha(version.stdout)
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        crate_name="private_advance_one_"+mode
        library=build/("lib"+crate_name+".rlib")
        dep=build/(crate_name+".d")
        result=call([rustc,"--edition=2021","--crate-type=rlib","--crate-name="+crate_name,
                     "-C","opt-level="+level,"-C","debug-assertions="+debug,
                     "--out-dir",str(build),"--emit=link,dep-info","lib.rs"],src,rust_env,240)
        row={"mode":mode,"status":result.returncode,"command":save(result,out,"rust-"+mode),"executed":False}
        proof["modes"].append(row)
        need(result.returncode==0,"actual private generated Rust "+mode+" compile failed; see exact stderr")
        library=physical(library);dep=physical(dep)
        deptext=dep.read_text()
        targets={str(library),str(dep)}
        rules={}
        for line in deptext.splitlines():
            lhs,sep,rhs=line.partition(": ")
            if not sep or lhs not in targets:continue
            need(lhs not in rules,"duplicate actual private rustc output dep-info rule")
            rules[lhs]=rhs.split(" ")
        need(set(rules)==targets and rules[str(library)]==rules[str(dep)],
             "missing or disagreeing actual private rustc output dep-info rules")
        observed=[]
        for word in rules[str(library)]:
            name=Path(word);lexical=Path(os.path.abspath(name if name.is_absolute() else src/name))
            need(lexical.resolve(strict=True)==lexical and lexical.parent==src and lexical.is_file(),"unexpected private Rust source dependency")
            observed.append(lexical.name)
        need(len(observed)==len(set(observed)) and set(observed)==set(pins),"different actual compiled private Rust source prerequisites")
        need(all(sha(physical(src/name).read_bytes())==digest for name,digest in pins.items()),"private Rust source changed while compiling")
        row.update({"library_bytes":library.stat().st_size,"library_sha256":sha(library.read_bytes()),
                    "dependency_sha256":sha(dep.read_bytes()),"linked_source_rows":len(observed)})
    proof["status"]="compiled_generic_root_with_refusal_carrier"
    return proof


def main():
    p=argparse.ArgumentParser()
    p.add_argument("--archive",required=True)
    p.add_argument("--source",required=True)
    p.add_argument("--compiler-source",required=True)
    p.add_argument("--rustc",required=True)
    p.add_argument("--out",required=True)
    args=p.parse_args()
    archive=physical(Path(args.archive));source=physical(Path(args.source),directory=True)
    repo=physical(Path(args.compiler_source),directory=True);rustc=physical(Path(args.rustc))
    out=Path(args.out)
    need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_relative_to(source) and not out.is_relative_to(repo),
         "output must be fresh, physical, and outside original and compiler source")
    out.mkdir(mode=0o700)
    for name in ("home","tmp"):(out/name).mkdir(mode=0o700)
    proof={"schema":"rg-retained-original-advance-one-private-root-compile/v1","outcome":"incomplete",
           "original_source_translation_replayed":False,"native_original_executed":False,"rust_root_executed":False,
           "cut_implementation_authority":False,"error_identity_authority":False,"application_authority":False}
    try:
        fragment,source_receipt,selection,pins=reauthenticate(archive,source,out,proof)
        env={"HOME":str(out/"home"),"TMPDIR":str(out/"tmp")}
        proof["private_compile"]={}
        compile_advance_fragment(fragment,repo,rustc,out,env,proof["private_compile"])
        full_custody(source,source_receipt)
        need(verify_selected_local_tree(source,selection["local_source_pins"])==pins and sha(archive.read_bytes())==ARCHIVE_SHA,
             "changed exact retained input during Go-free compile")
        proof["outcome"]="retained_original_advance_one_private_root_fragment_compiled"
        return 0
    except (ProbeError,OSError,ValueError,KeyError,subprocess.TimeoutExpired,zipfile.BadZipFile,RuntimeError) as e:
        proof["outcome"]="probe_integrity_or_operation_failure";proof["first_reason"]=str(e)
        return 1
    finally:
        result=out/"RESULT.json";result.write_text(json.dumps(proof,sort_keys=True,indent=2)+"\n")
        print(json.dumps(proof|{"result_sha256":sha(result.read_bytes())},sort_keys=True))
if __name__=="__main__":sys.exit(main())
