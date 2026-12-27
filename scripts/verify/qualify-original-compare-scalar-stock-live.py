#!/usr/bin/env python3
"""Fresh actual original compareTreeKey after its new private source emission.
Use one native original oracle and Go-free debug/release of its actual generated
body/runtime. Input fixtures are independent of native observations. No DB,
prior translator or native execution replay; no general iterator authority.
"""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path,PurePosixPath
import re
import shutil
import sys

def exact_module(root,name,file,digest):
    p=root/"scripts/verify"/file;raw=p.read_bytes()
    if p.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!=digest:
        raise ValueError("different exact definition-only source helper "+file)
    spec=importlib.util.spec_from_file_location(name,p)
    if spec is None or spec.loader is None:raise ValueError("missing exact source helper")
    mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
    if p.read_bytes()!=raw:raise ValueError("changed exact source helper "+file)
    return mod
helpers=Path(os.environ["RG_EXACT_COMPARE_SOURCE_HELPERS"]).resolve(strict=True)
prior=exact_module(helpers,"compare_native_snapshot_helpers","qualify-original-get16-live.py","a6092b50ab134650eb1baab78401f57602c3f3a6")
native,compose,shared,old=prior.native,prior.compose,prior.shared,prior.old
require,pin,physical,blob,write,jsonfile,source_pin,tracked,census,run=(getattr(shared,k) for k in ("require","pin","physical","blob","write","jsonfile","source_pin","tracked","census","run"))
sha=prior.sha
FIXTURE="testdata/typed_ir/treedb_original_compare_stock_live/"
MODULE="treedb.dev/compare-selected-witness"
IDENTITY="go.func/v1:treedb.dev/internal/tree#compareTreeKey"
FILE_SHA="ea6b6690eb6969d6dc8e35c9ef2229cafb3a520bdb84e02781983af6f4c0a097"
DECL_SHA="81995eb1c7a3b8a9b620a81824b30ee9f2107437567e7d6a00886668ae82bb54"
def checked_source(proof_source,original,repo,proof):
    result_raw=physical(proof_source/"RESULT.json");diag_raw=physical(proof_source/"diagnostics.json")
    require(len(result_raw)<=8<<20 and len(diag_raw)<=16<<20,"different bounded actual new source receipts")
    result=json.loads(result_raw);diagnostics=json.loads(diag_raw)
    require(result["outcome"]=="original_compare_private_fragment_observed" and result["diagnostics_sha256"]==sha(diag_raw) and
        result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and
        diagnostics["graph_state"]=="not_built" and diagnostics["functions"]==[] and diagnostics["override_candidates"]==[],
        "actual new compare source did not produce verified private fragment")
    orig=physical(original/"internal/tree/tree.go");source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(sha(orig)==FILE_SHA and sha(orig[4224:4472])==DECL_SHA,"different exact actual native counterpart source")
    focus=diagnostics["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"]
    root=focus["bodies"][0];local=focus["local_body"];frag=local["fragment"]["scalar_stock_receipt"]
    require(focus["root"]==IDENTITY and focus["complete_direct_static_census"] is True and len(focus["bodies"])==1 and len(focus["sites"])==5 and
        root["id"]==IDENTITY and root["go_sha256"]==FILE_SHA and root["go_start"]==4224 and root["go_end"]==4472 and
        root["declaration_sha256"]==DECL_SHA and local["status"]=="local_ir_checked" and local["startup_expanded"] is False and
        local["emission_authority"] is False and local["fragment"]["status"]=="fragment_rendered" and
        frag["schema"]=="go2rust-focused-local-scalar-stock-rust-fragment/v1" and frag["root"]==IDENTITY and
        frag["startup_authority"] is False and frag["application_authority"] is False,
        "different actual verified original scalar comparison scope")
    stock=frag["physical"];require(stock==local["scalar_stock"] and stock["read_only"] is True and
        stock["startup_authority"] is False and stock["emission_authority"] is False and len(stock["calls"])==3,
        "different complete actual checked scalar stock receipt")
    sites=[(4304,4330),(4339,4365),(4451,4470)]
    actual=sorted(stock["calls"],key=lambda row:row["source"]["go_start"])
    for row,(a,b),width in zip(actual,sites,(8,8,0)):
        require(row["source"]=={"known":True,"go_start":a,"go_end":b} and row.get("guarded_width",0)==width and
            row["symbol"]>0 and row["instance"]>0 and row["result"]>0 and len(row["inputs"])==(1 if width else 2) and
            (all(row.get(k,0)>0 for k in ("receiver_place","receiver_value","callable","guard_branch","guard_true")) if width else
             not any(row.get(k) for k in ("receiver_place","receiver_value","callable","guard_branch","guard_true"))),
            "different actual original stock call operand/receiver roster")
    source=frag["rust_fragment"].encode();types=frag["rust_types"].encode();symbol=frag["rust_symbol"]
    require(sha(source)==frag["rust_sha256"]==result["fragment"]["rust_sha256"] and sha(types)==frag["rust_types_sha256"] and
        re.fullmatch(r"s_[0-9]+_g_compareTreeKey",symbol) and [a["rust_type"] for a in frag["params"]]==["crate::go_memory::Slice<u8>"]*2 and
        [a["rust_type"] for a in frag["results"]]==["i64"] and source.count(b"u64::from_be_bytes(")==2 and source.count(b"let mut __rg_ord: i64")==1,
        "different actual newly emitted comparator ABI/code")
    require(len(frag["stock_records"])==1 and re.fullmatch(r"Record_[0-9]+",frag["stock_records"][0]),"different exact nominal stock record")
    record=frag["stock_records"][0]
    expected_type=f"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct {record} {{\n}}\n\n".encode()
    require(types==expected_type,"different exact generated stateless endian record")
    assets={row["path"]:row["sha256"] for row in frag["runtime_assets"]}
    require(len(assets)==len(frag["runtime_assets"]) and set(assets) in ({"go_memory.rs","go_callable.rs"},{"go_memory.rs","go_callable.rs","typed_ir_runtime.rs"}),
        "different exact existing runtime asset roster")
    sources={}
    for row in frag["runtime_sources"]:
        name=row["path"];data=row["source"].encode()
        require(name in assets and name not in sources and sha(data)==row["sha256"]==assets[name],"different actual runtime receipt bytes")
        if name=="go_memory.rs":require(data==tracked(repo,"internal/compiler/runtime/go_memory.rs"),"different exact tracked memory runtime bytes")
        elif name=="go_callable.rs":require(data==tracked(repo,"internal/compiler/runtime/typed_ir_callable.rs"),"different exact tracked callable runtime bytes")
        else:
            rust_file=tracked(repo,"internal/compiler/typed_ir_rust.go")
            prefix=b"const typedIRRustRuntime = `";require(rust_file.count(prefix)==1,"different exact embedded scalar runtime definition")
            require(data==rust_file.split(prefix,1)[1].split(b"`",1)[0],"different exact embedded scalar runtime bytes")
        sources[name]=data
    require(set(sources)==set(assets),"incomplete actual emitted runtime sources")
    write(proof/"source-result.json",result_raw);write(proof/"source-diagnostics.json",diag_raw)
    return {"root.rs":source,"go_memory_types.rs":types,**sources},symbol,{"root":root,"rust_sha256":sha(source),"types_sha256":sha(types),"source_result_sha256":sha(result_raw),"diagnostics_sha256":sha(diag_raw),"physical":stock}

def fresh_native(repo,original,work,proof,go):
    native.check_snapshot_inputs();shared.check_dependency_and_tool_paths()
    env=compose.native_environment(original,work,proof,go)
    entries=native.pinned_tree(original,old.ORIGINAL,old.ORIGINAL_TREE)
    for name,want in (("go.mod","01d10380cb96f256d108836a4a5dce102752068d"),("go.sum","fe7fef4db2959524b6e3cd89c721a31c540924ea")):
        require(entries[name]==("100644","blob",want),"different pinned original native manifest")
    mod=native.git_bytes(original,"cat-file","blob",entries["go.mod"][2]);summ=native.git_bytes(original,"cat-file","blob",entries["go.sum"][2])
    require(blob(mod)==entries["go.mod"][2] and blob(summ)==entries["go.sum"][2],"different actual native original manifest bytes")
    source=tracked(repo,FIXTURE+"native_probe.go");observer=tracked(repo,FIXTURE+"native_observer.go.txt")
    discover=work/"native-discovery";native.native_module(discover,mod,summ,original,source,MODULE);before=census(discover)
    selected,mandatory,dirs=prior.local_selection(native.selected_list(discover,proof,"native-discovery-source",env,go),original,MODULE)
    require(census(discover)==before,"changed native discovery source")
    paths=set(mandatory);paths.update(name for name in entries if PurePosixPath(name).parent.as_posix() in dirs)
    snapshot=work/"native-snapshot";manifest=native.stage_pinned_files(original,snapshot,entries,paths)
    observer_path="internal/tree/zz_rusty_gopher_compare_witness.go"
    require(observer_path not in entries and observer_path not in manifest,"different exclusive native observer path")
    dest=snapshot/native.safe_path(observer_path);write(dest,observer);dest.chmod(0o400)
    manifest[observer_path]={"git":blob(observer),"pin":pin(observer),"mode":0o400}
    native.verify_snapshot(snapshot,manifest)
    jsonfile(proof/"native-original-source-snapshot.json",{"commit":old.ORIGINAL,"tree":old.ORIGINAL_TREE,"files":manifest})
    root=work/"native";native.native_module(root,mod,summ,snapshot,source,MODULE);before=census(root)
    selected2,required2,dirs2=prior.local_selection(native.selected_list(root,proof,"native-snapshot-selected-source",env,go),snapshot,MODULE,observer_path=observer_path)
    require((selected2,required2,dirs2)==(selected,mandatory,dirs),"different native immutable original selected source roster")
    native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed native observer command source")
    binary=work/"native-compare"
    run(proof,"native-build",shared.verified_tool_command(go,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."),root,env)
    bp=pin(physical(binary));native.verify_snapshot(snapshot,manifest);require(census(root)==before,"changed actual native build input")
    run(proof,"native-original",[binary],root,env,timeout=60,expect=(b"",expected_bytes()))
    observed=physical(proof/"native-original.stderr")
    native.verify_snapshot(snapshot,manifest);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(census(root)==before and pin(physical(binary))==bp,"changed actual native compiled source or executable")
    print("ACTUAL NATIVE ORIGINAL COMPARE:\n"+observed.decode(),end="",flush=True)
    return observed,{"binary":bp,"source_files":len(manifest),"stderr_sha256":sha(observed)}

EXPECTED=[
("nil-nil","true/0/0/","true/0/0/",0),("nil-empty","true/0/0/","false/0/0/",0),
("empty-zero","false/0/0/","false/1/1/00",-1),("prefix","false/2/2/00ff","false/3/3/00ff00",-1),
("unsigned-short","false/1/1/ff","false/1/1/80",1),("unsigned-reverse","false/1/1/80","false/1/1/ff",-1),
("word-equal","false/8/8/0102030405060708","false/8/8/0102030405060708",0),
("word-first","false/8/8/00ffffffffffffff","false/8/8/8000000000000000",-1),
("word-last","false/8/8/01020304050607ff","false/8/8/0102030405060780",1),
("word-unsigned","false/8/8/ff00000000000000","false/8/8/7fffffffffffffff",1),
("word-vs-prefix","false/8/8/0102030405060708","false/7/7/01020304050607",1),
("word-shifted","false/8/9/0102030405060708","false/8/10/0102030405060708",0),
("word-shifted-last","false/8/9/0102030405060708","false/8/10/0102030405060709",-1),
("cap-tail","false/1/8/01","false/8/8/0100000000000000",-1)]
def expected_bytes():return "".join(f"{label}\t{a}\t{b}\t{result}\n" for label,a,b,result in EXPECTED).encode()
def rust_modes(repo,work,proof,inputs,symbol,expected,rustc):
    src=work/"rust-src";src.mkdir();build=work/"rust-build";build.mkdir()
    driver=tracked(repo,FIXTURE+"rust_probe.rs").decode()
    require(driver.count("@METHOD@")==1 and driver.count("@EXTRA@")==1,"different exact independent Rust caller ABI")
    driver=driver.replace("@METHOD@",symbol).replace("@EXTRA@","mod typed_ir_runtime;" if "typed_ir_runtime.rs" in inputs else "")
    require("@" not in driver,"different actual resolved Rust caller")
    inputs={**inputs,"main.rs":driver.encode()}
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
        crate="private_compare_"+mode;binary=build/crate;dep=build/(crate+".d")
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
        run(proof,"rust-"+mode+"-compare",[binary],src,env,timeout=60,expect=(b"",expected))
        require(pin(physical(binary))==bp and physical(dep)==dr and census(src)==before,"changed Rust linked source or executable")
        for name,row in tool_rows.items():require((tools/name).resolve(strict=True)==Path(row["path"]) and pin(physical(Path(row["path"])))==row["pin"],"changed exact selected Rust linker tool")
        require(shutil.which("go",path=str(tools)) is None,"Go unexpectedly present after actual Rust run")
        result[mode]={"binary":bp,"dependency_sha256":sha(dr),"source_prerequisites":len(paths),"stderr_sha256":sha(physical(proof/("rust-"+mode+"-compare.stderr")))}
        print("ACTUAL "+mode+" ORIGINAL COMPARE:\n"+physical(proof/("rust-"+mode+"-compare.stderr")).decode(),end="",flush=True)
    jsonfile(proof/"rust-source-custody.json",{"inputs":{n:pin(raw) for n,raw in inputs.items()},"rustc_version":pin(version),"linked_modes":result})
    return result


def main():
    p=argparse.ArgumentParser()
    for name in ("repo","original","source-proof","work","rustc","go-tool"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args();repo,original,work=a.repo,a.original,a.work
    for path in (repo,original,a.source_proof,a.rustc,a.go_tool):
        require(path.is_absolute() and path.resolve(strict=True)==path,"different exact physical original compare input")
    require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh original compare runtime output")
    work.mkdir();proof=work/"proof";proof.mkdir()
    inputs,symbol,source=checked_source(a.source_proof,original,repo,proof)
    observed,native_receipt=fresh_native(repo,original,work,proof,a.go_tool)
    modes=rust_modes(repo,work,proof,inputs,symbol,observed,a.rustc)
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(physical(a.source_proof/"RESULT.json")==physical(proof/"source-result.json") and
        physical(a.source_proof/"diagnostics.json")==physical(proof/"source-diagnostics.json"),"different actual source proof after native/Rust")
    result={"status":"PASS","observations":len(EXPECTED),"generated_source":source,"native":native_receipt,"rust":modes,
        "native_original_replayed":False,"source_translation_replayed":False,"application_authority":False,"general_iterator_authority":False}
    jsonfile(proof/"RESULT.json",result)
    print("ACTUAL ORIGINAL COMPARE PARITY "+json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":main()
