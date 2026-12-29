#!/usr/bin/env python3
"""Compare bounded external-unit recovery in stock Go and Go-free Rust."""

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


PROFILE = "go1.26.3-linux-amd64-v1-heap"
OWNER = Path("math/bits")
FIXTURE = "runtime_error_test.go"
ROOTS = Counter(("Example", "TestExternalRuntimeErrorZero", "TestExternalRuntimeErrorOverflow",
                 "TestExternalRuntimeErrorNoPanic", "TestExternalRuntimeErrorString"))
OVERFLOW = "runtime error: integer overflow"
NIL_ERROR = "runtime error: invalid memory address or nil pointer dereference"


def run(command, env, cwd=None, *, status=0):
    print(shlex.join(map(str, command)), flush=True)
    result = subprocess.run(command, env=env, cwd=cwd, text=True, capture_output=True, check=False)
    if result.returncode != status:
        raise AssertionError((result.returncode, status, result.stdout, result.stderr))
    return result


def source_hashes(directory):
    return {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in directory.glob("*.go")}


def replace(source, old, new):
    assert source.count(old) == 1, old
    return source.replace(old, new, 1)


def put_source(path, text, work):
    staged = work / "staged.go"
    staged.write_text(text)
    staged.replace(path)


def translate(compiler, env, source, out, *, refusal=None, file=FIXTURE, line=6):
    result = run([compiler, "translate", "--source", source, "--stock-stdlib", "--package", "./math/bits",
                  "--tests", "unit-examples", "--append-profile", PROFILE, "--postprocess", "none",
                  "--out", out], env, status=2 if refusal else 0)
    if refusal:
        expected = {"code": "unsupported", "path": f"math/bits/{file}", "line": line, "column": 2,
                    "detail": refusal}
        assert not out.exists() and not result.stdout and json.loads(result.stderr) == expected, result
        print(result.stderr.strip())
    else:
        assert out.joinpath("src/ported/math/bits/runtime_error_test.rs").is_file()


def cargo(work, env, crate, profile, *test_args, status=0):
    args = ["--release"] if profile == "release" else []
    return run([str(work / "tools/cargo"), "test", "--offline", "--locked", "--lib", *args, *test_args],
               env, cwd=crate, status=status)


def check_foreign_unwind(work, rust_env, product, profile):
    mutant = work / "foreign"
    shutil.copytree(product, mutant, ignore=shutil.ignore_patterns("target"))
    path = mutant / "src/ported/math/bits/runtime_error_test.rs"
    source = path.read_text()
    old = re.findall(r"crate::go_typed_panic::panic_builtin_str\([^\n]*\);", source)
    assert len(old) == 1, old
    path.write_text(replace(source, old[0], """{
let marker = Box::new(ForeignPanic("runtime error: integer overflow"));
FOREIGN_ADDRESS.store((&*marker as *const ForeignPanic) as usize, std::sync::atomic::Ordering::Relaxed);
std::panic::resume_unwind(marker);
};""") + """
struct ForeignPanic(&'static str);
static FOREIGN_ADDRESS: std::sync::atomic::AtomicUsize = std::sync::atomic::AtomicUsize::new(0);

#[test]
fn foreign_payload_escapes() {
    let caught = std::panic::catch_unwind(g_TestExternalRuntimeErrorString).unwrap_err();
    let marker = caught.downcast::<ForeignPanic>().ok().expect("changed panic type");
    assert_eq!(marker.0, "runtime error: integer overflow");
    assert_eq!((&*marker as *const ForeignPanic) as usize, FOREIGN_ADDRESS.load(std::sync::atomic::Ordering::Relaxed));
}
""")
    result = cargo(work, rust_env, mutant, profile, "foreign_payload_escapes")
    assert re.search(r"foreign_payload_escapes \.\.\. ok", result.stdout), result
    print("PASS: foreign unwind retains the exact typed payload and allocation")
    shutil.rmtree(mutant)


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
    assert go
    assert run([go, "version"], env).stdout.split()[2:] == ["go1.26.3", "linux/amd64"]
    assert run(["rustc", "--version"], env).stdout.split()[1] == "1.93.1"
    assert run(["cargo", "--version"], env).stdout.split()[1] == "1.93.1"
    goroot = Path(run([go, "env", "GOROOT"], env).stdout.strip()).resolve(strict=True)
    stock = goroot / "src" / OWNER
    assert stock.resolve(strict=True) == stock
    before = source_hashes(stock)
    assert {"bits_test.go", "example_test.go", "example_math_test.go", "export_test.go"} <= before.keys()

    repo = Path(__file__).resolve().parents[2]
    fixture = (repo / "oracle" / "rebuilt-recovery" / (FIXTURE + ".in")).read_text()
    with tempfile.TemporaryDirectory(prefix="rg-external-runtime-error-") as temp:
        work = Path(temp).resolve()
        private = work / "go"
        run(["cp", "-a", "--reflink=auto", "--", goroot, private], env)
        pkg = private / "src" / OWNER
        assert pkg.resolve(strict=True) == pkg
        pkg.chmod(pkg.stat().st_mode | 0o700)
        for name in ("bits_test.go", "example_test.go", "example_math_test.go"):
            (pkg / name).unlink()
        assert source_hashes(pkg) == {name: digest for name, digest in before.items() if (pkg / name).is_file()}
        test = pkg / FIXTURE
        put_source(test, fixture, work)
        native_env = dict(env, GOROOT=str(private))
        native = [go, "test", "-p", "1", "-count=1", "-buildvcs=false", "-v"]
        result = run([*native, "math/bits"], native_env)
        assert Counter(re.findall(r"^--- PASS: (\w+) ", result.stdout, re.MULTILINE)) == ROOTS, result
        print(result.stdout, end="")
        if args.baseline:
            translate(args.baseline, env, goroot / "src", work / "stock-red",
                      refusal="unsupported import runtime", file="bits_test.go", line=9)
            translate(args.baseline, native_env, private / "src", work / "pilot-red", refusal="unsupported import runtime")

        product = work / "native"
        translate(args.compiler, native_env, private / "src", product)
        translate(args.compiler, native_env, private / "src", work / "repeat")
        run(["diff", "-rq", "--", product, work / "repeat"], env)

        tools = work / "tools"
        tools.mkdir()
        sysroot = Path(run(["rustc", "--print", "sysroot"], env).stdout.strip())
        for program in ("cargo", "rustc", "rustdoc"):
            (tools / program).symlink_to(sysroot / "bin" / program)
        for program in ("cc", "gcc", "as", "ar", "ld"):
            (tools / program).symlink_to(shutil.which(program))
        assert shutil.which("go", path=str(tools)) is None
        home = work / "home"
        tmp = home / "tmp"
        tmp.mkdir(parents=True)
        rust_env = {"PATH": str(tools), "HOME": str(home), "TMPDIR": str(tmp),
                    "CARGO_HOME": str(home / "cargo"), "CARGO_BUILD_JOBS": "1",
                    "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
                    "CARGO_NET_OFFLINE": "true"}
        for profile in ("debug", "release"):
            result = cargo(work, rust_env, product, profile)
            observed = re.findall(r"^test [^ ]*::g_(\w+) \.\.\. ok$", result.stdout, re.MULTILINE)
            assert Counter(observed) == ROOTS, result
            print(result.stdout, end="")
            check_foreign_unwind(work, rust_env, product, profile)

        controls = {
            "neighbor": fixture + "\nvar _ = sys.GOMAXPROCS\n",
            "indirect": fixture.replace("caught := recover()", "caught := indirect()")
                        + "\nfunc indirect() any { return recover() }\n",
            "escape": replace(fixture, 'test.Errorf("wrong divide-by-zero panic: %q", failure.Error())',
                              'test.Errorf("wrong divide-by-zero panic: %q", failure)'),
            "second-defer": replace(fixture, "a, b := Div32(0, 1, 0)", "defer func() {}(); a, b := Div32(0, 1, 0)"),
            "lookalike": replace(fixture, "caught.(sys.Error); !matches || failure.Error() != \"runtime error: integer divide by zero\"",
                                "caught.(LocalError); !matches || failure.Error() != \"runtime error: integer divide by zero\"")
                        + "\ntype LocalError interface { Error() string; RuntimeError() }; var _ sys.Error\n",
        }
        for key, source in controls.items():
            put_source(test, source, work)
            run([*native, "-run", "^$", "math/bits"], native_env)
            translate(args.compiler, native_env, private / "src", work / key, refusal="unsupported import runtime")

        module = work / "ordinary"
        module.mkdir()
        (module / "go.mod").write_text("module test.invalid/recovery\n\ngo 1.26\n")
        (module / "sample.go").write_text("package sample\n")
        (module / "sample_test.go").write_text("""package sample_test

import (
    sys "runtime"
    "testing"
)

func TestUnpinned(t *testing.T) {
    defer func() {
        if caught := recover(); caught != nil {
            t.Error("panic")
        } else if failure, matches := caught.(sys.Error); matches && failure.Error() == failure.Error() {
            t.Error("nil asserted as runtime error")
        }
    }()
}
""")
        run([*native, "."], env, cwd=module)
        out = work / "ordinary-out"
        result = run([args.compiler, "translate", "--source", module, "--package", ".", "--tests",
                      "unit-examples", "--postprocess", "none", "--out", out], env, status=2)
        assert not out.exists() and not result.stdout and json.loads(result.stderr) == {
            "code": "unsupported", "path": "sample_test.go", "line": 4, "column": 5,
            "detail": "unsupported import runtime",
        }, result
        print(result.stderr.strip())

        stock_call = "a, b := Div32(0, 1, 0)\n\ttest.Errorf(\"division returned %v and %v\", a, b)"
        negative = replace(fixture, stock_call, f'panic("{OVERFLOW}")')
        for name, source, diagnostic in (
            ("nil-error", negative, NIL_ERROR),
            ("wrong-runtime-message", replace(fixture, stock_call, "Div32(1, 0, 1)"),
             f'wrong divide-by-zero panic: "{OVERFLOW}"'),
        ):
            put_source(test, source, work)
            result = run([*native, "-run", "^TestExternalRuntimeErrorZero$", "math/bits"], native_env, status=1)
            assert diagnostic in result.stdout + result.stderr, result
            failed = work / name
            translate(args.compiler, native_env, private / "src", failed)
            for profile in ("debug", "release"):
                result = cargo(work, rust_env, failed, profile, "g_TestExternalRuntimeErrorZero", status=101)
                assert diagnostic in result.stdout + result.stderr, result
            print(f"PASS: native Go and both Rust profiles failed with {diagnostic}")
    assert source_hashes(stock) == before


if __name__ == "__main__":
    main()
