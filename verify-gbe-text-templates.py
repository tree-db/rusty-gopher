#!/usr/bin/env python3
"""Pinned unchanged Text Templates and independently chosen native render cases."""
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("verification requires assertions; remove Python -O")

PIN="0383d41ee84bd75e07cd5603944af1613477f421"
SOURCE_BLOB="ec391fde91f5dd5fa074afe23602e21879c5fb5e"
SOURCE_SHA="c814fddeb498acf5252b8d38e5528c86f282d2da99437133bf7deefb9d2a7ebe"
STOCK={
    "text/template/parse/parse.go":"b1e442c36924555be5f3b31e88d683991b1e94d4926d20269a7536e5be2df584",
    "text/template/parse/lex.go":"c9af8ace95f3bb1d8cf13e1bfbbeb72cf9b621acf09f7c000a2b9bd468ec2dd1",
    "text/template/exec.go":"ca14feb551ec536deeddfd46efdfa60d1c328e6d1b00cd5aa6ca944e379c282a",
    "text/template/template.go":"de8f0e641b4b7d8fae4cb3375fe1335280bc279d1363885db75aaa6dd5310e32",
}
HELD=br'''package main
import (out "os"; t "text/template")
func main(){
    view:=t.Must(t.New("dynamic").Parse("{{if . -}} [{{.}}] {{- else -}} (empty) {{- end}}\n"))
    root:="raw"
    tail:="\xff\x00"
    value:=root+tail
    view.Execute(out.Stdout,value)
    tail="tail"
    value=root+tail
    view.Execute(out.Stdout,value)
    value=""
    view.Execute(out.Stdout,value)

    lookup:=t.Must(t.New("lookup").Parse("{{.Name}}|{{.Other}}\n"))
    lookup.Execute(out.Stdout,struct{Name string;Other string}{Other:"second",Name:"first\xff"})
    lookup.Execute(out.Stdout,map[string]string{"Name":"from map"})

    loop:=t.Must(t.New("loop").Parse("{{range .}}{{if .}}[{{.}}]{{else}}[]{{end}}{{else}}EMPTY LIST{{end}}\n"))
    empty:=[]string{}
    loop.Execute(out.Stdout, []string{"one","","two"})
    loop.Execute(out.Stdout, empty)
    loop=t.Must(loop.Parse("new template: {{.}}\n"))
    loop.Execute(out.Stdout, -17)
    loop.Execute(out.Stdout, false)
}
'''
HELD_OUT=(b"[raw\xff\x00]\n[rawtail]\n(empty)\nfirst\xff|second\n"
          b"from map|<no value>\n[one][][two]\nEMPTY LIST\n"
          b"new template: -17\nnew template: false\n")
BASIC=br'''package main
import ("os"; "text/template")
func main() {
    x:=template.Must(template.New("base").Parse("value {{.}}\n"))
    x.Execute(os.Stdout,"sample")
}
'''
DENY={
    "builtin-function": (BASIC.replace(b"{{.}}", b'{{printf "%s" .}}'.replace(b'"',b'\\"')), b"value sample\n"),
    "dynamic-template-text": (BASIC.replace(b'x:=template.Must',b'format:="literal {{.}}\\n"; x:=template.Must').replace(b'Parse("value {{.}}\\n")', b'Parse(format)'), b"literal sample\n"),
    "wrong-writer": (BASIC.replace(b"os.Stdout",b"os.Stderr"), b""),
    "defined-root": (BASIC.replace(b'value {{.}}',b'{{define "base"}}value {{.}}\\n{{end}}'.replace(b'"',b'\\"')),b"value sample\n"),
    "escaped-handle": (BASIC.replace(b"x.Execute",b"y:=x; y.Execute"), b"value sample\n"),
    "empty-reparse": (BASIC.replace(b"x.Execute",b'x=template.Must(x.Parse(" \\n ")); x.Execute'), b"value sample\n"),
    "unproved-field": (BASIC.replace(b'{{.}}',b'{{.Missing}}').replace(b'"sample")',b'struct{Name string}{"sample"})'), b"value "),
}

def sha(data):
    return hashlib.sha256(data).hexdigest()

def run(args,env,cwd=None,check=True):
    p=subprocess.run(args,env=env,cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=45)
    assert not check or p.returncode==0,(args,p.returncode,p.stdout,p.stderr)
    return p

def observed(p):
    return p.returncode,p.stdout,p.stderr

def main():
    assert len(sys.argv)==5,"usage: verify-gbe-text-templates.py BEFORE AFTER GOBYEXAMPLE ROOT_RECEIPT"
    old,new,upstream=(Path(x).resolve(strict=True) for x in sys.argv[1:4])
    receipt=Path(sys.argv[4]).absolute()
    assert not os.path.lexists(receipt)
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
               GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",
               GOMAXPROCS="1",GOTELEMETRY="off")
    if x:=os.environ.get("RG_TEXT_TEMPLATES_GOCACHEPROG"):
        env["GOCACHEPROG"]=x
    assert run(("go","version"),env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    goroot=Path(run(("go","env","GOROOT"),env).stdout.decode().strip())
    for name,digest in STOCK.items():
        assert sha((goroot/"src"/name).read_bytes())==digest
    rust=Path(run(("rustc","--print","sysroot"),env).stdout.decode().strip())/"bin"
    assert run((rust/"rustc","--version"),env).stdout.split()[1]==b"1.93.1"
    f=upstream/"examples"/"text-templates"/"text-templates.go"; original=f.read_bytes()
    assert sha(original)==SOURCE_SHA
    assert run(("git","hash-object","--no-filters",f),env).stdout.strip().decode()==SOURCE_BLOB
    if (upstream/".git").exists():
        assert run(("git","rev-parse","HEAD"),env,cwd=upstream).stdout.strip().decode()==PIN
    ledger={"upstream":PIN,"source_sha256":SOURCE_SHA,"source_blob":SOURCE_BLOB,"stock_sha256":STOCK,
            "before_sha256":sha(old.read_bytes()),"after_sha256":sha(new.read_bytes()),"cases":{},"refusals":{}}
    receipt.mkdir()
    with tempfile.TemporaryDirectory(prefix="rg-gbe-text-templates-verify-") as td:
        work=Path(td); tools=work/"bin"; tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(Path(shutil.which(n,path=env["PATH"])).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        native={"PATH":str(tools),"HOME":td,"CARGO_HOME":td+"/cargo","CARGO_INCREMENTAL":"0",
                "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        def emit(compiler,src,out,extra=(),check=True):
            return run((compiler,"translate","--source",src,"--package",".","--tests","omit",
                        "--postprocess","none","--out",out,*extra),env,cwd=src,check=check)
        def refuse(compiler,src,out,name,extra=()):
            p=emit(compiler,src,out,extra,False)
            assert p.returncode==2 and not os.path.lexists(out),(p.returncode,p.stdout,p.stderr)
            d=json.loads(p.stderr)
            assert d["code"]=="unsupported" and d["path"]==name,d
            return d
        def setup(case,name,code):
            d=work/case;d.mkdir();src=d/"source";src.mkdir()
            (src/name).write_bytes(code)
            (src/"go.mod").write_text("module example.invalid/texttemplates\n\ngo 1.26.3\n")
            go=d/"reference"
            run(("go","build","-p","1","-buildvcs=false","-o",go,"."),env,cwd=src)
            return d,src,go
        def emitted(root):
            return {str(p.relative_to(root)):sha(p.read_bytes()) for p in root.rglob("*") if p.is_file()}
        for case,name,code in (
            ("original","text-templates.go",original),
            ("held-out-runtime","main.go",HELD),
        ):
            d,src,go=setup(case,name,code)
            wanted=observed(run((go,),{},cwd=d))
            assert wanted[0]==0 and not wanted[2]
            if case=="original":
                ledger["refusals"]["before"]=refuse(old,src,d/"old",name)
                diag=refuse(new,src,d/"heap",name,("--append-profile","go1.26.3-linux-amd64-v1-heap"))
                assert diag["detail"]=="closed native stock text/template requires pinned Go1.26.3 Linux amd64-v1 with default append profile",diag
                ledger["refusals"]["explicit-heap"]=diag
            else:
                assert wanted[1]==HELD_OUT,wanted
            generated=d/"rust"; second=d/"again"
            emit(new,src,generated); emit(new,src,second)
            hashes=emitted(generated)
            assert hashes==emitted(second) and "src/go_text_templates.rs" in hashes
            body=(generated/"src/ported"/(Path(name).stem+".rs")).read_bytes()
            assert b"tpl::execute(" in body and b"_G_TEMPLATE_" in body
            if case=="held-out-runtime":
                assert body.count(b"tpl::concat(")==2 and b"tpl::Op::Range(" in body
            manifest=json.loads((generated/"go2rust-manifest.json").read_text())["files"]
            assert len(manifest)==1 and manifest[0]["go"]==name and manifest[0]["sha256"]==sha(code)
            shutil.rmtree(src);shutil.rmtree(second);go.unlink()
            for profile in ("debug","release"):
                flags=("--release",) if profile=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*flags),native,cwd=generated)
                got=observed(run((generated/"target"/profile/"go2rust-output",),{},cwd=d))
                assert got==wanted,(case,profile,got,wanted)
                shutil.rmtree(generated/"target")
            dest=receipt/case;dest.mkdir();shutil.copytree(generated,dest/"rust")
            (dest/"stdout").write_bytes(wanted[1])
            ledger["cases"][case]={"stdout_sha256":sha(wanted[1]),"rust":hashes}
        for case,(code,wanted) in DENY.items():
            d,src,go=setup(case,"main.go",code)
            expected_stderr=b"value sample\n" if case=="wrong-writer" else b""
            assert observed(run((go,),{},cwd=d))==(0,wanted,expected_stderr)
            ledger["refusals"][case]=refuse(new,src,d/"reject","main.go")
    (receipt/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS unchanged Text Templates, dynamic data, exact Go/Rust streams and closed atomic refusals.")

if __name__=="__main__":
    main()
