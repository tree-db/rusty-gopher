#!/usr/bin/env python3
"""Exact original public local readonly probe over bounded explicit Rust reader.
Actual independent V1 SHA/manifest/host/format/lock/selected child handling,
no prior root certificate input. Real frozen original writer physical files;
expected native transcript is retained only in this verifier. No Go replay.
"""
import argparse, fcntl, hashlib, io, json, os, shutil, stat, subprocess, sys, tarfile, tomllib, types, zipfile, zlib
from pathlib import Path

PRIOR_DRIVER_SHA="15c2d46498c62d14f3d488bea235c8307d23ba9c601d9b3d7b2fd594609405e0"
NATIVE_ZIP=(73612657,"ceb5af461c62d5996dee7e213cd7f70a7bc7052dc9bc23a5e1f185a450155ba4")
NATIVE_OUT=(2013481,"ccf628c3001d7c48982834a12beb255959be9d7256223966bfd00417796e6363")
REF=(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")
SHA_RESTORE_SHA="77bb3db42310e66ae007424f5d4bf0cf6fd90ff714d3d9789492070a69328619"
SHA_SOURCE_HELPER_SHA="447ee2276165c85b60a66fb79f0cd891a95570c089e30398c28de0634d69f10b"
SHA_ZIP=(2258282,"51a58da132c4f72c5c4a4e7357c91aab2e9b5bb4086ceb718aad4855abe94918")
SOURCE_SHA={
 "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs":"56b27e3092dc5bfd0d8f06824c185c1db39de71c1ba2ffea1f564368f2af3f71",
 "testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs":"9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120",
 "testdata/typed_ir/treedb_readonly_selected_root/root_read.rs":"4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e",
 "testdata/typed_ir/treedb_readonly_public_bounded/root_v1.rs":"874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1",
 "testdata/typed_ir/treedb_readonly_public_bounded/reader.rs":"08e67399984c7a52123df6c5016799068b7bbbe1690f34a1f87d3be4fb3a7c2e",
 "testdata/typed_ir/treedb_readonly_public_bounded/main.rs":"3c35ec7c84599b65da88c2f20fa6fb7651042290962cd46317cf2d6681cbb0b3",
}
DB_FILES={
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
DB_DIRS=("column_assets","leaf_vlog","value_vlog","wal")
# Exact official rust-lang/crates.io-index immutable file blob and published
# package checksum for each newly acquired registry crate. No resolver network.
SERDE_PACKAGES={
 "serde_json":("1.0.145","402a6f66d8c709116cf22f558eab210f5a50187f702eb4d7e5ef38d9a7f1c79c","eb18e890dd6a80c3ceba2557f9051641a1e45b30"),
 "serde":("1.0.228","9a8e94ea7f378bd32cbbd37198a4a91436180c5bb472411e48b5ec2e2124ae9e","774dee08f271ffeec8a59dce0566a53d9b85fc2a"),
 "serde_core":("1.0.228","41d385c7d4ca58e59fc732af25c3983b67ac852c1a25000afe1175de458b67ad","38f17aeb8c87cf0896e2dd015d9ebd401982c425"),
 "serde_derive":("1.0.228","d540f220d3187173da220f885ab66608367b6574e925011a9353e4badda91d79","66ab51a98cbdc9955500dca56f51fc41adeb125a"),
 "itoa":("1.0.15","4a5f13b858c8d314ee3e8f639011f7ccefe71f97f96e50151fb991f267928e2c","b7e4c403cc3202cd9823496e1c1cf8fa15207f60"),
 "memchr":("2.7.6","f52b00d39961fc5b2736ea853c9cc86238e165017a493d1d5c8eac6bdc4cc273","5a23ff3d2c6526b2b6723052bee0d5a449a301bc"),
 "ryu":("1.0.20","28d3b2b1366ec20994f1fd18c3c594f05c5dd4bc44d8bb0c1c632c8d6829481f","8600f9268028387dd1a815925586261fa8b632c2"),
 "proc-macro2":("1.0.101","89ae43fd86e4158d6db51ad8e2b80f313af9cc74f5c0e03ccb87de09998732de","f27bda3445f77091c4f5b58c1e0fccb189527626"),
 "quote":("1.0.41","ce25767e7b499d1b604768e7cde645d14cc8584231ea6b295e9c9eb22c02e1d1","221c20293c7c15853f4ec54a3e80d333be502ca4"),
 "syn":("2.0.106","ede7c438028d4436d71104916910f5bb611972c5cfd7f89b8300a8186e6fada6","b79d32fdacbd9ac23be280c4397c0c64cde86a7e"),
 "unicode-ident":("1.0.19","f63a545481291138910575129486daeaf8ac54aee4387fe7906919f7830c7d9d","718bc847a11b2db7d390f47f9fa5d2ea51e03acd"),
}
PHASE="initial";PROOF=None;nd=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(v):return hashlib.sha256(v).hexdigest()
def pin(v):return {"bytes":len(v),"sha256":sha(v)}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),
        "different physical input "+str(p));return p.read_bytes()
def helper(path,expected):
    source=raw(path);req(sha(source)==expected,"different exact prior pure custody helper")
    module=types.ModuleType("retained_custody_only");module.__file__=str(path)
    exec(compile(source,str(path),"exec"),module.__dict__)
    return module

def fixture(a,proof,work,old_logs):
    root=work/"frozen-database";root.mkdir()
    for d in DB_DIRS:(root/d).mkdir()
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.native_artifact,NATIVE_ZIP))) as z:
        rows=nd.archive_rows(z,4428)
        result=nd.member(z,rows,"RESULT.json",(3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1"))
        r=json.loads(result)
        req(r["status"]=="PASS" and r["schema"]=="treedb-original597-full-local-native-reference/v1"
            and r["actual_database_open"] is True and r["actual_native_full_reader_run_count"]==1
            and r["native_writer_reexecution"] is False and r["rust_translation"] is False,
            "different actual prior full native public reader scope")
        transcript=nd.member(z,rows,"reader-proof/native-reference.stderr",NATIVE_OUT)
        out=nd.member(z,rows,"reader-proof/native-reference.stdout")
        status=json.loads(nd.member(z,rows,"reader-proof/process.status.json"))
        req(out==b"" and status=={"exit":0,"stdout_sha256":sha(out),"stderr_sha256":sha(transcript)}
            and nd.checkpin(transcript,r["native_stderr"])
            and len(transcript.splitlines())==4405,"different exact original actual native public result")
        ref=nd.member(z,rows,"expected-reference.tsv",REF)
        for name,(size,digest,file_mode) in DB_FILES.items():
            member="frozen-readonly-database/"+name
            req(stat.S_IMODE(rows[member].external_attr>>16)==file_mode,"different actual original DB file mode")
            b=nd.member(z,rows,member,(size,digest))
            if name in nd.RAW_LOGS:req(b==nd.regular(old_logs/name,nd.RAW_LOGS[name]),"different prior codec actual input")
            nd.write(root/name,b);(root/name).chmod(file_mode)
    nd.write(proof/"retained-full-native-result.json",result)
    nd.write(proof/"retained-full-native.stderr",transcript)
    nd.write(proof/"retained-independent-writer-reference.tsv",ref)
    nd.emit(proof/"FULL-INPUT-CUSTODY.json",{"regular_files":nd.census(root),"directories":list(DB_DIRS),
        "file_modes":{n:oct(stat.S_IMODE((root/n).stat().st_mode)) for n in DB_FILES}})
    req(nd.census(root)=={n:{"bytes":p[0],"sha256":p[1]} for n,p in DB_FILES.items()},
        "different complete original writer DB census")
    for p in root.rglob("*"):
        if p.is_dir():p.chmod(0o555)
    root.chmod(0o555)
    lines=ref.splitlines();req(len(lines)==598 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597",
        "different independent original writer reference")
    keys=[];previous=None
    for l in lines[1:]:
        k,v,nil=l.split(b"\t");key=bytes.fromhex(k.decode())
        req(nil==b"0" and (previous is None or key>previous),"different key-only input roster")
        previous=key;keys.append(k)
    keyfile=work/"keys-only.hex";nd.write(keyfile,b"\n".join(keys)+b"\n");keyfile.chmod(0o444)
    nd.write(proof/"actual-key-only-input.hex",raw(keyfile))
    return root,keyfile,transcript,r["actual_native_process_elapsed_ns"]

def sha_custody(a,repo,proof,work):
    p=repo/"scripts/verify/restore-treedb-meta-sha256-cargo-custody.py"
    h=helper(p,SHA_RESTORE_SHA)
    req(sha(raw(p.with_name("prepare-treedb-meta-sha256-sources.py")))==SHA_SOURCE_HELPER_SHA,
        "different exact prior SHA source helper")
    nd.regular(a.sha_artifact,SHA_ZIP)
    c=h.restore_sha256_cargo_custody(a.sha_artifact,work/"sha2-custody")
    nd.emit(proof/"RETAINED-SHA2-CUSTODY.json",{"artifact":SHA_ZIP,"source":c["source_sha256"],
        "target":c["target_sha256"],"actual_vendor":nd.census(c["vendor"])})
    return c["vendor"]

def merge_vendor(dst,source):
    for p in sorted(source.iterdir()):
        req(p.is_dir() and not p.is_symlink(),"different authenticated package root")
        target=dst/p.name
        if target.exists():
            req(nd.census(target)==nd.census(p),"different duplicate authenticated crate name/version")
        else:shutil.copytree(p,target)

def serde_custody(a,proof,vendor):
    archive_dir=a.serde_archives
    req(archive_dir.is_absolute() and archive_dir.resolve(strict=True)==archive_dir and archive_dir.is_dir(),
        "different exact local official serde crate archive directory")
    expected={f"{name}-{p[0]}.crate" for name,p in SERDE_PACKAGES.items()}
    req({p.name for p in archive_dir.iterdir()}==expected,"different exact acquired package archives")
    ledger={}
    for name,(version,digest,index_blob) in SERDE_PACKAGES.items():
        package=name+"-"+version;data=raw(archive_dir/(package+".crate"))
        req(0<len(data)<=8*1024*1024 and sha(data)==digest,
            "different official published crate checksum "+name)
        nd.write(proof/"serde-archives"/(package+".crate"),data)
        dst=vendor/package;req(not dst.exists(),"unexpected overlap new registry package");dst.mkdir()
        files={};seen=set();expanded=0
        with tarfile.open(fileobj=io.BytesIO(data),mode="r:gz") as archive:
            for m in archive:
                n=m.name.rstrip("/");parts=nd.rel(n).parts
                req(parts[0]==package and n not in seen and (len(parts)>1 or m.isdir()),
                    "different safe exact crate archive member")
                seen.add(n);rel="/".join(parts[1:]);target=dst/rel
                if m.isdir():target.mkdir(parents=True,exist_ok=True);continue
                req(m.isreg() and len(parts)>1 and rel!=".cargo-checksum.json"
                    and 0<=m.size<=8*1024*1024,"unexpected physical crate member")
                expanded+=m.size;req(expanded<=32*1024*1024,"crate expanded bounds")
                b=archive.extractfile(m).read();req(len(b)==m.size,"unexpected member extent")
                nd.write(target,b);target.chmod(0o644|(m.mode&0o111));files[rel]=sha(b)
        manifest=tomllib.loads(raw(dst/"Cargo.toml").decode())["package"]
        req(manifest["name"]==name and manifest["version"]==version
            and isinstance(manifest.get("license"),str) and manifest["license"],"different crate identity/license")
        licenses={p:pin(raw(dst/p)) for p in files if p.upper().startswith(("LICENSE","COPYING"))}
        req(licenses and all(x["bytes"]>0 for x in licenses.values()),"missing exact official license bytes")
        nd.write(dst/".cargo-checksum.json",(json.dumps({"files":files,"package":digest},sort_keys=True)+"\n").encode())
        ledger[package]={"archive":pin(data),"official_registry_index_blob":index_blob,"license":manifest["license"],
            "license_files":licenses,"actual_vendor_files":nd.census(dst)}
    nd.emit(proof/"SERDE-OFFICIAL-CRATE-CUSTODY.json",ledger)
    return ledger

def verify_union(vendor,lock,metadata):
    source_by={}
    for root in sorted(vendor.iterdir()):
        req(root.is_dir() and not root.is_symlink(),"different immutable combined package root")
        marker=json.loads(raw(root/".cargo-checksum.json"));files=marker["files"]
        req(set(nd.census(root))==set(files)|{".cargo-checksum.json"}
            and all(sha(raw(root/n))==digest for n,digest in files.items()),"different actual combined package children")
        manifest=tomllib.loads(raw(root/"Cargo.toml").decode())["package"]
        key=(manifest["name"],manifest["version"])
        req(root.name=="-".join(key) and key not in source_by and manifest.get("license"),
            "different combined vendor identity")
        source_by[key]=(marker["package"],manifest["license"])
    packages=tomllib.loads(lock.decode())["package"]
    registry={(x["name"],x["version"]):x["checksum"] for x in packages if x.get("source")}
    req(len(registry)==sum(1 for x in packages if x.get("source"))
        and all(x.get("source","registry+https://github.com/rust-lang/crates.io-index")=="registry+https://github.com/rust-lang/crates.io-index" for x in packages),
        "different registry source kind")
    req(all(k in source_by and source_by[k][0]==v for k,v in registry.items())
        and all(k in registry for k in (("serde_json","1.0.145"),("sha2","0.10.9"),("zstd","0.13.3"))),
        "different offline lock selected registry package checksum")
    actual={(x["name"],x["version"]):x["license"] for x in metadata["packages"] if x["source"]}
    req(set(actual)<=set(registry) and all(actual[k]==source_by[k][1] for k in actual)
        and {("serde_json","1.0.145"),("sha2","0.10.9"),("zstd","0.13.3")}<=set(actual),
        "different actual locked metadata/license subset (inactive target rows separately authenticated)")
    return {"actual_registry_packages":[{"name":k[0],"version":k[1],"checksum":registry[k],"license":actual[k]}
        for k in sorted(actual)],"inactive_lock_packages":[{"name":k[0],"version":k[1],"checksum":registry[k],"license":source_by[k][1]}
            for k in sorted(set(registry)-set(actual))],"combined_package_count":len(source_by)}

def mutation_controls(proof,work,root,exe,env,mode):
    controls={};reference=nd.census(root)
    def copy(tag):
        dst=work/("control-"+mode+"-"+tag);shutil.copytree(root,dst)
        for p in (dst,*dst.rglob("*")):p.chmod(stat.S_IMODE(p.stat().st_mode)|0o200)
        req(nd.census(dst)==reference,"different actual control copy input before mutation")
        return dst
    def attempt(tag,d):
        before=nd.census(d)
        changed=sorted(n for n in set(before)|set(reference) if before.get(n)!=reference.get(n))
        must={"wal":["wal/wal-actual-control.log"],"root":["index.db"],"manifest":["index.db"],"store":["format.json"],"lock":[]}[tag]
        req(changed==must,"different actual mutation control file scope")
        for n in changed:nd.write(proof/"actual-controls"/mode/tag/n,raw(d/n))
        out,err=nd.run(proof,mode+"-control-"+tag,[exe,"--expect-open-error",d,tag],work,env)
        req(not out and err==("actual_open_refused "+tag+"\n").encode(),"different actual Open refusal "+tag)
        req(nd.census(d)==before,"different actual control input during rejected Open")
        controls[tag]={"stderr":pin(err),"changed_files":changed,"before":before,"real_external_flock_held":tag=="lock"}
    d=copy("wal");nd.write(d/"wal/wal-actual-control.log",b"nonempty")
    attempt("wal",d)
    d=copy("store");p=d/"format.json";j=json.loads(raw(p));j["store_id"]+=1;p.write_text(json.dumps(j))
    attempt("store",d)
    d=copy("root");p=d/"index.db";b=bytearray(raw(p))
    # Alter canonical root bytes WITHOUT leaving the page CRC invalid.
    # Both candidates must independently fail SHA; no legacy fallback.
    for slot in (0,1):
        rec=int.from_bytes(b[slot*4096+48:slot*4096+56],"little");off=rec*4096
        b[off+80]^=1;b[off+8:off+12]=bytes(4)
        b[off+8:off+12]=zlib.crc32(b[off:off+4096]).to_bytes(4,"little")
    p.write_bytes(b);attempt("root",d)
    d=copy("manifest");p=d/"index.db";b=bytearray(raw(p))
    # Derive selected newer actual record/manifest, mutate only a known
    # resource kind to an unsupported equal-length name and recompute all
    # SHA/CRC chain digests. Refusal must be semantic, not stale checksum.
    slot=max((0,1),key=lambda s:int.from_bytes(b[s*4096+32:s*4096+40],"little"))
    meta=slot*4096;rec=int.from_bytes(b[meta+48:meta+56],"little")*4096
    man=int.from_bytes(b[rec+176:rec+184],"little")*4096
    n=int.from_bytes(b[rec+184:rec+192],"little")
    req(n<=4000 and int.from_bytes(b[rec+196:rec+200],"little")==1,"control only actual single manifest page")
    payload=bytearray(b[man+96:man+96+n]);kind_len=int.from_bytes(payload[20:24],"little")
    req(kind_len==9 and payload[24:33]==b"value-log","different actual expected manifest control kind")
    payload[24:33]=b"bad--kind";digest=hashlib.sha256(payload).digest()
    b[man+96:man+96+n]=payload;b[man+56:man+88]=digest
    b[rec+200:rec+232]=digest;b[rec+8:rec+12]=bytes(4);b[rec+312:rec+344]=bytes(32)
    root_digest=hashlib.sha256(b[rec:rec+4096]).digest()
    b[rec+312:rec+344]=root_digest;b[meta+88:meta+120]=root_digest
    for off in (man,rec,meta):
        b[off+8:off+12]=bytes(4);b[off+8:off+12]=zlib.crc32(b[off:off+4096]).to_bytes(4,"little")
    p.write_bytes(b);attempt("manifest",d)
    d=copy("lock")
    with (d/"LOCK").open("rb") as f:
        fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB);attempt("lock",d)
    return controls
def main():
    global PHASE,PROOF,nd
    p=argparse.ArgumentParser()
    for n in ("repository","codec-artifact","read-artifact","native-artifact","sha-artifact","serde-archives","evidence"):p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.parent==proof.parent.resolve()
        and not proof.exists() and repo not in proof.parents,"different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="exact_full_native_fixture_and_offline_Rust_dependency_union"
    nd=helper(repo/"scripts/verify/qualify-treedb-original597-vlog-owned-read.py",PRIOR_DRIVER_SHA)
    old_logs,minsrc,min_before,codec_vendor,codec_before,retained=nd.codec_custody(a,proof,work)
    root,inp,expected,native_ms=fixture(a,proof,work,old_logs)
    input_before=nd.census(root);input_modes={n:stat.S_IMODE((root/n).stat().st_mode) for n in DB_FILES}
    req({p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_dir()}==set(DB_DIRS),"different actual directory roster")
    prior_before=pin(raw(inp))
    sources={k:v for k,v in nd.SOURCES.items() if not k.endswith("/main.rs")}
    selected=dict(sources,**SOURCE_SHA)
    data={n:raw(repo/n) for n in selected}
    req(all(sha(data[n])==v for n,v in selected.items()),"different exact prior/new public reader source")
    combined=data["internal/compiler/runtime/go_native_local_inventory.rs"]+data["internal/compiler/runtime/go_native_local_inventory_read.rs"]
    nd.host_rejoin(a,proof,combined)
    sha_vendor=sha_custody(a,repo,proof,work);sha_before=nd.census(sha_vendor)
    vendor=work/"combined-vendor";vendor.mkdir()
    merge_vendor(vendor,codec_vendor);merge_vendor(vendor,sha_vendor)
    serde=serde_custody(a,proof,vendor)
    vendor_before=nd.census(vendor);nd.freeze(vendor)
    PHASE="actual_pinned_public_reader_and_offline_Rust_tools"
    crate=work/"public-probe";src=crate/"src";src.mkdir(parents=True)
    nd.write(src/"go_memory.rs",data["internal/compiler/runtime/go_memory.rs"])
    nd.write(src/"go_native_local_inventory.rs",combined)
    nd.write(src/"codec.rs",data["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"])
    nd.write(src/"vlog_read.rs",data["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"])
    nd.write(src/"leaf_read.rs",data["testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs"])
    nd.write(src/"root_read.rs",data["testdata/typed_ir/treedb_readonly_selected_root/root_read.rs"])
    for name in ("root_v1.rs","reader.rs","main.rs"):
        nd.write(src/name,data["testdata/typed_ir/treedb_readonly_public_bounded/"+name])
    manifest=retained["Cargo.toml"].replace(b"[dependencies]\n",b"autobins = false\n[dependencies]\n",1)
    manifest+=b'\nsha2 = "=0.10.9"\nserde_json = "=1.0.145"\n'
    manifest+=b'\n[[bin]]\nname = "treedb-readonly-public-bounded"\npath = "src/main.rs"\n'
    nd.write(crate/"Cargo.toml",manifest)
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
    run_env=dict(env,PATH=str(empty))
    req(not shutil.which("go",path=env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go")
    nd.run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    nd.run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    # Exact previously authenticated and explicitly acquired directory-source
    # union only. Resolve once in empty Cargo home OFFLINE, then lock both modes.
    nd.run(proof,"cargo-generate-lockfile",[cargo,"generate-lockfile","--offline"],crate,env)
    lock=raw(crate/"Cargo.lock");nd.write(proof/"ACTUAL-COMBINED-Cargo.lock",lock)
    nd.write(proof/"PUBLIC-Cargo.toml",raw(crate/"Cargo.toml"))
    meta=nd.run(proof,"cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],crate,env)[0]
    solution=verify_union(vendor,lock,json.loads(meta));nd.emit(proof/"ACTUAL-COMBINED-DEPENDENCY-SET.json",solution)
    crate_before=nd.census(crate)
    nd.emit(proof/"ACTUAL-PUBLIC-READER-SOURCE.json",{"source_paths":selected,"actual_build_sources":crate_before,
        "actual_combined_lock":pin(lock),"actual_combined_vendor":vendor_before,
        "prior_codec_vendor":codec_before,"prior_sha_vendor":sha_before,"provider_grant":False})
    PHASE="actual_full_native_public_transcript_Rust_D_R_both_checksum_modes"
    profiles=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        for tests,count in (("checked_v1_tests",1),("public_reader_tests",2),("checkpoint_frontier_owned_read",1)):
            t,_=nd.run(proof,mode+"-"+tests,[cargo,"test","--offline","--locked",*flags,tests],crate,env)
            req((str(count)+" passed; 0 failed").encode() in t,"different actual focused public reader test result")
        out,_=nd.run(proof,mode+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env)
        exe=target/mode/"treedb-readonly-public-bounded"
        arts=[json.loads(line) for line in out.splitlines()]
        bins=[x for x in arts if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
        req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml")
            and bins[0]["target"]["src_path"]==str(src/"main.rs"),"different actual stored-leaf binary")
        dep=target/mode/"treedb-readonly-public-bounded.d";dep_raw=raw(dep);nd.write(proof/(mode+"-executable.d"),dep_raw)
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and {str(src/n) for n in ("go_memory.rs","go_native_local_inventory.rs","codec.rs","vlog_read.rs","leaf_read.rs","root_read.rs","root_v1.rs","reader.rs","main.rs")}
            <=set(rules[0].split(": ",1)[1].split()),"different actual stored-leaf executable prerequisites")
        binary=pin(raw(exe))
        out,err=nd.run(proof,mode+"-actual-public-reader",[exe,root,inp],work,run_env)
        elapsed=json.loads(raw(proof/(mode+"-actual-public-reader.status.json")))["elapsed_ns"]
        req(out==b"" and err==expected and len(err.splitlines())==4405,
            "actual Rust Open/Get/Has/range/close transcript differs from exact original native")
        controls=mutation_controls(proof,work,root,exe,run_env,mode)
        req(nd.census(crate)==crate_before and nd.census(minsrc)==min_before and nd.census(vendor)==vendor_before
            and nd.census(codec_vendor)==codec_before and nd.census(sha_vendor)==sha_before
            and pin(raw(exe))==binary and nd.census(root)==input_before and pin(raw(inp))==prior_before
            and {n:stat.S_IMODE((root/n).stat().st_mode) for n in DB_FILES}==input_modes
            and {p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_dir()}==set(DB_DIRS),
            "different actual immutable source/dependency/input")
        profiles.append({"mode":mode,"binary":binary,"executable_dep_info":pin(dep_raw),"actual_native_matched_stderr":pin(err),
            "actual_public_transcript_rows":4405,"actual_public_reader_launch_elapsed_ns_informative":elapsed,
            "checksum_settings":[True,False],"actual_negative_open_controls":controls})
    nd.emit(proof/"RESULT.json",{"schema":"original597-bounded-handwritten-public-reader/v1","status":"PASS",
        "profiles":profiles,"actual_original_native_stderr":pin(expected),"actual_retained_native_elapsed_ns_informative":native_ms,
        "timing_comparison_cross_run_not_benchmark":True,"actual_independent_public_api_equivalent":True,
        "database_open":True,"actual_public_point_and_range_operations":True,
        "whole_original_Go_program_transpiled":False,"provider_grant":False,"native_execution":False,
        "prior_root_certificate_runtime_input":False,"new_dependency_acquisition_only_pinned_serde":True,
        "explicit_scope":"Linux local readonly V1, compact one-level leaf-log root and packed prefixV2 leaf, dict0 codecs"})
    print("PASS actual bounded Rust Open/Get/Has/forward/reverse/prefix/Close on exact original frozen DB; full native bytes matched")
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None and nd is not None:nd.emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"native_execution":False})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
