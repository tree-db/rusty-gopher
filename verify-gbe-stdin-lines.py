#!/usr/bin/env python3
"""Read-only fixture oracle for pinned Line Filters and closed ScanLines."""
import hashlib
import json
import os
import random
import select
import shutil
import subprocess
import sys
import tempfile
import time
from pathlib import Path

if not __debug__:
    raise SystemExit("verification requires assertions; remove Python -O")

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
SOURCE_BLOB = "abcdf9633a7cb57e575843cebac40382b69e5320"
SOURCE_SHA = "1f8b858817d3bdda938b6b6dc7ef217963d0d0eed9afb7080edb448188998617"
SCAN_SHA = "67ad04ac41a859798cb26e112d52ac15ec2fb11b4948293e20c0f7983d029c0b"
ALIASED = br'''package main
import (b "bufio"; f "fmt"; o "os"; s "strings")
func main() {
    in:=(b.NewScanner)(o.Stdin)
    for (in.Scan)() {
        raw:=(in.Text)()
        f.Println("raw:",raw,(s.ToUpper)(raw),in.Text())
    }
    if e:=in.Err();e!=nil {
        f.Fprintln(o.Stderr,"scan stopped:",e)
        o.Exit(7)
    }
}
'''
PASSTHROUGH = br'''package main
import ("bufio"; "fmt"; "os")
func main() {
    sc:=bufio.NewScanner(os.Stdin)
    for sc.Scan() { fmt.Println(sc.Text()) }
}
'''
DENY = {
    "custom-buffer": PASSTHROUGH.replace(b"for sc.Scan()",b"sc.Buffer(make([]byte,0,16),128); for sc.Scan()"),
    "custom-split": PASSTHROUGH.replace(b"for sc.Scan()",b"sc.Split(bufio.ScanWords); for sc.Scan()"),
    "scanner-copy": PASSTHROUGH.replace(b"for sc.Scan() { fmt.Println(sc.Text()) }",
                                        b"other:=sc; for other.Scan() { fmt.Println(other.Text()) }"),
    "wrong-stream": PASSTHROUGH.replace(b"os.Stdin",b"os.Stderr"),
    "text-outside-scan": PASSTHROUGH.replace(b"for sc.Scan()",b"fmt.Println(sc.Text()); for sc.Scan()"),
    "wrong-error-stream": ALIASED.replace(b"o.Stderr",b"o.Stdout"),
}

def sha(data):
    return hashlib.sha256(data).hexdigest()

def run(args, env, cwd=None, check=True, data=None):
    p=subprocess.run(args,env=env,cwd=cwd,input=data,stdout=subprocess.PIPE,
                     stderr=subprocess.PIPE,timeout=45)
    assert not check or p.returncode==0,(args,p.returncode,p.stdout,p.stderr)
    return p

def records(p):
    return p.returncode,p.stdout,p.stderr

def generate():
    n=64<<10
    boundary=[
        ("max-eof",b"x"*(n-1)),("too-long-eof",b"x"*n),
        ("max-lf",b"x"*(n-1)+b"\n"),("too-long-lf",b"x"*n+b"\n"),
        ("max-crlf",b"x"*(n-2)+b"\r\n"),("too-long-crlf",b"x"*(n-1)+b"\r\n"),
        ("unterminated-cr",b"x"*(n-2)+b"\r"),("too-long-unterminated-cr",b"x"*(n-1)+b"\r"),
        ("earlier-lines",b"first\nlast good\r\n"+b"x"*n+b"\nnever read\n"),
        ("second-max",b"first\n"+b"x"*(n-1)+b"\nthereafter\n"),
        ("buffer-growth",[b"x"*m+b"\n" for m in (4095,4096,4097,8190,8191,8192,8193)]),
    ]
    boundary=[(slug,b"".join(blob) if isinstance(blob,list) else blob) for slug,blob in boundary]
    small=[
        ("empty",b""),("lone-lf",b"\n"),("lone-cr",b"\r"),("blank-crlf",b"\r\n"),
        ("cr-mixed",b"one\r\r\ntwo\rthree\r\n\nend\r"),("ascii-eof",b"last line"),
        ("nul",b"abc\0xyz\n"),("raw",b"\xff\xc0\xfeabc\n\xfa\xed\xa0\x80\r\n"),
        ("unicode","ß õ σ ç ﬃ 𐐨 Ａ\r\nǳ µ þ \uFFFD\n".encode()),
    ]
    rng=random.Random(486203)
    random_cases=[(f"bytes-{i}",rng.randbytes(rng.randrange(1024))) for i in range(20)]
    return small,boundary,random_cases

def live(binary,cwd):
    # Read one completed line while the producer's stdin pipe remains
    # deliberately open. A reader that waits for EOF cannot pass.
    proc=subprocess.Popen((binary,),env={},cwd=cwd,stdin=subprocess.PIPE,
                          stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    try:
        proc.stdin.write(b"fl")
        proc.stdin.flush()
        proc.stdin.write(b"ow\r\n")
        proc.stdin.flush()
        deadline=time.monotonic()+5
        prefix=b""
        while len(prefix)<5:
            ready,_,_=select.select([proc.stdout],[],[],max(0,deadline-time.monotonic()))
            assert ready,"complete line was not emitted while input pipe remained open"
            part=os.read(proc.stdout.fileno(),5-len(prefix))
            assert part,"program closed output before the live line"
            prefix+=part
        assert prefix==b"FLOW\n",prefix
        proc.stdin.write(b"end\r")
        proc.stdin.close()
        proc.stdin=None
        out,err=proc.communicate(timeout=5)
        return proc.returncode,prefix+out,err
    finally:
        if proc.poll() is None:
            proc.kill()
        proc.wait(timeout=5)

def main():
    assert len(sys.argv)==5,"usage: verify-gbe-stdin-lines.py BEFORE AFTER GOBYEXAMPLE ROOT_RECEIPT"
    old,new,upstream=(Path(x).resolve(strict=True) for x in sys.argv[1:4])
    receipt=Path(sys.argv[4]).absolute()
    assert not os.path.lexists(receipt)
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
               GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
               GOMAXPROCS="1",GOTELEMETRY="off")
    if x:=os.environ.get("RG_STDIN_LINES_GOCACHEPROG"):
        env["GOCACHEPROG"]=x
    assert run(("go","version"),env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    goroot=Path(run(("go","env","GOROOT"),env).stdout.decode().strip())
    assert sha((goroot/"src/bufio/scan.go").read_bytes())==SCAN_SHA
    rust=Path(run(("rustc","--print","sysroot"),env).stdout.decode().strip())/"bin"
    assert run((rust/"rustc","--version"),env).stdout.split()[1]==b"1.93.1"
    f=upstream/"examples"/"line-filters"/"line-filters.go"; original=f.read_bytes()
    assert sha(original)==SOURCE_SHA
    assert run(("git","hash-object","--no-filters",f),env).stdout.strip().decode()==SOURCE_BLOB
    if (upstream/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,cwd=upstream).stdout.strip().decode()==PIN
    ledger={"upstream":PIN,"source_sha256":SOURCE_SHA,"source_blob":SOURCE_BLOB,"go_scan_sha256":SCAN_SHA,
            "before_sha256":sha(old.read_bytes()),"after_sha256":sha(new.read_bytes()),"cases":{},"refusals":{}}
    receipt.mkdir()
    small,boundary,random_cases=generate()
    with tempfile.TemporaryDirectory(prefix="rg-gbe-stdin-lines-verify-") as td:
        work=Path(td); tools=work/"bin"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n,path=env["PATH"])).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        native={"PATH":str(tools),"HOME":td,"CARGO_HOME":td+"/cargo","CARGO_INCREMENTAL":"0",
                "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        def emit(compiler,src,out,extra=(),check=True):
            return run((compiler,"translate","--source",src,"--package",".","--tests","omit",
                        "--postprocess","none","--out",out,*extra),env,cwd=src,check=check)
        def refuse(compiler,src,out,name,extra=()):
            p=emit(compiler,src,out,extra,False)
            assert p.returncode==2 and not os.path.lexists(out),(p.returncode,p.stdout,p.stderr)
            diag=json.loads(p.stderr)
            assert diag["code"]=="unsupported" and diag["path"]==name,diag
            return diag
        def setup(case,name,code):
            d=work/case;d.mkdir();src=d/"source";src.mkdir()
            (src/name).write_bytes(code)
            (src/"go.mod").write_text("module example.invalid/stdinlines\n\ngo 1.26.3\n")
            go=d/"reference"
            run(("go","build","-p","1","-buildvcs=false","-o",go,"."),env,cwd=src)
            return d,src,go
        def emitted(root):
            return {str(p.relative_to(root)):sha(p.read_bytes()) for p in root.rglob("*") if p.is_file()}
        for case,name,code,rows in (
            ("original","line-filters.go",original,small+boundary+random_cases),
            ("typed-alias","main.go",ALIASED,small+[boundary[0],boundary[5],boundary[8]]),
            ("scanner-only","main.go",PASSTHROUGH,small+[boundary[0],boundary[8]]),
        ):
            d,src,go=setup(case,name,code)
            oracle={slug:records(run((go,),{},cwd=d,check=False,data=data)) for slug,data in rows}
            if case=="original":
                assert oracle["lone-cr"]==(0,b"\n",b"") and oracle["empty"]==(0,b"",b"")
                assert oracle["max-eof"]==(0,b"X"*((64<<10)-1)+b"\n",b"")
                stderr=b"error: bufio.Scanner: token too long\n"
                assert oracle["too-long-eof"]==(1,b"",stderr)
                assert oracle["earlier-lines"]==(1,b"FIRST\nLAST GOOD\n",stderr)
                assert oracle["too-long-crlf"]==(1,b"",stderr)
                assert live(go,d)==(0,b"FLOW\nEND\n",b"")
                ledger["refusals"]["before"]=refuse(old,src,d/"old",name)
                diag=refuse(new,src,d/"heap",name,("--append-profile","go1.26.3-linux-amd64-v1-heap"))
                assert diag["detail"]=="closed stock stdin ScanLines requires pinned Go1.26.3 Linux amd64-v1 with default append profile",diag
                ledger["refusals"]["explicit-heap"]=diag
            elif case=="scanner-only":
                assert oracle["earlier-lines"]==(0,b"first\nlast good\n",b"")
            else:
                assert oracle["too-long-crlf"]==(7,b"",b"scan stopped: bufio.Scanner: token too long\n")
            generated=d/"rust"; second=d/"again"
            emit(new,src,generated); emit(new,src,second)
            hashes=emitted(generated)
            assert hashes==emitted(second) and "src/go_stdin_lines.rs" in hashes
            assert ("go2rust-string-transforms.json" in hashes)==(case!="scanner-only")
            manifest=json.loads((generated/"go2rust-manifest.json").read_text())["files"]
            assert len(manifest)==1 and manifest[0]["go"]==name and manifest[0]["sha256"]==sha(code)
            shutil.rmtree(src);shutil.rmtree(second);go.unlink()
            for profile in ("debug","release"):
                flags=("--release",) if profile=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*flags),native,cwd=generated)
                bin=generated/"target"/profile/"go2rust-output"
                for slug,data in rows:
                    got=records(run((bin,),{},cwd=d,check=False,data=data))
                    assert got==oracle[slug],(case,profile,slug,got[:1],oracle[slug][:1])
                if case=="original":
                    assert live(bin,d)==(0,b"FLOW\nEND\n",b"")
                shutil.rmtree(generated/"target")
            dest=receipt/case;dest.mkdir();shutil.copytree(generated,dest/"rust")
            ledger["cases"][case]={"count_per_rust_profile":len(rows),"rust":hashes,
                "pipe_live":case=="original","dynamic_rows":{
                  slug:dict(stdin_bytes=len(data),stdin_sha256=sha(data),status=oracle[slug][0],
                    stdout_bytes=len(oracle[slug][1]),stdout_sha256=sha(oracle[slug][1]),
                    stderr_hex=oracle[slug][2].hex()) for slug,data in rows}}
        for case,code in DENY.items():
            d,src,_=setup(case,"main.go",code)
            ledger["refusals"][case]=refuse(new,src,d/"reject","main.go")
    (receipt/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS unchanged Line Filters, both Go-free Rust profiles, raw lines, 64KiB boundaries, live input pipe and atomic refusals.")

if __name__=="__main__":
    main()
