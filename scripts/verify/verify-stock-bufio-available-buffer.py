#!/usr/bin/env python3
"""Qualify the unmodified stock bufio available-buffer Example and distinct alias witness."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import shutil

BASE = runpy.run_path(str(Path(__file__).resolve().with_name("verify-stock-bufio-example-writer.py")))
require, run, sha, module, capture = (BASE[k] for k in ("require", "run", "sha", "module", "capture"))
read_project, archive_project, rust_env, go_selected = (
    BASE[k] for k in ("read_project", "archive_project", "rust_env", "go_selected")
)
prove_legacy_chain, exact_linked_test = BASE["prove_legacy_chain"], BASE["exact_linked_test"]
SHARED = BASE["SHARED"]
DECIMAL_PINS = {
    "strconv/number.go": "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e",
    "internal/strconv/itoa.go": "cfda0d39152dc8ad8e2eb0407682c399ea0a321796211e015096fa57b17a35d5",
}
PINS = BASE["PINS"] | DECIMAL_PINS
STOCK_BLOB = "7d4f0c1c28dce2d27f7d74b974e5f4746818d716"
STOCK_ROOT = "ExampleWriter_AvailableBuffer"
CONTROL_ROOT = "Example_spareWindowAndSignedAppend"
HEAP, GO_HEAP = BASE["HEAP"], BASE["GO_HEAP"]
STOCK_CAPTURE = b"1 2 3 4"
CONTROL_CAPTURE = b"spare 0 6 -12\nstate 3 true 5 true true\nflush ab-12\nsigned-growth - -12 8"
CONTROL = r"""package bufio_test

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
)

func Example_spareWindowAndSignedAppend() {
	var sink bytes.Buffer
	w := bufio.NewWriterSize(&sink, 8)
	w.Write([]byte("ab"))
	b := w.AvailableBuffer()
	alias := w.AvailableBuffer()
	zero := len(alias)
	available := cap(alias)
	b = strconv.AppendInt(b, -12, 10)
	nbytes := len(b)
	visible := string(alias[:nbytes])
	n, err := w.Write(b)
	pending := w.Buffered()
	before := sink.String()
	flushErr := w.Flush()
	after := sink.String()
	short := make([]byte, 0, 1)
	shortAlias := short
	grown := strconv.AppendInt(short, -12, 10)
	old := string(shortAlias[:1])
	complete := string(grown)
	newCap := cap(grown)
	fmt.Println("spare", zero, available, visible)
	fmt.Println("state", n, err == nil, pending, before == "", flushErr == nil)
	fmt.Println("flush", after)
	fmt.Println("signed-growth", old, complete, newCap)
	// Output:
	// spare 0 6 -12
	// state 3 true 5 true true
	// flush ab-12
	// signed-growth - -12 8
}
""".encode("ascii")


def prove(label, pkg, root, source, expected, compiler, host, cargo, rust, runner, dest, work):
    leaf_name = "example_test.go"
    (dest / f"{label}-example_test.go.source").write_bytes(source)
    cwd = module(work / f"{label}-input", f"closed-bufio-writer-{label}", pkg)
    leaf = cwd / leaf_name
    leaf.write_bytes(source)
    go_selected(cwd, host | {"GOFLAGS": GO_HEAP}, work, dest, f"go-{label}", ".", root, f"go-{label}-selected")

    out = work / f"{label}-rust"
    capture([compiler, "translate", "--source", cwd, "--package", ".", "--out", out,
             "--tests", "examples", "--rust-layout", "legacy", "--postprocess", "none",
             "--example-root", root, "--append-profile", HEAP],
            cwd, host, dest, f"translate-{label}")
    frozen = read_project(out)
    snapshot = dest / f"{label}-generated"
    archive_project(snapshot, frozen)
    require(read_project(snapshot) == frozen, f"{label}: retained snapshot differs from emitted bytes")
    inventory = [{"path": "/".join(parts), "bytes": len(raw), "sha256": sha(raw)}
                 for parts, raw in sorted(frozen.items())]
    (dest / f"{label}-generated.json").write_text(json.dumps(inventory, indent=2, sort_keys=True) + "\n")
    manifest = json.loads(frozen[("go2rust-manifest.json",)])
    entries = manifest["files"]
    match = [r for r in entries if r["go"] == leaf_name]
    require(len(match) == 1 and match[0]["role"] == "test" and match[0]["sha256"] == sha(source),
            f"{label}: lost physical untouched test identity")
    row = match[0]
    mapped = Path(row["rust"])
    require(not mapped.is_absolute() and ".." not in mapped.parts and mapped.parts[:1] == ("src",)
            and mapped.as_posix() == row["rust"] and mapped.suffix == ".rs" and mapped.parts in frozen,
            f"{label}: invalid mapped Rust test path")
    source_chain, qualified, aliases = prove_legacy_chain(frozen, manifest, mapped, label, pkg, root)
    chain_receipt = {"qualified_root": qualified,
                     "source_sha256": {p.as_posix(): sha(frozen[p.parts]) for p in source_chain}}
    (dest / f"{label}-source-chain.json").write_text(json.dumps(chain_receipt, indent=2, sort_keys=True) + "\n")
    body = frozen[mapped.parts]
    expectations = re.findall(rb"(?m)^[ \t]*\},[ \t]*&\[([0-9,\s]+)\]\);[ \t]*$", body)
    require(len(expectations) == 1 and
            bytes(int(part) for part in expectations[0].split(b",") if part.strip()) == expected,
            f"{label}: physical counterpart's test capture expectation differs")
    selection = json.loads(frozen[("go2rust-test-selection.json",)])
    require([(r["kind"], r["name"], r["go"]) for r in selection["roots"] if r["selected"]]
            == [("example", root, leaf_name)], f"{label}: narrowed proof lost the exact selected original")
    decimal = json.loads(frozen[("go2rust-decimal-append-int.json",)])
    buffer = json.loads(frozen[("go2rust-buffered-available-buffer.json",)])
    require(decimal == {"feature": "strconv.AppendInt (decimal int64, live byte slice and pinned growth)",
                        "go_source_sha256": DECIMAL_PINS} and
            buffer == {"feature": "bufio.Writer.AvailableBuffer (live spare byte window)",
                       "go_source_sha256": {"bufio/bufio.go": PINS["bufio/bufio.go"]}},
            f"{label}: original typed APIs are not pinned in generated evidence")
    if label == "stock":
        profile = json.loads(frozen[("go2rust-example-buffered-stdout-profile.json",)])
        require(profile == {"go_version": "go1.26.3",
                            "sources": {key: val for key, val in BASE["PINS"].items()
                                        if key != "bufio/example_test.go"}},
                "stock: missing pinned buffered capture dependency proof")
    require(body.count(b".available_buffer()") == (1 if label == "stock" else 2) and
            body.count(b"crate::go_slice::append_int_decimal(") == (1 if label == "stock" else 2) and
            body.count(b".flush(") == 1 and
            body.count(b"bytes.with_values(crate::go_example::append)") == (1 if label == "stock" else 0) and
            b"view(&q.buf, q.n, q.n)" in frozen[("src", "go_native_bufio.rs")] and
            b"dst = dst.append_values(vec![b'-'], 1, false);" in frozen[("src", "go_slice.rs")],
            f"{label}: did not use native live spare window, signed append and explicit flush")
    require(leaf.read_bytes() == source and (dest / f"{label}-example_test.go.source").read_bytes() == source,
            f"{label}: exact Go input or its named source evidence changed")
    shutil.rmtree(out)
    shutil.rmtree(cwd)
    require(not cwd.exists() and not out.exists(), f"{label}: original Go/translation working tree remains")

    native = {}
    for profile in ("debug", "release"):
        prefix = f"rust-{label}-{profile}"
        workspace = work / f"{prefix}-verified-rust"
        target = work / f"{prefix}-target"
        archive_project(workspace, frozen)
        require(not target.exists() and not target.is_symlink(),
                f"{prefix}: expected a fresh disjoint Cargo target")
        require(read_project(workspace) == frozen and read_project(snapshot) == frozen,
                f"{prefix}: fresh clone/retained snapshot does not match")
        flags = ["--release"] if profile == "release" else []
        try:
            build = capture([cargo, "test", "--no-run", "--lib", "--offline", "--locked",
                             "--message-format=json", *flags], workspace,
                            rust | {"CARGO_TARGET_DIR": str(target)}, dest, prefix + "-compile")
        finally:
            require(read_project(workspace) == frozen and read_project(snapshot) == frozen,
                    f"{prefix}: compiling changed archived or compiled source bytes")
        exe, dep = exact_linked_test(build, target, profile, workspace, frozen, source_chain, aliases)
        (dest / f"{prefix}.rustc-dep-info").write_bytes(dep)
        listing = capture([exe, "--list", "--format", "terse"], work / "run", runner, dest,
                          prefix + "-listing", direct=True).decode().splitlines()
        named = [line for line in listing if line.endswith(": test") or line.endswith(": benchmark")]
        other = [line for line in listing if line and line not in named]
        require(len(named) == 1 and named[0].endswith(": test")
                and other in ([], ["1 test, 0 benchmarks"]),
                f"{prefix}: expected one full native libtest root and no benches")
        actual = named[0][:-6]
        require(actual == qualified, f"{prefix}: full selected Rust test name differs from physical chain")
        out = capture([exe, "--exact", qualified, "--nocapture", "--test-threads", "1"],
                      work / "run", runner, dest, prefix, direct=True)
        require(b"1 passed; 0 failed" in out
                and re.findall(rb"(?m)^test (.+) \.\.\. ok$", out) == [qualified.encode()],
                f"{prefix}: the single mapped Rust Example did not pass its capture")
        require(read_project(workspace) == frozen and read_project(snapshot) == frozen,
                f"{prefix}: running changed archived or compiled source")
        native[profile] = {"root": actual, "run_stream_prefix": prefix, "compile_stream_prefix": prefix + "-compile",
                           "rustc_dep_info_file": prefix + ".rustc-dep-info", "rustc_dep_info_sha256": sha(dep),
                           "fresh_private_clone_for_profile": True, "exit_status": 0, "stderr_bytes": 0}
    return {"root": root, "original": label == "stock", "source_sha256": sha(source),
            "go_selected": {"run_stream_prefix": f"go-{label}-selected", "compile_stream_prefix": f"go-{label}-compile",
                            "exit_status": 0, "stderr_bytes": 0},
            "physical_test": {"row": row, "rust_sha256": sha(body)},
            "native": native, "files": entries, "generated_snapshot": inventory, "required_source_chain": chain_receipt,
            "expected_capture": expected.decode(), "expected_capture_sha256": sha(expected)}


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("compiler", type=Path)
    arg.add_argument("fresh_output", type=Path)
    arg.add_argument("private_work", type=Path)
    opts = arg.parse_args()
    compiler = opts.compiler.resolve(strict=True)
    dest, work = opts.fresh_output.absolute(), opts.private_work.absolute()
    require(dest != work and dest.parent == work.parent,
            "fresh evidence and scratch must be disjoint sibling paths")
    dest.mkdir(mode=0o700)
    work.mkdir(mode=0o700)
    dest, work = dest.resolve(strict=True), work.resolve(strict=True)
    require(dest != work and dest.parent == work.parent,
            "real proof and scratch roots must be disjoint siblings")
    for name in ("run", "tmp", "tools", "cargo-home", "empty-path"):
        (work / name).mkdir(mode=0o700)
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(work / "tmp"),
    }
    versions = {tool: run([tool, "version" if tool == "go" else "--version"], work, host).stdout.decode().strip()
                for tool in ("go", "rustc")}
    require(versions["go"] == "go version go1.26.3 linux/amd64"
            and versions["rustc"].startswith("rustc 1.93.1 "), "unexpected Go or Rust toolchain")
    rust, runner = rust_env(work, host)
    cargo = work / "tools" / "cargo"
    versions["cargo"] = run([cargo, "--version"], work, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unpinned Cargo")
    goroot = Path(run(["go", "env", "GOROOT"], work, host).stdout.decode().strip())
    original_sources = {file: (goroot / "src" / file).read_bytes() for file in PINS}
    require({file: sha(raw) for file, raw in original_sources.items()} == PINS,
            "actual Go buffered writer, decimal append, formatter, or capture source differs from pinned toolchain")
    original = original_sources["bufio/example_test.go"]
    blob = hashlib.sha1(f"blob {len(original)}\0".encode() + original).hexdigest()
    require(blob == STOCK_BLOB and len(original) == 5623, "not exact original Go file")
    license_bytes = (goroot / "LICENSE").read_bytes()
    require(sha(license_bytes) == SHARED["LICENSE_SHA256"], "stock Go BSD notice differs")
    (dest / "LICENSE-Go-Website").write_bytes(license_bytes)

    go_selected(work, host | {"GOFLAGS": GO_HEAP}, work, dest, "go-stock-canonical", "bufio",
                STOCK_ROOT, "go-stock-canonical")
    examples = {}
    for label, pkg, root, source, expected in (
        ("stock", "bufio", STOCK_ROOT, original, STOCK_CAPTURE),
        ("control", "bufio", CONTROL_ROOT, CONTROL, CONTROL_CAPTURE),
    ):
        examples[label] = prove(label, pkg, root, source, expected, compiler, host, cargo, rust, runner, dest, work)
    suite = {
        "compiler_sha256": sha(compiler.read_bytes()), "stock_original_blob": blob,
        "stock_donor_commit": SHARED["STOCK_DONOR"], "stock_sources": PINS, "tools": versions,
        "claim": "One unchanged stock Go writer Example; the independent alias, flush and signed-growth witness is not upstream coverage.",
        "control_sha256": sha(CONTROL), "go_bsd_notice_sha256": SHARED["LICENSE_SHA256"],
        "go_gcflags": GO_HEAP, "append_profile": HEAP,
        "canonical_go_original": {"run_stream_prefix": "go-stock-canonical",
                                  "compile_stream_prefix": "go-stock-canonical-compile",
                                  "exit_status": 0, "stderr_bytes": 0},
        "output_scope": "Each Example checks its own stock-normalized capture; raw process stdout is the test report.",
        "examples": examples,
    }
    (dest / "receipt.json").write_text(json.dumps(suite, indent=2, sort_keys=True) + "\n")
    print(json.dumps(suite, sort_keys=True))


if __name__ == "__main__":
    main()
