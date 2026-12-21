#!/usr/bin/env python3
"""Exercise an already-built translator through its real CLI; no upstream-suite credit."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile


def quiet(args, cwd, env):
    p = subprocess.run(args, cwd=cwd, env=env, capture_output=True, check=True)
    if p.stderr:
        raise RuntimeError(f"{args[0]} stderr: {p.stderr.decode(errors='replace')}")
    return p.stdout


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    args = parser.parse_args()
    compiler = str(args.compiler.resolve(strict=True))
    fixture = Path(__file__).resolve().parents[2] / "fixtures" / "strconv-shortest-fixed"
    env = os.environ.copy()
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        env.pop(key, None)
    env.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOMAXPROCS="1", GOTELEMETRY="off",
               CGO_ENABLED="0", GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOEXPERIMENT="",
               GOFLAGS="", GOPROXY="off", GOSUMDB="off")
    if quiet(["go", "version"], fixture, env) != b"go version go1.26.3 linux/amd64\n":
        raise RuntimeError("Go 1.26.3 linux/amd64 required")
    if quiet(["rustc", "-V"], fixture, env).split()[1] != b"1.93.1":
        raise RuntimeError("Rust 1.93.1 required")
    sysroot = Path(quiet(["rustc", "--print", "sysroot"], fixture, env).decode().strip())
    with tempfile.TemporaryDirectory(prefix="rg-shortest-fixed-") as tmp:
        tmp = Path(tmp)
        src = tmp / "fixture"
        out = tmp / "rust"
        shutil.copytree(fixture, src)
        oracle = quiet(["go", "run", "-p=1", "."], src, env)
        if (len(oracle.splitlines()) != 90 or hashlib.sha256(oracle).hexdigest() !=
                "31e639b44ddbad21fc7c73ff0e5f215db817f8ba0cf4254b15a68560f1689e72"):
            raise RuntimeError("fixture census or pinned positive oracle changed")
        subprocess.run([compiler, "translate", "--source", str(src), "--package", ".",
                        "--tests", "omit", "--postprocess", "none", "--out", str(out)], env=env, check=True)
        shutil.rmtree(src)  # The input was this verifier's private copy.
        short = json.loads((out / "go2rust-go-shortest-float-profile.json").read_text())
        if short["compiler_source_sha256"]["strconv/number.go"] != "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e":
            raise RuntimeError("missing pinned FormatFloat frontend")
        if not (out / "LICENSE-Go").is_file() or not (out / "PATENTS-Go").is_file():
            raise RuntimeError("missing runtime provenance")
        profile = json.loads((out / "go2rust-float-profile.json").read_text())
        if "strconv.FormatFloat fixed binary64 (constant precision -1, shortest decimal digits)" not in profile["adapters"]:
            raise RuntimeError("missing shortest-fixed admission in float profile")
        tools = tmp / "tools"
        home = tmp / "home"
        tools.mkdir()
        home.mkdir()
        for name in ("rustc", "rustdoc", "cargo"):
            (tools / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            found = shutil.which(name)
            if found:
                (tools / name).symlink_to(Path(found).resolve(strict=True))
        renv = env | dict(PATH=str(tools), HOME=str(home), CARGO_HOME=str(home / "cargo"),
                          CARGO_TARGET_DIR=str(tmp / "target"), CARGO_BUILD_JOBS="1", CARGO_INCREMENTAL="0",
                          GOROOT="", CARGO_NET_OFFLINE="true", RUSTC=str(tools / "rustc"))
        if shutil.which("go", path=renv["PATH"]):
            raise RuntimeError("Go is unexpectedly on the Rust path")
        meta = json.loads(quiet(["cargo", "metadata", "--offline", "--locked", "--format-version", "1",
                                 "--no-deps"], out, renv))
        names = [target["name"] for pkg in meta["packages"] for target in pkg["targets"] if "bin" in target["kind"]]
        if len(names) != 1:
            raise RuntimeError(f"expected one generated binary, got {names}")
        for profile, extra in (("debug", []), ("release", ["--release"])):
            subprocess.run(["cargo", "build", "--offline", "--locked", "--quiet", *extra], cwd=out, env=renv, check=True)
            actual = quiet([tmp / "target" / profile / names[0]], out, renv)
            if actual != oracle:
                raise RuntimeError(f"{profile} output differs from native Go")
        print("30 inputs, 90 output lines each; Go and generated Rust debug/release matched")


if __name__ == "__main__":
    main()
