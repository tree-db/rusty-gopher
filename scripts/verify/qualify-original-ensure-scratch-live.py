#!/usr/bin/env python3
"""Fresh actual ensureScratch native then Go-free Rust debug/release.
Use retained authenticated generated source, not a fresh translator or an
old native/binary/DB. Scope is exact live descriptor geometry, bytes, alias and caught bounds failures,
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

prior=exact_module("ensure_scratch_prior","qualify-treedb-iterator-ensure-scratch-private-root.py","6f36d2d54c9698fb6cc5542ec15df4d304344994")
native=exact_module("ensure_scratch_native_snapshot","owned-observer-native-snapshot.py","6057b93d4de8f89d92eb07061f9b7701ef706546")
compose=exact_module("ensure_scratch_prior_native_profile","qualify-original-iterator-advance-one-live.py","aa27a1247b9fd1b265f6a7c7a4dfd9f9bff4a994")
shared=native.shared;old=native.old
require,pin,physical,blob,write,jsonfile,source_pin,tracked,census,run=(getattr(shared,k) for k in ("require","pin","physical","blob","write","jsonfile","source_pin","tracked","census","run"))
sha=prior.sha
ARTIFACT=18001472395
ARCHIVE_BYTES=287049
ARCHIVE_SHA="33545b3cb1e1c1e9438ac8a1b5570da77627d6e807a1813bf280b5ccbe3a42fc"
RESULT_SHA="f71456e9707395bd6a357f14966f1b882b07989db2c33d1fda3dce24ec365e22"
DIAGNOSTICS_SHA="7f3b1cde72860cfbce64e70e4343e018f1eb1dadc8df26c2a34a79796a4f3ae5"
RUST_SHA="7649590902710ce7e82d7b6addc735334294c1aa1220b15758e104189797282d"
TYPES_SHA="6ded4aa83f10b2bba0ff1369442381cb305ae128382574ea7f6a795c7227fd7c"
MEMORY_SHA="5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
FIXTURE="testdata/typed_ir/treedb_original_ensure_scratch_live/"
MEMBERS={"RESULT.json","diagnostics.json","translate.stdout","translate.stderr"}
MODULE="treedb.dev/ensure_scratch-selected-witness"

def retained_source(archive,original,proof):
    require(archive.stat().st_size==ARCHIVE_BYTES,"different exact retained EnsureScratch artifact extent")
    with archive.open("rb") as f:raw=f.read(ARCHIVE_BYTES+1)
    require(len(raw)==ARCHIVE_BYTES and sha(raw)==ARCHIVE_SHA,"different exact retained EnsureScratch source artifact")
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
    require(result["outcome"]=="original_ensure_scratch_private_fragment_rendered" and result["native_original_executed"] is False and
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
    require(prior.observe_private_root(diagnostics,reject,selection,receipt,observed,original)==result["outcome"] and
        all(observed.get(k)==result.get(k) for k in ("checked_source","focus","descriptor_proof","fragment","local_status","local_failure","local_ir","compiler_stage","diagnostics_sha256")),"different independently rejoined original generated source receipt")
    typed,digest=prior.bounded_json(diagnostics)
    require(digest==DIAGNOSTICS_SHA,"changed actual retained diagnostics")
    frag=typed["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]["root_cut_local_ir"]["fragment"]
    require(frag["rust_symbol"]=="s_1_g_ensureScratch" and frag["rust_sha256"]==RUST_SHA and sha(frag["rust_fragment"].encode())==RUST_SHA and
        frag["rust_types_sha256"]==TYPES_SHA and sha(frag["rust_types"].encode())==TYPES_SHA and
        frag["runtime_assets"]==[{"path":"go_memory.rs","sha256":MEMORY_SHA}] and frag["full_root_control"] is True and
        frag["full_go_layout"] is False and frag["application_authority"] is False and frag["cut_implementation_authority"] is False and
        not frag.get("cuts") and not frag.get("cut_trait_rust") and len(frag["records"])==1 and
        frag["records"][0]["rust_name"]=="Record_6" and
        [(r["ordinal"],r["go_name"],r["rust_name"],r["rust_type"]) for r in frag["records"][0]["fields"] if r["disposition"]=="root_projected"]==
        [(11,"keyScratch","f_11_g_keyScratch","crate::go_memory::Slice<u8>"),(12,"fixedScratch","f_12_g_fixedScratch","bool")],
        "different exact prior generated EnsureScratch source/nominal projection")
    prior.full_custody(original,receipt)
    # Remove only our own exact temporary reachability input, not any tracked source.
    for path,value in prior.ADDITIONS.items():
        require(physical(original/path)==value,"changed own temporary source addition")
        (original/path).unlink()
    (original/prior.COMMAND).parent.rmdir()
    require(prior.git(original,"status","--porcelain=v1","--untracked-files=all")==b"","changed original source after retained verification")
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    jsonfile(proof/"retained-source.json",{"artifact":ARTIFACT,"archive_sha256":ARCHIVE_SHA,"result_sha256":RESULT_SHA,"diagnostics_sha256":DIAGNOSTICS_SHA,"fragment":observed["fragment"]})
    return frag["rust_fragment"].encode(),frag["rust_types"].encode()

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
    observer_path="internal/tree/zz_rusty_gopher_ensure_scratch_witness.go"
    require(observer_path not in entries and observer_path not in manifest,"different exclusive native observer path")
    dest=snapshot/native.safe_path(observer_path);write(dest,observer);dest.chmod(0o400)
    manifest[observer_path]={"git":blob(observer),"pin":pin(observer),"mode":0o400}
    native.verify_snapshot(snapshot,manifest)
    jsonfile(proof/"native-original-source-snapshot.json",{"commit":old.ORIGINAL,"tree":old.ORIGINAL_TREE,"files":manifest})
    root=work/"native";native.native_module(root,mod,summ,snapshot,source,MODULE);before=census(root)
    selected2,required2,dirs2=local_selection(native.selected_list(root,proof,"native-snapshot-selected-source",env,go),snapshot,MODULE,observer_path=observer_path)
    require((selected2,required2,dirs2)==(selected,mandatory,dirs),"different native immutable original selected source roster")
    native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed native observer command source")
    binary=work/"native-ensure_scratch"
    run(proof,"native-build",shared.verified_tool_command(go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."),root,env)
    bp=pin(physical(binary));native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed actual native build input")
    run(proof,"native-original",[binary],root,env,timeout=60)
    native.verify_snapshot(snapshot,manifest);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(census(root)==before and pin(physical(binary))==bp,"changed actual native compiled source or executable")
    return bp

# Independent expected selected descriptor observations. The live
# original Go method is authoritative; Rust must match it byte exactly.
EXPECTED=[
("nil-zero",0,False,"true/0/0/","false/0/0/","true/0/0/","false/false","/"),
("nil-fixed",1,False,"true/0/0/","true/0/0/","true/0/0/","false/false","/"),
("nil-grow",3,False,"true/0/0/","false/3/3/7e0000","false/3/3/7e0000","true/false","/"),
("grown-zero",0,False,"false/3/3/7e0000","false/0/0/","false/3/3/7e0000","false/true","7e0000/7e0000"),
("reuse-grow",4,False,"false/2/5/7e16","false/4/5/7e16212c","false/4/5/7e16212c","true/true","0b16/7e16"),
("reuse-shrink",1,False,"false/4/5/7e16212c","false/1/5/7e","false/1/5/7e","true/true","7e16212c/7e16212c"),
("replace-grow",6,False,"false/1/5/7e","false/6/6/7e0000000000","false/6/6/7e0000000000","true/false","7e/7e"),
("negative",-1,True,"false/6/6/7e0000000000","true/0/0/","false/6/6/7e0000000000","false/true","7e0000000000/7e0000000000"),
("fixed-reuse",4,False,"false/6/6/7e0000000000","false/4/6/7e000000","false/4/6/7e000000","true/true","7e0000000000/7e0000000000"),
("fixed-reject",7,False,"false/4/6/7e000000","true/0/0/","false/4/6/7e000000","false/true","7e000000/7e000000"),
("fixed-zero",0,False,"false/4/6/7e000000","false/0/0/","false/4/6/7e000000","false/true","7e000000/7e000000")]
def expected_bytes():
    return "".join("\t".join([name,str(size),str(bad).lower(),prior,out,current,aliases,old])+"\n" for name,size,bad,prior,out,current,aliases,old in EXPECTED).encode()


def rust_modes(repo,work,proof,root,types,expected,rustc):
    src=work/"rust-src";src.mkdir();build=work/"rust-build";build.mkdir()
    memory=prior.common.tracked_compiler_asset(repo,"internal/compiler/runtime/go_memory.rs")
    require(sha(memory)==MEMORY_SHA and sha(root)==RUST_SHA and sha(types)==TYPES_SHA,"different exact actual generated source/runtime bytes")
    template=tracked(repo,FIXTURE+"rust_probe.rs")
    require(template.count(b"@RECORD@")==2 and template.count(b"@METHOD@")==1,"different exact private live descriptor template")
    main=template.replace(b"@RECORD@",b"Record_6").replace(b"@METHOD@",b"s_1_g_ensureScratch")
    require(b"@" not in main,"unresolved private source ABI template")
    inputs={"main.rs":main,"root.rs":root,"go_memory.rs":memory,"go_memory_types.rs":types}
    for name,raw in inputs.items():write(src/name,raw)
    paths={src/name for name in inputs};before=census(src)
    home=work/"rust-home";home.mkdir();tmp=work/"rust-tmp";tmp.mkdir()
    tools=work/"rust-tools";tools.mkdir()
    tool_rows={}
    for name in ("rustc","cc","gcc","ar","as","ld","ranlib","strip","sh","uname"):
        chosen=str(rustc) if name=="rustc" else shutil.which(name)
        require(chosen is not None and chosen!="","missing actual selected Rust linker tool "+name)
        target=Path(chosen).resolve(strict=True)
        raw=physical(target);require(os.access(target,os.X_OK),"different actual executable Rust linker tool "+name)
        (tools/name).symlink_to(target);tool_rows[name]={"path":str(target),"pin":pin(raw)}
    require(shutil.which("go",path=str(tools)) is None,"Go unexpectedly present in private Rust-only PATH")
    require(shutil.which("cc",path=str(tools))==str(tools/"cc"),"missing exact privately selected linker")
    require(tool_rows["rustc"]["pin"]==(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"),"different actual pinned Rust 1.93.1 bytes")
    jsonfile(proof/"rust-exact-tools.json",{"tools":tool_rows,"go_free_path":True,"cc_selected":True})
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    version=run(proof,"rustc-version",[rustc,"--version","--verbose"],src,env)
    require(b"release: 1.93.1" in version and b"host: x86_64-unknown-linux-gnu" in version,"different exact pinned Rust toolchain")
    result={}
    for mode,level,debug in (("debug","0","yes"),("release","3","no")):
        crate="private_ensure_scratch_"+mode;binary=build/crate;dep=build/(crate+".d")
        run(proof,"rust-"+mode+"-build",[rustc,"--edition=2021","--crate-name="+crate,"-C","opt-level="+level,"-C","debug-assertions="+debug,
            "-C","panic=unwind","-C","linker="+str(tools/"cc"),"--out-dir",build,"--emit=link,dep-info","main.rs"],src,env,timeout=240)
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
        run(proof,"rust-"+mode+"-ensure_scratch",[binary],src,env,timeout=60,expect=(b"",expected))
        require(pin(physical(binary))==bp and physical(dep)==dr and census(src)==before,"changed Rust linked source or executable")
        result[mode]={"binary":bp,"dependency_sha256":sha(dr),"source_prerequisites":len(paths),"stderr_sha256":sha(physical(proof/("rust-"+mode+"-ensure_scratch.stderr")))}
        print("ACTUAL "+mode+" ORIGINAL ENSURE SCRATCH:\n"+physical(proof/("rust-"+mode+"-ensure_scratch.stderr")).decode(),end="",flush=True)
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
    root,types=retained_source(archive,original,proof)
    native_pin=fresh_native(repo,original,work,proof,a.go_tool)
    native_stdout=physical(proof/"native-original.stdout");native_stderr=physical(proof/"native-original.stderr")
    expected=expected_bytes()
    require(native_stdout==b"" and native_stderr==expected,"different actual original successful values or caught bounds failures")
    print("ACTUAL NATIVE ORIGINAL ENSURE SCRATCH:\n"+native_stderr.decode(),end="",flush=True)
    modes=rust_modes(repo,work,proof,root,types,native_stderr,a.rustc)
    require(sha(physical(archive))==ARCHIVE_SHA and prior.git(original,"status","--porcelain=v1","--untracked-files=all")==b"","changed original selected source or retained archive")
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    result={"status":"PASS","observations":len(EXPECTED),"normal_values":sum(not r[2] for r in EXPECTED),"caught_bounds_failures":sum(r[2] for r in EXPECTED),
        "native_binary":native_pin,"rust":modes,"native_stderr_sha256":sha(native_stderr),"generated_source_sha256":RUST_SHA,"generated_types_sha256":TYPES_SHA,"live_descriptor_geometry_and_alias":True,
        "native_original_source_immutable_git_snapshot":True,"source_translation_replayed":False,"old_native_or_db_executed":False,
        "panic_identity_or_message_authority":False,"general_iterator_or_application_authority":False}
    jsonfile(proof/"RESULT.json",result);print("ACTUAL ORIGINAL ENSURE SCRATCH "+json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":main()
