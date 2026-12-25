#!/usr/bin/env python3
"""Actual Rust dict0 codec component from frozen TreeDB original 597-key writer logs.
New exact Rust dependency custody followed by Go-free, offline debug/release.
No original native executable, no Go decoder, no generated-reader or provider claim.
"""
import argparse, collections, hashlib, io, json, os, pathlib, shutil, stat, struct, subprocess, sys, time, tomllib, zipfile, zlib
from pathlib import Path

ZIP=(73612657,"ceb5af461c62d5996dee7e213cd7f70a7bc7052dc9bc23a5e1f185a450155ba4")
MEMBERS={
 "frozen-readonly-database/value_vlog/value-l0-000001.log":(62650,"2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0"),
 "frozen-readonly-database/leaf_vlog/value-l255-000001.log":(12049,"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4"),
 "expected-reference.tsv":(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd"),
 "ACTUAL-FULL-READONLY-SOURCE-ANCHORS.json":None}
TEST_SOURCE_SHA="5e24b9a8cfbaacc28778f3dc21232a6016455a22c9b45abc749d42248f2f5ae2"
MINLZ_COMMIT="46b55a4e86b79c6a11a69af23345277524996004"
MINLZ_TREE="b6980d45264f6c9950c6780bcb576e6d26f6fa07"
MINLZ_REPO="https://github.com/minio/minlz-rs.git"
TOOL={"rustc":(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"),
      "cargo":(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")}
KERNEL_SHA="15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527"
MAIN_SHA="abf0fff62b16ec897422a46fbcc18e86f0863de952c17ae46876ffae6095631e"
LEAF_ROWS={
 0:(4096,2417,"f7757c2ef450ae5dee1f211c72811918bcabcf1c9a6257f7d1cbf9735da02569",1121),
 3590:(4096,1891,"cd4b7461274c67cfc1a2c1edbdc7ec86daabdaca990625f68d032bc7f7c6e33c",1135),
 6668:(4083,1886,"0af04162998797146b5e97727e516a69fa4a4495137f0fc288e516c29e3b091b",1121),
 9727:(3064,1415,"25a26eaeac591f719c89127aaf2a831c05d616a6bcbd29e4ef61295dfd2b7530",855)}
PHASE="initial";PROOF=None

def req(ok,message):
    if not ok:raise ValueError(message)

def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def dump(path,v):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("x",encoding="utf-8") as out:json.dump(v,out,sort_keys=True,indent=2);out.write("\n")
def write(path,b):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as out:out.write(b)
def exact(path,p=None):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),
        "noncanonical file "+str(path))
    b=path.read_bytes()
    req(p is None or p==(len(b),sha(b)),"different input "+str(path))
    return b
def census(root):
    rows={}
    for x in sorted(root.rglob("*")):
        req(not x.is_symlink(),"unexpected source symlink "+str(x))
        if x.is_dir():continue
        rows[x.relative_to(root).as_posix()]=pin(exact(x))
    return rows
def run(proof,tag,argv,cwd,env,timeout=600,allow_stderr=True):
    argv=[str(x) for x in argv]
    dump(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd),"environment":env})
    started=time.monotonic_ns()
    try:r=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,
                         check=False,timeout=timeout)
    except subprocess.TimeoutExpired as e:
        write(proof/(tag+".stdout"),e.stdout or b"");write(proof/(tag+".stderr"),e.stderr or b"")
        dump(proof/(tag+".status.json"),{"timed_out":True,"elapsed_ns":time.monotonic_ns()-started});raise
    write(proof/(tag+".stdout"),r.stdout);write(proof/(tag+".stderr"),r.stderr)
    dump(proof/(tag+".status.json"),{"exit":r.returncode,"stdout":pin(r.stdout),"stderr":pin(r.stderr),
        "elapsed_ns":time.monotonic_ns()-started})
    req(r.returncode==0 and (allow_stderr or not r.stderr),"actual failed "+tag)
    return r.stdout

def restore(proof,zip_path):
    data=exact(zip_path,ZIP);out={}
    with zipfile.ZipFile(io.BytesIO(data)) as z:
        rows=z.infolist();lookup={x.filename:x for x in rows}
        req(len(rows)==len(lookup)==4428,"different actual native archive roster")
        for name,p in MEMBERS.items():
            m=lookup[name];req(not m.is_dir() and stat.S_IFMT(m.external_attr>>16) in (0,stat.S_IFREG)
                 and not m.flag_bits&1 and m.file_size<2*1024*1024,"invalid retained member "+name)
            b=z.read(m)
            req(len(b)==m.file_size and (p is None or p==(len(b),sha(b))),"different retained file "+name)
            write(proof/"retained"/name,b);out[name]=b
    anchors=json.loads(out["ACTUAL-FULL-READONLY-SOURCE-ANCHORS.json"])
    req(anchors["original"]["readonly/readonly_test.go"]["sha256"]==TEST_SOURCE_SHA,
        "different exact original writer test source for deleted values")
    return out

def records(kind,data):
    off=0;rows=[]
    while off<len(data):
        req(off+20<=len(data),"truncated record header")
        h=data[off:off+20];size=int.from_bytes(h[16:20],"little");end=off+20+size
        req(end<=len(data) and end>off+20 and h[4]==1 and h[5]==1 and 20+size<=64*1024*1024,
            "different actual grouped record header")
        b=data[off+20:end]
        req(zlib.crc32(h[4:]+b)==int.from_bytes(h[:4],"little"),"actual stored record CRC mismatch")
        req(len(b)>=28 and b[0]==1 and b[1]==(1 if kind=="value" else 5)
            and b[2]==1 and b[3]==(3 if kind=="value" else 5)
            and int.from_bytes(b[4:12],"little")==0 and int.from_bytes(b[12:20],"little")>0,
            "different actual grouped payload header")
        first,last=struct.unpack_from("<II",b,20)
        req(first==0 and 0<last<=64*1024*1024,"invalid actual raw extent")
        payload=b[28:];trailer=b""
        if kind=="leaf":
            req(len(payload)>=4,"missing original leaf summary length")
            n=int.from_bytes(payload[-4:],"little")
            req(0<n<len(payload)-4,"invalid original leaf summary extent")
            trailer=payload[-4-n:-4];payload=payload[:-4-n]
            req(LEAF_ROWS.get(off)==(last,len(payload),sha(payload),n),"different exact retained leaf payload")
            # Independent actual classic MinLZ header: marker 0 then unsigned varint, no SIMD/dictionary.
            req(payload[0]==0,"not a MinLZ block")
            v=0
            for i,c in enumerate(payload[1:11]):
                v|=(c&127)<<(7*i)
                if c<128:break
            else:raise ValueError("unterminated actual MinLZ header")
            req(v==last and v<1<<24,"different actual MinLZ decoded classic size")
        else:
            # Actual source already audited independently: 300 non-single-segment ZSTD frames,
            # descriptor64, 1024-byte window and a 2-byte content-size field (+256).
            req(payload[:4]==b"\x28\xb5\x2f\xfd" and payload[4:6]==bytes([64,0])
                and int.from_bytes(payload[6:8],"little")+256==last,"different actual ZSTD frame header")
        req(payload,"empty actual encoded payload")
        row={"kind":kind,"offset":off,"codec":b[3],"dict":0,"raw_len":last,
             "payload":pin(payload),"trailer":pin(trailer),
             "rid":int.from_bytes(b[12:20],"little"),"record_crc":int.from_bytes(h[:4],"little")}
        rows.append((row,payload));off=end
    req(off==len(data) and len(rows)==(300 if kind=="value" else 4),"different actual record count")
    return rows

def expected_values(ref):
    lines=ref.splitlines();req(lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597" and len(lines)==598,
        "different actual writer reference grammar")
    parsed={}
    for line in lines[1:]:
        k,v,n=line.split(b"\t")
        key=bytes.fromhex(k.decode());value=bytes.fromhex(v.decode())
        req(n==b"0" and key not in parsed,"different retained writer row")
        parsed[key]=value
    req(list(parsed)==sorted(parsed),"different actual sorted writer keys")
    live=collections.Counter(v for v in parsed.values() if len(v)>=64)
    req(sum(live.values())==298,"different actual live large values")
    # Only the two deleted large keys have no retained writer reference bytes.
    # Their values follow the exact pinned original readonly_test.go writer loop.
    deleted=[b"compressible-alpha/-0005|"*20,bytes((42*31+j*17+7)&255 for j in range(512))]
    req(b"alpha/0005" not in parsed and b"beta/0042" not in parsed and b"gamma/0199" not in parsed,
        "different actual deleted writer keys")
    all_values=live+collections.Counter(deleted)
    req(sum(all_values.values())==300,"different exact expected original large values")
    return all_values

def verify_output(out,rows,expected):
    seen=[];values=[];leaves=[]
    for line in out.splitlines():
        k,off,tag,n,h=line.split(b"\t");raw=bytes.fromhex(h.decode())
        seen.append((k.decode(),int(off),int(tag),int(n)))
        req(len(raw)==int(n),"different actual decoded length")
        if k==b"value":values.append(raw);continue
        compact=raw[:8]==b"\x8aLFPG\x01\x91\x3c"
        if compact:
            req(len(raw)>=12,"truncated compact leaf")
            pref,suff=struct.unpack_from("<HH",raw,8)
            req(pref>=16 and pref+suff<=4096 and len(raw)==12+pref+suff and len(raw)<=4096,
                "different original compact leaf extent")
            page=raw[12:12+pref]+bytes(4096-pref-suff)+raw[12+pref:]
        else:page=raw
        req(len(page)==4096,"different original expanded page extent")
        pid,checksum,flags,count=struct.unpack_from("<QIHH",page)
        req(flags&0x3f==4 and count>0,"different original leaf page kind/count")
        computed=zlib.crc32(page[:8]+bytes(4)+page[12:])
        req(computed==checksum,"actual stored leaf page checksum mismatch")
        leaves.append({"offset":int(off),"compact":compact,"decoded":pin(raw),"page":pin(page),
            "page_id":pid,"flags":flags,"count":count,"stored_crc":checksum,"actual_crc":computed})
    req(seen==[(r["kind"],r["offset"],r["codec"],r["raw_len"]) for r,_ in rows],"different actual decoded record roster")
    req(collections.Counter(values)==expected,"actual Rust decoded values differ from independent writer multiset")
    req(len(leaves)==4 and [r["compact"] for r in leaves]==[False,False,True,True],
        "different actual full/compact leaf source layout")
    return {"actual_value_rows":len(values),"independent_live_large_rows":298,"original_deleted_large_rows":2,
            "all_300_value_bytes_multiset_exact":True,"all_4_leaf_page_crc_and_structure_exact":True,
            "leaf_pages":leaves,"native_leaf_decode_byte_oracle":False}

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser()
    for name in ("repository","native-artifact","evidence"):p.add_argument("--"+name,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.parent==proof.parent.resolve()
        and not proof.exists() and repo not in proof.parents,"different fresh codec scope")
    proof.mkdir();PROOF=proof
    work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="actual_original_record_custody"
    retained=restore(proof,a.native_artifact)
    rows=records("value",retained[next(n for n in MEMBERS if "/value_vlog/" in n)])+records("leaf",retained[next(n for n in MEMBERS if "/leaf_vlog/" in n)])
    expected=expected_values(retained["expected-reference.tsv"])
    payload_lines=["TREEDB_DICT0_CODEC_INPUT_V1\t304"]
    for r,b in rows:payload_lines.append("\t".join(str(r[k]) for k in ("kind","offset","codec","dict","raw_len"))+"\t"+b.hex())
    inp=proof/"actual-compressed-records.tsv";write(inp,("\n".join(payload_lines)+"\n").encode())
    dump(proof/"ACTUAL-COMPRESSED-RECORD-CENSUS.json",[r for r,_ in rows])
    PHASE="exact_rust_tools_and_minlz_public_source_custody"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base_env={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,base_env).decode().strip()).resolve(strict=True)
    cargo=Path(run(proof,"cargo-path",[rustup,"which","cargo"],work,base_env).decode().strip()).resolve(strict=True)
    exact(rust,TOOL["rustc"]);exact(cargo,TOOL["cargo"])
    tools=work/"tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    acquire=work/"acquire-cargo";acquire.mkdir();offline=work/"offline-cargo";offline.mkdir()
    target=work/"target";tmp=work/"tmp";tmp.mkdir()
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        exe=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        exe=exe.resolve(strict=True);req(exe.is_file() and os.access(exe,os.X_OK),"missing build tool "+name)
        (tools/name).symlink_to(exe)
    clean={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(acquire),"RUSTC":str(rust),"TMPDIR":str(tmp),
        "LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(target)}
    req(not shutil.which("go",path=clean["PATH"]),"unexpected Go on build PATH")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,clean)
    run(proof,"cargo-version",[cargo,"--version","--verbose"],work,clean)
    git=Path(shutil.which("git") or "").resolve(strict=True)
    genv={"PATH":"/usr/bin:/bin","HOME":str(home),"LC_ALL":"C","TZ":"UTC","GIT_CONFIG_NOSYSTEM":"1",
          "GIT_TERMINAL_PROMPT":"0","GIT_ALLOW_PROTOCOL":"https"}
    minsrc=work/"minlz-source";minsrc.mkdir()
    run(proof,"minlz-init",[git,"init","--quiet"],minsrc,genv)
    run(proof,"minlz-fetch",[git,"fetch","--no-tags","--depth=1",MINLZ_REPO,MINLZ_COMMIT],minsrc,genv,timeout=600)
    run(proof,"minlz-checkout",[git,"checkout","--detach",MINLZ_COMMIT],minsrc,genv)
    req(run(proof,"minlz-commit",[git,"rev-parse","HEAD"],minsrc,genv).decode().strip()==MINLZ_COMMIT
        and run(proof,"minlz-tree",[git,"rev-parse","HEAD^{tree}"],minsrc,genv).decode().strip()==MINLZ_TREE
        and run(proof,"minlz-clean",[git,"status","--porcelain=v1","--untracked-files=all"],minsrc,genv)==b"",
        "different exact official release source")
    minmanifest=tomllib.loads(exact(minsrc/"crates/minlz/Cargo.toml").decode())
    req(minmanifest["package"]["name"]=="minio-minlz" and minmanifest["package"]["version"]=="1.3.0"
        and minmanifest["package"]["license"]=="Apache-2.0 AND MIT" and not minmanifest.get("dependencies"),
        "different exact official release package/runtime dependencies")
    run(proof,"minlz-git-tree",[git,"ls-tree","-r","HEAD"],minsrc,genv)
    # Immutable actual Git object identity and license bytes; retain exact checked source archive for later reuse.
    archive=proof/"minlz-source.tar.gz"
    run(proof,"minlz-archive",[git,"archive","--format=tar.gz","--output",archive,"HEAD"],minsrc,genv)
    req(archive.stat().st_size<256*1024*1024,"unexpected official source archive size")
    write(proof/"licenses/minlz-root/LICENSE",exact(minsrc/"LICENSE"))
    write(proof/"licenses/minlz-crate/LICENSE",exact(minsrc/"crates/minlz/LICENSE"))
    dump(proof/"MINLZ-SOURCE-CUSTODY.json",{"commit":MINLZ_COMMIT,"tree":MINLZ_TREE,
        "archive":pin(exact(archive)),"manifest":pin(exact(minsrc/"crates/minlz/Cargo.toml")),
        "license":minmanifest["package"]["license"],"source_path":str(minsrc)})
    PHASE="exact_bounded_rust_dependency_lock_and_vendor_acquisition"
    crate=work/"codec";(crate/"src").mkdir(parents=True)
    assets=repo/"testdata/typed_ir/treedb_readonly_codec_dict0"
    for name,digest in (("codec.rs",KERNEL_SHA),("main.rs",MAIN_SHA)):
        b=exact(assets/name);req(sha(b)==digest,"different exact held codec source")
        write(crate/"src"/name,b)
    manifest='[package]\nname = "treedb-readonly-dict0-probe"\nversion = "0.1.0"\nedition = "2021"\n[dependencies]\n'
    manifest+='minlz = { package = "minio-minlz", path = "../minlz-source/crates/minlz" }\n'
    manifest+='zstd = { version = "=0.13.3", default-features = false }\n'
    write(crate/"Cargo.toml",manifest.encode())
    network=dict(clean,CARGO_REGISTRIES_CRATES_IO_PROTOCOL="sparse",CARGO_NET_RETRY="0")
    run(proof,"cargo-lock",[cargo,"generate-lockfile"],crate,network,timeout=300)
    lock=exact(crate/"Cargo.lock");parsed=tomllib.loads(lock.decode())
    names={x["name"] for x in parsed["package"]}
    # Exact top-level and bounded known dependency family. New unanticipated names stop before any build.
    allowed={"treedb-readonly-dict0-probe","minio-minlz","zstd","zstd-safe","zstd-sys","cc","pkg-config",
        "libc","jobserver","getrandom","cfg-if","r-efi","wasip2","wit-bindgen","find-msvc-tools","shlex"}
    req(names<=allowed and {"minio-minlz","zstd","zstd-safe","zstd-sys"}<=names,
        "different actual Cargo dependency closure "+str(sorted(names-allowed)))
    req(all(x.get("source","")=="registry+https://github.com/rust-lang/crates.io-index" and len(x["checksum"])==64
        for x in parsed["package"] if x["name"] not in ("treedb-readonly-dict0-probe","minio-minlz")),
        "unexpected nonregistry dependency or unpinned checksum")
    write(proof/"Cargo.lock",lock);write(proof/"Cargo.toml",manifest.encode())
    vendor=proof/"vendor"
    config=run(proof,"cargo-vendor",[cargo,"vendor","--locked","--versioned-dirs",vendor],crate,network,timeout=600)
    req(b"replace-with" in config and b"vendored-sources" in config,"unexpected Cargo vendor config")
    cfg='[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    write(offline/"config.toml",cfg.encode());write(proof/"cargo-offline-config.toml",cfg.encode())
    vendor_before=census(vendor);source_before=census(crate)
    dump(proof/"CARGO-VENDOR-CUSTODY.json",{"packages":parsed["package"],"files":vendor_before})
    registry_dirs={pkg["name"]+"-"+pkg["version"] for pkg in parsed["package"]
        if pkg["name"] not in ("treedb-readonly-dict0-probe","minio-minlz")}
    req({x.name for x in vendor.iterdir()}==registry_dirs and all(x.is_dir() and not x.is_symlink() for x in vendor.iterdir()),
        "different actual vendor root package roster")
    for pkg in parsed["package"]:
        if pkg["name"] in ("treedb-readonly-dict0-probe","minio-minlz"):continue
        d=vendor/(pkg["name"]+"-"+pkg["version"])
        req(d.is_dir(),"missing exact vendored registry package "+pkg["name"])
        checks=json.loads(exact(d/".cargo-checksum.json"))
        actual_files={p.relative_to(d).as_posix() for p in d.rglob("*") if p.is_file()}
        req(actual_files==set(checks["files"])|{".cargo-checksum.json"}
            and checks["package"]==pkg["checksum"] and all(sha(exact(d/name))==digest for name,digest in checks["files"].items()),
            "different actual vendored registry checksums")
    build_env=dict(clean,CARGO_HOME=str(offline),CARGO_NET_OFFLINE="true")
    run_env=dict(build_env,PATH=str(empty));req(not shutil.which("go",path=run_env["PATH"]),"unexpected Go on run PATH")
    metadata=run(proof,"cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],crate,build_env)
    actual=json.loads(metadata)
    locked_packages={(x["name"],x["version"],x.get("source")) for x in parsed["package"]}
    actual_packages={(x["name"],x["version"],x.get("source")) for x in actual["packages"]}
    req(len(locked_packages)==len(parsed["package"]) and len(actual_packages)==len(actual["packages"])
        and locked_packages==actual_packages,"different offline Cargo metadata package identities")
    dump(proof/"CARGO-ACTUAL-LICENSES.json",[{"name":x["name"],"version":x["version"],"source":x["source"],
        "license":x.get("license"),"license_file":x.get("license_file")} for x in actual["packages"]])
    PHASE="actual_offline_go_free_Rust_unit_and_frozen_record_corpus"
    proofs=[]
    for name in ("debug","release"):
        flag=["--release"] if name=="release" else []
        run(proof,name+"-test",[cargo,"test","--offline","--locked",*flag],crate,build_env)
        built=run(proof,name+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flag],crate,build_env)
        exe=target/name/"treedb-readonly-dict0-probe"
        artifact_rows=[json.loads(x) for x in built.splitlines()]
        bins=[r for r in artifact_rows if r.get("reason")=="compiler-artifact" and r.get("executable")==str(exe)]
        req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml")
            and bins[0]["target"]["kind"]==["bin"] and bins[0]["target"]["src_path"]==str(crate/"src/main.rs"),
            "different actual Cargo unique executable artifact")
        dep=target/name/"treedb-readonly-dict0-probe.d"
        dep_raw=exact(dep);write(proof/(name+"-codec-executable.d"),dep_raw)
        # The top-level executable dep-info rule is independent of the Cargo output label.
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1,"different actual executable dep-info target rule")
        inputs=set(rules[0].split(": ",1)[1].split())
        req({str(crate/"src/main.rs"),str(crate/"src/codec.rs")}<=inputs,
            "actual executable lacks both handwritten source dependencies")
        bp=pin(exact(exe))
        out=run(proof,name+"-actual-records",[exe,inp],work,run_env,allow_stderr=False)
        verified=verify_output(out,rows,expected)
        req(pin(exact(exe))==bp and census(vendor)==vendor_before and census(crate)==source_before
            and run(proof,name+"-minlz-clean",[git,"status","--porcelain=v1","--untracked-files=all"],minsrc,genv)==b"",
            "actual build inputs changed")
        dump(proof/(name+"-codec-proof.json"),verified)
        proofs.append({"mode":name,"binary":bp,"cargo_executable_artifact":bins[0],
            "actual_executable_dep_info":pin(dep_raw),"output":pin(out),"verification":verified})
    req(proofs[0]["output"]==proofs[1]["output"],"actual debug/release decoded outputs differ")
    dump(proof/"RESULT.json",{"schema":"original597-actual-dict0-codec-component/v1","status":"PASS","proofs":proofs,
        "selected_codec_ids":[3,5],"dict_id":0,"actual_record_crc_rows":304,"native_execution":False,
        "database_open":False,"full_public_reader":False,"provider_grant":False})
    print("PASS actual dict0: 300 independent value bytes multiset, 4 expanded leaf page checksums, debug/release equal")
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile,zipfile.LargeZipFile) as exc:
        if PROOF is not None:dump(PROOF/"STOP.json",{"phase":PHASE,"reason":str(exc),"native_execution":False})
        print("STOP: "+str(exc),file=sys.stderr);raise SystemExit(1)
