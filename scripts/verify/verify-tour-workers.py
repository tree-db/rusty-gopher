#!/usr/bin/env python3
"""Verify actual native Go and generated Rust processes; do not pin a schedule."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import time

PIN = "ffe01a611a5c8eb0de1bdc92eb6ad48149e3407fbbbd120b73f5d077a82393ca"
HELD = br'''package main
import (f "fmt"; tm "time")
func emit(label string) {
    for n := -2; n < 3; n++ {
        tm.Sleep(10 * tm.Millisecond)
        f.Println(label, n)
    }
}
func main() {
    go emit("left\xff")
    emit("first")
    go emit("right\x00")
    emit("last")
}
'''

def run(args, cwd, env, limit, ok=True):
    p = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=limit)
    if ok and p.returncode:
        raise RuntimeError((args,p.returncode,p.stdout[-1000:],p.stderr[-1000:]))
    return p

def observe(exe, case, env, wd):
    begin = time.monotonic()
    p = run([exe], wd, env, 10)
    elapsed = time.monotonic()-begin
    assert p.stderr == b"" and p.stdout.endswith(b"\n")
    lines = p.stdout[:-1].split(b"\n")
    if case == "tour":
        assert elapsed >= .48 and set(lines) <= {b"hello",b"world"}
        assert lines.count(b"hello") == 5 and 0 <= lines.count(b"world") <= 5
        present = {b"world"} if b"world" in lines else set()
    else:
        assert elapsed >= .09
        names = [b"first", b"last", b"left\xff", b"right\x00"]
        pairs = [line.rsplit(b" ",1) for line in lines]
        assert all(len(p)==2 and p[0] in names for p in pairs)
        expect = [b"-2", b"-1", b"0", b"1", b"2"]
        for name in names:
            obs = [v for k,v in pairs if k == name]
            assert obs == (expect if name in names[:2] else expect[:len(obs)])
        first_end = lines.index(b"first 2")
        assert all(i > first_end for i,(k,_) in enumerate(pairs) if k in (b"last", b"right\x00"))
        present = {k for k,_ in pairs if k in names[2:]}
    return elapsed, p.stdout, present

def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("usage: verify-tour-workers.py GO2RUST PINNED_TOUR_GO NEW_EVIDENCE")
    compiler=Path(sys.argv[1]).resolve(strict=True); src=Path(sys.argv[2]).read_bytes()
    assert hashlib.sha256(src).hexdigest()==PIN
    out=Path(sys.argv[3]).absolute(); assert not os.path.lexists(out); out.mkdir(parents=True)
    env={k:os.environ[k] for k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOMODCACHE","GOCACHEPROG","RUSTUP_TOOLCHAIN","RUSTUP_HOME") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
        GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    wd=Path.cwd()
    assert run(["go","version"],wd,env,8).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(os.fsdecode(run(["rustc","--print","sysroot"],wd,env,8).stdout.strip()))/"bin"
    assert run([rust/"rustc","--version"],wd,env,8).stdout.split()[1]==b"1.93.1"
    rows=[]; refusals={}; observed_workers={}
    with tempfile.TemporaryDirectory(prefix="tour-workers-") as tmp:
        t=Path(tmp); tools=t/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"): (tools/n).symlink_to(rust/n)
        for n in ("cc","gcc","as","ar","ld"): (tools/n).symlink_to(shutil.which(n))
        assert shutil.which("go",path=str(tools)) is None
        nat=dict(PATH=str(tools),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_NET_OFFLINE="true",
                 CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        cases={"tour":src,"held":HELD,"wrong-step":HELD.replace(b"n++",b"n += 2"),"capture":HELD.replace(b'go emit("left\\xff")',b'x := "left"; go func() { emit(x) }()'),
               "wrong-bound":HELD.replace(b"n < 3",b"n <= 3"),"extra-effect":HELD.replace(b"f.Println(label, n)",b"f.Println(label, n); f.Println(label)")}
        assert len(set(cases.values()))==len(cases)
        for k, body in cases.items():
            case=t/k; s=case/"input"; g=case/"rust"; s.mkdir(parents=True)
            (s/"go.mod").write_text("module example.invalid/tourworkers\n\ngo 1.26.3\n")
            (s/"goroutines.go").write_bytes(body); go=case/"reference"
            run(["go","build","-p","1","-buildvcs=false","-o",go,"."],s,env,90)
            proc=run([compiler,"translate","--source",s,"--package",".","--tests","omit","--postprocess","none","--out",g],s,env,90,False)
            if k not in ("tour","held"):
                assert proc.returncode==2 and not os.path.lexists(g)
                diag=json.loads(proc.stderr); assert diag["code"]=="unsupported",diag
                refusals[k]=diag["code"]; continue
            assert proc.returncode==0,proc.stderr
            files=json.loads((g/"go2rust-manifest.json").read_bytes())["files"]
            assert len(files)==1 and files[0]["sha256"]==hashlib.sha256(body).hexdigest()
            leaf=(g/files[0]["rust"]).read_bytes()
            assert leaf.count(b"drop(std::thread::spawn")== (1 if k=="tour" else 2)
            assert b".join()" not in leaf and b"std::thread::sleep" in leaf
            shutil.rmtree(s)
            for mode in ("go","debug","release"):
                if mode=="go": exe=go; e=env
                else:
                    run(["cargo","build","--offline","--locked","--quiet",*(["--release"] if mode=="release" else [])],g,nat,120)
                    exe=g/"target"/mode/"go2rust-output"; e=nat
                present=set()
                for _ in range(4):
                    dur,stdout,seen=observe(exe,k,e,case); present|=seen
                    rows.append({"case":k,"mode":mode,"elapsed_s":round(dur,6),"stdout_hex":stdout.hex()})
                # Record, but never require the scheduler to run a detached worker.
                observed_workers[f"{k}:{mode}"] = sorted(item.hex() for item in present)
            shutil.rmtree(g/"target")
            shutil.copytree(g,out/k/"generated"); (out/k/"original.go.in").write_bytes(body)
    (out/"receipt.json").write_text(json.dumps({"source_sha256":PIN,"compiler_sha256":hashlib.sha256(compiler.read_bytes()).hexdigest(),"observations":rows,"refusals":refusals,"observed_workers":observed_workers},indent=2)+"\n")
if __name__=="__main__": main()
