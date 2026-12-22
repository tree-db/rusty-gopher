#!/usr/bin/env python3
"""Replay only the two unchanged stock ascending/descending sort.Search Examples."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import tempfile


if not __debug__:
    raise SystemExit("qualification assertions must be enabled; do not use Python -O")


HERE = Path(__file__).resolve().parent
base = runpy.run_path(str(HERE / "verify-stock-immediate-fresh-receiver.py"))
Capture, pin_input, sha = base["Capture"], base["pin_input"], base["sha"]
read_project, archive_project = base["read_project"], base["archive_project"]
write_json = base["write_json"]

REVISION = "2dc996f71b0ebafb77e64433e58333e049488a3c"
MODULE = "example.invalid/stock-sort-search"
SOURCE, STD = "src/sort/example_search_test.go", "src/sort/search.go"
EXAMPLES = ("ExampleSearch", "ExampleSearch_descendingOrder")
SOURCE_SHA = "c65e8f2f0dab440d8f27a42c27199279f37256d4ef276863a7fd556529f4274d"
STD_SHA = "78418580ae0329bd5e5b33e91223f62c42010a3d16c17f37ff953ac094611686"
STUB = b"package sort\n"
LEGACY_SEARCH_RUNTIME = b"""pub fn search(n: i64, mut check: impl FnMut(i64) -> bool) -> i64 {
 let (mut lo,mut hi)=(0,n);
 while lo<hi {let mid=lo+(hi-lo)/2; if check(mid){hi=mid;} else {lo=mid+1;}}
 lo
}
"""

GOLDEN_BYTES = re.compile(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$")
TRACE_GO = b"""package main

import (
    "fmt"
    "sort"
)

func trace(n int, answer bool) {
    var indices []int
    result := sort.Search(n, func(i int) bool {
        indices = append(indices, i)
        return answer
    })
    fmt.Printf("search trace %d %d:", n, result)
    for _, i := range indices {
        fmt.Printf(" %d", i)
    }
    fmt.Println()
}

func main() {
    trace(0, false)
    trace(-1, true)
    trace(5, false)
    trace(5, true)
}
"""
TRACE_RUST = br"""

#[test]
fn sort_search_predicate_trace_control() {
    for (n, answer) in [(0, false), (-1, true), (5, false), (5, true)] {
        let mut indices = Vec::new();
        let result = crate::go_std::search(n, |i| {
            indices.push(i);
            answer
        });
        print!("\nsearch trace {n} {result}:");
        for index in indices {
            print!(" {index}");
        }
        println!();
    }
}
"""
TRACE_GOLDEN = (b"search trace 0 0:\nsearch trace -1 0:\n"
                b"search trace 5 5: 2 4\nsearch trace 5 0: 2 1 0\n")
LEGACY_GO = b"""package main

import "sort"

func main() {
    println(sort.Search(5, func(i int) bool { return i >= 3 }))
}
"""
PINNED_LEGACY_GO = b"""package main

import "sort"

func size() int { return 5 }

func boundedSearch(divisor int) int {
    if divisor < 1 {
        return 0
    }
    return sort.Search(size()+10/divisor, func(i int) bool { return i >= 3 })
}

func enclosingSearch(divisor int) int {
    if divisor < 1 {
        return 0
    }
    return sort.Search(5, func(i int) bool { return i >= 3 }) + 10/divisor
}

func plainSearch() int {
    return sort.Search(5, func(i int) bool { return i >= 3 })
}

func enclosingHelper(divisor int) int {
    if divisor < 1 {
        return 0
    }
    return plainSearch() + 10/divisor
}

func enclosingBlank(divisor int) int {
    if divisor < 1 {
        return 0
    }
    return 10/divisor + sort.Search(5, func(_ int) bool { return true })
}

func main() {
    boundedSearch(2)
    enclosingSearch(2)
    enclosingHelper(2)
    enclosingBlank(2)
}
"""


def expected_output(source, example):
    pattern = rb"(?m)^func " + example.encode() + rb"\(\) \{\n(.*?)^\}$"
    [body] = re.findall(pattern, source, re.DOTALL)
    comments = body.split(b"\t// Output:\n", 1)[1].splitlines()
    assert comments and all(line.startswith(b"\t// ") for line in comments)
    return b"\n".join(line[4:] for line in comments)


def projected_sources(frozen, expected):
    assert frozen[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                       b'edition = "2021"\npublish = false\n')
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    external = MODULE + "_test [" + MODULE + ".test]"
    assert manifest["schema"] == "go2rust-manifest/v1" and manifest["test_only_packages"] == [external]
    rows = {row["go"]: row for row in manifest["files"]}
    assert len(manifest["files"]) == 2 and set(rows) == {"stock.go", "example_search_test.go"}
    group_declarations, module_paths, aliases = set(), set(), {}
    for go, owner, role, digest in (
        ("stock.go", MODULE, "production", sha(STUB)),
        ("example_search_test.go", external, "test", SOURCE_SHA),
    ):
        row = rows[go]
        leaf = Path("src/ported", Path(go).stem + ".rs")
        package = "p_" + sha(owner.encode())[:16]
        unit = "f_" + sha(go.encode())[:16]
        group = Path("src/groups", package, "mod.rs")
        attr = "#[cfg(test)] " if role == "test" else ""
        assert (row["package"], row["role"], row["rust"], row["sha256"]) == (owner, role, leaf.as_posix(), digest)
        assert frozen[group.parts].decode().splitlines() == [
            f'{attr}#[path="../../{leaf.relative_to("src").as_posix()}"] mod {unit};',
        ]
        group_declarations.add(f'{attr}#[path="groups/{package}/mod.rs"] pub mod {package};')
        module_paths.update((group, leaf))
        aliases[group.parent / "../.." / leaf.relative_to("src")] = leaf
        if role == "production":
            assert frozen[leaf.parts] == b"// Generated by go2rust. Do not edit.\n"
        else:
            physical = frozen[leaf.parts]
            active = tuple(f"{package}::{unit}::g_{name}" for name in EXAMPLES)
    roots = json.loads(frozen[("go2rust-test-selection.json",)])["roots"]
    assert [(r["kind"], r["name"], r["go"]) for r in roots if r["selected"]] == [
        ("example", name, "example_search_test.go") for name in EXAMPLES
    ]
    tests = list(re.finditer(rb"(?m)^#\[test\]\nfn g_(Example\w+)\(\) \{", physical))
    assert [m[1].decode() for m in tests] == list(EXAMPLES)
    for i, test in enumerate(tests):
        end = tests[i + 1].start() if i + 1 < len(tests) else len(physical)
        block = physical[test.start():end]
        assert block.count(b"crate::go_std::search(") == 1 and b"go_sort_search" not in block
        assert block.count(b"crate::go_example::render_ints(") == 2
        [digits] = GOLDEN_BYTES.findall(block)
        assert bytes(int(d) for d in digits.split(b",") if d.strip()) == expected[EXAMPLES[i]]

    entry = Path("src/lib.rs")
    [header, *declarations] = frozen[entry.parts].decode().splitlines()
    assert header == ("#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                      "non_upper_case_globals, unreachable_code)]")
    runtime = {"pub mod go_string;", "pub mod go_slice;", "#[cfg(test)] mod go_example;", "pub mod go_std;"}
    assert len(declarations) == len(set(declarations)) and group_declarations | runtime <= set(declarations)
    for line in set(declarations) - group_declarations - runtime:
        extra = re.fullmatch(r"(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        assert extra and ("src", extra[1] + ".rs") in frozen
    assert not any("go_sort_find" in line or "go_sort_search" in line for line in declarations)
    verify_legacy_search_runtime(frozen)
    required = {entry, *module_paths, *(Path("src", name + ".rs") for name in
                                       ("go_string", "go_slice", "go_example", "go_std"))}
    return required, aliases, active


def verify_legacy_search_runtime(files):
    # Prove the concrete existing helper, not a new profile or comparator.
    body = files[("src", "go_std.rs")]
    assert body.count(b"pub fn search(") == body.count(LEGACY_SEARCH_RUNTIME) == 1
    assert ("src", "go_sort_search.rs") not in files and ("go2rust-sort-search-profile.json",) not in files
    adapters = json.loads(files[("go2rust-stdlib-adapters.json",)])["provided"]
    assert adapters.count("sort.Search (inline func(int) bool)") == 1


def linked_test(log, target, mode, crate, frozen, required, aliases):
    rows = [json.loads(line) for line in log.splitlines()]
    assert [r["success"] for r in rows if r["reason"] == "build-finished"] == [True]
    [result] = [r for r in rows if r["reason"] == "compiler-artifact" and r.get("executable")]
    assert (result["target"]["kind"], result["target"]["name"], result["profile"]["test"], result["fresh"]) == (
        ["lib"], "go2rust_output", True, False)
    assert result["manifest_path"] == str(crate / "Cargo.toml")
    assert result["target"]["src_path"] == str(crate / "src/lib.rs")
    exe = Path(result["executable"])
    assert exe.parent == target / mode / "deps" and re.fullmatch(r"go2rust_output-[0-9a-f]+", exe.name)
    assert exe.is_file() and not exe.is_symlink() and exe.resolve(strict=True) == exe
    raw = base["read_deps"](exe.with_suffix(".d"))

    def escape(p):
        return str(p).replace("\\", "\\\\").replace(" ", "\\ ")

    known = {Path(*parts) for parts in frozen if parts[-1].endswith(".rs")}
    spellings = {p: p for p in known} | aliases
    allowed = {escape(p): rel for name, rel in spellings.items() for p in (name, crate / name)}
    rule = escape(exe) + ": "
    [inputs] = [line[len(rule):] for line in raw.decode().splitlines() if line.startswith(rule)]
    tokens = re.findall(r"(?:\\[^\r\n]|[^\\\s])+", inputs)
    assert " ".join(tokens) == inputs and all(token in allowed for token in tokens)
    actual = {allowed[token] for token in tokens}
    assert required <= actual <= known
    assert all((crate / rel).resolve(strict=True) == crate / rel for rel in actual)
    return exe, raw, actual


def replay(work, record, capture, mode, rust, archive, frozen, required, aliases, active):
    record.mkdir()
    crate, target = work / ("sealed-" + mode), work / ("target-" + mode)
    assert not target.exists() and not target.is_symlink()
    assert not (work / "go-source").exists() and not (work / "generated").exists()
    archive_project(crate, frozen)
    assert read_project(archive) == read_project(crate) == frozen
    profile = ["--release"] if mode == "release" else []
    log, _ = capture.run(["cargo", "test", "--no-run", "--lib", "--locked", "--offline",
                          "--message-format=json", *profile], crate, rust | {"CARGO_TARGET_DIR": str(target)},
                         record / "cargo-build")
    assert read_project(archive) == read_project(crate) == frozen
    try:
        binary, raw, actual = linked_test(log, target, mode, crate, frozen, required, aliases)
        capture.keep(record / "rustc-dep-info.txt", raw)
    except (AssertionError, OSError, ValueError):
        write_json(record / "rustc-dep-info.omitted.json",
                   {"reason": "fresh linked source evidence missing, inconsistent, or over budget"})
        raise
    direct = {"PATH": "", "HOME": rust["HOME"]}
    listing, err = capture.run([binary, "--list", "--format", "terse"], work, direct, record / "rust-list")
    assert not err and listing.decode().splitlines() == [name + ": test" for name in active]
    for name, target_name in zip(EXAMPLES, active):
        stdout, stderr = capture.run([binary, "--exact", target_name, "--nocapture", "--test-threads", "1"],
                                     work, direct, record / name)
        assert not stderr and re.findall(rb"(?m)^test (.+) \.\.\. ok$", stdout) == [target_name.encode()]
        assert b"1 passed; 0 failed" in stdout
    assert read_project(archive) == read_project(crate) == frozen
    write_json(record / "receipt.json", {
        "profile": mode, "roots": list(active), "cargo_entry": "src/lib.rs", "exit_status": 0,
        "rustc_dep_info_sha256": sha(raw), "verified_archive_and_private_clone": True,
        "linked_sources": {rel.as_posix(): sha(frozen[rel.parts]) for rel in sorted(actual)},
    })
    print(mode + ": both exact stock Example captures passed", flush=True)


def native_controls(work, record, capture, go, cli, host):
    record.mkdir()
    source, generated = work / "go-controls", work / "legacy"
    source.mkdir()
    unit = source / "main.go"
    unit.write_bytes(TRACE_GO)
    capture.keep(record / "predicate-trace.go.source", TRACE_GO)
    traces, err = capture.run([go, "run", "main.go"], source, host, record / "go-trace")
    assert not err and traces == TRACE_GOLDEN

    # Compile-only isolation controls: pinned ordinary production, the
    # prior trimpath case, and guarded mixed/outer/helper/blank predicates.
    # The last case deliberately has no print wrapper or print/order graph.
    (source / "go.mod").write_text("module example.invalid/sort-search-legacy\n\ngo 1.26.3\n")
    for label, go_src, flags, calls in (
        ("legacy", LEGACY_GO, "-trimpath", 1),
        ("legacy-pinned-production", LEGACY_GO, "", 1),
        ("legacy-pinned", PINNED_LEGACY_GO, "", 4),
    ):
        unit.write_bytes(go_src)
        capture.keep(record / (label + ".go.source"), go_src)
        capture.run([cli, "translate", "--source", source, "--package", ".", "--tests", "omit",
                     "--postprocess", "none", "--out", generated], work, host | {"GOFLAGS": flags},
                    record / (label + "-translate"))
        files = read_project(generated)
        [row] = json.loads(files[("go2rust-manifest.json",)])["files"]
        assert (row["go"], row["role"], row["rust"], row["sha256"]) == (
            "main.go", "production", "src/ported/main.rs", sha(go_src))
        leaf = files[("src", "ported", "main.rs")]
        assert leaf.count(b"crate::go_std::search(") == calls and b"go_sort_search" not in leaf
        verify_legacy_search_runtime(files)
        capture.keep(record / (label + "-main.rs.source"), leaf)
        write_json(record / (label + ".json"), {"GOFLAGS": flags, "lowering": "go_std::search",
                                              "go_source_sha256": sha(go_src), "rust_leaf_sha256": sha(leaf)})
        shutil.rmtree(generated)
    shutil.rmtree(source)
    return traces


def replay_controls(work, record, capture, rust, archive, frozen, required, aliases, active, native_trace):
    # Rebuild only a private debug clone after the verified stock replays.
    # Both authored controls share this one fresh Cargo build.
    crate, target = work / "controls-crate", work / "controls-target"
    assert not target.exists() and not target.is_symlink()
    assert not any((work / p).exists() for p in ("go-source", "generated", "go-controls", "legacy"))
    leaf = ("src", "ported", "example_search_test.rs")
    before = frozen[leaf]
    start, end = (before.index(b"fn g_" + name.encode() + b"() {") for name in EXAMPLES)
    [golden] = GOLDEN_BYTES.finditer(before, start, end)
    first = re.match(rb"\s*(102)(?=,)", golden[1])
    assert first  # Change only the initial 'f' of the first stock golden.
    a, b = (golden.start(1) + n for n in first.span(1))
    changed = before[:a] + b"120" + before[b:]  # 'x' is never trimmed.
    control = frozen | {leaf: changed + TRACE_RUST}
    capture.keep(record / "predicate-trace.rs.source", TRACE_RUST)
    capture.keep(record / "control-example.rs.source", control[leaf])
    write_json(record / "control-inputs.json", {"scope": "authored controls, not original stock evidence",
                                               "mode": "debug", "changed_path": "/".join(leaf),
                                               "golden_byte_offset": a, "golden_byte_before": 102,
                                               "golden_byte_after": 120, "original_sha256": sha(before),
                                               "control_sha256": sha(control[leaf])})
    archive_project(crate, control)
    assert read_project(archive) == frozen and read_project(crate) == control
    log, _ = capture.run(["cargo", "test", "--no-run", "--lib", "--locked", "--offline", "--message-format=json"],
                         crate, rust | {"CARGO_TARGET_DIR": str(target)}, record / "cargo-build")
    binary, raw, actual = linked_test(log, target, "debug", crate, control, required, aliases)
    capture.keep(record / "rustc-dep-info.txt", raw)
    assert read_project(archive) == frozen and read_project(crate) == control
    direct = {"PATH": "", "HOME": rust["HOME"]}

    trace = active[0].rsplit("::", 1)[0] + "::sort_search_predicate_trace_control"
    argv = [binary, "--exact", trace, "--nocapture", "--test-threads", "1"]
    out, err = capture.run(argv, work, direct, record / "rust-trace")
    actual_traces = b"".join(re.findall(rb"(?m)^search trace [^\r\n]+\n", out))
    assert not err and b"1 passed; 0 failed" in out and actual_traces == native_trace
    capture.keep(record / "rust-trace.extracted", actual_traces)

    failure = record / "rust-mismatch"
    argv[2] = active[0]
    try:
        capture.run(argv, work, direct, failure)
    except SystemExit as error:
        if error.code != 101:
            raise
    else:
        raise AssertionError("incorrect Example golden should fail the actual Rust test")
    assert not failure.with_suffix(".omitted.json").exists()
    assert pin_input(failure.with_suffix(".exit-status")) == b"101\n"
    out = pin_input(failure.with_suffix(".stdout"))
    err = pin_input(failure.with_suffix(".stderr"))
    assert re.findall(rb"(?m)^test (.+) \.\.\. FAILED$", out) == [active[0].encode()]
    assert b"0 passed; 1 failed" in out and b"Go Example stdout differs" in err
    assert read_project(archive) == frozen and read_project(crate) == control
    write_json(record / "receipt.json", {
        "profile": "debug", "trace_test": trace, "trace_exit_status": 0, "trace_sha256": sha(actual_traces),
        "negative_test": active[0], "negative_exit_status": 101, "verified_unmodified_stock_archive": True,
        "rustc_dep_info_sha256": sha(raw),
        "linked_sources": {rel.as_posix(): sha(control[rel.parts]) for rel in sorted(actual)},
    })
    print("debug: Go/Rust predicate traces match; a separate altered golden fails the actual Example", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--evidence", type=Path, required=True)
    args = parser.parse_args()
    cli, evidence = args.binary.resolve(strict=True), args.evidence.resolve()
    evidence.mkdir(mode=0o700)
    host = {"PATH": os.environ["PATH"], "HOME": os.environ["HOME"], "LC_ALL": "C",
            "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOTOOLCHAIN": "local",
            "GOARCH": "amd64", "GOAMD64": "v1", "GOOS": "linux", "GODEBUG": "", "CGO_ENABLED": "0",
            "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "GOMAXPROCS": "1"}
    go = shutil.which("go", path=host["PATH"])
    rustc = shutil.which("rustc", path=host["PATH"])
    assert go and rustc
    assert subprocess.check_output([go, "version"], env=host, timeout=10) == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(subprocess.check_output([go, "env", "GOROOT"], env=host, timeout=10).decode().strip()).resolve()
    provider = host | {k: os.environ[k] for k in ("RUSTUP_HOME", "RUSTUP_TOOLCHAIN") if k in os.environ}
    provider.setdefault("RUSTUP_TOOLCHAIN", "1.93.1")
    assert provider["RUSTUP_TOOLCHAIN"] == "1.93.1"
    sysroot = Path(subprocess.check_output([rustc, "--print", "sysroot"], env=provider, timeout=10).decode().strip())
    sysbin = (sysroot / "bin").resolve(strict=True)
    rust_version = subprocess.check_output([sysbin / "rustc", "--version"], env=host, timeout=10)
    cargo_version = subprocess.check_output([sysbin / "cargo", "--version"], env=host, timeout=10)
    assert rust_version.startswith(b"rustc 1.93.1 ") and cargo_version.startswith(b"cargo 1.93.1 ")
    rev = subprocess.check_output(["git", "-C", HERE, "rev-parse", "HEAD"], timeout=10).decode().strip()
    tree = subprocess.check_output(["git", "-C", HERE, "rev-parse", "HEAD^{tree}"], timeout=10).decode().strip()
    assert os.environ.get("GITHUB_SHA", rev) == rev
    with cli.open("rb") as stream:
        compiler = hashlib.file_digest(stream, "sha256").hexdigest()
    write_json(evidence / "provenance.json", {"commit": rev, "tree": tree, "compiler_sha256": compiler,
        "go_source_revision": REVISION, "go": "go1.26.3/linux/amd64/v1", "rust": "1.93.1",
        "rustc": rust_version.decode().strip(), "cargo": cargo_version.decode().strip(),
        "roots": list(EXAMPLES), "scope": "two unchanged stock Examples, not the exhaustive or full package suites"})
    stock = pin_input(goroot / SOURCE, SOURCE_SHA)
    std = pin_input(goroot / STD, STD_SHA)
    for notice in ("LICENSE", "PATENTS"):
        (evidence / (notice + "-Go")).write_bytes(pin_input(goroot / notice, base["PINS"][notice]))
    (evidence / "example_search_test.go.source").write_bytes(stock)
    (evidence / "search.go.source").write_bytes(std)
    expected = {name: expected_output(stock, name) for name in EXAMPLES}
    for name, data in expected.items():
        (evidence / (name + ".golden")).write_bytes(data + b"\n")

    with tempfile.TemporaryDirectory(prefix="rg-stock-sort-search-") as temp:
        work = Path(temp).resolve()
        source, generated, tools, home = (work / n for n in ("go-source", "generated", "tools", "home"))
        for p in (source, tools, home):
            p.mkdir()
        capture = Capture(work)
        name = Path(SOURCE).name
        (source / name).write_bytes(stock)
        (source / "stock.go").write_bytes(STUB)
        go_mod = f"module {MODULE}\n\ngo 1.26.3\n".encode()
        (source / "go.mod").write_bytes(go_mod)
        (evidence / "stock.go.stub").write_bytes(STUB)
        (evidence / "go.mod.source").write_bytes(go_mod)
        rx = "^(" + "|".join(EXAMPLES) + ")$"
        native, err = capture.run([go, "test", "-p", "1", "-v", "-count=1", "-run", rx, "sort"],
                                  source, host, evidence / "go")
        assert not err and not re.search(rb"(?m)^--- (?:FAIL|SKIP):", native)
        assert re.findall(rb"(?m)^--- PASS: (\w+) ", native) == [n.encode() for n in EXAMPLES]
        selected = [word for name in EXAMPLES for word in ("--example-root", name)]
        capture.run([cli, "translate", "--source", source, "--package", ".", "--tests", "examples",
                     *selected, "--postprocess", "none", "--out", generated], work, host, evidence / "translate")
        frozen = read_project(generated)
        archive = evidence / "generated"
        archive_project(archive, frozen)
        write_json(evidence / "snapshot.json", {"/".join(k): sha(v) for k, v in sorted(frozen.items())})
        assert pin_input(source / name, SOURCE_SHA) == stock
        assert pin_input(source / "stock.go") == STUB and pin_input(source / "go.mod") == go_mod
        required, aliases, active = projected_sources(frozen, expected)
        shutil.rmtree(source)
        shutil.rmtree(generated)
        for tool in ("cargo", "rustc", "rustdoc"):
            (tools / tool).symlink_to((sysbin / tool).resolve(strict=True))
        for tool in ("cc", "gcc", "as", "ar", "ld"):
            location = shutil.which(tool, path=host["PATH"])
            assert location
            (tools / tool).symlink_to(Path(location).resolve(strict=True))
        assert not shutil.which("go", path=str(tools))
        rust = {"PATH": str(tools), "HOME": str(home), "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0",
                "CARGO_PROFILE_DEV_DEBUG": "0", "RUSTFLAGS": "-Awarnings"}
        for mode in ("debug", "release"):
            replay(work, evidence / mode, capture, mode, rust, archive, frozen, required, aliases, active)
        controls = evidence / "authored-controls"
        traces = native_controls(work, controls, capture, go, cli, host)
        replay_controls(work, controls, capture, rust, archive, frozen, required, aliases, active, traces)


if __name__ == "__main__":
    main()
