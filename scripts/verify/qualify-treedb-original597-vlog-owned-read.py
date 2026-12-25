#!/usr/bin/env python3
"""Actual original VLog File->record->codec->owned value/expanded leaf composition.
Retain exact prior #965 Rust dependency custody and #970 owned-file evidence;
no network dependency acquisition, Go/native replay or provider registration.
Record-derived canonical pointers are not yet extracted from physical leaves.
"""
import argparse, hashlib, io, json, os, pathlib, shutil, stat, subprocess, sys, tarfile, time, tomllib, zipfile, zlib
from pathlib import Path

CODEC_ZIP=(4943159,"13c847bc110695d607cfe4bc1006b31f8faa4e1093cdf78375ca7d650e1a86c4")
HOST_ZIP=(66538,"257dcf027417eb5012ac13438f63d2b1e4bd936f18c5f448d67d6c8221e95012")
RAW_LOGS={
 "value_vlog/value-l0-000001.log":(62650,"2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0"),
 "leaf_vlog/value-l255-000001.log":(12049,"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4")}
DECODED=(337990,"1fe201ecb93f378efa30d1ce91a102f5afa1df200885e6957988598aa7656035")
RAW_CONCAT=(74699,"c742d498023c6110eafc6226c8397f828d6ebb2ad333cd51ef5a87df74d02570")
SOURCES={
 "internal/compiler/runtime/go_memory.rs":"996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79",
 "internal/compiler/runtime/go_native_local_inventory.rs":"f7b22ba1119296fa431b136c628b93dca1662a9cda1411b2e8b6abdd2654b3b6",
 "internal/compiler/runtime/go_native_local_inventory_read.rs":"7ca24a5c9ee6fafff5f4526b14eb94c82fe8d5e823e22458fc80a9255fc043d9",
 "testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs":"15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527",
 "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs":"aab45b27bb64b904ce8ba6befccfdb2480b983d244d6bb23141a14113152bee1",
 "testdata/typed_ir/treedb_readonly_vlog_owned_read/main.rs":"028f60473cd9614cb82d24a0894293786f64565db075d4605796c4e28577a0fd"}
MINLZ_COMMIT="46b55a4e86b79c6a11a69af23345277524996004"
MINLZ_TREE="b6980d45264f6c9950c6780bcb576e6d26f6fa07"
TOOL={"rustc":(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"),
      "cargo":(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")}
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def pair(b):return len(b),sha(b)
def checkpin(b,p):return pin(b)=={"bytes":p["bytes"],"sha256":p["sha256"]}
def regular(p,expected=None):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical file "+str(p))
    b=p.read_bytes();req(expected is None or pair(b)==expected,"different exact file "+str(p));return b
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(b)
def emit(p,v):write(p,(json.dumps(v,sort_keys=True,indent=2)+"\n").encode())
def rel(name):
    p=pathlib.PurePosixPath(name)
    req(name and p.parts and not p.is_absolute() and p.as_posix()==name and all(x not in ("",".","..") for x in p.parts)
        and "\\" not in name and "\x00" not in name,"unsafe physical relative member "+repr(name))
    return p
def census(root):
    out={}
    for p in sorted(root.rglob("*")):
        req(not p.is_symlink(),"unexpected physical symlink "+str(p))
        if p.is_dir():continue
        out[p.relative_to(root).as_posix()]=pin(regular(p))
    return out
def run(proof,tag,argv,cwd,env,timeout=600):
    argv=[str(x) for x in argv];emit(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd),"environment":env})
    started=time.monotonic_ns()
    try:r=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=timeout)
    except subprocess.TimeoutExpired as exc:
        write(proof/(tag+".stdout"),exc.stdout or b"");write(proof/(tag+".stderr"),exc.stderr or b"")
        emit(proof/(tag+".status.json"),{"timed_out":True,"elapsed_ns":time.monotonic_ns()-started});raise
    write(proof/(tag+".stdout"),r.stdout);write(proof/(tag+".stderr"),r.stderr)
    emit(proof/(tag+".status.json"),{"exit":r.returncode,"stdout":pin(r.stdout),"stderr":pin(r.stderr),
        "elapsed_ns":time.monotonic_ns()-started})
    req(r.returncode==0,"actual failed "+tag);return r.stdout,r.stderr

def archive_rows(z,n):
    entries=z.infolist();rows={r.filename:r for r in entries}
    req(len(entries)==len(rows)==n,"different actual retained archive census")
    return rows
def member(z,rows,name,p=None):
    r=rows[name]
    req(not r.is_dir() and stat.S_IFMT(r.external_attr>>16) in (0,stat.S_IFREG) and not r.flag_bits&1
        and r.file_size<=256*1024*1024,"different retained member "+name)
    b=z.read(r);req(len(b)==r.file_size and (p is None or pair(b)==p),"different retained member bytes "+name);return b
def freeze(root):
    for p in root.rglob("*"):
        req(not p.is_symlink(),"unexpected source symlink")
        p.chmod(stat.S_IMODE(p.lstat().st_mode)&~0o222)
    root.chmod(stat.S_IMODE(root.lstat().st_mode)&~0o222)

def codec_custody(a,proof,work):
    with zipfile.ZipFile(io.BytesIO(regular(a.codec_artifact,CODEC_ZIP))) as z:
        rows=archive_rows(z,1028)
        names=("RESULT.json","MINLZ-SOURCE-CUSTODY.json","CARGO-VENDOR-CUSTODY.json",
               "CARGO-ACTUAL-LICENSES.json","Cargo.toml","Cargo.lock","minlz-git-tree.stdout",
               "debug-actual-records.stdout","release-actual-records.stdout")
        retained={n:member(z,rows,n,DECODED if n.endswith("actual-records.stdout") else None) for n in names}
        for n,b in retained.items():write(proof/"retained-codec"/n,b)
        result=json.loads(retained["RESULT.json"])
        req(result["status"]=="PASS" and result["actual_record_crc_rows"]==304 and result["provider_grant"] is False
            and result["full_public_reader"] is False and result["native_execution"] is False
            and retained["debug-actual-records.stdout"]==retained["release-actual-records.stdout"],
            "different actual prior bounded codec proof")
        root=proof/"actual-logs";root.mkdir()
        for n,p in RAW_LOGS.items():
            b=member(z,rows,"retained/frozen-readonly-database/"+n,p)
            write(root/rel(n),b)
        freeze(root)
        srcdoc=json.loads(retained["MINLZ-SOURCE-CUSTODY.json"])
        req(srcdoc["commit"]==MINLZ_COMMIT and srcdoc["tree"]==MINLZ_TREE and srcdoc["license"]=="Apache-2.0 AND MIT",
            "different actual prior MinIO source identity")
        source_archive=member(z,rows,"minlz-source.tar.gz")
        req(checkpin(source_archive,srcdoc["archive"]),"different exact retained MinIO source archive")
        minsrc=work/"minlz-source";minsrc.mkdir()
        gitrows={}
        for line in retained["minlz-git-tree.stdout"].decode().splitlines():
            mode,typ,oid_name=line.split(" ",2);oid,name=oid_name.split("\t",1)
            req(typ=="blob" and mode in ("100644","100755") and len(oid)==40 and name not in gitrows,
                "different actual prior MinIO tracked regular blob")
            rel(name);gitrows[name]=(mode,oid)
        req(len(gitrows)==164,"different actual prior MinIO source rows")
        seen=set()
        with tarfile.open(fileobj=io.BytesIO(source_archive),mode="r:gz") as t:
            for entry in t:
                name=entry.name.rstrip("/")
                path=minsrc/rel(name)
                if entry.isdir():path.mkdir(parents=True,exist_ok=True);continue
                req(entry.isreg() and name in gitrows and name not in seen and entry.size<=128*1024*1024,
                    "different exact regular MinIO source member")
                data=t.extractfile(entry).read();mode,oid=gitrows[name]
                req(len(data)==entry.size and hashlib.sha1(("blob "+str(len(data))+"\0").encode()+data).hexdigest()==oid
                    and bool(entry.mode&stat.S_IXUSR)==(mode=="100755"),"different exact retained MinIO Git blob")
                write(path,data);path.chmod(int(mode[-3:],8));seen.add(name)
        req(seen==set(gitrows),"different actual retained MinIO Git source roster")
        req(checkpin(regular(minsrc/"crates/minlz/Cargo.toml"),srcdoc["manifest"]),"different MinIO Cargo manifest")
        source_before=census(minsrc);freeze(minsrc)
        vendor_doc=json.loads(retained["CARGO-VENDOR-CUSTODY.json"])
        expected=vendor_doc["files"];vendor=work/"vendor";vendor.mkdir()
        req(len(expected)==916 and {n[len("vendor/"):] for n,r in rows.items() if n.startswith("vendor/") and not r.is_dir()}
            ==set(expected),"different exact retained vendor file roster")
        for n,p in expected.items():
            b=member(z,rows,"vendor/"+n)
            req(checkpin(b,p),"different actual prior vendor member")
            write(vendor/rel(n),b)
        req(census(vendor)==expected,"different actual restored vendor source")
        freeze(vendor)
        lock=retained["Cargo.lock"];lock_doc=tomllib.loads(lock.decode())
        req(lock_doc["package"]==vendor_doc["packages"] and len(lock_doc["package"])==14,
            "different actual retained Cargo lock roster")
        for p in lock_doc["package"]:
            if "source" not in p:continue
            d=vendor/(p["name"]+"-"+p["version"])
            checks=json.loads(regular(d/".cargo-checksum.json"))
            req(checks["package"]==p["checksum"] and {x.relative_to(d).as_posix() for x in d.rglob("*") if x.is_file()}
                ==set(checks["files"])|{".cargo-checksum.json"}
                and all(sha(regular(d/rel(n)))==digest for n,digest in checks["files"].items()),
                "different actual retained crate checksums")
    emit(proof/"ACTUAL-DEPENDENCY-REJOIN.json",{"prior_codec_artifact":{"bytes":CODEC_ZIP[0],"sha256":CODEC_ZIP[1]},
        "source_tree":MINLZ_TREE,"source_commit":MINLZ_COMMIT,"source_files":source_before,"vendor_files":expected,
        "lock":pin(lock),"registry_source_acquisition":False,"new_git_source_acquisition":False})
    return root,minsrc,source_before,vendor,expected,retained

def host_rejoin(a,proof,combined):
    with zipfile.ZipFile(io.BytesIO(regular(a.read_artifact,HOST_ZIP))) as z:
        rows=archive_rows(z,50)
        result=member(z,rows,"RESULT.json");source=member(z,rows,"ACTUAL-COMBINED-SOURCE.json")
        d=json.loads(result);s=json.loads(source)
        req(d["status"]=="PASS" and d["provider_grant"] is False and d["native_execution"] is False
            and d["codec_replay"] is False and d["prior_inventory_asset_unchanged"] is True
            and checkpin(combined,s["combined"]) and len(d["profiles"])==2
            and all(x["actual_records"]==304 and x["actual_record_header_and_body_reads"]==608
                and x["output"]=={"bytes":RAW_CONCAT[0],"sha256":RAW_CONCAT[1]} for x in d["profiles"]),
            "different actual prior same-owned File read/asset evidence")
        for mode in ("debug","release"):
            member(z,rows,mode+"-actual-read.stdout",RAW_CONCAT)
    write(proof/"retained-host/RESULT.json",result);write(proof/"retained-host/ACTUAL-COMBINED-SOURCE.json",source)

def input_and_expected(root,retained,proof):
    source=[];pointer_lines=["ORIGINAL597_RECORD_DERIVED_POINTERS_V1\t304"]
    for kind,name,p in zip(("value","leaf"),RAW_LOGS,RAW_LOGS.values()):
        data=regular(root/name,p);off=0;count=0
        while off<len(data):
            req(off+20<=len(data),"truncated physical record")
            n=int.from_bytes(data[off+16:off+20],"little");end=off+20+n
            req(n>0 and end<=len(data) and data[off+4:off+6]==b"\x01\x01"
                and zlib.crc32(data[off+4:end])==int.from_bytes(data[off:off+4],"little"),
                "different exact original grouped record/CRC")
            body=data[off+20:end];req(len(body)>=28 and body[0]==body[2]==1,"different original group k/header")
            tag=body[3];raw_len=int.from_bytes(body[24:28],"little")
            req(tag==(3 if kind=="value" else 5) and body[4:12]==bytes(8),"different original dict0 codec")
            hint=16+n;req(hint<=0x007fffff,"different actual grouped pointer hint bound")
            fid=0x80000001 if kind=="value" else 0xff800001
            length=0x40000000|hint
            source.append((kind,off,tag,raw_len))
            pointer_lines.append(f"{kind}\t{off}\t{fid}\t{length}")
            off=end;count+=1
        req(count==(300 if kind=="value" else 4),"different exact physical record census")
    inp=proof/"record-derived-pointers.tsv";write(inp,("\n".join(pointer_lines)+"\n").encode())
    # Expected decoded values from the independently qualified actual prior
    # raw decoder. This is only post-run evidence, never a runtime argument.
    decoded=[]
    for line in retained["debug-actual-records.stdout"].splitlines():
        k,off,tag,n,raw=line.split(b"\t");data=bytes.fromhex(raw.decode())
        req(len(data)==int(n),"different prior raw output extent")
        decoded.append((k.decode(),int(off),int(tag),int(n),data))
    req([r[:4] for r in decoded]==source,"different prior decoded/physical record joins")
    expected=[];leaves=[]
    for kind,off,tag,n,data in decoded:
        if kind=="leaf":
            if data[:8]==b"\x8aLFPG\x01\x91\x3c":
                pref=int.from_bytes(data[8:10],"little");suff=int.from_bytes(data[10:12],"little")
                req(pref>=16 and pref+suff<=4096 and 12+pref+suff==len(data),"different prior compact leaf shape")
                data=data[12:12+pref]+bytes(4096-pref-suff)+data[12+pref:]
            req(len(data)==4096 and zlib.crc32(data[:8]+bytes(4)+data[12:])==int.from_bytes(data[8:12],"little")
                and int.from_bytes(data[12:14],"little")&0x3f==4,"different exact expanded original leaf CRC/type")
            leaves.append({"offset":off,"page":pin(data),"crc":int.from_bytes(data[8:12],"little")})
        expected.append((kind,off,data))
    transcript=b"".join(f"{verify}\t{kind}\t{off}\t".encode()+data.hex().encode()+b"\n"
        for verify in (1,0) for kind,off,data in expected)
    emit(proof/"ACTUAL-RECORD-POINTER-ORACLE.json",{"pointer_input":pin(regular(inp)),
        "physical_record_derived_pointer_count":304,"stored_leaf_pointer_inputs":False,
        "expected_output":pin(transcript),"actual_prior_decoder":pin(retained["debug-actual-records.stdout"]),
        "leafs":leaves,"native_execution":False})
    return inp,transcript

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser()
    for n in ("repository","codec-artifact","read-artifact","evidence"):p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.parent==proof.parent.resolve()
        and not proof.exists() and repo not in proof.parents,"different fresh pinned Linux profile")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="exact_retained_codec_dependency_and_raw_record_custody"
    root,minsrc,min_before,vendor,vendor_before,retained=codec_custody(a,proof,work)
    PHASE="exact_prior_host_source_and_source_bound_composition"
    data={name:regular(repo/name) for name in SOURCES}
    req(all(sha(data[n])==p for n,p in SOURCES.items()),"different exact qualified/new source")
    combined=data["internal/compiler/runtime/go_native_local_inventory.rs"]+data["internal/compiler/runtime/go_native_local_inventory_read.rs"]
    host_rejoin(a,proof,combined)
    inp,expected=input_and_expected(root,retained,proof)
    crate=work/"vlog-probe";src=crate/"src";src.mkdir(parents=True)
    write(src/"go_memory.rs",data["internal/compiler/runtime/go_memory.rs"])
    write(src/"go_native_local_inventory.rs",combined)
    write(src/"codec.rs",data["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"])
    write(src/"vlog_read.rs",data["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"])
    write(src/"main.rs",data["testdata/typed_ir/treedb_readonly_vlog_owned_read/main.rs"])
    # Keep prior exact dependency package/lock identities. Only the local bin
    # target name changes, not the crate's package identity or dependencies.
    manifest=retained["Cargo.toml"].replace(b"[dependencies]\n",b"autobins = false\n[dependencies]\n",1)+b'\n[[bin]]\nname = "treedb-readonly-vlog-owned-probe"\npath = "src/main.rs"\n'
    write(crate/"Cargo.toml",manifest);write(crate/"Cargo.lock",retained["Cargo.lock"])
    crate_before=census(crate)
    emit(proof/"ACTUAL-COMPOSITION-SOURCE.json",{"source_paths":SOURCES,"combined":pin(combined),
        "actual_build_sources":crate_before,"prior_dependency_lock":pin(retained["Cargo.lock"]),"provider_grant":False})
    PHASE="pinned_go_free_Rust_offline_only"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    cargo=Path(run(proof,"cargo-path",[rustup,"which","cargo"],work,base)[0].decode().strip()).resolve(strict=True)
    regular(rust,TOOL["rustc"]);regular(cargo,TOOL["cargo"])
    tools=work/"tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    cargo_home=work/"offline-cargo";cargo_home.mkdir();tmp=work/"tmp";tmp.mkdir();target=work/"target"
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        ex=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        ex=ex.resolve(strict=True);req(ex.is_file() and os.access(ex,os.X_OK),"missing pinned build tool")
        (tools/name).symlink_to(ex)
    config='[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    write(cargo_home/"config.toml",config.encode());write(proof/"CARGO-OFFLINE-CONFIG.toml",config.encode())
    env={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rust),"TMPDIR":str(tmp),
        "LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true"}
    run_env=dict(env,PATH=str(empty))
    req(not shutil.which("go",path=env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    metadata=run(proof,"cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],crate,env)[0]
    packages=json.loads(metadata)["packages"];prior=json.loads(retained["CARGO-ACTUAL-LICENSES.json"])
    key=lambda x:(x["name"],x["version"],x["source"],x["license"])
    req(len(packages)==len(prior)==14 and {key(x) for x in packages}=={key(x) for x in prior},
        "different exact prior offline Cargo dependency/license identity")
    PHASE="actual_composed_source_owned_Rust_debug_release_and_all_original_records_both_checksum_modes"
    results=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        t,_=run(proof,mode+"-composed-tests",[cargo,"test","--offline","--locked",*flags,"grouped_read_tests"],crate,env)
        req(b"5 passed; 0 failed" in t,"different actual focused composition test results")
        out,_=run(proof,mode+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env)
        exe=target/mode/"treedb-readonly-vlog-owned-probe"
        arts=[json.loads(line) for line in out.splitlines()]
        bins=[x for x in arts if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
        req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml")
            and bins[0]["target"]["src_path"]==str(src/"main.rs"),"different actual composed executable artifact")
        dep=target/mode/"treedb-readonly-vlog-owned-probe.d";dep_raw=regular(dep);write(proof/(mode+"-executable.d"),dep_raw)
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and {str(src/n) for n in ("go_memory.rs","go_native_local_inventory.rs","codec.rs","vlog_read.rs","main.rs")}
            <=set(rules[0].split(": ",1)[1].split()),"actual executable missing exact composition source files")
        binary=pin(regular(exe))
        out,err=run(proof,mode+"-actual-owned-vlog-read",[exe,root,inp],work,run_env)
        req(out==expected and err==b"actual local VLog owned reads 608 records across checksum true/false\n",
            "actual composed owned read differs from retained decoded value/expanded leaf oracle")
        req(census(crate)==crate_before and census(minsrc)==min_before and census(vendor)==vendor_before
            and pin(regular(exe))==binary and pair(b"".join(regular(root/n,p) for n,p in RAW_LOGS.items()))==RAW_CONCAT,
            "different actual composed source/input/dependency custody")
        results.append({"mode":mode,"binary":binary,"actual_executable_dep_info":pin(dep_raw),
            "actual_owned_read_output":pin(out),"actual_record_reads":608,"actual_checksum_settings":[True,False]})
    emit(proof/"RESULT.json",{"schema":"original597-actual-vlog-owned-read-composition/v1","status":"PASS",
        "profiles":results,"full_value_and_expanded_leaf_oracle_exact":True,"physical_record_derived_pointer_count":304,
        "stored_leaf_pointer_inputs":False,"full_public_reader":False,"database_open":False,"provider_grant":False,
        "native_execution":False,"new_dependency_acquisition":False})
    print("PASS actual composed owned VLog: 304 records × both checksum flags, retained raw values and reconstructed leaf pages exact in both Rust profiles")
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile,tarfile.TarError) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"native_execution":False})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
