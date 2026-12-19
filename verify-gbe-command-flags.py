#!/usr/bin/env python3
"""Byte/status parity for pinned original Go by Example flag commands."""
import hashlib
import json
import os
import random
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("verification requires assertions; remove Python -O")
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
ORIGINALS = {
    "command-line-flags": (
        "3038d81a4af1f57c4b82bc5bfe66253eba0fd2a872afeb602a8af2c12eb1da25",
        "16412cd0d2f8b8b8ed6005c8391c1d6f3df09e36",
    ),
    "command-line-subcommands": (
        "31712b78e12412b679bc86e038fa3356e74494c70a0455e5a6ee1137471cc6d8",
        "e2d41edc6ada1263f05342f9b3449f60c61ee516",
    ),
}
IMPLICIT = br'''package main
import ("flag"; "fmt")
func main() {
    var target string
    flag.StringVar(&target,"stock","d\xff","lookup `target`\nsecond line")
    q:=flag.Bool("q",true,"print terse")
    workers:=flag.Int("workers",-7,"count")
    plain:=flag.String("plain","","raw bytes")
    flag.Parse()
    fmt.Println(target,*q,*workers,*plain,flag.Args())
}
'''
LOCAL = br'''package main
import (f "flag"; out "fmt"; o "os")
func main() {
    sub:=f.NewFlagSet("", f.ExitOnError)
    h:=sub.Bool("h",false,"does not request help")
    if len(o.Args)<2 { out.Println("missing");o.Exit(19) }
    switch o.Args[1] {
    default: out.Println("other")
    case "x","\xff": sub.Parse(o.Args[2:]); out.Println(*h,sub.Args())
    }
}
'''
DENY = {
    "escaping-option": IMPLICIT.replace(b"flag.Parse()", b"alias:=q; fmt.Println(*alias); flag.Parse()"),
    "two-options-address": IMPLICIT.replace(b'q:=flag.Bool', b'flag.StringVar(&target,"other","x","other"); q:=flag.Bool'),
    "custom-usage": IMPLICIT.replace(b"flag.Parse()", b'flag.Usage=func(){fmt.Println("custom")}; flag.Parse()'),
    "unsupported-policy": LOCAL.replace(b"f.ExitOnError", b"f.ContinueOnError"),
    "unsafe-tail-scope": LOCAL.replace(b"o.Args[2:]", b"o.Args[1:]"),
    "no-length-proof": LOCAL.replace(b"len(o.Args)<2", b"len(o.Args)<1"),
    "variable-argc-read": IMPLICIT.replace(b"flag.Args())", b"flag.Args()[0])"),
}

def sha(data):
    return hashlib.sha256(data).hexdigest()

def run(args, env, cwd=None, check=True, executable=None):
    p = subprocess.run(args, executable=executable, env=env, cwd=cwd,
                       stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=45)
    assert not check or p.returncode == 0, (args, p.returncode, p.stdout, p.stderr)
    return p

def write_source(root, files):
    root.mkdir()
    for n, data in files.items():
        (root/n).write_bytes(data)
    (root/"go.mod").write_text("module example.invalid/commandflags\n\ngo 1.26.3\n")

def argv_rows():
    word, numb, fork = b"-word", b"-numb=", b"-fork="
    tails = [[b""], [b"--"], [b"-"], [b"\xff\x80", b"wide space"], [b"thing", b"-foo"],
             [b"--", b"-fork", b""], [b"---numb"], [b"--=one"], [b"-=one"],
             [b"--\xff"], [b"-h"], [b"--help=1"], [b"-fork", b"false", b"-word", b"later"],
             [b"-word=first", b"--word=two", b"-word", b"last"], [word], [word,b"--",b"-fork"],
             [b"-svar",b"\xffraw\n\x7f"], [b"-fork"], []]
    bools = [b"1",b"t",b"T",b"true",b"TRUE",b"True",b"0",b"f",b"F",b"false",
             b"FALSE",b"False",b"",b"truth",b"TrUe",b"\xff",b"\n"]
    ints = [b"",b"0",b"-0",b"+0",b"-",b"+",b"08",b"00",b"0755",b"0_11",
            b"0xFf",b"-0X_aa",b"+0o_72",b"0b_101",b"0b2",b"0x",b"0x_",
            b"1_000",b"_1",b"1_",b"1__2",b" 1",b"1\t",b"\xff",
            b"9223372036854775807",b"-9223372036854775808",b"9223372036854775808",
            b"-9223372036854775809",b"18446744073709551615x",
            b"18446744073709551616x",b"9223372036854775808x",b"18446744073709551616_",
            b"-0x8000000000000000",b"-0x8000000000000001",b"0x10000000000000000_"]
    r = random.Random(584222)
    ints += [bytes(r.choice(b"0123456789_xXbBoOaAfF+- \xff") for _ in range(r.randrange(0,28))) for _ in range(96)]
    ints += [str(r.randrange(-(1<<68),1<<68)).encode() for _ in range(32)]
    def rows(args):
        return [(b"flag runner", list(a)) for a in args] + [(b"unsafe-utf8\xff", [b"-h"]), (b"",[b"-h"])]
    base = tails + [[fork+x] for x in bools] + [[numb+x] for x in ints]
    impl = [[x.replace(word,b"-plain").replace(numb,b"-workers=").replace(fork,b"-q=").replace(b"-svar",b"-stock") for x in xs] for xs in base]
    locals_ = [[],[b"\xff"],[b"y"],[b"-h"],[b"foo"],[b"bar"],[b"foo",b"-enable",b"-name",b"\xff"],
               [b"foo",b"-enable",b"false",b"-name",b"unparsed"],[b"foo",b"--",b"-bad"],
               [b"foo",b"-name"],[b"foo",b"-h"],[b"foo",b"\xff"],[b"foo",b"--bad"],
               [b"bar",b"--help"],[b"bar",b"-level",b"-1"],[b"bar",b"-level",b"-h"]]
    locals_ += [[b"foo",b"-enable="+x] for x in bools]
    locals_ += [[b"bar",b"-level="+x] for x in ints]
    alternate = [[b"x",b"-h"],[b"\xff",b"-h=false",b"--",b"\xff",b""],[b"x",b"--help"],
                 [b"x",b"-h=maybe"],[b"x",b"--unknown"],[b"z"],[]]
    return dict(zip((*ORIGINALS,"implicit-fixture","local-fixture"),map(rows,(base,locals_,impl,alternate))))

def main():
    assert len(sys.argv) == 5, "usage: verify-gbe-command-flags.py BEFORE AFTER GOBYEXAMPLE ROOT_RECEIPT"
    old, new, upstream = (Path(x).resolve(strict=True) for x in sys.argv[1:4])
    receipt = Path(sys.argv[4]).absolute()
    assert not os.path.lexists(receipt)
    # These explicit tool variables are only for the build wrappers; every
    # actual Go/Rust CLI input below has empty env and a synthetic raw argv.
    goenv = {k: os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    goenv.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
                 GOPROXY="off",GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
                 CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    if x:=os.environ.get("RG_COMMAND_FLAGS_GOCACHEPROG"):
        goenv["GOCACHEPROG"]=x
    assert run(("go","version"),goenv).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust = Path(run(("rustc","--print","sysroot"),goenv).stdout.decode().strip())/"bin"
    assert run((rust/"rustc","--version"),goenv).stdout.split()[1]==b"1.93.1"
    if (upstream/".git").exists():
        assert run(("git","rev-parse","HEAD"),goenv,cwd=upstream).stdout.strip().decode()==PIN
    examples={}
    for slug,(digest,blob) in ORIGINALS.items():
        name=slug+".go"
        f=upstream/"examples"/slug/name
        data=f.read_bytes()
        assert sha(data)==digest
        assert run(("git","hash-object","--no-filters",f),goenv).stdout.strip().decode()==blob
        examples[slug]={name:data}
    examples.update({"implicit-fixture":{"main.go":IMPLICIT}, "local-fixture":{"main.go":LOCAL}})
    args=argv_rows()
    ledger={"upstream":PIN,"before":sha(old.read_bytes()),"after":sha(new.read_bytes()),"cases":{},"refusals":{}}
    receipt.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-gbe-flags-verify-") as td:
        work=Path(td); tools=work/"bin"; tools.mkdir()
        for name in ("cargo","rustc","rustdoc"):
            (tools/name).symlink_to((rust/name).resolve(strict=True))
        for name in ("cc","gcc","as","ar","ld"):
            (tools/name).symlink_to(Path(shutil.which(name,path=goenv["PATH"])).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        rustenv={"PATH":str(tools),"HOME":td,"CARGO_HOME":td+"/cargo","CARGO_INCREMENTAL":"0",
                 "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        def emit(compiler,src,out,extra=(),check=True):
            return run((compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess",
                        "none","--out",out,*extra),goenv,cwd=src,check=check)
        def refuse(compiler,src,out,expected_path,extra=()):
            p=emit(compiler,src,out,extra=extra,check=False)
            assert p.returncode==2 and not os.path.lexists(out), (p.returncode,p.stdout,p.stderr)
            d=json.loads(p.stderr)
            assert d["code"]=="unsupported" and d["path"]==expected_path,d
            return d
        def compare(binary,rows,cwd):
            result=[]
            for arg0,rest in rows:
                p=run([arg0,*rest],{},cwd=cwd,check=False,executable=binary)
                result.append((p.returncode,p.stdout.hex(),p.stderr.hex()))
            return result
        for slug,files in examples.items():
            d=work/slug;d.mkdir();src=d/"source";write_source(src,files)
            go=d/"go"; generated=d/"rust"
            run(("go","build","-p","1","-buildvcs=false","-o",go,"."),goenv,cwd=src)
            originals=compare(go,args[slug],d)
            if slug in ORIGINALS:
                ledger["refusals"]["before-"+slug]=refuse(old,src,d/"old",slug+".go")
            emit(new,src,generated)
            second=d/"again";emit(new,src,second)
            def emitted(path):
                return {str(i.relative_to(path)):sha(i.read_bytes()) for i in path.rglob("*") if i.is_file()}
            match=emitted(generated)
            assert match==emitted(second) and "src/go_native_flag.rs" in match
            manifest=json.loads((generated/"go2rust-manifest.json").read_text())["files"]
            assert len(manifest)==1
            for name,data in files.items():
                assert manifest[0]["go"]==name and manifest[0]["sha256"]==sha(data)
            shutil.rmtree(src);go.unlink();shutil.rmtree(second)
            for profile in ("debug","release"):
                extra=("--release",) if profile=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*extra),rustenv,cwd=generated)
                native=compare(generated/"target"/profile/"go2rust-output",args[slug],d)
                assert len(native)==len(originals)
                for i,(expected,actual) in enumerate(zip(originals,native)):
                    assert expected==actual,(slug,profile,i,args[slug][i],expected,actual)
                shutil.rmtree(generated/"target")
            dest=receipt/slug; dest.mkdir()
            shutil.copytree(generated,dest/"rust")
            (dest/"outputs.json").write_text(json.dumps([
                {"argv":[a0.hex(),*[x.hex() for x in rest]],"status":status,"stdout":out,"stderr":err}
                for ((a0,rest),(status,out,err)) in zip(args[slug],originals)],indent=2)+"\n")
            ledger["cases"][slug]={"rows_per_rust_profile":len(originals),"outputs_sha256":sha((dest/"outputs.json").read_bytes()),"rust":match}
        for slug,code in DENY.items():
            d=work/slug;d.mkdir();src=d/"source";write_source(src,{"main.go":code})
            run(("go","build","-p","1","-buildvcs=false","-o",d/"go","."),goenv,cwd=src)
            ledger["refusals"][slug]=refuse(new,src,d/"reject","main.go")
        d=work/"explicit-heap";d.mkdir();src=d/"source";write_source(src,{"main.go":IMPLICIT})
        diag=refuse(new,src,d/"reject","main.go",("--append-profile","go1.26.3-linux-amd64-v1-heap"))
        assert (diag["line"],diag["column"],diag["detail"]) == (
            3,1,"closed stock flag command requires pinned Go1.26.3 Linux amd64-v1 with default append profile"
        ),diag
        ledger["refusals"]["explicit-heap"]=diag
    (receipt/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS pinned commands, raw independent argv/status/stream rows in both Go-free Rust profiles, atomic source guards.")

if __name__ == "__main__":
    main()
