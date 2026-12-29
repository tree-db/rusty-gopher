#!/usr/bin/env python3
"""Verify the ordinary allocation and byte-capacity prerequisites on pinned Linux."""

import argparse
from collections import Counter
import hashlib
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
HEAP_FLAGS = "-gcflags=all=-d=variablemakethreshold=0"
DECODER_CAPACITY_REFUSAL = (
    "dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph "
    "using UTF-8 rune codec adapters; use make([]byte, len(s)) and copy(dst, []byte(s)) "
    "for explicit capacity"
)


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
        rust_tools = scratch / "rust-tools"
        rust_tools.mkdir()
        for name in ["cargo", "rustc", "rustdoc"]:
            (rust_tools / name).symlink_to(rust_bin / name)
        for name in ["gcc", "cc", "ld", "as", "ar"]:
            executable = shutil.which(name)
            require(executable is not None, ("missing link tool", name))
            (rust_tools / name).symlink_to(Path(executable).resolve())
        self.rust = dict(os.environ, PATH=str(rust_tools), CARGO_NET_OFFLINE="true",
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

    def translate(self, name, source, package=".", stock=False, extra=(), expected=0, profile=PROFILE, env=None):
        out = self.scratch / name
        command = [self.compiler, "translate", "--source", source, "--package", package,
                   "--tests", "unit-examples", "--postprocess", "none", "--out", out]
        if profile:
            command += ["--append-profile", profile]
        if stock:
            command += ["--stock-stdlib"]
        result = self.run(name, command + list(extra), ROOT, env or self.native, expected)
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


def verify_unfiltered_roots(result, expected):
    require(rust_roots(result.stdout) == expected, result.stdout)
    summary = f"{sum(expected.values())} passed; 0 failed; 0 ignored; 0 measured; 0 filtered out;"
    require(summary in result.stdout, result.stdout)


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
                        HEAP_FLAGS, "-run", "^(Test|Example)",
                        "unicode/utf8"], replay.stock, replay.native)
    require(native_roots(native.stdout) == Counter(source_roots), "native stock root mismatch")
    for label, omitted in (("stock-full", []), ("stock-capacity-selected", ["TestSequencing"])):
        flags = [arg for name in omitted for arg in ("--omit-unit-root", name)]
        output = replay.translate(label, replay.stock, "./unicode/utf8", stock=True, extra=flags)
        expected = Counter(source_roots) - Counter(omitted)
        receipt = json.loads((output / "go2rust-test-selection.json").read_text())
        require(receipt["mode"] == "unit-examples" and receipt["package"] == "unicode/utf8", receipt)
        require(Counter(row["name"] for row in receipt["roots"] if row["selected"]) == expected, receipt)
        require(Counter(row["name"] for row in receipt["roots"]
                        if not row["selected"] and row["kind"] != "benchmark") == Counter(omitted),
                receipt)
        proof = capacity_report(replay, label, output)
        require(proof["stock_package"] == "unicode/utf8" and proof["go_version"] == "go1.26.3", proof)
        verify_capacity_sites(proof, replay.stock,
                              [("unicode/utf8/utf8_test.go", 134, 8, "escaping-rounded-heap-copy")])
        for profile in NATIVE_STOCK_PROFILES:
            rust = replay.rust_tests(label, output, profile)
            verify_unfiltered_roots(rust, expected)
            require(records(rust.stderr) == Counter({(True, 10, 10, 0, 0, 0): 1}), rust.stderr)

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


def verify_decoder_views(replay):
    root = ROOT / "oracle/allocs-decoder-views"
    args = [replay.go, "test", "-p", "1", "-count=1", "-v", HEAP_FLAGS, "."]
    decoder = root / "decoder-views"
    expected = Counter(["TestDecoderViews", "TestDecoderViewEncodings"])
    observations = ["decoded 3 runes, 7 bytes",
                    "empty=0/0 ASCII=3/3 invalid=3/4 truncated=3/3"]
    native = replay.run("decoder-views-native", args, decoder, replay.native)
    require(native_roots(native.stdout) == expected, native.stdout)
    for observation in observations:
        require(native.stdout.count(observation) == 1, native.stdout)
    output = replay.translate("decoder-views", decoder)
    receipt = json.loads((output / "go2rust-test-selection.json").read_text())
    require(Counter(row["name"] for row in receipt["roots"] if row["selected"]) == expected
            and len(receipt["roots"]) == sum(expected.values()), receipt)
    require(not (output / "go2rust-test-byte-capacity.json").exists(),
            "read-only decoder views requested a capacity proof")
    for profile in NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("decoder-views", output, profile)
        verify_unfiltered_roots(rust, expected)
        for observation in observations:
            require(rust.stderr.count(observation) == 1, rust.stderr)

    unsafe = root / "unsafe-extension"
    native = replay.run("unsafe-extension-native", args, unsafe, replay.native)
    require(native_roots(native.stdout) == Counter(["TestExtensionReadsPadding"]) and
            "extension rune=0 width=1" in native.stdout, native.stdout)
    refused = replay.translate("unsafe-extension", unsafe, expected=2)
    require(refused == {"code": "unsupported", "path": "views.go", "line": 13, "column": 7,
                        "detail": DECODER_CAPACITY_REFUSAL}, refused)

    verify_decoder_view_refusals(replay, decoder)


def verify_decoder_view_refusals(replay, decoder):
    cases = (
        ("changed-header", 12, (
            ("count, next :=", "header := b\n\tif len(s) == 0 { header = make([]byte, 0) }\n\tcount, next :="),
            ("DecodeRune(b[i:])", "DecodeRune(header[i:])"),
        )),
        ("different-string", 12, (
            ("for i, r := range s {", 'other := s + "a"\n\tfor i, r := range other {'),
        )),
        ("increasing-bound", 12, (("end -= width", "end += width"),)),
        ("unconstrained-bound", 12, (("DecodeLastRune(b[:end])", "DecodeLastRune(b[:next])"),)),
        ("unknown-decoder", 14, (
            ("utf8.DecodeRune(b[i:])", "decode(b[i:])"),
            ("func measure", "func decode(b []byte) (rune, int) { return utf8.DecodeRune(b) }\n\nfunc measure"),
        )),
        ("shadowed-package", 15, (
            ("actual, width :=", "utf8 := codec{1}\n\t\tactual, width :="),
            ("func measure", "type codec struct { n int }\n"
             "func (codec) DecodeRune(b []byte) (rune, int) { return utf8.DecodeRune(b) }\n\nfunc measure"),
        )),
    )
    # Check that the changed programs compile. Running the negative bound
    # cases would intentionally panic or fail to terminate in native Go.
    args = [replay.go, "test", "-p", "1", "-count=1", HEAP_FLAGS, "-run", "^$", "."]
    for name, line, edits in cases:
        source = replay.scratch / f"{name}-go"
        shutil.copytree(decoder, source)
        path = source / "views.go"
        text = path.read_text()
        for before, after in edits:
            require(text.count(before) == 1, (name, "mutation site changed", before))
            text = text.replace(before, after)
        path.write_text(text)
        replay.run(f"{name}-native", args, source, replay.native)
        refused = replay.translate(name, source, expected=2)
        require(refused == {"code": "unsupported", "path": "views.go", "line": line, "column": 7,
                            "detail": DECODER_CAPACITY_REFUSAL}, (name, refused))


def verify_controls(replay):
    source = ROOT / "oracle/allocs-per-run"
    roots = Counter(["TestAllocationCost", "TestAlternateRunCount", "TestByteConversionCopies"])
    native = replay.run("control-native", [replay.go, "test", "-p", "1", "-count=1", "-v", "."],
                        source, replay.native)
    require(native_roots(native.stdout) == roots, native.stdout)
    require("warm=0 measured=1 calls=5 kept=69" in native.stdout, native.stdout)
    require("measured=1 calls=4 kept=4" in native.stdout, native.stdout)
    output = replay.translate("control", source)
    require(not (output / "go2rust-test-byte-capacity.json").exists(),
            "a contents-only conversion requested a capacity proof")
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


def capacity_report(replay, label, output):
    raw = (output / "go2rust-test-byte-capacity.json").read_bytes()
    (replay.evidence / f"{label}.capacity.json").write_bytes(raw)
    proof = json.loads(raw)
    require(proof["profile"] == PROFILE and
            proof["diagnostic_flag"].endswith("=-d=variablemakethreshold=0 -m=1"), proof)
    return proof


def verify_capacity_sites(proof, source, sites):
    expected = [
        {"file": path, "line": line, "column": column, "cap_rule": rule,
         "go_sha256": hashlib.sha256((source / path).read_bytes()).hexdigest()}
        for path, line, column, rule in sites
    ]
    require(proof["sites"] == expected, proof)


def verify_isolated_extent(replay):
    # Build the entire selected package here. Copying the explicit-cap fixture
    # would make an unrelated conversion supply a native capacity fact.
    for name, body, want in [
            ("isolated-direct", "return int(([]byte(s))[0])", 97),
            ("isolated-index", "return int((b)[0])", 97),
            ("isolated-mutation", "(b)[0]++; return int(b[0])", 98),
            ("isolated-length", "return len(b)", 1),
            ("isolated-extent", "b[0]++; return int(b[:2][1])", 0)]:
        source = replay.scratch / (name + "-source")
        source.mkdir()
        (source / "go.mod").write_text("module example.test/extent\n\ngo 1.26.3\n")
        local = "" if name == "isolated-direct" else "b := []byte(s)\n    "
        (source / "probe.go").write_text("""package extent

//go:noinline
func probe(s string) int {
    """ + local + body + """
}
""")
        (source / "probe_test.go").write_text("""package extent
import "testing"
func TestProbe(t *testing.T) {
    if probe("a") != """ + str(want) + """ { t.Fatal("unexpected byte view") }
}
""")
        expected = Counter(["TestProbe"])
        native = replay.run(name + "-go", [replay.go, "test", "-p", "1", "-count=1", "-v",
                                           HEAP_FLAGS, "."], source, replay.native)
        require(native_roots(native.stdout) == expected, native.stdout)
        if name == "isolated-extent":
            result = replay.translate(name, source, expected=2)
            require(result["code"] == "unsupported" and result["path"] == "probe.go" and
                    result["line"] == 5 and result["column"] == 10 and
                    "may expose unmodeled slice capacity" in result["detail"], result)
            require(not (replay.scratch / name).is_symlink(), name)
            continue
        output = replay.translate(name, source)
        require(not (output / "go2rust-test-byte-capacity.json").exists(), name)
        for profile in NATIVE_STOCK_PROFILES:
            rust = replay.rust_tests(name, output, profile)
            require(rust_roots(rust.stdout) == expected, rust.stdout)


def verify_range_argument(replay):
    peek = """package rangebytes
//go:noinline
func peek(b []byte) byte {
    b[0]++
    return b[:2][1]
}
"""
    keep = """package rangebytes
func keep(b []byte) []byte {
    b = b[:len(b):len(b)]
    var retained [][]byte
    retained = append(retained, b)
    return retained[0]
}
"""
    test = """package rangebytes
import "testing"
func TestView(t *testing.T) {
    for _, raw := range []string{"a", "x"} {
        if CONDITION || raw[0] == 'b' || raw[0] == 'y' {
            t.Fatal("unexpected view")
        }
    }
}
"""
    directive = "//line fake.go:100\n"
    original = "peek([]byte(raw)) != 0"
    clamped = "len(keep([]byte(raw))) != len(raw)"

    def check(name, helper, condition, *, external=False, suffix="", oracle=False, refusal=None, cgo=False,
              dependency=False, omit=False, unsafe=False):
        source = replay.scratch / (name + "-source")
        source.mkdir()
        (source / "go.mod").write_text("module example.test/rangebytes\n\ngo 1.26.3\n")
        if dependency:
            (source / "dep").mkdir()
            (source / "dep/dep.go").write_text("package dep\nconst Index = 0\n")
            helper = helper.replace("package rangebytes\n", 'package rangebytes\nimport "example.test/rangebytes/dep"\nconst Offset = dep.Index\n')
        extra = ()
        if omit:
            suffix += "func Example_omitted() {\n// Output:\n}\n"
            extra = ("--omit-example-root", "Example_omitted")
        (source / "probe.go").write_text(helper)
        (source / "probe_test.go").write_text(test.replace("CONDITION", condition) + suffix)
        expected = Counter(["TestView"])
        if omit:
            expected["Example_omitted"] += 1
        if external:
            (source / "external_test.go").write_text(
                'package rangebytes_test\nimport "testing"\nfunc TestExternal(t *testing.T) {}\n' +
                directive)
            expected["TestExternal"] += 1
        env = dict(replay.native, CGO_ENABLED="1") if cgo else replay.native
        native = replay.run(name + "-go", [replay.go, "test", "-p", "1", "-count=1", "-v",
                                          HEAP_FLAGS, "."], source, env)
        require(native_roots(native.stdout) == expected, native.stdout)
        if omit:
            del expected["Example_omitted"]
        if unsafe:
            result = replay.translate(name, source, extra=extra, expected=2)
            require(result["code"] == "unsupported" and result["path"] == "probe_test.go" and
                    "may expose unmodeled slice capacity" in result["detail"], result)
            return
        if refusal:
            line, column, detail = refusal
            result = replay.translate(name, source, expected=2)
            require(result == {"code": "test-byte-capacity", "path": "probe_test.go",
                               "line": line, "column": column, "detail": detail}, result)
            require(not (replay.scratch / name).is_symlink(), name)
            return
        output = replay.translate(name, source, env=env, extra=extra)
        if oracle:
            verify_capacity_sites(capacity_report(replay, name, output), source,
                                  [("probe_test.go", 5, 17, "nonescaping-temp32-or-heap")])
        else:
            require(not os.path.lexists(output / "go2rust-test-byte-capacity.json"), name)
        for profile in NATIVE_STOCK_PROFILES:
            rust = replay.rust_tests(name, output, profile)
            require(rust_roots(rust.stdout) == expected, rust.stdout)

    check("range-poke", "package rangebytes\nfunc poke(b []byte) byte { (b)[0]++; return b[0] }\n",
          "poke(([]byte(raw))) != raw[0]+1", cgo=True)
    for mode, options in [("plain", {}), ("dep", {"dependency": True}), ("omit", {"omit": True})]:
        if options:
            check("range-peek-" + mode, peek, original, unsafe=True, **options)
        for slot, params, args in [("first", "b []byte, i int", "[]byte(raw), 0"),
                                   ("last", "i int, b []byte", "0, ([]byte(raw))")]:
            name = "range-" + mode + "-" + slot
            helper = "package rangebytes\nfunc poke(" + params + ") byte { b[i]++; return b[i] }\n"
            call = "poke(" + args + ")"
            check(name, helper, call + " != raw[0]+1", **options)
            check(name + "-reslice", helper.replace("return b[i]", "return b[:2][1]"),
                  call + " != 0", unsafe=True, **options)
    check("range-argument", peek, original, oracle=True)
    check("range-external", peek, original, external=True, oracle=True)
    check("range-internal", peek, original, suffix=directive,
          refusal=(10, 1, "source position directives cannot certify compiler capacity facts"))
    check("range-clamped", keep, clamped)
    check("range-hidden", keep + directive, clamped)
    check("range-visible", keep.replace("b = b[:len(b):len(b)]", ""),
          "cap(keep([]byte(raw))) != 8",
          refusal=(5, 21, "requires one unambiguous nonescaping test argument conversion"))
    check("range-length", "package rangebytes\nfunc byteLen(b []byte) int { return len(b) }\n",
          "byteLen([]byte(raw)) != len([]byte(raw))")
    check("range-clash", peek, original + " || len([]byte(raw)) != 1",
          refusal=(5, 17, "multiple conversions on one physical source line cannot share capacity facts"))


def verify_byte_capacity(replay):
    source = ROOT / "oracle/allocs-capacity"
    expected = Counter(["TestDynamicCopies", "TestDynamicCopyBoundaries"])
    native_env = dict(replay.native, GOMAXPROCS="3")
    native_args = [replay.go, "test", "-p", "1", "-count=1", "-v", HEAP_FLAGS, "."]
    native = replay.run("capacity-native", native_args, source, native_env)
    require(native_roots(native.stdout) == expected, native.stdout)
    original = "local=3/32 pad=0 escaping=8 tail=0 source=97 separate=97"
    limits = "empty=0/32,0/0 limit=32/32,33/48 classes=16,24"
    require(original in native.stdout and limits in native.stdout, native.stdout)

    output = replay.translate("capacity", source)
    proof = capacity_report(replay, "capacity", output)
    verify_capacity_sites(proof, source, [
        ("boundaries.go", 5, 7, "nonescaping-temp32-or-heap"),
        ("capacity.go", 5, 7, "nonescaping-temp32-or-heap"),
        ("capacity.go", 14, 9, "escaping-rounded-heap-copy"),
    ])
    for profile in NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("capacity", output, profile)
        require(rust_roots(rust.stdout) == expected, rust.stdout)
        require(original in rust.stderr and limits in rust.stderr, rust.stderr)

    for name, expression, broken, observation in [
        ("wrong-temporary-capacity", "if n <= 32 {32}", "if n <= 32 {31}",
         "embedded-zero local=3/31 pad=0"),
        ("nonzero-escaping-tail", "let mut out = vec![0; cap];", "let mut out = vec![1; cap];",
         "local=3/32 pad=0 escaping=8 tail=1 source=97 separate=97"),
    ]:
        mutant = replay.scratch / name
        shutil.copytree(output, mutant, ignore=shutil.ignore_patterns("target"))
        runtime = mutant / "src/go_slice.rs"
        text = runtime.read_text()
        require(text.count(expression) == 1, (name, "runtime mutation site changed"))
        runtime.write_text(text.replace(expression, broken))
        for profile in NATIVE_STOCK_PROFILES:
            rust = replay.rust_tests(name, mutant, profile, expected=101)
            require(observation in rust.stderr, rust.stderr)

    over = replay.scratch / "capacity-over"
    shutil.copytree(source, over)
    (over / "over_test.go").write_text('''package slicecapacity
import "testing"
func TestOverCapacity(t *testing.T) {
    b := escapingCopy("abc")
    t.Logf("before reslice=%d/%d", len(b), cap(b))
    _ = b[:cap(b)+1]
    t.Fatal("reslice returned")
}
''')
    native = replay.run("capacity-over-native", native_args, over, native_env, expected=1)
    require("before reslice=3/8" in native.stdout and
            "slice bounds out of range" in native.stdout and "reslice returned" not in native.stdout,
            native.stdout)
    overslice = replay.translate("capacity-over-rust", over)
    for profile in NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("capacity-over-rust", overslice, profile, "TestOverCapacity", expected=101)
        require("before reslice=3/8" in rust.stderr and "slice bounds out of range" in rust.stderr and
                "reslice returned" not in rust.stderr, rust.stderr)

    explicit_cap = ("dynamic string-to-byte conversion reaches explicit cap with unmodeled slice capacity; "
                    "use make([]byte, len(s)) and copy(dst, []byte(s)) for explicit capacity")
    result = replay.translate("capacity-unpinned", source, expected=2, profile=None)
    require(result["code"] == "unsupported" and result["detail"] == explicit_cap, result)

    # An independent observer must still be checked beside the certified sites.
    mixed = replay.scratch / "capacity-mixed-src"
    shutil.copytree(source, mixed)
    helper = mixed / "capacity.go"
    text = helper.read_text()
    require(text.count("return len(b)\n") == 1, text)
    helper.write_text(text.replace("return len(b)\n", "return cap(b)\n"))
    result = replay.translate("capacity-mixed", mixed, expected=2)
    require(result["code"] == "unsupported" and result["detail"] == explicit_cap and
            result["path"] == "capacity.go" and result["line"] == 18, result)

    # No cap call. The independent temporary can still grow within spare capacity.
    extent = replay.scratch / "capacity-extent-src"
    shutil.copytree(source, extent)
    (extent / "capacity.go").write_text(text + '''
//go:noinline
func independentExtent(s string) int {
    b := []byte(s)
    b[0] = 'x'
    return len(b[:32])
}
''')
    test = extent / "capacity_test.go"
    test.write_text(test.read_text() + '''
func TestExtent(t *testing.T) {
    if independentExtent("abc") != 32 { t.Fatal("wrong extent") }
}
''')
    replay.run("capacity-extent-native", native_args, extent, native_env)
    result = replay.translate("capacity-extent", extent, expected=2)
    require(result["code"] == "unsupported" and result["path"] == "capacity.go" and
            result["line"] == 24 and "may expose unmodeled slice capacity" in result["detail"], result)

    for name, helper, detail in [
        ("capacity-inline", 'func produce(s string) []byte { return []byte(s) }', explicit_cap),
        ("capacity-escape-conflict", '//go:noinline\nfunc produce(s string) []byte { b := []byte(s); return b }',
         "requires one unambiguous native temporary or direct escaping copy, without a zero-copy fact"),
        ("capacity-spoofed-site", '//line elsewhere.go:3\n//go:noinline\n'
         'func produce(s string) []byte { return []byte(s) }',
         "source position directives cannot certify compiler capacity facts"),
    ]:
        control = variant(replay, name, '')
        (control / "control.go").write_text("package control\n" + helper + "\n")
        test = control / "control_test.go"
        test.write_text(test.read_text() + '''
func TestCapacity(t *testing.T) {
    b := produce("abc")
    if cap(b) == 0 { t.Fatal("cannot observe a returned copy") }
}
''')
        if name == "capacity-spoofed-site":
            (control / "external_test.go").write_text('''package control_test

import "testing"

//line external.go:500
func TestExternalMarker(t *testing.T) {}
''')
        replay.run(f"{name}-native", native_args, control, native_env)
        result = replay.translate(f"{name}-translate", control, expected=2)
        require(result["detail"] == detail, (name, result))
        if name == "capacity-spoofed-site":
            require((result["path"], result["line"], result["column"]) == ("control.go", 2, 1),
                    result)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    args.evidence.mkdir(parents=True, exist_ok=False)
    with tempfile.TemporaryDirectory(prefix="go2rust-allocs-") as tmp:
        replay = Replay(args.compiler.resolve(), args.evidence.resolve(), Path(tmp))
        verify_stock(replay)
        verify_decoder_views(replay)
        verify_controls(replay)
        verify_refusals(replay)
        verify_panic(replay)
        verify_isolated_extent(replay)
        verify_range_argument(replay)
        verify_byte_capacity(replay)
    print("PASS: full original UTF-8, selected allocation and capacity controls, and atomic refusals")


if __name__ == "__main__":
    main()
