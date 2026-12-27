#!/usr/bin/env python3
"""Retain the exact actual native Get16 17 rows from the previous
linker-PATH refusal and run the first fresh Go-free Rust D/R only.
No old native, source translator, database, or executable replay.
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
import zipfile

FOLDER=Path(__file__).resolve(strict=True).parent
previous=FOLDER/"qualify-original-get16-live.py"
raw=previous.read_bytes()
if previous.is_symlink() or hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\x00"+raw).hexdigest()!="a6092b50ab134650eb1baab78401f57602c3f3a6":
    raise ValueError("different exact previous fresh native witness source")
spec=importlib.util.spec_from_file_location("get16_native_measured",previous)
if spec is None or spec.loader is None:raise ValueError("missing exact prior source/native witness")
prior=importlib.util.module_from_spec(spec);spec.loader.exec_module(prior)
native=prior.native;old=prior.old
require,pin,physical,blob,write,jsonfile,source_pin,tracked,census,run,sha=(
    getattr(prior,k) for k in ("require","pin","physical","blob","write","jsonfile","source_pin","tracked","census","run","sha"))
ARTIFACT=18000317461
ARCHIVE_BYTES=365037
ARCHIVE_SHA="adcb133c66d0eb4d60d01dbeec54af323bd9a6025b39ed00da2328f3cb4ef756"
RUST_SHA=prior.RUST_SHA
MEMORY_SHA=prior.MEMORY_SHA
FIXTURE=prior.FIXTURE
TAGS={"fresh-native-profile","fresh-native-module-cache","native-discovery-source","native-snapshot-selected-source","native-build","native-original"}
MEMBERS={"proof/retained-diagnostics.json","proof/retained-source.json","proof/fresh-native-module-custody.json",
    "proof/native-original-source-snapshot.json","rust-src/main.rs","rust-src/root.rs","rust-src/go_memory.rs"}|{
    "proof/"+tag+ext for tag in TAGS for ext in (".stdout",".stderr",".status.json")}
OBSERVER="internal/tree/zz_rusty_gopher_get16_witness.go"

def archived_selection(raw,observer):
    actual_rows=list(prior.prior.stream_json(raw));rows={r["ImportPath"]:r for r in actual_rows}
    require(len(rows)==len(actual_rows),"duplicate actual historical source package")
    require(prior.MODULE in rows and "treedb.dev/internal/tree" in rows,"different actual historical selected tree package")
    result={};mandatory={"go.mod","go.sum"};dirs=set();root=None
    for name,r in rows.items():
        require(not r.get("Error") and not r.get("DepsErrors"),"retained actual selected source package error")
        if name==prior.MODULE or not(name=="treedb.dev" or name.startswith("treedb.dev/")):continue
        mod=r.get("Module") or {};replace=mod.get("Replace") or {}
        d=PurePosixPath(r["Dir"]);base=PurePosixPath(replace["Dir"])
        require(base.is_absolute() and d.is_relative_to(base) and mod["Path"]=="treedb.dev" and replace["GoMod"]==str(base/"go.mod"),"different retained actual local module identity")
        if root is None:root=base
        require(base==root and str(d)==r["Dir"],"different retained actual source directory")
        rel=d.relative_to(root).as_posix()
        if rel!=".":native.safe_path(rel)
        require(rel not in dirs and not any(r.get(k) for k in native.UNSUPPORTED_CATEGORIES),"different actual selected package roster")
        dirs.add(rel);files={}
        for category in native.FILE_CATEGORIES:
            paths=[]
            for value in r.get(category,[]):
                p=PurePosixPath(value)
                if p.is_absolute():require(category=="CompiledGoFiles" and p.is_relative_to(d),"different actual compiled local file")
                else:p=d/p
                require(p.is_relative_to(d) and (category in native.NESTED_FILE_CATEGORIES or p.parent==d),"selected actual source escaped owner")
                local=p.relative_to(root).as_posix();native.safe_path(local);paths.append(local);mandatory.add(local)
            require(len(paths)==len(set(paths)),"duplicate historical selected source")
            files[category]=paths
        require(files["GoFiles"] and files["GoFiles"]==files["CompiledGoFiles"] and
            (name!="treedb.dev/internal/tree" or len(files["GoFiles"])==16+observer),"different actual retained compiled tree source roster")
        if name=="treedb.dev/internal/tree":
            require(all(files[k].count(OBSERVER)==(1 if observer and k in ("GoFiles","CompiledGoFiles") else 0) for k in native.FILE_CATEGORIES),
                "different actual exclusive diagnostic observer source")
            if observer:
                for k in ("GoFiles","CompiledGoFiles"):files[k].remove(OBSERVER)
                mandatory.remove(OBSERVER)
        result[name]={"dir":rel,"files":files,"imports":r.get("Imports",[]),"import_map":r.get("ImportMap",{}),"deps":r.get("Deps",[]),
            "embed_patterns":r.get("EmbedPatterns",[]),"test_embed_patterns":r.get("TestEmbedPatterns",[]),"xtest_embed_patterns":r.get("XTestEmbedPatterns",[]),
            "module":{"path":mod["Path"],"version":mod.get("Version"),"go_version":mod.get("GoVersion")}}
    require(root is not None and "treedb.dev/internal/tree" in result,"missing actual historical tree source graph")
    return result,mandatory,dirs,root

def retained_native(archive,source_archive,repo,original,proof,root):
    require(len(MEMBERS)==25 and archive.stat().st_size==ARCHIVE_BYTES,"different exact measured native proof archive")
    with archive.open("rb") as f:raw=f.read(ARCHIVE_BYTES+1)
    require(len(raw)==ARCHIVE_BYTES and sha(raw)==ARCHIVE_SHA,"different actual prior native artifact bytes")
    data={}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        rows=z.infolist()
        require(len(rows)==25 and {r.filename for r in rows}==MEMBERS and all(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and
            not(r.flag_bits&1) and 0<=r.file_size<=16<<20 for r in rows) and sum(r.file_size for r in rows)<=48<<20,"different bounded native artifact member roster")
        for row in rows:
            value=z.read(row);require(len(value)==row.file_size,"different actual prior native member extent");data[row.filename]=value
    def member(n):return data["proof/"+n]
    for tag in TAGS:
        status=json.loads(member(tag+".status.json"))
        require(status=={"exit":0,"stdout":list(pin(member(tag+".stdout"))),"stderr":list(pin(member(tag+".stderr")))}, "different actual prior native command success receipt "+tag)
    stdout,stderr=member("native-original.stdout"),member("native-original.stderr")
    require(stdout==b"" and stderr==prior.expected_bytes(),"different exact measured 17 native Get16 rows")
    require(member("retained-diagnostics.json")==physical(proof/"source"/"retained-diagnostics.json") and
        member("retained-source.json")==physical(proof/"source"/"retained-source.json") and sha(member("retained-diagnostics.json"))==prior.DIAGNOSTICS_SHA,
        "different prior exact retained source reauthentication")
    memory=prior.prior.common.tracked_compiler_asset(repo,"internal/compiler/runtime/go_memory.rs")
    main=tracked(repo,FIXTURE+"rust_probe.rs")
    require(data["rust-src/root.rs"]==root and data["rust-src/go_memory.rs"]==memory and data["rust-src/main.rs"]==main and
        sha(root)==RUST_SHA and sha(memory)==MEMORY_SHA,"different prior exact staged but unexecuted Rust sources")
    profile=json.loads(member("fresh-native-profile.stdout"))
    require(profile=={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOTOOLCHAIN":"local",
        "GOPROXY":"off","GOSUMDB":"off","GOWORK":"off","GOENV":""},"different measured original native cache-only profile")
    modules=[];allowed={tuple(line.split()) for line in physical(original/"go.sum").decode().splitlines()}
    for row in prior.prior.stream_json(member("fresh-native-module-cache.stdout")):
        path,version=row.get("Path"),row.get("Version")
        require(isinstance(path,str) and isinstance(version,str) and not row.get("Error"),"different actual prior native module receipt")
        for what,field,v in (("Zip","Sum",version),("GoMod","GoModSum",version+"/go.mod")):
            if row.get(what) or row.get(field):require((path,v,row.get(field)) in allowed,"different actual retained pinned module checksum")
        modules.append({"path":path,"version":version,"sum":row.get("Sum",""),"go_mod_sum":row.get("GoModSum","")})
    require(modules and modules==json.loads(member("fresh-native-module-custody.json")),"different checked native module custody")
    s1,m1,d1,root1=archived_selection(member("native-discovery-source.stdout"),False)
    s2,m2,d2,root2=archived_selection(member("native-snapshot-selected-source.stdout"),True)
    require((s1,m1,d1)==(s2,m2,d2) and root1!=root2 and root2.name=="native-snapshot","different measured immutable native snapshot selection")
    saved=json.loads(member("native-original-source-snapshot.json"));manifest=saved["files"]
    require(saved["commit"]==old.ORIGINAL and saved["tree"]==old.ORIGINAL_TREE,"different recorded actual native original Git selection")
    entries=native.pinned_tree(original,old.ORIGINAL,old.ORIGINAL_TREE)
    paths=set(m1);paths.update(n for n in entries if PurePosixPath(n).parent.as_posix() in d1)
    require(set(manifest)==paths|{OBSERVER} and OBSERVER not in entries and 0<len(paths)<=native.MAX_PATHS,"different exact prior native Git snapshot file roster")
    observer=tracked(repo,FIXTURE+"native_observer.go.txt")
    require(manifest[OBSERVER]=={"git":blob(observer),"pin":list(pin(observer)),"mode":0o400},"different prior measured independent native observer")
    total=0
    for name in sorted(paths):
        mode,kind,id_=entries[name]
        require(kind=="blob" and mode in ("100644","100755"),"different actual retained original Git blob mode")
        size=int(native.git_bytes(original,"cat-file","-s",id_).strip())
        require(0<=size<=native.MAX_FILE and total+size<=native.MAX_BYTES,"different bounded retained original Git source extent")
        content=native.git_bytes(original,"cat-file","blob",id_);total+=len(content)
        require(len(content)==size and blob(content)==id_ and manifest[name]=={"git":id_,"pin":list(pin(content)),
            "mode":0o500 if mode=="100755" else 0o400},"different independently reauthenticated prior source snapshot file "+name)
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    write(proof/"retained-native.stdout",stdout);write(proof/"retained-native.stderr",stderr)
    receipt={"artifact":ARTIFACT,"archive_sha256":ARCHIVE_SHA,"archive_bytes":ARCHIVE_BYTES,
        "members":{k:sha(v) for k,v in data.items()},"status":json.loads(member("native-original.status.json")),
        "git_snapshot_files":len(paths),"git_snapshot_bytes":total,"source_archive":prior.ARCHIVE_SHA,
        "native_replayed":False,"prior_native_binary_hash_published":False,"previous_rust_compiler_invoked":False}
    jsonfile(proof/"retained-native-receipt.json",receipt)
    return stderr,receipt

def rust_modes(repo,work,proof,root,expected,rustc):
    src=work/"rust-src";src.mkdir();build=work/"rust-build";build.mkdir()
    memory=prior.prior.common.tracked_compiler_asset(repo,"internal/compiler/runtime/go_memory.rs")
    require(sha(memory)==MEMORY_SHA and sha(root)==RUST_SHA,"different exact actual generated source/runtime bytes")
    inputs={"main.rs":tracked(repo,FIXTURE+"rust_probe.rs"),"root.rs":root,"go_memory.rs":memory}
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
        crate="private_get16_"+mode;binary=build/crate;dep=build/(crate+".d")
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
        run(proof,"rust-"+mode+"-get16",[binary],src,env,timeout=60,expect=(b"",expected))
        require(pin(physical(binary))==bp and physical(dep)==dr and census(src)==before,"changed Rust linked source or executable")
        result[mode]={"binary":bp,"dependency_sha256":sha(dr),"source_prerequisites":len(paths),"stderr_sha256":sha(physical(proof/("rust-"+mode+"-get16.stderr")))}
        print("ACTUAL "+mode+" ORIGINAL GET16:\n"+physical(proof/("rust-"+mode+"-get16.stderr")).decode(),end="",flush=True)
    jsonfile(proof/"rust-source-custody.json",{"inputs":{n:pin(raw) for n,raw in inputs.items()},"rustc_version":pin(version),"linked_modes":result})
    return result


def main():
    p=argparse.ArgumentParser()
    for name in ("repo","original","source-archive","native-archive","work","rustc"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args();repo,original,work=a.repo,a.original,a.work
    for path in (repo,original,a.source_archive,a.native_archive,a.rustc):require(path.is_absolute() and path.resolve(strict=True)==path,"different exact physical retained-source inputs")
    require(work.is_absolute() and work.parent.resolve(strict=True)==work.parent and not work.exists(),"different fresh Go-free retained runtime output")
    work.mkdir();proof=work/"proof";proof.mkdir();source_proof=proof/"source";source_proof.mkdir()
    root=prior.retained_source(a.source_archive,original,source_proof)
    expected,receipt=retained_native(a.native_archive,a.source_archive,repo,original,proof,root)
    print("RETAINED ACTUAL NATIVE ORIGINAL GET16:\n"+expected.decode(),end="",flush=True)
    modes=rust_modes(repo,work,proof,root,expected,a.rustc)
    require(sha(physical(a.source_archive))==prior.ARCHIVE_SHA and sha(physical(a.native_archive))==ARCHIVE_SHA and
        prior.prior.git(original,"status","--porcelain=v1","--untracked-files=all")==b"","changed exact retained source or native input")
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    result={"status":"PASS","observations":17,"normal_values":8,"caught_bounds_failures":9,"retained_native":receipt,"rust":modes,
        "generated_source_sha256":RUST_SHA,"native_original_replayed":False,"source_translation_replayed":False,"panic_identity_or_message_authority":False,"application_authority":False}
    jsonfile(proof/"RESULT.json",result);print("RETAINED NATIVE FIRST FRESH RUST GET16 "+json.dumps(result,sort_keys=True),flush=True)
if __name__=="__main__":main()
