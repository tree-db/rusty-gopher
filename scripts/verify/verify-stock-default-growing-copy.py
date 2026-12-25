#!/usr/bin/env python3
"""Actual stock default Go escaping Copy(nil) growth against the existing
qualified byte-heap algorithm. Separate fresh neutral source witness only;
not the old Go heap oracle flags and no historical application replay."""
import argparse,hashlib,json,os,re,shutil,stat,subprocess,sys,time
from pathlib import Path
FIXTURE="testdata/typed_ir/default_stock_growing_copy"
PINS={"go.mod":"e41cd9fe6b234505fb3cbd244ab9090f4cb6df74df2f1d20114852f6265fa505",
"main.go":"94a57262b9879887744d005172f5336e90ad0e4eb13e6bf63212c6829dd617c7",
"main.rs":"765f6fb9bb1389e6ed9140be73ac354d6f63eb2fa9fb31deb89d40a9a5357fef"}
MEMORY="internal/compiler/runtime/go_memory.rs"
MEMORY_SHA="996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
SOURCES={
"runtime/slice.go":"90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
"runtime/msize.go":"0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd",
"runtime/malloc.go":"67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
"internal/runtime/gc/sizeclasses.go":"7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c",
"internal/runtime/gc/malloc.go":"889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c",
"cmd/compile/internal/ssagen/ssa.go":"d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe",
"cmd/compile/internal/base/flag.go":"796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73"}
LENGTHS=[-1,0,1,2,3,7,8,9,16,31,32,33,63,64,127,128,255,256,257,511,512,513,1024,4097]
PROOF=None
PHASE="initial"
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def req(ok,reason):
    if not ok:raise RuntimeError(reason)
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

def check_transcript(body):
    rows=[x.split() for x in body.decode().splitlines()]
    req(len(rows)==len(LENGTHS)+3,"different actual full Copy observation rows")
    for n,line in zip(LENGTHS,rows):
        req(line[:2]==["nil-copy",str(n)],"different actual nil-copy row")
        if n<=0:req(line==["nil-copy",str(n),"true","0","0"],"different nil/empty append")
        else:
            req(len(line)==10 and line[2]=="false" and int(line[3])==n and int(line[4])>=n and
                line[5:]==["3",str(((n-1)*17+3)%256),"3","99","99"],"different fresh copy value/backing observation")
    for c,line in zip((2,8,257),rows[len(LENGTHS):]):
        req(len(line)==9 and line[:3]==["reuse-or-grow",str(c),"3"] and int(line[3])>=3 and
            line[4:]==["11" if c==2 else "77","77","19","17","77"] and (c==2 or int(line[3])==c),
            "different actual backing growth/reuse value observation")

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser();p.add_argument("--repository",type=Path,required=True);p.add_argument("--evidence",type=Path,required=True);a=p.parse_args()
    repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute() and not proof.exists() and proof.parent.resolve(strict=True)==proof.parent and repo not in proof.parents,"different actual fresh Linux target")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="physical_source_and_default_Go_profile"
    original={name:raw(repo/FIXTURE/name) for name in PINS}
    req(all(sha(original[name])==PINS[name] for name in PINS),"different frozen witness source")
    memory=raw(repo/MEMORY);req(sha(memory)==MEMORY_SHA,"different qualified memory asset")
    g=work/"go";g.mkdir();r=work/"rust";r.mkdir()
    for name in ("go.mod","main.go"):write(g/name,original[name])
    write(r/"main.rs",original["main.rs"]);write(r/"go_memory.rs",memory)
    go=Path(shutil.which("go") or "").resolve(strict=True);raw(go,GO_PIN)
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    launch={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,launch)[0].decode().strip()).resolve(strict=True);raw(rust,RUST_PIN)
    home=work/"home";home.mkdir();tmp=work/"tmp";tmp.mkdir()
    for name in ("go-cache","go-path","module-cache","rust-tools","empty"):(work/name).mkdir()
    go_env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),
        "GOPATH":str(work/"go-path"),"GOMODCACHE":str(work/"module-cache"),"GOCACHE":str(work/"go-cache"),
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOMAXPROCS":"2","GOTELEMETRY":"off","GOEXPERIMENT":"",
        "GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
        "LC_ALL":"C","TZ":"UTC"}
    run(proof,"go-telemetry-off",[go,"telemetry","off"],g,go_env)
    keys=sorted(k for k in go_env if (k.startswith("GO") and k!="GOMAXPROCS") or k=="CGO_ENABLED")+["GOVERSION","GOROOT"]
    env=json.loads(run(proof,"go-effective-env",[go,"env","-json",*keys],g,go_env)[0])
    req(all(env[k]==("go1.26.3" if k=="GOVERSION" else str(go.parent.parent) if k=="GOROOT" else "" if k=="GOENV" else go_env[k]) for k in keys),"different exact default Go profile")
    root=Path(env["GOROOT"]);source_receipts={}
    for name,expected in SOURCES.items():
        body=raw(root/"src"/name);req(sha(body)==expected,"different authenticated stock runtime/compiler source "+name)
        source_receipts[name]=pin(body)
        if name.endswith("sizeclasses.go"):
            m=re.search(rb"var SizeClassToSize = [^{]+\{([0-9, ]+)\}",body)
            req(m is not None,"missing authenticated stock size classes")
            classes=[int(x) for x in m.group(1).decode().split(",") if x.strip()]
            req(classes[0]==0 and all(a<b for a,b in zip(classes,classes[1:])),"different stock class table")
            write(r/"heap_classes.rs",("pub const GO_CLASSES:&[usize]=&["+ ",".join(map(str,classes))+"];\n").encode())
    emit(proof/"AUTHENTICATED-STOCK-SOURCES.json",source_receipts)
    for name in ("cc","gcc","ar","as","ld","ranlib","strip"):
        x=Path(shutil.which(name) or "").resolve(strict=True);req(x.is_file() and os.access(x,os.X_OK),"missing actual Rust linker tool")
        (work/"rust-tools"/name).symlink_to(x)
    rust_env={"PATH":str(work/"rust-tools"),"HOME":str(home),"TMPDIR":str(tmp),"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    launch_env=dict(rust_env,PATH=str(work/"empty"))
    req(shutil.which("go",path=rust_env["PATH"]) is None and shutil.which("go",path=launch_env["PATH"]) is None,"Go on Rust path")
    run(proof,"rust-version",[rust,"--version","--verbose"],work,rust_env)
    freeze(g);freeze(r);g_before=census(g);r_before=census(r)
    emit(proof/"PHYSICAL-SOURCE-CENSUS.json",{"go":g_before,"rust":r_before})
    PHASE="actual_default_Go_escaping_copy_reference"
    native=work/"native";run(proof,"go-build",[go,"build","-trimpath","-buildvcs=false","-mod=readonly","-o",native,"."],g,go_env,timeout=300)
    # This is a new exact stock-default fixture, not any previously run program.
    raw_binary=raw(native);write(proof/"native",raw_binary)
    obj,_=run(proof,"go-copy-objdump",[go,"tool","objdump","-s",r"main\.\(\*Rows\)\.Copy",native],g,go_env)
    req(b"TEXT main.(*Rows).Copy" in obj and b"runtime.growslice" in obj,"actual returning Copy has no observed heap-growth call")
    stdout,stderr=run(proof,"native-run",[native],work,launch_env)
    req(stdout==b"","unexpected default native stdout");check_transcript(stderr)
    PHASE="actual_Go_free_stock_capacity_kernel"
    profiles=[]
    for mode,level in (("debug","0"),("release","3")):
        exe=work/(mode+"-copy");dep=work/(mode+"-copy.d")
        run(proof,mode+"-build",[rust,"--edition=2021","--crate-name","default_growing_copy","-C","opt-level="+level,
            "--emit=link,dep-info="+str(dep),"-o",exe,r/"main.rs"],work,rust_env,timeout=300)
        dep_bytes=raw(dep);rules=[line for line in dep_bytes.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and len(rules[0].split(": ",1)[1].split())==len(r_before)==3 and set(rules[0].split(": ",1)[1].split())=={str(r/name) for name in r_before},"different actual linked stock Rust source")
        write(proof/(mode+"-copy.d"),dep_bytes);binary=raw(exe);write(proof/(mode+"-copy"),binary)
        so,se=run(proof,mode+"-run",[exe],work,launch_env)
        req(so==stdout and se==stderr and raw(exe)==binary and census(g)==g_before and census(r)==r_before,"different actual default Go capacity, alias, or immutable source")
        profiles.append({"mode":mode,"binary":pin(binary),"dependency_rule":pin(dep_bytes),"stderr":pin(se)})
    req(all(raw(repo/FIXTURE/name)==body for name,body in original.items()) and raw(repo/MEMORY)==memory,"original witness or runtime mutated")
    for name in r_before:write(proof/"rust-source"/name,raw(r/name))
    for name in g_before:write(proof/"go-source"/name,raw(g/name))
    emit(proof/"RESULT.json",{"status":"PASS","scope":"actual stock-default escaping Copy spread append fixture only",
        "native":pin(raw_binary),"native_stderr":pin(stderr),"actual_rows":len(LENGTHS)+3,"profiles":profiles,
        "default_Go_flags":True,"heap_profile_override":False,"prior_native_replayed":False,
        "general_default_growth_grant":False})
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e)})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
