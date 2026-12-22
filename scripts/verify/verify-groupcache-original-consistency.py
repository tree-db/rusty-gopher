#!/usr/bin/env python3
"""Replay only original Groupcache TestConsistency, plus separate native and Rust window observers."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import stat
import sys
import tempfile

if sys.flags.optimize:
    raise SystemExit("Groupcache qualification requires assertions")

HERE = Path(__file__).resolve().parent
HELPER_PINS = {
    "verify-mds-original-value.py": "10d1bad5d57f49367f135a15769515482c74a0ddf3f94ab1f7c3f4c9899a888f",
    "verify-stock-slices-index.py": "74900a6e35245bd4eef89696f9d7ca8b315d030098752c072645c32bcff411f4",
    "verify-zero-channel.py": "e02091a053ea22dcf7922fa2a1c0881116ef28b016933bf929984e1f95533350",
    "verify-gbe-original-builtins.py": "7c40e8407cf0afe5203394c20428272dd3949fa76225282a338dd55b70eba88c",
}
for filename, digest in HELPER_PINS.items():
    assert hashlib.sha256((HERE / filename).read_bytes()).hexdigest() == digest, filename
shared = runpy.run_path(str(HERE / "verify-mds-original-value.py"))
run, read_project, archive_project, linked_test, regular_dep_info = (
    shared[key] for key in ("run", "read_project", "archive_project", "linked_test", "regular_dep_info")
)

COMMIT = "2c02b8208cf8c02a3e358cb1d9b60950647543fc"
TREE = "7c4a76f9e42be45699dac24e1d000726321687e8"
PACKAGE_TREE = "fec75ec0337a1f98339b7484ac5123671f49d374"
MODULE = "github.com/golang/groupcache"
PACKAGE = MODULE + "/consistenthash"
SOURCE, TEST = "consistenthash/consistenthash.go", "consistenthash/consistenthash_test.go"
SELECTED, OMITTED = "TestConsistency", "TestHashing"
PROFILE = "go1.26.3-linux-amd64-v1-heap-noinline"
GCFLAGS = "-d=variablemakethreshold=0 -l"
PINS = {
    "go.mod": ("e5c26dca02e44991ecf8e72a1ee067625ebb401c", 144, "4e019acbe58a7af43d2316b6f825797636072cb48c31ea6ff7aae7d75ad51a89"),
    "go.sum": ("bc2601b898b9018a341063a8e03c3686f6a39675", 528, "633867f52b9e309000a1800e5e6cec22a9d1244bfe3cc10c6e052d0b241716b6"),
    "LICENSE": ("37ec93a14fdcd0d6e525d97c0cfa6b314eaa98d8", 10273, "73ba74dfaa520b49a401b5d21459a8523a146f3b7518a833eea5efa85130bf68"),
    "consistenthash/consistenthash.go": ("da139094ff020b89e60520f734c6b99841abda08", 1837, "f63b94797aaccdcda10464ab4d839e44cbaa766b8056ca6457dbe6a55c400137"),
    "consistenthash/consistenthash_test.go": ("1a37fd7ff466c97f10deecfa8ed05e08c38f8fcc", 2516, "556aa108603ee466ad2f4306c9d3d9c5593a28202eef5e50c554d944c8b27fbd"),
}
ROOTS = {
    "TestHashing": 25,
    "TestConsistency": 68,
    "BenchmarkGet8": 89,
    "BenchmarkGet32": 90,
    "BenchmarkGet128": 91,
    "BenchmarkGet512": 92,
}
GO_NOTICES = {
    "LICENSE": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}

# These authored consumers are separate from both unchanged test roots. They
# observe the real original Go and translated Rust Add/Get, not replicas.
GO_OBSERVER = '''package main

import (
	"bytes"
	"fmt"
	"github.com/golang/groupcache/consistenthash"
)

func main() {
	for _, key := range []string{"", "abcdefg", "abcdefgh", "123456789012345", "1234567890123456", "12345678901234567890123", "123456789012345678901234", "éabcdef"} {
		phase := "add"
		var previous, previousWant []byte
		m := consistenthash.New(1, func(b []byte) uint32 {
			whole := b[:cap(b)]
			zero := true
			for _, x := range whole[len(b):] {
				zero = zero && x == 0
			}
			before := bytes.Equal(previous, previousWant)
			payload := fmt.Sprintf("%x", b)
			if len(b) != 0 {
				b[0] ^= 0x5a
			}
			if len(b) < cap(b) {
				whole[len(b)] ^= 0x5a
			}
			independent := before && bytes.Equal(previous, previousWant)
			previous, previousWant = whole, append([]byte(nil), whole...)
			fmt.Printf("%d %s %d %d %t %t %t %s\\n", len(key), phase, len(b), cap(b), b == nil, zero, independent, payload)
			return 1
		})
		m.Add(key)
		phase = "get1"
		first := m.Get(key)
		phase = "get2"
		second := m.Get(key)
		fmt.Printf("%d returns %t %t\\n", len(key), first == key, second == key)
	}
}
'''.encode("utf-8")
RUST_OBSERVER = '''use go2rust_output::go_slice::Slice;
use go2rust_output::go_string::Str;
use go2rust_output::p_f6572d13c58c6deb::{g_Map, g_New};
use std::cell::{Cell, RefCell};
use std::fmt::Write;

thread_local! {
    static CONTEXT: Cell<(usize, &'static str)> = const { Cell::new((0, "unset")) };
    static PREVIOUS: RefCell<Option<(Slice<u8>, Vec<u8>)>> = const { RefCell::new(None) };
}

fn observe(window: Slice<u8>) -> u32 {
    let (key_len, phase) = CONTEXT.with(Cell::get);
    let len = usize::try_from(window.len()).expect("nonnegative window length");
    let cap = usize::try_from(window.cap()).expect("nonnegative window capacity");
    assert!(len <= cap && cap <= 32);
    let complete = window.view(None, Some(cap), None);
    let zero_spare = (len..cap).all(|i| complete.get(i) == 0);
    let is_nil = window.is_nil();
    let mut payload = String::new();
    for i in 0..len {
        write!(payload, "{:02x}", window.get(i)).expect("format byte into String");
    }
    let old_matches = || PREVIOUS.with(|cell| {
        cell.borrow().as_ref().is_none_or(|(old, want)| old.to_vec().as_slice() == want.as_slice())
    });
    let before = old_matches();
    if len != 0 {
        window.set(0, window.get(0) ^ 0x5a);
    }
    if len < cap {
        complete.set(len, complete.get(len) ^ 0x5a);
    }
    let independent = before && old_matches();
    let keep = complete.to_vec();
    PREVIOUS.with(|cell| *cell.borrow_mut() = Some((complete, keep)));
    println!("{key_len} {phase} {len} {cap} {is_nil} {zero_spare} {independent} {payload}");
    1
}

fn main() {
    for key in ["", "abcdefg", "abcdefgh", "123456789012345", "1234567890123456",
                "12345678901234567890123", "123456789012345678901234", "éabcdef"] {
        PREVIOUS.with(|cell| *cell.borrow_mut() = None);
        let data = Str::new(key.as_bytes());
        let map = g_New(1, Some(observe));
        CONTEXT.with(|cell| cell.set((key.len(), "add")));
        g_Map::g_Add(map.clone(), Slice::literal(vec![data.clone()]));
        CONTEXT.with(|cell| cell.set((key.len(), "get1")));
        let first = g_Map::g_Get(map.clone(), data.clone());
        CONTEXT.with(|cell| cell.set((key.len(), "get2")));
        let second = g_Map::g_Get(map, data.clone());
        println!("{} returns {} {}", key.len(), first == data, second == data);
    }
}
'''.encode("utf-8")
WINDOWS = (
    ("", 8, 0), ("abcdefg", 8, 8), ("abcdefgh", 16, 8),
    ("123456789012345", 16, 16), ("1234567890123456", 24, 16),
    ("12345678901234567890123", 24, 24), ("123456789012345678901234", 32, 24),
    ("éabcdef", 16, 8),
)


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def put(root, name, raw):
    path = root / name
    path.parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    with path.open("xb") as stream:
        stream.write(raw)


def record(root, name, value):
    put(root, name, (json.dumps(value, indent=2, sort_keys=True) + "\n").encode("ascii"))


def git(root, env, *args):
    return run(["git", "--no-replace-objects", *args], root, env, timeout=12)[1]


def original_input(donor, go, evidence):
    assert git(donor, go, "rev-parse", "HEAD").strip() == COMMIT.encode()
    assert git(donor, go, "rev-parse", "HEAD^{tree}").strip() == TREE.encode()
    assert git(donor, go, "rev-parse", "HEAD:consistenthash").strip() == PACKAGE_TREE.encode()
    assert not git(donor, go, "ls-tree", "-z", "HEAD", "--", "default.pgo")
    assert git(donor, go, "ls-tree", "-r", "-z", "HEAD", "--", "consistenthash") == b"".join(
        f"100644 blob {PINS[p][0]}\t{p}\0".encode() for p in (SOURCE, TEST))
    result = {}
    for path, (oid, size, digest) in PINS.items():
        assert git(donor, go, "ls-tree", "-z", "HEAD", "--", path) == (
            f"100644 blob {oid}\t{path}\0".encode())
        assert git(donor, go, "cat-file", "-s", oid).strip() == str(size).encode()
        raw = git(donor, go, "cat-file", "blob", oid)
        assert len(raw) == size and sha(raw) == digest
        put(evidence / "original", path, raw)
        result[path] = raw
    return result


def verify_source_copy(source, original):
    assert {p: (source / p).read_bytes() for p in original} == original
    assert {p.name for p in (source / "consistenthash").iterdir()} == {
        "consistenthash.go", "consistenthash_test.go",
    }
    assert not (source / "default.pgo").exists()


def json_stream(raw):
    assert len(raw) <= 128 * 1024
    text, decoder, offset, rows = raw.decode("utf-8"), json.JSONDecoder(), 0, []
    while offset < len(text):
        if text[offset].isspace():
            offset += 1
            continue
        value, offset = decoder.raw_decode(text, offset)
        assert isinstance(value, dict)
        rows.append(value)
    return rows


def metadata(source, goroot, go, evidence):
    # -mod=readonly protects upstream module inputs; GOFLAGS stays empty for the translator.
    common = ["go", "list", "-mod=readonly", "-pgo=off", "-buildvcs=false"]
    direct_keys = ("ImportPath,Name,Dir,ForTest,Module,GoFiles,TestGoFiles,XTestGoFiles,Imports,"
                   "TestImports,XTestImports,CgoFiles,IgnoredGoFiles,Incomplete,Error,DepsErrors")
    _, direct, err = run([*common, "-json=" + direct_keys, "./consistenthash"],
                         source, go, proof=evidence / "go-package")
    assert not err
    [original] = json_stream(direct)
    assert original["ImportPath"] == PACKAGE and Path(original["Dir"]) == source / "consistenthash"
    graph_keys = ("ImportPath,Name,Dir,ForTest,Standard,Goroot,Module,GoFiles,Imports,CgoFiles,"
                  "Incomplete,Error,DepsErrors")
    _, raw, err = run([*common, "-deps", "-test", "-json=" + graph_keys, "./consistenthash"],
                      source, go, proof=evidence / "go-metadata")
    assert not err
    rows = json_stream(raw)
    observed = {r["ImportPath"]: r for r in rows}
    assert 0 < len(rows) == len(observed) <= 256
    variant, driver = f"{PACKAGE} [{PACKAGE}.test]", f"{PACKAGE}.test"
    owned = {PACKAGE, variant, driver}
    assert owned <= observed.keys()
    for name, row in observed.items():
        assert not any(row.get(k) for k in ("Incomplete", "Error", "DepsErrors"))
        if name in owned:
            assert not (row.get("Standard") or row.get("Goroot"))
            assert Path(row["Dir"]) == source / "consistenthash"
            module = row["Module"]
            assert module["Path"] == MODULE and module["Main"] and Path(module["Dir"]) == source
        else:
            assert row.get("Standard") and row.get("Goroot") and not row.get("Module"), name
            directory = Path(row["Dir"]).resolve(strict=True)
            assert directory.is_relative_to(goroot / "src"), name
    actual, test_variant, harness = (observed[n] for n in (PACKAGE, variant, driver))
    assert all(original[k] == actual[k] for k in ("Name", "Dir", "GoFiles", "Imports", "Module"))
    assert original["Name"] == test_variant["Name"] == "consistenthash" and harness["Name"] == "main"
    assert original["GoFiles"] == ["consistenthash.go"] and original["TestGoFiles"] == ["consistenthash_test.go"]
    assert sorted(original["Imports"]) == ["hash/crc32", "sort", "strconv"]
    assert sorted(original["TestImports"]) == ["fmt", "strconv", "testing"]
    assert not any(original.get(k) for k in ("CgoFiles", "IgnoredGoFiles", "XTestGoFiles", "XTestImports", "ForTest"))
    assert test_variant["ForTest"] == PACKAGE and test_variant["GoFiles"] == ["consistenthash.go", "consistenthash_test.go"]
    assert not test_variant.get("CgoFiles") and variant in harness["Imports"]
    assert (goroot / "src" / "hash" / "crc32").resolve() == Path(observed["hash/crc32"]["Dir"]).resolve()
    record(evidence, "native-graph.json", {
        "raw_metadata_sha256": sha(raw), "raw_original_package_sha256": sha(direct),
        "exact_module": MODULE, "own_package_rows": sorted(owned),
        "stock_dependency_count": len(rows) - 3, "external_module_count": 0,
        "production_imports": original["Imports"], "test_imports": original["TestImports"],
    })


def native_escape_facts(diagnostics, evidence):
    rows = {}
    for line in diagnostics.splitlines():
        hit = re.fullmatch(rb"([^:\r\n]*consistenthash\.go):(56|70):(\d+): (.+)", line)
        if not hit or not hit[4].startswith((b"([]byte)(", b"([]uint8)(")):
            continue
        rows.setdefault(int(hit[2]), set()).add((int(hit[3]), hit[4].decode("utf-8")))
    assert set(rows) == {56, 70}
    for facts in rows.values():
        assert len(facts) == 1 and next(iter(facts))[1].endswith(" escapes to heap"), facts
    record(evidence, "native-escape.json", {
        "go": SOURCE, "gcflags": GCFLAGS, "pgo": "off",
        "raw_diagnostics_sha256": sha(diagnostics),
        "sites": {line: sorted(facts) for line, facts in rows.items()},
    })


def native_original(source, work, go, direct, evidence):
    exe = work / "original-go.test"
    build = ["go", "test", "-c", "-p", "1", "-mod=readonly", "-buildvcs=false", "-trimpath",
             "-pgo=off", "-gcflags=all=" + GCFLAGS, "-gcflags=" + PACKAGE + "=" + GCFLAGS + " -m=1",
             "-o", exe, "./consistenthash"]
    _, _, diagnostic = run(build, source, go, timeout=135, proof=evidence / "go-build")
    native_escape_facts(diagnostic, evidence)
    assert exe.is_file() and not exe.is_symlink()
    _, listing, err = run([exe, "-test.list", "."], work, direct, proof=evidence / "go-list")
    assert not err and sorted(listing.decode("ascii").splitlines()) == sorted(ROOTS)
    rc, stdout, stderr = run([exe, "-test.run", "^" + SELECTED + "$", "-test.v",
                              "-test.count=1", "-test.parallel=1"], work, direct,
                             proof=evidence / "go-runtime")
    assert rc == 0 and not stderr
    assert re.findall(rb"(?m)^=== RUN   (\S+)$", stdout) == [SELECTED.encode()]
    assert re.findall(rb"(?m)^--- PASS: (\S+) \(", stdout) == [SELECTED.encode()]
    assert stdout.splitlines()[-1:] == [b"PASS"]
    exe.unlink()


def expected_observation():
    lines = []
    for key, concat_cap, plain_cap in WINDOWS:
        this = key.encode("utf-8")
        for phase, raw, capacity in (("add", b"0" + this, concat_cap),
                                     ("get1", this, plain_cap), ("get2", this, plain_cap)):
            lines.append(f"{len(this)} {phase} {len(raw)} {capacity} false true true {raw.hex()}\n")
        lines.append(f"{len(this)} returns true true\n")
    return "".join(lines).encode("ascii")


def native_observer(original, work, go, direct, evidence):
    # The two Go originals and module inputs stay byte-exact in this second
    # private copy. The sibling caller is not in the selected original graph.
    source = work / "observer-source"
    for path, raw in original.items():
        put(source, path, raw)
    put(source, "heap_observer/main.go", GO_OBSERVER)
    put(evidence, "authored-native-observer.go.source", GO_OBSERVER)
    exe = work / "native-observer"
    run(["go", "build", "-p", "1", "-mod=readonly", "-buildvcs=false", "-trimpath", "-pgo=off",
         "-gcflags=all=" + GCFLAGS, "-o", exe, "./heap_observer"],
        source, go, timeout=90, proof=evidence / "native-observer-build")
    assert exe.is_file() and not exe.is_symlink()
    rc, stdout, stderr = run([exe], work, direct, proof=evidence / "native-observer-runtime")
    assert rc == 0 and not stderr and stdout == expected_observation()
    verify_source_copy(source, original)
    exe.unlink()
    shutil.rmtree(source)
    record(evidence, "native-observer.json", {
        "scope": "native Go side of the separately authored capacity comparison; no original test credit",
        "authored_source_sha256": sha(GO_OBSERVER), "observations_sha256": sha(stdout),
        "cases": len(WINDOWS), "callbacks_each": 3,
        "checks": ["nil", "length", "capacity", "bytes", "zero_spare", "retained_previous_copy"],
    })
    return rc, stdout, stderr


def project_chain(frozen, notices):
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    heap = json.loads(frozen[("go2rust-byte-window-field-heap.json",)])
    assert manifest["schema"] == "go2rust-manifest/v1" and not manifest.get("test_only_packages")
    assert (selection["schema"], selection["mode"], selection["package"]) == (
        "go2rust-test-selection/v1", "unit-examples", PACKAGE)
    assert [(x["name"], x["line"], x["kind"], x["go"], x["package"], x["selected"])
            for x in selection["roots"]] == [
        (name, line, "unit" if name.startswith("Test") else "benchmark", TEST, PACKAGE, name == SELECTED)
        for name, line in ROOTS.items()]
    assert heap["profile"] == PROFILE
    assert [(x["go"], x["line"], x["column"], x["kind"]) for x in heap["sites"]] == [
        (SOURCE, 56, 23, "concat"), (SOURCE, 70, 21, "plain")]
    assert {k: frozen[(k + "-Go",)] for k in notices} == notices
    assert frozen[("Cargo.toml",)] == (b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\n'
                                      b'edition = "2021"\npublish = false\n')
    assert frozen[("Cargo.lock",)]
    assert len(manifest["files"]) == 2 and {r["go"] for r in manifest["files"]} == {SOURCE, TEST}
    group_id = "p_" + sha(PACKAGE.encode())[:16]
    entry, group = Path("src/lib.rs"), Path("src/groups", group_id, "mod.rs")
    assert frozen[entry.parts].splitlines().count(
        f'#[path="groups/{group_id}/mod.rs"] pub mod {group_id};'.encode()) == 1
    chain, aliases = [entry, group], {}
    for row in manifest["files"]:
        src = row["go"]
        physical = Path("src/ported", src.removesuffix(".go") + ".rs")
        is_test = src == TEST
        role = "test" if is_test else "production"
        assert (row["package"], row["role"], row["sha256"], row["rust"]) == (
            PACKAGE, role, PINS[src][2], physical.as_posix())
        leaf = "f_" + sha(src.encode())[:16]
        via_group = "../../" + physical.relative_to("src").as_posix()
        gate = "#[cfg(test)] " if is_test else ""
        edge = f'{gate}#[path="{via_group}"] mod {leaf};'.encode()
        assert frozen[group.parts].splitlines().count(edge) == 1
        aliases[(group.parent / via_group).as_posix()] = physical
        code = frozen[physical.parts]
        if is_test:
            assert code.count(b"#[test]") == 1
            assert re.findall(rb"(?m)^#\[test\]\nfn (g_Test\w+)\(\) \{", code) == [b"g_TestConsistency"]
            assert b"g_TestHashing" not in code
            test_name = f"{group_id}::{leaf}::g_{SELECTED}"
        else:
            assert code.count(b"crate::go_slice::stored_string_bytes(") == 2
            assert code.count(b"crate::go_std::checksum_ieee as fn(") == 1
            assert code.count(b".sort_ordered()") == 1
        chain.append(physical)
    adapters = json.loads(frozen[("go2rust-stdlib-adapters.json",)])["provided"]
    assert "sort.Ints (in-place ordinary builtin []int)" in adapters
    for leaf in ("go_ptr", "go_map", "go_slice", "go_string", "go_std"):
        path = Path(f"src/{leaf}.rs")
        assert frozen.get(path.parts), path
        chain.append(path)
    assert len(aliases) == 2
    return chain, aliases, test_name


def rust_original(work, evidence, archive, frozen, chain, aliases, name, profile, rust, direct):
    crate, target = work / f"crate-{profile}", work / f"target-{profile}"
    assert not os.path.lexists(target)
    archive_project(crate, frozen)

    def stable():
        assert read_project(archive) == frozen == read_project(crate)

    stable()
    flags = ["--release"] if profile == "release" else []
    try:
        _, log, _ = run(["cargo", "test", "--no-run", "--lib", "--locked", "--offline",
                         "--message-format=json", *flags], crate, rust | {"CARGO_TARGET_DIR": str(target)},
                        timeout=85, proof=evidence / f"rust-{profile}-build")
    finally:
        stable()
    exe, dep = linked_test(log, target, crate, profile, chain, aliases, frozen)
    put(evidence, f"rust-{profile}.rustc-dep-info", dep)
    _, inventory, err = run([exe, "--list", "--format", "terse"], work, direct,
                            proof=evidence / f"rust-{profile}-list")
    assert not err and inventory == f"{name}: test\n".encode()
    rc, stdout, stderr = run([exe, "--exact", name, "--nocapture", "--test-threads", "1"],
                             work, direct, proof=evidence / f"rust-{profile}-runtime")
    assert rc == 0 and not stderr
    assert b"1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out" in stdout
    assert re.findall(rb"(?m)^test (.+) \.\.\. ok$", stdout) == [name.encode()]
    stable()
    record(evidence, f"rust-{profile}-receipt.json", {
        "selected_original": SELECTED, "test_binary_selected": name, "exit_status": rc,
        "dependency_receipt_sha256": sha(dep), "archive_matches_compiled_clone": True,
        "source_chain": {path.as_posix(): sha(frozen[path.parts]) for path in chain},
    })


def link_words(raw, target):
    escape = str(target).replace("\\", "\\\\").replace(" ", "\\ ")
    rule = escape + ": "
    [words] = [line[len(rule):] for line in raw.decode("utf-8").splitlines() if line.startswith(rule)]
    values, end = [], 0
    for match in re.finditer(r"(?:\\[ \\]|[^\\\s])+", words):
        gap = words[end:match.start()]
        assert not gap.strip(" \t") and (end == 0 or gap)
        end = match.end()
        values.append(re.sub(r"\\([ \\])", r"\1", match.group()))
    assert values and not words[end:].strip(" \t")
    return values


def file_hash(path):
    meta = path.lstat()
    assert stat.S_ISREG(meta.st_mode) and path.resolve(strict=True) == path
    assert 0 < meta.st_size <= 16 * 1024 * 1024
    with path.open("rb") as data:
        return hashlib.file_digest(data, "sha256").hexdigest()


def frozen_library(log, target, crate, profile, frozen, chain, aliases):
    rows = [json.loads(line) for line in log.splitlines() if line]
    assert [r["success"] for r in rows if r["reason"] == "build-finished"] == [True]
    [item] = [r for r in rows if r["reason"] == "compiler-artifact" and r["target"]["kind"] == ["lib"]]
    assert not item["fresh"] and not item["profile"]["test"]
    assert Path(item["manifest_path"]) == crate / "Cargo.toml"
    assert Path(item["target"]["src_path"]) == crate / chain[0]
    mode = target / profile
    [listed] = [Path(p) for p in item["filenames"] if p.endswith(".rlib")]
    [rlib] = sorted((mode / "deps").glob("libgo2rust_output-*.rlib"))
    assert re.fullmatch(r"libgo2rust_output-[0-9a-f]+\.rlib", rlib.name)
    assert listed == rlib or listed == mode / "libgo2rust_output.rlib"
    library_sha = file_hash(rlib)
    assert file_hash(listed) == library_sha
    dep = regular_dep_info(rlib.with_name(rlib.stem.removeprefix("lib") + ".d"))

    # A normal (non-test) library includes the original production module, not
    # the cfg(test) original test leaf. Admit only the frozen Rust source names
    # or the one previously verified production #[path] spelling.
    test_leaf = Path("src/ported", TEST.removesuffix(".go") + ".rs")
    production_leaf = Path("src/ported", SOURCE.removesuffix(".go") + ".rs")
    active = {k: v for k, v in aliases.items() if v == production_leaf}
    assert len(active) == 1 and test_leaf in chain
    spellings = {"/".join(parts): Path(*parts) for parts in frozen
                 if parts[0] == "src" and parts[-1].endswith(".rs")}
    assert not (spellings.keys() & active.keys())
    spellings.update(active)
    inputs = set()
    for word in link_words(dep, rlib):
        relative = word.removeprefix(crate.as_posix() + "/")
        assert relative in spellings, word
        inputs.add(spellings[relative])
    assert set(chain) - {test_leaf} <= inputs and test_leaf not in inputs
    return rlib, library_sha, dep


def rust_observer(work, evidence, archive, frozen, chain, aliases, profile, rust, direct, native):
    crate, target = work / f"observer-library-{profile}", work / f"observer-target-{profile}"
    assert not os.path.lexists(target)
    archive_project(crate, frozen)

    def stable():
        assert read_project(archive) == frozen == read_project(crate)

    stable()
    flags = ["--release"] if profile == "release" else []
    try:
        _, log, _ = run(["cargo", "build", "--lib", "--locked", "--offline",
                         "--message-format=json", *flags], crate, rust | {"CARGO_TARGET_DIR": str(target)},
                        timeout=85, proof=evidence / f"rust-observer-{profile}-library")
    finally:
        stable()
    library, library_sha, lib_dep = frozen_library(log, target, crate, profile, frozen, chain, aliases)
    put(evidence, f"rust-observer-{profile}-library.rustc-dep-info", lib_dep)

    # Compile a distinct authored program with this explicit --extern, not a
    # modified generated leaf or a reimplementation of Groupcache.
    host = work / f"observer-host-{profile}"
    put(host, "observer.rs", RUST_OBSERVER)
    src, exe, own_dep = host / "observer.rs", host / "observer", host / "observer.d"
    opt = "3" if profile == "release" else "0"
    argv = ["rustc", "--edition=2021", "--crate-name=rg_groupcache_observer", "-C", "opt-level=" + opt,
            "--extern", f"go2rust_output={library}", "-L", f"dependency={library.parent}",
            "--emit=link,dep-info=" + str(own_dep), "-o", exe, src]
    record(evidence, f"rust-observer-{profile}-link.json", {
        "scope": "authored observer explicitly linked to byte-identical generated Groupcache",
        "command": [str(arg) for arg in argv], "linked_rlib_sha256": library_sha,
        "authored_source_sha256": sha(RUST_OBSERVER), "rustc_library_dep_info_sha256": sha(lib_dep),
        "production_leaf_sha256": sha(frozen[Path("src/ported/consistenthash/consistenthash.rs").parts]),
    })
    run(argv, host, rust, timeout=65, proof=evidence / f"rust-observer-{profile}-build")
    dep = regular_dep_info(own_dep)
    assert link_words(dep, exe) in ([str(src)], [src.name])
    put(evidence, f"rust-observer-{profile}.rustc-dep-info", dep)
    assert exe.is_file() and not exe.is_symlink()
    status, stdout, stderr = run([exe], host, direct, proof=evidence / f"rust-observer-{profile}-runtime")
    assert (status, stdout, stderr) == native
    assert sha(src.read_bytes()) == sha(RUST_OBSERVER) and file_hash(library) == library_sha
    stable()
    record(evidence, f"rust-observer-{profile}-receipt.json", {
        "scope": "authored direct Rust observer (not an original Groupcache root)",
        "exit_status": status, "raw_stdout_sha256": sha(stdout), "raw_stderr_sha256": sha(stderr),
        "both_streams_and_status_equal_native": True,
        "rustc_authored_dep_info_sha256": sha(dep), "linked_rlib_sha256": library_sha,
        "retained_previous_windows_checked": True,
    })


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("compiler", type=Path)
    arg.add_argument("donor", type=Path)
    arg.add_argument("evidence", type=Path)
    args = arg.parse_args()
    compiler, donor, out = args.compiler.absolute(), args.donor.resolve(strict=True), args.evidence.absolute()
    assert compiler.is_file() and not compiler.is_symlink() and os.access(compiler, os.X_OK)
    out.mkdir(mode=0o700)
    repo = HERE.parents[1]
    go = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOEXPERIMENT": "",
        "GOPROXY": "off", "GOSUMDB": "off", "GOPRIVATE": "", "GONOPROXY": "", "GONOSUMDB": "",
        "GOVCS": "*:off", "GOTELEMETRY": "off", "CGO_ENABLED": "0", "GIT_NO_LAZY_FETCH": "1",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOMAXPROCS": "1",
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "GOCACHEPROG", "GIT_DIR", "GIT_WORK_TREE",
                "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"):
        go.pop(key, None)
    assert run(["go", "version"], repo, go, proof=out / "go-version")[1] == b"go version go1.26.3 linux/amd64\n"
    goroot = Path(run(["go", "env", "GOROOT"], repo, go)[1].decode().strip()).resolve(strict=True)
    notices = {p: (goroot / p).read_bytes() for p in GO_NOTICES}
    assert {p: sha(raw) for p, raw in notices.items()} == GO_NOTICES
    head = git(repo, go, "rev-parse", "HEAD").decode().strip()
    tree = git(repo, go, "rev-parse", "HEAD^{tree}").decode().strip()
    assert not os.environ.get("GITHUB_SHA") or head == os.environ["GITHUB_SHA"]
    record(out, "provenance.json", {
        "compiler_commit": head, "compiler_tree": tree, "compiler_sha256": sha(compiler.read_bytes()),
        "upstream_commit": COMMIT, "upstream_tree": TREE, "upstream_package_tree": PACKAGE_TREE,
        "upstream_pins": PINS, "helpers_sha256": HELPER_PINS, "go_supplied_notices": GO_NOTICES,
        "native_profile": PROFILE, "native_pgo": "off", "native_gcflags": GCFLAGS,
        "selected_original_root": SELECTED, "untested_original_unit": OMITTED,
        "separate_authored_native_observer_sha256": sha(GO_OBSERVER),
        "separate_authored_rust_observer_sha256": sha(RUST_OBSERVER),
        "excluded_original_benchmarks": [n for n in ROOTS if n.startswith("Benchmark")],
        "run_id": os.environ.get("GITHUB_RUN_ID"), "run_attempt": os.environ.get("GITHUB_RUN_ATTEMPT"),
    })
    original = original_input(donor, go, out)
    sysbin = Path(run(["rustc", "--print", "sysroot"], repo, go)[1].decode().strip()) / "bin"
    assert run([sysbin / "rustc", "--version"], repo, go, proof=out / "rust-version")[1].split()[1] == b"1.93.1"
    with tempfile.TemporaryDirectory(prefix="rg-original-groupcache-") as name:
        work = Path(name).resolve(strict=True)
        tools, empty, home, mods = [work / item for item in ("tools", "empty", "home", "gomodcache")]
        for directory in (tools, empty, home, mods):
            directory.mkdir()
        # Reuse the existing Core Go build cache, but never a module cache or network source.
        go["GOMODCACHE"] = str(mods)
        for name in ("cargo", "rustc", "rustdoc"):
            (tools / name).symlink_to((sysbin / name).resolve(strict=True))
        for name in ("cc", "gcc", "as", "ar", "ld"):
            path = shutil.which(name)
            assert path is not None
            (tools / name).symlink_to(Path(path).resolve(strict=True))
        rust = {"PATH": str(tools), "HOME": str(home), "LANG": "C", "CARGO_HOME": str(home / "cargo"),
                "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_NET_OFFLINE": "true"}
        direct = rust | {"PATH": str(empty)}
        assert not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=direct["PATH"])
        assert run(["cargo", "--version"], work, rust, proof=out / "cargo-version")[1].split()[1] == b"1.93.1"
        source, generated = work / "upstream", work / "live-generated"
        for path, raw in original.items():
            put(source, path, raw)
        verify_source_copy(source, original)
        metadata(source, goroot, go, out)
        native_original(source, work, go, direct, out)
        observer_native = native_observer(original, work, go, direct, out)
        put(out, "authored-rust-observer.rs.source", RUST_OBSERVER)
        run([compiler, "translate", "--source", source, "--package", "./consistenthash",
             "--tests", "unit-examples", "--omit-unit-root", OMITTED, "--append-profile", PROFILE,
             "--rust-layout", "legacy", "--postprocess", "none", "--out", generated],
            work, go, timeout=95, proof=out / "translate")
        frozen = read_project(generated)
        archive = out / "generated"
        archive_project(archive, frozen)
        assert read_project(archive) == frozen
        record(out, "generated.sha256.json", {"/".join(path): sha(raw) for path, raw in frozen.items()})
        chain, aliases, selected = project_chain(frozen, notices)
        verify_source_copy(source, original)
        shutil.rmtree(source)
        shutil.rmtree(generated)
        assert not source.exists() and not generated.exists()
        for profile in ("debug", "release"):
            rust_original(work, out, archive, frozen, chain, aliases, selected, profile, rust, direct)
        for profile in ("debug", "release"):
            rust_observer(work, out, archive, frozen, chain, aliases, profile, rust, direct, observer_native)
    print("PASS: original Groupcache TestConsistency (one of two units) and separate Go/Rust window observers")


if __name__ == "__main__":
    main()
