#!/usr/bin/env python3
import hashlib,json,os,shutil,subprocess,sys,tempfile
from pathlib import Path
assert __debug__
SHA="ec0640cbcf0c13b3abac38f902fd02104332c9565f3cdf1b09a8e6b46f969f33"
BLOB="a3fb3e68f0586b5487f41062eb731cc1b73a4512"
FILE="command-line-arguments.go"
ALIAS=b'package main\nimport("fmt";p "os")\nfunc main(){a:=p.Args;b:=p.Args[1:];a[1]="edited";fmt.Println(b);fmt.Println(cap(a));fmt.Println(cap(b))}\n'
REFUSE=b'package main\nimport("fmt";"os")\nfunc main(){os.Args=[]string{"replace"};fmt.Println(os.Args)}\n'
ADDRESS=b'package main\nimport("fmt";"os")\nfunc main(){p:=&os.Args;fmt.Println(len(*p))}\n'
sha=lambda data:hashlib.sha256(data).hexdigest()
def run(cmd,env,cwd=None,exe=None,check=True):
    p=subprocess.run(cmd,cwd=cwd,env=env,executable=exe,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=45)
    assert not check or p.returncode==0,(cmd,p.returncode,p.stdout,p.stderr)
    return p
def argv_cases():
    return {
        "minimum": [b"argv0-synthetic", b"one", b"two", b"three"],
        "raw": [b"argv0-synthetic", b"a b", b"", b"\xff-tail"],
        "empty-third": [b"argv0-synthetic", b"left", b"right", b""],
        "extra-and-no-shell": [b"argv 0", b"-n", b"$(literal)", "é".encode(), b"tail\nrow"],
    }


def argv_line(values):
    return b"[" + b" ".join(values) + b"]\n"


def capture_result(p):
    return {"status":p.returncode, "stdout_hex":p.stdout.hex(), "stderr_hex":p.stderr.hex()}


def main():
    assert len(sys.argv) in (4,5), "usage: verify-gbe-argv.py [BEFORE | --current] AFTER UPSTREAM [OUTPUT]"
    old = None if sys.argv[1] == "--current" else Path(sys.argv[1]).resolve(strict=True)
    new,up=(Path(s).resolve(strict=True) for s in sys.argv[2:4])
    out=Path(sys.argv[4]).absolute() if len(sys.argv)==5 else None
    assert out is None or not os.path.lexists(out)
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    if h:=os.environ.get("RG_PROCESS_INPUT_GOCACHEPROG"):env["GOCACHEPROG"]=h
    assert run(("go","version"),env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    # Keep the runner's rustup selection for discovery, then use real binaries
    # inside the Go-free runtime PATH below.
    rust=Path(run(("rustc","--print","sysroot"),os.environ).stdout.decode().strip())/"bin"
    rust_version=run((rust/"rustc","--version"),env).stdout.strip()
    assert rust_version.split()[1:2]==[b"1.93.1"],(rust,rust_version)
    leaf=up/"examples"/"command-line-arguments"/FILE
    raw=leaf.read_bytes()
    assert sha(raw)==SHA and run(("git","hash-object","--no-filters",leaf),env).stdout.strip().decode()==BLOB
    original_rows = {name:(args, argv_line(args)+argv_line(args[1:])+args[3]+b"\n")
                     for name,args in argv_cases().items()}
    cases=[("original",raw,original_rows)]
    if old is not None:
        args=argv_cases()["raw"]
        expected_alias=argv_line([b"edited",*args[2:]])+b"4\n3\n"
        cases=[("original",raw,{"raw":original_rows["raw"]}),
               ("alias",ALIAS,{"shared-argv":(args,expected_alias)}),
               ("rebind",REFUSE,None),("header-address",ADDRESS,None)]
    with tempfile.TemporaryDirectory(prefix="rg-argv-proof.") as temp:
        t=Path(temp); link=t/"native";link.mkdir()
        for n in ("cargo","rustc","rustdoc"):(link/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):(link/n).symlink_to(Path(shutil.which(n,path=env["PATH"])).resolve(strict=True))
        assert shutil.which("go",path=str(link)) is None
        native={"PATH":str(link),"HOME":temp,"CARGO_HOME":temp+"/cargo","CARGO_INCREMENTAL":"0",
                "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        ledger={"old":sha(old.read_bytes()) if old else None,"new":sha(new.read_bytes()),"cases":{}}
        if old is None:
            ledger.update(schema="rg-gbe-command-argv-v1", scope="zero-exit-byte-exact-controlled-argv",
                          upstream="0383d41ee84bd75e07cd5603944af1613477f421",
                          source_path=f"examples/command-line-arguments/{FILE}", source_blob=BLOB)
        if out:out.mkdir()
        for slug,data,expected in cases:
            case=t/slug;case.mkdir();src=case/"source";src.mkdir()
            fname=FILE if slug=="original" else "main.go"
            (src/fname).write_bytes(data);(src/"go.mod").write_text("module example.invalid/argvproof\n\ngo 1.26.3\n")
            ref=case/"reference";dst=case/"generated"
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            def emit(compiler=new,dest=dst,check=True,flags=()):
                return run((compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",dest,*flags),env,src,check=check)
            if expected is None or (slug=="original" and old is not None):
                result=emit(old if slug=="original" else new,case/"denied",False)
                assert result.returncode==2 and not os.path.lexists(case/"denied"),result
                diag=json.loads(result.stderr)
                assert diag["code"]=="unsupported" and diag["path"]==fname and "unsupported import os" in diag["detail"],diag
                ledger["cases"]["old-original" if slug=="original" else slug]=diag
            if slug=="original" and old is not None:
                heap=case/"denied-heap"
                refused=emit(new,heap,False,("--append-profile","go1.26.3-linux-amd64-v1-heap"))
                assert refused.returncode==2 and not os.path.lexists(heap),refused
                diag=json.loads(refused.stderr)
                assert diag["code"]=="unsupported" and diag["path"]==fname and diag["detail"]=="closed Unix process input argv requires the default append profile",diag
                ledger["cases"]["original-heap"]=diag
            if expected is None:continue
            observed = {}
            for name,(raw_argv,want) in expected.items():
                ref_result=run(raw_argv,{},case,ref)
                assert ref_result.stdout==want and not ref_result.stderr,ref_result
                observed[name]={"argv_hex":[arg.hex() for arg in raw_argv], "go":capture_result(ref_result)}
            emit()
            manifest=json.loads((dst/"go2rust-manifest.json").read_text())["files"]
            assert len(manifest)==1 and manifest[0]["go"]==fname and manifest[0]["sha256"]==sha(data)
            assert not list(dst.rglob("*.go"))
            shutil.rmtree(src);ref.unlink()
            for profile in ("debug","release"):
                flags=("--release",) if profile=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*flags),native,dst)
                for name,(raw_argv,_) in expected.items():
                    r=run(raw_argv,{},case,dst/"target"/profile/"go2rust-output")
                    got=capture_result(r)
                    assert got==observed[name]["go"],(name,profile,got,observed[name]["go"])
                    observed[name]["rust_"+profile]=got
                shutil.rmtree(dst/"target")
            if old is None:
                ledger["cases"][slug]={"source_sha256":sha(data),"rows":observed}
            else:
                legacy_stdout=next(iter(expected.values()))[1]
                ledger["cases"][slug]={"source_sha256":sha(data),"stdout_sha256":sha(legacy_stdout)}
            if out:
                shutil.copytree(dst,out/slug/"rust")
                if old is not None:
                    (out/slug/"stdout").write_bytes(legacy_stdout)
        if out:(out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    if old is None:
        print("PASS unchanged Command-Line Arguments: four byte-exact Go and Go-free Rust argv workloads.")
    else:
        print("PASS unchanged Command-Line Arguments, shared argv alias, raw inputs and atomic refusal.")
if __name__=="__main__":main()
