#!/usr/bin/env python3
"""Replay the original stock ExampleDeleteFunc and one independent positive witness."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

EXAMPLE_SHA256 = "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2"
SLICES_SHA256 = "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf"
CONTROL = r'''package main

import (
    "fmt"
    seq "slices"
)

func main() {
    a := []int{777,1,2,3,4,5,999}
    trace := []int{0,0,0,0,0,0,0,0}
    out := seq.DeleteFunc(a[1:6:7], func(v int) bool {
        if v==1 { a[2]=6; trace[0]=1 }
        if v==6 { trace[1]=6 }
        if v==3 { trace[2]=3; trace[3]=a[2]; a[4]=8 }
        if v==8 { trace[4]=8; trace[5]=a[2]; trace[6]=a[4]; a[5]=9 }
        if v==9 { trace[7]=9; a[5]=99 }
        return v%2==0
    })
    fmt.Println(trace[0],trace[1],trace[2],trace[3],trace[4],trace[5],trace[6],trace[7])
    fmt.Println(len(out),cap(out),out[0],out[1],out[2])
    fmt.Println(a[0],a[1],a[2],a[3],a[4],a[5],a[6])
    out[1]=42
    fmt.Println(a[2])

    var absent []int
    empty := []int{}
    all := []int{8,2}
    untouched := []int{7,11}
    ra := seq.DeleteFunc(absent, func(v int) bool { return v>0 })
    re := seq.DeleteFunc[[]int,int](empty, func(v int) bool { return v>0 })
    rd := seq.DeleteFunc(all, func(v int) bool { return v>0 })
    rn := seq.DeleteFunc(untouched, func(v int) bool { return v<0 })
    fmt.Println(ra==nil,len(ra),cap(ra),re==nil,len(re),cap(re))
    fmt.Println(rd==nil,len(rd),cap(rd),all[0],all[1])
    rn[1] = 12
    fmt.Println(len(rn),cap(rn),untouched[0],untouched[1])
}
'''
EXPECTED = (b"1 6 3 6 8 3 8 9\n3 6 1 3 9\n777 1 3 9 0 0 999\n42\n"
            b"true 0 0 false 0 0\nfalse 0 2 0 0\n2 2 7 12\n")


def run(cmd, cwd, env):
    p = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, timeout=100)
    if p.returncode:
        raise RuntimeError(f"{cmd[0]} returned {p.returncode}\n{p.stdout.decode(errors='replace')}\n"
                           f"{p.stderr.decode(errors='replace')}")
    return p.stdout, p.stderr


def fit(path, sha):
    data = path.read_bytes()
    if hashlib.sha256(data).hexdigest() != sha:
        raise RuntimeError(f"unexpected pinned input: {path}")
    return data


def verify_metadata(out):
    profile = json.loads((out / "go2rust-slices-delete-func-profile.json").read_bytes())
    if profile != dict(source="src/slices/slices.go", sha256=SLICES_SHA256,
                       go_profile="go1.26.3-linux-amd64-v1"):
        raise RuntimeError("missing exact DeleteFunc source profile")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("candidate", type=Path)
    candidate = parser.parse_args().candidate.resolve(strict=True)
    env = os.environ.copy()
    for name in ("GODEBUG", "GOCOMPILEDEBUG", "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        env.pop(name, None)
    env.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOMAXPROCS="1", GOTELEMETRY="off",
               CGO_ENABLED="0", GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOEXPERIMENT="",
               GOFLAGS="", GOPROXY="off", GOSUMDB="off")
    here = Path.cwd()
    if run(["go", "version"], here, env)[0] != b"go version go1.26.3 linux/amd64\n":
        raise RuntimeError("Go 1.26.3 linux/amd64 required")
    goroot = Path(run(["go", "env", "GOROOT"], here, env)[0].decode().strip())
    sysbin = Path(run(["rustc", "--print", "sysroot"], here, env)[0].decode().strip()) / "bin"
    if run([sysbin / "rustc", "-V"], here, env)[0].split()[1] != b"1.93.1":
        raise RuntimeError("Rust 1.93.1 required")
    original = fit(goroot / "src/slices/example_test.go", EXAMPLE_SHA256)
    fit(goroot / "src/slices/slices.go", SLICES_SHA256)
    go_log, go_err = run(["go", "test", "-p", "1", "-v", "-count=1", "-run", "^ExampleDeleteFunc$", "slices"], here, env)
    if b"--- PASS: ExampleDeleteFunc" not in go_log or go_err:
        raise RuntimeError("original example did not run successfully in native Go")
    with tempfile.TemporaryDirectory(prefix="rg-delete-func-") as tmp:
        work = Path(tmp)
        stock, control = work / "stock", work / "control"
        stock.mkdir()
        control.mkdir()
        (stock / "example_test.go").write_bytes(original)
        (stock / "stock.go").write_text("package slices\n")
        (stock / "go.mod").write_text("module example.invalid/stock-slice-delete\n\ngo 1.26.3\n")
        (control / "main.go").write_text(CONTROL)
        (control / "go.mod").write_text("module example.invalid/slice-delete-witness\n\ngo 1.26.3\n")
        if run(["go", "run", "-p", "1", "."], control, env) != (EXPECTED, b""):
            raise RuntimeError("native Go witness differs from the pinned behavior")

        original_out, control_out = work / "original-rust", work / "control-rust"
        run([candidate, "translate", "--source", stock, "--package", ".", "--tests", "examples",
             "--example-root", "ExampleDeleteFunc", "--postprocess", "none", "--out", original_out], work, env)
        run([candidate, "translate", "--source", control, "--package", ".", "--tests", "omit",
             "--postprocess", "none", "--out", control_out], work, env)
        for out in (original_out, control_out):
            verify_metadata(out)
        manifest = json.loads((original_out / "go2rust-manifest.json").read_bytes())
        [row] = [r for r in manifest["files"] if r["go"] == "example_test.go"]
        if row["sha256"] != EXAMPLE_SHA256 or row["role"] != "test":
            raise RuntimeError("original file provenance changed")
        counterpart = (original_out / row["rust"]).resolve(strict=True)
        if not counterpart.is_relative_to(original_out / "src") or "crate::go_slices::delete_func(" not in counterpart.read_text():
            raise RuntimeError("selected original function did not lower the real call")
        selection = json.loads((original_out / "go2rust-test-selection.json").read_bytes())
        if [r["name"] for r in selection["roots"] if r["selected"]] != ["ExampleDeleteFunc"]:
            raise RuntimeError("original run selected the wrong example")

        shutil.rmtree(stock)
        shutil.rmtree(control)
        toolbin, home = work / "bin", work / "home"
        toolbin.mkdir()
        home.mkdir()
        for name in ("rustc", "rustdoc", "cargo"):
            (toolbin / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            (toolbin / name).symlink_to(Path(shutil.which(name)).resolve(strict=True))
        if shutil.which("go", path=str(toolbin)) is not None:
            raise RuntimeError("found Go on the Rust PATH")
        rust_env = dict(PATH=str(toolbin), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                        CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0", CARGO_NET_OFFLINE="true",
                        RUSTC=str(toolbin / "rustc"))
        meta = json.loads(run(["cargo", "metadata", "--offline", "--locked", "--no-deps",
                               "--format-version", "1"], control_out, rust_env)[0])
        [name] = [t["name"] for p in meta["packages"] for t in p["targets"] if "bin" in t["kind"]]
        for mode, opts in (("debug", []), ("release", ["--release"])):
            log, _ = run(["cargo", "test", "--offline", "--locked", "--quiet", "--lib", *opts],
                         original_out, rust_env | {"CARGO_TARGET_DIR": str(work / "orig-target")})
            if b"1 passed; 0 failed" not in log:
                raise RuntimeError(f"{mode}: unchanged example did not execute")
            target = work / "control-target"
            run(["cargo", "build", "--offline", "--locked", "--quiet", *opts], control_out,
                rust_env | {"CARGO_TARGET_DIR": str(target)})
            if run([target / mode / name], control_out, rust_env) != (EXPECTED, b""):
                raise RuntimeError(f"{mode}: witness mismatch")
    print("PASS: unchanged stock ExampleDeleteFunc plus independent live-slice witness")


if __name__ == "__main__":
    main()
