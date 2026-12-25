#!/usr/bin/env python3
"""Actual compiler-emitted original caller library-only offline Rust build.
No native/reader/codec/old author replay, no runnable artifact/entry execution,
no implied startup omission or original transcript parity.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, tomllib, zipfile
from pathlib import Path
from types import SimpleNamespace

PUBLIC_HELPER_SHA="49d33a1d839607418e0bd0c6d6d6cfb8663d28996e61055daa35ee7aaa4eea72"
CODEC_HELPER_SHA="15c2d46498c62d14f3d488bea235c8307d23ba9c601d9b3d7b2fd594609405e0"
READER_ZIP=(1487847,"3e9731bae0fa9198a678926a211fb06f22dc2640e602aba150f5bde379ad961c")
LOCK_SHA="c157be8a712c1d6a6639b0fec225bd488c613110e2271c8cb2ddab4639dccbec"
CARGO_SHA="9623497bc846da1b210925a985c812d76ff01dacf92a2b5750889652d5410e2d"
RAW_HAND={"hand_operations.rs":"729bd6142e1ecec4cc9585ea4e91781746cb0507735678facc14bed060e7e7ac",
          "reader.rs":"34927b9670b71e191c08cae96063860dba4e9d13ce9b55dc7dc7f73bb488b8a9",
          "codec.rs":"15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527",
          "vlog_read.rs":"56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71",
          "leaf_read.rs":"9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120",
          "root_read.rs":"4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e",
          "root_v1.rs":"874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1",
          "go_native_local_inventory.rs":"ddce459b8edfb6ee41828bed2c9c48b370a6cc86524d46bb90f6891d4156c40f"}
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical regular file "+str(p))
    return p.read_bytes()
def module(path,pin):
    data=raw(path);req(sha(data)==pin,"different exact authenticated pure custody helper")
    env={"__name__":"retained_custody_only","__file__":str(path)}
    exec(compile(data,str(path),"exec"),env,env)
    return env

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser()
    for n in ("repository","generated","census","codec-artifact","sha-artifact","reader-artifact","evidence"):
        p.add_argument("--"+n,type=Path,required=True)
    p.add_argument("--census-sha256",required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);source=a.generated.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute() and proof.parent.resolve()==proof.parent
        and not proof.exists() and repo not in proof.parents and source not in proof.parents,"different fresh pinned compilation-only proof scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="authenticate_actual_emitted_library_physical_source"
    ndctx=module(repo/"scripts/verify/qualify-treedb-original597-vlog-owned-read.py",CODEC_HELPER_SHA)
    public=module(repo/"scripts/verify/qualify-treedb-original597-public-bounded.py",PUBLIC_HELPER_SHA)
    nd=SimpleNamespace(**ndctx);public["nd"]=nd
    census_raw=raw(a.census);req(sha(census_raw)==a.census_sha256,"different independently pinned compiler physical census")
    census=json.loads(census_raw)
    req(isinstance(census,dict) and census and nd.census(source)==census,"different actual immutable emitted library source")
    req(raw(source/"Cargo.toml") and sha(raw(source/"Cargo.toml"))==CARGO_SHA and sha(raw(source/"Cargo.lock"))==LOCK_SHA,
        "different emitted library manifest/previous authenticated dependency lock")
    manifest=tomllib.loads(raw(source/"Cargo.toml").decode("utf-8"))
    req(set(manifest)=={"package","dependencies","lib"} and manifest["package"]["autobins"] is False
        and manifest["lib"]=={"path":"src/lib.rs"} and "src/lib.rs" in census
        and not any(n in ("build.rs","src/main.rs") or n.startswith(("src/bin/","examples/","tests/","benches/")) for n in census),
        "different exact library-only target, no synthetic executable")
    req(all("src/"+n in census and census["src/"+n]["sha256"]==h for n,h in RAW_HAND.items()),
        "different physical original separately owned handwritten reader assets")
    crate=work/"generated-library";shutil.copytree(source,crate)
    req(nd.census(crate)==census,"different physical copied actual compiler output")
    nd.freeze(crate);nd.write(proof/"ACTUAL-EMITTED-LIBRARY-CENSUS.json",census_raw)
    PHASE="retained_exact_rust_source_dependency_union_no_new_acquisition"
    _,minsrc,min_before,codec_vendor,codec_before,_=nd.codec_custody(a,proof,work)
    sha_vendor=public["sha_custody"](a,repo,proof,work);sha_before=nd.census(sha_vendor)
    vendor=work/"combined-vendor";vendor.mkdir()
    public["merge_vendor"](vendor,codec_vendor);public["merge_vendor"](vendor,sha_vendor)
    serde_dir=work/"retained-serde-archives";serde_dir.mkdir()
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.reader_artifact,READER_ZIP))) as z:
        rows=nd.archive_rows(z,152)
        names={name+"-"+pin[0]+".crate":pin[1] for name,pin in public["SERDE_PACKAGES"].items()}
        req(len(names)==11,"different actual exact retained serde registry roster")
        for name,digest in names.items():
            data=nd.member(z,rows,"serde-archives/"+name)
            req(sha(data)==digest,"different exact retained serde package archive "+name)
            nd.write(serde_dir/name,data)
        lock=nd.member(z,rows,"ACTUAL-COMBINED-Cargo.lock",(7155,LOCK_SHA))
        req(lock==raw(crate/"Cargo.lock"),"different exact generated lock bytes from prior authenticated union")
    public["serde_custody"](SimpleNamespace(serde_archives=serde_dir),proof,vendor)
    vendor_before=nd.census(vendor);nd.freeze(vendor)
    PHASE="actual_go_free_pinned_rust_library_toolchain"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    rust=Path(nd.run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    cargo=Path(nd.run(proof,"cargo-path",[rustup,"which","cargo"],work,base)[0].decode().strip()).resolve(strict=True)
    nd.regular(rust,nd.TOOL["rustc"]);nd.regular(cargo,nd.TOOL["cargo"])
    tools=work/"tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    cargo_home=work/"offline-cargo";cargo_home.mkdir();tmp=work/"tmp";tmp.mkdir();target=work/"target"
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        ex=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        ex=ex.resolve(strict=True);req(ex.is_file() and os.access(ex,os.X_OK),"missing pinned build tool")
        (tools/name).symlink_to(ex)
    config='[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    nd.write(cargo_home/"config.toml",config.encode());nd.write(proof/"CARGO-OFFLINE-CONFIG.toml",config.encode())
    env={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rust),"TMPDIR":str(tmp),
         "LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true"}
    req(not shutil.which("go",path=env["PATH"]),"unexpected actual Go build PATH")
    nd.run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    nd.run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    meta_raw=nd.run(proof,"cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],crate,env)[0]
    meta=json.loads(meta_raw)
    root=[x for x in meta["packages"] if x["manifest_path"]==str(crate/"Cargo.toml")]
    req(len(root)==1 and root[0]["name"]==manifest["package"]["name"] and root[0]["version"]==manifest["package"]["version"]
        and len(root[0]["targets"])==1 and root[0]["targets"][0]["kind"]==["lib"]
        and root[0]["targets"][0]["crate_types"]==["lib"] and root[0]["targets"][0]["src_path"]==str(crate/"src/lib.rs"),
        "different actual Cargo library-only metadata target")
    local=[x for x in meta["packages"] if x["source"] is None and x is not root[0]]
    req(len(local)==1 and local[0]["name"]=="minio-minlz" and local[0]["manifest_path"]==str(minsrc/"crates/minlz/Cargo.toml"),
        "different actual local MinLZ source closure")
    solution=public["verify_union"](vendor,lock,meta)
    nd.emit(proof/"ACTUAL-OFFLINE-LIBRARY-DEPENDENCY-SET.json",solution)
    PHASE="actual_go_free_library_build_debug_release_no_execution"
    rows=[]
    libname=root[0]["targets"][0]["name"]
    req(libname and libname.replace("_","").isalnum(),"different safe library target")
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        out,_=nd.run(proof,mode+"-library-build",[cargo,"build","--lib","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env)
        lib=target/mode/("lib"+libname+".rlib");dep=target/mode/("lib"+libname+".d")
        events=[json.loads(line) for line in out.splitlines()]
        arts=[x for x in events if x.get("reason")=="compiler-artifact" and x.get("manifest_path")==str(crate/"Cargo.toml")]
        req(len(arts)==1 and arts[0]["executable"] is None and arts[0]["target"]==root[0]["targets"][0]
            and str(lib) in arts[0]["filenames"] and len([x for x in events if x.get("reason")=="build-finished" and x.get("success") is True])==1,
            "different actual generated library artifact")
        dep_raw=raw(dep);nd.write(proof/(mode+"-library.d"),dep_raw)
        rules=[l for l in dep_raw.decode("utf-8").splitlines() if l.startswith(str(lib)+": ")]
        req(len(rules)==1,"missing unique actual library dependency rule")
        inputs=rules[0].split(": ",1)[1].split()
        req(inputs and len(inputs)==len(set(inputs)),"duplicate or missing actual linked Rust source prerequisites")
        actual_generated={};actual_dependency={}
        for name in inputs:
            path=Path(name)
            req(path.is_absolute() and (crate in path.parents or minsrc in path.parents or vendor in path.parents),"actual dependency outside retained owned source closure "+name)
            data=raw(path)
            if crate in path.parents:
                rel=path.relative_to(crate).as_posix()
                req(rel in census and nd.pin(data)==census[rel],"different actually linked generated source")
                if path.suffix==".rs":actual_generated[rel]=nd.pin(data)
            else:actual_dependency[name]=nd.pin(data)
        expected_rust={n for n in census if n.endswith(".rs")}
        req("src/lib.rs" in actual_generated and all("src/"+n in actual_generated for n in RAW_HAND)
            and set(actual_generated)==expected_rust,
            "actual library did not link exact complete compiler-emitted Rust source roster")
        req(nd.census(crate)==census and nd.census(source)==census and nd.census(minsrc)==min_before
            and nd.census(codec_vendor)==codec_before and nd.census(sha_vendor)==sha_before and nd.census(vendor)==vendor_before,
            "different actual immutable source/dependency after library build")
        binary=nd.pin(raw(lib))
        nd.emit(proof/(mode+"-actual-linked-library-source.json"),{"generated":actual_generated,"retained_dependencies":actual_dependency})
        rows.append({"mode":mode,"library":binary,"actual_linked_generated_rust":len(actual_generated),"actual_dep_info":nd.pin(dep_raw)})
    nd.emit(proof/"RESULT.json",{"status":"PASS","schema":"original-generated-archived-owned-library-offline-build/v1",
        "profiles":rows,"actual_library_compiled":True,"native_reexecution":False,"rust_runtime_executed":False,
        "original_runtime_parity":False,"source_startup_execution_authority":False,"runnable_entrypoint":False,
        "new_dependency_acquisition":False,"actual_emitted_census_sha256":a.census_sha256})

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,TypeError,KeyError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:(PROOF/"STOP.json").write_text(json.dumps({"phase":PHASE,"reason":str(e)},indent=2)+"\n")
        print("STOP: "+str(e),file=sys.stderr);sys.exit(1)
