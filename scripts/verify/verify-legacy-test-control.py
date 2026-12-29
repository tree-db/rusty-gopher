#!/usr/bin/env python3
"""Replay checked legacy test controls and the untouched stock path boundary."""

import argparse
from collections import Counter
from importlib.util import module_from_spec, spec_from_file_location
import json
from pathlib import Path
import tempfile


SPEC = spec_from_file_location("allocs_replay", Path(__file__).with_name("verify-allocs-per-run.py"))
ALLOC = module_from_spec(SPEC)
SPEC.loader.exec_module(ALLOC)
ROOT = ALLOC.ROOT
PROFILES = ALLOC.NATIVE_STOCK_PROFILES


def require(ok, detail):
    ALLOC.require(ok, detail)


def native_status(stdout):
    return Counter(
        (row["Test"], row["Action"].upper())
        for line in stdout.splitlines()
        if (row := json.loads(line)).get("Test") and row["Action"] in {"pass", "skip", "fail"}
    )


def native_logs(stdout):
    return "".join(row["Output"] for line in stdout.splitlines()
                   if (row := json.loads(line))["Action"] == "output")


def receipt(path):
    result = Counter()
    for line in path.read_text().splitlines():
        schema, pkg, source, name, status, reason = line.split("\t")
        require(schema == "go2rust-legacy-test/v1", line)
        ids = (bytes.fromhex(value).decode() for value in (pkg, source, name))
        result[(*ids, status, None if reason == "-" else bytes.fromhex(reason))] += 1
    return result


def check_receipt(path, name, status, reason):
    expected = Counter({("example.test/shortworker", "short_test.go", name, status, reason): 1})
    require(receipt(path) == expected, (path, receipt(path), expected))


def rust_case(replay, out, label, profile, name, workers, flag, expected=0):
    path = replay.evidence / f"{label}-{profile}.receipt"
    env = dict(replay.rust, GOMAXPROCS=str(workers), GO2RUST_LEGACY_TEST_RECEIPT=str(path))
    env.pop("RG_TEST_SHORT", None)
    if flag is not None:
        env["RG_TEST_SHORT"] = flag
    result = replay.rust_tests(label, out, profile, name, expected=expected, env=env)
    return result, path


def go_case(replay, label, source, name, workers=1, short=False, expected=0):
    args = ["-short"] if short else []
    env = dict(replay.native, GOMAXPROCS=str(workers))
    return replay.run(label, [replay.go, "test", "-p", "1", "-count=1", "-json", *args,
                              "-run", f"^{name}$", "."], source, env, expected)


def fixture(replay, label, text):
    path = replay.scratch / f"input-{label}"
    path.mkdir()
    for name in ("go.mod", "short.go"):
        (path / name).write_bytes((ROOT / "oracle/test-short-worker" / name).read_bytes())
    (path / "short_test.go").write_text("package shortworker\n\n" + text)
    return path


def short_worker(replay):
    source = ROOT / "oracle/test-short-worker"
    out = replay.translate("short-worker", source)
    name = "TestShortWorker"
    for label, workers, flag, status, message in (
        ("worker-one", 1, None, "PASS", b"worker limit 1: reached work"),
        ("explicit-false", 1, "0", "PASS", b"worker limit 1: reached work"),
        ("worker-two", 2, None, "PASS", b"worker limit 2: early return"),
        ("short", 1, "1", "SKIP", b"short run"),
    ):
        native = go_case(replay, f"{label}-go", source, name, workers, flag == "1")
        require(native_status(native.stdout) == Counter({(name, status): 1}), native.stdout)
        require(message.decode() in native_logs(native.stdout), native.stdout)
        for profile in PROFILES:
            rust, path = rust_case(replay, out, label, profile, name, workers, flag)
            require(ALLOC.rust_roots(rust.stdout) == Counter({name: 1}), rust.stdout)
            require(message.decode() in rust.stderr, rust.stderr)
            require(("--- SKIP: " + name in rust.stderr) == (status == "SKIP"), rust.stderr)
            require("execution continued after Skip" not in rust.stderr, rust.stderr)
            check_receipt(path, name, status, message if status == "SKIP" else None)
    for n, flag in enumerate(("", "true", " 1", "2")):
        for profile in PROFILES:
            rust, path = rust_case(replay, out, f"invalid-{n}", profile, name, 1, flag, expected=101)
            require("RG_TEST_SHORT must be unset, 0, or 1" in rust.stderr, rust.stderr)
            require("worker limit" not in rust.stderr and "short run" not in rust.stderr, rust.stderr)
            require(not path.exists() and not ALLOC.rust_roots(rust.stdout), rust.stdout)


def outcomes(replay):
    source = fixture(replay, "outcomes", r'''import "testing"

func Short() bool { return true }

func TestFailedSkip(t *testing.T) {
	t.Error("first failure")
	t.Skip("still skipped", "raw\x00bytes")
	t.Error("post-skip failure")
}

func TestPrintedLine(t *testing.T) {
	if testing.Short() || !Short() {
		t.Error("incorrect short result")
	}
	t.Log("--- SKIP: TestPrintedLine")
}

func TestEmptyReason(t *testing.T) {
	t.Skip()
	t.Error("post-skip failure")
}
''')
    out = replay.translate("skip-outcomes", source)
    for name, status, reason, text in (
        ("TestFailedSkip", "FAIL", b"still skipped raw\x00bytes", "first failure"),
        ("TestPrintedLine", "PASS", None, "--- SKIP: TestPrintedLine"),
        ("TestEmptyReason", "SKIP", b"", None),
    ):
        label = name.removeprefix("Test")
        native = go_case(replay, f"{label}-go", source, name, expected=int(status == "FAIL"))
        require(native_status(native.stdout) == Counter({(name, status): 1}), native.stdout)
        if reason:
            require(reason.decode() in native_logs(native.stdout), native.stdout)
        for profile in PROFILES:
            rust, path = rust_case(replay, out, label, profile, name, 1, None,
                                   expected=101 if status == "FAIL" else 0)
            check_receipt(path, name, status, reason)
            require("post-skip failure" not in rust.stderr, rust.stderr)
            require(bool(ALLOC.rust_roots(rust.stdout)) == (status != "FAIL"), rust.stdout)
            if text:
                require(text in native_logs(native.stdout) and text in rust.stderr, (native.stdout, rust.stderr))


def refusals(replay):
    for label, code, rejected, detail in (
        ("deferred", '''
func tail() { println("defer ran") }
func TestDenied(t *testing.T) {
	defer tail()
	t.Skip("deferred")
}
''', '\tt.Skip', "testing.T.Skip requires a direct selected test-root receiver"),
        ("closure", '''
func TestDenied(t *testing.T) {
	stop := func() { t.Skip("nested") }
	stop()
}
''', '\tstop := func() { t.Skip', "testing.T.Skip requires a direct selected test-root receiver"),
        ("startup", '''
var beforeFlags = testing.Short()
func TestDenied(_ *testing.T) {}
''', 'var beforeFlags = testing.Short', "nonconstant global scalar"),
        ("helper", '''
func readShort() bool { return testing.Short() }
func TestDenied(t *testing.T) {
	if readShort() { t.Error("unexpected short mode") }
}
''', 'func readShort', "nonlocal selector or field/method"),
    ):
        source = fixture(replay, label, 'import "testing"\n' + code)
        if label == "deferred":
            native = go_case(replay, "deferred-go", source, "TestDenied")
            require(native_status(native.stdout) == Counter({("TestDenied", "SKIP"): 1})
                    and "defer ran" in native_logs(native.stdout), native.stdout)
        if label == "startup":
            native = go_case(replay, "startup-go", source, "TestDenied", expected=1)
            require("testing: Short called before Init" in native_logs(native.stdout), native.stdout)
        diagnostic = replay.translate(label, source, expected=2)
        line = next(n for n, text in enumerate((source / "short_test.go").read_text().splitlines(), 1)
                    if text.startswith(rejected))
        require(diagnostic["path"] == "short_test.go" and diagnostic["line"] == line
                and diagnostic["detail"].startswith(detail), diagnostic)


def stock_path(replay):
    env = dict(replay.native, GOMAXPROCS="1", GOFLAGS=ALLOC.HEAP_FLAGS)
    native = replay.run("path-unfiltered-go", [replay.go, "test", "-p", "1", "-count=1", "-json",
                        "-run", "^(Test|Example)", "path"], replay.stock, env)
    roots = native_status(native.stdout)
    require(sum(roots.values()) == len(roots) == 17 and all(status == "PASS" for _, status in roots)
            and roots[("TestCleanMallocs", "PASS")] == 1, roots)
    for label, workers, args, status, log in (
        ("path-short-go", 1, ["-short"], "SKIP", "skipping malloc count in short mode"),
        ("path-two-go", 2, [], "PASS", "skipping AllocsPerRun checks; GOMAXPROCS>1"),
    ):
        env = dict(replay.native, GOMAXPROCS=str(workers))
        native = replay.run(label, [replay.go, "test", "-p", "1", "-count=1", "-json",
                            *args, "-run", "^TestCleanMallocs$", "path"], replay.stock, env)
        require(native_status(native.stdout) == Counter({("TestCleanMallocs", status): 1})
                and log in native_logs(native.stdout), native.stdout)
    refusal = replay.translate("path-unfiltered", replay.stock, "./path", stock=True, expected=2)
    require(refusal == {"code": "unsupported", "path": "path/path_test.go", "line": 89, "column": 13,
                        "detail": "testing.AllocsPerRun callback allocation behavior is not certified"}, refusal)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    args.evidence.mkdir(parents=True, exist_ok=False)
    with tempfile.TemporaryDirectory(prefix="go2rust-short-") as tmp:
        replay = ALLOC.Replay(args.compiler.resolve(), args.evidence.resolve(), Path(tmp))
        short_worker(replay)
        outcomes(replay)
        refusals(replay)
        stock_path(replay)
    print("PASS: checked short, worker and skip controls; stock path stops at callback certification")


if __name__ == "__main__":
    main()
