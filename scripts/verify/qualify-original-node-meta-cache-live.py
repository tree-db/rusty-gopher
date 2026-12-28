#!/usr/bin/env python3
"""One fresh actual original Node metadata cache native observation and Go-free Rust D/R.
Only authenticated already generated source and explicitly selected caller hand cuts.
No whole layout, startup/error identity, DB or historical native/compiler replay.
"""
import argparse,hashlib,importlib.util,json,os,re,shutil,subprocess,sys
from pathlib import Path,PurePosixPath

def exact_module(name,path,digest):
    raw=path.read_bytes()
    if path.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=digest:raise ValueError("different exact helper "+str(path))
    spec=importlib.util.spec_from_file_location(name,path)
    if spec is None or spec.loader is None:raise ValueError("unavailable exact helper")
    mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    if path.read_bytes()!=raw:raise ValueError("changed exact helper "+str(path))
    return mod

# Exact helpers pinned after the independent pure source gate. No
# historical helper main or original compiler is executed.
helper_root=Path(os.environ["RG_META_EXACT_RUNTIME_HELPERS"]).resolve(strict=True)/"scripts/verify"
snapshot=exact_module("qualified_descriptor_runtime_helpers",helper_root/"qualify-original-ensure-scratch-live.py","7aba039331e470961f4d88105eba6851a000896d")
native,compose,shared,old=snapshot.native,snapshot.compose,snapshot.shared,snapshot.old
require,pin,physical,blob,write,jsonfile,source_pin,tracked,census,run=(getattr(shared,k) for k in ("require","pin","physical","blob","write","jsonfile","source_pin","tracked","census","run"))
pure=exact_module("qualified_meta_retained_source",Path(__file__).with_name("qualify-prior-meta-emitted-effects.py"),"32f8573ad6a22bda40ceb0f89fbfc1b9a3533a07")
sha=pure.sha
FIXTURE="testdata/typed_ir/treedb_original_node_meta_cache_live/"
MODULE="treedb.dev/meta-cache-selected-witness"
EXPECTED="nil-zero\t0/0\tfalse\ttrue/0/16/16/16/16/16/0\ttrue/0/0/\ttrue\nallocated-zero\t0/4\tfalse\ttrue/0/16/16/16/16/16/16\tfalse/16/16/00000000000000000000000004000000\ttrue\ninitial\t2/4\tfalse\ttrue/2/20/24/26/30/30/40\tfalse/64/64/00000000000000000000000004000200280000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000\ttrue\nsame-count-reuse\t2/4\tfalse\ttrue/2/20/24/26/30/30/40\tfalse/64/64/00000000000000000000000044000200010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000\ttrue\nnew-count-bad-keys\t3/4\ttrue\ttrue/2/20/24/26/30/30/40\tfalse/64/64/000000000000000000000000440003003c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000\ttrue\nnew-count-repaired\t3/4\tfalse\ttrue/3/22/28/31/37/61/62\tfalse/64/64/000000000000000000000000440003003e0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000\ttrue\nsame-count-short-reuse\t3/4\tfalse\ttrue/3/22/28/31/37/61/62\tfalse/20/64/000000000000000000000000440003003e000000\ttrue\nrearmed-zero\t0/4\tfalse\ttrue/0/16/16/16/16/16/20\tfalse/20/64/000000000000000000000000440000003e000000\ttrue\nnonleaf-revision-bit\t1/3\tfalse\ttrue/1/18/20/21/23/23/25\tfalse/32/32/0000000000000000000000004300010019000000000000000000000000000000\ttrue\nshort-header\t2/4\ttrue\tfalse/0/0/0/0/0/0/0\tfalse/29/29/000000000000000000000000040002001d000000000000000000000000\ttrue\nkeys-below\t2/4\ttrue\tfalse/0/0/0/0/0/0/0\tfalse/64/64/000000000000000000000000040002001d0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000\ttrue\nkeys-above\t2/4\ttrue\tfalse/0/0/0/0/0/0/0\tfalse/64/64/00000000000000000000000004000200410000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000\ttrue\n".encode()

def local_selection(rows,source_root,probe_module,*,observer_path=None):
    require(probe_module in rows and "treedb.dev/internal/node" in rows,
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
        require(files["GoFiles"] and files["GoFiles"]==files["CompiledGoFiles"],
            "different actual original local compiled Go source roster")
        if observer_path is not None and name=="treedb.dev/internal/node":
            require(all(files[category].count(observer_path)==(1 if category in ("GoFiles","CompiledGoFiles") else 0) for category in native.FILE_CATEGORIES),"different exact selected diagnostic observer source")
            for category in ("GoFiles","CompiledGoFiles"):files[category].remove(observer_path)
            mandatory.remove(observer_path)
        result[name]={"dir":rel,"files":files,"imports":row.get("Imports",[]),
            "import_map":row.get("ImportMap",{}),"deps":row.get("Deps",[]),
            "embed_patterns":row.get("EmbedPatterns",[]),"test_embed_patterns":row.get("TestEmbedPatterns",[]),
            "xtest_embed_patterns":row.get("XTestEmbedPatterns",[]),
            "module":{"path":module["Path"],"version":module.get("Version"),"go_version":module.get("GoVersion")}}
    require("treedb.dev/internal/node" in result,
        "missing actual original selected local graph")
    return result,mandatory,dirs


def fresh_native(repo,original,work,proof,go,outcome):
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
    observer_path="internal/node/zz_rusty_gopher_meta_cache_witness.go"
    require(observer_path not in entries and observer_path not in manifest,"different exclusive native observer path")
    dest=snapshot/native.safe_path(observer_path);write(dest,observer);dest.chmod(0o400)
    manifest[observer_path]={"git":blob(observer),"pin":pin(observer),"mode":0o400}
    native.verify_snapshot(snapshot,manifest)
    jsonfile(proof/"native-original-source-snapshot.json",{"commit":old.ORIGINAL,"tree":old.ORIGINAL_TREE,"files":manifest})
    root=work/"native";native.native_module(root,mod,summ,snapshot,source,MODULE);before=census(root)
    selected2,required2,dirs2=local_selection(native.selected_list(root,proof,"native-snapshot-selected-source",env,go),snapshot,MODULE,observer_path=observer_path)
    require((selected2,required2,dirs2)==(selected,mandatory,dirs),"different native immutable original selected source roster")
    native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed native observer command source")
    binary=work/"native-meta-cache"
    run(proof,"native-build",shared.verified_tool_command(go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."),root,env)
    bp=pin(physical(binary));native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed actual native build input")
    outcome["native_original_attempted"]=True
    run(proof,"native-original",[binary],root,env,timeout=60)
    outcome["native_original_executed"]=True
    native.verify_snapshot(snapshot,manifest);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(census(root)==before and pin(physical(binary))==bp,"changed actual native compiled source or executable")
    return bp

def rust_modes(repo,work,proof,fragment,expected,rustc,outcome):
    src=work/"rust-src";src.mkdir();build=work/"rust-build";build.mkdir()
    root=fragment["rust_fragment"].encode();types=fragment["rust_types"].encode();trait=fragment["cut_trait_rust"].encode()
    require(sha(root)==fragment["rust_sha256"] and sha(types)==fragment["rust_types_sha256"] and sha(trait)==fragment["cut_trait_sha256"],
        "different exact actual qualified retained generated source bytes")
    assets={x["path"]:x["sha256"] for x in fragment["runtime_assets"]}
    require(len(assets)==len(fragment["runtime_assets"]) and {"go_memory.rs","go_callable.rs"}<=set(assets)<=
        {"go_memory.rs","go_callable.rs","typed_ir_runtime.rs"},"different exact selected generated runtime modules")
    memory=tracked(repo,"internal/compiler/runtime/go_memory.rs")
    callable=tracked(repo,"internal/compiler/runtime/typed_ir_callable.rs")
    runtime={"go_memory.rs":memory,"go_callable.rs":callable}
    if "typed_ir_runtime.rs" in assets:
        source=tracked(repo,"internal/compiler/typed_ir_rust.go")
        matches=re.findall(rb"const typedIRRustRuntime = `([^`]*)`",source)
        require(len(matches)==1,"different exact canonical embedded Rust runtime source");runtime["typed_ir_runtime.rs"]=matches[0]
    require(all(sha(raw)==assets[name] for name,raw in runtime.items()),"different actual retained generated runtime bytes")
    template=tracked(repo,FIXTURE+"rust_probe.rs")
    cuts={row["declaration"]["function"]:row for row in fragment["cuts"]}
    require(set(cuts)=={"Count","leafEntryRevisions","getUint16At"} and len(fragment["error_read_cuts"])==1 and
        fragment["receiver"]["rust_type"]=="crate::go_memory::Ptr<crate::go_memory_types::Record_5>","different exact metadata selected typed ABI")
    replacements={
        b"@NODE@":b"Record_5",b"@ROOT@":fragment["rust_symbol"].encode(),
        b"@COUNT@":cuts["Count"]["rust_name"].encode(),b"@REVISIONS@":cuts["leafEntryRevisions"]["rust_name"].encode(),
        b"@GET16@":cuts["getUint16At"]["rust_name"].encode(),b"@READ_ERROR@":fragment["error_read_cuts"][0]["rust_name"].encode(),
        b"@EXTRA_RUNTIME@":b"mod typed_ir_runtime;" if "typed_ir_runtime.rs" in assets else b"",
    }
    main=template
    for marker,replacement in replacements.items():
        require(main.count(marker)==1,"different exact metadata source ABI placeholder");main=main.replace(marker,replacement)
    require(b"@" not in main,"unresolved private source ABI template")
    inputs={"main.rs":main,"root.rs":root,"go_memory_types.rs":types,"go_root_cut_abi.rs":trait,**runtime}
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
        crate="private_meta_cache_"+mode;binary=build/crate;dep=build/(crate+".d")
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
        outcome["rust_modes_attempted"].append(mode)
        run(proof,"rust-"+mode+"-meta_cache",[binary],src,env,timeout=60,expect=(b"",expected))
        outcome["rust_modes_executed"].append(mode)
        require(pin(physical(binary))==bp and physical(dep)==dr and census(src)==before,"changed Rust linked source or executable")
        result[mode]={"binary":bp,"dependency_sha256":sha(dr),"source_prerequisites":len(paths),"stderr_sha256":sha(physical(proof/("rust-"+mode+"-meta_cache.stderr")))}
        print("ACTUAL "+mode+" ORIGINAL NODE METADATA CACHE:\n"+physical(proof/("rust-"+mode+"-meta_cache.stderr")).decode(),end="",flush=True)
    jsonfile(proof/"rust-source-custody.json",{"inputs":{n:pin(raw) for n,raw in inputs.items()},"rustc_version":pin(version),"linked_modes":result})
    return result


def main():
    parser=argparse.ArgumentParser()
    for name in ("repo","original","archive","structural","work","go-tool","rustc"):parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    repo=a.repo.resolve(strict=True);original=a.original.resolve(strict=True)
    work=a.work
    require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists() and not work.is_relative_to(repo) and not work.is_relative_to(original),"different fresh physical runtime workspace")
    work.mkdir(mode=0o700);proof=work/"proof";proof.mkdir()
    row={"outcome":"incomplete","native_original_attempted":False,"native_original_executed":False,"rust_modes_attempted":[],"rust_modes_executed":[],"historical_compiler_native_replayed":False}
    try:
        source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        require(native.git_bytes(original,"status","--porcelain=v1","--untracked-files=all")==b"","different clean original source")
        fragment=pure.verify_retained(a.archive,a.structural,{p:original/p for p in pure.EXPECTED_FILES})
        row["retained_generated_source_qualified"]=True
        row["native_binary"]=fresh_native(repo,original,work,proof,a.go_tool,row)
        native_out=physical(proof/"native-original.stderr")
        require(physical(proof/"native-original.stdout")==b"" and native_out==EXPECTED and native_out.count(b"\n")==12,"different actual native original metadata cache oracle")
        print("ACTUAL NATIVE ORIGINAL NODE METADATA CACHE:\n"+native_out.decode(),end="",flush=True)
        row["native_observations"]=pin(native_out)
        row["rust"]=rust_modes(repo,work,proof,fragment,native_out,a.rustc,row)
        row["outcome"]="original_node_meta_cache_native_debug_release_exact"
        row["observations"]=12
        row["same_live_generated_receiver"]=True
        row["hand_explicit_cuts"]=["Count","leafEntryRevisions","getUint16At","ErrCorruptedNode nilness"]
        row["whole_application_layout_error_identity_authority"]=False
        source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
        require(native.git_bytes(original,"status","--porcelain=v1","--untracked-files=all")==b"","changed actual original source")
        return 0
    finally:
        jsonfile(proof/"RESULT.json",row)
        print("RG_ORIGINAL_META_CACHE_LIVE "+json.dumps(row,sort_keys=True),flush=True)
if __name__=="__main__":sys.exit(main())
