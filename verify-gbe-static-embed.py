#!/usr/bin/env python3
"""Unchanged Go by Example Embed Directive and private raw-asset guard controls."""
import hashlib,json,os,shutil,subprocess,sys,tempfile
from pathlib import Path
if not __debug__:
    raise SystemExit("embed verifier requires active assertions")
PIN="0383d41ee84bd75e07cd5603944af1613477f421"
ORIGINAL="embed-directive.go"
PINS={
 ORIGINAL:("b545b105a85336f736e09378923d13bba8e57712d32ddcd9d8bd38dbf1082667","2350138f244f2ba79c88aa5ef492611449805be6"),
 "folder/file1.hash":("181210f8f9c779c26da1d9b2075bde0127302ee0e3fca38c9a83f5b1dd8e5d3b","190a18037c64c43e6b11489df4bf0b9eb6d2c9bf"),
 "folder/file2.hash":("cdfba543ee8ef7fdb3d8b587648cc22dd792bbd6272cc5447307c7c106c2374c","8d38505c168687ee1b42c6b49f30d45468ab5638"),
 "folder/single_file.txt":("1ff203466e9f61d80b34170e88e22f7de355fd504313c905c1bef12c7ac14960","606d5970aae7d073435e47680a26ef27a9581556"),
}
SYN=br'''package main
import asset "embed"
//go:embed files/example.dat
var literal string
//go:embed files/second.dat
var binary []byte
//go:embed files/*.dat
var fs asset.FS
func main(){
 print("prefix:")
 print(literal)
 print(string(binary))
 payload,_:=fs.ReadFile("files/second.dat")
 print(string(payload))
}
'''
SYN_ASSETS={"files/example.dat":b"\x00\xffA\n","files/second.dat":b"B\x80\x00"}
DENY={
 "mutation":SYN.replace(b'print(literal)',b'binary[0]=3; print(literal)'),
 "missing":SYN.replace(b'fs.ReadFile("files/second.dat")',b'fs.ReadFile("files/missing.dat")'),
 "observed-error":SYN.replace(b'payload,_:=',b'payload,err:=').replace(b'print(string(payload))',b'print(string(payload)); if err!=nil { print("bad") }'),
 "opaque-fs":SYN.replace(b'payload,_:=',b'other:=fs; payload,_:=').replace(b'fs.ReadFile',b'other.ReadFile'),
}
def sha(data):return hashlib.sha256(data).hexdigest()
def run(args,env,cwd=None,check=True):
    p=subprocess.run(args,env=env,cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=60)
    assert not check or p.returncode==0,(args,p.returncode,p.stdout,p.stderr)
    return p
def main():
    assert len(sys.argv) in (4,5)
    old,new,up=(Path(x).resolve(strict=True) for x in sys.argv[1:4])
    out=Path(sys.argv[4]).absolute() if len(sys.argv)==5 else None
    assert out is None or not os.path.lexists(out)
    env={k:os.environ[k] for k in ("PATH","HOME","GOCACHE","GOMODCACHE","LD_LIBRARY_PATH") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",GOSUMDB="off",
               GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    if p:=os.environ.get("RG_STATIC_EMBED_GOCACHEPROG"):env["GOCACHEPROG"]=p
    assert run(("go","version"),env).stdout.strip()==b"go version go1.26.3 linux/amd64"
    rust=Path(run(("rustc","--print","sysroot"),env).stdout.decode().strip())/"bin"
    assert run((rust/"rustc","--version"),env).stdout.split()[1]==b"1.93.1"
    srcroot=up/"examples"/"embed-directive"
    original={}
    for n,(h,b) in PINS.items():
        f=srcroot/n
        original[n]=r=f.read_bytes()
        assert sha(r)==h and run(("git","hash-object","--no-filters",f),env).stdout.strip().decode()==b
    orig=original.pop(ORIGINAL)
    expected=(original["folder/single_file.txt"]*2+original["folder/file1.hash"]+original["folder/file2.hash"])
    cases=[("original",orig,original,expected),
           ("raw",SYN,SYN_ASSETS,b"prefix:"+SYN_ASSETS["files/example.dat"]+SYN_ASSETS["files/second.dat"]*2)]
    cases.extend((k,v,SYN_ASSETS,None) for k,v in DENY.items())
    with tempfile.TemporaryDirectory(prefix="rg-static-embed.") as tmp:
        w=Path(tmp); tools=w/"tools";tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):(tools/n).symlink_to((rust/n).resolve(strict=True))
        for n in ("cc","gcc","as","ar","ld"):(tools/n).symlink_to(Path(shutil.which(n,path=env["PATH"])).resolve(strict=True))
        assert not shutil.which("go",path=str(tools))
        native={"PATH":str(tools),"HOME":tmp,"CARGO_HOME":tmp+"/cargo","CARGO_INCREMENTAL":"0",
                "CARGO_BUILD_JOBS":"1","CARGO_PROFILE_DEV_DEBUG":"0","RUSTFLAGS":"-Awarnings"}
        ledger={"upstream":PIN,"before":sha(old.read_bytes()),"after":sha(new.read_bytes()),"cases":{}}
        if out:out.mkdir()
        for slug,code,attachments,expected in cases:
            t=w/slug;t.mkdir();source=t/"source";source.mkdir()
            name=ORIGINAL if slug=="original" else "main.go"
            (source/name).write_bytes(code)
            (source/"go.mod").write_text("module example.invalid/staticembed\n\ngo 1.26.3\n")
            for n,data in attachments.items():
                dest=source/n;dest.parent.mkdir(exist_ok=True,parents=True);dest.write_bytes(data)
            go=t/"reference";generated=t/"generated"
            run(("go","build","-p","1","-buildvcs=false","-o",go,"."),env,source)
            def emit(dst,compiler=new,check=True):
                return run((compiler,"translate","--source",source,"--package",".","--tests","omit",
                            "--postprocess","none","--out",dst),env,source,check)
            row={}
            if slug=="original" or expected is None:
                dst=t/"refused"
                reject=emit(dst,old if slug=="original" else new,False)
                assert reject.returncode==2 and not os.path.lexists(dst),reject
                diag=json.loads(reject.stderr)
                assert diag["code"]=="unsupported" and diag["path"]==name and "unsupported import embed" in diag["detail"],diag
                if expected is None:
                    ledger["cases"][slug]={"diagnostic":diag}
                    continue
                row["old_diagnostic"]=diag
            result=run((go,),{},t)
            assert not result.stdout and result.stderr==expected,result
            emit(generated);again=t/"again";emit(again)
            def emitted(root):return {str(p.relative_to(root)):sha(p.read_bytes()) for p in root.rglob("*") if p.is_file()}
            assert emitted(generated)==emitted(again)
            manifest=json.loads((generated/"go2rust-manifest.json").read_text())["files"]
            assert len(manifest)==1 and manifest[0]["go"]==name and manifest[0]["sha256"]==sha(code)
            meta=json.loads((generated/"go2rust-static-embed-assets.json").read_text())
            assert meta==[dict(path=k,sha256=sha(v),bytes=len(v)) for k,v in sorted(attachments.items())]
            asset_rust=(generated/"src/go_static_embed.rs").read_bytes()
            assert b"std::fs" not in asset_rust and b"include_bytes!" not in asset_rust
            shutil.rmtree(source);go.unlink()
            for profile in ("debug","release"):
                flags=("--release",) if profile=="release" else ()
                run(("cargo","build","--offline","--locked","--quiet",*flags),native,generated)
                result=run((generated/"target"/profile/"go2rust-output",),{},t)
                assert not result.stdout and result.stderr==expected,result
                shutil.rmtree(generated/"target")
            row.update(stderr_sha256=sha(expected),rust=emitted(generated))
            ledger["cases"][slug]=row
            if out:
                dest=out/slug;dest.mkdir()
                shutil.copytree(generated,dest/"rust")
                (dest/"stderr").write_bytes(expected)
        if out:(out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS unchanged Embed Directive and independent immutable raw assets, both Rust native profiles; four diagnosed atomic refusals.")
if __name__=="__main__":main()
