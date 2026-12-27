#!/usr/bin/env python3
"""Fresh actual getUint16LEAt native then Go-free Rust debug/release.
Use retained authenticated generated source, not a fresh translator or an
old native/binary/DB. Scope is successful values and caught bounds failures,
not Go panic identity/message or general iterator/application authority.
"""
import argparse
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path,PurePosixPath
import shutil
import stat
import subprocess
import sys
import zipfile

FOLDER=Path(__file__).resolve(strict=True).parent
def exact_module(name,file,digest):
    p=FOLDER/file
    raw=p.read_bytes()
    if p.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=digest:raise ValueError("different exact retained helper "+file)
    spec=importlib.util.spec_from_file_location(name,p)
    if spec is None or spec.loader is None:raise ValueError("unavailable exact helper")
    mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    if p.read_bytes()!=raw:raise ValueError("changed exact retained helper "+file)
    return mod

prior=exact_module("get16_prior","qualify-treedb-iterator-get16-private-local.py","d4f0d0af7f96c9492a7d9abcb354ca7ad1248aa0")
native=exact_module("get16_native_snapshot","owned-observer-native-snapshot.py","6057b93d4de8f89d92eb07061f9b7701ef706546")
compose=exact_module("get16_prior_native_profile","qualify-original-iterator-advance-one-live.py","aa27a1247b9fd1b265f6a7c7a4dfd9f9bff4a994")
shared=native.shared;old=native.old
require,pin,physical,blob,write,jsonfile,source_pin,tracked,census,run=(getattr(shared,k) for k in ("require","pin","physical","blob","write","jsonfile","source_pin","tracked","census","run"))
sha=prior.sha
ARTIFACT=17999770067
ARCHIVE_BYTES=283732
ARCHIVE_SHA="ff12aefd47807136737a5ab8f05e6e99a531924776c82d516e38e4ea59e159e1"
RESULT_SHA="33547e4ed4bfaea34d7cbd7d5b9a70af237225c6f4a94cbee3615dae081edecb"
DIAGNOSTICS_SHA="6b07db80e982b6c30b9cc10bdf37fffd439075ca922ec0fdf2c211315da47c1c"
RUST_SHA="22ae852b9286679565ecc60874900595ff447fe6ac2d4d16e993df2bee223064"
MEMORY_SHA="5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
FIXTURE="testdata/typed_ir/treedb_original_get16_live/"
MEMBERS={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr"}
MODULE="treedb.dev/get16-selected-witness"

def retained_source(archive,original,proof):
    require(archive.stat().st_size==ARCHIVE_BYTES,"different exact retained Get16 artifact extent")
    with archive.open("rb") as f:raw=f.read(ARCHIVE_BYTES+1)
    require(len(raw)==ARCHIVE_BYTES and sha(raw)==ARCHIVE_SHA,"different exact retained Get16 source artifact")
    data={}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        require(len(rows)==len(MEMBERS) and {r.filename for r in rows}==MEMBERS and all(not r.is_dir() and
            stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not(r.flag_bits&1) and 0<=r.file_size<=8<<20 for r in rows) and
            sum(r.file_size for r in rows)<=16<<20,"different bounded exact retained evidence")
        for row in rows:
            value=z.read(row);require(len(value)==row.file_size,"different actual retained evidence member");data[row.filename]=value
    require(sha(data["RESULT.json"])==RESULT_SHA and sha(data["diagnostics.json"])==DIAGNOSTICS_SHA,"different independently measured source result")
    result=json.loads(data["RESULT.json"])
    require(result["outcome"]=="original_get16_private_fragment_rendered" and result["native_original_executed"] is False and
        result["rust_application_built_or_executed"] is False and result["diagnostics_sha256"]==DIAGNOSTICS_SHA,"different actual prior source-only result")
    receipt=prior.original_receipt(original)
    require(receipt==result["original"] and prior.git(original,"status","--porcelain=v1","--untracked-files=all")==b"","different clean actual retained original")
    require(not (original/prior.COMMAND).exists() and not (original/prior.COMMAND).parent.exists(),"different fresh retained source reachability path")
    (original/prior.COMMAND).parent.mkdir(mode=0o700)
    for path,value in prior.ADDITIONS.items():write(original/path,value)
    prior.full_custody(original,receipt)
    selection=result["selection"]
    selected=prior.verify_selected_local_tree(original,selection["local_source_pins"])
    require(selected==result["selected_local_tree"],"different retained selected original source checksums")
    proc=subprocess.CompletedProcess([],result["compiler"]["status"],data["translate.stdout"],data["translate.stderr"])
    require(proc.returncode==2 and all(sha(v)==result["compiler"][k+"_sha256"] and len(v)==result["compiler"][k+"_bytes"] for k,v in (("stdout",proc.stdout),("stderr",proc.stderr))),"different actual retained source streams")
    reject=prior.first_reject(proc);require(reject==result["first_reject"],"different exact retained first source refusal")
    diagnostics=proof/"retained-diagnostics.json";write(diagnostics,data["diagnostics.json"])
    observed={}
    require(prior.observe_get16(diagnostics,reject,selection,receipt,observed,original)==result["outcome"] and
        all(observed.get(k)==result.get(k) for k in ("checked_source","focus","physical_read_receipts","fragment","local_status","local_failure","local_ir","source_index_extents","compiler_stage","diagnostics_sha256")),"different independently rejoined original generated source receipt")
    typed,digest=prior.bounded_json(diagnostics)
    require(digest==DIAGNOSTICS_SHA,"changed actual retained diagnostics")
    frag=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["local_body"]["fragment"]["primitive_read_receipt"]
    require(frag["rust_symbol"]=="s_1_g_getUint16LEAt" and frag["rust_sha256"]==RUST_SHA and sha(frag["rust_fragment"].encode())==RUST_SHA and
        frag["compiler_memory_runtime_sha256"]==MEMORY_SHA and frag["primitive_read_proof"]["discarded_read_count"]==1 and
        frag["startup_authority"] is False and frag["application_authority"] is False and frag["panic_identity_authority"] is False,"different exact prior generated Get16 source")
    prior.full_custody(original,receipt)
    # Remove only our own exact temporary reachability input, not any tracked source.
    for path,value in prior.ADDITIONS.items():
        require(physical(original/path)==value,"changed own temporary source addition")
        (original/path).unlink()
    (original/prior.COMMAND).parent.rmdir()
    require(prior.git(original,"status","--porcelain=v1","--untracked-files=all")==b"","changed original source after retained verification")
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    jsonfile(proof/"retained-source.json",{"artifact":ARTIFACT,"archive_sha256":ARCHIVE_SHA,"result_sha256":RESULT_SHA,"diagnostics_sha256":DIAGNOSTICS_SHA,"fragment":observed["fragment"]})
    return frag["rust_fragment"].encode()

def local_selection(rows,source_root,probe_module,*,observer_path=None):
    require(probe_module in rows and "treedb.dev/internal/tree" in rows,
        "different actual native original package graph")
    result={}
    mandatory={"go.mod","go.sum"}
    dirs=set()
    for name,row in rows.items():
        dir_=row.get("Dir")
        local_name=name!=probe_module and (name=="treedb.dev" or name.startswith("treedb.dev/"))
        if not dir_:
            require(not local_name,"missing actual original selected package directory")
            continue
        directory=Path(dir_)
        if not directory.is_relative_to(source_root):
            require(not local_name,"original selected package is outside actual native module")
            continue
        require(local_name and directory.resolve(strict=True)==directory and directory.is_dir(),
            "different canonical original selected package")
        rel=directory.relative_to(source_root).as_posix()
        if rel!=".":native.safe_path(rel)
        require(rel not in dirs,"different actual selected original package directory roster")
        dirs.add(rel)
        module=row.get("Module") or {};replacement=module.get("Replace") or {}
        require(module.get("Path")=="treedb.dev" and replacement.get("Dir")==str(source_root) and
            replacement.get("GoMod")==str(source_root/"go.mod"),"different actual original selected module identity")
        require(not any(row.get(k) for k in native.UNSUPPORTED_CATEGORIES),"unsupported native local compiled input category")
        files={}
        for category in native.FILE_CATEGORIES:
            values=[]
            for entry in row.get(category,[]):
                p=Path(entry)
                if p.is_absolute():
                    require(category=="CompiledGoFiles" and p.is_relative_to(directory),"different actual selected generated or external source")
                else:p=directory/p
                require(p.is_relative_to(directory),"selected native source path escaped own package")
                local=p.relative_to(directory).as_posix();native.safe_path(local)
                require(category in native.NESTED_FILE_CATEGORIES or p.parent==directory,"unexpected nested non-embed compiler source")
                path=p.relative_to(source_root).as_posix();native.safe_path(path)
                values.append(path)
                mandatory.add(path)
            require(len(values)==len(set(values)),"duplicate actual selected source input")
            files[category]=values
        require(files["GoFiles"] and files["GoFiles"]==files["CompiledGoFiles"] and
            (name!="treedb.dev/internal/tree" or len(files["CompiledGoFiles"])==16+(observer_path is not None)),
            "different actual original local compiled Go source roster")
        if observer_path is not None and name=="treedb.dev/internal/tree":
            require(all(files[category].count(observer_path)==(1 if category in ("GoFiles","CompiledGoFiles") else 0) for category in native.FILE_CATEGORIES),"different exact selected diagnostic observer source")
            for category in ("GoFiles","CompiledGoFiles"):files[category].remove(observer_path)
            mandatory.remove(observer_path)
        result[name]={"dir":rel,"files":files,"imports":row.get("Imports",[]),
            "import_map":row.get("ImportMap",{}),"deps":row.get("Deps",[]),
            "embed_patterns":row.get("EmbedPatterns",[]),"test_embed_patterns":row.get("TestEmbedPatterns",[]),
            "xtest_embed_patterns":row.get("XTestEmbedPatterns",[]),
            "module":{"path":module["Path"],"version":module.get("Version"),"go_version":module.get("GoVersion")}}
    require("treedb.dev/internal/tree" in result,
        "missing actual original selected local graph")
    return result,mandatory,dirs


def fresh_native(repo,original,work,proof,go):
    native.check_snapshot_inputs();shared.check_dependency_and_tool_paths()
    env=compose.native_environment(original,work,proof,go)
    entries=native.pinned_tree(original,old.ORIGINAL,old.ORIGINAL_TREE)
    for name,want in (("go.mod","01d10380cb96f256d108836a4a5dce102752068d"),("go.sum","fe7fef4db2959524b6e3cd89c721a31c540924ea")):
        require(entries[name]==("100644","blob",want),"different original native manifest")
    mod=native.git_bytes(original,"cat-file","blob",entries["go.mod"][2]);summ=native.git_bytes(original,"cat-file","blob",entries["go.sum"][2])
    require(blob(mod)==entries["go.mod"][2] and blob(summ)==entries["go.sum"][2],"different actual native original manifest bytes")
    source=tracked(repo,FIXTURE+"native_probe.go");observer=tracked(repo,FIXTURE+"native_observer.go.txt")
    discover=work/"native-discovery";native.native_module(discover,mod,summ,original,source,MODULE);before=census(discover)
    rows=native.selected_list(discover,proof,"native-discovery-source",env,go)
    selected,mandatory,dirs=local_selection(rows,original,MODULE)
    require(census(discover)==before,"changed native discovery source")
    paths=set(mandatory);paths.update(name for name in entries if PurePosixPath(name).parent.as_posix() in dirs)
    snapshot=work/"native-snapshot";manifest=native.stage_pinned_files(original,snapshot,entries,paths)
    observer_path="internal/tree/zz_rusty_gopher_get16_witness.go"
    require(observer_path not in entries and observer_path not in manifest,"different exclusive native observer path")
    dest=snapshot/native.safe_path(observer_path);write(dest,observer);dest.chmod(0o400)
    manifest[observer_path]={"git":blob(observer),"pin":pin(observer),"mode":0o400}
    native.verify_snapshot(snapshot,manifest)
    jsonfile(proof/"native-original-source-snapshot.json",{"commit":old.ORIGINAL,"tree":old.ORIGINAL_TREE,"files":manifest})
    root=work/"native";native.native_module(root,mod,summ,snapshot,source,MODULE);before=census(root)
    selected2,required2,dirs2=local_selection(native.selected_list(root,proof,"native-snapshot-selected-source",env,go),snapshot,MODULE,observer_path=observer_path)
    require((selected2,required2,dirs2)==(selected,mandatory,dirs),"different native immutable original selected source roster")
    native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed native observer command source")
    binary=work/"native-get16"
    run(proof,"native-build",shared.verified_tool_command(go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."),root,env)
    bp=pin(physical(binary));native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed actual native build input")
    run(proof,"native-original",[binary],root,env,timeout=60)
    native.verify_snapshot(snapshot,manifest);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(census(root)==before and pin(physical(binary))==bp,"changed actual native compiled source or executable")
    return bp

EXPECTED=[
("whole-first",0,False,6,6,False,0x12aa),("whole-middle",1,False,6,6,False,0x3412),("whole-high",3,False,6,6,False,0x80ff),("whole-last-pair",4,False,6,6,False,0x0180),
("shifted-view",1,False,4,5,False,0xff34),("zero-word",0,False,2,2,False,0),("max-word",0,False,2,2,False,65535),
("nil",0,True,0,0,True,0),("allocated-empty",0,False,0,0,True,0),("short",0,False,1,1,True,0),
("cap-tail",0,False,1,6,True,0),("negative",-1,False,6,6,True,0),("last-only",5,False,6,6,True,0),("equal-length",6,False,6,6,True,0),
("max-int",(1<<63)-1,False,6,6,True,0),("min-int",-(1<<63),False,6,6,True,0),("after-panics",1,False,6,6,False,0x3412)]
def expected_bytes():
    return "".join(f"{name}\t{off}\t{str(nil).lower()}\t{length}\t{cap}\t{str(bad).lower()}\t{value:04x}\n" for name,off,nil,length,cap,bad,value in EXPECTED).encode()

def rust_modes(repo,work,proof,root,expected,rustc):
    src=work/"rust-src";src.mkdir();build=work/"rust-build";build.mkdir()
    memory=prior.common.tracked_compiler_asset(repo,"internal/compiler/runtime/go_memory.rs")
    require(sha(memory)==MEMORY_SHA and sha(root)==RUST_SHA,"different exact actual generated source/runtime bytes")
    inputs={"main.rs":tracked(repo,FIXTURE+"rust_probe.rs"),"root.rs":root,"go_memory.rs":memory}
    for name,raw in inputs.items():write(src/name,raw)
    paths={src/name for name in inputs};before=census(src)
    home=work/"rust-home";home.mkdir();tmp=work/"rust-tmp";tmp.mkdir()
    env={"PATH":"/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    require(shutil.which("go",path=env["PATH"]) is None and shutil.which("cc",path=env["PATH"]) is not None,"different actual Go-free Rust linker path")
    version=run(proof,"rustc-version",[rustc,"--version","--verbose"],src,env)
    require(b"release: 1.93.1" in version and b"host: x86_64-unknown-linux-gnu" in version,"different exact pinned Rust toolchain")
    result={}
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        crate="private_get16_"+mode;binary=build/crate;dep=build/(crate+".d")
        run(proof,"rust-"+mode+"-build",[rustc,"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker=/usr/bin/cc","--out-dir",build,"--emit=link,dep-info","main.rs"],src,env,timeout=240)
        bp=pin(physical(binary));dr=physical(dep);rules={}
        for line in dr.decode().splitlines():
            lhs,sep,rhs=line.partition(": ")
            if sep and lhs in (str(binary),str(dep)):
                require(lhs not in rules,"duplicate actual Rust output dep rule");rules[lhs]=rhs.split(" ")
        require(set(rules)=={str(binary),str(dep)} and rules[str(binary)]==rules[str(dep)],"different actual exact Rust output dep rules")
        linked=[]
        for item in rules[str(binary)]:
            p=Path(item);p=Path(os.path.abspath(p if p.is_absolute() else src/p))
            require(p.resolve(strict=True)==p and p.is_file(),"different actual physical linked Rust source");linked.append(p)
        require(len(linked)==len(set(linked)) and set(linked)==paths and census(src)==before,"different exact linked generated source/runtime roster")
        write(proof/("rust-"+mode+".d"),dr)
        run(proof,"rust-"+mode+"-get16",[binary],src,env,timeout=60,expect=(b"",expected))
        require(pin(physical(binary))==bp and physical(dep)==dr and census(src)==before,"changed Rust linked source or executable")
        result[mode]={"binary":bp,"dependency_sha256":sha(dr),"source_prerequisites":len(paths),"stderr_sha256":sha(physical(proof/("rust-"+mode+"-get16.stderr")))}
        print("ACTUAL "+mode+" ORIGINAL GET16:\n"+physical(proof/("rust-"+mode+"-get16.stderr")).decode(),end="",flush=True)
    jsonfile(proof/"rust-source-custody.json",{"inputs":{n:pin(raw) for n,raw in inputs.items()},"rustc_version":pin(version),"linked_modes":result})
    return result

def main():
    p=argparse.ArgumentParser()
    for name in ("repo","original","archive","work","go-tool","rustc"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args();repo,original,archive,work=a.repo,a.original,a.archive,a.work
    for path in (repo,original,a.go_tool,a.rustc,archive):
        require(path.is_absolute() and path.resolve(strict=True)==path,"different physical retained/native path")
    require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh native/Rust proof path")
    work.mkdir();proof=work/"proof";proof.mkdir()
    root=retained_source(archive,original,proof)
    native_pin=fresh_native(repo,original,work,proof,a.go_tool)
    native_stdout=physical(proof/"native-original.stdout");native_stderr=physical(proof/"native-original.stderr")
    expected=expected_bytes()
    require(native_stdout==b"" and native_stderr==expected,"different actual original successful values or caught bounds failures")
    print("ACTUAL NATIVE ORIGINAL GET16:\n"+native_stderr.decode(),end="",flush=True)
    modes=rust_modes(repo,work,proof,root,native_stderr,a.rustc)
    require(sha(physical(archive))==ARCHIVE_SHA and prior.git(original,"status","--porcelain=v1","--untracked-files=all")==b"","changed original selected source or retained archive")
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    result={"status":"PASS","observations":len(EXPECTED),"normal_values":sum(not r[5] for r in EXPECTED),"caught_bounds_failures":sum(r[5] for r in EXPECTED),
        "native_binary":native_pin,"rust":modes,"native_stderr_sha256":sha(native_stderr),"generated_source_sha256":RUST_SHA,
        "native_original_source_immutable_git_snapshot":True,"source_translation_replayed":False,"old_native_or_db_executed":False,
        "panic_identity_or_message_authority":False,"general_iterator_or_application_authority":False}
    jsonfile(proof/"RESULT.json",result);print("ACTUAL ORIGINAL GET16 "+json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":main()
