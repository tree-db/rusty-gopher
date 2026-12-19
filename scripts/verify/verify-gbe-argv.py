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
def main():
    assert len(sys.argv) in (4,5)
    old,new,up=(Path(s).resolve(strict=True) for s in sys.argv[1:4])
    out=Path(sys.argv[4]).absolute() if len(sys.argv)==5 else None
    assert out is None or not os.path.lexists(out)
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    if h:=os.environ.get("RG_PROCESS_INPUT_GOCACHEPROG"):env["GOCACHEPROG"]=h
    assert run(("go","version"),env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(run(("rustc","--print","sysroot"),env).stdout.decode().strip())/"bin"
    assert run((rust/"rustc","--version"),env).stdout.split()[1]==b"1.93.1"
    leaf=up/"examples"/"command-line-arguments"/FILE
    raw=leaf.read_bytes()
    assert sha(raw)==SHA and run(("git","hash-object","--no-filters",leaf),env).stdout.strip().decode()==BLOB
    args=[b"argv0-synthetic",b"a b",b"",b"\xff-tail"]
    def row(v):return b"["+b" ".join(v)+b"]\n"
    cases=[("original",raw,row(args)+row(args[1:])+args[3]+b"\n"),
           ("alias",ALIAS,row([b"edited",*args[2:]])+b"4\n3\n"),("rebind",REFUSE,None),("header-address",ADDRESS,None)]
    with tempfile.TemporaryDirectory(prefix="rg-argv-proof.") as temp:
        t=Path(temp); link=t/"native";link.mkdir()
        for n in ("cargo","rustc","rustdoc"):(link/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):(link/n).symlink_to(Path(shutil.which(n,path=env["PATH"])).resolve(strict=True))
        assert shutil.which("go",path=str(link)) is None
        native={"PATH":str(link),"HOME":temp,"CARGO_HOME":temp+"/cargo","CARGO_INCREMENTAL":"0",
                "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        ledger={"old":sha(old.read_bytes()),"new":sha(new.read_bytes()),"cases":{}}
        if out:out.mkdir()
        for slug,data,expected in cases:
            case=t/slug;case.mkdir();src=case/"source";src.mkdir()
            fname=FILE if slug=="original" else "main.go"
            (src/fname).write_bytes(data);(src/"go.mod").write_text("module example.invalid/argvproof\n\ngo 1.26.3\n")
            ref=case/"reference";dst=case/"generated"
            run(("go","build","-p","1","-buildvcs=false","-o",ref,"."),env,src)
            def emit(compiler=new,dest=dst,check=True,flags=()):
                return run((compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",dest,*flags),env,src,check=check)
            if expected is None or slug=="original":
                result=emit(old if slug=="original" else new,case/"denied",False)
                assert result.returncode==2 and not os.path.lexists(case/"denied"),result
                diag=json.loads(result.stderr)
                assert diag["code"]=="unsupported" and diag["path"]==fname and "unsupported import os" in diag["detail"],diag
                ledger["cases"]["old-original" if slug=="original" else slug]=diag
            if slug=="original":
                heap=case/"denied-heap"
                refused=emit(new,heap,False,("--append-profile","go1.26.3-linux-amd64-v1-heap"))
                assert refused.returncode==2 and not os.path.lexists(heap),refused
                diag=json.loads(refused.stderr)
                assert diag["code"]=="unsupported" and diag["path"]==fname and diag["detail"]=="closed Unix process input argv requires the default append profile",diag
                ledger["cases"]["original-heap"]=diag
            if expected is None:continue
            ref_result=run(args,{},case,ref)
            assert ref_result.stdout==expected and not ref_result.stderr,ref_result
            emit()
            manifest=json.loads((dst/"go2rust-manifest.json").read_text())["files"]
            assert len(manifest)==1 and manifest[0]["go"]==fname and manifest[0]["sha256"]==sha(data)
            assert not list(dst.rglob("*.go"))
            shutil.rmtree(src);ref.unlink()
            for profile in ("debug","release"):
                flags=("--release",) if profile=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*flags),native,dst)
                r=run(args,{},case,dst/"target"/profile/"go2rust-output")
                assert r.stdout==expected and not r.stderr,r
                shutil.rmtree(dst/"target")
            ledger["cases"][slug]={"source_sha256":sha(data),"stdout_sha256":sha(expected)}
            if out:
                shutil.copytree(dst,out/slug/"rust")
                (out/slug/"stdout").write_bytes(expected)
        if out:(out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS unchanged Command-Line Arguments, shared argv alias, raw inputs and atomic refusal.")
if __name__=="__main__":main()
