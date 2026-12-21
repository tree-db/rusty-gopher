#!/usr/bin/env python3
"""Qualify the original stock bufio ReadFrom Example and plain captured error values."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
BASE = runpy.run_path(str(HERE / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart, cargo_program = (
    BASE["module"], BASE["translate"], BASE["counterpart"], BASE["cargo_program"]
)
run_with_evidence = BASE["run_with_evidence"]
ROOT = "ExampleWriter_ReadFrom"
STOCK_SHA = "6be5652e8a8b3e5de234a078f82aec40a6d992249b143331f071396995dfa163"
FEATURE = "bufio.Writer.ReadFrom (local bytes.Buffer and strings.Reader)"
WITNESS = b'''package value_test

import (
	"errors"
	"fmt"
	"io"
)

func Example() {
	note := errors.New("sample value")
	marker := io.EOF
	var empty error
	fmt.Println("note:", note)
	fmt.Println("marker:", marker, 7, true)
	fmt.Println("empty:", empty)
	// Output:
	// note: sample value
	// marker: EOF 7 true
	// empty: <nil>
}
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    out = args.fresh_output.absolute()
    out.mkdir()
    for d in ("tmp", "run", "tools", "cargo-home", "empty-path"):
        (out / d).mkdir()
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOEXPERIMENT": "",
        "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(out / "tmp"),
    }
    go_version = run(["go", "version"], out, host).stdout.decode().strip()
    rust_version = run(["rustc", "--version"], out, host).stdout.decode().strip()
    require(go_version == "go version go1.26.3 linux/amd64", f"unexpected Go: {go_version}")
    require(rust_version.startswith("rustc 1.93.1 "), f"unexpected Rust: {rust_version}")
    rust_bin = Path(run(["rustc", "--print", "sysroot"], out, host).stdout.decode().strip()) / "bin"
    for name in ("cargo", "rustc", "rustdoc"):
        (out / "tools" / name).symlink_to((rust_bin / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        tool = shutil.which(name)
        require(tool is not None, f"missing linker tool: {name}")
        (out / "tools" / name).symlink_to(Path(tool).resolve(strict=True))
    rust = {
        "PATH": str(out / "tools"), "HOME": str(out / "run"), "LANG": "C",
        "TMPDIR": str(out / "tmp"), "CARGO_HOME": str(out / "cargo-home"),
        "CARGO_TARGET_DIR": str(out / "target"), "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    runtime = rust | {"PATH": str(out / "empty-path")}
    require(not shutil.which("go", path=rust["PATH"]) and
            not shutil.which("go", path=runtime["PATH"]), "Go on Rust build/run PATH")
    cargo = out / "tools" / "cargo"
    cargo_version = run([cargo, "--version"], out, rust).stdout.decode().strip()
    require(cargo_version.startswith("cargo 1.93.1 "), f"unexpected Cargo: {cargo_version}")

    goroot = Path(run(["go", "env", "GOROOT"], out, host).stdout.decode().strip())
    stock = (goroot / "src" / "bufio" / "example_test.go").read_bytes()
    require(sha(stock) == STOCK_SHA, "stock Go example bytes changed")
    src = module(out / "stock-input", "stock-bufio-writer-readfrom", "bufio")
    (src / "example_test.go").write_bytes(stock)
    witness = module(out / "variant-input", "plain-error-example", "value")
    (witness / "example_test.go").write_bytes(WITNESS)
    for label, directory, package, name in (
        ("canonical-readfrom", src, "bufio", ROOT),
        ("selected-readfrom", src, ".", ROOT),
        ("supplied-error-values", witness, ".", "Example"),
    ):
        observed = run_with_evidence(["go", "test", "-p", "1", "-count=1", "-run", f"^{name}$", "-v", package],
                                     directory, host, out, f"go-{label}")
        require(not observed.stderr and f"--- PASS: {name} ".encode() in observed.stdout,
                f"pinned Go did not execute {label}")

    targets = {}
    for label, directory, contents, root in (
        ("stock", src, stock, ROOT), ("values", witness, WITNESS, "Example")
    ):
        generated = out / f"{label}-generated"
        translate(compiler, directory, generated, host, "examples", "--example-root", root)
        counterpart(generated, "example_test.go", sha(contents))
        plan = json.loads((generated / "go2rust-test-selection.json").read_text())
        require([r["name"] for r in plan["roots"] if r["selected"]] == [root], "wrong selected Example")
        require((directory / "example_test.go").read_bytes() == contents, "Go input was modified")
        directory.rename(out / f"{label}-source-evidence")
        require(not directory.exists(), "Go source is still available at its input path")
        targets[label] = (generated, root)
    stock_out = targets["stock"][0]
    provided = json.loads((stock_out / "go2rust-stdlib-adapters.json").read_text())["provided"]
    require(FEATURE in provided, "stock example missed the typed ReadFrom adapter")
    lowered = b"\n".join(f.read_bytes() for f in (stock_out / "src").rglob("*.rs") if f.name != "go_io.rs")
    require(b".read_from_string(" in lowered and lowered.count(b"let _g_error_stdout_1") == 2,
            "the transfer or original two diagnostic statements were not emitted")

    records = {}
    for profile, flags in (("debug", []), ("release", ["--release"])):
        records[profile] = {}
        for label, (generated, root) in targets.items():
            exe = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags], generated, rust, True)
            prefix = f"rust-{profile}-{label}"
            listing = run_with_evidence([exe, "--list", "--format", "terse"], out / "run", runtime, out, prefix + "-list")
            names = [row[:-6] for row in listing.stdout.decode().splitlines() if row.endswith(": test") and
                     row[:-6].rsplit("::", 1)[-1].lower() == ("g_" + root).lower()]
            require(not listing.stderr and len(names) == 1, f"missing exact Example: {label}/{profile}")
            trace = run_with_evidence([exe, "--exact", names[0], "--test-threads=1"],
                                      out / "run", runtime, out, prefix)
            require(not trace.stderr and b"1 passed; 0 failed" in trace.stdout,
                    f"captured Go stdout assertion failed: {label}/{profile}")
            records[profile][label] = {"example": root, "trace_sha256": sha(trace.stdout)}
    receipt = {
        "scope": "one complete unchanged stock Example and a separate supplied-value Example",
        "compiler_sha256": sha(compiler.read_bytes()), "source_sha256": STOCK_SHA,
        "witness_sha256": sha(WITNESS), "go_version": go_version,
        "rust_version": rust_version, "cargo_version": cargo_version, "native": records,
    }
    (out / "receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
