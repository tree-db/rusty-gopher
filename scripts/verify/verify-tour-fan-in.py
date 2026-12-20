#!/usr/bin/env python3
"""Compare original Go Tour fan-in and native Rust over the set of legal traces."""
import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

PIN = "aaf40be2a2e92cf549e93fb95c9f056b9f0d6bb1a6d91c14176dcc0b4ddb7dab"
HELD = b'''package main
import f "fmt"
func fold(items []int, finished chan<- int) {
    acc := 2
    for _, value := range items {
        acc = acc*3 + value
    }
    finished <- acc
}
func main() {
    vals := []int{9223372036854775807, 8, -29, 16, 2}
    finished := make(chan int, 1)
    go fold(vals[:2], finished)
    go fold(vals[1:len(vals)], finished)
    go fold(vals[2:2], finished)
    first := <-finished
    second, third := <-finished, <-finished
    f.Println(first, second, third, first+second+third)
}
'''
DENY = {
    "dynamic-bound": HELD.replace(b"vals[1:len(vals)]", b"vals[1:len(vals)+vals[4]-2]"),
    "out-of-range": HELD.replace(b"vals[:2]", b"vals[:len(vals)+1]"),
    "mutable-backing": HELD.replace(b"first := <-finished", b"vals[0] = 7\n    first := <-finished"),
    "extra-send": HELD.replace(b"finished <- acc", b"finished <- acc\n    finished <- acc"),
    "partial-drain": HELD.replace(b"second, third := <-finished, <-finished", b"second, third := <-finished, 0"),
    "extra-worker": HELD.replace(b"first := <-finished", b"go fold(vals, finished)\n    first := <-finished"),
    "output-side-effect": HELD.replace(b"finished <- acc", b"f.Println(acc)\n    finished <- acc"),
}

def run(args, cwd, env, limit, ok=True):
    proc = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=limit)
    if ok and proc.returncode:
        raise RuntimeError((args, proc.returncode, proc.stdout[-2000:], proc.stderr[-2000:]))
    return proc

def sha(src):
    return hashlib.sha256(src).hexdigest()

def wrap(value):
    return ((value + 2**63) % 2**64) - 2**63

def observe(exe, wd, env, expected):
    proc = run([exe], wd, env, 6)
    assert not proc.stderr and proc.stdout.endswith(b"\n")
    seq = [int(x) for x in proc.stdout.split()]
    # Check exact shape and processing of every distinct or duplicate
    # message, not the relative completion order of the workers.
    assert len(seq) == len(expected) + 1
    assert Counter(seq[:-1]) == Counter(expected)
    assert seq[-1] == wrap(sum(expected))
    assert proc.stdout == (" ".join(str(x) for x in seq) + "\n").encode()
    return proc.stdout.decode()

def setup_go(s, source):
    s.mkdir(parents=True)
    (s/"go.mod").write_text("module example.invalid/tourfanin\n\ngo 1.26.3\n")
    (s/"channels.go").write_bytes(source)

def translate(compiler, source, output, env, ok):
    return run([compiler, "translate", "--source", source, "--package", ".", "--tests", "omit",
                "--postprocess", "none", "--out", output], source, env, 90, ok)

def assert_refusal(proc, path):
    assert proc.returncode == 2 and not os.path.lexists(path), (proc.returncode, proc.stderr, path)
    diag = json.loads(proc.stderr)
    assert diag["code"] == "unsupported", diag
    return diag

def main():
    assert __debug__, "do not disable verification assertions"
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("upstream", type=Path)
    parser.add_argument("evidence", type=Path)
    parser.add_argument("--baseline", type=Path)
    cli = parser.parse_args()
    compiler = cli.compiler.resolve(strict=True)
    baseline = cli.baseline.resolve(strict=True) if cli.baseline else None
    src = cli.upstream.read_bytes()
    out = cli.evidence.absolute()
    assert sha(src) == PIN and not os.path.lexists(out)
    out.mkdir(parents=True)
    wd = Path.cwd()
    env = {k: os.environ[k] for k in ("PATH", "HOME", "LD_LIBRARY_PATH", "GOCACHE", "GOMODCACHE",
           "GOCACHEPROG", "RUSTUP_TOOLCHAIN", "RUSTUP_HOME") if k in os.environ}
    env.update(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOTOOLCHAIN="local",
               GOPROXY="off", GOSUMDB="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               CGO_ENABLED="0", GOMAXPROCS="1", GOTELEMETRY="off")
    assert run(["go","version"], wd, env, 8).stdout.strip() == b"go version go1.26.3 linux/amd64"
    rust = Path(os.fsdecode(run(["rustc","--print","sysroot"], wd, env, 8).stdout.strip()))/"bin"
    assert run([rust/"rustc","--version"], wd, env, 8).stdout.split()[1] == b"1.93.1"
    expected = {"tour": [17, -5], "held": [-9223372036854775785, 167, 2]}
    observations, refusals = [], {}
    with tempfile.TemporaryDirectory(prefix="tour-fan-in-") as tmp:
        tmp = Path(tmp)
        tools = tmp/"tools"
        tools.mkdir()
        for n in ("cargo", "rustc", "rustdoc"):
            (tools/n).symlink_to(rust/n)
        for n in ("cc", "gcc", "as", "ar", "ld"):
            (tools/n).symlink_to(shutil.which(n))
        assert shutil.which("go", path=str(tools)) is None
        native = dict(PATH=str(tools), HOME=str(tmp), CARGO_HOME=str(tmp/"cargo"),
                      CARGO_NET_OFFLINE="true", CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0",
                      CARGO_PROFILE_DEV_DEBUG="0", RUSTFLAGS="-Awarnings")
        cases = {"tour": src, "held": HELD, **DENY}
        assert len(set(cases.values())) == len(cases)
        for key, body in cases.items():
            root = tmp/key
            source = root/"input"
            gen = root/"rust"
            ref = root/"reference"
            setup_go(source, body)
            run(["go","build","-p","1","-buildvcs=false","-o",ref,"."], source, env, 90)
            if baseline and key == "tour":
                old = root/"old-rust"
                refusals["baseline-tour"] = assert_refusal(translate(baseline, source, old, env, False), old)
            proc = translate(compiler, source, gen, env, key in expected)
            if key in DENY:
                refusals[key] = assert_refusal(proc, gen)
                continue
            files = json.loads((gen/"go2rust-manifest.json").read_bytes())["files"]
            assert len(files) == 1 and files[0]["sha256"] == sha(body)
            leaf = (gen/files[0]["rust"]).read_bytes()
            n = len(expected[key])
            assert leaf.count(b"scope.spawn(") == n and leaf.count(b".recv()") == n
            assert leaf.count(b".send(") == 1 and leaf.count(b"sync_channel::<i64>(") == 1
            assert b"&[i64]" in leaf and b".to_vec()" not in leaf
            shutil.rmtree(source)
            for mode in ("go", "debug", "release"):
                if mode == "go":
                    exe, e = ref, env
                else:
                    run(["cargo","build","--offline","--locked","--quiet",
                         *(["--release"] if mode == "release" else [])], gen, native, 120)
                    exe, e = gen/"target"/mode/"go2rust-output", native
                traces = [observe(exe, root, e, expected[key]) for _ in range(8)]
                observations.append({"case": key, "mode": mode, "traces": traces})
            shutil.rmtree(gen/"target")
            shutil.copytree(gen, out/key/"generated")
            (out/key/"original.go.in").write_bytes(body)
    (out/"receipt.json").write_text(json.dumps(
        {"source_sha256": PIN, "compiler_sha256": sha(compiler.read_bytes()),
         "baseline_sha256": sha(baseline.read_bytes()) if baseline else None,
         "observations": observations, "refusals": refusals}, indent=2)+"\n")

if __name__ == "__main__":
    main()
