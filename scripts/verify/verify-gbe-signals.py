#!/usr/bin/env python3
"""Compare the unchanged Signals lesson using actual private child signals."""
import hashlib
import json
import os
from pathlib import Path
import selectors
import shutil
import signal
import subprocess
import sys
import tempfile
import time

if not __debug__:
    raise SystemExit("verify-gbe-signals.py requires assertions enabled")
UPSTREAM="0383d41ee84bd75e07cd5603944af1613477f421"
BLOB="f90682ec022bdd8a756e97a8e24b8ced1d92fdb3"
SHA="ae3085f94eda7c2199a167f73628efaf8e3e0b17904abace594103a29008a50b"
FILENAME="signals.go"
CAUSES={signal.SIGINT:b"interrupt signal received\n",signal.SIGTERM:b"terminated signal received\n"}
RAW=br'''package main
import (
    cx "context"
    out "fmt"
    watch "os/signal"
    host "syscall"
)
func main(){
    ticket, stopWatching := watch.NotifyContext(cx.Background(), host.SIGTERM)
    defer stopWatching()
    out.Println("raw\xff ready")
    out.Println("waiting\x00")
    <-ticket.Done()
    out.Println(cx.Cause(ticket))
    out.Println()
    out.Println("done\xff")
}
'''


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def run(cmd,env,wd,check=True):
    return subprocess.run(cmd,env=env,cwd=wd,capture_output=True,check=check,timeout=75)


def refused_cases(src):
    variants={
        "direct-stop":(b"defer stop()", b"stop()"),
        "unsupported-signum":(b"syscall.SIGINT",b"syscall.SIGUSR1"),
        "duplicate-signum":(b"syscall.SIGINT",b"syscall.SIGTERM"),
        "wrong-parent":(b"context.Background()",b"context.TODO()"),
        "nonblocking-observer":(b"<-ctx.Done()",b"_ = ctx.Done()"),
        "escaped-done-channel":(b"<-ctx.Done()",b"ready := ctx.Done()\n\t<-ready"),
        "different-context-cause":(b"context.Cause(ctx)",b"context.Cause(context.Background())"),
        "substituted-err":(b"context.Cause(ctx)",b"ctx.Err()"),
    }
    result={}
    for name,(before,after) in variants.items():
        assert src.count(before)==1, (name,before)
        result[name]=src.replace(before,after)
    return result


def actual_signal(exe,ready,expected_tail,signum,tools,work):
    # Direct one-shot signal to only this child, even if a PID is recycled.
    # Never signal a process group, host service or a PID from input data.
    p=subprocess.Popen((exe,),cwd=work,env={"PATH":str(tools)},stdout=subprocess.PIPE,stderr=subprocess.PIPE,bufsize=0)
    receipt=None
    handle=None
    try:
        handle=os.pidfd_open(p.pid)
        written=bytearray()
        with selectors.DefaultSelector() as sel:
            sel.register(p.stdout,selectors.EVENT_READ)
            end=time.monotonic()+8.0
            while len(written)<len(ready):
                left=end-time.monotonic()
                assert left>0 and sel.select(left), ("child never announced readiness",written)
                reading=os.read(p.stdout.fileno(),4096)
                assert reading,("early exit before signal",written,p.poll())
                written.extend(reading)
                assert ready.startswith(bytes(written)),("incorrect readiness or premature result",written,ready)
            # Avoid treating a fixture printing success immediately after
            # its readiness line as a working signal/context implementation.
            hold=time.monotonic_ns()
            assert not sel.select(0.040) and p.poll() is None, "child did not wait for a real signal"
        elapsed=time.monotonic_ns()-hold
        signal.pidfd_send_signal(handle,signum)
        tail,stderr=p.communicate(timeout=8)
        assert (p.returncode,tail,stderr)==(0,expected_tail,b""),(signum,p.returncode,tail,stderr)
        receipt={"signal":signum.name,"status":p.returncode,"withheld_monotonic_ns":elapsed,
                 "stdout_sha256":digest(bytes(written)+tail),"stderr_sha256":digest(stderr)}
        return bytes(written)+tail,stderr,receipt
    finally:
        if p.poll() is None:
            if handle is None:
                p.kill()
            else:
                try:
                    signal.pidfd_send_signal(handle,signal.SIGKILL)
                except ProcessLookupError:
                    pass
            p.wait(timeout=8)
        if handle is not None:
            os.close(handle)
        p.stdout.close(); p.stderr.close()


def main():
    if len(sys.argv)!=4:
        raise SystemExit("verify-gbe-signals.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE")
    if not hasattr(os,"pidfd_open") or not hasattr(signal,"pidfd_send_signal"):
        raise SystemExit("native signal verification needs Linux pidfd support")
    compiler,repo=(Path(x).resolve(strict=True) for x in sys.argv[1:3])
    out=Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    original=(repo/"examples/signals"/FILENAME).read_bytes()
    assert digest(original)==SHA
    assert hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()==BLOB
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","GOCACHEPROG","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(("go","version"),env,repo).stdout.strip()==b"go version go1.26.3 linux/amd64"
    assert run(("go","version","-m",compiler),env,repo).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    if (repo/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,repo).stdout.strip().decode()==UPSTREAM
    rust=Path(os.fsdecode(run(("rustc","--print","sysroot"),env,repo).stdout.strip()))/"bin"
    rust_version=run((rust/"rustc","-vV"),env,repo).stdout.decode().splitlines()
    assert rust_version[0].split()[1]=="1.93.1" and "host: x86_64-unknown-linux-gnu" in rust_version
    out.mkdir()
    report=dict(upstream=UPSTREAM,source=SHA,blob=BLOB,go="go1.26.3 linux/amd64 v1",rustc=rust_version,
                compiler_sha256=digest(compiler.read_bytes()),observations={},refusals={})
    with tempfile.TemporaryDirectory(prefix="closed-private-signal-context-") as scratch:
        temp=Path(scratch); tools=temp/"tools"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("gcc","cc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        native=dict(PATH=str(tools),HOME=scratch,CARGO_HOME=scratch+"/cargo",CARGO_NET_OFFLINE="true",
                    CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        def stage(label,code):
            d=temp/label; src=d/"go"; src.mkdir(parents=True)
            gen=d/"rust"; ref=d/"reference"
            (src/"go.mod").write_text("module example.invalid/signalcontext\n\ngo 1.26.3\n")
            (src/FILENAME).write_bytes(code)
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            cmd=(compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen)
            return d,src,gen,ref,cmd
        for label,code,ready,first,final,sigs in (
            ("original",original,b"awaiting signal\n",b"\n",b"exiting\n",(signal.SIGINT,signal.SIGTERM)),
            ("raw-single",RAW,b"raw\xff ready\nwaiting\x00\n",b"",b"\ndone\xff\n",(signal.SIGTERM,)),
        ):
            d,src,gen,ref,cmd=stage(label,code)
            run(cmd,env,d)
            entry,=json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert entry["sha256"]==digest(code),entry
            body=(gen/entry["rust"]).read_bytes()
            runtime=(gen/"src/go_signal_context.rs").read_bytes()
            assert b"::subscribe(&["+b",".join(str(n.value).encode()+b"i32" for n in sigs)+b"])" in body
            assert body.index(b"::subscribe(")<body.index(b"::line(")<body.index(b".receive()")<body.index(b".restore()")
            assert b"pthread_sigmask(SIG_BLOCK" in runtime and b"sigwait(&self.mask" in runtime
            assert (gen/"go2rust-signal-context-profile.json").is_file()
            dst=out/label; dst.mkdir(); (dst/"source.go.in").write_bytes(code)
            def audit(exe,mode):
                for sig in sigs:
                    stdout,stderr,rec=actual_signal(exe,ready,first+CAUSES[sig]+final,sig,tools,d)
                    name=f"{mode}-{sig.name.lower()}"
                    (dst/f"{name}.stdout").write_bytes(stdout)
                    (dst/f"{name}.stderr").write_bytes(stderr)
                    report["observations"][f"{label}/{name}"]=rec
            audit(ref,"go")
            shutil.rmtree(src); ref.unlink()
            for mode in ("debug","release"):
                extra=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),native,gen)
                audit(gen/"target"/mode/"go2rust-output",mode)
                shutil.rmtree(gen/"target")
            shutil.copytree(gen,dst/"generated")
        for label,code in refused_cases(original).items():
            d,_,gen,_,cmd=stage(label,code)
            p=run(cmd,env,d,False)
            assert p.returncode==2 and not os.path.lexists(gen),p
            diag=json.loads(p.stderr)
            assert (diag["code"],diag["path"],diag["detail"])==("unsupported",FILENAME,"unsupported import context"),diag
            report["refusals"][label]=diag
            shutil.rmtree(d)
    assert len(report["observations"])==9
    (out/"receipt.json").write_text(json.dumps(report,sort_keys=True,indent=2)+"\n")
    print("PASS: unchanged Signals with actual child SIGINT/SIGTERM, raw singleton control and eight refusals")


if __name__=="__main__":
    main()
