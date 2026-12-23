#!/usr/bin/env python3
"""Qualify the untouched complete Charmbracelet higherorder module and a separate direction test."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import sys
import tempfile

if sys.flags.optimize:
    raise SystemExit("qualification assertions must be enabled")

HERE = Path(__file__).resolve().parent
LINK = runpy.run_path(str(HERE / "verify-stock-sort-search.py"))
Capture, pin_input, sha, read_project, archive_project, linked_test, write_json = (
    LINK[k] for k in ("Capture", "pin_input", "sha", "read_project", "archive_project", "linked_test", "write_json")
)

REPO = "33beb0ebb156ea96a16ed48066198205fb5100a1"
TREE = "6bd3850b603c47873f92c1566f64a30a25243ddf"
MODULE_TREE = "26c60c78492b8797043d6740e220d25f3ac7ba1b"
MODULE_PATH = "exp/higherorder"
MODULE = "github.com/charmbracelet/x/exp/higherorder"
HEAP = "go1.26.3-linux-amd64-v1-heap"
GO_FLAG = "-gcflags=all=-d=variablemakethreshold=0"
ROOTS = {"Test_Foldl":9,"Test_Foldr":20,"Test_Map":31,"Test_Filter":62}
CHILDREN = ("Test_Filter/with_string_slices", "Test_Filter/with_int_slices")
FILTER_CHILD_NAMES = (b"with string slices", b"with int slices")
SUBTEST_TRACE_ENV = {"GO2RUST_TEST_SUBTEST_TRACE": "completion-v1"}
TRACE_RUNTIME_SHA256 = "a16889dc8b28d84a91b76b81619d213d1d1e4925ca9670da34b2fc6a82d13ebc"
WITNESS_NAME = "TestDirectionAndFreshFilterWitness"
WITNESS_LINE = 7
PINS = {
    "exp/higherorder/higherorder.go": ("03f627c24bfad760a913937163dfa88fc6912067", "0b8a931b72c119e1d2199687b58ad7c9308e142872ecf8c06180bce5fda21cde", 1087),
    "exp/higherorder/higherorder_test.go": ("dbacce728c00a3f124d5a57d4b2def3e6f6fefe7", "5a1ebf474e3453b02774716bb76568b9be0d43dc212a8650e84be7da80e03496", 1709),
    "exp/higherorder/go.mod": ("3081fc951c0643e261bf538aa39fe456ad06cef1", "68dac46df83ddca281dc1ca3188b56db62cd0d3cb41619bc96fd3f6e25d17f0a", 61),
    "LICENSE": ("65a5654e206f98b840ff9e1878b47495dc91dbb0", "0baa4a5942a801d93f4050d2bc0039d8c037105fcd335230d118eec99a11782b", 1076),
}
WITNESS = b'''package higherorder

import "testing"

func digitStep(a, b int) int { return a*10 + b }

func TestDirectionAndFreshFilterWitness(t *testing.T) {
	var nils []int
	items := []int{1, 2, 3}
	left := Foldl(digitStep, 0, items)
	right := Foldr(digitStep, 0, items)
	emptyLeft := Foldl(digitStep, 7, nils)
	emptyRight := Foldr(digitStep, 8, nils)
	if left != 123 || right != 321 || emptyLeft != 7 || emptyRight != 8 {
		t.Fatalf("fold direction or empty seeds: %d %d %d %d", left, right, emptyLeft, emptyRight)
	}
	zero := Filter(func(i int) bool { return i > 0 }, nils)
	if zero == nil || len(zero) != 0 || cap(zero) != 0 {
		t.Fatalf("empty filter did not produce a fresh non-nil empty slice")
	}
	input := []int{5, 4, 3, 2, 1, 0}
	kept := Filter(func(i int) bool { return i%2 == 0 }, input)
	if len(kept) != 3 || cap(kept) != 4 || kept[0] != 4 || kept[1] != 2 || kept[2] != 0 {
		t.Fatalf("value/order or explicit heap profile mismatch: %v", kept)
	}
	kept[0] = 99
	if input[1] != 4 {
		t.Fatalf("filter unexpectedly reused input backing")
	}
}
'''
WITNESS_PIN = "3e193f9681c490868f8ae4cac0f961df63f7f03d4b9b5acb1740d23cffdb7623"


def git_blob(raw):
    return hashlib.sha1(f"blob {len(raw)}\0".encode() + raw).hexdigest()


def from_upstream(capture, checkout, evidence, go):
    def git(name, *args):
        return capture.run(["git", "--no-replace-objects", "-C", checkout, *args],
                           checkout, go, evidence / name)[0]

    assert git("upstream-commit", "rev-parse", "HEAD").strip().decode() == REPO
    assert git("upstream-tree", "rev-parse", "HEAD^{tree}").strip().decode() == TREE
    assert git("upstream-package-tree", "rev-parse", "HEAD:" + MODULE_PATH).strip().decode() == MODULE_TREE
    listing = git("upstream-inventory", "ls-tree", "-r", "HEAD:" + MODULE_PATH)
    expected = sorted(f"100644 blob {p[0]}\t{Path(rel).name}" for rel, p in PINS.items() if rel != "LICENSE")
    assert sorted(listing.decode().splitlines()) == expected
    original = {}
    for i, (rel, (blob, digest, size)) in enumerate(PINS.items()):
        raw = git(f"pinned-{i}", "show", f"{REPO}:{rel}")
        assert len(raw) == size and sha(raw) == digest and git_blob(raw) == blob
        path = evidence / "upstream" / rel
        path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
        capture.keep(path, raw)
        original[Path(rel).name] = raw
    return original


def native(capture, work, source, proof, roots, children, go, direct):
    all_names = sorted([*roots, *children])
    raw, go_stderr = capture.run(["go", "test", "-p", "1", GO_FLAG, "-json", "-count=1", "."],
                                 source, go, proof / "go-native")
    records = [json.loads(line) for line in raw.splitlines()]
    assert not go_stderr and all(x.get("Package") == MODULE for x in records)
    assert not any(x["Action"] in ("skip", "fail") for x in records)
    for action in ("run", "pass"):
        assert sorted(x["Test"] for x in records if x["Action"] == action and "Test" in x) == all_names
    assert len([x for x in records if x["Action"] == "pass" and "Test" not in x]) == 1
    exe = work / (proof.name + "-native")
    capture.run(["go", "test", "-p", "1", "-c", GO_FLAG, "-o", exe, "."], source, go, proof / "go-direct-build")
    listing, err = capture.run([exe, "-test.list", "."], work, direct, proof / "go-direct-list")
    assert not err and sorted(listing.decode().splitlines()) == sorted(roots)
    out, err = capture.run([exe, "-test.v", "-test.count=1", "-test.parallel=1"],
                           work, direct, proof / "go-direct-runtime")
    assert not err and out.splitlines()[-1:] == [b"PASS"]
    for rx in (rb"(?m)^=== RUN   (\S+)$", rb"(?m)^[ \t]*--- PASS: (\S+) \("):
        assert sorted(x.decode() for x in re.findall(rx, out)) == all_names
    exe.unlink()
    assert not os.path.lexists(exe)


def source_chain(frozen, inputs, roots, stock):
    assert frozen[("Cargo.toml",)] == (
        b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
        b'edition = "2021"\npublish = false\n'
    )
    assert frozen[("Cargo.lock",)] == (
        b'# Generated by go2rust.\nversion = 4\n\n[[package]]\n'
        b'name = "go2rust-output"\nversion = "0.0.0"\n'
    )
    profile = json.loads(frozen[("go2rust-append-profile.json",)])
    assert profile["profile"] == HEAP and profile["oracle_go_flag"] == GO_FLAG

    entry = Path("src/lib.rs")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    inputs_go = {p: data for p, data in inputs.items() if p.endswith(".go")}
    rows = {r["go"]: r for r in manifest["files"]}
    assert len(manifest["files"]) == 2 and rows.keys() == inputs_go.keys()
    group = "p_" + sha(MODULE.encode())[:16]
    module = Path("src/groups", group, "mod.rs")
    root_line = f'#[path="groups/{group}/mod.rs"] pub mod {group};'.encode()
    root = frozen[entry.parts].splitlines()
    entry_header = (b"#![allow(dead_code, unused_parens, unused_labels, non_snake_case, "
                    b"non_upper_case_globals, unreachable_code)]")
    assert root[0] == entry_header and root.count(root_line) == 1
    assert ("src", "main.rs") not in frozen
    assert root.count(b"pub mod go_string;") == root.count(b"pub mod go_slice;") == 1

    required, aliases, leaf_bodies = {entry, module}, {}, {}
    for line in root[1:]:
        if not line or line == root_line:
            continue
        m = re.fullmatch(rb"(?:#\[cfg\(test\)\] )?(?:pub(?:\(crate\))? )?mod (go_[a-z0-9_]+);", line)
        assert m
        runtime = Path("src", m[1].decode("ascii") + ".rs")
        assert runtime.parts in frozen and runtime not in required
        # Both generated Cargo invocations are libtest builds; cfg(test) modules link too.
        required.add(runtime)

    decls, leaf_units = set(), {}
    for go_path, raw in inputs_go.items():
        leaf = Path("src/ported", go_path).with_suffix(".rs")
        row = rows[go_path]
        role = "test" if go_path.endswith("_test.go") else "production"
        assert (row["rust"], row["package"], row["role"], row["sha256"]) == (leaf.as_posix(), MODULE, role, sha(raw))
        unit = "f_" + sha(go_path.encode())[:16]
        gate = "#[cfg(test)] " if role == "test" else ""
        rel = "../../" + leaf.relative_to("src").as_posix()
        decls.add(f'{gate}#[path="{rel}"] mod {unit};'.encode())
        assert role not in leaf_units
        leaf_units[role] = unit
        required.add(leaf)
        aliases[(module.parent / rel).as_posix()] = leaf
        leaf_bodies[role] = frozen[leaf.parts]
        if role == "test":
            test_unit, original_test_file = unit, go_path

    lines = frozen[module.parts].splitlines()
    # The caller's package-qualified Foldr must resolve to the compiled original leaf.
    provider_names = b"g_Foldl,g_Foldr,g_Map,g_Filter"
    provider_unit = leaf_units["production"].encode("ascii")
    provider_export = b"pub use " + provider_unit + b"::{" + provider_names + b"};"
    required_lines = decls | {provider_export}
    assert len(lines) == len(set(lines)) and required_lines <= set(lines)
    for extra in set(lines) - required_lines:
        # Only the separately authored callback may be exposed by the test leaf.
        m = re.fullmatch(rb"#\[cfg\(test\)\] pub(?:\(crate\))? use (f_[a-f0-9]+)::\{g_digitStep\};", extra)
        assert not stock and m and m[1] == leaf_units["test"].encode("ascii")

    selected = json.loads(frozen[("go2rust-test-selection.json",)])
    assert sorted((r["kind"], r["name"], r["go"], r["line"], r["package"])
                  for r in selected["roots"] if r["selected"]) == sorted(
        ("unit", name, original_test_file, line, MODULE) for name, line in roots.items())
    test_leaf = leaf_bodies["test"]
    tests = re.findall(rb"(?m)^#\[test\]\nfn g_(Test\w+)\(\)", test_leaf)
    assert sorted(x.decode() for x in tests) == sorted(roots)
    provider = leaf_bodies["production"]
    leaf_header = b"// Generated by go2rust. Do not edit.\n"
    assert provider.startswith(leaf_header) and test_leaf.startswith(leaf_header)
    for symbol in provider_names.split(b","):
        assert len(re.findall(rb"(?m)^pub fn " + symbol + rb"[<(]", provider)) == 1
    assert b"(0..input.len() as usize).rev()" in provider and b"seed=reduce(seed,item)" in provider
    assert b"out=out.append_values(vec![item],WIDTH,SCAN)" in provider
    if stock:
        _, filt = test_leaf.split(b"fn g_Test_Filter()", 1)
        assert filt.count(b"crate::go_subtest::run(") == 2
        assert root.count(b"#[cfg(test)] mod go_subtest;") == 1
        assert Path("src/go_subtest.rs") in required
        assert sha(frozen[("src", "go_subtest.rs")]) == TRACE_RUNTIME_SHA256
    else:
        for name in ("Foldl", "Foldr"):
            assert f"crate::{group}::g_{name}(".encode() in test_leaf
        assert b"123i64" in test_leaf and b"321i64" in test_leaf
    return required, aliases, sorted(f"{group}::{test_unit}::g_{t}" for t in roots)


def observe_filter_children(capture, exe, work, proof, direct, tests):
    # Reuse the exact linked binary without rebuilding or rewriting its source.
    # A completion record is emitted only after that named child returned successfully.
    roots = [name for name in tests if name.endswith("::g_Test_Filter")]
    assert len(roots) == 1
    out, trace = capture.run([exe, roots[0], "--exact", "--nocapture", "--test-threads", "1"],
                             work, direct | SUBTEST_TRACE_ENV, proof / "filter-child-observer")
    assert f"1 passed; 0 failed; 0 ignored; 0 measured; {len(tests) - 1} filtered out;".encode() in out
    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [roots[0].encode("ascii")]
    expected = b"".join(b"GO2RUST_SUBTEST_PASS_V1\t" + name.hex().encode("ascii") + b"\n"
                        for name in FILTER_CHILD_NAMES)
    assert trace == expected
    return list(CHILDREN)


def replay(capture, work, evidence, archive, frozen, required, aliases, tests, rust, direct, profile, stock):
    proof = evidence / profile
    proof.mkdir(mode=0o700)
    crate, target = (work / f"{evidence.name}-{profile}-{part}" for part in ("frozen", "target"))
    assert not os.path.lexists(target)
    archive_project(crate, frozen)

    def stable():
        assert read_project(archive) == read_project(crate) == frozen

    flags = ["--release"] if profile == "release" else []
    stable()
    try:
        log, _ = capture.run(["cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                              "--message-format=json", *flags],
                             crate, rust | {"CARGO_TARGET_DIR": str(target)}, proof / "cargo")
    finally:
        stable()
    exe, dep, actual = linked_test(log, target, profile, crate, frozen, required,
                                   {Path(src): leaf for src, leaf in aliases.items()})
    capture.keep(proof / "rustc-dep-info.txt", dep)
    listed, err = capture.run([exe, "--list", "--format", "terse"], work, direct, proof / "list")
    assert not err and sorted(listed.decode().splitlines()) == [name + ": test" for name in tests]
    out, err = capture.run([exe, "--nocapture", "--test-threads", "1"], work, direct, proof / "runtime")
    assert not err and f"{len(tests)} passed; 0 failed; 0 ignored; 0 measured; 0 filtered out;".encode() in out
    assert sorted(x.decode() for x in re.findall(rb"(?m)^test (.+) \.\.\. ok$", out)) == tests
    completed_children = observe_filter_children(capture, exe, work, proof, direct, tests) if stock else []
    stable()
    write_json(proof / "receipt.json", {
        "exact_tests": tests, "status": 0, "dep_info_sha256": sha(dep),
        "observed_stock_filter_child_completions": completed_children,
        "actual_frozen_sources": {p.as_posix(): sha(frozen[p.parts]) for p in sorted(actual)},
    })


def qualify(capture, work, out, compiler, original, stock, go, rust, direct):
    out.mkdir(mode=0o700)
    roots, children = (ROOTS, CHILDREN) if stock else ({WITNESS_NAME: WITNESS_LINE}, ())
    inputs = {p: raw for p, raw in original.items() if p != "LICENSE" and (stock or not p.endswith("_test.go"))}
    if not stock:
        assert sha(WITNESS) == WITNESS_PIN
        inputs["direction_witness_test.go"] = WITNESS
        capture.keep(out / "authored-direction-witness.go", WITNESS)
    src, live = work / (out.name + "-source"), work / (out.name + "-live")
    src.mkdir(mode=0o700)
    for path, raw in inputs.items():
        (src / path).write_bytes(raw)
    native(capture, work, src, out, roots, children, go, direct)
    trace_option = ["--test-subtest-completion-trace"] if stock else []
    capture.run([compiler, "translate", "--source", src, "--package", ".", "--tests", "unit-examples",
                 "--append-profile", HEAP, *trace_option, "--postprocess", "none", "--out", live],
                work, go, out / "translate")
    frozen = read_project(live)
    assert len(frozen) <= 64 and sum(map(len, frozen.values())) <= 1024 * 1024
    archive = out / "generated"
    archive_project(archive, frozen)
    assert read_project(archive) == frozen
    write_json(out / "snapshot.json", {"/".join(p): sha(b) for p, b in sorted(frozen.items())})
    required, aliases, tests = source_chain(frozen, inputs, roots, stock)
    assert all(pin_input(src / path, sha(raw)) == raw for path, raw in inputs.items())
    shutil.rmtree(src)
    shutil.rmtree(live)
    assert not src.exists() and not live.exists()
    for profile in ("debug", "release"):
        replay(capture, work, out, archive, frozen, required, aliases, tests, rust, direct, profile, stock)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("compiler", type=Path)
    p.add_argument("checkout", type=Path)
    p.add_argument("evidence", type=Path)
    a = p.parse_args()
    compiler, checkout, out = a.compiler.absolute(), a.checkout.resolve(strict=True), a.evidence.absolute()
    assert compiler.is_file() and not compiler.is_symlink() and os.access(compiler, os.X_OK)
    assert out.parent.resolve(strict=True) == out.parent
    out.mkdir(mode=0o700)
    repo = HERE.parents[1]
    go = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOTELEMETRY": "off", "GOPROXY": "off", "GOSUMDB": "off", "CGO_ENABLED": "0",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOMAXPROCS": "1",
    }
    for name in ("GO111MODULE", "GODEBUG", "GOCOMPILEDEBUG", "GOCACHEPROG", "GIT_DIR", "GIT_WORK_TREE",
                 "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"):
        go.pop(name, None)
    with tempfile.TemporaryDirectory(prefix="rg-charm-higherorder-") as tmp:
        work = Path(tmp).resolve(strict=True)
        capture = Capture(work)

        def setup(argv, tag):
            return capture.run(argv, repo, go, out / tag)[0]

        assert setup(["go", "version"], "go-version") == b"go version go1.26.3 linux/amd64\n"
        original = from_upstream(capture, checkout, out, go)
        commit = setup(["git", "--no-replace-objects", "rev-parse", "HEAD"], "revision").decode().strip()
        tree = setup(["git", "--no-replace-objects", "rev-parse", "HEAD^{tree}"], "tree").decode().strip()
        assert not os.environ.get("GITHUB_SHA") or commit == os.environ["GITHUB_SHA"]
        with compiler.open("rb") as handle:
            binary_sha = hashlib.file_digest(handle, "sha256").hexdigest()
        write_json(out / "provenance.json", {
            "compiler_commit": commit, "compiler_tree": tree, "compiler_sha256": binary_sha,
            "upstream": REPO, "upstream_tree": TREE, "module_tree": MODULE_TREE, "pins": PINS,
            "stock_roots": ROOTS, "stock_filter_children": CHILDREN,
            "stock_filter_completion_runtime_sha256": TRACE_RUNTIME_SHA256,
            "authored_direction_witness_sha256": WITNESS_PIN, "go_heap_flag": GO_FLAG,
            "stock_test_foldr_calls_foldl": True, "fixed_cohort_credit": False,
        })
        bins, home, empty = (work / n for n in ("bin", "home", "empty"))
        for path in (bins, home, empty):
            path.mkdir(mode=0o700)
        sysbin = Path(setup(["rustc", "--print", "sysroot"], "rust-sysroot").decode().strip()).resolve() / "bin"
        for tool in ("cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ar", "ld"):
            path = sysbin / tool if tool in ("cargo", "rustc", "rustdoc") else shutil.which(tool)
            assert path is not None
            (bins / tool).symlink_to(Path(path).resolve(strict=True))
        rust = {"PATH": str(bins), "HOME": str(home), "CARGO_HOME": str(home / "cargo"), "LANG": "C",
                "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true", "CARGO_BUILD_JOBS": "1"}
        direct = {"PATH": str(empty), "HOME": str(home), "LANG": "C"}
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        for tool in ("cargo", "rustc"):
            v, _ = capture.run([tool, "--version"], work, rust, out / f"{tool}-version")
            assert v.split()[1] == b"1.93.1"
        qualify(capture, work, out / "stock-original", compiler, original, True, go, rust, direct)
        qualify(capture, work, out / "authored-direction", compiler, original, False, go, rust, direct)


if __name__ == "__main__":
    main()
