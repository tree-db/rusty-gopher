"""Check pinned URL Parsing pure adapters, never making a network request."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN="0383d41ee84bd75e07cd5603944af1613477f421"
PROFILE="pure literal URL parsing requires pinned default Go1.26.3 Linux amd64-v1 URL settings"
SOURCE="ed41edf3e8072641decebd21569e90ae5281771533c481c3b127d24e085bd2f5"
BLOB="f7590f1356a34800a999e2aa02ff9dd0a5450d02"
RUST="bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d"
OLD=b'"postgres://user:pass@host.com:5432/path?k=v#f"'
RAW=br'''package main
import ( output "fmt"; address "net"; uri "net/url" )
func main() {
 constSelfNotUsed := "postgres://a%2Bb:p%40ss@[fe80::1%25zone]:5555/caf%C3%A9%2Fx?k=one&k=two&space+key=a+b&raw=%FF&bad=%ZZ&drop;x=y&encoded=%3B&bare#fr%C3%A4g"
 node, failure := uri.Parse(constSelfNotUsed)
 if failure != nil { panic(failure) }
 output.Println(node.User)
 output.Println(node.User.Username())
 second, _ := node.User.Password()
 output.Println(second)
 first, last, _ := address.SplitHostPort(node.Host)
 output.Println(first)
 output.Println(last)
 output.Println(node.Path)
 output.Println(node.Fragment)
 q, _ := uri.ParseQuery(node.RawQuery)
 output.Println(q)
 output.Println(q["k"][1])
 output.Println(q["raw"][0])
}
'''

def digest(x):
    return hashlib.sha256(x).hexdigest()

def replace(source,old,new):
    assert source.count(old)==1
    return source.replace(old,new,1)

def run(cmd,cwd,env,lim=10,expected=0):
    p=subprocess.run(list(map(str,cmd)),cwd=cwd,env=env,stdin=subprocess.DEVNULL,
        stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=lim,check=False)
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
    upstream=z.upstream.resolve(strict=True);old=z.old.resolve(strict=True);new=z.new.resolve(strict=True)
    out=z.out.absolute()
    if os.path.lexists(out) or digest(new.read_bytes())!=z.new_sha:
        a.error("expected exact compiler and absent output directory")
    src=upstream/"examples/url-parsing/url-parsing.go"; original=src.read_bytes()
    assert digest(original)==SOURCE
    ge={k:v for k,v in os.environ.items() if k in (
       "PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOCACHEPROG","GOMODCACHE","GOGC","GOMEMLIMIT")}
    ge.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
        GOPROXY="off",GOSUMDB="off",CGO_ENABLED="0",GOOS="linux",GOARCH="amd64",
        GOAMD64="v1",GOMAXPROCS="1",GOTELEMETRY="off")
    go=shutil.which("go",path=ge["PATH"]); wrapper=shutil.which("rustc",path=ge["PATH"])
    assert go and wrapper and run((go,"version"),upstream,ge).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(run((wrapper,"--print","sysroot"),upstream,ge).stdout.decode().strip())/"bin/rustc"
    assert digest(rust.read_bytes())==RUST
    assert run(("git","hash-object","--no-filters",src),upstream,ge).stdout.decode().strip()==BLOB
    if (upstream/".git").exists():
        assert run(("git","rev-parse","HEAD"),upstream,ge).stdout.decode().strip()==PIN
    out.mkdir();native_tools=out/"native-tools";native_tools.mkdir()
    for name in ("cc","gcc","as","ld","ar"):
        if exe:=shutil.which(name,path=ge["PATH"]):
            (native_tools/name).symlink_to(Path(exe).resolve())
    ne={"PATH":str(native_tools),"HOME":str(out),"LANG":"C.UTF-8","TZ":"UTC"}
    assert not shutil.which("go",path=ne["PATH"])
    re=dict(ne,**({"LD_LIBRARY_PATH":ge["LD_LIBRARY_PATH"]} if "LD_LIBRARY_PATH" in ge else {}))
    noport=replace(original,OLD,b'"postgres://example.invalid/path?k=#f"')
    emptyport=replace(original,OLD,b'"postgres://host.example:/path?k=z"')
    positives=[("original","url-parsing.go",original),("raw-alias","main.go",RAW),
               ("no-user-no-port","main.go",noport),("explicit-empty-port","main.go",emptyport)]
    negatives=[
     ("missing-key",replace(RAW,b'q["raw"][0]',b'q["missing"][0]'),""),
     ("out-of-range",replace(RAW,b'q["k"][1]',b'q["k"][2]'),""),
     ("dynamic-index",replace(RAW,b'q["k"][1]',b'q["k"][-1+len(q)-len(q)]'),""),
     ("dynamic-url",replace(RAW,b'uri.Parse(constSelfNotUsed)',b'uri.Parse(constSelfNotUsed[:len(constSelfNotUsed)])'),""),
     ("escaping-url",replace(RAW,b'output.Println(node.Path)',b'output.Println(node)'),""),
     ("observed-error",replace(RAW,b'q, _ := uri.ParseQuery(node.RawQuery)',b'q, qe := uri.ParseQuery(node.RawQuery); output.Println(qe)'),""),
     ("profile",RAW,"godebug urlmaxqueryparams=1\n"),
    ]
    rows=[]
    for label,filename,code,positive,opts in [
        *[(n,f,c,True,"") for n,f,c in positives],*[(n,"main.go",c,False,o) for n,c,o in negatives],
    ]:
        case=out/label; root=case/"src"; root.mkdir(parents=True)
        (root/filename).write_bytes(code);(root/"go.mod").write_text("module example.invalid/lexurlproof\n\ngo 1.26.3\n"+opts)
        with tempfile.TemporaryDirectory(dir=case) as t:
            tmp=Path(t); env=dict(ge,TMPDIR=t); native=dict(ne,TMPDIR=t); rustenv=dict(re,TMPDIR=t)
            binary=tmp/"actual-go"
            run((go,"build","-p","1","-buildvcs=false","-ldflags=-s -w","-o",binary,"."),root,env,45)
            generated=case/"generated"
            def translate(c,target,extra=()):
                return run((c,"translate","--source",root,"--package",".","--tests","omit",
                    "--postprocess","none","--out",target,*extra),root,env,45,None)
            def refused(resp,target):
                assert resp.returncode==2 and not resp.stdout and not os.path.lexists(target)
                why=json.loads(resp.stderr)
                assert why["code"]=="unsupported" and why["path"]==filename and why["line"] and why["column"],why
                return why
            result=translate(new,generated)
            if not positive:
                row=refused(result,generated)
                assert row["detail"]==(PROFILE if label=="profile" else "unsupported import net"),row
                (case/"refusal.json").write_bytes(result.stderr)
                rows.append(dict(case=label,diagnostic=row))
                continue
            assert result.returncode==0 and not result.stderr,(result.returncode,result.stderr)
            manifest=json.loads((generated/"go2rust-manifest.json").read_bytes())
            assert len(manifest["files"])==1 and manifest["files"][0]["go"]==filename
            assert manifest["files"][0]["sha256"]==digest(code)
            leaf=(generated/manifest["files"][0]["rust"]).read_bytes()
            assert all(x in leaf for x in (b"lex::split_host_port(",b"lex::parse_query(",b"lex::value_at(")),leaf
            reference=run((binary,),case,env);assert not reference.stderr
            if label=="raw-alias":
                assert b"raw:[\xff]" in reference.stdout and b"\n\xff\n" in reference.stdout
            (case/"go.stdout").write_bytes(reference.stdout)
            crate=next(p for p in (generated/"src/main.rs",generated/"src/lib.rs") if p.is_file())
            for mode,flags in [("debug",()),("release",("-C","opt-level=2"))]:
                exe=tmp/mode
                run((rust,"--edition=2021","-Awarnings",*flags,crate,"-o",exe),generated,rustenv,45)
                result=run((exe,),case,native);assert not result.stderr and result.stdout==reference.stdout
                (case/f"{mode}.stdout").write_bytes(result.stdout)
                rows.append(dict(case=label,profile=mode,stdout_sha256=digest(result.stdout)))
            if label=="original":
                for reason,c,target,flags in [
                    ("predecessor",old,case/"old-red",()),
                    ("explicit-heap",new,case/"heap-red",("--append-profile","go1.26.3-linux-amd64-v1-heap")),
                ]:
                    row=refused(translate(c,target,flags),target)
                    assert row["detail"]==(PROFILE if flags else "unsupported import net"),row
                    rows.append(dict(case=reason,diagnostic=row))
                for mode in ("debug","release"):
                    for setting in ("urlmaxqueryparams=1","urlmaxqueryparams=,urlmaxqueryparams=1"):
                        rejected=run((tmp/mode,),case,dict(native,GODEBUG=setting),expected=2)
                        assert not rejected.stdout and b"unsupported Go URL query limit override" in rejected.stderr
                    allowed=run((tmp/mode,),case,dict(native,GODEBUG="urlmaxqueryparams=1,urlmaxqueryparams="))
                    assert not allowed.stderr and allowed.stdout==reference.stdout
                    rows.append(dict(case="runtime-profile",profile=mode,refusals=2,empty_last_override=True))
                tester=tmp/"unit"
                run((rust,"--edition=2021","-Awarnings","--test",generated/"src/go_pure_url.rs","-o",tester),generated,rustenv,45)
                unit=run((tester,),case,native)
                assert b"2 passed; 0 failed" in unit.stdout
                (case/"runtime.stdout").write_bytes(unit.stdout)
    (out/"summary.json").write_text(json.dumps(dict(pin=PIN,source=SOURCE,compiler=z.new_sha,rows=rows),indent=2)+"\n")

if __name__=="__main__":
    if not __debug__: raise SystemExit("Python assertions must be enabled")
    main()
