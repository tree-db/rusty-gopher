#!/usr/bin/env python3
"""Check the complete stock Go ExampleQuoteMeta and an ordinary runtime string control."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess

# The scanner verifier already provides the shared translation, Cargo artifact,
# and original file-counterpart checks; its main function is not invoked.
BASE = runpy.run_path(str(Path(__file__).resolve().parent / "scanner" / "verify.py"))
require, run, sha = BASE["require"], BASE["run"], BASE["sha"]
module, translate, counterpart, cargo_program = (
    BASE["module"], BASE["translate"], BASE["counterpart"], BASE["cargo_program"]
)
ROOT = "ExampleQuoteMeta"
EXAMPLE_SHA = "e2e3dec1e5c0dde37cbefcf2e7c6171bd604bcdea3c006be235e61d1e48be048"
REGEXP_SHA = "addd07fbda0b622c063e0f5516b55c684d48ab9cc5d3a4a9f90d82b19c527772"
CONTROL = """package main

import (
	"fmt"
	rx "regexp"
)

func main() {
	for _, s := range []string{"a+b (c)", "Hawaiʻi ☕", \x60north\\south [ok]\x60, "plain-text", ""} {
		fmt.Println(rx.QuoteMeta(s))
	}
}
""".encode()
TRACE = b"a\\+b \\(c\\)\nHawai\xca\xbbi \xe2\x98\x95\nnorth\\\\south \\[ok\\]\nplain-text\n\n"


def captured(cmd, root, env, out, label):
    result = subprocess.run([str(a) for a in cmd], cwd=root, env=env,
                            capture_output=True, timeout=100)
    (out / f"{label}.stdout").write_bytes(result.stdout)
    (out / f"{label}.stderr").write_bytes(result.stderr)
    require(result.returncode == 0, f"{label}: expected exit 0, got {result.returncode}")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("compiler", type=Path)
    parser.add_argument("fresh_output", type=Path)
    args = parser.parse_args()
    compiler = args.compiler.resolve(strict=True)
    dest = args.fresh_output.absolute()
    dest.mkdir()
    for name in ("tmp", "run", "tools", "cargo-home", "empty-path"):
        (dest / name).mkdir()
    host = os.environ | {
        "GOENV": "off", "GOTOOLCHAIN": "local", "GOWORK": "off", "GOEXPERIMENT": "",
        "GOFLAGS": "", "GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off",
        "GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0",
        "GOTMPDIR": str(dest / "tmp"),
    }
    go_version = run(["go", "version"], dest, host).stdout.decode().strip()
    rust_version = run(["rustc", "--version"], dest, host).stdout.decode().strip()
    require(go_version == "go version go1.26.3 linux/amd64", f"unexpected Go: {go_version}")
    require(rust_version.startswith("rustc 1.93.1 "), f"unexpected Rust: {rust_version}")
    sysroot = Path(run(["rustc", "--print", "sysroot"], dest, host).stdout.decode().strip())
    for name in ("cargo", "rustc", "rustdoc"):
        (dest / "tools" / name).symlink_to((sysroot / "bin" / name).resolve(strict=True))
    for name in ("cc", "gcc", "as", "ar", "ld"):
        tool = shutil.which(name)
        require(tool is not None, f"missing linker tool: {name}")
        (dest / "tools" / name).symlink_to(Path(tool).resolve(strict=True))
    rust = {
        "PATH": str(dest / "tools"), "HOME": str(dest / "run"), "LANG": "C",
        "TMPDIR": str(dest / "tmp"), "CARGO_HOME": str(dest / "cargo-home"),
        "CARGO_TARGET_DIR": str(dest / "target"), "CARGO_NET_OFFLINE": "true",
        "CARGO_BUILD_JOBS": "1", "CARGO_INCREMENTAL": "0", "CARGO_PROFILE_DEV_DEBUG": "0",
    }
    runner = rust | {"PATH": str(dest / "empty-path")}
    require(not shutil.which("go", path=rust["PATH"]) and not shutil.which("go", path=runner["PATH"]),
            "Go on Rust build or run PATH")
    cargo = dest / "tools" / "cargo"
    cargo_version = run([cargo, "--version"], dest, rust).stdout.decode().strip()
    require(cargo_version.startswith("cargo 1.93.1 "), f"unexpected Cargo: {cargo_version}")

    goroot = Path(run(["go", "env", "GOROOT"], dest, host).stdout.decode().strip())
    regexp = goroot / "src" / "regexp"
    entire = (regexp / "example_test.go").read_bytes()
    require(sha(entire) == EXAMPLE_SHA and sha((regexp / "regexp.go").read_bytes()) == REGEXP_SHA,
            "stock Go regexp inputs have changed")
    stock = module(dest / "stock-input", "stock-regexp-quote-meta", "regexp")
    (stock / "example_test.go").write_bytes(entire)
    for label, cwd, target in (("canonical", dest, "regexp"), ("selected", stock, ".")):
        result = captured(["go", "test", "-count=1", "-p", "1", "-run", f"^{ROOT}$", "-v", target],
                          cwd, host, dest, f"go-{label}")
        require(not result.stderr and f"--- PASS: {ROOT} ".encode() in result.stdout,
                f"{label}: exact unchanged Go Example did not run")
    stock_rust = dest / "stock-rust"
    translate(compiler, stock, stock_rust, host, "examples", "--example-root", ROOT)
    counterpart(stock_rust, "example_test.go", EXAMPLE_SHA)
    selection = json.loads((stock_rust / "go2rust-test-selection.json").read_bytes())
    require([r["name"] for r in selection["roots"] if r["selected"]] == [ROOT],
            "unexpected stock Example selection")
    require((stock / "example_test.go").read_bytes() == entire, "the original source was changed")

    source = module(dest / "control-input", "regexp-meta-at-runtime")
    (source / "main.go").write_bytes(CONTROL)
    go_control = dest / "go-control"
    run(["go", "build", "-p", "1", "-o", go_control, "."], source, host)
    oracle = captured([go_control], dest / "run", runner, dest, "go-control")
    require((oracle.stdout, oracle.stderr) == (TRACE, b""), "ordinary Go output differs")
    control_rust = dest / "control-rust"
    translate(compiler, source, control_rust, host, "omit")
    counterpart(control_rust, "main.go", sha(CONTROL))
    for crate in (stock_rust, control_rust):
        profile = json.loads((crate / "go2rust-regexp-quote-meta-profile.json").read_bytes())
        require(profile == {"adapter": "regexp.QuoteMeta", "go_version": "go1.26.3",
                            "source": "regexp/regexp.go", "source_sha256": REGEXP_SHA},
                "missing exact stock QuoteMeta profile")
        code = b"\n".join(p.read_bytes() for p in (crate / "src").rglob("*.rs") if p.name != "go_string.rs")
        require(b"crate::go_string::regexp_quote_meta(" in code, "no live typed runtime call emitted")

    stock.rename(dest / "stock-source-evidence")
    source.rename(dest / "control-source-evidence")
    require(not stock.exists() and not source.exists(), "Go sources remain at translation paths")
    native = {}
    for profile in ("debug", "release"):
        flags = ["--release"] if profile == "release" else []
        test = cargo_program(cargo, ["test", "--no-run", "--offline", "--locked", *flags],
                             stock_rust, rust, True)
        listing = captured([test, "--list", "--format", "terse"], dest / "run", runner, dest,
                           f"rust-{profile}-stock-list").stdout.decode().splitlines()
        selected = [row[:-6] for row in listing if row.endswith(": test") and
                    row[:-6].rsplit("::", 1)[-1].lower() == ("g_" + ROOT).lower()]
        require(len(selected) == 1, f"{profile}: original example missing or ambiguous: {listing}")
        result = captured([test, "--exact", selected[0], "--test-threads", "1"], dest / "run",
                          runner, dest, f"rust-{profile}-stock")
        require(not result.stderr and b"1 passed; 0 failed" in result.stdout,
                f"{profile}: unchanged Example failed")
        exe = cargo_program(cargo, ["build", "--offline", "--locked", *flags], control_rust, rust, False)
        values = captured([exe], dest / "run", runner, dest, f"rust-{profile}-control")
        require((values.stdout, values.stderr) == (oracle.stdout, oracle.stderr),
                f"{profile}: ordinary runtime text does not match Go")
        native[profile] = {"original": ROOT, "observations": len(values.stdout.splitlines()),
                           "stdout_sha256": sha(values.stdout)}
    receipt = {"compiler_sha256": sha(compiler.read_bytes()), "example_sha256": EXAMPLE_SHA,
               "regexp_sha256": REGEXP_SHA, "control_source_sha256": sha(CONTROL),
               "go_version": go_version, "rust_version": rust_version,
               "cargo_version": cargo_version, "native": native}
    (dest / "receipt.json").write_text(json.dumps(receipt, sort_keys=True, indent=2) + "\n")
    print(json.dumps(receipt, sort_keys=True))


if __name__ == "__main__":
    main()
