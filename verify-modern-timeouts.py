"""Validate unchanged Go by Example Timeouts and held-out first-event controls."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
SOURCE = "3670d030f98ca1046237c7c7f8b35fca82a0e4278ead38fe35c279eb1191c3ff"
RUST_SHA = "bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
ALT = br'''package main
import ( fm "fmt"; tm "time" )
func main() {
 a := make(chan string, 1)
 go func(){ tm.Sleep(160*tm.Millisecond); a <- "A: \xff\x00" }()
 select {
 case <-tm.After(30*tm.Millisecond): fm.Println("a expired")
 case v := <-a: fm.Println(v)
 }
 b := make(chan string, 1)
 go func(){ tm.Sleep(30*tm.Millisecond); b <- "B: \x00\xff" }()
 select {
 case w := <-b: fm.Println(w)
 case <-tm.After(160*tm.Millisecond): fm.Println("b expired")
 }
}
'''

def sha(data):
    return hashlib.sha256(data).hexdigest()

def invoke(command, cwd, env, limit=10, expect=True):
    p = subprocess.run([str(x) for x in command], cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                       stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=limit, check=False)
    if expect and p.returncode:
        raise ValueError((command[0],p.returncode,p.stdout,p.stderr))
    return p

def scope(code, x, y):
    if code.count(x)!=1:
        raise ValueError("expected one mutation point")
    return code.replace(x,y,1)

def main():
    a = argparse.ArgumentParser(description=__doc__)
    a.add_argument("upstream", type=Path)
    a.add_argument("compiler", type=Path)
    a.add_argument("compiler_sha")
    a.add_argument("out", type=Path)
    q=a.parse_args()
    repo=q.upstream.resolve(strict=True)
    compiler=q.compiler.resolve(strict=True)
    dest=q.out.absolute()
    if os.path.lexists(dest) or sha(compiler.read_bytes())!=q.compiler_sha:
        a.error("new output and exact compiler hash required")
    original=(repo/"examples/timeouts/timeouts.go").read_bytes()
    if sha(original)!=SOURCE:
        a.error("pinned original bytes do not match")
    ge={k:v for k,v in os.environ.items() if k in (
        "PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOCACHEPROG","GOMODCACHE","GOGC","GOMEMLIMIT")}
    ge.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
              GOPROXY="off",GOSUMDB="off",CGO_ENABLED="0",GOOS="linux",GOARCH="amd64",
              GOAMD64="v1",GOMAXPROCS="1",GOTELEMETRY="off")
    go=shutil.which("go",path=ge["PATH"])
    wrapper=shutil.which("rustc",path=ge["PATH"])
    if not go or not wrapper or invoke((go,"version"),repo,ge).stdout.strip()!=b"go version go1.26.3 linux/amd64":
        a.error("stock Linux Go 1.26.3 and native Rust required")
    rust=Path(invoke((wrapper,"--print","sysroot"),repo,ge).stdout.decode().strip())/"bin/rustc"
    if sha(rust.read_bytes())!=RUST_SHA or invoke((rust,"--version"),repo,ge).stdout.split()[1]!=b"1.93.1":
        a.error("native Rust binary mismatch")
    rows=[]
    dest.mkdir()
    tools=dest/"native-tools"
    tools.mkdir()
    for name in ("cc","gcc","as","ld","ar"):
        if tool:=shutil.which(name,path=ge["PATH"]):
            (tools/name).symlink_to(Path(tool).resolve())
    ne={"PATH":str(tools),"HOME":str(dest),"LANG":"C.UTF-8","TZ":"UTC"}
    assert not shutil.which("go",path=ne["PATH"])
    buildenv=dict(ne, **{"LD_LIBRARY_PATH":ge["LD_LIBRARY_PATH"]} if "LD_LIBRARY_PATH" in ge else {})
    pos=[
      ("original","timeouts.go",original,
       (({b"result 1":2.0,b"timeout 1":1.0}),({b"result 2":2.0,b"timeout 2":3.0})),0.05),
      ("renamed-reversed","main.go",ALT,
       (({b"A: \xff\x00":0.160,b"a expired":0.030}),({b"B: \x00\xff":0.030,b"b expired":0.160})),0.01)
    ]
    refusals=[
      ("unbuffered",scope(ALT,b"a := make(chan string, 1)",b"a := make(chan string, 0)"),"1.26.3",""),
      ("foreign-sender",scope(ALT,b'tm.Sleep(160*tm.Millisecond); a <-',b'tm.Sleep(160*tm.Millisecond); c:=make(chan string,1); c <-'),"1.26.3",""),
      ("worker-effect",scope(ALT,b'tm.Sleep(160*tm.Millisecond); a <-',b'tm.Sleep(160*tm.Millisecond); fm.Print(""); a <-'),"1.26.3",""),
      ("observed-timer",scope(ALT,b'case <-tm.After(30*tm.Millisecond): fm.Println("a expired")',b'case stamp:= <-tm.After(30*tm.Millisecond): fm.Println(stamp)'),"1.26.3",""),
      ("extra-default",scope(ALT,b'case v := <-a: fm.Println(v)',b'case v := <-a: fm.Println(v); default: fm.Println("busy")'),"1.26.3",""),
      ("legacy-module",ALT,"1.22",""),
      ("legacy-debug-default",ALT,"1.26.3","godebug asynctimerchan=1\n"),
    ]
    for name, filename, code, proven, fuzz, v, debug in [
        *[(x,y,z,o,f,"1.26.3","") for x,y,z,o,f in pos],
        *[(x,"main.go",z,None,0,v,d) for x,z,v,d in refusals],
    ]:
        case=dest/name
        src=case/"go"
        src.mkdir(parents=True)
        (src/filename).write_bytes(code)
        (src/"go.mod").write_text(f"module example.invalid/timeoutsproof\n\ngo {v}\n{debug}")
        output=case/"generated"
        with tempfile.TemporaryDirectory(dir=case) as td:
            tmp=Path(td)
            eg=dict(ge,TMPDIR=td)
            rn=dict(ne,TMPDIR=td)
            re=dict(buildenv,TMPDIR=td)
            go_app=tmp/"ref"
            invoke((go,"build","-p","1","-buildvcs=false","-ldflags=-s -w","-o",go_app,"."),src,eg,45)
            p=invoke((compiler,"translate","--source",src,"--package",".","--tests","omit",
                       "--postprocess","none","--out",output),src,eg,45,False)
            if proven is None:
                if p.returncode!=2 or p.stdout or os.path.lexists(output):
                    raise ValueError((name,p.returncode,p.stdout,p.stderr))
                why=json.loads(p.stderr)
                detail=why.get("detail","")
                expected=(
                    "modern timer demos require stock Go 1.26.3, module Go >=1.23, no legacy timer default, and empty effective GOFLAGS and GOEXPERIMENT"
                    if name.startswith("legacy") else "bounded channel proof: only stock fmt is admitted")
                assert why.get("code")=="unsupported" and why.get("path")==filename and detail==expected,why
                assert why.get("line") and why.get("column"),why
                (case/"refusal.json").write_bytes(p.stderr)
                rows.append({"case":name,"refusal":why})
                continue
            if p.returncode or p.stderr:
                raise ValueError((name,p.returncode,p.stdout,p.stderr))
            manifest=json.loads((output/"go2rust-manifest.json").read_bytes())
            leaves=manifest["files"]
            assert len(leaves)==1 and leaves[0]["go"]==filename and leaves[0]["sha256"]==sha(code)
            assert (output/leaves[0]["rust"]).read_bytes().count(b"::run_timeout(")==2
            crate=next(o for o in (output/"src/main.rs",output/"src/lib.rs") if o.is_file())
            for label, app, runenv in [("go",go_app,eg),("debug",tmp/"native-debug",rn),("release",tmp/"native-release",rn)]:
                if label!="go":
                    args=("-C","opt-level=2") if label=="release" else ()
                    invoke((rust,"--edition=2021","-Awarnings",*args,crate,"-o",app),output,re,45)
                start=time.monotonic()
                run=invoke((app,),case,runenv)
                elapsed=time.monotonic()-start
                lines=run.stdout.split(b"\n")
                assert len(lines)==3 and not lines[2] and not run.stderr and all(
                    line in allowed for allowed,line in zip(proven,lines)),(name,label,lines)
                lower=sum(allowed[line] for allowed,line in zip(proven,lines))
                assert elapsed>=lower-fuzz,(name,label,elapsed,lower)
                (case/f"{label}.stdout").write_bytes(run.stdout)
                (case/f"{label}.stderr").write_bytes(run.stderr)
                rows.append({"case":name,"runner":label,"stdout_hex":run.stdout.hex(),"elapsed_s":elapsed,"minimum_s":lower})
                if label!="go":
                    legacy=invoke((app,),case,dict(rn,GODEBUG="asynctimerchan=1"),expect=False)
                    assert legacy.returncode==2 and not legacy.stdout and b"unsupported legacy Go timer mode" in legacy.stderr
            if name=="original":
                runtime=output/"src/go_modern_timer.rs"
                tester=tmp/"runtime-tests"
                invoke((rust,"--edition=2021","-Awarnings","--test",runtime,"-o",tester),output,re,45)
                unit=invoke((tester,),case,rn)
                assert b"6 passed; 0 failed" in unit.stdout and b"registered_first_delivery_is_not_overwritten ... ok" in unit.stdout
                (case/"runtime.stdout").write_bytes(unit.stdout)
    (dest/"summary.json").write_text(json.dumps({"pin":PIN,"source_sha256":SOURCE,
        "compiler_sha256":q.compiler_sha,"results":rows},indent=2)+"\n")

if __name__=="__main__":
    if not __debug__:
        raise SystemExit("Python assertions must be enabled")
    main()
