#!/usr/bin/env python3
"""Run unchanged Go Tour close-and-range and FIFO/EOF controls in Go and Rust."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN = "13834e5cad745ad3128ab52d317cf0080ac6a4c22edbb8252dc8b442c32ae722"
HELD = b'''package main
import f "fmt"
func emit(n int, out chan<- int) {
    x, y := -9223372036854775807, 7
    for i := -2; i < n; i++ {
        out <- x+i
        x, y = y, x*3-y
    }
    close(out)
}
func main() {
    stream := make(chan int, 2)
    go emit(9, stream)
    for value := range stream { f.Println(value) }
    value, valid := <-stream
    f.Println("closed", value, valid)
    zero := <-stream
    f.Println("again", zero)
    _, stillValid := <-stream
    f.Println("blank", stillValid)
    <-stream
    for range stream { f.Println("unreachable") }
}
'''
DENY = {
    "missing-close": HELD.replace(b"close(out)", b""),
    "double-close": HELD.replace(b"close(out)", b"close(out); close(out)"),
    "extra-send": HELD.replace(b"out <- x+i", b"out <- x+i; out <- y"),
    "write-bound": HELD.replace(b"x, y = y, x*3-y", b"x, n = y, x*3-y"),
    "receiver-may-leave": HELD.replace(b"{ f.Println(value) }", b"{ f.Println(value); break }"),
    "dynamic-count": HELD.replace(b"go emit(9, stream)", b"go emit(len(stream), stream)"),
    "unproved-alias": HELD.replace(b"go emit(9, stream)", b"alias := stream; go emit(9, alias)"),
}

def run(args, cwd, env, limit, ok=True):
    proc = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=limit)
    if ok and proc.returncode:
        raise RuntimeError((args, proc.returncode, proc.stdout[-2000:], proc.stderr[-2000:]))
    return proc

def sha(data):
    return hashlib.sha256(data).hexdigest()

def i64(value):
    return ((value + 2**63) % 2**64) - 2**63

def expected(count):
    x, y = -9223372036854775807, 7
    body = []
    for i in range(-2, count):
        body.append(i64(x+i))
        x, y = y, i64(x*3-y)
    return ("".join(f"{x}\n" for x in body) + "closed 0 false\nagain 0\nblank false\n").encode()

def assert_refusal(proc, path):
    assert proc.returncode == 2 and not os.path.lexists(path), (proc.returncode, proc.stderr, path)
    diag = json.loads(proc.stderr)
    assert diag["code"] == "unsupported", diag
    return diag

def translate(compiler, source, output, env, ok=True):
    return run([compiler,"translate","--source",source,"--package",".","--tests","omit",
                "--postprocess","none","--out",output], source, env, 90, ok)

def main():
    assert __debug__, "do not disable verification assertions"
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler",type=Path)
    parser.add_argument("upstream",type=Path)
    parser.add_argument("evidence",type=Path)
    parser.add_argument("--baseline",type=Path)
    cli = parser.parse_args()
    compiler = cli.compiler.resolve(strict=True)
    baseline = cli.baseline.resolve(strict=True) if cli.baseline else None
    src = cli.upstream.read_bytes()
    out = cli.evidence.absolute()
    assert sha(src) == PIN and not os.path.lexists(out)
    out.mkdir(parents=True)
    cwd = Path.cwd()
    env = {k: os.environ[k] for k in ("PATH","HOME","LD_LIBRARY_PATH","GOCACHE","GOMODCACHE",
         "GOCACHEPROG","RUSTUP_TOOLCHAIN","RUSTUP_HOME") if k in os.environ}
    env.update(GOENV="off",GOWORK="off",GOFLAGS="",GOEXPERIMENT="",GOTOOLCHAIN="local",
               GOPROXY="off",GOSUMDB="off",GOOS="linux",GOARCH="amd64",GOAMD64="v1",
               CGO_ENABLED="0",GOMAXPROCS="1",GOTELEMETRY="off")
    assert run(["go","version"],cwd,env,8).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(["rustc","--print","sysroot"],cwd,env,8).stdout.strip()))/"bin"
    assert run([rust/"rustc","--version"],cwd,env,8).stdout.split()[1] == b"1.93.1"
    controls = {
        "tour": (src, b"0\n1\n1\n2\n3\n5\n8\n13\n21\n34\n", 10),
        "buffered": (HELD, expected(9), 2),
        "rendezvous": (HELD.replace(b"make(chan int, 2)", b"make(chan int)"), expected(9), 0),
        "empty": (HELD.replace(b"go emit(9, stream)", b"go emit(-2, stream)"), expected(-2), 2),
    }
    receipts, refusals = {}, {}
    with tempfile.TemporaryDirectory(prefix="tour-close-drain-") as raw:
        t = Path(raw)
        tools = t/"tools"
        tools.mkdir()
        for n in ("cargo","rustc","rustdoc"):
            (tools/n).symlink_to(rust/n)
        for n in ("cc","gcc","as","ar","ld"):
            (tools/n).symlink_to(shutil.which(n))
        assert shutil.which("go",path=str(tools)) is None
        nat = dict(PATH=str(tools),HOME=raw,CARGO_HOME=raw+"/cargo",CARGO_NET_OFFLINE="true",
                   CARGO_BUILD_JOBS="1",CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",RUSTFLAGS="-Awarnings")
        cases = {**{k:v[0] for k,v in controls.items()}, **DENY}
        assert len(set(cases.values())) == len(cases)
        for k, body in cases.items():
            run_dir = t/k; s = run_dir/"input"; g = run_dir/"rust"; s.mkdir(parents=True)
            (s/"go.mod").write_text("module example.invalid/tourclosedrain\n\ngo 1.26.3\n")
            (s/"range-and-close.go").write_bytes(body)
            ref = run_dir/"reference"
            run(["go","build","-p","1","-buildvcs=false","-o",ref,"."],s,env,90)
            if baseline and k == "tour":
                old = run_dir/"baseline"
                refusals["baseline-tour"] = assert_refusal(translate(baseline,s,old,env,False),old)
            proc = translate(compiler,s,g,env,k in controls)
            if k in DENY:
                refusals[k] = assert_refusal(proc,g)
                continue
            _, output, capacity = controls[k]
            files = json.loads((g/"go2rust-manifest.json").read_bytes())["files"]
            assert len(files) == 1 and files[0]["sha256"] == sha(body)
            leaf = (g/files[0]["rust"]).read_bytes()
            assert leaf.count(b"scope.spawn(") == 1 and leaf.count(b".send(") == 1
            assert leaf.count(b"drop(sender);") == 1 and b"while let Ok(" in leaf
            assert b"= receiver.recv()" in leaf and b"sender.clone()" not in leaf
            assert f"sync_channel::<i64>({capacity})".encode() in leaf
            assert b".join()" not in leaf  # scope joins only after actual end of input
            if k != "tour":
                assert b"received.is_ok()" in leaf and b"received.unwrap_or_default()" in leaf
            shutil.rmtree(s)
            d = out/k
            d.mkdir()
            (d/"original.go.in").write_bytes(body)
            receipts[k] = {}
            for mode in ("go","debug","release"):
                if mode == "go":
                    exe, use = ref, env
                else:
                    run(["cargo","build","--offline","--locked","--quiet",
                         *(["--release"] if mode=="release" else [])],g,nat,120)
                    exe, use = g/"target"/mode/"go2rust-output", nat
                for _ in range(6):
                    p = run([exe],run_dir,use,6)
                    assert p.stdout == output and not p.stderr, (k, mode, p.stdout, output, p.stderr)
                (d/(mode+".stdout")).write_bytes(output)
                receipts[k][mode] = {"runs":6,"stdout_sha256":sha(output)}
            shutil.rmtree(g/"target")
            shutil.copytree(g,d/"generated")
    (out/"receipt.json").write_text(json.dumps(
        {"source_sha256":PIN,"compiler_sha256":sha(compiler.read_bytes()),
         "baseline_sha256":sha(baseline.read_bytes()) if baseline else None,
         "observations":receipts,"refusals":refusals},indent=2)+"\n")

if __name__ == "__main__":
    main()
