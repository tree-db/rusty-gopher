#!/usr/bin/env python3
"""Compile original only. Probe a separate loopback-only copy under a hard timeout."""
import concurrent.futures as cf
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import signal
import socket
import subprocess as sp
import sys
import time

if len(sys.argv) != 5:
    sys.exit("scripts/verify/verify-gbe-tcp-line.py OLD NEW PINNED_GOBYEXAMPLE FRESH")
OLD, NEW, UP, OUT=map(lambda x:Path(x).resolve(),sys.argv[1:])
def sha(b): return hashlib.sha256(b).hexdigest()
def demand(ok,msg):
    if not ok:raise RuntimeError(msg)
def run(args,cwd=None,env=None):
    z=sp.run(list(map(str,args)),cwd=cwd,env=env,capture_output=True,timeout=45)
    demand(z.returncode==0,(args,z.returncode,z.stdout[-1200:],z.stderr[-2000:]))
    return z.stdout
def note(s): print(s,flush=True)

archive=Path(__file__).resolve().parents[2]/"generated/gbe-tcp-line/original"
demand(archive.is_dir() and not archive.is_symlink(),"required original Cargo archive is missing or not a real directory")
OUT.mkdir(mode=0o700,parents=True)
source=(UP/"examples/tcp-server/tcp-server.go").read_bytes()
pin="07d7f4491bd29ae68fa991da93a406d9746cc3dbd91afb97c36b8aa8b6cfec6c"
demand(sha(source)==pin and run(["git","-C",UP,"rev-parse","HEAD"]).strip()==b"0383d41ee84bd75e07cd5603944af1613477f421","wrong source pin")
before=b'":8090"'
demand(source.count(before)==1,"upstream listener literal changed")
demand(b"go1.26.3 linux/amd64" in run(["go","version"]) and b"rustc 1.93.1 " in run(["rustc","-V"]),"wrong tools")
tools=OUT/"rust-only";tools.mkdir()
for name in ("cargo","rustc","rustdoc","cc","gcc","as","ld","ar"):
    p=shutil.which(name)
    if p:(tools/name).symlink_to(p)
nenv=dict(os.environ,PATH=str(tools),CARGO_HOME=str(OUT/"cargo"),CARGO_TARGET_DIR=str(OUT/"target"),
          CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",CARGO_NET_OFFLINE="true")
demand(not shutil.which("go",path=str(tools)),"Go visible from native build")
def create(tag,data):
    d=OUT/("source-"+tag);d.mkdir()
    (d/"tcp-server.go").write_bytes(data)
    (d/"go.mod").write_text("module example.invalid/gbe-tcp-line\n\ngo 1.26.3\n")
    return d
def translate(c,d,out):
    return sp.run([c,"translate","--source",d,"--package",".","--tests","omit","--postprocess","none","--out",out],capture_output=True,timeout=45)
original=create("original",source)
r=translate(OLD,original,OUT/"baseline-output")
demand(r.returncode and not (OUT/"baseline-output").exists() and b"unsupported import log" in r.stderr+r.stdout,(r.stdout,r.stderr))
note("Before: unsupported import log; no output.")
def build(tag,d):
    gb=OUT/("go-"+tag)
    run(["go","build","-buildvcs=false","-o",gb,"."],cwd=d)
    dest=OUT/("generated-"+tag)
    r=translate(NEW,d,dest)
    demand(r.returncode==0,(r.stdout,r.stderr))
    mf=json.loads((dest/"go2rust-manifest.json").read_text())["files"]
    demand(len(mf)==1 and mf[0]["go"]=="tcp-server.go" and mf[0]["sha256"]==sha((d/"tcp-server.go").read_bytes()),"one source counterpart")
    leaf=dest/mf[0]["rust"]
    demand(b"go_tcp_line::serve(" in leaf.read_bytes(),"wrong lowered counterpart")
    out=[gb]
    for p in ("debug","release"):
        run(["cargo","build","--offline"]+(["--release"] if p=="release" else []),cwd=dest,env=nenv)
        x=OUT/(tag+"-"+p);shutil.copyfile(OUT/"target"/p/"go2rust-output",x);x.chmod(0o700);out.append(x)
    return out
orig=build("original",original)
note("Original byte-exact wildcard source: Go and both Rust profiles built, NOT executed.")
diagnostic_count=10
for profile in ("debug","release"):
    release=["--release"] if profile=="release" else []
    output=run(["cargo","test","--offline","--locked",*release,"--","go_tcp_line::diagnostic_tests"],
               cwd=OUT/"generated-original",env=nenv)
    demand(f"{diagnostic_count} passed; 0 failed".encode() in output,(profile,"pure socket diagnostic tests",output))
    note(f"{diagnostic_count} pure socket diagnostic tests in {profile}; the wildcard listener was not started.")

def source_inventory(d):
    rows={}
    for x in sorted(d.rglob("*")):
        path=x.relative_to(d)
        demand(not x.is_symlink() and not {"target",".git","__pycache__"}.intersection(path.parts),
               ("unexpected archive entry",path))
        if x.is_file():
            raw=x.read_bytes()
            demand(not any(n in raw for n in (b"/tmp/",b"/workspace/",b"/Users/")),("nonrelative host path",path))
            rows[path.as_posix()]=sha(raw)
    return rows
frozen=source_inventory(archive)
demand(frozen and frozen==source_inventory(OUT/"generated-original"),"original Cargo archive differs from fresh proposal")
note(f"Original source archive: {len(frozen)} files byte-identical to freshly generated Cargo output.")

spellings={
    "bracketed-ipv4":(b'"[127.0.0.1]:8090"',b'"127.0.0.1:8090"'),
    "bracketed-empty-host":(b'"[]:8090"',b'":8090"'),
}
for tag,(spelling,canonical) in spellings.items():
    dest=OUT/("generated-"+tag)
    r=translate(NEW,create(tag,source.replace(before,spelling)),dest)
    demand(r.returncode==0,(tag,r.stdout,r.stderr))
    emitted=(dest/"src/ported/tcp-server.rs").read_bytes()
    demand(b"go_tcp_line::serve("+canonical+b"," in emitted,(tag,"noncanonical runtime address"))
note("Both bracketed address spellings translate canonically; neither listener was started.")

# Reserve a private-loopback port while compiling the exact single-literal variant.
with socket.socket(socket.AF_INET,socket.SOCK_STREAM) as held:
    held.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
    held.bind(("127.0.0.1",0));port=held.getsockname()[1]
    addr=("127.0.0.1",port)
    after=f'"127.0.0.1:{port}"'.encode()
    local_data=source.replace(before,after)
    local=build("local",create("local",local_data))
    # Keep the private socket held and listening for a bounded bind-failure
    # check; no worker or public listener is launched in this case.
    held.listen(1)
    err=[]
    for binary in local:
        x=sp.run([binary],cwd=OUT,env={"TZ":"UTC","PATH":str(tools)},capture_output=True,timeout=3)
        demand(x.returncode==1 and x.stdout==b"",(binary,x.returncode,x.stdout,x.stderr))
        stamp=re.fullmatch(rb"[0-9]{4}/[0-9]{2}/[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2} (.*)\n",x.stderr)
        demand(stamp is not None,(binary,x.stderr))
        err.append(stamp.group(1))
    expect=f"Error listening:listen tcp 127.0.0.1:{port}: bind: address already in use".encode()
    demand(err==[expect]*3,(err,expect))
    note("Occupied loopback address: same Go-style fatal message and status, ignoring live clock.")

cases=[
    (b" hello world \t\r\n",b"ACK: HELLO WORLD\n"),
    ("\u3000groß σ é\u2005\n".encode(), "ACK: GROß Σ É\n".encode()),
    (b" a\xff\xc2b\x00 \n",b"ACK: A\xef\xbf\xbd\xef\xbf\xbdB\x00\n"),
    (b"  \t\n",b"ACK: \n"),
    (b"a"*16000+b"\n",b"ACK: "+b"A"*16000+b"\n"),
    (b"split",None),
    (b"partial EOF",b""),
    (b"first\nsecond\n",b"ACK: FIRST\n"),
]
def connect(deadline):
    while True:
        try:
            c=socket.create_connection(addr,timeout=0.5)
            c.settimeout(2);return c
        except ConnectionRefusedError:
            if time.monotonic()>=deadline:raise
            time.sleep(.02)
def call(case):
    inp,want=case
    with connect(time.monotonic()+3) as c:
        c.sendall(inp)
        if want is None:
            # No reply before the delimiter, then reply to the completed line.
            c.settimeout(.075)
            try:early=c.recv(8);raise RuntimeError(("reply before delimiter",early))
            except TimeoutError:pass
            c.settimeout(2);c.sendall(b" packets\n");want=b"ACK: SPLIT PACKETS\n"
        c.shutdown(socket.SHUT_WR)
        out=b""
        while True:
            x=c.recv(16384)
            if not x:break
            out+=x
        demand(out==want,(inp[:64],out[:64],want[:64]))
        return sha(out)
def serve(bin):
    # No shell, external network, or true wildcard original is run.
    p=sp.Popen([bin],env={"PATH":str(tools),"TZ":"UTC"},cwd=OUT,
               stdin=sp.DEVNULL,stdout=sp.PIPE,stderr=sp.PIPE,start_new_session=True)
    try:
        first=call(cases[0])
        demand(p.poll() is None,"listener exited unexpectedly")
        with cf.ThreadPoolExecutor(4) as pool:
            rest=list(pool.map(call,cases[1:],timeout=10))
    finally:
        if p.poll() is None: os.killpg(p.pid,signal.SIGTERM)
        try:out,err=p.communicate(timeout=2)
        except sp.TimeoutExpired:
            os.killpg(p.pid,signal.SIGKILL);p.communicate();raise
    demand(out==b"" and re.fullmatch(rb"[0-9]{4}/[0-9]{2}/[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2} Read error: EOF\n",err),
           (bin,out,err))
    return [first,*rest]
results=list(map(serve,local))
demand(results[0]==results[1]==results[2],"runtime parity")
note("Eight local live probe replies per profile match Go, including UTF-8, invalid bytes, 16KB, incremental send, EOF and concurrent clients.")
bad={
    "dynamic-address":source.replace(b'":8090"',b'fmt.Sprint(":8090")'),
    "different-write-value":source.replace(b'[]byte(response)',b'[]byte(response + ackMsg)'),
    "no-defer":source.replace(b'defer conn.Close()',b'conn.Close()'),
    "different-format":source.replace(b'ACK: %s',b'ACK: %q'),
}
for tag,b in bad.items():
    r=translate(NEW,create(tag,b),OUT/("refusal-"+tag))
    demand(r.returncode and not (OUT/("refusal-"+tag)).exists() and b"unsupported" in r.stderr+r.stdout,(tag,r.stdout,r.stderr))
note("Four compile refusals; unchanged wildcard binary never ran.")
(OUT/"observations.json").write_text(json.dumps({"upstream_go_sha256":pin,"before":sha(OLD.read_bytes()),"after":sha(NEW.read_bytes()),"original_execution":False,
    "native_profiles":["debug","release"],"diagnostic_unit_tests_per_profile":diagnostic_count,"canonical_address_translation_controls":list(spellings),
    "loopback_source_delta":"only :8090 -> 127.0.0.1:ephemeral","output_hashes":results[0],"negative_source_cases":list(bad)},indent=2)+"\n")
