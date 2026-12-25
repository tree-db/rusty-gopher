#!/usr/bin/env python3
"""Versioned actual same-owned local regular-file positional read component.
Old metadata inventory kernel bytes unchanged; append separate extension
only in this isolated actual Rust build. No native/codec replay or provider grant.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, time, zipfile, zlib
from pathlib import Path

ZIP=(4943159,"13c847bc110695d607cfe4bc1006b31f8faa4e1093cdf78375ca7d650e1a86c4")
INPUTS={
 "value_vlog/value-l0-000001.log":(62650,"2cb8c17b023cb492ea7f1597cfd3495d45f6f46c34517b5fb9cddae65a3bc2f0"),
 "leaf_vlog/value-l255-000001.log":(12049,"fe079df09fa02985315da095f2067d469b9624071ae7478c9dc71e3432230fa4")}
PINS={
 "internal/compiler/runtime/go_native_local_inventory.rs":"f7b22ba1119296fa431b136c628b93dca1662a9cda1411b2e8b6abdd2654b3b6",
 "internal/compiler/runtime/go_memory.rs":"996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79",
 "internal/compiler/runtime/go_native_local_inventory_read.rs":"7ca24a5c9ee6fafff5f4526b14eb94c82fe8d5e823e22458fc80a9255fc043d9",
 "testdata/typed_ir/treedb_readonly_local_inventory_read/main.rs":"162198ed2caf7028e004f3ea055f3dffab50d9d2620b08dea35a8ca8288efff8"}
RUST=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
PHASE="initial";PROOF=None
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def req(ok,msg):
    if not ok:raise ValueError(msg)
def raw(p,expected=None):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical file:"+str(p))
    b=p.read_bytes();req(expected is None or expected==(len(b),sha(b)),"different exact file:"+str(p));return b
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(b)
def emit(p,v):
    write(p,(json.dumps(v,sort_keys=True,indent=2)+"\n").encode())
def run(proof,tag,argv,cwd,env,timeout=300):
    argv=[str(x) for x in argv];emit(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd),"environment":env})
    t=time.monotonic_ns()
    try:r=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,
                         check=False,timeout=timeout)
    except subprocess.TimeoutExpired as e:
        write(proof/(tag+".stdout"),e.stdout or b"");write(proof/(tag+".stderr"),e.stderr or b"")
        emit(proof/(tag+".status.json"),{"timed_out":True,"elapsed_ns":time.monotonic_ns()-t});raise
    write(proof/(tag+".stdout"),r.stdout);write(proof/(tag+".stderr"),r.stderr)
    emit(proof/(tag+".status.json"),{"exit":r.returncode,"stdout":pin(r.stdout),"stderr":pin(r.stderr),
        "elapsed_ns":time.monotonic_ns()-t})
    req(r.returncode==0,"actual failed "+tag)
    return r.stdout,r.stderr

def check_records(data):
    off=0;rows=0
    while off<len(data):
        req(off+20<=len(data),"truncated actual record header")
        n=int.from_bytes(data[off+16:off+20],"little");end=off+20+n
        req(end<=len(data) and n>0 and data[off+4:off+6]==b"\x01\x01",
            "different actual grouped record header/extent")
        req(zlib.crc32(data[off+4:end])==int.from_bytes(data[off:off+4],"little"),
            "different actual physical record checksum")
        off=end;rows+=1
    req(off==len(data),"different exact actual record extent")
    return rows

def fixture(artifact,root,proof):
    with zipfile.ZipFile(io.BytesIO(raw(artifact,ZIP))) as z:
        rows=z.infolist();by={x.filename:x for x in rows}
        req(len(rows)==len(by)==1028,"different actual prior codec ZIP roster")
        for name,p in INPUTS.items():
            entry=by["retained/frozen-readonly-database/"+name]
            req(not entry.is_dir() and stat.S_IFMT(entry.external_attr>>16) in (0,stat.S_IFREG)
                and not entry.flag_bits&1 and entry.file_size==p[0],"different actual retained log member")
            b=z.read(entry);req(p==(len(b),sha(b)),"different actual retained frozen log bytes")
            dest=root/name;write(dest,b);dest.chmod(0o400)
    for path in (root/"value_vlog",root/"leaf_vlog",root):path.chmod(0o500)
    def recheck():
        req({x.relative_to(root).as_posix() for x in root.rglob("*") if x.is_file()}==set(INPUTS)
            and {x.relative_to(root).as_posix() for x in root.rglob("*") if x.is_dir()}=={"value_vlog","leaf_vlog"},
            "different frozen log physical roster")
        return [raw(root/name,p) for name,p in INPUTS.items()]
    b=recheck();req([check_records(x) for x in b]==[300,4],"different actual frozen record count")
    emit(proof/"ACTUAL-FROZEN-LOGS.json",{"members":INPUTS,"record_counts":[300,4],
        "expected_raw_concat":pin(b"".join(b)),"new_native":False,"codec_replay":False})
    return recheck

def main():
    global PHASE,PROOF
    parser=argparse.ArgumentParser()
    for name in ("repository","codec-artifact","evidence"):parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.parent==proof.parent.resolve()
        and not proof.exists() and repo not in proof.parents,"different fresh Linux host")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="authenticate_retained_actual_log_fixture"
    db=proof/"actual-logs";db.mkdir()
    check=fixture(a.codec_artifact,db,proof);expected=b"".join(check())
    PHASE="exact_prior_runtime_plus_separate_versioned_extension"
    body={n:raw(repo/n) for n in PINS}
    req(all(sha(body[n])==v for n,v in PINS.items()),"different exact existing runtime or new extension source")
    base=body["internal/compiler/runtime/go_native_local_inventory.rs"]
    ext=body["internal/compiler/runtime/go_native_local_inventory_read.rs"]
    combined=base+ext
    req(combined[:len(base)]==base and combined[len(base):]==ext,"different actual appended versioned read source")
    src=proof/"actual-build-source";src.mkdir()
    write(src/"go_memory.rs",body["internal/compiler/runtime/go_memory.rs"])
    write(src/"go_native_local_inventory.rs",combined)
    write(src/"main.rs",body["testdata/typed_ir/treedb_readonly_local_inventory_read/main.rs"])
    source_pins={x.name:pin(raw(x)) for x in src.iterdir()}
    emit(proof/"ACTUAL-COMBINED-SOURCE.json",{"original_inventory_bytes":len(base),"original_inventory_sha256":sha(base),
        "extension_bytes":len(ext),"extension_sha256":sha(ext),"combined":pin(combined),
        "actual_build_sources":source_pins,"provider_grant":False,"original_runtime_modified":False})
    PHASE="exact_pinned_Rust_tools_without_go"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    launch={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,launch)[0].decode().strip()).resolve(strict=True)
    raw(rust,RUST)
    tools=work/"tools";tools.mkdir();empty=work/"empty-path";empty.mkdir();home=work/"home";home.mkdir()
    tmp=work/"tmp";tmp.mkdir()
    for n in ("rustc","cc","gcc","ar","as","ld"):
        physical=rust if n=="rustc" else Path(shutil.which(n) or "").resolve(strict=True)
        req(physical.is_file() and os.access(physical,os.X_OK),"missing pinned Rust build tool "+n)
        (tools/n).symlink_to(physical)
    build_env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    run_env=dict(build_env,PATH=str(empty))
    req(not shutil.which("go",path=build_env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),
        "unexpected Go on actual Rust PATH")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,build_env)
    PHASE="actual_positional_read_units_and_all_original_raw_records"
    profiles=[]
    for name in ("debug","release"):
        flags=["-C","opt-level=3"] if name=="release" else ["-C","opt-level=0"]
        tests=work/(name+"-unit")
        run(proof,name+"-unit-build",[rust,"--edition=2021","--test",*flags,src/"main.rs","-o",tests],src,build_env)
        out,_=run(proof,name+"-unit",[tests,"positional_read_tests"],work,run_env)
        req(b"2 passed; 0 failed" in out,"different actual focused Rust read tests")
        exe=work/(name+"-actual-file-probe");dep=proof/(name+"-executable.d")
        run(proof,name+"-build",[rust,"--edition=2021",*flags,src/"main.rs","--emit=dep-info="+str(dep)+",link="+str(exe)],
            src,build_env)
        dep_raw=raw(dep);rules=[l for l in dep_raw.decode().splitlines() if l.startswith(str(exe)+": ")]
        req(len(rules)==1 and {str(src/n) for n in source_pins}<=set(rules[0].split(": ",1)[1].split()),
            "actual executable did not link all exact original+extension source files")
        binary=pin(raw(exe))
        out,err=run(proof,name+"-actual-read",[exe,db],work,run_env)
        req(out==expected and err==b"actual positional reads 608 records 304 bytes 74699\n",
            "different actual same-file original raw bytes or read roster")
        req(pin(raw(exe))==binary and {x.name:pin(raw(x)) for x in src.iterdir()}==source_pins
            and b"".join(check())==expected,
            "different actual original input/build bytes")
        profiles.append({"mode":name,"binary":binary,"dep_info":pin(dep_raw),"output":pin(out),
            "actual_record_header_and_body_reads":608,"actual_records":304,"actual_bytes":len(out),
            "actual_retirement_observed_by_alias":True})
    emit(proof/"RESULT.json",{"schema":"original597-owned-file-positional-read-component/v1","status":"PASS",
        "profiles":profiles,"provider_grant":False,"codec_replay":False,"native_execution":False,"full_reader":False,
        "database_open":False,"prior_inventory_asset_unchanged":True})
    print("PASS actual same-owned File positional reads: 608 reads, 304 original records, 74699 exact raw bytes in each Rust mode")
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"native_execution":False,"codec_replay":False})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
