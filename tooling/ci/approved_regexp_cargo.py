#!/usr/bin/env python3
"""Exactly one pinned regexp Cargo graph; no generated acquisition arguments.

Keep the established SHA2 graph and its measured Cargo vendor projection
unchanged. Authenticate this graph independently against all shipped regular
files. The only optional online stage requests five fixed registry archives.
Generated Rust builds and runs use a private offline directory source.
"""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import stat
import tarfile
import tomllib
import urllib.request


def load_existing():
    path=Path(__file__).resolve().with_name("approved_cargo_graphs.py")
    spec=importlib.util.spec_from_file_location("approved_cargo_graphs_existing",path)
    mod=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


common=load_existing()
require=common.require
sha=common.sha
exact_bytes=common.exact_bytes
actual_directory=common.actual_directory

MANIFEST_SHA="b77cb4077c799a4c4d3bab00e77b3a20f1534ac4dad16fde33792b5279bbac0c"
LOCK_SHA="0a107e2e72a6dfae2cc3c49aeaeaf91bae2111665cb3d5102a36e1b81499f68a"
REGISTRY=common.REGISTRY
MIT_REGEX="6485b8ed310d3f0340bf1ad1f47645069ce4069dcc6bb46c7d5c6faf41de1fdb"
APACHE_REGEX="a60eea817514531668d7e00765731449fe14d059d3249e0bc93b36de45f759f2"
REGEX_LICENSES={"LICENSE-APACHE":APACHE_REGEX,"LICENSE-MIT":MIT_REGEX}
UNLICENSE_MIT={
    "COPYING":"01c266bced4a434da0051174d6bee16a4c82cf634e2679b6155d40d75012390f",
    "LICENSE-MIT":"0f96a83840e146e43c0ec96a22ec1f392e0680e6c1226e6f3ba87e0740af850f",
    "UNLICENSE":"7e12e5df4bae12cb21581ba157ced20e1986a0508dd10d0e8a4ab9a4cf94e85c",
}
# Exact already independently rehashed registry archives, including
# compressed length, shipped regular file count and unpacked bytes.
CRATES={
    "aho-corasick":("1.1.4","ddd31a130427c27518df266943a5308ed92d4b226cc639f5a8f1002816174301",184015,47,835205,["memchr"],"Unlicense OR MIT",UNLICENSE_MIT),
    "memchr":("2.7.6","f52b00d39961fc5b2736ea853c9cc86238e165017a493d1d5c8eac6bdc4cc273",97616,57,583640,[],"Unlicense OR MIT",UNLICENSE_MIT),
    "regex":("1.12.4","f1292b7759ae1cb9ec195452d1390a074f0cd8541ab7a5a8c31cd6db45d4a6ba",153468,55,719331,
             ["aho-corasick","memchr","regex-automata","regex-syntax"],"MIT OR Apache-2.0",REGEX_LICENSES),
    "regex-automata":("0.4.13","5276caf25ac86c8d810222b3dbb938e512c55c6831a10f3e6ed1c93b84041f1c",625250,122,2746007,
                       ["aho-corasick","memchr","regex-syntax"],"MIT OR Apache-2.0",REGEX_LICENSES),
    "regex-syntax":("0.8.11","d6f6ff9a378485b298a5286656da665ba74413d36db0979633275d2e708145d4",359055,42,1682181,[],"MIT OR Apache-2.0",
                    {**REGEX_LICENSES,"src/unicode_tables/LICENSE-UNICODE":"74db5baf44a41b1000312c673544b3374e4198af5605c7f9080a402cec42cfa3"}),
}
GRAPH="rust-regex-1.12.4-exact-v1"


def approved_pair(manifest,lock):
    require(sha(manifest)==MANIFEST_SHA and sha(lock)==LOCK_SHA,"unapproved regexp Cargo pair")
    package=tomllib.loads(manifest.decode())
    require(package=={"package":{"name":"go2rust-output","version":"0.0.0","edition":"2021","publish":False},
                      "dependencies":{"regex":"=1.12.4"}},"different exact regexp Cargo package")
    tree=tomllib.loads(lock.decode())
    require(set(tree)=={"version","package"} and tree["version"]==4,"different regexp lock schema")
    rows=tree["package"]; require(len(rows)==len(CRATES)+1,"different regexp Cargo closure")
    by_name={row["name"]:row for row in rows}
    require(set(by_name)==set(CRATES)|{"go2rust-output"} and len(by_name)==len(rows),"different regexp Cargo roster")
    require(by_name["go2rust-output"]=={"name":"go2rust-output","version":"0.0.0","dependencies":["regex"]},"different regexp Cargo root")
    for name,(version,pin,_,_,_,deps,_,_) in CRATES.items():
        row={"name":name,"version":version,"source":REGISTRY,"checksum":pin}
        if deps: row["dependencies"]=deps
        require(by_name[name]==row,"different exact locked regexp dependency: "+name)
    return GRAPH


def package_id(name):
    return name+"-"+CRATES[name][0]


def filenames():
    return {package_id(name)+".crate" for name in CRATES}


def check_archive(name,path):
    version,pin,size,count,unpacked,deps,license_expr,license_files=CRATES[name]
    raw=exact_bytes(path)
    require(len(raw)==size and sha(raw)==pin,"different exact regexp registry archive: "+name)
    shipped=common.archive_files(path,package_id(name))
    require(len(shipped)==count and ".cargo-checksum.json" not in shipped and "build.rs" not in shipped,
            "different supplied regexp crate member roster")
    observed=sum(1 for p in shipped if Path(p).name.startswith(("LICENSE","COPYING","UNLICENSE")))
    require(observed==len(license_files) and all(shipped.get(p)==h for p,h in license_files.items()),
            "different actual regexp crate license files")
    with tarfile.open(path,"r:gz") as z:
        members=[m for m in z.getmembers() if m.isfile()]
        require(len(members)==count and sum(m.size for m in members)==unpacked,
                "different actual regexp archive byte census")
        raw_manifest=z.extractfile(package_id(name)+"/Cargo.toml").read()
        pkg=tomllib.loads(raw_manifest.decode())["package"]
        require(pkg.get("name")==name and pkg.get("version")==version and pkg.get("license")==license_expr
                and pkg.get("build") is False, "different actual regexp crate identity/license/build script")
    return shipped


def validate_cache(cache):
    cache=actual_directory(Path(cache))
    require({p.name for p in cache.iterdir()}=={"archives","vendor"},"different regexp cache root")
    archives=actual_directory(cache/"archives");vendor=actual_directory(cache/"vendor")
    require({p.name for p in archives.iterdir()}==filenames(),"different regexp archive roster")
    require({p.name for p in vendor.iterdir()}=={package_id(n) for n in CRATES},"different regexp vendor roster")
    receipt={}
    for name,(_,pin,size,count,unpacked,_,license_expr,license_files) in CRATES.items():
        directory=actual_directory(vendor/package_id(name));archive=archives/(package_id(name)+".crate")
        shipped=check_archive(name,archive)
        row=common.unique_json(exact_bytes(directory/".cargo-checksum.json"))
        require(row=={"package":pin,"files":shipped},"different exact regexp Cargo checksum row")
        physical=common.physical_files(directory)
        del physical[".cargo-checksum.json"]
        require(physical==shipped,"different full shipped regexp vendor files")
        receipt[name]={"version":CRATES[name][0],"archive_sha256":pin,"compressed_bytes":size,
                       "shipped_files":count,"shipped_bytes":unpacked,"license":license_expr,"license_files":license_files}
    return receipt


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):
        raise common.CargoGraphError("unexpected pinned regexp registry redirect")


def acquire_exact(name,source):
    version,pin,size,*_=CRATES[name]
    filename=package_id(name)+".crate"
    if source is not None:
        data=exact_bytes(source/filename)
    else:
        url="https://static.crates.io/crates/"+name+"/"+filename
        # No arbitrary URL/config/workspace accepted and no redirects.
        opener=urllib.request.build_opener(NoRedirect())
        with opener.open(url,timeout=20) as response:
            require(response.geturl()==url and response.status==200,"different exact registry response")
            data=response.read(size+1)
    require(len(data)==size and sha(data)==pin,"different exact regexp archive bytes")
    return data


def prepare_cache(cache,source=None):
    cache=Path(cache)
    require(cache.is_absolute() and not os.path.lexists(cache),"regexp cache must be a fresh absolute directory")
    common.reject_ancestor_cargo_config(cache.parent)
    if source is not None:
        source=actual_directory(Path(source))
        require({p.name for p in source.iterdir()}==filenames(),"different offline regexp archive roster")
    cache.mkdir(mode=0o700)
    archives=cache/"archives";vendor=cache/"vendor"
    archives.mkdir(mode=0o700);vendor.mkdir(mode=0o700)
    for name in CRATES:
        package=package_id(name)
        archive=archives/(package+".crate")
        data=acquire_exact(name,source);archive.write_bytes(data)
        shipped=check_archive(name,archive)
        destination=vendor/package;destination.mkdir(mode=0o700)
        # archive_files above independently validated every normalized
        # member path, uniqueness and regular file kind. Extract only
        # that exact file census, never symlinks or tar metadata.
        actual={}
        with tarfile.open(archive,"r:gz") as z:
            for member in z:
                relative=common.relative_file(member.name.rstrip("/") if member.isdir() else member.name)
                require(relative.parts[0]==package,"different regexp archive root")
                if member.isdir(): continue
                require(member.isfile() and len(relative.parts)>1,"unproved regexp archive member kind")
                rel=Path(*relative.parts[1:]);key=rel.as_posix()
                require(key in shipped and key not in actual,"different regexp archive extraction census")
                raw=z.extractfile(member).read(member.size+1)
                require(len(raw)==member.size and sha(raw)==shipped[key],"different extracted regexp archive bytes")
                dest=destination/rel;dest.parent.mkdir(parents=True,exist_ok=True,mode=0o700)
                require(not os.path.lexists(dest),"different regexp archive output path")
                dest.write_bytes(raw);actual[key]=sha(raw)
        require(actual==shipped,"incomplete extracted regexp archive file roster")
        (destination/".cargo-checksum.json").write_text(json.dumps({"package":CRATES[name][1],"files":shipped},sort_keys=True))
    return validate_cache(cache)


def linked_binary(log,project,target,profile,cache,snapshot):
    rows=[json.loads(line) for line in log.splitlines()]
    require([r["success"] for r in rows if r["reason"]=="build-finished"]==[True],"different actual regexp Cargo completion")
    artifacts=[r for r in rows if r["reason"]=="compiler-artifact"]
    executable=[r for r in artifacts if r.get("executable")]
    require(len(executable)==1,"different actual regexp executable roster")
    root=executable[0]
    require(root["target"]["kind"]==["bin"] and root["target"]["name"]=="go2rust-output"
            and root["target"]["src_path"]==str(project/"src/main.rs") and root["manifest_path"]==str(project/"Cargo.toml")
            and root["profile"]["opt_level"]==("3" if profile=="release" else "0") and not root["profile"]["test"]
            and root["fresh"] is False,"different actual regexp Cargo root identity")
    active=set()
    for row in artifacts:
        require(row["fresh"] is False,"unexpected stale regexp Cargo artifact")
        if row is root: continue
        names=[n for n,v in CRATES.items() if row["package_id"].endswith("#"+n+"@"+v[0])]
        require(len(names)==1,"unproved actual linked regexp package")
        name=names[0]
        require(name not in active and row["target"]["kind"]==["lib"]
                and row["manifest_path"]==str(cache/"vendor"/package_id(name)/"Cargo.toml"),
                "different actual regexp linked library owner")
        active.add(name)
    require(active==set(CRATES),"incomplete actual regexp linked dependency closure")
    binary=target/profile/"go2rust-output"
    require(Path(root["executable"])==binary and common.resolved_path(binary)==binary
            and stat.S_ISREG(binary.lstat().st_mode),"different actual regexp executable path")
    deps=actual_directory(binary.parent/"deps")
    candidates=[p for p in deps.iterdir() if re.fullmatch(r"go2rust_output-[0-9a-f]+",p.name)
                and p.is_file() and not p.is_symlink() and p.samefile(binary)]
    require(len(candidates)==1,"different actual regexp linked root dep-info")
    raw=exact_bytes(candidates[0].with_suffix(".d"))
    esc=lambda s:str(s).replace("\\","\\\\").replace(" ","\\ ")
    prefix=esc(candidates[0])+": "
    found=[line[len(prefix):] for line in raw.decode().splitlines() if line.startswith(prefix)]
    require(len(found)==1,"missing actual regexp root dep-info rule")
    tokens=re.findall(r"(?:\\[^\r\n]|[^\\\s])+",found[0])
    require(" ".join(tokens)==found[0],"different actual regexp dep-info grammar")
    linked=[]
    for token in tokens:
        p=Path(re.sub(r"\\([\\ ])",r"\1",token))
        if not p.is_absolute():p=project/p
        p=common.resolved_path(p);require(p.is_relative_to(project),"unapproved regexp root source path")
        linked.append(p.relative_to(project).as_posix())
    want={name for name in snapshot if name.endswith(".rs")}
    require(len(linked)==len(want) and set(linked)==want,"different actual regexp linked Rust source closure")
    return binary,{"dep_info_sha256":sha(raw),"linked_source_count":len(linked),"active_packages":sorted(active)}


if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cache",type=Path,required=True)
    route=parser.add_mutually_exclusive_group(required=True)
    route.add_argument("--archives",type=Path)
    route.add_argument("--acquire-pinned",action="store_true")
    args=parser.parse_args()
    if not __debug__:parser.error("do not run optimized Python")
    print(json.dumps({"approved_graph":GRAPH,"packages":prepare_cache(args.cache,args.archives)},sort_keys=True))
