#!/usr/bin/env python3
"""Actual pinned iterator lesson and paired native test of live lazy semantics."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

if not __debug__:
    raise SystemExit("verifier requires assertions")
PIN = "0383d41ee84bd75e07cd5603944af1613477f421"
FILE = "range-over-iterators.go"
SHA = "7ee6216ba19fe8e06821e1e46391a5040f3ae29c289f477d17c6a5f1b8f60717"
BLOB = "ba65dd6b50f8e0ff3baa91a2dd570129048b9c98"
ORIGINAL = b"10\n13\n23\nall: [10 13 23]\npart: go\npart: by\npart: example\n0\n1\n1\n2\n3\n5\n8\n"
LINK = br'''package main
import ("fmt"; stream "iter"; sl "slices")
type Chain[T any] struct { start,end *link[T] }
type link[T any] struct { after *link[T]; datum T }
func (r *Chain[T]) Join(x T) {
    if r.end == nil { r.start = &link[T]{datum:x}; r.end = r.start } else {
        r.end.after = &link[T]{datum:x}; r.end = r.end.after
    }
}
func (r *Chain[T]) Yield() stream.Seq[T] {
    return func(send func(T) bool) {
        for it:=r.start; it!=nil; it=it.after { if !send(it.datum) {return} }
    }
}
'''
REC = br'''func numbers() stream.Seq[int] {
    return func(send func(int) bool) {
        x,y := 9223372036854775807,2
        for { if !send(x) {return}; x,y=x+y,y+1 }
    }
}
'''
LINK_CONTROL = LINK + REC + br'''func pick() int {
    for n:=range numbers() { return n }
    return -1
}
func main() {
    var empty Chain[int]
    emptySlice := sl.Collect(empty.Yield())
    fmt.Println("empty",emptySlice==nil,len(emptySlice))
    h := Chain[int]{}
    h.Join(7)
    alias := h
    for n:=range h.Yield() {
        fmt.Println("next",n)
        if n==7 { alias.Join(9); continue }
        h=Chain[int]{}
        break
    }
    saved := sl.Collect[int](alias.Yield())
    fmt.Println("alias",saved)
    fresh := sl.Collect(h.Yield())
    fmt.Println("rebound",fresh==nil,len(fresh))
    first:=pick()
    fmt.Println("return",first)
    count:=0
    for n:=range numbers() {
        fmt.Println("step",n)
        count++
        if count==3 { break }
    }
    var assigned int
    for assigned=range numbers() { break }
    fmt.Println("assign",assigned)
}
'''
CONTROL = (b"empty true 0\nnext 7\nnext 9\nalias [7 9]\nrebound true 0\nreturn 9223372036854775807\n"
           b"step 9223372036854775807\nstep -9223372036854775807\nstep -9223372036854775804\nassign 9223372036854775807\n")
# Change only the method identifiers; keep the full live/lazy oracle.
NAMED_LINK_CONTROL = LINK_CONTROL.replace(b"Join(", b"Push(").replace(b"Yield(", b"AllElements(")
assert NAMED_LINK_CONTROL != LINK_CONTROL
assert NAMED_LINK_CONTROL.replace(b"Push(", b"Join(").replace(b"AllElements(", b"Yield(") == LINK_CONTROL
REC_HEAD = b'package main\nimport ("fmt"; stream "iter")\n' + REC
DENY = {
    "capacity": (LINK + b'func main(){h:=Chain[int]{};h.Join(3);items:=sl.Collect(h.Yield()); fmt.Println(cap(items)>=len(items))}\n',
                 "collected results may not expose capacity or escape", b"true\n"),
    "stored-seq": (LINK + b'func main(){h:=Chain[int]{};h.Join(3);seq:=h.Yield();fmt.Println(sl.Collect(seq))}\n',
                    "admits only local int headers", b"[3]\n"),
    "recurrence-escape": (REC_HEAD + b'func main(){ obj:=numbers; _=obj;for n:=range numbers(){fmt.Println(n);break} }\n',
                         "recurrence must appear only at a direct range site", b"9223372036854775807\n"),
    "unclosed-producer": (b'package main\nimport("fmt"; stream "iter")\nfunc extra() stream.Seq[int]{return func(f func(int) bool){_=f(3)}}\n'
                           b'func main(){for n:=range extra(){fmt.Println(n)}}\n',
                           "unsupported import iter", b"3\n"),
    "recurrence-grouped": (REC_HEAD + b'func main(){for n:=range numbers(){fmt.Println(n);break};s:="abc";fmt.Println((len)(s))}\n',
                           "parenthesized builtin is not lowered with direct closed integer yield ranges and collection", b"9223372036854775807\n3\n"),
    "recurrence-capacity": (REC_HEAD + b'//go:noinline\nfunc Spare(s string)byte{ b:=[]byte(s);b[0]=7;return b[:4][3]+b[0] }\n'
                           b'func main(){for n:=range numbers(){fmt.Println(n);break};v:=Spare("a");fmt.Println(v)}\n',
                           "unmodeled slice capacity in a graph using direct closed integer yield ranges and collection", b"9223372036854775807\n7\n"),
}

def run(*args, cwd=None, env=None, check=True):
    p=subprocess.run(args,cwd=cwd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=90)
    if check and p.returncode:
        raise AssertionError((args,p.returncode,p.stdout[-2000:],p.stderr[-2000:]))
    return p

def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def tree(root):
    return {str(p.relative_to(root)):sha(p) for p in root.rglob("*") if p.is_file()}

def main():
    assert len(sys.argv) in (4,5), "verify-gbe-closed-int-yield.py OLD NEW PINNED_UPSTREAM [EVIDENCE]"
    before,after,upstream=(Path(x).resolve(strict=True) for x in sys.argv[1:4])
    evidence=Path(sys.argv[4]).absolute() if len(sys.argv)==5 else None
    assert evidence is None or not(evidence.exists() or evidence.is_symlink())
    # The exact pre-repair #251 compiler can witness the method-name
    # collision independently from the older whole-lesson baseline.
    named_before=Path(os.environ.get("RG_CLOSED_INT_YIELD_NAMED_BASELINE",str(before))).resolve(strict=True)
    original=upstream/"examples"/"range-over-iterators"/FILE
    assert sha(original)==SHA and run("git","hash-object","--no-filters",str(original)).stdout.strip().decode()==BLOB
    env=dict(os.environ)
    for name in ("GOROOT","GOCACHEPROG","GODEBUG","GOCOMPILEDEBUG","GOTMPDIR","GOTOOLDIR"):
        env.pop(name,None)
    env.update(GOENV="off",GOWORK="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
               GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOSUMDB="off",GOPROXY="off",GOMAXPROCS="1",
               GOTELEMETRY="off",RUSTUP_AUTO_INSTALL="0")
    if cache:=env.get("RG_CLOSED_INT_YIELD_GOCACHEPROG"):
        env["GOCACHEPROG"]=cache
    assert run("go","version",env=env).stdout.split()[2:4]==[b"go1.26.3",b"linux/amd64"]
    for c in (before,after,named_before):
        assert run("go","version","-m",str(c),env=env).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    rust=Path(run("rustc","--print","sysroot",env=env).stdout.decode().strip())/"bin"
    assert run(str(rust/"rustc"),"--version",env=env).stdout.split()[1]==b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rg-closed-int-yield-") as td:
        t=Path(td); tools=t/"tools";tools.mkdir(); home=t/"home";home.mkdir()
        for a in ("cargo","rustc","rustdoc"):
            (tools/a).symlink_to((rust/a).resolve(strict=True))
        for a in ("cc","gcc","as","ar","ld"):
            (tools/a).symlink_to(Path(shutil.which(a,path=env["PATH"])).resolve(strict=True))
        renv={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(home/"cargo"),"CARGO_INCREMENTAL":"0",
              "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        assert shutil.which("go",path=renv["PATH"]) is None
        ledger={"upstream":PIN,"old":sha(before),"named_old":sha(named_before),"new":sha(after),"cases":{}}
        inputs=[("original",original.read_bytes(),ORIGINAL),("lazy-controls",LINK_CONTROL,CONTROL),
                ("named-lazy-controls",NAMED_LINK_CONTROL,CONTROL)]
        inputs += [(x,data,want) for x,(data,_,want) in DENY.items()]
        for slug,data,want in inputs:
            w=t/slug;w.mkdir();src=w/"go";src.mkdir();fn=FILE if slug=="original" else "source.go"
            leaf=src/fn;leaf.write_bytes(data)
            (src/"go.mod").write_text(f"module example.invalid/intyield/{slug}\n\ngo 1.26.3\n")
            app=w/"golang"
            run("go","build","-p","1","-buildvcs=false","-o",str(app),".",cwd=src,env=env)
            oracle=run(str(app),cwd=w,env={})
            assert oracle.stdout==want and not oracle.stderr,(slug,oracle.stdout,oracle.stderr)
            out=w/"rust"
            def emit(dst,compiler=after,check=True):
                return run(str(compiler),"translate","--source",str(src),"--package",".","--tests","omit",
                           "--postprocess","none","--out",str(dst),check=check,env=env)
            def atomic(p,dst,detail):
                assert p.returncode==2 and not(dst.exists() or dst.is_symlink()),p
                d=json.loads(p.stderr or p.stdout)
                assert d["code"]=="unsupported" and d["path"]==fn and detail in d["detail"],d
                return d
            if slug in DENY:
                ledger["cases"][slug]=atomic(emit(out,check=False),out,DENY[slug][1])
                continue
            if slug=="original":
                old=w/"old"
                d=atomic(emit(old,before,False),old,"generic function values are not lowered")
                assert d["line"]==88 and d["detail"]=="generic function values are not lowered",d
                ledger["baseline"]=d
            if slug=="named-lazy-controls":
                old=w/"old"
                detail="checked generic linked List[int] requires exact typed Push and AllElements bodies"
                d=atomic(emit(old,named_before,False),old,detail)
                assert d["detail"]==detail,d
                ledger["named_lazy_baseline"]=d
            emit(out)
            repeat=w/"repeat";emit(repeat);assert tree(repeat)==tree(out)
            manifest=json.loads((out/"go2rust-manifest.json").read_text())["files"]
            assert len(manifest)==1 and manifest[0]["go"]==fn and manifest[0]["sha256"]==sha(leaf)
            assert not any(out.rglob("*.go"))
            rust_text=b"\n".join(p.read_bytes() for p in out.rglob("*.rs"))
            for marker in (b".yield_iter()",b".collect_yield()",b"std::iter::from_fn",b".wrapping_add("):
                assert marker in rust_text,marker
            shutil.rmtree(src);app.unlink()
            for flags,mode in (((),"debug"),(("--release",),"release")):
                run("cargo","build","--offline","--locked","--quiet",*flags,cwd=out,env=renv)
                p=run(str(out/"target"/mode/"go2rust-output"),cwd=w,env={})
                assert p.stdout==want and not p.stderr,(slug,mode,p.stdout,p.stderr)
                shutil.rmtree(out/"target")
            (w/"stdout").write_bytes(want)
            ledger["cases"][slug]={"stdout_sha256":sha(w/"stdout"),"native":tree(out)}
            if evidence:
                dst=evidence/slug;dst.mkdir(parents=True)
                shutil.copytree(out,dst/"rust");shutil.copyfile(w/"stdout",dst/"stdout")
        if evidence:
            (evidence/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS whole pinned Range over Iterators, lazy alias/wrapping/flow controls, and six exact atomic refusals.")

if __name__=="__main__":
    main()
