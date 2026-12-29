#!/usr/bin/env python3
"""Check stock external unit recovery, callable order and panic identity."""

import argparse
from collections import Counter
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import tempfile


helpers = runpy.run_path(str(Path(__file__).with_name("verify-external-unit-sizeof.py")))
hashes = helpers["hashes"]
replace = helpers["replace"]
run = helpers["run"]
rust_environment = helpers["rust_environment"]

OWNER = Path("math/bits")
FILENAME = "unit_panic_test.go"
PROFILE = "go1.26.3-linux-amd64-v1-heap"
REFUSAL = "defer/recover requires one leading typed string-error recovery into a named result"
STATIC_DEFER = "static defer does not support a deferred statement inside a function literal"
REPORT = "required a panic"
STOCK_NEXT = "non-scalar or named type: func(x uint, y uint) (hi uint, lo uint)"
FOLLOWUP = ("TestMulDiv", "TestMulDiv32", "TestMulDiv64")
DIRECT = '''	checkPanic(func() {
		panic("direct")
	})'''
TABLE = '''		checkPanic(func() { op(^uint64(0), 1) })'''
FIXTURE = '''package bits_test

import (
	"fmt"
	. "math/bits"
	"testing"
)

func ordered(label string, n uint64) uint64 {
	println(label)
	return n
}

func TestPrivateDirect(t *testing.T) {
	checkPanic := func(f func()) {
		defer func() {
			if got := recover(); got == nil {
				t.Fatalf("required a panic")
			}
		}()
		f()
	}
''' + DIRECT + '''
	checkPanic(func() { Div64(0, 1, 0) })
	println("direct-continued")
}

func TestPrivateRows(t *testing.T) {
	var total uint64
	ops := []func(uint64, uint64) uint64{
		func(a, b uint64) uint64 {
			println("row-add")
			x, c := Add64(ordered("first", a), ordered("second", b), ordered("third", 0))
			if c != 0 { panic("sum") }
			return x
		},
		func(a, b uint64) uint64 {
			println("row-carry")
			x, c := Add64(ordered("first", a), ordered("second", b), ordered("third", 1))
			if c != 0 { panic("carry") }
			return x
		},
	}
	for _, op := range ops {
		checkPanic := func(f func()) {
			defer func() {
				if recovered := recover(); recovered == nil {
					t.Fatalf("required a panic")
				}
			}()
			f()
		}
''' + TABLE + '''
		total += op(1, 2)
	}
	if total != 7 { t.Fatalf("wrong row total: %d", total) }
	println("range-continued")
}

func Example() {
	fmt.Println(uint(7))
	// Output: 7
}
'''
ROOTS = Counter(("TestPrivateDirect", "TestPrivateRows", "Example"))
TRACE = ["direct-continued"] + [
    step for row in ("row-add", "row-carry")
    for _ in range(2) for step in (row, "first", "second", "third")
] + ["range-continued"]


def translate(compiler, stock, output, env, *, refusal=None):
    result = run([compiler, "translate", "--source", stock, "--stock-stdlib",
                  "--package", "./math/bits", "--tests", "unit-examples",
                  "--append-profile", PROFILE, "--postprocess", "none", "--out", output],
                 env, status=2 if refusal else 0)
    if refusal:
        assert not output.exists() and not result.stdout, result
        diag = json.loads(result.stderr)
        assert diag == refusal, result
        print(result.stderr.strip())
    else:
        assert (output / "src/ported/math/bits" / FILENAME.replace(".go", ".rs")).is_file()


def refusal(path, line, column, detail=REFUSAL):
    return dict(code="unsupported", path=str(OWNER / path), line=line, column=column,
                detail=detail)


def traces(output):
    words = "|".join(dict.fromkeys(TRACE))
    return re.findall(rf"^(?:test \S+ \.\.\. )?({words})$", output, re.MULTILINE)


def compare_native(go, env, *, missing=False, terminating=False):
    failure = missing or terminating
    result = run([go, "test", "-p", "1", "-count=1", "-buildvcs=false", "-v", "math/bits"],
                 env, status=1 if failure else 0)
    print(result.stdout, end="")
    assert traces(result.stdout) == (TRACE[1:] if failure else TRACE), result
    good = Counter(re.findall(r"^--- PASS: (\w+) ", result.stdout, re.MULTILINE))
    expected = ROOTS - Counter(("TestPrivateDirect",)) if failure else ROOTS
    assert good == expected, result
    if failure:
        assert "--- FAIL: TestPrivateDirect " in result.stdout, result
        assert ("terminated inside callback" if terminating else REPORT) in result.stdout, result
        if terminating:
            # Go runs the deferred function on Goexit. A second Fatalf
            # from that defer is not represented by this lowering.
            assert REPORT in result.stdout, result


def compare_rust(output, env, *, detail=None):
    failure = detail is not None
    for profile in ([], ["--release"]):
        result = run(["cargo", "test", "--lib", "--offline", "--locked", *profile,
                      "--", "--nocapture", "--test-threads=1"], env, cwd=output,
                     status=101 if failure else 0)
        print(result.stdout, end="")
        observed = traces(result.stdout + result.stderr)
        assert observed == (TRACE[1:] if failure else TRACE), observed
        print("ordered observations:", *observed)
        seen = re.findall(r"^test \S+::g_(\w+) \.\.\. (?:[\w-]+\n)*(ok|FAILED)$",
                          result.stdout, re.MULTILINE)
        good = Counter(name for name, verdict in seen if verdict == "ok")
        expected = ROOTS - Counter(("TestPrivateDirect",)) if failure else ROOTS
        assert good == expected, result
        if failure:
            assert Counter(name for name, verdict in seen if verdict == "FAILED") == Counter(("TestPrivateDirect",)), result
            logs = result.stdout + result.stderr
            assert detail in logs, logs
            if detail != REPORT:
                assert REPORT not in logs, logs
            print(detail)


def compare_stock(compiler, sdk, work, go, env, rust_env):
    stock = sdk / "src"
    translate(compiler, stock, work / "stock-full", env,
              refusal=refusal("bits_test.go", 934, 13, STOCK_NEXT))
    native_env = dict(env, GOFLAGS="-gcflags=all=-d=variablemakethreshold=0")
    native = run([go, "test", "-p", "1", "-count=1", "-v", "-run", "^(Test|Example)", "math/bits"],
                 native_env)
    print(native.stdout, end="")
    passed = Counter(re.findall(r"^--- PASS: (\w+) ", native.stdout, re.MULTILINE))
    assert sum(passed.values()) == 62 and len(passed) == 62, passed
    assert all(passed[name] == 1 for name in FOLLOWUP), passed
    expected = passed - Counter(FOLLOWUP)
    output = work / "stock-59"
    omit = [word for root in FOLLOWUP for word in ("--omit-unit-root", root)]
    args = [compiler, "translate", "--source", stock, "--stock-stdlib", "--package", "./math/bits",
            "--tests", "unit-examples", "--append-profile", PROFILE, "--postprocess", "none", *omit,
            "--out", output]
    run(args, env)
    for profile in ([], ["--release"]):
        result = run(["cargo", "test", "--lib", "--offline", "--locked", *profile], rust_env, cwd=output)
        print(result.stdout, end="")
        found = Counter(re.findall(r"^test \S+::g_(\w+) \.\.\. ok$", result.stdout, re.MULTILINE))
        assert found == expected, (expected - found, found - expected)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=lambda path: Path(path).resolve(strict=True))
    parser.add_argument("--baseline", type=lambda path: Path(path).resolve(strict=True))
    parser.add_argument("--baseline-only", action="store_true")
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
    assert (sdk / "test/recover2.go").is_file()
    baseline_stock = sdk / "src" / OWNER
    input_hashes = hashes(baseline_stock)

    with tempfile.TemporaryDirectory(prefix="rg-external-unit-panic-") as temp:
        work = Path(temp).resolve()
        if args.baseline or args.baseline_only:
            translate(args.baseline or args.compiler, sdk / "src", work / "stock-red", env,
                      refusal=refusal("bits_test.go", 851, 4))
        private = work / "go"
        run(["cp", "-a", "--reflink=auto", "--", sdk, private], env)
        pkg = private / "src" / OWNER
        assert pkg.resolve(strict=True) == pkg
        pkg.chmod(pkg.stat().st_mode | 0o700)
        removed = ("bits_test.go", "example_test.go", "example_math_test.go")
        for name in removed:
            (pkg / name).unlink()
        retained = {name: digest for name, digest in input_hashes.items() if name not in removed}
        assert hashes(pkg) == retained
        fixture = pkg / FILENAME
        fixture.write_text(FIXTURE)
        native_env = dict(env, GOROOT=str(private))
        compare_native(go, native_env)
        if args.baseline or args.baseline_only:
            translate(args.baseline or args.compiler, private / "src", work / "fixture-red",
                      native_env, refusal=refusal(FILENAME, 16, 3))
        if args.baseline_only:
            return
        rust_env = rust_environment(work, env)
        external_only_inputs(args.compiler, private, work, go, native_env, rust_env)
        qualify(args.compiler, private, work, fixture, go, native_env, rust_env)
        fixture.unlink()
        assert hashes(pkg) == retained
        compare_stock(args.compiler, sdk, work, go, env, rust_env)
    assert hashes(baseline_stock) == input_hashes


def external_only_inputs(compiler, private, work, go, native_env, rust_env):
    # No internal test files means no rebuilt runtime/testing SDK receipt.
    src = private / "src"
    export = src / OWNER / "export_test.go"
    export.rename(work / export.name)
    compare_native(go, native_env)
    translate(compiler, src, work / "external", native_env)
    compare_rust(work / "external", rust_env)
    tools = work / "edit-tools"
    tools.mkdir()
    for name in ("cargo", "rustfmt"):
        tool = tools / name
        tool.write_text("""#!/bin/sh
set -eu
case "$1" in
  fmt) test -f "$4"; printf '\\n' >> "$CHANGED" ;;
  --version) echo test-tool ;;
  *) exit 1 ;;
esac
""")
        tool.chmod(0o755)
    for name in ("error.go", "panic.go"):
        path = src / "runtime" / name
        assert path.resolve(strict=True) == path
        saved = path.read_bytes()
        mode = path.stat().st_mode
        path.chmod(mode | 0o200)
        dest = work / ("stale-" + name)
        edit = dict(native_env, CHANGED=str(path), PATH=str(tools) + os.pathsep + native_env["PATH"])
        result = run([compiler, "translate", "--source", src, "--stock-stdlib", "--package", "./math/bits",
                      "--tests", "unit-examples", "--append-profile", PROFILE,
                      "--postprocess", "fmt", "--out", dest], edit, status=2)
        # Formatting may invoke the tool more than once. Every invocation
        # appends exactly one newline to the private copy.
        changed = path.read_bytes()
        assert changed.startswith(saved) and re.fullmatch(b"\n+", changed[len(saved):]), result
        assert result.stderr == f"external unit input changed after capture: runtime/{name}\n", result
        assert not result.stdout and not os.path.lexists(dest) and not list(work.glob(".go2rust-stage-*"))
        path.write_bytes(saved)
        path.chmod(mode)
    (work / export.name).rename(export)


def capture_controls():
    read = '\tx := 0\n\tread := func() int { return x }\n'
    direct = replace(FIXTURE, DIRECT, read + DIRECT.replace('panic("direct")',
                     'x = 1; panic("direct")') + '\n\tprintln(read())')
    rows = replace(FIXTURE, '\tvar total uint64', read + '\tvar total uint64')
    rows = replace(rows, TABLE, TABLE.replace('op(', 'x = 1; op('))
    rows = replace(rows, '\tif total !=', '\tprintln(read())\n\tif total !=')
    for name, source in (("direct-write", direct), ("range-write", rows)):
        assert source.count("x = 1;") == 1
        line = source[:source.index("x = 1;")].count("\n") + 1
        column = source.splitlines()[line - 1].index("x = 1;") + 1
        yield name, source, line, column


def check_unwind_identity(output, rust_env, rust_file, original, direct_panic, name):
    # Catch outside the generated observer. A panic hook or a marker printed
    # before the unwind cannot tell us what the observer actually propagated.
    payload = ('ForeignPanic("foreign Rust unwind")' if name == "foreign" else '"Go test Fatalf"')
    kind = "ForeignPanic" if name == "foreign" else "&'static str"
    probe = """{
        let marker = Box::new(EXPECTED);
        ADDRESS.store((&*marker as *const Payload) as usize, std::sync::atomic::Ordering::Relaxed);
        std::panic::resume_unwind(marker)
    }"""
    harness = """
#[derive(Debug, PartialEq)]
struct ForeignPanic(&'static str);
type Payload = KIND;
const EXPECTED: Payload = VALUE;
static ADDRESS: std::sync::atomic::AtomicUsize = std::sync::atomic::AtomicUsize::new(0);

#[test]
fn original_unwind_escapes() {
    let caught = std::panic::catch_unwind(g_TestPrivateDirect).unwrap_err();
    let marker = caught.downcast::<Payload>().ok().expect("changed panic type");
    assert_eq!(*marker, EXPECTED);
    assert_eq!((&*marker as *const Payload) as usize, ADDRESS.load(std::sync::atomic::Ordering::Relaxed));
}
"""
    edited = replace(original, direct_panic, probe)
    rust_file.write_text(edited + harness.replace("KIND", kind).replace("VALUE", payload))
    for profile in ([], ["--release"]):
        result = run(["cargo", "test", "--lib", "--offline", "--locked", *profile,
                      "original_unwind_escapes"], rust_env, cwd=output)
        assert re.search(r"original_unwind_escapes \.\.\. ok", result.stdout), result
        print("PASS: original unwind type, value and allocation", name, profile)


def qualify(compiler, private, work, fixture, go, native_env, rust_env):
    translate(compiler, private / "src", work / "good", native_env)
    translate(compiler, private / "src", work / "repeat", native_env)
    run(["diff", "-rq", "--", work / "good", work / "repeat"], native_env)
    compare_rust(work / "good", rust_env)

    missing = replace(FIXTURE, DIRECT, '	checkPanic(func() { println("normal completion") })')
    fixture.write_text(missing)
    compare_native(go, native_env, missing=True)
    translate(compiler, private / "src", work / "missing", native_env)
    compare_rust(work / "missing", rust_env, detail=REPORT)

    for name, payload, note in (
            ("foreign", 'panic!("foreign Rust unwind")', "foreign Rust unwind"),
            ("test-termination", 'std::panic::resume_unwind(Box::new("Go test Fatalf"))', "native test termination")):
        fixture.write_text(FIXTURE)
        output = work / name
        translate(compiler, private / "src", output, native_env)
        rust_file = output / "src/ported/math/bits" / FILENAME.replace(".go", ".rs")
        original_payload = ",".join(str(byte) for byte in b"direct")
        direct_panic = (
            "crate::go_typed_panic::panic_builtin_str("
            f"crate::go_string::Str::new(&[{original_payload},]))"
        )
        original = rust_file.read_text()
        edited = replace(original, direct_panic,
                         '{ eprintln!("' + note + '"); ' + payload + ' }')
        rust_file.write_text(edited)
        compare_rust(output, rust_env, detail=note)
        check_unwind_identity(output, rust_env, rust_file, original, direct_panic, name)

    for name, source, line, column in capture_controls():
        fixture.write_text(source)
        native = run([go, "test", "-p", "1", "-count=1", "-v", "math/bits"], native_env)
        assert re.search(r"^1$", native.stdout, re.MULTILINE), native
        translate(compiler, private / "src", work / name, native_env,
                  refusal=refusal(FILENAME, line, column,
                                  "local inline closure captures a reassigned binding"))

    controls = {
        "nil-callback": replace(FIXTURE, DIRECT, "	checkPanic(nil)"),
        "nil-payload": replace(FIXTURE, 'panic("direct")', "panic(nil)"),
        "nested": replace(FIXTURE, 'panic("direct")', 'checkPanic(func() { panic("direct") })'),
        "escaping": replace(FIXTURE, DIRECT, DIRECT.replace("checkPanic", "escaped").replace(
            "	escaped(", "	escaped := checkPanic\n	escaped(")),
        "mutated": replace(FIXTURE, DIRECT, "	checkPanic = nil\n" + DIRECT),
        "deferred": replace(FIXTURE, DIRECT, DIRECT.replace("checkPanic", "defer checkPanic")),
        "unrelated-defer": replace(FIXTURE, DIRECT, DIRECT + "\n	defer func(){}()"),
        "goexit": replace(FIXTURE, 'panic("direct")', 't.Fatalf("terminated inside callback")'),
    }
    for name, source in controls.items():
        fixture.write_text(source)
        listed = run([go, "test", "-p", "1", "-count=1", "-list", ".", "math/bits"], native_env)
        assert Counter(re.findall(r"^(Test\w+|Example)$", listed.stdout, re.MULTILINE)) == ROOTS
        if name == "goexit":
            compare_native(go, native_env, terminating=True)
        detail = STATIC_DEFER if name == "deferred" else REFUSAL
        translate(compiler, private / "src", work / name, native_env,
                  refusal=refusal(FILENAME, 16, 3, detail))


if __name__ == "__main__":
    main()
