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
CELL_ROOT = "TestPackageSink"
CELL_RESULT = "calls=5 average=1 sink=69"
CELL_SCOPE = ("package allocation sink requires all accesses to stay in one synchronous "
              "selected unit root without pointer escape")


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
        tools = {}
        for name in ["gcc", "cc", "ld", "as", "ar"]:
            executable = shutil.which(name)
            require(executable is not None, ("missing link tool", name))
            tools[name] = str(Path(executable).resolve())
            (rust_tools / name).symlink_to(tools[name])
        self.rust = dict(os.environ, PATH=str(rust_tools), CARGO_NET_OFFLINE="true",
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

    def rust_tests(self, label, source, profile, root=None, expected=0, env=None):
        command = [self.cargo, "test", "--locked", "--offline", "--lib"]
        if profile == "release":
            command += ["--release"]
        if root:
            command += [root]
        command += ["--", "--nocapture", "--test-threads=4"]
        return self.run(f"{label}-{profile}", command, source,
                        self.rust if env is None else env, expected)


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


def worker_settings(replay, label, source, package, workers, expected=0):
    return replay.run(
        f"{label}-native", [replay.go, "test", "-p", "1", "-count=1", "-v",
                            "-gcflags=all=-d=variablemakethreshold=0", package],
        source, dict(replay.native, GOMAXPROCS=str(workers)), expected)


def worker_variant(replay, label, test, *, imports='"runtime"; "testing"'):
    source = variant(replay, label, test)
    path = source / "control_test.go"
    path.write_text(path.read_text().replace('import "testing"', f"import ({imports})", 1))
    return source


def verify_workers(replay):
    source = ROOT / "oracle/allocs-worker"
    query = Counter(["TestWorkerSetting"])
    callbacks = Counter(["TestWorkerNormal", "TestWorkerPanic"])
    query_out = replay.translate("worker-query", source)
    callback_out = replay.translate("worker-callbacks", source, "./callbacks")
    for out, roots in ((query_out, query), (callback_out, callbacks)):
        selected = json.loads((out / "go2rust-test-selection.json").read_text())
        require(Counter(row["name"] for row in selected["roots"] if row["selected"]) == roots,
                selected)
    native = worker_settings(replay, "worker-query", source, ".", 3)
    require(native_roots(native.stdout) == query and "worker setting=3" in native.stdout, native)
    for profile in NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("worker-query", query_out, profile,
                                 env=dict(replay.rust, GOMAXPROCS="3"))
        require(rust_roots(rust.stdout) == query and "worker setting=3" in rust.stderr, rust)

    for workers in (3, 2):
        observations = (
            f"normal workers={workers}/1/{workers} calls=5 average=0",
            f"panic before={workers}",
            f"panic payload=worker literal restored={workers} subsequent={workers}",
        )
        native = worker_settings(replay, f"worker-callbacks-{workers}", source,
                                 "./callbacks", workers)
        require(native_roots(native.stdout) == callbacks and
                all(text in native.stdout for text in observations), native)
        for profile in NATIVE_STOCK_PROFILES:
            rust = replay.rust_tests(f"worker-callbacks-{workers}", callback_out, profile,
                                     env=dict(replay.rust, GOMAXPROCS=str(workers)))
            require(rust_roots(rust.stdout) == callbacks and
                    all(text in rust.stderr for text in observations), rust)
            receipt = records(rust.stderr)
            require(receipt.pop((True, 4, 4, 0, 0, 0), 0) == 1, receipt)
            require(len(receipt) == 1 and any(
                row[:4] == (True, 2, 1, 0) and row[-1] is None and count == 1
                for row, count in receipt.items()), rust)

    bad_settings = {"missing": None, "zero": "0", "negative": "-1", "text": "two",
                    "spaces": " 3", "overflow": "2147483648"}
    for label, value in bad_settings.items():
        env = dict(replay.rust)
        if value is None:
            env.pop("GOMAXPROCS", None)
        else:
            env["GOMAXPROCS"] = value
        for profile in NATIVE_STOCK_PROFILES:
            rust = replay.rust_tests(f"worker-launch-{label}", query_out, profile, expected=101,
                                     env=env)
            require("requires an explicit positive GOMAXPROCS" in rust.stderr and
                    "worker setting=" not in rust.stderr and not rust_roots(rust.stdout), rust)

    verify_worker_refusals(replay)
    verify_worker_mutants(replay, callback_out)


def verify_worker_refusals(replay):
    alias = worker_variant(replay, "worker-alias-import", """
func TestWorkerAlias(t *testing.T) {
    before := SDK.GOMAXPROCS(0)
    after := SDK.GOMAXPROCS(0)
    if before != 2 || after != before { t.Errorf("workers=%d/%d", before, after) }
    t.Logf("workers=%d/%d", before, after)
}
""", imports='SDK "runtime"; "testing"')
    native = worker_settings(replay, "worker-alias-import", alias, ".", 2)
    require(native_roots(native.stdout) == Counter(["TestWorkerAlias"]) and "workers=2/2" in native.stdout,
            native)
    out = replay.translate("worker-alias-import", alias)
    for profile in NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("worker-alias-import", out, profile,
                                 env=dict(replay.rust, GOMAXPROCS="2"))
        require(rust_roots(rust.stdout) == Counter(["TestWorkerAlias"]) and "workers=2/2" in rust.stderr,
                rust)

    actual = "func TestQuery(t *testing.T) { t.Logf(\"workers=%d\", runtime.GOMAXPROCS(0)) }"
    negatives = {
        "worker-set": (
            actual + "\nfunc TestSet(t *testing.T) { runtime.GOMAXPROCS(2) }",
            "runtime.GOMAXPROCS requires a constant zero argument in the serial test model",
        ),
        "worker-dynamic": (
            actual + "\nfunc TestDynamic(t *testing.T) { n := 0; runtime.GOMAXPROCS(n) }",
            "runtime.GOMAXPROCS requires a constant zero argument in the serial test model",
        ),
        "worker-other-runtime": (
            actual + "\nfunc TestOther(t *testing.T) { _ = runtime.NumCPU() }",
            "runtime import requires direct selected serial GOMAXPROCS(0) queries",
        ),
        "worker-escape": (
            actual + "\nfunc TestEscape(t *testing.T) { q := runtime.GOMAXPROCS; _ = q(0) }",
            "runtime import requires direct selected serial GOMAXPROCS(0) queries",
        ),
        "worker-unrelated-parallel": (
            actual + "\nfunc TestParallel(t *testing.T) { t.Parallel(); testing.AllocsPerRun(1, func(){}) }",
            "runtime.GOMAXPROCS serial tests cannot run parallel test work",
        ),
        "worker-unrelated-go": (
            actual + "\nfunc testChild() {}\nfunc TestUnrelated(t *testing.T) { go testChild() }",
            "runtime.GOMAXPROCS serial tests cannot run parallel test work",
        ),
    }
    for label, (body, detail) in negatives.items():
        case = worker_variant(replay, label, body)
        refusal = replay.translate(label, case, expected=2)
        require(refusal["detail"] == detail and refusal["path"] == "control_test.go" and
                refusal["line"] > 0 and refusal["column"] > 0, (label, refusal))
        if label == "worker-unrelated-parallel":
            native = worker_settings(replay, label, case, ".", 3, expected=1)
            require("testing: AllocsPerRun called during parallel test" in native.stdout, native)

    unpinned = replay.translate("worker-unpinned", alias, expected=2, profile=None)
    require(unpinned["detail"] == "unsupported import runtime", unpinned)

    # This package has the same local spelling and signature as the SDK
    # import. The port must execute its own method without reading the launch
    # setting or using the serial worker adapter.
    shadow = worker_variant(replay, "worker-shadow-import", """
func TestShadow(t *testing.T) {
    got := runtime.GOMAXPROCS(0)
    if got != 71 { t.Errorf("shadow=%d", got) }
    t.Logf("shadow=%d", got)
}
""", imports='"example.test/allocationcontrol/runtime"; "testing"')
    (shadow / "runtime").mkdir()
    (shadow / "runtime/runtime.go").write_text("package runtime\nfunc GOMAXPROCS(n int) int { return n + 71 }\n")
    native = worker_settings(replay, "worker-shadow-import", shadow, ".", 3)
    require("shadow=71" in native.stdout, native)
    out = replay.translate("worker-shadow-import", shadow)
    for profile in NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("worker-shadow-import", out, profile,
                                 env=dict(replay.rust, GOMAXPROCS="2"))
        require(rust_roots(rust.stdout) == Counter(["TestShadow"]) and "shadow=71" in rust.stderr, rust)

    case = worker_variant(replay, "worker-indirect-recover", actual + """
func TestIndirect(t *testing.T) {
    defer func() {
        func() {
            if got := recover(); got != nil { t.Logf("panic=%v", got) }
        }()
    }()
    testing.AllocsPerRun(1, func(){ panic("indirect must escape") })
}
""")
    native = worker_settings(replay, "worker-indirect-recover", case, ".", 3, expected=1)
    require("panic: indirect must escape" in native.stdout and "panic=indirect" not in native.stdout,
            native)
    refusal = replay.translate("worker-indirect-recover", case, expected=2)
    require(any(text in refusal["detail"] for text in ("recover", "defer")), refusal)

    observer = """
    defer func() {
        if got := recover(); got != nil {
            payload := got.(string)
            workers := runtime.GOMAXPROCS(0)
            t.Logf("panic=%s workers=%d", payload, workers)
        }
    }()
"""
    for label, callback, after in (
        ("outside", "", 'panic("outside callback")'),
        ("named", 'panic(ownString("named payload"))', ""),
    ):
        case = worker_variant(replay, f"worker-{label}-panic", """
type ownString string
func TestObserver(t *testing.T) {
""" + observer + f"""
    t.Logf("workers=%d", runtime.GOMAXPROCS(0))
    testing.AllocsPerRun(1, func(){{ {callback} }})
    {after}
}}
""")
        refusal = replay.translate(f"worker-{label}-panic", case, expected=2)
        require(refusal["detail"] == "runtime import requires direct selected serial GOMAXPROCS(0) queries",
                refusal)


def verify_worker_mutants(replay, original):
    mutants = replay.scratch / "worker-mutants"
    mutants.mkdir()
    unrestored = mutants / "unrestored"
    shutil.copytree(original, unrestored, ignore=shutil.ignore_patterns("target"))
    runtime = unrestored / "src/go_allocs_per_run.rs"
    text = runtime.read_text()
    restoration = "WORKER_LIMIT.get().unwrap().store(self.previous, Ordering::Relaxed);"
    require(text.count(restoration) == 1, "worker restoration mutation site changed")
    runtime.write_text(text.replace(restoration, "let _ = self.previous;"))

    foreign = mutants / "foreign"
    shutil.copytree(original, foreign, ignore=shutil.ignore_patterns("target"))
    runtime = foreign / "src/go_typed_panic.rs"
    text = runtime.read_text()
    unwind = "std::panic::resume_unwind(Box::new(BuiltinStringPanic { bytes: value.bytes().to_vec() }))"
    require(text.count(unwind) == 1, "worker foreign panic mutation site changed")
    runtime.write_text(text.replace(unwind, 'panic!("foreign worker unwind")'))
    for profile in NATIVE_STOCK_PROFILES:
        env = dict(replay.rust, GOMAXPROCS="3")
        rust = replay.rust_tests("worker-unrestored-normal", unrestored, profile, "TestWorkerNormal",
                                 env=env, expected=101)
        require("normal workers=3/1/1" in rust.stderr, rust)
        rust = replay.rust_tests("worker-unrestored-panic", unrestored, profile, "TestWorkerPanic",
                                 env=env)
        require("panic payload=worker literal restored=1 subsequent=1" in rust.stderr, rust)
        rust = replay.rust_tests("worker-foreign", foreign, profile, "TestWorkerPanic",
                                 env=env, expected=101)
        require("foreign worker unwind" in rust.stderr and "panic payload=" not in rust.stderr and
                not rust_roots(rust.stdout), rust)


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
        verify_cells(replay)
        verify_cell_refusals(replay)
        verify_refusals(replay)
        verify_panic(replay)
        verify_byte_capacity(replay)
        verify_workers(replay)
    print("PASS: full original UTF-8, allocation cells, capacity checks, worker restoration and atomic refusals")


if __name__ == "__main__":
    main()
