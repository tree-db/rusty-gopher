#!/usr/bin/env python3
"""Verify the ordinary serial allocation-test prerequisite on pinned Linux."""

import argparse
from collections import Counter
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile


ROOT = Path(__file__).resolve().parents[2]
PROFILE = "go1.26.3-linux-amd64-v1-heap"
ALLOCS_ROOT = "TestRuneCountNonASCIIAllocation"
NATIVE_STOCK_PROFILES = ("debug", "release")
CELL_ROOT = "TestPackageSink"
CELL_RESULT = "calls=5 average=1 sink=69"
CELL_SCOPE = ("package allocation sink requires all accesses to stay in one synchronous "
              "selected unit root without pointer escape")
CAPACITY_REFUSAL = {
    "code": "unsupported",
    "path": "unicode/utf8/utf8_test.go",
    "line": 134,
    "column": 8,
    "detail": "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph "
              "using value-record operations or binary64 norms; use make([]byte, len(s)) and "
              "copy(dst, []byte(s)) for explicit capacity",
}


def require(ok, detail):
    if not ok:
        raise AssertionError(detail)


class Replay:
    def __init__(self, compiler, evidence, scratch):
        self.compiler = compiler
        self.evidence = evidence
        self.scratch = scratch
        self.go = Path(shutil.which("go")).resolve()
        self.native = dict(os.environ, GOFLAGS="", GOTOOLCHAIN="local", GOWORK="off",
                           GOENV="off", CGO_ENABLED="0", GOPROXY="off", GOSUMDB="off",
                           GOOS="linux", GOARCH="amd64", GOAMD64="v1", GOMAXPROCS="1")
        require(self.run("go-version", [self.go, "version"], ROOT, self.native).stdout ==
                "go version go1.26.3 linux/amd64\n", "unexpected Go version")
        self.stock = Path(self.run("go-root", [self.go, "env", "GOROOT"],
                                   ROOT, self.native).stdout.strip()) / "src"
        self.run("stock-pins", ["sha256sum", "-c", ROOT / "upstream/go-stock-utf8/SHA256SUMS"],
                 self.stock, self.native)
        sysroot = subprocess.check_output(["rustc", "--print", "sysroot"], text=True).strip()
        rust_bin = Path(sysroot) / "bin"
        self.cargo = rust_bin / "cargo"
        self.rustc = rust_bin / "rustc"
        link_bin = scratch / "link-bin"
        link_bin.mkdir()
        tools = {}
        for name in ("cc", "as", "ld", "ar"):
            target = shutil.which(name)
            require(target is not None, ("missing Rust link tool", name))
            resolved = Path(target).absolute()
            (link_bin / name).symlink_to(resolved)
            tools[name] = str(resolved)
        self.rust = dict(os.environ, PATH=f"{rust_bin}:{link_bin}", CARGO_NET_OFFLINE="true",
                         GO2RUST_ALLOCS_RECEIPT="1")
        for key in ["GOROOT", "GOFLAGS", "GOCACHE", "GOMODCACHE", "RUSTFLAGS", "RUSTC",
                    "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER", "RUSTUP_TOOLCHAIN", "CARGO_TARGET_DIR"]:
            self.rust.pop(key, None)
        require(shutil.which("go", path=self.rust["PATH"]) is None, "Go on Rust PATH")
        (self.evidence / "rust-path.json").write_text(
            json.dumps({"path": self.rust["PATH"], "link_tools": tools}, indent=2) + "\n")
        require(self.run("rust-version", [self.rustc, "--version"], ROOT,
                         self.rust).stdout.startswith("rustc 1.93.1 "), "unexpected Rust version")
        require(self.run("cargo-version", [self.cargo, "--version"], ROOT,
                         self.rust).stdout.startswith("cargo 1.93.1 "), "unexpected Cargo version")

    def run(self, name, command, cwd, env, expected=0):
        command = list(map(str, command))
        result = subprocess.run(command, cwd=cwd, env=env, capture_output=True, text=True, check=False)
        row = {"command": command, "cwd": str(cwd), "status": result.returncode}
        (self.evidence / f"{name}.json").write_text(json.dumps(row, indent=2) + "\n")
        (self.evidence / f"{name}.stdout").write_text(result.stdout)
        (self.evidence / f"{name}.stderr").write_text(result.stderr)
        if expected is not None:
            require(result.returncode == expected, (name, result.returncode, result.stderr[-4000:]))
        return result

    def translate(self, name, source, package=".", stock=False, extra=(), expected=0, profile=PROFILE):
        out = self.scratch / name
        command = [self.compiler, "translate", "--source", source, "--package", package,
                   "--tests", "unit-examples", "--postprocess", "none", "--out", out]
        if profile:
            command += ["--append-profile", profile]
        if stock:
            command += ["--stock-stdlib"]
        result = self.run(name, command + list(extra), ROOT, self.native, expected)
        if expected != 0:
            require(not out.exists() and not result.stdout, (name, "refusal published output"))
            return json.loads(result.stderr)
        (self.evidence / f"{name}.selection.json").write_bytes(
            (out / "go2rust-test-selection.json").read_bytes())
        return out

    def rust_tests(self, label, source, profile, root=None, expected=0):
        command = [self.cargo, "test", "--locked", "--offline", "--lib"]
        if profile == "release":
            command += ["--release"]
        if root:
            command += [root]
        command += ["--", "--nocapture", "--test-threads=4"]
        return self.run(f"{label}-{profile}", command, source, self.rust, expected)


def native_roots(stdout):
    return Counter(re.findall(r"^--- PASS: (\w+) ", stdout, re.M))


def rust_roots(stdout):
    return Counter(re.findall(r"^test .*::g_(\w+) \.\.\. ok$", stdout, re.M))


def records(stderr):
    result = []
    for match in re.finditer(
        r"^GO2RUST_ALLOCS warm_complete=(true|false) measured_entered=(\d+)"
        r" measured_completed=(\d+) allocation_start=(\d+) allocation_end=(\d+)"
        r" byte_start=(\d+) byte_end=(\d+) average=(Some\((\d+)\)|None)$",
        stderr, re.M,
    ):
        warm, entered, complete, start, end, byte_start, byte_end, _, average = match.groups()
        require(int(end) >= int(start) and int(byte_end) >= int(byte_start), match.group())
        result.append((warm == "true", int(entered), int(complete), int(start), int(end),
                       int(average) if average is not None else None))
    return Counter(result)


def verify_stock(replay):
    original = json.loads((ROOT / "oracle/stock-utf8/selection.json").read_text())
    source_roots = original["go_unit_roots"] + original["go_example_roots"]
    require(len(set(source_roots)) == len(source_roots) == 31, "stock source root count")
    native = replay.run("stock-native", [replay.go, "test", "-p", "1", "-count=1", "-v",
                        "-gcflags=all=-d=variablemakethreshold=0", "-run", "^(Test|Example)",
                        "unicode/utf8"], replay.stock, replay.native)
    require(native_roots(native.stdout) == Counter(source_roots), "native stock root mismatch")
    refused = replay.translate("stock-full", replay.stock, "./unicode/utf8", stock=True, expected=2)
    require(refused == CAPACITY_REFUSAL, ("stock full", refused))

    omitted = []
    for name in original["go_unit_roots"]:
        if name != ALLOCS_ROOT:
            omitted += ["--omit-unit-root", name]
    focused = replay.translate("stock-focused", replay.stock, "./unicode/utf8", stock=True,
                               extra=omitted)
    receipt = json.loads((focused / "go2rust-test-selection.json").read_text())
    selected = Counter(row["name"] for row in receipt["roots"] if row["selected"])
    require(selected == Counter([ALLOCS_ROOT] + original["go_example_roots"]), selected)
    for profile in NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("stock-focused", focused, profile, ALLOCS_ROOT)
        require(rust_roots(rust.stdout) == Counter([ALLOCS_ROOT]), rust.stdout)
        require(records(rust.stderr) == Counter({(True, 10, 10, 0, 0, 0): 1}), rust.stderr)


def verify_controls(replay):
    source = ROOT / "oracle/allocs-per-run"
    roots = Counter(["TestAllocationCost", "TestAlternateRunCount", "TestByteConversionCopies"])
    native = replay.run("control-native", [replay.go, "test", "-p", "1", "-count=1", "-v", "."],
                        source, replay.native)
    require(native_roots(native.stdout) == roots, native.stdout)
    require("warm=0 measured=1 calls=5 kept=69" in native.stdout, native.stdout)
    require("measured=1 calls=4 kept=4" in native.stdout, native.stdout)
    output = replay.translate("control", source)
    expected = Counter({(True, 4, 4, 1, 1, 0): 1,
                        (True, 4, 4, 1, 6, 1): 1,
                        (True, 3, 3, 0, 3, 1): 1})
    for profile in NATIVE_STOCK_PROFILES:
        result = replay.rust_tests("control", output, profile)
        require(rust_roots(result.stdout) == roots, result.stdout)
        require(records(result.stderr) == expected, result.stderr)
        require("warm=0 measured=1 calls=5 kept=69" in result.stdout + result.stderr, result)
        require("measured=1 calls=4 kept=4" in result.stdout + result.stderr, result)

    mutant = zero_count_copy(replay, "control", output)
    for profile in NATIVE_STOCK_PROFILES:
        result = replay.rust_tests("zero-count", mutant, profile, "TestAllocationCost", expected=101)
        require("measured=0 calls=5 kept=69" in result.stdout + result.stderr, result)
        require(records(result.stderr)[(True, 4, 4, 1, 6, 0)] == 1, result.stderr)


def zero_count_copy(replay, label, output):
    mutant = replay.scratch / f"{label}-mutant"
    shutil.copytree(output, mutant, ignore=shutil.ignore_patterns("target"))
    runtime = mutant / "src/go_allocs_per_run.rs"
    expr = "let average = end.allocations.wrapping_sub(warm_end.allocations) / runs as u64;"
    original = runtime.read_text()
    require(original.count(expr) == 1, "measurement average mutation site changed")
    runtime.write_text(original.replace(expr, "let average = 0;"))
    return mutant


def cell_native(replay, label, source, expected=0):
    return replay.run(f"{label}-native", [replay.go, "test", "-p", "1", "-count=1", "-v",
                      "-gcflags=all=-d=variablemakethreshold=0", "."], source,
                      dict(replay.native, GOMAXPROCS="3"), expected)


def cell_variant(replay, label, *, add_go="", add_test="", changes=(), imports=None,
                 init=False):
    source = replay.scratch / f"{label}-go"
    shutil.copytree(ROOT / "oracle/allocs-cell", source)
    production = source / "allocs.go"
    test = source / "allocs_test.go"
    declaration = production.read_text()
    if init:
        require(declaration.count("var sink *int64") == 1, declaration)
        declaration = declaration.replace("var sink *int64", "var sink = makeCell(1)")
    production.write_text(declaration + add_go)
    original = test.read_text()
    if imports:
        original = original.replace('import "testing"', imports)
    for before, after in changes:
        require(original.count(before) == 1, (label, before))
        original = original.replace(before, after)
    test.write_text(original + add_test)
    return source


def verify_cells(replay):
    source = ROOT / "oracle/allocs-cell"
    positive = {
        "cell": (source, CELL_RESULT, Counter({(True, 4, 4, 1, 6, 1): 1})),
        "cell-old-alias": (
            cell_variant(replay, "cell-old-alias", changes=(
                ("calls := 0", "if sink != nil { t.Fatal(\"sink was not nil\") }\n\tcalls := 0"),
                ("\n\tif calls != 5", """
	old := sink
	replacementAverage := testing.AllocsPerRun(1, func() { sink = makeCell(69) })
	if replacementAverage != 1 || old == sink || *old != 69 || *sink != 69 {
		t.Fatal("cell identity or old alias changed")
	}
	if calls != 5"""),
            )),
            CELL_RESULT, Counter({(True, 4, 4, 1, 6, 1): 1, (True, 1, 1, 1, 2, 1): 1}),
        ),
        "cell-alternate": (
            cell_variant(replay, "cell-alternate", changes=(
                ("calls + 64", "calls + 91"), ("*sink != 69", "*sink != 96"),
            )),
            "calls=5 average=1 sink=96", Counter({(True, 4, 4, 1, 6, 1): 1}),
        ),
        "cell-warm-only": (
            cell_variant(replay, "cell-warm-only", changes=(
                ("\t\tsink = makeCell(int64(calls + 64))\n\t\tif calls == 2 {",
                 "\t\tif calls == 1 {"),
                ("average != 1 || *sink != 69", "average != 0 || *sink != 120"),
            )),
            "calls=5 average=0 sink=120", Counter({(True, 4, 4, 1, 1, 0): 1}),
        ),
    }
    for label, (case, expected_result, expected_records) in positive.items():
        native = cell_native(replay, label, case)
        require(native_roots(native.stdout) == Counter([CELL_ROOT]), native.stdout)
        require(expected_result in native.stdout, native.stdout)
        output = replay.translate(label, case)
        selection = json.loads((output / "go2rust-test-selection.json").read_text())
        require(Counter(row["name"] for row in selection["roots"] if row["selected"]) ==
                Counter([CELL_ROOT]), selection)
        for profile in NATIVE_STOCK_PROFILES:
            result = replay.rust_tests(label, output, profile)
            require(rust_roots(result.stdout) == Counter([CELL_ROOT]), result.stdout)
            require(expected_result in result.stdout + result.stderr, result)
            require(records(result.stderr) == expected_records, result.stderr)

    # Measure native events across the four calls with separate instrumentation.
    # The checked-in original above still runs byte-for-byte as supplied.
    observer = cell_variant(replay, "cell-go-events", imports='import ("testing"; "runtime")', changes=(
        ("calls := 0", "calls := 0\n\tvar start, end runtime.MemStats"),
        ("calls++", "calls++\n\t\tif calls == 2 { runtime.ReadMemStats(&start) }"),
        ("\n\t})", "\n\t\tif calls == 5 { runtime.ReadMemStats(&end) }\n\t})"),
        ("\n\tif calls != 5", """
	if end.Mallocs-start.Mallocs != 5 {
		t.Fatalf("measured allocations=%d", end.Mallocs-start.Mallocs)
	}
	t.Logf("measured allocations=%d bytes=%d", end.Mallocs-start.Mallocs, end.TotalAlloc-start.TotalAlloc)
	if calls != 5"""),
    ))
    measured = cell_native(replay, "cell-go-events", observer)
    require(native_roots(measured.stdout) == Counter([CELL_ROOT]), measured.stdout)
    require("measured allocations=5 bytes=" in measured.stdout and CELL_RESULT in measured.stdout,
            measured.stdout)

    mutant = zero_count_copy(replay, "cell", replay.scratch / "cell")
    for profile in NATIVE_STOCK_PROFILES:
        result = replay.rust_tests("cell-zero-count", mutant, profile, expected=101)
        require("calls=5 average=0 sink=69" in result.stdout + result.stderr, result)
        require(records(result.stderr) == Counter({(True, 4, 4, 1, 6, 0): 1}), result.stderr)

    nil_read = cell_variant(replay, "cell-nil-read", changes=(
        ("calls := 0", "if *sink == 0 { t.Fatal(\"zero is not a nil panic\") }\n\tcalls := 0"),
    ))
    native = cell_native(replay, "cell-nil-read", nil_read, expected=1)
    require("invalid memory address or nil pointer dereference" in native.stdout, native)
    output = replay.translate("cell-nil-read", nil_read)
    for profile in NATIVE_STOCK_PROFILES:
        result = replay.rust_tests("cell-nil-read", output, profile, expected=101)
        require("nil Go pointer" in result.stderr and not records(result.stderr), result)


def verify_cell_refusals(replay):
    read_helper = "\nfunc readSink() int64 { if sink == nil { return 0 }; return *sink }\n"
    two_roots = cell_variant(
        replay, "cell-two-roots", add_go=read_helper,
        add_test="\nfunc TestOther(t *testing.T) { _ = readSink() }\n",
        changes=(("average != 1 || *sink != 69", "average != 1 || readSink() != 69"),),
    )
    native = cell_native(replay, "cell-two-roots", two_roots)
    require(native_roots(native.stdout) == Counter([CELL_ROOT, "TestOther"]), native.stdout)
    refusals = {
        "cell-two-roots": two_roots,
        "cell-init-reader": cell_variant(
            replay, "cell-init-reader", add_go=read_helper + "var observed = readSink()\n",
        ),
        "cell-escape": cell_variant(
            replay, "cell-escape", add_go="\nfunc escape() *int64 { return sink }\n",
            changes=(("calls := 0", "_ = escape()\n\tcalls := 0"),),
        ),
        "cell-alias-escape": cell_variant(
            replay, "cell-alias-escape", add_go="\nfunc consume(value *int64) {}\n",
            changes=(("\n\tif calls != 5", "\n\told := sink\n\tconsume(old)\n\tif calls != 5"),),
        ),
        "cell-function-value": cell_variant(
            replay, "cell-function-value", add_go=read_helper,
            changes=(("calls := 0", "read := readSink\n\t_ = read()\n\tcalls := 0"),),
        ),
        "cell-concurrent": cell_variant(
            replay, "cell-concurrent", add_go=read_helper,
            changes=(("calls := 0", "go readSink()\n\tcalls := 0"),),
        ),
        "cell-unproven-write": cell_variant(
            replay, "cell-unproven-write",
            changes=(("calls := 0", "sink = makeCell(1)\n\tcalls := 0"),),
        ),
    }
    for label, case in refusals.items():
        result = replay.translate(label, case, expected=2)
        require(result == {"code": "unsupported", "path": "allocs.go", "line": 3,
                           "column": 5, "detail": CELL_SCOPE}, (label, result))

    init = cell_variant(replay, "cell-nonzero", init=True)
    result = replay.translate("cell-nonzero", init, expected=2)
    require(result == {"code": "unsupported", "path": "allocs.go", "line": 3, "column": 5,
                       "detail": "package allocation sink requires one private zero-initialized "
                                 "*int64 in the selected ordinary package"}, result)

    slice_sink = variant(replay, "cell-slice", """func TestSliceSink(t *testing.T) {
	sink = []int64{1, 2}
	if len(sink) != 2 { t.Fatal("wrong sink") }
}""")
    (slice_sink / "control.go").write_text("package control\nvar sink []int64\n")
    require(native_roots(cell_native(replay, "cell-slice", slice_sink).stdout) ==
            Counter(["TestSliceSink"]), "native slice-sink control")
    result = replay.translate("cell-slice", slice_sink, expected=2)
    require(result == {"code": "unsupported", "path": "control_test.go", "line": 4,
                       "column": 2, "detail": "global writes are not lowered"}, result)

    selected = replay.translate("cell-omitted-other-reader", two_roots,
                                extra=["--omit-unit-root", "TestOther"])
    selection = json.loads((selected / "go2rust-test-selection.json").read_text())
    require(Counter((row["name"], row["selected"]) for row in selection["roots"]) ==
            Counter({(CELL_ROOT, True): 1, ("TestOther", False): 1}), selection)
    for profile in NATIVE_STOCK_PROFILES:
        result = replay.rust_tests("cell-omitted-other-reader", selected, profile)
        require(rust_roots(result.stdout) == Counter([CELL_ROOT]), result.stdout)
        require(CELL_RESULT in result.stdout + result.stderr and
                records(result.stderr) == Counter({(True, 4, 4, 1, 6, 1): 1}), result)


def variant(replay, name, body):
    source = replay.scratch / f"{name}-go"
    source.mkdir()
    (source / "go.mod").write_text("module example.test/allocationcontrol\n\ngo 1.26.3\n")
    (source / "control.go").write_text("package control\n")
    (source / "control_test.go").write_text('package control\nimport "testing"\n' + body + "\n")
    return source


def verify_refusals(replay):
    tests = {
        "nil-callback": (
            "func TestRefusal(t *testing.T) { testing.AllocsPerRun(2, nil) }",
            "testing.AllocsPerRun requires one direct nonescaping func() literal",
        ),
        "alias-callback": (
            "func TestRefusal(t *testing.T) { f := func() {}; testing.AllocsPerRun(2, f) }",
            "local inline closure can only be called directly",
        ),
        "mutable-slice": (
            "func TestRefusal(t *testing.T) { a := []byte{1}; "
            "testing.AllocsPerRun(2, func() { a[0]++ }) }",
            "testing.AllocsPerRun callback allocation behavior is not certified",
        ),
        "unqualified-allocation": (
            "func TestRefusal(t *testing.T) { testing.AllocsPerRun(2, func() { "
            "a := make([]byte, 65); _ = a }) }",
            "testing.AllocsPerRun callback allocation behavior is not certified",
        ),
        "address-taken-capture": (
            "func TestRefusal(t *testing.T) { count := 0; pointer := &count; "
            "testing.AllocsPerRun(2, func() { count++ }); if *pointer != 3 { t.Fail() } }",
            "testing.AllocsPerRun cannot capture an address-taken binding",
        ),
        "unproven-cell": (
            "func cell(value int64) *int64 { return &value }\n"
            "func TestRefusal(t *testing.T) { var kept *int64; "
            "testing.AllocsPerRun(2, func() { kept = cell(1) }); if *kept != 1 { t.Fail() } }",
            "testing.AllocsPerRun callback allocation behavior is not certified",
        ),
        "parallel": (
            "func TestRefusal(t *testing.T) { t.Parallel(); testing.AllocsPerRun(2, func(){}) }",
            "unsupported operation on forwarded testing.T",
        ),
    }
    for name, (body, detail) in tests.items():
        source = variant(replay, name, body)
        result = replay.translate(name, source, expected=2)
        require(result["code"] == "unsupported" and result["detail"] == detail, (name, result))
        if name == "parallel":
            native = replay.run("parallel-native", [replay.go, "test", "-p", "1", "-count=1", "."],
                                source, replay.native, expected=1)
            require("testing: AllocsPerRun called during parallel test" in native.stdout, native)
    source = variant(replay, "unpinned", "func TestRefusal(t *testing.T) { testing.AllocsPerRun(1, func(){}) }")
    result = replay.translate("unpinned", source, expected=2, profile=None)
    require(result["detail"] == "testing.AllocsPerRun requires the pinned ordinary go1.26.3 heap test profile",
            result)


def verify_panic(replay):
    source = variant(
        replay, "panic",
        "func TestPanic(t *testing.T) { calls := 0; testing.AllocsPerRun(2, func() { "
        'calls++; if calls == 2 { panic("measured callback panic") } }) }',
    )
    native = replay.run("panic-native", [replay.go, "test", "-p", "1", "-count=1", "."],
                        source, replay.native, expected=1)
    require("panic: measured callback panic" in native.stdout, native)
    output = replay.translate("panic", source)
    for profile in NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("panic", output, profile, expected=101)
        require("measured callback panic" in rust.stderr, rust.stderr)
        require(observed_panic(records(rust.stderr)), rust.stderr)

    # The compiler refuses general Go recover. Test that a new root on the
    # same thread can reacquire the runtime scope after its previous unwind.
    helper = output / "src/unwind_probe.rs"
    helper.write_text('''#[path = "go_allocs_per_run.rs"]
mod observed;
#[test]
fn root_after_unwind() {
    let panicked = std::panic::catch_unwind(|| {
        let _root = observed::enter_root();
        let mut calls = 0;
        observed::observe(2, || {
            calls += 1;
            if calls == 2 { panic!("measured callback panic"); }
        });
    });
    assert!(panicked.is_err());
    let _root = observed::enter_root();
    assert_eq!(observed::observe(1, || {}), 0.0);
}
''')
    for profile, opt in (("debug", "0"), ("release", "3")):
        binary = replay.scratch / f"unwind-{profile}"
        replay.run(f"unwind-build-{profile}",
                   [replay.rustc, "--edition=2021", "--test", "-C", f"opt-level={opt}",
                    helper, "-o", binary], output, replay.rust)
        rust = replay.run(f"unwind-run-{profile}", [binary, "--nocapture"], output, replay.rust)
        observation = records(rust.stderr)
        require(observation.pop((True, 1, 1, 0, 0, 0), 0) == 1 and
                observed_panic(observation), rust.stderr)


def observed_panic(observation):
    # The Rust panic machinery may allocate while unwinding an entered
    # callback. There is no measured completion or reported average.
    return (len(observation) == 1 and
            any(row[:4] == (True, 1, 0, 0) and row[-1] is None and count == 1
                for row, count in observation.items()))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    args.evidence.mkdir(parents=True, exist_ok=False)
    with tempfile.TemporaryDirectory(prefix="go2rust-allocs-") as tmp:
        replay = Replay(args.compiler.resolve(), args.evidence.resolve(), Path(tmp))
        verify_stock(replay)
        verify_controls(replay)
        verify_cells(replay)
        verify_cell_refusals(replay)
        verify_refusals(replay)
        verify_panic(replay)
    print("PASS: original UTF-8 allocation root, serial allocation cells and atomic refusals")


if __name__ == "__main__":
    main()
