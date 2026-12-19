#!/usr/bin/env python3
"""Bounded native replay of the original Go by Example Panic command."""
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
SOURCE_SHA = "776fafea232f80b6dd876725afc2f7febe395e928b4bb8985e9c91a91a4cb156"
SOURCE_BLOB = "f1e750148737f1de79dc5780214be6da9813e863"
MARKER = b"// closed terminal builtin string panic"
PROFILE_DIAG = "closed terminal builtin string panic requires pinned Go1.26.3 Linux amd64-v1 with default append profile"
RAW = br'''package main
import ( p "\x66mt"; "os"; paths `path/filepath` )
func main() {
    (p.Println)("prefix", "raw\x80")
    (panic)("bits\x00\xff\n" + "end\n")
    p.Println("DEAD_SUFFIX_VISIBLE")
    _, _ = os.Create(paths.Join(os.TempDir(), "must-not-create"))
}
'''
EMPTY = b'package main\nfunc main(){ panic("") }\n'
FALLBACKS = {
    "conditional-file": br'''package main
import "os"
func main() {
    if false { panic("not unconditional") }
    _, _ = os.Create("must-not-run")
}
''',
    "shadowed-file": br'''package main
import "os"
func main() {
    panic := func(s string){ _ = s }
    panic("not the builtin")
    _, _ = os.Create("must-not-run")
}
''',
    "initialization-file": br'''package main
import "os"
func init() { _, _ = os.Create("must-not-run") }
func main() { panic("not a closed main") }
''',
    "defer": br'''package main
import "fmt"
func main() { defer fmt.Println("cleanup"); panic("not outside cleanup") }
''',
    "goroutine": br'''package main
func main() { go func(){}(); panic("not in a closed graph") }
''',
    "typed-nonstring": br'''package main
func main() { panic(7) }
''',
    "recover": br'''package main
func main() { defer func(){ _ = recover() }(); panic("caught") }
''',
    "return-before-panic": br'''package main
func main() { return; panic("not reached") }
''',
}
INVALID_DEAD = br'''package main
import "os"
func main() { panic("typed before pruning"); _, _ = os.Create(7) }
'''

def sha(data):
    return hashlib.sha256(data).hexdigest()

def run(args, env, cwd=None, check=True):
    p = subprocess.run(args, env=env, cwd=cwd, stdout=subprocess.PIPE,
                       stderr=subprocess.PIPE, timeout=60)
    assert not check or p.returncode == 0, (args,p.returncode,p.stdout,p.stderr)
    return p

def row(p):
    return p.returncode, p.stdout, p.stderr

def json_row(value):
    return dict(status=value[0], stdout=value[1].hex(), stderr=value[2].hex())

def emitted(out):
    return {str(p.relative_to(out)):sha(p.read_bytes()) for p in out.rglob("*") if p.is_file()}

def marker(out):
    return any(MARKER in f.read_bytes() for f in out.rglob("*.rs"))

def main():
    assert len(sys.argv)==5, "usage: verify-gbe-terminal-panic.py OLD NEW PINNED_GOBYEXAMPLE FRESH_RECEIPT"
    old, new, upstream = (Path(x).resolve(strict=True) for x in sys.argv[1:4])
    receipt = Path(sys.argv[4]).absolute()
    assert not os.path.lexists(receipt) and sha(old.read_bytes())!=sha(new.read_bytes())
    env = {k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
               GOPROXY="off",GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
               CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    if c := os.environ.get("RG_TERMINAL_PANIC_GOCACHEPROG"):
        env["GOCACHEPROG"] = c
    assert run(("go","version"),env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    for compiler in (old,new):
        assert run(("go","version","-m",compiler),env).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    rust = Path(run(("rustc","--print","sysroot"),env).stdout.decode().strip()) / "bin"
    assert run((rust/"rustc","--version"),env).stdout.split()[1]==b"1.93.1"
    original = (upstream/"examples/panic/panic.go").read_bytes()
    blob = hashlib.sha1(b"blob "+str(len(original)).encode()+b"\0"+original).hexdigest()
    assert sha(original)==SOURCE_SHA and blob==SOURCE_BLOB
    if (upstream/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,cwd=upstream).stdout.strip().decode()==PIN
    receipt.mkdir()
    ledger = {"upstream":PIN,"source_blob":SOURCE_BLOB,"source_sha256":SOURCE_SHA,
              "before_sha256":sha(old.read_bytes()),"after_sha256":sha(new.read_bytes()),
              "oracle":"Linux x86_64 GNU, GOTRACEBACK=none, writable captured stdout/stderr",
              "cases":{},"excluded":{}}
    with tempfile.TemporaryDirectory(prefix="rg-gbe-panic-verify-") as td:
        w = Path(td)
        tools = w/"tools"; tools.mkdir()
        for name in ("cargo","rustc","rustdoc"):
            (tools/name).symlink_to((rust/name).resolve(strict=True))
        for name in ("cc","gcc","as","ar","ld"):
            (tools/name).symlink_to(Path(shutil.which(name,path=env["PATH"])).resolve(strict=True))
        assert shutil.which("go",path=str(tools)) is None
        re = {"PATH":str(tools),"HOME":td,"CARGO_HOME":td+"/cargo","CARGO_INCREMENTAL":"0",
              "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}

        def new_source(case,name,data):
            d = w/case
            d.mkdir()
            source = d/"source"; source.mkdir()
            (source/name).write_bytes(data)
            (source/"go.mod").write_text("module example.invalid/terminalpanic\n\ngo 1.26.3\n")
            return d,source

        def emit(compiler,src,out,extra=(),check=True):
            return run((compiler,"translate","--source",src,"--package",".","--tests","omit",
                        "--postprocess","none","--out",out,*extra),env,cwd=src,check=check)

        def bounded_run(bin,d,label):
            work = d/("run-"+label); work.mkdir(mode=0o700)
            tmp = work/"tmp"; tmp.mkdir(mode=0o700)
            result = row(run((bin,),{"GOTRACEBACK":"none","TMPDIR":str(tmp)},cwd=work,check=False))
            assert {str(p.relative_to(work)) for p in work.rglob("*")}=={"tmp"}, (label,result)
            assert not tmp.is_symlink() and tmp.is_dir()
            return result

        cases = (
            ("original","panic.go",original,(2,b"",b"panic: a problem\n")),
            ("raw-prefix-suffix","main.go",RAW,(2,b"prefix raw\x80\n",b"panic: bits\x00\xff\n\tend\n\t\n")),
            ("empty","main.go",EMPTY,(2,b"",b"panic: \n")),
        )
        for case,name,source,expected in cases:
            d,src = new_source(case,name,source)
            ref = d/"go-oracle"
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,cwd=src)
            go = bounded_run(ref,d,"go")
            assert go==expected,(case,go,expected)
            if case=="original":
                r = emit(old,src,d/"old",check=False)
                assert (r.returncode==2 and not os.path.lexists(d/"old")) or (r.returncode==0 and not marker(d/"old"))
                ledger["old_original"] = {"status":r.returncode,"diagnostic":r.stderr.decode("utf-8","replace")}
                r = emit(new,src,d/"profile",("--append-profile","go1.26.3-linux-amd64-v1-heap"),False)
                assert r.returncode==2 and not os.path.lexists(d/"profile"),row(r)
                diag=json.loads(r.stderr)
                line=original.splitlines().index(b'\tpanic("a problem")')+1
                assert (diag["path"],diag["line"],diag["column"],diag["detail"])==("panic.go",line,2,PROFILE_DIAG),diag
                ledger["explicit_heap_refusal"] = diag

            out=d/"rust"; repeat=d/"repeat"
            emit(new,src,out); emit(new,src,repeat)
            hashes=emitted(out)
            assert hashes==emitted(repeat) and not list(out.rglob("*.go"))
            man=json.loads((out/"go2rust-manifest.json").read_text())["files"]
            assert len(man)==1 and man[0]["go"]==name and man[0]["sha256"]==sha(source)
            assert man[0]["rust"]=="src/ported/"+Path(name).stem+".rs"
            leaf=out/man[0]["rust"]
            body=leaf.read_bytes()
            assert MARKER in body and body.count(b"std::process::exit(2);")==1
            for erased in (b"DEAD_SUFFIX_VISIBLE",b"temp_dir",b"File::create",b"go_native_write"):
                assert erased not in body, (case,erased)
            shutil.rmtree(src)
            shutil.rmtree(repeat)
            ref.unlink()
            captures={}
            for profile in ("debug","release"):
                tune=("--release",) if profile=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*tune),re,cwd=out)
                got=bounded_run(out/"target"/profile/"go2rust-output",d,profile)
                assert got==go,(case,profile,got,go)
                captures[profile]=json_row(got)
                shutil.rmtree(out/"target")
            dest=receipt/case; dest.mkdir()
            shutil.copytree(out,dest/"rust")
            ledger["cases"][case]={"go":json_row(go),"rust":captures,"generated":hashes}
            if case=="raw-prefix-suffix":
                leaf.write_bytes(body.replace(b"std::process::exit(2);",b"std::process::exit(0);",1))
                run(("cargo","build","--offline","--locked","--quiet"),re,cwd=out)
                mutation=bounded_run(out/"target/debug/go2rust-output",d,"mutant")
                assert mutation==(0,go[1],go[2]) and mutation!=go
                ledger["exit_status_mutation"]=json_row(mutation)
                shutil.rmtree(out/"target")

        # Compile-only controls. Neither the Go binaries nor any permissible
        # ordinary Rust fallback is ever executed, especially file witnesses.
        for name,source in FALLBACKS.items():
            d,src = new_source(name,"main.go",source)
            run(("go","build","-p","1","-buildvcs=false","-o",d/"never-run","."),env,cwd=src)
            out = d/"rust"
            result=emit(new,src,out,check=False)
            if result.returncode==0:
                assert out.is_dir() and not marker(out)
                ledger["excluded"][name]={"classification":"ordinary lowering; not executed"}
            else:
                assert result.returncode==2 and not os.path.lexists(out),row(result)
                ledger["excluded"][name]={"classification":"atomic refusal; not executed",
                                          "diagnostic":result.stderr.decode("utf-8","replace")}
        d,src=new_source("ill-typed-dead-suffix","main.go",INVALID_DEAD)
        go=run(("go","build","-p","1","-buildvcs=false","-o",d/"never-run","."),env,cwd=src,check=False)
        new_diag=emit(new,src,d/"rust",check=False)
        assert go.returncode==1 and b"as string" in go.stderr
        assert new_diag.returncode==2 and not os.path.lexists(d/"rust") and b"as string" in new_diag.stderr
        ledger["excluded"]["ill-typed-dead-suffix"]={"classification":"both reject entire source",
            "go":go.stderr.decode("utf-8","replace"),"diagnostic":new_diag.stderr.decode("utf-8","replace")}
    (receipt/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS original Panic and two raw/display controls, 8 compile-only scope controls and exit-status mutant")

if __name__=="__main__":
    main()
