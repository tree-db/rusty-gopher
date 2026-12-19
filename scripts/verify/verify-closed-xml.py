"""Replay unchanged Go by Example XML and a closed, independent typed record."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN="0383d41ee84bd75e07cd5603944af1613477f421"
SOURCE="f44c127fc84cbc2491665fcf2dfdb08571f925fa2072777130d9b390001c1aec"
BLOB="858a8b8c3513c383ceba8b27b1f7a6baf7b2aefe"
RUST="bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
PROFILE="closed XML record round-trip requires pinned Go1.26.3 Linux amd64-v1 with default append profile"
META=br'''
package main
import ( wire "encoding/xml"; show "fmt" )
type Entry struct {
 XMLName wire.Name `xml:"spec"`
 Seq int `xml:"counter,attr"`
 Label string `xml:"label"`
 Items []string `xml:"value"`
}
func (e Entry) String() string {
 return show.Sprintf("Label=%v count=%v list=%v %%",e.Label,e.Seq,e.Items)
}
func main(){
 left:=&Entry{Seq: -9223372036854775808,Label:"<&\"'\r\n\t\xff\x00\U0001F343"}
 left.Items=[]string{"a&b","","x\u0001y"}
 before,_:=wire.MarshalIndent(left,"","")
 show.Println(string(before))
 show.Println(wire.Header + string(before))
 var fresh Entry
 if o:=wire.Unmarshal(before,&fresh);o!=nil { panic(o) }
 show.Println(fresh)
 right:=&Entry{Seq: 9223372036854775807,Label:"other"}
 right.Items=[]string{"\U0001F642"}
 type Pair struct {
  XMLName wire.Name `xml:"pair"`
  Rows []*Entry `xml:"middle>line>spec"`
 }
 nest:=&Pair{}
 nest.Rows=[]*Entry{left,right}
 left.Label="late<&"
 before,_=wire.MarshalIndent(nest,"\t","  ")
 show.Println(string(before))
}
'''
def sha(data): return hashlib.sha256(data).hexdigest()
def one(data,a,b):
    assert data.count(a)==1
    return data.replace(a,b,1)
def run(cmd,cwd,env,expected=0,turns=12):
    p=subprocess.run([str(x) for x in cmd],cwd=cwd,env=env,stdin=subprocess.DEVNULL,
                     stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=turns,check=False)
    if expected is not None and p.returncode!=expected:
        raise ValueError((cmd[0],p.returncode,p.stdout,p.stderr))
    return p
def main():
    a=argparse.ArgumentParser(description=__doc__)
    a.add_argument("upstream",type=Path)
    a.add_argument("old",type=Path)
    a.add_argument("new",type=Path)
    a.add_argument("new_sha")
    a.add_argument("out",type=Path)
    z=a.parse_args()
    upstream=z.upstream.resolve(strict=True); old=z.old.resolve(strict=True);compiler=z.new.resolve(strict=True)
    out=z.out.absolute()
    if os.path.lexists(out) or sha(compiler.read_bytes())!=z.new_sha:a.error("expected exact compiler and a new output path")
    ge={k:v for k,v in os.environ.items() if k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOCACHEPROG","GOMODCACHE","GOGC","GOMEMLIMIT")}
    ge.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
        CGO_ENABLED="0",GOOS="linux",GOARCH="amd64",GOAMD64="v1",GOMAXPROCS="1",GOTELEMETRY="off")
    go=shutil.which("go",path=ge["PATH"]); wrapper=shutil.which("rustc",path=ge["PATH"])
    assert go and wrapper and run((go,"version"),upstream,ge).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rs=Path(run((wrapper,"--print","sysroot"),upstream,ge).stdout.decode().strip())/"bin/rustc"
    assert sha(rs.read_bytes())==RUST
    original=upstream/"examples/xml/xml.go";data=original.read_bytes()
    assert sha(data)==SOURCE and run(("git","hash-object","--no-filters",original),upstream,ge).stdout.decode().strip()==BLOB
    if (upstream/".git").exists(): assert run(("git","rev-parse","HEAD"),upstream,ge).stdout.decode().strip()==PIN
    out.mkdir(); tools=out/"native-tools"; tools.mkdir()
    for name in ("cc","gcc","as","ar","ld"):
        if exe:=shutil.which(name,path=ge["PATH"]):(tools/name).symlink_to(Path(exe).resolve())
    ne={"PATH":str(tools),"HOME":str(out),"LANG":"C.UTF-8","TZ":"UTC"}
    assert not shutil.which("go",path=ne["PATH"])
    re=dict(ne,**({"LD_LIBRARY_PATH":ge["LD_LIBRARY_PATH"]} if "LD_LIBRARY_PATH" in ge else {}))
    positives=[("original","xml.go",data),("tagged-live","main.go",META)]
    negatives=[
      ("external-xml",one(META,b"wire.Unmarshal(before,&fresh)",b'wire.Unmarshal([]byte("<spec/>"),&fresh)')),
      ("warm-decode",one(META,b'var fresh Entry',b'var fresh Entry; fresh.Label="warm"')),
      ("ambiguous-tags",one(META,b'`xml:"value"`',b'`xml:"label"`')),
      ("invalid-prefix",one(META,b'wire.MarshalIndent(left,"","")',b'wire.MarshalIndent(left,"x","")')),
      ("empty-wrapper",one(META,b'nest.Rows=[]*Entry{left,right}',b'nest.Rows=[]*Entry{}; show.Println(right)')),
      ("observed-marshal-err",one(META,b'before,_:=wire.MarshalIndent(left,"","")',b'before,err:=wire.MarshalIndent(left,"","");show.Println(err)')),
    ]
    rows=[]
    for slug,name,source,positive in [
      *[(n,f,c,True) for n,f,c in positives],*[(n,"main.go",c,False) for n,c in negatives],
    ]:
        result=out/slug; src=result/"go"; src.mkdir(parents=True)
        (src/name).write_bytes(source); (src/"go.mod").write_text("module example.invalid/closedxmlproof\n\ngo 1.26.3\n")
        with tempfile.TemporaryDirectory(dir=result) as t:
            tmp=Path(t); goenv=dict(ge,TMPDIR=t); nat=dict(ne,TMPDIR=t); rustenv=dict(re,TMPDIR=t)
            g=tmp/"go-reference"; generated=result/"generated"
            run((go,"build","-p","1","-buildvcs=false","-ldflags=-s -w","-o",g,"."),src,goenv,turns=45)
            def translate(c,target,flags=()):
                return run((c,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",target,*flags),
                    src,goenv,expected=None,turns=45)
            def refuses(p,path,detail,location):
                assert p.returncode==2 and not p.stdout and not os.path.lexists(path)
                d=json.loads(p.stderr)
                assert d["code"]=="unsupported" and d["path"]==name and (d["line"],d["column"])==location and d["detail"]==detail,d
                return d
            p=translate(compiler,generated)
            if not positive:
                diag=refuses(p,generated,"unsupported import encoding/xml",(3,10))
                (result/"refusal.json").write_bytes(p.stderr);rows.append(dict(case=slug,diagnostic=diag))
                continue
            assert p.returncode==0 and not p.stderr,(p.returncode,p.stderr)
            manifest=json.loads((generated/"go2rust-manifest.json").read_bytes())["files"]
            assert len(manifest)==1 and manifest[0]["go"]==name and manifest[0]["sha256"]==sha(source)
            rust_src=(generated/manifest[0]["rust"]).read_bytes()
            assert all(k in rust_src for k in (b"xr::marshal(",b"xr::unmarshal_own(",b"xr::marshal_path(",b"xr::describe("))
            exec_go=run((g,),result,goenv); assert not exec_go.stderr
            (result/"go.stdout").write_bytes(exec_go.stdout)
            if slug=="tagged-live":
                assert b"late&lt;&amp;" in exec_go.stdout and b"\xef\xbf\xbd\xef\xbf\xbd" in exec_go.stdout
                assert b"-9223372036854775808" in exec_go.stdout and b"9223372036854775807" in exec_go.stdout
            crate=next(q for q in (generated/"src/main.rs",generated/"src/lib.rs") if q.is_file())
            for mode,flags in (("debug",()),("release",("-C","opt-level=2"))):
                exe=tmp/mode
                run((rs,"--edition=2021","-Awarnings",*flags,crate,"-o",exe),generated,rustenv,turns=45)
                p=run((exe,),result,nat)
                assert not p.stderr and p.stdout==exec_go.stdout,(slug,mode,p.stdout,exec_go.stdout)
                (result/f"{mode}.stdout").write_bytes(p.stdout)
                rows.append(dict(case=slug,profile=mode,stdout_sha256=sha(p.stdout)))
            if slug=="original":
                prev=result/"old-refused"
                why=refuses(translate(old,prev),prev,"unsupported import encoding/xml",(7,2))
                rows.append(dict(case="old",diagnostic=why))
                heap=result/"heap-refused"
                why=refuses(translate(compiler,heap,("--append-profile","go1.26.3-linux-amd64-v1-heap")),heap,PROFILE,(30,1))
                rows.append(dict(case="heap",diagnostic=why))
                test=tmp/"closed-xml-unit"
                run((rs,"--edition=2021","-Awarnings","--test",generated/"src/go_closed_xml.rs","-o",test),generated,rustenv,turns=45)
                p=run((test,),result,nat)
                assert b"2 passed; 0 failed" in p.stdout
                (result/"runtime.stdout").write_bytes(p.stdout)
    (out/"summary.json").write_text(json.dumps(dict(pin=PIN,source=SOURCE,compiler=z.new_sha,rows=rows),indent=2)+"\n")

if __name__=="__main__":
    if not __debug__:raise SystemExit("Python assertions must be enabled")
    main()
