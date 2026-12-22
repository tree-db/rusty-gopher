#!/usr/bin/env python3
"""Compare one unchanged io.ReadAtLeast Example and an independent bounded cursor witness."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil

BASE = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-io-string-reader-seek.py")))
require, run, sha, module, capture = (BASE[k] for k in ("require", "run", "sha", "module", "capture"))
read_project, archive_project, rust_env, go_selected, exact_linked_test = (
    BASE[k] for k in ("read_project", "archive_project", "rust_env", "go_selected", "exact_linked_test"))
PINS = BASE["PINS"]
NOTICE = BASE["SHARED"]["LICENSE_SHA256"]
FILE = "example_test.go"
FEATURE = "io.ReadAtLeast (typed Reader, byte slice and signed minimum)"
STOCK_ROOT = "ExampleReadAtLeast"
STOCK_CAPTURE = b"some io.Reader\nerror: short buffer\nerror: unexpected EOF"
CONTROL_ROOT = "Example_readAtLeastCursor"
CONTROL_CAPTURE = ("threshold 4 abé true\nshort 0 true\npartial 2 cd true\n"
                   "eof 0 true\nempty 0 true 0 true\naccumulated 5 abcde true 2 3").encode()
CONTROL = r"""package bounded_test

import (
	"fmt"
	"io"
	"strings"
)

type readAtLeastChunks struct {
	calls  int
	window int
}

func (r *readAtLeastChunks) Read(dst []byte) (int, error) {
	window := len(dst)
	r.window = window
	r.calls++
	count := r.calls
	if count == 1 {
		n := copy(dst, []byte{'a', 'b'})
		return n, nil
	}
	if count == 2 {
		n := copy(dst, []byte{'c', 'd', 'e'})
		return n, nil
	}
	return 0, io.EOF
}

func Example_readAtLeastCursor() {
	r := strings.NewReader("abécd")
	dst := make([]byte, 4)
	n, err := io.ReadAtLeast(r, dst, 2)
	text := string(dst)
	ok := err == nil
	fmt.Println("threshold", n, text, ok)

	s, short := io.ReadAtLeast(r, make([]byte, 1), 2)
	isShort := short == io.ErrShortBuffer
	fmt.Println("short", s, isShort)

	tail := make([]byte, 4)
	m, partial := io.ReadAtLeast(r, tail, 3)
	last := string(tail[:m])
	isPartial := partial == io.ErrUnexpectedEOF
	fmt.Println("partial", m, last, isPartial)

	e, end := io.ReadAtLeast(r, make([]byte, 1), 1)
	isEnd := end == io.EOF
	fmt.Println("eof", e, isEnd)

	var untouched io.Reader
	z, zero := io.ReadAtLeast(untouched, nil, 0)
	x, negative := io.ReadAtLeast(untouched, nil, -1)
	zOK := zero == nil
	xOK := negative == nil
	fmt.Println("empty", z, zOK, x, xOK)

	// The first positive read is below the threshold. A second positive
	// read must land in the remaining window, without a third call.
	chunks := &readAtLeastChunks{}
	joined := make([]byte, 5)
	count, joinErr := io.ReadAtLeast(chunks, joined, 4)
	combined := string(joined)
	joinOK := joinErr == nil
	calls := chunks.calls
	window := chunks.window
	fmt.Println("accumulated", count, combined, joinOK, calls, window)

	// Output:
	// threshold 4 abé true
	// short 0 true
	// partial 2 cd true
	// eof 0 true
	// empty 0 true 0 true
	// accumulated 5 abcde true 2 3
}
""".encode()


def write_json(path, obj):
    path.write_text(json.dumps(obj, indent=2, sort_keys=True) + "\n", encoding="ascii")


def prove_chain(frozen, module_name, pkg, root, source):
    require(frozen[("Cargo.toml",)] ==
            b'[package]\nname = "go2rust-output"\nversion = "0.0.0"\nedition = "2021"\npublish = false\n',
            "expected one dependency-free legacy test crate")
    require(("src", "main.rs") not in frozen, "unexpected main target in selected Example")
    external = f"{module_name}_test [{module_name}.test]"
    mapped = Path("src/ported/example_test.rs")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    by_go = {r["go"]: r for r in manifest["files"]}
    require(len(manifest["files"]) == 2 and set(by_go) == {"doc.go", FILE} and
            manifest.get("test_only_packages", []) == [external], "wrong selected Go input/unit package ledger")
    require(by_go[FILE] ==
            {"go": FILE, "package": external, "role": "test", "rust": mapped.as_posix(), "sha256": sha(source)},
            "wrong frozen physical original/test correspondence")
    require(by_go["doc.go"] ==
            {"go": "doc.go", "package": module_name, "role": "production", "rust": "src/ported/doc.rs",
             "sha256": sha(f"package {pkg}\n".encode())},
            "unexpected private test package scaffold")
    entry = Path("src/lib.rs")
    capture_source = Path("src/go_example.rs")
    runtime = Path("src/go_io.rs")
    entry_lines = frozen[entry.parts].splitlines()
    aliases = {}
    for name, owner in (("doc.go", module_name), (FILE, external)):
        group_name = "p_" + sha(owner.encode())[:16]
        leaf_name = "f_" + sha(name.encode())[:16]
        group = Path("src/groups", group_name, "mod.rs")
        leaf = Path("src/ported", name.removesuffix(".go") + ".rs")
        gate = "#[cfg(test)] " if name == FILE else ""
        wanted_entry = f'{gate}#[path="groups/{group_name}/mod.rs"] pub mod {group_name};'.encode()
        require(entry_lines.count(wanted_entry) == 1, "unqualified active group")
        relative = leaf.relative_to("src")
        declaration = f'{gate}#[path="../../{relative}"] mod {leaf_name};\n'.encode()
        if name == FILE and root == CONTROL_ROOT:
            # The boxed local Reader is called through its actual package
            # re-export. Authenticate this one generated record, not an
            # arbitrary group item or a hand-inserted Rust implementation.
            declaration += f'#[cfg(test)] pub use {leaf_name}::{{g_readAtLeastChunks}};\n'.encode()
        require(frozen[group.parts] == declaration, "group does not open the exact mapped input")
        aliases[f"{group.parent.as_posix()}/../../{relative}"] = leaf.parts
        if name == FILE:
            wanted_group, qualified = group, f"{group_name}::{leaf_name}::g_{root}"
        else:
            require(frozen[leaf.parts] == b"// Generated by go2rust. Do not edit.\n", "scaffold is not inert")
    require(entry_lines.count(b"#[cfg(test)] mod go_example;") == 1 and
            entry_lines.count(b"pub mod go_io;") == 1, "missing actual capture/Reader runtime")
    body = frozen[mapped.parts]
    header = b"// Generated by go2rust. Do not edit.\n"
    selected_test = f"#[test]\nfn g_{root}() {{\n".encode()
    if root == CONTROL_ROOT:
        bridge = (f"crate::go_io::Reader::from_fn(move |_g_io_buf| "
                  f"crate::{wanted_group.parent.name}::g_readAtLeastChunks::g_Read(").encode()
        require(body.startswith(header) and body.count(b"pub struct g_readAtLeastChunks {\n") == 1
                and body.count(f"impl crate::{wanted_group.parent.name}::g_readAtLeastChunks {{\n".encode()) == 1
                and body.count(bridge) == 1 and body.count(b"#[test]\n") == 1
                and body.count(selected_test) == 1,
                "mapped control does not own the exact local Reader and selected test")
    else:
        require(body.startswith(header + selected_test), "mapped leaf lacks the exact selected Rust test entry")
    return (entry, wanted_group, mapped, capture_source, runtime, Path("src/go_slice.rs"),
            Path("src/go_string.rs")), qualified, aliases, body


def replay(label, pkg, root, source, expectation, cli, go, rust, runner, work, proof):
    evidence = proof / label
    evidence.mkdir()
    (evidence / "example_test.go.source").write_bytes(source)
    suffix = f"stock-read-at-least-{label}"
    incoming = module(work / (label + "-input"), suffix, pkg)
    (incoming / FILE).write_bytes(source)
    go_selected(incoming, go, work, evidence, "go-selected", ".", root, "go-selected")
    out = work / (label + "-rust")
    capture([cli, "translate", "--source", incoming, "--package", ".", "--out", out,
             "--tests", "examples", "--example-root", root, "--rust-layout", "legacy", "--postprocess", "none"],
            incoming, go, evidence, "translate")
    frozen = read_project(out)
    snapshot = evidence / "generated"
    archive_project(snapshot, frozen)
    require(read_project(snapshot) == frozen, "archived workspace differs from emitted bytes")
    write_json(evidence / "generated.json", [
        {"path": "/".join(k), "bytes": len(raw), "sha256": sha(raw)} for k, raw in sorted(frozen.items())
    ])
    chain, name, aliases, body = prove_chain(frozen, f"example.invalid/{suffix}", pkg, root, source)
    write_json(evidence / "physical.json", {"root": name,
               "chain": {p.as_posix(): sha(frozen[p.parts]) for p in chain}})
    records = json.loads(frozen[("go2rust-test-selection.json",)])["roots"]
    require([(r["kind"], r["name"], r["go"]) for r in records if r["selected"]]
            == [("example", root, FILE)], "selection did not retain exactly the requested Go root")
    markers = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", body)
    require(len(markers) == 1 and
            bytes(int(x) for x in markers[0].split(b",") if x.strip()) == expectation,
            "actual compiled capture differs from the Go Example expectation")
    provided = json.loads(frozen[("go2rust-stdlib-adapters.json",)])["provided"]
    rt = frozen[("src", "go_io.rs")]
    require(FEATURE in provided and body.count(b"crate::go_io::read_at_least(") == (3 if label == "stock" else 7)
            and b"if buf.len() < min {" in rt and b"while n < min && err.is_none()" in rt
            and (label != "control" or (b"crate::go_io::short_buffer()" in body and
                                       b"crate::go_io::Reader::from_fn(" in body)),
            "wrong typed Reader/threshold/sentinel adapter path")
    require((incoming / FILE).read_bytes() == source, "Go input bytes changed")
    shutil.rmtree(incoming)
    shutil.rmtree(out)
    require(not incoming.exists() and not out.exists(), "original Go input or live translation remains")

    profiles = {}
    for profile in ("debug", "release"):
        tag = f"{label}-{profile}"
        clone = work / (tag + "-sealed-crate")
        target = work / (tag + "-target")
        require(not target.exists() and not target.is_symlink(), "expected fresh disjoint Cargo target")
        archive_project(clone, frozen)
        require(read_project(clone) == read_project(snapshot) == frozen, "compile input differs from retained bytes")
        flags = ["--release"] if profile == "release" else []
        try:
            log = capture([work / "tools" / "cargo", "test", "--no-run", "--lib", "--offline", "--locked",
                           "--message-format=json", *flags], clone, rust | {"CARGO_TARGET_DIR": str(target)},
                          evidence, profile + "-compile")
            binary, dep = exact_linked_test(log, target, profile, clone, frozen, chain, aliases)
            (evidence / f"{profile}.rustc-dep-info").write_bytes(dep)
            listing = capture([binary, "--list", "--format", "terse"], work / "run", runner, evidence,
                              profile + "-listing", direct=True).decode().splitlines()
            listed = [x for x in listing if x.endswith((": test", ": benchmark"))]
            require(listed == [name + ": test"] and
                    [x for x in listing if x and x not in listed] in ([], ["1 test, 0 benchmarks"]),
                    "did not physically link exactly the selected test, no benchmarks")
            result = capture([binary, "--exact", name, "--test-threads", "1", "--nocapture"],
                             work / "run", runner, evidence, profile + "-direct", direct=True)
            require(re.findall(rb"(?m)^test (.+) \.\.\. ok$", result) == [name.encode()] and
                    b"1 passed; 0 failed" in result, "exact selected Rust Example did not check its capture")
        finally:
            require(read_project(clone) == read_project(snapshot) == frozen, "frozen source bytes changed")
        profiles[profile] = {"root": name, "status": 0, "stderr_bytes": 0, "dep_info_sha256": sha(dep)}
    return {"original": label == "stock", "root": root, "source_sha256": sha(source),
            "captured_utf8": expectation.decode(), "rust": profiles}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_evidence", type=Path)
    parser.add_argument("fresh_scratch", type=Path)
    args = parser.parse_args()
    cli = args.compiler.resolve(strict=True)
    dest, work = args.fresh_evidence.absolute(), args.fresh_scratch.absolute()
    require(dest != work and dest.parent == work.parent, "proof and scratch must be disjoint siblings")
    dest.mkdir(mode=0o700)
    work.mkdir(mode=0o700)
    dest, work = dest.resolve(strict=True), work.resolve(strict=True)
    for subdir in ("run", "tmp", "tools", "cargo-home", "empty-path"):
        (work / subdir).mkdir(mode=0o700)
    clean = os.environ | {
        "GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOEXPERIMENT": "", "GOTELEMETRY": "off",
        "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off", "GOTOOLCHAIN": "local", "CGO_ENABLED": "0",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "GOTMPDIR": str(work / "tmp"),
    }
    for name in ("GOCACHEPROG", "GOCOMPILEDEBUG"):
        clean.pop(name, None)
    versions = {k: run([k, arg], work, clean).stdout.decode().strip()
                for k, arg in (("go", "version"), ("rustc", "--version"))}
    require(versions["go"] == "go version go1.26.3 linux/amd64" and
            versions["rustc"].startswith("rustc 1.93.1 "), "unexpected Go/Rust versions")
    rust, runner = rust_env(work, clean)
    versions["cargo"] = run([work / "tools" / "cargo", "--version"], work, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unexpected Cargo version")
    goroot = Path(run(["go", "env", "GOROOT"], work, clean).stdout.decode().strip())
    stock = {name: (goroot / "src" / name).read_bytes() for name in PINS}
    require({name: sha(data) for name, data in stock.items()} == PINS, "pinned original or stock implementation changed")
    original = stock["io/example_test.go"]
    require(len(original) == 5668 and hashlib.sha1(b"blob 5668\0" + original).hexdigest() == BASE["STOCK_BLOB"],
            "not the exact entire Go 1.26.3 io/example_test.go")
    notice = (goroot / "LICENSE").read_bytes()
    require(sha(notice) == NOTICE, "Go BSD notice changed")
    (dest / "LICENSE-Go-Website").write_bytes(notice)
    compiler_sha = sha(cli.read_bytes())
    go_selected(work, clean, work, dest, "go-stock-canonical", "io", STOCK_ROOT, "go-stock-canonical")
    stock_result = replay("stock", "io", STOCK_ROOT, original, STOCK_CAPTURE, cli, clean, rust, runner, work, dest)
    control = replay("control", "bounded", CONTROL_ROOT, CONTROL, CONTROL_CAPTURE, cli, clean, rust, runner, work, dest)
    require(sha(cli.read_bytes()) == compiler_sha, "compiler changed during scope")
    receipt = {"versions": versions, "compiler_sha256": compiler_sha, "stock_source_pins": PINS,
               "go_build_flags": "stock Go defaults; no append capacity claim", "scope": "one unchanged stock Example",
               "original": stock_result, "separate_authored_control": control}
    write_json(dest / "receipt.json", receipt)
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
