"""Required Rusty Gopher checks. No network, downloads, mutations of inputs, or model calls."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
# These are specimens, archived results or intentionally incomplete Go programs,
# not first-party packages. Every other tracked Go source directory is admitted.
DATA = {"benchmarks", "branch-proof", "evidence", "fixtures", "generated",
        "mapped-branch-proof", "oracle", "upstream"}
PROFILE = dict(GOENV="off", GOWORK="off", GOFLAGS="", GOEXPERIMENT="", GOOS="linux",
               GOARCH="amd64", GOAMD64="v1", GOTOOLCHAIN="local", GOTELEMETRY="off",
               CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off", CARGO_NET_OFFLINE="true",
               CARGO_INCREMENTAL="0", CARGO_TERM_COLOR="never")
TESTS = {"TestPrimes", "TestComposite"}


def check(ok, message):
    if not ok:
        raise RuntimeError(message)


def run(*args, cwd=ROOT, env=None, capture=False):
    args = [str(x) for x in args]
    env = env if env is not None else {**os.environ, **PROFILE}
    print("+", " ".join(args), flush=True)
    result = subprocess.run(args, cwd=cwd, env=env,
                            stdout=subprocess.PIPE if capture else None,
                            stderr=subprocess.PIPE if capture else None)
    if result.returncode:
        if capture:
            import sys
            sys.stderr.buffer.write(result.stdout + result.stderr)
        result.check_returncode()
    return result.stdout


def packages(paths):
    result = set()
    for filename in paths:
        p = Path(filename)
        if (p.suffix != ".go" or p.parts[0] in DATA or any(
                d == "testdata" or d == "vendor" or d.startswith((".", "_"))
                for d in p.parts[:-1])):
            continue
        result.add("." if p.parent == Path(".") else "./" + p.parent.as_posix())
    return sorted(result)


def go_checks(cli, race=False):
    tracked = run("git", "ls-files", "-z", capture=True).decode().split("\0")
    pkgs = packages(filter(None, tracked))
    check("." in pkgs, "root CLI disappeared from first-party packages")
    print("First-party Go packages:", " ".join(pkgs), flush=True)
    base = {**os.environ, **PROFILE}
    check(run("go", "version", env=base, capture=True).strip() ==
          b"go version go1.26.3 linux/amd64", "wrong qualification Go toolchain")
    if not race:
        run("go", "build", "-trimpath", "-buildvcs=false", "-o", cli, ".", env=base)
        run("go", "vet", *pkgs, env=base)
    if race:
        base["CGO_ENABLED"] = "1"
    args = ["go", "test", "-buildvcs=false", "-count=1", "-json"]
    rows = [json.loads(line) for line in run(*(args + (["-race"] if race else []) + pkgs),
                                            env=base, capture=True).splitlines()]
    skipped = [f"{r['Package']}/{r['Test']}" for r in rows
               if r["Action"] == "skip" and "Test" in r]
    passed = [r for r in rows if r["Action"] == "pass" and "Test" in r and "/" not in r["Test"]]
    check(any(r["Package"].endswith("/internal/compiler")
              and r["Test"] == "TestCompilerCapacityFactsFailClosed" for r in passed),
          "the moved compiler capacity fixture did not run")
    check(not skipped, "unexpected skipped Go tests: " + repr(skipped))
    print(f"{len(passed)} Go test roots passed; {len(skipped)} skipped", flush=True)


def rust_names(output):
    names = set()
    for name in re.findall(rb"^test (\S+) \.\.\. ok$", output, re.M):
        leaf = name.decode().split("::")[-1]
        name = leaf.removeprefix("g_").replace("_", "").lower()
        check(name not in names, "duplicate generated test name")
        names.add(name)
    check(not re.search(rb"\.\.\. ignored\b|\b[1-9][0-9]* ignored;", output),
          "skipped generated Rust tests")
    return names


def parity(cli):
    env = {**os.environ, **PROFILE}
    check(cli.is_file(), f"missing built CLI: {cli}")
    for exe in ("cargo", "rustc", "rustfmt"):
        v = run(exe, "--version", env=env, capture=True).decode().strip()
        print(v)
        if exe != "rustfmt":
            check(v.split()[1] == "1.93.1", f"wrong {exe} version: {v}")
    fixture = ROOT / "tooling/ci/testdata/private-main"
    with tempfile.TemporaryDirectory(prefix="rusty-gopher-parity-") as temp:
        w = Path(temp)
        src = w / "go-source"
        shutil.copytree(fixture, src)
        rows = [json.loads(l) for l in run("go", "test", "-json", "-count=1", ".",
                                           cwd=src, env=env, capture=True).splitlines()]
        got = [r["Test"] for r in rows if r["Action"] == "pass" and "Test" in r]
        check(sorted(got) == sorted(TESTS), f"incomplete original Go tests: {got}")
        run("go", "build", "-buildvcs=false", "-o", w/"go-bin", ".", cwd=src, env=env)
        original = subprocess.run([w/"go-bin"], cwd=w, env=env, capture_output=True)
        want = original.returncode, original.stdout, original.stderr
        check(want == (0, b"native 42\n", b""), f"unexpected reference output: {want!r}")
        for name, args in (("legacy", []), ("readable", ["--rust-layout", "readable"])):
            out = w/name
            # Omit --postprocess entirely: exercise the contributor's actual default.
            run(cli, "translate", "--source", src, "--package", ".", "--tests", "include",
                *args, "--out", out, env=env)
            receipt = json.loads((out/"go2rust-postprocess.json").read_text())
            check(receipt["mode"] == "fix" and receipt["cargo"].startswith("cargo 1.93.1 ")
                  and receipt["rustc"].startswith("rustc 1.93.1 ")
                  and receipt["rustfmt"].startswith("rustfmt "), "cargo-fix/format not proven")
            manifest = json.loads((out/"go2rust-manifest.json").read_text())
            check({r["go"] for r in manifest["files"]} == {"main.go","main_test.go"},
                  "missing production/test counterpart")
        shutil.rmtree(src)  # only the temporary copy
        tools = w/"native-tools"
        tools.mkdir()
        sysroot = Path(run("rustc", "--print", "sysroot", env=env, capture=True).decode().strip())
        for name in ("cargo", "rustc", "rustdoc"):
            (tools/name).symlink_to(sysroot/"bin"/name)
        for name in ("cc","gcc","as","ld","ar"):
            if location := shutil.which(name):
                (tools/name).symlink_to(location)
        native = {**env, "PATH":str(tools), "RUSTC":str(tools/"rustc")}
        check(not shutil.which("go", path=native["PATH"]), "Go visible in Rust test environment")
        for name in ("legacy", "readable"):
            out = w/name
            for profile, flags in (("debug", []), ("release", ["--release"])):
                e = {**native, "CARGO_TARGET_DIR": str(w/f"target-{name}")}
                stdout = run(tools/"cargo", "test", "--locked", "--offline", *flags, "--",
                             "--test-threads=1", cwd=out, env=e, capture=True)
                observed = rust_names(stdout)
                check(observed == {t.lower() for t in TESTS},
                      f"{name}/{profile}: wrong generated test names {observed}")
                run(tools/"cargo", "build", "--locked", "--offline", "--bins", *flags, cwd=out, env=e)
                meta = json.loads(run(tools/"cargo", "metadata", "--format-version=1", "--no-deps",
                                      "--locked", "--offline", cwd=out, env=e, capture=True))
                (binary,) = [t["name"] for p in meta["packages"] for t in p["targets"] if "bin" in t["kind"]]
                r = subprocess.run([w/f"target-{name}"/profile/binary], cwd=out, env=e, capture_output=True)
                check((r.returncode, r.stdout, r.stderr) == want, f"{name}/{profile}: Go/Rust differ")
                print(f"{name}/{profile}: matched Go program and both named Go tests", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=("go","parity","race"))
    parser.add_argument("compiler", type=Path)
    a = parser.parse_args()
    cli = a.compiler.resolve()
    if a.command == "parity":
        parity(cli)
    else:
        go_checks(cli, race=a.command == "race")


if __name__ == "__main__":
    main()
