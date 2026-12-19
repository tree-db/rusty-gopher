#!/usr/bin/env python3
"""Replay a checked scalar recursive local. GO2RUST PINNED_GOBYEXAMPLE [EVIDENCE_DIR]."""
import hashlib
import json
import os
from pathlib import Path
import resource
import shutil
import subprocess
import sys
import tempfile

PIN = "3e64a878e9dd7226620ed33e36c74318b0d75bf9d0119ce02094c95b78353ec2"
GRAMMAR = "requires one production nonvariadic void closure with exact signature"
FEATURE = "native scalar recursive local recurrence"


def small_stack():
    _, maximum = resource.getrlimit(resource.RLIMIT_STACK)
    limit = 512 * 1024
    assert maximum == resource.RLIM_INFINITY or maximum >= limit
    resource.setrlimit(resource.RLIMIT_STACK, (limit, maximum))


def run(args, cwd, env, code=0, stack=False):
    r = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=120,
                       preexec_fn=small_stack if stack else None)
    if r.returncode != code:
        raise AssertionError((args, r.returncode, r.stdout, r.stderr))
    return r


def source(body, before=""):
    return ('package main\nimport "fmt"\n' + before + '\nfunc main() {\n' + body + '\n}\n').encode()


def main():
    if len(sys.argv) not in (3, 4):
        raise SystemExit(__doc__)
    compiler, upstream = (Path(x).resolve() for x in sys.argv[1:3])
    evidence = Path(sys.argv[3]).resolve() if len(sys.argv) == 4 else None
    if evidence is not None:
        evidence.mkdir()
    pinned = (upstream / "examples/recursion/recursion.go").read_bytes()
    assert hashlib.sha256(pinned).hexdigest() == PIN
    env = dict(os.environ, GOENV="off", GOWORK="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1",
               GOFLAGS="", GOEXPERIMENT="", CGO_ENABLED="0", GOPROXY="off",
               GOTOOLCHAIN="local", GOSUMDB="off", GOMAXPROCS="1")
    for name in ("GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(name, None)
    assert run(["go", "env", "GOVERSION"], Path.cwd(), env).stdout == b"go1.26.3\n"
    assert run(["rustc", "--version"], Path.cwd(), env).stdout.split()[1] == b"1.93.1"

    renamed = """
    var gather func(v int) int
    gather = func(z int) int {
        if z < 3 { return z }
        return gather(z-1) + gather(z-3)
    }
    ticked := []int{6}
    got := gather(tick(ticked))
    fmt.Println("renamed:", got, ticked[0])
    """
    tick = "func tick(v []int) int { v[0]++; return v[0] }"
    wrapping = """
    var wrap func(v int) int
    wrap = func(z int) int {
        if z < 1 { return 9223372036854775807 }
        return wrap(z-1) + wrap(0)
    }
    fmt.Println(wrap(1), wrap(2))
    """
    deep = """
    var chain func(v int) int
    chain = func(v int) int {
        if v < 1 { return v }
        return chain(v-1) + chain(-1)
    }
    fmt.Println(chain(65536))
    """
    extrema = """
    var edge func(v int) int
    edge = func(z int) int {
        if z < 9223372036854775807 { return z }
        return edge(z-1) + edge(-9223372036854775808)
    }
    fmt.Println(edge(-9223372036854775808), edge(9223372036854775807))
    """
    before_call = renamed[:renamed.index("    ticked")]
    bad = {
        "nondecreasing": (source(renamed.replace("gather(z-1)", "gather(z-0)"), tick), GRAMMAR),
        "negative_threshold": (source(renamed.replace("z < 3", "z < -9223372036854775808"), tick), GRAMMAR),
        "capture": (source("salt := 8\n" + renamed.replace("return z }", "return z+salt }"), tick), GRAMMAR),
        "different_function": (source(renamed.replace("gather(z-3)", "outside(z-3)"),
                                      tick + "\nfunc outside(n int) int {return n}"), GRAMMAR),
        "first_class_alias": (source(before_call + "a := gather; fmt.Println(a(7))"), "directly called after binding"),
        "address_escape": (source(before_call + "p := &gather; fmt.Println((*p)(7))"),
                           "directly called after binding"),
        "rebind": (source(before_call + "gather = func(v int) int {return v}; fmt.Println(gather(7))"),
                   "directly called after binding"),
        "sibling_trap": (source(before_call + "d := 2; fmt.Println(12/d + gather(5))"),
                         FEATURE + " mixes calls with potentially trapping operands"),
        "grouped_builtin": (source(before_call + "fmt.Println(gather(1), (len)([]int{1}))"),
                            "parenthesized builtin is not lowered with " + FEATURE),
        "dynamic_capacity": (
            source(before_call + 'fmt.Println(gather(1), spare("abcd"))',
                   "func spare(s string) byte { b := []byte(s); b[0] = 7; return b[:4][3] + b[0] }"),
            "may expose unmodeled slice capacity in a graph using " + FEATURE),
    }
    positives = [
        ("upstream", pinned, b"5040\n13\n"),
        ("renamed", source(renamed, tick), b"renamed: 10 7\n"),
        ("wrapping", source(wrapping), b"-2 9223372036854775805\n"),
        ("deep", source(deep), b"-65536\n"),
        ("signed_extrema", source(extrema), b"-9223372036854775808 -2\n"),
    ]

    with tempfile.TemporaryDirectory(prefix="recursive-int-") as temp:
        top = Path(temp)
        tools, home = top / "tools", top / "home"
        tools.mkdir()
        home.mkdir()
        sysroot = Path(os.fsdecode(run(["rustc", "--print", "sysroot"], top, env).stdout.strip())) / "bin"
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysroot / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ld", "ar"):
            (tools / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        assert shutil.which("go", path=str(tools)) is None
        rust_env = dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                        CARGO_NET_OFFLINE="true", CARGO_INCREMENTAL="0", CARGO_PROFILE_DEV_DEBUG="0",
                        CARGO_BUILD_JOBS="1", RUSTFLAGS="-Awarnings")

        for label, raw, wanted in positives + [(k, *value) for k, value in bad.items()]:
            case = top / label
            src, out = case / "go", case / "rust"
            src.mkdir(parents=True)
            (src / "go.mod").write_text(f"module example.invalid/recursiveint/{label}\n\ngo 1.26.3\n")
            (src / "recursion.go").write_bytes(raw)
            proof = None if evidence is None else evidence / label
            if proof is not None:
                proof.mkdir()
                (proof / "original-or-control.go.in").write_bytes(raw)
            cmd = [str(compiler), "translate", "--source", str(src), "--package", ".",
                   "--tests", "omit", "--postprocess", "none", "--out", str(out)]
            if isinstance(wanted, str):
                run(["go", "build", "-p", "1", "-buildvcs=false", "-o", str(case / "go-valid"), "."], src, env)
                r = run(cmd, case, env, code=2)
                d = json.loads(r.stderr)
                assert d["code"] == "unsupported" and d["path"] == "recursion.go" and wanted in d["detail"], d
                assert not os.path.lexists(out)
                if proof is not None:
                    (proof / "refusal.json").write_bytes(r.stderr)
                shutil.rmtree(case)
                continue
            go = run(["go", "run", "-p", "1", "-buildvcs=false", "."], src, env)
            assert (go.stdout, go.stderr) == (wanted, b""), go
            run(cmd, case, env)
            stamps = json.loads((out / "go2rust-manifest.json").read_text())["files"]
            assert len(stamps) == 1 and stamps[0]["sha256"] == hashlib.sha256(raw).hexdigest(), stamps
            rs = (out / stamps[0]["rust"]).read_bytes()
            assert b"AfterLeft" in rs and b"AfterRight" in rs and b"left.wrapping_add(value)" in rs
            shutil.rmtree(src)
            for profile in ("debug", "release"):
                flags = ["--release"] if profile == "release" else []
                run(["cargo", "build", "--offline", "--locked", "--quiet", *flags], out, rust_env)
                rust = run([str(out / "target" / profile / "go2rust-output")], out, rust_env, stack=True)
                assert (rust.stdout, rust.stderr) == (wanted, b""), (label, profile, rust)
                if proof is not None:
                    (proof / (profile + ".stdout")).write_bytes(rust.stdout)
                    (proof / (profile + ".stderr")).write_bytes(rust.stderr)
                shutil.rmtree(out / "target")
            if proof is not None:
                (proof / "go.stdout").write_bytes(go.stdout)
                (proof / "go.stderr").write_bytes(go.stderr)
                shutil.copytree(out, proof / "generated")
            shutil.rmtree(case)
    print("PASS: original Recursion 5040/13; renamed, wrapping, signed extrema and 65,536-deep bounded-stack controls; 10 Go-valid atomic refusals")


if __name__ == "__main__":
    main()
