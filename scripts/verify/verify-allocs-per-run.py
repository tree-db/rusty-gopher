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
        self.rust = dict(os.environ, PATH=f"{rust_bin}:/usr/bin:/bin", CARGO_NET_OFFLINE="true",
                         GO2RUST_ALLOCS_RECEIPT="1")
        for key in ["GOROOT", "GOFLAGS", "GOCACHE", "GOMODCACHE", "RUSTFLAGS", "RUSTC",
                    "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER", "RUSTUP_TOOLCHAIN", "CARGO_TARGET_DIR"]:
            self.rust.pop(key, None)
        require(shutil.which("go", path=self.rust["PATH"]) is None, "Go on Rust PATH")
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

    mutant = replay.scratch / "mutant"
    shutil.copytree(output, mutant, ignore=shutil.ignore_patterns("target"))
    runtime = mutant / "src/go_allocs_per_run.rs"
    expr = "let average = end.allocations.wrapping_sub(warm_end.allocations) / runs as u64;"
    original = runtime.read_text()
    require(original.count(expr) == 1, "measurement average mutation site changed")
    runtime.write_text(original.replace(expr, "let average = 0;"))
    for profile in NATIVE_STOCK_PROFILES:
        result = replay.rust_tests("zero-count", mutant, profile, "TestAllocationCost", expected=101)
        require("measured=0 calls=5 kept=69" in result.stdout + result.stderr, result)
        require(records(result.stderr)[(True, 4, 4, 1, 6, 0)] == 1, result.stderr)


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
        verify_refusals(replay)
        verify_panic(replay)
    print("PASS: original UTF-8 allocation root, scoped serial controls and atomic refusals")


if __name__ == "__main__":
    main()
