#!/usr/bin/env python3
"""Static Go→Rust emitter checks after both compilers are already qualified."""
import argparse
import os
from pathlib import Path
import re
import subprocess

if not __debug__:
    raise SystemExit("scope verifier requires enabled assertions")

p=argparse.ArgumentParser(description=__doc__)
for n in ("old","new","out"):
    p.add_argument(n,type=Path)
a=p.parse_args()
a.out=a.out.resolve()
a.out.mkdir()
src=a.out/"source"
src.mkdir()
(src/"go.mod").write_text("module replay.invalid/word-append\ngo 1.26\n")
(src/"control.go").write_bytes(Path(__file__).with_name("control.go.in").read_bytes())
env=os.environ.copy()
for name in ("GOEXPERIMENT","GODEBUG","GOCOMPILEDEBUG","GOCACHEPROG"):
    env.pop(name,None)
if bridge:=env.pop("RG_UTF16_WORD_GOCACHEPROG",""):
    env["GOCACHEPROG"]=bridge
env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOPROXY="off",GOSUMDB="off",GOTELEMETRY="off",
           GOTOOLCHAIN="local",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0")
files={}
for label,compiler in (("before",a.old),("after",a.new)):
    out=a.out/label
    r=subprocess.run([str(compiler.resolve(strict=True)),"translate","--source",str(src),"--package",".",
                      "--append-profile","go1.26.3-linux-amd64-v1-heap","--postprocess","none","--tests","omit",
                      "--out",str(out)],cwd=src,env=env,capture_output=True,timeout=75)
    assert r.returncode==0 and not r.stderr,(label,r.stdout,r.stderr)
    files[label]={str(x.relative_to(out)):x.read_bytes() for x in out.rglob("*") if x.is_file()}
before,after=files["before"],files["after"]
assert set(before)==set(after)
assert set(n for n in before if before[n]!=after[n])=={"src/ported/control.rs","src/go_slice.rs"}
def functions(d):
    text=d["src/ported/control.rs"]
    anchors=list(re.finditer(rb"(?m)^pub(?:\(crate\))? fn g_([A-Za-z0-9_]+)\(",text))
    return {p.group(1):text[p.start():anchors[i+1].start() if i+1<len(anchors) else len(text)]
            for i,p in enumerate(anchors)}
old,new=functions(before),functions(after)
assert set(old)==set(new)=={b"Mixed",b"Alias",b"Wider",b"viaCall",b"Call",b"OneWidth"}
assert new[b"Mixed"].count(b"append_terminal_words")==2 and old[b"Mixed"].count(b"append_values")==2
assert all(new[n]==old[n] for n in old if n!=b"Mixed")
def owned(runtime):
    i=runtime.index(b"    pub fn append_values(")
    j=runtime.index(b"\n    }\n",i)
    return runtime[i:j]
assert owned(before["src/go_slice.rs"])==owned(after["src/go_slice.rs"])
