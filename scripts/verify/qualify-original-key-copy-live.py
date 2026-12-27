#!/usr/bin/env python3
"""Qualify a fresh actual original KeyCopy caller against the frozen DB.

Only the independently selected checked copy declaration and its exact
separate hand read-view lower are used. Source profile assembly reauthenticates
all source/asset rows, but does not build or execute the previous Valid witness.
Native first, then new locked Go-free Rust debug/release; no old executable,
invalid cursor, escaping borrowed view or after-Close observation.
"""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import re
import shutil
import subprocess

FOLDER=Path(__file__).resolve(strict=True).parent
def load_sibling(name,file):
    spec=importlib.util.spec_from_file_location(name,FOLDER/file)
    if spec is None or spec.loader is None:raise ValueError("missing exact component helper "+file)
    result=importlib.util.module_from_spec(spec);spec.loader.exec_module(result);return result
old=load_sibling("maintained_original_input_and_native_helpers","qualify-original-valid-invoke-pair-live.py")
deps=load_sibling("owned_observer_copied_dependency_custody","qualify-owned-observer-dependency-custody.py")
shared=old.shared
require,sha,pin,physical,blob,write,jsonfile,git,source_pin,tracked,census,run=(
    getattr(shared,name) for name in ("require","sha","pin","physical","blob","write","jsonfile","git","source_pin","tracked","census","run"))

KEY="go.method/v1:treedb.dev/internal/tree#Iterator.KeyCopy"
VIEW="go.method/v1:treedb.dev/internal/tree#Iterator.UnsafeKey"
FILE_SHA="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c"
KEY_DECL="384c4a585b8480f92a58601c4c52593d8a22821c9d4308d3983badfecdbd03cd"
KEY_BODY="405a6118a9caeeb055090e6e42950d1090ad8a1c3bfab6a3e9acf21919be0ac4"
VIEW_DECL="e8d68c619c1755de4ebb55dc2c8b36789a67072c7449cb0129db58fb678e8b71"
VIEW_BODY="65660e2a5c6ba70c2d6197c4e552e27826f78941b4aba3f73c297445a4ce43fa"
GENERATED_ABI="b56a2741058684f7e0ac44948d7e81e215b4b6f81bf7eda0a19c76e499a8ab91"
SNAPSHOT_ABI="c9c4b6a358d3e0ccbbbbf4fd505bfd6047a8823b9f7a90cb2d96aaf2025b936a"
BODY_SHA="7b2885e57df2fad922e4432333e8afd3d76607876e978481501b79d1b4134604"
CLASSES_SOURCE=(9532,"7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c")
CLASSES_GIT="befba425cc3bd52048b7997f78f4e5292c77add7"
CLASSES=[0,8,16,24,32,48,64,80,96,112,128,144,160,176,192,208,224,240,256,288,320,352,384,416,448,480,512,576,640,704,768,896,1024,1152,1280,1408,1536,1792,2048,2304,2688,3072,3200,3456,4096,4864,5376,6144,6528,6784,6912,8192,9472,9728,10240,10880,12288,13568,14336,16384,18432,19072,20480,21760,24576,27264,28672,32768]
MEMORY_SHA="5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
ROOT_NAME="original-key-copy-component"
FIXTURE="testdata/typed_ir/treedb_original_iterator_key_copy_component/"
EXPECTED=b"nil alpha/0000 10 16\nreuse alpha/0000 10 24 3 24 165\nalias Xlpha/0000 alpha/0000 88 165\nmove alpha/0001 10 16 alpha/0000 Xlpha/0000 88 165\n"
TEST="TestTypedIRActualOriginalIteratorKeyCopySource"
PACKAGE="example.invalid/go2rust/internal/compiler"

def checked_receipt(source_json,proof):
    raw=physical(source_json)
    rows=[json.loads(line) for line in raw.splitlines()]
    selected=[x for x in rows if x.get("Package")==PACKAGE and x.get("Test")==TEST]
    require(sum(x.get("Action")=="run" for x in selected)==1 and sum(x.get("Action")=="pass" for x in selected)==1 and
        not any(x.get("Action") in ("fail","skip") for x in selected) and
        not any(x.get("Action")=="fail" for x in rows),"different actual original KeyCopy source test status")
    joined="".join(x["Output"] for x in selected if x.get("Action")=="output")
    lines=[l for l in joined.splitlines() if " receipt={" in l]
    require(len(lines)==1 and "checked source-only (Go export-data compilation, not original application execution)" in lines[0] and
        "selected_files=16" in lines[0] and "commit="+old.ORIGINAL in lines[0] and "tree="+old.ORIGINAL_TREE in lines[0],
        "different actual complete original KeyCopy source receipt framing")
    r=json.loads(lines[0].split(" receipt=",1)[1])
    validate_key_candidate(r)
    write(proof/"actual-key-copy-source-test.jsonl",raw);jsonfile(proof/"checked-key-copy-candidate.json",r)
    return r

def validate_key_candidate(r):
    require(r["Declaration"]==KEY and r["ViewDeclaration"]==VIEW and r["FileSHA256"]==r["ViewFileSHA256"]==FILE_SHA and
        r["DeclarationSHA256"]==KEY_DECL and r["BodySHA256"]==KEY_BODY and r["ViewDeclarationSHA256"]==VIEW_DECL and r["ViewBodySHA256"]==VIEW_BODY and
        r["GeneratedABI"]==GENERATED_ABI and r["SnapshotABI"]==SNAPSHOT_ABI and r["GoVersion"]==r["ViewGoVersion"]=="go1.26.0" and
        r["ByteGrowthProfile"]=="independent-go1.26.3-linux-amd64-v1-stock-byte-heap-classes" and
        r["ViewField"]=="currKey" and r["ViewOrdinal"]==13 and r["NeedsIndependentLiveOwnerSnapshot"] is True and
        r["NeedsQualifiedByteGrowth"] is True and sha(r["Rust"].encode())==BODY_SHA,"different measured exact KeyCopy source/ABI binding")

def checked_classes(repo,proof,env,go_tool):
    require(subprocess.check_output([str(go_tool),"env","GOVERSION","GOOS","GOARCH","GOAMD64","CGO_ENABLED"],env=env)==b"go1.26.3\nlinux\namd64\nv1\n0\n",
        "different actual Go growth tool profile")
    goroot=Path(subprocess.check_output([str(go_tool),"env","GOROOT"],env=env,text=True).strip())
    source=goroot/"src/internal/runtime/gc/sizeclasses.go"
    data=physical(source)
    require(pin(data)==CLASSES_SOURCE and blob(data)==CLASSES_GIT,"different pinned Go SDK byte size class source")
    match=re.findall(rb"var SizeClassToSize = \[NumSizeClasses\]uint16\{([^}]+)\}",data)
    require(len(match)==1 and [int(x.strip()) for x in match[0].split(b",")]==CLASSES and len(CLASSES)==68,
        "different actual Go byte allocation size class table")
    memory=tracked(repo,"internal/compiler/runtime/go_memory.rs",shared.RUNTIME_ROWS["go_memory"])
    require(sha(memory)==MEMORY_SHA,"different actual qualified memory kernel")
    write(proof/"actual-go-sizeclasses.go",data)
    jsonfile(proof/"qualified-byte-growth.json",{"go_tool":pin(physical(go_tool)),"go_sizeclass_source":pin(data),"go_sizeclass_blob":blob(data),
        "classes":CLASSES,"memory_kernel":pin(memory),"width":1,"scan":False,"original_old_profile":"not reused","active_byte_growth_only":True})
    return CLASSES

def compose_source(repo,overlay,copied,stage,stage_proof,proof,r,classes):
    # Reauthenticate the selected source author, actual 17-row source roster,
    # complete hand/reader assets and separate replacement custody.  This is
    # source assembly only; no previous Valid compile or app is executed.
    physical_receipt=json.loads(physical(overlay/"physical-source-overlay.json"))
    require(physical_receipt["AuthorizedReplacement"]=={"Module":"vlog_read",
        "OriginalSHA256":"56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71",
        "CandidateSHA256":"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b"} and
        sha(physical(overlay/"src/vlog_read.rs"))==physical_receipt["AuthorizedReplacement"]["CandidateSHA256"],"different independently authorized retained source update")
    old_generated=shared.assemble(repo,overlay,copied,stage,stage_proof)
    profile=json.loads(physical(overlay/"source-authored-candidate-profile.json"))
    rows={x["Source"]["id"]:x for x in profile["Rows"]}
    key,view=rows[KEY],rows[VIEW]
    def exact(row,id,decl,body,mode,hand,policy):
        x=row["Source"]
        require(x["id"]==id and x["owner"]=="child" and x["go_file"]=="internal/tree/iterator.go" and x["go_sha256"]==FILE_SHA and
            x["declaration_sha256"]==decl and x["body_sha256"]==body and x["mode"]==mode and x["hand"]==hand and x["result_policy"]==policy and
            re.fullmatch("[a-f0-9]{64}",x["abi_sha256"]) and row["Active"] is False and row["Disposition"]=="retained_source_only_nonactivated",
            "different separately checked authored source row "+id)
    exact(key,KEY,KEY_DECL,KEY_BODY,"generated_method","","original_generated_owned_copy")
    exact(view,VIEW,VIEW_DECL,VIEW_BODY,"read_view_single","unsafe_key","transient_readonly_observer")
    descriptors={x["declaration"]:x for x in profile["Candidate"]["UnchangedPriorDescriptorCustody"]}
    lower=descriptors[VIEW]
    require(lower["checked_source_abi_sha256"]==view["Source"]["abi_sha256"] and lower["hand"]=="unsafe_key",
        "different independent checked historic hand read-view ABI")
    hand=physical(stage/"src/hand_operations.rs")
    require(hand.count(b"pub(crate) fn unsafe_key(")==1 and b"pub(crate) fn key_copy(" not in hand,
        "different explicit valid-only hand read-view lower, no hand copy implementation")
    require(key["Source"]["abi_sha256"] not in (GENERATED_ABI,SNAPSHOT_ABI) and GENERATED_ABI!=SNAPSHOT_ABI,
        "different original generated intent vs candidate copy/snapshot ABI roles")
    imports=b"\nuse crate::go_memory::Slice;\n"
    body=r["Rust"].encode()
    table=("const QUALIFIED_BYTE_CLASSES: &[usize] = &["+ ", ".join(str(x) for x in classes)+"];\n").encode()
    caller=b"""pub(crate) fn invoke_key_copy(receiver: Child, dst: Slice<u8>) -> Slice<u8> {
    match generated_iterator_key_copy(&receiver, dst, QUALIFIED_BYTE_CLASSES) {
        Outcome::Success(value) => value,
        Outcome::SourceError(_) => panic!("unsupported handwritten copy source error role"),
        Outcome::Unsupported(fault) => panic!("unsupported explicit handwritten copy operation: {:?}", fault),
    }
}
"""
    require(old_generated.count(b"pub(crate) fn invoke(")==1 and b"generated_iterator_key_copy" not in old_generated,"different preserved generated source counterpart")
    result=old_generated+imports+body+table+caller
    start=len(old_generated)+len(imports)
    write(proof/"actual-generated-original-key-copy.rs",result)
    jsonfile(proof/"key-copy-effective-source-candidate.json",{"schema":"go2rust-original-key-copy-component-source-candidate/v1",
        "path":shared.RUST_PATH,"original_key_copy":key["Source"],"original_view":view["Source"],"prior_hand_descriptor":lower,
        "checked_generated_abi":GENERATED_ABI,"independent_snapshot_abi":SNAPSHOT_ABI,
        "generated_body":{"start":start,"end":start+len(body),"pin":pin(body)},
        "generated_caller":{"start":len(result)-len(caller),"end":len(result),"pin":pin(caller)},
        "qualified_class_table":pin(table),"preserved_prior_generated_source":pin(old_generated),"physical_counterpart":pin(result),
        "handoff":{"module":"hand_operations","function":"unsafe_key","pin":pin(hand),"view_escapes":False},
        "all_other_source_rows_unchanged":True,"full_owner_admission":False})
    return result

def rust_copy(repo,original,overlay,minlz,work,db,proof,r,classes,*,root_name=ROOT_NAME,fixture=FIXTURE,rust="rust_key_copy_main.rs",expected=EXPECTED,tag="key-copy",compose=compose_source):
    copied=work/"minlz-source";minlz_rows=deps.copy_minlz(minlz,copied,proof)
    stage=work/"source-stage";stage.mkdir();sp=work/"source-stage-proof";sp.mkdir()
    generated=compose(repo,overlay,copied,stage,sp,proof,r,classes)
    crate=work/"rust-live";crate.mkdir()
    for name in sorted(census(stage/"src")):
        if name=="lib.rs":continue
        if (Path("src")/name).as_posix()==shared.RUST_PATH:
            write(crate/"src"/name,generated)
        else:write(crate/"src"/name,physical(stage/"src"/name))
    require(physical(crate/shared.RUST_PATH)==generated,"different actual composed original counterpart")
    rust_source=tracked(repo,fixture+rust)
    write(crate/"src/main.rs",rust_source);write(proof/("fresh-rust-"+tag+"-source.rs"),rust_source)
    paths=sorted((crate/"src").rglob("*.rs"))
    require(len(paths)==14 and all(p.is_file() and p.resolve(strict=True)==p for p in paths),"different exact new Rust component roster")
    template=physical(stage/"Cargo.toml")
    oldname=b'name = "'+shared.ROOT_NAME.encode()+b'"';newname=b'name = "'+root_name.encode()+b'"'
    lib=b'[lib]\npath = "src/lib.rs"\n';target=b'[[bin]]\nname = "'+root_name.encode()+b'"\npath = "src/main.rs"\n'
    require(template.count(oldname)==1 and template.count(lib)==1,"different exact source dependency template")
    manifest=template.replace(oldname,newname,1).replace(lib,target,1)
    write(crate/"Cargo.toml",manifest);write(proof/"actual-Cargo.toml",manifest)
    for name in ("physical-source-overlay.json","source-authored-candidate-profile.json","source-authored-manifest.json"):
        write(proof/name,physical(sp/name))
    # Verify before any Cargo invocation. The only dependency workspace
    # manifest and alias config are the exact copied MinLZ root assets.
    deps.no_inherited_cargo(crate,copied)
    deps.verify_copy(copied,minlz_rows)
    shared.check_toml_paths();shared.check_standalone_custody()
    cargo,env,target_dir,vendor,registry,active,licenses,lock=shared.prepare_rust_build(crate,copied,work,proof,root_name)
    deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
    before=census(crate);vendor_before=census(vendor)
    jsonfile(proof/"rust-source-dependency-custody.json",{"source":before,"lock":pin(lock),"vendor":vendor_before,"registry":registry,
        "minlz_commit":deps.MINLZ,"minlz_tree":deps.MINLZ_TREE,"minlz_copied_manifest":pin(physical(copied/"crates/minlz/Cargo.toml")),
        "active_registry":sorted(active),"inactive_lock_registry":sorted(set(registry)-set(active)),"licenses":licenses,"generated_original":pin(generated)})
    write(proof/"fresh-Cargo.lock",lock)
    results={}
    dep_parser=shared.dependency_parsers(repo)
    for mode,flag in [("debug",[]),("release",["--release"])]:
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        raw=run(proof,"rust-"+mode+"-build",[cargo,"build","--bin",root_name,"--offline","--locked","--message-format=json-render-diagnostics",*flag],crate,env,timeout=600)
        messages=[json.loads(x) for x in raw.splitlines()]
        linked=deps.minlz_dep_info(messages,crate,copied,target_dir,mode,minlz_rows,proof,dep_parser)
        bins=[x for x in messages if x.get("reason")=="compiler-artifact" and x.get("executable") and x.get("target",{}).get("kind")==["bin"] and x.get("manifest_path")==str(crate/"Cargo.toml")]
        require(len(bins)==1,"different actual fresh Rust application artifact")
        binary=Path(bins[0]["executable"])
        require(binary==target_dir/mode/root_name and os.access(binary,os.X_OK),"different exact selected binary path")
        bp=pin(physical(binary));dependency=binary.with_suffix(".d");dep=physical(dependency)
        linked_sources=dep_parser.bound_dependency_sources(dep,dependency,binary,crate)
        require(set(paths)<=linked_sources,"missing actual generated/hand/runtime linked source")
        write(proof/("rust-"+mode+".d"),dep)
        require(census(crate)==before and census(vendor)==vendor_before,"changed actual Rust application source/dependencies")
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE);old.check_db(db)
        run(proof,"rust-"+mode+"-"+tag,[binary,db],crate,env,timeout=60,expect=(b"",expected))
        old.check_db(db);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        deps.no_inherited_cargo(crate,copied);deps.verify_copy(copied,minlz_rows)
        require(pin(physical(binary))==bp and census(crate)==before and census(vendor)==vendor_before and
            pin(physical(Path(linked["library"])))==tuple(linked["library_pin"]) and pin(physical(Path(linked["dep_info"])))==tuple(linked["dep_info_pin"]),
            "changed actual linked binary/source/dependency custody")
        results[mode]={"binary_pin":bp,"dep_info_pin":pin(dep),"source_prerequisites":len(paths),
            "actual_minlz_linked_prerequisites":len(linked["prerequisites"]),"minlz_dep_info":linked["dep_info_pin"]}
        print("ACTUAL "+mode+" ORIGINAL "+tag.replace("-"," ").upper()+" LINKED COMPONENT "+json.dumps(results[mode],sort_keys=True),flush=True)
    return pin(generated),results

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","original","overlay","minlz","writer","source-json","work"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args()
    for path in (a.repo,a.original,a.overlay,a.minlz):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different actual canonical source path")
    require(a.work.is_absolute() and not a.work.exists() and a.work.parent.resolve(strict=True)==a.work.parent,"different fresh KeyCopy output")
    for helper in ("qualify-original-valid-invoke-pair-live.py","qualify-original-valid-source-owner-compile.py","qualify-owned-observer-dependency-custody.py"):
        require(physical(FOLDER/helper)==tracked(a.repo,"scripts/verify/"+helper),"different actual shared qualification helper "+helper)
    a.work.mkdir();proof=a.work/"proof";proof.mkdir()
    r=checked_receipt(a.source_json,proof)
    old.restore_original_checkout(a.original)
    env={k:v for k,v in os.environ.items() if k not in {"RUSTY_GOPHER_ORIGINAL_VALID_FRESH_SOURCE","RUSTY_GOPHER_ORIGINAL_VALID_FRESH_PROOF","RUSTY_GOPHER_ORIGINAL_KEY_COPY_SOURCE","GH_TOKEN","GITHUB_TOKEN"}}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
        GOFLAGS="",GOEXPERIMENT="",GOPROXY="off",GONOPROXY="none",GOSUMDB="off",GOVCS="*:off",GOPRIVATE="")
    go_tool=Path(shutil.which("go") or "").resolve(strict=True)
    classes=checked_classes(a.repo,proof,env,go_tool)
    db=a.work/"database";old.restore_db(a.writer,db,proof)
    native=old.native_pair(a.repo,a.original,a.work,db,proof,env,go_tool,fixture=FIXTURE,native="native_key_copy_probe.go",
        module="treedb.dev/key-copy-probe",binary_name="native-original-key-copy",expected=EXPECTED,tag="native-original-key-copy",source_proof="fresh-native-key-copy-source.go")
    generated,results=rust_copy(a.repo,a.original,a.overlay,a.minlz,a.work,db,proof,r,classes)
    old.check_db(db)
    for tag in ("native-original-key-copy","rust-debug-key-copy","rust-release-key-copy"):
        err=physical(proof/(tag+".stderr"));out=physical(proof/(tag+".stdout"))
        require(err==EXPECTED and out==b"","different exact retained new KeyCopy stream")
        print("ACTUAL "+tag+" stderr_sha256="+sha(err)+" stdout_sha256="+sha(out),flush=True)
        print(err.decode(),end="",flush=True)
    result={"status":"PASS","native_binary":native,"physical_generated_original":generated,"rust":results,"actual_original_generated_caller":"original_iterator::invoke_key_copy",
        "native_concrete_type":"*treedb.dev/internal/tree.Iterator","observations":EXPECTED.decode(),"old_valid_runtime_replayed":False,
        "old_writer_reexecuted":False,"escaping_view":False,"after_close_or_invalid_cursor_tested":False,"full_owner_admission":False}
    jsonfile(proof/"RESULT.json",result);print(json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":
    main()
