#!/usr/bin/env python3
"""Actual direct runtime prototype proof, not generated Rust compiler output."""
import argparse, hashlib, json, os, pathlib, shutil, subprocess, time
P=pathlib.Path
root=P(__file__).resolve().parents[2]
def need(cond, detail):
    if not cond: raise RuntimeError(detail)
def sha(b):return hashlib.sha256(b).hexdigest()
def run(tag, args, cwd, env, timeout=35):
    start=time.monotonic_ns()
    try: r=subprocess.run([str(x) for x in args],cwd=cwd,env=env,capture_output=True,timeout=timeout,check=False)
    except subprocess.TimeoutExpired as err:
        (out/(tag+".stdout")).write_bytes(err.stdout or b"")
        (out/(tag+".stderr")).write_bytes(err.stderr or b"")
        (out/(tag+".status")).write_text("timeout\n")
        raise
    (out/(tag+".stdout")).write_bytes(r.stdout)
    (out/(tag+".stderr")).write_bytes(r.stderr)
    (out/(tag+".status")).write_text(str(r.returncode)+"\n")
    rows[tag]={"exit":r.returncode,"stdout":sha(r.stdout),"stderr":sha(r.stderr),"elapsed_ns":time.monotonic_ns()-start}
    return r
a=argparse.ArgumentParser()
a.add_argument("--go",type=P,required=True);a.add_argument("--rustc",type=P,required=True);a.add_argument("--out",type=P,required=True)
cfg=a.parse_args();out=cfg.out.resolve();out.mkdir(parents=True,exist_ok=False)
go=cfg.go.resolve();rust=cfg.rustc.resolve()
need(go.is_file() and rust.is_file(),"missing toolchain")
rows={}
goenv=os.environ.copy()
goenv.update(GOTOOLCHAIN="local",GOENV="off",GOWORK="off",GOFLAGS="",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOEXPERIMENT="",GODEBUG="",GOFIPS140="off",GOCACHEPROG="",GOMAXPROCS="2",GOTELEMETRY="off",GOPROXY="off",GOSUMDB="off")
tools=out/"tools";tools.mkdir();home=out/"home";home.mkdir()
for name in ("cc","gcc","ld","as","ar","strip","ranlib","nm","objcopy","sh"):
    target=shutil.which(name,path="/usr/bin:/bin")
    if target:(tools/name).symlink_to(target)
need((tools/"cc").exists() and (tools/"ld").exists(),"missing native linker")
rustenv={"PATH":str(tools),"HOME":str(home),"LANG":"C","LC_ALL":"C","TZ":"UTC","RUST_BACKTRACE":"0"}
need(shutil.which("go",path=rustenv["PATH"]) is None,"unexpected Go on Rust PATH")
gv=run("go-version",[go,"version"],root,goenv)
rv=run("rust-version",[rust,"-Vv"],root,rustenv)
need(gv.returncode==0 and gv.stdout==b"go version go1.26.3 linux/amd64\n","different Go profile")
need(rv.returncode==0 and rv.stdout.startswith(b"rustc 1.93.1 ") and b"host: x86_64-unknown-linux-gnu\n" in rv.stdout,"different Rust profile")
base=root/"testdata/typed_ir/neutral_shared_pointer"
runtime=root/"internal/compiler/runtime/go_shared_memory.rs"
channel=root/"internal/compiler/runtime/go_channel_generic.rs"
unit=root/"internal/compiler/runtime/go_shared_memory_test.rs"
witness=base/"prototype/main.rs"
source_paths=[base/"go.mod",base/"main.go", runtime,channel,unit,witness]
sources={}
for path in source_paths:
    need(path.is_file() and not path.is_symlink(),"missing physical source")
    rel=path.relative_to(root).as_posix();b=path.read_bytes();sources[rel]={"sha256":sha(b),"bytes":len(b)}
    dest=out/"source"/rel;dest.parent.mkdir(parents=True,exist_ok=True);dest.write_bytes(b)
native=out/"native"
build=run("native-build",[go,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",native,"."],base,goenv,180)
need(build.returncode==0,"native compile failed")
pure={"PATH":"","HOME":str(home),"LANG":"C","LC_ALL":"C","TZ":"UTC"}
oracle=run("native",[native],base,pure)
need(oracle.returncode==0 and oracle.stdout==b"","native witness failed")
expected=b"true true true true true\ntrue 21 43 21\n9 11 true\n77\n65 65\n65 72\n7 9 true 73\ntrue 73\ntrue true true\n"
need(oracle.stderr==expected,"unexpected native witness")
links={}
for mode,opt in [("debug","0"),("release","3")]:
    for kind, src in [("unit",unit),("witness",witness)]:
        tag=mode+"-"+kind;binary=out/tag;dep=out/(tag+".d")
        args=[rust,"--edition=2021","-C","opt-level="+opt,"-C","linker="+str(tools/"cc"),"--emit=link="+str(binary)+",dep-info="+str(dep),src]
        if kind=="unit": args.insert(1,"--test")
        rr=run(tag+"-build",args,root,rustenv,180)
        need(rr.returncode==0 and binary.is_file() and dep.is_file(),tag+" compile failed")
        d=dep.read_bytes();first=d.decode().splitlines()[0]
        listed=first.split(": ",1)[1].split()
        need(len(listed)==3 and len(set(listed))==3,tag+" duplicate or missing dependency path")
        expected_paths={str(src),str(runtime),str(channel)}
        # rustc may retain unnormalized #[path] components; verify physical paths.
        actual_paths={str(P(item).resolve()) for item in listed}
        need(actual_paths==expected_paths,tag+" dependency roster differs: "+str(actual_paths))
        links[tag]={"dep_sha256":sha(d),"binary_sha256":sha(binary.read_bytes()),"paths":sorted(str(P(x).relative_to(root)) for x in actual_paths)}
        rt=run(tag,[binary]+(["--test-threads=1"] if kind=="unit" else []),root,pure)
        if kind=="unit":need(rt.returncode==0 and b"5 passed; 0 failed" in rt.stdout,tag+" unit test failed")
        else:need((rt.returncode,rt.stdout,rt.stderr)==(oracle.returncode,oracle.stdout,oracle.stderr),tag+" witness parity failed")
for rel,record in sources.items():
    current=(root/rel).read_bytes()
    need((len(current),sha(current))==(record["bytes"],record["sha256"]),"physical source changed during run: "+rel)
(out/"receipt.json").write_text(json.dumps({"scope":"handwritten direct runtime prototype only; no compiler output/Go race/GC claim","sources":sources,"processes":rows,"linked":links},sort_keys=True,indent=2)+"\n")
print("PASS five direct unit tests and actual Go vs Rust debug/release neutral synchronized pointer witness")
