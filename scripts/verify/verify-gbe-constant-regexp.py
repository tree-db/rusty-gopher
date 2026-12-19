#!/usr/bin/env python3
"""Actual unchanged Go program and paired Go-free Rust regular expression outputs."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

if not __debug__:
    raise SystemExit("verifier requires active assertions")
UPSTREAM = "0383d41ee84bd75e07cd5603944af1613477f421"
FILE = "regular-expressions.go"
SOURCE = "061619299ede25698866c615f0a215d0188c38b8cb6f6f056a0996bffe239088"
BLOB = "aa7bf75b871e45821499de9f2c47d5d34c926089"
POS = br'''package main
import ("bytes"; "fmt"; "regexp")
func main() {
    r := regexp.MustCompile("(?P<letters>[a-z]+)([0-9]+)?")
    fmt.Println(r.FindStringSubmatchIndex("az"))
    fmt.Println("all",r.FindAllStringSubmatchIndex("az bb2 ff",2))
    fmt.Println(r.FindAllString("555",-1)==nil)
    fmt.Println(len(r.FindAllString("555",-1)))
    fmt.Println(r.FindAllString("abc",0)==nil)
    fmt.Println(r.FindStringSubmatch("az"))
    r = regexp.MustCompile("(?s).")
    raw := []byte("a\x00\xff")
    fmt.Println(r.Match(raw))
    transformed := r.ReplaceAllFunc(raw, bytes.ToUpper)
    fmt.Println(string(transformed))
    fmt.Println("new",r)
}
'''
TYPED_SLICES = br'''package main
import ("bytes"; "fmt"; "regexp")
func main() {
    r := regexp.MustCompile("a")
    fmt.Println(len(r.FindStringIndex("")))
    fmt.Println(r.FindStringIndex("") == nil)
    fmt.Println(len(r.FindAllString("a", 0)))
    fmt.Println(r.FindStringSubmatch("") == nil)
    fmt.Println(len(r.FindAllStringSubmatchIndex("a", 0)))
    fmt.Println(r.FindAllStringSubmatchIndex("", -1) == nil)
    fmt.Println(len(r.ReplaceAllFunc([]byte(""), bytes.ToUpper)))
    fmt.Println(r.ReplaceAllFunc([]byte(""), bytes.ToUpper) == nil)
    fmt.Println(len(r.FindStringIndex("a")))
    fmt.Println(len(r.FindAllString("a", -1)))
    fmt.Println(len(r.FindAllStringSubmatchIndex("a", -1)))
    fmt.Println(len(r.ReplaceAllFunc([]byte("a"), bytes.ToUpper)))
    r = regexp.MustCompile("^")
    fmt.Println(len(r.FindAllString("", -1)))
    fmt.Println(r.FindAllString("", -1) == nil)
}
'''
PRE = b'''package main
import ("fmt";"regexp")
func main() {
    r := regexp.MustCompile("a")
'''
DENIALS = {
    "input-write": (PRE + b'    b := []byte("a"); b[0] = 98; fmt.Println(r.Match(b))\n}\n', "opaque handle or input escapes", b"false\n"),
    "capacity": (PRE + b'    a := r.FindStringIndex("a"); fmt.Println(cap(a))\n}\n', "slice results must remain local with unobservable capacity", None),
    "custom-callback": (PRE + b'    out := r.ReplaceAllFunc([]byte("a"),func(b []byte) []byte{return b}); fmt.Println(string(out))\n}\n', "opaque handle or input escapes", b"a\n"),
    "invalid": (b'''package main
import ("fmt";"regexp")
func main() { b,e:=regexp.MatchString("(","a"); fmt.Println(b,e!=nil) }
''', "requires a successful bounded stock regexp.Compile", b"false true\n"),
    "grouped": (PRE + b'    fmt.Println(r.FindString("a")); s:="abc"; fmt.Println((len)(s))\n}\n',
                "parenthesized builtin is not lowered with pinned constant regexp", b"a\n3\n"),
}

def run(*args, cwd=None, env=None, check=True):
    p = subprocess.run(args, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=90)
    if check and p.returncode:
        raise AssertionError((args, p.returncode, p.stdout[-3000:], p.stderr[-3000:]))
    return p

def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def deny(p, output, file, detail, line=None):
    assert p.returncode == 2 and not (output.exists() or output.is_symlink()), p
    d = json.loads(p.stderr or p.stdout)
    assert d["code"] == "unsupported" and d["path"] == file and detail in d["detail"], d
    assert line is None or line==d["line"], d
    return d

def main():
    assert len(sys.argv) in (4,5), "usage: verify-gbe-constant-regexp.py OLD NEW PINNED_UPSTREAM [EVIDENCE]"
    old,new,source=(Path(x).resolve(strict=True) for x in sys.argv[1:4])
    evidence=Path(sys.argv[4]).absolute() if len(sys.argv)==5 else None
    assert not evidence or not(evidence.exists() or evidence.is_symlink())
    original=source/"examples"/"regular-expressions"/FILE
    assert sha(original)==SOURCE
    assert run("git","hash-object","--no-filters",str(original)).stdout.strip().decode()==BLOB
    env=dict(os.environ)
    for k in ("GOROOT","GOCACHEPROG","GODEBUG","GOCOMPILEDEBUG","GOTMPDIR","GOTOOLDIR"):
        env.pop(k,None)
    env.update(GOENV="off",GOWORK="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
               GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOSUMDB="off",GOPROXY="off",
               GOMAXPROCS="1",GOTELEMETRY="off",RUSTUP_AUTO_INSTALL="0")
    if cache:=env.get("RG_LITERAL_REGEXP_GOCACHEPROG"):
        env["GOCACHEPROG"]=cache
    assert run("go","version",env=env).stdout.split()[2:4]==[b"go1.26.3",b"linux/amd64"]
    for c in (old,new):
        assert run("go","version","-m",str(c),env=env).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    rust=Path(run("rustc","--print","sysroot",env=env).stdout.decode().strip())/"bin"
    assert run(str(rust/"rustc"),"--version",env=env).stdout.split()[1]==b"1.93.1"
    def emit(c,src,out,check=True):
        return run(str(c),"translate","--source",str(src),"--package",".","--tests","omit","--postprocess","none","--out",str(out),env=env,check=check)
    with tempfile.TemporaryDirectory(prefix="rg-literal-regexp-") as td:
        t=Path(td)
        tools=t/"tools"; tools.mkdir()
        home=t/"home"; home.mkdir()
        for a in ("cargo","rustc","rustdoc"):
            (tools/a).symlink_to((rust/a).resolve(strict=True))
        for a in ("cc","gcc","as","ar","ld"):
            (tools/a).symlink_to(Path(shutil.which(a,path=env["PATH"])).resolve(strict=True))
        renv={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(home/"cargo"),"CARGO_INCREMENTAL":"0","CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        assert shutil.which("go",path=renv["PATH"]) is None
        ledger={"source":UPSTREAM,"old":sha(old),"new":sha(new),"cases":{}}
        for slug,data in [("original",original.read_bytes()),("scope",POS),("typed-slices",TYPED_SLICES)]+[(n,a[0]) for n,a in DENIALS.items()]:
            w=t/slug; w.mkdir(); src=w/"go"; src.mkdir()
            name=FILE if slug=="original" else "source.go"
            gp=src/name; gp.write_bytes(data)
            (src/"go.mod").write_text(f"module example.invalid/regex/{slug}\n\ngo 1.26.3\n")
            app=w/"go-oracle"
            run("go","build","-p","1","-buildvcs=false","-o",str(app),".",cwd=src,env=env)
            oracle=run(str(app),cwd=w,env={})
            assert not oracle.stderr,oracle
            out=w/"rust"
            if slug in DENIALS:
                _,detail,expected=DENIALS[slug]
                assert expected is None or oracle.stdout==expected,(slug,oracle.stdout)
                ledger["cases"][slug]=deny(emit(new,src,out,False),out,name,detail)
                continue
            if slug=="original":
                a=w/"old"
                ledger["baseline"]=deny(emit(old,src,a,False),a,name,"unsupported import regexp",10)
                assert b"regexp: p([a-z]+)ch\n" in oracle.stdout and oracle.stdout.endswith(b"a PEACH\n")
            elif slug=="scope":
                assert oracle.stdout==b"[0 2 0 2 -1 -1]\nall [[0 2 0 2 -1 -1] [3 6 3 5 5 6]]\ntrue\n0\ntrue\n[az az ]\ntrue\nA\x00\xef\xbf\xbd\nnew (?s).\n", oracle.stdout
            elif slug=="typed-slices":
                assert oracle.stdout==b"0\ntrue\n0\ntrue\n0\ntrue\n0\ntrue\n2\n1\n1\n1\n1\nfalse\n", oracle.stdout
            emit(new,src,out)
            repeat=w/"repeat";emit(new,src,repeat)
            def tree(d):
                return {str(p.relative_to(d)):sha(p) for p in d.rglob("*") if p.is_file()}
            assert tree(out)==tree(repeat)
            files=json.loads((out/"go2rust-manifest.json").read_text())["files"]
            assert len(files)==1 and files[0]["go"]==name and files[0]["sha256"]==sha(gp)
            assert not any(out.rglob("*.go"))
            shutil.rmtree(src); app.unlink()
            for mode,flags in (("debug",()),("release",("--release",))):
                run("cargo","build","--offline","--locked","--quiet",*flags,cwd=out,env=renv)
                v=run(str(out/"target"/mode/"go2rust-output"),cwd=w,env={})
                assert v.stdout==oracle.stdout and not v.stderr,(slug,mode,v,oracle.stdout)
                shutil.rmtree(out/"target")
            (w/"stdout").write_bytes(oracle.stdout)
            ledger["cases"][slug]={"stdout_sha256":sha(w/"stdout"),"rust":tree(out)}
        if evidence:
            evidence.mkdir()
            for n in ("original","scope","typed-slices"):
                dest=evidence/n;dest.mkdir()
                shutil.copytree(t/n/"rust",dest/"rust")
                shutil.copyfile(t/n/"stdout",dest/"stdout")
            (evidence/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
        print("PASS pinned unchanged Regular Expressions and named/no-match/raw-byte and typed length/nil scope, Go-free Rust debug/release, five atomic refusals.")

if __name__=="__main__":
    main()
