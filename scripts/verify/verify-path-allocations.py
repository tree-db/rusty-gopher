#!/usr/bin/env python3
"""Replay checked range callbacks and the unchanged Path allocation root."""

import argparse
from collections import Counter
from importlib.util import module_from_spec, spec_from_file_location
import hashlib
import json
from pathlib import Path
import re
import shutil
import tempfile


SPEC = spec_from_file_location("path_allocs_replay", Path(__file__).with_name("verify-allocs-per-run.py"))
ALLOC = module_from_spec(SPEC)
SPEC.loader.exec_module(ALLOC)
require = ALLOC.require
ROOT = ALLOC.ROOT
REFUSAL = "testing.AllocsPerRun callback allocation behavior is not certified"
PATH_ROOT = "TestCleanMallocs"
PATH_PINS = {
    "path/match.go": "0c6f2ce8e03bd945c71e669e129e65c555917192e054b962e0ca7c473defe959",
    "path/path.go": "0a5024c364387eeea9ab5fe0b285f0d62355e8cd181cdbddfdfa227f6916d94c",
    "path/match_test.go": "5ce72aa4b38bff290034cb14afb43f2f4d213b71aebaa5f23eb5888fe8003ef0",
    "path/path_test.go": "d3c7f291142cfa966055df68b5d55950adca0572f9dc3814b5e8f1b7cf8c43d5",
    "path/example_test.go": "0bd713d2717fecbbeabc8996711cdc7675d39c5e0cf8be1fff1302616e6d7594",
}

OBSERVATION = re.compile(
    r"GO2RUST_ALLOCS warm_complete=(true|false) measured_entered=(\d+) measured_completed=(\d+)"
    r" allocation_start=(\d+) allocation_end=(\d+) byte_start=(\d+) byte_end=(\d+)"
    r" average=(?:Some\((\d+)\)|None)"
)
WORKERS = re.compile(r"GO2RUST_ALLOCS_WORKERS previous=(\d+) restored=(\d+)")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def events(stderr):
    records = []
    for line in stderr.splitlines():
        if line.startswith("GO2RUST_ALLOCS "):
            match = OBSERVATION.fullmatch(line)
            require(match is not None, line)
            warm, entered, done, start, end, start_bytes, end_bytes, average = match.groups()
            records.append((warm == "true", int(entered), int(done), int(start), int(end),
                            int(start_bytes), int(end_bytes), int(average) if average is not None else None))
        elif line.startswith("GO2RUST_ALLOCS_WORKERS "):
            match = WORKERS.fullmatch(line)
            require(match is not None, line)
            records.append(tuple(map(int, match.groups())))
    return records


def native(replay, label, source, package, workers=1, flags=()):
    result = replay.run(label, [replay.go, "test", "-p", "1", "-count=1", "-buildvcs=false",
                                "-json", ALLOC.HEAP_FLAGS, *flags, package],
                        source, dict(replay.native, GOMAXPROCS=str(workers)))
    log = [json.loads(line) for line in result.stdout.splitlines()]
    status = Counter((row["Test"], row["Action"]) for row in log if row.get("Test")
                     and row["Action"] in {"pass", "skip", "fail"})
    return status, "".join(row["Output"] for row in log if row["Action"] == "output")


def selection(replay, label, crate, source):
    ledger = json.loads((crate / "go2rust-test-selection.json").read_text())
    require(ledger["mode"] == "unit-examples", ledger)
    (replay.evidence / f"{label}-selected.json").write_text(json.dumps(ledger, indent=2) + "\n")
    manifest = (crate / "go2rust-manifest.json").read_bytes()
    (replay.evidence / f"{label}-manifest.json").write_bytes(manifest)
    for row in json.loads(manifest)["files"]:
        require(digest(source / row["go"]) == row["sha256"], row)
    generated = {str(path.relative_to(crate)): digest(path) for path in sorted(crate.rglob("*"))
                 if path.is_file() and "target" not in path.relative_to(crate).parts}
    (replay.evidence / f"{label}-generated.json").write_text(json.dumps(generated, indent=2) + "\n")
    return Counter(r["name"] for r in ledger["roots"] if r["selected"])


def verify_stock_path(replay):
    for name, sha in PATH_PINS.items():
        require(digest(replay.stock / name) == sha, (name, "stock pin mismatch"))
    status, _ = native(replay, "path-full-go", replay.stock, "path")
    roots = Counter({name: count for (name, result), count in status.items() if result == "pass"})
    require(roots == Counter({name: 1 for name, _ in status})
            and sum(roots.values()) == len(roots) == 17 and roots[PATH_ROOT] == 1, status)
    crate = replay.translate("path-unfiltered", replay.stock, "./path", stock=True)
    require(selection(replay, "path", crate, replay.stock) == roots, "stock selection changed")
    manifest = (crate / "go2rust-manifest.json").read_text()
    require({row["go"]: row["sha256"] for row in json.loads(manifest)["files"]} == PATH_PINS, manifest)

    cases = (
        ("path-full", 1, False, "pass", None, 36, None),
        ("path-two", 2, False, "pass", "skipping AllocsPerRun checks; GOMAXPROCS>1", 0, None),
        ("path-short", 1, True, "skip", "skipping malloc count in short mode", 0,
         b"skipping malloc count in short mode"),
    )
    for label, workers, short, expected, log, count, reason in cases:
        if label != "path-full":
            flags = ("-run", f"^{PATH_ROOT}$") + (("-short",) if short else ())
            go_status, go_log = native(replay, f"{label}-go", replay.stock, "path", workers, flags)
            require(go_status == Counter({(PATH_ROOT, expected): 1}) and log in go_log, (go_status, go_log))
        for profile in ALLOC.NATIVE_STOCK_PROFILES:
            receipt = replay.evidence / f"{label}-{profile}.receipt"
            require(not receipt.exists(), receipt)
            env = dict(replay.rust, GOMAXPROCS=str(workers),
                       GO2RUST_LEGACY_TEST_RECEIPT=str(receipt), RG_TEST_SHORT=str(int(short)))
            rust = replay.rust_tests(label, crate, profile, None if count else PATH_ROOT, env=env)
            if count:
                ALLOC.verify_unfiltered_roots(rust, roots)
            else:
                require(ALLOC.rust_roots(rust.stdout) == Counter([PATH_ROOT]) and log in rust.stderr, rust)
            value = events(rust.stderr)
            require(value == [(True, 100, 100, 0, 0, 0, 0, 0), (1, 1)] * count, (label, profile, value))
            captures = receipt.read_text().splitlines()
            require(len(captures) == 1, captures)
            schema, pkg, source, name, result, raw = captures[0].split("\t")
            require(schema == "go2rust-legacy-test/v1" and bytes.fromhex(pkg) == b"path_test [path.test]"
                    and bytes.fromhex(source) == b"path/path_test.go" and bytes.fromhex(name).decode() == PATH_ROOT
                    and result == expected.upper() and (None if raw == "-" else bytes.fromhex(raw)) == reason,
                    captures)
            (replay.evidence / f"{label}-{profile}-observations.json").write_text(json.dumps(value) + "\n")


IDENTITY = '''type renamedRecord struct { extra, selected string }

var entries = []renamedRecord{
    {selected: "original", extra: "one"},
    {extra: "two", selected: "original"},
}

func normalize(s string) string { return s }

func TestNormalize(t *testing.T) {
    for _, row := range entries {
        allocs := testing.AllocsPerRun(100, func() { normalize(row.selected) })
        if allocs != 0 {
            t.Errorf("unexpected allocations: %.0f", allocs)
        }
    }
}
'''
SLICE = '''type testRow struct {
	result string
}

var cases = []testRow{{"a"}, {"/b"}}

func normalize(s string) string {
	if len(s) > 0 && s[0] == '/' {
		return s[1:]
	}
	return s
}

func TestNormalize(t *testing.T) {
	for _, row := range cases {
		allocs := testing.AllocsPerRun(100, func() { normalize(row.result) })
		if allocs != 0 {
			t.Errorf("unexpected allocations: %.0f", allocs)
		}
	}
}
'''


def fixture(replay, label, body, filename="normalization_test.go"):
    source = replay.scratch / f"input-{label}"
    source.mkdir()
    (source / "go.mod").write_text("module example.test/normalization\n\ngo 1.26.3\n")
    (source / "normalization.go").write_text("package normalization\n")
    (source / filename).write_text('package normalization\n\nimport "testing"\n\n' + body)
    shutil.copytree(source, replay.evidence / f"source-{label}")
    return source


def verify_control(replay, source, crate):
    if source is None:
        source = fixture(replay, "identity", IDENTITY)
        crate = replay.translate("identity", source)
    else:
        # The supplied crate must be exactly what this candidate emits from
        # the supplied source. Stale receipt or build files cannot prove it.
        rebuilt = replay.translate("control-rebuilt", source)
        expected = {p.relative_to(rebuilt): digest(p) for p in rebuilt.rglob("*") if p.is_file()}
        actual = {p.relative_to(crate): digest(p) for p in crate.rglob("*")
                  if p.is_file() and "target" not in p.relative_to(crate).parts}
        require(actual == expected, "control crate did not match fresh translation")
        crate = rebuilt
    status, _ = native(replay, "identity-go", source, ".")
    require(status == Counter({("TestNormalize", "pass"): 1}), status)
    require(selection(replay, "identity", crate, source) == Counter(["TestNormalize"]), crate)
    for profile in ALLOC.NATIVE_STOCK_PROFILES:
        rust = replay.rust_tests("identity", crate, profile)
        ALLOC.verify_unfiltered_roots(rust, Counter(["TestNormalize"]))
        require(events(rust.stderr) == [(True, 100, 100, 0, 0, 0, 0, 0)] * 2, rust.stderr)

    variants = {
        "slice": SLICE,
        "addressed": IDENTITY.replace("if allocs != 0", "_ = &row.selected\n        if allocs != 0"),
        "dynamic-row": IDENTITY.replace('selected: "original"', 'selected: current()', 1)
                               + '\nfunc current() string { return "original" }\n',
    }
    for label, body in variants.items():
        refused_source = fixture(replay, label, body)
        status, _ = native(replay, f"{label}-go", refused_source, ".")
        require(status == Counter({("TestNormalize", "pass"): 1}), status)
        if label == "dynamic-row":
            line, column = 8, 5
            detail = "record table rows must be unindexed records with constant fields or an exact private constant-record binding"
        else:
            line = next(i for i, text in enumerate((refused_source / "normalization_test.go").read_text().splitlines(), 1)
                        if "allocs := testing" in text)
            column = 13 if label == "slice" else 19
            detail = REFUSAL
        diagnostic = replay.translate(f"reject-{label}", refused_source, expected=2)
        require(diagnostic == {"code": "unsupported", "path": "normalization_test.go", "line": line,
                               "column": column, "detail": detail}, diagnostic)



def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("--control-source", type=Path)
    parser.add_argument("--control-crate", type=Path)
    parser.add_argument("--evidence", required=True, type=Path)
    args = parser.parse_args()
    if (args.control_source is None) != (args.control_crate is None):
        parser.error("--control-source and --control-crate must be used together")
    evidence = args.evidence.resolve()
    evidence.mkdir(parents=True, exist_ok=False)
    with tempfile.TemporaryDirectory(prefix="go2rust-path-allocs-") as tmp:
        replay = ALLOC.Replay(args.compiler.resolve(), evidence, Path(tmp))
        (evidence / "run-inputs.json").write_text(json.dumps({
            "compiler_sha256": digest(replay.compiler),
            "go_sha256": digest(replay.go),
            "rustc_sha256": digest(replay.rustc),
            "cargo_sha256": digest(replay.cargo),
            "rustfmt_sha256": digest(replay.rustc.with_name("rustfmt")),
            "runner_sha256": digest(Path(__file__)),
        }, indent=2) + "\n")
        verify_stock_path(replay)
        verify_control(replay, args.control_source.resolve() if args.control_source else None,
                       args.control_crate.resolve() if args.control_crate else None)
    print("PASS: 17 original Path roots, 3,636 callback invocations per profile, and checked range controls")


if __name__ == "__main__":
    main()
