#!/usr/bin/env python3
"""Replay pinned Go by Example Goroutines plus independent detach/refusal cases."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import time

ORIGINAL = "5340052f4894c443597e177c515a104988b95d57a0ce1ac17475e8a6cad858d4"
MODULE = "module example.invalid/detachedprint\n\ngo 1.26.3\n"
DELAY = br'''package main
import (f "fmt"; t "time")
func echo(s string) { f.Println(s) }
func main() {
    echo("start\xff\x00")
    go func(message string) { t.Sleep(1500 * t.Millisecond); f.Println(message) }("may end\xfe")
    t.Sleep(40 * t.Millisecond)
    f.Println("end\x00")
}
'''
CASES = {
    "capture": DELAY.replace(b'echo("start\\xff\\x00")', b'x := "live"; echo("start\\xff\\x00")').replace(
        b"f.Println(message)", b"f.Println(x)"),
    "zero-sleep": DELAY.replace(b"t.Sleep(40 * t.Millisecond)", b"t.Sleep(0)"),
    "dynamic-argument": DELAY.replace(b'("may end\\xfe")', b'(t.Now().String())'),
    "larger-range": DELAY.replace(b"f.Println(s) }", b"for i := range 17 { f.Println(s, i) } }"),
    "effect": DELAY.replace(b"f.Println(message)", b"f.Println(message); echo(message)"),
}

def call(args, cwd, env, must=True, limit=40):
    p = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=limit)
    if must and p.returncode:
        raise RuntimeError((args, p.returncode, p.stdout, p.stderr))
    return p

def check_original(data):
    assert data.endswith(b"\n")
    lines = data[:-1].split(b"\n")
    assert lines[:3] == [b"direct : 0", b"direct : 1", b"direct : 2"]
    rows = lines[3:]
    assert rows.count(b"done") == 1 and rows.count(b"going") <= 1
    loop = [b"goroutine : 0", b"goroutine : 1", b"goroutine : 2"]
    assert all(x in [b"going", b"done", *loop] for x in rows)
    assert [x for x in rows if x.startswith(b"goroutine")] == loop[:sum(x.startswith(b"goroutine") for x in rows)]

def observe(exe, kind, label, records, env, case):
    now = time.monotonic()
    p = call([exe], case, env, limit=6)
    elapsed = time.monotonic() - now
    assert p.stderr == b"", (kind, label, p.stderr)
    if kind == "original":
        assert elapsed >= .995
        check_original(p.stdout)
    else:
        parts = p.stdout[:-1].split(b"\n")
        assert p.stdout.endswith(b"\n") and parts[0] == b"start\xff\x00"
        assert parts.count(b"end\x00") == 1 and len(parts) in (2, 3)
        assert all(v in (b"end\x00", b"may end\xfe") for v in parts[1:])
        assert elapsed >= .035
    records.append({"case":kind,"profile":label,"seconds":round(elapsed,6),"stdout_hex":p.stdout.hex(),"status":p.returncode})

def main():
    if not __debug__ or len(sys.argv)!=4:
        raise SystemExit("usage: verify-detached-print-workers.py TRANSPILER UPSTREAM_GO NEW_EVIDENCE")
    compiler = Path(sys.argv[1]).resolve(strict=True)
    original = Path(sys.argv[2]).read_bytes()
    assert hashlib.sha256(original).hexdigest() == ORIGINAL
    out = Path(sys.argv[3]).absolute()
    assert not os.path.lexists(out)
    env = {k:os.environ[k] for k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOMODCACHE","GOCACHEPROG") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",GOPROXY="off",
               GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert call(["go","version"],Path.cwd(),env).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(call(["rustc","--print","sysroot"],Path.cwd(),env).stdout.strip())) / "bin"
    assert call([rust/"rustc","--version"],Path.cwd(),env).stdout.split()[1] == b"1.93.1"
    out.mkdir()
    ledger = {"observations": [],"refusals":{},"compiler_sha256":hashlib.sha256(compiler.read_bytes()).hexdigest(),
              "original_sha256":ORIGINAL,"environment":"Linux amd64 writable standard streams"}
    measurements = ledger["observations"]
    with tempfile.TemporaryDirectory(prefix="detached-print-workers-") as td:
        root = Path(td)
        tools = root/"tools"
        tools.mkdir()
        for name in ("cargo","rustc","rustdoc"):
            (tools/name).symlink_to(rust/name)
        for name in ("cc","gcc","as","ar","ld"):
            (tools/name).symlink_to(shutil.which(name))
        assert shutil.which("go",path=str(tools)) is None
        nat = dict(PATH=str(tools),HOME=td,CARGO_HOME=td+"/cargo",CARGO_NET_OFFLINE="true",CARGO_BUILD_JOBS="1",
                   CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        for case,text in {"original":original,"delayed":DELAY,**CASES}.items():
            w = root/case
            s,wgen,goexe = w/"input",w/"rust",w/"original"
            s.mkdir(parents=True)
            source = s/("goroutines.go" if case=="original" else "program.go")
            source.write_bytes(text)
            (s/"go.mod").write_text(MODULE)
            call(["go","build","-p","1","-buildvcs=false","-o",goexe,"."],s,env)
            t = call([compiler,"translate","--source",s,"--package",".","--tests","omit","--postprocess","none",
                      "--out",wgen],s,env,must=False)
            if case in CASES:
                assert t.returncode == 2 and not os.path.lexists(wgen),(case,t)
                refusal=json.loads(t.stderr)
                assert refusal["code"] == "unsupported" and refusal["path"] == source.name,(case,refusal)
                ledger["refusals"][case]=refusal
                continue
            assert t.returncode == 0,t
            manifest=json.loads((wgen/"go2rust-manifest.json").read_bytes())["files"]
            assert len(manifest)==1 and manifest[0]["sha256"]==hashlib.sha256(text).hexdigest()
            leaf=(wgen/manifest[0]["rust"]).read_bytes()
            assert leaf.count(b"drop(std::thread::spawn")== (2 if case=="original" else 1)
            assert b".join()" not in leaf and b"std::thread::sleep" in leaf
            for _ in range(3 if case=="original" else 4):
                observe(goexe,case,"go",measurements,env,w)
            shutil.rmtree(s)
            goexe.unlink()
            for profile in ("debug","release"):
                opt=["--release"] if profile=="release" else []
                call(["cargo","build","--offline","--locked","--quiet",*opt],wgen,nat)
                exe=wgen/"target"/profile/"go2rust-output"
                for _ in range(3 if case=="original" else 4):
                    observe(exe,case,profile,measurements,nat,w)
                shutil.rmtree(wgen/"target")
            if case=="delayed":
                for profile in ("go","debug","release"):
                    subset=[x for x in measurements if x["case"]==case and x["profile"]==profile]
                    assert any(x["seconds"]<.9 and bytes.fromhex(x["stdout_hex"])==b"start\xff\x00\nend\x00\n"
                               for x in subset),(profile,subset)
            shutil.copytree(wgen,out/case/"generated")
            (out/case/"original.go.in").write_bytes(text)
    (out/"receipt.json").write_text(json.dumps(ledger,indent=2,sort_keys=True)+"\n")
    print("PASS: original causal outputs; held-out raw bytes and real return without join; five atomic refusals")

if __name__ == "__main__":
    main()
