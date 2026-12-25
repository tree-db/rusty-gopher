#!/usr/bin/env python3
"""Neutral owned-resource runtime qualification: actual Go typed interface
and separately handwritten Rust runtime prototype. No compiler run,
generated Go ABI/interface authority or regeneration success is claimed.
"""
import argparse, hashlib, json, os, shutil, stat, subprocess, sys, time, zipfile
from pathlib import Path

SOURCES={
 "internal/compiler/runtime/go_native_owned_resource_lifecycle.rs":("2a1b3de98e23bd4043a544bb13f6a99c70c244fb5003ac2fb35e7e0b2d695678","runtime"),
 "testdata/typed_ir/neutral_owned_resource/go.mod":("16ac40bcf4b22ef058ddcc5390c0f0173a56b655e2cd88235a49fbf70165c2ca","original_go"),
 "testdata/typed_ir/neutral_owned_resource/roster/roster.go":("89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3","original_go"),
 "testdata/typed_ir/neutral_owned_resource/roster/cursor.go":("3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6","original_go"),
 "testdata/typed_ir/neutral_owned_resource/cmd/probe/main.go":("0282e0ff132f10230e0ba8b5ca2ddf9d7a5c57937fea360652c1781f857a1765","original_go"),
 "testdata/typed_ir/neutral_owned_resource/prototype/main.rs":("3482210369558c7c3612497562ee5e9a4d98a76e8afc79ba091aec846f44b7ff","hand_prototype"),
 "internal/compiler/runtime/go_memory.rs":("996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79","retained_runtime"),
 "internal/compiler/runtime/go_native_local_resource.rs":("47b0e19f3a8ca0276c5713be08cb271084aed383da28060a404a210c55a07ebc","retained_runtime"),
 "internal/compiler/runtime/go_native_readonly_snapshot.rs":("378137f4b0780812167dc20ccd6f0db79b604065f3b61bf88e9299bfb1f9825d","retained_runtime"),
}
FIXTURE="testdata/typed_ir/neutral_owned_resource"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RETAINED_PIN=(1143992,"a65c2934e884b41c67c00231a881b0377454e8dc33ab7ad432a9a817cd5b4b71")
NATIVE_PIN=(1856335,"48d25eb84a97e6114cd2a6104f464be5d82f32e44d25a788351e3b66413d8edb")
RETAINED_MEMBERS={
    "EXACT-SOURCE-OWNERSHIP.json":(3296,"7930bade7df2b315ec791027be0217ae4a0b26e9a194ff3d795ec9e5cdb3c1ec"),
    "native-run.status.json":(275,"4d4774acce076fdcd7f94404c84592b9d4b08c9bb38ce0e1a1ec138964d8e1f6"),
    "go-build.status.json":(276,"5bbdef1c717cf846292d96440b7b6701f14cff3e007eaeebe4edba585fedfea1"),
    "go-effective-env.stdout":(689,"ec8985bc2cfd77d034479bafa64a953783023d1e88966e1aec11049a71ecc10b"),
    "native-run.stderr":(448,"33b35e9b1b680067eb148ccfd6c03815a16fc23417dbf6307ddbdec32019f255"),
    "debug-units.status.json":(275,"3419fefdf108002b041696189bc5a283a1b50402f3552dde044bd113f7ad4c9c"),
    "debug-units.stdout":(447,"f66f45e66bc33d9313a89f256fab13a75b9167257328745bf44c45eb2ab430cf"),
    "debug-unit-build.status.json":(278,"1d5c4fcba96d0034ab638f9ba1c664afa1a6d4cdaa1f3f634d82409155d75717"),
    "debug-unit-build.stderr":(1658,"2ad991b29c6567a81133c289d53124534a93c445585f01a7e7bf0b17fa8b9996"),
    "debug-build.status.json":(278,"3abcec48c2a060662e217fb7463486fef5ba10ede5826fb89879d0fa176ec87c"),
    "debug-build.stderr":(2775,"6336b8561057ff82d0e2e37dbd1651bc7039d2c90f61e00c4cc86f25e1434848"),
}
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
EXPECTED=b"""disabled true true false
nil-owner true true
owners true true true false
first true true 2 17 18
fresh true 17 false
empty-missing true true 0 true true true true false true
cursors true true true false true
view true true 17
copy true 2 8 17 18 true
next true true true 0 true 17
seek true true 19
cursor-miss true false true true true
retired true true true true true true
close-cursor true true true
independent true 29 true
root-identity false
"""
PHASE="initial";PROOF=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p,expected=None):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),
        "different physical exact source/input "+str(p))
    b=p.read_bytes()
    if expected is not None:req((len(b),sha(b))==expected,"different exact physical binary "+str(p))
    return b
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(b)
def emit(p,v):write(p,(json.dumps(v,indent=2,sort_keys=True)+"\n").encode())
def census(root):
    result={}
    for p in sorted(root.rglob("*")):
        req(not p.is_symlink(),"unexpected source symlink")
        if p.is_dir():continue
        result[p.relative_to(root).as_posix()]=pin(raw(p))
    return result
def freeze(root):
    for p in root.rglob("*"):p.chmod(stat.S_IMODE(p.stat().st_mode)&~0o222)
    root.chmod(stat.S_IMODE(root.stat().st_mode)&~0o222)
def run(proof,tag,argv,cwd,env,timeout=180):
    argv=[str(x) for x in argv]
    emit(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd),"environment":env})
    start=time.monotonic_ns()
    try:r=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=timeout)
    except subprocess.TimeoutExpired as exc:
        write(proof/(tag+".stdout"),exc.stdout or b"");write(proof/(tag+".stderr"),exc.stderr or b"")
        emit(proof/(tag+".status.json"),{"timed_out":True});raise
    write(proof/(tag+".stdout"),r.stdout);write(proof/(tag+".stderr"),r.stderr)
    emit(proof/(tag+".status.json"),{"exit":r.returncode,"elapsed_ns":time.monotonic_ns()-start,
        "stdout":pin(r.stdout),"stderr":pin(r.stderr)})
    req(r.returncode==0,"failed actual process "+tag)
    return r.stdout,r.stderr

def main():
    global PHASE,PROOF
    parser=argparse.ArgumentParser()
    parser.add_argument("--repository",type=Path,required=True);parser.add_argument("--evidence",type=Path,required=True)
    parser.add_argument("--retained-native",type=Path,required=True)
    a=parser.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64"
        and proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent and not proof.exists()
        and repo not in proof.parents,"different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="actual_original_neutral_and_hand_runtime_source_custody"
    data={p:raw(repo/p) for p in SOURCES}
    req(all(sha(data[p])==SOURCES[p][0] for p in data),"different exact original/hand/runtime source pins")
    g=work/"go";g.mkdir();r=work/"rust";r.mkdir()
    for p,(digest,role) in SOURCES.items():
        if role=="original_go":
            write(g/p[len(FIXTURE)+1:],data[p])
        elif role=="hand_prototype":
            write(r/"main.rs",data[p])
        else:
            write(r/Path(p).name,data[p])
    go_before=census(g);rust_before=census(r);freeze(g);freeze(r)
    emit(proof/"EXACT-SOURCE-OWNERSHIP.json",{"repo_sources":{p:{"role":role,**pin(data[p])} for p,(_,role) in SOURCES.items()},
        "actual_go_source":go_before,"actual_hand_rust_source":rust_before,
        "compiler_generation":False,"regeneration_claim":False,"hand_source_modified":False})
    write(proof/"EXPECTED-INDEPENDENT.stderr",EXPECTED)
    PHASE="retained_actual_native_and_debug_units_custody"
    raw(a.retained_native,RETAINED_PIN)
    with zipfile.ZipFile(a.retained_native) as z:
        rows=z.infolist();names=[i.filename for i in rows]
        req(len(names)==len(set(names))==45 and all(not i.is_dir() and not i.flag_bits&1
            and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG) and "/" not in i.filename for i in rows),
            "different exact prior proof archive member scope")
        prior={}
        for name,expected in RETAINED_MEMBERS.items():
            b=z.read(name);req((len(b),sha(b))==expected,"different prior raw member "+name)
            prior[name]=b
        for tag in ("go-build","native-run","debug-unit-build","debug-units","debug-build"):
            receipt=json.loads(prior[tag+".status.json"])
            req(receipt["exit"]==(1 if tag=="debug-build" else 0),"different retained process disposition "+tag)
            for suffix in ("stdout","stderr"):
                name=tag+"."+suffix;b=z.read(name)
                req(pin(b)==receipt[suffix],"different retained raw process evidence "+name)
                prior[name]=b
            prior[tag+".request.json"]=z.read(tag+".request.json")
        native=z.read("native-neutral-executable")
        req((len(native),sha(native))==NATIVE_PIN,"different retained actual native binary")
        native_pin=pin(native);del native
        prior["STOP.json"]=z.read("STOP.json")
        req(json.loads(prior["STOP.json"])["reason"]=="failed actual process debug-build" and
            b"Permission denied" in prior["debug-build.stderr"],"different prior actual execution stop")
        req(json.loads(prior["EXACT-SOURCE-OWNERSHIP.json"])==json.loads(raw(proof/"EXACT-SOURCE-OWNERSHIP.json")),
            "retained source and current original/hand/runtime source differ")
        out=prior["native-run.stdout"];err=prior["native-run.stderr"]
        req(out==b"" and err==EXPECTED and len(err.splitlines())==16,"different retained actual native transcript")
        req(b"3 passed; 0 failed" in prior["debug-units.stdout"] and not prior["debug-units.stderr"],
            "different retained actual debug runtime units")
        for name,b in prior.items():write(proof/"retained"/name,b)
    emit(proof/"RETAINED-REFERENCE.json",{"archive":pin(raw(a.retained_native)),"native_binary":native_pin,
        "native_materialized":False,"native_executed":False,"retained_debug_units":3,
        "prior_debug_build_disposition":"actual writable scratch required by rustc",
        "members":{name:pin(b) for name,b in prior.items()}})
    PHASE="actual_pinned_Rust_physical_toolchain"
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    launch={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,launch)[0].decode().strip()).resolve(strict=True)
    raw(rust,RUST_PIN)
    tools=work/"rust-tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    tmp=work/"tmp";tmp.mkdir()
    for n in ("rustc","cc","gcc","ar","as","ld"):
        physical=rust if n=="rustc" else Path(shutil.which(n) or "").resolve(strict=True)
        req(physical.is_file() and os.access(physical,os.X_OK),"missing actual Rust build tool "+n)
        (tools/n).symlink_to(physical)
    rust_env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    run_env=dict(rust_env,PATH=str(empty))
    req(not shutil.which("go",path=rust_env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go on Rust PATH")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,rust_env)
    PHASE="actual_generic_resource_runtime_units_and_neutral_Rust_prototype_debug_release"
    profiles=[]
    for mode in ("debug","release"):
        flags=["-C","opt-level=3"] if mode=="release" else ["-C","opt-level=0"]
        tests=work/(mode+"-units");exe=work/(mode+"-neutral-prototype");dep=proof/(mode+"-executable.d")
        # Rust creates scratch metadata in cwd even with explicit output paths.
        # Keep frozen source read-only; cwd is the isolated writable work root.
        if mode=="release":
            run(proof,mode+"-unit-build",[rust,"--edition=2021","--test",*flags,r/"main.rs","-o",tests],work,rust_env)
            unit_out,unit_err=run(proof,mode+"-units",[tests,"go_native_owned_resource_lifecycle::tests"],work,run_env)
            req(b"3 passed; 0 failed" in unit_out and not unit_err,"different actual focused generic runtime unit tests")
        run(proof,mode+"-build",[rust,"--edition=2021",*flags,r/"main.rs","--emit=dep-info="+str(dep)+",link="+str(exe)],work,rust_env)
        dep_raw=raw(dep);rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and {str(r/n) for n in rust_before}==set(rules[0].split(": ",1)[1].split()),
            "different exact physical standalone Rust linked source roster")
        exe_pin=pin(raw(exe));actual_out,actual_err=run(proof,mode+"-prototype",[exe],work,run_env)
        req(actual_out==out and actual_err==err and pin(raw(exe))==exe_pin and pin(raw(a.retained_native))=={"bytes":RETAINED_PIN[0],"sha256":RETAINED_PIN[1]},
            "different actual Go/Rust neutral transcript or binary bytes")
        write(proof/(mode+"-neutral-prototype"),raw(exe))
        req(census(g)==go_before and census(r)==rust_before and all(raw(repo/p)==data[p] for p in data),
            "different source/hand/runtime ownership after actual prototype")
        profiles.append({"mode":mode,"binary":exe_pin,"actual_links":len(rust_before),"dep":pin(dep_raw),
            "actual_stdout":pin(actual_out),"actual_stderr":pin(actual_err),"actual_runtime_units":3,
            "runtime_unit_evidence":"retained actual debug" if mode=="debug" else "new actual release"})
    emit(proof/"RESULT.json",{"schema":"generic-neutral-owned-resource-runtime-prototype/v1","status":"PASS",
        "actual_native":native_pin,"actual_native_stderr":pin(err),"actual_transcript_lines":16,
        "native_replayed":False,"native_materialized":False,"retained_actual_debug_units":True,
        "profiles":profiles,"same_owner_alias_identity":True,"derived_parent_identity":True,
        "nil_retired_busy_state_distinction":True,"source_error_role_mapping_prototype":True,
        "actual_Go_compiler_generated_Rust":False,"compiler_regeneration_or_ownership_ledger_claim":False,
        "original_TreeDB_execution":False,"original_provider_or_Go_ABI_grant":False})
    print("PASS retained actual neutral native + current Go-free Rust runtime prototype, both modes, all16 observations and 3 actual units/mode")

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"compiler_generation":False,"original_TreeDB_execution":False})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
