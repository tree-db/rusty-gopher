#!/usr/bin/env -S python3 -I
"""Run paired Go-to-Rust feature activation/effect-order witnesses offline."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[2]
FIXTURES = ROOT / "oracle/order-matrix"
PROFILES = {"stock": "", "heap": "-gcflags=all=-d=variablemakethreshold=0"}
GO_ENV = dict(os.environ, GOENV="off", GOWORK="off", GOAMD64="v1",
              GOEXPERIMENT="", GODEBUG="", GOPROXY="off", GOTOOLCHAIN="local",
              GOFLAGS="", GOMAXPROCS="1", CGO_ENABLED="0")


def run(args, cwd, env):
    return subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=120)


def require(ok, label, result=None):
    if not ok:
        details = ""
        if result is not None:
            details = (f" (exit {result.returncode})\nstdout: {result.stdout!r}"
                       f"\nstderr: {result.stderr!r}")
        raise SystemExit(label + details)


def output(args, cwd, env):
    result = run(args, cwd, env)
    require(result.returncode == 0, f"failed: {args}", result)
    return result.stdout.decode().strip()


def install_go_source(case, variant, path):
    path.mkdir()
    (path / "go.mod").write_text("module replay.invalid/order\n\ngo 1.26.3\n")
    for part in ("common", variant):
        for fixture in sorted((FIXTURES / case / part).glob("*.go.in")):
            target = path / fixture.stem
            require(not target.exists(), f"duplicate fixture: {fixture}")
            shutil.copyfile(fixture, target)


def verify_program(result, case, variant, native=False):
    is_combined = variant == "combined"
    label = f"{case['name']}/{variant}: wrong application result"
    want = case["go_stdout"][is_combined].encode()
    if is_combined and "go_panic" in case:
        # Match application stdout and the type of trap, not tool-specific
        # exit codes, panic-stack formatting or machine-dependent paths.
        phrase = case.get("rust_panic") if native else case["go_panic"]
        require(phrase is not None, label + " (no native panic witness)")
        require(result.returncode != 0 and result.stdout == want
                and phrase.encode() in result.stderr, label, result)
    else:
        require(result.returncode == 0 and result.stdout == want
                and not result.stderr, label, result)


def verify_case(case, work, compiler, cargo_env):
    name = case["name"]
    example = case["kind"] == "example"
    for variant in ("separated", "combined"):
        src = work / f"{name}-{variant}-go"
        install_go_source(name, variant, src)
        for profile in case.get("profiles", PROFILES):
            goflags = PROFILES[profile]
            for inline in ("default", "noinline"):
                env = dict(GO_ENV)
                # Go only accepts one matching -gcflags option. Combine the
                # qualified heap and noinline settings within that option.
                gcopts = goflags[9:]
                if inline == "noinline":
                    gcopts = (gcopts + " -l").strip()
                args = ["-gcflags=" + gcopts] if gcopts else []
                if example:
                    got = run(["go", "test", "-count=1", "-buildvcs=false", *args,
                               "-run", "^Example$", "-v", "."], src, env)
                    require(got.returncode == 0 and b"--- PASS: Example " in got.stdout
                            and not got.stderr, f"{name}: Go Example did not check stdout", got)
                else:
                    binary = work / f"{name}-{variant}-{profile}-{inline}-go"
                    output(["go", "build", "-buildvcs=false", *args, "-o", str(binary), "."], src, env)
                    verify_program(run([str(binary)], src, env), case, variant)
            dest = work / f"{name}-{variant}-{profile}-rust"
            translated = run([str(compiler), "translate", "--source", str(src), "--package", ".",
                              "--tests", "unit-examples" if example else "omit",
                              "--postprocess", "none", "--out", str(dest)],
                             work, dict(GO_ENV, GOFLAGS=goflags))
            if translated.returncode != 0:
                require(variant == "combined" and translated.returncode == 2
                        and not dest.exists() and not dest.is_symlink()
                        and case["refusal"].encode() in translated.stderr,
                        f"{name}/{variant}/{profile}: not an atomic diagnosed refusal", translated)
                print(f"PASS {name}/{variant}/{profile}: atomic refusal")
                continue
            for native_profile in ("debug", "release"):
                args = ["--release"] if native_profile == "release" else []
                command = ["cargo", "test" if example else "run", "--offline", "--locked",
                           "--quiet", *args]
                if example:
                    command.append("--lib")
                result = run(command, dest, cargo_env)
                if example:
                    require(result.returncode == 0 and b"1 passed; 0 failed" in result.stdout,
                            f"{name}/{variant}: native captured Example did not check stdout", result)
                else:
                    verify_program(result, case, variant, native=True)
            print(f"PASS {name}/{variant}/{profile}: native debug + release")


def main():
    require(len(sys.argv) <= 2, "usage: verify-order-activation.py [COMPILER]")
    require(output(["go", "env", "GOVERSION", "GOOS", "GOARCH"], ROOT, GO_ENV).splitlines()
            == ["go1.26.3", "linux", "amd64"], "requires Go 1.26.3 linux/amd64")
    require(output(["rustc", "--version"], ROOT, os.environ).split()[1] == "1.93.1",
            "requires Rust 1.93.1")
    with TemporaryDirectory(prefix="order-activation-") as temp:
        work = Path(temp)
        if len(sys.argv) == 2:
            compiler = Path(sys.argv[1]).resolve(strict=True)
        else:
            compiler = work / "go2rust"
            output(["go", "build", "-buildvcs=false", "-o", str(compiler), "."], ROOT, GO_ENV)
        tools = work / "tools"
        tools.mkdir()
        sysroot = Path(output(["rustc", "--print", "sysroot"], ROOT, os.environ))
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to(sysroot / "bin" / name)
        for name in ("gcc", "cc", "ar", "as", "ld"):
            tool = shutil.which(name)
            require(tool is not None, f"missing linker tool: {name}")
            (tools / name).symlink_to(tool)
        require(shutil.which("go", path=str(tools)) is None, "Go leaked into the Rust PATH")
        home = work / "native-home"
        home.mkdir()
        env = {"PATH": str(tools), "HOME": str(home), "CARGO_HOME": str(home),
               "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "RUSTFLAGS": "-Awarnings"}
        for case in json.loads((FIXTURES / "cases.json").read_text()):
            verify_case(case, work, compiler, env)


if __name__ == "__main__":
    main()
