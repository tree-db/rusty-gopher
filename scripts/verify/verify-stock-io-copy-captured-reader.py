#!/usr/bin/env python3
"""Replay the unchanged stock io.Copy Example and an independent ordinary cursor witness."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess

BASE = runpy.run_path(str(Path(__file__).resolve().parent / "scanner" / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart, cargo_program = (
    BASE["module"], BASE["translate"], BASE["counterpart"], BASE["cargo_program"]
)
PINNED = {
    "io/example_test.go": "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf",
    "io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
    "strings/reader.go": "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
    "os/file.go": "85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139",
    "testing/run_example.go": "eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38",
}
STOCK_ROOT = "ExampleCopy"
CONTROL_ROOT = "Example_copyRemaining"
CONTROL = r"""package copies_test

import (
	"fmt"
	stream "io"
	system "os"
	texts "strings"
)

func Example_copyRemaining() {
	r := texts.NewReader("abcafé ☕")
	prefix := make([]byte, 2)
	n, readErr := r.Read(prefix)
	first, copyErr := stream.Copy(system.Stdout, r)
	fmt.Printf("|%s:%d:%d:%v:%v\n", prefix, n, first, readErr == nil, copyErr == nil)
	second, restErr := stream.Copy(system.Stdout, r)
	fmt.Printf("%d:%v\n", second, restErr == nil)
	// Output:
	// café ☕|ab:2:9:true:true
	// 0:true
}
""".encode()

REFUSAL_ROOT = "Example_copyScope"
REFUSAL_IMPORTS = """package copies_test

import (
	stream "io"
	system "os"
	texts "strings"
)

"""
# These are ordinary, Go-valid Examples. Only compile their Go tests; do
# not execute their bodies or any unexpected translated output.
REFUSALS = (
    ("rebound", "", """	r := texts.NewReader("first")
	r = texts.NewReader("second")
	_, _ = stream.Copy(system.Stdout, r)
	// Output: second
"""),
    ("escaped", """func observe(r *texts.Reader) {
	_ = r
}

""", """	r := texts.NewReader("reader")
	observe(r)
	_, _ = stream.Copy(system.Stdout, r)
	// Output: reader
"""),
    ("deferred", "", """	r := texts.NewReader("later")
	defer stream.Copy(system.Stdout, r)
	// Output: later
"""),
    ("nested", "", """	r := texts.NewReader("inner")
	func() {
		_, _ = stream.Copy(system.Stdout, r)
	}()
	// Output: inner
"""),
)


def capture(cmd, cwd, env, dest, label):
    result = subprocess.run([str(a) for a in cmd], cwd=cwd, env=env,
                            capture_output=True, timeout=110)
    (dest / f"{label}.stdout").write_bytes(result.stdout)
    (dest / f"{label}.stderr").write_bytes(result.stderr)
    require(result.returncode == 0, f"{label}: wanted exit 0, got {result.returncode}")
    require(not result.stderr, f"{label}: unexpected stderr: {result.stderr!r}")
    return result.stdout


def unproved_stdout_refusal(stderr):
    try:
        diagnostic = json.loads(stderr)
    except (UnicodeError, json.JSONDecodeError):
        return False
    return diagnostic == {"code": "unsupported", "path": "example_test.go",
                          "line": 5, "column": 2, "detail": "unsupported import os"}


def verify_refusals(compiler, dest, host):
    rows = {}
    for name, declaration, body in REFUSALS:
        label = "refusal-" + name
        cwd = module(dest / (label + "-input"), label, "copies")
        source = (REFUSAL_IMPORTS + declaration + f"func {REFUSAL_ROOT}() {{\n" + body + "}\n").encode()
        path = cwd / "example_test.go"
        path.write_bytes(source)
        binary = dest / (label + "-go-compile-only")
        capture(["go", "test", "-p", "1", "-c", "-o", binary, "."], cwd, host, dest,
                label + "-go-compile")
        require(binary.is_file() and not binary.is_symlink(), f"{label}: expected compiled Go fixture")
        binary.unlink()

        output = dest / (label + "-rust")
        result = subprocess.run(
            [str(compiler), "translate", "--source", str(cwd), "--package", ".", "--out", str(output),
             "--tests", "examples", "--example-root", REFUSAL_ROOT, "--postprocess", "none"],
            cwd=cwd, env=host, capture_output=True, timeout=110)
        (dest / f"{label}.stdout").write_bytes(result.stdout)
        (dest / f"{label}.stderr").write_bytes(result.stderr)
        require(result.returncode == 2, f"{label}: expected unsupported exit 2, got {result.returncode}")
        require(unproved_stdout_refusal(result.stderr),
                f"{label}: wanted refusal of the unproved stdout alias, got {result.stderr!r}")
        require(not os.path.lexists(output), f"{label}: refusal published a Rust output path")
        require(path.read_bytes() == source, f"{label}: fixture bytes changed")
        rows[name] = {"root": REFUSAL_ROOT, "source_sha256": sha(source), "go": "compiled-not-run",
                      "translation_exit": result.returncode, "stdout_sha256": sha(result.stdout),
                      "stderr_sha256": sha(result.stderr), "output_absent": True}
    return rows


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("compiler", type=Path)
    arg.add_argument("fresh_output", type=Path)
    options = arg.parse_args()
    compiler = options.compiler.resolve(strict=True)
    dest = options.fresh_output.absolute()
    dest.mkdir()
    for name in ("tmp", "run", "tools", "cargo-home", "empty-path"):
        (dest / name).mkdir()
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOTELEMETRY": "off",
        "GOEXPERIMENT": "", "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(dest / "tmp"),
    }
    versions = {}
    versions["go"] = run(["go", "version"], dest, host).stdout.decode().strip()
    versions["rustc"] = run(["rustc", "--version"], dest, host).stdout.decode().strip()
    require(versions["go"] == "go version go1.26.3 linux/amd64", "unpinned Go compiler")
    require(versions["rustc"].startswith("rustc 1.93.1 "), "unpinned Rust compiler")
    sysroot = Path(run(["rustc", "--print", "sysroot"], dest, host).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (dest / "tools" / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        binary = shutil.which(name)
        require(binary is not None, f"missing linker tool: {name}")
        (dest / "tools" / name).symlink_to(Path(binary).resolve(strict=True))
    rust = {
        "PATH": str(dest / "tools"), "HOME": str(dest / "run"), "LANG": "C",
        "TMPDIR": str(dest / "tmp"), "CARGO_HOME": str(dest / "cargo-home"),
        "CARGO_TARGET_DIR": str(dest / "target"), "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    runner = rust | {"PATH": str(dest / "empty-path")}
    require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=runner["PATH"]),
            "Go must not be on the Rust build or run path")
    cargo = dest / "tools" / "cargo"
    versions["cargo"] = run([cargo, "--version"], dest, rust).stdout.decode().strip()
    require(versions["cargo"].startswith("cargo 1.93.1 "), "unpinned Cargo")

    goroot = Path(run(["go", "env", "GOROOT"], dest, host).stdout.decode().strip()) / "src"
    raw = {name: (goroot / name).read_bytes() for name in PINNED}
    require({name: sha(source) for name, source in raw.items()} == PINNED,
            "stock Go source/harness identity changed")
    before = capture(["go", "test", "-p", "1", "-count=1", "-v", "-run", f"^{STOCK_ROOT}$", "io"],
                     dest, host, dest, "go-stock-canonical")
    require(f"--- PASS: {STOCK_ROOT} ".encode() in before, "canonical Go Example did not run")

    evidence = {}
    for label, pkg, name, root, source in (
        ("stock", "io", "example_test.go", STOCK_ROOT, raw["io/example_test.go"]),
        ("control", "copies", "example_test.go", CONTROL_ROOT, CONTROL)
    ):
        cwd = module(dest / f"{label}-input", f"captured-string-reader-copy-{label}", pkg)
        file = cwd / name
        file.write_bytes(source)
        report = capture(["go", "test", "-p", "1", "-count=1", "-v", "-run", f"^{root}$", "."],
                         cwd, host, dest, f"go-{label}-selected")
        require(f"--- PASS: {root} ".encode() in report, f"{label}: selected Go Example did not run")
        out = dest / f"{label}-rust"
        translate(compiler, cwd, out, host, "examples", "--example-root", root)
        counterpart(out, name, sha(source))
        selection = json.loads((out / "go2rust-test-selection.json").read_bytes())
        require([r["name"] for r in selection["roots"] if r["selected"]] == [root],
                f"{label}: unexpected original root selection")
        code = b"\n".join(p.read_bytes() for p in (out / "src").rglob("*.rs")
                          if not p.name.startswith("go_"))
        copies = 1 if label == "stock" else 2
        require(code.count(b".copy_to_captured_example_stdout()") == copies,
                f"{label}: wrong number of live captured WriterTo calls")
        require(b"crate::go_example::append(remaining);" in (out / "src" / "go_io.rs").read_bytes(),
                f"{label}: expected exact captured remaining-byte runtime")
        require(file.read_bytes() == source, f"{label}: translator changed the original input")
        cwd.rename(dest / f"{label}-source-evidence")
        require(not cwd.exists(), "original Go inputs remain at translation path")

        outcomes = {}
        for profile in ("debug", "release"):
            flags = ["--release"] if profile == "release" else []
            exe = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags],
                                out, rust, True)
            names = capture([exe, "--list", "--format", "terse"], dest / "run", runner,
                            dest, f"rust-{label}-{profile}-listing").decode().splitlines()
            roots = [line[:-6] for line in names if line.endswith(": test") and
                     line[:-6].rsplit("::", 1)[-1].lower() == ("g_" + root).lower()]
            require(len(roots) == 1, f"{label}/{profile}: exact example missing or ambiguous: {names}")
            result = capture([exe, "--exact", roots[0], "--test-threads", "1"], dest / "run", runner,
                             dest, f"rust-{label}-{profile}")
            require(b"1 passed; 0 failed" in result, f"{label}/{profile}: original output parity failed")
            outcomes[profile] = {"root": roots[0], "status": "pass"}
        evidence[label] = {"original": label == "stock", "root": root, "source_sha256": sha(source),
                           "go_selected": "pass", "native": outcomes}

    refusals = verify_refusals(compiler, dest, host)
    receipt = {"compiler_sha256": sha(compiler.read_bytes()), "stock_sources": PINNED,
               "tools": versions, "canonical_go_original": "pass", "examples": evidence,
               "admission_refusals": refusals}
    (dest / "receipt.json").write_text(json.dumps(receipt, indent=2, sort_keys=True) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
