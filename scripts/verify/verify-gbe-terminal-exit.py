#!/usr/bin/env python3
"""Pinned, bounded native proof for stock terminal os.Exit."""
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("verification requires assertions; remove Python -O")

PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
SOURCE_SHA = "e93cde4d0349043940e38a55b57cddfc0d60373586934ae9e6e7baf71c009d2a"
SOURCE_BLOB = "578e553e709c28aaafd13ca2295d2afb410dfae2"
LIVE = br'''package main
import ( f "fmt"; proc "os" )
func main() {
    defer (f.Println)("never", 13, false)
    (f.Println)("before", "raw\xff", "second")
    defer (f.Println)("also never")
    (proc.Exit)(73)
}
'''
DENY = {
    "eager-defer": (br'''package main
import ("fmt"; "os")
func main() {
    defer fmt.Println(func() string { fmt.Println("argument ran"); return "should not run" }())
    os.Exit(7)
}
''', (7,b"argument ran\n",b"")),
    "conditional-terminal": (br'''package main
import ("fmt"; "os")
func main() {
    defer fmt.Println("nonterminal defer did run")
    if false { os.Exit(7) }
}
''', (0,b"nonterminal defer did run\n",b"")),
    "dynamic-status": (br'''package main
import ("fmt"; "os")
func main() {
    defer fmt.Println("no deferred output")
    code:=7
    os.Exit(code)
}
''', (7,b"",b"")),
}

def sha(data):
    return hashlib.sha256(data).hexdigest()

def run(args, env, cwd=None, check=True):
    p = subprocess.run(args, env=env, cwd=cwd, stdout=subprocess.PIPE,
                       stderr=subprocess.PIPE, timeout=45)
    assert not check or p.returncode == 0, (args,p.returncode,p.stdout,p.stderr)
    return p

def record(p):
    return p.returncode,p.stdout,p.stderr

def struct(row):
    return dict(status=row[0],stdout=row[1].hex(),stderr=row[2].hex())

def main():
    assert len(sys.argv)==5, "usage: verify-gbe-terminal-exit.py BEFORE AFTER GOBYEXAMPLE ROOT_RECEIPT"
    old,new,upstream=(Path(x).resolve(strict=True) for x in sys.argv[1:4])
    receipt=Path(sys.argv[4]).absolute()
    assert not os.path.lexists(receipt)
    toolsenv={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    toolsenv.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
                    GOPROXY="off",GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
                    CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    if x:=os.environ.get("RG_TERMINAL_EXIT_GOCACHEPROG"):
        toolsenv["GOCACHEPROG"]=x
    assert run(("go","version"),toolsenv).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(run(("rustc","--print","sysroot"),toolsenv).stdout.decode().strip())/"bin"
    assert run((rust/"rustc","--version"),toolsenv).stdout.split()[1]==b"1.93.1"
    f=upstream/"examples"/"exit"/"exit.go"
    original=f.read_bytes()
    assert sha(original)==SOURCE_SHA
    assert run(("git","hash-object","--no-filters",f),toolsenv).stdout.strip().decode()==SOURCE_BLOB
    if (upstream/".git").exists():
        assert run(("git","rev-parse","HEAD"),toolsenv,cwd=upstream).stdout.strip().decode()==PIN
    ledger={"upstream":PIN,"source_sha256":SOURCE_SHA,"source_blob":SOURCE_BLOB,
            "before_sha256":sha(old.read_bytes()),"after_sha256":sha(new.read_bytes()),
            "cases":{},"refusals":{}}
    receipt.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-gbe-exit-verify-") as td:
        work=Path(td);tools=work/"bin";tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n,path=toolsenv["PATH"])).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        nativeenv={"PATH":str(tools),"HOME":td,"CARGO_HOME":td+"/cargo","CARGO_INCREMENTAL":"0",
                   "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        def emit(compiler,src,out,extra=(),check=True):
            return run((compiler,"translate","--source",src,"--package",".","--tests","omit",
                        "--postprocess","none","--out",out,*extra),toolsenv,cwd=src,check=check)
        def refuse(compiler,src,out,name,extra=()):
            p=emit(compiler,src,out,extra,False)
            assert p.returncode==2 and not os.path.lexists(out),(p.returncode,p.stdout,p.stderr)
            d=json.loads(p.stderr)
            assert d["code"]=="unsupported" and d["path"]==name,d
            return d
        def source(case,name,code):
            d=work/case;d.mkdir();src=d/"source";src.mkdir()
            (src/name).write_bytes(code)
            (src/"go.mod").write_text("module example.invalid/terminalexit\n\ngo 1.26.3\n")
            return d,src
        def emitted(root):
            return {str(p.relative_to(root)):sha(p.read_bytes()) for p in root.rglob("*") if p.is_file()}
        for case,name,code,expected in (
            ("original","exit.go",original,(3,b"",b"")),
            ("visible-before-exit","main.go",LIVE,(73,b"before raw\xff second\n",b"")),
        ):
            d,src=source(case,name,code)
            go=d/"reference"
            run(("go","build","-p","1","-buildvcs=false","-o",go,"."),toolsenv,cwd=src)
            assert record(run((go,),{},cwd=d,check=False))==expected
            if case=="original":
                ledger["refusals"]["before"]=refuse(old,src,d/"old",name)
                diag=refuse(new,src,d/"profile",name,("--append-profile","go1.26.3-linux-amd64-v1-heap"))
                assert (diag["line"],diag["column"],diag["detail"])==(
                    18,2,"closed terminal os.Exit requires pinned Go1.26.3 Linux amd64-v1 with default append profile"
                ),diag
                ledger["refusals"]["explicit-heap"]=diag
            generated=d/"rust";second=d/"again"
            emit(new,src,generated);emit(new,src,second)
            hashes=emitted(generated)
            assert hashes==emitted(second)
            entries=json.loads((generated/"go2rust-manifest.json").read_text())["files"]
            assert len(entries)==1 and entries[0]["go"]==name and entries[0]["sha256"]==sha(code)
            body=(generated/"src"/"ported"/(Path(name).stem+".rs")).read_text()
            assert f"std::process::exit({expected[0]});" in body
            assert "go_native_flag" not in body and "also never" not in body
            shutil.rmtree(src);shutil.rmtree(second);go.unlink()
            for profile in ("debug","release"):
                x=("--release",) if profile=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*x),nativeenv,cwd=generated)
                got=record(run((generated/"target"/profile/"go2rust-output",),{},cwd=d,check=False))
                assert got==expected,(case,profile,got,expected)
                shutil.rmtree(generated/"target")
            dest=receipt/case;dest.mkdir()
            shutil.copytree(generated,dest/"rust")
            ledger["cases"][case]={"go_and_both_rust_profiles":struct(expected),"rust":hashes}
        for case,(code,expected) in DENY.items():
            d,src=source(case,"main.go",code);go=d/"reference"
            run(("go","build","-p","1","-buildvcs=false","-o",go,"."),toolsenv,cwd=src)
            assert record(run((go,),{},cwd=d,check=False))==expected
            ledger["refusals"][case]={"go":struct(expected),"diagnostic":refuse(new,src,d/"reject","main.go")}
    (receipt/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS unchanged Exit and raw visible prefix in Go/Rust debug/release; actual Go eager-defer and atomic refusal controls.")

if __name__=="__main__":
    main()
