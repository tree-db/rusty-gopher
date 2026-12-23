#!/usr/bin/env python3
"""Replay the separate authored #715 three-buffer composition, not the stock Grow root."""

import argparse
import json
import os
from pathlib import Path
import re
import runpy
import shutil

STOCK = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-bytes-buffer-grow.py")))
require, run, sha, module, bounded_read = (STOCK[k] for k in
    ("require", "run", "sha", "module", "bounded_read"))
capture, rust_env, read_project, archive_project, legacy_chain, rust_binary = (STOCK[k] for k in
    ("capture", "rust_env", "read_project", "archive_project", "legacy_chain", "rust_binary"))

ROOT = "Example_bufferGrowthComposition"
LABEL = "grow-composition"
PROFILE = "go1.26.3-linux-amd64-v1-heap"
SOURCE = r'''package showcase_test

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
)

func Example_bufferGrowthComposition() {
	var grown bytes.Buffer
	grown.Grow(64)
	grown.Write([]byte{'g', 'r', 'o', 'w'})
	grownText := grown.String()

	var separate bytes.Buffer
	byteErr := separate.WriteByte('A')
	byteOK := byteErr == nil
	byteText := separate.String()

	var sink bytes.Buffer
	writer := bufio.NewWriterSize(&sink, 4)
	prefix, prefixErr := writer.Write([]byte{'p', ':', ' '})
	prefixOK := prefixErr == nil
	before := writer.Buffered()

	reader := strings.NewReader("αβγ")
	copied, copyErr := writer.ReadFrom(reader)
	copyOK := copyErr == nil
	after := writer.Buffered()
	text := sink.String()

	peek := []byte{0}
	end, endErr := reader.Read(peek)
	endOK := endErr == io.EOF

	all := make([]byte, 9)
	drained, drainErr := sink.Read(all)
	drainOK := drainErr == nil
	drainedText := string(all)

	empty := strings.NewReader("")
	zero, zeroErr := writer.ReadFrom(empty)
	zeroOK := zeroErr == nil
	emptyText := sink.String()

	fmt.Printf("grow %s\n", grownText)
	fmt.Printf("byte %s %v\n", byteText, byteOK)
	fmt.Printf("prefill %d %d %v\n", prefix, before, prefixOK)
	fmt.Printf("copy %d %d %v %s\n", copied, after, copyOK, text)
	fmt.Printf("cursor %d %v\n", end, endOK)
	fmt.Printf("drain %d %v %s\n", drained, drainOK, drainedText)
	fmt.Printf("empty %d %v %q\n", zero, zeroOK, emptyText)

	// Output:
	// grow grow
	// byte A true
	// prefill 3 3 true
	// copy 6 0 true p: αβγ
	// cursor 0 true
	// drain 9 true p: αβγ
	// empty 0 true ""
}
'''.encode()
CAPTURE = '''grow grow
byte A true
prefill 3 3 true
copy 6 0 true p: αβγ
cursor 0 true
drain 9 true p: αβγ
empty 0 true ""'''.encode()
SOURCE_SHA256 = "1ddb6226461657700f8a1f796f347afbb08bf2dbaf20675b2a655c5b3c41f2cd"
STOCK_PINS = {
    "bytes/buffer.go": (16922, STOCK["BUFFER_PIN"]),
    "bufio/bufio.go": (22499, "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b"),
    "strings/reader.go": (3940, "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"),
    "testing/run_example.go": (4096, STOCK["BASE"]["PINS"]["testing/run_example.go"]),
}


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("compiler", type=Path)
    cli.add_argument("evidence", type=Path)
    cli.add_argument("work", type=Path)
    args = cli.parse_args()
    compiler = args.compiler.resolve(strict=True)
    evidence, work = args.evidence.absolute(), args.work.absolute()
    require(evidence.parent == work.parent and evidence != work, "fresh sibling proof roots required")
    evidence.mkdir(mode=0o700)
    work.mkdir(mode=0o700)
    evidence, work = evidence.resolve(), work.resolve()
    require(evidence.parent == work.parent and evidence != work, "proof roots changed")
    for name in ("run", "tmp", "tools", "cargo-home", "empty-path"):
        (work / name).mkdir(mode=0o700)
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(work / "tmp"),
    }
    for key in ("GODEBUG", "GOCOMPILEDEBUG", "GO111MODULE", "GOCACHEPROG",
                "RUSTFLAGS", "RUSTC_WRAPPER", "RUSTC_WORKSPACE_WRAPPER"):
        host.pop(key, None)
    versions = {tool: run([tool, "version" if tool == "go" else "--version"],
                          work, host).stdout.decode().strip() for tool in ("go", "rustc")}
    require(versions["go"] == "go version go1.26.3 linux/amd64"
            and versions["rustc"].startswith("rustc 1.93.1 "), "unexpected toolchain")
    rust, direct = rust_env(work, host)
    cargo = work / "tools" / "cargo"
    versions["cargo"] = run([cargo, "--version"], work, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unexpected Cargo")
    goroot = Path(run(["go", "env", "GOROOT"], work, host).stdout.decode().strip())
    for leaf, (limit, digest) in STOCK_PINS.items():
        require(sha(bounded_read(goroot / "src" / leaf, limit)) == digest,
                f"wrong Go source for {leaf}")
    notice = bounded_read(goroot / "LICENSE", 1453)
    require(sha(notice) == STOCK["NOTICE"], "wrong Go BSD license")
    require(sha(SOURCE) == SOURCE_SHA256 and b".Bytes(" not in SOURCE,
            "the authored fixture must activate views through Grow alone")
    (evidence / "Go-BSD-LICENSE").write_bytes(notice)
    (evidence / "authored-example_test.go.source").write_bytes(SOURCE)

    source = module(work / "go-module", "bytes-reader-len-" + LABEL, "showcase")
    original = source / "example_test.go"
    original.write_bytes(SOURCE)
    go_test = work / "run" / "composition.go-test"
    capture(["go", "test", "-c", "-p", "1", "-gcflags=all=-d=variablemakethreshold=0",
             "-o", go_test, "."], source, host, evidence, "go-compile")
    require(go_test.is_file() and not go_test.is_symlink(), "missing fresh Go test executable")
    try:
        report = capture([go_test, "-test.count=1", "-test.run=^" + ROOT + "$", "-test.v"],
                         work / "run", host, evidence, "go", direct=True)
    finally:
        go_test.unlink()
    require(re.findall(rb"(?m)^=== RUN   (\S+)$", report) == [ROOT.encode()]
            and re.findall(rb"(?m)^--- PASS: (\S+) \(", report) == [ROOT.encode()],
            "the sole authored Go Example did not pass")

    out = work / "emitted"
    capture([compiler, "translate", "--source", source, "--package", ".", "--out", out,
             "--tests", "examples", "--example-root", ROOT, "--rust-layout", "legacy",
             "--postprocess", "none", "--append-profile", PROFILE], source, host, evidence, "translate")
    frozen = read_project(out)
    archive = evidence / "generated"
    archive_project(archive, frozen)
    require(read_project(archive) == frozen, "the frozen generated archive differs")

    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    rows = [r for r in manifest["files"] if r["go"] == "example_test.go"]
    require(len(rows) == 1 and rows[0]["sha256"] == SOURCE_SHA256, "lost authored source identity")
    mapped = Path(rows[0]["rust"])
    chain, qualified = legacy_chain(frozen, manifest, mapped, LABEL, "showcase", ROOT)
    selected = json.loads(frozen[("go2rust-test-selection.json",)])
    require([(r["kind"], r["name"], r["go"]) for r in selected["roots"] if r["selected"]]
            == [("example", ROOT, "example_test.go")] and not selected.get("dormant_example_imports"),
            "unexpected authored selection or omitted-import exception")
    body = frozen[mapped.parts]
    expectations = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", body)
    require(len(expectations) == 1
            and bytes(int(n) for n in expectations[0].split(b",") if n.strip()) == CAPTURE,
            "authored normalized capture does not match the exact expected observations")
    emitted_io = frozen[("src", "go_io.rs")]
    emitted_bufio = frozen[("src", "go_native_bufio.rs")]
    provided = json.loads(frozen[("go2rust-stdlib-adapters.json",)])["provided"]
    require("bytes.Buffer.Grow (proved first use, pinned heap)" in provided
            and "bytes.Buffer.WriteByte (pinned heap zero local)" in provided
            and PROFILE.encode() in frozen[("go2rust-append-profile.json",)]
            and body.count(b"crate::go_io::BytesBuffer::new()") == 3
            and body.count(b".grow_initial(") == 1 and body.count(b".write_byte(") == 1
            and body.count(b".read_from_string(") == 2
            and b"let start = dst.reserve_write(512);" in emitted_io
            and b"let (read, err) = reader.read(window);" in emitted_io
            and b"append_buffer_bytes" not in emitted_io
            and b"inner.append_from_string_reader(&reader)" in emitted_bufio,
            "missing distinct zero owners, heap WriteByte, actual spare-window ReadFrom, or feature custody")
    require(original.read_bytes() == SOURCE, "translation changed its authored source")
    shutil.rmtree(source)
    shutil.rmtree(out)

    linked_modes = {}
    for profile in ("debug", "release"):
        crate, target = work / (profile + "-source"), work / (profile + "-target")
        archive_project(crate, frozen)
        require(read_project(crate) == frozen and read_project(archive) == frozen and not target.exists(),
                "Rust has no fresh immutable clone and target")
        try:
            log = capture([cargo, "test", "--no-run", "--lib", "--offline", "--locked",
                           "--message-format=json", *(["--release"] if profile == "release" else [])],
                          crate, rust | {"CARGO_TARGET_DIR": str(target)}, evidence, profile + "-compile")
        finally:
            require(read_project(crate) == frozen and read_project(archive) == frozen,
                    "Rust build changed compiled or archived source")
        exe, dep, linked = rust_binary(log, target, profile, crate, frozen, chain, manifest)
        require("src/go_native_bufio.rs" in linked, "the exact executable did not link native bufio")
        (evidence / (profile + ".rustc-dep-info")).write_bytes(dep)
        listing = capture([exe, "--list", "--format", "terse"], work / "run", direct,
                          evidence, profile + "-listing", direct=True)
        require([row for row in listing.decode().splitlines() if row] in
                ([qualified + ": test"], [qualified + ": test", "1 test, 0 benchmarks"]),
                "native profile listed unrelated tests or benchmarks")
        report = capture([exe, "--exact", qualified, "--nocapture", "--test-threads", "1"],
                         work / "run", direct, evidence, profile, direct=True)
        require(b"1 passed; 0 failed" in report
                and re.findall(rb"(?m)^test (.+) \.\.\. ok$", report) == [qualified.encode()]
                and read_project(crate) == frozen and read_project(archive) == frozen,
                "authored generated test failed or changed its source")
        linked_modes[profile] = {"qualified_root": qualified, "linked": linked,
                                 "dep_info_sha256": sha(dep), "stderr_bytes": 0, "exit_status": 0}

    receipt = {"issue": 715, "root": ROOT, "original": False, "source_sha256": SOURCE_SHA256,
               "source_role": rows[0], "expected_example_capture": CAPTURE.decode(), "tools": versions,
               "profile": PROFILE, "source_pins": {path: row[1] for path, row in STOCK_PINS.items()},
               "compiler_sha256": sha(compiler.read_bytes()), "rust": linked_modes}
    (evidence / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
