#!/usr/bin/env python3
"""Private Git-object native source snapshot for a fresh original component.

The live original checkout is discovery only. Native build uses a separate
read-only source snapshot from the exact original Git tree; no old program or
writer is loaded. Scope is the original local module, not an independent
re-authorship of the transitive stock SDK or cached external module graph.
"""
import importlib.util
import json
import os
from pathlib import Path,PurePosixPath
import shutil
import stat
import subprocess
import tempfile

FOLDER=Path(__file__).resolve(strict=True).parent
spec=importlib.util.spec_from_file_location("owned_factory_shared_native_input",FOLDER/"owned-observer-native-input.py")
if spec is None or spec.loader is None:raise ValueError("missing actual shared native input helper")
old=importlib.util.module_from_spec(spec);spec.loader.exec_module(old)
shared=old.shared
require,pin,physical,blob,write,jsonfile,git,source_pin,tracked,census,run=(
    getattr(shared,name) for name in ("require","pin","physical","blob","write","jsonfile","git","source_pin","tracked","census","run"))
MAX_FILE=32*1024*1024
MAX_BYTES=128*1024*1024
MAX_PATHS=4000
FILE_CATEGORIES=("GoFiles","CompiledGoFiles","SFiles","HFiles","IgnoredGoFiles","IgnoredOtherFiles","TestGoFiles","XTestGoFiles",
    "EmbedFiles","TestEmbedFiles","XTestEmbedFiles")
UNSUPPORTED_CATEGORIES=("CgoFiles","CFiles","CXXFiles","MFiles","FFiles","SwigFiles","SwigCXXFiles","SysoFiles")
NESTED_FILE_CATEGORIES=("EmbedFiles","TestEmbedFiles","XTestEmbedFiles")

def safe_path(text):
    p=PurePosixPath(text)
    require(isinstance(text,str) and text and "\0" not in text and "\\" not in text and not p.is_absolute() and
        all(part not in ("",".","..",".git") for part in p.parts) and p.as_posix()==text,
        "noncanonical selected native source path")
    return p

def git_bytes(root,*args):
    return subprocess.check_output(["git","--no-replace-objects","-C",str(root),*args],stderr=subprocess.STDOUT)

def pinned_tree(original,commit,tree):
    source_pin(original,commit,tree)
    raw=git_bytes(original,"ls-tree","-rz","--full-tree",tree)
    require(raw.endswith(b"\0"),"different actual original Git tree framing")
    entries={}
    for line in raw[:-1].split(b"\0"):
        header,path=line.split(b"\t",1)
        mode,kind,id_=header.decode("ascii").split(" ")
        name=path.decode("utf-8");safe_path(name)
        require(name not in entries and len(id_)==40 and all(c in "0123456789abcdef" for c in id_),"different exact Git object entry")
        entries[name]=(mode,kind,id_)
    return entries

def verify_snapshot(snapshot,manifest):
    require(snapshot.resolve(strict=True)==snapshot and snapshot.is_dir(),"different canonical owner native snapshot")
    actual={};dirs=set()
    for p in sorted(snapshot.rglob("*")):
        require(not p.is_symlink() and p.resolve(strict=True)==p,"unproved snapshot link")
        if p.is_dir():
            dirs.add(p.relative_to(snapshot).as_posix());continue
        row=p.relative_to(snapshot).as_posix();safe_path(row)
        data=physical(p)
        actual[row]={"git":blob(data),"pin":pin(data),"mode":stat.S_IMODE(p.stat().st_mode)}
    expected_dirs={p.as_posix() for name in manifest for p in PurePosixPath(name).parents if p.as_posix()!="."}
    require(actual==manifest and dirs==expected_dirs,"different actual immutable native snapshot bytes/mode/directory roster")

def stage_pinned_files(original,snapshot,entries,paths):
    require(snapshot.is_absolute() and not snapshot.exists() and snapshot.parent.resolve(strict=True)==snapshot.parent,
        "different exclusive native snapshot directory")
    require(0<len(paths)<=MAX_PATHS and len(set(paths))==len(paths),"different bounded native snapshot path roster")
    snapshot.mkdir()
    manifest={};total=0
    for name in sorted(paths):
        relative=safe_path(name)
        require(name in entries,"untracked selected original native source "+name)
        mode,kind,id_=entries[name]
        require(kind=="blob" and mode in ("100644","100755"),"unsupported original selected Git file mode "+name)
        # No working-tree file access, even if index status hides a change.
        size=int(git_bytes(original,"cat-file","-s",id_).strip())
        require(0<=size<=MAX_FILE and total+size<=MAX_BYTES,"native Git source blob budget "+name)
        data=git_bytes(original,"cat-file","blob",id_)
        total+=len(data)
        require(len(data)==size and blob(data)==id_,"different actual bounded original Git source blob "+name)
        dest=snapshot/relative
        write(dest,data)
        physical_mode=0o500 if mode=="100755" else 0o400
        dest.chmod(physical_mode)
        manifest[name]={"git":id_,"pin":pin(data),"mode":physical_mode}
    verify_snapshot(snapshot,manifest)
    return manifest

def selected_list(root,proof,tag,env,go_tool):
    raw=run(proof,tag,shared.verified_tool_command(go_tool,"list","-mod=readonly","-deps","-compiled","-json","."),root,env)
    dec=json.JSONDecoder();unread=raw.decode();rows={}
    while unread.strip():
        stripped=unread.lstrip();row,length=dec.raw_decode(stripped);unread=stripped[length:]
        name=row["ImportPath"]
        require(name not in rows and not row.get("Error") and not row.get("DepsErrors"),"different actual source package list")
        rows[name]=row
    return rows

def local_selection(rows,source_root,probe_module,*,observer_path=None):
    require(probe_module in rows and "treedb.dev/readonly" in rows and "treedb.dev/internal/tree" in rows,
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
        if rel!=".":safe_path(rel)
        require(rel not in dirs,"different actual selected original package directory roster")
        dirs.add(rel)
        module=row.get("Module") or {};replacement=module.get("Replace") or {}
        require(module.get("Path")=="treedb.dev" and replacement.get("Dir")==str(source_root) and
            replacement.get("GoMod")==str(source_root/"go.mod"),"different actual original selected module identity")
        require(not any(row.get(k) for k in UNSUPPORTED_CATEGORIES),"unsupported native local compiled input category")
        files={}
        for category in FILE_CATEGORIES:
            values=[]
            for entry in row.get(category,[]):
                p=Path(entry)
                if p.is_absolute():
                    require(category=="CompiledGoFiles" and p.is_relative_to(directory),"different actual selected generated or external source")
                else:p=directory/p
                require(p.is_relative_to(directory),"selected native source path escaped own package")
                local=p.relative_to(directory).as_posix();safe_path(local)
                require(category in NESTED_FILE_CATEGORIES or p.parent==directory,"unexpected nested non-embed compiler source")
                path=p.relative_to(source_root).as_posix();safe_path(path)
                values.append(path)
                mandatory.add(path)
            require(len(values)==len(set(values)),"duplicate actual selected source input")
            files[category]=values
        require(files["GoFiles"] and files["GoFiles"]==files["CompiledGoFiles"] and
            (name!="treedb.dev/internal/tree" or len(files["CompiledGoFiles"])==16+(observer_path is not None)),
            "different actual original local compiled Go source roster")
        if observer_path is not None and name=="treedb.dev/internal/tree":
            require(all(files[category].count(observer_path)==(1 if category in ("GoFiles","CompiledGoFiles") else 0) for category in FILE_CATEGORIES),"different exact selected diagnostic observer source")
            for category in ("GoFiles","CompiledGoFiles"):files[category].remove(observer_path)
            mandatory.remove(observer_path)
        result[name]={"dir":rel,"files":files,"imports":row.get("Imports",[]),
            "import_map":row.get("ImportMap",{}),"deps":row.get("Deps",[]),
            "embed_patterns":row.get("EmbedPatterns",[]),"test_embed_patterns":row.get("TestEmbedPatterns",[]),
            "xtest_embed_patterns":row.get("XTestEmbedPatterns",[]),
            "module":{"path":module["Path"],"version":module.get("Version"),"go_version":module.get("GoVersion")}}
    require("treedb.dev/readonly" in result and "treedb.dev/internal/tree" in result,
        "missing actual original selected local graph")
    return result,mandatory,dirs

def native_module(root,original_mod,original_sum,replace,source,module):
    root.mkdir()
    require(original_mod.startswith(b"module treedb.dev\n"),"different original native module name")
    mod=original_mod.replace(b"module treedb.dev\n",("module "+module+"\n").encode(),1)
    mod+=b"\nrequire treedb.dev v0.0.0\nreplace treedb.dev => "+shared.go_module_string(str(replace)).encode()+b"\n"
    write(root/"go.mod",mod);write(root/"go.sum",original_sum);write(root/"main.go",source)

def native_snapshot_probe(repo,original,work,db,proof,env,go_tool,*,fixture,native,module,binary_name,expected,tag,observer=None):
    # Actual original tree is independently pinned before discovery.
    entries=pinned_tree(original,old.ORIGINAL,old.ORIGINAL_TREE)
    for name,want in (("go.mod","01d10380cb96f256d108836a4a5dce102752068d"),("go.sum","fe7fef4db2959524b6e3cd89c721a31c540924ea")):
        require(entries.get(name)==("100644","blob",want),"different original native module manifest pin")
    original_mod=git_bytes(original,"cat-file","blob",entries["go.mod"][2])
    original_sum=git_bytes(original,"cat-file","blob",entries["go.sum"][2])
    require(blob(original_mod)==entries["go.mod"][2] and blob(original_sum)==entries["go.sum"][2],
        "different actual pinned native module bytes")
    source=tracked(repo,fixture+native);write(proof/"fresh-native-factory-source.go",source)
    discovery=work/"native-discovery"
    native_module(discovery,original_mod,original_sum,original,source,module)
    discovery_before=census(discovery)
    discovery_rows=selected_list(discovery,proof,"native-discovery-source",env,go_tool)
    selected,mandatory,dirs=local_selection(discovery_rows,original,module)
    require(census(discovery)==discovery_before,"changed original discovery command source")
    # Copy all tracked files directly in any selected package directory,
    # including build-tag and ignored/test sources that influence selection.
    # Nested embed paths are explicit in the independently checked list.
    paths=set(mandatory)
    paths.update(name for name in entries if PurePosixPath(name).parent.as_posix() in dirs)
    source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    snapshot=work/"original-native-source-snapshot"
    manifest=stage_pinned_files(original,snapshot,entries,paths)
    observer_path=None
    if observer is not None:
        observer_path,observer_source=observer
        require(observer_path=="internal/tree/zz_rusty_gopher_next_witness.go" and observer_path not in entries and observer_path not in manifest,
                "different exclusive native diagnostic observer path")
        dest=snapshot/safe_path(observer_path)
        write(dest,observer_source);dest.chmod(0o400)
        manifest[observer_path]={"git":blob(observer_source),"pin":pin(observer_source),"mode":0o400}
        verify_snapshot(snapshot,manifest)
        write(proof/"fresh-private-native-observer.go",observer_source)
        jsonfile(proof/"native-diagnostic-observer-pin.json",{"path":observer_path,"independent_added_source":True,"pin":pin(observer_source)})
    jsonfile(proof/"native-original-source-snapshot.json",{"commit":old.ORIGINAL,"tree":old.ORIGINAL_TREE,"files":manifest})
    root=work/"native"
    native_module(root,original_mod,original_sum,snapshot,source,module)
    before=census(root)
    actual_rows=selected_list(root,proof,"native-snapshot-selected-source",env,go_tool)
    actual,required,actual_dirs=local_selection(actual_rows,snapshot,module,observer_path=observer_path)
    require(actual==selected and required==mandatory and actual_dirs==dirs,"different actual immutable native snapshot package/file roster")
    jsonfile(proof/"native-original-local-source-custody.json",actual)
    verify_snapshot(snapshot,manifest)
    require(census(root)==before,"changed native snapshot command source before build")
    binary=work/binary_name
    run(proof,"native-build",shared.verified_tool_command(go_tool,"build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."),root,env)
    verify_snapshot(snapshot,manifest)
    require(census(root)==before and binary.is_file() and os.access(binary,os.X_OK),"different actual native snapshot source/binary")
    binary_pin=pin(physical(binary));old.check_db(db)
    if expected is None:
        run(proof,tag,[binary,db],root,env,timeout=60)
    else:
        run(proof,tag,[binary,db],root,env,timeout=60,expect=(b"",expected))
    old.check_db(db);verify_snapshot(snapshot,manifest);source_pin(original,old.ORIGINAL,old.ORIGINAL_TREE)
    require(pin(physical(binary))==binary_pin and census(root)==before,"changed native snapshot binary/command source")
    return binary_pin

def check_snapshot_inputs():
    # Pure neutral Git source object control, not a native application.
    with tempfile.TemporaryDirectory(prefix="owned native source snapshot ") as tmp:
        root=Path(tmp).resolve(strict=True);original=root/"original";original.mkdir()
        git(original,"init","--quiet","--object-format=sha1")
        path=original/"selected.go";path.write_bytes(b"package neutral\nvar x=1\n")
        git(original,"add","--","selected.go")
        (original/"link").symlink_to("selected.go")
        git(original,"add","--","link")
        git(original,"-c","user.name=Local Snapshot","-c","user.email=local-snapshot@example.invalid","-c","commit.gpgsign=false","-c","core.hooksPath=/dev/null","commit","--quiet","-m","pure source snapshot")
        commit=git(original,"rev-parse","HEAD");tree=git(original,"rev-parse","HEAD^{tree}")
        git(original,"update-index","--assume-unchanged","--","selected.go")
        path.write_bytes(b"package neutral\nvar x=2\n")
        entries=pinned_tree(original,commit,tree)
        snapshot=root/"snapshot";manifest=stage_pinned_files(original,snapshot,entries,{"selected.go"})
        require(physical(snapshot/"selected.go")==b"package neutral\nvar x=1\n","snapshot accidentally copied mutable working source")
        def rejects(call):
            try:call()
            except ValueError:return
            raise ValueError("accepted unproved native snapshot input")
        rejects(lambda:stage_pinned_files(original,root/"bad-link",entries,{"link"}))
        rejects(lambda:stage_pinned_files(original,root/"missing",entries,{"missing.go"}))
        (snapshot/"selected.go").chmod(0o600);(snapshot/"selected.go").write_bytes(b"changed")
        (snapshot/"selected.go").chmod(0o400)
        rejects(lambda:verify_snapshot(snapshot,manifest))
