"""Exact native-compiler witness for raw-byte ASCII TrimRight."""
import argparse,hashlib,json,os,shutil,subprocess,tempfile
from pathlib import Path
GOOD=br'''package main
import (
 out "fmt"
 cut "strings"
)
func observed() string {
 out.Println("operand once")
 return "\xffx\x00\n\x00"
}
func main(){
 out.Println(cut.TrimRight(observed(), "\x00\n"))
 out.Println(cut.TrimRight("\xff\xc0x\xff\n\n", "\n"))
 out.Println(cut.TrimRight("\n\n", "\n"))
 out.Println(cut.TrimRight("no match\x00", "\n"))
 out.Println(cut.TrimRight("aAbaAba", "aAb"))
 out.Println(cut.TrimRight("", ""))
 out.Println(cut.TrimRight("\xff", ""))
}
'''
BAD={
"unicode":br'''package main
import ("fmt";"strings")
func main(){fmt.Println(strings.TrimRight("abc\u00b5","\u00b5"))}
''',
"dynamic":br'''package main
import ("fmt";"strings")
func do(s,c string) string {return strings.TrimRight(s,c)}
func main(){fmt.Println(do("abc","c"))}
''',
}
EXPECTED=b"operand once\n\xffx\n\xff\xc0x\xff\n\nno match\x00\n\n\n\xff\n"
def run(args,cwd,env,expect=0):
 r=subprocess.run(list(map(str,args)),cwd=cwd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=40)
 if expect is not None and r.returncode!=expect: raise ValueError((args,r.returncode,r.stdout,r.stderr))
 return r
def sha(b):return hashlib.sha256(b).hexdigest()
def main():
 p=argparse.ArgumentParser(description=__doc__)
 p.add_argument("compiler",type=Path);p.add_argument("out",type=Path)
 a=p.parse_args();compiler=a.compiler.resolve(strict=True);out=a.out.absolute()
 assert not os.path.lexists(out)
 ge={k:v for k,v in os.environ.items() if k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOCACHEPROG","GOMODCACHE","GOMEMLIMIT","GOGC")}
 ge.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",CGO_ENABLED="0",GOOS="linux",GOARCH="amd64",GOAMD64="v1",GOMAXPROCS="1",GOTELEMETRY="off")
 go=shutil.which("go",path=ge["PATH"]);rw=shutil.which("rustc",path=ge["PATH"])
 assert go and rw and run((go,"version"),compiler.parent,ge).stdout.strip()==b"go version go1.26.3 linux/amd64"
 rust=Path(run((rw,"--print","sysroot"),compiler.parent,ge).stdout.decode().strip())/"bin/rustc"
 assert b"rustc 1.93.1 " in run((rust,"--version"),compiler.parent,ge).stdout
 out.mkdir();tools=out/"tools";tools.mkdir()
 for name in ("cc","gcc","as","ar","ld"):
  if t:=shutil.which(name,path=ge["PATH"]):(tools/name).symlink_to(t)
 native=dict(PATH=str(tools),HOME=str(out),LANG="C.UTF-8",TZ="UTC")
 assert not shutil.which("go",path=native["PATH"])
 re=dict(native,**({"LD_LIBRARY_PATH":ge["LD_LIBRARY_PATH"]} if "LD_LIBRARY_PATH" in ge else {}))
 rows={}
 for case,source in [("raw",GOOD),*BAD.items()]:
  d=out/case;src=d/"go";src.mkdir(parents=True);(src/"main.go").write_bytes(source)
  (src/"go.mod").write_text("module example.invalid/ascii-trim\n\ngo 1.26.3\n")
  with tempfile.TemporaryDirectory(dir=d) as t:
   t=Path(t);gen=d/"generated"; gold=t/"go-ref"; g=dict(ge,TMPDIR=str(t))
   run((go,"build","-p","1","-buildvcs=false","-ldflags=-s -w","-o",gold,"."),src,g)
   q=run((compiler,"translate","--source",src,"--package",".","--tests","omit","--postprocess","none","--out",gen),src,g,None)
   if case!="raw":
    assert q.returncode==2 and not q.stdout and not os.path.lexists(gen),(case,q.returncode,q.stderr)
    z=json.loads(q.stderr);assert z["code"]=="unsupported" and z["path"]=="main.go" and z["detail"]=="TrimRight requires a constant ASCII cutset",z
    (d/"refusal.json").write_bytes(q.stderr);rows[case]=z;continue
   assert q.returncode==0 and not q.stderr,q.stderr
   outgo=run((gold,),d,native);assert outgo.stdout==EXPECTED and not outgo.stderr,outgo.stdout
   (d/"go.stdout").write_bytes(outgo.stdout)
   for mode,flags in [("debug",()),("release",("-C","opt-level=2"))]:
    exe=t/mode
    run((rust,"--edition=2021","-Awarnings",*flags,gen/"src/main.rs","-o",exe),gen,dict(re,TMPDIR=str(t)))
    z=run((exe,),d,native);assert z.stdout==outgo.stdout and not z.stderr,z.stdout
    (d/f"{mode}.stdout").write_bytes(z.stdout);rows[mode]=sha(z.stdout)
 (out/"summary.json").write_text(json.dumps(rows,indent=2)+"\n")
if __name__=="__main__":
 if not __debug__:raise SystemExit("requires assertions")
 main()
