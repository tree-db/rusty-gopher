#!/usr/bin/env python3
"""Pinned untimed native replay of ordinary scalar fmt.Print."""
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("assertion checking required")

UPSTREAM = "0383d41ee84bd75e07cd5603944af1613477f421"
SWITCH_SHA = "b2699eb16c0b0bc8a5b7388077e374252c932e8fcf4708352d1a257058815d41"
SWITCH_BLOB = "42f8eed284f7cb35d70e617428b855914eb4828a"
MARKER = b"_g_scalar_print_buf"

EAGER = br'''package main
import f "fmt"
func left() int { f.Println("left"); return 7 }
func right() bool { f.Println("right"); return true }
func main(){
    var raw string = "\x00\xff"
    var u byte = 255
    var r rune = -2
    f.Print("open", left(), right(), raw, u, r, "", false, "!")
    f.Println()
    f.Print("tail")
}
'''
REFUSALS = {
    "used-results": br'''package main
import "fmt"
func main() { n, e := fmt.Print("x"); _, _ = n, e }
''',
    "user-declared-scalar-alias": br'''package main
import "fmt"
type label = string
func main() { var x label = "x"; fmt.Print(x) }
''',
    "interface": br'''package main
import "fmt"
func main() { var x any = "x"; fmt.Print(x) }
''',
    "named-stringer": br'''package main
import "fmt"
type Word string
func (Word) String() string { return "defined" }
func main() { fmt.Print(Word("x")) }
''',
    "error": br'''package main
import ("errors"; "fmt")
func main() { fmt.Print(errors.New("real")) }
''',
    "spread": br'''package main
import "fmt"
func main() { a:=[]any{"x",1}; fmt.Print(a...) }
''',
    "grouped-builtin": br'''package main
import "fmt"
func main() { fmt.Print("prefix", 1); s:="x"; n:=(len)(s); fmt.Println(n) }
''',
    "implicit-byte-capacity": br'''package main
import "fmt"
//go:noinline
func spare(s string) byte { b:=[]byte(s); b[0]=7; return b[:4][3]+b[0] }
func main() { fmt.Print("prefix", 1); v:=spare("a"); fmt.Println(v) }
''',
    "computed-order": br'''package main
import "fmt"
func observed() int { fmt.Println("effect"); return 2 }
func main() { z:=1; fmt.Print(observed()+z, "never folded") }
''',
}

def sha(b):
    return hashlib.sha256(b).hexdigest()

def run(argv, env, cwd=None, check=True):
    p=subprocess.run(argv,env=env,cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=60)
    assert not check or p.returncode==0,(argv,p.returncode,p.stdout,p.stderr)
    return p

def hashes(out):
    return {str(p.relative_to(out)):sha(p.read_bytes()) for p in out.rglob("*") if p.is_file()}

def main():
    assert len(sys.argv)==5,"usage: verify-scalar-stdout-print.py OLD NEW PINNED_GOBYEXAMPLE FRESH_RECEIPT"
    old,new,upstream=(Path(x).resolve(strict=True) for x in sys.argv[1:4])
    out=Path(sys.argv[4]).absolute()
    assert not os.path.lexists(out)
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOPROXY="off",GOSUMDB="off",
               GOMAXPROCS="1",GOTELEMETRY="off")
    if x:=os.environ.get("RG_SCALAR_PRINT_GOCACHEPROG"):
        env["GOCACHEPROG"]=x
    assert run(("go","version"),env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    for c in (old,new):
        assert run(("go","version","-m",c),env).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    rust=Path(run(("rustc","--print","sysroot"),env).stdout.decode().strip())/"bin"
    assert run((rust/"rustc","--version"),env).stdout.split()[1]==b"1.93.1"
    src=(upstream/"examples/switch/switch.go").read_bytes()
    assert sha(src)==SWITCH_SHA
    assert hashlib.sha1(b"blob "+str(len(src)).encode()+b"\0"+src).hexdigest()==SWITCH_BLOB
    if (upstream/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,cwd=upstream).stdout.strip().decode()==UPSTREAM
    lo=src.index(b"\ti := 2\n")
    hi=src.index(b"\n\t// You can use commas",lo)
    cut=src[lo:hi]
    assert b'fmt.Print("Write ", i, " as ")' in cut and cut.strip().endswith(b"}")
    excerpt=b'package main\nimport "fmt"\nfunc main(){\n'+cut+b"\n}\n"
    receipt={"upstream":UPSTREAM,"original_switch_blob":SWITCH_BLOB,"original_switch_sha256":SWITCH_SHA,
             "source_only_excerpt": {"start_byte":lo,"end_byte":hi,"sha256":sha(cut)},
             "old":sha(old.read_bytes()),"new":sha(new.read_bytes()),"cases":{},"excluded":{}}
    with tempfile.TemporaryDirectory(prefix="rg-scalar-print-verify-") as td:
        w=Path(td)
        tools=w/"tools";tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n,path=env["PATH"])).resolve(strict=True))
        assert shutil.which("go",path=str(tools)) is None
        native={"PATH":str(tools),"HOME":td,"CARGO_HOME":td+"/cargo","CARGO_INCREMENTAL":"0",
                "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        def stage(case,source):
            d=w/case;d.mkdir();s=d/"go";s.mkdir()
            (s/"go.mod").write_text("module proof.example/scalar-print\n\ngo 1.26.3\n")
            (s/"main.go").write_bytes(source)
            return d,s
        def emit(c,s,generated,check=True):
            return run((c,"translate","--source",s,"--package",".","--tests","omit","--postprocess","none",
                        "--out",generated),env,cwd=s,check=check)
        out.mkdir()
        for case,source,expected in (
            ("switch-prefix-excerpt",excerpt,b"Write 2 as two\n"),
            ("aliased-eager",EAGER,b"left\nright\nopen7 true\x00\xff255 -2false!\ntail"),
        ):
            d,s=stage(case,source);go=d/"go-bin"
            run(("go","build","-p","1","-buildvcs=false","-o",go,"."),env,cwd=s)
            ref=run((go,),{},cwd=d)
            assert ref.stdout==expected and ref.stderr==b"",(case,ref.stdout,ref.stderr)
            prior=emit(old,s,d/"old",False)
            assert prior.returncode==2 and not os.path.lexists(d/"old"),(case,prior.returncode,prior.stderr)
            r=d/"rust";again=d/"again"
            emit(new,s,r);emit(new,s,again)
            manifest=json.loads((r/"go2rust-manifest.json").read_text())
            item,=manifest["files"]
            assert item["go"]=="main.go" and item["sha256"]==sha(source) and item["rust"]=="src/ported/main.rs"
            body=(r/item["rust"]).read_bytes()
            assert MARKER in body and b"let _ = out.flush();" in body
            assert not list(r.rglob("*.go"))
            generated=hashes(r)
            assert generated==hashes(again)
            shutil.rmtree(again);shutil.rmtree(s);go.unlink()
            shutil.copytree(r,out/case)
            for mode in ("debug","release"):
                opts=("--release",) if mode=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*opts),native,cwd=r)
                got=run((r/"target"/mode/"go2rust-output",),{},cwd=d)
                assert got.stdout==expected and got.stderr==b"",(case,mode,got.stdout,got.stderr)
                shutil.rmtree(r/"target")
            receipt["cases"][case]={"stdout_hex":expected.hex(),"native_profiles":["debug","release"],
                                     "generated":generated}
        # Compile-only negative controls. Baseline/compiler refusals may be
        # earlier than Print if the argument's own feature is unsupported.
        for case,source in REFUSALS.items():
            d,s=stage("no-"+case,source)
            run(("go","build","-p","1","-buildvcs=false","-o",d/"go-bin","."),env,cwd=s)
            generated=d/"rust"; r=emit(new,s,generated,False)
            if case in {"grouped-builtin","implicit-byte-capacity"}:
                assert r.returncode==2 and not os.path.lexists(generated),(case,r.returncode,r.stderr)
            if case=="user-declared-scalar-alias":
                assert r.returncode==2 and not os.path.lexists(generated),(case,r.returncode,r.stderr)
                assert b"type alias requires an already selected plain, non-generic named record" in r.stderr,(case,r.stderr)
            if r.returncode==0:
                assert MARKER not in b"".join(f.read_bytes() for f in generated.rglob("*.rs"))
                receipt["excluded"][case]="normal fallback, no scalar Print lowering"
            else:
                assert r.returncode==2 and not os.path.lexists(generated),(case,r.returncode,r.stderr)
                data=r.stderr.decode("utf-8","replace")
                if case=="computed-order":
                    assert "native plain scalar fmt.Print requires constants, stable locals or direct calls over them" in data
                receipt["excluded"][case]=data
    (out/"receipt.json").write_text(json.dumps(receipt,indent=2,sort_keys=True)+"\n")
    print("PASS pinned Switch prefix excerpt + raw/aliased/eager scalar Print in Go and native Rust; not a whole Switch claim")

if __name__=="__main__":
    main()
