#!/usr/bin/env python3
"""Native oracle replay for the unchanged Sorting by Functions lesson."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

if not __debug__:
    raise SystemExit("sorting verifier requires active Python assertions")

COMMIT = "0383d41ee84bd75e07cd5603944af1613477f421"
FILE = "sorting-by-functions.go"
SOURCE_DIGEST = "baa227d5e3e7cba6de49ec093dbb14050727ec48ee581d499ff599218d9cb1e6"
SOURCE_BLOB = "b30879039b2d7c5e56122a4242db0009adab2001"
SORT_SOURCES = {
    "src/slices/sort.go": "e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
    "src/slices/zsortanyfunc.go": "50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
}

def make_tape():
    # Comparable keys deliberately tie across a >50 element seam. Record
    # IDs keep these distinct; capture also sees currently moved first row.
    rows = "{" + ", ".join(
        f"{{{(13*i + i//7) % 7},{i}, \"r\\x00\\xff\"}}" for i in range(1, 73)
    ) + "}"
    return (r'''package main
import ("fmt";"cmp";"slices")

func watch(t []int, a,b,c int) {
    p:=t[0]
    t[p+1]=a
    t[p+2]=b
    t[p+3]=c
    t[0]=p+3
}
func main() {
    type entry struct{ key, id int; raw string }
    rows := []entryREPLACE_ROWS
    view := rows[1:71]
    trace := make([]int,8192)
    compare := func(a,b entry) int {
        watch(trace,a.id,b.id,view[0].id)
        return cmp.Compare(a.key,b.key)
    }
    slices.SortFunc(view,compare)
    fmt.Println(rows)
    fmt.Println(view)
    fmt.Println(compare(rows[0],rows[71]))
    slices.SortFunc(view,compare)
    fmt.Println(view)
    fmt.Println(trace[:trace[0]+1])
    var zero []entry
    slices.SortFunc(zero,compare)
    slices.SortFunc(rows[:1],compare)
    fmt.Println(zero)
}
'''.replace("REPLACE_ROWS", rows)).encode()

PRE = b'''package main
import ("cmp";"fmt";"slices")
func main() {
    x:=[]int{2,3,1}
    cmpLocal:=func(a,b int)int { return cmp.Compare(a,b) }
    slices.SortFunc(x,cmpLocal)
'''
DENY = {
    "captured-comparator": (
        PRE.replace(b"    slices.SortFunc(x,cmpLocal)\n", b"    second:=func(a,b int)int{return cmpLocal(a,b)}\n    slices.SortFunc(x,cmpLocal)\n")
        + b"    fmt.Println(second(2,1))\n}\n",
        "slices.SortFunc comparator cannot be captured by another local closure", b"1\n",
    ),
    "escape": (PRE + b'    saved:=cmpLocal; fmt.Println(saved(2,1))\n}\n', "local inline closure can only be called directly", b"1\n"),
    "rebind": (PRE + b'    cmpLocal=func(a,b int)int{return cmp.Compare(b,a)}; fmt.Println(cmpLocal(2,1))\n}\n', "local inline closure can only be called directly", b"-1\n"),
    "grouped": (PRE + b'    fmt.Println((len)(x))\n}\n', "parenthesized builtin is not lowered with lexical slices.SortFunc", b"3\n"),
    "capacity": (
        PRE + b'    fmt.Println(spare("x"))\n}\n//go:noinline\nfunc spare(s string)byte { b:=[]byte(s);b[0]=7;return b[:4][3]+b[0] }\n',
        "unmodeled slice capacity", b"7\n",
    ),
}

def run(*args, cwd=None, env=None, check=True):
    p = subprocess.run(args, cwd=cwd, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=90)
    if check and p.returncode:
        raise AssertionError((args, p.returncode, p.stdout[-3000:], p.stderr[-3000:]))
    return p

def sha(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def atomic(result, dest, name, detail, line=None):
    assert result.returncode == 2 and not (dest.exists() or dest.is_symlink()), result
    diag = json.loads(result.stderr or result.stdout)
    assert diag["code"]=="unsupported" and diag["path"]==name and detail in diag["detail"], diag
    assert line is None or line==diag["line"], diag
    return diag

def main():
    assert len(sys.argv) in (4,5), "usage: verify-gbe-sort-functions.py OLD NEW PINNED_ROOT [NEW_EVIDENCE]"
    old, new, root = (Path(v).resolve(strict=True) for v in sys.argv[1:4])
    evidence = Path(sys.argv[4]).absolute() if len(sys.argv)==5 else None
    assert evidence is None or not (evidence.exists() or evidence.is_symlink())
    full = root/"examples"/"sorting-by-functions"/FILE
    assert sha(full)==SOURCE_DIGEST and run("git","hash-object","--no-filters",str(full)).stdout.strip().decode()==SOURCE_BLOB
    env = dict(os.environ)
    for k in ("GOROOT","GOCACHEPROG","GOCOMPILEDEBUG","GODEBUG","GOTOOLDIR","GOTMPDIR"):
        env.pop(k,None)
    env.update(GOENV="off",GOWORK="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",GOTOOLCHAIN="local",
               GOFLAGS="",GOEXPERIMENT="",CGO_ENABLED="0",GOSUMDB="off",GOPROXY="off",GOMAXPROCS="1",
               GOTELEMETRY="off",RUSTUP_AUTO_INSTALL="0")
    if hook:=env.get("RG_SORT_CALLBACK_GOCACHEPROG"):
        env["GOCACHEPROG"]=hook
    assert run("go","version",env=env).stdout.split()[2:4]==[b"go1.26.3",b"linux/amd64"]
    for c in (old,new):
        assert run("go","version","-m",str(c),env=env).stdout.splitlines()[0].split()[-1]==b"go1.26.3"
    rust=Path(run("rustc","--print","sysroot",env=env).stdout.decode().strip())/"bin"
    assert run(str(rust/"rustc"),"--version",env=env).stdout.split()[1]==b"1.93.1"
    def emit(c, src, out, check=True, call_env=env):
        return run(str(c),"translate","--source",str(src),"--package",".","--tests","omit",
                   "--postprocess","none","--out",str(out),env=call_env,check=check)
    with tempfile.TemporaryDirectory(prefix="rg-go-sort-func-") as td:
        w=Path(td)
        tools=w/"tools"; tools.mkdir()
        home=w/"home"; home.mkdir()
        for t in ("cargo","rustc","rustdoc"):
            (tools/t).symlink_to((rust/t).resolve(strict=True))
        for t in ("cc","gcc","as","ar","ld"):
            (tools/t).symlink_to(Path(shutil.which(t,path=env["PATH"])).resolve(strict=True))
        rustenv={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(home/"cargo"),"CARGO_INCREMENTAL":"0",
                 "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        assert shutil.which("go",path=rustenv["PATH"]) is None
        results={"upstream":COMMIT,"compiler":{"old":sha(old),"new":sha(new)},"cases":{}}
        for slug,data in [("original",full.read_bytes()),("tape",make_tape())]+[(k,v[0]) for k,v in DENY.items()]:
            parent=w/slug; parent.mkdir()
            src=parent/"go"; src.mkdir()
            (src/"go.mod").write_text(f"module example.invalid/sort/{slug}\n\ngo 1.26.3\n")
            name=FILE if slug=="original" else "source.go"
            gp=src/name; gp.write_bytes(data)
            app=parent/"app"
            run("go","build","-buildvcs=false","-p","1","-o",str(app),".",cwd=src,env=env)
            oracle=run(str(app),cwd=parent,env={})
            assert not oracle.stderr, oracle.stderr
            out=parent/"rust"
            if slug in DENY:
                _,detail,stdout=DENY[slug]
                assert oracle.stdout==stdout,(slug,oracle.stdout)
                results["cases"][slug]=atomic(emit(new,src,out,False),out,name,detail)
                continue
            if slug=="original":
                refuse=parent/"old"
                results["baseline"]=atomic(emit(old,src,refuse,False),refuse,name,"local inline closure can only be called directly",26)
                assert oracle.stdout==b"[kiwi peach banana]\n[{TJ 25} {Jax 37} {Alex 72}]\n"
            if slug=="tape":
                lines=oracle.stdout.splitlines()
                assert len(lines)==6 and lines[-1]==b"[]" and b"r\x00\xff" in lines[0]
                trace=list(map(int,lines[4].strip(b"[]").split()))
                assert trace[0]>=200 and trace[0]+1==len(trace) and trace[0]%3==0
                results["callback_calls"]=trace[0]//3
            emit(new,src,out)
            again=parent/"repeat"; emit(new,src,again)
            def digests(p):
                return {str(x.relative_to(p)):sha(x) for x in p.rglob("*") if x.is_file()}
            assert digests(out)==digests(again)
            if slug=="original":
                shim=parent/"shim"; shim.mkdir()
                trace=parent/"workspace-profile.jsonl"
                go=(shim/"go")
                real_go=str(Path(shutil.which("go",path=env["PATH"])).resolve(strict=True))
                go.write_text(
                    f"#!{Path(sys.executable).resolve()}\n"
                    "import json,os,sys\n"
                    f"with open({str(trace)!r},'a') as out:\n"
                    "    out.write(json.dumps([sys.argv[1:],os.environ.get('GOWORK')])+chr(10))\n"
                    f"os.execv({real_go!r}, [{real_go!r}, *sys.argv[1:]])\n"
                )
                go.chmod(0o755)
                outer=parent/"go.work"
                outer.write_text("go 1.26.3\nuse ./go\n")
                work_env=dict(env,GOWORK=str(outer),PATH=str(shim)+os.pathsep+env["PATH"])
                with_workspace=parent/"workspace-rust"
                emit(new,src,with_workspace,call_env=work_env)
                assert digests(out)==digests(with_workspace)
                queries=[json.loads(line) for line in trace.read_text().splitlines()]
                profile=["env","-json","GOVERSION","GOOS","GOARCH","GOROOT"]
                assert [work for args,work in queries if args==profile]==["off"], queries
                assert any(args and args[0]=="list" and work=="off" for args,work in queries), queries
                results["workspace"]={"loader_and_sort_profile_used_off":True}
            stamp=json.loads((out/"go2rust-slices-sort-profile.json").read_text())
            assert stamp=={"go_version":"go1.26.3","go_source_sha256":SORT_SOURCES}
            assert b"checked lexical comparator or flat scalar record" in (out/"go2rust-stdlib-adapters.json").read_bytes()
            rows=json.loads((out/"go2rust-manifest.json").read_text())["files"]
            assert len(rows)==1 and rows[0]["go"]==name and rows[0]["sha256"]==sha(gp)
            assert not any(out.rglob("*.go"))
            shutil.rmtree(src); app.unlink()
            for mode,flags in (("debug",()),("release",("--release",))):
                run("cargo","build","--offline","--locked","--quiet",*flags,cwd=out,env=rustenv)
                actual=run(str(out/"target"/mode/"go2rust-output"),cwd=parent,env={})
                assert actual.stdout==oracle.stdout and not actual.stderr,(slug,mode,actual,oracle)
                shutil.rmtree(out/"target")
            (parent/"stdout").write_bytes(oracle.stdout)
            results["cases"][slug]={"stdout_sha256":sha(parent/"stdout"),"rust":digests(out)}
        if evidence:
            evidence.mkdir()
            for a in ("original","tape"):
                (evidence/a).mkdir()
                shutil.copytree(w/a/"rust",evidence/a/"rust")
                shutil.copyfile(w/a/"stdout",evidence/a/"stdout")
            (evidence/"receipt.json").write_text(json.dumps(results,indent=2,sort_keys=True)+"\n")
        print(f"Sorting by Functions matched native Go in Rust debug/release; {results['callback_calls']} exact observed trace calls and 5 atomic scope controls.")

if __name__=="__main__":
    main()
