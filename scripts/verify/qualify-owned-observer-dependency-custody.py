#!/usr/bin/env python3
"""Fresh local Rust dependency and inherited Cargo configuration custody.

This helper prepares an exact source copy from the selected pinned Git tree,
then verifies actual library dep-info from linked Cargo artifact messages.
No acquisition, executable execution, or owner admission is performed here.
"""
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import tomllib

MINLZ="46b55a4e86b79c6a11a69af23345277524996004"
MINLZ_TREE="b6980d45264f6c9950c6780bcb576e6d26f6fa07"
MANIFESTS={"Cargo.toml","_helpers/arm64-deps/Cargo.toml","_helpers/cross_codec/Cargo.toml","bin/mz/Cargo.toml",
    "crates/minlz-bench/Cargo.toml","crates/minlz/Cargo.toml","crates/minlz/fuzz/Cargo.toml","xtask/Cargo.toml"}
MINLZ_CONFIG=".cargo/config.toml"
CONFIG_PIN="35049cbcb13c204648d1f7897162492f05123199"

def require(ok,detail):
    if not ok:raise ValueError(detail)
def pin(b):return (len(b),hashlib.sha256(b).hexdigest())
def blob(b):return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def physical(p):
    require(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical dependency input "+str(p))
    return p.read_bytes()
def git(root,*a):
    return subprocess.check_output(["git","--no-replace-objects","-C",str(root),*a],stderr=subprocess.STDOUT)
def git_text(root,*a):return git(root,*a).decode().strip()
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:require(f.write(b)==len(b),"short captured dependency write "+str(p))
def jsonfile(p,value):write(p,(json.dumps(value,sort_keys=True,indent=2)+"\n").encode())

def no_inherited_cargo(*roots):
    # Cargo is invoked only from the component crate. The selected MinLZ
    # workspace manifest and known xtask alias inside its copied root are
    # separately authenticated; no additional ancestor config/workspace.
    for root in roots:
        require(root.is_absolute() and root.resolve(strict=True)==root and root.is_dir(),"different isolated build root")
        for base in root.parents:
            config=base/".cargo"
            require(not config.is_symlink(),"inherited Cargo configuration symlink "+str(config))
            for target in (base/"Cargo.toml",config/"config",config/"config.toml"):
                require(not target.exists() and not target.is_symlink(),"unapproved inherited Cargo workspace/config "+str(target))
    crate=roots[0]
    config=crate/".cargo"
    require(not config.exists() and not config.is_symlink(),"unexpected component-local Cargo config")

def copy_minlz(original,copy,proof):
    require(original.is_absolute() and original.resolve(strict=True)==original and original.is_dir(),"different actual dependency checkout")
    require(git_text(original,"rev-parse","HEAD")==MINLZ and git_text(original,"rev-parse","HEAD^{tree}")==MINLZ_TREE and
        not git_text(original,"status","--porcelain","--untracked-files=all"),"different exact pinned MinLZ checkout")
    require(copy.is_absolute() and copy.parent.resolve(strict=True)==copy.parent and not copy.exists() and not copy.is_symlink(),"different fresh dependency copy path")
    copy.mkdir()
    rows={}
    raw=git(original,"ls-tree","-r","-z","--full-tree",MINLZ)
    require(raw.endswith(b"\0"),"different actual dependency Git tree framing")
    for entry in raw[:-1].split(b"\0"):
        meta,name=entry.split(b"\t",1)
        mode,typ,digest=meta.decode().split(" ")
        rel=name.decode("utf-8")
        path=Path(rel)
        require(not path.is_absolute() and path.as_posix()==rel and all(x not in (".","..",".git") for x in path.parts) and
            not any(x.isspace() or x in ":\\\"'" for x in rel) and rel not in rows and mode=="100644" and typ=="blob" and len(digest)==40,
            "different exact selected MinLZ tree member "+repr(rel))
        data=git(original,"cat-file","blob",digest)
        require(blob(data)==digest and physical(original/path)==data,"different actual working dependency blob "+rel)
        dst=copy/path
        write(dst,data);dst.chmod(0o644)
        rows[rel]={"git_blob":digest,"size":len(data),"sha256":pin(data)[1],"mode":"100644"}
    require(len(rows)==164 and {name for name in rows if Path(name).name=="Cargo.toml"}==MANIFESTS and
        {name for name in rows if Path(name).name in ("config","config.toml") and ".cargo" in Path(name).parts}=={MINLZ_CONFIG},
        "different complete selected MinLZ source/workspace/config roster")
    require(rows[MINLZ_CONFIG]["git_blob"]==CONFIG_PIN and physical(copy/MINLZ_CONFIG)==b'[alias]\nxtask = "run --package xtask --"\n',
        "different approved dependency-local inert alias config")
    require("workspace" in tomllib.loads(physical(copy/"Cargo.toml").decode()),"different exact dependency workspace source")
    verify_copy(copy,rows)
    jsonfile(proof/"minlz-pinned-copied-source.json",{"commit":MINLZ,"tree":MINLZ_TREE,"files":rows,
        "workspace_manifests":sorted(MANIFESTS),"dependency_root_alias_config":MINLZ_CONFIG})
    return rows

def verify_copy(copy,rows):
    actual={}
    for p in sorted(copy.rglob("*")):
        require(not p.is_symlink(),"unexpected dependency source link "+str(p))
        if p.is_dir():continue
        data=physical(p);name=p.relative_to(copy).as_posix()
        require(stat.S_IMODE(p.lstat().st_mode)==0o644,"different copied source mode "+name)
        actual[name]={"git_blob":blob(data),"size":len(data),"sha256":pin(data)[1],"mode":"100644"}
    require(actual==rows,"different complete physical dependency copy bytes")

def minlz_dep_info(messages,crate,copy,target,mode,rows,proof):
    manifest=copy/"crates/minlz/Cargo.toml"
    source=copy/"crates/minlz/src/lib.rs"
    selected=[x for x in messages if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(manifest) and
        x.get("target",{}).get("kind")==["lib"] and x["target"].get("name")=="minlz" and x["target"].get("src_path")==str(source)]
    require(len(selected)==1 and selected[0].get("profile",{}).get("test") is False,"different actual MinLZ linked library artifact")
    libs=[Path(n) for n in selected[0]["filenames"] if Path(n).suffix==".rlib"]
    require(len(libs)==1,"different actual MinLZ linked library file")
    lib=libs[0]
    require(lib.parent==target/mode/"deps" and lib.name.startswith("libminlz-"),"different actual MinLZ library artifact path")
    lib_pin=pin(physical(lib))
    dep=lib.parent/(lib.stem.removeprefix("lib")+".d")
    raw=physical(dep)
    logical=raw.replace(b"\\\n",b" ").splitlines()
    require(logical and b": " in logical[0],"different actual MinLZ dep-info framing")
    head,tail=logical[0].split(b": ",1)
    # rustc's first dep-info target must identify this exact dep-info or
    # linked library file, never another mode or arbitrary compiler output.
    def resolved(name):
        p=Path(name.decode())
        raw=p if p.is_absolute() else crate/p
        lexical=Path(os.path.abspath(raw))
        require(raw.resolve(strict=True)==lexical and lexical.resolve(strict=True)==lexical,
            "noncanonical actual MinLZ dep-info path "+str(raw))
        return lexical
    require(resolved(head) in (dep,lib),"different MinLZ dep-info target")
    prerequisites={}
    for word in tail.split():
        p=resolved(word)
        require(p.is_relative_to(copy) and p.resolve(strict=True)==p,"unproved MinLZ prerequisite outside copied source "+str(p))
        rel=p.relative_to(copy).as_posix()
        require(rel in rows and pin(physical(p))==(rows[rel]["size"],rows[rel]["sha256"]),"different linked MinLZ source bytes "+rel)
        prerequisites[rel]=rows[rel]
    require("crates/minlz/src/lib.rs" in prerequisites and len(prerequisites)>1,"missing actual linked MinLZ source prerequisites")
    verify_copy(copy,rows)
    write(proof/("minlz-"+mode+".d"),raw)
    value={"manifest":str(manifest),"library":str(lib),"library_pin":lib_pin,"dep_info":str(dep),"dep_info_pin":pin(raw),
        "prerequisites":prerequisites,"source_copy_verified":True}
    jsonfile(proof/("minlz-"+mode+"-linked-source.json"),value)
    return value
