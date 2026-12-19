"""Compare the unchanged environment lesson and independent source against actual Go.
Every subprocess sample receives a scrubbed, synthetic environment.
"""
import argparse, hashlib, json, os, shutil, subprocess, tempfile
from pathlib import Path

PIN="0383d41ee84bd75e07cd5603944af1613477f421"
SRC="1c8d6019811e77ed15c09a95913e3e60361382c6a8255af2c7a7c4ce3c522f21"
ALT=br'''package main
import ( out "fmt"; process "os"; words "strings" )
func main(){
 out.Println("before:",process.Getenv("BAR"),process.Getenv(""),process.Getenv("MISSING"))
 process.Setenv("BAR","left=right")
 process.Setenv("NEW","\xff raw")
 process.Setenv("BAR","last")
 out.Println("after:",process.Getenv("BAR"),process.Getenv("NEW"))
 for _,record:=range process.Environ(){
  p:=words.SplitN(record,"=",2)
  out.Println(p[0])
 }
 process.Setenv("tail","")
 for _,line:=range process.Environ(){
  key:=words.SplitN(line,"=",2)
  out.Println(key[0])
 }
}
'''
LAUNCH=r'''#include <stdio.h>
#include <unistd.h>
int main(int argc,char **argv) {
  char *ordinary[]={"ZZ=last","BAR=x=y","FOO=old","\xff=raw","EMPTY=",NULL};
  char *raw[]={"ZZ=last","BAR=first","BARE","FOO=old","BAR=dup","=raw","=x=y","","\xff=raw","EMPTY=",NULL};
  char *bare[]={"FOO","ZZ=last","BAR=","EMPTY=",NULL};
  char *none[]={NULL};
  char **profiles[]={ordinary,raw,bare,none};
  if(argc!=3||argv[1][0]<'0'||argv[1][0]>'3'||argv[1][1]!='\0')return 64;
  char *args[]={argv[2],NULL};
  execve(args[0],args,profiles[argv[1][0]-'0']);
  perror("execve");return 125;
}
'''

def sha(raw): return hashlib.sha256(raw).hexdigest()
def run(args,where,env,expected=0,timeout=30):
    p=subprocess.run(list(map(str,args)),cwd=where,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout)
    if expected is not None and p.returncode!=expected: raise ValueError((args,p.returncode,p.stdout,p.stderr))
    return p
def mutate(a,b):
    assert ALT.count(a)==1,a
    return ALT.replace(a,b)

def main():
    a=argparse.ArgumentParser(description=__doc__)
    a.add_argument("upstream",type=Path);a.add_argument("old",type=Path);a.add_argument("new",type=Path);a.add_argument("new_sha");a.add_argument("out",type=Path);o=a.parse_args()
    up=o.upstream.resolve(strict=True); old=o.old.resolve(strict=True); new=o.new.resolve(strict=True); out=o.out.absolute()
    if os.path.lexists(out) or sha(new.read_bytes())!=o.new_sha:a.error("exact compiler and new output required")
    ge={k:v for k,v in os.environ.items() if k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOCACHEPROG","GOMODCACHE","GOMEMLIMIT","GOGC")}
    ge.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
              CGO_ENABLED="0",GOOS="linux",GOARCH="amd64",GOAMD64="v1",GOMAXPROCS="1",GOTELEMETRY="off")
    go=shutil.which("go",path=ge["PATH"]); rw=shutil.which("rustc",path=ge["PATH"]); cc=shutil.which("cc",path=ge["PATH"])
    assert go and rw and cc and run((go,"version"),up,ge).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(run((rw,"--print","sysroot"),up,ge).stdout.decode().strip())/"bin/rustc"
    assert b"rustc 1.93.1 " in run((rust,"--version"),up,ge).stdout
    file=up/"examples/environment-variables/environment-variables.go";source=file.read_bytes()
    assert sha(source)==SRC
    if (up/".git").exists():assert run(("git","rev-parse","HEAD"),up,ge).stdout.decode().strip()==PIN
    out.mkdir(); tools=out/"native-tools";tools.mkdir()
    for name in ("cc","gcc","as","ar","ld"):
        if tool:=shutil.which(name,path=ge["PATH"]): (tools/name).symlink_to(tool)
    native={"PATH":str(tools),"HOME":str(out),"LANG":"C.UTF-8","TZ":"UTC"}
    assert not shutil.which("go",path=native["PATH"])
    re=dict(native,**({"LD_LIBRARY_PATH":ge["LD_LIBRARY_PATH"]} if "LD_LIBRARY_PATH" in ge else {}))
    (out/"launch.c").write_text(LAUNCH)
    negatives=[
      ("bad-key",mutate(b'process.Setenv("NEW","\\xff raw")',b'process.Setenv("BAD=KEY","\\xff raw")')),
      ("go-runtime-control",mutate(b'process.Setenv("BAR","last")',b'process.Setenv("GODEBUG","gctrace=1")')),
      ("observe-error",mutate(b'process.Setenv("BAR","last")',b'e:=process.Setenv("BAR","last"); out.Println(e)')),
      ("other-split",mutate(b'words.SplitN(record,"=",2)',b'words.SplitN(record,"=",1)')),
      ("write-inside",mutate(b'out.Println(p[0])',b'process.Setenv("FOO","changed"); out.Println(p[0])')),
      ("decorative-goroutine",mutate(b'process.Setenv("BAR","last")',b'go func(){ process.Setenv("BAR","last") }()')),
      ("read-two-columns",mutate(b'out.Println(p[0])',b'out.Println(p[0],p[1])')),
    ]
    rows=[]
    with tempfile.TemporaryDirectory(dir=out) as sharedtmp:
      launcher=Path(sharedtmp)/"launcher"
      run((cc,"-O2",out/"launch.c","-o",launcher),out,ge)
      for label, name, s, valid in [("original",file.name,source,True),("aliased-repeated", "main.go",ALT,True),
                                   *[(k,"main.go",f,False) for k,f in negatives]]:
        dest=out/label; go_src=dest/"go";go_src.mkdir(parents=True)
        (go_src/name).write_bytes(s);(go_src/"go.mod").write_text("module example.invalid/envproof\n\ngo 1.26.3\n")
        with tempfile.TemporaryDirectory(dir=dest) as case_tmp:
          tmp=Path(case_tmp); gbe=dict(ge,TMPDIR=case_tmp); runenv=dict(re,TMPDIR=case_tmp)
          actual=tmp/"go"; generated=dest/"generated"
          run((go,"build","-p","1","-buildvcs=false","-ldflags=-s -w","-o",actual,"."),go_src,gbe)
          def tr(c,to,opts=()):
              return run((c,"translate","--source",go_src,"--package",".","--tests","omit","--postprocess","none","--out",to,*opts),go_src,gbe,expected=None)
          def refuses(p,where,expected):
              assert p.returncode==2 and not p.stdout and not os.path.lexists(where),(p.returncode,p.stderr)
              d=json.loads(p.stderr); assert d["code"]=="unsupported" and d["path"]==name and (d["line"],d["column"],d["detail"])==expected,d
              return d
          p=tr(new,generated)
          if not valid:
            rows.append(dict(case=label,refusal=refuses(p,generated,(2,21,"unsupported import os"))))
            (dest/"refusal.json").write_bytes(p.stderr)
            continue
          assert p.returncode==0 and not p.stderr,(p.returncode,p.stderr)
          leafs=json.loads((generated/"go2rust-manifest.json").read_bytes())["files"]
          assert len(leafs)==1 and leafs[0]["go"]==name and leafs[0]["sha256"]==sha(s)
          leaf=(generated/leafs[0]["rust"]).read_bytes()
          assert b"Environment::capture()" in leaf and b"env.set(" in leaf and b"env.keys()" in leaf
          go_rows=[]
          for j in range(4):
            q=run((launcher,j,actual),dest,{})
            assert not q.stderr
            (dest/f"{j}.go.stdout").write_bytes(q.stdout);go_rows.append(q.stdout)
          for profile,flags in (("debug",()),("release",("-C","opt-level=2"))):
            executable=tmp/profile
            run((rust,"--edition=2021","-Awarnings",*flags,generated/"src/main.rs","-o",executable),generated,runenv)
            for j,expected in enumerate(go_rows):
                q=run((launcher,j,executable),dest,{})
                assert not q.stderr and q.stdout==expected,(label,profile,j,q.stdout,expected,q.stderr)
                (dest/f"{j}.{profile}.stdout").write_bytes(q.stdout)
                rows.append(dict(case=label,profile=profile,launch_profile=j,stdout_sha256=sha(q.stdout)))
          if label=="original":
            for slug,c,opts in [("old",old,()),("heap",new,("--append-profile","go1.26.3-linux-amd64-v1-heap",))]:
                path=dest/slug
                expected=(10,2,"unsupported import os") if slug=="old" else (14,1,"closed environment command requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
                rows.append(dict(case=slug,refusal=refuses(tr(c,path,opts),path,expected)))
    (out/"summary.json").write_text(json.dumps(dict(pin=PIN,source=SRC,compiler=o.new_sha,rows=rows),indent=2)+"\n")
if __name__=="__main__":
    if not __debug__:raise SystemExit("assertions required")
    main()
