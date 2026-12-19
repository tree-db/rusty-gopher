"""Native audit of closed scoped Mutex workers on unchanged Go by Example."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN="0383d41ee84bd75e07cd5603944af1613477f421"
SRC="288acf44044d532f12ead0d173a521d7a67f272f9d4ce611c90dcdcafe0221f7"
BLOB="b6e5a14d4947cefe4cb438c7bdbbf0bdcc5e9780"
RUST="bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
ALT=br'''
package main
import ( out "fmt"; std "sync" )
type Box struct {
 table map[string]int
 guard std.Mutex
}
func (p *Box) raise(k string) {
 p.guard.Lock()
 defer p.guard.Unlock()
 p.table[k]++
}
func main() {
 store:=Box{table:map[string]int{"a":9223372036854775807,"repeat":-4}}
 var all std.WaitGroup
 multiply:=func(label string, count int) { for range count { store.raise(label) } }
 all.Go(func(){multiply("a",2)})
 all.Go(func(){multiply("repeat",3)})
 all.Go(func(){multiply("repeat",5)})
 all.Go(func(){multiply("new",7)})
 all.Go(func(){multiply("omitted",0)})
 all.Go(func(){multiply("\xff",2)})
 all.Wait()
 out.Println(store.table)
}
'''
def sha(data):return hashlib.sha256(data).hexdigest()
def one(source,a,b):
    assert source.count(a)==1
    return source.replace(a,b,1)
def invoke(args,where,env,expected=0,timeout=10):
    r=subprocess.run([str(x) for x in args],cwd=where,env=env,stdin=subprocess.DEVNULL,
                     stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout,check=False)
    if expected is not None and r.returncode!=expected: raise ValueError((args[0],r.returncode,r.stdout,r.stderr))
    return r
def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("upstream",type=Path);p.add_argument("old",type=Path);p.add_argument("new",type=Path)
    p.add_argument("new_sha");p.add_argument("out",type=Path);a=p.parse_args()
    up=a.upstream.resolve(strict=True);old=a.old.resolve(strict=True);new=a.new.resolve(strict=True);dest=a.out.absolute()
    if os.path.lexists(dest) or sha(new.read_bytes())!=a.new_sha:p.error("expected exact compiler hash and new output")
    ge={k:v for k,v in os.environ.items() if k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOCACHEPROG","GOMODCACHE","GOGC","GOMEMLIMIT")}
    ge.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
              GOSUMDB="off",CGO_ENABLED="0",GOOS="linux",GOARCH="amd64",GOAMD64="v1",GOMAXPROCS="1",GOTELEMETRY="off")
    go=shutil.which("go",path=ge["PATH"]);rust=shutil.which("rustc",path=ge["PATH"])
    assert go and rust and invoke((go,"version"),up,ge).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(invoke((rust,"--print","sysroot"),up,ge).stdout.decode().strip())/"bin/rustc"
    assert sha(rust.read_bytes())==RUST
    file=up/"examples/mutexes/mutexes.go";origin=file.read_bytes()
    assert sha(origin)==SRC and invoke(("git","hash-object","--no-filters",file),up,ge).stdout.decode().strip()==BLOB
    if (up/".git").exists():assert invoke(("git","rev-parse","HEAD"),up,ge).stdout.decode().strip()==PIN
    dest.mkdir();tools=dest/"native-tools";tools.mkdir()
    for name in ("cc","gcc","as","ar","ld"):
        if tool:=shutil.which(name,path=ge["PATH"]):(tools/name).symlink_to(Path(tool).resolve())
    native={"PATH":str(tools),"HOME":str(dest),"LANG":"C.UTF-8","TZ":"UTC"}
    assert not shutil.which("go",path=native["PATH"])
    rustenv=dict(native,**({"LD_LIBRARY_PATH":ge["LD_LIBRARY_PATH"]} if "LD_LIBRARY_PATH" in ge else {}))
    positives=[("original","mutexes.go",origin),("overlap-raw-wrap","main.go",ALT)]
    negatives=[
      ("capture-alias",one(ALT,b'multiply:=func',b'alias:=&store\n multiply:=func').replace(b"store.raise(label)",b"alias.raise(label)",1)),
      ("wrong-lock",one(ALT,b'defer p.guard.Unlock()',b'var other std.Mutex; defer other.Unlock()')),
      ("unprotected-update",one(ALT,b' defer p.guard.Unlock()',b' p.guard.Unlock()')),
      ("worker-print",one(ALT,b'all.Go(func(){multiply("a",2)})',b'all.Go(func(){out.Println("early");multiply("a",2)})')),
      ("wrong-wait",one(ALT,b' all.Wait()',b' var alternate std.WaitGroup; alternate.Wait()')),
      ("prejoin-map-read",one(ALT,b' all.Wait()\n out.Println(store.table)',b' out.Println(store.table)\n all.Wait()')),
    ]
    rows=[]
    for tag,name,source,good in [*[(n,f,s,True) for n,f,s in positives],*[(n,"main.go",s,False) for n,s in negatives]]:
        case=dest/tag;root=case/"go";root.mkdir(parents=True)
        (root/name).write_bytes(source);(root/"go.mod").write_text("module example.invalid/mutexprf\n\ngo 1.26.3\n")
        with tempfile.TemporaryDirectory(dir=case) as tmp:
            temp=Path(tmp);env=dict(ge,TMPDIR=tmp);rn=dict(native,TMPDIR=tmp);re=dict(rustenv,TMPDIR=tmp)
            goexe=temp/"go-app";out=case/"generated"
            invoke((go,"build","-p","1","-buildvcs=false","-ldflags=-s -w","-o",goexe,"."),root,env,timeout=45)
            def translate(binary,destination,flags=()):
                return invoke((binary,"translate","--source",root,"--package",".","--tests","omit","--postprocess","none","--out",destination,*flags),
                              root,env,expected=None,timeout=45)
            def refused(resp,path,where,detail):
                assert resp.returncode==2 and not resp.stdout and not os.path.lexists(path), (resp.returncode,resp.stdout,resp.stderr)
                d=json.loads(resp.stderr)
                assert d["code"]=="unsupported" and d["path"]==name and (d["line"],d["column"])==where and d["detail"]==detail,d
                return d
            ans=translate(new,out)
            if not good:
                d=refused(ans,out,(3,21),"unsupported import sync");(case/"refusal.json").write_bytes(ans.stderr);rows.append(dict(case=tag,refusal=d))
                continue
            assert ans.returncode==0 and not ans.stderr,(ans.returncode,ans.stderr)
            m=json.loads((out/"go2rust-manifest.json").read_bytes())["files"]
            assert len(m)==1 and m[0]["go"]==name and m[0]["sha256"]==sha(source)
            leaf=(out/m[0]["rust"]).read_bytes()
            assert all(x in leaf for x in (b"std::sync::Mutex::new",b"std::thread::scope",b"scope.spawn",b"shared.lock()",b".wrapping_add(1)",b"shared.into_inner()"))
            crate=next(q for q in (out/"src/main.rs",out/"src/lib.rs") if q.is_file())
            stdout=None
            for mode,flags in (("go",()),("debug",()),("release",("-C","opt-level=2"))):
                exe=goexe
                if mode!="go":
                    exe=temp/mode
                    invoke((rust,"--edition=2021","-Awarnings",*flags,crate,"-o",exe),out,re,timeout=45)
                for repeat in range(10):
                    x=invoke((exe,),case,env if mode=="go" else rn)
                    assert not x.stderr,(mode,x.stderr)
                    if stdout is None:stdout=x.stdout
                    assert x.stdout==stdout,(mode,x.stdout,stdout)
                    rows.append(dict(case=tag,mode=mode,repeat=repeat,stdout_sha256=sha(x.stdout)))
                (case/f"{mode}.stdout").write_bytes(stdout)
            if tag=="overlap-raw-wrap":
                assert stdout==b"map[a:-9223372036854775807 new:7 repeat:4 \xff:2]\n"
            if tag=="original":
                for label,binary,flags in [("predecessor",old,()),("explicit-heap",new,("--append-profile","go1.26.3-linux-amd64-v1-heap",))]:
                    target=case/label
                    where,detail=((10,2),"unsupported import sync") if label=="predecessor" else ((33,1),"closed mutex counter workers require pinned Go1.26.3 Linux amd64-v1 with default append profile")
                    d=refused(translate(binary,target,flags),target,where,detail)
                    rows.append(dict(case=label,refusal=d))
    (dest/"summary.json").write_text(json.dumps(dict(pin=PIN,source=SRC,compiler=a.new_sha,results=rows),indent=2)+"\n")

if __name__=="__main__":
    if not __debug__:raise SystemExit("Python assertions must be enabled")
    main()
