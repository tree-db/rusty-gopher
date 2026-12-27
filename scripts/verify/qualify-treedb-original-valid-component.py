#!/usr/bin/env python3
"""Fresh bounded original Iterator.Valid component, no historical app replay.

Only the immutable original writer database bytes are retained. A current
checked-source candidate is emitted into a fresh component, with independent
hand snapshot observations on one actual live derived handle.
"""
import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import tomllib
import zipfile

ORIGINAL="2981ed978647a4c197912596e2581eec663cd9fd"
ORIGINAL_TREE="71db458e2a0bdf346cfcc62423a7fa4d40a7d608"
MINLZ="46b55a4e86b79c6a11a69af23345277524996004"
MINLZ_TREE="b6980d45264f6c9950c6780bcb576e6d26f6fa07"
WRITER=(23347868,"90b15a64a47f676f4ae3be940fef336cb9b2964acbdbce39c5e725b89998a9c6")
FREEZE=(3291,"c973125e58d4b37eab8b3e1c01d2940e9e3d03adc1c173d72ac6f16839468005")
REFERENCE=(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")
DB={
 "INIT.LOCK":(9,"b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7",0o400),
 "LOCK":(9,"b5bcbf63777023257776a8a68b7f9d6bef11ab18b29e5f2c3be5e785367338b7",0o400),
 "format.json":(552,"18740044b3108800dcbfb9f3b2580a1b65cea2b36d71eefe654b850beeec218e",0o400),
 "index.db":(262144,"d19d5b5c143afb5b6f70bb90cb51e618bdc70328e1de14d18e8effd345016931",0o400),
 "leaf_vlog/manifest.durable.0000000000000001.json":(343,"fc73005dc6143cf238211581e75869ef08d794fd4749e1b00f8a418a5426e9a5",0o400),
 "leaf_vlog/manifest.durable.0000000000000002.json":(391,"3763dc6308dc6e66797a11a9305165f1b692e36526e2e857cd1cb1925b1148b4",0o400),
 "leaf_vlog/value-l255-000001.log":(12049,"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4",0o400),
 "value_vlog/value-l0-000001.log":(62650,"2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0",0o400),
 "vlog_ref_counts.meta":(156,"8be2b9ce30421dfbb6d7d47ef322e0086c1e6b06090854838c9b8bc6e448f9f6",0o444),
 "vlog_rid_watermark.json":(357,"a9ae71352c5d2381ff23d1e6a1afacd8310112228290c4e61f62ec6614f1c6fd",0o400),
 "vlog_seg_ledger.meta":(208,"a1280b8f234b24981683271147e28cf43604c82f29d4409248f4b7f67cea90c9",0o400),
}
DIRS=("column_assets","leaf_vlog","value_vlog","wal")
EXPECTED=b"initial true true\nupper false true\nreseek true true\n"
SELECTED_RECEIPT={
 "Declaration":"go.method/v1:treedb.dev/internal/tree#Iterator.Valid",
 "FileSHA256":"39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c",
 "DeclarationSHA256":"4678c6084c4c626eae6d58f5e57a3e57265cfa049d5c2db7ac67d8fe5579b212",
 "BodySHA256":"7945b6561e3a4aff4478419ca273e86a6f39ed8b8c1575912e304873fb30974b",
 "GoVersion":"go1.26.0",
 "GeneratedABI":"4069f6678f503993263aeb346fffca804d63dfad5a1c87b2ff2662b978839f05",
 "RetainedABI":"c370e77ec7ce936bbc9676342c82f742ebde75304965f9e91710eab4879f098c",
 "SnapshotABI":"77f2184ac7c62693e1796e71d47c5cb00e906f8fdbe1092ef0cdbda1e9a2b238",
 "BoolOrdinal":11,"ErrorOrdinal":12,"BoolField":"valid","ErrorField":"err",
 "NeedsIndependentLiveOwnerSnapshot":True
}
RUNTIME="internal/compiler/runtime/"
FIXTURE="testdata/typed_ir/"
GET=FIXTURE+"treedb_readonly_original_projected_get/"
ASSETS=FIXTURE+"treedb_original_iterator_valid_component/"
SOURCE_ROWS={
 "reader.rs":[(GET+"reader.rs","fdf53771ca5a69c3f7d2ac75a0ef184e368fe842")],
 "hand_operations.rs":[(GET+"hand_operations.rs","4b82f8a145a63900966e52f717a8e99919ee73df")],
 "vlog_read.rs":[(GET+"vlog_read.rs","a82e47e99b2bcd911486d1127670474aa315b22e")],
 "codec.rs":[(FIXTURE+"treedb_readonly_codec_dict0/codec.rs","418a8df96469e234db2bfe23b37543a5f3fda1fc")],
 "leaf_read.rs":[(FIXTURE+"treedb_readonly_stored_leaf_read/leaf_read.rs","89c48e4ba49a15585b28dcea38e7dc54ab3d59ca")],
 "root_read.rs":[(FIXTURE+"treedb_readonly_selected_root/root_read.rs","045823a3a3d3f9a0b22b8dda33c185ac2210a46d")],
 "root_v1.rs":[(FIXTURE+"treedb_readonly_public_bounded/root_v1.rs","ae30bc74665d1173b7837215332e0405edca80d4")],
 "go_native_local_inventory.rs":[(RUNTIME+"go_native_local_inventory.rs","20cb02ab5f11d27518f82e910011be854871c818"),(RUNTIME+"go_native_local_inventory_read.rs","b0c552acf3d445263cd81dc90884a6593b436673")],
 "go_memory.rs":[(RUNTIME+"go_memory.rs","9a2453b43cde07f10468294e8a01f75e20b13665")],
 "go_native_local_resource.rs":[(RUNTIME+"go_native_local_resource.rs","ec1e8ee8efc1bfbda054396a132e7d4d598c3833")],
 "go_native_readonly_snapshot.rs":[(RUNTIME+"go_native_readonly_snapshot.rs","cb449d6d9a6697972693ff1506b6d0e2eff6c10e")],
 "go_native_owned_resource_lifecycle.rs":[(RUNTIME+"go_native_owned_resource_lifecycle.rs","293d2953ddad194f7c169d1ced90ee0e56d6495d")],
}
# The known finite registry name roster for these existing dependency roots.
# Versions and published registry checksums are recorded from the fresh
# actual lock and verified against the actual vendored packages.
REGISTRY_NAMES={"zstd","zstd-safe","zstd-sys","cc","pkg-config","libc","jobserver","getrandom","cfg-if",
 "r-efi","wasip2","wit-bindgen","find-msvc-tools","shlex","sha2","block-buffer","cpufeatures",
 "crypto-common","digest","generic-array","typenum","version_check","serde_json","serde","serde_core",
 "serde_derive","itoa","memchr","ryu","proc-macro2","quote","syn","unicode-ident"}
ROOT_NAME="original-iterator-valid-component"

def require(ok,reason):
    if not ok: raise ValueError(reason)
def sha(b): return hashlib.sha256(b).hexdigest()
def pin(b): return (len(b),sha(b))
def physical(p):
    require(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical input: "+str(p))
    return p.read_bytes()
def blob(b): return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as out: out.write(b)
def jsonfile(p,obj): write(p,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode())
def git(root,*args):
    return subprocess.check_output(["git","--no-replace-objects","-C",str(root),*args],text=True,stderr=subprocess.STDOUT).strip()
def source_pin(root,commit,tree):
    require(git(root,"rev-parse","HEAD")==commit and git(root,"rev-parse","HEAD^{tree}")==tree
        and not git(root,"status","--porcelain","--untracked-files=normal"),"different pinned source checkout")
def tracked(repo,name,want=None):
    p=repo/name
    require(git(repo,"ls-files","--error-unmatch","--",name)==name,"untracked component source: "+name)
    b=physical(p)
    require(git(repo,"hash-object","--",name)==git(repo,"rev-parse","HEAD:"+name)==blob(b)
        and (want is None or blob(b)==want),"different physical component source: "+name)
    return b
def census(root):
    rows={}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(),"unexpected physical link: "+str(p))
        if p.is_dir(): continue
        rows[p.relative_to(root).as_posix()]=pin(physical(p))
    return rows
def run(proof,tag,argv,cwd,env,timeout=300,expect=None):
    try:
        cmd=subprocess.run([str(x) for x in argv],cwd=cwd,env=env,stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout,check=False)
    except subprocess.TimeoutExpired as err:
        write(proof/(tag+".stdout"),err.stdout or b"");write(proof/(tag+".stderr"),err.stderr or b"")
        jsonfile(proof/(tag+".status.json"),{"timed_out":True})
        print("FIRST TIMED OUT COMPONENT PHASE:",tag,flush=True)
        raise
    write(proof/(tag+".stdout"),cmd.stdout);write(proof/(tag+".stderr"),cmd.stderr)
    jsonfile(proof/(tag+".status.json"),{"exit":cmd.returncode,"stdout":pin(cmd.stdout),"stderr":pin(cmd.stderr)})
    if cmd.returncode!=0 or (expect is not None and (cmd.stdout,cmd.stderr)!=expect):
        print("FIRST FAILED COMPONENT PHASE:",tag,flush=True)
        print(cmd.stdout.decode(errors="replace")[-16000:],flush=True)
        print(cmd.stderr.decode(errors="replace")[-16000:],flush=True)
        raise ValueError("actual failed component phase "+tag)
    return cmd.stdout

def restore_db(archive,root,proof):
    raw=physical(archive);require(pin(raw)==WRITER,"different exact writer artifact")
    root.mkdir()
    for name in DIRS:(root/name).mkdir()
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        members=z.infolist();rows={r.filename:r for r in members}
        require(len(rows)==len(members)==59,"different writer artifact member roster")
        def take(name,p,mode=None):
            m=rows[name]
            require(not m.is_dir() and stat.S_IFMT(m.external_attr>>16)==stat.S_IFREG and not m.flag_bits&1
                and m.file_size==p[0] and (mode is None or stat.S_IMODE(m.external_attr>>16)==mode),"different writer member "+name)
            b=z.read(m);require(pin(b)==p,"different frozen member "+name)
            return b
        freeze=take("FROZEN-ORIGINAL-597.json",FREEZE)
        info=json.loads(freeze)
        expected={name:{"bytes":p[0],"sha256":p[1]} for name,p in DB.items()}
        require(info["schema"]=="treedb-original-597-frozen-writer/v1" and info["original_commit"]==ORIGINAL
            and info["original_tree"]==ORIGINAL_TREE and info["actual_database"]==expected
            and info["actual_database_directories"]==list(DIRS) and info["one_targeted_native_writer"] is True
            and info["native_reader_execution"] is False and info["rust_translation"] is False,"different frozen writer receipt")
        ref=take("expected-reference.tsv",REFERENCE)
        lines=ref.splitlines();require(len(lines)==598 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597","different actual reference grammar")
        keys=[bytes.fromhex(x.split(b"\t")[0].decode()) for x in lines[1:]]
        require(keys==sorted(set(keys)) and [k for k in keys if b"alpha/0000"<=k<b"alpha/0001"]==[b"alpha/0000"],
            "different independently pinned singleton range")
        for name,(size,digest,mode) in DB.items():
            path=root/name;write(path,take("database/"+name,(size,digest),mode));path.chmod(mode)
    write(proof/"frozen-input.json",freeze)
    print("ACTUAL FROZEN DB INPUT "+json.dumps({"files":{k:v[:2] for k,v in DB.items()},"directories":DIRS,"archive":WRITER,"freeze":FREEZE},sort_keys=True),flush=True)
    for name in DIRS:(root/name).chmod(0o500)
    root.chmod(0o500)
    check_db(root)
def check_db(root):
    require(census(root)=={name:p[:2] for name,p in DB.items()} and
        sorted(p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_dir())==list(DIRS) and
        all(stat.S_IMODE((root/name).lstat().st_mode)==p[2] for name,p in DB.items()) and
        all(stat.S_IMODE((root/name).lstat().st_mode)==0o500 for name in DIRS) and stat.S_IMODE(root.lstat().st_mode)==0o500,
        "actual original frozen DB changed")

def checked_candidate(repo,original,proof,go_env):
    env=dict(go_env,RUSTY_GOPHER_ORIGINAL_VALID_SOURCE=str(original))
    raw=run(proof,"current-checked-source",["go","test","-json","-count=1","./internal/compiler","-run","^TestTypedIRActualOriginalIteratorValidSource$"],repo,env,timeout=300)
    rows=[json.loads(line) for line in raw.splitlines()]
    # test2json may split a single long test log line into multiple
    # Output events. Join only this exact selected test's ordered output
    # chunks before locating the one complete source receipt line.
    name="TestTypedIRActualOriginalIteratorValidSource"
    test_rows=[r for r in rows if r.get("Package")=="example.invalid/go2rust/internal/compiler" and r.get("Test")==name]
    require(sum(r.get("Action")=="run" for r in test_rows)==1 and sum(r.get("Action")=="pass" for r in test_rows)==1
        and not any(r.get("Action")=="fail" for r in test_rows),"different actual checked candidate test result roster")
    output="".join(r["Output"] for r in test_rows if r.get("Action")=="output")
    selected=[line for line in output.splitlines() if " receipt=" in line]
    require(len(selected)==1,"different actual checked candidate receipt line roster")
    prefix,body=selected[0].split(" receipt=",1)
    require("selected_files=16" in prefix and "commit="+ORIGINAL in prefix and "tree="+ORIGINAL_TREE in prefix and
        "source_blob=0daf56a8bc0835e5df32a244012a0c8a42bc054b" in prefix,"different original candidate physical source receipt")
    receipt=json.loads(body)
    require(set(receipt)==set(SELECTED_RECEIPT)|{"Rust"} and all(receipt[k]==v for k,v in SELECTED_RECEIPT.items()),"different checked observer ABI/source receipt")
    generated=receipt["Rust"].encode()
    require(generated.count(b"crate::hand_operations::valid_observations(parent, state)")==1 and
        generated.count(b"observer_snapshot.0 && observer_snapshot.1")==1 and b"hand_operations::valid(" not in generated,
        "different actual checked scalar observation expression")
    write(proof/"checked-observer-generated.rs",generated)
    jsonfile(proof/"checked-observer-receipt.json",receipt)
    print("ACTUAL CURRENT CHECKED OBSERVER RECEIPT "+json.dumps(receipt,sort_keys=True),flush=True)
    return generated

def native(repo,original,work,db,proof,env):
    root=work/"native";root.mkdir()
    original_mod=physical(original/"go.mod")
    require(blob(original_mod)=="01d10380cb96f256d108836a4a5dce102752068d" and
        original_mod.startswith(b"module treedb.dev\n"),"different original mod pin")
    sum_bytes=physical(original/"go.sum")
    require(blob(sum_bytes)=="fe7fef4db2959524b6e3cd89c721a31c540924ea","different original sum pin")
    mod=original_mod.replace(b"module treedb.dev\n",b"module treedb.dev/observer-valid-probe\n",1)
    mod+=b"\nrequire treedb.dev v0.0.0\nreplace treedb.dev => "+json.dumps(str(original)).encode()+b"\n"
    write(root/"go.mod",mod);write(root/"go.sum",sum_bytes)
    write(root/"main.go",tracked(repo,ASSETS+"native_probe.go"))
    before=census(root)
    listed=run(proof,"native-selected-source",["go","list","-mod=readonly","-deps","-compiled","-json","."],root,env)
    dec=json.JSONDecoder();s=listed.decode();rows={}
    while s.strip():
        value,i=dec.raw_decode(s.lstrip());s=s.lstrip()[i:]
        name=value["ImportPath"];require(name not in rows,"duplicate native selected package");rows[name]=value
    require("treedb.dev/observer-valid-probe" in rows and "treedb.dev/readonly" in rows and "treedb.dev/internal/tree" in rows,
        "different actual native original package graph")
    for name in ("readonly","internal/tree"):
        q=rows["treedb.dev/"+name];directory=original/name
        require(q["Dir"]==str(directory),"different actual native original source directory")
        explicit={str(directory/x) for x in q["GoFiles"]}
        compiled={str(Path(x) if Path(x).is_absolute() else directory/x) for x in q["CompiledGoFiles"]}
        require(explicit==compiled and (name!="internal/tree" or len(compiled)==16),"different actual native physical source selection")
        for path in compiled:
            rel=Path(path).relative_to(original).as_posix()
            tracked(original,rel)
    print("ACTUAL NATIVE SOURCE SELECTION "+json.dumps({name:{"dir":rows[name]["Dir"],"files":rows[name]["CompiledGoFiles"]} for name in ("treedb.dev/readonly","treedb.dev/internal/tree")},sort_keys=True),flush=True)
    binary=work/"native-valid"
    run(proof,"native-build",["go","build","-mod=readonly","-trimpath","-buildvcs=false","-o",binary,"."],root,env)
    source_pin(original,ORIGINAL,ORIGINAL_TREE)
    require(census(root)==before and binary.is_file() and os.access(binary,os.X_OK),"different native source/binary")
    binary_pin=pin(physical(binary));check_db(db)
    run(proof,"native-original-live-valid",[binary,db],root,env,timeout=60,expect=(b"",EXPECTED))
    check_db(db);source_pin(original,ORIGINAL,ORIGINAL_TREE)
    require(pin(physical(binary))==binary_pin and census(root)==before,"changed native binary/source")
    return binary_pin

def rust_custody(repo,minlz,work,proof,generated):
    source_pin(minlz,MINLZ,MINLZ_TREE)
    crate=work/"rust";src=crate/"src";src.mkdir(parents=True)
    for name,rows in SOURCE_ROWS.items():
        b=b"".join(tracked(repo,path,expected) for path,expected in rows)
        if name=="reader.rs":b+=tracked(repo,ASSETS+"reader_observer.rs")
        if name=="hand_operations.rs":b+=tracked(repo,ASSETS+"hand_observer.rs")
        write(src/name,b)
    write(src/"main.rs",tracked(repo,ASSETS+"rust_main.rs"))
    imports=b"""use crate::generated_resource::RootRole;
use crate::go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,checked_derived_read};
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;
type Child=DerivedHandle<crate::hand_operations::Database,crate::hand_operations::Cursor>;
"""
    write(src/"observer_generated.rs",imports+generated)
    require(physical(src/"observer_generated.rs")[len(imports):]==generated,"different physical generated observer fragment")
    manifest=f"""[package]
name = "{ROOT_NAME}"
version = "0.1.0"
edition = "2021"
[dependencies]
minlz = {{ package = "minio-minlz", path = {json.dumps(str(minlz/"crates/minlz"))} }}
zstd = {{ version = "=0.13.3", default-features = false }}
sha2 = "=0.10.9"
serde_json = "=1.0.145"
"""
    write(crate/"Cargo.toml",manifest.encode())
    tools=work/"rust-tools";tools.mkdir()
    rust=Path(subprocess.check_output(["rustup","which","--toolchain","1.93.1","rustc"],text=True).strip()).resolve(strict=True)
    cargo=Path(subprocess.check_output(["rustup","which","--toolchain","1.93.1","cargo"],text=True).strip()).resolve(strict=True)
    tool_rows={}
    for name in ("rustc","cargo","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        target=rust if name=="rustc" else cargo if name=="cargo" else rust.parent/name if name=="rustdoc" else Path(shutil.which(name) or "").resolve(strict=True)
        b=physical(target);require(os.access(target,os.X_OK),"missing actual Rust tool "+name)
        (tools/name).symlink_to(target);tool_rows[name]={"path":str(target),"pin":pin(b)}
    require(shutil.which("go",path=str(tools)) is None,"Go tool present in Rust-only PATH")
    home=work/"rust-home";home.mkdir()
    tmp=work/"rust-tmp";tmp.mkdir()
    acquire=work/"cargo-acquire";acquire.mkdir()
    offline=work/"cargo-offline";offline.mkdir()
    target=work/"cargo-target"
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC","CARGO_HOME":str(acquire),
         "RUSTC":str(rust),"CARGO_TARGET_DIR":str(target),"CARGO_INCREMENTAL":"0","CARGO_TERM_COLOR":"never"}
    version=run(proof,"rust-version",[rust,"--version","--verbose"],crate,env)
    require(b"rustc 1.93.1 " in version and b"host: x86_64-unknown-linux-gnu" in version,"different checked Rust host profile")
    require(tool_rows["rustc"]["pin"]==(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d") and
        tool_rows["cargo"]["pin"]==(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f"),"different actual pinned Rust tool bytes")
    jsonfile(proof/"rust-exact-tools.json",tool_rows)
    acquire_env=dict(env,CARGO_REGISTRIES_CRATES_IO_PROTOCOL="sparse",CARGO_NET_RETRY="0")
    run(proof,"fresh-lock",[cargo,"generate-lockfile"],crate,acquire_env,timeout=300)
    lock=physical(crate/"Cargo.lock");packages=tomllib.loads(lock.decode())["package"]
    registry={}
    locals=[]
    for p in packages:
        key=p["name"]+"-"+p["version"]
        if "source" not in p:locals.append((p["name"],p["version"]));continue
        require(p["name"] in REGISTRY_NAMES and p["source"]=="registry+https://github.com/rust-lang/crates.io-index"
            and len(p["checksum"])==64 and key not in registry,"different checked registry dependency: "+key)
        registry[key]=p["checksum"]
    require(sorted(locals)==[( "minio-minlz","1.3.0"),(ROOT_NAME,"0.1.0")] and
        {"zstd-0.13.3","sha2-0.10.9","serde_json-1.0.145"}<=set(registry),"different exact component dependency roots")
    vendor=work/"cargo-vendor"
    run(proof,"fresh-vendor",[cargo,"vendor","--locked","--versioned-dirs",vendor],crate,acquire_env,timeout=600)
    require({p.name for p in vendor.iterdir()}==set(registry) and all(p.is_dir() and not p.is_symlink() for p in vendor.iterdir()),
        "different exact vendor package roster")
    licenses={}
    for name,digest in registry.items():
        directory=vendor/name
        files=census(directory)
        receipt=json.loads(physical(directory/".cargo-checksum.json"))
        require(receipt["package"]==digest and set(files)==set(receipt["files"])|{".cargo-checksum.json"} and
            all(files[n][1]==v for n,v in receipt["files"].items()),"different exact registry package bytes: "+name)
        package=tomllib.loads(physical(directory/"Cargo.toml").decode())["package"]
        require(package["name"]+"-"+package["version"]==name and package.get("license"),"different actual registry manifest identity: "+name)
        licenses[name]=package["license"]
    config=f'[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = {json.dumps(str(vendor))}\n[net]\noffline = true\n'
    write(offline/"config.toml",config.encode())
    require(physical(crate/"Cargo.lock")==lock,"changed actual source lock after vendoring")
    env=dict(env,CARGO_HOME=str(offline),CARGO_NET_OFFLINE="true")
    metadata=json.loads(run(proof,"rust-offline-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],crate,env))
    actual={p["name"]+"-"+p["version"]:p for p in metadata["packages"] if p.get("source") is not None}
    require(set(actual)<=set(registry) and {"zstd-0.13.3","sha2-0.10.9","serde_json-1.0.145"}<=set(actual) and
        all(actual[n]["source"]=="registry+https://github.com/rust-lang/crates.io-index" and actual[n]["license"]==licenses[n] and
        Path(actual[n]["manifest_path"]).resolve(strict=True)==Path(actual[n]["manifest_path"]) and Path(actual[n]["manifest_path"])==vendor/n/"Cargo.toml" for n in actual),"different actual offline Cargo source closure")
    local_manifests={p["name"]:p["manifest_path"] for p in metadata["packages"] if p.get("source") is None}
    require(local_manifests=={"minio-minlz":str(minlz/"crates/minlz/Cargo.toml"),ROOT_NAME:str(crate/"Cargo.toml")},"different actual offline local Cargo source roots")
    before=census(crate);vendor_before=census(vendor)
    jsonfile(proof/"rust-source-dependency-custody.json",{"source":before,"lock":pin(lock),"vendor":vendor_before,"registry":registry,
        "minlz_commit":MINLZ,"minlz_tree":MINLZ_TREE,"generated_fragment":pin(generated),"active_registry":sorted(actual),
        "inactive_lock_registry":sorted(set(registry)-set(actual)),"licenses":licenses})
    return crate,src,cargo,env,target,before,vendor,vendor_before,generated

def rust_runs(custody,db,proof,minlz):
    crate,src,cargo,env,target,before,vendor,vendor_before,generated=custody
    for mode,flag in [("debug",[]),("release",["--release"])]:
        raw=run(proof,"rust-"+mode+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flag],crate,env,timeout=600)
        rows=[json.loads(x) for x in raw.splitlines()]
        bins=[x for x in rows if x.get("reason")=="compiler-artifact" and x.get("executable") and x.get("target",{}).get("kind")==["bin"]
            and x.get("manifest_path")==str(crate/"Cargo.toml")]
        require(len(bins)==1,"different actual Cargo application artifact")
        binary=Path(bins[0]["executable"]);bp=pin(physical(binary));dep=physical(target/mode/(ROOT_NAME+".d"))
        # All physical source names are absolute canonical paths and have
        # no spaces in this dedicated runner temp root.
        dep_words=dep.replace(b"\\\n",b" ").split()
        require(all(str(path).encode() in dep_words for path in src.glob("*.rs")),"missing actual linked generated/hand/runtime source prerequisite")
        print("ACTUAL "+mode+" LINKED COMPONENT SOURCE "+json.dumps({"dep_info_sha256":sha(dep),"source":{path.name:pin(physical(path)) for path in src.glob("*.rs")}},sort_keys=True),flush=True)
        write(proof/("rust-"+mode+".d"),dep);jsonfile(proof/("rust-"+mode+"-binary.json"),{"path":str(binary),"pin":bp})
        require(census(crate)==before and census(vendor)==vendor_before,"changed actual Rust source or dependency custody")
        source_pin(minlz,MINLZ,MINLZ_TREE);check_db(db)
        run(proof,"rust-"+mode+"-live-valid",[binary,db],crate,env,timeout=60,expect=(b"",EXPECTED))
        check_db(db);source_pin(minlz,MINLZ,MINLZ_TREE)
        require(pin(physical(binary))==bp and census(crate)==before and census(vendor)==vendor_before,"changed actual Rust binary/source/dependency custody")

def main():
    parser=argparse.ArgumentParser()
    for name in ("repo","original","minlz","writer","work"):parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    repo,original,minlz,writer,work=(getattr(a,name).absolute() for name in ("repo","original","minlz","writer","work"))
    require(repo.resolve(strict=True)==repo and original.resolve(strict=True)==original and minlz.resolve(strict=True)==minlz
        and not work.exists() and work.parent.resolve(strict=True)==work.parent,"different actual component paths")
    work.mkdir();proof=work/"proof";proof.mkdir()
    source_pin(original,ORIGINAL,ORIGINAL_TREE)
    env={k:v for k,v in os.environ.items() if k not in {"RUSTY_GOPHER_ORIGINAL_VALID_SOURCE","GH_TOKEN","GITHUB_TOKEN"}}
    env.update(GOENV="off",GOWORK="off",GOTOOLCHAIN="local",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
        GOFLAGS="",GOEXPERIMENT="",GOPROXY="off",GONOPROXY="none",GOSUMDB="off",GOVCS="*:off")
    go_tool=Path(shutil.which("go") or "").resolve(strict=True)
    print("ACTUAL PINNED GO TOOL "+json.dumps({"path":str(go_tool),"pin":pin(physical(go_tool))}),flush=True)
    db=work/"database"
    restore_db(writer,db,proof)
    generated=checked_candidate(repo,original,proof,env)
    bp=native(repo,original,work,db,proof,env)
    # No Rust build or execution before the exact fresh native transcript.
    custody=rust_custody(repo,minlz,work,proof,generated)
    rust_runs(custody,db,proof,minlz)
    source_pin(original,ORIGINAL,ORIGINAL_TREE);check_db(db)
    result={"status":"PASS","native_binary":bp,"generated_fragment":pin(generated),"observations":EXPECTED.decode(),
        "same_live_cursor":True,"native_concrete_type":"*treedb.dev/internal/tree.Iterator",
        "original_app_previous_replay":False,"old_writer_reexecuted":False,"original_source_hand_admission":False}
    for tag in ("native-original-live-valid","rust-debug-live-valid","rust-release-live-valid"):
        raw=physical(proof/(tag+".stderr"));out=physical(proof/(tag+".stdout"))
        require(raw==EXPECTED and out==b"","different retained actual phase stream")
        print("ACTUAL "+tag+" stderr_sha256="+sha(raw)+" stdout_sha256="+sha(out),flush=True)
        print(raw.decode(),end="",flush=True)
    dependency=physical(proof/"rust-source-dependency-custody.json")
    result["dependency_receipt_sha256"]=sha(dependency)
    result["vendored_file_count"]=len(json.loads(dependency)["vendor"])
    print("ACTUAL LOCKED DEPENDENCIES "+json.dumps(json.loads(physical(proof/"rust-source-dependency-custody.json"))["registry"],sort_keys=True),flush=True)
    jsonfile(proof/"RESULT.json",result);print(json.dumps(result,sort_keys=True))

if __name__=="__main__":
    main()
