#!/usr/bin/env python3
"""Verify the original Embed Directive after removing all source assets."""
import hashlib,json,os,shutil,subprocess,sys,tempfile
from pathlib import Path

if not __debug__:
    raise SystemExit("Embed Directive verifier requires assertions")
PIN="0383d41ee84bd75e07cd5603944af1613477f421"
PINS={
 "embed-directive.go":("b545b105a85336f736e09378923d13bba8e57712d32ddcd9d8bd38dbf1082667","2350138f244f2ba79c88aa5ef492611449805be6"),
 "folder/file1.hash":("181210f8f9c779c26da1d9b2075bde0127302ee0e3fca38c9a83f5b1dd8e5d3b","190a18037c64c43e6b11489df4bf0b9eb6d2c9bf"),
 "folder/file2.hash":("cdfba543ee8ef7fdb3d8b587648cc22dd792bbd6272cc5447307c7c106c2374c","8d38505c168687ee1b42c6b49f30d45468ab5638"),
 "folder/single_file.txt":("1ff203466e9f61d80b34170e88e22f7de355fd504313c905c1bef12c7ac14960","606d5970aae7d073435e47680a26ef27a9581556"),
}
def h(s):return hashlib.sha256(s).hexdigest()
def run(args,env=None,cwd=None):
    p=subprocess.run(args,env=env,cwd=cwd,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=75)
    assert p.returncode==0,(args,p.returncode,p.stdout.decode(errors="replace"),p.stderr.decode(errors="replace"))
    return p.stdout,p.stderr
cli,up,receipt=map(lambda p:Path(p).resolve(),sys.argv[1:])
source_files={}
for n,(sha,blob) in PINS.items():
    src=f"{PIN}:examples/embed-directive/{n}"
    assert run(["git","--no-replace-objects","rev-parse",src],cwd=up)[0].strip().decode()==blob,n
    raw=run(["git","--no-replace-objects","show",src],cwd=up)[0]
    assert h(raw)==sha,n
    source_files[n]=raw
expected=(source_files["folder/single_file.txt"]*2+source_files["folder/file1.hash"]+source_files["folder/file2.hash"])
rust=Path(run(["rustc","--print","sysroot"])[0].decode().strip())/"bin"
assert run(["go","version"])[0].strip()==b"go version go1.26.3 linux/amd64"
assert run([rust/"rustc","--version"])[0].split()[1]==b"1.93.1"
with tempfile.TemporaryDirectory(prefix="rg-embed-native.") as tmp:
    w=Path(tmp)
    src=w/"source";src.mkdir()
    for n,raw in source_files.items():
        q=src/n;q.parent.mkdir(exist_ok=True,parents=True);q.write_bytes(raw)
    (src/"go.mod").write_text("module example.invalid/gobyexample/embed-directive\n\ngo 1.26.3\n")
    go=w/"reference"
    run(["go","build","-p","1","-buildvcs=false","-o",go,"."],cwd=src)
    go_pair=run([go],env={},cwd=w)
    assert go_pair==(b"",expected),go_pair
    outs=[]
    for name in ("rust","repeated"):
        out=w/name;outs.append(out)
        options=["--postprocess",os.environ["RG_EMBED_POSTPROCESS"]] if "RG_EMBED_POSTPROCESS" in os.environ else []
        run([cli,"translate","--source",src,"--package",".","--tests","omit",*options,"--out",out])
    def index(root):return {str(p.relative_to(root)):h(p.read_bytes()) for p in root.rglob("*") if p.is_file()}
    out,again=outs
    generated=index(out)
    assert generated==index(again)
    meta=json.loads((out/"go2rust-static-embed-assets.json").read_text())
    assert meta==[dict(path=k,sha256=h(v),bytes=len(v)) for k,v in sorted(source_files.items()) if k!="embed-directive.go"],meta
    assert (out/"src/go_static_embed.rs").is_file()
    (src/"folder/file1.hash").write_bytes(b"changed after translation")
    shutil.rmtree(src);go.unlink();shutil.rmtree(again)
    tools=w/"tools";tools.mkdir()
    for n in ("cc","gcc","as","ar","ld"):(tools/n).symlink_to(Path(shutil.which(n)).resolve(strict=True))
    assert not shutil.which("go",path=str(tools))
    profile={}
    for name,args in (("debug",[]),("release",["--release"])):
        target=w/("target-"+name)
        env=dict(PATH=str(tools),RUSTC=str(rust/"rustc"),HOME=tmp,CARGO_HOME=tmp+"/cargo",CARGO_INCREMENTAL="0",CARGO_BUILD_JOBS="1",CARGO_PROFILE_DEV_DEBUG="0")
        run([rust/"cargo","build","--offline","--locked","--target-dir",target,*args],env,out)
        pair=run([target/name/"go2rust-output"],{},w)
        assert pair==go_pair,pair
        profile[name]={"stdout_bytes":len(pair[0]),"stderr_bytes":len(pair[1]),"stderr_sha256":h(pair[1]),"exit":0}
    record={"upstream":PIN,"cli_sha256":h(cli.read_bytes()),"profiles":profile,"generated_tree_digests":generated,
            "native_go":{"exit":0,"stderr_bytes":len(go_pair[1]),"stderr_sha256":h(go_pair[1])},"original_files":PINS,
            "source_deleted_before_rust_build":True}
    receipt.write_text(json.dumps(record,indent=2,sort_keys=True)+"\n")
    print("PASS unchanged Embed Directive, exact stderr/stdout and both Rust native profiles; all source and asset files removed before Rust build")
