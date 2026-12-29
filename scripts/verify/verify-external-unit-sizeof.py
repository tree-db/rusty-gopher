#!/usr/bin/env python3
"""Verify checked stock external unit layout on the pinned Go and Rust targets."""

import argparse
from collections import Counter
import hashlib
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import subprocess
import tempfile


OWNER = Path("math/bits")
FIXTURE = "unit_sizeof_test.go"
PROFILE = "go1.26.3-linux-amd64-v1-heap"
ROOTS = Counter(("Example", "TestNativeWordWidth", "TestConstantOperandIsUnevaluated"))
FIXTURE_REFUSAL = {"code": "unsupported", "path": str(OWNER / FIXTURE),
                   "line": 7, "column": 2, "detail": "unsupported import unsafe"}
STOCK_REFUSAL = dict(FIXTURE_REFUSAL, path=str(OWNER / "bits_test.go"), line=11)


def run(command, env, cwd=None, *, status=0):
    print(shlex.join(map(str, command)), flush=True)
    result = subprocess.run(command, cwd=cwd, env=env, text=True, capture_output=True, check=False)
    if result.returncode != status:
        raise AssertionError((result.returncode, status, result.stdout, result.stderr))
    return result


def hashes(directory):
    return {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in directory.glob("*.go")}


def replace(source, old, new):
    assert source.count(old) == 1, old
    return source.replace(old, new, 1)


def translate(compiler, source, out, env, *flags, refusal=None):
    result = run([compiler, "translate", "--source", source, "--stock-stdlib",
                  "--package", "./math/bits", "--tests", "unit-examples",
                  "--append-profile", PROFILE, "--postprocess", "none", "--out", out, *flags],
                 env, status=2 if refusal else 0)
    if refusal:
        assert not out.exists() and not result.stdout and json.loads(result.stderr) == refusal, result
        print(result.stderr.strip())
    else:
        assert (out / "src/ported/math/bits/unit_sizeof_test.rs").is_file()


def rust_environment(work, env):
    tools = work / "tools"
    tools.mkdir()
    sysroot = Path(run(["rustc", "--print", "sysroot"], env).stdout.strip())
    for program in ("cargo", "rustc", "rustdoc"):
        (tools / program).symlink_to(sysroot / "bin" / program)
    for program in ("cc", "gcc", "as", "ar", "ld"):
        (tools / program).symlink_to(shutil.which(program))
    assert shutil.which("go", path=str(tools)) is None
    home = work / "rust-home"
    tmp = home / "tmp"
    tmp.mkdir(parents=True)
    return {"PATH": str(tools), "HOME": str(home), "TMPDIR": str(tmp),
            "CARGO_HOME": str(home / "cargo"), "CARGO_BUILD_JOBS": "1",
            "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0", "CARGO_NET_OFFLINE": "true"}


def run_rust(crate, env, *, failure=None):
    for opts in ([], ["--release"]):
        result = run(["cargo", "test", "--lib", "--offline", "--locked", *opts], env, cwd=crate,
                     status=101 if failure else 0)
        print(result.stdout, end="")
        ok = Counter(re.findall(r"^test [^ ]*::g_(\w+) \.\.\. ok$", result.stdout, re.MULTILINE))
        if failure:
            assert failure in result.stdout + result.stderr, result
            print(failure)
            assert re.search(r"^test [^ ]*::g_TestNativeWordWidth \.\.\. FAILED$", result.stdout, re.MULTILINE), result
            assert ok == ROOTS - Counter(("TestNativeWordWidth",)), result
        else:
            assert ok == ROOTS, result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=lambda path: Path(path).resolve(strict=True))
    parser.add_argument("--baseline", type=lambda path: Path(path).resolve(strict=True))
    args = parser.parse_args()
    env = os.environ.copy()
    for key in ("GOFLAGS", "GOEXPERIMENT", "GODEBUG", "GOCOMPILEDEBUG"):
        env.pop(key, None)
    env.update(GOENV="off", GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off",
               GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOMAXPROCS="1")
    go = shutil.which("go")
    assert go and run([go, "version"], env).stdout.split()[2:] == ["go1.26.3", "linux/amd64"]
    assert run(["rustc", "--version"], env).stdout.split()[1] == "1.93.1"
    assert run(["cargo", "--version"], env).stdout.split()[1] == "1.93.1"
    sdk = Path(run([go, "env", "GOROOT"], env).stdout.strip()).resolve(strict=True)
    stock = sdk / "src" / OWNER
    before = hashes(stock)

    repo = Path(__file__).resolve().parents[2]
    fixture = (repo / "oracle" / "rebuilt-layout" / (FIXTURE + ".in")).read_text()
    with tempfile.TemporaryDirectory(prefix="rg-external-unit-sizeof-") as temp:
        work = Path(temp).resolve()
        private = work / "go"
        run(["cp", "-a", "--reflink=auto", "--", sdk, private], env)
        pkg = private / "src" / OWNER
        assert pkg.resolve(strict=True) == pkg
        pkg.chmod(pkg.stat().st_mode | 0o700)
        removed = ("bits_test.go", "example_test.go", "example_math_test.go")
        for name in removed:
            (pkg / name).unlink()
        assert hashes(pkg) == {name: digest for name, digest in before.items() if name not in removed}
        test = pkg / FIXTURE
        test.write_text(fixture)
        native_env = dict(env, GOROOT=str(private))
        native = [go, "test", "-p", "1", "-count=1", "-buildvcs=false", "-v"]
        result = run([*native, "math/bits"], native_env)
        assert Counter(re.findall(r"^--- PASS: (\w+) ", result.stdout, re.MULTILINE)) == ROOTS, result
        print(result.stdout, end="")
        if args.baseline:
            translate(args.baseline, sdk / "src", work / "stock-red", env, refusal=STOCK_REFUSAL)
            translate(args.baseline, private / "src", work / "pilot-red", native_env, refusal=FIXTURE_REFUSAL)

        product = work / "good"
        translate(args.compiler, private / "src", product, native_env)
        translate(args.compiler, private / "src", work / "repeat", native_env)
        run(["diff", "-rq", "--", product, work / "repeat"], env)
        rust_env = rust_environment(work, env)
        run_rust(product, rust_env)

        # These are ordinary parser inputs, never layout proof inputs.
        # Each must work alongside the checked unsafe import and alias.
        extra = pkg / "spare_test.go"
        spare = "package bits_test\n"
        extra.write_text(spare + "//" + "x" * (1 << 20))
        for case in ("large", "linked"):
            if case == "linked":
                extra.unlink()
                (pkg / "spare.txt").write_text(spare)
                extra.symlink_to("spare.txt")
            result = run([*native, "math/bits"], native_env)
            assert Counter(re.findall(r"^--- PASS: (\w+) ", result.stdout, re.MULTILINE)) == ROOTS, result
            output = work / case
            translate(args.compiler, private / "src", output, native_env)
            run_rust(output, rust_env)
        extra.unlink()
        (pkg / "spare.txt").unlink()

        # A file that uses the layout exception must itself pass capture.
        test.write_text(fixture + "//" + "x" * (1 << 20))
        translate(args.compiler, private / "src", work / "large-proof", native_env, refusal=FIXTURE_REFUSAL)
        test.rename(pkg / "layout.txt")
        (pkg / "layout.txt").write_text(fixture)
        test.symlink_to("layout.txt")
        translate(args.compiler, private / "src", work / "linked-proof", native_env, refusal=FIXTURE_REFUSAL)
        test.unlink()
        (pkg / "layout.txt").rename(test)

        wrong = "word width = 64; sizeof predicts 56"
        test.write_text(replace(fixture, "derived := width * 8", "derived := width * 7"))
        result = run([*native, "math/bits"], native_env, status=1)
        assert wrong in result.stdout and "--- FAIL: TestNativeWordWidth " in result.stdout, result
        assert Counter(re.findall(r"^--- PASS: (\w+) ", result.stdout, re.MULTILINE)) == (
            ROOTS - Counter(("TestNativeWordWidth",))), result
        print(result.stdout, end="")
        failed = work / "wrong"
        translate(args.compiler, private / "src", failed, native_env)
        run_rust(failed, rust_env, failure=wrong)

        controls = {
            "mixed": fixture + "\nvar _ = memory.Alignof(uint(0))\n",
            "pointer-builtin": fixture + "\nvar _ = memory.Pointer(nil)\n",
            "pointer-operand": replace(replace(fixture, "measured uint", "measured *uint"),
                                       "machineWord(measured)", "machineWord(*measured)"),
            "implicit-pointer": replace(replace(fixture, "measured uint", "measured *struct{ word uint }"),
                                        "machineWord(measured)", "machineWord(measured.word)"),
            "unsafe-pointer-operand": replace(
                replace(fixture, 'memory "unsafe"\n', 'memory "unsafe"\n\tanother "unsafe"\n'),
                "machineWord(measured)", "machineWord(uintptr(another.Add(nil, measured)))"),
            "other-type": replace(fixture, "machineWord = uint", "machineWord = uint64"),
            "unselected": fixture + "\nfunc helperWidth(t uint) uintptr { return memory.Sizeof(t) }\n",
        }
        for name, source in controls.items():
            test.write_text(source)
            run([*native, "-run", "^$", "math/bits"], native_env)
            translate(args.compiler, private / "src", work / name, native_env, refusal=FIXTURE_REFUSAL)

        test.write_text(fixture + "\nfunc genericWidth[T any](t T) uintptr { return memory.Sizeof(t) }\n")
        run([*native, "-run", "^$", "math/bits"], native_env)
        translate(args.compiler, private / "src", work / "nonconstant", native_env,
                  refusal=dict(FIXTURE_REFUSAL, line=31, column=1,
                               detail="generic function parameter and result must be a type parameter or exact scalar"))

        test.write_text(fixture)
        translate(args.compiler, private / "src", work / "omitted-root", native_env,
                  "--omit-unit-root", "TestNativeWordWidth", refusal=FIXTURE_REFUSAL)
        translate(args.compiler, private / "src", work / "wrong-target", dict(native_env, GOAMD64="v2"),
                  refusal={"code": "stock-arithmetic", "path": "", "line": 0, "column": 0,
                           "detail": "requires pinned Go 1.26.3 linux/amd64 v1 with empty GOFLAGS and GOEXPERIMENT"})

        alias_refusal = dict(FIXTURE_REFUSAL, line=10, column=6,
                             detail="type alias requires an already selected plain, non-generic named record")
        for name, source in (
            ("alias-used-outside", replace(fixture, "var measured uint", "var measured machineWord")),
            ("alias-used-by-omitted-helper", fixture + "\nfunc helperWord() machineWord { return 1 }\n"),
        ):
            test.write_text(source)
            run([*native, "math/bits"], native_env)
            translate(args.compiler, private / "src", work / name, native_env, refusal=alias_refusal)

    assert hashes(stock) == before


if __name__ == "__main__":
    main()
